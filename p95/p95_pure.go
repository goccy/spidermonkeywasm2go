//go:build !arm64 && !amd64

package p95

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p94"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn47(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bg, e, aq, ar, as, q, A, bh, K, bi, bj, T, U, bk, bl int32
	var at, B, bm, bn, au, C, bo, bp, av, D, bq, n, s, aw, ax, V int32
	var br, bs, t, bt, bu, bv, ay, bw, bx, by, az, E, bz, i, bA, bB int32
	var bC, bD, bE, bF, F, aA, aB, u, bG, bH, g, bI, W, bJ, aC, bK int32
	var c, j, L, aD, bL, G, bM, bN, aE, bO, N, O, bP, bQ, bR, bS int32
	var P, bT, bU, X, bV, l, aF, bW, f, Y, H, bX, bY, bZ, aG, aH int32
	var aI, b0, Q, Z, aJ, aa, b1, b2, b3, aK, aL, b4, b5, ab, aM, b6 int32
	var ac, b7, v, aN, aO, aP, ad, b8, d, b9, ae, w, aQ, af, ca, cb int32
	var cc, aR, aS, aT, aU, ag, aV, aW, cd, ce, R, ah, cf, cg, ch, aX int32
	var ci, ai, cj, ck, aY, cl, cm, aZ, aj, a0, ak, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, al, am, an, cy, a1, cz, cA, cB, a2, k int32
	var h, cC, cD, cE, cF, cG, a3, a4, cH, a5, a6, cI, S, cJ, a7, cK int32
	var a8, cL, cM, ao, a9, ba, bb, cN, cO, cP, cQ int32
	var I, o, p, r, bc, cR, cS, cT, cU, cV, cW, cX, cY, cZ, x, y int64
	var z, bd, ap, c0, c1, c2, c3, c4, be, bf int64
	_, _, _, _, _, _, _, _, _ = bm, bo, bq, br, bz, cn, co, cJ, cY
	J = 0
	I = 0
	bg = m.G0
	e = bg - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = I
	aq = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	ar = l0
	as = aq
	q = J
	o = I
	p = I
	r = I
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(as) <= uint32(ar) {
		goto c
	}
	A = e + 48
	bh = m.G0
	K = bh - 16
	m.G0 = K
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(bj) <= uint32(bi) {
		U = 0
		goto d
	}
	m.StepsLeft = b - 1
	T = Fn33(m, A, K+8)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		U = T
		goto d
	}
	bc = *(*int64)(unsafe.Add(a, uint32(K)+8))
	cR = int64(uint64(bc) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(A)+8)) = uint32(cR)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = base.I32_wrap_i64(bc) & 7
	U = T
d:
	m.G0 = K + 16
	if U == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+56))
	switch bk - 1 {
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
	}
	i = e + 48
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch bA {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	case 5:
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = bF
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	aA = F
r:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(aB) < uint32(aA) {
		goto s
	}
t:
	u = q
	x = o
	y = p
	z = r
a:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ar = bH
	as = bG
	q = u
	o = x
	p = y
	r = z
	goto h
u:
	g = e + 36
	bI = *(*int32)(unsafe.Add(a, uint32(e)+64))
	W = e - -64
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(e)+75)))
	if bJ < 0 {
		goto v
	}
	aC = W
w:
	bK = m.G0
	c = bK - 192
	m.G0 = c
	j = base.I32_wrap_i64(r)
	if j != 0 {
		goto x
	}
y:
	aD = 8393788
	m.StepsLeft = b - 1
	bL = Fn1018(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, aD, bL)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = c + 192
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	k = e + 24
	h = e + 12
	cC = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if a2 <= cC {
		goto A
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn618(m, h, cE, cF)
	a = m.M
	b = m.StepsLeft
B:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if a3 < 0 {
		goto C
	}
	a4 = a3
D:
	if a4 != 0 {
		goto E
	}
F:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if cL < 0 {
		goto G
	}
H:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a9 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	be = base.I64_extend_i32_u(a9) | base.I64_extend_i32_u(ao)<<32
J:
	bf = be
K:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb != 0 {
		goto L
	}
M:
	cN = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if cN < 0 {
		goto N
	}
O:
	cP = int32(*(*int8)(unsafe.Add(a, uint32(W)+11)))
	if cP < 0 {
		goto P
	}
Q:
	m.G0 = e + 80
	m.StepsLeft = b
	return bf
c:
	goto u
m:
	by = m.G0
	az = 16
	E = by - az
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	m.StepsLeft = b - 1
	bz = Fn33(m, e+48, E+8)
	a = m.M
	b = m.StepsLeft
	cX = *(*int64)(unsafe.Add(a, uint32(E)+8))
	m.G0 = E + az
	u = base.I32_wrap_i64(cX)
	x = o
	y = p
	z = r
	goto a
l:
	n = e + 36
	s = e + 48
	m.StepsLeft = b - 1
	cV = Fn28(m, s)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	V = base.I32_wrap_i64(cV)
	if uint32(aw) < uint32(ax+V) {
		goto R
	}
	m.StepsLeft = b - 1
	Fn609(m, n, ax, V)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bs + V
S:
	t = e - -64
	bt = int32(*(*int8)(unsafe.Add(a, uint32(t)+11)))
	if bt < 0 {
		goto T
	}
U:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bv
	cW = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(t))) = cW
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+11)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ay)
	bw = int32(*(*int8)(unsafe.Add(a, uint32(n)+11)))
	if bw < 0 {
		goto V
	}
W:
	u = q
	x = o
	y = p
	z = r
	goto a
k:
	bp = m.G0
	av = 16
	D = bp - av
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	m.StepsLeft = b - 1
	bq = Fn33(m, e+48, D+8)
	a = m.M
	b = m.StepsLeft
	cU = *(*int64)(unsafe.Add(a, uint32(D)+8))
	m.G0 = D + av
	u = q
	x = o
	y = cU
	z = r
	goto a
j:
	bn = m.G0
	au = 16
	C = bn - au
	m.G0 = C
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	m.StepsLeft = b - 1
	bo = Fn33(m, e+48, C+8)
	a = m.M
	b = m.StepsLeft
	cT = *(*int64)(unsafe.Add(a, uint32(C)+8))
	m.G0 = C + au
	u = q
	x = cT
	y = p
	z = r
	goto a
i:
	bl = m.G0
	at = 16
	B = bl - at
	m.G0 = B
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 0
	m.StepsLeft = b - 1
	bm = Fn33(m, e+48, B+8)
	a = m.M
	b = m.StepsLeft
	cS = *(*int64)(unsafe.Add(a, uint32(B)+8))
	m.G0 = B + at
	u = q
	x = o
	y = p
	z = cS
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	m.StepsLeft = b - 1
	br = Fn40(m, n, 8637602)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto U
V:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	goto W
q:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	F = bE + 4
	goto b
p:
	m.StepsLeft = b - 1
	cZ = Fn28(m, i)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	F = bD + base.I32_wrap_i64(cZ)
	goto b
o:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	F = bC + 8
	goto b
n:
	m.StepsLeft = b - 1
	cY = Fn28(m, i)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = bB
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	goto t
v:
	aC = bI
	goto w
X:
	if o == 0 {
		G = J
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))+16))
	if bd&-4294967296 != -498216206336 {
		G = J
		goto e
	}
	G = base.I32_wrap_i64(bd)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = L + 12
	bM = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c + 180
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = bM
	if G != 0 {
		goto Y
	}
Z:
	aE = 8393500
	m.StepsLeft = b - 1
	bO = Fn1018(m, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, aE, bO)
	a = m.M
	b = m.StepsLeft
aa:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+180))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	goto z
x:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L != 0 {
		goto X
	}
	goto y
ab:
	N = c + 172
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(bP)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	P = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(P)+792))
	*(*int32)(unsafe.Add(a, uint32(P)+792)) = bT + 1
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = P
	bU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+84)) = bU
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = -523986010112
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = X + 52
	bV = *(*int32)(unsafe.Add(a, uint32(X)+52))
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = c + 152
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bV
	if p == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))+16))
	if base.B2i32(ap&-4294967296 != -498216206336)|base.B2i32(ap&4294967295 == 0) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = ap
f:
	l = c + 48
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = m.G0
	f = bW - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = aF | 1
	Y = f + 24
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l))) = 8637672
	H = c + 64
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bZ
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Y == aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
ad:
	aa = *(*int32)(unsafe.Add(a, uint32(f+92)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aa + 56
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = c + 52
	m.StepsLeft = b - 1
	Fn101(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = 8637788
	m.G0 = f + 96
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn99(m, g, b2, aC, q, l)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if aK < 0 {
		goto ae
	}
	aL = aK
af:
	if aL == 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8637672
	cu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	m.StepsLeft = b - 1
	Fn101(m, c+64)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+88))
	an = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(al)+88)) = an
	if an != 0 {
		goto ai
	}
	a1 = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(al)+84)) = a1
	if am != 0 {
		goto ak
	}
al:
	goto aa
Y:
	m.StepsLeft = b - 1
	bN = Fn6421(m, G)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto ab
	}
	goto Z
ac:
	aH = c + 88
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = aI
	Z = aH
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aI+b0<<3) <= uint32(Q) {
		goto ad
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = c0
	aJ = 8
	Q = Q + aJ
	Z = Z + aJ
	goto am
ae:
	aL = b3
	goto af
ag:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if b4 < 0 {
		goto an
	}
ao:
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+188)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c1 | -498216206336
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = 52
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab + aM
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	*(*int32)(unsafe.Add(a, uint32(ab)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac + aM
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	*(*int32)(unsafe.Add(a, uint32(ac)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(c2, int64(32))
	aN = 8
	aO = c + aN
	aP = c + 24
	ad = 0
	b8 = m.G0
	d = b8 - 128
	m.G0 = d
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = d + 28
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = v | 1
	ae = d - -64
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v + 56
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b9
	w = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 500001 <= uint32(w) {
		goto ap
	}
	af = w + 2
	if 7 <= uint32(w) {
		goto aq
	}
	aR = ae
	aS = ad
ar:
	aT = 3
	aU = aR + aS<<(uint(aT)%32)
	ag = aU
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ag))) = -523986010112
	aV = ag + 8
	if uint32(aV) < uint32(aU+af<<(uint(aT)%32)) {
		ag = aV
		goto as
	}
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	cd = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cd + af
	ce = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ce + 16
	if w != 0 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	ci = Fn5157(m, v, c+40, c+160, d+8, aP, 0)
	a = m.M
	b = m.StepsLeft
	ai = ci
g:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 8637672
	cj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	aY = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ae != aY {
		goto av
	}
aw:
	m.G0 = d + 128
	if ai == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn90(m, cp, aP, g)
	a = m.M
	b = m.StepsLeft
ay:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	goto ah
an:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
	goto ao
az:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	aQ = 0
	m.StepsLeft = b - 1
	Fn1069(m, v, 118, aQ)
	a = m.M
	b = m.StepsLeft
	ai = aQ
	goto g
aq:
	m.StepsLeft = b - 1
	ca = Fn162(m, d+40, af)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		cb = *(*int32)(unsafe.Add(a, uint32(d)+48))
		cc = *(*int32)(unsafe.Add(a, uint32(d)+44))
		aR = cc
		aS = cb
		goto ar
	}
	ai = 0
	goto g
at:
	R = aW
	ah = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cf) <= uint32(ah) {
		goto az
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	c3 = *(*int64)(unsafe.Add(a, uint32(ch+R)))
	*(*int64)(unsafe.Add(a, uint32(cg+R))) = c3
	aX = ah + 1
	if w != aX {
		R = R + 8
		ah = aX
		goto aA
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	cm = m.G0
	aZ = 16
	aj = cm - aZ
	m.G0 = aj
	m.StepsLeft = b - 1
	a0 = Fn40(m, g, 8627935)
	a = m.M
	b = m.StepsLeft
	ak = aj + 4
	m.StepsLeft = b - 1
	Fn84(m, ak, cl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn96(m, ak, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cn = Fn610(m, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	co = Fn612(m, a0, 8393828)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + aZ
	goto ay
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a1 = cy
	goto aj
ak:
	cz = *(*int32)(unsafe.Add(a, uint32(am)+792))
	*(*int32)(unsafe.Add(a, uint32(am)+792)) = cz - 1
	goto al
A:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cD
	c4 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = c4
	goto B
C:
	a4 = cG
	goto D
E:
	m.StepsLeft = b - 1
	Fn34(m, k, 1, 2)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if a5 < 0 {
		goto aB
	}
	a6 = a5
aC:
	m.StepsLeft = b - 1
	Fn35(m, k, base.I64_extend_i32_u(a6))
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	S = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	cJ = base.B2i32(S < 0)
	if S < 0 {
		goto aD
	}
	a7 = h
aE:
	cK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if S < 0 {
		goto aF
	}
	a8 = S
aG:
	m.StepsLeft = b - 1
	Fn46(m, k, a7, a8)
	a = m.M
	b = m.StepsLeft
	goto F
aB:
	a6 = cH
	goto aC
aD:
	a7 = cI
	goto aE
aF:
	a8 = cK
	goto aG
G:
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	if ao == 0 {
		be = 0
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	bf = 0
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto M
N:
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto Q
}
func Fn127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, B, at, T, au, U, v, h, w, av, aw, ax, C, D, a4, ay int32
	var az, c, aA, V, aB, W, X, a5, aC, a6, a7, Y, aD, a8, aE, Z int32
	var aF, aa, ab, a9, E, aG, x, aH, ba, F, G, aI, e, H, y, aJ int32
	var bb, bc, bd, be, bf, z, ac, bg, I, bh, aK, ad, bi, aL, ae, af int32
	var g, i, aM, ag, bj, bk, bl, j, o, ah, J, bm, aN, aO, bn, f int32
	var ai, aj, bo, ak, bp, bq, K, br, bs, aP, aQ, bt, bu, bv, p, al int32
	var L, bw, bx, A, aR, by, aS, bz, k, q, am, N, bA, bB, bC, l int32
	var r, an, O, bD, aT, aU, bE, d, ao, P, bF, ap, bG, bH, Q, bI int32
	var bJ, bK, bL, aV, bM, bN, s, aq, R, bO, bP, t, aW, bQ, aX, bR int32
	var n, u, ar, S, bS, as, aY, aZ, bT, a0, bU, bV int32
	var a1, a2 int64
	a3 = m.G0
	B = a3 - 16
	m.G0 = B
	at = B + 8
	T = l0 + 4
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if au == 0 {
		goto k
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = T
	w = au
	U = v
	h = w
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if uint64(a1) < uint64(a2) {
		goto l
	}
	if a1 == a2 {
		C = h
		D = U
		goto b
	}
	aw = h + 4
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ax != 0 {
		v = aw
		w = ax
		U = v
		h = w
		goto e
	}
	C = h
	D = aw
b:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(at))) = C
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.G0 = B + 16
	az = l0 + 4
	if ay != 0 {
		goto m
	}
	c = az
n:
	if c == az {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aA != 0 {
		goto p
	}
	W = c
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if W != a5 {
		W = X
		goto q
	}
	aC = X
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == a6 {
		goto s
	}
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7 - 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD != 0 {
		goto u
	}
	x = c
v:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aH != 0 {
		F = x
		G = aH
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e = x
	H = ba
	y = 0
	aJ = 1
w:
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if bb == e {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = y
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	z = Y
	ac = bf
f:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if c != e {
		goto y
	}
	ae = z
z:
	af = 0
	if base.B2i32(ae == af)|base.B2i32(bg&1 == af) == af {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
k:
	C = T
	D = T
	goto b
l:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if av != 0 {
		v = h
		w = av
		U = v
		h = w
		goto e
	}
	C = h
	D = h
	goto b
m:
	c = ay
	goto n
o:
	m.StepsLeft = b
	return 0
p:
	V = aA
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if aB != 0 {
		V = aB
		goto C
	}
	aC = V
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	goto t
c:
	aI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aI
	e = F
	H = aI
	y = G
	aJ = 0
	goto w
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a8 == 0 {
		F = c
		G = aD
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aE != 0 {
		goto D
	}
	aa = c
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aa != a9 {
		aa = ab
		goto E
	}
	E = ab
F:
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if aG != 0 {
		F = E
		G = aG
		goto c
	}
	x = E
	goto v
D:
	Z = aE
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aF != 0 {
		Z = aF
		goto G
	}
	E = Z
	goto F
x:
	*(*int32)(unsafe.Add(a, uint32(H))) = y
	if e != Y {
		bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
		bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
		z = Y
		ac = bd
		goto f
	}
	z = y
	ac = 0
	goto f
y:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if bh == c {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = e
I:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	if ad != 0 {
		goto J
	}
K:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bi)
	if c == z {
		goto L
	}
	aL = z
M:
	ae = aL
	goto z
H:
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = e
	goto K
L:
	aL = e
	goto M
A:
	if aJ != 0 {
		goto N
	}
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+12)) = uint8(bV)
a:
	goto B
N:
	g = ac
	i = ae
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bj != g {
		goto P
	}
	if aM&1 == 0 {
		goto Q
	}
	d = g
	ao = i
R:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 0 {
		goto S
	}
T:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto U
	}
V:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bH)
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+12)))
	if base.B2i32(bI == 1)&base.B2i32(Q != ao) != 0 {
		as = Q
		aY = ao
		goto g
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+12)) = uint8(bJ)
	goto a
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if as == bT {
		goto W
	}
	a0 = 0
X:
	bU = *(*int32)(unsafe.Add(a, uint32(aZ+a0)))
	g = bU
	i = aY
	goto O
P:
	if aM&1 == 0 {
		goto Y
	}
	f = g
	ai = i
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj != 0 {
		goto aa
	}
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ak != 0 {
		goto ac
	}
ad:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bq)
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai != K {
		goto ae
	}
af:
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+12)) = uint8(bs)
	goto a
Y:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bk)
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(ag)+12)) = uint8(bl)
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ah
	if ah != 0 {
		goto ag
	}
ah:
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = J
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if bm == j {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = o
aj:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == aN {
		goto ak
	}
	aO = i
al:
	bn = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	f = bn
	ai = aO
	goto Z
ag:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = j
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(J))) = o
	goto aj
ak:
	aO = g
	goto al
h:
	aR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+12)))
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(by)
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+12)) = uint8(aS)
	bz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*uint8)(unsafe.Add(a, uint32(bz)+12)) = uint8(aS)
	k = *(*int32)(unsafe.Add(a, uint32(A)+8))
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = am
	if am != 0 {
		goto am
	}
an:
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if bA == k {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = q
ap:
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	goto a
i:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+12)) = uint8(bu)
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bv)
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto aq
	}
ar:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = L
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if bw == f {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = p
at:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = bx
	goto h
j:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+12)))
	if bt != 1 {
		A = f
		goto h
	}
	goto i
au:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aP == 0 {
		goto i
	}
	aQ = aP
	goto j
aa:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+12)))
	if bo != 1 {
		goto au
	}
	goto ab
ac:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+12)))
	if bp != 1 {
		aQ = ak
		goto j
	}
	goto ad
ae:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K)+12)))
	if br != 0 {
		as = K
		aY = ai
		goto g
	}
	goto af
aq:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = f
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = k
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	goto ap
Q:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bB)
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(ag)+12)) = uint8(bC)
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto av
	}
aw:
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = O
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if bD == l {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = r
ay:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if i == aT {
		goto az
	}
	aU = i
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(aT)))
	d = bE
	ao = aU
	goto R
av:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = l
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(O))) = r
	goto ay
az:
	aU = g
	goto aA
d:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+12)))
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(bQ)
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW)+12)) = uint8(aX)
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*uint8)(unsafe.Add(a, uint32(bR)+12)) = uint8(aX)
	n = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto aB
	}
aC:
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if bS == n {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = u
aE:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	goto a
S:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	if bF != 1 {
		t = d
		goto d
	}
	goto T
aF:
	if P != 0 {
		goto aG
	}
	aV = ap
aH:
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+12)) = uint8(bM)
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bN)
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	if aq != 0 {
		goto aI
	}
aJ:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if bO == d {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = s
aL:
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = bP
	goto d
U:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+12)))
	if bG != 1 {
		goto aF
	}
	goto V
aG:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	if bK != 1 {
		t = d
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = bL
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = d
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	goto aL
aB:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = n
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	goto aE
W:
	a0 = 4
	goto X
}
func Fn214(m *base.Module, l0 float64) float64 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	k := m.M
	var O, c, l, P, Q, R, v int32
	var n, o, w int64
	var q, r, x, y, f, i, z, a, A, B, p, C, D, E, F, s float64
	var d, j, G, b, t, g, H, I, u, J, K, L, N, e float64
	O = m.G0
	c = O - 32
	m.G0 = c
	n = base.I64_reinterpret_f64(l0)
	l = base.I32_wrap_i64(int64(uint64(n)>>32)) & 2147483647
	if 1072243196 <= uint32(l) {
		if uint32(l) <= 2146435071 {
			m.StepsLeft = h - 1
			Fn516(m, c+8, l0)
			k = m.M
			h = m.StepsLeft
			P = *(*int32)(unsafe.Add(k, uint32(c)+16))
			q = *(*float64)(unsafe.Add(k, uint32(c)+24))
			r = *(*float64)(unsafe.Add(k, uint32(c)+8))
			o = base.I64_reinterpret_f64(r)
			Q = base.B2i32(4604249089280835584 < uint64(o&9223372002495037440))
			if 4604249089280835584 < uint64(o&9223372002495037440) {
				if o < 0 {
					y = base.F64_neg(q)
				} else {
					y = q
				}
				s = float64(0)
				d = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(r)), base.F64_sub(float64(3.061616997868383e-17), y))
			} else {
				s = q
				d = r
			}
			v = P & 1
			j = base.F64_mul(d, d)
			G = base.F64_mul(d, j)
			b = base.F64_mul(j, j)
			t = base.F64_add(base.F64_mul(G, float64(0.3333333333333341)), base.F64_add(s, base.F64_mul(j, base.F64_add(s, base.F64_mul(G, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(j, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605)))))))))
			g = base.F64_add(d, t)
			if Q == 0 {
				if v == 0 {
					e = g
				} else {
					H = base.F64_div(float64(-1), g)
					w = -4294967296
					I = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & w)
					u = base.F64_reinterpret_i64(base.I64_reinterpret_f64(H) & w)
					e = base.F64_add(base.F64_mul(H, base.F64_add(base.F64_add(base.F64_mul(I, u), float64(1)), base.F64_mul(base.F64_sub(t, base.F64_sub(I, d)), u))), u)
				}
			} else {
				J = base.F64_sub(float64(1), base.F64_convert_i32_u(v<<1))
				K = base.F64_add(d, base.F64_sub(t, base.F64_div(base.F64_mul(g, g), base.F64_add(J, g))))
				L = base.F64_sub(J, base.F64_add(K, K))
				if o < 0 {
					N = base.F64_neg(L)
				} else {
					N = L
				}
				e = N
			}
		} else {
			e = base.F64_sub(l0, l0)
		}
	} else {
		if 1044381696 <= uint32(l) {
			R = base.B2i32(4604249089280835584 < uint64(n&9223372002495037440))
			if 4604249089280835584 < uint64(n&9223372002495037440) {
				f = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), base.F64_copysign(float64(0), l0)))
			} else {
				f = l0
			}
			i = base.F64_mul(f, f)
			z = base.F64_mul(f, i)
			a = base.F64_mul(i, i)
			A = float64(0)
			B = base.F64_add(base.F64_mul(z, float64(0.3333333333333341)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(i, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), A)), A))
			p = base.F64_add(f, B)
			if R == 0 {
				e = p
			} else {
				C = float64(1)
				D = base.F64_add(f, base.F64_sub(B, base.F64_div(base.F64_mul(p, p), base.F64_add(p, C))))
				E = base.F64_sub(C, base.F64_add(D, D))
				if n < 0 {
					F = base.F64_neg(E)
				} else {
					F = E
				}
				e = F
			}
		} else {
			if uint32(l) < 1048576 {
				x = base.F64_mul(l0, float64(7.52316384526264e-37))
			} else {
				x = base.F64_add(l0, float64(1.329227995784916e+36))
			}
			*(*float64)(unsafe.Add(k, uint32(c)+8)) = x
			e = l0
		}
	}
	m.G0 = c + 32
	m.StepsLeft = h
	return e
}
func Fn463(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, e, j, n, h, d, f, U, y, o, p, V, z, A, W int32
	var X, Y, Z, aa, ab, B, C, q, D, E, F, G, H, I, w, k int32
	var r, ac, J, g, s, i, ad, l, ae, K, x, L, t, N, O, P int32
	var u, v, Q, af, R, ag, S int32
	var ah, ai, aj, ak, al, am int64
	_ = ae
	T = m.G0
	c = T - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = h + j
	f = e - h
	if uint32(f) <= 7 {
		goto i
	}
	y = (d + 3) & -4
	if y == d {
		goto j
	}
	o = y - d
	p = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	if V == 30 {
		g = p
		goto b
	}
	z = p + 1
	if o != z {
		p = z
		goto k
	}
	A = f - 8
	if uint32(A) < uint32(o) {
		k = o
		goto e
	}
	B = o
	C = A
l:
	q = B
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 16843008
	E = q + d
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = 505290270
	H = *(*int32)(unsafe.Add(a, uint32(E+4)))
	I = -2139062144
	if (D-(F^G)|F)&(D-(H^G)|H)&I != I {
		k = q
		goto e
	}
	w = q + 8
	if uint32(w) <= uint32(C) {
		q = w
		goto m
	}
	k = w
e:
	if k == f {
		goto a
	}
	r = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k+d+r))))
	if ac != 30 {
		goto o
	}
	g = k + r
b:
	s = g + h
	i = s + 1
	if uint32(e) <= uint32(s) {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	if ad != 30 {
		goto f
	}
	l = e - i
	ae = base.B2i32(i == e)
	if i == e {
		v = 1
		goto g
	}
	K = i + j
	x = K
	L = g - e + h + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	N = 255
	if base.B2i32(uint32((t-48)&N) < 10)|base.B2i32(uint32((t&223-65)&N) <= 25)|(base.B2i32(t == 45)|base.B2i32(t == 95)) == 0 {
		goto q
	}
	O = 1
	P = L + O
	if P != 0 {
		x = x + O
		L = P
		goto p
	}
	if l < 0 {
		goto r
	}
	m.StepsLeft = b - 1
	u = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto s
	}
	if l == 0 {
		v = u
		goto g
	}
	base.MemoryCopy(m, u, K, l)
	v = u
g:
	m.StepsLeft = b - 1
	Fn487(m, c+6, j, s)
	a = m.M
	b = m.StepsLeft
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if Q == 128 {
		goto t
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(af)
	ah = *(*int64)(unsafe.Add(a, uint32(c)+23))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+15))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+7))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = aj
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
u:
	if n != 0 {
		goto c
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto d
v:
	m.StepsLeft = b - 1
	Fn487(m, c+6, j, e)
	a = m.M
	b = m.StepsLeft
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if R == 128 {
		goto w
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(ag)
	ak = *(*int64)(unsafe.Add(a, uint32(c)+23))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+15))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+7))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = am
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 1
	S = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	if n == 0 {
		goto d
	}
	goto c
a:
	goto v
j:
	B = 0
	C = f - 8
	goto l
y:
	if f == 1 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if W == 30 {
		goto z
	}
	if f == 2 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if X == 30 {
		goto A
	}
	if f == 3 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if Y == 30 {
		goto B
	}
	if f == 4 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z == 30 {
		goto C
	}
	if f == 5 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aa == 30 {
		goto D
	}
	if f == 6 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ab != 30 {
		goto a
	}
	g = 6
	goto b
i:
	if h == e {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if U != 30 {
		goto y
	}
	g = 0
	goto b
z:
	g = 1
	goto b
A:
	g = 2
	goto b
B:
	g = 3
	goto b
C:
	g = 4
	goto b
D:
	g = 5
	goto b
o:
	J = r + 1
	if e-k-h != J {
		r = J
		goto n
	}
	goto a
f:
	if uint32(i) <= uint32(e) {
		h = i
		goto h
	}
	goto a
s:
	m.StepsLeft = b - 1
	Fn193(m, 1, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	if n != 0 {
		goto c
	}
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	if i == e {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto c
	}
	goto d
w:
	S = 2
	goto x
}
func Fn583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ad, ae, af, o, p, q, ag, ah, r, s, ai, t, u, aj, aX, ak int32
	var v, w, al, am, x, y, z, an, A, g, ao, ap, B, C, aq, D int32
	var h, ar, as, E, F, at, au, d, G, H, av, aw, I, J, ax, K int32
	var L, ay, aY, az, N, O, aA, P, i, j, e, aB, Q, R, aC, S int32
	var k, aD, aE, T, U, l, c, aF, f, aZ, aG, aH, aI, aJ, aK, aL int32
	var W, n, X, Y, Z, aa, ab, ac, aM, V, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW int32
	_ = aZ
	switch l1 - l0 {
	case 0, 1:
		goto a
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	default:
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	U = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if U < T {
		goto g
	}
	l = U
h:
	c = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if c < l {
		goto i
	}
	aF = c
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(aF)
	if T < U {
		goto k
	}
	f = U
l:
	aZ = base.B2i32(c < f)
	if c < f {
		goto m
	}
	aG = f
n:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aG)
	if l < c {
		goto o
	}
	aH = c
p:
	if c < f {
		goto q
	}
	aI = aH
r:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aI)
	aJ = l0 + 3
	if aJ == l1 {
		goto a
	}
	aK = 0
	W = l0 + 2
	X = aJ
	Z = aK
	ab = aK
	aL = W
	n = X
	Y = Z
	aa = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if aM <= ac {
		aU = aa
		goto b
	}
	V = Y
	aN = aM
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = l0 + V
	*(*uint8)(unsafe.Add(a, uint32(aO+3))) = uint8(aN)
	if V == -2 {
		aS = l0
		goto u
	}
	aP = 1
	aQ = V - aP
	aR = int32(*(*int8)(unsafe.Add(a, uint32(aO+aP))))
	if ac < aR {
		V = aQ
		aN = aR
		goto t
	}
	aS = l0 + aQ + 3
u:
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(ac)
	aT = aa + 1
	if aT != 8 {
		aU = aT
		goto b
	}
	m.StepsLeft = b
	return base.B2i32(n+1 == l1)
a:
	m.StepsLeft = b
	return 1
f:
	E = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	F = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if F < E {
		goto v
	}
	at = F
w:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(at)
	if E < F {
		goto x
	}
	au = F
y:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(au)
	d = l1 - 1
	G = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	H = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if H < G {
		goto z
	}
	av = H
A:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(av)
	if G < H {
		goto B
	}
	aw = H
C:
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(aw)
	I = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	J = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if J < I {
		goto D
	}
	ax = J
E:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ax)
	if I < J {
		goto F
	}
	K = J
G:
	L = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	if L < K {
		goto H
	}
	ay = L
I:
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(ay)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if K < L {
		goto J
	}
	az = L
K:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(az)
	N = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	O = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if O < N {
		goto L
	}
	aA = O
M:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aA)
	P = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if i < P {
		goto N
	}
	j = i
O:
	if N < O {
		goto P
	}
	e = O
Q:
	if e < j {
		goto R
	}
	aB = e
S:
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(aB)
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if P < i {
		goto T
	}
	R = i
U:
	if R < Q {
		goto V
	}
	aC = Q
W:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aC)
	if j < e {
		goto X
	}
	S = e
Y:
	if Q < R {
		goto Z
	}
	k = Q
aa:
	if k < S {
		goto ab
	}
	aD = k
ac:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(aD)
	if S < k {
		goto ad
	}
	aE = k
ae:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aE)
	m.StepsLeft = b
	return 1
e:
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	w = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if w < v {
		goto af
	}
	al = w
ag:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(al)
	if v < w {
		goto ah
	}
	am = w
ai:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(am)
	x = l1 - 1
	y = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if z < y {
		goto aj
	}
	an = z
ak:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(an)
	A = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if y < z {
		goto al
	}
	g = z
am:
	if g < A {
		goto an
	}
	ao = g
ao:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ao)
	if A < g {
		goto ap
	}
	ap = g
aq:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ap)
	B = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	C = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if C < B {
		goto ar
	}
	aq = C
as:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aq)
	D = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if B < C {
		goto at
	}
	h = C
au:
	if h < D {
		goto av
	}
	ar = h
aw:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ar)
	if D < h {
		goto ax
	}
	as = h
ay:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(as)
	m.StepsLeft = b
	return 1
d:
	o = l1 - 1
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if q < p {
		goto az
	}
	ag = q
aA:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ag)
	if p < q {
		goto aB
	}
	ah = q
aC:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ah)
	r = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if s < r {
		goto aD
	}
	ai = s
aE:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ai)
	if r < s {
		goto aF
	}
	t = s
aG:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if u < t {
		goto aH
	}
	aj = u
aI:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aj)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t < u {
		goto aJ
	}
	ak = u
aK:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ak)
	m.StepsLeft = b
	return 1
c:
	ad = l1 - 1
	ae = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if af <= ae {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(af)
	m.StepsLeft = b
	return 1
az:
	ag = p
	goto aA
aB:
	ah = p
	goto aC
aD:
	ai = r
	goto aE
aF:
	t = r
	goto aG
aH:
	aj = t
	goto aI
aJ:
	ak = aX
	goto aK
af:
	al = v
	goto ag
ah:
	am = v
	goto ai
aj:
	an = y
	goto ak
al:
	g = y
	goto am
an:
	ao = A
	goto ao
ap:
	ap = A
	goto aq
ar:
	aq = B
	goto as
at:
	h = B
	goto au
av:
	ar = D
	goto aw
ax:
	as = D
	goto ay
v:
	at = E
	goto w
x:
	au = E
	goto y
z:
	av = G
	goto A
B:
	aw = G
	goto C
D:
	ax = I
	goto E
F:
	K = I
	goto G
H:
	ay = K
	goto I
J:
	az = aY
	goto K
L:
	aA = N
	goto M
N:
	j = P
	goto O
P:
	e = N
	goto Q
R:
	aB = j
	goto S
T:
	R = P
	goto U
V:
	aC = i
	goto W
X:
	S = j
	goto Y
Z:
	k = R
	goto aa
ab:
	aD = S
	goto ac
ad:
	aE = e
	goto ae
g:
	l = T
	goto h
i:
	aF = l
	goto j
k:
	f = T
	goto l
m:
	aG = c
	goto n
o:
	aH = l
	goto p
q:
	aI = f
	goto r
b:
	aV = 1
	aW = n + aV
	if aW != l1 {
		W = n
		X = aW
		Z = Y + aV
		ab = aU
		aL = W
		n = X
		Y = Z
		aa = ab
		goto s
	}
	goto a
	goto a
}
func Fn586(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ad, ae, af, o, p, q, ag, ah, r, s, ai, t, u, aj, aX, ak int32
	var v, w, al, am, x, y, z, an, A, g, ao, ap, B, C, aq, D int32
	var h, ar, as, E, F, at, au, d, G, H, av, aw, I, J, ax, K int32
	var L, ay, aY, az, N, O, aA, P, i, j, e, aB, Q, R, aC, S int32
	var k, aD, aE, T, U, l, c, aF, f, aZ, aG, aH, aI, aJ, aK, aL int32
	var W, n, X, Y, Z, aa, ab, ac, aM, V, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW int32
	_ = aZ
	switch l1 - l0 {
	case 0, 1:
		goto a
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	default:
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(U) < uint32(T) {
		goto g
	}
	l = U
h:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < uint32(l) {
		goto i
	}
	aF = c
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(aF)
	if uint32(T) < uint32(U) {
		goto k
	}
	f = U
l:
	aZ = base.B2i32(uint32(c) < uint32(f))
	if uint32(c) < uint32(f) {
		goto m
	}
	aG = f
n:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aG)
	if uint32(l) < uint32(c) {
		goto o
	}
	aH = c
p:
	if uint32(c) < uint32(f) {
		goto q
	}
	aI = aH
r:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aI)
	aJ = l0 + 3
	if aJ == l1 {
		goto a
	}
	aK = 0
	W = l0 + 2
	X = aJ
	Z = aK
	ab = aK
	aL = W
	n = X
	Y = Z
	aa = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32(aM) <= uint32(ac) {
		aU = aa
		goto b
	}
	V = Y
	aN = aM
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = l0 + V
	*(*uint8)(unsafe.Add(a, uint32(aO+3))) = uint8(aN)
	if V == -2 {
		aS = l0
		goto u
	}
	aP = 1
	aQ = V - aP
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aP))))
	if uint32(ac) < uint32(aR) {
		V = aQ
		aN = aR
		goto t
	}
	aS = l0 + aQ + 3
u:
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(ac)
	aT = aa + 1
	if aT != 8 {
		aU = aT
		goto b
	}
	m.StepsLeft = b
	return base.B2i32(n+1 == l1)
a:
	m.StepsLeft = b
	return 1
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32(F) < uint32(E) {
		goto v
	}
	at = F
w:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(at)
	if uint32(E) < uint32(F) {
		goto x
	}
	au = F
y:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(au)
	d = l1 - 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(H) < uint32(G) {
		goto z
	}
	av = H
A:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(av)
	if uint32(G) < uint32(H) {
		goto B
	}
	aw = H
C:
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(aw)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(J) < uint32(I) {
		goto D
	}
	ax = J
E:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ax)
	if uint32(I) < uint32(J) {
		goto F
	}
	K = J
G:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if uint32(L) < uint32(K) {
		goto H
	}
	ay = L
I:
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(ay)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(K) < uint32(L) {
		goto J
	}
	az = L
K:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(az)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(O) < uint32(N) {
		goto L
	}
	aA = O
M:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aA)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(i) < uint32(P) {
		goto N
	}
	j = i
O:
	if uint32(N) < uint32(O) {
		goto P
	}
	e = O
Q:
	if uint32(e) < uint32(j) {
		goto R
	}
	aB = e
S:
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(aB)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(P) < uint32(i) {
		goto T
	}
	R = i
U:
	if uint32(R) < uint32(Q) {
		goto V
	}
	aC = Q
W:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aC)
	if uint32(j) < uint32(e) {
		goto X
	}
	S = e
Y:
	if uint32(Q) < uint32(R) {
		goto Z
	}
	k = Q
aa:
	if uint32(k) < uint32(S) {
		goto ab
	}
	aD = k
ac:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(aD)
	if uint32(S) < uint32(k) {
		goto ad
	}
	aE = k
ae:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aE)
	m.StepsLeft = b
	return 1
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(w) < uint32(v) {
		goto af
	}
	al = w
ag:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(al)
	if uint32(v) < uint32(w) {
		goto ah
	}
	am = w
ai:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(am)
	x = l1 - 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32(z) < uint32(y) {
		goto aj
	}
	an = z
ak:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(an)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(y) < uint32(z) {
		goto al
	}
	g = z
am:
	if uint32(g) < uint32(A) {
		goto an
	}
	ao = g
ao:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ao)
	if uint32(A) < uint32(g) {
		goto ap
	}
	ap = g
aq:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ap)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32(C) < uint32(B) {
		goto ar
	}
	aq = C
as:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aq)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32(B) < uint32(C) {
		goto at
	}
	h = C
au:
	if uint32(h) < uint32(D) {
		goto av
	}
	ar = h
aw:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ar)
	if uint32(D) < uint32(h) {
		goto ax
	}
	as = h
ay:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(as)
	m.StepsLeft = b
	return 1
d:
	o = l1 - 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(q) < uint32(p) {
		goto az
	}
	ag = q
aA:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ag)
	if uint32(p) < uint32(q) {
		goto aB
	}
	ah = q
aC:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ah)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(s) < uint32(r) {
		goto aD
	}
	ai = s
aE:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ai)
	if uint32(r) < uint32(s) {
		goto aF
	}
	t = s
aG:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if uint32(u) < uint32(t) {
		goto aH
	}
	aj = u
aI:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aj)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(t) < uint32(u) {
		goto aJ
	}
	ak = u
aK:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ak)
	m.StepsLeft = b
	return 1
c:
	ad = l1 - 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(af) <= uint32(ae) {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(af)
	m.StepsLeft = b
	return 1
az:
	ag = p
	goto aA
aB:
	ah = p
	goto aC
aD:
	ai = r
	goto aE
aF:
	t = r
	goto aG
aH:
	aj = t
	goto aI
aJ:
	ak = aX
	goto aK
af:
	al = v
	goto ag
ah:
	am = v
	goto ai
aj:
	an = y
	goto ak
al:
	g = y
	goto am
an:
	ao = A
	goto ao
ap:
	ap = A
	goto aq
ar:
	aq = B
	goto as
at:
	h = B
	goto au
av:
	ar = D
	goto aw
ax:
	as = D
	goto ay
v:
	at = E
	goto w
x:
	au = E
	goto y
z:
	av = G
	goto A
B:
	aw = G
	goto C
D:
	ax = I
	goto E
F:
	K = I
	goto G
H:
	ay = K
	goto I
J:
	az = aY
	goto K
L:
	aA = N
	goto M
N:
	j = P
	goto O
P:
	e = N
	goto Q
R:
	aB = j
	goto S
T:
	R = P
	goto U
V:
	aC = i
	goto W
X:
	S = j
	goto Y
Z:
	k = R
	goto aa
ab:
	aD = S
	goto ac
ad:
	aE = e
	goto ae
g:
	l = T
	goto h
i:
	aF = l
	goto j
k:
	f = T
	goto l
m:
	aG = c
	goto n
o:
	aH = l
	goto p
q:
	aI = f
	goto r
b:
	aV = 1
	aW = n + aV
	if aW != l1 {
		W = n
		X = aW
		Z = Y + aV
		ab = aU
		aL = W
		n = X
		Y = Z
		aa = ab
		goto s
	}
	goto a
	goto a
}
func Fn589(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ad, ae, af, o, p, q, ag, ah, r, s, ai, t, u, aj, aW, ak int32
	var v, w, al, am, x, y, z, an, A, g, ao, ap, B, C, aq, D int32
	var h, ar, as, E, F, at, au, d, G, H, av, aw, I, J, ax, K int32
	var L, ay, aX, az, N, O, aA, P, i, j, e, aB, Q, R, aC, S int32
	var k, aD, aE, T, U, l, c, aF, f, aY, aG, aH, aI, aJ, aK, aL int32
	var W, n, X, Y, Z, aa, ab, ac, aM, V, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV int32
	_ = aY
	switch (l1 - l0) >> 1 {
	case 0, 1:
		goto a
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	default:
	}
	T = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if U < T {
		goto g
	}
	l = U
h:
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if c < l {
		goto i
	}
	aF = c
j:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aF)
	if T < U {
		goto k
	}
	f = U
l:
	aY = base.B2i32(c < f)
	if c < f {
		goto m
	}
	aG = f
n:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aG)
	if l < c {
		goto o
	}
	aH = c
p:
	if c < f {
		goto q
	}
	aI = aH
r:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aI)
	aJ = l0 + 6
	if aJ == l1 {
		goto a
	}
	aK = 4
	W = l0 + aK
	X = aJ
	Z = aK
	ab = 0
	aL = W
	n = X
	Y = Z
	aa = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*int16)(unsafe.Add(a, uint32(n))))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(aL))))
	if aM <= ac {
		aT = aa
		goto b
	}
	V = Y
	aN = aM
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(l0+V+2))) = uint16(aN)
	if V == 0 {
		aR = l0
		goto u
	}
	aO = V - 2
	aP = aO + l0
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(aP))))
	if ac < aQ {
		V = aO
		aN = aQ
		goto t
	}
	aR = aP + 2
u:
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(ac)
	aS = aa + 1
	if aS != 8 {
		aT = aS
		goto b
	}
	m.StepsLeft = b
	return base.B2i32(n+2 == l1)
a:
	m.StepsLeft = b
	return 1
f:
	E = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	if F < E {
		goto v
	}
	at = F
w:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(at)
	if E < F {
		goto x
	}
	au = F
y:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(au)
	d = l1 - 2
	G = int32(*(*int16)(unsafe.Add(a, uint32(l0)+6)))
	H = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if H < G {
		goto z
	}
	av = H
A:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(av)
	if G < H {
		goto B
	}
	aw = H
C:
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(aw)
	I = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	J = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if J < I {
		goto D
	}
	ax = J
E:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ax)
	if I < J {
		goto F
	}
	K = J
G:
	L = int32(*(*int16)(unsafe.Add(a, uint32(l0)+6)))
	if L < K {
		goto H
	}
	ay = L
I:
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(ay)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if K < L {
		goto J
	}
	az = L
K:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(az)
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	O = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if O < N {
		goto L
	}
	aA = O
M:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aA)
	P = int32(*(*int16)(unsafe.Add(a, uint32(l0)+6)))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if i < P {
		goto N
	}
	j = i
O:
	if N < O {
		goto P
	}
	e = O
Q:
	if e < j {
		goto R
	}
	aB = e
S:
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(aB)
	Q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if P < i {
		goto T
	}
	R = i
U:
	if R < Q {
		goto V
	}
	aC = Q
W:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aC)
	if j < e {
		goto X
	}
	S = e
Y:
	if Q < R {
		goto Z
	}
	k = Q
aa:
	if k < S {
		goto ab
	}
	aD = k
ac:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aD)
	if S < k {
		goto ad
	}
	aE = k
ae:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aE)
	m.StepsLeft = b
	return 1
e:
	v = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if w < v {
		goto af
	}
	al = w
ag:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(al)
	if v < w {
		goto ah
	}
	am = w
ai:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(am)
	x = l1 - 2
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	z = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	if z < y {
		goto aj
	}
	an = z
ak:
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(an)
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if y < z {
		goto al
	}
	g = z
am:
	if g < A {
		goto an
	}
	ao = g
ao:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ao)
	if A < g {
		goto ap
	}
	ap = g
aq:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ap)
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	C = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	if C < B {
		goto ar
	}
	aq = C
as:
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aq)
	D = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	if B < C {
		goto at
	}
	h = C
au:
	if h < D {
		goto av
	}
	ar = h
aw:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ar)
	if D < h {
		goto ax
	}
	as = h
ay:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(as)
	m.StepsLeft = b
	return 1
d:
	o = l1 - 2
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	q = int32(*(*int16)(unsafe.Add(a, uint32(o))))
	if q < p {
		goto az
	}
	ag = q
aA:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ag)
	if p < q {
		goto aB
	}
	ah = q
aC:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ah)
	r = int32(*(*int16)(unsafe.Add(a, uint32(o))))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if s < r {
		goto aD
	}
	ai = s
aE:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ai)
	if r < s {
		goto aF
	}
	t = s
aG:
	u = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	if u < t {
		goto aH
	}
	aj = u
aI:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aj)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if t < u {
		goto aJ
	}
	ak = u
aK:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ak)
	m.StepsLeft = b
	return 1
c:
	ad = l1 - 2
	ae = int32(*(*int16)(unsafe.Add(a, uint32(ad))))
	af = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if af <= ae {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ae)
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(af)
	m.StepsLeft = b
	return 1
az:
	ag = p
	goto aA
aB:
	ah = p
	goto aC
aD:
	ai = r
	goto aE
aF:
	t = r
	goto aG
aH:
	aj = t
	goto aI
aJ:
	ak = aW
	goto aK
af:
	al = v
	goto ag
ah:
	am = v
	goto ai
aj:
	an = y
	goto ak
al:
	g = y
	goto am
an:
	ao = A
	goto ao
ap:
	ap = A
	goto aq
ar:
	aq = B
	goto as
at:
	h = B
	goto au
av:
	ar = D
	goto aw
ax:
	as = D
	goto ay
v:
	at = E
	goto w
x:
	au = E
	goto y
z:
	av = G
	goto A
B:
	aw = G
	goto C
D:
	ax = I
	goto E
F:
	K = I
	goto G
H:
	ay = K
	goto I
J:
	az = aX
	goto K
L:
	aA = N
	goto M
N:
	j = P
	goto O
P:
	e = N
	goto Q
R:
	aB = j
	goto S
T:
	R = P
	goto U
V:
	aC = i
	goto W
X:
	S = j
	goto Y
Z:
	k = R
	goto aa
ab:
	aD = S
	goto ac
ad:
	aE = e
	goto ae
g:
	l = T
	goto h
i:
	aF = l
	goto j
k:
	f = T
	goto l
m:
	aG = c
	goto n
o:
	aH = l
	goto p
q:
	aI = f
	goto r
b:
	aU = 2
	aV = n + aU
	if aV != l1 {
		W = n
		X = aV
		Z = Y + aU
		ab = aT
		aL = W
		n = X
		Y = Z
		aa = ab
		goto s
	}
	goto a
	goto a
}
func Fn592(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ad, ae, af, o, p, q, ag, ah, r, s, ai, t, u, aj, aW, ak int32
	var v, w, al, am, x, y, z, an, A, g, ao, ap, B, C, aq, D int32
	var h, ar, as, E, F, at, au, d, G, H, av, aw, I, J, ax, K int32
	var L, ay, aX, az, N, O, aA, P, i, j, e, aB, Q, R, aC, S int32
	var k, aD, aE, T, U, l, c, aF, f, aY, aG, aH, aI, aJ, aK, aL int32
	var W, n, X, Y, Z, aa, ab, ac, aM, V, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV int32
	_ = aY
	switch (l1 - l0) >> 1 {
	case 0, 1:
		goto a
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	default:
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(U) < uint32(T) {
		goto g
	}
	l = U
h:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < uint32(l) {
		goto i
	}
	aF = c
j:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aF)
	if uint32(T) < uint32(U) {
		goto k
	}
	f = U
l:
	aY = base.B2i32(uint32(c) < uint32(f))
	if uint32(c) < uint32(f) {
		goto m
	}
	aG = f
n:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aG)
	if uint32(l) < uint32(c) {
		goto o
	}
	aH = c
p:
	if uint32(c) < uint32(f) {
		goto q
	}
	aI = aH
r:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aI)
	aJ = l0 + 6
	if aJ == l1 {
		goto a
	}
	aK = 4
	W = l0 + aK
	X = aJ
	Z = aK
	ab = 0
	aL = W
	n = X
	Y = Z
	aa = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if uint32(aM) <= uint32(ac) {
		aT = aa
		goto b
	}
	V = Y
	aN = aM
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(l0+V+2))) = uint16(aN)
	if V == 0 {
		aR = l0
		goto u
	}
	aO = V - 2
	aP = aO + l0
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if uint32(ac) < uint32(aQ) {
		V = aO
		aN = aQ
		goto t
	}
	aR = aP + 2
u:
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(ac)
	aS = aa + 1
	if aS != 8 {
		aT = aS
		goto b
	}
	m.StepsLeft = b
	return base.B2i32(n+2 == l1)
a:
	m.StepsLeft = b
	return 1
f:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(F) < uint32(E) {
		goto v
	}
	at = F
w:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(at)
	if uint32(E) < uint32(F) {
		goto x
	}
	au = F
y:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(au)
	d = l1 - 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(H) < uint32(G) {
		goto z
	}
	av = H
A:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(av)
	if uint32(G) < uint32(H) {
		goto B
	}
	aw = H
C:
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(aw)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(J) < uint32(I) {
		goto D
	}
	ax = J
E:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ax)
	if uint32(I) < uint32(J) {
		goto F
	}
	K = J
G:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(L) < uint32(K) {
		goto H
	}
	ay = L
I:
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(ay)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(K) < uint32(L) {
		goto J
	}
	az = L
K:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(az)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(O) < uint32(N) {
		goto L
	}
	aA = O
M:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aA)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(i) < uint32(P) {
		goto N
	}
	j = i
O:
	if uint32(N) < uint32(O) {
		goto P
	}
	e = O
Q:
	if uint32(e) < uint32(j) {
		goto R
	}
	aB = e
S:
	*(*uint16)(unsafe.Add(a, uint32(l0)+6)) = uint16(aB)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(P) < uint32(i) {
		goto T
	}
	R = i
U:
	if uint32(R) < uint32(Q) {
		goto V
	}
	aC = Q
W:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aC)
	if uint32(j) < uint32(e) {
		goto X
	}
	S = e
Y:
	if uint32(Q) < uint32(R) {
		goto Z
	}
	k = Q
aa:
	if uint32(k) < uint32(S) {
		goto ab
	}
	aD = k
ac:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aD)
	if uint32(S) < uint32(k) {
		goto ad
	}
	aE = k
ae:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aE)
	m.StepsLeft = b
	return 1
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(w) < uint32(v) {
		goto af
	}
	al = w
ag:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(al)
	if uint32(v) < uint32(w) {
		goto ah
	}
	am = w
ai:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(am)
	x = l1 - 2
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32(z) < uint32(y) {
		goto aj
	}
	an = z
ak:
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(an)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(y) < uint32(z) {
		goto al
	}
	g = z
am:
	if uint32(g) < uint32(A) {
		goto an
	}
	ao = g
ao:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ao)
	if uint32(A) < uint32(g) {
		goto ap
	}
	ap = g
aq:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ap)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32(C) < uint32(B) {
		goto ar
	}
	aq = C
as:
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aq)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(B) < uint32(C) {
		goto at
	}
	h = C
au:
	if uint32(h) < uint32(D) {
		goto av
	}
	ar = h
aw:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ar)
	if uint32(D) < uint32(h) {
		goto ax
	}
	as = h
ay:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(as)
	m.StepsLeft = b
	return 1
d:
	o = l1 - 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(q) < uint32(p) {
		goto az
	}
	ag = q
aA:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ag)
	if uint32(p) < uint32(q) {
		goto aB
	}
	ah = q
aC:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ah)
	r = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(s) < uint32(r) {
		goto aD
	}
	ai = s
aE:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ai)
	if uint32(r) < uint32(s) {
		goto aF
	}
	t = s
aG:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if uint32(u) < uint32(t) {
		goto aH
	}
	aj = u
aI:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aj)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(t) < uint32(u) {
		goto aJ
	}
	ak = u
aK:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ak)
	m.StepsLeft = b
	return 1
c:
	ad = l1 - 2
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(af) <= uint32(ae) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ae)
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(af)
	m.StepsLeft = b
	return 1
az:
	ag = p
	goto aA
aB:
	ah = p
	goto aC
aD:
	ai = r
	goto aE
aF:
	t = r
	goto aG
aH:
	aj = t
	goto aI
aJ:
	ak = aW
	goto aK
af:
	al = v
	goto ag
ah:
	am = v
	goto ai
aj:
	an = y
	goto ak
al:
	g = y
	goto am
an:
	ao = A
	goto ao
ap:
	ap = A
	goto aq
ar:
	aq = B
	goto as
at:
	h = B
	goto au
av:
	ar = D
	goto aw
ax:
	as = D
	goto ay
v:
	at = E
	goto w
x:
	au = E
	goto y
z:
	av = G
	goto A
B:
	aw = G
	goto C
D:
	ax = I
	goto E
F:
	K = I
	goto G
H:
	ay = K
	goto I
J:
	az = aX
	goto K
L:
	aA = N
	goto M
N:
	j = P
	goto O
P:
	e = N
	goto Q
R:
	aB = j
	goto S
T:
	R = P
	goto U
V:
	aC = i
	goto W
X:
	S = j
	goto Y
Z:
	k = R
	goto aa
ab:
	aD = S
	goto ac
ad:
	aE = e
	goto ae
g:
	l = T
	goto h
i:
	aF = l
	goto j
k:
	f = T
	goto l
m:
	aG = c
	goto n
o:
	aH = l
	goto p
q:
	aI = f
	goto r
b:
	aU = 2
	aV = n + aU
	if aV != l1 {
		W = n
		X = aV
		Z = Y + aU
		ab = aT
		aL = W
		n = X
		Y = Z
		aa = ab
		goto s
	}
	goto a
	goto a
}
func Fn595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ad, ae, af, o, p, q, ag, ah, r, s, ai, t, u, aj, aW, ak int32
	var v, w, al, am, x, y, z, an, A, g, ao, ap, B, C, aq, D int32
	var h, ar, as, E, F, at, au, d, G, H, av, aw, I, J, ax, K int32
	var L, ay, aX, az, N, O, aA, P, i, j, e, aB, Q, R, aC, S int32
	var k, aD, aE, T, U, l, c, aF, f, aY, aG, aH, aI, aJ, aK, aL int32
	var W, n, X, Y, Z, aa, ab, ac, aM, V, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV int32
	_ = aY
	switch (l1 - l0) >> 2 {
	case 0, 1:
		goto a
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U < T {
		goto g
	}
	l = U
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < l {
		goto i
	}
	aF = c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	if T < U {
		goto k
	}
	f = U
l:
	aY = base.B2i32(c < f)
	if c < f {
		goto m
	}
	aG = f
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	if l < c {
		goto o
	}
	aH = c
p:
	if c < f {
		goto q
	}
	aI = aH
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
	aJ = l0 + 12
	if aJ == l1 {
		goto a
	}
	aK = 8
	W = l0 + aK
	X = aJ
	Z = aK
	ab = 0
	aL = W
	n = X
	Y = Z
	aa = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM <= ac {
		aT = aa
		goto b
	}
	V = Y
	aN = aM
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0+V+4))) = aN
	if V == 0 {
		aR = l0
		goto u
	}
	aO = V - 4
	aP = aO + l0
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ac < aQ {
		V = aO
		aN = aQ
		goto t
	}
	aR = aP + 4
u:
	*(*int32)(unsafe.Add(a, uint32(aR))) = ac
	aS = aa + 1
	if aS != 8 {
		aT = aS
		goto b
	}
	m.StepsLeft = b
	return base.B2i32(n+4 == l1)
a:
	m.StepsLeft = b
	return 1
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F < E {
		goto v
	}
	at = F
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	if E < F {
		goto x
	}
	au = F
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	d = l1 - 4
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H < G {
		goto z
	}
	av = H
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if G < H {
		goto B
	}
	aw = H
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J < I {
		goto D
	}
	ax = J
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if I < J {
		goto F
	}
	K = J
G:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L < K {
		goto H
	}
	ay = L
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K < L {
		goto J
	}
	az = L
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O < N {
		goto L
	}
	aA = O
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i < P {
		goto N
	}
	j = i
O:
	if N < O {
		goto P
	}
	e = O
Q:
	if e < j {
		goto R
	}
	aB = e
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P < i {
		goto T
	}
	R = i
U:
	if R < Q {
		goto V
	}
	aC = Q
W:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	if j < e {
		goto X
	}
	S = e
Y:
	if Q < R {
		goto Z
	}
	k = Q
aa:
	if k < S {
		goto ab
	}
	aD = k
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	if S < k {
		goto ad
	}
	aE = k
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	m.StepsLeft = b
	return 1
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w < v {
		goto af
	}
	al = w
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	if v < w {
		goto ah
	}
	am = w
ai:
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	x = l1 - 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if z < y {
		goto aj
	}
	an = z
ak:
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y < z {
		goto al
	}
	g = z
am:
	if g < A {
		goto an
	}
	ao = g
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	if A < g {
		goto ap
	}
	ap = g
aq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if C < B {
		goto ar
	}
	aq = C
as:
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B < C {
		goto at
	}
	h = C
au:
	if h < D {
		goto av
	}
	ar = h
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	if D < h {
		goto ax
	}
	as = h
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = as
	m.StepsLeft = b
	return 1
d:
	o = l1 - 4
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if q < p {
		goto az
	}
	ag = q
aA:
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if p < q {
		goto aB
	}
	ah = q
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s < r {
		goto aD
	}
	ai = s
aE:
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if r < s {
		goto aF
	}
	t = s
aG:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u < t {
		goto aH
	}
	aj = u
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t < u {
		goto aJ
	}
	ak = u
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	m.StepsLeft = b
	return 1
c:
	ad = l1 - 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af <= ae {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	*(*int32)(unsafe.Add(a, uint32(ad))) = af
	m.StepsLeft = b
	return 1
az:
	ag = p
	goto aA
aB:
	ah = p
	goto aC
aD:
	ai = r
	goto aE
aF:
	t = r
	goto aG
aH:
	aj = t
	goto aI
aJ:
	ak = aW
	goto aK
af:
	al = v
	goto ag
ah:
	am = v
	goto ai
aj:
	an = y
	goto ak
al:
	g = y
	goto am
an:
	ao = A
	goto ao
ap:
	ap = A
	goto aq
ar:
	aq = B
	goto as
at:
	h = B
	goto au
av:
	ar = D
	goto aw
ax:
	as = D
	goto ay
v:
	at = E
	goto w
x:
	au = E
	goto y
z:
	av = G
	goto A
B:
	aw = G
	goto C
D:
	ax = I
	goto E
F:
	K = I
	goto G
H:
	ay = K
	goto I
J:
	az = aX
	goto K
L:
	aA = N
	goto M
N:
	j = P
	goto O
P:
	e = N
	goto Q
R:
	aB = j
	goto S
T:
	R = P
	goto U
V:
	aC = i
	goto W
X:
	S = j
	goto Y
Z:
	k = R
	goto aa
ab:
	aD = S
	goto ac
ad:
	aE = e
	goto ae
g:
	l = T
	goto h
i:
	aF = l
	goto j
k:
	f = T
	goto l
m:
	aG = c
	goto n
o:
	aH = l
	goto p
q:
	aI = f
	goto r
b:
	aU = 4
	aV = n + aU
	if aV != l1 {
		W = n
		X = aV
		Z = Y + aU
		ab = aT
		aL = W
		n = X
		Y = Z
		aa = ab
		goto s
	}
	goto a
	goto a
}
func Fn598(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ad, ae, af, o, p, q, ag, ah, r, s, ai, t, u, aj, aW, ak int32
	var v, w, al, am, x, y, z, an, A, g, ao, ap, B, C, aq, D int32
	var h, ar, as, E, F, at, au, d, G, H, av, aw, I, J, ax, K int32
	var L, ay, aX, az, N, O, aA, P, i, j, e, aB, Q, R, aC, S int32
	var k, aD, aE, T, U, l, c, aF, f, aY, aG, aH, aI, aJ, aK, aL int32
	var W, n, X, Y, Z, aa, ab, ac, aM, V, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV int32
	_ = aY
	switch (l1 - l0) >> 2 {
	case 0, 1:
		goto a
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(U) < uint32(T) {
		goto g
	}
	l = U
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c) < uint32(l) {
		goto i
	}
	aF = c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	if uint32(T) < uint32(U) {
		goto k
	}
	f = U
l:
	aY = base.B2i32(uint32(c) < uint32(f))
	if uint32(c) < uint32(f) {
		goto m
	}
	aG = f
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	if uint32(l) < uint32(c) {
		goto o
	}
	aH = c
p:
	if uint32(c) < uint32(f) {
		goto q
	}
	aI = aH
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
	aJ = l0 + 12
	if aJ == l1 {
		goto a
	}
	aK = 8
	W = l0 + aK
	X = aJ
	Z = aK
	ab = 0
	aL = W
	n = X
	Y = Z
	aa = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(aM) <= uint32(ac) {
		aT = aa
		goto b
	}
	V = Y
	aN = aM
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0+V+4))) = aN
	if V == 0 {
		aR = l0
		goto u
	}
	aO = V - 4
	aP = aO + l0
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(ac) < uint32(aQ) {
		V = aO
		aN = aQ
		goto t
	}
	aR = aP + 4
u:
	*(*int32)(unsafe.Add(a, uint32(aR))) = ac
	aS = aa + 1
	if aS != 8 {
		aT = aS
		goto b
	}
	m.StepsLeft = b
	return base.B2i32(n+4 == l1)
a:
	m.StepsLeft = b
	return 1
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(E) {
		goto v
	}
	at = F
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	if uint32(E) < uint32(F) {
		goto x
	}
	au = F
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	d = l1 - 4
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(H) < uint32(G) {
		goto z
	}
	av = H
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if uint32(G) < uint32(H) {
		goto B
	}
	aw = H
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(J) < uint32(I) {
		goto D
	}
	ax = J
E:
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if uint32(I) < uint32(J) {
		goto F
	}
	K = J
G:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(L) < uint32(K) {
		goto H
	}
	ay = L
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(K) < uint32(L) {
		goto J
	}
	az = L
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(O) < uint32(N) {
		goto L
	}
	aA = O
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(i) < uint32(P) {
		goto N
	}
	j = i
O:
	if uint32(N) < uint32(O) {
		goto P
	}
	e = O
Q:
	if uint32(e) < uint32(j) {
		goto R
	}
	aB = e
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(P) < uint32(i) {
		goto T
	}
	R = i
U:
	if uint32(R) < uint32(Q) {
		goto V
	}
	aC = Q
W:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	if uint32(j) < uint32(e) {
		goto X
	}
	S = e
Y:
	if uint32(Q) < uint32(R) {
		goto Z
	}
	k = Q
aa:
	if uint32(k) < uint32(S) {
		goto ab
	}
	aD = k
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	if uint32(S) < uint32(k) {
		goto ad
	}
	aE = k
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	m.StepsLeft = b
	return 1
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(w) < uint32(v) {
		goto af
	}
	al = w
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	if uint32(v) < uint32(w) {
		goto ah
	}
	am = w
ai:
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	x = l1 - 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(z) < uint32(y) {
		goto aj
	}
	an = z
ak:
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(y) < uint32(z) {
		goto al
	}
	g = z
am:
	if uint32(g) < uint32(A) {
		goto an
	}
	ao = g
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	if uint32(A) < uint32(g) {
		goto ap
	}
	ap = g
aq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(C) < uint32(B) {
		goto ar
	}
	aq = C
as:
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(C) {
		goto at
	}
	h = C
au:
	if uint32(h) < uint32(D) {
		goto av
	}
	ar = h
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	if uint32(D) < uint32(h) {
		goto ax
	}
	as = h
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = as
	m.StepsLeft = b
	return 1
d:
	o = l1 - 4
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(q) < uint32(p) {
		goto az
	}
	ag = q
aA:
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if uint32(p) < uint32(q) {
		goto aB
	}
	ah = q
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(s) < uint32(r) {
		goto aD
	}
	ai = s
aE:
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if uint32(r) < uint32(s) {
		goto aF
	}
	t = s
aG:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(t) {
		goto aH
	}
	aj = u
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(t) < uint32(u) {
		goto aJ
	}
	ak = u
aK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	m.StepsLeft = b
	return 1
c:
	ad = l1 - 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(af) <= uint32(ae) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	*(*int32)(unsafe.Add(a, uint32(ad))) = af
	m.StepsLeft = b
	return 1
az:
	ag = p
	goto aA
aB:
	ah = p
	goto aC
aD:
	ai = r
	goto aE
aF:
	t = r
	goto aG
aH:
	aj = t
	goto aI
aJ:
	ak = aW
	goto aK
af:
	al = v
	goto ag
ah:
	am = v
	goto ai
aj:
	an = y
	goto ak
al:
	g = y
	goto am
an:
	ao = A
	goto ao
ap:
	ap = A
	goto aq
ar:
	aq = B
	goto as
at:
	h = B
	goto au
av:
	ar = D
	goto aw
ax:
	as = D
	goto ay
v:
	at = E
	goto w
x:
	au = E
	goto y
z:
	av = G
	goto A
B:
	aw = G
	goto C
D:
	ax = I
	goto E
F:
	K = I
	goto G
H:
	ay = K
	goto I
J:
	az = aX
	goto K
L:
	aA = N
	goto M
N:
	j = P
	goto O
P:
	e = N
	goto Q
R:
	aB = j
	goto S
T:
	R = P
	goto U
V:
	aC = i
	goto W
X:
	S = j
	goto Y
Z:
	k = R
	goto aa
ab:
	aD = S
	goto ac
ad:
	aE = e
	goto ae
g:
	l = T
	goto h
i:
	aF = l
	goto j
k:
	f = T
	goto l
m:
	aG = c
	goto n
o:
	aH = l
	goto p
q:
	aI = f
	goto r
b:
	aU = 4
	aV = n + aU
	if aV != l1 {
		W = n
		X = aV
		Z = Y + aU
		ab = aT
		aL = W
		n = X
		Y = Z
		aa = ab
		goto s
	}
	goto a
	goto a
}
func Fn601(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ad, o, p, d, aW, ae, af, ag, W, g, X, Y, Z, aa, ab, q int32
	var ah, ai, aj, ak, al, am, an int32
	var ao, ap, r, s, aq, ar, t, u, as, v, w, at, aX, au, x, y int64
	var av, aw, z, A, ax, B, h, ay, az, C, D, aA, E, i, aB, aC int64
	var F, G, aD, aE, H, I, aF, aG, J, K, aH, L, N, aI, aY, aJ int64
	var O, P, aK, Q, j, k, e, aL, R, S, aM, T, l, aN, aO, U int64
	var V, n, c, aP, f, aQ, aR, aS, ac, aT, aU, aV int64
	_ = aW
	switch (l1 - l0) >> 3 {
	case 0, 1:
		goto a
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	default:
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if V < U {
		goto g
	}
	n = V
h:
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	if c < n {
		goto i
	}
	aP = c
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aP
	if U < V {
		goto k
	}
	f = V
l:
	aW = base.B2i32(c < f)
	if c < f {
		goto m
	}
	aQ = f
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	if n < c {
		goto o
	}
	aR = c
p:
	if c < f {
		goto q
	}
	aS = aR
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	ae = l0 + 24
	if ae == l1 {
		goto a
	}
	af = 16
	W = l0 + af
	X = ae
	Z = af
	ab = 0
	ag = W
	g = X
	Y = Z
	aa = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	aT = *(*int64)(unsafe.Add(a, uint32(ag)))
	if aT <= ac {
		al = aa
		goto b
	}
	aU = aT
	q = Y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(l0+q+8))) = aU
	if q == 0 {
		aj = l0
		goto u
	}
	ah = q - 8
	ai = ah + l0
	aV = *(*int64)(unsafe.Add(a, uint32(ai)))
	if ac < aV {
		aU = aV
		q = ah
		goto t
	}
	aj = ai + 8
u:
	*(*int64)(unsafe.Add(a, uint32(aj))) = ac
	ak = aa + 1
	if ak != 8 {
		al = ak
		goto b
	}
	m.StepsLeft = b
	return base.B2i32(g+8 == l1)
a:
	m.StepsLeft = b
	return 1
f:
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if G < F {
		goto v
	}
	aD = G
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	if F < G {
		goto x
	}
	aE = G
y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	d = l1 - 8
	H = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int64)(unsafe.Add(a, uint32(d)))
	if I < H {
		goto z
	}
	aF = I
A:
	*(*int64)(unsafe.Add(a, uint32(d))) = aF
	if H < I {
		goto B
	}
	aG = I
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aG
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if K < J {
		goto D
	}
	aH = K
E:
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	if J < K {
		goto F
	}
	L = K
G:
	N = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if N < L {
		goto H
	}
	aI = N
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if L < N {
		goto J
	}
	aJ = N
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int64)(unsafe.Add(a, uint32(d)))
	if P < O {
		goto L
	}
	aK = P
M:
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int64)(unsafe.Add(a, uint32(l0)))
	if j < Q {
		goto N
	}
	k = j
O:
	if O < P {
		goto P
	}
	e = P
Q:
	if e < k {
		goto R
	}
	aL = e
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aL
	R = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if Q < j {
		goto T
	}
	S = j
U:
	if S < R {
		goto V
	}
	aM = R
W:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	if k < e {
		goto X
	}
	T = e
Y:
	if R < S {
		goto Z
	}
	l = R
aa:
	if l < T {
		goto ab
	}
	aN = l
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN
	if T < l {
		goto ad
	}
	aO = l
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	m.StepsLeft = b
	return 1
e:
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if y < x {
		goto af
	}
	av = y
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
	if x < y {
		goto ah
	}
	aw = y
ai:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	p = l1 - 8
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int64)(unsafe.Add(a, uint32(p)))
	if A < z {
		goto aj
	}
	ax = A
ak:
	*(*int64)(unsafe.Add(a, uint32(p))) = ax
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	if z < A {
		goto al
	}
	h = A
am:
	if h < B {
		goto an
	}
	ay = h
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	if B < h {
		goto ap
	}
	az = h
aq:
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	C = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int64)(unsafe.Add(a, uint32(p)))
	if D < C {
		goto ar
	}
	aA = D
as:
	*(*int64)(unsafe.Add(a, uint32(p))) = aA
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if C < D {
		goto at
	}
	i = D
au:
	if i < E {
		goto av
	}
	aB = i
aw:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	if E < i {
		goto ax
	}
	aC = i
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	m.StepsLeft = b
	return 1
d:
	o = l1 - 8
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int64)(unsafe.Add(a, uint32(o)))
	if s < r {
		goto az
	}
	aq = s
aA:
	*(*int64)(unsafe.Add(a, uint32(o))) = aq
	if r < s {
		goto aB
	}
	ar = s
aC:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	t = *(*int64)(unsafe.Add(a, uint32(o)))
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	if u < t {
		goto aD
	}
	as = u
aE:
	*(*int64)(unsafe.Add(a, uint32(o))) = as
	if t < u {
		goto aF
	}
	v = u
aG:
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if w < v {
		goto aH
	}
	at = w
aI:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	if v < w {
		goto aJ
	}
	au = w
aK:
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	m.StepsLeft = b
	return 1
c:
	ad = l1 - 8
	ao = *(*int64)(unsafe.Add(a, uint32(ad)))
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	if ap <= ao {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	*(*int64)(unsafe.Add(a, uint32(ad))) = ap
	m.StepsLeft = b
	return 1
az:
	aq = r
	goto aA
aB:
	ar = r
	goto aC
aD:
	as = t
	goto aE
aF:
	v = t
	goto aG
aH:
	at = v
	goto aI
aJ:
	au = aX
	goto aK
af:
	av = x
	goto ag
ah:
	aw = x
	goto ai
aj:
	ax = z
	goto ak
al:
	h = z
	goto am
an:
	ay = B
	goto ao
ap:
	az = B
	goto aq
ar:
	aA = C
	goto as
at:
	i = C
	goto au
av:
	aB = E
	goto aw
ax:
	aC = E
	goto ay
v:
	aD = F
	goto w
x:
	aE = F
	goto y
z:
	aF = H
	goto A
B:
	aG = H
	goto C
D:
	aH = J
	goto E
F:
	L = J
	goto G
H:
	aI = L
	goto I
J:
	aJ = aY
	goto K
L:
	aK = O
	goto M
N:
	k = Q
	goto O
P:
	e = O
	goto Q
R:
	aL = k
	goto S
T:
	S = Q
	goto U
V:
	aM = j
	goto W
X:
	T = k
	goto Y
Z:
	l = S
	goto aa
ab:
	aN = T
	goto ac
ad:
	aO = e
	goto ae
g:
	n = U
	goto h
i:
	aP = n
	goto j
k:
	f = U
	goto l
m:
	aQ = c
	goto n
o:
	aR = n
	goto p
q:
	aS = f
	goto r
b:
	am = 8
	an = g + am
	if an != l1 {
		W = g
		X = an
		Z = Y + am
		ab = al
		ag = W
		g = X
		Y = Z
		aa = ab
		goto s
	}
	goto a
	goto a
}
func Fn604(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ad, o, p, d, aW, ae, af, ag, W, g, X, Y, Z, aa, ab, q int32
	var ah, ai, aj, ak, al, am, an int32
	var ao, ap, r, s, aq, ar, t, u, as, v, w, at, aX, au, x, y int64
	var av, aw, z, A, ax, B, h, ay, az, C, D, aA, E, i, aB, aC int64
	var F, G, aD, aE, H, I, aF, aG, J, K, aH, L, N, aI, aY, aJ int64
	var O, P, aK, Q, j, k, e, aL, R, S, aM, T, l, aN, aO, U int64
	var V, n, c, aP, f, aQ, aR, aS, ac, aT, aU, aV int64
	_ = aW
	switch (l1 - l0) >> 3 {
	case 0, 1:
		goto a
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	default:
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(V) < uint64(U) {
		goto g
	}
	n = V
h:
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(c) < uint64(n) {
		goto i
	}
	aP = c
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aP
	if uint64(U) < uint64(V) {
		goto k
	}
	f = V
l:
	aW = base.B2i32(uint64(c) < uint64(f))
	if uint64(c) < uint64(f) {
		goto m
	}
	aQ = f
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	if uint64(n) < uint64(c) {
		goto o
	}
	aR = c
p:
	if uint64(c) < uint64(f) {
		goto q
	}
	aS = aR
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	ae = l0 + 24
	if ae == l1 {
		goto a
	}
	af = 16
	W = l0 + af
	X = ae
	Z = af
	ab = 0
	ag = W
	g = X
	Y = Z
	aa = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	aT = *(*int64)(unsafe.Add(a, uint32(ag)))
	if uint64(aT) <= uint64(ac) {
		al = aa
		goto b
	}
	aU = aT
	q = Y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(l0+q+8))) = aU
	if q == 0 {
		aj = l0
		goto u
	}
	ah = q - 8
	ai = ah + l0
	aV = *(*int64)(unsafe.Add(a, uint32(ai)))
	if uint64(ac) < uint64(aV) {
		aU = aV
		q = ah
		goto t
	}
	aj = ai + 8
u:
	*(*int64)(unsafe.Add(a, uint32(aj))) = ac
	ak = aa + 1
	if ak != 8 {
		al = ak
		goto b
	}
	m.StepsLeft = b
	return base.B2i32(g+8 == l1)
a:
	m.StepsLeft = b
	return 1
f:
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(G) < uint64(F) {
		goto v
	}
	aD = G
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	if uint64(F) < uint64(G) {
		goto x
	}
	aE = G
y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	d = l1 - 8
	H = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(I) < uint64(H) {
		goto z
	}
	aF = I
A:
	*(*int64)(unsafe.Add(a, uint32(d))) = aF
	if uint64(H) < uint64(I) {
		goto B
	}
	aG = I
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aG
	J = *(*int64)(unsafe.Add(a, uint32(d)))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(K) < uint64(J) {
		goto D
	}
	aH = K
E:
	*(*int64)(unsafe.Add(a, uint32(d))) = aH
	if uint64(J) < uint64(K) {
		goto F
	}
	L = K
G:
	N = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if uint64(N) < uint64(L) {
		goto H
	}
	aI = N
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aI
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(L) < uint64(N) {
		goto J
	}
	aJ = N
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(P) < uint64(O) {
		goto L
	}
	aK = P
M:
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(j) < uint64(Q) {
		goto N
	}
	k = j
O:
	if uint64(O) < uint64(P) {
		goto P
	}
	e = P
Q:
	if uint64(e) < uint64(k) {
		goto R
	}
	aL = e
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aL
	R = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(Q) < uint64(j) {
		goto T
	}
	S = j
U:
	if uint64(S) < uint64(R) {
		goto V
	}
	aM = R
W:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	if uint64(k) < uint64(e) {
		goto X
	}
	T = e
Y:
	if uint64(R) < uint64(S) {
		goto Z
	}
	l = R
aa:
	if uint64(l) < uint64(T) {
		goto ab
	}
	aN = l
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aN
	if uint64(T) < uint64(l) {
		goto ad
	}
	aO = l
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	m.StepsLeft = b
	return 1
e:
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if uint64(y) < uint64(x) {
		goto af
	}
	av = y
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
	if uint64(x) < uint64(y) {
		goto ah
	}
	aw = y
ai:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	p = l1 - 8
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(A) < uint64(z) {
		goto aj
	}
	ax = A
ak:
	*(*int64)(unsafe.Add(a, uint32(p))) = ax
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(z) < uint64(A) {
		goto al
	}
	h = A
am:
	if uint64(h) < uint64(B) {
		goto an
	}
	ay = h
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	if uint64(B) < uint64(h) {
		goto ap
	}
	az = h
aq:
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	C = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(D) < uint64(C) {
		goto ar
	}
	aA = D
as:
	*(*int64)(unsafe.Add(a, uint32(p))) = aA
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(C) < uint64(D) {
		goto at
	}
	i = D
au:
	if uint64(i) < uint64(E) {
		goto av
	}
	aB = i
aw:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	if uint64(E) < uint64(i) {
		goto ax
	}
	aC = i
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	m.StepsLeft = b
	return 1
d:
	o = l1 - 8
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(s) < uint64(r) {
		goto az
	}
	aq = s
aA:
	*(*int64)(unsafe.Add(a, uint32(o))) = aq
	if uint64(r) < uint64(s) {
		goto aB
	}
	ar = s
aC:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	t = *(*int64)(unsafe.Add(a, uint32(o)))
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(u) < uint64(t) {
		goto aD
	}
	as = u
aE:
	*(*int64)(unsafe.Add(a, uint32(o))) = as
	if uint64(t) < uint64(u) {
		goto aF
	}
	v = u
aG:
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if uint64(w) < uint64(v) {
		goto aH
	}
	at = w
aI:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(v) < uint64(w) {
		goto aJ
	}
	au = w
aK:
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	m.StepsLeft = b
	return 1
c:
	ad = l1 - 8
	ao = *(*int64)(unsafe.Add(a, uint32(ad)))
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(ap) <= uint64(ao) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	*(*int64)(unsafe.Add(a, uint32(ad))) = ap
	m.StepsLeft = b
	return 1
az:
	aq = r
	goto aA
aB:
	ar = r
	goto aC
aD:
	as = t
	goto aE
aF:
	v = t
	goto aG
aH:
	at = v
	goto aI
aJ:
	au = aX
	goto aK
af:
	av = x
	goto ag
ah:
	aw = x
	goto ai
aj:
	ax = z
	goto ak
al:
	h = z
	goto am
an:
	ay = B
	goto ao
ap:
	az = B
	goto aq
ar:
	aA = C
	goto as
at:
	i = C
	goto au
av:
	aB = E
	goto aw
ax:
	aC = E
	goto ay
v:
	aD = F
	goto w
x:
	aE = F
	goto y
z:
	aF = H
	goto A
B:
	aG = H
	goto C
D:
	aH = J
	goto E
F:
	L = J
	goto G
H:
	aI = L
	goto I
J:
	aJ = aY
	goto K
L:
	aK = O
	goto M
N:
	k = Q
	goto O
P:
	e = O
	goto Q
R:
	aL = k
	goto S
T:
	S = Q
	goto U
V:
	aM = j
	goto W
X:
	T = k
	goto Y
Z:
	l = S
	goto aa
ab:
	aN = T
	goto ac
ad:
	aO = e
	goto ae
g:
	n = U
	goto h
i:
	aP = n
	goto j
k:
	f = U
	goto l
m:
	aQ = c
	goto n
o:
	aR = n
	goto p
q:
	aS = f
	goto r
b:
	am = 8
	an = g + am
	if an != l1 {
		W = g
		X = an
		Z = Y + am
		ab = al
		ag = W
		g = X
		Y = Z
		aa = ab
		goto s
	}
	goto a
	goto a
}
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ax, C, D, E, k, F, Q, q, G, R, S, ay, T, H, U int32
	var V, W, X, Y, Z, aa, d, r, I, s, l, az, aA, aB, aC, aD int32
	var aE, t, aF, aG, aH, aI, ab, aJ, ac, e, J, c, ad, aK, aL, aM int32
	var aN, aO, aP, h, aQ, aR, ae, aS, aT, aU, aV, aW, K, aX, aY, aZ int32
	var af, ag, i, n, u, o, L, a0, a1, ah, a2, ai, aj, a3, a4, a5 int32
	var ak, al, a6, am, an, a7, a8, ao, ap, f, g, v, aq, p, ar, a9 int32
	var ba, bb, bc, w, x, y, bd, be, as, at, bf, z, au, A, B, bg int32
	var bh, bi, bj, N, O, bk, P, av, bl, aw int32
	_ = bc
	j = 0
	ax = m.G0
	C = ax - 112
	m.G0 = C
	D = base.I32_div_s(l3-l2, int32(12))
	if 101 <= uint32(D) {
		goto i
	}
	k = C
	F = j
j:
	Q = base.B2i32(l2 == l3)
	if Q == 0 {
		goto k
	}
	Z = j
	aa = j
l:
	d = l1
	r = Z
	I = aa
	s = j
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		t = 1
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if az != aA {
		t = 0
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	if aD != -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	t = 1
b:
	if d == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aF != aG {
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+36))
	m.StepsLeft = b - 1
	ab = m.T0[aI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = base.B2i32(ab == -1)
	if ab == -1 {
		goto q
	}
	ac = d
r:
	e = ac
	J = aJ
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto s
	}
	ad = 0
t:
	if ad == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae == aS {
		goto v
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	K = aW
w:
	if l6 == 0 {
		goto x
	}
	af = K
y:
	if l2 == l3 {
		A = r
		B = I
		goto c
	}
	ag = s + 1
	i = l2
	n = k
	u = r
	o = I
	L = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if a0 != 1 {
		f = u
		g = o
		v = L
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = i + 11
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if a2 < 0 {
		goto A
	}
	ai = i
B:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(ai+s))))
	if l6 != 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, l4, aj)
	a = m.M
	b = m.StepsLeft
	ak = a5
D:
	if ak&255 == af&255 {
		goto E
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a8)
	ao = o
	ap = L
F:
	f = u - 1
	g = ao
	v = ap
g:
	aq = i + 12
	if aq != l3 {
		i = aq
		n = n + 1
		u = f
		o = g
		L = v
		goto z
	}
	if v == 0 {
		A = f
		B = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ar == a9 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ar + 1
H:
	if uint32(f+g) < 2 {
		A = f
		B = g
		goto c
	}
	w = k
	x = l2
	y = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bd != 2 {
		z = y
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(x+4)))
	as = int32(*(*int8)(unsafe.Add(a, uint32(x+11))))
	if as < 0 {
		goto J
	}
	at = as
K:
	if at == ag {
		z = y
		goto h
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bf)
	z = y - 1
h:
	au = x + 12
	if au != l3 {
		w = w + 1
		x = au
		y = z
		goto I
	}
	A = f
	B = z
c:
	d = e
	r = A
	I = B
	s = s + 1
	goto m
L:
	m.StepsLeft = b - 1
	Fn624(m, 8518526, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	E = Fn1061(m, D)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto L
	}
	k = E
	F = E
	goto j
k:
	q = l2
	G = k
	R = D
	S = j
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = int32(*(*int8)(unsafe.Add(a, uint32(q+11))))
	if T < 0 {
		goto N
	}
	H = T
O:
	if H != 0 {
		goto P
	}
	U = 2
Q:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(U)
	V = base.B2i32(H == 0)
	W = S + V
	X = R - V
	Y = q + 12
	if Y != l3 {
		q = Y
		G = G + 1
		R = X
		S = W
		goto M
	}
	Z = X
	aa = W
	goto l
N:
	H = ay
	goto O
P:
	U = 1
	goto Q
a:
	if Q == 0 {
		goto R
	}
	av = l2
S:
	bl = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bl | 4
	aw = av
T:
	if F != 0 {
		goto U
	}
V:
	m.G0 = C + 112
	m.StepsLeft = b
	return aw
d:
	bj = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bj | 2
	goto a
W:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+36))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	if h^base.B2i32(bi == -1) != 0 {
		goto a
	}
	goto d
n:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = base.B2i32(aE == 0)
	goto b
o:
	e = 0
	J = 1
	goto f
p:
	e = d
	J = 0
	goto f
q:
	ac = 0
	goto r
s:
	ad = base.B2i32(J != t)
	goto t
u:
	if c == 0 {
		h = 1
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aK != aL {
		h = 0
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	if aO != -1 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	h = 1
e:
	if e == 0 {
		goto Y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aQ == aR {
		goto W
	}
	if h == 0 {
		goto d
	}
	goto a
X:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = base.B2i32(aP == 0)
	goto e
Y:
	if h != 0 {
		goto d
	}
	goto a
v:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+36))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	K = aV
	goto w
x:
	aX = *(*int32)(unsafe.Add(a, uint32(l4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, l4, base.I32_extend8_s(K))
	a = m.M
	b = m.StepsLeft
	af = aZ
	goto y
A:
	ai = a1
	goto B
C:
	ak = aj
	goto D
E:
	al = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	am = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if am < 0 {
		goto Z
	}
	an = am
aa:
	if an != ag {
		f = u
		g = o
		v = al
		goto g
	}
	a7 = 2
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a7)
	ao = o + 1
	ap = al
	goto F
Z:
	an = a6
	goto aa
G:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+40))
	m.StepsLeft = b - 1
	bc = m.T0[bb].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	goto H
J:
	at = be
	goto K
R:
	N = l2
	O = k
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bk == 2 {
		aw = N
		goto T
	}
	P = N + 12
	if P != l3 {
		N = P
		O = O + 1
		goto ab
	}
	av = P
	goto S
U:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto V
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, c, ac, bv, d, z, ad, bw, h, bx, by, bz, ae, bA, bB, bC int32
	var af, ag, A, ah, bD, bE, t, bF, ai, bG, bH, u, bI, aj, bJ, bK int32
	var ak, bL, bM, al, am, an, ao, j, bN, B, k, bO, C, ap, aq, bP int32
	var ar, as, bQ, bR, bS, g, at, bT, au, l, av, D, v, aw, bU, E int32
	var ax, bV, F, ay, n, az, aA, bW, bX, o, G, w, bY, p, aB, bZ int32
	var b0, b1, H, aC, x, aD, I, J, aE, aF, aG, aH, b2, aI, aJ, aK int32
	var aL, K, L, N, aM, b3, aN, aO, aP, q, b4, r, aQ, aR, y, aS int32
	var O, aT, P, aU, aV, aW, aX, b5, aY, aZ, a0, a1, a2, Q, R, S int32
	var a3, a4, b6, a5, a6, a7, a8, a9, ba, T, b7, b8, e, U, b9, ca int32
	var cb, cc, bb, cd, ce, cf, cg, ch, bc, ci, bd, be, bf, cj, ck, bg int32
	var cl, bh, bi, V, W, cm, f, cn, bj, X, bk, bl, bm, Y, co, cp int32
	var bn, cq, cr, bo, cs, ct, cu, cv, bp, Z, cw, cx, cy, bq, br, cz int32
	var bs, cA, cB, i int32
	var s, aa, ab, bt, cC, cD, cE, cF int64
	_ = cw
	bu = m.G0
	c = bu - 16
	m.G0 = c
	ac = 1
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(s) < 18446743571198377984 {
		i = ac
		goto b
	}
	aa = s & -4294967296
	if aa != -493921239040 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + 32
	u = base.I32_wrap_i64(s)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bI
	aj = u & -1048576
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bJ == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u-8)))
	ak = bK & -4
o:
	bL = *(*int32)(unsafe.Add(a, uint32(ak)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if bL != bM {
		goto p
	}
	az = u
q:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(az) | -493921239040
	aA = 1
r:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	i = aA
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
s:
	o = c + 4
	G = l0 + 16
	w = base.I32_wrap_i64(s)
	bY = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bY == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aB = -2
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(b1)))
	aC = H * -480352335
	if uint32(aC) <= 1 {
		goto t
	}
	x = aC & aB
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	I = int32(uint32(x) >> (uint(aD) % 32))
	J = *(*int32)(unsafe.Add(a, uint32(p+I<<2)))
	if J == 0 {
		goto a
	}
	aE = 32 - aD
	if p != 0 {
		goto v
	}
	aF = 0
w:
	aG = p + aF<<2
	if x == J&-2 {
		goto x
	}
y:
	aI = -1
	aJ = int32(int64(aI<<(uint(aE)%32)) ^ int64(aI))
	aK = aJ & (I + 1)
	aL = *(*int32)(unsafe.Add(a, uint32(p+aK<<2)))
	if aL == 0 {
		goto a
	}
	K = 2
	L = aL
	N = aK
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == L&-2 {
		goto A
	}
B:
	aN = (K + N) & aJ
	aO = *(*int32)(unsafe.Add(a, uint32(p+aN<<2)))
	if aO != 0 {
		K = K + 1
		L = aO
		N = aN
		goto z
	}
a:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
C:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if T == 0 {
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if uint32(b8) < 2 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if e == 0 {
		goto c
	}
	U = e & -1048576
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b9 != 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(U)+32))
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ca)+8))))
	if cb != 0 {
		goto D
	}
	bc = U - -64
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc+int32(uint32(e)>>6)&16380-256)))))
	bd = int32(uint32(e) >> 3)
	if int32(uint32(ci)>>(uint(bd)%32))&1 != 0 {
		goto c
	}
	be = 1
	bf = bd&131071 + be
	cj = 0
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc+int32(uint32(bf)>>3)&32764-256)))))
	if int32(uint32(ck)>>(uint(bf)%32))&be == cj {
		goto c
	}
	bg = 7
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(cl<<2)+uint32(_consts[1])))
	if uint32(bg) <= uint32(bh) {
		goto E
	}
	bi = bh
F:
	V = e | bi
	W = 0
	cm = m.G0
	f = cm - 16
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(W)
	cn = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cn+172)))
	if bj != 0 {
		goto G
	}
	bm = W
H:
	Y = V & -1048576
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if co == 0 {
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V&-8-8)))
	bn = cp & -4
J:
	cq = *(*int32)(unsafe.Add(a, uint32(bn)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if cr != 1 {
		goto K
	}
	bp = bm
L:
	if bp == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Z == 0 {
		goto i
	}
	cw = 8
	cx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+8))))
	cy = cx - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z)+8)), uint32(cy))
i:
	m.G0 = f + 16
c:
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(T)+4)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cD | -498216206336
	i = ac
	goto b
m:
	if aa != -489626271744 {
		goto M
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(s)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + 24
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	m.StepsLeft = b - 1
	ai = Fn6433(m, l0, l1, c+12)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto N
	}
O:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	i = ai
	goto b
M:
	if aa != -485331304448 {
		goto s
	}
	bv = m.G0
	d = bv - 16
	m.G0 = d
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	bt = ab & -4294967296
	if bt != -485331304448 {
		goto P
	}
	h = base.I32_wrap_i64(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 28
	by = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if by != -1 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ae == bA {
		A = h
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if bB != 1 {
		goto R
	}
	af = h
S:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	m.StepsLeft = b - 1
	ag = Fn6029(m, l1, d+12)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		A = ag
		goto e
	}
	ah = 0
T:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	t = ah
f:
	m.G0 = d + 16
	i = t
	goto b
P:
	z = 1
	if bt != -489626271744 {
		t = z
		goto f
	}
	ad = base.I32_wrap_i64(ab)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bw&8 == 0 {
		t = z
		goto f
	}
	m.StepsLeft = b - 1
	Fn3402(m, l1, ad)
	a = m.M
	b = m.StepsLeft
	t = z
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(A) | -485331304448
	ah = 1
	goto T
Q:
	m.StepsLeft = b - 1
	Fn3403(m, l1, h)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = bz
	goto e
R:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	af = bC
	goto S
N:
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cC | -489626271744
	goto O
n:
	ak = aj + 32
	goto o
p:
	al = 0
	am = c + 12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ao == al {
		goto U
	}
	bT = *(*int32)(unsafe.Add(a, uint32(an)))
	au = 0
	m.StepsLeft = b - 1
	l = Fn5350(m, l1, ao, int32(uint32(bT&8)>>3), au)
	a = m.M
	b = m.StepsLeft
	if l == au {
		goto V
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	v = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if av == v {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if n == 0 {
		aA = al
		goto r
	}
	az = n
	goto q
U:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1313)))
	if bN != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bS = Fn3396(m, l1, 42)
	a = m.M
	b = m.StepsLeft
	g = bS
g:
	if g == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	at = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(at))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = at
	n = g
	goto d
X:
	B = j + 1424
	k = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = C + 24
	if !(uint32(ap) <= uint32(bO)) {
		m.StepsLeft = b - 1
		bR = Fn3395(m, l1, 1, 42, 16, B)
		a = m.M
		b = m.StepsLeft
		g = bR
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = B | aq
	bP = *(*int32)(unsafe.Add(a, uint32(j)+1440))
	ar = bP + aq
	*(*int32)(unsafe.Add(a, uint32(j)+1440)) = ar
	as = C + 8
	if ar != 200 {
		g = as
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+1432)) = bQ
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = B
	g = as
	goto g
Y:
	n = 0
	goto d
V:
	n = 0
	goto d
W:
	if v == 0 {
		goto j
	}
	aw = v << 2
	if aw == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(av) < 3 {
		goto Z
	}
	E = bU
aa:
	if E != 0 {
		goto ab
	}
	ax = 4
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(v) < 3 {
		goto ad
	}
	F = bV
ae:
	if F != 0 {
		goto af
	}
	ay = 4
ag:
	base.MemoryCopy(m, ax, ay, aw)
j:
	n = l
	goto d
Z:
	E = l + 8
	goto aa
ab:
	ax = E
	goto ac
ad:
	F = D + 8
	goto ae
af:
	ay = F
	goto ag
t:
	x = aB
	goto u
v:
	aF = int32(1) << (uint(aE) % 32)
	goto w
k:
	if uint32(aP) < 2 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if b4 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aQ = -2
	aR = w * -480352335
	if uint32(aR) <= 1 {
		goto ah
	}
	y = aR & aQ
ai:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	O = int32(uint32(y) >> (uint(aS) % 32))
	aT = r + O<<2
	P = *(*int32)(unsafe.Add(a, uint32(aT)))
	if P == 0 {
		goto a
	}
	aU = 32 - aS
	if r != 0 {
		goto aj
	}
	aV = 0
ak:
	aW = r + aV<<2
	if y == P&-2 {
		goto al
	}
am:
	aY = -1
	aZ = int32(int64(aY<<(uint(aU)%32)) ^ int64(aY))
	a0 = aZ & (O + 1)
	a1 = r + a0<<2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 0 {
		goto a
	}
	Q = 2
	R = a2
	S = a0
	a3 = a1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == R&-2 {
		goto ao
	}
ap:
	a5 = (Q + S) & aZ
	a6 = r + a5<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 0 {
		Q = Q + 1
		R = a7
		S = a5
		a3 = a6
		goto an
	}
	goto a
x:
	aH = aG + I*56
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if b2 == H {
		aP = J
		q = aH
		goto k
	}
	goto y
A:
	aM = aG + N*56
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b3 == H {
		aP = L
		q = aM
		goto k
	}
	goto B
ah:
	y = aQ
	goto ai
aj:
	aV = int32(1) << (uint(aU) % 32)
	goto ak
l:
	if uint32(a8) < 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q + 8
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	goto C
al:
	aX = aW + O<<3
	b5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if b5 == w {
		a8 = P
		a9 = aT
		ba = aX
		goto l
	}
	goto am
ao:
	a4 = aW + S<<3
	b6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if b6 == w {
		a8 = R
		a9 = a3
		ba = a4
		goto l
	}
	goto ap
h:
	br = 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + br
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(cE)
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cz
	m.StepsLeft = b - 1
	bs = Fn6436(m, l0, l1, c+br)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto aq
	}
ar:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	i = bs
	goto b
D:
	cc = 0
	bb = e & -1048576
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb|int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(cd)>>(uint(int32(uint32(e)>>3))%32))&1 == cc {
		goto as
	}
at:
	goto c
as:
	ce = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, cf, e, ch)
	a = m.M
	b = m.StepsLeft
	goto at
E:
	bi = bg
	goto F
G:
	X = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	if X != 0 {
		goto au
	}
av:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(bl)
	bm = bl
	goto H
au:
	bk = 0
	m.StepsLeft = b - 1
	Fn1154(m, X, 8495374, bk, f+8, 31, bk)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	bq = 0
	m.StepsLeft = b - 1
	Fn10874(m, bq, bq)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bn = Y + 32
	goto J
K:
	bo = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bo)+3444))
	if cs == 0 {
		goto aw
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bo)+3440))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	m.StepsLeft = b - 1
	Fn3524(m, cu, V)
	a = m.M
	b = m.StepsLeft
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	bp = cv
	goto L
aq:
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cF | -498216206336
	goto ar
}
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cv, W, c, cw, a2, cx, d, w, a3, cy, a4, a5, cz, p, cA, X int32
	var a6, a7, r, a8, cB, a9, cC, Y, cD, h, s, Z, aa, cE, ba, bb int32
	var cF, bc, i, bd, j, be, bf, bg, ab, ac, z, A, ad, bh, ae, af int32
	var B, C, ag, bi, D, ah, E, F, ai, bj, aj, bk, k, n, l, t int32
	var cG, ak, G, H, al, bl, am, bm, bn, an, I, ao, J, bo, bp, bq int32
	var ap, aq, K, br, ar, bs, bt, as, o, q, cH, cI, bu, cJ, bv, cK int32
	var e, cL, bw, bx, cM, at, by, cN, au, bz, cO, av, bA, cP, aw, bB int32
	var cQ, ax, bC, cR, ay, bD, cS, az, bE, cT, aA, bF, cU, aB, bG, cV int32
	var bH, bI, bJ, cW, bK, f, cX, bL, bM, cY, aC, bN, cZ, aD, bO, c0 int32
	var aE, bP, c1, aF, bQ, c2, aG, bR, c3, aH, bS, c4, aI, bT, c5, aJ int32
	var bU, c6, aK, bV, c7, bW, bX, g, c8, bY, bZ, c9, aL, b0, da, aM int32
	var b1, db, aN, b2, dc, aO, b3, dd, aP, b4, de, aQ, b5, df, aR, b6 int32
	var dg, aS, b7, dh, aT, b8, di, b9, ca, cb, cc, dj, aU, dk, dl, dm int32
	var cd, aV, dn, do, dp, u, dq, dr, ce, ds, v, L, aW, cf, cg, N int32
	var x, ch, aX, O, dt, ci, cj, ck, cl, P, Q, du, dv, cm, dw, R int32
	var aY, dx, cn, co, aZ, cp, cq, S, T, dy, dz, cr, dA, a0, U, dB int32
	var cs, dC, dD, ct, cu, dE, dF, a1 int32
	var V, y int64
	_ = dn
	cv = m.G0
	W = cv - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l6
	m.StepsLeft = b - 1
	c = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto r
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	cx = m.G0
	d = cx - 96
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if w == a2 {
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)+160))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(w)+160)) = cy + a4
	if uint32(l5-a4) < 821 {
		goto t
	}
	a5 = 0
u:
	cz = *(*int32)(unsafe.Add(a, uint32(w)+160))
	*(*int32)(unsafe.Add(a, uint32(w)+160)) = cz - 1
	p = a5
v:
	if p == 0 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cA
	X = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	if uint32(X) < 11 {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587472
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = W + 16
	m.StepsLeft = b
	return a1
r:
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(cw)
	a1 = 0
	goto i
s:
	if uint32(l5-1) < 821 {
		goto x
	}
	a3 = 0
y:
	p = a3
	goto v
x:
	a3 = l5*12 + 25501600
	goto y
t:
	a5 = l5*12 + 25501600
	goto u
d:
	m.G0 = d + 96
	if u == 0 {
		goto z
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ce == ds {
		goto A
	}
	cs = ce
B:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dC+cs<<2))) = c
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dD + ct
	a1 = ct
	goto i
g:
	cc = 1
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if dj != 0 {
		u = cc
		goto d
	}
	m.StepsLeft = b - 1
	aU = Fn1061(m, 62)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l5
	dm = m.G0
	cd = 16
	aV = dm - cd
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = d
	m.StepsLeft = b - 1
	dn = Fn996(m, aU, 62, 8533005, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + cd
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	dp = do | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(dp)
	u = cc
	goto d
D:
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cb == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	u = 1
	goto d
E:
	g = d + 8
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+86)))
	if c8&1 == 0 {
		goto a
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	if bY == 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bZ != 0 {
		goto F
	}
	aL = bY
G:
	if uint32(aL) < 2 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b0 != 0 {
		goto H
	}
	aM = aL
I:
	if uint32(aM) < 3 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b1 != 0 {
		goto J
	}
	aN = aM
K:
	if uint32(aN) < 4 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if b2 != 0 {
		goto L
	}
	aO = aN
M:
	if uint32(aO) < 5 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if b3 != 0 {
		goto N
	}
	aP = aO
O:
	if uint32(aP) < 6 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if b4 != 0 {
		goto P
	}
	aQ = aP
Q:
	if uint32(aQ) < 7 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if b5 != 0 {
		goto R
	}
	aR = aQ
S:
	if uint32(aR) < 8 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if b6 != 0 {
		goto T
	}
	aS = aR
U:
	if uint32(aS) < 9 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if b7 != 0 {
		goto V
	}
	aT = aS
W:
	if uint32(aT) < 10 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if b8 != 0 {
		goto X
	}
	b9 = aT
Y:
	if 10 < uint32(b9) {
		goto Z
	}
a:
	u = r
	goto d
aa:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(cW)+73)) = uint8(bK)
	f = d + 8
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+86)))
	if cX&bK == 0 {
		goto b
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if bL == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bM != 0 {
		goto ab
	}
	aC = bL
ac:
	if uint32(aC) < 2 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bN != 0 {
		goto ad
	}
	aD = aC
ae:
	if uint32(aD) < 3 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bO != 0 {
		goto af
	}
	aE = aD
ag:
	if uint32(aE) < 4 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bP != 0 {
		goto ah
	}
	aF = aE
ai:
	if uint32(aF) < 5 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bQ != 0 {
		goto aj
	}
	aG = aF
ak:
	if uint32(aG) < 6 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bR != 0 {
		goto al
	}
	aH = aG
am:
	if uint32(aH) < 7 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bS != 0 {
		goto an
	}
	aI = aH
ao:
	if uint32(aI) < 8 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bT != 0 {
		goto ap
	}
	aJ = aI
aq:
	if uint32(aJ) < 9 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bU != 0 {
		goto ar
	}
	aK = aJ
as:
	if uint32(aK) < 10 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bV != 0 {
		goto at
	}
	bW = aK
au:
	if 10 < uint32(bW) {
		goto av
	}
b:
	u = r
	goto d
w:
	if X == 0 {
		goto D
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a6 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	a7 = Fn1018(m, a6)
	a = m.M
	b = m.StepsLeft
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+94)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(r)
	y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = r
	a8 = d + 8
	m.StepsLeft = b - 1
	cB = Fn6545(m, a8, l1, X, 1, l6)
	a = m.M
	b = m.StepsLeft
	if cB == r {
		goto E
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+92)))
	if uint32(a9*3) <= uint32(a7) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593579
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Y = Fn1061(m, cC+(a7+a9*-3)+1)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto aa
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = Y
	s = cD
	Z = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aa != 123 {
		goto ax
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	ba = cE - 48
	bb = ba & 255
	if 9 < uint32(bb) {
		goto m
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+92)))
	if uint32(cF) <= uint32(bb) {
		goto ay
	}
	bc = ba << 2 & 1020
	i = *(*int32)(unsafe.Add(a, uint32(a8|4+bc)))
	bd = bc + (d + 52)
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	if (h^i)&3 != 0 {
		goto az
	}
	be = 0
	bf = base.B2i32(j != be)
	if i&3 == be {
		goto aA
	}
	if j == 0 {
		goto aB
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bg)
	if bg == 0 {
		goto aC
	}
	ab = 1
	ac = h + ab
	z = j - ab
	A = 0
	ad = i + ab
	if base.B2i32(ad&3 == A)|base.B2i32(z == A) == A {
		goto aD
	}
	k = z
	n = ad
	l = ac
	t = base.B2i32(z != A)
f:
	if t == 0 {
		as = l
		goto n
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if cG == 0 {
		goto aE
	}
	if uint32(k) < 4 {
		I = k
		ao = n
		J = l
		goto o
	}
	ak = k
	G = n
	H = l
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	bl = -2139062144
	if (16843008-al|al)&bl != bl {
		bo = ak
		bp = G
		bq = H
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al
	am = 4
	bm = H + am
	bn = G + am
	an = ak - am
	if 3 < uint32(an) {
		ak = an
		G = bn
		H = bm
		goto aF
	}
	I = an
	ao = bn
	J = bm
o:
	if I == 0 {
		as = J
		goto n
	}
	bo = I
	bp = ao
	bq = J
aG:
	ap = bo
	aq = bp
	K = bq
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(br)
	if br == 0 {
		goto aI
	}
	ar = 1
	bs = K + ar
	bt = ap - ar
	if bt != 0 {
		ap = bt
		aq = aq + ar
		K = bs
		goto aH
	}
	as = bs
n:
	o = 0
	q = as
e:
	if o != 0 {
		goto aJ
	}
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(bd)))
	h = h + cH
	s = s + 3
	Z = Z + 1
	goto l
m:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aa)
	bJ = 1
	h = h + bJ
	s = s + bJ
	goto l
aL:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615782
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8615831
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+92)))
	if Z != cI {
		goto aL
	}
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	bv = 1
	cK = cJ | bv
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(cK)
	e = d + 8
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+86)))
	if cL&bv == bu {
		goto c
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	if bw == 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bx != 0 {
		goto aN
	}
	at = bw
aO:
	if uint32(at) < 2 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if by != 0 {
		goto aP
	}
	au = at
aQ:
	if uint32(au) < 3 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bz != 0 {
		goto aR
	}
	av = au
aS:
	if uint32(av) < 4 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bA != 0 {
		goto aT
	}
	aw = av
aU:
	if uint32(aw) < 5 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bB != 0 {
		goto aV
	}
	ax = aw
aW:
	if uint32(ax) < 6 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bC != 0 {
		goto aX
	}
	ay = ax
aY:
	if uint32(ay) < 7 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bD != 0 {
		goto aZ
	}
	az = ay
a0:
	if uint32(az) < 8 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bE != 0 {
		goto a1
	}
	aA = az
a2:
	if uint32(aA) < 9 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bF != 0 {
		goto a3
	}
	aB = aA
a4:
	if uint32(aB) < 10 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bG != 0 {
		goto a5
	}
	bH = aB
a6:
	if 10 < uint32(bH) {
		goto a7
	}
c:
	goto g
ax:
	if aa == 0 {
		goto aM
	}
	goto m
az:
	I = j
	ao = i
	J = h
	goto o
aA:
	k = j
	n = i
	l = h
	t = bf
	goto f
aB:
	k = j
	n = i
	l = h
	t = bf
	goto f
aC:
	o = j
	q = h
	goto e
aD:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bh)
	if bh == 0 {
		o = z
		q = ac
		goto e
	}
	ae = 2
	af = h + ae
	B = j - ae
	C = 0
	ag = i + ae
	if base.B2i32(ag&3 == C)|base.B2i32(B == C) != C {
		k = B
		n = ag
		l = af
		t = base.B2i32(B != C)
		goto f
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bi)
	if bi == 0 {
		o = B
		q = af
		goto e
	}
	D = 3
	ah = h + D
	E = j - D
	F = 0
	ai = i + D
	if base.B2i32(ai&D == F)|base.B2i32(E == F) != F {
		k = E
		n = ai
		l = ah
		t = base.B2i32(E != F)
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bj)
	if bj == 0 {
		o = E
		q = ah
		goto e
	}
	aj = 4
	bk = j - aj
	k = bk
	n = i + aj
	l = h + aj
	t = base.B2i32(bk != 0)
	goto f
aE:
	o = k
	q = l
	goto e
aI:
	o = ap
	q = K
	goto e
aJ:
	base.MemoryFill(m, q, int32(0), o)
	goto aK
a7:
	bI = 10
	m.StepsLeft = b - 1
	Fn10874(m, bI, bI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn1062(m, bx)
	a = m.M
	b = m.StepsLeft
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	at = cM
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	au = cN
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	av = cO
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	aw = cP
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	ax = cQ
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1062(m, bC)
	a = m.M
	b = m.StepsLeft
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	ay = cR
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	az = cS
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	aA = cT
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	aB = cU
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	bH = cV
	goto a6
av:
	bX = 10
	m.StepsLeft = b - 1
	Fn10874(m, bX, bX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aC = cY
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aD = cZ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aE = c0
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aF = c1
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aG = c2
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aH = c3
	goto am
an:
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aI = c4
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aJ = c5
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1062(m, bU)
	a = m.M
	b = m.StepsLeft
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	aK = c6
	goto as
at:
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	bW = c7
	goto au
Z:
	ca = 10
	m.StepsLeft = b - 1
	Fn10874(m, ca, ca)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	aL = c9
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
	da = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	aM = da
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
	db = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	aN = db
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, b2)
	a = m.M
	b = m.StepsLeft
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	aO = dc
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	aP = dd
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	de = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	aQ = de
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
	df = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	aR = df
	goto S
T:
	m.StepsLeft = b - 1
	Fn1062(m, b6)
	a = m.M
	b = m.StepsLeft
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	aS = dg
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, b7)
	a = m.M
	b = m.StepsLeft
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	aT = dh
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
	di = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	b9 = di
	goto Y
C:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(dk)+73)) = uint8(dl)
	u = 0
	goto d
h:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = 0
	goto i
z:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if dq&1 == 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
	goto h
a8:
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(cu)
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if dE&cu == 0 {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
	goto h
A:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == l0+12 {
		N = 2
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 0 {
		N = 1
		goto p
	}
	if 268435455 < uint32(L) {
		goto a9
	}
	aW = 1
	cf = 3
	cg = L << (uint(cf) % 32)
	N = L<<(uint(aW)%32) | base.B2i32(uint32(cf) < uint32(aW<<(uint(0-base.I32_clz(cg-aW))%32)-cg))
p:
	m.StepsLeft = b - 1
	x = Fn1061(m, N<<2)
	a = m.M
	b = m.StepsLeft
	if l0+12 == v {
		goto ba
	}
	if x == 0 {
		goto bb
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dw == 0 {
		a0 = v
		goto q
	}
	R = v
	aY = x
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = dx
	cn = 4
	co = R + cn
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cq = aZ + cp<<2
	if uint32(co) < uint32(cq) {
		R = co
		aY = aY + cn
		goto bc
	}
	if cp == 0 {
		goto bd
	}
	S = aZ
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	if T != 0 {
		goto bf
	}
bg:
	cr = S + 4
	if uint32(cr) < uint32(cq) {
		S = cr
		goto be
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = dA
q:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	U = 1
k:
	if U == 0 {
		goto a8
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cs = dB
	goto B
a9:
	U = 0
	goto k
ba:
	if x == 0 {
		goto bh
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ch == 0 {
		goto j
	}
	aX = x
	O = v
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int32)(unsafe.Add(a, uint32(aX))) = dt
	ci = 4
	cj = O + ci
	if uint32(cj) < uint32(v+ch<<2) {
		aX = aX + ci
		O = cj
		goto bi
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ck == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = cl
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	if Q != 0 {
		goto bk
	}
bl:
	cm = P + 4
	if uint32(cm) < uint32(cl+ck<<2) {
		P = cm
		goto bj
	}
	goto j
bh:
	U = 0
	goto k
bk:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+28)))
	if du&1 != 0 {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto bl
bm:
	dv = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	Fn1062(m, dv)
	a = m.M
	b = m.StepsLeft
	goto bn
bb:
	U = 0
	goto k
bd:
	a0 = aZ
	goto q
bf:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(T)+28)))
	if dy&1 != 0 {
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto bg
bo:
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
	goto bp
}
func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ar, p, as, t, u, E, at, au, v, F, G, w, x, av, aw, ax int32
	var ay, az, y, aA, aB, aC, aD, H, e, d, I, j, aE, aF, J, aG int32
	var aH, aI, aJ, f, K, q, aK, aL, L, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, l, N, O, P, z, aV, Q, aW, n, R, S, aX, aY, aZ int32
	var T, a0, a1, U, a2, V, r int32
	var g, A, o, k, B, C, D, W, X, Y, b, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, ai, aj, ak, al, am, s, an int64
	var a3, h, ao, i, ap, aq float64
	ar = m.G0
	p = ar - 16
	m.G0 = p
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t != 0 {
		goto k
	}
	u = 8637704
l:
	g = *(*int64)(unsafe.Add(a, uint32(u)))
	if g&-2147483648 == -541165879296 {
		goto m
	}
	A = g & -4294967296
	if A == -523986010112 {
		v = t
		o = 0
		goto e
	}
	if A == -541165879296 {
		i = base.F64_convert_i32_s(base.I32_wrap_i64(g))
		goto c
	}
	if uint64(g) < 18446743528248705024 {
		goto n
	}
	if A != -489626271744 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g))))
	if E&2048 == 0 {
		goto i
	}
	i = base.F64_convert_i32_u(int32(uint32(E) >> 16))
c:
	if base.F64_lt(i, float64(0))|base.F64_ge(i, float64(9.007199254740992e+15)) == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	c = m.StepsLeft
p:
	r = 0
f:
	m.G0 = p + 16
	m.StepsLeft = c
	return r
e:
	F = 0
	if uint32(v) < 2 {
		e = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(G)+8))
	B = k & -4294967296
	if B != -541165879296 {
		goto q
	}
	e = base.B2i32(base.I32_wrap_i64(k) != 0)
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if I != 0 {
		n = I
		goto d
	}
	j = 0
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE-16))))
	if aF&8 != 0 {
		f = j
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if W&-4294967296 == -515396075520 {
		f = j
		goto a
	}
	J = base.I32_wrap_i64(W)
	if J == 0 {
		f = j
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(J+40)))
	if base.B2i32(X&8 == 0) == 0 {
		goto r
	}
	if X&16 == 0 {
		f = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if aG != 0 {
		f = j
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if aH != 0 {
		f = j
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if aI != 0 {
		f = 1
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	f = base.B2i32(aJ != 0)
a:
	K = f
s:
	if K != 0 {
		goto t
	}
	q = 0
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK-16))))
	if aL&8 == q {
		n = q
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(L)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != 25489056 {
		n = q
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if aP == 0 {
		n = q
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L+16)))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	aS = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	if base.B2i32(uint32(l) < 25493792)|base.B2i32(25494656 <= uint32(l)) != 0 {
		goto u
	}
	N = 25494368
	if uint32(l) < uint32(N) {
		goto v
	}
	O = N
w:
	if uint32(l) < 25494080 {
		goto x
	}
	P = O
y:
	z = base.I32_div_s(l-P, int32(24))
	if base.B2i32(14 < uint32(z))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(z)%32))&1 == 0) != 0 {
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[2])))
	Q = aV
A:
	aW = base.I32_div_u_s(aR-aS, Q)
	n = aW
d:
	Y = o + 8
	if base.B2i32(uint64(o) <= uint64(Y))&base.B2i32(uint64(Y) <= uint64(base.I64_extend_i32_u(n))) == 0 {
		goto B
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(S+40)))
	b = *(*int64)(unsafe.Add(a, uint32(aX+base.I32_wrap_i64(o))))
	aY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY-16))))
	if aZ&8 != 0 {
		goto C
	}
	if e != 0 {
		s = b
		goto g
	}
	ag = 56
	ah = 65280
	ai = 40
	aj = 16711680
	ak = 24
	al = 4278190080
	am = 8
	s = b<<(uint(ag)%64) | b&ah<<(uint(ai)%64) | (b&aj<<(uint(ak)%64) | b&al<<(uint(am)%64)) | (int64(uint64(b)>>(uint(am)%64))&al | int64(uint64(b)>>(uint(ak)%64))&aj | (int64(uint64(b)>>(uint(ai)%64))&ah | int64(uint64(b)>>(uint(ag)%64))))
g:
	*(*int64)(unsafe.Add(a, uint32(l3))) = s
	r = 1
	goto f
k:
	u = as
	goto l
m:
	v = t
	o = g & 2147483647
	goto e
o:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = au
	o = base.I64_trunc_sat_f64_u(i)
	goto e
n:
	h = base.F64_reinterpret_i64(g)
D:
	if base.F64_eq(h, float64(0)) != 0 {
		i = float64(0)
		goto c
	}
	if base.F64_eq(h, h) != 0 {
		goto E
	}
	ao = float64(0)
F:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(h)&9223372036854775807) {
		i = ao
		goto c
	}
	i = base.F64_add(base.F64_trunc(h), float64(0))
	goto c
i:
	m.StepsLeft = c - 1
	at = Fn1672(m, l0, u, p+8)
	a = m.M
	c = m.StepsLeft
	if at == 0 {
		goto p
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(p)+8))
	h = a3
	goto D
E:
	ao = h
	goto F
G:
	if k&-17179869184 == -532575944704 {
		e = F
		goto b
	}
	if uint64(k) <= 18446743528248705023 {
		goto H
	}
	if B == -485331304448 {
		e = 1
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(G+8)))
	D = C & -4294967296
	if D != -493921239040 {
		goto I
	}
J:
	aD = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C))+4))
	H = base.B2i32(aD != 0)
K:
	e = H
	goto b
q:
	if B != -515396075520 {
		goto G
	}
	e = base.B2i32(base.I32_wrap_i64(k) != 0)
	goto b
H:
	ap = base.F64_reinterpret_i64(k)
	aq = float64(0)
	e = base.F64_gt(ap, aq) | base.F64_lt(ap, aq)
	goto b
L:
	w = base.I32_wrap_i64(C)
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if av&48 != 0 {
		y = x
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax != 25437567 {
		y = x
		goto j
	}
	m.StepsLeft = c - 1
	ay = Fn5119(m, w)
	a = m.M
	c = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	y = az
j:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	H = base.B2i32(aC&64 == 0)
	goto K
I:
	if D == -489626271744 {
		goto J
	}
	if D == -498216206336 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0-16))))
	if a1&8 != 0 {
		goto h
	}
	an = *(*int64)(unsafe.Add(a, uint32(T+16)))
	if an&-4294967296 == -515396075520 {
		goto h
	}
	U = base.I32_wrap_i64(an)
	if U == 0 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(U+40))))
	if a2&8 != 0 {
		V = 602
		goto M
	}
h:
	V = 605
M:
	m.StepsLeft = c - 1
	Fn1069(m, l0, V, 0)
	a = m.M
	c = m.StepsLeft
	r = 0
	goto f
r:
	K = 1
	goto s
z:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Q = 1
	goto A
v:
	O = 25494080
	goto w
x:
	P = 25493792
	goto y
B:
	R = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 26, R, 1)
	a = m.M
	c = m.StepsLeft
	r = R
	goto f
C:
	if e != 0 {
		s = b
		goto g
	}
	Z = 56
	aa = 65280
	ab = 40
	ac = 16711680
	ad = 24
	ae = 4278190080
	af = 8
	s = b<<(uint(Z)%64) | b&aa<<(uint(ab)%64) | (b&ac<<(uint(ad)%64) | b&ae<<(uint(af)%64)) | (int64(uint64(b)>>(uint(af)%64))&ae | int64(uint64(b)>>(uint(ad)%64))&ac | (int64(uint64(b)>>(uint(ab)%64))&aa | int64(uint64(b)>>(uint(Z)%64))))
	goto g
}
func Fn1287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, f, ar, as, at, au, u, v, w, H, av, aw, ax, r, x, y int32
	var I, ay, az, J, K, L, z, A, aA, aB, aC, aD, aE, B, aF, aG int32
	var aH, aI, N, g, c, O, k, aJ, aK, P, aL, aM, aN, aO, e, Q int32
	var s, aP, aQ, R, aR, aS, aT, aU, aV, aW, aX, aY, aZ, o, S, T int32
	var U, C, a0, V, a1, p, W, a2, a3, X, a4, a5, Y, a6, Z, l int32
	var h, D, q, t, n, E, F, G, aa, ab, ac, d, ad, ae, af, ag int64
	var ah, ai, aj, ak, al int64
	var a7, i, am, j, an, ao, ap float64
	aq = m.G0
	f = aq - 16
	m.G0 = f
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 25358440 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v != 0 {
		goto k
	}
	w = 8637704
l:
	h = *(*int64)(unsafe.Add(a, uint32(w)))
	if h&-2147483648 == -541165879296 {
		goto m
	}
	D = h & -4294967296
	if D == -523986010112 {
		r = v
		x = u
		q = 0
		goto f
	}
	if D == -541165879296 {
		j = base.F64_convert_i32_s(base.I32_wrap_i64(h))
		goto d
	}
	if uint64(h) < 18446743528248705024 {
		goto n
	}
	if D != -489626271744 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h))))
	if H&2048 == 0 {
		goto h
	}
	j = base.F64_convert_i32_u(int32(uint32(H) >> 16))
d:
	if base.F64_lt(j, float64(0))|base.F64_ge(j, float64(9.007199254740992e+15)) == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
p:
	l = 0
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return l
j:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, 0, 1)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
f:
	if uint32(r) <= 1 {
		goto q
	}
	y = x + 8
r:
	t = *(*int64)(unsafe.Add(a, uint32(y)))
	if uint64(t) <= 18446743536838639615 {
		goto s
	}
	I = 0
	m.StepsLeft = b - 1
	ay = Fn1672(m, l0, y, f+8)
	a = m.M
	b = m.StepsLeft
	if ay == I {
		l = I
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = az
t:
	K = 0
	if uint32(J) < 3 {
		g = K
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(L)+16))
	E = n & -4294967296
	if E != -541165879296 {
		goto u
	}
	g = base.B2i32(base.I32_wrap_i64(n) != 0)
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if O != 0 {
		p = O
		goto e
	}
	k = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ-16))))
	if aK&8 != 0 {
		e = k
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if aa&-4294967296 == -515396075520 {
		e = k
		goto a
	}
	P = base.I32_wrap_i64(aa)
	if P == 0 {
		e = k
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(P+40)))
	if base.B2i32(ab&8 == 0) == 0 {
		goto v
	}
	if ab&16 == 0 {
		e = k
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aL != 0 {
		e = k
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aM != 0 {
		e = k
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aN != 0 {
		e = 1
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	e = base.B2i32(aO != 0)
a:
	Q = e
w:
	if Q != 0 {
		goto x
	}
	s = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP-16))))
	if aQ&8 == s {
		p = s
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 25489056 {
		p = s
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aU == 0 {
		p = s
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(R+16)))
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV)+8))))
	aX = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	o = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if base.B2i32(uint32(o) < 25493792)|base.B2i32(25494656 <= uint32(o)) != 0 {
		goto y
	}
	S = 25494368
	if uint32(o) < uint32(S) {
		goto z
	}
	T = S
A:
	if uint32(o) < 25494080 {
		goto B
	}
	U = T
C:
	C = base.I32_div_s(o-U, int32(24))
	if base.B2i32(14 < uint32(C))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(C)%32))&1 == 0) != 0 {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[2])))
	V = a0
E:
	a1 = base.I32_div_u_s(aW-aX, V)
	p = a1
e:
	ac = q + 8
	if base.B2i32(uint64(q) <= uint64(ac))&base.B2i32(uint64(ac) <= uint64(base.I64_extend_i32_u(p))) == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+40)))
	d = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ad = 56
	ae = 65280
	af = 40
	ag = 16711680
	ah = 24
	ai = 4278190080
	aj = 8
	if g != 0 {
		goto G
	}
	ak = d<<(uint(ad)%64) | d&ae<<(uint(af)%64) | (d&ag<<(uint(ah)%64) | d&ai<<(uint(aj)%64)) | (int64(uint64(d)>>(uint(aj)%64))&ai | int64(uint64(d)>>(uint(ah)%64))&ag | (int64(uint64(d)>>(uint(af)%64))&ae | int64(uint64(d)>>(uint(ad)%64))))
H:
	*(*int64)(unsafe.Add(a, uint32(a3+base.I32_wrap_i64(q)))) = ak
	l = 1
	goto c
k:
	w = u
	goto l
m:
	r = v
	x = u
	q = h & 2147483647
	goto f
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = ax
	x = aw
	q = base.I64_trunc_sat_f64_u(j)
	goto f
n:
	i = base.F64_reinterpret_i64(h)
I:
	if base.F64_eq(i, float64(0)) != 0 {
		j = float64(0)
		goto d
	}
	if base.F64_eq(i, i) != 0 {
		goto J
	}
	am = float64(0)
K:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(i)&9223372036854775807) {
		j = am
		goto d
	}
	j = base.F64_add(base.F64_trunc(i), float64(0))
	goto d
h:
	m.StepsLeft = b - 1
	av = Fn1672(m, l0, w, f+8)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto p
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	i = a7
	goto I
J:
	am = i
	goto K
q:
	y = 8637704
	goto r
s:
	if uint64(t) < 18446743528248705024 {
		goto L
	}
	an = base.F64_convert_i32_s(base.I32_wrap_i64(t))
M:
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = an
	J = r
	goto t
L:
	an = base.F64_reinterpret_i64(t)
	goto M
N:
	if n&-17179869184 == -532575944704 {
		g = K
		goto b
	}
	if uint64(n) <= 18446743528248705023 {
		goto O
	}
	if E == -485331304448 {
		g = 1
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(L+16)))
	G = F & -4294967296
	if G != -493921239040 {
		goto P
	}
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F))+4))
	N = base.B2i32(aI != 0)
R:
	g = N
	goto b
u:
	if E != -515396075520 {
		goto N
	}
	g = base.B2i32(base.I32_wrap_i64(n) != 0)
	goto b
O:
	ao = base.F64_reinterpret_i64(n)
	ap = float64(0)
	g = base.F64_gt(ao, ap) | base.F64_lt(ao, ap)
	goto b
S:
	z = base.I32_wrap_i64(F)
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if aA&48 != 0 {
		B = A
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if aC != 25437567 {
		B = A
		goto i
	}
	m.StepsLeft = b - 1
	aD = Fn5119(m, z)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	B = aE
i:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	N = base.B2i32(aH&64 == 0)
	goto R
P:
	if G == -489626271744 {
		goto Q
	}
	if G == -498216206336 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
x:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4-16))))
	if a5&8 != 0 {
		goto g
	}
	al = *(*int64)(unsafe.Add(a, uint32(X+16)))
	if al&-4294967296 == -515396075520 {
		goto g
	}
	Y = base.I32_wrap_i64(al)
	if Y == 0 {
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y+40))))
	if a6&8 != 0 {
		Z = 602
		goto T
	}
g:
	Z = 605
T:
	m.StepsLeft = b - 1
	Fn1069(m, l0, Z, 0)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto c
v:
	Q = 1
	goto w
D:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
y:
	V = 1
	goto E
z:
	T = 25494080
	goto A
B:
	U = 25493792
	goto C
F:
	W = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 26, W, 1)
	a = m.M
	b = m.StepsLeft
	l = W
	goto c
G:
	ak = d
	goto H
}
func Fn1633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, T, h, a0, U, V, W, a1, a2, w, x, a3, X, a4, a5, a6 int32
	var Y, Z, aa, ab, B, e, a7, ac, C, ad, ae, q, af, a8, d, r int32
	var a9, ag, D, y, ah, ba, ai, bb, E, bc, s, aj, ak, F, al, bd int32
	var be, am, bf, bg, bh, bi, i, bj, an, G, ao, bk, ap, bl, aq, H int32
	var ar, bm, bn, as, at, bo, z, I, au, bp, J, bq, c, K, br, bs int32
	var bt, av, A, o, bu, aw, ax, bv, ay, az, bw, aA, aB, aC, bx, by int32
	var bz, bA, n, t, bB, bC, aD, bD, bE, bF, aE, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, u, aF, aG, v, aH, L, j, aI, aJ, aK, N, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, f, aT, O, aU, P, aV, aW, aX, bP int32
	var bQ, bR, g, Q, bS, bT, bU, aY, bV, bW, bX, bY, bZ, b0, R, S int32
	var aZ, k, l int64
	_ = a7
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = int32(uint32(T)>>6) & 31
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	U = *(*int32)(unsafe.Add(a, uint32(a0)))
	V = 1023
	W = int32(uint32(T)>>11) & V
	if W == V {
		goto m
	}
	e = W
n:
	a7 = base.B2i32(uint32(e) <= uint32(h))
	if uint32(e) <= uint32(h) {
		q = 0
		goto g
	}
	ac = e - h
	if base.B2i32(U == 25358736)|base.B2i32(7 <= uint32(ac)) == 0 {
		q = 6
		goto g
	}
	C = 16
	ad = ac<<3 + C
	if uint32(ad) <= uint32(C) {
		goto o
	}
	ae = ad
p:
	q = int32(uint32(int32(1)<<(uint(0-base.I32_clz(ae-1))%32))>>3) - 2
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1311)))
	if uint32(l2) < uint32(a8) {
		goto q
	}
	m.StepsLeft = b - 1
	bq = Fn3396(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = bq
d:
	K = 0
	if c == K {
		S = K
		goto h
	}
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	bs = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(br))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516576
	if q == bs {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	av = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	A = q<<3 + 16
	if base.B2i32(av == 0)|base.B2i32(1024 < uint32(A)) != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = aw + A
	if uint32(bu) < uint32(ax) {
		goto s
	}
	aA = aw
	aB = ax
t:
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	u = aA
u:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + 16
	aF = 1
v:
	if aF == 0 {
		S = K
		goto h
	}
w:
	if e == 0 {
		goto f
	}
	if h == 0 {
		goto i
	}
	aG = c + 16
	if uint32(e) < uint32(h) {
		goto x
	}
	v = h
y:
	aH = v & 7
	if 8 <= uint32(v) {
		goto z
	}
	aJ = 0
A:
	aK = 3
	N = aG + aJ<<(uint(aK)%32)
	aL = aH << (uint(aK) % 32)
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(N))) = -523986010112
	aM = 8
	aN = aL - aM
	if aN != 0 {
		N = N + aM
		aL = aN
		goto B
	}
i:
	if uint32(e) <= uint32(h) {
		goto f
	}
	aO = e - h
	aP = aO & 7
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = 0
	if uint32(h-e) <= 4294967288 {
		goto C
	}
	aU = aR
D:
	P = aQ + aU<<3
	aV = aP
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = -523986010112
	aW = aV - 1
	if aW != 0 {
		P = P + 8
		aV = aW
		goto E
	}
f:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(aX)+796))
	if bP == 0 {
		goto F
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if bQ&2 != 0 {
		goto G
	}
	bR = m.G0
	g = bR - 16
	m.G0 = g
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1304)))
	if bS != 0 {
		R = c
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bT == 4 {
		R = c
		goto j
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+1304)) = uint8(bU)
	aY = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + aY
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5501(m, bW, l0, g+aY)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+1304)) = uint8(b0)
	R = bX
j:
	m.G0 = g + 16
	S = R
h:
	m.StepsLeft = b
	return S
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(a2+5))))
	x = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if x == 0 {
		B = w
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	X = a3&15 - 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a4&8 != 0 {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x+X<<2)+44))
	Y = a6
I:
	Z = int32(uint32(Y) >> 8)
	if Z == 16777215 {
		B = w
		goto k
	}
	aa = Z + 1
	if uint32(w) < uint32(aa) {
		goto J
	}
	ab = w
K:
	B = ab
k:
	e = B
	goto n
H:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(x+X<<1)+36)))
	Y = a5
	goto I
J:
	ab = aa
	goto K
o:
	ae = C
	goto p
q:
	if l4 != 0 {
		goto L
	}
	d = af + 1400
M:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	D = ag + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[3]))))
	ah = D + y
	if uint32(ah) <= uint32(a9) {
		goto N
	}
	E = 0
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aj = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if aj == 99 {
		goto O
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, bg+832, aj)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bc+bh))))
	if bi != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	G = an + 8
	ao = G + y
	if uint32(ao) <= uint32(bj) {
		goto P
	}
	m.StepsLeft = b - 1
	bl = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if bl != 99 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	H = aq + 8
	ar = y + H
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(bm) < uint32(ar) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	*(*int32)(unsafe.Add(a, uint32(aq))) = E | d
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = bn + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	if as != 200 {
		z = H
		goto b
	}
	at = H
Q:
	I = i
	au = at
R:
	bp = *(*int32)(unsafe.Add(a, uint32(I)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(I)+156)) = d
	J = au
l:
	c = J
	goto d
L:
	d = l4
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = ba + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	if ai != 200 {
		c = D
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = d
	c = D
	goto d
b:
	J = z
	goto l
O:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	F = ak + 8
	al = F + y
	bd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(bd) < uint32(al) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	*(*int32)(unsafe.Add(a, uint32(ak))) = E | d
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = be + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am
	if am != 200 {
		z = F
		goto b
	}
	I = s
	au = F
	goto R
S:
	J = 0
	goto l
a:
	m.StepsLeft = b - 1
	bo = Fn3396(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	z = bo
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	*(*int32)(unsafe.Add(a, uint32(an))) = E | d
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = bk + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	if ap == 200 {
		at = G
		goto Q
	}
	z = G
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25516624
	goto w
e:
	m.StepsLeft = b - 1
	aC = Fn3406(m, bt+996, A, base.B2i32(av != 0))
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		u = aC
		goto u
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(by+56)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+876))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto c
	}
	t = n & -1048576
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if bB == 0 {
		goto T
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n-8)))
	aD = bC & -4
U:
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)+8))))
	if bE == 0 {
		goto c
	}
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bF)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if bG == 1 {
		goto V
	}
W:
	bL = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, bL, n, bN)
	a = m.M
	b = m.StepsLeft
c:
	bO = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(bA))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25516624
	aF = bO
	goto v
s:
	m.StepsLeft = b - 1
	bv = Fn3680(m, o)
	a = m.M
	b = m.StepsLeft
	if bv != 99 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	az = ay + A
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(bw) < uint32(az) {
		goto e
	}
	aA = ay
	aB = az
	goto t
T:
	aD = t + 32
	goto U
V:
	bH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+68))
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+172)))
	if bI != bK {
		goto c
	}
	goto W
x:
	v = e
	goto y
z:
	L = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = aG + L
	k = -523986010112
	*(*int64)(unsafe.Add(a, uint32(j))) = k
	*(*int64)(unsafe.Add(a, uint32(j+56))) = k
	*(*int64)(unsafe.Add(a, uint32(j+48))) = k
	*(*int64)(unsafe.Add(a, uint32(j+40))) = k
	*(*int64)(unsafe.Add(a, uint32(j+32))) = k
	*(*int64)(unsafe.Add(a, uint32(j+24))) = k
	*(*int64)(unsafe.Add(a, uint32(j+16))) = k
	*(*int64)(unsafe.Add(a, uint32(j+8))) = k
	aI = L - -64
	if v<<3&-64 != aI {
		L = aI
		goto X
	}
	if aH == 0 {
		goto i
	}
	aJ = v & -8
	goto A
C:
	aS = aR
	f = aQ
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	*(*int64)(unsafe.Add(a, uint32(f+56))) = l
	*(*int64)(unsafe.Add(a, uint32(f+48))) = l
	*(*int64)(unsafe.Add(a, uint32(f+40))) = l
	*(*int64)(unsafe.Add(a, uint32(f+32))) = l
	*(*int64)(unsafe.Add(a, uint32(f+24))) = l
	*(*int64)(unsafe.Add(a, uint32(f+16))) = l
	aT = 8
	*(*int64)(unsafe.Add(a, uint32(f+aT))) = l
	O = aS + aT
	if aO&-8 != O {
		aS = O
		f = f - -64
		goto Y
	}
	if aP == 0 {
		goto f
	}
	aU = O
	goto D
F:
	m.StepsLeft = b
	return c
G:
	*(*int32)(unsafe.Add(a, uint32(aX)+248)) = c
	m.StepsLeft = b
	return c
}
func Fn1766(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aP, c, P, Q, d, R, v, S, T, U, j, V, W, w, aQ int32
	var aR, X, x, Y, y, z, Z, aa, aS, A, i, B, ab, k, ac, ad int32
	var C, aT, ae, l, n, aU, o, af, aV, aW, ag, ah, ai, aj, ak, p int32
	var al, am, an, ao, D, ap, aq, E, ar, F, G, as, aX, at, aY, aZ int32
	var au, av, a0, a1, H, aw, ax, ay, a2, az, aA, aB, aC, aD, q, aE int32
	var aF, aG, aH, I, aI, aJ, J, aK, K, L, aL, a3, aM, e, f, g int32
	var aN, a4, h int32
	var aO, a5, a6, a7, N, O, a8, a9, r, s, ba, t int64
	u = 0
	aP = m.G0
	c = aP - 16
	m.G0 = c
	P = -2
	Q = l1 * -1640531527
	if uint32(Q) <= 1 {
		goto i
	}
	d = Q & P
j:
	R = l0 + 144
	v = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if v != 0 {
		goto k
	}
	if d != 0 {
		af = u
		goto d
	}
	h = u
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
i:
	d = P
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	aN = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = a4 + aN
	h = aN
	goto b
l:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if aY == 1 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	H = 32 - a1
	if uint32(av+a0) < uint32(int32(uint32(int32(3)<<(uint(H)%32))>>2)) {
		e = n
		f = l
		g = d
		goto a
	}
	aw = 2
	ax = int32(1) << (uint(H) % 32)
	if uint32(av) < uint32(int32(uint32(ax)>>(uint(aw)%32))) {
		goto n
	}
	ay = ax
o:
	m.StepsLeft = b - 1
	a2 = Fn1760(m, R, ay)
	a = m.M
	b = m.StepsLeft
	if a2 == 2 {
		h = o
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	aA = 32 - az
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aC = int32(uint32(d) >> (uint(az) % 32))
	aD = 2
	q = aB + aC<<(uint(aD)%32)
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aE) < uint32(aD) {
		goto p
	}
	aG = -1
	aH = aC
	I = 1
	aI = q
	aJ = aE
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ | J
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	K = (aH + I) & int32(int64(aG<<(uint(aA)%32))^int64(aG))
	L = aK + K<<2
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(J) < uint32(aL) {
		aH = K
		I = I + J
		aI = L
		aJ = aL
		goto q
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	aM = 2
	e = aK + int32(1)<<(uint(32-a3)%32)<<(uint(aM)%32) + K<<(uint(aM)%32)
	f = L
	g = d
	goto a
d:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	m.StepsLeft = b - 1
	aW = Fn1760(m, R, int32(1)<<(uint(32-aV)%32))
	a = m.M
	b = m.StepsLeft
	if aW == 2 {
		h = af
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	ah = 32 - ag
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aj = int32(uint32(d) >> (uint(ag) % 32))
	ak = 2
	p = ai + aj<<(uint(ak)%32)
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(al) < uint32(ak) {
		goto r
	}
	an = -1
	ao = aj
	D = 1
	ap = p
	aq = al
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq | E
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	F = (ao + D) & int32(int64(an<<(uint(ah)%32))^int64(an))
	G = ar + F<<2
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(E) < uint32(as) {
		ao = F
		D = D + E
		ap = G
		aq = as
		goto s
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	at = 2
	e = ar + int32(1)<<(uint(32-aX)%32)<<(uint(at)%32) + F<<(uint(at)%32)
	f = G
	g = d
	goto a
c:
	l = base.I32_wrap_i64(int64(uint64(t) >> 32))
	n = base.I32_wrap_i64(t)
	if n == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aU) <= 1 {
		goto e
	}
	h = 2
	goto b
k:
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	S = base.I32_wrap_i64(aO) & 255
	T = int32(uint32(d) >> (uint(S) % 32))
	U = 2
	j = v + T<<(uint(U)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	V = 32 - S
	W = j + int32(1)<<(uint(V)%32)<<(uint(U)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		goto t
	}
	if w&-2 != d {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if l1 != aQ {
		goto f
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	t = a6
	goto c
t:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	t = a5
	goto c
f:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aR)
	X = -1
	a7 = *(*int64)(unsafe.Add(a, uint32(c)))
	x = w
	Y = j
	y = 1
	z = v
	Z = T
	aa = u
	N = aO
	O = a7
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa != 0 {
		A = c
		i = z
		r = N
		s = O
		B = 1
		goto g
	}
	if x == 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = x | 1
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	A = c + 8
	i = aS
	r = a9
	s = O
	B = 0
g:
	ab = (y + Z) & int32(int64(X<<(uint(V)%32))^int64(X))
	k = i + ab<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if i != 0 {
		goto w
	}
	ac = 0
x:
	ad = k + ac<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C != 0 {
		goto y
	}
	ae = A
z:
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	ba = *(*int64)(unsafe.Add(a, uint32(ae)))
	t = ba
	goto c
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	A = c
	i = z
	r = N
	s = a8
	B = 1
	goto g
w:
	ac = int32(1) << (uint(32-base.I32_wrap_i64(r)&255) % 32)
	goto x
h:
	x = C
	Y = k
	y = y + 1
	z = i
	Z = ab
	aa = B
	N = r
	O = s
	goto u
y:
	if C&-2 != d {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if l1 != aT {
		goto h
	}
	ae = c + 8
	goto z
e:
	o = 0
	if d == o {
		h = o
		goto b
	}
	if n != 0 {
		goto l
	}
	af = o
	goto d
r:
	if ai != 0 {
		goto A
	}
	am = 0
B:
	e = p + am<<2
	f = p
	g = d
	goto a
A:
	am = int32(1) << (uint(ah) % 32)
	goto B
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aZ - au
	e = n
	f = l
	g = d | au
	goto a
n:
	ay = aw << (uint(H) % 32)
	goto o
p:
	if aB != 0 {
		goto C
	}
	aF = 0
D:
	e = q + aF<<2
	f = q
	g = d
	goto a
C:
	aF = int32(1) << (uint(aA) % 32)
	goto D
}
func Fn1779(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var bm, e, B, Q, bn, R, bo, S, bp, bq, T, U, b, C, V, c int32
	var W, X, Y, br, bs, bt, Z, D, bu, bv, bw, aa, bx, by, E, bz int32
	var ab, ac, ad, ae, bA, bB, F, bC, af, ag, ah, ai, bD, bE, G, bF int32
	var aj, ak, al, H, bG, am, an, ao, ap, bH, bI, u, bJ, aq, ar, as int32
	var bK, at, au, av, aw, bL, bM, I, bN, ax, ay, az, v, bO, aA, aB int32
	var aC, bP, aD, aE, aF, aG, bQ, bR, r, bS, aH, aI, aJ, bT, aK, aL int32
	var aM, bU, aN, aO, aP, aQ, bV, bW, g, aR, d, aS, J, j, s, bX int32
	var K, aT, bY, aU, aV, bZ, aW, p, b0, L, aX, aY, b1, b2, aZ, b3 int32
	var w, k, x, a0, b4, a1, b5, b6, a2, a3, a4, a5, b7, i, l, t int32
	var b8, N, a6, b9, a7, a8, ca, a9, q, cb, O, ba, bb, cc, cd, bc int32
	var ce, y, n, z, bd, cf, be, cg, ch, bf, bg, bh, bi, ci, h, bj int32
	var bk, bl, A, cj, P, o int32
	var ck float64
	var cl, cm, cn, co int64
	bm = m.G0
	e = bm - 32
	m.G0 = e
	if 256 <= uint32(l1) {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[7])))
	T = *(*int32)(unsafe.Add(a, uint32(bq+l1<<2)+uint32(_consts[8])))
	if T != 0 {
		o = T
		goto b
	}
	U = e + 24
j:
	b = e
	C = U
	V = 0
	c = l1
k:
	W = C - b
	if W <= 9 {
		goto l
	}
m:
	if uint32(c) <= 999999 {
		goto n
	}
	if uint32(c) <= 99999999 {
		goto o
	}
	I = base.I32_div_u_s(c, int32(100000000))
	if uint32(c) <= 999999999 {
		goto p
	}
	r = 1
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(r)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bS)
	aH = c - I*100000000
	aI = 1000000
	aJ = base.I32_div_u_s(aH, aI)
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<(uint(r)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bT)
	aK = aH - aJ*aI
	aL = 10000
	aM = base.I32_div_u_s(aK, aL)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<(uint(r)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bU)
	aN = aK - aM*aL
	aO = 65535
	aP = 100
	aQ = base.I32_div_u_s(aN&aO, aP)
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<(uint(r)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bV)
	bW = int32(*(*uint16)(unsafe.Add(a, uint32((aN-aQ*aP)&aO<<(uint(r)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bW)
	g = b + 10
a:
	aR = g
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1312)))
	J = aR - e
	if uint32(J) <= 8 {
		goto r
	}
	if aS != 0 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+564))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if uint32(z) < uint32(bd) {
		goto t
	}
	if z == 0 {
		goto u
	}
	be = bd + n
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cg)
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(be)+2)))
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(ch)
v:
	bf = n + z
	if bf != 0 {
		bi = bf
		goto w
	}
u:
	bg = 0
	m.StepsLeft = f - 1
	bh = Fn3394(m, d+208, 43, 1)
	a = m.M
	f = m.StepsLeft
	if bh == bg {
		o = bg
		goto b
	}
	bi = bh
w:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+1736))
	*(*int32)(unsafe.Add(a, uint32(d)+1736)) = ci + 1
	h = bi
c:
	if h != 0 {
		goto x
	}
	o = 0
b:
	m.G0 = e + 32
	m.StepsLeft = f
	return o
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+892))
	if Q == 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)+888))
	if bn != 10 {
		goto g
	}
	ck = *(*float64)(unsafe.Add(a, uint32(B)+880))
	if base.F64_eq(ck, base.F64_convert_i32_s(l1)) != 0 {
		o = Q
		goto b
	}
g:
	R = e + 24
	if 0 <= l1 {
		U = R
		goto j
	}
	bo = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bo)
	S = 1
	b = e | S
	C = R
	V = S
	c = 0 - l1
	goto k
l:
	X = 1
	Y = int32(uint32((32-base.I32_clz(c|X))*1233) >> 12)
	br = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[5])))
	if W < Y-base.B2i32(uint32(c) < uint32(br))+X {
		aR = C
		goto q
	}
	goto m
n:
	if uint32(c) <= 9999 {
		goto y
	}
	E = base.I32_div_u_s(c, int32(10000))
	if uint32(c) <= 99999 {
		goto z
	}
	F = 1
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(F)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bC)
	af = c - E*10000
	ag = 65535
	ah = 100
	ai = base.I32_div_u_s(af&ag, ah)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<(uint(F)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bD)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32((af-ai*ah)&ag<<(uint(F)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bE)
	g = b + 6
	goto a
y:
	if uint32(c) <= 99 {
		goto A
	}
	Z = c & 65535
	D = base.I32_div_u_s(Z, int32(100))
	if uint32(c) <= 999 {
		goto B
	}
	aa = 1
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(D<<(uint(aa)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bx)
	by = int32(*(*uint16)(unsafe.Add(a, uint32((c-D*100)&65535<<(uint(aa)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(by)
	g = b + 4
	goto a
A:
	if !(uint32(c) <= 9) {
		bt = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1)+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bt)
		g = b + 2
		goto a
	}
	bs = c | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bs)
	g = b + 1
	goto a
B:
	bu = D | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bu)
	bv = base.I32_rem_u_s(Z, int32(100))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bw)
	g = b + 3
	goto a
z:
	bz = E | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bz)
	ab = base.I32_rem_u_s(c, int32(10000))
	ac = 100
	ad = base.I32_div_u_s(ab, ac)
	ae = 1
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<(uint(ae)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bA)
	bB = int32(*(*uint16)(unsafe.Add(a, uint32((ab-ad*ac)&65535<<(uint(ae)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bB)
	g = b + 5
	goto a
o:
	G = base.I32_div_u_s(c, int32(1000000))
	if !(uint32(c) <= 9999999) {
		u = 1
		bJ = int32(*(*uint16)(unsafe.Add(a, uint32(G<<(uint(u)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bJ)
		aq = c - G*1000000
		ar = 10000
		as = base.I32_div_u_s(aq, ar)
		bK = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(u)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bK)
		at = aq - as*ar
		au = 65535
		av = 100
		aw = base.I32_div_u_s(at&au, av)
		bL = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<(uint(u)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bL)
		bM = int32(*(*uint16)(unsafe.Add(a, uint32((at-aw*av)&au<<(uint(u)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bM)
		g = b + 8
		goto a
	}
	bF = G + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bF)
	aj = base.I32_rem_u_s(c, int32(1000000))
	ak = 10000
	al = base.I32_div_u_s(aj, ak)
	H = 1
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(H)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bG)
	am = aj - al*ak
	an = 65535
	ao = 100
	ap = base.I32_div_u_s(am&an, ao)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<(uint(H)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bH)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32((am-ap*ao)&an<<(uint(H)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bI)
	g = b + 7
	goto a
p:
	bN = I | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bN)
	ax = base.I32_rem_u_s(c, int32(100000000))
	ay = 1000000
	az = base.I32_div_u_s(ax, ay)
	v = 1
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(az<<(uint(v)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bO)
	aA = ax - az*ay
	aB = 10000
	aC = base.I32_div_u_s(aA, aB)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(v)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bP)
	aD = aA - aC*aB
	aE = 65535
	aF = 100
	aG = base.I32_div_u_s(aD&aE, aF)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<(uint(v)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bQ)
	bR = int32(*(*uint16)(unsafe.Add(a, uint32((aD-aG*aF)&aE<<(uint(v)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(bR)
	g = b + 9
	goto a
h:
	if V|base.B2i32(65535 < uint32(l1)) == 0 {
		goto C
	}
D:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(P)+892)) = A
	*(*float64)(unsafe.Add(a, uint32(P)+880)) = base.F64_convert_i32_s(l1)
	*(*int32)(unsafe.Add(a, uint32(P)+888)) = 10
	o = A
	goto b
x:
	bk = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(bk))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	cm = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = co
	bl = bk
	A = h
	goto h
E:
	bj = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(bj))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	cl = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cl
	bl = bj
	A = i
	goto h
r:
	if aS != 0 {
		goto F
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+568))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if uint32(x) < uint32(a0) {
		goto G
	}
	if x == 0 {
		goto H
	}
	a1 = a0 + k
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(b5)
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+2)))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(b6)
I:
	a2 = k + x
	if a2 != 0 {
		a5 = a2
		goto J
	}
H:
	a3 = 0
	m.StepsLeft = f - 1
	a4 = Fn3394(m, d+208, 44, 1)
	a = m.M
	f = m.StepsLeft
	if a4 == a3 {
		o = a3
		goto b
	}
	a5 = a4
J:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+1736))
	*(*int32)(unsafe.Add(a, uint32(d)+1736)) = b7 + 1
	i = a5
d:
	if i != 0 {
		goto E
	}
	o = 0
	goto b
F:
	j = d + 1448
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aT = K + 24
	if uint32(aT) <= uint32(bX) {
		goto K
	}
	aW = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = f - 1
	b0 = Fn3680(m, p)
	a = m.M
	f = m.StepsLeft
	if b0 != 99 {
		w = aW
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = L + 8
	aY = L + 24
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(b1) < uint32(aY) {
		w = aW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	*(*int32)(unsafe.Add(a, uint32(L))) = 2 | j
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aZ = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aZ
	if aZ != 200 {
		w = aX
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+156))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = j
	w = aX
e:
	i = w
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	*(*int32)(unsafe.Add(a, uint32(K))) = j | 2
	bY = *(*int32)(unsafe.Add(a, uint32(d)+1464))
	aU = bY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+1464)) = aU
	aV = K + 8
	if aU != 200 {
		i = aV
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+1456)) = bZ
	*(*int32)(unsafe.Add(a, uint32(s)+156)) = j
	i = aV
	goto d
G:
	b4 = x + 16
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(b4)
	goto I
s:
	l = d + 1448
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	a6 = N + 40
	if uint32(a6) <= uint32(b8) {
		goto L
	}
	a9 = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = f - 1
	cb = Fn3680(m, q)
	a = m.M
	f = m.StepsLeft
	if cb != 99 {
		y = a9
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	ba = O + 8
	bb = O + 40
	cc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(cc) < uint32(bb) {
		y = a9
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	*(*int32)(unsafe.Add(a, uint32(O))) = 2 | l
	cd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = cd + 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bc
	if bc != 200 {
		y = ba
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = l
	y = ba
f:
	h = y
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(t))) = a6
	*(*int32)(unsafe.Add(a, uint32(N))) = l | 2
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+1464))
	a7 = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+1464)) = a7
	a8 = N + 8
	if a7 != 200 {
		h = a8
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+1456)) = ca
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = l
	h = a8
	goto c
t:
	cf = z + 32
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(cf)
	goto v
C:
	cj = l1<<16 | bl | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(A))), uint32(cj))
	goto D
}
func Fn1798(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cd, c, ce, F, g, aZ, cf, ae, af, a0, B, r, a1, cg, a2, ch int32
	var a3, ci, cj, ck, cl, ag, a4, cm, a5, a6, G, ah, a7, ai, cn, H int32
	var I, a8, co, cp, a9, ba, cq, J, aj, K, h, bb, cr, ak, al, bc int32
	var C, s, bd, cs, be, ct, bf, cu, cv, cw, cx, am, bg, cy, bh, bi int32
	var L, an, bj, ao, cz, N, O, bk, cA, cB, bl, bm, cC, P, cD, t int32
	var cE, cF, ap, cG, u, cH, cI, aq, bn, cJ, cK, ar, as, cL, cM, bo int32
	var cN, at, cO, cP, i, cQ, cR, cS, cT, cU, cV, bp, cW, cX, bq, e int32
	var br, p, cY, cZ, c0, c1, bs, c2, c3, c4, c5, c6, bt, au, Q, bu int32
	var bv, bw, av, aw, c7, bx, ax, c8, v, c9, by, da, db, bz, dc, dd int32
	var ay, de, w, df, dg, az, bA, dh, di, aA, aB, dj, dk, bB, dl, aC int32
	var dm, dn, j, do, dp, dq, dr, ds, dt, bC, du, dv, dw, R, k, bD int32
	var dx, aD, aE, bE, D, x, bF, dy, bG, dz, bH, dA, dB, dC, dD, aF int32
	var bI, dE, bJ, aG, S, bK, aH, bL, dF, aI, dG, T, U, bM, dH, dI int32
	var bN, bO, dJ, V, aJ, W, l, bP, dK, aK, aL, bQ, E, y, bR, dL int32
	var bS, dM, bT, dN, dO, dP, dQ, aM, bU, dR, bV, aN, X, bW, aO, bX int32
	var dS, aP, dT, Y, Z, bY, dU, dV, bZ, b0, dW, aa, dX, dY, aQ, dZ int32
	var z, d0, d1, aR, b1, d2, d3, aS, aT, d4, d5, b2, d6, aU, d7, d8 int32
	var n, d9, ea, eb, ec, ed, ee, b3, ef, eg, b4, f, b5, q, eh, ei int32
	var ej, ek, b6, el, em, en, eo, ep, b7, aV, ab, b8, b9, ca, aW, aX int32
	var eq, cb, aY, o int32
	var A, cc, er, es, ac, et, eu, ad int64
	var d float64
	_, _, _ = cK, di, d3
	cd = m.G0
	c = cd - 48
	m.G0 = c
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	cc = A & -4294967296
	d = base.F64_reinterpret_i64(A)
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if ce == 1 {
		goto u
	}
	if cc == -541165879296 {
		goto v
	}
	aJ = 0
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == aJ)|base.B2i32(9218868437227405311 < uint64(A&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == aJ)|base.F64_ne(d, base.F64_trunc(d))) == aJ {
		goto w
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	dX = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if dX&1 != 0 {
		goto c
	}
	dY = 25959620
	aQ = 0
	dZ = m.G0
	z = dZ - 32
	m.G0 = z
	d0 = base.AtomicLoad32_8u(m, dY, aQ)
	if d0 == aQ {
		goto x
	}
	b2 = aQ
y:
	m.G0 = z + 32
	if b2 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[12])) = 6
	*(*int64)(unsafe.Add(a, _consts[13])) = 94489280506
	d6 = 101
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(d6)
	*(*int32)(unsafe.Add(a, _consts[15])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[16])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[17])) = 9
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = aU
	d7 = 25959620
	d8 = m.G0
	n = d8 - 48
	m.G0 = n
	d9 = 1
	base.AtomicStore32_8(m, d7, aU, d9)
	m.StepsLeft = b - 1
	ea = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ea == aU {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, n+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return o
u:
	if cc == -541165879296 {
		goto A
	}
	aj = 0
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == aj)|base.B2i32(9218868437227405311 < uint64(A&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == aj)|base.F64_ne(d, base.F64_trunc(d))) == aj {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(cD-t) <= 31 {
		goto C
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	if base.B2i32(uint32(t) < 4294967264)&base.B2i32(uint32(t-c8) <= uint32(t)) == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = t + 32
	db = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bz = 1
	dc = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if dc&bz != 0 {
		goto d
	}
	dd = 25959620
	ay = 0
	de = m.G0
	w = de - 32
	m.G0 = w
	df = base.AtomicLoad32_8u(m, dd, ay)
	if df == ay {
		goto E
	}
	bB = ay
F:
	m.G0 = w + 32
	if bB == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[12])) = 6
	*(*int64)(unsafe.Add(a, _consts[13])) = 94489280506
	dl = 101
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(dl)
	*(*int32)(unsafe.Add(a, _consts[15])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[16])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[17])) = 9
	aC = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = aC
	dm = 25959620
	dn = m.G0
	j = dn - 48
	m.G0 = j
	do = 1
	base.AtomicStore32_8(m, dm, aC, do)
	m.StepsLeft = b - 1
	dp = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dp == aC {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, j+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	F = base.I32_wrap_i64(A)
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	cf = base.B2i32(uint32(g) < uint32(g-aZ))
	if uint32(g) < uint32(g-aZ) {
		goto H
	}
	ae = g
I:
	af = 31
	a0 = F >> (uint(af) % 32)
	B = F ^ a0 - a0
	er = *(*int64)(unsafe.Add(a, uint32((base.I32_clz(B|1)^af)<<3)+uint32(_consts[9])))
	r = base.I32_wrap_i64(int64(uint64(er+base.I64_extend_i32_u(B))>>32)) + int32(uint32(F)>>(uint(af)%32))
	a1 = 0
	if base.B2i32(uint32(ae) <= uint32(ae+r))&base.B2i32(cf == a1) == a1 {
		goto J
	}
	a2 = l1 + 4
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a3 = ch - g
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if ci == 1 {
		goto K
	}
	if uint32(r) <= uint32(a3) {
		ag = g
		goto e
	}
	m.StepsLeft = b - 1
	ck = Fn1106(m, a2, r)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		goto o
	}
	J = 0
f:
	o = J
	goto a
H:
	ae = 0
	goto I
J:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6732(m, cg)
	a = m.M
	b = m.StepsLeft
	J = 0
	goto f
e:
	a4 = ag + r
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = a4
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = cm + a4
	if 100 <= uint32(B) {
		goto L
	}
	H = a5
	I = B
M:
	if 10 <= uint32(I) {
		goto N
	}
	a9 = -1
	ba = I | 48
O:
	*(*uint8)(unsafe.Add(a, uint32(H-1))) = uint8(ba)
	if F < 0 {
		goto P
	}
Q:
	J = 1
	goto f
o:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = cl
	goto e
K:
	if uint32(r) <= uint32(a3) {
		ag = g
		goto e
	}
	m.StepsLeft = b - 1
	cj = Fn1105(m, a2, r)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto o
	}
	J = 0
	goto f
L:
	a6 = a5
	G = B
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = a6 - 2
	a7 = 100
	ai = base.I32_div_u_s(G, a7)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32((G-ai*a7)<<1)+uint32(_consts[10]))))
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(cn)
	if 9999 < uint32(G) {
		a6 = ah
		G = ai
		goto R
	}
	H = ah
	I = ai
	goto M
N:
	a8 = I << 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(H-2))) = uint8(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[11]))))
	a9 = -2
	ba = cp
	goto O
P:
	cq = 45
	*(*uint8)(unsafe.Add(a, uint32(a9+H-1))) = uint8(cq)
	goto Q
B:
	K = base.I32_trunc_sat_f64_s(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	cr = base.B2i32(uint32(h) < uint32(h-bb))
	if uint32(h) < uint32(h-bb) {
		goto S
	}
	ak = h
T:
	al = 31
	bc = K >> (uint(al) % 32)
	C = K ^ bc - bc
	es = *(*int64)(unsafe.Add(a, uint32((base.I32_clz(C|1)^al)<<3)+uint32(_consts[9])))
	s = base.I32_wrap_i64(int64(uint64(es+base.I64_extend_i32_u(C))>>32)) + int32(uint32(K)>>(uint(al)%32))
	bd = 0
	if base.B2i32(uint32(ak) <= uint32(ak+s))&base.B2i32(cr == bd) == bd {
		goto U
	}
	be = l1 + 4
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bf = ct - h
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if cu == 1 {
		goto V
	}
	if uint32(s) <= uint32(bf) {
		am = h
		goto g
	}
	m.StepsLeft = b - 1
	cw = Fn1106(m, be, s)
	a = m.M
	b = m.StepsLeft
	if cw != 0 {
		goto p
	}
	P = 0
h:
	o = P
	goto a
S:
	ak = 0
	goto T
U:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6732(m, cs)
	a = m.M
	b = m.StepsLeft
	P = 0
	goto h
g:
	bg = am + s
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bg
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = cy + bg
	if 100 <= uint32(C) {
		goto W
	}
	N = bh
	O = C
X:
	if 10 <= uint32(O) {
		goto Y
	}
	bl = -1
	bm = O | 48
Z:
	*(*uint8)(unsafe.Add(a, uint32(N-1))) = uint8(bm)
	if K < 0 {
		goto aa
	}
ab:
	P = 1
	goto h
p:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = cx
	goto g
V:
	if uint32(s) <= uint32(bf) {
		am = h
		goto g
	}
	m.StepsLeft = b - 1
	cv = Fn1105(m, be, s)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		goto p
	}
	P = 0
	goto h
W:
	bi = bh
	L = C
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = bi - 2
	bj = 100
	ao = base.I32_div_u_s(L, bj)
	cz = int32(*(*uint16)(unsafe.Add(a, uint32((L-ao*bj)<<1)+uint32(_consts[10]))))
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(cz)
	if 9999 < uint32(L) {
		bi = an
		L = ao
		goto ac
	}
	N = an
	O = ao
	goto X
Y:
	bk = O << 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(N-2))) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[11]))))
	bl = -2
	bm = cB
	goto Z
aa:
	cC = 45
	*(*uint8)(unsafe.Add(a, uint32(bl+N-1))) = uint8(cC)
	goto ab
C:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	cE = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if cE&1 != 0 {
		goto i
	}
	cF = 25959620
	ap = 0
	cG = m.G0
	u = cG - 32
	m.G0 = u
	cH = base.AtomicLoad32_8u(m, cF, ap)
	if cH == ap {
		goto ad
	}
	bo = ap
ae:
	m.G0 = u + 32
	if bo == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, _consts[12])) = 6
	*(*int64)(unsafe.Add(a, _consts[13])) = 94489280506
	cN = 101
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(cN)
	*(*int32)(unsafe.Add(a, _consts[15])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[16])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[17])) = 9
	at = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = at
	cO = 25959620
	cP = m.G0
	i = cP - 48
	m.G0 = i
	cQ = 1
	base.AtomicStore32_8(m, cO, at, cQ)
	m.StepsLeft = b - 1
	cR = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cR == at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, i+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c
	m.StepsLeft = b - 1
	Fn10886(m, d, c+36)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(bp+cW))) = uint8(cX)
	bq = bp + c
	e = bq - c
	br = l1 + 4
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if cY == 1 {
		goto ag
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(c4-p) < uint32(e) {
		goto ah
	}
	bt = p
ai:
	au = bt + e
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = au
	if uint32(au) < uint32(p) {
		goto aj
	}
	if c != 0 {
		goto ak
	}
	Q = 1
al:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bu != 0 {
		goto am
	}
	bv = 2
an:
	bw = p<<1 + bv
	if uint32(e) <= 15 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn315(m, Q, e, bw, au-p)
	a = m.M
	b = m.StepsLeft
j:
	ax = 1
q:
	o = ax
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(u))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, u)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, u+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	cI = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cI != 0 {
		goto aq
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if aq&2 != 0 {
		goto ar
	}
	as = aq
as:
	if as != 1 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	cM = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cM != 0 {
		goto ap
	}
	bo = base.B2i32(as != 1)
	goto ae
ar:
	bn = aq
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = bn | 4
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(cJ)
	m.StepsLeft = b - 1
	cK = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if ar&2 != 0 {
		bn = ar
		goto av
	}
	as = ar
	goto as
at:
	cL = 2
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(cL)
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, i+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	cT = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(cT)
	m.StepsLeft = b - 1
	cU = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if cU != 0 {
		goto ax
	}
	if cS&4 != 0 {
		goto ay
	}
az:
	m.G0 = i + 48
	goto i
ay:
	m.StepsLeft = b - 1
	cV = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if cV != 0 {
		goto aw
	}
	goto az
aj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(cZ) < uint32(e+p) {
		goto aA
	}
	bs = p
aB:
	if e != 0 {
		goto aC
	}
aD:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c3 + e
	goto j
aA:
	m.StepsLeft = b - 1
	c0 = Fn1105(m, br, e)
	a = m.M
	b = m.StepsLeft
	if c0 != 0 {
		c1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		bs = c1
		goto aB
	}
	ax = 0
	goto q
aC:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	base.MemoryCopy(m, c2+bs, c, e)
	goto aD
ah:
	m.StepsLeft = b - 1
	c5 = Fn1106(m, br, e)
	a = m.M
	b = m.StepsLeft
	if c5 != 0 {
		c6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		bt = c6
		goto ai
	}
	ax = 0
	goto q
ak:
	Q = c
	goto al
am:
	bv = bu
	goto an
ao:
	if c == bq {
		goto j
	}
	av = bw
	aw = Q
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(c7)
	bx = aw + 1
	if uint32(bx) < uint32(e+Q) {
		av = av + 2
		aw = bx
		goto aE
	}
	goto j
D:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != 0 {
		goto aF
	}
aG:
	o = 0
	goto a
aF:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+160))
	by = 1
	*(*int32)(unsafe.Add(a, uint32(v)+160)) = c9 + by
	m.StepsLeft = b - 1
	Fn1069(m, v, 129, 0)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(v)+160))
	*(*int32)(unsafe.Add(a, uint32(v)+160)) = da - by
	goto aG
d:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(c))) = db + t
	m.StepsLeft = b - 1
	Fn10886(m, d, c)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(bC+du))) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bC + dw - 32
	o = bz
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(w))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, w)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, w+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	dg = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dg != 0 {
		goto aI
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if az&2 != 0 {
		goto aJ
	}
	aB = az
aK:
	if aB != 1 {
		goto aL
	}
aM:
	m.StepsLeft = b - 1
	dk = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if dk != 0 {
		goto aH
	}
	bB = base.B2i32(aB != 1)
	goto F
aJ:
	bA = az
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = bA | 4
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(dh)
	m.StepsLeft = b - 1
	di = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if aA&2 != 0 {
		bA = aA
		goto aN
	}
	aB = aA
	goto aK
aL:
	dj = 2
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(dj)
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, j+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	dr = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(dr)
	m.StepsLeft = b - 1
	ds = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ds != 0 {
		goto aP
	}
	if dq&4 != 0 {
		goto aQ
	}
aR:
	m.G0 = j + 48
	goto d
aQ:
	m.StepsLeft = b - 1
	dt = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if dt != 0 {
		goto aO
	}
	goto aR
v:
	R = base.I32_wrap_i64(A)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	dx = base.B2i32(uint32(k) < uint32(k-bD))
	if uint32(k) < uint32(k-bD) {
		goto aS
	}
	aD = k
aT:
	aE = 31
	bE = R >> (uint(aE) % 32)
	D = R ^ bE - bE
	et = *(*int64)(unsafe.Add(a, uint32((base.I32_clz(D|1)^aE)<<3)+uint32(_consts[9])))
	x = base.I32_wrap_i64(int64(uint64(et+base.I64_extend_i32_u(D))>>32)) + int32(uint32(R)>>(uint(aE)%32))
	bF = 0
	if base.B2i32(uint32(aD) <= uint32(aD+x))&base.B2i32(dx == bF) == bF {
		goto aU
	}
	bG = l1 + 4
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bH = dz - k
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if dA == 1 {
		goto aV
	}
	if uint32(x) <= uint32(bH) {
		aF = k
		goto k
	}
	m.StepsLeft = b - 1
	dC = Fn1106(m, bG, x)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		goto r
	}
	V = 0
l:
	o = V
	goto a
aS:
	aD = 0
	goto aT
aU:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6732(m, dy)
	a = m.M
	b = m.StepsLeft
	V = 0
	goto l
k:
	bI = aF + x
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bI
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bJ = dE + bI<<1
	if 100 <= uint32(D) {
		goto aW
	}
	T = bJ
	U = D
aX:
	if 10 <= uint32(U) {
		goto aY
	}
	bN = -2
	bO = U | 48
aZ:
	*(*uint16)(unsafe.Add(a, uint32(T-2))) = uint16(bO)
	if R < 0 {
		goto a0
	}
a1:
	V = 1
	goto l
r:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = dD
	goto k
aV:
	if uint32(x) <= uint32(bH) {
		aF = k
		goto k
	}
	m.StepsLeft = b - 1
	dB = Fn1105(m, bG, x)
	a = m.M
	b = m.StepsLeft
	if dB != 0 {
		goto r
	}
	V = 0
	goto l
aW:
	aG = bJ
	S = D
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 100
	aH = base.I32_div_u_s(S, bK)
	bL = (S - aH*bK) << 1
	dF = int32(*(*int8)(unsafe.Add(a, uint32(bL)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(aG-2))) = uint16(dF)
	aI = aG - 4
	dG = int32(*(*int8)(unsafe.Add(a, uint32(bL)+uint32(_consts[10]))))
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(dG)
	if 9999 < uint32(S) {
		aG = aI
		S = aH
		goto a2
	}
	T = aI
	U = aH
	goto aX
aY:
	bM = U << 1
	dH = int32(*(*int8)(unsafe.Add(a, uint32(bM)+uint32(_consts[10]))))
	*(*uint16)(unsafe.Add(a, uint32(T-4))) = uint16(dH)
	dI = int32(*(*int8)(unsafe.Add(a, uint32(bM)+uint32(_consts[11]))))
	bN = -4
	bO = dI
	goto aZ
a0:
	dJ = 45
	*(*uint16)(unsafe.Add(a, uint32(T+bN-2))) = uint16(dJ)
	goto a1
w:
	W = base.I32_trunc_sat_f64_s(d)
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	dK = base.B2i32(uint32(l) < uint32(l-bP))
	if uint32(l) < uint32(l-bP) {
		goto a3
	}
	aK = l
a4:
	aL = 31
	bQ = W >> (uint(aL) % 32)
	E = W ^ bQ - bQ
	eu = *(*int64)(unsafe.Add(a, uint32((base.I32_clz(E|1)^aL)<<3)+uint32(_consts[9])))
	y = base.I32_wrap_i64(int64(uint64(eu+base.I64_extend_i32_u(E))>>32)) + int32(uint32(W)>>(uint(aL)%32))
	bR = 0
	if base.B2i32(uint32(aK) <= uint32(aK+y))&base.B2i32(dK == bR) == bR {
		goto a5
	}
	bS = l1 + 4
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bT = dM - l
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if dN == 1 {
		goto a6
	}
	if uint32(y) <= uint32(bT) {
		aM = l
		goto m
	}
	m.StepsLeft = b - 1
	dP = Fn1106(m, bS, y)
	a = m.M
	b = m.StepsLeft
	if dP != 0 {
		goto s
	}
	aa = 0
n:
	o = aa
	goto a
a3:
	aK = 0
	goto a4
a5:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6732(m, dL)
	a = m.M
	b = m.StepsLeft
	aa = 0
	goto n
m:
	bU = aM + y
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bU
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = dR + bU<<1
	if 100 <= uint32(E) {
		goto a7
	}
	Y = bV
	Z = E
a8:
	if 10 <= uint32(Z) {
		goto a9
	}
	bZ = -2
	b0 = Z | 48
ba:
	*(*uint16)(unsafe.Add(a, uint32(Y-2))) = uint16(b0)
	if W < 0 {
		goto bb
	}
bc:
	aa = 1
	goto n
s:
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = dQ
	goto m
a6:
	if uint32(y) <= uint32(bT) {
		aM = l
		goto m
	}
	m.StepsLeft = b - 1
	dO = Fn1105(m, bS, y)
	a = m.M
	b = m.StepsLeft
	if dO != 0 {
		goto s
	}
	aa = 0
	goto n
a7:
	aN = bV
	X = E
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 100
	aO = base.I32_div_u_s(X, bW)
	bX = (X - aO*bW) << 1
	dS = int32(*(*int8)(unsafe.Add(a, uint32(bX)+uint32(_consts[11]))))
	*(*uint16)(unsafe.Add(a, uint32(aN-2))) = uint16(dS)
	aP = aN - 4
	dT = int32(*(*int8)(unsafe.Add(a, uint32(bX)+uint32(_consts[10]))))
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(dT)
	if 9999 < uint32(X) {
		aN = aP
		X = aO
		goto bd
	}
	Y = aP
	Z = aO
	goto a8
a9:
	bY = Z << 1
	dU = int32(*(*int8)(unsafe.Add(a, uint32(bY)+uint32(_consts[10]))))
	*(*uint16)(unsafe.Add(a, uint32(Y-4))) = uint16(dU)
	dV = int32(*(*int8)(unsafe.Add(a, uint32(bY)+uint32(_consts[11]))))
	bZ = -4
	b0 = dV
	goto ba
bb:
	dW = 45
	*(*uint16)(unsafe.Add(a, uint32(Y+bZ-2))) = uint16(dW)
	goto bc
c:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c
	m.StepsLeft = b - 1
	Fn10886(m, d, c+36)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(b3+ef))) = uint8(eg)
	b4 = b3 + c
	f = b4 - c
	b5 = l1 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if eh == 1 {
		goto be
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(en-q) < uint32(f) {
		goto bf
	}
	b7 = q
bg:
	aV = b7 + f
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aV
	if uint32(aV) < uint32(q) {
		goto bh
	}
	if c != 0 {
		goto bi
	}
	ab = 1
bj:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b8 != 0 {
		goto bk
	}
	b9 = 2
bl:
	ca = q<<1 + b9
	if uint32(f) <= 15 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn315(m, ab, f, ca, aV-q)
	a = m.M
	b = m.StepsLeft
b:
	aY = 1
t:
	o = aY
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(z))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, z+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	d1 = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if d1 != 0 {
		goto bo
	}
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if aR&2 != 0 {
		goto bp
	}
	aT = aR
bq:
	if aT != 1 {
		goto br
	}
bs:
	m.StepsLeft = b - 1
	d5 = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		goto bn
	}
	b2 = base.B2i32(aT != 1)
	goto y
bp:
	b1 = aR
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = b1 | 4
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(d2)
	m.StepsLeft = b - 1
	d3 = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if aS&2 != 0 {
		b1 = aS
		goto bt
	}
	aT = aS
	goto bq
br:
	d4 = 2
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(d4)
	goto bs
bu:
	*(*int32)(unsafe.Add(a, uint32(n))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, n+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	ec = 1
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(ec)
	m.StepsLeft = b - 1
	ed = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ed != 0 {
		goto bv
	}
	if eb&4 != 0 {
		goto bw
	}
bx:
	m.G0 = n + 48
	goto c
bw:
	m.StepsLeft = b - 1
	ee = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if ee != 0 {
		goto bu
	}
	goto bx
bh:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
be:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ei) < uint32(f+q) {
		goto by
	}
	b6 = q
bz:
	if f != 0 {
		goto bA
	}
bB:
	em = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = em + f
	goto b
by:
	m.StepsLeft = b - 1
	ej = Fn1105(m, b5, f)
	a = m.M
	b = m.StepsLeft
	if ej != 0 {
		ek = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		b6 = ek
		goto bz
	}
	aY = 0
	goto t
bA:
	el = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	base.MemoryCopy(m, el+b6, c, f)
	goto bB
bf:
	m.StepsLeft = b - 1
	eo = Fn1106(m, b5, f)
	a = m.M
	b = m.StepsLeft
	if eo != 0 {
		ep = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		b7 = ep
		goto bg
	}
	aY = 0
	goto t
bi:
	ab = c
	goto bj
bk:
	b9 = b8
	goto bl
bm:
	if c == b4 {
		goto b
	}
	aW = ca
	aX = ab
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(eq)
	cb = aX + 1
	if uint32(cb) < uint32(f+ab) {
		aW = aW + 2
		aX = cb
		goto bC
	}
	goto b
	goto b
}
func Fn1957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, b, B, C, D, ai, E, aj, ak, al, F, am, an, o, ao, d int32
	var ap, G, g, t, aq, ar, as, at, au, av, u, v, H, w, aw, I int32
	var ax, ay, J, az, p, aA, aB, j, aC, K, r, L, aD, aE, aF, aG int32
	var aH, h, N, aI, O, aJ, aK, aL, aM, aN, aO, e, x, aP, P, aQ int32
	var Q, R, aR, aS, S, T, aT, aU, k, f, aV, aW, aX, U, aY, aZ int32
	var a0, a1, i, a2, a3, y, V, a4, W, a5, X, a6, a7, a8, a9, l int32
	var ba, s, Y, bb, bc, z, bd, be, bf, bg, Z, aa, ab, bh, bi, A int32
	var ac, bj, bk, ad, ae, bl, bm, af, q, bn, n, bo, ag int64
	ah = m.G0
	b = ah - 80
	m.G0 = b
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	if ac&-4294967296 != -498216206336 {
		goto o
	}
	B = base.I32_wrap_i64(ac)
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if ai != 25380976 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aj = *(*int32)(unsafe.Add(a, uint32(E+1080)))
	if aj != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)+72))
	al = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	F = *(*int32)(unsafe.Add(a, uint32(al)+516))
	if F == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if am != F {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if an&15 != 0 {
		goto c
	}
	o = 0
	ao = m.G0
	d = ao - 32
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25378180
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	g = d + 20
	t = d + 16
	if l5 != 0 {
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G+16))))
	if aq&64 != 0 {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if ar&2 == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+832)))
	if at&1 != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	av = *(*int32)(unsafe.Add(a, uint32(au)+548))
	if av == 0 {
		goto q
	}
g:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = c - 1
	v = Fn1949(m, l0, u)
	a = m.M
	c = m.StepsLeft
	if v == u {
		p = o
		goto d
	}
	H = 16
	w = v + H
	bj = *(*int64)(unsafe.Add(a, uint32(w)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = aw + H
	bk = *(*int64)(unsafe.Add(a, uint32(I)))
	ad = bj&4294967231 | bk&64
	ae = -541165879296
	*(*int64)(unsafe.Add(a, uint32(w))) = ad | ae
	bl = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(w))) = bl&128 | ad&4294967167 | ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	m.StepsLeft = c - 1
	ax = Fn1969(m, l0, t, l2, l3, g)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		p = o
		goto d
	}
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	af = bm | -498216206336
r:
	*(*int64)(unsafe.Add(a, uint32(l4))) = af
	p = 1
d:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	m.G0 = d + 32
	A = p
i:
	m.G0 = b + 80
	m.StepsLeft = c
	return A
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8480758
	m.StepsLeft = c - 1
	Fn11038(m, l0, 55, b+16, 1)
	a = m.M
	c = m.StepsLeft
	A = 0
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = b + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	if q&-4294967296 != -498216206336 {
		n = q
		goto h
	}
	r = base.I32_wrap_i64(q)
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 25380976 {
		goto s
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if aF&48 != 0 {
		n = q
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH != 25437567 {
		n = q
		goto h
	}
	h = r
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if aI&48 != 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aJ != 25437567 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+672))
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aL == aN {
		goto w
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if aO != 0 {
		k = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if e == 0 {
		k = e
		goto b
	}
	x = e & -1048576
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if aP != 0 {
		k = e
		goto b
	}
	P = x - -64
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(e)>>6)&16380-256)))))
	Q = int32(uint32(e) >> 3)
	if int32(uint32(aQ)>>(uint(Q)%32))&1 != 0 {
		k = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+32))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)+8))))
	if aR != 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aS == 1 {
		k = e
		goto b
	}
	S = 1
	T = Q&131071 + S
	aT = 0
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(T)>>3)&32764-256)))))
	if int32(uint32(aU)>>(uint(T)%32))&S == aT {
		k = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	k = e
b:
	f = k
e:
	if f != 0 {
		goto y
	}
z:
	if f == 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 25380976 {
		goto B
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = bn
h:
	if 18446743528248705024 <= uint64(n) {
		goto C
	}
	U = 0
D:
	switch U {
	case 0, 2:
		i = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
j:
	af = -523986010112
	goto r
p:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = c - 1
	az = Fn1969(m, l0, t, l2, l3, g)
	a = m.M
	c = m.StepsLeft
	if az == J {
		p = o
		goto d
	}
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = c - 1
	ay = Fn1969(m, l0, t, l2, l3, g)
	a = m.M
	c = m.StepsLeft
	if ay != 0 {
		goto j
	}
	p = o
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	A = aa
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 56
	if l5 != 0 {
		l = 1
		goto f
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if a4&64 != 0 {
		l = 1
		goto f
	}
	W = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if a5&2 == W {
		l = W
		goto f
	}
	X = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+832)))
	if a7&X != 0 {
		l = X
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+548))
	l = base.B2i32(a9 != 0)
f:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 36
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25380696
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	Y = b + 44
	m.StepsLeft = c - 1
	bb = Fn1986(m, l0, b+76, l^1, Y)
	a = m.M
	c = m.StepsLeft
	if bb == s {
		z = s
		goto m
	}
	m.StepsLeft = c - 1
	bc = Fn1969(m, l0, b - -64, l2, l3, Y)
	a = m.M
	c = m.StepsLeft
	if bc == 0 {
		z = s
		goto m
	}
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	if l != 0 {
		goto M
	}
	ag = -523986010112
N:
	*(*int64)(unsafe.Add(a, uint32(l4))) = ag
	z = 1
m:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Z = bg
	aa = z
	ab = bf
	goto k
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	y = f
	V = a3
	goto l
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 56
	Z = a2
	aa = 0
	ab = j
	goto k
s:
	y = r
	V = K
	goto l
u:
	f = h
	goto e
v:
	f = h
	goto e
w:
	f = h
	goto e
x:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	f = e
	goto e
y:
	if f != h {
		h = f
		goto t
	}
	goto z
A:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto n
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8476936
	*(*int32)(unsafe.Add(a, uint32(b))) = 8505203
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 2)
	a = m.M
	c = m.StepsLeft
	goto n
G:
	i = 8477382
	goto a
H:
	i = 8534366
	goto a
I:
	aY = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	i = a1
	goto a
J:
	i = 8411591
	goto a
L:
	i = 8479425
	goto a
K:
	i = 8493787
	goto a
E:
	i = 8480040
	goto a
F:
	i = 8529440
	goto a
C:
	U = base.I32_wrap_i64(int64(uint64(n)>>32)) & 15
	goto D
M:
	ag = bo | -498216206336
	goto N
}
func Fn2711(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, c, af, ag, ah, a4, ai, aj, a5, a6, ak, E, a7, al, am, a8 int32
	var an, ao, a9, ba, h, ap, F, n, bb, j, aq, ar, as, v, w, bc int32
	var bd, x, G, at, au, be, bf, bg, H, bh, o, av, aw, bi, bj, ax int32
	var ay, p, I, bk, az, bl, bm, bn, bo, bp, e, bq, aA, br, y, bs int32
	var bt, z, J, K, L, bu, bv, N, bw, bx, f, A, by, bz, bA, bB int32
	var aB, bC, d, bD, bE, k, l, bF, bG, q, aC, aD, aE, O, aF, aG int32
	var B, P, Q, R, S, bH, aH, aI, T, aJ, U, aK, aL, V, W, X int32
	var aM, bI, Y, aN, Z, aO, aa, aP, aQ, aR, r, s, t, aS, aT, u int32
	var aU, bJ, bK, aV, aW, bL, aX, bM, aY, bN, aZ, C, bO, bP, D, ab int32
	var ac, ad, bQ, bR, ae, bS, bT, g, bU, bV, bW, bX, a0, bY, i int32
	var bZ, b0, a1, a2 int64
	a3 = m.G0
	c = a3 - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	af = l0 + 948
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ag != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	a5 = Fn3324(m, af, c+16, 2)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto o
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ak = a6
p:
	if ak == 56 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 142, 0, 1)
	a = m.M
	b = m.StepsLeft
o:
	i = 0
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
q:
	E = l0 + 628
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(E+a7<<5))))
	al = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if al != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	a9 = Fn3324(m, af, c+16, 2)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto s
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	h = ba
t:
	ap = 28
	F = 255
	if base.B2i32(uint32((h-ap)&F) < uint32(ap))|base.B2i32(uint32((h-73)&F) < 6)|(base.B2i32(h == 17)|base.B2i32(uint32((h-56)&F) < 16)) != 0 {
		goto d
	}
	switch h - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto d
	default:
	}
	if uint32((h-25)&255) < 3 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 255, 0, 1)
	a = m.M
	b = m.StepsLeft
s:
	i = 0
	goto a
n:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ag - ah
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ai = (a4 + ah) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ai<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aj)
	ak = aj
	goto p
d:
	n = 0
	bb = m.G0
	j = bb - 32
	m.G0 = j
	aq = l0 + 624
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	as = ar << 5
	v = aq + as
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if uint32((w-17)&255) <= 1 {
		goto u
	}
	m.StepsLeft = b - 1
	bj = Fn3364(m, w&255)
	a = m.M
	b = m.StepsLeft
	ax = w
	ay = as
	p = bj
v:
	I = *(*int32)(unsafe.Add(a, uint32(l0+ay+628)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(az)+5)))
	if bl&1 == 0 {
		goto w
	}
x:
	if p == 536871040 {
		goto y
	}
	if p != 536870925 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 8432773
	m.StepsLeft = b - 1
	bn = Fn2688(m, l0, I, 171, j)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto e
	}
	e = 536870925
f:
	m.G0 = j + 32
	if e == 0 {
		i = n
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b0 = *(*int64)(unsafe.Add(a, uint32(E+bq<<5)))
	if e == 536870925 {
		goto z
	}
A:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if uint32(bs) <= 23 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(z)+4))
	K = (0-J)&7 + J
	L = K + 24
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if base.B2i32(uint32(bu) < uint32(L))|base.B2i32(uint32(L) < uint32(J)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = L
	if K != 0 {
		f = K
		goto i
	}
h:
	m.StepsLeft = b - 1
	bv = Fn2611(m, y, 24)
	a = m.M
	b = m.StepsLeft
	N = bv
C:
	if N != 0 {
		f = N
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+73)) = uint8(bx)
	i = n
	goto a
r:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = al - am
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	an = (a8 + am) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+an<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ao)
	h = ao
	goto t
D:
	m.StepsLeft = b - 1
	Fn10874(m, G, au)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if x&-268435456 == 268435456 {
		goto E
	}
	H = x & -268238848
	if H != 537001984 {
		goto F
	}
	o = 2
b:
	if o != bd-bc {
		goto G
	}
	av = w
H:
	aw = ar << 5
	bi = *(*int32)(unsafe.Add(a, uint32(aq+aw)+16))
	ax = av
	ay = aw
	p = bi
	goto v
E:
	G = x & 268435455
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+276))
	if uint32(au) <= uint32(G) {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(at)+272))
	bf = *(*int32)(unsafe.Add(a, uint32(be+G<<2)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	o = bg
	goto b
I:
	o = 3
	goto b
F:
	if H == 536936448 {
		o = 1
		goto b
	}
	if H != 536870912 {
		goto I
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x&65535*12)+uint32(_consts[20])))
	o = bh
	goto b
G:
	av = 126
	goto H
e:
	e = 0
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8482065
	m.StepsLeft = b - 1
	bp = Fn2688(m, l0, I, 171, j+16)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		e = 536871040
		goto f
	}
	goto e
g:
	m.StepsLeft = b - 1
	bo = Fn2679(m, l0, p, I, n, ax&255)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto e
	}
	e = p
	goto f
w:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(az)+33)))
	if bm&64 == 0 {
		goto g
	}
	goto x
z:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int32)(unsafe.Add(a, uint32(aA)+168))
	*(*int32)(unsafe.Add(a, uint32(aA)+168)) = br + 1
	goto A
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	by = 1030
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = b0
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bA = bz & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aB = 5
	a1 = *(*int64)(unsafe.Add(a, uint32(E+bB<<(uint(aB)%32))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a1
	m.StepsLeft = b - 1
	bC = Fn2682(m, l0, e, aB, c+8, A)
	a = m.M
	b = m.StepsLeft
	if bC == A {
		i = n
		goto a
	}
	d = c + 16
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+96))
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+392)))
	if bF != 0 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if aT != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(d))) = a2
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bL)
j:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aX != 0 {
		goto M
	}
	aY = bM
N:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(aY)+13)) = uint8(bN)
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bO = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if uint32(bO) <= 19 {
		goto O
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ac = (0-ab)&7 + ab
	ad = ac + 20
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if base.B2i32(uint32(bQ) < uint32(ad))|base.B2i32(uint32(ad) < uint32(ab)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ad
	if ac != 0 {
		g = ac
		goto l
	}
k:
	m.StepsLeft = b - 1
	bR = Fn2611(m, C, 20)
	a = m.M
	b = m.StepsLeft
	ae = bR
P:
	if ae != 0 {
		g = ae
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(bS)+73)) = uint8(bT)
	i = n
	goto a
B:
	m.StepsLeft = b - 1
	bt = Fn2612(m, y, 24)
	a = m.M
	b = m.StepsLeft
	N = bt
	goto C
J:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bG == 0 {
		r = k
		s = k
		t = k
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aD = 32 - aC
	if q != 0 {
		goto Q
	}
	aE = 0
R:
	O = q + aE<<2
	aF = -2
	aG = e * -1640531527
	if uint32(aG) <= 1 {
		goto S
	}
	B = aG & aF
T:
	P = int32(uint32(B) >> (uint(aC) % 32))
	Q = O + P<<4
	R = q + P<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		r = Q
		s = R
		t = k
		goto c
	}
	if B == S&-2 {
		goto U
	}
V:
	aH = -1
	aI = int32(int64(aH<<(uint(aD)%32)) ^ int64(aH))
	T = aI & (P + 1)
	aJ = O + T<<4
	U = q + T<<2
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if aK == 0 {
		r = aJ
		s = U
		t = k
		goto c
	}
	aL = T
	V = aJ
	W = 2
	X = aK
	aM = U
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == X&-2 {
		goto X
	}
Y:
	Y = (aL + W) & aI
	aN = O + Y<<4
	Z = q + Y<<2
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aO != 0 {
		aL = Y
		V = aN
		W = W + 1
		X = aO
		aM = Z
		goto W
	}
	r = aN
	s = Z
	t = k
c:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	goto j
Q:
	aE = int32(1) << (uint(aD) % 32)
	goto R
S:
	B = aF
	goto T
m:
	if 1 < uint32(aP) {
		goto Z
	}
	aR = 0
aa:
	r = aa
	s = aQ
	t = aR
	goto c
U:
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if e == bH {
		aa = Q
		aP = S
		aQ = R
		goto m
	}
	goto V
X:
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if e == bI {
		aa = V
		aP = X
		aQ = aM
		goto m
	}
	goto Y
Z:
	aR = aa
	goto aa
K:
	u = l + 8
	aU = aT << 4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bJ == e {
		goto ac
	}
	aV = 16
	aW = aU - aV
	if aW != 0 {
		u = u + aV
		aU = aW
		goto ab
	}
	goto L
ac:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto j
M:
	aY = aX
	goto N
l:
	bU = 1082
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bW = bV & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bW)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = base.I64_extend_i32_u(aZ)<<32 | bZ
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bX))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + 12
	a0 = 1
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bY + a0
	i = a0
	goto a
O:
	m.StepsLeft = b - 1
	bP = Fn2612(m, C, 20)
	a = m.M
	b = m.StepsLeft
	ae = bP
	goto P
}
func Fn2878(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, c, af, ag, ah, a4, ai, aj, a5, a6, ak, E, a7, al, am, a8 int32
	var an, ao, a9, ba, h, ap, F, n, bb, j, aq, ar, as, v, w, bc int32
	var bd, x, G, at, au, be, bf, bg, H, bh, o, av, aw, bi, bj, ax int32
	var ay, p, I, bk, az, bl, bm, bn, bo, bp, e, bq, aA, br, y, bs int32
	var bt, z, J, K, L, bu, bv, N, bw, bx, f, A, by, bz, bA, bB int32
	var aB, bC, d, bD, bE, k, l, bF, bG, q, aC, aD, aE, O, aF, aG int32
	var B, P, Q, R, S, bH, aH, aI, T, aJ, U, aK, aL, V, W, X int32
	var aM, bI, Y, aN, Z, aO, aa, aP, aQ, aR, r, s, t, aS, aT, u int32
	var aU, bJ, bK, aV, aW, bL, aX, bM, aY, bN, aZ, C, bO, bP, D, ab int32
	var ac, ad, bQ, bR, ae, bS, bT, g, bU, bV, bW, bX, a0, bY, i int32
	var bZ, b0, a1, a2 int64
	a3 = m.G0
	c = a3 - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	af = l0 + 948
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ag != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	a5 = Fn3351(m, af, c+16, 2)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto o
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ak = a6
p:
	if ak == 56 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 142, 0, 1)
	a = m.M
	b = m.StepsLeft
o:
	i = 0
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return i
q:
	E = l0 + 628
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(E+a7<<5))))
	al = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if al != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	a9 = Fn3351(m, af, c+16, 2)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto s
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	h = ba
t:
	ap = 28
	F = 255
	if base.B2i32(uint32((h-ap)&F) < uint32(ap))|base.B2i32(uint32((h-73)&F) < 6)|(base.B2i32(h == 17)|base.B2i32(uint32((h-56)&F) < 16)) != 0 {
		goto d
	}
	switch h - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto d
	default:
	}
	if uint32((h-25)&255) < 3 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 255, 0, 1)
	a = m.M
	b = m.StepsLeft
s:
	i = 0
	goto a
n:
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ag - ah
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ai = (a4 + ah) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ai<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aj)
	ak = aj
	goto p
d:
	n = 0
	bb = m.G0
	j = bb - 32
	m.G0 = j
	aq = l0 + 624
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	as = ar << 5
	v = aq + as
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if uint32((w-17)&255) <= 1 {
		goto u
	}
	m.StepsLeft = b - 1
	bj = Fn3364(m, w&255)
	a = m.M
	b = m.StepsLeft
	ax = w
	ay = as
	p = bj
v:
	I = *(*int32)(unsafe.Add(a, uint32(l0+ay+628)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(az)+5)))
	if bl&1 == 0 {
		goto w
	}
x:
	if p == 536871040 {
		goto y
	}
	if p != 536870925 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 8432773
	m.StepsLeft = b - 1
	bn = Fn2688(m, l0, I, 171, j)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto e
	}
	e = 536870925
f:
	m.G0 = j + 32
	if e == 0 {
		i = n
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b0 = *(*int64)(unsafe.Add(a, uint32(E+bq<<5)))
	if e == 536870925 {
		goto z
	}
A:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if uint32(bs) <= 23 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(z)+4))
	K = (0-J)&7 + J
	L = K + 24
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if base.B2i32(uint32(bu) < uint32(L))|base.B2i32(uint32(L) < uint32(J)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = L
	if K != 0 {
		f = K
		goto i
	}
h:
	m.StepsLeft = b - 1
	bv = Fn2611(m, y, 24)
	a = m.M
	b = m.StepsLeft
	N = bv
C:
	if N != 0 {
		f = N
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+73)) = uint8(bx)
	i = n
	goto a
r:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = al - am
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	an = (a8 + am) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+an<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ao)
	h = ao
	goto t
D:
	m.StepsLeft = b - 1
	Fn10874(m, G, au)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if x&-268435456 == 268435456 {
		goto E
	}
	H = x & -268238848
	if H != 537001984 {
		goto F
	}
	o = 2
b:
	if o != bd-bc {
		goto G
	}
	av = w
H:
	aw = ar << 5
	bi = *(*int32)(unsafe.Add(a, uint32(aq+aw)+16))
	ax = av
	ay = aw
	p = bi
	goto v
E:
	G = x & 268435455
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+276))
	if uint32(au) <= uint32(G) {
		goto D
	}
	be = *(*int32)(unsafe.Add(a, uint32(at)+272))
	bf = *(*int32)(unsafe.Add(a, uint32(be+G<<2)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	o = bg
	goto b
I:
	o = 3
	goto b
F:
	if H == 536936448 {
		o = 1
		goto b
	}
	if H != 536870912 {
		goto I
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x&65535*12)+uint32(_consts[20])))
	o = bh
	goto b
G:
	av = 126
	goto H
e:
	e = 0
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8482065
	m.StepsLeft = b - 1
	bp = Fn2688(m, l0, I, 171, j+16)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		e = 536871040
		goto f
	}
	goto e
g:
	m.StepsLeft = b - 1
	bo = Fn2679(m, l0, p, I, n, ax&255)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto e
	}
	e = p
	goto f
w:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(az)+33)))
	if bm&64 == 0 {
		goto g
	}
	goto x
z:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int32)(unsafe.Add(a, uint32(aA)+168))
	*(*int32)(unsafe.Add(a, uint32(aA)+168)) = br + 1
	goto A
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	by = 1030
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(by)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = b0
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bA = bz & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aB = 5
	a1 = *(*int64)(unsafe.Add(a, uint32(E+bB<<(uint(aB)%32))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a1
	m.StepsLeft = b - 1
	bC = Fn2867(m, l0, e, aB, c+8, A)
	a = m.M
	b = m.StepsLeft
	if bC == A {
		i = n
		goto a
	}
	d = c + 16
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+96))
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+392)))
	if bF != 0 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if aT != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(d))) = a2
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bL)
j:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aX != 0 {
		goto M
	}
	aY = bM
N:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(aY)+13)) = uint8(bN)
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bO = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if uint32(bO) <= 19 {
		goto O
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ac = (0-ab)&7 + ab
	ad = ac + 20
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if base.B2i32(uint32(bQ) < uint32(ad))|base.B2i32(uint32(ad) < uint32(ab)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ad
	if ac != 0 {
		g = ac
		goto l
	}
k:
	m.StepsLeft = b - 1
	bR = Fn2611(m, C, 20)
	a = m.M
	b = m.StepsLeft
	ae = bR
P:
	if ae != 0 {
		g = ae
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(bS)+73)) = uint8(bT)
	i = n
	goto a
B:
	m.StepsLeft = b - 1
	bt = Fn2612(m, y, 24)
	a = m.M
	b = m.StepsLeft
	N = bt
	goto C
J:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bG == 0 {
		r = k
		s = k
		t = k
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aD = 32 - aC
	if q != 0 {
		goto Q
	}
	aE = 0
R:
	O = q + aE<<2
	aF = -2
	aG = e * -1640531527
	if uint32(aG) <= 1 {
		goto S
	}
	B = aG & aF
T:
	P = int32(uint32(B) >> (uint(aC) % 32))
	Q = O + P<<4
	R = q + P<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		r = Q
		s = R
		t = k
		goto c
	}
	if B == S&-2 {
		goto U
	}
V:
	aH = -1
	aI = int32(int64(aH<<(uint(aD)%32)) ^ int64(aH))
	T = aI & (P + 1)
	aJ = O + T<<4
	U = q + T<<2
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if aK == 0 {
		r = aJ
		s = U
		t = k
		goto c
	}
	aL = T
	V = aJ
	W = 2
	X = aK
	aM = U
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == X&-2 {
		goto X
	}
Y:
	Y = (aL + W) & aI
	aN = O + Y<<4
	Z = q + Y<<2
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aO != 0 {
		aL = Y
		V = aN
		W = W + 1
		X = aO
		aM = Z
		goto W
	}
	r = aN
	s = Z
	t = k
c:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	goto j
Q:
	aE = int32(1) << (uint(aD) % 32)
	goto R
S:
	B = aF
	goto T
m:
	if 1 < uint32(aP) {
		goto Z
	}
	aR = 0
aa:
	r = aa
	s = aQ
	t = aR
	goto c
U:
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if e == bH {
		aa = Q
		aP = S
		aQ = R
		goto m
	}
	goto V
X:
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if e == bI {
		aa = V
		aP = X
		aQ = aM
		goto m
	}
	goto Y
Z:
	aR = aa
	goto aa
K:
	u = l + 8
	aU = aT << 4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if bJ == e {
		goto ac
	}
	aV = 16
	aW = aU - aV
	if aW != 0 {
		u = u + aV
		aU = aW
		goto ab
	}
	goto L
ac:
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto j
M:
	aY = aX
	goto N
l:
	bU = 1082
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bW = bV & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bW)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = base.I64_extend_i32_u(aZ)<<32 | bZ
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(bX))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + 12
	a0 = 1
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bY + a0
	i = a0
	goto a
O:
	m.StepsLeft = b - 1
	bP = Fn2612(m, C, 20)
	a = m.M
	b = m.StepsLeft
	ae = bP
	goto P
}
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, w, P, aU, x, f, y, aV, Q, c, R, g, aW, aX, aY, aZ int32
	var S, a0, a1, a2, a3, a4, T, z, s, U, V, W, A, B, a5, X int32
	var C, Y, Z, aa, a6, n, ab, ac, a7, a8, a9, ba, ad, ae, bb, bc int32
	var af, bd, D, be, ag, E, ah, bf, bg, ai, aj, bh, bi, o, F, ak int32
	var j, bj, al, d, am, h, bk, bl, bm, bn, an, bo, bp, bq, br, bs int32
	var ao, G, t, ap, aq, ar, H, I, bt, as, J, at, au, u, bu, bv int32
	var bw, av, bx, by, bz, aw, bA, bB, bC, ax, p, ay, az, aA, q, i int32
	var aB, r, aC, k, bD, bE, bF, bG, aD, bH, bI, bJ, bK, bL, bM, aE int32
	var aF, aG, aH, aI, bN, aJ, aK, bO, K, aL, L, aM, bP, aN, aO, l int32
	var bQ, bR, bS, bT, aP, bU, N, bV, bW, bX, bY, aQ, aR, aS, aT, O int32
	var bZ, b0, v, b1 int32
	e = l2
	if e&-268435456 == 268435456 {
		goto k
	}
	F = e & -268238848
	if F != 537001984 {
		goto l
	}
	p = int32(uint32(e) >> 6)
	ay = p & 255
	if uint32(ay) <= 9 {
		goto m
	}
	if uint32(ay) <= 35 {
		q = p + 87
		goto c
	}
	az = p & 255
	if uint32(az) <= 61 {
		q = p + 29
		goto c
	}
	if az == 62 {
		goto n
	}
	aA = 95
o:
	q = aA
c:
	i = e & 63
	if uint32(i) <= 9 {
		goto p
	}
	if uint32(i) <= 35 {
		r = i + 87
		goto d
	}
	if uint32(i) <= 61 {
		r = i + 29
		goto d
	}
	if i == 62 {
		goto q
	}
	aB = 95
r:
	r = aB
d:
	aC = l1 + 4
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if bD == 1 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bK-k) <= 1 {
		goto t
	}
	aE = k
u:
	aF = aE + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aF
	if uint32(aF) < uint32(k) {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aG != 0 {
		goto w
	}
	aH = 2
x:
	aI = k<<1 + aH
	*(*uint16)(unsafe.Add(a, uint32(aI)+2)) = uint16(r)
	bN = q & 255
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(bN)
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
y:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b0 = m.G0
	v = b0 - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	m.StepsLeft = b - 1
	b1 = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = b1
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = e & 268435455
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(P) <= uint32(w) {
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = *(*int32)(unsafe.Add(a, uint32(aU+w<<2)))
	f = x + 12
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aV&1 == 0 {
		goto A
	}
	Y = l1 + 4
	Z = 1
	aa = f + y<<(uint(Z)%32)
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if a6 != Z {
		D = f
		goto g
	}
	if y == 0 {
		goto B
	}
	n = f
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(ab) <= 255 {
		goto D
	}
	m.StepsLeft = b - 1
	bd = Fn5134(m, l1)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		D = n
		goto g
	}
	o = 0
b:
	m.StepsLeft = b
	return o
A:
	Q = f + y
	c = Q - f
	R = l1 + 4
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if aW == 1 {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(a2-g) < uint32(c) {
		goto F
	}
	T = g
G:
	z = T + c
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = z
	if uint32(z) < uint32(g) {
		goto H
	}
	if f != 0 {
		goto I
	}
	s = 1
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if U != 0 {
		goto K
	}
	V = 2
L:
	W = g<<1 + V
	if uint32(c) <= 15 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn315(m, s, c, W, z-g)
	a = m.M
	b = m.StepsLeft
e:
	C = 1
h:
	m.StepsLeft = b
	return C
H:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aX) < uint32(c+g) {
		goto N
	}
	S = g
O:
	if c != 0 {
		goto P
	}
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = a1 + c
	goto e
N:
	m.StepsLeft = b - 1
	aY = Fn1105(m, R, c)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		S = aZ
		goto O
	}
	C = 0
	goto h
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	base.MemoryCopy(m, a0+S, f, c)
	goto Q
F:
	m.StepsLeft = b - 1
	a3 = Fn1106(m, R, c)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		T = a4
		goto G
	}
	C = 0
	goto h
I:
	s = f
	goto J
K:
	V = U
	goto L
M:
	if f == Q {
		goto e
	}
	A = W
	B = s
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(a5)
	X = B + 1
	if uint32(X) < uint32(c+s) {
		A = A + 2
		B = X
		goto R
	}
	goto e
i:
	o = 1
	goto b
g:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = aa - D
	E = int32(uint32(ag) >> 1)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(be) < uint32(E+ah) {
		goto S
	}
	ai = ah
T:
	aj = ag & -2
	if aj != 0 {
		goto U
	}
V:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bi + E
	goto i
B:
	o = 1
	goto b
D:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ac == a7 {
		goto W
	}
	ad = ab
	ae = ac
X:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(bb+ae))) = uint8(ad)
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bc + 1
	af = n + 2
	if uint32(af) < uint32(aa) {
		n = af
		goto C
	}
	goto i
W:
	m.StepsLeft = b - 1
	a8 = Fn1105(m, Y, 1)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		ad = ba
		ae = a9
		goto X
	}
	o = 0
	goto b
S:
	m.StepsLeft = b - 1
	bf = Fn1106(m, Y, E)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		ai = bg
		goto T
	}
	o = 0
	goto b
U:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	base.MemoryCopy(m, bh+ai<<1, D, aj)
	goto V
Y:
	aJ = l1 + 4
	aK = e & 255
	bO = base.I32_div_u_s(aK, int32(100))
	K = 48
	aL = bO | K
	L = 10
	aM = base.I32_div_u_s(aK, L)
	bP = base.I32_rem_u_s(aM, L)
	aN = bP | K
	aO = e - aM*L | K
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if bQ == 1 {
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bW-l) <= 2 {
		goto aa
	}
	aQ = l
ab:
	aR = aQ + 3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aR
	if uint32(aR) < uint32(l) {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aS != 0 {
		goto ac
	}
	aT = 2
ad:
	O = l<<1 + aT
	bZ = aO & 255
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(bZ)
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(aN)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aL)
	m.StepsLeft = b
	return 1
l:
	if F != 536936448 {
		goto ae
	}
	at = l1 + 4
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if bu == 1 {
		goto af
	}
	if u == au {
		goto ag
	}
	aw = u
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = e & 255
	*(*uint16)(unsafe.Add(a, uint32(bA+aw<<1))) = uint16(bB)
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bC + ax
	m.StepsLeft = b
	return ax
ae:
	if F != 536870912 {
		goto Y
	}
	ak = e & 65535 * 12
	j = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[21])))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[20])))
	al = j + bj
	d = al - j
	am = l1 + 4
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if bk == 1 {
		goto aj
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bq-h) < uint32(d) {
		goto ak
	}
	ao = h
al:
	G = ao + d
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = G
	if uint32(G) < uint32(h) {
		goto am
	}
	if j != 0 {
		goto an
	}
	t = 1
ao:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ap != 0 {
		goto ap
	}
	aq = 2
aq:
	ar = h<<1 + aq
	if uint32(d) <= 15 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn315(m, t, d, ar, G-h)
	a = m.M
	b = m.StepsLeft
f:
	J = 1
j:
	m.StepsLeft = b
	return J
am:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bl) < uint32(d+h) {
		goto as
	}
	an = h
at:
	if d != 0 {
		goto au
	}
av:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bp + d
	goto f
as:
	m.StepsLeft = b - 1
	bm = Fn1105(m, am, d)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		an = bn
		goto at
	}
	J = 0
	goto j
au:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	base.MemoryCopy(m, bo+an, j, d)
	goto av
ak:
	m.StepsLeft = b - 1
	br = Fn1106(m, am, d)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		ao = bs
		goto al
	}
	J = 0
	goto j
an:
	t = j
	goto ao
ap:
	aq = ap
	goto aq
ar:
	if j == al {
		goto f
	}
	H = ar
	I = t
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bt)
	as = I + 1
	if uint32(as) < uint32(d+t) {
		H = H + 2
		I = as
		goto aw
	}
	goto f
af:
	if u == au {
		goto ax
	}
	av = u
ay:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(av+bx))) = uint8(e)
	goto ai
ax:
	m.StepsLeft = b - 1
	bv = Fn1105(m, at, 1)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = bw
	goto ay
ag:
	m.StepsLeft = b - 1
	by = Fn1106(m, at, 1)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = bz
	goto ah
m:
	q = p | 48
	goto c
n:
	aA = 36
	goto o
p:
	r = i | 48
	goto d
q:
	aB = 36
	goto r
s:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bE) < uint32(k+2) {
		goto az
	}
	aD = k
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bI = q&255 | r<<8
	*(*uint16)(unsafe.Add(a, uint32(aD+bH))) = uint16(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bJ + 2
	m.StepsLeft = b
	return 1
az:
	m.StepsLeft = b - 1
	bF = Fn1105(m, aC, 2)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = bG
	goto aA
t:
	m.StepsLeft = b - 1
	bL = Fn1106(m, aC, 2)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = bM
	goto u
w:
	aH = aG
	goto x
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(bR) < uint32(l+3) {
		goto aB
	}
	aP = l
aC:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = aP + bU
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(N)+1)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aL)
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bV + 3
	m.StepsLeft = b
	return 1
aB:
	m.StepsLeft = b - 1
	bS = Fn1105(m, aJ, 3)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = bT
	goto aC
aa:
	m.StepsLeft = b - 1
	bX = Fn1106(m, aJ, 3)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aQ = bY
	goto ab
ac:
	aT = aS
	goto ad
}
func Fn3401(m *base.Module, l0 int32, l1 int32) {
	var g uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a0, h, e, j, ag, a1, ah, ai, k, a2, aj, ak, al, am, z int32
	var A, B, C, D, a3, E, l, a4, F, G, a5, H, an, a6, a7, a8 int32
	var a9, ao, ba, d, I, ap, bb, n, bc, bd, be, bf, J, o, aq, bg int32
	var ar, as, p, bh, at, au, av, aw, K, L, N, ax, O, bi, P, q int32
	var bj, Q, R, bk, bl, f, r, bm, S, ay, az, bn, bo, aA, bp, c int32
	var aB, aC, bq, aD, br, s, bs, bt, bu, aE, bv, bw, aF, aG, t, T int32
	var bx, by, U, u, aH, bz, aI, aJ, v, bA, aK, aL, aM, aN, V, W int32
	var X, aO, Y, bB, Z, w, bC, aa, ab, bD, aP, bE, bF, bG, aQ, bH int32
	var aR, bI, aS, bJ, bK, aT, bL, bM, aU, bN, bO, bP, bQ, ac, bR, bS int32
	var aV, bT, aW, bU, bV, aX, bW, bX, aY, bY, bZ, b0, b1, ad, b2, b3 int32
	var aZ, b4 int32
	var ae, x, y, af int64
	_, _, _, _, _, _, _, _, _ = a4, bj, bm, bq, bC, bR, bT, b2, b4
	i = 0
	a0 = m.G0
	h = a0 - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = j & 128
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = j & 15
	if ah == i {
		A = i
		B = i
		goto b
	}
	ai = m.G1
	k = ai + 52
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a2 != aj&1073741823 {
		F = 63
		goto c
	}
	if j&3 != 1 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ak == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ak - 1
	G = 0
o:
	if G == 0 {
		goto p
	}
	aR = G
q:
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(bI+40))) = aR
r:
	aW = 8530192
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU+40)))
	m.StepsLeft = b - 1
	aX = Fn927(m, bV)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, _consts[22]))
	if bW < 0 {
		goto s
	}
	m.StepsLeft = b - 1
	bX = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aY = bX
t:
	bY = *(*int32)(unsafe.Add(a, _consts[23]))
	bZ = *(*int32)(unsafe.Add(a, _consts[24]))
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if b0 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	b1 = Fn1018(m, aW)
	a = m.M
	b = m.StepsLeft
	ad = 25925896
	m.StepsLeft = b - 1
	b2 = Fn985(m, aW, b1, 1, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ad)
	a = m.M
	b = m.StepsLeft
u:
	m.StepsLeft = b - 1
	b3 = Fn1018(m, aX)
	a = m.M
	b = m.StepsLeft
	aZ = 25925896
	m.StepsLeft = b - 1
	b4 = Fn985(m, aX, b3, 1, aZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = bZ
	*(*int32)(unsafe.Add(a, _consts[23])) = bY
	if base.B2i32(aY == 0) == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aS = 8530256
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+40)))
	m.StepsLeft = b - 1
	aT = Fn927(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, _consts[22]))
	if bL < 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bM = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aU = bM
y:
	bN = *(*int32)(unsafe.Add(a, _consts[23]))
	bO = *(*int32)(unsafe.Add(a, _consts[24]))
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if bP == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bQ = Fn1018(m, aS)
	a = m.M
	b = m.StepsLeft
	ac = 25925896
	m.StepsLeft = b - 1
	bR = Fn985(m, aS, bQ, 1, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ac)
	a = m.M
	b = m.StepsLeft
z:
	m.StepsLeft = b - 1
	bS = Fn1018(m, aT)
	a = m.M
	b = m.StepsLeft
	aV = 25925896
	m.StepsLeft = b - 1
	bT = Fn985(m, aT, bS, 1, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = bO
	*(*int32)(unsafe.Add(a, _consts[23])) = bN
	if base.B2i32(aU == 0) == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(bH+40))) = aQ
	goto d
C:
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(bG+40))) = ab
	goto r
D:
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(bF+40))) = aG
	goto d
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8610131
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(bE+40))) = ap
	goto d
c:
	G = F
	goto o
b:
	C = e + 4
J:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	a3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(D), base.Ui32(A)))
	if D != a3 {
		goto J
	}
	E = 0
	if base.B2i32(ah == E)|base.B2i32(ag == E) == E {
		goto K
	}
L:
	l = 0
	if base.B2i32(a1 == l)&base.B2i32(l <= D) != 0 {
		F = l
		goto c
	}
	a4 = base.AtomicNotify(m, C, int32(0), int32(1))
	F = l
	goto c
i:
	if ag != 0 {
		goto M
	}
N:
	al = aj << 1 & (j << 29) >> 31 & 2147483647
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(am))) = z
	if z == ai+124 {
		A = al
		B = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z-4))) = am
	A = al
	B = k
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = e + 16
	goto N
K:
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = 0
	goto L
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a5 != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = d + 4472
	m.StepsLeft = b - 1
	ap = Fn1044(m, I)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto I
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+56))))
	if bb != 0 {
		goto a
	}
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))))
	if bc != 1 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)+2940))
	be = *(*int32)(unsafe.Add(a, uint32(n)+2944))
	if uint32(be) <= uint32(bd) {
		goto a
	}
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+2660))))
	if uint32(bf) < 4194304 {
		goto a
	}
	J = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	aq = o & 128
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	ar = o & 15
	if ar == J {
		L = J
		N = J
		goto e
	}
	as = m.G1
	p = as + 52
	bh = *(*int32)(unsafe.Add(a, uint32(p)+20))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if bh != at&1073741823 {
		Q = 63
		goto f
	}
	if o&3 != 1 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if au == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = au - 1
	R = 0
R:
	if R != 0 {
		aR = R
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, _consts[32]))
	bl = base.I32_rem_u_s(int32(1048576), bk)
	if bl != 0 {
		goto H
	}
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	r = 1048576
	bm = base.B2i32(uint32(r) < uint32(f))
	if uint32(r) < uint32(f) {
		goto S
	}
	S = r
T:
	ay = 1048576
	if uint32(ay) <= uint32(f) {
		goto U
	}
	az = f
V:
	bn = base.I32_rem_u_s(S, az)
	if bn != 0 {
		goto G
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aA
	m.StepsLeft = b - 1
	bp = Fn1066(m, h+12, S, 1048576)
	a = m.M
	b = m.StepsLeft
	if bp == aA {
		goto W
	}
	m.StepsLeft = b - 1
	aB = Fn1044(m, I)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto a
	}
	aQ = aB
	goto j
O:
	H = 0
	an = i
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+H)))
	a8 = *(*int32)(unsafe.Add(a, _consts[34]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+324))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, a7)
	a = m.M
	b = m.StepsLeft
	ao = an + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ao) < uint32(ba) {
		H = H + 4
		an = ao
		goto X
	}
	goto P
a:
	U = 0
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	aH = u & 128
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	aI = u & 15
	if aI == U {
		W = U
		X = U
		goto g
	}
	aJ = m.G1
	v = aJ + 52
	bA = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if bA != aK&1073741823 {
		aa = 63
		goto h
	}
	if u&3 != 1 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if aL == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = aL - 1
	ab = 0
Y:
	if ab != 0 {
		goto C
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aP = Fn1044(m, bD)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		aQ = aP
		goto j
	}
	m.G0 = h + 16
	m.StepsLeft = b
	return
f:
	R = Q
	goto R
e:
	ax = d + 4476
Z:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	bi = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ax))), base.Ui32(O), base.Ui32(L)))
	if O != bi {
		goto Z
	}
	P = 0
	if base.B2i32(ar == P)|base.B2i32(aq == P) == P {
		goto aa
	}
ab:
	q = 0
	if base.B2i32(bg == q)&base.B2i32(q <= O) != 0 {
		Q = q
		goto f
	}
	bj = base.AtomicNotify(m, ax, int32(0), int32(1))
	Q = q
	goto f
k:
	if aq != 0 {
		goto ac
	}
ad:
	av = at << 1 & (o << 29) >> 31 & 2147483647
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(aw))) = K
	if K == as+124 {
		L = av
		N = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(K-4))) = aw
	L = av
	N = p
	goto e
ac:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = d + 4488
	goto ad
aa:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = 0
	goto ab
S:
	S = f
	goto T
U:
	az = ay
	goto V
m:
	aC = 1
	bq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bo)+2272)), base.Ui32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int32)(unsafe.Add(a, uint32(aD)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	bs = 65281
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	base.MemoryFill(m, c - -64, s, int32(16192))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 252
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if bt != aC {
		goto n
	}
	bu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD)+2832))))
	if bu != 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, _consts[32]))
	bv = base.I32_rem_u_s(c+16384, aE)
	if bv != 0 {
		goto F
	}
	bw = base.I32_rem_u_s(int32(1032192), aE)
	if bw != 0 {
		goto E
	}
	ae = -1
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = 1152921504606846975
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = x
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = x
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = x
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = x
	aF = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 252
	m.StepsLeft = b - 1
	aG = Fn1044(m, I)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto D
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	if T != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bx + 1
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+56))))
	if by == 0 {
		goto Q
	}
	goto a
ah:
	base.MemoryFill(m, c, int32(0), int32(1048576))
	goto m
W:
	c = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(r) < uint32(f) {
		goto ah
	}
	base.MemoryFill(m, c, int32(0), int32(16384))
	goto m
n:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = y
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = y
	af = -1
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = af
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = af
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = af
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = 1152921504606846975
	aF = 252
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = c
	goto ag
h:
	ab = aa
	goto Y
g:
	aO = d + 4476
ai:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	bB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aO))), base.Ui32(Y), base.Ui32(W)))
	if Y != bB {
		goto ai
	}
	Z = 0
	if base.B2i32(aI == Z)|base.B2i32(aH == Z) == Z {
		goto aj
	}
ak:
	w = 0
	if base.B2i32(bz == w)&base.B2i32(w <= Y) != 0 {
		aa = w
		goto h
	}
	bC = base.AtomicNotify(m, aO, int32(0), int32(1))
	aa = w
	goto h
l:
	if aH != 0 {
		goto al
	}
am:
	aM = aK << 1 & (u << 29) >> 31 & 2147483647
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(aN))) = V
	if V == aJ+124 {
		W = aM
		X = v
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(V-4))) = aN
	W = aM
	X = v
	goto g
al:
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = d + 4488
	goto am
aj:
	*(*int32)(unsafe.Add(a, uint32(X)+80)) = 0
	goto ak
x:
	aU = 0
	goto y
A:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto B
s:
	aY = 0
	goto t
v:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn3433(m *base.Module, l0 int32, l1 int32) int32 {
	var ao uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ap, d, F, G, H, aq, ar, as, b, at, au, av, aw, ax, ay, az int32
	var aA, I, aB, aC, J, aD, aE, f, aF, aG, aH, K, L, N, O, aI int32
	var P, o, p, Q, g, h, R, q, aJ, S, r, s, T, i, j, U int32
	var t, V, W, aK, aL, aM, e, u, k, X, aN, Y, Z, l, aO, aa int32
	var ab, ac, ad, v, w, x, y, z, aP, A, n, aQ, B, C, aR, aS int32
	var aT, ae, af, aU, aV, ag, aW, aX, ah, aY, aZ, a0, a1, D, a2, a3 int32
	var ai, a4, a5, aj, ak, a6, a7, al, a8, a9, am, ba, bb, bc, bd, E int32
	var be, bf, an, bg int32
	_, _, _, _, _, _ = aL, aQ, a2, a4, be, bg
	ap = m.G0
	d = ap - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	G = F + 4472
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	m.StepsLeft = c - 1
	H = Fn1044(m, G)
	a = m.M
	c = m.StepsLeft
	if H == 0 {
		goto f
	}
	aT = m.G1
	ae = 40
	*(*int32)(unsafe.Add(a, uint32(aT+ae))) = H
	af = 8530256
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU+ae)))
	m.StepsLeft = c - 1
	ag = Fn927(m, aV)
	a = m.M
	c = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	if aW < 0 {
		goto g
	}
	m.StepsLeft = c - 1
	aX = Fn1027(m, 25925896)
	a = m.M
	c = m.StepsLeft
	ah = aX
h:
	aY = *(*int32)(unsafe.Add(a, _consts[23]))
	aZ = *(*int32)(unsafe.Add(a, _consts[24]))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if a0 == 0 {
		goto i
	}
	m.StepsLeft = c - 1
	a1 = Fn1018(m, af)
	a = m.M
	c = m.StepsLeft
	D = 25925896
	m.StepsLeft = c - 1
	a2 = Fn985(m, af, a1, 1, D)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 58, D)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 32, D)
	a = m.M
	c = m.StepsLeft
i:
	m.StepsLeft = c - 1
	a3 = Fn1018(m, ag)
	a = m.M
	c = m.StepsLeft
	ai = 25925896
	m.StepsLeft = c - 1
	a4 = Fn985(m, ag, a3, 1, ai)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 10, ai)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = aZ
	*(*int32)(unsafe.Add(a, _consts[23])) = aY
	if base.B2i32(ah == 0) == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a5 = m.G1
	aj = 40
	*(*int32)(unsafe.Add(a, uint32(a5+aj))) = C
	ak = 8530192
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+aj)))
	m.StepsLeft = c - 1
	al = Fn927(m, a7)
	a = m.M
	c = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a8 < 0 {
		goto m
	}
	m.StepsLeft = c - 1
	a9 = Fn1027(m, 25925896)
	a = m.M
	c = m.StepsLeft
	am = a9
n:
	ba = *(*int32)(unsafe.Add(a, _consts[23]))
	bb = *(*int32)(unsafe.Add(a, _consts[24]))
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if bc == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	bd = Fn1018(m, ak)
	a = m.M
	c = m.StepsLeft
	E = 25925896
	m.StepsLeft = c - 1
	be = Fn985(m, ak, bd, 1, E)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 58, E)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 32, E)
	a = m.M
	c = m.StepsLeft
o:
	m.StepsLeft = c - 1
	bf = Fn1018(m, al)
	a = m.M
	c = m.StepsLeft
	an = 25925896
	m.StepsLeft = c - 1
	bg = Fn985(m, al, bf, 1, an)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 10, an)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = bb
	*(*int32)(unsafe.Add(a, _consts[23])) = ba
	if base.B2i32(am == 0) == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aq)
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = c - 1
	b = Fn3399(m, as, d)
	a = m.M
	c = m.StepsLeft
	if b != 0 {
		goto t
	}
u:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aM != 0 {
		goto v
	}
w:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if aR == 1 {
		goto x
	}
y:
	m.G0 = d + 16
	m.StepsLeft = c
	return base.B2i32(b != 0)
t:
	at = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if aA == 0 {
		goto z
	}
a:
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	aB = base.I32_rem_u_s(b, I)
	if aB != 0 {
		goto s
	}
	aC = base.I32_rem_u_s(int32(1048576), I)
	if aC != 0 {
		goto r
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	aE = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	base.MemoryFill(m, b+12, f, int32(136))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+155)) = f
	base.MemoryFill(m, b+160, f, int32(113))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+293)))
	aG = base.B2i32(aF != f)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b)+152)), uint32(aG))
	if l1 != 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N != 0 {
		goto B
	}
	O = b | 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
C:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = b + 4096
	i = b + 1048560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if j == T {
		goto D
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(t&-2))) = t&1 | i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = i
	V = 164
F:
	W = V + l0
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aK | 65536
	aL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l0)+264)), base.Ui32(int32(1))))
	goto u
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	S = -2
	r = aJ & S
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(s&S)+16)) = s&1 | b
	goto C
d:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = b + 4096
	g = b + 1048560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == Q {
		goto G
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(q&-2))) = q&1 | g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = g
	V = 92
	goto F
I:
	aI = *(*int32)(unsafe.Add(a, uint32(K)+16))
	P = -2
	o = aI & P
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(p&P)+16)) = p&1 | b
	goto d
A:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+157)) = uint8(aH)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K != 0 {
		goto I
	}
	L = b | 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	goto d
G:
	R = g | 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = R
	goto H
D:
	U = i | 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = U
	goto E
v:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	X = k & 128
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = k & 15
	if Y == u {
		w = u
		x = u
		goto b
	}
	Z = m.G1
	l = Z + 52
	aO = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aO != aa&1073741823 {
		B = 63
		goto c
	}
	if k&3 != 1 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ab == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab - 1
	C = 0
J:
	if C != 0 {
		goto l
	}
	goto w
c:
	C = B
	goto J
b:
	y = e + 4
K:
	ao++
	if ao&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	aP = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(y))), base.Ui32(z), base.Ui32(w)))
	if z != aP {
		goto K
	}
	A = 0
	if base.B2i32(Y == A)|base.B2i32(X == A) == A {
		goto L
	}
M:
	n = 0
	if base.B2i32(aN == n)&base.B2i32(n <= z) != 0 {
		B = n
		goto c
	}
	aQ = base.AtomicNotify(m, y, int32(0), int32(1))
	B = n
	goto c
e:
	if X != 0 {
		goto N
	}
O:
	ac = aa << 1 & (k << 29) >> 31 & 2147483647
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(ad))) = v
	if v == Z+124 {
		w = ac
		x = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v-4))) = ad
	w = ac
	x = l
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = e + 16
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = 0
	goto M
x:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	Fn3397(m, aS)
	a = m.M
	c = m.StepsLeft
	goto y
g:
	ah = 0
	goto h
j:
	m.StepsLeft = c - 1
	Fn1028(m, 25925896)
	a = m.M
	c = m.StepsLeft
	goto k
m:
	am = 0
	goto n
p:
	m.StepsLeft = c - 1
	Fn1028(m, 25925896)
	a = m.M
	c = m.StepsLeft
	goto q
}
func Fn3441(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c, d, al, n, h, x, am, o, i, an, p, ao, e, ap, j int32
	var aq, ar, as, at, au, f, y, z, G, k, q, av, A, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, H, l, r, aG, B, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, I, J, K, L, aR, aS, aT, N, O, aU int32
	var aV, aW, P, Q, R, S, C, aX, aY, aZ, a0, T, U, V, a1, a2 int32
	var W, g, s, a3 int32
	var X, a4, a5, Y, a6, a7, Z, aa, ab, t, D, ac, ad, ae, af, u int64
	var v, ag, ah, ai, E, aj, F, w int64
	ak = m.G0
	c = ak - 80
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if d != 0 {
		goto i
	}
	n = 0
j:
	h = d + n<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	x = h + n*24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if d == 0 {
		p = h
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1 < uint32(am) {
		p = h
		goto e
	}
	o = d + 4
	i = n<<2 + d + 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(i) {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(an) < 2 {
		o = o + 4
		i = i + 24
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	p = i
e:
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 - -64
	if p != x {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn3457(m, c+4)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	n = int32(1) << (uint(32-al) % 32)
	goto j
m:
	e = p
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ap)
	j = e + 8
	if uint64(X) <= 18446743571198377983 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8424537
	a5 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a5
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 63
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 76
	m.StepsLeft = b - 1
	Fn3522(m, c+40, c - -64, c+28)
	a = m.M
	b = m.StepsLeft
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if as == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if Y == a6 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = Y
f:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	a7 = *(*int64)(unsafe.Add(a, uint32(e)))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(au)
	if at != 0 {
		u = a7
		goto g
	}
	Z = *(*int64)(unsafe.Add(a, uint32(j)))
	aa = base.I64_extend_i32_u(j | 1)
	if Z != aa {
		goto q
	}
r:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn3456(m, aV, c+4)
	a = m.M
	b = m.StepsLeft
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(aW)
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = a1 + 24
	s = a2 + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(W) <= uint32(g) {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(a3) < 2 {
		g = g + 24
		s = s + 4
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if g != W {
		e = g
		goto o
	}
	goto n
g:
	if X == u {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(j)))
	ag = base.I64_extend_i32_u(j | 1)
	if v == ag {
		goto c
	}
	P = base.I32_wrap_i64(v)
	if v&1 == 0 {
		goto u
	}
	Q = P & -2
v:
	R = Q
	ah = v
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = -523986010112
	S = base.I32_wrap_i64(ah)&-2 + 32
	E = *(*int64)(unsafe.Add(a, uint32(S)))
	if E&-4294967296 == ai {
		F = ai
		goto h
	}
	aj = E & 4294967295
	C = base.I32_wrap_i64(E)
	aX = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if aX == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C-8)))
	T = a0 & 3
y:
	if T == 0 {
		F = aj | -498216206336
		goto h
	}
	F = aj | -485331304448
h:
	w = *(*int64)(unsafe.Add(a, uint32(R)))
	if u != F {
		goto z
	}
A:
	U = base.I32_wrap_i64(w)
	if w&1 == 0 {
		goto B
	}
	V = U & -2
C:
	if w != ag {
		R = V
		ah = w
		goto w
	}
	goto c
p:
	a4 = *(*int64)(unsafe.Add(a, uint32(e)))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aq)
	u = a4
	goto g
q:
	ab = Z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = base.I32_wrap_i64(ab) & -2
	t = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if t&-4294967296 != -523986010112 {
		goto E
	}
F:
	I = f + 32
	ae = *(*int64)(unsafe.Add(a, uint32(I)))
	if ae&-4294967296 != -523986010112 {
		goto G
	}
H:
	af = *(*int64)(unsafe.Add(a, uint32(j)))
	if af != aa {
		ab = af
		goto D
	}
	goto r
E:
	D = *(*int64)(unsafe.Add(a, uint32(f+24)))
	y = base.I32_wrap_i64(t)
	if y&1 == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(y&-2)+8)) = D
J:
	z = base.I32_wrap_i64(D)
	if z&1 == 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(z&-2))) = t
L:
	G = f + 16
	ac = *(*int64)(unsafe.Add(a, uint32(G)))
	if uint64(ac) < 18446743571198377984 {
		goto a
	}
	k = base.I32_wrap_i64(ac)
	q = k & -1048576
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if av != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+32))
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if aw == 0 {
		goto a
	}
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(ax)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if ay == 1 {
		goto M
	}
N:
	aD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, aD, k, aF)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(G))) = -523986010112
	H = f + 24
	ad = *(*int64)(unsafe.Add(a, uint32(H)))
	if uint64(ad) < 18446743571198377984 {
		goto b
	}
	l = base.I32_wrap_i64(ad)
	r = l & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if aG != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if aH == 0 {
		goto b
	}
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(aI)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if aJ == 1 {
		goto O
	}
P:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, aO, l, aQ)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(H))) = -523986010112
	goto F
I:
	m.StepsLeft = b - 1
	Fn3449(m, y, D)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn3448(m, z, t)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+68))
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB+172)))
	if aA != aC {
		goto a
	}
	goto N
O:
	aK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM+172)))
	if aL != aN {
		goto b
	}
	goto P
G:
	J = 0
	K = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	L = *(*int32)(unsafe.Add(a, uint32(K&-1048576)+32))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if base.B2i32(base.I32_wrap_i64(ae) == J)|base.B2i32(aR == J) != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	N = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+36))
	if O == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, aU, f)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(I))) = -523986010112
	goto H
u:
	Q = P + 16
	goto v
x:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[54])))
	T = aZ
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(S))) = u & 4294967295
	goto A
B:
	V = U + 16
	goto C
}
func Fn3784(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, n, aq, f, ar, o, H, r, as, at, k, au, av, aw, e, I int32
	var x, J, K, ax, ay, L, az, aA, aB, y, l, aC, N, z, O, aD int32
	var aE, P, aF, p, h, s, Q, aG, aH, R, aI, aJ, S, T, U, c int32
	var aK, aL, aM, aN, t, A, u, V, W, X, i, aO, aP, aQ, aR, Y int32
	var aS, B, Z, aa, aT, aU, ab, aV, C, aW, aX, d, j, q, aY, ac int32
	var ad, D, ae, v, aZ, a0, a1, a2, a3, af, ag, a4, ah, a5, a6, ai int32
	var a7, aj, a8, a9, E, ba, ak, bb, bc, al, bd, F, be, bf, bg, bh int32
	var am, an, bi, bj, bk, bl, bm, w, bn, bo, g, G, bp int32
	var ao, bq int64
	ap = m.G0
	n = ap - 16
	m.G0 = n
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	f = Fn6878(m, l1, aq)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l1-8)))
	o = ar & -4
	H = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = (H+1)&16777215 | H&-16777216
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	if as != 0 {
		goto d
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1307)))
	if at != 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	au = *(*int32)(unsafe.Add(a, uint32(k)+152))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-1048576)+9)))
	if uint32(l1&1048575|av<<20) <= uint32(au) {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aw&-536870912 == 1073741824 {
		goto j
	}
	e = r + 1544
k:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	x = I + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	K = x + J
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(K) <= uint32(ax) {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+68))
	y = 0
	l = *(*int32)(unsafe.Add(a, uint32(aB)+80))
	m.StepsLeft = b - 1
	aC = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if aC != 99 {
		p = y
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	z = N + 8
	O = J + z
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(aD) < uint32(O) {
		p = y
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(N))) = y | e
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = aE + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	if P != 200 {
		p = z
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = e
	p = z
e:
	if p != 0 {
		c = p
		goto a
	}
d:
	if 45 <= uint32(f) {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(r+f<<2)+392))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if uint32(s) < uint32(Q) {
		goto n
	}
	if s == 0 {
		goto o
	}
	R = h + Q
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aI)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(R)+2)))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aJ)
p:
	S = h + s
	if S != 0 {
		c = S
		goto a
	}
o:
	T = 0
	m.StepsLeft = b - 1
	U = Fn3394(m, r+208, f, T)
	a = m.M
	b = m.StepsLeft
	if U == T {
		goto q
	}
	c = U
a:
	aK = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if aK != 0 {
		goto r
	}
s:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	t = *(*int32)(unsafe.Add(a, uint32(aN)))
	if t == 25358736 {
		i = 16
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494080 <= uint32(t)) != 0 {
		i = A
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if base.B2i32(ao&-4294967296 == -523986010112)|base.B2i32(base.I32_wrap_i64(ao) != l1+48) != 0 {
		i = A
		goto b
	}
	u = base.I32_div_s(t-25493792, int32(24))
	V = base.B2i32(int32(base.Ui32(int32(28671))>>(uint(u)%32))&1 == 0)
	if base.B2i32(14 < uint32(u))|V != 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1+16)+8))
	X = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[56])))
	if 96 < uint32(W*X) {
		i = A
		goto b
	}
	if base.B2i32(14 < uint32(u))|V != 0 {
		goto u
	}
	i = W*X + 48
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aO + i
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aP + 1
	if i != 0 {
		goto v
	}
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if aR&16 != 0 {
		goto x
	}
y:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if am == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	bi = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bi + bj
g:
	bk = c | 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(bk))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	m.G0 = n + 16
	m.StepsLeft = b
	return c
u:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bo = m.G0
	g = bo - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8572203
	G = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, G, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	bp = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn973(m, bp, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = G
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bm = m.G0
	w = bm - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	m.StepsLeft = b - 1
	bn = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bn
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = o
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = ay + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	if L != 200 {
		c = x
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = e
	c = x
	goto a
n:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	aH = s + aG
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aH)
	goto p
r:
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(aL)
	goto s
v:
	base.MemoryCopy(m, c, l1, i)
	goto w
x:
	Y = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = aS - 16
	bq = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if bq == 1 {
		C = Y
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	aa = Z<<3 + 16
	m.StepsLeft = b - 1
	aT = Fn3700(m, n+12, c, aa)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		C = Y
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ab = aU + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	if Z != 0 {
		goto z
	}
A:
	C = aa
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aW + C
	aX = m.G0
	d = aX - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(j == 25516576)|base.B2i32(j == 25516600) != 0 {
		F = 0
		goto f
	}
	q = j - 16
	aY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = q - int32(uint32(ac)>>18)&16376
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	D = int32(uint32(ac) >> 21)
	ae = aY + D + 2
	v = ae << 3
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 != 25358736 {
		goto i
	}
	if base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(f)%32))&1 == 0)|base.B2i32(28 <= uint32(f)) != 0 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[58])))
	if uint32(a2) < uint32(ae) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	if v != 0 {
		goto C
	}
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = a3 + D<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	ag = af - 16
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a4 | 1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if a5 != 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	ai = d + 12
	m.StepsLeft = b - 1
	a7 = Fn3688(m, a6+776, ai, ai, d+8)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8458847)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ab
	goto A
F:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F + be
	goto y
G:
	m.StepsLeft = b - 1
	Fn6691(m, 8458847)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = d + 16
	goto F
c:
	F = v
	goto f
i:
	aj = 0
	m.StepsLeft = b - 1
	a8 = Fn3700(m, d+4, c, v)
	a = m.M
	b = m.StepsLeft
	if a8 == aj {
		F = aj
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = a9 + D<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 16
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ba & -2
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bb != 0 {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	al = d + 12
	m.StepsLeft = b - 1
	bd = Fn3688(m, bc+776, al, al, d+8)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto G
	}
	goto c
C:
	base.MemoryCopy(m, c+16, ad, v)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	goto c
}
func Fn3839(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bj, d, e, bk, r, z, s, bl, k, l, bm, t, n, c, f int32
	var u, A, ag, bn, bo, bp, bq, ah, ai, br, bs, bt, bu, bv, bw, bx int32
	var by, B, bz, bA, bB, bC, bD, bE, aj, bF, bG, ak, al, am, C, an int32
	var bH, ao, v, D, ap, E, F, aq, ar, as, G, at, au, H, av, I int32
	var J, K, bI, aw, ax, L, bJ, ay, az, aA, N, O, P, bK, Q, R int32
	var w, o, bL, aB, bM, aC, aD, bN, S, aE, aF, bO, T, U, aG, aH int32
	var g, aI, bP, x, aJ, aK, bQ, aL, bR, aM, bS, aN, y, aO, bT, aP int32
	var aQ, aR, aS, aT, aU, i, aV, j, aW, V, W, aX, X, aY, aZ, a0 int32
	var Y, a1, a2, Z, a3, a4, aa, ab, a5, a6, a7, a8, p, h, a9, bU int32
	var bV, bW, bX, bY, ac, ad, ba, bb, bc, bZ, bd, be, b0, ae, b1, b2 int32
	var b3 int32
	var bf, bg, bh, bi, b4, b5, af int64
	_ = b3
	q = 0
	bj = m.G0
	d = bj - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e != 0 {
		goto g
	}
	r = q
h:
	z = e + r<<2
	s = z + r<<3
	if e == 0 {
		t = q
		n = z
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(bl) {
		goto i
	}
	k = r<<2 + e + 8
	l = e + 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(k) {
		t = l
		n = k
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(bm) < 2 {
		k = k + 8
		l = l + 4
		goto j
	}
	t = l
	n = k
c:
	if n == s {
		goto b
	}
	c = t
	f = n
	u = q
	A = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	if ag != 0 {
		goto l
	}
m:
	ai = f + 4
	br = *(*int32)(unsafe.Add(a, uint32(ai)))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bs)
	if br == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, l1, ai, 8452984)
	a = m.M
	b = m.StepsLeft
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bx)
	if bw != 0 {
		goto d
	}
o:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if by&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	N = u
	O = 1
	P = -1
e:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P + bK
	Q = N
	R = O
q:
	w = c + 4
	o = f + 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(o) {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bL) < 2 {
		w = w + 4
		o = o + 8
		goto r
	}
s:
	if o != s {
		c = w
		f = o
		u = Q
		A = R
		goto k
	}
	if Q&1 == 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf + 256
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 32 - base.I32_wrap_i64(bf)&255
	aD = int32(1) << (uint(aC) % 32)
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bN != 0 {
		goto t
	}
	S = 0
u:
	if uint32(aB+bM) < uint32(int32(uint32(S*3)>>2)) {
		goto a
	}
	aE = 2
	if uint32(aB) < uint32(int32(uint32(S)>>(uint(aE)%32))) {
		goto v
	}
	aF = aD
w:
	m.StepsLeft = b - 1
	bO = Fn3869(m, l0, aF, 0)
	a = m.M
	b = m.StepsLeft
	if bO != 2 {
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg + 256
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U == T {
		goto a
	}
	aG = 32 - base.I32_wrap_i64(bg)&255
	aH = int32(1) << (uint(aG) % 32)
	if 2 <= uint32(aG) {
		goto x
	}
	y = U
	aO = aH
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bT & -2
	aP = aO - 1
	if aP != 0 {
		y = y + 4
		aO = aP
		goto y
	}
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aR = base.I32_wrap_i64(bh) & 255
	aS = 32 - aR
	aT = aS
	aU = aR
	i = aQ
	aV = int32(1) << (uint(aS) % 32)
	j = T
	bi = bh
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 2
	V = i + j<<(uint(aW)%32)
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	aX = 0
	if base.B2i32(uint32(aW) <= uint32(W))&base.B2i32(W&1 == aX) == aX {
		goto B
	}
	X = int32(uint32(W) >> (uint(aU) % 32))
	aY = i + X<<2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ&1 != 0 {
		goto C
	}
	aa = X
	ab = aY
	a5 = aZ
D:
	if aa == j {
		goto f
	}
	a6 = 2
	a7 = i + aV<<(uint(a6)%32)
	a8 = 3
	p = a7 + aa<<(uint(a8)%32)
	h = a7 + j<<(uint(a8)%32)
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if uint32(a6) <= uint32(a5) {
		goto E
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bV
f:
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bX
	*(*int32)(unsafe.Add(a, uint32(ab))) = bW | 1
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = bY
	ad = j
	af = b5
F:
	if ac == 0 {
		goto a
	}
	ba = base.I32_wrap_i64(af) & 255
	bb = 32 - ba
	bc = int32(1) << (uint(bb) % 32)
	if uint32(ad) < uint32(bc) {
		aT = bb
		aU = ba
		i = ac
		aV = bc
		j = ad
		bi = af
		goto A
	}
a:
	if R == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bd = bZ << 2
	if 12 <= uint32(bd) {
		goto G
	}
	ae = 4
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b1 == 0 {
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if int32(uint32(ae)>>(uint(32-b2)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	b3 = Fn3869(m, l0, ae, 0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	r = int32(1) << (uint(32-bk) % 32)
	goto h
i:
	t = e
	n = z
	goto c
d:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if bA == bB {
		Q = u
		R = A
		goto q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bE&1 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
J:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bG - ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	am = 32 - al
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = -2
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = bH * -480352335
	if uint32(ao) <= uint32(ak) {
		goto K
	}
	v = ao & an
L:
	D = int32(uint32(v) >> (uint(al) % 32))
	ap = 2
	E = C + D<<(uint(ap)%32)
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(F) < uint32(ap) {
		goto M
	}
	ar = -1
	as = D
	G = 1
	at = E
	au = F
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = au | H
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = (as + G) & int32(int64(ar<<(uint(am)%32))^int64(ar))
	J = av + I<<2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(H) < uint32(K) {
		as = I
		G = G + H
		at = J
		au = K
		goto N
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aw = J
	ax = K
	L = av + int32(1)<<(uint(32-bI)%32)<<2 + I<<3
O:
	if ax == 1 {
		goto P
	}
	az = v
Q:
	*(*int32)(unsafe.Add(a, uint32(aw))) = az
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	aA = 1
	N = aA
	O = A
	P = aA
	goto e
l:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+12, 8453006)
	a = m.M
	b = m.StepsLeft
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ah)
	if bq == ah {
		goto o
	}
	goto m
n:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bt)
	goto d
p:
	B = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bz + B
	N = u
	O = B
	P = -1
	goto e
I:
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bF + aj
	goto J
K:
	v = an
	goto L
M:
	if C != 0 {
		goto R
	}
	aq = 0
S:
	aw = E
	ax = F
	L = C + aq<<2 + D<<3
	goto O
R:
	aq = int32(1) << (uint(am) % 32)
	goto S
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bJ - ay
	az = v | ay
	goto Q
t:
	S = aD
	goto u
v:
	aF = aE << (uint(aC) % 32)
	goto w
x:
	g = U
	aI = aH & -4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	x = -2
	*(*int32)(unsafe.Add(a, uint32(g))) = bP & x
	aJ = 4
	aK = g + aJ
	bQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bQ & x
	aL = g + 8
	bR = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bR & x
	aM = g + 12
	bS = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bS & x
	aN = aI - aJ
	if aN != 0 {
		g = g + 16
		aI = aN
		goto T
	}
	goto z
B:
	ac = i
	ad = j + 1
	af = bi
	goto F
C:
	a0 = -1
	Y = 1
	a1 = X
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	Z = (Y + a1) & int32(int64(a0<<(uint(aT)%32))^int64(a0))
	a3 = i + Z<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4&a2 != 0 {
		Y = Y + a2
		a1 = Z
		goto U
	}
	aa = Z
	ab = a3
	a5 = a4
	goto D
E:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	b4 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(h))) = b4
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	goto f
G:
	be = 1
	b0 = base.I32_div_u_s(bd|2, int32(3))
	ae = be << (uint(0-base.I32_clz(b0-be)) % 32)
	goto H
}
func Fn3874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aH, b, aI, l, aJ, x, O, P, d, aK, aL, y, n, g, o, aM int32
	var h, aN, z, aO, A, aP, aQ, f, aR, aS, aT, Q, aU, R, S, T int32
	var aV, aW, aX, aY, aZ, a0, a1, B, U, a2, a3, a4, a5, V, W, X int32
	var a6, C, Y, Z, t, p, aa, e, u, q, D, ab, a7, a8, a9, ba int32
	var ac, ad, bb, bc, E, ae, af, bd, be, ag, F, bf, bg, ah, ai, bh int32
	var bi, aj, i, ak, bj, bk, bl, al, bm, bn, bo, bp, am, bq, br, bs int32
	var bt, bu, an, bv, G, r, ao, j, v, w, ap, aq, H, ar, bw, as int32
	var bx, I, at, by, bz, J, K, au, k, av, aw, ax, bA, ay, bB, az int32
	var s, L, N, aA, aB, aC, bC, bD, aD, aE, aF, aG, bE int32
	var bF int64
	aH = m.G0
	b = aH - 160
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(aI)+100))
	if l != 0 {
		goto m
	}
	x = 0
n:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	switch O {
	case 0:
		P = O
		goto g
	case 1, 2:
		goto o
	case 3, 21:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	case 18:
		goto E
	case 19:
		goto F
	case 20:
		goto G
	case 22:
		goto H
	case 23:
		goto I
	case 24:
		goto J
	case 25:
		goto K
	case 26:
		goto L
	case 27:
		goto M
	case 28:
		goto N
	case 29:
		goto O
	case 30:
		goto P
	case 31:
		goto Q
	case 32:
		goto R
	case 33:
		goto S
	case 34:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601810
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+160))
	*(*int32)(unsafe.Add(a, uint32(l)+160)) = aJ + 1
	x = l + 160
	goto n
U:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8610047
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l != 0 {
		goto W
	}
X:
	m.G0 = b + 160
	m.StepsLeft = c
	return
a:
	if d == 135 {
		goto Y
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 1
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	if n < y {
		goto Z
	}
	g = n
aa:
	o = b + 132
	aM = m.G0
	h = aM - 400
	m.G0 = h
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+760)))
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(aN)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z != 0 {
		B = z
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(aO)+100))
	if A == 0 {
		B = z
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)+88))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+296))
	m.StepsLeft = c - 1
	f = Fn6592(m, h+8, A, aQ)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6603(m, f)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aR == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	aS = Fn6597(m, f)
	a = m.M
	c = m.StepsLeft
	if aS == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	aT = Fn6597(m, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	m.StepsLeft = c - 1
	aU = Fn6598(m, f, h+4)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aU
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if S < R {
		goto ab
	}
	T = S
ac:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 25432296
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+388)))
	if 3 <= uint32(aV) {
		goto ad
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+128))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+124))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	U = R
ae:
	m.G0 = h + 400
	if U != 0 {
		goto af
	}
ag:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25954156
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a6
	C = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	Y = 1
	Z = l4 + g<<(uint(Y)%32)
	if 60 < uint32(l5-g) {
		goto ah
	}
	t = l4 + l5<<(uint(Y)%32)
ai:
	if 60 < y {
		goto aj
	}
	p = l4
ak:
	aa = t - p
	e = b + 20
	if uint32(t) <= uint32(p) {
		i = n
		goto i
	}
	u = aa
	q = p
	D = n
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if uint32(ab) <= 255 {
		goto am
	}
	m.StepsLeft = c - 1
	bd = Fn5134(m, b+16)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = int32(uint32(u) >> 1)
	if uint32(be) < uint32(ag+F) {
		goto an
	}
	ah = ag
ao:
	ai = u & -2
	if ai != 0 {
		goto ap
	}
aq:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = bi + F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	i = aj
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bj == 1 {
		goto ar
	}
	if ak == i {
		goto as
	}
	am = i
at:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	br = 0
	*(*uint16)(unsafe.Add(a, uint32(bq+am<<1))) = uint16(br)
au:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs + 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if bt != 0 {
		goto U
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bu == 1 {
		goto av
	}
aw:
	G = 0
	bF = *(*int64)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = base.I32_wrap_i64(bF)
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = b + 40
	if v != w {
		goto ax
	}
	if r < 0 {
		s = G
		goto c
	}
	ap = v
	aq = r
ay:
	H = aq << 1
	m.StepsLeft = c - 1
	ar = Fn1061(m, H)
	a = m.M
	c = m.StepsLeft
	if ar != 0 {
		goto az
	}
	if j&1 == 0 {
		goto aA
	}
	as = j & -2
	bx = *(*int32)(unsafe.Add(a, uint32(as)+112))
	I = 0
	m.StepsLeft = c - 1
	at = Fn5610(m, bx, I, H, I, as)
	a = m.M
	c = m.StepsLeft
	if at == I {
		s = G
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = at
	K = by << 1
	au = bz
aB:
	if K != 0 {
		goto aC
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 171798691840
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	k = J
aE:
	av = ao - r
	if uint32(av) < 40 {
		goto aF
	}
	if uint32(av) <= uint32(int32(uint32(ao)>>2)) {
		goto aG
	}
	if r < 0 {
		goto j
	}
	aw = r << 1
	m.StepsLeft = c - 1
	ax = Fn1064(m, k, aw)
	a = m.M
	c = m.StepsLeft
	if ax != 0 {
		s = ax
		goto c
	}
	if j&1 == 0 {
		goto aH
	}
	ay = j & -2
	bB = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	m.StepsLeft = c - 1
	az = Fn5610(m, bB, 2, aw, k, ay)
	a = m.M
	c = m.StepsLeft
	if az != 0 {
		s = az
		goto c
	}
j:
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
aI:
	s = 0
c:
	L = s
k:
	N = L
aJ:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	if aA != 0 {
		goto aK
	}
aL:
	if N == 0 {
		goto b
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = int32(uint32(aa) >> (uint(aB) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g - (p-l4)>>(uint(aB)%32)
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn6544(m, bC, b+132, aC, d, b+12)
	a = m.M
	c = m.StepsLeft
b:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch bD - 1 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
	}
f:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, aG)
	a = m.M
	c = m.StepsLeft
	goto d
g:
	d = P
	goto a
o:
	P = 135
	goto g
T:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601810
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8611670
	base.Wasm_trap_unreachable()
	for {
	}
R:
	d = 588
	goto a
Q:
	d = 587
	goto a
P:
	d = 586
	goto a
O:
	d = 557
	goto a
N:
	d = 575
	goto a
M:
	d = 570
	goto a
L:
	d = 577
	goto a
K:
	d = 583
	goto a
J:
	d = 582
	goto a
I:
	d = 581
	goto a
H:
	d = 580
	goto a
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605637
	base.Wasm_trap_unreachable()
	for {
	}
D:
	d = 589
	goto a
G:
	d = 563
	goto a
F:
	d = 562
	goto a
C:
	d = 561
	goto a
B:
	d = 579
	goto a
A:
	d = 578
	goto a
z:
	d = 569
	goto a
y:
	d = 571
	goto a
x:
	d = 568
	goto a
w:
	d = 565
	goto a
v:
	d = 560
	goto a
u:
	d = 564
	goto a
t:
	d = 576
	goto a
s:
	d = 558
	goto a
r:
	d = 574
	goto a
q:
	d = 566
	goto a
p:
	d = 572
	goto a
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(aK)+72)) = uint8(aL)
	goto d
Z:
	g = y
	goto aa
aO:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	U = 1
	goto ae
h:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 25432296
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+388)))
	if 3 <= uint32(aY) {
		goto aO
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+128))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+124))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = a1
	goto e
ab:
	T = Q
	goto ac
af:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if a2 != 0 {
		goto aP
	}
	V = 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	W = g + V
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = W
	goto ag
aP:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if a4 == 0 {
		goto V
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = a5 + g
	goto aQ
ah:
	t = Z + 120
	goto ai
aj:
	p = Z - 120
	goto ak
am:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a7 == D {
		goto aR
	}
	ac = ab
	ad = D
aS:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*uint8)(unsafe.Add(a, uint32(ad+bb))) = uint8(ac)
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = bc + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	ae = 2
	af = q + ae
	if uint32(af) < uint32(t) {
		u = u - ae
		q = af
		D = E
		goto al
	}
	i = E
	goto i
aR:
	m.StepsLeft = c - 1
	a8 = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if a8 == 0 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = a9
	ad = ba
	goto aS
an:
	m.StepsLeft = c - 1
	bf = Fn1106(m, e, F)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ah = bg
	goto ao
ap:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, bh+ah<<1, q, ai)
	goto aq
ar:
	if ak == i {
		goto aT
	}
	al = i
aU:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(al+bm))) = uint8(bn)
	goto au
aT:
	m.StepsLeft = c - 1
	bk = Fn1105(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if bk == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = bl
	goto aU
as:
	m.StepsLeft = c - 1
	bo = Fn1106(m, e, 1)
	a = m.M
	c = m.StepsLeft
	if bo == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	am = bp
	goto at
av:
	an = 0
	m.StepsLeft = c - 1
	bv = Fn5134(m, b+16)
	a = m.M
	c = m.StepsLeft
	if bv == an {
		N = an
		goto aJ
	}
	goto aw
ax:
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 171798691840
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	if v != 0 {
		k = v
		goto aE
	}
	ap = w
	aq = G
	goto ay
az:
	J = ar
	K = H
	au = ap
	goto aB
aA:
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+73)) = uint8(bw)
	goto aI
aC:
	base.MemoryCopy(m, J, au, K)
	goto aD
aF:
	L = k
	goto k
aG:
	L = k
	goto k
aH:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+73)) = uint8(bA)
	goto j
aK:
	m.StepsLeft = c - 1
	Fn1062(m, aA)
	a = m.M
	c = m.StepsLeft
	goto aL
l:
	m.StepsLeft = c - 1
	Fn1062(m, aF)
	a = m.M
	c = m.StepsLeft
	goto f
aN:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aE == C {
		goto f
	}
	aF = aE
	goto l
aM:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD != C {
		aF = aD
		goto l
	}
	goto f
W:
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bE - 1
	goto X
}
func Fn4758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, e, T, U, c, V, W, X, p, Y, d, Z, q, aa, ab, ac int32
	var r, ad, ae, h, af, ag, ah, s, f, t, ai, aj, ak, u, al, am int32
	var an, v, ao, ap, i, aq, ar, as, w, at, au, av, aw, ax, x, ay int32
	var az, aA, y, aB, z, aC, aD, A, aE, aF, j, aG, aH, aI, B, aJ int32
	var C, aK, aL, aM, g, D, aN, aO, k, E, l, F, G, aP, aQ, aR int32
	var H, aS, aT, aU, I, aV, aW, n, aX, aY, aZ, J, a0, a1, a2, a3 int32
	var a4, K, L, a5, N, a6, a7, a8, O, a9, ba, bb, P, bc, bd, o int32
	var be, bf, bg, Q, bh, bi, bj, bk, bl int32
	var R, bm, bn, bo int64
	S = m.G0
	e = S - 16
	m.G0 = e
	if l5 != 0 {
		goto c
	}
d:
	c = int32(uint32(l2) >> 8)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+306)))
	if V == 1 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = int32(uint32(Y)>>6) & 31
	if l4 == 0 {
		goto f
	}
	if uint32(c) < uint32(d) {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = ac + (c-d)<<3
h:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h = ae
i:
	R = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if base.B2i32(R&32 == 0)|base.B2i32(R&528 == 16) != 0 {
		k = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(c) < uint32(d) {
		goto j
	}
	m.StepsLeft = b - 1
	ah = Fn11175(m, l0, l3, c-d, 91)
	a = m.M
	b = m.StepsLeft
	s = ah
k:
	f = l0 + 16
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == ai {
		goto l
	}
	u = t
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = 70
	*(*uint8)(unsafe.Add(a, uint32(u+al))) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = an + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	i = v
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aq == i {
		goto o
	}
	w = i
p:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(w+at))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av + 1
q:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, s)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == ay {
		goto r
	}
	y = x
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = 1
	aC = l4 ^ z
	*(*uint8)(unsafe.Add(a, uint32(y+aB))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = aD + z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	j = A
t:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aG == j {
		goto u
	}
	B = j
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = 1
	aK = int32(uint32(af)>>17) & C
	*(*uint8)(unsafe.Add(a, uint32(B+aJ))) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aL + C
w:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, g)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(l0)+274)) = uint16(g)
	D = *(*int32)(unsafe.Add(a, uint32(h+32)))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	m.StepsLeft = b - 1
	Fn11176(m, l0, g, D, aO, 9, 59)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if U&4 == 0 {
		goto a
	}
	goto d
b:
	if uint32(c) < uint32(k) {
		goto x
	}
	K = l0 + 16
	L = (c - k) << 3
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(L+a5)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N == a6 {
		goto y
	}
	O = N
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ba = 82
	*(*uint8)(unsafe.Add(a, uint32(O+a9))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = bb + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	o = P
A:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if be == o {
		goto B
	}
	Q = o
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+bh))) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bj + 1
D:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bl + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(L), 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, bo, 14)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	k = int32(uint32(X)>>6) & 31
	goto b
f:
	if uint32(c) < uint32(d) {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = Z + (c-d)<<3
F:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	h = ab
	goto i
E:
	q = l1 + c<<3 + 16
	goto F
g:
	r = l1 + c<<3 + 16
	goto h
j:
	m.StepsLeft = b - 1
	ag = Fn11175(m, l0, l3, c<<3+16, 87)
	a = m.M
	b = m.StepsLeft
	s = ag
	goto k
G:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = ap
	goto n
l:
	m.StepsLeft = b - 1
	aj = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto G
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = ak
	goto m
H:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aw)
	goto q
o:
	m.StepsLeft = b - 1
	ar = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = as
	goto p
I:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = aF
	goto t
r:
	m.StepsLeft = b - 1
	az = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = aA
	goto s
J:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	goto w
u:
	m.StepsLeft = b - 1
	aH = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = aI
	goto v
x:
	E = c << 3
	l = 16
	bm = *(*int64)(unsafe.Add(a, uint32(l1+E+l)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bm
	F = l0 + l
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G == aP {
		goto K
	}
	H = G
L:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = 81
	*(*uint8)(unsafe.Add(a, uint32(H+aS))) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = aU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	n = I
M:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aX == n {
		goto N
	}
	J = n
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(J+a0))) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a2 + 1
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a4 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(E+l), 0)
	a = m.M
	b = m.StepsLeft
	bn = *(*int64)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn4707(m, l0, bn, 14)
	a = m.M
	b = m.StepsLeft
	goto a
Q:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = aW
	goto M
K:
	m.StepsLeft = b - 1
	aQ = Fn1773(m, F, 1)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = aR
	goto L
R:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a3)
	goto P
N:
	m.StepsLeft = b - 1
	aY = Fn1773(m, F, 1)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = aZ
	goto O
S:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = bd
	goto A
y:
	m.StepsLeft = b - 1
	a7 = Fn11088(m, K, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = a8
	goto z
T:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bk)
	goto D
B:
	m.StepsLeft = b - 1
	bf = Fn11088(m, K, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = bg
	goto C
}
func Fn4787(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, al, am, an, h, ao, t, ap, u, v, c, aq, w, x, y int32
	var k, z, ar, as, at, A, au, av, aw, B, ax, ay, l, az, aA, aB int32
	var C, aC, aD, aE, aF, aG, D, i, E, aH, aI, aJ, F, aK, aL, aM int32
	var f, G, H, aN, aO, aP, I, aQ, aR, aS, J, aT, aU, n, aV, aW int32
	var aX, K, aY, aZ, a0, a1, a2, d, L, a3, N, O, P, o, Q, a4 int32
	var a5, a6, R, a7, a8, a9, S, ba, bb, p, bc, bd, be, T, bf, bg int32
	var bh, bi, bj, U, j, V, bk, bl, bm, W, bn, bo, bp, g, X, Y int32
	var bq, br, bs, Z, bt, bu, bv, aa, bw, bx, q, by, bz, bA, ab, bB int32
	var bC, bD, bE, bF, e, r, ac, bG, bH, bI, ad, bJ, bK, bL, ae, bM int32
	var bN, s, bO, bP, bQ, af, bR, ag, bS, bT, bU, ah, bV, bW, bX, ai int32
	var bY, bZ, b0, b1 int32
	aj = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+296))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am<<3)+uint32(_consts[59]))))
	if an&16 != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = int32(uint32(u) >> 8)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch u & 255 {
	case 0, 3, 4, 5, 6:
		goto c
	default:
	case 2:
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = v&255 - 1
	x = aq
e:
	y = w + x
	if y < 256 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+64))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = ao + t
	ap = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ap + t
	goto b
d:
	w = v & 255
	x = 0
	goto e
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z == ar {
		goto h
	}
	A = z
i:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = 107
	*(*uint8)(unsafe.Add(a, uint32(A+au))) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = aw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	l = B
j:
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if az == l {
		goto k
	}
	C = l
l:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(C+aC))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE + 1
m:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aG + D
	i = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i + D
	m.StepsLeft = b - 1
	Fn4706(m, c, i)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if E == aH {
		goto n
	}
	F = E
o:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(F+aK))) = uint8(y)
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL + 1
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = f + 16
	H = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if H == aN {
		goto q
	}
	I = H
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(I+aQ))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	J = aS + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = J
	n = J
s:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aV == n {
		goto t
	}
	K = n
u:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(K+aY))) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a0 + 1
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = a2 + 1
	m.StepsLeft = b - 1
	Fn4706(m, f, i)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	switch L & 255 {
	case 0, 3, 4, 5, 6:
		goto w
	default:
	case 2:
		N = 0
		O = -1
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = a3
	O = -2
x:
	P = O + int32(uint32(L)>>8)&255 + N
	if 256 <= P {
		goto g
	}
	o = d + 16
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Q == a4 {
		goto y
	}
	R = Q
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = 107
	*(*uint8)(unsafe.Add(a, uint32(R+a7))) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	p = S
A:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bc == p {
		goto B
	}
	T = p
C:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(T+bf))) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bh + 1
D:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+68))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bj + U
	j = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = j + U
	m.StepsLeft = b - 1
	Fn4706(m, d, j)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if V == bk {
		goto E
	}
	W = V
F:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(W+bn))) = uint8(P)
	bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bo + 1
G:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = g + 16
	Y = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if Y == bq {
		goto H
	}
	Z = Y
I:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+bt))) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aa = bv + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	q = aa
J:
	by = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if by == q {
		goto K
	}
	ab = q
L:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+bB))) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bD + 1
M:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = bF + 1
	m.StepsLeft = b - 1
	Fn4706(m, g, j)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = e + 16
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ac == bG {
		goto N
	}
	ad = ac
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bK = 61
	*(*uint8)(unsafe.Add(a, uint32(ad+bJ))) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = bL + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	s = ae
P:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bO == s {
		goto Q
	}
	af = s
R:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+bR))) = uint8(ag)
	bS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bS + ag
S:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bU + 1
	m.StepsLeft = b - 1
	Fn4706(m, e, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, e, j)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ah == bV {
		goto T
	}
	ai = ah
U:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(ai+bY))) = uint8(aj)
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bZ + 1
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b1)+308)) = 8454647
	m.StepsLeft = b
	return
W:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = ay
	goto j
h:
	m.StepsLeft = b - 1
	as = Fn1773(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = at
	goto i
X:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aF)
	goto m
k:
	m.StepsLeft = b - 1
	aA = Fn1773(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto X
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = aB
	goto l
Y:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aM)
	goto p
n:
	m.StepsLeft = b - 1
	aI = Fn1773(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto Y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = aJ
	goto o
Z:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = aU
	goto s
q:
	m.StepsLeft = b - 1
	aO = Fn11088(m, G, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto Z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = aP
	goto r
aa:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(a1)
	goto v
t:
	m.StepsLeft = b - 1
	aW = Fn11088(m, G, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	K = aX
	goto u
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = bb
	goto A
y:
	m.StepsLeft = b - 1
	a5 = Fn1773(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto ab
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = a6
	goto z
ac:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bi)
	goto D
B:
	m.StepsLeft = b - 1
	bd = Fn1773(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto ac
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = be
	goto C
ad:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bp)
	goto G
E:
	m.StepsLeft = b - 1
	bl = Fn1773(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto ad
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = bm
	goto F
ae:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	q = bx
	goto J
H:
	m.StepsLeft = b - 1
	br = Fn11088(m, X, 1, 64)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto ae
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Z = bs
	goto I
af:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(bE)
	goto M
K:
	m.StepsLeft = b - 1
	bz = Fn11088(m, X, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto af
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ab = bA
	goto L
ag:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = bN
	goto P
N:
	m.StepsLeft = b - 1
	bH = Fn11088(m, r, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ad = bI
	goto O
ah:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bT)
	goto S
Q:
	m.StepsLeft = b - 1
	bP = Fn11088(m, r, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto ah
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = bQ
	goto R
ai:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(b0)
	goto V
T:
	m.StepsLeft = b - 1
	bW = Fn11088(m, r, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = bX
	goto U
}
func Fn5041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, P, f, aK, e, v, aL, Q, aM, R, w, aN, aO, S, T, aP int32
	var aQ, U, aR, V, W, aS, aT, aU, g, aV, aW, l, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, X, Y, a5, a6, Z, a7, a8, aa, a9, x, ab, ba int32
	var ac, bb, y, bc, c, bd, be, bf, z, h, ad, i, d, ae, bg, n int32
	var af, A, ag, ah, B, ai, aj, C, j, D, bh, bi, E, o, ak, bj int32
	var p, al, q, am, r, F, an, bk, bl, G, bm, bn, ao, ap, aq, ar int32
	var H, as, at, bo, bp, s, t, bq, br, bs, bt, au, av, aw, I, k int32
	var ax, bu, bv, J, bw, bx, by, bz, K, bA, bB, ay, az, bC, bD, bE int32
	var aA, aB, aC, bF, L, bG, bH, aD, bI, bJ, N, bK, aE, bL, aF, bM int32
	var bN, bO, bP, u, bQ, bR int32
	var bS, bT, bU, bV, bW, O, aG, aH, aI, bX int64
	aJ = m.G0
	P = 16
	f = aJ - P
	m.G0 = f
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(aK+P)))
	if e == 0 {
		goto a
	}
	v = e & -1048576
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if aL != 0 {
		goto a
	}
	Q = v - -64
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(e)>>6)&16380-256)))))
	R = int32(uint32(e) >> 3)
	if int32(uint32(aM)>>(uint(R)%32))&1 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+32))
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if aN != 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aR == 1 {
		goto a
	}
	V = 1
	W = R&131071 + V
	aS = 0
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(aT)>>(uint(W)%32))&V == aS {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aU
	g = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	l = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+792))
	*(*int32)(unsafe.Add(a, uint32(l)+792)) = aX + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = l
	aY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(aZ-16))) = base.I64_extend_i32_u(e) | -498216206336
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	a3 = Fn1079(m, a1, l1, a2-8)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if a4 == 0 {
		goto k
	}
	X = 0
	Y = -8
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = Y + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	a8 = Fn1079(m, a6, l1, Z+a7)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto e
	}
	aa = X + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(aa) < uint32(a9) {
		X = aa
		Y = Z
		goto l
	}
k:
	y = 0
	bc = m.G0
	c = bc - 144
	m.G0 = c
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	bS = *(*int64)(unsafe.Add(a, uint32(bd+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l1 + 52
	be = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 28
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1 | 1
	z = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bf
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	if 500001 <= uint32(h) {
		goto m
	}
	i = h + 2
	if 7 <= uint32(h) {
		goto n
	}
	ao = z
	ap = y
o:
	aq = 3
	ar = ao + ap<<(uint(aq)%32)
	H = ar
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(H))) = -523986010112
	as = H + 8
	if uint32(as) < uint32(ar+i<<(uint(aq)%32)) {
		H = as
		goto p
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	bo = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bo + i
	bp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp + 16
	if h != 0 {
		goto q
	}
r:
	av = c + 136
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = 8
	k = c + I
	ax = 16
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	bW = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(bu-ax))) = bW
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int64)(unsafe.Add(a, uint32(aw-I)))
	*(*int64)(unsafe.Add(a, uint32(bv-I))) = O
	if O&-4294967296 != -498216206336 {
		goto c
	}
	J = base.I32_wrap_i64(O)
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+6)))
	if bz&2 == 0 {
		goto c
	}
	aG = *(*int64)(unsafe.Add(a, uint32(av)))
	if aG&-4294967296 != -498216206336 {
		goto b
	}
	K = base.I32_wrap_i64(aG)
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ay = *(*int32)(unsafe.Add(a, uint32(bB)))
	if base.B2i32(ay != 25515568)&base.B2i32(ay != 25515592) != 0 {
		goto b
	}
	aH = *(*int64)(unsafe.Add(a, uint32(K+16)))
	if aH&96 != 0 {
		goto b
	}
	az = base.I32_wrap_i64(aH)
	if az&128|base.B2i32(az&7 == 6) != 0 {
		goto b
	}
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(K+32))))
	if aI == 0 {
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aI))+8)))
	if bC&14 == 0 {
		goto c
	}
b:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	bE = *(*int32)(unsafe.Add(a, uint32(J+56)))
	aA = *(*int32)(unsafe.Add(a, uint32(bE)+840))
	if aA != 0 {
		goto s
	}
	aB = J
t:
	*(*int64)(unsafe.Add(a, uint32(bD-8))) = base.I64_extend_i32_u(aB) | -498216206336
c:
	m.StepsLeft = b - 1
	aC = Fn5155(m, l1, k, 0, 0)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto u
	}
v:
	L = aC
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637672
	bG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	aD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if z != aD {
		goto w
	}
x:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	m.G0 = c + 144
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	if g != 0 {
		goto y
	}
	aE = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aE
	if N != 0 {
		goto A
	}
B:
	aF = 0
	if L == aF {
		u = aF
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	bP = Fn1079(m, bN, l1, bO-16)
	a = m.M
	b = m.StepsLeft
	u = bP
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	m.G0 = f + 16
	m.StepsLeft = b
	return u
j:
	aO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	S = 7
	T = e & S
	if T == S {
		goto C
	}
	U = T
D:
	m.StepsLeft = b - 1
	Fn3508(m, aO, e&-8, U)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[1])))
	U = aQ
	goto D
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	ab = 0
	if g != 0 {
		goto E
	}
	ac = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ac
	if x == 0 {
		u = ab
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)+792))
	*(*int32)(unsafe.Add(a, uint32(x)+792)) = bb - 1
	u = ab
	goto d
E:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = ba
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ad = 0
	m.StepsLeft = b - 1
	Fn11038(m, l1, 118, ad, 1)
	a = m.M
	b = m.StepsLeft
	L = ad
	goto f
n:
	d = c + 40
	ae = c + 64
	if i == 1 {
		goto I
	}
J:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = 1
	if i == af {
		goto K
	}
	B = i + n
	if base.B2i32(uint32(B) < uint32(i))|base.B2i32(134217727 < uint32(B)) != 0 {
		C = 0
		goto g
	}
	ai = 1
	aj = 3
	C = int32(uint32(ai<<(uint(0-base.I32_clz(B<<(uint(aj)%32)-ai))%32)) >> (uint(aj) % 32))
g:
	j = C
h:
	if j == 0 {
		goto L
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bi != ae {
		goto M
	}
	E = j
N:
	m.StepsLeft = b - 1
	o = Fn163(m, d, E)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto O
	}
P:
	G = base.B2i32(o != 0)
i:
	if G == 0 {
		goto Q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ao = bn
	ap = bm
	goto o
M:
	m.StepsLeft = b - 1
	q = Fn163(m, d, j)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto R
	}
S:
	G = base.B2i32(q != 0)
	goto i
I:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bg == ae {
		E = 16
		goto N
	}
	goto J
K:
	if n == 0 {
		C = af
		goto g
	}
	if 134217727 < uint32(n) {
		j = 0
		goto h
	}
	A = 1
	ag = n << (uint(A) % 32)
	ah = ag << 3
	j = base.B2i32(7 < uint32(A<<(uint(0-base.I32_clz(ah-A))%32)-ah)) | ag
	goto h
L:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&1 != 0 {
		goto T
	}
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+74)) = uint8(bh)
U:
	G = 0
	goto i
T:
	m.StepsLeft = b - 1
	Fn6732(m, D&-2)
	a = m.M
	b = m.StepsLeft
	goto U
O:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = p + ak
	if !(uint32(al) < uint32(ak+bj<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
		goto P
	}
	bT = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(p+o))) = bT
	p = p + 8
	goto V
R:
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = 0
	F = am
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = r + am
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(an) < uint32(F+bk<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, F)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
		goto S
	}
	bU = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(r+q))) = bU
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = r + 8
	F = bl
	goto W
Q:
	L = 0
	goto f
q:
	s = at
	t = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bq) <= uint32(t) {
		goto H
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(br) <= uint32(t) {
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	bV = *(*int64)(unsafe.Add(a, uint32(bt+s)))
	*(*int64)(unsafe.Add(a, uint32(bs+s))) = bV
	au = t + 1
	if h != au {
		s = s + 8
		t = au
		goto X
	}
	goto r
s:
	aB = aA
	goto t
u:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	bX = *(*int64)(unsafe.Add(a, uint32(bF-16)))
	*(*int64)(unsafe.Add(a, uint32(aw-ax))) = bX
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = bK
	goto z
A:
	bL = *(*int32)(unsafe.Add(a, uint32(N)+792))
	*(*int32)(unsafe.Add(a, uint32(N)+792)) = bL - 1
	goto B
}
func Fn5088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Y, b, v, Z, aa, w, x, ab, ac, h, i, ad, ae, j, af, ag int32
	var y, ah, ai, aj, ak, al, z, g, A, B, am, an, k, ao, ap, aq int32
	var ar, l, as, at, C, D, au, av, aw, E, F, G, ax, ay, az, aA int32
	var aB, n, o, aC, aD, aE, aF, aG, p, aH, aI, aJ, aK, H, aL, aM int32
	var aN, aO, d, aP, aQ, aR, aS, aT, I, aU, aV, J, K, aW, aX, q int32
	var L, e, aY, aZ, a0, a1, N, a2, a3 int32
	var a4, a5, a6, O, P, Q, R, S, a7, r, T, U, V, a8, f, s int64
	var t, u int64
	var W, X float64
	Y = m.G0
	b = Y - 144
	m.G0 = b
	v = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(aa+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 60
	if w == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int64)(unsafe.Add(a, uint32(ab+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 60
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 32
	h = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	i = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[60])))
	j = b + 40
	m.StepsLeft = c - 1
	af = Fn5083(m, l1, b+68, ae+908, j)
	a = m.M
	c = m.StepsLeft
	if af == i {
		e = i
		goto b
	}
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	if a5<<32 == -523986010112 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	O = -498216206336
	P = a6 | O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	if Q == 0 {
		goto i
	}
	R = Q | O
j:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b
	al = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 92
	S = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l1 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	g = b + 72
	A = 8
	B = b + A
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(am-16))) = a7
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int64)(unsafe.Add(a, uint32(b+136)))
	*(*int64)(unsafe.Add(a, uint32(an-A))) = r
	if r&-4294967296 != -498216206336 {
		goto d
	}
	k = base.I32_wrap_i64(r)
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+6)))
	if ar&2 == 0 {
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(j)))
	if T&-4294967296 != -498216206336 {
		goto c
	}
	l = base.I32_wrap_i64(T)
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	C = *(*int32)(unsafe.Add(a, uint32(at)))
	if base.B2i32(C != 25515568)&base.B2i32(C != 25515592) != 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(l+16)))
	if U&96 != 0 {
		goto c
	}
	D = base.I32_wrap_i64(U)
	if D&128|base.B2i32(D&7 == 6) != 0 {
		goto c
	}
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l+32))))
	if V == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(V))+8)))
	if au&14 == 0 {
		goto d
	}
c:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(k+56)))
	E = *(*int32)(unsafe.Add(a, uint32(aw)+840))
	if E != 0 {
		goto k
	}
	F = k
l:
	*(*int64)(unsafe.Add(a, uint32(av-8))) = base.I64_extend_i32_u(F) | -498216206336
d:
	m.StepsLeft = c - 1
	G = Fn5155(m, l1, g, 0, z)
	a = m.M
	c = m.StepsLeft
	if G != 0 {
		goto m
	}
n:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if G != 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	e = i
b:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	N = e
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	m.G0 = b + 144
	m.StepsLeft = c
	return N
g:
	x = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, x, 1)
	a = m.M
	c = m.StepsLeft
	N = x
	goto p
e:
	e = 1
	goto b
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ah&48 != 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(y)+8))
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(aj&2 == 0))
		goto e
	}
	m.StepsLeft = c - 1
	ai = Fn5034(m, l1, b+56, l3)
	a = m.M
	c = m.StepsLeft
	e = ai
	goto b
i:
	R = -532575944704
	goto j
k:
	F = E
	goto l
m:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int64)(unsafe.Add(a, uint32(ax-16)))
	*(*int64)(unsafe.Add(a, uint32(B))) = a8
	goto n
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if aU&48 != 0 {
		goto q
	}
	K = 0
	m.StepsLeft = c - 1
	aW = Fn5034(m, l1, b+56, b+72)
	a = m.M
	c = m.StepsLeft
	if aW == K {
		e = K
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	q = aX
r:
	if d != q&255 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(q)
	goto e
t:
	d = base.B2i32(base.I32_wrap_i64(f) != 0)
	goto a
o:
	f = *(*int64)(unsafe.Add(a, uint32(b)+8))
	s = f & -4294967296
	if s == -541165879296 {
		goto t
	}
	if s == -515396075520 {
		d = base.B2i32(base.I32_wrap_i64(f) != 0)
		goto a
	}
	if f&-17179869184 == -532575944704 {
		d = 0
		goto a
	}
	if uint64(f) <= 18446743528248705023 {
		goto u
	}
	if s == -485331304448 {
		d = 1
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(B)))
	u = t & -4294967296
	if u != -493921239040 {
		goto v
	}
w:
	aK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t))+4))
	H = base.B2i32(aK != 0)
x:
	d = H
	goto a
u:
	W = base.F64_reinterpret_i64(f)
	X = float64(0)
	d = base.F64_gt(W, X) | base.F64_lt(W, X)
	goto a
y:
	n = base.I32_wrap_i64(t)
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aC&48 != 0 {
		p = o
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE != 25437567 {
		p = o
		goto f
	}
	m.StepsLeft = c - 1
	aF = Fn5119(m, n)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	p = aG
f:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	H = base.B2i32(aJ&64 == 0)
	goto x
v:
	if u == -489626271744 {
		goto w
	}
	if u == -498216206336 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(aV&2 == 0)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(J)
	q = J
	goto r
s:
	L = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 467, L, 1)
	a = m.M
	c = m.StepsLeft
	e = L
	goto b
}
func Fn5098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Y, b, u, Z, aa, v, w, ab, ac, d, x, ad, ae, k, af, l int32
	var ag, ah, ai, aj, y, z, ak, al, am, e, n, A, an, B, C, D int32
	var E, F, ao, f, G, H, g, I, ap, aq, o, ar, as, at, au, p int32
	var av, aw, J, K, ax, ay, az, L, N, O, aA, aB, aC, aD, aE, aF int32
	var P, aG, h, q, i, aH, aI, Q, aJ, aK, j, aL, aM, aN, aO, R int32
	var aP, aQ int32
	var aR, aS, S, T, U, r, aT, s, aU, aV, aW, t, V, W, X, aX int64
	var aY int64
	Y = m.G0
	b = Y - 160
	m.G0 = b
	u = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(aa+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 148
	if v == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(ab+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+144)) = uint32(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 148
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 120
	d = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	x = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[60])))
	k = b + 128
	m.StepsLeft = c - 1
	af = Fn5083(m, l1, b+156, ae+656, k)
	a = m.M
	c = m.StepsLeft
	if af == x {
		j = x
		goto b
	}
	l = b + 144
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+132)))
	if aS<<32 == -523986010112 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e&1 != 0 {
		goto h
	}
	B = e & 6
	if B != 0 {
		goto i
	}
	C = e
j:
	if B != 0 {
		goto k
	}
	S = -489626271744
l:
	D = C
	T = S
	E = b + 104
m:
	U = T | base.I64_extend_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	r = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	F = b + 88
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = F
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 36
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25358608
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1 + 56
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	s = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT | s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV | s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = 8
	H = 16
	g = b + H
	I = b + 96
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(ap-H))) = aW
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int64)(unsafe.Add(a, uint32(b+G)))
	*(*int64)(unsafe.Add(a, uint32(aq-G))) = t
	if t&-4294967296 != s {
		goto c
	}
	o = base.I32_wrap_i64(t)
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+6)))
	if au&2 == 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(k)))
	if V&-4294967296 != -498216206336 {
		goto a
	}
	p = base.I32_wrap_i64(V)
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	J = *(*int32)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(J != 25515568)&base.B2i32(J != 25515592) != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(p+16)))
	if W&96 != 0 {
		goto a
	}
	K = base.I32_wrap_i64(W)
	if K&128|base.B2i32(K&7 == 6) != 0 {
		goto a
	}
	X = int64(*(*uint32)(unsafe.Add(a, uint32(p+32))))
	if X == 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(X))+8)))
	if ax&14 == 0 {
		goto c
	}
a:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(o+56)))
	L = *(*int32)(unsafe.Add(a, uint32(az)+840))
	if L != 0 {
		goto n
	}
	N = o
o:
	*(*int64)(unsafe.Add(a, uint32(ay-8))) = base.I64_extend_i32_u(N) | -498216206336
c:
	m.StepsLeft = c - 1
	O = Fn5155(m, l1, g, 0, f)
	a = m.M
	c = m.StepsLeft
	if O != 0 {
		goto p
	}
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25358608
	aD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if O == 0 {
		i = f
		goto d
	}
	m.StepsLeft = c - 1
	aF = Fn5099(m, l1, l, l4, I)
	a = m.M
	c = m.StepsLeft
	switch aF - 1 {
	case 0:
		P = 464
		goto e
	case 1:
		goto r
	case 2:
		i = f
		goto d
	default:
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aY
	i = 1
d:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	Q = i
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	j = Q
b:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	R = j
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	m.G0 = b + 160
	m.StepsLeft = c
	return R
f:
	w = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, w, 1)
	a = m.M
	c = m.StepsLeft
	R = w
	goto t
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	y = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if y == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z != 0 {
		m.StepsLeft = c - 1
		ak = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l, l3, l4, l5)
		a = m.M
		c = m.StepsLeft
		j = ak
		goto b
	}
u:
	m.StepsLeft = c - 1
	al = Fn6978(m, l1, l, l3, l4, l5)
	a = m.M
	c = m.StepsLeft
	j = al
	goto b
h:
	n = 0
	m.StepsLeft = c - 1
	A = Fn1778(m, l1, int32(uint32(e)>>1), n)
	a = m.M
	c = m.StepsLeft
	if A == n {
		Q = n
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	D = A
	T = -489626271744
	E = an
	goto m
i:
	C = e ^ 4
	goto j
k:
	S = -485331304448
	goto l
n:
	N = L
	goto o
p:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int64)(unsafe.Add(a, uint32(aA-16)))
	*(*int64)(unsafe.Add(a, uint32(I))) = aX
	goto q
e:
	aG = m.G0
	h = aG - 32
	m.G0 = h
	m.StepsLeft = c - 1
	q = Fn5995(m, l1, l4, 1)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto v
	}
w:
	m.G0 = h + 32
	i = f
	goto d
r:
	P = 465
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	m.StepsLeft = c - 1
	Fn1071(m, l1, P, h)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	goto w
}
func Fn5362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, q, t, b7, e, u, b8, Q, aB, aC, b9, aD, aE, ca, R, cb int32
	var v, aF, S, aG, aH, cc, cd, aI, ce, cf, cg, ch, i, ci, T, aJ int32
	var aK, cj, aL, ck, U, aM, aN, cl, cm, aO, aP, cn, H, V, aQ, co int32
	var W, cp, j, aR, aS, w, cq, f, x, cr, X, aT, aU, cs, aV, aW int32
	var ct, Y, cu, y, aX, Z, aY, aZ, cv, cw, a0, cx, cy, cz, cA, k int32
	var cB, aa, a1, a2, cC, a3, cD, ab, a4, a5, cE, cF, a6, a7, cG, I int32
	var ac, a8, cH, ad, cI, l, a9, z, cJ, g, A, cK, ae, ba, bb, cL int32
	var bc, bd, cM, af, cN, B, be, ag, bf, bg, cO, cP, bh, cQ, cR, cS int32
	var cT, n, cU, ah, bi, bj, cV, bk, cW, ai, bl, bm, cX, cY, bn, bo int32
	var cZ, J, aj, bp, c0, ak, c1, h, bq, br, bs, c2, bt, bu, c3, C int32
	var c4, al, D, c5, am, bv, bw, c6, bx, by, c7, c8, c9, c, bz, da int32
	var bA, K, r, db, bB, bC, dc, bD, bE, dd, bF, bG, bH, an, bI, o int32
	var E, ao, bJ, de, ap, aq, bK, df, ar, bL, L, bM, dg, bN, bO, bP int32
	var N, O, dh, bQ, bR, di, F, dj, as, G, dk, at, bS, bT, dl, bU int32
	var bV, dm, dn, do, d, bW, dp, bX, P, s, dq, bY, bZ, dr, b0, b1 int32
	var ds, b2, b3, b4, au, b5, p, b6, dt, av, aw, ax, ay, az int32
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	switch q {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	bs = 0
	if 32769 <= uint32(q) {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1313)))
	if uint32(bs) < uint32(c4) {
		goto w
	}
	m.StepsLeft = b - 1
	c9 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = c9
g:
	if c != 0 {
		goto x
	}
y:
	bI = 0
z:
	o = bI
h:
	if o == 0 {
		az = bs
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if E != bJ {
		goto A
	}
	if E == 0 {
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(E) < 3 {
		goto C
	}
	ap = de
D:
	if ap != 0 {
		goto E
	}
	aq = 4
F:
	bK = E << 2
	if bK != 0 {
		goto G
	}
H:
	L = aq
	bM = E
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	bN = dg + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		goto J
	}
	bO = bM - 1
	if bO != 0 {
		L = L + 4
		bM = bO
		goto I
	}
B:
	bP = 0
	N = q & 134217727
	O = N + 1
	if 32769 <= uint32(O) {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1313)))
	if uint32(bP) < uint32(dj) {
		goto L
	}
	m.StepsLeft = b - 1
	do = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = do
i:
	if d != 0 {
		goto M
	}
N:
	b5 = 0
O:
	p = b5
j:
	if p == 0 {
		az = bP
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(b6) <= uint32(N) {
		goto P
	}
	dt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(b6) < 3 {
		goto Q
	}
	av = dt
R:
	if av != 0 {
		goto S
	}
	aw = 4
T:
	ax = N << 2
	*(*int32)(unsafe.Add(a, uint32(aw+ax))) = 1
	ay = 0
	if base.B2i32(N == ay)|base.B2i32(ax == ay) == ay {
		goto U
	}
V:
	az = p
p:
	m.StepsLeft = b
	return az
u:
	aS = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if aS == -1 {
		goto W
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1313)))
	if cJ != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	c1 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	h = c1
k:
	if h == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	if l2 != 0 {
		goto Z
	}
	bq = 0
aa:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(bq))
	br = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aS + br
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = br
	m.StepsLeft = b
	return h
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if b7 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cp = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	j = cp
l:
	if j == 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	if l2 != 0 {
		goto ad
	}
	aR = 0
ae:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(aR))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 4294967297
	m.StepsLeft = b
	return j
ab:
	e = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = Q + 24
	if uint32(aB) <= uint32(b8) {
		goto af
	}
	R = 1
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aF = Fn3680(m, v)
	a = m.M
	b = m.StepsLeft
	if aF == 99 {
		goto ag
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cf+832, aF)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, _consts[61]))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cb+cg))))
	if ch != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = T + 8
	aK = T + 24
	if uint32(aK) <= uint32(ci) {
		goto ah
	}
	m.StepsLeft = b - 1
	ck = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if ck != 99 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = U + 8
	aN = U + 24
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(cl) < uint32(aN) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	*(*int32)(unsafe.Add(a, uint32(U))) = R | e
	cm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = cm + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aO
	if aO != 200 {
		H = aM
		goto b
	}
	aP = aM
ai:
	V = i
	aQ = aP
aj:
	co = *(*int32)(unsafe.Add(a, uint32(V)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(V)+156)) = e
	W = aQ
q:
	j = W
	goto l
af:
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e | aC
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	aD = b9 + aC
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = aD
	aE = Q + 8
	if aD != 200 {
		j = aE
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = ca
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = e
	j = aE
	goto l
b:
	W = H
	goto q
ag:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	aG = S + 8
	aH = S + 24
	cc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(cc) < uint32(aH) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	*(*int32)(unsafe.Add(a, uint32(S))) = R | e
	cd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = cd + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aI
	if aI != 200 {
		H = aG
		goto b
	}
	V = v
	aQ = aG
	goto aj
ak:
	W = 0
	goto q
a:
	m.StepsLeft = b - 1
	cn = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	H = cn
	goto b
ah:
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	*(*int32)(unsafe.Add(a, uint32(T))) = R | e
	cj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = cj + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aL
	if aL == 200 {
		aP = aJ
		goto ai
	}
	H = aJ
	goto b
ac:
	m.StepsLeft = b
	return 0
ad:
	aR = 8
	goto ae
W:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1313)))
	if cq != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	cI = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	l = cI
m:
	if l == 0 {
		goto am
	}
	if l2 != 0 {
		goto an
	}
	a9 = 0
ao:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(a9))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 2
	m.StepsLeft = b
	return l
al:
	f = w + 1424
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = X + 24
	if uint32(aT) <= uint32(cr) {
		goto ap
	}
	Y = 1
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aX = Fn3680(m, y)
	a = m.M
	b = m.StepsLeft
	if aX == 99 {
		goto aq
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cx != 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cy+832, aX)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, _consts[61]))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cu+cz))))
	if cA != 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	a1 = aa + 8
	a2 = aa + 24
	if uint32(a2) <= uint32(cB) {
		goto ar
	}
	m.StepsLeft = b - 1
	cD = Fn3680(m, k)
	a = m.M
	b = m.StepsLeft
	if cD != 99 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = ab + 8
	a5 = ab + 24
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cE) < uint32(a5) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	*(*int32)(unsafe.Add(a, uint32(ab))) = Y | f
	cF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = cF + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	if a6 != 200 {
		I = a4
		goto d
	}
	a7 = a4
as:
	ac = k
	a8 = a7
at:
	cH = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(ac)+156)) = f
	ad = a8
r:
	l = ad
	goto m
ap:
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = f | aU
	cs = *(*int32)(unsafe.Add(a, uint32(w)+1440))
	aV = cs + aU
	*(*int32)(unsafe.Add(a, uint32(w)+1440)) = aV
	aW = X + 8
	if aV != 200 {
		l = aW
		goto m
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(w)+1432)) = ct
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = f
	l = aW
	goto m
d:
	ad = I
	goto r
aq:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = Z + 8
	aZ = Z + 24
	cv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(cv) < uint32(aZ) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | f
	cw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a0 = cw + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a0
	if a0 != 200 {
		I = aY
		goto d
	}
	ac = y
	a8 = aY
	goto at
au:
	ad = 0
	goto r
c:
	m.StepsLeft = b - 1
	cG = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	I = cG
	goto d
ar:
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	*(*int32)(unsafe.Add(a, uint32(aa))) = Y | f
	cC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a3 = cC + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a3
	if a3 == 200 {
		a7 = a1
		goto as
	}
	I = a1
	goto d
am:
	m.StepsLeft = b
	return 0
an:
	a9 = 8
	goto ao
X:
	g = z + 1424
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = ae + 24
	if uint32(ba) <= uint32(cK) {
		goto av
	}
	af = 1
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	be = Fn3680(m, B)
	a = m.M
	b = m.StepsLeft
	if be == 99 {
		goto aw
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cQ != 0 {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cR+832, be)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, _consts[61]))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cN+cS))))
	if cT != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = ah + 8
	bj = ah + 24
	if uint32(bj) <= uint32(cU) {
		goto ax
	}
	m.StepsLeft = b - 1
	cW = Fn3680(m, n)
	a = m.M
	b = m.StepsLeft
	if cW != 99 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	bl = ai + 8
	bm = ai + 24
	cX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(cX) < uint32(bm) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	*(*int32)(unsafe.Add(a, uint32(ai))) = af | g
	cY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bn = cY + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bn
	if bn != 200 {
		J = bl
		goto f
	}
	bo = bl
ay:
	aj = n
	bp = bo
az:
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(aj)+156)) = g
	ak = bp
s:
	h = ak
	goto k
av:
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g | bb
	cL = *(*int32)(unsafe.Add(a, uint32(z)+1440))
	bc = cL + bb
	*(*int32)(unsafe.Add(a, uint32(z)+1440)) = bc
	bd = ae + 8
	if bc != 200 {
		h = bd
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(A)+156))
	*(*int32)(unsafe.Add(a, uint32(z)+1432)) = cM
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = g
	h = bd
	goto k
f:
	ak = J
	goto s
aw:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	bf = ag + 8
	bg = ag + 24
	cO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(cO) < uint32(bg) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | g
	cP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bh = cP + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bh
	if bh != 200 {
		J = bf
		goto f
	}
	aj = B
	bp = bf
	goto az
aA:
	ak = 0
	goto s
e:
	m.StepsLeft = b - 1
	cZ = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	J = cZ
	goto f
ax:
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	*(*int32)(unsafe.Add(a, uint32(ah))) = af | g
	cV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bk = cV + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bk
	if bk == 200 {
		bo = bi
		goto ay
	}
	J = bi
	goto f
Y:
	m.StepsLeft = b
	return 0
Z:
	bq = 8
	goto aa
P:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
v:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c2 + bt
	bu = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bu)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c3 - bt
	o = bu
	goto h
w:
	al = C + 1424
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	bv = am + 24
	if !(uint32(bv) <= uint32(c5)) {
		m.StepsLeft = b - 1
		c8 = Fn3395(m, l0, 1, 42, 16, al)
		a = m.M
		b = m.StepsLeft
		c = c8
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = al | bw
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+1440))
	bx = c6 + bw
	*(*int32)(unsafe.Add(a, uint32(C)+1440)) = bx
	by = am + 8
	if bx != 200 {
		c = by
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+156))
	*(*int32)(unsafe.Add(a, uint32(C)+1432)) = c7
	*(*int32)(unsafe.Add(a, uint32(D)+156)) = al
	c = by
	goto g
x:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l2 != 0 {
		goto aB
	}
	bz = 0
aC:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(bz))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	if uint32(q) < 3 {
		bI = c
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bA = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	K = (q<<2 + 7) & 524280
	if base.B2i32(bA == 0)|base.B2i32(1024 < uint32(K)) != 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	db = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	bC = bB + K
	if uint32(db) < uint32(bC) {
		goto aD
	}
	bF = bB
	bG = bC
aE:
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	o = c
	goto h
aB:
	bz = 8
	goto aC
n:
	m.StepsLeft = b - 1
	bH = Fn3406(m, da+996, K, base.B2i32(bA != 0))
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(an))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an
	goto y
aD:
	m.StepsLeft = b - 1
	dc = Fn3680(m, r)
	a = m.M
	b = m.StepsLeft
	if dc != 99 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = bD + K
	dd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(dd) < uint32(bE) {
		goto n
	}
	bF = bD
	bG = bE
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	o = c
	goto h
C:
	ap = o + 8
	goto D
E:
	aq = ap
	goto F
G:
	df = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(bJ) < 3 {
		goto aG
	}
	ar = df
aH:
	if ar != 0 {
		goto aI
	}
	bL = 4
aJ:
	base.MemoryCopy(m, aq, bL, bK)
	goto H
aG:
	ar = ao + 8
	goto aH
aI:
	bL = ar
	goto aJ
J:
	m.StepsLeft = b
	return o
K:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dh + bQ
	bR = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bR)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = di - bQ
	p = bR
	goto j
L:
	as = F + 1424
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	bS = at + 24
	if !(uint32(bS) <= uint32(dk)) {
		m.StepsLeft = b - 1
		dn = Fn3395(m, l0, 1, 42, 16, as)
		a = m.M
		b = m.StepsLeft
		d = dn
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = as | bT
	dl = *(*int32)(unsafe.Add(a, uint32(F)+1440))
	bU = dl + bT
	*(*int32)(unsafe.Add(a, uint32(F)+1440)) = bU
	bV = at + 8
	if bU != 200 {
		d = bV
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(F)+1432)) = dm
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = as
	d = bV
	goto i
M:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	if l2 != 0 {
		goto aK
	}
	bW = 0
aL:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(bW))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	if uint32(O) < 3 {
		b5 = d
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bX = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	P = (O<<2 + 7) & 524280
	if base.B2i32(bX == 0)|base.B2i32(1024 < uint32(P)) != 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	bZ = bY + P
	if uint32(dq) < uint32(bZ) {
		goto aM
	}
	b2 = bY
	b3 = bZ
aN:
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b2
	p = d
	goto j
aK:
	bW = 8
	goto aL
o:
	m.StepsLeft = b - 1
	b4 = Fn3406(m, dp+996, P, base.B2i32(bX != 0))
	a = m.M
	b = m.StepsLeft
	if b4 != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	au = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(au))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = au
	goto N
aM:
	m.StepsLeft = b - 1
	dr = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if dr != 99 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	b1 = b0 + P
	ds = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(ds) < uint32(b1) {
		goto o
	}
	b2 = b0
	b3 = b1
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b4
	p = d
	goto j
Q:
	av = p + 8
	goto R
S:
	aw = av
	goto T
U:
	base.MemoryFill(m, aw, int32(0), ax)
	goto V
}
func Fn5429(m *base.Module, l0 int32, l1 int32) {
	var a4 uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, c, S, u, T, v, U, a6, V, a7, a8, a9, ba, w, bb, h int32
	var bc, W, bd, X, be, d, bf, bg, Y, x, y, bh, Z, bi, bj, aa int32
	var ab, bk, ac, z, ad, ae, af, bl, ag, i, bm, bn, bo, bp, j, k int32
	var A, ah, ai, l, bq, br, n, o, bs, bt, aj, ak, al, am, bu, bv int32
	var B, f, e, C, p, an, bw, ao, ap, q, bx, aq, ar, as, at, D int32
	var E, F, G, H, by, I, r, bz, J, K, bA, au, L, av, bB, bC int32
	var bD, bE, aw, bF, ax, bG, bH, bI, ay, bJ, bK, az, aA, aB, bL, aC int32
	var aD, bM, bN, aE, bO, bP, aF, bQ, bR, bS, bT, N, bU, bV, aG, bW int32
	var aH, bX, s, bY, bZ, aI, aJ, b0, b1, aK, b2, b3, aL, b4, b5, b6 int32
	var b7, O, b8, b9, aM, ca int32
	var aN, aO, aP, aQ, cb, aR, cc, cd, aS, t, aT, aU, aV, P, aW, aX int64
	var ce, aY, aZ, g, Q, a0, a1, a2 int64
	var a3, R float64
	_, _, _, _, _, _, _ = bo, bz, bI, bU, bW, b8, ca
	a5 = m.G0
	c = a5 - 48
	m.G0 = c
	S = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	u = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	m.StepsLeft = b - 1
	T = Fn1044(m, S)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto j
	}
	aB = T
k:
	bL = m.G1
	aC = 40
	*(*int32)(unsafe.Add(a, uint32(bL+aC))) = aB
	aD = 8530256
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM+aC)))
	m.StepsLeft = b - 1
	aE = Fn927(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, _consts[22]))
	if bO < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bP = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aF = bP
m:
	bQ = *(*int32)(unsafe.Add(a, _consts[23]))
	bR = *(*int32)(unsafe.Add(a, _consts[24]))
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if bS == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bT = Fn1018(m, aD)
	a = m.M
	b = m.StepsLeft
	N = 25925896
	m.StepsLeft = b - 1
	bU = Fn985(m, aD, bT, 1, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, N)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	bV = Fn1018(m, aE)
	a = m.M
	b = m.StepsLeft
	aG = 25925896
	m.StepsLeft = b - 1
	bW = Fn985(m, aE, bV, 1, aG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = bR
	*(*int32)(unsafe.Add(a, _consts[23])) = bQ
	if base.B2i32(aF == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bZ = m.G1
	aI = 40
	*(*int32)(unsafe.Add(a, uint32(bZ+aI))) = K
	aJ = 8530192
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+aI)))
	m.StepsLeft = b - 1
	aK = Fn927(m, b1)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, _consts[22]))
	if b2 < 0 {
		goto r
	}
	m.StepsLeft = b - 1
	b3 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aL = b3
s:
	b4 = *(*int32)(unsafe.Add(a, _consts[23]))
	b5 = *(*int32)(unsafe.Add(a, _consts[24]))
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if b6 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	b7 = Fn1018(m, aJ)
	a = m.M
	b = m.StepsLeft
	O = 25925896
	m.StepsLeft = b - 1
	b8 = Fn985(m, aJ, b7, 1, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, O)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, O)
	a = m.M
	b = m.StepsLeft
t:
	m.StepsLeft = b - 1
	b9 = Fn1018(m, aK)
	a = m.M
	b = m.StepsLeft
	aM = 25925896
	m.StepsLeft = b - 1
	ca = Fn985(m, aK, b9, 1, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = b5
	*(*int32)(unsafe.Add(a, _consts[23])) = b4
	if base.B2i32(aL == 0) == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aH = 0
	bX = m.G0
	s = bX - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	m.StepsLeft = b - 1
	bY = Fn10873(m, 8584077, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = bY
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = l0 + 152
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5426(m, l0)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if U == 0 {
		goto z
	}
	ab = U
A:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ac = bk + ab<<2 - 4
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ae == ad {
		goto w
	}
	af = ae - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = af
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ag = bl + af<<2
	i = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	if i != 0 {
		goto B
	}
C:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if bp != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if A != 4 {
		goto D
	}
	ai = 4
	if k == ai {
		l = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 4
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = k
	l = k
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = j
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bq
	if j == 1 {
		goto a
	}
	n = l
	o = l + j<<2 - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	aj = 4
	ak = n + aj
	al = o - aj
	if uint32(ak) < uint32(al) {
		n = ak
		o = al
		goto F
	}
a:
	am = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bu != 0 {
		B = am
		f = z
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bv - 1
	B = am
	f = z
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	an = p & 128
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = p & 15
	if ao == C {
		E = C
		F = C
		goto b
	}
	ap = m.G1
	q = ap + 52
	bx = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bx != aq&1073741823 {
		J = 63
		goto c
	}
	if p&3 != 1 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ar == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ar - 1
	K = 0
G:
	if K != 0 {
		goto q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != ax {
		goto J
	}
K:
	if B == 0 {
		goto L
	}
	ay = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32, int32, int32))(m, f, l1, ay)
	a = m.M
	b = m.StepsLeft
	az = 25954296
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967296
	m.StepsLeft = b - 1
	aA = Fn1044(m, az)
	a = m.M
	b = m.StepsLeft
	if aA == ay {
		goto y
	}
	aB = aA
	goto k
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a6 == 0 {
		goto M
	}
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if a9 != 0 {
		goto N
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	bj = Fn1039(m, v, bi, 0)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		goto x
	}
O:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aa == 0 {
		goto g
	}
	ab = aa
	goto A
M:
	V = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(a7) <= uint32(a8) {
		B = V
		f = V
		goto e
	}
	goto g
N:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aN = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	w = c + 32
	bb = m.G0
	h = bb - 16
	m.G0 = h
	bc = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	W = Fn918(m, bc, 1, h+8)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	aO = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aP = 1000000000
	aQ = base.I64_div_u_s(aO, aP)
	*(*int64)(unsafe.Add(a, uint32(w))) = aQ
	cb = aO - aQ*aP
	*(*uint32)(unsafe.Add(a, uint32(w)+8)) = uint32(cb)
Q:
	m.G0 = h + 16
	aR = 9223372036854775807
	cc = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	cd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aS = cc + cd*1000000000
	t = aN - aS
	if uint64(aR) <= uint64(t) {
		goto R
	}
	aT = t
S:
	if 0 < t {
		goto T
	}
	aU = t
U:
	if uint64(aS) < uint64(aN) {
		goto V
	}
	aV = aU
W:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aV
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = m.G0
	d = be - 32
	m.G0 = d
	P = *(*int64)(unsafe.Add(a, uint32(c+24)))
	if P == 9223372036854775807 {
		goto X
	}
	aW = 0
	if aW < P {
		goto Y
	}
	aX = aW
Z:
	a3 = base.F64_div(base.F64_convert_i64_u(aX), float64(1e+09))
	R = float64(1000)
	ce = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_mul(a3, R), R), R)), int64(1000000000))
	m.StepsLeft = b - 1
	bg = Fn914(m, 25349928, d+16)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto aa
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if 1000000000 <= Y {
		goto ab
	}
	x = Y + base.I32_wrap_i64(ce)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	aY = base.I64_trunc_sat_f64_s(a3)
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	g = aZ + aY
	y = base.B2i32(aY < 0) ^ base.B2i32(g < aZ)
	if 1000000000 <= x {
		goto ac
	}
	if y != 0 {
		goto h
	}
	a2 = g
ad:
	*(*int64)(unsafe.Add(a, uint32(d))) = a2
	m.StepsLeft = b - 1
	Z = Fn1039(m, v, X, d)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto i
	}
	if Z != 73 {
		goto ae
	}
i:
	m.G0 = d + 32
	m.StepsLeft = b - 1
	Fn5426(m, l0)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(bd+40))) = W
	goto Q
R:
	aT = aR
	goto S
T:
	aU = int64(-9223372036854775807 - 1)
	goto U
V:
	aV = aT
	goto W
ae:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8608877
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620452
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606672
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591647
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	bf = Fn1040(m, v, X)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aX = P
	goto Z
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x - 1000000000
	Q = g + 1
	bh = base.B2i32(Q < g)
	if y|bh != 0 {
		goto h
	}
	if Q < g {
		goto af
	}
	a0 = Q
ag:
	if y != 0 {
		goto ah
	}
	a1 = a0
ai:
	a2 = a1
	goto ad
af:
	a0 = 0
	goto ag
ah:
	a1 = 1
	goto ai
B:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto C
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = A
	goto E
D:
	if k != 4 {
		goto aj
	}
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = A
	l = ah
	goto d
c:
	K = J
	goto G
b:
	G = e + 4
ak:
	a4++
	if a4&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	by = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(G))), base.Ui32(H), base.Ui32(E)))
	if H != by {
		goto ak
	}
	I = 0
	if base.B2i32(ao == I)|base.B2i32(an == I) == I {
		goto al
	}
am:
	r = 0
	if base.B2i32(bw == r)&base.B2i32(r <= H) != 0 {
		J = r
		goto c
	}
	bz = base.AtomicNotify(m, G, int32(0), int32(1))
	J = r
	goto c
f:
	if an != 0 {
		goto an
	}
ao:
	as = aq << 1 & (p << 29) >> 31 & 2147483647
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(at))) = D
	if D == ap+124 {
		E = as
		F = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D-4))) = at
	E = as
	F = q
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = e + 16
	goto ao
al:
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = 0
	goto am
H:
	au = 0
	L = au
	av = au
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+L)))
	bD = *(*int32)(unsafe.Add(a, _consts[34]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+324))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32))(m, bC)
	a = m.M
	b = m.StepsLeft
	aw = av + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aw) < uint32(bF) {
		L = L + 4
		av = aw
		goto ap
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	if f != 0 {
		goto aq
	}
ar:
	m.G0 = c + 48
	m.StepsLeft = b
	return
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.StepsLeft = b - 1
	bI = m.T0[bH].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto ar
l:
	aF = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
r:
	aL = 0
	goto s
u:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn5458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bT, d, n, ai, aj, o, e, bU, ak, bV, j, al, bW, c, bX, am int32
	var p, y, q, bY, bZ, b0, an, ao, b1, b2, ap, aq, ar, b3, b4, k int32
	var as, b5, b6, at, au, b7, z, av, aw, r, ax, ay, s, A, az, aA int32
	var B, aB, aC, aD, C, aE, D, E, F, b8, aF, aG, aH, aI, b9, aJ int32
	var aK, ca, cb, G, aL, aM, aN, cc, cd, l, aO, ce, cf, aP, aQ, cg int32
	var H, aR, aS, t, aT, aU, u, I, aV, aW, J, aX, aY, aZ, K, a0 int32
	var L, N, O, ch, a1, a2, a3, a4, ci, a5, a6, cj, ck, cl, cm, g int32
	var cn, co, cp, cq, a7, a8, cr, a9, ba, P, h, cs, ct, Q, cu, cv int32
	var cw, bb, bc, cx, R, cy, cz, cA, bd, v, cB, be, S, bf, T, bg int32
	var U, bh, cC, bi, bj, bk, bl, f, cD, i, cE, cF, cG, cH, cI, cJ int32
	var cK, bm, cL, cM, cN, cO, cP, V, cQ, cR, cS, bn, bo, cT, W, bp int32
	var cU, bq, X, Y, br, Z, bs, bt, cV, cW, bu, bv, bw, bx, by, aa int32
	var bz, bA, bB, bC, w, bD, bE, x, ab, bF, bG, bH, bI, ac, bJ, ad int32
	var bK, ae, af, ag, cX, bL, bM, bN, bO, cY, bP, bQ, cZ, bR, c0, bS int32
	var ah int32
	_, _, _, _, _, _ = cn, co, cp, cB, cL, cQ
	bT = m.G0
	d = bT - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l2
	n = l2 & -8
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai&8 != 0 {
		goto i
	}
	aj = 76
j:
	o = l0 + aj
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l4
	bV = l2 & 7
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bV)
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	if ai&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 27
	m.StepsLeft = b - 1
	bX = Fn1135(m, c, 4)
	a = m.M
	b = m.StepsLeft
	if bX == 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	y = (p + 1) & 7
	q = p & -8
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bY&8 != 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q+y<<2)+44))
	an = b0
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	ao = 7
	b1 = p & ao
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(q+y<<2)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aq = 32 - ap
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	as = k & ao
	if as != 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	at = 192
	if b6&at == at {
		goto q
	}
	au = 20
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(k+au)))
	z = b7
d:
	av = 5
	aw = (b3 ^ base.I32_rotl((b4^base.I32_rotl(z, av))*-1640531527, av)) * -480352335
	if uint32(aw) <= 1 {
		goto s
	}
	r = aw & -2
t:
	ax = int32(uint32(r) >> (uint(ap) % 32))
	ay = 2
	s = ar + ax<<(uint(ay)%32)
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(A) < uint32(ay) {
		goto u
	}
	aA = -1
	B = 1
	aB = s
	aC = ax
	aD = A
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD | C
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = (B + aC) & int32(int64(aA<<(uint(aq)%32))^int64(aA))
	E = aE + D<<2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(C) < uint32(F) {
		B = B + C
		aB = E
		aC = D
		aD = F
		goto v
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aF = 2
	aG = E
	aH = F
	aI = aE + int32(1)<<(uint(32-b8)%32)<<(uint(aF)%32) + D<<(uint(aF)%32)
w:
	if aH == 1 {
		goto x
	}
	aK = r
y:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aK
	ca = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cb + 1
	G = d + 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aM = 32 - aL
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	cd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	aO = l & 7
	if aO != 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = 192
	if cf&aP == aP {
		goto A
	}
	aQ = 20
B:
	cg = *(*int32)(unsafe.Add(a, uint32(l+aQ)))
	H = cg
e:
	aR = 5
	aS = (cc ^ base.I32_rotl((cd^base.I32_rotl(H, aR))*-1640531527, aR)) * -480352335
	if uint32(aS) <= 1 {
		goto C
	}
	t = aS & -2
D:
	aT = int32(uint32(t) >> (uint(aL) % 32))
	aU = 2
	u = aN + aT<<(uint(aU)%32)
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(I) < uint32(aU) {
		goto E
	}
	aW = -1
	J = 1
	aX = u
	aY = aT
	aZ = I
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ | K
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = (J + aY) & int32(int64(aW<<(uint(aM)%32))^int64(aW))
	N = a0 + L<<2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(K) < uint32(O) {
		J = J + K
		aX = N
		aY = L
		aZ = O
		goto F
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a1 = 2
	a2 = N
	a3 = O
	a4 = a0 + int32(1)<<(uint(32-ch)%32)<<(uint(a1)%32) + L<<(uint(a1)%32)
G:
	if a3 == 1 {
		goto H
	}
	a6 = t
I:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a6
	cj = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = cl | 128
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(cm))
	g = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)+32))
	cn = 48
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	cp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(int32(24))))
	cq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(cq) < uint32(a7) {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	cr = *(*int32)(unsafe.Add(a, uint32(a8)+968))
	if cr != 0 {
		goto a
	}
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if ba == -1 {
		goto J
	}
	P = ba
K:
	if uint32(a9) < uint32(P) {
		goto a
	}
	h = a8 + 832
	cs = 5
	ct = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ct+172)))
	cu = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+968))
	if cv != 0 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(bb)
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(a9) | base.I64_extend_i32_u(P)<<32
	if cw == bc {
		goto L
	}
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(cN)
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if cO != 99 {
		goto a
	}
M:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(cs))
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(cP)+68))
	cQ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(V)+1260)), base.Ui32(int32(2))))
	cR = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+1276)), uint32(cR))
	m.StepsLeft = b - 1
	Fn7353(m, V)
	a = m.M
	b = m.StepsLeft
a:
	bR = l2 & 7
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c0&8 != 0 {
		goto O
	}
	bS = 76
P:
	*(*int32)(unsafe.Add(a, uint32(n+bS)+4)) = l0 | bR
Q:
	ah = 1
f:
	m.G0 = d + 32
	m.StepsLeft = b
	return ah
i:
	aj = 52
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if bU&8 != 0 {
		goto R
	}
	ak = 76
S:
	*(*int32)(unsafe.Add(a, uint32(n+ak)+4)) = l2&7 | l0
	goto Q
R:
	ak = 52
	goto S
c:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	ah = 0
	goto f
b:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	X = 32 - bq
	Y = int32(1) << (uint(X) % 32)
	br = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if br != 0 {
		goto T
	}
	Z = 0
U:
	if uint32(int32(uint32(Z*3)>>2)) <= uint32(bp+cU) {
		goto V
	}
	bw = bq
	bx = X
	by = Y
	aa = br
W:
	bz = -2
	bA = l2 & 7
	bB = 5
	bC = (bA ^ base.I32_rotl((base.I32_rotl(W, bB)^l4)*-1640531527, bB)) * -480352335
	if uint32(bC) <= 1 {
		goto X
	}
	w = bC & bz
Y:
	bD = int32(uint32(w) >> (uint(bw) % 32))
	bE = 2
	x = aa + bD<<(uint(bE)%32)
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ab) < uint32(bE) {
		goto Z
	}
	bG = -1
	bH = bD
	bI = ab
	ac = 1
	bJ = x
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bI | ad
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = (bH + ac) & int32(int64(bG<<(uint(bx)%32))^int64(bG))
	af = bK + ae<<2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(ad) < uint32(ag) {
		bH = ae
		bI = ag
		ac = ac + ad
		bJ = af
		goto aa
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bL = 2
	bM = ag
	bN = af
	bO = bK + int32(1)<<(uint(32-cX)%32)<<(uint(bL)%32) + ae<<(uint(bL)%32)
ab:
	if bM == 1 {
		goto ac
	}
	bQ = w
ad:
	*(*int32)(unsafe.Add(a, uint32(bN))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bO))) = l2
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cZ + 1
	bR = bA
	goto N
ae:
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	bn = 192
	if cS&bn == bn {
		goto af
	}
	bo = 20
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(j+bo)))
	W = cT
	goto b
l:
	al = j & 7
	if al == 0 {
		goto ae
	}
	if al != 4 {
		W = j * -1640531527
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j^4)+8))
	W = bW
	goto b
m:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	ah = 0
	goto f
ah:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto ai
n:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(q+y<<1)+36)))
	an = bZ
	goto o
p:
	if as != 4 {
		z = k * -1640531527
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k^4)+8))
	z = b5
	goto d
q:
	au = 28
	goto r
s:
	r = -2
	goto t
u:
	if ar != 0 {
		goto aj
	}
	az = 0
ak:
	aG = s
	aH = A
	aI = s + az<<2
	goto w
aj:
	az = int32(1) << (uint(aq) % 32)
	goto ak
x:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b9 - aJ
	aK = r | aJ
	goto y
z:
	if aO != 4 {
		H = l * -1640531527
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l^4)+8))
	H = ce
	goto e
A:
	aQ = 28
	goto B
C:
	t = -2
	goto D
E:
	if aN != 0 {
		goto al
	}
	aV = 0
am:
	a2 = u
	a3 = I
	a4 = u + aV<<2
	goto G
al:
	aV = int32(1) << (uint(aM) % 32)
	goto am
H:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ci - a5
	a6 = t | a5
	goto I
J:
	P = a7
	goto K
L:
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	if R != Q {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+968))
	if cz&-2 == 2 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)+112))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(cA)+3668)) = uint8(bd)
	v = *(*int32)(unsafe.Add(a, uint32(R)+112))
	cB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v)+4020)), base.Ui32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(v)+944))
	if be == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(v)+940))
	bf = be << 2
	T = bf - 4
	bg = 28
	if T&bg != bg {
		goto an
	}
	bl = S
ao:
	if uint32(T) < 28 {
		goto h
	}
	f = bl
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(cD)+2316)) = uint8(i)
	cE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(cE)+2316)) = uint8(i)
	cF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(cF)+2316)) = uint8(i)
	cG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(cG)+2316)) = uint8(i)
	cH = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(cH)+2316)) = uint8(i)
	cI = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(cI)+2316)) = uint8(i)
	cJ = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(cJ)+2316)) = uint8(i)
	cK = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(cK)+2316)) = uint8(i)
	bm = f + 32
	if bm != S+bf {
		f = bm
		goto ap
	}
h:
	cL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+4020)), base.Ui32(int32(1))))
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if cM == 99 {
		goto M
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
an:
	U = S
	bh = 0 - (int32(uint32(T)>>2)+1)&7
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(cC)+2316)) = uint8(bi)
	bj = U + 4
	bk = bh + bi
	if bk != 0 {
		U = bj
		bh = bk
		goto aq
	}
	bl = bj
	goto ao
af:
	bo = 28
	goto ag
T:
	Z = Y
	goto U
V:
	bs = 2
	if uint32(bp) < uint32(int32(uint32(Z)>>(uint(bs)%32))) {
		goto ar
	}
	bt = Y
as:
	m.StepsLeft = b - 1
	cV = Fn1135(m, e, bt)
	a = m.M
	b = m.StepsLeft
	if cV == 2 {
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bv = 32 - bu
	bw = bu
	bx = bv
	by = int32(1) << (uint(bv) % 32)
	aa = cW
	goto W
ar:
	bt = bs << (uint(X) % 32)
	goto as
X:
	w = bz
	goto Y
Z:
	if aa != 0 {
		goto at
	}
	bF = 0
au:
	bM = ab
	bN = x
	bO = x + bF<<2
	goto ab
at:
	bF = by
	goto au
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cY - bP
	bQ = w | bP
	goto ad
O:
	bS = 52
	goto P
}
func Fn5650(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, k, i, y, z, b, e, A, g, B, C, D, E, F, G, H int32
	var I, j, p, J, K, L, N, l, f, O, P, Q, R, q, S, r int32
	var T, s, U, V, W, t, X, Y, Z, u, aa, v, w, ab, ah, ac int32
	var h, ai, ad, aj, ak, al, ae, n int32
	var af, ag, c, x, am int64
	o = 2
	if 1073741824 < uint32(l1) {
		n = o
		goto a
	}
	af = base.I64_extend_i32_u(l1) * 28
	if base.I32_wrap_i64(int64(uint64(af)>>32)) != 0 {
		n = o
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = d - 1
	i = Fn1061(m, base.I32_wrap_i64(af))
	a = m.M
	d = m.StepsLeft
	if i == 0 {
		n = o
		goto a
	}
	if l1 == 0 {
		goto b
	}
	y = l1 & 7
	z = i + l1<<2
	if uint32(l1) < 8 {
		goto c
	}
	b = z
	e = i
	A = l1 & 2147483640
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(e+4))) = g
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	B = 32
	*(*int64)(unsafe.Add(a, uint32(b+B))) = c
	C = 24
	*(*int64)(unsafe.Add(a, uint32(b+C))) = c
	D = 8
	*(*int32)(unsafe.Add(a, uint32(e+D))) = g
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int32)(unsafe.Add(a, uint32(e+12))) = g
	*(*int64)(unsafe.Add(a, uint32(b+88))) = c
	*(*int64)(unsafe.Add(a, uint32(b+80))) = c
	*(*int64)(unsafe.Add(a, uint32(b+72))) = c
	*(*int32)(unsafe.Add(a, uint32(e+16))) = g
	*(*int64)(unsafe.Add(a, uint32(b+112))) = c
	*(*int64)(unsafe.Add(a, uint32(b+104))) = c
	*(*int64)(unsafe.Add(a, uint32(b+96))) = c
	*(*int32)(unsafe.Add(a, uint32(e+20))) = g
	*(*int64)(unsafe.Add(a, uint32(b+136))) = c
	*(*int64)(unsafe.Add(a, uint32(b+128))) = c
	*(*int64)(unsafe.Add(a, uint32(b+120))) = c
	*(*int32)(unsafe.Add(a, uint32(e+C))) = g
	*(*int64)(unsafe.Add(a, uint32(b+160))) = c
	*(*int64)(unsafe.Add(a, uint32(b+152))) = c
	*(*int64)(unsafe.Add(a, uint32(b+144))) = c
	*(*int32)(unsafe.Add(a, uint32(e+28))) = g
	*(*int64)(unsafe.Add(a, uint32(b+184))) = c
	*(*int64)(unsafe.Add(a, uint32(b+176))) = c
	*(*int64)(unsafe.Add(a, uint32(b+168))) = c
	E = e + B
	F = b + 192
	G = A - D
	if G != 0 {
		b = F
		e = E
		A = G
		goto d
	}
	if y == 0 {
		goto b
	}
	H = F
	I = E
e:
	j = H
	p = I
	J = y
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(j))) = x
	K = J - 1
	if K != 0 {
		j = j + 24
		p = p + 4
		J = K
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto g
	}
	L = base.I32_clz(l1 - 1)
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(L) | ag&-256 + 256
	if k != 0 {
		goto i
	}
j:
	m.StepsLeft = d - 1
	Fn1062(m, k)
	a = m.M
	d = m.StepsLeft
	n = 1
a:
	m.StepsLeft = d
	return n
c:
	H = z
	I = i
	goto e
g:
	L = 32
	goto h
i:
	N = int32(1) << (uint(32-base.I32_wrap_i64(ag)&255) % 32)
	l = k
	f = k + N<<2
	O = 0
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(P) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	ae = O + 1
	if N != ae {
		l = l + 4
		f = f + 24
		O = ae
		goto k
	}
	goto j
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = 32 - Q
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = P & -2
	r = int32(uint32(S) >> (uint(Q) % 32))
	T = 2
	s = q + r<<(uint(T)%32)
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(U) < uint32(T) {
		goto n
	}
	W = -1
	t = 1
	X = s
	Y = r
	Z = U
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Z | u
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = (t + Y) & int32(int64(W<<(uint(R)%32))^int64(W))
	w = aa + v<<2
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(u) < uint32(ab) {
		t = t + u
		X = w
		Y = v
		Z = ab
		goto o
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ac = w
	h = aa + int32(1)<<(uint(32-ah)%32)<<2 + v*24
p:
	*(*int32)(unsafe.Add(a, uint32(ac))) = S
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ak
	am = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = am
	al = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = al
	goto m
n:
	if q != 0 {
		goto q
	}
	V = 0
r:
	ac = s
	h = q + V<<2 + r*24
	goto p
q:
	V = int32(1) << (uint(R) % 32)
	goto r
}
func Fn5651(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, h, t, I, u, i, J, v, ar, w, g, as, K, at, au, L int32
	var x, av, y, aw, N, z, ax, ay, az, aA, aB, aC, aD, j, A, aE int32
	var k, B, O, l, c, d, aF, P, Q, R, S, C, aG, T, U, V int32
	var aH, aI, aJ, aK, aL, W, X, Y, Z, n, aM, aN, aa, D, aO, ab int32
	var aP, aQ, aR, aS, aT, aU, aV, o, E, aW, aX, ac, p, F, q, e int32
	var f, aY, ad, ae, af, ag, G, aZ, ah, ai, aj, a0, a1, a2, a3, a4 int32
	var ak, H, al, am, an, ao, r, a5, a6, ap, aq int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != l0+16 {
		goto n
	}
	m.StepsLeft = b - 1
	L = Fn1061(m, 2016)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto o
	}
	k = s
	B = L
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == 0 {
		goto g
	}
	l = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = l + B
	d = l + k
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aF)
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	P = c + 36
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	Q = 44
	R = c + Q
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(S)
	C = d + Q
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aG == S {
		goto h
	}
	T = 40
	U = d + T
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(V)
	if 4 <= uint32(V) {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aJ == 0 {
		goto h
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if 4 <= uint32(aK) {
		goto a
	}
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aL)
h:
	W = 48
	bb = *(*int64)(unsafe.Add(a, uint32(d+W)))
	*(*int64)(unsafe.Add(a, uint32(c+W))) = bb
	X = l + 56
	if uint32(k+X) < uint32(k+O*56) {
		l = X
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = Z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n+44))))
	if aM != 0 {
		goto s
	}
t:
	aa = n + 56
	if uint32(aa) < uint32(Z+Y*56) {
		n = aa
		goto r
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 36
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	m.StepsLeft = b
	return 1
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return 0
i:
	if ac != 0 {
		goto u
	}
	aq = p
v:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	m.StepsLeft = b
	return 1
w:
	D = v & -2
	aO = *(*int32)(unsafe.Add(a, uint32(D)+112))
	ab = 0
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+172)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+968))
	if aS != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, aO+832)
	a = m.M
	b = m.StepsLeft
	switch ab {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto A
	}
	u = 1
B:
	i = u * 56
	m.StepsLeft = b - 1
	J = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		ac = h
		p = s
		F = J
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v&1 != 0 {
		goto w
	}
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+73)) = uint8(ar)
	goto b
C:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w&1 != 0 {
		goto D
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+74)) = uint8(au)
	goto b
A:
	if 19173961 < uint32(h) {
		goto C
	}
	t = 1
	I = h * 112
	u = h<<(uint(t)%32) | base.B2i32(55 < uint32(t<<(uint(0-base.I32_clz(I-t))%32)-I))
	goto B
D:
	g = w & -2
	if g != 0 {
		goto E
	}
F:
	goto b
E:
	as = *(*int32)(unsafe.Add(a, uint32(g)+160))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = as + K
	m.StepsLeft = b - 1
	Fn1069(m, g, 129, 0)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = at - K
	goto F
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x&1 == 0 {
		goto G
	}
	y = x & -2
	aw = *(*int32)(unsafe.Add(a, uint32(y)+112))
	N = 0
	z = 2016
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax+172)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+968))
	if aA != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, aw+832)
	a = m.M
	b = m.StepsLeft
	switch N {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
G:
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+73)) = uint8(av)
	goto b
K:
	if A == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = aE
	B = A
	goto p
j:
	goto K
d:
	A = 0
	goto j
e:
	if j != 0 {
		A = j
		goto j
	}
	if y == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, y)
	a = m.M
	b = m.StepsLeft
	goto d
H:
	m.StepsLeft = b - 1
	aD = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	j = aD
	goto e
J:
	m.StepsLeft = b - 1
	aC = Fn1064(m, N, z)
	a = m.M
	b = m.StepsLeft
	j = aC
	goto e
I:
	m.StepsLeft = b - 1
	aB = Fn1063(m, z, 1)
	a = m.M
	b = m.StepsLeft
	j = aB
	goto e
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(n+40))))
	if 4 <= uint32(aN) {
		goto a
	}
	goto t
L:
	if E == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = aW
	p = aX
	F = E
	goto i
k:
	goto L
c:
	E = 0
	goto k
f:
	if o != 0 {
		E = o
		goto k
	}
	if D == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, D)
	a = m.M
	b = m.StepsLeft
	goto c
x:
	m.StepsLeft = b - 1
	aV = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	o = aV
	goto f
z:
	m.StepsLeft = b - 1
	aU = Fn1064(m, ab, i)
	a = m.M
	b = m.StepsLeft
	o = aU
	goto f
y:
	m.StepsLeft = b - 1
	aT = Fn1063(m, i, 1)
	a = m.M
	b = m.StepsLeft
	o = aT
	goto f
u:
	q = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = q + F
	f = q + p
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(aY)
	bc = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bf
	ad = e + 36
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	ae = 44
	af = e + ae
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	G = f + ae
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aZ == ag {
		goto l
	}
	ah = 40
	ai = f + ah
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*uint8)(unsafe.Add(a, uint32(e+ah))) = uint8(aj)
	if 4 <= uint32(aj) {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f+36)))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a2 == 0 {
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if 4 <= uint32(a3) {
		goto a
	}
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a4)
l:
	ak = 48
	bg = *(*int64)(unsafe.Add(a, uint32(f+ak)))
	*(*int64)(unsafe.Add(a, uint32(e+ak))) = bg
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = 56
	an = H + al*am
	ao = q + am
	if uint32(p+ao) < uint32(an) {
		q = ao
		goto M
	}
	if al == 0 {
		goto N
	}
	r = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(r+44))))
	if a5 != 0 {
		goto P
	}
m:
	ap = r + 56
	if uint32(ap) < uint32(an) {
		r = ap
		goto O
	}
N:
	aq = H
	goto v
P:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+40))))
	if 4 <= uint32(a6) {
		goto a
	}
	goto m
	goto m
}
func Fn5682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ar, b, as, at, au, t, av, X, u, v, aw, Y, w, Z, ax int32
	var ay, h, az, i, aA, aa, aB, aC, aD, aE, aF, aG, aH, aI, aJ, k int32
	var d, x, ab, y, z, A, l, ac, B, C, D, ad, E, F, G, n int32
	var ae, H, I, J, af, K, L, N, o, ag, O, P, Q, ah, R, S int32
	var T, p, ai, U, V, aj, aK, aL, aM, aN, e, aO, ak, al, q, aP int32
	var aQ, am, r, an, aR, ao, ap, aq, aS, aT, aU int32
	var f, j, s, W int64
	_, _, _ = ay, aO, aQ
	g = 0
	f = 0
	ar = m.G0
	b = ar - 432
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 164
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	at = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	au = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = as
	t = b + 224
	av = m.G0
	X = av - 16
	m.G0 = X
	*(*int64)(unsafe.Add(a, uint32(t))) = f
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = f
	m.G0 = X + 16
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = j
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = u
	v = b + 320
	aw = m.G0
	Y = aw - 16
	m.G0 = Y
	*(*int64)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = j
	m.G0 = Y + 16
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = s
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+428)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = w
	m.StepsLeft = c - 1
	Fn4940(m, b+160, w)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6591(m, b+40)
	a = m.M
	c = m.StepsLeft
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		goto b
	}
	if Z != 2 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ax != 2 {
		goto g
	}
	m.StepsLeft = c - 1
	ay = Fn6593(m, b+40)
	a = m.M
	c = m.StepsLeft
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25432296
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	if 3 <= uint32(aS) {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	m.G0 = b + 432
	m.StepsLeft = c
	return 0
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	h = b + 40
	az = m.G0
	i = az - 16
	m.G0 = i
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch aA - 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto h
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	if ap == aq {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, ap)
	a = m.M
	c = m.StepsLeft
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	Fn11038(m, l0, 46, b+16, 3)
	a = m.M
	c = m.StepsLeft
	goto e
s:
	m.StepsLeft = c - 1
	d = Fn5683(m, l0, k, b+36)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if base.B2i32(x == 0)|base.B2i32(x != ab) != 0 {
		B = x
		C = ab
		goto i
	}
	y = d + 1
	z = 8462224
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if l == 0 {
		B = l
		C = A
		goto i
	}
	ac = 1
	if l == A {
		y = y + ac
		z = z + ac
		goto t
	}
	B = l
	C = A
i:
	if B-C == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if base.B2i32(D == 0)|base.B2i32(D != ad) != 0 {
		H = D
		I = ad
		goto j
	}
	E = d + 1
	F = 8489912
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if n == 0 {
		H = n
		I = G
		goto j
	}
	ae = 1
	if n == G {
		E = E + ae
		F = F + ae
		goto u
	}
	H = n
	I = G
j:
	if H-I == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	af = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if base.B2i32(J == 0)|base.B2i32(J != af) != 0 {
		O = J
		P = af
		goto k
	}
	K = d + 1
	L = 8489933
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if o == 0 {
		O = o
		P = N
		goto k
	}
	ag = 1
	if o == N {
		K = K + ag
		L = L + ag
		goto v
	}
	O = o
	P = N
k:
	if O-P == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if base.B2i32(Q == 0)|base.B2i32(Q != ah) != 0 {
		U = Q
		V = ah
		goto l
	}
	R = d + 1
	S = 8489892
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if p == 0 {
		U = p
		V = T
		goto l
	}
	ai = 1
	if p == T {
		R = R + ai
		S = S + ai
		goto w
	}
	U = p
	V = T
l:
	if U-V == 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 18446743528248705024 <= uint64(W) {
		goto x
	}
	aj = 0
y:
	switch aj {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto z
	case 6:
		goto A
	case 8:
		goto B
	case 10:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	case 15:
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = i + 16
	goto s
p:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI-16)))
	k = aJ
	goto d
q:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+48))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if aB == 1 {
		goto H
	}
	if aa != 1 {
		goto m
	}
I:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+44))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	k = aF & -4
	goto d
m:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+344))
	k = aG
	goto d
H:
	switch aa {
	case 0, 7:
	case 1:
		goto I
	default:
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 84
	aC = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aC
	m.StepsLeft = c - 1
	aD = Fn4959(m, b+160, i)
	a = m.M
	c = m.StepsLeft
	k = aD
	goto d
c:
	m.StepsLeft = c - 1
	aO = Fn6593(m, b+40)
	a = m.M
	c = m.StepsLeft
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == ak {
		r = ak
		goto f
	}
	q = al
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if q != 2 {
		r = q
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aP != 2 {
		r = q
		goto f
	}
	m.StepsLeft = c - 1
	aQ = Fn6593(m, b+40)
	a = m.M
	c = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am != 0 {
		q = am
		goto J
	}
	r = 0
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if an != 0 {
		goto K
	}
	ao = r
L:
	if ao != 0 {
		goto h
	}
	goto b
a:
	if l2 != 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	m.StepsLeft = c - 1
	Fn11038(m, l0, 585, b, 3)
	a = m.M
	c = m.StepsLeft
	goto e
B:
	e = 8477382
	goto a
C:
	e = 8534366
	goto a
D:
	aK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(W))))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
	goto a
E:
	e = 8411591
	goto a
G:
	e = 8479425
	goto a
F:
	e = 8493787
	goto a
z:
	e = 8480040
	goto a
A:
	e = 8529440
	goto a
x:
	aj = base.I32_wrap_i64(int64(uint64(W)>>32)) & 15
	goto y
K:
	m.StepsLeft = c - 1
	Fn1062(m, an)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ao = aR
	goto L
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, k, i, A, B, c, e, C, d, D, E, F, G, H, I, J int32
	var K, L, N, l, o, O, P, Q, R, ak, S, j, g, T, U, V int32
	var W, p, X, q, Y, r, Z, aa, ab, s, ac, ad, ae, t, af, u int32
	var v, ag, al, ah, w, am, an, h, n, ao, x, ap, aq, ar, as, at int32
	var au, av, aw, ax, ai, y int32
	var aj, f, ay int64
	z = 2
	if 268435455 < uint32(l1) {
		y = z
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	i = Fn1061(m, l1<<4)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		y = z
		goto b
	}
	if l1 == 0 {
		goto c
	}
	A = l1 & 7
	B = i + l1<<2
	if uint32(l1) < 8 {
		goto e
	}
	c = B
	e = i
	C = l1 & 268435448
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(e+4))) = d
	D = 20
	*(*int32)(unsafe.Add(a, uint32(c+D))) = d
	E = 12
	*(*int64)(unsafe.Add(a, uint32(c+E))) = f
	F = 8
	*(*int32)(unsafe.Add(a, uint32(e+F))) = d
	G = 32
	*(*int32)(unsafe.Add(a, uint32(c+G))) = d
	H = 24
	*(*int64)(unsafe.Add(a, uint32(c+H))) = f
	*(*int32)(unsafe.Add(a, uint32(e+E))) = d
	*(*int32)(unsafe.Add(a, uint32(c+44))) = d
	*(*int64)(unsafe.Add(a, uint32(c+36))) = f
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = f
	*(*int32)(unsafe.Add(a, uint32(e+D))) = d
	*(*int32)(unsafe.Add(a, uint32(c+68))) = d
	*(*int64)(unsafe.Add(a, uint32(c+60))) = f
	*(*int32)(unsafe.Add(a, uint32(e+H))) = d
	*(*int32)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = f
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d
	*(*int32)(unsafe.Add(a, uint32(c+92))) = d
	*(*int64)(unsafe.Add(a, uint32(c+84))) = f
	I = e + G
	J = c + 96
	K = C - F
	if K != 0 {
		c = J
		e = I
		C = K
		goto f
	}
	if A == 0 {
		goto c
	}
	L = J
	N = I
g:
	l = L
	o = N
	O = A
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	Q = O - 1
	if Q != 0 {
		l = l + 12
		o = o + 4
		O = Q
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto i
	}
	R = base.I32_clz(l1 - 1)
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(R) | aj&-256 + 256
	if k != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	y = 1
b:
	m.StepsLeft = b
	return y
e:
	L = B
	N = i
	goto g
i:
	R = 32
	goto j
k:
	ak = m.G1
	S = int32(1) << (uint(32-base.I32_wrap_i64(aj)&255) % 32)
	j = k
	g = k + S<<2
	T = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(U) < 2 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	W = 32 - V
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = U & -2
	q = int32(uint32(X) >> (uint(V) % 32))
	Y = 2
	r = p + q<<(uint(Y)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(Z) < uint32(Y) {
		goto n
	}
	ab = -1
	s = 1
	ac = r
	ad = q
	ae = Z
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae | t
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = (s + ad) & int32(int64(ab<<(uint(W)%32))^int64(ab))
	v = af + u<<2
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(ag) {
		s = s + t
		ac = v
		ad = u
		ae = ag
		goto o
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ah = v
	w = af + int32(1)<<(uint(32-al)%32)<<2 + u*12
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = X
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	ay = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = ay
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(an) < 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto a
	}
	n = h & -1048576
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if ao != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	if ap == 0 {
		goto a
	}
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(aq)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if ar == 1 {
		goto q
	}
d:
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, av, h, ax)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ai = T + 1
	if S != ai {
		j = j + 4
		g = g + 12
		T = ai
		goto m
	}
	goto l
n:
	if p != 0 {
		goto r
	}
	aa = 0
s:
	ah = r
	w = p + aa<<2 + q*12
	goto p
r:
	aa = int32(1) << (uint(W) % 32)
	goto s
q:
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+68))
	au = *(*int32)(unsafe.Add(a, uint32(ak+172)))
	if at != au {
		goto a
	}
	goto d
	goto d
}
func Fn5901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a9, f, ba, r, bb, X, s, bc, Y, bd, Z, e, be, bf, aa, ab int32
	var t, bg, g, ac, ad, ae, u, af, bh, bi, ag, ah, bj, v, ai, n int32
	var aj, ak, w, x, al, am, bk, an, ao, ap, aq, ar, y, as, z, A int32
	var at, au, av, aw, bl, ax, ay, az, B, aA, h, i, C, aB, bm, bn int32
	var aC, bo, bp, D, aD, aE, bq, E, br, F, aF, G, bs, H, aG, bt int32
	var bu, bv, bw, bx, by, bz, bA, I, bB, d, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, b, o, J, bK, j, aH, aI, aJ, K, aK, bL, bM, aL, aM int32
	var bN, L, aN, p, aO, aP, N, O, aQ, aR, bO, aS, aT, aU, aV, aW int32
	var P, aX, Q, R, aY, aZ, a0, a1, bP, a2, a3, a4, S, a5, k, l int32
	var q, a6, bQ, bR, T, a7, bS, bT, bU, U, V int32
	var bV, a8, W int64
	a9 = m.G0
	f = a9 - 16
	m.G0 = f
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ba&32 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bc&64 != 0 {
		goto p
	}
q:
	if l2 == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 == bt {
		goto r
	}
	if l2 == 1 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l3 == bu {
		goto s
	}
	if uint32(l2) < 3 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l3 == bv {
		goto t
	}
	if l2 == 3 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l3 == bw {
		goto u
	}
	if uint32(l2) < 5 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l3 == bx {
		goto v
	}
	if l2 == 5 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if l3 == by {
		goto w
	}
	if uint32(l2) < 7 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if l3 == bz {
		goto x
	}
	if l2 == 7 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bA == l3 {
		goto y
	}
b:
	I = l1
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bB&16 == 0 {
		goto A
	}
	d = *(*int32)(unsafe.Add(a, uint32(I)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l3 == bC {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l3 == bD {
		goto C
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l3 == bE {
		goto D
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if l3 == bF {
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l3 == bG {
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l3 == bH {
		goto G
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l3 == bI {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bJ != l3 {
		I = d
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	b = d
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
I:
	V = 1
e:
	m.G0 = f + 16
	m.StepsLeft = c
	return V
f:
	J = f + 8
	bK = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if bK == 0 {
		goto J
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+24))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	aI = 32 - aH
	if j != 0 {
		goto K
	}
	aJ = 0
L:
	K = j + aJ<<2
	aK = l3 & 7
	if aK != 0 {
		goto M
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = 192
	if bM&aL == aL {
		goto N
	}
	aM = 20
O:
	bN = *(*int32)(unsafe.Add(a, uint32(l3+aM)))
	L = bN
g:
	aN = L * -1640531527
	if uint32(aN) <= 1 {
		goto P
	}
	p = aN & -2
Q:
	aO = int32(uint32(p) >> (uint(aH) % 32))
	aP = aO << 2
	N = K + aP
	O = aP + j
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aQ == 0 {
		k = N
		l = O
		goto c
	}
	if p == aQ&-2 {
		goto R
	}
S:
	aS = -1
	aT = int32(int64(aS<<(uint(aI)%32)) ^ int64(aS))
	aU = aT & (aO + 1)
	aV = aU << 2
	aW = K + aV
	P = aV + j
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if aX == 0 {
		k = aW
		l = P
		goto c
	}
	Q = 2
	R = aW
	aY = aX
	aZ = P
	a0 = aU
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == aY&-2 {
		goto U
	}
h:
	a2 = (Q + a0) & aT
	a3 = a2 << 2
	a4 = K + a3
	S = a3 + j
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a5 != 0 {
		Q = Q + 1
		R = a4
		aY = a5
		aZ = S
		a0 = a2
		goto T
	}
	k = a4
	l = S
c:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(J))) = k
V:
	W = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l7))) = W
	q = 0
	a6 = base.I32_wrap_i64(W)
	if a6 == q {
		T = q
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(W)>>32)))))
	if uint32(bQ) < 2 {
		T = 0
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a6)))
	T = bR & -8
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = T
	a7 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if a7 == 0 {
		U = q
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(bT) < 2 {
		U = q
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	U = bU & 7
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = U
	goto I
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if r != 0 {
		goto W
	}
	m.StepsLeft = c - 1
	bb = Fn5470(m, l1, l0)
	a = m.M
	c = m.StepsLeft
	if bb == 0 {
		goto X
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l6))) = s
	if s != 0 {
		o = s
		goto f
	}
	V = 0
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(l6))) = r
	o = r
	goto f
X:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l6))) = X
	V = X
	goto e
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if Y == 0 {
		goto Y
	}
	e = Y
Z:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3 != be {
		goto aa
	}
	aa = e
ab:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab != 0 {
		D = ab
		goto k
	}
	b = 0
	goto a
l:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= bq {
		goto ac
	}
ad:
	goto q
Y:
	m.StepsLeft = c - 1
	bd = Fn5470(m, l1, l0)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if Z == 0 {
		goto l
	}
	e = Z
	goto Z
m:
	b = 0
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto m
k:
	aD = D & -8
	aE = D & 7
	if base.B2i32(aD != l1)|base.B2i32(uint32(aE) < uint32(l2)) == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aE
	b = aD
	goto a
ag:
	t = f + 8
	bg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bg == 0 {
		goto ah
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	ad = 32 - ac
	if g != 0 {
		goto ai
	}
	ae = 0
aj:
	u = g + ae<<2
	af = l3 & 7
	if af != 0 {
		goto ak
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)))
	ag = 192
	if bi&ag == ag {
		goto al
	}
	ah = 20
am:
	bj = *(*int32)(unsafe.Add(a, uint32(l3+ah)))
	v = bj
n:
	ai = v * -1640531527
	if uint32(ai) <= 1 {
		goto an
	}
	n = ai & -2
ao:
	aj = int32(uint32(n) >> (uint(ac) % 32))
	ak = aj << 2
	w = u + ak
	x = ak + g
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		h = w
		i = x
		goto d
	}
	if n == al&-2 {
		goto ap
	}
aq:
	an = -1
	ao = int32(int64(an<<(uint(ad)%32)) ^ int64(an))
	ap = ao & (aj + 1)
	aq = ap << 2
	ar = u + aq
	y = aq + g
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if as == 0 {
		h = ar
		i = y
		goto d
	}
	z = 2
	A = ar
	at = as
	au = y
	av = ap
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n == at&-2 {
		goto as
	}
at:
	ax = (z + av) & ao
	ay = ax << 2
	az = u + ay
	B = ay + g
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if aA != 0 {
		z = z + 1
		A = az
		at = aA
		au = B
		av = ax
		goto ar
	}
	h = az
	i = B
d:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t))) = h
au:
	bV = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bV
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = l3
	C = base.I32_wrap_i64(a8)
	if C == 0 {
		goto ae
	}
	aB = base.I32_wrap_i64(int64(uint64(a8) >> 32))
	bm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 2 <= uint32(bm) {
		goto av
	}
	aC = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
	bo = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(bo) < 2 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	D = bp
	goto k
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bf != l3 {
		goto ag
	}
	aa = e + 8
	goto ab
ah:
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	goto au
ai:
	ae = int32(1) << (uint(ad) % 32)
	goto aj
ak:
	if af != 4 {
		v = l3 * -1640531527
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3^4)+8))
	v = bh
	goto n
al:
	ah = 28
	goto am
an:
	n = -2
	goto ao
ap:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	bk = *(*int32)(unsafe.Add(a, uint32(am&-8+am&7<<2)+4))
	if bk == l3 {
		h = w
		i = x
		goto d
	}
	goto aq
as:
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	bl = *(*int32)(unsafe.Add(a, uint32(aw&-8+aw&7<<2)+4))
	if bl == l3 {
		h = A
		i = au
		goto d
	}
	goto at
av:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	aC = bn
	goto aw
af:
	b = 0
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	E = l0 + 1104
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if E == br {
		goto ax
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	G = l0 + 1128
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if G == bs {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto ad
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = F + 3936
	aF = *(*int32)(unsafe.Add(a, uint32(F)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aF
	*(*int32)(unsafe.Add(a, uint32(aF))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+3940)) = E
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = H + 3816
	aG = *(*int32)(unsafe.Add(a, uint32(H)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aG
	*(*int32)(unsafe.Add(a, uint32(aG))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+3820)) = G
	goto aA
y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	b = l1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	b = l1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	b = l1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 2
	b = l1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 3
	b = l1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 4
	b = l1
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	b = l1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 6
	b = l1
	goto a
A:
	b = 0
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	b = d
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	b = d
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 2
	b = d
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 3
	b = d
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 4
	b = d
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	b = d
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 6
	b = d
	goto a
J:
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	goto V
K:
	aJ = int32(1) << (uint(aI) % 32)
	goto L
M:
	if aK != 4 {
		L = l3 * -1640531527
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3^4)+8))
	L = bL
	goto g
N:
	aM = 28
	goto O
P:
	p = -2
	goto Q
R:
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	bO = *(*int32)(unsafe.Add(a, uint32(aR&-8+aR&7<<2)+4))
	if bO == l3 {
		k = N
		l = O
		goto c
	}
	goto S
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	bP = *(*int32)(unsafe.Add(a, uint32(a1&-8+a1&7<<2)+4))
	if bP == l3 {
		k = R
		l = aZ
		goto c
	}
	goto h
	goto h
}
func Fn6005(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c9, d, da, db, dc, aD, dd, ac, de, aE, ad, ae, c, k, aF, aG int32
	var aH, aI, x, l, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, y, aS, aT int32
	var z, aU, af, df, aV, ag, A, aW, aX, aY, dg, aZ, B, ah, f, n int32
	var a0, a1, a2, a3, C, o, a4, a5, a6, a7, a8, a9, ba, bb, bc, D int32
	var bd, be, E, bf, ai, dh, bg, aj, F, bh, bi, bj, di, bk, G, ak int32
	var g, p, bl, bm, bn, bo, H, q, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, I, by, bz, J, bA, al, dj, bB, am, K, bC, bD, bE, dk, bF int32
	var L, an, h, r, bG, bH, bI, bJ, N, s, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, O, bT, bU, P, bV, ao, dl, bW, ap, Q, bX, bY, bZ int32
	var dm, b0, R, aq, b1, i, t, b2, b3, b4, b5, S, u, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, T, cf, cg, U, ch, ar, dn, ci, as, V int32
	var cj, ck, cl, do, cm, W, at, j, v, cn, co, cp, cq, X, w, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, Y, cA, cB, Z, cC, au, dp, cD int32
	var av, aa, cE, cF, cG, dq, cH, aw, dr, ax, cI, ay, ab, cJ, ds, dt int32
	var cK, du, az, cL, cM, cN, aA, e, dv, cO, dw, dx, dy, cP, dz, cQ int32
	var dA, cR, cS, dB, aB, dC, cT, dD, cU, aC, dE, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, dF, c8, dG int64
	_, _, _ = dt, dz, dG
	c9 = m.G0
	d = c9 - 32
	m.G0 = d
	da = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if da == 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch dc - 2 {
	case 0, 3:
		goto a
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aD != 0 {
		goto u
	}
	ac = 0
v:
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cZ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	de = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if de == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad + ae
	if ae == 0 {
		goto a
	}
	if uint32(ae) <= 7 {
		goto i
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(ad)))
	c = d + 16
	k = 8
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aF) <= uint32(aG) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619816
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8617714
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if cI != 0 {
		goto x
	}
	az = ax
y:
	if l0+76 != az {
		goto z
	}
A:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cM != 0 {
		goto B
	}
	aB = cL
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	if aB != 4 {
		goto D
	}
E:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dC != 1 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cT == 0 {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cU = cT * 12
	aC = dD
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
	cV = 12
	cW = cU - cV
	if cW != 0 {
		cU = cW
		aC = aC + cV
		goto F
	}
l:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cY != l0+16 {
		goto G
	}
H:
	m.G0 = d + 32
	m.StepsLeft = b
	return
u:
	dd = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	ac = dd
	goto v
I:
	c1 = int64(uint64(c0) >> 32)
	if c1 == 4293984256 {
		goto J
	}
	c3 = c0
	c4 = c1
K:
	if base.B2i32(c3&4294967295 == 2)|base.B2i32(c4 != 4294902272) != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if G == ak {
		goto a
	}
	if uint32(ak) < uint32(G) {
		goto b
	}
	if uint32(ak-G) <= 7 {
		goto i
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(G)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = 8
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bl) <= uint32(bm) {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aH = aG - aF
	if uint32(k) <= uint32(aH) {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aI-x) < uint32(k) {
		goto c
	}
	l = k + x
	aJ = aI - l
	if uint32(k-aH) < uint32(aJ) {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = aR - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) < uint32(aS) {
		goto P
	}
	aX = aS
	aY = y
Q:
	m.StepsLeft = b - 1
	Fn10874(m, aY, aX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto I
m:
	goto c
N:
	m.StepsLeft = b - 1
	Fn2398(m, c, l0, k)
	a = m.M
	b = m.StepsLeft
	goto m
O:
	if uint32(l) <= uint32(x) {
		goto c
	}
	aK = x
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aM) < uint32(aL) {
		goto M
	}
	aN = aM - aL
	aO = l - aK
	if uint32(aN) < uint32(aO) {
		goto S
	}
	aP = aO
T:
	m.StepsLeft = b - 1
	Fn2398(m, c, l0, aP)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aQ) < uint32(l) {
		aK = aQ
		goto R
	}
	goto c
S:
	aP = aN
	goto T
U:
	dg = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	aZ = dg + ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ - z
	goto m
P:
	aT = 12
	z = aJ
	aU = y
	af = aR*aT - aT
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = df + af
	ag = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if uint32(z) <= uint32(ag) {
		goto U
	}
	A = aU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(A) < uint32(aW) {
		z = z - ag
		aU = A
		af = af - 12
		goto V
	}
	aX = aW
	aY = A
	goto Q
J:
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if B == ah {
		goto a
	}
	if uint32(ah) < uint32(B) {
		goto b
	}
	if uint32(ah-B) <= 7 {
		goto i
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(B)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = 8
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(a0) <= uint32(a1) {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
X:
	c3 = c2
	c4 = int64(uint64(c2) >> 32)
	goto K
Y:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
W:
	a2 = a1 - a0
	if uint32(n) <= uint32(a2) {
		goto Z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(a3-C) < uint32(n) {
		goto d
	}
	o = n + C
	a4 = a3 - o
	if uint32(n-a2) < uint32(a4) {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = bc - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(D) < uint32(bd) {
		goto ab
	}
	bi = bd
	bj = D
ac:
	m.StepsLeft = b - 1
	Fn10874(m, bj, bi)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto X
n:
	goto d
Z:
	m.StepsLeft = b - 1
	Fn2398(m, c, f, n)
	a = m.M
	b = m.StepsLeft
	goto n
aa:
	if uint32(o) <= uint32(C) {
		goto d
	}
	a5 = C
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(a7) < uint32(a6) {
		goto Y
	}
	a8 = a7 - a6
	a9 = o - a5
	if uint32(a8) < uint32(a9) {
		goto ae
	}
	ba = a9
af:
	m.StepsLeft = b - 1
	Fn2398(m, c, f, ba)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bb) < uint32(o) {
		a5 = bb
		goto ad
	}
	goto d
ae:
	ba = a8
	goto af
ag:
	di = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	bk = di + aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bk - E
	goto n
ab:
	be = 12
	E = a4
	bf = D
	ai = bc*be - be
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = dh + ai
	aj = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	if uint32(E) <= uint32(aj) {
		goto ag
	}
	F = bf - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(F) < uint32(bh) {
		E = E - aj
		bf = F
		ai = ai - 12
		goto ah
	}
	bi = bh
	bj = F
	goto ac
ai:
	if c5 == 0 {
		goto a
	}
	c6 = c5
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(an) < uint32(L) {
		goto b
	}
	if uint32(an-L) < 8 {
		goto a
	}
	if L == an {
		goto j
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(L)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = 8
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bG) <= uint32(bH) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bn = bm - bl
	if uint32(p) <= uint32(bn) {
		goto am
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bo-H) < uint32(p) {
		goto e
	}
	q = p + H
	bp = bo - q
	if uint32(p-bn) < uint32(bp) {
		goto an
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = bx - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(I) < uint32(by) {
		goto ao
	}
	bD = by
	bE = I
ap:
	m.StepsLeft = b - 1
	Fn10874(m, bE, bD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto ai
o:
	goto e
am:
	m.StepsLeft = b - 1
	Fn2398(m, c, g, p)
	a = m.M
	b = m.StepsLeft
	goto o
an:
	if uint32(q) <= uint32(H) {
		goto e
	}
	bq = H
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bs) < uint32(br) {
		goto al
	}
	bt = bs - br
	bu = q - bq
	if uint32(bt) < uint32(bu) {
		goto ar
	}
	bv = bu
as:
	m.StepsLeft = b - 1
	Fn2398(m, c, g, bv)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bw) < uint32(q) {
		bq = bw
		goto aq
	}
	goto e
ar:
	bv = bt
	goto as
at:
	dk = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	bF = dk + am
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bF - J
	goto o
ao:
	bz = 12
	J = bp
	bA = I
	al = bx*bz - bz
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bB = dj + al
	am = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	if uint32(J) <= uint32(am) {
		goto at
	}
	K = bA - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(K) < uint32(bC) {
		J = J - am
		bA = K
		al = al - 12
		goto au
	}
	bD = bC
	bE = K
	goto ap
av:
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(aq) < uint32(R) {
		goto b
	}
	if uint32(aq-R) < 8 {
		goto a
	}
	if R == aq {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = 8
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(b2) <= uint32(b3) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bI = bH - bG
	if uint32(r) <= uint32(bI) {
		goto ay
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bJ-N) < uint32(r) {
		goto f
	}
	s = r + N
	bK = bJ - s
	if uint32(r-bI) < uint32(bK) {
		goto az
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = bS - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	bT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(O) < uint32(bT) {
		goto aA
	}
	bY = bT
	bZ = O
aB:
	m.StepsLeft = b - 1
	Fn10874(m, bZ, bY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto av
p:
	goto f
ay:
	m.StepsLeft = b - 1
	Fn2398(m, c, h, r)
	a = m.M
	b = m.StepsLeft
	goto p
az:
	if uint32(s) <= uint32(N) {
		goto f
	}
	bL = N
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bN) < uint32(bM) {
		goto ax
	}
	bO = bN - bM
	bP = s - bL
	if uint32(bO) < uint32(bP) {
		goto aD
	}
	bQ = bP
aE:
	m.StepsLeft = b - 1
	Fn2398(m, c, h, bQ)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bR) < uint32(s) {
		bL = bR
		goto aC
	}
	goto f
aD:
	bQ = bO
	goto aE
aF:
	dm = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	b0 = dm + ap
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b0 - P
	goto p
aA:
	bU = 12
	P = bK
	bV = O
	ao = bS*bU - bU
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bW = dl + ao
	ap = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	if uint32(P) <= uint32(ap) {
		goto aF
	}
	Q = bV - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(Q) < uint32(bX) {
		P = P - ap
		bV = Q
		ao = ao - 12
		goto aG
	}
	bY = bX
	bZ = Q
	goto aB
aH:
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(at) < uint32(W) {
		goto b
	}
	if uint32(at-W) < 8 {
		goto a
	}
	if W == at {
		goto j
	}
	dF = *(*int64)(unsafe.Add(a, uint32(W)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = 8
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cn) <= uint32(co) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	b4 = b3 - b2
	if uint32(t) <= uint32(b4) {
		goto aK
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(b5-S) < uint32(t) {
		goto g
	}
	u = t + S
	b6 = b5 - u
	if uint32(t-b4) < uint32(b6) {
		goto aL
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = ce - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	cf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(T) < uint32(cf) {
		goto aM
	}
	ck = cf
	cl = T
aN:
	m.StepsLeft = b - 1
	Fn10874(m, cl, ck)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto aH
q:
	goto g
aK:
	m.StepsLeft = b - 1
	Fn2398(m, c, i, t)
	a = m.M
	b = m.StepsLeft
	goto q
aL:
	if uint32(u) <= uint32(S) {
		goto g
	}
	b7 = S
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(b9) < uint32(b8) {
		goto aJ
	}
	ca = b9 - b8
	cb = u - b7
	if uint32(ca) < uint32(cb) {
		goto aP
	}
	cc = cb
aQ:
	m.StepsLeft = b - 1
	Fn2398(m, c, i, cc)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cd) < uint32(u) {
		b7 = cd
		goto aO
	}
	goto g
aP:
	cc = ca
	goto aQ
aR:
	do = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	cm = do + as
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cm - U
	goto q
aM:
	cg = 12
	U = b6
	ch = T
	ar = ce*cg - cg
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ci = dn + ar
	as = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	if uint32(U) <= uint32(as) {
		goto aR
	}
	V = ch - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	cj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(V) < uint32(cj) {
		U = U - as
		ch = V
		ar = ar - 12
		goto aS
	}
	ck = cj
	cl = V
	goto aN
aT:
	aw = base.I32_wrap_i64(c7)
	if uint32(aw) < 2 {
		goto k
	}
	switch aw - 2 {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	}
	if ac == 0 {
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32, int32, int64, int32))(m, base.I32_wrap_i64(int64(uint64(c7)>>32)), aw, b1, dF, dr)
	a = m.M
	b = m.StepsLeft
k:
	c8 = c6 - 1
	if c8 != 0 {
		c6 = c8
		goto aj
	}
	goto a
aW:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605371
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	cp = co - cn
	if uint32(v) <= uint32(cp) {
		goto aX
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)+28))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cq-X) < uint32(v) {
		goto h
	}
	w = v + X
	cr = cq - w
	if uint32(v-cp) < uint32(cr) {
		goto aY
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = cz - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(Y) < uint32(cA) {
		goto aZ
	}
	cF = cA
	cG = Y
a0:
	m.StepsLeft = b - 1
	Fn10874(m, cG, cF)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto aT
r:
	goto h
aX:
	m.StepsLeft = b - 1
	Fn2398(m, c, j, v)
	a = m.M
	b = m.StepsLeft
	goto r
aY:
	if uint32(w) <= uint32(X) {
		goto h
	}
	cs = X
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cu) < uint32(ct) {
		goto aW
	}
	cv = cu - ct
	cw = w - cs
	if uint32(cv) < uint32(cw) {
		goto a2
	}
	cx = cw
a3:
	m.StepsLeft = b - 1
	Fn2398(m, c, j, cx)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(cy) < uint32(w) {
		cs = cy
		goto a1
	}
	goto h
a2:
	cx = cv
	goto a3
a4:
	dq = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	cH = dq + av
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cH - Z
	goto r
aZ:
	cB = 12
	Z = cr
	cC = Y
	au = cz*cB - cB
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cD = dp + au
	av = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	if uint32(Z) <= uint32(av) {
		goto a4
	}
	aa = cC - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	cE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(aa) < uint32(cE) {
		Z = Z - av
		cC = aa
		au = au - 12
		goto a5
	}
	cF = cE
	cG = aa
	goto a0
aV:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607998
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
	goto k
x:
	ay = ax
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == 0 {
		goto s
	}
	cJ = 1
	ds = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ab))), base.Ui32(cJ)))
	if ds != cJ {
		goto s
	}
	dt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
s:
	cK = ay + 4
	if uint32(cK) < uint32(ax+cI<<2) {
		ay = cK
		goto a6
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	az = du
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	cN = cM << 2
	aA = cL
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	if dv != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609588
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = dB
	goto C
t:
	cR = 4
	cS = cN - cR
	if cS != 0 {
		cN = cS
		aA = aA + cR
		goto a7
	}
	goto a9
ba:
	dA = m.G1
	*(*int32)(unsafe.Add(a, uint32(dA+40))) = cQ
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	cO = 1
	dw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e)+4)), base.Ui32(cO)))
	if dw == cO {
		goto bb
	}
bc:
	goto t
bb:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dx != 1 {
		m.StepsLeft = b - 1
		Fn1210(m, e+12)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, e)
		a = m.M
		b = m.StepsLeft
		goto bc
	}
	dy = *(*int32)(unsafe.Add(a, uint32(e)+88))
	cP = *(*int32)(unsafe.Add(a, _consts[32]))
	dz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	m.StepsLeft = b - 1
	cQ = Fn932(m, e+24)
	a = m.M
	b = m.StepsLeft
	if cQ != 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn1210(m, e+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, e-cP+96)
	a = m.M
	b = m.StepsLeft
	dG = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, _consts[67])), base.Ui64(base.I64_extend_i32_u(cP+dy))))
	goto t
D:
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto E
G:
	m.StepsLeft = b - 1
	Fn1062(m, cY)
	a = m.M
	b = m.StepsLeft
	goto H
}
func Fn6309(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var av, aw, B, c, ax, ay, C, az, aA, aB, aC, h, D, aD, aE, E int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, o, F, G, H, r, aO, I int32
	var aP, k, J, s, t, K, L, u, d, N, O, P, Q, e, aQ, aR int32
	var R, aS, aT, aU, aV, i, S, aW, aX, T, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, p, U, V, W, v, a7, X, a8, l, Y, Z, aa, f int32
	var a9, ba, ab, bb, bc, bd, be, j, ac, bf, bg, ad, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, q, ae, af, ag, w, bq, ah, br, n, ai, x int32
	var y, aj, ak, z, g, al, am, an int32
	var ao, ap, A, aq, ar, as, at, au int64
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av-16))))
	if aw&8 != 0 {
		goto j
	}
	A = base.I64_reinterpret_f64(l1)
	if A&255*72340172838076673 == A {
		goto k
	}
	if uint32(l3) < uint32(l2) {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aa != 0 {
		n = aa
		goto e
	}
	f = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		j = f
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if at&-4294967296 == -515396075520 {
		j = f
		goto a
	}
	ab = base.I32_wrap_i64(at)
	if ab == 0 {
		j = f
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(ab+40)))
	if base.B2i32(au&8 == 0) == 0 {
		goto l
	}
	if au&16 == 0 {
		j = f
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bb != 0 {
		j = f
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bc != 0 {
		j = f
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if bd != 0 {
		j = 1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	j = base.B2i32(be != 0)
a:
	ac = j
m:
	if ac != 0 {
		n = f
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf-16))))
	if bg&8 == 0 {
		n = f
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25489056 {
		n = f
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bk == 0 {
		n = f
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) != 0 {
		goto n
	}
	ae = 25494368
	if uint32(q) < uint32(ae) {
		goto o
	}
	af = ae
p:
	if uint32(q) < 25494080 {
		goto q
	}
	ag = af
r:
	w = base.I32_div_s(q-ag, int32(24))
	if base.B2i32(14 < uint32(w))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(w)%32))&1 == 0) != 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[2])))
	ah = bq
t:
	br = base.I32_div_u_s(bm-bn, ah)
	n = br
e:
	if uint32(n) < uint32(l3) {
		goto i
	}
	if uint32(l3) <= uint32(l2) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	x = (l3 - l2) & 7
	if x != 0 {
		goto u
	}
	z = l2
v:
	if 4294967288 < uint32(l2-l3) {
		goto d
	}
	g = ai + z<<3
	al = l3 - z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*float64)(unsafe.Add(a, uint32(g))) = l1
	*(*float64)(unsafe.Add(a, uint32(g+56))) = l1
	*(*float64)(unsafe.Add(a, uint32(g+48))) = l1
	*(*float64)(unsafe.Add(a, uint32(g+40))) = l1
	*(*float64)(unsafe.Add(a, uint32(g+32))) = l1
	*(*float64)(unsafe.Add(a, uint32(g+24))) = l1
	*(*float64)(unsafe.Add(a, uint32(g+16))) = l1
	am = 8
	*(*float64)(unsafe.Add(a, uint32(g+am))) = l1
	an = al - am
	if an != 0 {
		g = g - -64
		al = an
		goto w
	}
d:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613995
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583909
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if uint32(l3) < uint32(l2) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if B != 0 {
		k = B
		goto f
	}
	c = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax-16))))
	if ay&8 != 0 {
		h = c
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if ao&-4294967296 == -515396075520 {
		h = c
		goto b
	}
	C = base.I32_wrap_i64(ao)
	if C == 0 {
		h = c
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(ap&8 == 0) == 0 {
		goto x
	}
	if ap&16 == 0 {
		h = c
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if az != 0 {
		h = c
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aA != 0 {
		h = c
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aB != 0 {
		h = 1
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	h = base.B2i32(aC != 0)
b:
	D = h
y:
	if D != 0 {
		k = c
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD-16))))
	if aE&8 == 0 {
		k = c
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 25489056 {
		k = c
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aI == 0 {
		k = c
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E+16)))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+8))))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(uint32(o) < 25493792)|base.B2i32(25494656 <= uint32(o)) != 0 {
		goto z
	}
	F = 25494368
	if uint32(o) < uint32(F) {
		goto A
	}
	G = F
B:
	if uint32(o) < 25494080 {
		goto C
	}
	H = G
D:
	r = base.I32_div_s(o-H, int32(24))
	if base.B2i32(14 < uint32(r))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(r)%32))&1 == 0) != 0 {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[2])))
	I = aO
F:
	aP = base.I32_div_u_s(aK-aL, I)
	k = aP
f:
	if uint32(k) < uint32(l3) {
		goto i
	}
	if uint32(l3) <= uint32(l2) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	s = (l3 - l2) & 7
	if s != 0 {
		goto G
	}
	u = l2
H:
	if 4294967288 < uint32(l2-l3) {
		goto d
	}
	d = J + u<<3
	N = l3 - u
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*float64)(unsafe.Add(a, uint32(d))) = l1
	*(*float64)(unsafe.Add(a, uint32(d+56))) = l1
	*(*float64)(unsafe.Add(a, uint32(d+48))) = l1
	*(*float64)(unsafe.Add(a, uint32(d+40))) = l1
	*(*float64)(unsafe.Add(a, uint32(d+32))) = l1
	*(*float64)(unsafe.Add(a, uint32(d+24))) = l1
	*(*float64)(unsafe.Add(a, uint32(d+16))) = l1
	O = 8
	*(*float64)(unsafe.Add(a, uint32(d+O))) = l1
	P = N - O
	if P != 0 {
		d = d - -64
		N = P
		goto I
	}
	goto d
x:
	D = 1
	goto y
E:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
z:
	I = 1
	goto F
A:
	G = 25494080
	goto B
C:
	H = 25493792
	goto D
G:
	t = J + l2<<3
	K = s
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*float64)(unsafe.Add(a, uint32(t))) = l1
	L = K - 1
	if L != 0 {
		t = t + 8
		K = L
		goto J
	}
	u = l2 + s
	goto H
k:
	if uint32(l3) < uint32(l2) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if Q != 0 {
		l = Q
		goto g
	}
	e = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ-16))))
	if aR&8 != 0 {
		i = e
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if aq&-4294967296 == -515396075520 {
		i = e
		goto c
	}
	R = base.I32_wrap_i64(aq)
	if R == 0 {
		i = e
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(R+40)))
	if base.B2i32(ar&8 == 0) == 0 {
		goto K
	}
	if ar&16 == 0 {
		i = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aS != 0 {
		i = e
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aT != 0 {
		i = e
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aU != 0 {
		i = 1
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	i = base.B2i32(aV != 0)
c:
	S = i
L:
	if S != 0 {
		l = e
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 == 0 {
		l = e
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != 25489056 {
		l = e
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if a1 == 0 {
		l = e
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+8))))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	p = *(*int32)(unsafe.Add(a, uint32(a6)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) != 0 {
		goto M
	}
	U = 25494368
	if uint32(p) < uint32(U) {
		goto N
	}
	V = U
O:
	if uint32(p) < 25494080 {
		goto P
	}
	W = V
Q:
	v = base.I32_div_s(p-W, int32(24))
	if base.B2i32(14 < uint32(v))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(v)%32))&1 == 0) != 0 {
		goto R
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[2])))
	X = a7
S:
	a8 = base.I32_div_u_s(a3-a4, X)
	l = a8
g:
	if uint32(l) < uint32(l3) {
		goto i
	}
	Y = (l3 - l2) << 3
	if Y == 0 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if as&-4294967296 != -523986010112 {
		goto T
	}
	Z = 0
U:
	base.MemoryFill(m, l2<<3+Z, base.I32_wrap_i64(A), Y)
	m.StepsLeft = b
	return
K:
	S = 1
	goto L
R:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
M:
	X = 1
	goto S
N:
	V = 25494080
	goto O
P:
	W = 25493792
	goto Q
T:
	Z = base.I32_wrap_i64(as)
	goto U
l:
	ac = 1
	goto m
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ah = 1
	goto t
o:
	af = 25494080
	goto p
q:
	ag = 25493792
	goto r
u:
	y = ai + l2<<3
	aj = x
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*float64)(unsafe.Add(a, uint32(y))) = l1
	ak = aj - 1
	if ak != 0 {
		y = y + 8
		aj = ak
		goto V
	}
	z = l2 + x
	goto v
}
func Fn6429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var o, k, l, J, K, L, e, p, aD, aE, N, aF, aG, O, aH, aI int32
	var P, aJ, aK, z, Q, q, R, aL, aM, S, T, r, h, s, f, t int32
	var aN, g, c, U, d, V, W, n, X, Y, Z, u, aa, aO, aP, aQ int32
	var ab, ac, A, ad, ae, B, af, ag, ah, C, D, aR, ai, aj, ak, al int32
	var E, am, an, ao, ap, aS, i, aq, ar, aT, v, aU, aV, F, as, at int32
	var aW, au, av, aw, w, x, j, aX, G, H, y, I, ax, ay, az, aA int32
	var aB, aC int32
	o = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == o {
		goto f
	}
	if l == k {
		goto b
	}
	r = k - l
	h = 0
	s = o
	f = o
	t = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aN + h
	c = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= c {
		goto h
	}
	U = 255
	if uint32((base.I32_clz((c^-1)&U)-29)&U) <= 252 {
		goto a
	}
	d = base.I32_clz(c<<24 ^ -1)
	V = h + d
	if uint32(r) < uint32(V) {
		goto i
	}
	Y = -32
	Z = g + 1
	u = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(c == Y)&base.B2i32(u&Y != -96)|base.B2i32(c == -19)&base.B2i32(-97 < u)|(base.B2i32(c == -16)&base.B2i32(u < -112)|base.B2i32(c == -12)&base.B2i32(-113 < u)) != 0 {
		goto a
	}
	aa = c & 255
	if uint32(c) <= 4294967231 {
		goto c
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if -64 <= aO {
		goto a
	}
	if d == 2 {
		goto c
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	if -65 < aP {
		goto a
	}
	if d == 3 {
		goto c
	}
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	if -65 < aQ {
		goto a
	}
	if d == 1 {
		G = aa
		H = s
		y = f
		I = t
		goto d
	}
c:
	ab = -1
	ac = int32(int64(ab<<(uint(7-d)%32))^int64(ab)) & aa
	A = d - 1
	ad = A & 3
	if ad != 0 {
		goto j
	}
	al = g
	E = ac
	am = A
	an = s
	ao = t
k:
	ap = 2
	aS = *(*int32)(unsafe.Add(a, uint32(d<<(uint(ap)%32))+uint32(_consts[68])))
	if 3 <= uint32(d-ap) {
		goto l
	}
	w = E
	x = an
	j = ao
m:
	if base.B2i32(x&67108832 == 864)|base.B2i32(uint32(w) < uint32(aS)) != 0 {
		goto e
	}
	if uint32(j) < 65536 {
		G = w
		H = x
		y = f
		I = j
		goto d
	}
	if 1114111 < uint32(j) {
		goto e
	}
	aX = int32(uint32(j)>>10) + -64
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(aX)
	G = w
	H = x
	y = f + 1
	I = j
d:
	*(*uint8)(unsafe.Add(a, uint32(l1+y))) = uint8(G)
	ax = V - 1
	ay = H
	az = y
	aA = I
n:
	aB = 1
	aC = ax + aB
	if uint32(aC) < uint32(r) {
		h = aC
		s = ay
		f = az + aB
		t = aA
		goto g
	}
b:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591289
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591234
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8593886
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l == k {
		goto b
	}
	J = k - l
	K = J & 3
	L = 0
	if uint32(l-k) <= 4294967292 {
		goto q
	}
	Q = L
r:
	q = Q
	R = K
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+q))))
	*(*uint8)(unsafe.Add(a, uint32(l1+q))) = uint8(aM)
	S = 1
	T = R - S
	if T != 0 {
		q = q + S
		R = T
		goto s
	}
	goto b
q:
	e = L
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = l1 + e
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+e))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aE)
	N = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+e+N))))
	*(*uint8)(unsafe.Add(a, uint32(p+N))) = uint8(aG)
	O = 2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+e+O))))
	*(*uint8)(unsafe.Add(a, uint32(p+O))) = uint8(aI)
	P = 3
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+e+P))))
	*(*uint8)(unsafe.Add(a, uint32(p+P))) = uint8(aK)
	z = e + 4
	if J&-4 != z {
		e = z
		goto t
	}
	if K == 0 {
		goto b
	}
	Q = z
	goto r
h:
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(c)
	ax = h
	ay = s
	az = f
	aA = t
	goto n
i:
	if uint32(r) < uint32(h+2) {
		goto p
	}
	W = -32
	n = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	X = -112
	if base.B2i32(c == W)&base.B2i32(n&W != -96)|base.B2i32(c == -19)&base.B2i32(-97 < n)|(base.B2i32(c == -16)&base.B2i32(n < X)|base.B2i32(c == -12)&base.B2i32(X <= n))|(base.B2i32(d == 3)|base.B2i32(-64 <= n)) != 0 {
		goto a
	}
	if uint32(r) < uint32(h+3) {
		goto o
	}
	goto a
j:
	ae = g
	B = ac
	af = A
	ag = ad
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = B << 6
	C = 1
	D = ae + C
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ai = ah | aR&63
	aj = af - C
	ak = ag - C
	if ak != 0 {
		ae = D
		B = ai
		af = aj
		ag = ak
		goto u
	}
	al = D
	E = ai
	am = aj
	an = B
	ao = ah
	goto k
l:
	i = al + 4
	aq = E
	ar = am
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	v = 63
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i-2))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i-3))))
	F = 6
	as = aT&v | (aU&v|(aq<<12|aV&v<<(uint(F)%32)))<<(uint(F)%32)
	at = as << (uint(F) % 32)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	au = at | aW&v
	av = 4
	aw = ar - av
	if aw != 0 {
		i = i + av
		aq = au
		ar = aw
		goto v
	}
	w = au
	x = as
	j = at
	goto m
}
func Fn6683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var cS, j, al, am, a6, N, cT, an, ao, a7, ap, a8, O, d, a9, q int32
	var ba, P, cU, A, I, cV, bb, aq, bc, cW, bd, ar, cX, be, as, bf int32
	var cY, bg, at, k, r, Q, cZ, B, aa, c0, bh, bi, au, c1, bj, bk int32
	var c2, bl, bm, av, c3, bn, bo, s, c4, bp, bq, br, R, aw, l, ax int32
	var ab, ay, az, aA, S, bs, bt, aB, aC, bu, c5, aD, bv, bw, bx, ac int32
	var aE, g, c, by, T, c6, C, J, c7, bz, aF, bA, c8, bB, aG, c9 int32
	var bC, aH, bD, da, bE, aI, n, t, U, db, D, ad, dc, bF, bG, aJ int32
	var dd, bH, bI, de, bJ, bK, aK, df, bL, bM, u, bN, aL, bO, dg, e int32
	var bP, V, dh, E, K, di, bQ, aM, bR, dj, bS, aN, dk, bT, aO, bU int32
	var dl, bV, aP, o, v, W, dm, F, ae, dn, bW, bX, aQ, do, bY, bZ int32
	var dp, b0, b1, aR, dq, b2, b3, w, af, X, ag, ah, ai, b4, b5, dr int32
	var b6, b7, aS, aT, b8, b9, f, x, ca, Y, ds, G, L, dt, cb, aU int32
	var cc, du, cd, aV, dv, ce, aW, cf, dw, cg, aX, p, y, Z, dx, H int32
	var aj, dy, ch, ci, aY, dz, cj, ck, dA, cl, cm, aZ, dB, cn, co, z int32
	var cp, cq, cr, cs, ct, cu, cv, cw, a0, a1, cx, dC, a2, cy, cz, cA int32
	var a3, cB, a4, a5, cC, dD, cD, cE, cF, cG, cH, cI, h, i, dE, cJ int32
	var dF, cK, dG, cL, dH, cM, dI, cN, dJ, cO, dK, cP, dL, cQ, cR, ak int32
	_ = cT
	cS = m.G0
	j = cS - 16
	m.G0 = j
	if uint32(l1) < 2 {
		ak = 1
		goto i
	}
	al = l0
	am = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = am + 1
	N = am + 3
	cT = base.B2i32(uint32(N) < uint32(l1))
	if uint32(N) < uint32(l1) {
		goto n
	}
	an = l1
o:
	if a6 != an {
		goto p
	}
q:
	if uint32(N) < uint32(l1) {
		al = al + 12
		am = N
		goto m
	}
	if 4 <= uint32(l1) {
		goto r
	}
	cA = l0
s:
	a3 = 1
	if l2 != cA {
		ak = a3
		goto i
	}
	cB = l1 & 7
	if cB == 0 {
		goto t
	}
	a4 = l0
	a5 = l2
	cC = cB
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dD = *(*int32)(unsafe.Add(b, uint32(a5)))
	*(*int32)(unsafe.Add(b, uint32(a4))) = dD
	cD = 4
	cE = a4 + cD
	cF = a5 + cD
	cG = cC - 1
	if cG != 0 {
		a4 = cE
		a5 = cF
		cC = cG
		goto u
	}
	cH = cE
	cI = cF
v:
	if uint32((l1-1)&1073741823) < 7 {
		ak = a3
		goto i
	}
	h = cH
	i = cI
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dE = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(h))) = dE
	cJ = 4
	dF = *(*int32)(unsafe.Add(b, uint32(i+cJ)))
	*(*int32)(unsafe.Add(b, uint32(h+cJ))) = dF
	cK = 8
	dG = *(*int32)(unsafe.Add(b, uint32(i+cK)))
	*(*int32)(unsafe.Add(b, uint32(h+cK))) = dG
	cL = 12
	dH = *(*int32)(unsafe.Add(b, uint32(i+cL)))
	*(*int32)(unsafe.Add(b, uint32(h+cL))) = dH
	cM = 16
	dI = *(*int32)(unsafe.Add(b, uint32(i+cM)))
	*(*int32)(unsafe.Add(b, uint32(h+cM))) = dI
	cN = 20
	dJ = *(*int32)(unsafe.Add(b, uint32(i+cN)))
	*(*int32)(unsafe.Add(b, uint32(h+cN))) = dJ
	cO = 24
	dK = *(*int32)(unsafe.Add(b, uint32(i+cO)))
	*(*int32)(unsafe.Add(b, uint32(h+cO))) = dK
	cP = 28
	dL = *(*int32)(unsafe.Add(b, uint32(i+cP)))
	*(*int32)(unsafe.Add(b, uint32(h+cP))) = dL
	cQ = 32
	cR = i + cQ
	if cR != l2+l1<<2 {
		h = h + cQ
		i = cR
		goto w
	}
	ak = a3
i:
	m.G0 = j + 16
	m.StepsLeft = a
	return ak
n:
	an = N
	goto o
p:
	ao = al
	a7 = a6
	ap = -1
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = ap
	O = ao
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(O)))
	a9 = O + 4
	q = *(*int32)(unsafe.Add(b, uint32(a9)))
	ba = 0
	if d&1 != 0 {
		goto z
	}
	if d&6 != 0 {
		k = d
		r = ba
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(d)))
	if P&512 == 0 {
		k = d
		r = ba
		goto a
	}
	if P&2048 != 0 {
		goto A
	}
	cU = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if P&64 != 0 {
		goto B
	}
	A = cU
C:
	I = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if P&1024 != 0 {
		goto D
	}
	cX = int32(*(*uint16)(unsafe.Add(b, uint32(A))))
	be = (cX + 208) & 255
	if uint32(I) < 2 {
		k = I
		r = be
		goto a
	}
	as = A + 2
	bf = be
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = int32(*(*uint16)(unsafe.Add(b, uint32(as))))
	bg = bf*10 + (cY+208)&255
	at = as + 2
	if uint32(at) < uint32(A+I<<1) {
		as = at
		bf = bg
		goto E
	}
	k = at
	r = bg
a:
	if q&1 != 0 {
		goto F
	}
	if q&6 != 0 {
		s = k
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(q)))
	if Q&512 == 0 {
		s = k
		goto b
	}
	if Q&2048 != 0 {
		goto G
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if Q&64 != 0 {
		goto H
	}
	B = cZ
I:
	aa = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if Q&1024 != 0 {
		goto J
	}
	c2 = int32(*(*uint16)(unsafe.Add(b, uint32(B))))
	bl = (c2 + 208) & 255
	if uint32(aa) < 2 {
		s = bl
		goto b
	}
	bm = bl
	av = B + 2
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c3 = int32(*(*uint16)(unsafe.Add(b, uint32(av))))
	bn = bm*10 + (c3+208)&255
	bo = av + 2
	if uint32(bo) < uint32(B+aa<<1) {
		bm = bn
		av = bo
		goto K
	}
	s = bn
b:
	*(*uint8)(unsafe.Add(b, uint32(j+14))) = uint8(base.B2i32(uint32(r) <= uint32(s)))
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(j)+14)))
	if c4 != 1 {
		goto L
	}
M:
	bq = 1
	br = a7 + bq
	if br != an {
		ao = ao + 4
		a7 = br
		ap = ap - bq
		goto x
	}
	goto q
z:
	k = d
	r = int32(uint32(d) >> 1)
	goto a
A:
	k = d
	r = int32(uint32(P) >> 16)
	goto a
B:
	A = d + 8
	goto C
D:
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	bb = (cV - 48) & 255
	if uint32(I) < 2 {
		k = I
		r = bb
		goto a
	}
	aq = A + 1
	bc = bb
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	bd = bc*10 + (cW-48)&255
	ar = aq + 1
	if uint32(ar) < uint32(I+A) {
		aq = ar
		bc = bd
		goto N
	}
	k = ar
	r = bd
	goto a
F:
	s = int32(uint32(q) >> 1)
	goto b
G:
	s = int32(uint32(Q) >> 16)
	goto b
H:
	B = q + 8
	goto I
J:
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	bh = (c0 - 48) & 255
	if uint32(aa) < 2 {
		s = bh
		goto b
	}
	bi = bh
	au = B + 1
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	bj = bi*10 + (c1-48)&255
	bk = au + 1
	if uint32(bk) < uint32(aa+B) {
		bi = bj
		au = bk
		goto O
	}
	s = bj
	goto b
L:
	*(*int32)(unsafe.Add(b, uint32(O))) = q
	*(*int32)(unsafe.Add(b, uint32(a9))) = d
	bp = a8 + 1
	if bp != 0 {
		a8 = bp
		O = O - 4
		goto y
	}
	goto M
r:
	aw = l2
	ax = 3
	ay = l0
	R = aw
	l = ax
	ab = ay
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = l << 1
	aA = l1 << 2
	S = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = l + S
	if uint32(l1) <= uint32(bs) {
		goto R
	}
	bw = 2
	bx = S << (uint(bw) % 32)
	ac = ab + bx
	aE = ac + l<<(uint(bw)%32)
	g = *(*int32)(unsafe.Add(b, uint32(aE-4)))
	c = *(*int32)(unsafe.Add(b, uint32(aE)))
	by = 0
	if g&1 != 0 {
		goto S
	}
	if g&6 != 0 {
		n = g
		t = by
		goto c
	}
	T = *(*int32)(unsafe.Add(b, uint32(g)))
	if T&512 == 0 {
		n = g
		t = by
		goto c
	}
	if T&2048 != 0 {
		goto T
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if T&64 != 0 {
		goto U
	}
	C = c6
V:
	J = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if T&1024 != 0 {
		goto W
	}
	c9 = int32(*(*uint16)(unsafe.Add(b, uint32(C))))
	bC = (c9 + 208) & 255
	if uint32(J) < 2 {
		n = J
		t = bC
		goto c
	}
	aH = C + 2
	bD = bC
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	da = int32(*(*uint16)(unsafe.Add(b, uint32(aH))))
	bE = bD*10 + (da+208)&255
	aI = aH + 2
	if uint32(aI) < uint32(C+J<<1) {
		aH = aI
		bD = bE
		goto X
	}
	n = aI
	t = bE
c:
	if c&1 != 0 {
		goto Y
	}
	if c&6 != 0 {
		u = n
		goto d
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)))
	if U&512 == 0 {
		u = n
		goto d
	}
	if U&2048 != 0 {
		goto Z
	}
	db = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if U&64 != 0 {
		goto aa
	}
	D = db
ab:
	ad = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if U&1024 != 0 {
		goto ac
	}
	de = int32(*(*uint16)(unsafe.Add(b, uint32(D))))
	bJ = (de + 208) & 255
	if uint32(ad) < 2 {
		u = bJ
		goto d
	}
	bK = bJ
	aK = D + 2
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	df = int32(*(*uint16)(unsafe.Add(b, uint32(aK))))
	bL = bK*10 + (df+208)&255
	bM = aK + 2
	if uint32(bM) < uint32(D+ad<<1) {
		bK = bL
		aK = bM
		goto ad
	}
	u = bL
d:
	*(*uint8)(unsafe.Add(b, uint32(j+15))) = uint8(base.B2i32(uint32(t) <= uint32(u)))
	bN = l1 - bs
	if uint32(l) < uint32(bN) {
		goto ae
	}
	aL = bN
af:
	bO = bx + R
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(j)+15)))
	if dg != 0 {
		goto ag
	}
	e = *(*int32)(unsafe.Add(b, uint32(ac)))
	bP = 0
	if e&1 != 0 {
		goto ah
	}
	if e&6 != 0 {
		o = e
		v = bP
		goto e
	}
	V = *(*int32)(unsafe.Add(b, uint32(e)))
	if V&512 == 0 {
		o = e
		v = bP
		goto e
	}
	if V&2048 != 0 {
		goto ai
	}
	dh = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if V&64 != 0 {
		goto aj
	}
	E = dh
ak:
	K = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if V&1024 != 0 {
		goto al
	}
	dk = int32(*(*uint16)(unsafe.Add(b, uint32(E))))
	bT = (dk + 208) & 255
	if uint32(K) < 2 {
		o = K
		v = bT
		goto e
	}
	aO = E + 2
	bU = bT
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dl = int32(*(*uint16)(unsafe.Add(b, uint32(aO))))
	bV = bU*10 + (dl+208)&255
	aP = aO + 2
	if uint32(aP) < uint32(E+K<<1) {
		aO = aP
		bU = bV
		goto am
	}
	o = aP
	v = bV
e:
	if c&1 != 0 {
		goto an
	}
	if c&6 != 0 {
		w = o
		goto f
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)))
	if W&512 == 0 {
		w = o
		goto f
	}
	if W&2048 != 0 {
		goto ao
	}
	dm = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if W&64 != 0 {
		goto ap
	}
	F = dm
aq:
	ae = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if W&1024 != 0 {
		goto ar
	}
	dp = int32(*(*uint16)(unsafe.Add(b, uint32(F))))
	b0 = (dp + 208) & 255
	if uint32(ae) < 2 {
		w = b0
		goto f
	}
	b1 = b0
	aR = F + 2
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dq = int32(*(*uint16)(unsafe.Add(b, uint32(aR))))
	b2 = b1*10 + (dq+208)&255
	b3 = aR + 2
	if uint32(b3) < uint32(F+ae<<1) {
		b1 = b2
		aR = b3
		goto as
	}
	w = b2
f:
	*(*uint8)(unsafe.Add(b, uint32(j+15))) = uint8(base.B2i32(uint32(v) <= uint32(w)))
	af = aE
	X = bO
	ag = ac
	ah = l
	ai = aL
	b4 = c
	b5 = e
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dr = int32(*(*uint8)(unsafe.Add(b, uint32(j)+15)))
	if dr == 1 {
		goto au
	}
	*(*int32)(unsafe.Add(b, uint32(X))) = b4
	b7 = ai - 1
	if b7 == 0 {
		goto av
	}
	aS = af + 4
	aT = ag
	b8 = ah
	b9 = b7
aw:
	f = *(*int32)(unsafe.Add(b, uint32(aT)))
	x = *(*int32)(unsafe.Add(b, uint32(aS)))
	ca = 0
	if f&1 != 0 {
		goto ax
	}
	if f&6 != 0 {
		p = f
		y = ca
		goto g
	}
	Y = *(*int32)(unsafe.Add(b, uint32(f)))
	if Y&512 == 0 {
		p = f
		y = ca
		goto g
	}
	if Y&2048 != 0 {
		goto ay
	}
	ds = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if Y&64 != 0 {
		goto az
	}
	G = ds
aA:
	L = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if Y&1024 != 0 {
		goto aB
	}
	dv = int32(*(*uint16)(unsafe.Add(b, uint32(G))))
	ce = (dv + 208) & 255
	if uint32(L) < 2 {
		p = L
		y = ce
		goto g
	}
	aW = G + 2
	cf = ce
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dw = int32(*(*uint16)(unsafe.Add(b, uint32(aW))))
	cg = cf*10 + (dw+208)&255
	aX = aW + 2
	if uint32(aX) < uint32(G+L<<1) {
		aW = aX
		cf = cg
		goto aC
	}
	p = aX
	y = cg
g:
	if x&1 != 0 {
		goto aD
	}
	if x&6 != 0 {
		z = p
		goto h
	}
	Z = *(*int32)(unsafe.Add(b, uint32(x)))
	if Z&512 == 0 {
		z = p
		goto h
	}
	if Z&2048 != 0 {
		goto aE
	}
	dx = *(*int32)(unsafe.Add(b, uint32(x)+8))
	if Z&64 != 0 {
		goto aF
	}
	H = dx
aG:
	aj = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if Z&1024 != 0 {
		goto aH
	}
	dA = int32(*(*uint16)(unsafe.Add(b, uint32(H))))
	cl = (dA + 208) & 255
	if uint32(aj) < 2 {
		z = cl
		goto h
	}
	cm = cl
	aZ = H + 2
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dB = int32(*(*uint16)(unsafe.Add(b, uint32(aZ))))
	cn = cm*10 + (dB+208)&255
	co = aZ + 2
	if uint32(co) < uint32(H+aj<<1) {
		cm = cn
		aZ = co
		goto aI
	}
	z = cn
h:
	*(*uint8)(unsafe.Add(b, uint32(j+15))) = uint8(base.B2i32(uint32(y) <= uint32(z)))
	af = aS
	X = X + 4
	ag = aT
	ah = b8
	ai = b9
	b4 = x
	b5 = f
	goto at
aJ:
	cA = R
	goto s
aK:
	if uint32(az) < uint32(l1) {
		aw = ab
		ax = az
		ay = R
		R = aw
		l = ax
		ab = ay
		goto P
	}
	goto aJ
j:
	goto aK
R:
	bt = S << 2
	aB = bt + R
	aC = ab + bt
	bu = aA
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c5 = *(*int32)(unsafe.Add(b, uint32(aC)))
	*(*int32)(unsafe.Add(b, uint32(aB))) = c5
	aD = 4
	bv = bu - aD
	if bv != 0 {
		aB = aB + aD
		aC = aC + aD
		bu = bv
		goto aL
	}
	goto j
k:
	cw = 2
	a0 = cs
	a1 = ct
	cx = cu<<(uint(cw)%32) + cv<<(uint(cw)%32)
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dC = *(*int32)(unsafe.Add(b, uint32(a0)))
	*(*int32)(unsafe.Add(b, uint32(a1))) = dC
	a2 = 4
	cy = cx - a2
	if cy != 0 {
		a0 = a0 + a2
		a1 = a1 + a2
		cx = cy
		goto aM
	}
	cz = az + S
	if uint32(cz) < uint32(l1) {
		aA = aA - l<<3
		S = cz
		goto Q
	}
	goto j
l:
	cs = cp
	ct = X + 4
	cu = cq
	cv = cr
	goto k
av:
	cp = ag
	cq = ah
	cr = 0
	goto l
aN:
	cp = af
	cq = 0
	cr = ai
	goto l
S:
	n = g
	t = int32(uint32(g) >> 1)
	goto c
T:
	n = g
	t = int32(uint32(T) >> 16)
	goto c
U:
	C = g + 8
	goto V
W:
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bz = (c7 - 48) & 255
	if uint32(J) < 2 {
		n = J
		t = bz
		goto c
	}
	aF = C + 1
	bA = bz
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	bB = bA*10 + (c8-48)&255
	aG = aF + 1
	if uint32(aG) < uint32(J+C) {
		aF = aG
		bA = bB
		goto aO
	}
	n = aG
	t = bB
	goto c
Y:
	u = int32(uint32(c) >> 1)
	goto d
Z:
	u = int32(uint32(U) >> 16)
	goto d
aa:
	D = c + 8
	goto ab
ac:
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	bF = (dc - 48) & 255
	if uint32(ad) < 2 {
		u = bF
		goto d
	}
	bG = bF
	aJ = D + 1
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dd = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	bH = bG*10 + (dd-48)&255
	bI = aJ + 1
	if uint32(bI) < uint32(ad+D) {
		bG = bH
		aJ = bI
		goto aP
	}
	u = bH
	goto d
ae:
	aL = l
	goto af
ag:
	cs = ac
	ct = bO
	cu = l
	cv = aL
	goto k
ah:
	o = e
	v = int32(uint32(e) >> 1)
	goto e
ai:
	o = e
	v = int32(uint32(V) >> 16)
	goto e
aj:
	E = e + 8
	goto ak
al:
	di = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	bQ = (di - 48) & 255
	if uint32(K) < 2 {
		o = K
		v = bQ
		goto e
	}
	aM = E + 1
	bR = bQ
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	bS = bR*10 + (dj-48)&255
	aN = aM + 1
	if uint32(aN) < uint32(K+E) {
		aM = aN
		bR = bS
		goto aQ
	}
	o = aN
	v = bS
	goto e
an:
	w = int32(uint32(c) >> 1)
	goto f
ao:
	w = int32(uint32(W) >> 16)
	goto f
ap:
	F = c + 8
	goto aq
ar:
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	bW = (dn - 48) & 255
	if uint32(ae) < 2 {
		w = bW
		goto f
	}
	bX = bW
	aQ = F + 1
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	do = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	bY = bX*10 + (do-48)&255
	bZ = aQ + 1
	if uint32(bZ) < uint32(ae+F) {
		bX = bY
		aQ = bZ
		goto aR
	}
	w = bY
	goto f
au:
	*(*int32)(unsafe.Add(b, uint32(X))) = b5
	b6 = ah - 1
	if b6 == 0 {
		goto aN
	}
	aS = af
	aT = ag + 4
	b8 = b6
	b9 = ai
	goto aw
ax:
	p = f
	y = int32(uint32(f) >> 1)
	goto g
ay:
	p = f
	y = int32(uint32(Y) >> 16)
	goto g
az:
	G = f + 8
	goto aA
aB:
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	cb = (dt - 48) & 255
	if uint32(L) < 2 {
		p = L
		y = cb
		goto g
	}
	aU = G + 1
	cc = cb
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	du = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	cd = cc*10 + (du-48)&255
	aV = aU + 1
	if uint32(aV) < uint32(L+G) {
		aU = aV
		cc = cd
		goto aS
	}
	p = aV
	y = cd
	goto g
aD:
	z = int32(uint32(x) >> 1)
	goto h
aE:
	z = int32(uint32(Z) >> 16)
	goto h
aF:
	H = x + 8
	goto aG
aH:
	dy = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	ch = (dy - 48) & 255
	if uint32(aj) < 2 {
		z = ch
		goto h
	}
	ci = ch
	aY = H + 1
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dz = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	cj = ci*10 + (dz-48)&255
	ck = aY + 1
	if uint32(ck) < uint32(aj+H) {
		ci = cj
		aY = ck
		goto aT
	}
	z = cj
	goto h
t:
	cH = l0
	cI = l2
	goto v
}
func Fn6874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, e, ag, ah, r, s, ai, H, d, t, I, J, f, u, k, aj int32
	var K, L, l, v, ak, al, n, o, N, am, h, p, O, P, w, x int32
	var y, Q, R, S, T, an, ao, c, ap, U, aq, V, q, ar, as, W int32
	var i, j, at, X, z, au, A, Y, av, B, aw, C, D, g, Z, ax int32
	var aa, E, ay, az, ab, F, ac, aA, aB, ad, aC, ae, G, aD int32
	_, _, _, _, _, _ = au, aw, ay, aA, aB, aD
	af = m.G0
	e = af - 48
	m.G0 = e
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai == 1 {
		goto j
	}
	H = 0
k:
	d = ag + H
	t = s & 15
	if t == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+16))
	J = 48
	if s&J == J {
		goto l
	}
	h = I
	p = t
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	w = h + p<<2 + 40
	x = h + p<<(uint(O)%32) + 34
	y = O - p
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P&8 == 0 {
		goto o
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if R&16 != 0 {
		goto f
	}
	if d == int32(uint32(R)>>8) {
		goto g
	}
f:
	S = 1
	T = y + S
	if T != S {
		w = w - 4
		x = x - 2
		y = T
		goto n
	}
	if P&16 == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+36))
	h = an
	p = 8
	goto m
j:
	H = int32(uint32(s)>>6) & 31
	goto k
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(C+D<<2)+4))
	if g&1 != 0 {
		goto p
	}
	switch g & 6 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604057
	base.Wasm_trap_unreachable()
	for {
	}
g:
	C = h
	D = 0 - y
	goto e
d:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	c = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ap&2 != 0 {
		goto s
	}
	V = 0
	if base.B2i32(base.B2i32(c == 25511648)|base.B2i32(c == 25511584)|(base.B2i32(c == 25511560)|base.B2i32(c == 25511672))|(base.B2i32(c == 25511608)|base.B2i32(c == 25511536)|(base.B2i32(c == 25511512)|base.B2i32(c == 25511464))) == V)&base.B2i32(c != 25511488) == V {
		goto t
	}
	if base.B2i32(c != 25515568)&base.B2i32(c != 25515592)|base.B2i32(7 <= uint32(d)) != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[69])))
	i = ar
	j = 8452465
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	at = m.G0
	X = 16
	z = at - X
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	m.StepsLeft = b - 1
	au = Fn996(m, l3, l4, j, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = z + X
	goto a
l:
	f = I
	u = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = u - 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aj&8 != 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+k<<2)+44))
	if L&16 != 0 {
		goto h
	}
	if int32(uint32(L)>>8) == d {
		C = f
		D = k
		goto e
	}
h:
	l = f
	v = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= 1 {
		goto x
	}
	n = l
	o = v - 1
y:
	N = 2
	am = *(*int32)(unsafe.Add(a, uint32(o<<(uint(N)%32)+n)))
	if am == N {
		l = n
		v = o
		goto w
	}
	f = n
	u = o
	goto u
v:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f+k<<1)+36)))
	if K&16|base.B2i32(d != int32(uint32(K)>>8)) != 0 {
		goto h
	}
	C = f
	D = k
	goto e
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ak&16 == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+36))
	n = al
	o = 8
	goto y
o:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if Q&16|base.B2i32(int32(uint32(Q)>>8) != d) != 0 {
		goto f
	}
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	A = 16
	Y = e + A
	av = m.G0
	B = av - A
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Y
	m.StepsLeft = b - 1
	aw = Fn996(m, l3, l4, 8582568, Y)
	a = m.M
	b = m.StepsLeft
	m.G0 = B + A
	goto a
i:
	i = W
	j = 8590653
	goto c
z:
	as = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[70])))
	W = as
	goto i
s:
	if uint32(d) < 64 {
		goto z
	}
	U = d + -64
	if 33 <= uint32(U) {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[71])))
	W = aq
	goto i
A:
	i = 8443034
	j = q
	goto c
t:
	q = 8452465
	if d == 0 {
		goto B
	}
	if c == 25511584 {
		goto C
	}
	if c != 25511648 {
		goto b
	}
	switch d - 1 {
	case 0:
		i = 8425635
		j = q
		goto c
	case 1:
		goto A
	default:
		goto b
	}
B:
	i = 8412703
	j = q
	goto c
C:
	if d != 1 {
		goto b
	}
	i = 8409957
	j = q
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = int32(uint32(g) >> 1)
	Z = e + 32
	ax = m.G0
	aa = 16
	E = ax - aa
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = Z
	m.StepsLeft = b - 1
	ay = Fn996(m, l3, l4, 8533049, Z)
	a = m.M
	b = m.StepsLeft
	m.G0 = E + aa
	goto a
r:
	ad = 0
	aC = m.G0
	ae = 16
	G = aC - ae
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ad
	m.StepsLeft = b - 1
	aD = Fn996(m, l3, l4, 8582588, ad)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + ae
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab&64 != 0 {
		goto D
	}
	F = az
E:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ab&1024 != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aB = Fn5142(m, l3, l4, F, ac)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	F = g + 8
	goto E
F:
	m.StepsLeft = b - 1
	aA = Fn5141(m, l3, l4, F, ac)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn6894(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b, n int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if f == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(k)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 0 {
		goto a
	}
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(n)
	return
}
func Fn7059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, as, c, h, w, i, at, au, av, o, x, y, z, p, q, A int32
	var B, aw, C, k, r, D, E, s, ax, ay, l, F, t, u, G, H int32
	var v, I, J, K, L, az, j, N, O, P, f, Q, R, aA, aB, aC int32
	var S, aD, T, d, aE, U, V, W, X, Y, Z, aa, ab, aF, ac, aG int32
	var aH, g, ad, aI, aJ, aK, ae, aL, af, e, aM, ag, ah, ai, aj, ak int32
	var al, am, an, aN, n, ao, ap, aq int32
	var aO, aP, aQ int64
	_ = aH
	ar = l4
	as = m.G0
	c = as - 592
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l6
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l7
	h = c + 464
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = 68719476736
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 17 <= uint32(i) {
		goto i
	}
	o = 0
	if i == o {
		C = o
		goto j
	}
	x = o
	y = h
k:
	z = 3
	p = y + x<<(uint(z)%32)
	q = w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aO
	A = 8
	B = q + A
	if uint32(B) < uint32(w+i<<(uint(z)%32)) {
		p = p + A
		q = B
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+452))
	C = aw
j:
	k = C + i
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = k
	r = c + 320
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+308)) = 68719476736
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if D != 0 {
		goto m
	}
	s = 0
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	ay = *(*int32)(unsafe.Add(a, uint32(c)+456))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay
	l = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if h == l {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = 68719476736
e:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = s
	v = c + 168
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = v
	if D == 0 {
		goto f
	}
	I = s<<3 + c + 320
	J = c + 328
	if uint32(J) < uint32(I) {
		goto p
	}
	K = J
q:
	L = (K-c-321)&-8 + 8
	if L == 0 {
		goto f
	}
	base.MemoryCopy(m, v, r, L)
f:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = -1
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1001 <= uint32(az) {
		goto r
	}
	m.StepsLeft = b - 1
	j = Fn7061(m, ax, c+8)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if v != N {
		goto s
	}
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != c+24 {
		goto u
	}
v:
	if j == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if j == P {
		goto w
	}
	ac = j - P
	aG = 0
	aH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ac))), base.Ui32(int32(1))))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	if g == aG {
		goto a
	}
	ad = 1
	aI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(g))), base.Ui32(ad)))
	if aI != ad {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aJ == 1 {
		goto x
	}
y:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ae != 0 {
		goto z
	}
A:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aL == 0 {
		n = g
		goto b
	}
	af = 0
	e = g + 16
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	switch aM - 1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
c:
	an = af + 1
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(an) < uint32(aN) {
		af = an
		e = e + 312
		goto B
	}
	n = g
b:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
a:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if r != ao {
		goto E
	}
F:
	ap = base.B2i32(j != 0)
G:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if h != aq {
		goto H
	}
I:
	m.G0 = c + 592
	m.StepsLeft = b
	return ap
r:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8588968
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = b - 1
	at = Fn11044(m, c+448, i, 32)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		ap = 0
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+452))
	av = *(*int32)(unsafe.Add(a, uint32(c)+448))
	x = au
	y = av
	goto k
m:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = E
	aP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = aP
	s = E
	goto n
o:
	F = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	if k == 0 {
		goto e
	}
	t = F
	u = l
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(t))) = aQ
	G = 8
	H = u + G
	if uint32(H) < uint32(l+k<<3) {
		t = t + G
		u = H
		goto J
	}
	goto e
p:
	K = I
	goto q
s:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	if f == Q {
		goto a
	}
	R = 1
	aA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(R)))
	if aA != R {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aB == 1 {
		goto K
	}
L:
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if S != 0 {
		goto M
	}
N:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aD == 0 {
		n = f
		goto b
	}
	T = 0
	d = f + 16
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	switch aE - 1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
d:
	ab = T + 1
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(ab) < uint32(aF) {
		T = ab
		d = d + 312
		goto O
	}
	n = f
	goto b
K:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(aC)
	m.StepsLeft = b - 1
	Fn3820(m, f)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto N
g:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto d
Q:
	W = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if W != 4 {
		goto R
	}
S:
	X = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if X != d+60 {
		goto T
	}
U:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if Y != d+40 {
		goto V
	}
W:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Z == 16 {
		goto d
	}
	aa = Z
	goto g
P:
	U = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if U != d+176 {
		goto X
	}
Y:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V != d+32 {
		aa = V
		goto g
	}
	goto d
X:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto Y
R:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto W
x:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(aK)
	m.StepsLeft = b - 1
	Fn3820(m, g)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto A
h:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto c
D:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if ai != 4 {
		goto Z
	}
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if aj != e+60 {
		goto ab
	}
ac:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ak != e+40 {
		goto ad
	}
ae:
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if al == 16 {
		goto c
	}
	am = al
	goto h
C:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if ag != e+176 {
		goto af
	}
ag:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ah != e+32 {
		am = ah
		goto h
	}
	goto c
af:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto ag
Z:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto ae
E:
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	goto F
H:
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	goto I
}
func Fn7174(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bf, r, f, A, aa, ab, ac, s, bg, B, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, ad, ae, af, ag, ah, ai, aj, g, C, ak, al, t int32
	var am, d, an, br, bs, bt, k, D, bu, c, ao, ap, aq, j, E, ar int32
	var as, at, u, au, av, F, bv, aw, ax, ay, G, H, I, az, aA, aB int32
	var bw, J, l, K, aC, v, aD, aE, L, bx, by, aF, aG, bz, bA, aH int32
	var bB, bC, bD, aI, bE, bF, h, aJ, bG, bH, bI, bJ, bK, N, aK, bL int32
	var bM, bN, O, bO, bP, aL, n, bQ, bR, e, bS, o, aM, P, aN, w int32
	var aO, aP, aQ, aR, Q, aS, aT, aU, bT, aV, aW, aX, aY, aZ, R, S int32
	var T, a0, bU, a1, a2, a3, U, V, a4, bV, bW, a5, a6, bX, bY, x int32
	var bZ, b0, i, W, b1 int32
	var X, a7, p, b2, b3, b4, b5, b6, b7, a8, a9, ba, bb, bc, bd, be int64
	var b8, b9, ca, Y, Z, cb, cc, y, z, cd, q int64
	_, _, _ = bF, bO, bZ
	bf = m.G0
	r = bf - 16
	m.G0 = r
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	a7 = 510
	p = X & a7
	if p != a7 {
		goto o
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
f:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a9 = 510
	ba = a8 & a9
	if ba == a9 {
		goto a
	}
	af = int32(uint32(base.I32_wrap_i64(a8))>>1) & 255
	if 12 <= uint32(af-105) {
		goto p
	}
q:
	if 237 < uint64(ba) {
		goto a
	}
	if p == 510 {
		goto g
	}
	ah = base.I32_wrap_i64(int64(uint64(X) >> 1))
r:
	ai = ah & 255
	if 12 <= uint32(ai-105) {
		goto s
	}
t:
	if uint64(p) < 238 {
		g = f
		goto u
	}
g:
	g = 0
u:
	C = l0 + 8
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	bc = 510
	bd = bb & bc
	if bd == bc {
		goto c
	}
	ak = int32(uint32(base.I32_wrap_i64(bb))>>1) & 255
	if 12 <= uint32(ak-105) {
		goto v
	}
w:
	if 237 < uint64(bd) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto c
	}
	am = 1
	switch t&(t<<(uint(am)%32)^-1)&3 - am {
	case 0:
		goto c
	default:
	case 2:
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if d == 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	an = 1
	switch g&(g<<(uint(an)%32)^-1)&3 - an {
	case 0:
		goto h
	default:
	case 2:
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if br != 0 {
		goto a
	}
h:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bs != 1 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+228))
	if bt != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = C
	bB = *(*int32)(unsafe.Add(a, uint32(d)+212))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if uint32(bB) < uint32(bC) {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if bD == 0 {
		goto z
	}
A:
	h = *(*int32)(unsafe.Add(a, uint32(d)+256))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+144))
	bG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+968))
	if bH == 3 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if bI != 99 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	N = bK - 1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aK) <= uint32(N) {
		goto B
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+N<<2)))
	*(*int32)(unsafe.Add(a, uint32(h)+204)) = 27
	*(*int32)(unsafe.Add(a, uint32(h))) = bM - -1048576
	bN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = *(*int32)(unsafe.Add(a, uint32(bN)+68))
	bO = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(O)+1260)), base.Ui32(int32(1))))
	bP = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O)+1276)), uint32(bP))
	m.StepsLeft = b - 1
	Fn7353(m, O)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = r + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b0 = m.G0
	i = b0 - 1056
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8579281
	W = i + 32
	m.StepsLeft = b - 1
	Fn3720(m, W, 8452071, i+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	b1 = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn973(m, b1, 8631474, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = W
	base.Wasm_trap_unreachable()
	for {
	}
o:
	A = base.I32_wrap_i64(int64(uint64(X) >> 1))
	aa = A & 255
	if 12 <= uint32(aa-105) {
		goto D
	}
E:
	if base.B2i32(f == 0)|base.B2i32(237 < uint64(p)) != 0 {
		goto b
	}
	ac = 1
	switch f&(f<<(uint(ac)%32)^-1)&3 - ac {
	case 0:
		goto b
	default:
	case 2:
		goto e
	}
	s = f & -1048576
	bg = *(*int32)(unsafe.Add(a, uint32(s)))
	if bg != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+32))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if bh == 0 {
		goto b
	}
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bi)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if bj == 1 {
		goto F
	}
G:
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, bo, f&-4, bq)
	a = m.M
	b = m.StepsLeft
b:
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
	ad = A & 255
	if 12 <= uint32(ad-105) {
		goto H
	}
I:
	if uint64(p) < 238 {
		ah = A
		goto r
	}
	goto f
D:
	ab = aa - 100
	if base.B2i32(27 < uint32(ab))|base.B2i32(int32(1)<<(uint(ab)%32)&251658241 == 0) != 0 {
		goto b
	}
	goto E
F:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm+172)))
	if bl != bn {
		goto b
	}
	goto G
H:
	ae = ad - 100
	if base.B2i32(27 < uint32(ae))|base.B2i32(int32(1)<<(uint(ae)%32)&251658241 == 0) != 0 {
		goto f
	}
	goto I
p:
	ag = af - 100
	if base.B2i32(27 < uint32(ag))|base.B2i32(int32(1)<<(uint(ag)%32)&251658241 == 0) != 0 {
		goto a
	}
	goto q
s:
	aj = ai - 100
	if base.B2i32(27 < uint32(aj))|base.B2i32(int32(1)<<(uint(aj)%32)&251658241 == 0) != 0 {
		goto g
	}
	goto t
c:
	if g == 0 {
		goto a
	}
	aL = 1
	switch g&(g<<(uint(aL)%32)^-1)&3 - aL {
	case 0:
		goto a
	default:
	case 2:
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if n == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if bQ != 1 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if C == bR {
		goto J
	}
	e = n + 200
	bS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bS == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = -2
	P = *(*int32)(unsafe.Add(a, uint32(r+12)))
	aN = P * -480352335
	if uint32(aN) <= 1 {
		goto K
	}
	w = aN & aM
L:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aP = int32(uint32(w) >> (uint(aO) % 32))
	aQ = aP << 2
	aR = o + aQ
	Q = *(*int32)(unsafe.Add(a, uint32(aR)))
	if Q == 0 {
		goto d
	}
	aS = 32 - aO
	if o != 0 {
		goto M
	}
	aT = 0
N:
	aU = o + aT<<2
	if w == Q&-2 {
		goto O
	}
P:
	aV = -1
	aW = int32(int64(aV<<(uint(aS)%32)) ^ int64(aV))
	aX = aW & (aP + 1)
	aY = o + aX<<2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ == 0 {
		goto d
	}
	R = 2
	S = aZ
	T = aX
	a0 = aY
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == S&-2 {
		goto R
	}
S:
	a1 = (R + T) & aW
	a2 = o + a1<<2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 != 0 {
		R = R + 1
		S = a3
		T = a1
		a0 = a2
		goto Q
	}
d:
	goto a
v:
	al = ak - 100
	if base.B2i32(27 < uint32(al))|base.B2i32(int32(1)<<(uint(al)%32)&251658241 == 0) != 0 {
		goto c
	}
	goto w
x:
	k = d + 200
	D = d + 228
	bu = m.G0
	c = bu - 32
	m.G0 = c
	ao = -2
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	aq = ap * -480352335
	if uint32(aq) <= 1 {
		goto T
	}
	j = aq & ao
U:
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if E == 0 {
		goto V
	}
	be = *(*int64)(unsafe.Add(a, uint32(k)))
	ar = base.I32_wrap_i64(be) & 255
	as = int32(uint32(j) >> (uint(ar) % 32))
	at = 2
	u = E + as<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	au = 32 - ar
	av = u + int32(1)<<(uint(au)%32)<<(uint(at)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if F == 0 {
		goto W
	}
	if F&-2 != j {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	if bv != ap {
		goto i
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	q = b9
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	if base.I32_wrap_i64(q) == 0 {
		goto k
	}
	aG = 1
	bz = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>32)))))
	if uint32(aG) < uint32(bz) {
		aH = aG
		goto X
	}
k:
	m.StepsLeft = b - 1
	bA = Fn1536(m, k, c+8, D)
	a = m.M
	b = m.StepsLeft
	aH = bA
X:
	m.G0 = c + 32
	if aH == 0 {
		goto C
	}
	goto y
T:
	j = ao
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto k
W:
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	q = b8
	goto j
i:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aw)
	ax = -1
	ca = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ay = u
	G = F
	H = 1
	I = E
	az = aw
	aA = as
	Y = be
	Z = ca
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = c + 8
	if az != 0 {
		J = aB
		l = I
		y = Y
		z = Z
		K = 1
		goto l
	}
	if G == 1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = G | 1
	cc = *(*int64)(unsafe.Add(a, uint32(k)))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = c + 24
	l = bw
	y = cc
	z = Z
	K = 0
l:
	aC = (H + aA) & int32(int64(ax<<(uint(au)%32))^int64(ax))
	v = l + aC<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	if l != 0 {
		goto aa
	}
	aD = 0
ab:
	aE = v + aD<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aE
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 0 {
		goto ac
	}
	aF = J
ad:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	cd = *(*int64)(unsafe.Add(a, uint32(aF)))
	q = cd
	goto j
Z:
	cb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	J = aB
	l = I
	y = Y
	z = cb
	K = 1
	goto l
aa:
	aD = int32(1) << (uint(32-base.I32_wrap_i64(y)&255) % 32)
	goto ab
m:
	ay = v
	G = L
	H = H + 1
	I = l
	az = K
	aA = aC
	Y = y
	Z = z
	goto Y
ac:
	if L&-2 != j {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aE)))
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if bx != by {
		goto m
	}
	aF = c + 24
	goto ad
z:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(aI)
	bE = *(*int32)(unsafe.Add(a, uint32(d)+252))
	bF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bE)+2284)), base.Ui32(aI)))
	goto A
B:
	m.StepsLeft = b - 1
	Fn10874(m, N, aK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(n)+228)) = 0
	goto a
K:
	w = aM
	goto L
M:
	aT = int32(1) << (uint(aS) % 32)
	goto N
n:
	if uint32(U) < 2 {
		goto d
	}
	if U&1 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
af:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = 1
	a6 = bW - a5
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a6
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bY != 0 {
		goto ag
	}
	x = 0
ah:
	if base.B2i32(uint32(x) < 5)|base.B2i32(uint32(int32(uint32(x)>>2)) < uint32(a6)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bZ = Fn1135(m, e, int32(uint32(x)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
O:
	bT = *(*int32)(unsafe.Add(a, uint32(aQ+aU)))
	if bT == P {
		U = Q
		V = aR
		goto n
	}
	goto P
R:
	bU = *(*int32)(unsafe.Add(a, uint32(aU+T<<2)))
	if bU == P {
		U = S
		V = a0
		goto n
	}
	goto S
ae:
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = a4
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bV + a4
	goto af
ag:
	x = a5 << (uint(32-bX) % 32)
	goto ah
}
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var aR uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, f, c, aT, g, aU, aV, Y, aW, aX, Z, aY, aZ, aa, k, o int32
	var a0, ab, ac, a1, a2, y, z, ad, a3, a4, a5, a6, p, A, a7, h int32
	var a8, a9, n, ba, B, ae, bb, C, bc, D, af, bd, E, ag, ah, be int32
	var bf, F, bg, bh, bi, d, G, H, bj, ai, aj, bk, bl, ak, bm, bn int32
	var bo, bp, bq, br, bs, q, al, bt, bu, bv, e, am, an, ao, ap, l int32
	var bw, aq, bx, by, bz, r, bA, bB, bC, bD, bE, bF, ar, bG, i, I int32
	var s, as, bH, at, au, t, bI, av, aw, ax, ay, J, K, L, N, O int32
	var bJ, P, u, bK, Q, R, bL, az, S, aA, bM, bN, bO, bP, aB, bQ int32
	var aC, bR, aD, aE, bS, bT, aF, bU, bV, aG, bW, bX, bY, bZ, T, b0 int32
	var b1, aH, b2, b3, aI, aJ, b4, b5, aK, b6, b7, aL, b8, b9, ca, cb int32
	var U, cc, cd, aM, ce, v, cf, cg, ch, ci, j, cj, ck, aN, cl, cm int32
	var aO, cn, co, aP, V, cp, cq, cr, W int32
	var aQ, w, x, cs, X, ct int64
	_, _, _, _, _, _, _, _, _ = a2, bC, bK, b0, b2, cc, ce, ch, cr
	aS = m.G0
	f = aS - 16
	m.G0 = f
	m.StepsLeft = b - 1
	c = Fn1061(m, 128)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto i
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(k)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 3816
	ab = *(*int32)(unsafe.Add(a, uint32(o)+3820))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	ac = c + 12
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+3820)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 25519956
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(k)
	a1 = 4
	a2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l1)+4)), base.Ui32(int32(1))))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(k)
	y = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25519988
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = k
	w = 4
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 103079215104
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z + 3948
	ad = *(*int32)(unsafe.Add(a, uint32(z)+3952))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(z)+3952)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l3
	m.StepsLeft = b - 1
	a3 = Fn5419(m, c, l0)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto j
	}
	ci = m.G0
	j = ci - 16
	m.G0 = j
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= cj {
		goto k
	}
	aP = 0
l:
	m.G0 = j + 16
	V = aP
d:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.StepsLeft = b - 1
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	W = V
e:
	m.G0 = f + 16
	m.StepsLeft = b
	return W
i:
	aT = m.G0
	g = aT - 16
	m.G0 = g
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= aU {
		goto m
	}
	aa = 0
n:
	m.G0 = g + 16
	W = aa
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aV
	Y = g + 8
	m.StepsLeft = b - 1
	aW = Fn5187(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto o
	}
	Z = 0
p:
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	aa = Z
	goto n
o:
	m.StepsLeft = b - 1
	aX = Fn1981(m, l0, l4, Y)
	a = m.M
	b = m.StepsLeft
	Z = aX
	goto p
j:
	m.StepsLeft = b - 1
	a4 = Fn7179(m, l0, l1, l2, c+52)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	bv = m.G0
	e = bv - 32
	m.G0 = e
	am = 25954296
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967296
	an = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	m.StepsLeft = b - 1
	ao = Fn1044(m, am)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto r
	}
	bR = m.G1
	aD = 40
	*(*int32)(unsafe.Add(a, uint32(bR+aD))) = ao
	aE = 8530256
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS+aD)))
	m.StepsLeft = b - 1
	aF = Fn927(m, bT)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, _consts[22]))
	if bU < 0 {
		goto s
	}
	m.StepsLeft = b - 1
	bV = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aG = bV
t:
	bW = *(*int32)(unsafe.Add(a, _consts[23]))
	bX = *(*int32)(unsafe.Add(a, _consts[24]))
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if bY == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bZ = Fn1018(m, aE)
	a = m.M
	b = m.StepsLeft
	T = 25925896
	m.StepsLeft = b - 1
	b0 = Fn985(m, aE, bZ, 1, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, T)
	a = m.M
	b = m.StepsLeft
u:
	m.StepsLeft = b - 1
	b1 = Fn1018(m, aF)
	a = m.M
	b = m.StepsLeft
	aH = 25925896
	m.StepsLeft = b - 1
	b2 = Fn985(m, aF, b1, 1, aH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = bX
	*(*int32)(unsafe.Add(a, _consts[23])) = bW
	if base.B2i32(aG == 0) == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if a5 < 2 {
		V = 0
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a6
	p = 0
	A = f + 8
	a7 = m.G0
	h = a7 - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a8
	m.StepsLeft = b - 1
	a9 = Fn6741(m, l0, A)
	a = m.M
	b = m.StepsLeft
	if a9 == p {
		F = p
		goto f
	}
	n = l0 + 1128
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == ba {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bb
	C = l0 + 1104
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if C == bc {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if n == bd {
		goto B
	}
C:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = ah
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if be == ah {
		F = 1
		goto f
	}
	m.StepsLeft = b - 1
	bf = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	F = bf
f:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	m.G0 = h + 16
	if F != 0 {
		goto D
	}
	al = p
E:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	V = al
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = B + 3816
	ae = *(*int32)(unsafe.Add(a, uint32(B)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ae
	*(*int32)(unsafe.Add(a, uint32(ae))) = n
	*(*int32)(unsafe.Add(a, uint32(B)+3820)) = n
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	D = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = D + 3936
	af = *(*int32)(unsafe.Add(a, uint32(D)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = af
	*(*int32)(unsafe.Add(a, uint32(af))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+3940)) = C
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = E + 3816
	ag = *(*int32)(unsafe.Add(a, uint32(E)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = ag
	*(*int32)(unsafe.Add(a, uint32(ag))) = n
	*(*int32)(unsafe.Add(a, uint32(E)+3820)) = n
	goto C
D:
	bi = m.G0
	d = bi - 96
	m.G0 = d
	G = 1
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(H+16)))
	if base.I32_wrap_i64(x)&G != 0 {
		q = G
		goto a
	}
	if base.B2i32(x&8 == 0) == 0 {
		goto F
	}
	ai = 32
	cs = *(*int64)(unsafe.Add(a, uint32(H+ai)))
	aj = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cs
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	X = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 60
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0 + 56
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bl
	ct = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = ct
	m.StepsLeft = b - 1
	bm = Fn5157(m, l0, d+ai, 8637704, d+40, d+16, ak)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	q = bm
a:
	m.G0 = d + 96
	al = q
	goto E
F:
	if x&16 != 0 {
		q = G
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(H+16))) = x&4294967278 | -541165879280
	m.StepsLeft = b - 1
	bj = Fn1950(m, l0, l4, A, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	q = bj
	goto a
G:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v != 0 {
		goto H
	}
I:
	W = 1
	goto e
J:
	b3 = m.G1
	aI = 40
	*(*int32)(unsafe.Add(a, uint32(b3+aI))) = R
	aJ = 8530192
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+aI)))
	m.StepsLeft = b - 1
	aK = Fn927(m, b5)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if b6 < 0 {
		goto K
	}
	m.StepsLeft = b - 1
	b7 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aL = b7
L:
	b8 = *(*int32)(unsafe.Add(a, _consts[23]))
	b9 = *(*int32)(unsafe.Add(a, _consts[24]))
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if ca == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	cb = Fn1018(m, aJ)
	a = m.M
	b = m.StepsLeft
	U = 25925896
	m.StepsLeft = b - 1
	cc = Fn985(m, aJ, cb, 1, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, U)
	a = m.M
	b = m.StepsLeft
M:
	m.StepsLeft = b - 1
	cd = Fn1018(m, aK)
	a = m.M
	b = m.StepsLeft
	aM = 25925896
	m.StepsLeft = b - 1
	ce = Fn985(m, aK, cd, 1, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = b9
	*(*int32)(unsafe.Add(a, _consts[23])) = b8
	if base.B2i32(aL == 0) == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620516
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if bw == 0 {
		goto Q
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ap
	bx = *(*int32)(unsafe.Add(a, uint32(l)+104))
	by = *(*int32)(unsafe.Add(a, uint32(l)+88))
	m.StepsLeft = b - 1
	bz = m.T0[by].(func(*base.Module, int32, int32) int32)(m, bx, e+28)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aq
	if r != 0 {
		goto R
	}
S:
	if bz != 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)+108))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+160))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if bD != bE+bF {
		goto g
	}
	ar = 1
	m.StepsLeft = b - 1
	bG = Fn11036(m, l+168, ar, ar)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		goto P
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)+24))
	I = 0
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	as = s & 128
	bH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = s & 15
	if at == I {
		K = I
		L = I
		goto b
	}
	au = m.G1
	t = au + 52
	bI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	av = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bI != av&1073741823 {
		Q = 63
		goto c
	}
	if s&3 != 1 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aw == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aw - 1
	R = 0
T:
	if R != 0 {
		goto J
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bL != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if an != aC {
		goto W
	}
X:
	m.G0 = e + 32
	goto G
R:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto S
c:
	R = Q
	goto T
b:
	N = i + 4
Y:
	aR++
	if aR&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	bJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(N))), base.Ui32(O), base.Ui32(K)))
	if O != bJ {
		goto Y
	}
	P = 0
	if base.B2i32(at == P)|base.B2i32(as == P) == P {
		goto Z
	}
aa:
	u = 0
	if base.B2i32(bH == u)&base.B2i32(u <= O) != 0 {
		Q = u
		goto c
	}
	bK = base.AtomicNotify(m, N, int32(0), int32(1))
	Q = u
	goto c
h:
	if as != 0 {
		goto ab
	}
ac:
	ax = av << 1 & (s << 29) >> 31 & 2147483647
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	J = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J == au+124 {
		K = ax
		L = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J-4))) = ay
	K = ax
	L = t
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = i + 16
	goto ac
Z:
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = 0
	goto aa
U:
	az = 0
	S = az
	aA = az
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+S)))
	bO = *(*int32)(unsafe.Add(a, _consts[34]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+324))
	m.StepsLeft = b - 1
	m.T0[bP].(func(*base.Module, int32))(m, bN)
	a = m.M
	b = m.StepsLeft
	aB = aA + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aB) < uint32(bQ) {
		S = S + 4
		aA = aB
		goto ad
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto X
s:
	aG = 0
	goto t
v:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto w
K:
	aL = 0
	goto L
N:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto O
H:
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.StepsLeft = b - 1
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto I
k:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(j))) = l0 + 52
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ck
	aN = j + 8
	m.StepsLeft = b - 1
	cl = Fn5187(m, l0, aN)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto ae
	}
	aO = 0
af:
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	aP = aO
	goto l
ae:
	m.StepsLeft = b - 1
	cm = Fn1981(m, l0, l4, aN)
	a = m.M
	b = m.StepsLeft
	aO = cm
	goto af
}
func Fn7356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, l, n, o, A, B, C, D, E, p, h, i, F, g, q, j int32
	var r, k, d, f, al, G, am, H, I, an, J, K, ao, L, N, O int32
	var P, Q, R, S, T, U, ap, s, V, W, X, Y, t, Z, aa, aq int32
	var u, v, w, ab, ac, c, e, ad, ar, as, at, ae, au, af, ag, av int32
	var ah, ai, x, aj, ak, y int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	z = 0
	l = 1
	if l1 != l {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 72 {
		v = l
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		g = p
		q = z
		j = l
		goto b
	}
	if 14913080 < uint32(h) {
		goto g
	}
	i = 1
	F = h * 144
	g = p
	q = i
	j = h<<(uint(i)%32) | base.B2i32(71 < uint32(i<<(uint(0-base.I32_clz(F-i))%32)-F))
b:
	m.StepsLeft = b - 1
	r = Fn1061(m, j*72)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto h
	}
	if q == 0 {
		u = g
		goto c
	}
	k = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = k + r
	f = g + k
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	G = 8
	am = *(*int32)(unsafe.Add(a, uint32(f+G)))
	*(*int32)(unsafe.Add(a, uint32(d+G))) = am
	H = 16
	I = f + H
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d+H))) = an
	J = 20
	K = f + J
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(d+J))) = ao
	L = f + 12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = O
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = O
k:
	P = 48
	aw = *(*int64)(unsafe.Add(a, uint32(f+P)))
	*(*int64)(unsafe.Add(a, uint32(d+P))) = aw
	Q = 40
	ax = *(*int64)(unsafe.Add(a, uint32(f+Q)))
	*(*int64)(unsafe.Add(a, uint32(d+Q))) = ax
	R = 32
	ay = *(*int64)(unsafe.Add(a, uint32(f+R)))
	*(*int64)(unsafe.Add(a, uint32(d+R))) = ay
	S = 24
	az = *(*int64)(unsafe.Add(a, uint32(f+S)))
	*(*int64)(unsafe.Add(a, uint32(d+S))) = az
	T = 56
	aA = *(*int64)(unsafe.Add(a, uint32(f+T)))
	*(*int64)(unsafe.Add(a, uint32(d+T))) = aA
	U = -64
	ap = *(*int32)(unsafe.Add(a, uint32(f-U)))
	*(*int32)(unsafe.Add(a, uint32(d-U))) = ap
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = 72
	X = s + V*W
	Y = k + W
	if uint32(g+Y) < uint32(X) {
		k = Y
		goto i
	}
	if V == 0 {
		goto l
	}
	t = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if Z != 1 {
		goto n
	}
o:
	aa = t + 72
	if uint32(aa) < uint32(X) {
		t = aa
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = aq
c:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
p:
	y = 1
d:
	m.StepsLeft = b
	return y
a:
	m.StepsLeft = b - 1
	w = Fn1061(m, v*72)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ab == 0 {
		goto e
	}
	ac = 72
	c = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + w
	ad = c + 72
	ar = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c+80)))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(c+88)))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = at
	ae = c + 92
	au = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(e+20))) = au
	af = c + 84
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ag
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	*(*int64)(unsafe.Add(a, uint32(af))) = 1
t:
	aB = *(*int64)(unsafe.Add(a, uint32(c+120)))
	*(*int64)(unsafe.Add(a, uint32(e+48))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c+112)))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c+104)))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c+96)))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c+128)))
	*(*int64)(unsafe.Add(a, uint32(e+56))) = aF
	av = *(*int32)(unsafe.Add(a, uint32(c+136)))
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = av
	if uint32(c+144) < uint32(ab*ac+ac) {
		c = ad
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ah == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = ai
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if aj != 1 {
		goto v
	}
w:
	ak = x + 72
	if uint32(ak) < uint32(ai+ah*72) {
		x = ak
		goto u
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto p
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n + l1
	if base.B2i32(uint32(o) < uint32(n))|base.B2i32(14913080 < uint32(o)) != 0 {
		y = 0
		goto d
	}
	A = 0
	B = (A - base.I32_clz(o*72-1)) & 31
	if uint32(B) < 7 {
		y = A
		goto d
	}
	C = 72
	D = base.I32_div_u_s(int32(1)<<(uint(B)%32), C)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != C {
		g = E
		q = n
		j = D
		goto b
	}
	v = D
	goto a
g:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 1
	goto k
l:
	u = s
	goto c
n:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto o
q:
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 1
	goto t
v:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto w
}
func Fn7574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bv, c, ai, aj, ak, bw, bx, al, am, by, an, ao, ap, aq, j int32
	var ar, as, u, at, bz, au, av, d, aw, ax, bA, bB, bC, bD, bE, bF int32
	var bG, bH, ay, v, az, aA, aB, aC, w, aD, aE, bI, aF, aG, aH, x int32
	var aI, bJ, y, aJ, aK, bK, bL, aL, aM, aN, aO, aP, aQ, bM, k, aR int32
	var aS, z, A, aT, aU, B, l, aV, aW, C, bN, D, E, F, n, g int32
	var aX, G, bO, H, bP, o, aY, bQ, aZ, bR, a0, I, a1, a2, a3, bS int32
	var a4, a5, J, h, bT, a6, bU, a7, bV, K, L, a8, N, bW, O, P int32
	var Q, p, a9, R, bX, S, bY, q, ba, bZ, bb, b0, bc, T, bd, be int32
	var bf, b1, bg, bh, U, i, b2, bi, b3, b4, V, b5, bj, W, bk, f int32
	var bl, X, b6, Y, Z, b7, b8, b9, ca, cb, cc, cd, ce, r, aa, cf int32
	var cg, ab, ac, bm, ad, ae, af, bn, s, bo, ag, bp, t, bq, br, ch int32
	var ah, bs int32
	var bt, bu int64
	e = 0
	bv = m.G0
	c = bv - 96
	m.G0 = c
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bt
	bu = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bu
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bt
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = e
	ai = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ai
	aj = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aj
	ak = c + 16
	m.StepsLeft = b - 1
	bw = Fn7572(m, l0, l1, ak)
	a = m.M
	b = m.StepsLeft
	if bw == e {
		s = e
		goto c
	}
	m.StepsLeft = b - 1
	bx = Fn7575(m, l0, ak, l2)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		s = e
		goto c
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	am = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 | am
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if an != 0 {
		goto u
	}
	ao = al
v:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	if ap != 0 {
		goto w
	}
	aq = 0
x:
	j = 0
	ar = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ar == j {
		x = j
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+36))
	u = 9
	at = ar*u - u
	bz = base.I32_div_u_s(at, u)
	au = bz + 1
	av = au & 7
	if 63 <= uint32(at) {
		goto y
	}
	aB = as
	aC = j
z:
	w = aB
	aD = aC
	aE = av * 9
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aF = aD + bI + 1
	aG = 9
	aH = aE - aG
	if aH != 0 {
		w = w + aG
		aD = aF
		aE = aH
		goto A
	}
	x = aF
i:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aI != 0 {
		goto B
	}
	aO = e
C:
	aP = x + (by + ao + aq) + aO
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if aQ != 0 {
		goto D
	}
	k = aP
E:
	if k != 0 {
		goto F
	}
	a6 = 1
G:
	m.StepsLeft = b - 1
	bU = Fn2205(m, c+16, a6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bU
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 == bV {
		goto H
	}
	bi = a7
I:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+b3))) = uint8(b4)
	V = 1
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = b5 + V
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W != V {
		goto J
	}
	f = bj
K:
	m.StepsLeft = b - 1
	bl = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto L
	}
	ab = bl
	ac = f
	bm = V
M:
	if ac != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	ad = ab
j:
	ae = ad
k:
	af = ae
P:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bn == 1 {
		s = af
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bn)
	a = m.M
	b = m.StepsLeft
	s = af
c:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	if bo != 0 {
		goto Q
	}
R:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bp != 0 {
		goto S
	}
	ah = ag
T:
	if ah != aj {
		goto U
	}
V:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ai != bs {
		goto W
	}
X:
	m.G0 = c + 96
	m.StepsLeft = b
	return s
u:
	ao = an + am
	goto v
w:
	aq = ap + 1
	goto x
y:
	d = as
	aw = j
	ax = au & 1073741816
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d+63))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d+54))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d+45))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+36))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+27))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+18))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ay = 8
	v = bA + (bB + (bC + (bD + (bE + (bF + (bG + (aw + bH))))))) + ay
	az = d + 72
	aA = ax - ay
	if aA != 0 {
		d = az
		aw = v
		ax = aA
		goto Y
	}
	if av == 0 {
		x = v
		goto i
	}
	aB = az
	aC = v
	goto z
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	y = bJ
	aJ = aI << 2
	aK = e
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	bL = Fn1018(m, bK)
	a = m.M
	b = m.StepsLeft
	aL = bL + aK + 1
	aM = 4
	aN = aJ - aM
	if aN != 0 {
		y = y + aM
		aJ = aN
		aK = aL
		goto Z
	}
	aO = aL
	goto C
D:
	m.StepsLeft = b - 1
	bM = Fn1018(m, aQ)
	a = m.M
	b = m.StepsLeft
	k = bM + aP + 1
	goto E
aa:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	af = 0
	goto P
F:
	aR = 1
	if k != aR {
		goto ab
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B != 1 {
		goto ac
	}
	l = aR
	aV = c + 4
ad:
	m.StepsLeft = b - 1
	aW = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		a0 = 1
		I = aW
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&1 != 0 {
		goto ae
	}
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+73)) = uint8(bN)
	h = 0
a:
	if h == 0 {
		goto aa
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = bT
	goto G
d:
	h = J
	goto a
m:
	J = 1
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5
	goto m
af:
	a2 = 0
	a3 = G & -2
	bS = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	m.StepsLeft = b - 1
	a4 = Fn5610(m, bS, 2, g, n, a3)
	a = m.M
	b = m.StepsLeft
	if a4 == a2 {
		J = a2
		goto d
	}
	a5 = a4
	goto n
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	goto m
ae:
	o = 0
	aY = C & -2
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	m.StepsLeft = b - 1
	aZ = Fn5610(m, bQ, o, l, o, aY)
	a = m.M
	b = m.StepsLeft
	if aZ == o {
		J = o
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aV)))
	a0 = bR
	I = aZ
	goto l
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&1 != 0 {
		goto ai
	}
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+74)) = uint8(bP)
	h = 0
	goto a
e:
	m.StepsLeft = b - 1
	aX = Fn1064(m, n, g)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		a5 = aX
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&1 != 0 {
		goto af
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+73)) = uint8(bO)
	h = 0
	goto a
ac:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		n = B
		g = 1
		goto e
	}
	if 1073741823 < uint32(D) {
		goto o
	}
	E = 1
	F = D << (uint(E) % 32)
	n = B
	g = F | base.B2i32(F != E<<(uint(0-base.I32_clz(F-E))%32))
	goto e
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = aS + k
	if base.B2i32(uint32(z) < uint32(aS))|base.B2i32(1073741823 < uint32(z)) != 0 {
		goto o
	}
	A = 1
	aT = A << (uint(0-base.I32_clz(z-A)) % 32)
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aU != A {
		n = aU
		g = aT
		goto e
	}
	l = aT
	aV = c + 4
	goto ad
ai:
	m.StepsLeft = b - 1
	Fn6732(m, H&-2)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
ag:
	base.MemoryCopy(m, I, a0, a1)
	goto ah
H:
	K = 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 1 {
		goto aj
	}
	m.StepsLeft = b - 1
	a8 = Fn1061(m, K)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		bc = 1
		T = a8
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&1 != 0 {
		goto ak
	}
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+73)) = uint8(bW)
	i = 0
b:
	if i == 0 {
		ae = 0
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = b2
	goto I
f:
	i = U
	goto b
q:
	U = 1
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bh
	goto q
al:
	be = 0
	bf = R & -2
	b1 = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	m.StepsLeft = b - 1
	bg = Fn5610(m, b1, 2, p, L, bf)
	a = m.M
	b = m.StepsLeft
	if bg == be {
		U = be
		goto f
	}
	bh = bg
	goto r
p:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	goto q
ak:
	q = 0
	ba = N & -2
	bZ = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	m.StepsLeft = b - 1
	bb = Fn5610(m, bZ, q, K, q, ba)
	a = m.M
	b = m.StepsLeft
	if bb == q {
		U = q
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bc = b0
	T = bb
	goto p
ao:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S&1 != 0 {
		goto ap
	}
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+74)) = uint8(bY)
	i = 0
	goto b
s:
	m.StepsLeft = b - 1
	a9 = Fn1064(m, L, p)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		bh = a9
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&1 != 0 {
		goto al
	}
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+73)) = uint8(bX)
	i = 0
	goto b
aj:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		p = 1
		goto s
	}
	if 1073741823 < uint32(O) {
		goto ao
	}
	P = 1
	Q = O << (uint(P) % 32)
	p = Q | base.B2i32(Q != P<<(uint(0-base.I32_clz(Q-P))%32))
	goto s
ap:
	m.StepsLeft = b - 1
	Fn6732(m, S&-2)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto b
am:
	base.MemoryCopy(m, T, bc, bd)
	goto an
J:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bk
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	if W != 0 {
		ad = W
		goto j
	}
	f = bk
	goto K
L:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&1 == 0 {
		goto aq
	}
	Y = 0
	Z = X & -2
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)+112))
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+172)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+968))
	if cb != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3511(m, b7+832)
	a = m.M
	b = m.StepsLeft
	switch Y {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+73)) = uint8(b6)
	ae = 0
	goto k
au:
	if aa == 0 {
		ad = Y
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = aa
	ac = cf
	bm = cg
	goto M
t:
	goto au
g:
	aa = 0
	goto t
h:
	if r != 0 {
		aa = r
		goto t
	}
	if Z == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6684(m, Z)
	a = m.M
	b = m.StepsLeft
	goto g
ar:
	m.StepsLeft = b - 1
	ce = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	r = ce
	goto h
at:
	m.StepsLeft = b - 1
	cd = Fn1064(m, Y, f)
	a = m.M
	b = m.StepsLeft
	r = cd
	goto h
as:
	m.StepsLeft = b - 1
	cc = Fn1063(m, f, 1)
	a = m.M
	b = m.StepsLeft
	r = cc
	goto h
N:
	base.MemoryCopy(m, ab, bm, ac)
	goto O
Q:
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	t = ag
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if bq != 0 {
		goto aw
	}
ax:
	br = t + 4
	if uint32(br) < uint32(ag+bp<<2) {
		t = br
		goto av
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ah = ch
	goto T
aw:
	m.StepsLeft = b - 1
	Fn1062(m, bq)
	a = m.M
	b = m.StepsLeft
	goto ax
U:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	goto X
}
func Fn7630(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cN, c, cO, ak, cP, cQ, aU, aV, al, cR, cS, am, aW, ac, cT, aX int32
	var U, aY, aZ, l, C, an, cU, D, R, L, cV, a0, a1, V, ao, cW int32
	var a2, a3, cX, a4, W, ap, cY, a5, a6, a7, y, j, cZ, c0, c1, c2 int32
	var c3, a8, ad, a9, k, d, ba, c4, c5, c6, bb, c7, c8, c9, bc, bd int32
	var be, da, bf, ae, bg, z, db, bh, dc, aq, dd, de, bi, df, dg, ar int32
	var N, dh, bj, bk, di, as, bl, dj, X, af, dk, at, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, bm, du, bn, bo, bp, bq, dv, br, A, E, au int32
	var dw, i, S, o, dx, bs, bt, av, aw, ax, dy, bu, ay, bv, bw, az int32
	var aA, bx, dz, by, bz, bA, bB, bC, bD, q, r, dA, bE, dB, bF, dC int32
	var bG, dD, bH, dE, dF, dG, dH, bI, bJ, dI, bK, aB, aC, aD, dJ, bL int32
	var aE, bM, bN, aF, aG, bO, dK, bP, bQ, bR, bS, bT, bU, s, t, dL int32
	var bV, dM, bW, dN, bX, dO, bY, dP, dQ, dR, dS, bZ, b0, b1, B, h int32
	var dT, dU, dV, dW, dX, b2, b3, aH, b4, aI, b5, b6, aJ, aK, b7, dY int32
	var b8, b9, ca, cb, cc, cd, u, v, dZ, ce, d0, cf, d1, cg, d2, ch int32
	var d3, d4, d5, d6, ci, cj, f, e, ck, d7, d8, d9, ea, cl, cm, eb int32
	var ec, cn, co, cp, ed, ee, ef, eg, cq, cr, p, eh, cs, ei, ej, ek int32
	var el, em, n, T, en, g, eo, ep, eq, er, es, F, G, ct, ag, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aL, eH, aM int32
	var O, eI, cu, cv, eJ, aN, cw, eK, Y, ah, eL, aO, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, cx, eV, cy, cz, cA, cB, eW, eX, eY, cC, Z int32
	var eZ, e0, e1, aP, e2, e3 int32
	var cD, cE, e4, aa, ai, w, H, aQ, cF, P, I, e5, cG, cH, cI, aR int64
	var e6, ab, aj, x, J, aS, cJ, Q, K, e7, cK, e8, e9, fa, fb, fc int64
	var fd, fe, ff, fg, cL, fh, fi, cM, aT int64
	_, _ = c4, c8
	cN = m.G0
	c = cN - 160
	m.G0 = c
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(cO-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 12
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 104
	aU = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cQ
	aV = ak + 16
	cD = *(*int64)(unsafe.Add(a, uint32(ak+32)))
	cE = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = cE
	if cD&-4294967296 == cE {
		am = aV
		goto m
	}
	al = base.I32_wrap_i64(cD)
	if al == 0 {
		am = aV
		goto m
	}
	m.StepsLeft = b - 1
	Fn7638(m, c+120, al, 8403633)
	a = m.M
	b = m.StepsLeft
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if cR != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = -523986010112
	cS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	am = cS + 16
m:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+103)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(c)+93)) = uint8(aW)
	ac = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aX&64 != 0 {
		goto r
	}
	U = cT
s:
	aY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aX&1024 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aY
	if U != 0 {
		goto u
	}
	aZ = 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aZ
	e4 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e4
	l = c + 120
	C = c + 56
	an = 0
	cU = m.G0
	D = cU - 16
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(an)
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	aa = *(*int64)(unsafe.Add(a, uint32(C)))
	ai = int64(uint64(aa) >> 32)
	R = base.I32_wrap_i64(ai)
	L = base.I32_wrap_i64(aa)
	if ai != 2 {
		goto w
	}
	if uint64(aa) < 8589934592 {
		goto h
	}
	V = 2
x:
	ao = an
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(L+ao))))
	if 26 <= uint32((cW-97)&255) {
		goto h
	}
	a2 = ao + 1
	if a2 != V {
		ao = a2
		goto y
	}
	if V != 0 {
		goto z
	}
A:
	a3 = V + base.B2i32(ai != 2)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = R - a3
	a7 = a3
B:
	*(*int32)(unsafe.Add(a, uint32(C))) = L + a7
	w = *(*int64)(unsafe.Add(a, uint32(C)))
	H = int64(uint64(w) >> 32)
	y = base.I32_wrap_i64(H)
	j = base.I32_wrap_i64(w)
	if w&-4294967296 != 17179869184 {
		goto C
	}
D:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 25 < uint32((c0-65)&255) {
		k = j
		d = y
		P = w
		I = H
		goto c
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 25 < uint32((c1-97)&255) {
		k = j
		d = y
		P = w
		I = H
		goto c
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if 25 < uint32((c2-97)&255) {
		k = j
		d = y
		P = w
		I = H
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if 25 < uint32((c3-97)&255) {
		k = j
		d = y
		P = w
		I = H
		goto c
	}
	a8 = 4
	if uint32(a8) <= uint32(y) {
		goto E
	}
	ad = y
F:
	if ad != 0 {
		goto G
	}
H:
	a9 = ad + base.B2i32(H != 4)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y - a9
	*(*int32)(unsafe.Add(a, uint32(C))) = j + a9
	aQ = *(*int64)(unsafe.Add(a, uint32(C)))
	cF = int64(uint64(aQ) >> 32)
	k = base.I32_wrap_i64(aQ)
	d = base.I32_wrap_i64(cF)
	P = aQ
	I = cF
c:
	if I != 2 {
		goto I
	}
J:
	c4 = base.B2i32(uint32(d) < 2)
	if uint32(d) < 2 {
		z = d
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 25 < uint32((c5-65)&255) {
		z = d
		goto b
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 26 <= uint32((c6-65)&255) {
		z = d
		goto b
	}
	if uint32(d) < 2 {
		goto K
	}
	bb = 2
L:
	ae = bb
	bg = 2
M:
	if ae != 0 {
		goto N
	}
O:
	z = d - ae - base.B2i32(bg != d)
b:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(D)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(db)
	e5 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l))) = e5
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(bh)
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(bh)
i:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if ej == 0 {
		goto n
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c)+128)))
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(ek)
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e8
	el = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	em = *(*int32)(unsafe.Add(a, uint32(el)+72))
	n = *(*int32)(unsafe.Add(a, uint32(em+56)))
	T = n + 936
	en = m.G0
	g = en - 16
	m.G0 = g
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5502(m, g+2, eo)
	a = m.M
	b = m.StepsLeft
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(n+944))))
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(g+10))))
	e9 = *(*int64)(unsafe.Add(a, uint32(T)))
	fa = *(*int64)(unsafe.Add(a, uint32(g)+2))
	if base.B2i32(base.I64_extend_i32_u(ep^eq)&65535|(e9^fa) == 0) == 0 {
		goto P
	}
Q:
	m.G0 = g + 16
	ct = 0
	ag = n + 946
	et = int32(*(*uint16)(unsafe.Add(a, uint32(n+954))))
	eu = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	fd = *(*int64)(unsafe.Add(a, uint32(n)+946))
	fe = *(*int64)(unsafe.Add(a, _consts[73]))
	if base.I64_extend_i32_u(et^eu)&65535|(fd^fe) == 0 {
		goto R
	}
S:
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+130)) = uint8(ey)
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(ez)
	cL = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = cL
	fh = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fh
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+88)))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(eA)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cL
	eB = *(*int32)(unsafe.Add(a, uint32(c)+127))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = eB
	m.StepsLeft = b - 1
	eC = Fn7587(m, l0, 5, c+32, c+16, c+93)
	a = m.M
	b = m.StepsLeft
	if eC == 0 {
		Z = ct
		goto j
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+103)))
	if eD == 0 {
		goto n
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+101)))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(eE)
	fi = *(*int64)(unsafe.Add(a, uint32(c)+93))
	*(*int64)(unsafe.Add(a, uint32(c))) = fi
	m.StepsLeft = b - 1
	eF = Fn7591(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aL = eF
T:
	if aL == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aU
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = eH
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = base.I64_extend_i32_u(aL) | -489626271744
	aM = 0
	m.StepsLeft = b - 1
	O = Fn1181(m, l0, 1, aM, aM)
	a = m.M
	b = m.StepsLeft
	if O == aM {
		goto k
	}
	eI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cu = eI - 16
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if 2 <= uint32(cv) {
		goto V
	}
	cy = cu
W:
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = 1
	cz = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aT = *(*int64)(unsafe.Add(a, uint32(c+128)))
	*(*int64)(unsafe.Add(a, uint32(cz))) = aT
	if uint64(aT) < 18446743571198377984 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aT)&-1048576)))
	if cA == 0 {
		goto k
	}
	cB = 1
	eW = *(*int32)(unsafe.Add(a, uint32(cz-16)))
	m.StepsLeft = b - 1
	Fn1174(m, cA, O, cB, int32(uint32(eW)>>21), cB)
	a = m.M
	b = m.StepsLeft
k:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+120))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	cC = O
X:
	Z = cC
j:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e0
	if Z == 0 {
		goto Y
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e1-16))) = base.I64_extend_i32_u(Z) | -498216206336
	aP = 1
o:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	m.G0 = c + 160
	m.StepsLeft = b
	return aP
t:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aY
	if U != 0 {
		goto Z
	}
	br = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = br
	e6 = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e6
	A = c + 120
	E = c + 48
	au = 0
	dw = m.G0
	i = dw - 16
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	ab = *(*int64)(unsafe.Add(a, uint32(E)))
	aj = int64(uint64(ab) >> 32)
	S = base.I32_wrap_i64(aj)
	o = base.I32_wrap_i64(ab)
	if aj != 2 {
		goto ab
	}
	if uint64(ab) < 8589934592 {
		goto e
	}
	av = 2
ac:
	aw = av << 1
	ax = au
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ax+o))))
	if 26 <= uint32((dy-97)&65535) {
		goto e
	}
	bu = ax + 2
	if aw != bu {
		ax = bu
		goto ad
	}
	ay = aw - 2
	bv = 14
	if ay&bv == bv {
		goto ae
	}
	bw = 1
	az = o
	aA = i
	bx = 0 - (int32(uint32(ay)>>(uint(bw)%32))+bw)&7
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(dz)
	by = 1
	bz = aA + by
	bA = az + 2
	bB = bx + by
	if bB != 0 {
		az = bA
		aA = bz
		bx = bB
		goto af
	}
	bC = bA
	bD = bz
ag:
	if 14 <= uint32(ay) {
		goto ah
	}
ai:
	bJ = av + base.B2i32(aj != 2)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = S - bJ
	b1 = bJ
aj:
	*(*int32)(unsafe.Add(a, uint32(E))) = o + b1<<1
	x = *(*int64)(unsafe.Add(a, uint32(E)))
	J = int64(uint64(x) >> 32)
	B = base.I32_wrap_i64(J)
	h = base.I32_wrap_i64(x)
	if x&-4294967296 != 17179869184 {
		goto ak
	}
al:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if 25 < uint32((dU-65)&65535) {
		f = h
		e = B
		Q = x
		K = J
		goto d
	}
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if 25 < uint32((dV-97)&65535) {
		f = h
		e = B
		Q = x
		K = J
		goto d
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if 25 < uint32((dW-97)&65535) {
		f = h
		e = B
		Q = x
		K = J
		goto d
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if 25 < uint32((dX-97)&65535) {
		f = h
		e = B
		Q = x
		K = J
		goto d
	}
	b2 = i | 3
	b3 = 4
	if uint32(b3) <= uint32(B) {
		goto am
	}
	aH = B
an:
	b4 = aH << 1
	aI = b4 - 2
	b5 = 14
	if aI&b5 == b5 {
		goto ao
	}
	b6 = 1
	aJ = h
	aK = b2
	b7 = (int32(uint32(aI)>>(uint(b6)%32)) + b6) & 7
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(dY)
	b8 = 1
	b9 = aK + b8
	ca = aJ + 2
	cb = b7 - b8
	if cb != 0 {
		aJ = ca
		aK = b9
		b7 = cb
		goto ap
	}
	cc = ca
	cd = b9
aq:
	if 14 <= uint32(aI) {
		goto ar
	}
as:
	cj = aH + base.B2i32(J != 4)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = B - cj
	*(*int32)(unsafe.Add(a, uint32(E))) = h + cj<<1
	aS = *(*int64)(unsafe.Add(a, uint32(E)))
	cJ = int64(uint64(aS) >> 32)
	f = base.I32_wrap_i64(aS)
	e = base.I32_wrap_i64(cJ)
	Q = aS
	K = cJ
d:
	if K != 2 {
		goto at
	}
au:
	if uint32(e) < 2 {
		p = e
		goto a
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 25 < uint32((d7-65)&65535) {
		p = e
		goto a
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if 25 < uint32((d8-65)&65535) {
		p = e
		goto a
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(d9)
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(ea)
	cl = e - 2
	if uint32(cl) <= uint32(e) {
		goto av
	}
	cm = 0
aw:
	p = cm - base.B2i32(e != 2)
a:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	*(*uint16)(unsafe.Add(a, uint32(A)+8)) = uint16(eh)
	e7 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(A))) = e7
	cs = 0
	*(*uint16)(unsafe.Add(a, uint32(A)+17)) = uint16(cs)
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(ei)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(A)+19)) = uint8(cs)
ax:
	goto i
q:
	aq = 0
	dd = *(*int32)(unsafe.Add(a, uint32(c)+120))
	de = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	bi = Fn5972(m, l0, al, dd, de, aq)
	a = m.M
	b = m.StepsLeft
	if bi == aq {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = base.I64_extend_i32_u(bi) | -489626271744
	ar = 0
	m.StepsLeft = b - 1
	N = Fn1181(m, l0, 1, ar, ar)
	a = m.M
	b = m.StepsLeft
	if N == ar {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bj = dh - 16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if 2 <= uint32(bk) {
		goto az
	}
	bn = bj
aA:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 1
	bo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aR = *(*int64)(unsafe.Add(a, uint32(c+112)))
	*(*int64)(unsafe.Add(a, uint32(bo))) = aR
	if uint64(aR) < 18446743571198377984 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aR)&-1048576)))
	if bp == 0 {
		goto l
	}
	bq = 1
	dv = *(*int32)(unsafe.Add(a, uint32(bo-16)))
	m.StepsLeft = b - 1
	Fn1174(m, bp, N, bq, int32(uint32(dv)>>21), bq)
	a = m.M
	b = m.StepsLeft
l:
	Z = N
	goto j
r:
	U = ac + 8
	goto s
u:
	aZ = U
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(l))) = cH
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(l))) = cG
	goto i
aB:
	if ai != 3 {
		goto aC
	}
aD:
	a4 = 3
	if uint32(a4) <= uint32(R) {
		goto aE
	}
	W = R
aF:
	ap = an
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(L+ap))))
	if uint32((cY-97)&255) < 26 {
		goto aH
	}
	goto h
w:
	if uint64(aa) < 12884901888 {
		goto p
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if cV != 45 {
		goto aB
	}
	a0 = 2
	if uint32(a0) <= uint32(R) {
		goto aI
	}
	a1 = R
aJ:
	V = a1
	goto x
aI:
	a1 = a0
	goto aJ
z:
	base.MemoryCopy(m, D, L, V)
	goto A
aC:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if cX != 45 {
		goto p
	}
	goto aD
aE:
	W = a4
	goto aF
aK:
	if W != 0 {
		goto aL
	}
aM:
	a6 = W + base.B2i32(17179869183 < uint64(aa))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = R - a6
	a7 = a6
	goto B
aH:
	a5 = ap + 1
	if a5 != W {
		ap = a5
		goto aG
	}
	goto aK
aL:
	base.MemoryCopy(m, D, L, W)
	goto aM
C:
	if uint64(w) < 21474836480 {
		k = j
		d = y
		P = w
		I = H
		goto c
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cZ != 45 {
		k = j
		d = y
		P = w
		I = H
		goto c
	}
	goto D
E:
	ad = a8
	goto F
G:
	base.MemoryCopy(m, D|3, j, ad)
	goto H
aN:
	if I != 3 {
		goto aO
	}
aP:
	c8 = base.B2i32(uint32(d) < 3)
	if uint32(d) < 3 {
		z = d
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bc = 48
	bd = 255
	be = 9
	if base.B2i32(uint32(be) < uint32((c9-bc)&bd))|base.B2i32(uint32(be) < uint32((ba-bc)&bd)) != 0 {
		z = d
		goto b
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32((da-48)&255) {
		z = d
		goto b
	}
	if uint32(d) < 3 {
		goto aQ
	}
	bf = 3
aR:
	ae = bf
	bg = 3
	goto M
I:
	if uint64(P) < 12884901888 {
		z = d
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ba != 45 {
		goto aN
	}
	goto J
K:
	bb = d
	goto L
aO:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if c7 != 45 {
		z = d
		goto b
	}
	goto aP
aQ:
	bf = d
	goto aR
N:
	base.MemoryCopy(m, D|7, k, ae)
	goto O
ay:
	df = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	aP = aq
	goto o
az:
	di = m.G1
	as = 8
	bl = bk - 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cI = *(*int64)(unsafe.Add(a, uint32(dj+as)))
	if uint64(cI) < 18446743571198377984 {
		goto f
	}
	X = base.I32_wrap_i64(cI)
	af = X & -1048576
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if dk != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(af)+32))
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)+8))))
	if dl == 0 {
		goto f
	}
	dm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af+int32(uint32(X)>>6)&16380-192)))))
	if int32(uint32(dm)>>(uint(int32(uint32(X)>>3))%32))&1 != 0 {
		goto f
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	if dn == 1 {
		goto aT
	}
aU:
	dr = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(X&-4096)+4)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, dr, X, dt)
	a = m.M
	b = m.StepsLeft
f:
	bm = bl - 1
	if bm != 0 {
		as = as + 8
		bl = bm
		goto aS
	}
	du = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bn = du - 16
	goto aA
aT:
	do = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+68))
	dq = *(*int32)(unsafe.Add(a, uint32(di+172)))
	if dp != dq {
		goto f
	}
	goto aU
Z:
	br = U
	goto aa
e:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cK
	*(*int64)(unsafe.Add(a, uint32(A))) = cK
	goto ax
aV:
	if aj != 3 {
		goto aW
	}
aX:
	bK = 3
	if uint32(bK) <= uint32(S) {
		goto aY
	}
	aB = S
aZ:
	aC = aB << 1
	aD = au
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(aD+o))))
	if 26 <= uint32((dJ-97)&65535) {
		goto e
	}
	bL = aD + 2
	if aC != bL {
		aD = bL
		goto a0
	}
	aE = aC - 2
	bM = 14
	if aE&bM == bM {
		goto a1
	}
	bN = 1
	aF = o
	aG = i
	bO = (int32(uint32(aE)>>(uint(bN)%32)) + bN) & 7
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(dK)
	bP = 1
	bQ = aG + bP
	bR = aF + 2
	bS = bO - bP
	if bS != 0 {
		aF = bR
		aG = bQ
		bO = bS
		goto a2
	}
	bT = bR
	bU = bQ
a3:
	if 14 <= uint32(aE) {
		goto a4
	}
a5:
	b0 = aB + base.B2i32(17179869183 < uint64(ab))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = S - b0
	b1 = b0
	goto aj
ab:
	if uint64(ab) < 12884901888 {
		goto e
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if dx != 45 {
		goto aV
	}
	bs = 2
	if uint32(bs) <= uint32(S) {
		goto a6
	}
	bt = S
a7:
	av = bt
	goto ac
a6:
	bt = bs
	goto a7
ae:
	bC = o
	bD = i
	goto ag
ah:
	q = bC
	r = bD
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dA)
	bE = 2
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(q+bE))))
	*(*uint8)(unsafe.Add(a, uint32(r+1))) = uint8(dB)
	bF = 4
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(q+bF))))
	*(*uint8)(unsafe.Add(a, uint32(r+bE))) = uint8(dC)
	bG = 6
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(q+bG))))
	*(*uint8)(unsafe.Add(a, uint32(r+3))) = uint8(dD)
	bH = 8
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(q+bH))))
	*(*uint8)(unsafe.Add(a, uint32(r+bF))) = uint8(dE)
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(q+10))))
	*(*uint8)(unsafe.Add(a, uint32(r+5))) = uint8(dF)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	*(*uint8)(unsafe.Add(a, uint32(r+bG))) = uint8(dG)
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(q+14))))
	*(*uint8)(unsafe.Add(a, uint32(r+7))) = uint8(dH)
	bI = q + 16
	if bI != o+aw {
		q = bI
		r = r + bH
		goto a8
	}
	goto ai
aW:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if dI != 45 {
		goto e
	}
	goto aX
aY:
	aB = bK
	goto aZ
a1:
	bT = o
	bU = i
	goto a3
a4:
	s = bT
	t = bU
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(dL)
	bV = 2
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(s+bV))))
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(dM)
	bW = 4
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(s+bW))))
	*(*uint8)(unsafe.Add(a, uint32(t+bV))) = uint8(dN)
	bX = 6
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(s+bX))))
	*(*uint8)(unsafe.Add(a, uint32(t+3))) = uint8(dO)
	bY = 8
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(s+bY))))
	*(*uint8)(unsafe.Add(a, uint32(t+bW))) = uint8(dP)
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(s+10))))
	*(*uint8)(unsafe.Add(a, uint32(t+5))) = uint8(dQ)
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(s+12))))
	*(*uint8)(unsafe.Add(a, uint32(t+bX))) = uint8(dR)
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(s+14))))
	*(*uint8)(unsafe.Add(a, uint32(t+7))) = uint8(dS)
	bZ = s + 16
	if bZ != o+aC {
		s = bZ
		t = t + bY
		goto a9
	}
	goto a5
ak:
	if uint64(x) < 21474836480 {
		f = h
		e = B
		Q = x
		K = J
		goto d
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if dT != 45 {
		f = h
		e = B
		Q = x
		K = J
		goto d
	}
	goto al
am:
	aH = b3
	goto an
ao:
	cc = h
	cd = b2
	goto aq
ar:
	u = cc
	v = cd
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(dZ)
	ce = 2
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ce))))
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(d0)
	cf = 4
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(u+cf))))
	*(*uint8)(unsafe.Add(a, uint32(v+ce))) = uint8(d1)
	cg = 6
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+cg))))
	*(*uint8)(unsafe.Add(a, uint32(v+3))) = uint8(d2)
	ch = 8
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ch))))
	*(*uint8)(unsafe.Add(a, uint32(v+cf))) = uint8(d3)
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+10))))
	*(*uint8)(unsafe.Add(a, uint32(v+5))) = uint8(d4)
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+12))))
	*(*uint8)(unsafe.Add(a, uint32(v+cg))) = uint8(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(u+14))))
	*(*uint8)(unsafe.Add(a, uint32(v+7))) = uint8(d6)
	ci = u + 16
	if ci != h+b4 {
		u = ci
		v = v + ch
		goto ba
	}
	goto as
bb:
	if K != 3 {
		goto bc
	}
	if uint32(e) < 3 {
		p = e
		goto a
	}
bd:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	cn = 48
	co = 65535
	cp = 9
	if base.B2i32(uint32(cp) < uint32((ec-cn)&co))|base.B2i32(uint32(cp) < uint32((ck-cn)&co)) != 0 {
		p = e
		goto a
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((ed-48)&65535) {
		p = e
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(ee)
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(ef)
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(eg)
	cq = e - 3
	if uint32(cq) <= uint32(e) {
		goto be
	}
	cr = 0
bf:
	p = cr - base.B2i32(e != 3)
	goto a
at:
	if uint64(Q) < 12884901888 {
		p = e
		goto a
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ck != 45 {
		goto bb
	}
	goto au
av:
	cm = cl
	goto aw
bc:
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if eb != 45 {
		p = e
		goto a
	}
	if 2 < uint32(e) {
		goto bd
	}
	p = e
	goto a
be:
	cr = cq
	goto bf
n:
	m.StepsLeft = b - 1
	eG = Fn5977(m, l0, 8469585, 4, 0)
	a = m.M
	b = m.StepsLeft
	aL = eG
	goto T
P:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	*(*uint16)(unsafe.Add(a, uint32(T)+8)) = uint16(er)
	fb = *(*int64)(unsafe.Add(a, uint32(g)+2))
	*(*int64)(unsafe.Add(a, uint32(T))) = fb
	fc = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(T)+10)) = fc
	es = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(T)+18)) = uint16(es)
	F = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	G = g + 12
	m.StepsLeft = b - 1
	Fn2303(m, n+972, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	m.StepsLeft = b - 1
	Fn1585(m, n+976, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	m.StepsLeft = b - 1
	Fn2303(m, n+980, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	m.StepsLeft = b - 1
	Fn1585(m, n+984, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	m.StepsLeft = b - 1
	Fn2303(m, n+988, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	m.StepsLeft = b - 1
	Fn1585(m, n+992, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	m.StepsLeft = b - 1
	Fn1585(m, n+996, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	m.StepsLeft = b - 1
	Fn1585(m, T - -64, G)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	ev = int32(*(*uint16)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(c)+152)) = uint16(ev)
	ff = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = ff
	m.StepsLeft = b - 1
	ew = Fn7586(m, l0, c+144)
	a = m.M
	b = m.StepsLeft
	if ew == 0 {
		cC = ct
		goto X
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(c)+152)))
	*(*uint16)(unsafe.Add(a, uint32(ag)+8)) = uint16(ex)
	fg = *(*int64)(unsafe.Add(a, uint32(c)+144))
	*(*int64)(unsafe.Add(a, uint32(ag))) = fg
	goto S
U:
	Z = 0
	goto j
V:
	eJ = m.G1
	aN = 8
	cw = cv - 1
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cM = *(*int64)(unsafe.Add(a, uint32(eK+aN)))
	if uint64(cM) < 18446743571198377984 {
		goto g
	}
	Y = base.I32_wrap_i64(cM)
	ah = Y & -1048576
	eL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eL != 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)+8))))
	if eM == 0 {
		goto g
	}
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(Y)>>6)&16380-192)))))
	if int32(uint32(eN)>>(uint(int32(uint32(Y)>>3))%32))&1 != 0 {
		goto g
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	if eO == 1 {
		goto bh
	}
bi:
	eS = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(Y&-4096)+4)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, eS, Y, eU)
	a = m.M
	b = m.StepsLeft
g:
	cx = cw - 1
	if cx != 0 {
		aN = aN + 8
		cw = cx
		goto bg
	}
	eV = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cy = eV - 16
	goto W
bh:
	eP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+68))
	eR = *(*int32)(unsafe.Add(a, uint32(eJ+172)))
	if eQ != eR {
		goto g
	}
	goto bi
Y:
	aP = 0
	goto o
}
func Fn8177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, j, H, I, J, r, K, L, N, s, k, t, u, g, v, O int64
	var P, Q, l, n, w, R, ax, ay, i, S, T, x, U, V, W, f int64
	var X, Y, az, y, aA, Z, aa, aB int64
	var aC, b, ab, aD, aE, ac, aF, ad, ae, af, ag, aG, ah, aH, ai, aj int32
	var aI, ak, al, am, an, aJ, aK, aL, ao, aM, aN, aO, aP, z, A, B int32
	var C, o, aQ, D, E, aR, ap, aS, aT, aU, aV, aq, F, aW, d, ar int32
	var as, aX, G, at, aY, p, aZ, au, a0, av, aw, h int32
	var e, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba float64
	_ = aX
	q = 0
	aC = m.G0
	b = aC - 160
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab-8)))
	j = *(*int64)(unsafe.Add(a, uint32(aD+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aE != 0 {
		goto d
	}
	ac = 8637704
e:
	m.StepsLeft = c - 1
	aF = Fn8035(m, l0, ac, 8637704, b+136)
	a = m.M
	c = m.StepsLeft
	if aF == 0 {
		h = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4294967299
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	ad = 1
	ae = 11
	af = 3
	ag = 6
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aG) < 2 {
		z = ae
		A = ad
		B = af
		C = ag
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	I = H & -4294967296
	if I == -523986010112 {
		z = ae
		A = ad
		B = af
		C = ag
		goto b
	}
	if I != -498216206336 {
		goto f
	}
	ak = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	al = base.I32_wrap_i64(H)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if al == 0 {
		av = am
		aw = ak
		goto c
	}
	an = 11
	m.StepsLeft = c - 1
	aJ = Fn8059(m, l0, l1, b+32, 1, an, an, 6, b+120)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	ao = 0
	if aJ == ao {
		h = ao
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	z = aO
	A = aP
	B = aN
	C = aM
b:
	o = b + 24
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	D = base.I32_wrap_i64(j)
	E = 1023
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ap = 63
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	J = 60
	r = 1000
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	K = ((base.I64_extend_i32_s(aQ-int32(uint32(D)>>20)&E)+(base.I64_extend_i32_s(aR-base.I32_wrap_i64(int64(uint64(j)>>30))&ap)+(base.I64_extend_i32_s(aS-base.I32_wrap_i64(int64(uint64(j)>>36))&ap)+base.I64_extend_i32_s(aT-base.I32_wrap_i64(int64(uint64(j)>>42))&31)*J)*J)*r)*r+base.I64_extend_i32_s(aU-int32(uint32(D)>>10)&E))*r + base.I64_extend_i32_s(aV-D&E)
	L = 1000000000
	N = base.I64_div_s(K, L)
	s = K - N*L
	k = s>>63 + N
	aq = base.I32_wrap_i64(s)
	if s < 0 {
		goto g
	}
	F = aq
h:
	aW = m.G0
	d = aW - 96
	m.G0 = d
	ar = z - 5
	if 7 <= uint32(ar) {
		goto i
	}
	t = *(*int64)(unsafe.Add(a, uint32(ar<<3)+uint32(_consts[74])))
	u = base.I64_extend_i32_u(A)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t * u
	g = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(int64(uint64(t)>>(uint(g)%64))*u+int64(uint64(t&4227857385*u)>>(uint(g)%64))) >> (uint(g) % 64))
	v = 1000000000
	O = k * v
	P = O + base.I64_extend_i32_s(F)
	*(*int64)(unsafe.Add(a, uint32(d))) = P
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(P) < uint64(O))) + (base.I64_extend_i32_s(F>>31) + k>>63&-1000000000 + int64(uint64(int64(uint64(k)>>(uint(g)%64))*v+int64(uint64(k&4294967295*v)>>(uint(g)%64)))>>(uint(g)%64)))
	as = d - -64
	m.StepsLeft = c - 1
	Fn8051(m, as, d, d+16, B)
	a = m.M
	c = m.StepsLeft
	Q = 0
	l = *(*int64)(unsafe.Add(a, uint32(d)+16))
	n = *(*int64)(unsafe.Add(a, uint32(d)+64))
	w = l * n
	if w != Q {
		goto j
	}
	R = Q
k:
	ax = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ay = *(*int64)(unsafe.Add(a, uint32(d)+72))
	i = 32
	S = int64(uint64(l) >> (uint(i) % 64))
	T = int64(uint64(n) >> (uint(i) % 64))
	x = 4294967295
	U = l & x
	V = n & x
	W = int64(uint64(U*V)>>(uint(i)%64)) + U*T
	f = ax*n + l*ay + S*T + int64(uint64(W)>>(uint(i)%64)) + int64(uint64(V*S+W&x)>>(uint(i)%64))
	aX = base.B2i32(f < 0)
	if f < 0 {
		goto l
	}
	X = f
m:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = X
	if f < 0 {
		goto n
	}
	Y = w
o:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 1000000000
	m.StepsLeft = c - 1
	Fn4374(m, as, d+48, d+32)
	a = m.M
	c = m.StepsLeft
	az = *(*int64)(unsafe.Add(a, uint32(d)+64))
	y = f >> 63
	aA = *(*int64)(unsafe.Add(a, uint32(d)+80))
	Z = y ^ aA - y
	G = base.I32_wrap_i64(Z)
	if G < 0 {
		goto p
	}
	at = G
q:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = at
	aa = 63
	*(*int64)(unsafe.Add(a, uint32(o))) = y ^ az + int64(uint64(f)>>(uint(aa)%64)) + Z<<32>>(uint(aa)%64)
	m.G0 = d + 96
	aY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	p = 0
	base.MemoryFill(m, o, p, int32(80))
	m.StepsLeft = c - 1
	aZ = Fn7825(m, l0, b+104, C, o)
	a = m.M
	c = m.StepsLeft
	if aZ == p {
		h = p
		goto a
	}
	if l1 == 0 {
		goto r
	}
s:
	m.StepsLeft = c - 1
	au = Fn7832(m, l0, b+24)
	a = m.M
	c = m.StepsLeft
	if au == 0 {
		h = p
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(a0-16))) = base.I64_extend_i32_u(au) | -498216206336
	h = 1
a:
	m.G0 = b + 160
	m.StepsLeft = c
	return h
d:
	ac = ab
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	h = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	m.StepsLeft = c - 1
	aH = Fn6542(m, l0, ah+8, b+104)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	if l1 != 0 {
		goto t
	}
	ai = 8520143
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aj != 0 {
		goto v
	}
w:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = aI
	aw = l0 + 12
	goto c
t:
	ai = 8481507
	goto u
v:
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
	goto w
g:
	F = aq + 1000000000
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
j:
	R = -1
	goto k
l:
	X = R - f
	goto m
n:
	Y = 0 - w
	goto o
p:
	at = G + 1000000000
	goto q
r:
	e = float64(0)
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_sub(e, a1)
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_sub(e, a2)
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_sub(e, a3)
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = base.F64_sub(e, a4)
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_sub(e, a5)
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_sub(e, a6)
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_sub(e, a7)
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_sub(e, a8)
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_sub(e, a9)
	ba = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_sub(e, ba)
	goto s
}
func Fn8334(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, a4, b, a5, T, p, a6, a7, t, f, U, V, A, W, u, B int32
	var a8, C, X, D, Y, Z, aa, ab, ac, ad, ae, af, E, a9, ba, ag int32
	var ah, bb, bc, ai, aj, ak, v, F, bd, c, be, bf, bg, bh, bi, l int32
	var bj, bk, al, am, an, bl, ao, ap, aq, ar, bm, as, at, G, bn, H int32
	var bo, bp, w, bq, br, x, I, au, av, aw, bs, bt, bu, bv, bw, bx int32
	var ax, by, ay, q, az, aA, bz, aB, bA, aC, aD, bB, aE, g, r, e int32
	var aF, n, aG, bC, bD, aH, J, K, L, aI, bE, bF, bG, bH, bI, bJ int32
	var bK, h, bL, bM int32
	var y, bN, bO, bP, aJ, bQ, aK, aL, aM, N, aN, aO, s, O, aP, aQ int64
	var aR, P, i, aS, o, aT, aU, aV, aW, aX, aY, aZ, a0, bR, a1, bS int64
	var j, bT, bU, a2, Q, bV, R, a3, bW, bX, bY, z, bZ, b0, b1, S int64
	var b2 float64
	k = 0
	y = 0
	a4 = m.G0
	b = a4 - 224
	m.G0 = b
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = 8
	p = *(*int32)(unsafe.Add(a, uint32(a5-T)))
	bN = int64(*(*int8)(unsafe.Add(a, uint32(p+40))))
	b2 = *(*float64)(unsafe.Add(a, uint32(p+16)))
	bO = *(*int64)(unsafe.Add(a, uint32(p+32)))
	bP = *(*int64)(unsafe.Add(a, uint32(p+24)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 128 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+152)) = uint32(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
	*(*uint32)(unsafe.Add(a, uint32(b)+160)) = uint32(bO)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	aJ = base.I64_trunc_sat_f64_s(b2)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aJ
	m.StepsLeft = d - 1
	a7 = Fn8290(m, l0, b+144, b+T)
	a = m.M
	d = m.StepsLeft
	if a7 == k {
		h = k
		goto b
	}
	t = b + 160
	f = b + 88
	U = b + 184
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aL = 1000000000
	aM = base.I64_div_s(aK, aL)
	N = aK - aM*aL
	V = base.I32_wrap_i64(N)
	if N < 0 {
		goto j
	}
	A = V
k:
	W = *(*int32)(unsafe.Add(a, uint32(U)+8))
	u = W + A
	if base.B2i32(A < 0) == base.B2i32(u < W) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	m.G0 = b + 224
	m.StepsLeft = d
	return h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bc != 0 {
		goto n
	}
o:
	aj = 88
	ak = b + aj
	v = b + 72
	F = 0
	bd = m.G0
	c = bd - 128
	m.G0 = c
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = j
	be = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = be
	bT = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bT
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = j
	m.StepsLeft = d - 1
	bf = Fn8284(m, l0, t, c+aj, c+48)
	a = m.M
	d = m.StepsLeft
	if bf == F {
		w = F
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bg != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(c)+96))
	l = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bk = base.I32_rem_s(l, int32(100))
	if bk != 0 {
		goto q
	}
	al = 15
r:
	if al&l != 0 {
		goto s
	}
	am = 25534708
t:
	an = 4
	bl = *(*int32)(unsafe.Add(a, uint32(bj<<2+am-an)))
	ao = l - 1601
	ap = 400
	aq = base.I32_div_s(ao, ap)
	ar = l - 1901
	bm = base.I32_div_s(ar, int32(-100))
	as = l - 1969
	at = base.I32_div_s(as, an)
	G = 31
	bn = base.I32_rem_s(ar, int32(100))
	a2 = 86400
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(bi+(l*365+bl+aq+bm+at)+(ao-aq*ap)>>(uint(G)%32)+int32(uint32(bn)>>(uint(G)%32))+(as-at<<2)>>(uint(G)%32)-719051)*a2 - a2
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	m.StepsLeft = d - 1
	H = Fn8281(m, l0, t, c+32, c+8)
	a = m.M
	d = m.StepsLeft
	if H == 0 {
		w = H
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if bo == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bp
	bV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bV
	w = H
e:
	m.G0 = c + 128
	if w != 0 {
		aC = k
		goto g
	}
	h = k
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	A = V + 1000000000
	goto k
l:
	aN = N>>63 + aM
	aO = *(*int64)(unsafe.Add(a, uint32(U)))
	s = aO + aN
	B = base.B2i32(aN < 0) ^ base.B2i32(s < aO)
	if 1000000000 <= u {
		goto v
	}
	if B != 0 {
		goto h
	}
	aR = s
	C = u
w:
	X = 1000000
	D = base.I32_div_s(C, X)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = D
	Y = C - D*X
	Z = 1000
	aa = base.I32_div_s(Y, Z)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Y - aa*Z
	P = 1000
	i = base.I64_extend_i32_s(D) + aR*P
	aS = base.I64_div_s(i, P)
	o = 63
	aT = 60
	aU = base.I64_rem_s((i-aS*P)>>(uint(o)%64)+aS, aT)
	ab = 60
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = base.I32_wrap_i64(aU>>(uint(o)%64))&ab + base.I32_wrap_i64(aU)
	aV = 60000
	aW = base.I64_div_s(i, aV)
	aX = base.I64_rem_s((i-aW*aV)>>(uint(o)%64)+aW, aT)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = base.I32_wrap_i64(aX>>(uint(o)%64))&ab + base.I32_wrap_i64(aX)
	aY = 3600000
	aZ = base.I64_div_s(i, aY)
	a0 = base.I64_rem_s((i-aZ*aY)>>(uint(o)%64)+aZ, int64(24))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = base.I32_wrap_i64(a0>>(uint(o)%64))&24 + base.I32_wrap_i64(a0)
	bR = base.I64_div_u_s(i+46387767571200000, int64(86400000))
	ac = 3
	ad = base.I32_wrap_i64(bR)<<2 | ac
	ae = 146097
	af = base.I32_div_u_s(ad, ae)
	a1 = base.I64_extend_i32_u(ad-af*ae|ac) * 2939745
	E = base.I32_wrap_i64(a1)
	a9 = base.B2i32(3598247879 < uint32(E))
	*(*int32)(unsafe.Add(a, uint32(f))) = af*100 + base.I32_wrap_i64(int64(uint64(a1)>>32)) + a9 - 1468000
	ba = base.I32_div_u_s(E, int32(11758980))
	ag = ba*2141 + 132377
	if 3598247879 < uint32(E) {
		goto x
	}
	ah = 1
y:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = int32(uint32(ag)>>16) + ah
	bb = base.I32_div_u_s(ag&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bb + 1
	goto m
v:
	O = s + 1
	a8 = base.B2i32(O < s)
	if B|a8 != 0 {
		goto h
	}
	if O < s {
		goto z
	}
	aP = O
A:
	if B != 0 {
		goto B
	}
	aQ = aP
C:
	aR = aQ
	C = u - 1000000000
	goto w
z:
	aP = 0
	goto A
B:
	aQ = 1
	goto C
x:
	ah = -11
	goto y
g:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aD
	bB = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(bB)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 0
	aE = b + 184
	m.StepsLeft = d - 1
	g = Fn6851(m, l0, 25542440, 8637760, aE)
	a = m.M
	d = m.StepsLeft
	if g == aD {
		h = aC
		goto b
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*float64)(unsafe.Add(a, uint32(g+16))) = base.F64_convert_i64_s(bZ)
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	*(*int64)(unsafe.Add(a, uint32(g+24))) = b0 | -541165879296
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b1 | -498216206336
	r = 2
	S = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(g+32))) = S
	if uint64(S) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(S)&-1048576)))
	if e == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aF != g {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(r) < uint32(n) {
		goto D
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aH = bD + n
	if uint32(aH) < uint32(r) {
		goto f
	}
	J = 3
	K = aH
E:
	if uint32(r) < uint32(n) {
		goto F
	}
	L = n
G:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = L
	if uint32(J) < uint32(K) {
		goto H
	}
	aI = J
I:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aI - L
J:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(b)+168)))
	*(*int64)(unsafe.Add(a, uint32(g+40))) = base.I64_extend_i32_u(bJ) | -539018395648
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bK-16))) = base.I64_extend_i32_u(g) | -498216206336
	h = 1
	goto b
K:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	m.StepsLeft = d - 1
	bq = Fn8035(m, l0, ai, 8637704, b+48)
	a = m.M
	d = m.StepsLeft
	if bq != 0 {
		goto L
	}
	h = k
	goto b
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+4)))
	if bS<<32 != -523986010112 {
		goto K
	}
	goto o
u:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bh
	bU = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(v))) = bU
	w = 1
	goto e
q:
	al = 3
	goto r
s:
	am = 25534656
	goto t
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = q
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = z
	az = b + 8
	aA = b + 184
	m.StepsLeft = d - 1
	bz = Fn8284(m, l0, t, az, aA)
	a = m.M
	d = m.StepsLeft
	if bz == q {
		h = q
		goto b
	}
	aB = 0
	m.StepsLeft = d - 1
	bA = Fn8292(m, l0, aA, t, az, aB, b+72)
	a = m.M
	d = m.StepsLeft
	if bA == aB {
		h = q
		goto b
	}
	aC = q
	goto g
L:
	br = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	bW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bY
	x = base.I32_wrap_i64(a3)
	if uint32(x+271820) < 547580 {
		goto a
	}
	if x < 0 {
		goto M
	}
	if x != 275760 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax == 9 {
		goto N
	}
	if ax < 10 {
		goto a
	}
d:
	ay = 0
	m.StepsLeft = d - 1
	Fn11038(m, l0, 755, ay, 1)
	a = m.M
	d = m.StepsLeft
	h = ay
	goto b
M:
	if x != -271821 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(I == 4)&base.B2i32(au == 19) == 0 {
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bx != 0 {
		goto a
	}
	goto d
O:
	av = 4
	if I == av {
		goto P
	}
	aw = base.B2i32(av < I)
Q:
	if aw != 0 {
		goto a
	}
	goto d
P:
	aw = base.B2i32(19 < au)
	goto Q
N:
	by = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 14 <= by {
		goto d
	}
	goto a
R:
	m.StepsLeft = d - 1
	Fn6691(m, 8579281)
	a = m.M
	d = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto J
f:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bE != 1 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if bF != 0 {
		goto c
	}
	if aF != 0 {
		goto S
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = g
	bH = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bH) < uint32(bI) {
		goto c
	}
	m.StepsLeft = d - 1
	Fn3388(m, e, 21)
	a = m.M
	d = m.StepsLeft
	goto c
D:
	aG = 3
	if uint32(aG) < uint32(n) {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+196))
	J = aG
	K = bC + n
	goto E
F:
	L = r
	goto G
H:
	aI = K
	goto I
S:
	m.StepsLeft = d - 1
	bG = Fn1126(m, e+160, e+188)
	a = m.M
	d = m.StepsLeft
	if bG == 0 {
		goto R
	}
	goto i
	goto i
}
func Fn8727(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aw, j, ax, Q, c, k, ay, R, S, T, U, V, az, A, l int32
	var d, B, W, C, q, X, s, Y, n, Z, D, E, aA, aB, F, G int32
	var aC, h, H, I, aa, aD, ab, J, o, ac, aE, t, aF, ad, aG, aH int32
	var ae, af, u, ag, ah, aI, aJ, v, ai, aK, aL, K, aM, aN, aj, L int32
	var aO, ak, e, w, f, aP, N, aQ, i, g, x, aR, al, y, z, aS int32
	var aT, aU, aV, am, aW, aX, O, an, aY, ao, ap, aZ, a0, aq, ar, as int32
	var at, au, P, a1, av, a2, r int32
	_, _, _ = aN, a1, a2
	p = 0
	aw = m.G0
	j = aw - 16
	m.G0 = j
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p < ax {
		r = p
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q != 0 {
		L = Q
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k == 0 {
		r = p
		goto b
	}
	if k <= 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R+k<<2-4)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 1 {
		A = p
		l = S
		d = -1
		B = T
		goto g
	}
	U = 2
	V = k - U
	az = *(*int32)(unsafe.Add(a, uint32(R+V<<(uint(U)%32))))
	A = az
	l = S
	d = V
	B = T
g:
	if d < 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d <= W {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C < d {
		goto r
	}
	h = W
s:
	if d <= h {
		goto d
	}
	H = (d - h) & 3
	if H != 0 {
		goto t
	}
	J = h
u:
	if 4294967292 < uint32(h-d) {
		goto d
	}
	o = J << 2
	ac = d - J
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(aE+o))) = t
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(aF+o+ad))) = t
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aG+o+8))) = t
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aH+o+12))) = t
	ae = ac - ad
	if ae != 0 {
		o = o + 16
		ac = ae
		goto v
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
a:
	af = 1
	u = l & 65535
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	ah = 0
	if u|base.B2i32(ag&af == ah) == ah {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = base.I32_extend16_s(ag)
	if v < 0 {
		goto x
	}
	ai = v >> 5
y:
	if uint32(ai) <= uint32(u) {
		goto e
	}
	if uint32(u) <= 1023 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u
	aL = v | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(aL)
e:
	K = A<<(uint(af)%32) + B
	if uint32(l) <= 131071 {
		goto A
	}
	m.StepsLeft = b - 1
	aj = Fn8728(m, l0, K, int32(uint32(l)>>16), l1)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto c
	}
	L = aj
f:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aO < 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
c:
	r = 1
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return r
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = p
	l = 0
	d = k - 2
	B = ay
	goto g
r:
	if 1073741823 < C {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(0 < q)&base.B2i32(q < d) != 0 {
		goto a
	}
	X = C << 1
	if d < X {
		goto C
	}
	s = d
D:
	if s < q {
		goto E
	}
	Y = q
F:
	if 0 < q {
		goto G
	}
	n = s
H:
	if 536870911 < n {
		goto a
	}
	Z = n << 2
	D = 25542640
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E == D {
		goto I
	}
	if n == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aB = Fn1064(m, E, Z)
	a = m.M
	b = m.StepsLeft
	F = aB
K:
	if F == 0 {
		goto a
	}
	G = F
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aC
	goto s
C:
	s = X
	goto D
E:
	Y = s
	goto F
G:
	n = Y
	goto H
I:
	if n == 0 {
		G = D
		goto h
	}
	m.StepsLeft = b - 1
	aA = Fn1061(m, Z)
	a = m.M
	b = m.StepsLeft
	F = aA
	goto K
J:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	G = D
	goto h
t:
	I = h << 2
	aa = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aD+I))) = 0
	ab = aa - 1
	if ab != 0 {
		I = I + 4
		aa = ab
		goto L
	}
	J = h + H
	goto u
w:
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(aI)
	goto e
x:
	ai = aJ
	goto y
z:
	aK = v&31 | l<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(aK)
	goto e
A:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(aM)
	m.StepsLeft = b - 1
	aN = Fn8749(m, l0+24, j+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	L = K + 2
	goto f
B:
	ak = l0 + 24
	e = L
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = e + 2
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if 64 <= uint32(f) {
		goto M
	}
	i = f
	g = w
N:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if x <= 0 {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	if al < 0 {
		goto P
	}
	y = al >> 5
Q:
	if x != y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto c
S:
	av = 0
	m.StepsLeft = b - 1
	a2 = Fn8749(m, ak, g, av, x-y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	goto c
j:
	m.StepsLeft = b - 1
	a1 = Fn8749(m, ak, g, 0, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	e = g + P<<1
	goto i
T:
	au = i - 47
	if x < y+au {
		goto S
	}
	P = au
	goto j
k:
	if i != 0 {
		goto U
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aq = a0
	ar = g + 2
V:
	as = 1
	m.StepsLeft = b - 1
	at = Fn8728(m, l0, ar, aq+as, l1)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		e = at
		goto i
	}
	r = as
	goto b
R:
	if 48 <= uint32(i) {
		goto T
	}
	goto k
O:
	if uint32(i) < 48 {
		goto k
	}
	P = i - 47
	goto j
W:
	if base.I32_extend16_s(f) < 0 {
		goto X
	}
	if uint32(f) <= 16447 {
		O = int32(uint32(f)>>6) - 1
		goto l
	}
	if 32703 < uint32(f) {
		goto Y
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	O = aT | f<<10&33488896 - 16842752
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = O
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if an <= 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	if ao < 0 {
		goto Z
	}
	ap = ao >> 5
aa:
	if an != ap {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto c
M:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if aP == 0 {
		goto W
	}
	if uint32(f) < 16448 {
		N = w
		goto o
	}
	if uint32(f) <= 32703 {
		goto ab
	}
	N = e + 6
o:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aQ)
	i = f & 63
	g = N
	goto N
ab:
	N = e + 4
	goto o
P:
	y = aR
	goto Q
m:
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	r = 1
	goto b
Y:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	O = aW | aX<<16
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = am
	goto n
ac:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	am = aU | aV<<16
	goto p
X:
	z = f & 32767
	if uint32(z) < 16384 {
		am = z
		goto p
	}
	if z == 32767 {
		goto ac
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aS | z<<16 - 1073741824
	goto n
Z:
	ap = aY
	goto aa
U:
	aq = i
	ar = g
	goto V
}
func Fn8976(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, c, aL, R, S, aM, aN, aO, T, aP, aQ, aR, w, aS, e, U int32
	var g, V, aT, h, W, aU, X, aV, x, k, aW, Y, aX, l, n, aY int32
	var Z, aZ, y, o, a0, aa, a1, p, ab, ac, ad, z, a2, A, ae, af int32
	var a3, B, ag, a4, ah, q, a5, ai, aj, C, D, E, F, ak, al, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, am, r, bg, an, G, ao, i int32
	var H, j, d, ap, bh, aq, s, ar, bi, bj, bk, bl, as, bm, at, I int32
	var J, au, bn, bo, bp, bq, t, av, aw, ax, K, ay, br, az, u, v int32
	var aA, L, aB, N, bs, bt, O, P, aC, bu, bv, bw, f, bx, by, aD int32
	var bz, aE, aF, aG, bA, bB, bC, bD int32
	var aH, aI, aJ, Q float64
	aK = m.G0
	c = aK - 16
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aL {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aH = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	S = 0
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, R, aH, S, c+8, c+4, l1)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S < aO {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+107)) = 72340172838076673
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+106)) = uint8(T)
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 16777216
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(l0)+115)) = 72340168543109377
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = base.F64_add(aH, base.F64_convert_i32_s(aQ+aR))
	aJ = base.F64_floor(base.F64_div(aI, float64(8.64e+07)))
	Q = base.F64_add(aJ, float64(2.440588e+06))
	if base.F64_gt(Q, float64(2.147483647e+09))|base.F64_lt(Q, float64(-2.147483648e+09)) != 0 {
		goto g
	}
	w = base.I32_trunc_sat_f64_s(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = w
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aS {
		goto b
	}
	e = w - 2440588
	if w <= e {
		goto h
	}
	U = l0 + 152
	g = l0 + 158
	V = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V < aT {
		z = V
		goto d
	}
	h = e + 719162
	if h < e {
		goto i
	}
	W = 146097
	aU = base.I32_div_u_s(h, W)
	X = -1
	aV = base.I32_div_u_s(h^X, W)
	if 0 <= h {
		goto j
	}
	x = aV ^ X
k:
	k = x*-146097 + h
	if 0 <= k {
		goto l
	}
	Y = -1
	aX = base.I32_div_u_s(k^Y, int32(36524))
	l = aX ^ Y
m:
	n = l*-36524 + k
	if 0 <= n {
		goto n
	}
	Z = -1
	aZ = base.I32_div_u_s(n^Z, int32(1461))
	y = aZ ^ Z
o:
	o = y*-1461 + n
	if 0 <= o {
		goto p
	}
	aa = -1
	a1 = base.I32_div_u_s(o^aa, int32(365))
	p = a1 ^ aa
q:
	ab = 4
	ac = base.B2i32(l != ab) & base.B2i32(p != ab)
	if ac != 0 {
		goto r
	}
	ad = 366
s:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ad)
	z = l*100 + x*400 + y<<2 + p + ac
d:
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a2 <= 0 {
		goto t
	}
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < a9 {
		goto b
	}
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+107)) = uint8(ba)
	bb = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bb
b:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+192))
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32, int32, int32))(m, l0, bc, l1)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bf {
		goto a
	}
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+118)) = uint8(am)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	an = int32(uint32(bg)>>3) & 15
	G = r - an
	if G < 0 {
		goto u
	}
	ao = am
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ao + G
	i = 7
	H = base.I32_rem_s(G+i, i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ap = base.I32_rem_s(r-(d+an)+7001, i)
	bh = base.I32_div_s(d+ap-1, i)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	s = bh + base.B2i32(uint32(aq) <= uint32(i-ap))
	if s == 0 {
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+168))
	m.StepsLeft = b - 1
	t = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, l1)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = 0
	if base.B2i32(d < t-5)|base.B2i32(aw < av) == aw {
		goto x
	}
	if 0 < av {
		goto a
	}
	u = j
	v = s
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = 1
	aB = aA - L
	N = 7
	bs = base.I32_div_s(aB, N)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bs + L
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	O = base.I32_rem_s(r-(aA+int32(uint32(bt)>>3)&15)+L, N)
	if O < 0 {
		goto y
	}
	P = O
z:
	aC = 7
	bu = base.I32_div_s(P+aB, aC)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu + base.B2i32(bv <= aC-P)
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bw {
		goto a
	}
	f = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_floor(aI), base.F64_mul(aJ, float64(8.64e+07))))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = f
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = by
	aD = base.I32_div_s(f, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aD
	bz = base.I32_div_s(f, int32(43200000))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bz
	aE = 1000
	aF = base.I32_div_s(f, aE)
	aG = 60
	bA = base.I32_rem_s(aF, aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bA
	bB = base.I32_div_s(f, int32(60000))
	bC = base.I32_rem_s(bB, aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f - aF*aE
	bD = base.I32_rem_s(base.I32_extend16_s(aD), int32(12))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bD
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	z = 0
	goto d
j:
	x = aU
	goto k
l:
	aW = base.I32_div_u_s(k, int32(36524))
	l = aW
	goto m
n:
	aY = base.I32_div_u_s(n, int32(1461))
	y = aY
	goto o
p:
	a0 = base.I32_div_u_s(o, int32(365))
	p = a0
	goto q
r:
	ad = p*65171 + o + 1
	goto s
t:
	if e+719162 < e {
		goto A
	}
	A = 0
	ae = base.I32_rem_s(e+719163, int32(7))
	if ae < A {
		goto B
	}
	af = 1
C:
	a3 = af + ae
	*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(a3)
	B = *(*int32)(unsafe.Add(a, uint32(U)))
	if B&3 != 0 {
		goto D
	}
	a4 = base.I32_rem_s(B, int32(100))
	if a4 != 0 {
		goto E
	}
	q = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	a5 = base.I32_rem_s(B, int32(400))
	if a5 != 0 {
		goto F
	}
	ai = q
	aj = base.B2i32(60 < q)
G:
	C = ai
	D = aj
	E = 12
	F = 1
f:
	if D != 0 {
		goto H
	}
	ak = 0
I:
	al = base.I32_div_s((ak+C)*12-6, int32(367))
	*(*uint8)(unsafe.Add(a, uint32(l0+156))) = uint8(al)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(E<<1+al<<24>>23)+uint32(_consts[75]))))
	a8 = a6 - a7
	*(*uint8)(unsafe.Add(a, uint32(l0+157))) = uint8(a8)
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto e
B:
	af = 8
	goto C
D:
	ag = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	C = ag
	D = base.B2i32(59 < ag)
	E = A
	F = 2
	goto f
E:
	ah = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	ai = ah
	aj = base.B2i32(60 < ah)
	goto G
F:
	C = q
	D = base.B2i32(59 < q)
	E = A
	F = 2
	goto f
H:
	ak = F
	goto I
u:
	ao = 8
	goto v
w:
	ar = j - 1
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+168))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32) int32)(m, l0, ar, l1)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bl {
		goto a
	}
	as = d + bk
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	at = 7
	I = base.I32_rem_s(r-(as+int32(uint32(bm)>>3)&15)+1, at)
	if I < 0 {
		goto J
	}
	J = I
K:
	au = 7
	bn = base.I32_div_s(as+J-1, au)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	u = ar
	v = bn + base.B2i32(bo <= au-J)
	goto c
J:
	J = I + at
	goto K
x:
	ax = 7
	K = base.I32_rem_s(H-d+t, ax)
	if K < 0 {
		goto L
	}
	ay = K
M:
	if uint32(6-ay) < uint32(aq) {
		u = j
		v = s
		goto c
	}
	br = base.B2i32(t < d-H+7)
	if t < d-H+7 {
		goto N
	}
	az = s
O:
	u = j + br
	v = az
	goto c
L:
	ay = K + ax
	goto M
N:
	az = 1
	goto O
y:
	P = O + N
	goto z
}
func Fn9583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bu, c, bv, bw, bx, by, L, bz, au, av, aw, s, t, ax, ay int32
	var l, az, N, bA, bB, u, bC, O, bD, bE, n, g, aA, P, aB, bF int32
	var aC, bG, bH, aD, Q, aE, R, S, T, v, aF, U, V, bI, bJ, d int32
	var bK, bL, bM, bN, bO, j, bP, bQ, w, W, aG, x, y, aH, aI, bR int32
	var aJ, X, aK, bS, Y, e, Z, bT, bU, aL, aM, bV, aN, bW, bX, bY int32
	var bZ, aO, b0, k, b1, b2, b3, aP, aQ, aR, aS, z, aT, aa, ab, aU int32
	var ac, b4, b5, aV, ad, aW, ae, af, aX, b6, ag, ah, ai, A, aj, b7 int32
	var b8, aY, aZ, ak, al, am, an, a0, ao, a1, b9, a2, ca, cb, a3, o int32
	var cc, cd, B, ap, f, h, ce, C, p, a4, cf, D, a5, cg, ch, a6 int32
	var ci, a7, a8, aq, E, cj, a9, ba, bb, bc, bd, F, G, be, H, ck int32
	var bf, I, cl, bg, ar, bh, cm, cn, bi, bj, bk, co, cp, cq, cr, cs int32
	var bl, ct, cu, i, J, K, cv, cw, cx, bm, bn, bo, cy, q, cz, cA int32
	var bp, cB, as, bq, cC, br, bs int32
	var cD, at, bt int64
	_, _ = bT, b0
	r = 0
	bu = m.G0
	c = bu - 144
	m.G0 = c
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+44))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32, int32, int32))(m, c+120, l2, l4)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r < bx {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if by < L+bz {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = -1
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = av
	if L <= au {
		goto a
	}
	aw = L
	s = r
	t = r
	ax = r
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if ay != 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+124))
	O = *(*int32)(unsafe.Add(a, uint32(bC+t)))
	if 0 <= O {
		goto p
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	n = u
	g = bE + O&2147483647
f:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if aA != 0 {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+t)))
	aD = bH
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aD
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if base.B2i32(Q == 0)|base.B2i32(Q != aE) != 0 {
		U = Q
		V = aE
		goto h
	}
	R = g + 1
	S = 8478558
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if v == 0 {
		U = v
		V = T
		goto h
	}
	aF = 1
	if v == T {
		R = R + aF
		S = S + aF
		goto s
	}
	U = v
	V = T
h:
	if U-V != 0 {
		goto t
	}
	as = aw
u:
	bq = ax + 1
	if bq < as {
		aw = as
		s = s + 2
		t = t + 4
		ax = bq
		goto n
	}
a:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if bs == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = c + 144
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	goto e
v:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if cC == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l)+20))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(ay+s))))
	if !(N < az) {
		bB = *(*int32)(unsafe.Add(a, uint32(l)+12))
		n = l
		g = bB + N - az
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = l
	g = bA + N
	goto f
p:
	bD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = u
	g = bD + O
	goto f
q:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(aA+s))))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if aB <= P {
		goto w
	}
	aC = P
x:
	aD = aC | 1610612736
	goto r
w:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+28))
	aC = bF + (P - aB)
	goto x
t:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(bI+bJ<<2))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bK = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cD = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c))) = cD
	bN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bN {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 0 < bO {
		goto y
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if j != bP {
		goto z
	}
	if j != 0 {
		goto A
	}
	w = 1024
B:
	if 536870911 < uint32(w) {
		goto C
	}
	W = w << 3
D:
	if W == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aG = Fn1061(m, W)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto F
	}
	x = aG
G:
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j <= 0 {
		goto i
	}
	aH = j << 3
	if aH == 0 {
		goto i
	}
	base.MemoryCopy(m, x, y, aH)
i:
	aI = 0
	if base.B2i32(y == aI)|base.B2i32(y == 25542640) == aI {
		goto H
	}
	aJ = j
I:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	X = aJ
	aK = x
J:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bS {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	bt = int64(uint64(at) >> 32)
	Y = base.I32_wrap_i64(bt)
	if 65536 <= Y {
		goto K
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if Y < 256 {
		goto L
	}
	m.StepsLeft = b - 1
	bT = Fn8439(m, e, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(at)>>40))), l4)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aL = Z ^ -1
	aM = bU
M:
	m.StepsLeft = b - 1
	bV = Fn8438(m, e, aM+2, 0, l4)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto N
	}
O:
	aO = aK + X<<3
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bL + bM
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	m.StepsLeft = b - 1
	b0 = Fn8440(m, e, base.I32_wrap_i64(at), Y, l4)
	a = m.M
	b = m.StepsLeft
b:
	k = c + 72
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
	m.StepsLeft = b - 1
	m.T0[b2].(func(*base.Module, int32, int32, int32))(m, k, l2, l4)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b3 {
		goto a
	}
	aP = 8424571
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if aR != 0 {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aX <= 0 {
		goto Q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ah = aX
	ai = aQ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(uint32(ah+ai) >> 1)
	aj = *(*int32)(unsafe.Add(a, uint32(b6+A<<2)))
	if 0 <= aj {
		goto S
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aY = b8 + aj&2147483647
T:
	m.StepsLeft = b - 1
	aZ = Fn1015(m, aP, aY)
	a = m.M
	b = m.StepsLeft
	if aZ < 0 {
		goto U
	}
	if aZ == 0 {
		am = A
		an = ag
		goto j
	}
	ak = ah
	al = A + 1
V:
	if al < ak {
		ah = ak
		ai = al
		goto R
	}
	o = 0
c:
	if o == 0 {
		goto W
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	m.StepsLeft = b - 1
	B = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+68, l4)
	a = m.M
	b = m.StepsLeft
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 21
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(ap)
	f = c + 12
	h = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ce = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ap < ce {
		goto g
	}
	C = B
	p = h
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p < 0 {
		goto Y
	}
	if p == 0 {
		goto k
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	D = cf
	a5 = p - 1
Z:
	if uint32(D&65535) <= 127 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 26
ac:
	cp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cp {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = -1
	cq = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	bl = Fn8532(m, c+104, cr, cs)
	a = m.M
	b = m.StepsLeft
	if bl <= 1 {
		goto ad
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(c)+112))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	K = int32(uint32(J) >> 1)
	if uint32(J) <= 161 {
		q = K - 16
		goto d
	}
	if uint32(J) <= 215 {
		goto ae
	}
	if uint32(J) <= 251 {
		goto af
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if K == 126 {
		q = bm | (bn<<8 | bo<<16)
		goto d
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	q = cy | (bn<<16 | bo<<24 | bm<<8)
d:
	*(*int32)(unsafe.Add(a, uint32(ct+cu<<2))) = q
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cz + 1
ag:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if cA == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
l:
	if bl < 2 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+136))
	as = cB
	goto u
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 30
	goto b
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = j
	aK = bQ
	goto J
A:
	w = j << 2
	goto B
C:
	W = -1
	goto D
E:
	x = 25542640
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = bR
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	goto b
L:
	aL = Z
	aM = Z
	goto M
N:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aN + 1
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(aN+bW))) = uint8(bt)
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bX+bY))) = uint8(bZ)
	goto O
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a0 != 0 {
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+am<<2)))
	a3 = cb
ai:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = a3
	o = 1
	goto c
P:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aS <= 0 {
		goto aj
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aa = aS
	ab = aQ
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aa + ab
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aR+aU&-2))))
	if ac < aT {
		goto al
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aV = b5 + ac + (0 - aT)
am:
	ad = int32(uint32(aU) >> 1)
	m.StepsLeft = b - 1
	aW = Fn1015(m, aP, aV)
	a = m.M
	b = m.StepsLeft
	if aW < 0 {
		goto an
	}
	if aW == 0 {
		am = ad
		an = z
		goto j
	}
	ae = aa
	af = ad + 1
ao:
	if af < ae {
		aa = ae
		ab = af
		goto ak
	}
	o = 0
	goto c
aj:
	o = 0
	goto c
al:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aV = b4 + ac
	goto am
an:
	ae = ad
	af = ab
	goto ao
Q:
	o = 0
	goto c
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aY = b7 + aj
	goto T
U:
	ak = A
	al = ai
	goto V
ah:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(a0+am<<1))))
	a1 = *(*int32)(unsafe.Add(a, uint32(an)+32))
	if a1 <= ao {
		goto ap
	}
	a2 = ao
aq:
	a3 = a2 | 1610612736
	goto ai
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+28))
	a2 = b9 + (ao - a1)
	goto aq
W:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto a
g:
	goto ac
k:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+52))
	a6 = 0
	m.StepsLeft = b - 1
	ci = Fn8438(m, f, h+ch+1, a6, l4)
	a = m.M
	b = m.StepsLeft
	if ci == a6 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < h {
		goto ar
	}
	bi = a8
	bj = a7
as:
	bk = h + bj
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bk
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(bk+bi))) = uint8(co)
	goto g
Y:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if a4 != 0 {
		D = a4
		a5 = p
		goto Z
	}
	goto k
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(cg)>>(uint(D)%32))&1 != 0 {
		C = C + 2
		p = a5
		goto X
	}
	goto ab
ar:
	aq = a8 + a7
	if h&1 != 0 {
		goto at
	}
	bb = B
	bc = aq
	bd = h
au:
	if h != 1 {
		goto av
	}
aw:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = cn
	bj = cm
	goto as
at:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if uint32(E) <= 127 {
		goto ax
	}
ay:
	a9 = 0
az:
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(a9)
	ba = 1
	bb = B + 2
	bc = aq + ba
	bd = h - ba
	goto au
ax:
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(cj)>>(uint(E)%32))&1 != 0 {
		a9 = E
		goto az
	}
	goto ay
av:
	F = bb
	G = bc
	be = bd + 2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32(H) <= 127 {
		goto aB
	}
aC:
	bf = 0
aD:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(bf)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(F+2))))
	if uint32(I) <= 127 {
		goto aE
	}
aF:
	bg = 0
aG:
	*(*uint8)(unsafe.Add(a, uint32(G+1))) = uint8(bg)
	ar = 2
	bh = be - ar
	if ar < bh {
		F = F + 4
		G = G + ar
		be = bh
		goto aA
	}
	goto aw
aB:
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(ck)>>(uint(H)%32))&1 != 0 {
		bf = H
		goto aD
	}
	goto aC
aE:
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(cl)>>(uint(I)%32))&1 != 0 {
		bg = I
		goto aG
	}
	goto aF
ad:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto ag
ae:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	q = cv | K<<8 - 20736
	goto d
af:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	q = cw | (K<<16 | cx<<8) - 7077888
	goto d
}
func Fn9628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, p, c, ar, as, at, L, N, h, O, j, P, x, au, av, q int32
	var aw, y, ax, ay, k, r, Q, z, R, az, S, aA, aB, T, aC, g int32
	var aD, U, aE, aF, aG, V, W, s, X, i, Y, l, Z, A, aH, aI int32
	var t, aJ, B, aK, aL, n, d, aa, C, ab, aM, ac, aN, aO, ad, aP int32
	var f, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, e, ae, a8, a9, ba, bb, af, bc, u, ag, D, E, bd int32
	var ah, ai, o, F, be, v, aj, ak, al, w, bf, G, H, am, an, bg int32
	var ao, bh, I, bi, bj, ap, bk, bl, J, aq int32
	K = 0
	p = m.G0
	c = p + -64
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+44))
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module, int32, int32, int32))(m, p+-24, l2, l4)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(l4)))
	if K < at {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if L <= 0 {
		goto c
	}
	N = L
	h = K
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if O != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = *(*int32)(unsafe.Add(a, uint32(aw+h<<2)))
	if 0 <= y {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k = q
	r = ay + y&2147483647
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Q != 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+h<<2)))
	T = aB
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = T
	m.StepsLeft = b - 1
	aC = Fn1018(m, r)
	a = m.M
	b = m.StepsLeft
	g = base.I32_extend8_s(aC - 1)
	if g <= 19 {
		goto m
	}
	J = N
n:
	aq = h + 1
	if aq < J {
		N = J
		h = aq
		goto h
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
i:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(j)+20))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(O+h<<1))))
	if !(x < P) {
		av = *(*int32)(unsafe.Add(a, uint32(j)+12))
		k = j
		r = av + x - P
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = j
	r = au + x
	goto d
j:
	ax = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k = q
	r = ax + y
	goto d
k:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(Q+h<<1))))
	R = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if R <= z {
		goto o
	}
	S = z
p:
	T = S | 1610612736
	goto l
o:
	az = *(*int32)(unsafe.Add(a, uint32(k)+28))
	S = az + (z - R)
	goto p
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aD+g+676))))
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32, int32, int32))(m, p+-48, l2, l4)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aG {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < V {
		goto q
	}
	an = U
r:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = bg + g + 676
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bh == 0 {
		goto s
	}
t:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	J = bl
	goto n
q:
	W = g ^ -1
	s = U
	X = V
	i = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Y != 0 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(aJ+i<<2)))
	if 0 <= B {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	n = t
	d = aL + B&2147483647
e:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa != 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+i<<2)))
	ad = aO
y:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ad
	aP = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aP {
		goto c
	}
	f = d + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aQ - 48 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	case 13:
		goto B
	case 54:
		goto C
	case 61:
		goto D
	case 63:
		goto E
	case 68:
		goto F
	case 74:
		goto G
	}
a:
	e = -1
b:
	if e < 0 {
		goto H
	}
	ae = (e + g<<3) << 2
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae+a8+4)))
	if a9 == 0 {
		goto I
	}
	G = s
	H = X
J:
	am = i + 1
	if am < H {
		s = G
		X = H
		i = am
		goto u
	}
	an = G
	goto r
v:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+20))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(Y+i<<1))))
	if !(A < Z) {
		aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
		n = l
		d = aI + A - Z
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = l
	d = aH + A
	goto e
w:
	aK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n = t
	d = aK + B
	goto e
x:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(aa+i<<1))))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if ab <= C {
		goto K
	}
	ac = C
L:
	ad = ac | 1610612736
	goto y
K:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ac = aM + (C - ab)
	goto L
A:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a7 != 0 {
		goto a
	}
	e = 7
	goto b
z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a6 != 0 {
		goto a
	}
	e = 6
	goto b
B:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch a3 - 48 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		goto a
	}
G:
	m.StepsLeft = b - 1
	a2 = Fn1015(m, f, 8468815)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto a
	}
	e = 0
	goto b
F:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aZ != 119 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if a0 != 111 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if a1 != 0 {
		goto a
	}
	e = 2
	goto b
E:
	m.StepsLeft = b - 1
	aV = Fn1015(m, f, 8461303)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto O
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aW != 110 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aX != 101 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aY != 0 {
		goto a
	}
	e = 1
	goto b
D:
	m.StepsLeft = b - 1
	aU = Fn1015(m, f, 8396718)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto a
	}
	e = 4
	goto b
C:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aR != 101 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aS != 119 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aT != 0 {
		goto a
	}
	e = 3
	goto b
O:
	e = 5
	goto b
N:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if a5 != 0 {
		goto a
	}
	e = 7
	goto b
M:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if a4 != 0 {
		goto a
	}
	e = 6
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
I:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	m.StepsLeft = b - 1
	af = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, l2, p+-52, l4)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bc {
		goto c
	}
	u = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[78]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(u+af))))
	if D == 0 {
		goto Q
	}
	if ag == D {
		u = u + 2
		goto P
	}
Q:
	if ag == D {
		goto R
	}
	E = af
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bd+ae+4))) = E
	if s&255 != 0 {
		w = s
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah <= 0 {
		goto T
	}
	ai = ah
	o = 0
	F = E
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if be == 48 {
		goto V
	}
	if o <= 0 {
		v = o
		goto g
	}
	w = o + W
f:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = w
	H = bf
	goto J
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	E = 25884694
	goto S
T:
	w = 0
	goto f
W:
	ak = 0
	if ak < v {
		goto X
	}
	al = ak
Y:
	w = al
	goto f
g:
	aj = ai - 1
	if aj != 0 {
		ai = aj
		o = v
		F = F + 2
		goto U
	}
	goto W
V:
	v = o + 1
	goto g
X:
	al = v + W
	goto Y
s:
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(an)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = int32(*(*int8)(unsafe.Add(a, uint32(I)+697)))
	if bi < g {
		goto Z
	}
	ap = I
aa:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(ap)+698)) = uint8(bk)
	goto t
Z:
	*(*uint8)(unsafe.Add(a, uint32(I)+697)) = uint8(g)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = bj
	goto aa
}
func Fn9834(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, P, Q, c, h, R, S, i, T, j, U, k, V, W, X int32
	var l, Y, n, Z, o, aa, ab, ac, p, ad, q, ae, r, af, ag, ah int32
	var s, ai, t, aj, u, v, ak, al, w, am, x, an, y, z, f, ao int32
	var ap, A, aq, B, ar, C, as, at, au, D, av, E, aw, F, ax, ay int32
	var az, G, aA, H, aB, I, aC, aD, aE, J, aF, K, aG, L, N, aH int32
	var d, O int64
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(e)))
		Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
		m.StepsLeft = b - 1
		m.T0[Q].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c)
	d = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if R&4 == c {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		i = S - 4
		T = *(*int32)(unsafe.Add(a, uint32(i)))
		j = T - 1
		*(*int32)(unsafe.Add(a, uint32(i))) = j
		if j != 0 {
		} else {
			U = *(*int32)(unsafe.Add(a, uint32(l0)+124))
			k = U - 4
			if k == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, k)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+176)))
	if W&4 == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l0)+188))
		l = X - 4
		Y = *(*int32)(unsafe.Add(a, uint32(l)))
		n = Y - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+188))
			o = Z - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+176)) = uint16(aa)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if ab&4 == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+252))
		p = ac - 4
		ad = *(*int32)(unsafe.Add(a, uint32(p)))
		q = ad - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			ae = *(*int32)(unsafe.Add(a, uint32(l0)+252))
			r = ae - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if ag&4 == 0 {
	} else {
		ah = *(*int32)(unsafe.Add(a, uint32(l0)+316))
		s = ah - 4
		ai = *(*int32)(unsafe.Add(a, uint32(s)))
		t = ai - 1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		if t != 0 {
		} else {
			aj = *(*int32)(unsafe.Add(a, uint32(l0)+316))
			u = aj - 4
			if u == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+304)) = uint16(v)
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(l0)+312)) = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+376)))
	if ak&4 == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(l0)+388))
		w = al - 4
		am = *(*int32)(unsafe.Add(a, uint32(w)))
		x = am - 1
		*(*int32)(unsafe.Add(a, uint32(w))) = x
		if x != 0 {
		} else {
			an = *(*int32)(unsafe.Add(a, uint32(l0)+388))
			y = an - 4
			if y == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, y)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+376)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 2
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+448)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(l0)+440)) = uint8(z)
	*(*uint16)(unsafe.Add(a, uint32(l0)+436)) = uint16(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+384)) = 0
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+460)))
	if ao&4 == f {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(l0)+472))
		A = ap - 4
		aq = *(*int32)(unsafe.Add(a, uint32(A)))
		B = aq - 1
		*(*int32)(unsafe.Add(a, uint32(A))) = B
		if B != 0 {
		} else {
			ar = *(*int32)(unsafe.Add(a, uint32(l0)+472))
			C = ar - 4
			if C == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, C)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+460)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(l0)+468)) = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+524)))
	if at&4 == 0 {
	} else {
		au = *(*int32)(unsafe.Add(a, uint32(l0)+536))
		D = au - 4
		av = *(*int32)(unsafe.Add(a, uint32(D)))
		E = av - 1
		*(*int32)(unsafe.Add(a, uint32(D))) = E
		if E != 0 {
		} else {
			aw = *(*int32)(unsafe.Add(a, uint32(l0)+536))
			F = aw - 4
			if F == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, F)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+524)) = uint16(ax)
	*(*int64)(unsafe.Add(a, uint32(l0)+532)) = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+588)))
	if ay&4 == 0 {
	} else {
		az = *(*int32)(unsafe.Add(a, uint32(l0)+600))
		G = az - 4
		aA = *(*int32)(unsafe.Add(a, uint32(G)))
		H = aA - 1
		*(*int32)(unsafe.Add(a, uint32(G))) = H
		if H != 0 {
		} else {
			aB = *(*int32)(unsafe.Add(a, uint32(l0)+600))
			I = aB - 4
			if I == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, I)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+588)) = uint16(aC)
	*(*int64)(unsafe.Add(a, uint32(l0)+596)) = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+652)))
	if aD&4 == 0 {
	} else {
		aE = *(*int32)(unsafe.Add(a, uint32(l0)+664))
		J = aE - 4
		aF = *(*int32)(unsafe.Add(a, uint32(J)))
		K = aF - 1
		*(*int32)(unsafe.Add(a, uint32(J))) = K
		if K != 0 {
		} else {
			aG = *(*int32)(unsafe.Add(a, uint32(l0)+664))
			L = aG - 4
			if L == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, L)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+652)) = uint16(N)
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+732)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+720)) = uint8(N)
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+712)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+660)) = O
	m.StepsLeft = b
	return
}
func Fn9977(m *base.Module, l0 int32, l1 int32, l2 float64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, d, aj, e, s, ak, t, al, u, n, v, C, D, E, am int32
	var F, G, H, I, J, w, K, L, N, O, an, P, x, Q, R, ao int32
	var y, S, ap, T, h, j, z, aq, U, V, ar, W, X, as, Y, at int32
	var au, av, aw, ax, ay, o, az, aA, Z, aa, aB, aC, aD int32
	var c, ab, ac, ad, ae, p, aE, af float64
	var q, k, ag, i, f, A, aF, ah, ai, B, aG, r int64
	_, _ = al, aD
	l = m.G0
	g = l + -64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 25893404
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25893372
	d = l + -56
	aj = m.G0
	e = aj - 48
	m.G0 = e
	c = base.F64_abs(l2)
	ab = base.F64_floor(c)
	if base.F64_eq(c, ab) != 0 {
		goto g
	}
	ac = base.F64_mul(c, float64(10))
	if base.F64_eq(ac, base.F64_floor(ac)) != 0 {
		h = 1
		goto b
	}
	ad = base.F64_mul(c, float64(100))
	if base.F64_eq(ad, base.F64_floor(ad)) != 0 {
		h = 2
		goto b
	}
	ae = base.F64_mul(c, float64(1000))
	if base.F64_eq(ae, base.F64_floor(ae)) != 0 {
		h = 3
		goto b
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+38)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = q
	*(*float64)(unsafe.Add(a, uint32(e))) = c
	s = 16
	ak = m.G0
	t = ak - s
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = e
	m.StepsLeft = b - 1
	al = Fn996(m, e+s, 30, 8521418, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + s
	u = e + 34
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = u + 1
	v = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	C = v & 255
	if base.B2i32(C == 32)|base.B2i32(4294967290 < uint32(v-14)) != 0 {
		u = n
		goto h
	}
	D = 1
	switch C - 43 {
	case 0:
		E = D
		goto d
	default:
	case 2:
		goto i
	}
	F = n - 1
	G = v
	H = D
j:
	I = 0
	J = G - 48
	if uint32(J) <= 9 {
		goto k
	}
	x = I
l:
	if H != 0 {
		goto m
	}
	Q = x
n:
	R = 15
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	if ao == 48 {
		goto o
	}
	T = R
p:
	h = T - Q
b:
	k = base.I64_reinterpret_f64(c)
	if base.F64_eq(l2, math.Float64frombits(uint64(0x7ff0000000000000)))|base.F64_eq(l2, base.F64_floor(l2))|(base.B2i32(h == 0)|base.B2i32(9218868437227405312 < uint64(k))) != 0 {
		j = h
		i = k
		f = 0
		goto a
	}
	p = base.F64_sub(c, ab)
	switch h - 1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	m.StepsLeft = b - 1
	aE = Fn1579(m, float64(10), base.F64_convert_i32_s(h))
	a = m.M
	b = m.StepsLeft
	af = base.F64_floor(base.F64_add(base.F64_mul(p, aE), float64(0.5)))
	if base.F64_ge(af, float64(9.223372036854776e+18)) != 0 {
		goto t
	}
	ag = base.I64_trunc_sat_f64_s(af)
u:
	j = h
	i = k
	f = ag
a:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = c
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	*(*uint8)(unsafe.Add(a, uint32(d)+54)) = uint8(base.B2i32(9218868437227405312 < uint64(i)))
	aq = base.F64_lt(l2, float64(0))
	*(*uint8)(unsafe.Add(a, uint32(d)+53)) = uint8(aq)
	U = base.F64_eq(c, math.Float64frombits(uint64(0x7ff0000000000000)))
	*(*uint8)(unsafe.Add(a, uint32(d)+55)) = uint8(U)
	if base.B2i32(U|base.F64_gt(c, float64(9.223372036854776e+18)) == z)&base.B2i32(uint64(i) < 9218868437227405313) == z {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_trunc_sat_f64_s(c)
	ar = base.F64_eq(c, base.F64_trunc(c))
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(ar)
	if f == 0 {
		goto w
	}
	aF = base.I64_rem_s(f, int64(10))
	if aF != 0 {
		r = f
		goto c
	}
	ah = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 10
	B = base.I64_div_s(ah, ai)
	aG = base.I64_rem_s(B, ai)
	if aG == 0 {
		ah = B
		goto x
	}
	r = B
c:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
	m.G0 = e + 48
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if W == 0 {
		goto y
	}
	Y = l + -56
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto e
	}
	o = W
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+72))
	m.StepsLeft = b - 1
	aA = Fn9976(m, az, l+-56)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if Z != 0 {
		o = Z
		goto z
	}
e:
	aa = 25893106
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	aB = 168
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aa
f:
	m.G0 = g - -64
	m.StepsLeft = b
	return
g:
	j = 0
	i = base.I64_reinterpret_f64(c)
	f = 0
	goto a
d:
	am = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	F = n
	G = am
	H = E
	goto j
i:
	E = 0
	goto d
k:
	w = F + 1
	K = J
	L = I
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 10
	O = L*N - K
	an = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	P = an - 48
	if uint32(P) < uint32(N) {
		w = w + 1
		K = P
		L = O
		goto B
	}
	x = O
	goto l
m:
	Q = 0 - x
	goto n
o:
	y = R
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = y - 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(y+(e+16)))))
	if ap == 48 {
		y = S
		goto C
	}
	T = S
	goto p
s:
	j = 3
	i = k
	f = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(p, float64(1000)), float64(0.5)))
	goto a
r:
	j = 2
	i = k
	f = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(p, float64(100)), float64(0.5)))
	goto a
q:
	j = 1
	i = k
	f = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(p, float64(10)), float64(0.5)))
	goto a
t:
	ag = 9223372036854775807
	goto u
v:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(V)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	r = A
	goto c
w:
	r = 0
	goto c
y:
	X = 25893088
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X
	as = 264
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 9
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	goto f
A:
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	m.StepsLeft = b - 1
	aD = Fn8750(m, l0, o+4, 0)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn9982(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, F, ae, af, ag, ah, g, c, G, H, k, e, h, ai, l, I int32
	var J, q, K, n, x, r, L, aj, ak, N, s, O, o, d, P, p int32
	var Q, t, R, i, S, y, z, al, am, A, B, an, f, C, D, T int32
	var ao, U, E, j, V, ap, u, aq, W, ar, as, X, at, Y, v, Z int32
	var au, av, aw, aa, ax, ay, az, aA, ab, ac, aB, ad int32
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893128
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	if w < F {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ah != 0 {
		goto i
	}
j:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aA
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ab == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aB = Fn9982(m, ac, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aB
	m.StepsLeft = b
	return l0
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	m.StepsLeft = b
	return l0
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 30064771072
	m.StepsLeft = b
	return l0
c:
	m.StepsLeft = b
	return l0
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857492
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ad != 25542640 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	if c != 25542640 {
		goto p
	}
q:
	goto c
i:
	g = l0 + 32
	m.StepsLeft = b - 1
	c = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857492
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	m.StepsLeft = b - 1
	H = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	if H == G {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(0 <= e)&base.B2i32(e <= h) != 0 {
		o = h
		d = e
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < ai {
		goto a
	}
	if e < 0 {
		goto d
	}
	if e <= h {
		o = h
		d = e
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = 0
	if base.B2i32(l <= I)|base.B2i32(e <= l) == I {
		goto r
	}
	if 1073741823 < h {
		goto d
	}
	J = h << 1
	if e < J {
		goto s
	}
	q = e
t:
	if q < l {
		goto u
	}
	K = l
v:
	if 0 < l {
		goto w
	}
	n = q
x:
	if 536870911 < n {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = n << 2
	L = 25542640
	if x == L {
		goto y
	}
	if r == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	ak = Fn1064(m, x, r)
	a = m.M
	b = m.StepsLeft
	N = ak
A:
	s = N
g:
	if s == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if O < 0 {
		goto a
	}
	o = n
	d = O
f:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d <= P {
		goto e
	}
	if o < d {
		goto C
	}
	f = P
D:
	if d <= f {
		goto e
	}
	C = (d - f) & 3
	if C != 0 {
		goto E
	}
	E = f
F:
	if 4294967292 < uint32(f-d) {
		goto e
	}
	j = E << 2
	V = d - E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(ap+j))) = u
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(aq+j+W))) = u
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ar+j+8))) = u
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(as+j+12))) = u
	X = V - W
	if X != 0 {
		j = j + 16
		V = X
		goto G
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
b:
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if at <= 0 {
		goto a
	}
	Y = 0
	v = Y
	Z = Y
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av+v)))
	*(*int32)(unsafe.Add(a, uint32(au+v))) = aw
	aa = Z + 1
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aa < ax {
		v = v + 4
		Z = aa
		goto H
	}
a:
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = 15
	goto a
s:
	q = J
	goto t
u:
	K = q
	goto v
w:
	n = K
	goto x
y:
	if r == 0 {
		N = L
		goto A
	}
	m.StepsLeft = b - 1
	aj = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	s = aj
	goto g
z:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	s = 25542640
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto a
C:
	if 1073741823 < o {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(0 < p)&base.B2i32(p < d) != 0 {
		goto b
	}
	Q = o << 1
	if d < Q {
		goto I
	}
	t = d
J:
	if t < p {
		goto K
	}
	R = p
L:
	if 0 < p {
		goto M
	}
	i = t
N:
	if 536870911 < i {
		goto b
	}
	S = i << 2
	y = 25542640
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z == y {
		goto O
	}
	if i == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	am = Fn1064(m, z, S)
	a = m.M
	b = m.StepsLeft
	A = am
Q:
	if A == 0 {
		goto b
	}
	B = A
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = an
	goto D
I:
	t = Q
	goto J
K:
	R = t
	goto L
M:
	i = R
	goto N
O:
	if i == 0 {
		B = y
		goto h
	}
	m.StepsLeft = b - 1
	al = Fn1061(m, S)
	a = m.M
	b = m.StepsLeft
	A = al
	goto Q
P:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	B = y
	goto h
E:
	D = f << 2
	T = C
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ao+D))) = 0
	U = T - 1
	if U != 0 {
		D = D + 4
		T = U
		goto R
	}
	E = f + C
	goto F
n:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto q
}
func Fn10209(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a0, V int64
	var c, D, p, a1, a2, a3, W, q, a4, a5, E, a6, a7, X, a8, a9 int32
	var Y, ba, Z, bb, aa, bc, f, ab, bd, ac, r, F, G, ad, be, H int32
	var bf, l, ae, af, bg, bh, bi, bj, ag, g, bk, s, ah, bl, ai, bm int32
	var aj, bn, bo, ak, bp, al, bq, am, br, h, an, bs, ao, t, I, J int32
	var ap, bt, K, bu, n, aq, ar, bv, bw, bx, by, as, i, bz, u, at int32
	var bA, au, bB, av, bC, bD, aw, bE, ax, bF, ay, bG, j, az, bH, aA int32
	var v, L, N, aB, bI, O, bJ, o, aC, aD, bK, bL, bM, bN, aE, k int32
	var bO, w, aF, bP, aG, bQ, aH, bR, bS, aI, bT, aJ, bU, aK, d, P int32
	var x, bV, bW, bX, aL, y, bY, bZ, Q, b0, b1, aM, b2, b3, aN, b4 int32
	var aO, b5, aP, e, R, z, b6, b7, b8, aQ, A, b9, ca, S, cb, cc int32
	var aR, cd, ce, aS, cf, aT, cg, aU, T, B, ch, ci, cj, aV, C, ck int32
	var cl, U, cm, cn, aW, co, cp, aX, cq, aY, cr, aZ int32
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	V = a0 + 6
	if uint64(V) <= 5 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if T != B {
		goto o
	}
	C = T
p:
	if C != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if U != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 25837860
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = aW
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if co&4 == aW {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aX = cp - 4
	cq = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cq - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aZ = cr - 4
	if aZ == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
a:
	if l1 != 25542640 {
		goto u
	}
v:
	m.StepsLeft = b
	return
n:
	switch base.I32_wrap_i64(V) - 1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if e == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+80))
	z = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if R != z {
		goto B
	}
	A = R
C:
	if A != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if S != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25837860
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = aR
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if cd&4 == aR {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aS = ce - 4
	cf = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cf - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aT != 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aU = cg - 4
	if aU == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
b:
	if e == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l1
	m.StepsLeft = b
	return
w:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if d == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+80))
	x = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if P != x {
		goto H
	}
	y = P
I:
	if y != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if Q != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aM
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if b2&4 == aM {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = b3 - 4
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	if aO != 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aP = b5 - 4
	if aP == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
c:
	if d == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l1
	m.StepsLeft = b
	return
x:
	bG = m.G0
	j = bG + -64
	m.G0 = j
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if az == bH {
		goto N
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	o = bJ
d:
	if o != 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = 0
P:
	aD = l0 + 92
	bK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bK != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(aD))) = l1
S:
	m.G0 = j - -64
	m.StepsLeft = b
	return
y:
	br = m.G0
	h = br + -64
	m.G0 = h
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if an == bs {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = bu
e:
	if n != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = 0
V:
	ar = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bv != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(ar))) = l1
Y:
	m.G0 = h - -64
	m.StepsLeft = b
	return
z:
	bc = m.G0
	f = bc + -64
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ab == bd {
		goto Z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	l = bf
f:
	if l != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = 0
ab:
	af = l0 + 84
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	if bg != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(af))) = l1
ae:
	m.G0 = f - -64
	m.StepsLeft = b
	return
A:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+80))
	p = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if D != p {
		goto af
	}
	q = D
ag:
	if q != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if E != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = X
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if a8&4 == X {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = a9 - 4
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = ba - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aa = bb - 4
	if aa == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
g:
	if c == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1
	m.StepsLeft = b
	return
af:
	if p != 0 {
		goto al
	}
	W = D
am:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	q = W
	goto ag
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	W = a3
	goto am
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	goto ak
Z:
	ac = ab + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ac
	r = ac << 2
	F = 25542640
	G = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if G == F {
		goto an
	}
	if r == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	be = Fn1064(m, G, r)
	a = m.M
	b = m.StepsLeft
	H = be
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = H
	l = H
	goto f
an:
	if r == 0 {
		H = F
		goto ap
	}
	m.StepsLeft = b - 1
	ad = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ad
	l = ad
	goto f
ao:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 25542640
	l = F
	goto f
aa:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(l+ae<<2))) = l1
	goto ab
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+168))
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	ag = 0
	m.StepsLeft = b - 1
	g = Fn8750(m, f, bi+4, ag)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if s < ag {
		goto aq
	}
	ah = s >> 5
ar:
	if ah != 0 {
		goto as
	}
	aj = 65535
at:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if s&4 == 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = bo - 4
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bp - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = bq - 4
	if am == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
h:
	if aj != bn {
		goto ae
	}
	goto ad
aq:
	ah = bk
	goto ar
as:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if s&2 != 0 {
		goto au
	}
	ai = bl
av:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	aj = bm
	goto at
au:
	ai = g + 6
	goto av
T:
	ao = an + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ao
	t = ao << 2
	I = 25542640
	J = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if J == I {
		goto aw
	}
	if t == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	bt = Fn1064(m, J, t)
	a = m.M
	b = m.StepsLeft
	K = bt
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = K
	n = K
	goto e
aw:
	if t == 0 {
		K = I
		goto ay
	}
	m.StepsLeft = b - 1
	ap = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ap
	n = ap
	goto e
ax:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 25542640
	n = I
	goto e
U:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(n+aq<<2))) = l1
	goto V
W:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+168))
	by = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	as = 0
	m.StepsLeft = b - 1
	i = Fn8750(m, h, bx+4, as)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if u < as {
		goto az
	}
	at = u >> 5
aA:
	if at != 0 {
		goto aB
	}
	av = 65535
aC:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if u&4 == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aw = bD - 4
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bE - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ay = bF - 4
	if ay == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
i:
	if av != bC {
		goto Y
	}
	goto X
az:
	at = bz
	goto aA
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if u&2 != 0 {
		goto aD
	}
	au = bA
aE:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	av = bB
	goto aC
aD:
	au = i + 6
	goto aE
N:
	aA = az + 10
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aA
	v = aA << 2
	L = 25542640
	N = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if N == L {
		goto aF
	}
	if v == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	bI = Fn1064(m, N, v)
	a = m.M
	b = m.StepsLeft
	O = bI
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = O
	o = O
	goto d
aF:
	if v == 0 {
		O = L
		goto aH
	}
	m.StepsLeft = b - 1
	aB = Fn1061(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aB
	o = aB
	goto d
aG:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 25542640
	o = L
	goto d
O:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(o+aC<<2))) = l1
	goto P
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+168))
	bN = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	aE = 0
	m.StepsLeft = b - 1
	k = Fn8750(m, j, bM+4, aE)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if w < aE {
		goto aI
	}
	aF = w >> 5
aJ:
	if aF != 0 {
		goto aK
	}
	aH = 65535
aL:
	*(*int32)(unsafe.Add(a, uint32(k))) = 25837860
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	if w&4 == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aI = bS - 4
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bT - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aK = bU - 4
	if aK == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
j:
	if aH != bR {
		goto S
	}
	goto R
aI:
	aF = bO
	goto aJ
aK:
	bP = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if w&2 != 0 {
		goto aM
	}
	aG = bP
aN:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	aH = bQ
	goto aL
aM:
	aG = k + 6
	goto aN
H:
	if x != 0 {
		goto aO
	}
	aL = P
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 0
	y = aL
	goto I
aO:
	bV = *(*int32)(unsafe.Add(a, uint32(x)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	m.StepsLeft = b - 1
	m.T0[bW].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(d)+80))
	aL = bX
	goto aP
J:
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	m.StepsLeft = b - 1
	m.T0[bZ].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	m.StepsLeft = b - 1
	m.T0[b1].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	goto M
B:
	if z != 0 {
		goto aQ
	}
	aQ = R
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = 0
	A = aQ
	goto C
aQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aQ = b8
	goto aR
D:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m.StepsLeft = b - 1
	m.T0[ca].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	goto G
o:
	if B != 0 {
		goto aS
	}
	aV = T
aT:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = 0
	C = aV
	goto p
aS:
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	m.StepsLeft = b - 1
	m.T0[ci].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aV = cj
	goto aT
q:
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	m.StepsLeft = b - 1
	m.T0[cl].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	m.StepsLeft = b - 1
	m.T0[cn].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	m.StepsLeft = b - 1
	Fn1062(m, l1)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn10226(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 float64) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, b, X, n, o, Y, p, q, f, j, Z, r, s, t, aa, u int32
	var h, v, w, x, ab, ac, y, z, A, ad, ae, af, B, C, D, E int32
	var F, ag, G, ah, ai, H, aj, I, ak, J, al, am, an, K, ao, L int32
	var ap, N, aq, ar, O, as, P, at, Q, au, R, av, aw, ax, S, ay int32
	var az, aA, T, aB, U, aC, V int32
	var k, l int64
	var i, e, aD, g, d float64
	_ = ab
	W = m.G0
	b = W - 192
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if n < 0 {
		goto e
	}
	o = n >> 5
f:
	if o != 0 {
		goto g
	}
	if l5 == 0 {
		d = l2
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25808856
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	au = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	R = 0
	av = *(*int32)(unsafe.Add(a, uint32(l5)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+40))
	m.StepsLeft = c - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32, float64, float64, int32, int32, int32, int32) int32)(m, l5, l1, b+12, l2, l8, R, l6, l7, b+80)
	a = m.M
	c = m.StepsLeft
	if ax == R {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if S == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = S
	aD = *(*float64)(unsafe.Add(a, uint32(b)+88))
	g = aD
h:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25872580
	m.StepsLeft = c - 1
	Fn9332(m, b+80)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 25837860
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if az&4 == 0 {
		d = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	T = aA - 4
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aB - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		d = g
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	V = aC - 4
	if V == 25542640 {
		d = g
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
	d = g
a:
	m.G0 = b + 192
	m.StepsLeft = c
	return d
e:
	o = X
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 25808856
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	p = 0
	m.StepsLeft = c - 1
	q = Fn10227(m, l0, l1, l3, p, b+76)
	a = m.M
	c = m.StepsLeft
	if p <= q {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	e = float64(0)
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25872580
	m.StepsLeft = c - 1
	Fn9332(m, b+80)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 25837860
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if aq&4 == 0 {
		d = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	O = ar - 4
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	P = as - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		d = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Q = at - 4
	if Q == 25542640 {
		d = e
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
	d = e
	goto a
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = al + f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	i = *(*float64)(unsafe.Add(a, uint32(b)+88))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if am&4 == 0 {
		e = i
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = an - 4
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ao - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		e = i
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = ap - 4
	if N == 25542640 {
		e = i
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
	e = i
	goto b
i:
	f = q
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(r)
	s = b + 12
	t = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j&r != 0 {
		goto m
	}
	u = aa
n:
	if j < 0 {
		goto o
	}
	h = j >> 5
p:
	v = h >> 31 & h
	w = h - v
	if f < w {
		goto q
	}
	x = w
r:
	m.StepsLeft = c - 1
	ab = Fn8759(m, s, t, t, u, v, x)
	a = m.M
	c = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if y < 0 {
		goto s
	}
	z = y >> 5
t:
	if 0 < z {
		goto u
	}
v:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = F
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	G = Fn10227(m, l0, l1, l3, ag+f, b+76)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25837860
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ah&4 == F {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = ai - 4
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aj - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = ak - 4
	if J == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, J)
	a = m.M
	c = m.StepsLeft
c:
	if 0 <= G {
		f = G
		goto l
	}
	goto j
m:
	u = l1 + 6
	goto n
o:
	h = Z
	goto p
q:
	x = f
	goto r
s:
	z = ac
	goto t
u:
	A = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l5)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	m.StepsLeft = c - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, float64, float64, int32, int32, int32, int32) int32)(m, l5, s, b+180, l2, l8, A, l6, l7, b+80)
	a = m.M
	c = m.StepsLeft
	B = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if B == f {
		goto w
	}
	C = A
x:
	if C != 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < D {
		goto y
	}
	E = B
z:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = E
	goto v
w:
	C = af
	goto x
y:
	E = D
	goto z
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = ay
	g = float64(0)
	goto h
}
func Fn10231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, e, ag, ah, A, c, ai, k, j, aj, l, ak, B, C, al, D int32
	var f, am, an, ao, n, E, ap, F, aq, ar, o, as, p, G, at, q int32
	var H, au, I, r, J, K, L, s, g, N, av, t, O, aw, P, u int32
	var v, w, Q, R, S, x, T, y, U, h, ax, V, W, X, d, ay int32
	var i, az, aA, Y, Z, aa, aB, aC, ab, z, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, ac, aM, ad, aN, ae int32
	_, _ = am, an
	af = m.G0
	e = af + -64
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25896760
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ag {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ah)
	A = 0
	m.StepsLeft = b - 1
	c = Fn8750(m, e, l3, A)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if k < A {
		goto i
	}
	j = k >> 5
j:
	if 2 <= j {
		goto k
	}
	if j == 0 {
		goto f
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aK&4 == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = aL - 4
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = aM - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = aN - 4
	if ae == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = e - -64
	m.StepsLeft = b
	return l0
f:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if n < 0 {
		goto m
	}
	E = n >> 5
n:
	if E == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n&2 != 0 {
		goto p
	}
	F = ap
q:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	switch aq - 35 {
	case 0, 13:
		goto r
	default:
	case 2:
		goto s
	case 27:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
	goto a
i:
	j = ai
	goto j
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if k&2 != 0 {
		goto u
	}
	l = aj
v:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	B = 1
	C = j - B
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l+C<<(uint(B)%32)))))
	if ak != al {
		goto l
	}
	D = 1
	f = 0
	m.StepsLeft = b - 1
	am = Fn8759(m, c, C, D, f, f, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	an = Fn8759(m, c, f, D, f, f, f)
	a = m.M
	b = m.StepsLeft
	goto f
u:
	l = l3 + 6
	goto v
m:
	E = ao
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	goto a
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	V = *(*int32)(unsafe.Add(a, uint32(ax)+168))
	if V == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	W = Fn1061(m, 116)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto x
	}
	X = 0
	m.StepsLeft = b - 1
	d = Fn10057(m, W, X, l4)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	if X < ay {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn1061(m, 2436)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	az = Fn9313(m, i, V)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aA <= 0 {
		goto z
	}
A:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if Y == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Z = Fn10058(m, Y)
	a = m.M
	b = m.StepsLeft
	if Z == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
g:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	if i == aa {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aH {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	goto a
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	o = 0
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o < as {
		h = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(ar)+112))
	if p == 0 {
		h = o
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if G != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	h = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	goto a
p:
	F = c + 6
	goto q
D:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if q&2 != 0 {
		goto F
	}
	H = at
G:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = base.I32_extend16_s(q)
	if I < 0 {
		goto H
	}
	r = I >> 5
I:
	J = 1
	K = r << (uint(J) % 32)
	L = q & J
	s = p + 4
	g = G
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if N&1 != 0 {
		goto K
	}
	if L != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t = base.I32_extend16_s(N)
	if t < 0 {
		goto L
	}
	O = t >> 5
M:
	if O != r {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if t&2 != 0 {
		goto N
	}
	P = aw
O:
	u = 0
	if K == u {
		y = u
		goto h
	}
	v = P
	w = H
	Q = K
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if R == S {
		goto Q
	}
	y = R - S
h:
	if y == 0 {
		h = g
		goto c
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if U != 0 {
		s = s + 4
		g = U
		goto J
	}
	goto E
F:
	H = c + 6
	goto G
H:
	r = au
	goto I
K:
	if L == 0 {
		goto e
	}
	h = g
	goto c
L:
	O = av
	goto M
N:
	P = g + 10
	goto O
Q:
	x = 1
	T = Q - x
	if T != 0 {
		v = v + x
		w = w + x
		Q = T
		goto P
	}
	y = u
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto a
d:
	goto B
z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+112))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+744))
	if z != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(ab)+744)) = az
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aF <= 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn10059(m, d, l4)
	a = m.M
	b = m.StepsLeft
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto A
R:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+112))
	m.StepsLeft = b - 1
	Fn9814(m, c, aG+8, 1, l4)
	a = m.M
	b = m.StepsLeft
	goto U
C:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn10703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, au, b, N, av, l, i, O, aw, v, P, Q, R, S, w, T int32
	var ax, ay, U, V, W, az, X, Y, e, aA, aB, Z, aa, aC, aD, aE int32
	var aF, ab, j, aG, x, ac, aH, y, n, ad, z, ae, o, af, f, aI int32
	var ag, A, B, ah, p, aJ, ai, C, aj, aK, D, aL, E, F, k, aM int32
	var d, aN, ak, aO, aP, aQ, al, am, q, aR, an, G, ao, r, ap, aS int32
	var aT, aq, ar, aU, H, aV, aW, aX, aY, aZ, a0, s, a1, a2, as, a3 int32
	var I, g, a4, a5, t, a6, J, at, h int32
	var K, L, a7, a8, a9, ba, bb, bc, bd int64
	u = 0
	au = m.G0
	b = au - 464
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u < N {
		h = u
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < 0 {
		goto i
	}
	i = l >> 5
j:
	if 124 <= i {
		goto k
	}
	O = 1
	if l&O == 0 {
		goto l
	}
	S = O
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
c:
	w = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	T = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T < ax {
		h = T
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if U < 0 {
		goto n
	}
	V = U >> 5
o:
	W = 0
	*(*uint16)(unsafe.Add(a, uint32(V<<1+w))) = uint16(W)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = c - 1
	X = Fn8593(m, az, w)
	a = m.M
	c = m.StepsLeft
	if X == W {
		goto p
	}
	J = X
q:
	if J != 25907828 {
		goto r
	}
	at = 0
s:
	h = at
a:
	m.G0 = b + 464
	m.StepsLeft = c
	return h
i:
	i = av
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	h = u
	goto a
l:
	if i <= 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l&2 != 0 {
		goto t
	}
	v = aw
u:
	P = b + 48
	if v == P {
		goto d
	}
	Q = i << 1
	if Q == 0 {
		goto e
	}
	base.MemoryCopy(m, P, v, Q)
e:
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(b+48+i<<1))) = uint16(R)
	if N != -124 {
		goto c
	}
	S = R
	goto m
d:
	if i < 0 {
		goto c
	}
	goto e
t:
	v = l1 + 6
	goto u
n:
	V = ay
	goto o
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	h = s
	goto a
p:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25908112
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = K
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	e = b + 20
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y < aA {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(aa) <= 31 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = base.I32_extend16_s(aa)
	if ab < 0 {
		goto y
	}
	j = ab >> 5
z:
	if uint32(j-124) <= 4294967165 {
		goto A
	}
	x = b + 320 | 5
	ac = 124
	if base.B2i32(x == 0)|0 != 0 {
		D = 0
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if y < 0 {
		goto B
	}
	n = y >> 5
C:
	ad = 0
	if n <= ad {
		goto D
	}
	z = ad
E:
	ae = n - z
	if j < ae {
		goto F
	}
	o = ae
G:
	af = 0
	if af <= j {
		goto H
	}
	f = af
I:
	if f <= ac {
		goto J
	}
K:
	if f < ac {
		goto L
	}
M:
	D = f
f:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(D+b+325))) = uint8(aL)
g:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = L
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = L
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = E
	F = b + 320
	k = b + 460
	aM = m.G0
	d = aM - 144
	m.G0 = d
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if E < aN {
		goto b
	}
	if F == 0 {
		goto N
	}
	ak = d + 32
	base.MemoryFill(m, ak, int32(0), int32(112))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aO != 0 {
		goto O
	}
	al = Z
P:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25856216
	m.StepsLeft = c - 1
	Fn8853(m, al, d+12, b+16, k)
	a = m.M
	c = m.StepsLeft
Q:
	am = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if am != 0 {
		goto R
	}
S:
	G = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ao = 0
	if base.B2i32(G == ao)|base.B2i32(G == 25542640) == ao {
		goto T
	}
U:
	r = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ap = 0
	if base.B2i32(r == 25542640)|base.B2i32(r == ap)|base.B2i32(r == d+52) == ap {
		goto V
	}
W:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if aS != 19700503 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if aT != 19641227 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, d+32)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = d + 144
	aq = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if aq <= 0 {
		goto X
	}
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aU != 25908490 {
		H = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	H = ar
h:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aV == 25908490 {
		goto Z
	}
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aW == 25908490 {
		goto ab
	}
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX == 25908490 {
		goto ad
	}
ae:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aY == 25908490 {
		goto af
	}
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aZ == 25908490 {
		goto ah
	}
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a0 == 25908490 {
		goto aj
	}
ak:
	s = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s < a1 {
		h = s
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[81]))
	if a2 == 0 {
		goto al
	}
am:
	as = *(*int32)(unsafe.Add(a, _consts[82]))
	if as != 0 {
		goto an
	}
	I = 0
ao:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	a8 = *(*int64)(unsafe.Add(a, uint32(b+28)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b+36)))
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(b+44))))
	if a7|a8|(a9|ba) == 0 {
		goto ap
	}
	m.StepsLeft = c - 1
	g = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		goto v
	}
	a4 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(a4)
	bb = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bd
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = a5
	t = g
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = t
	m.StepsLeft = c - 1
	Fn8594(m, b+320, H, b+8, b+4, 3, l2)
	a = m.M
	c = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a6 {
		h = s
		goto a
	}
	J = t
	goto q
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	H = aB
	goto h
x:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(aC)
	goto g
y:
	j = aF
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(aG)
	goto g
B:
	n = aH
	goto C
D:
	z = n
	goto E
F:
	o = j
	goto G
H:
	f = o
	goto I
J:
	if 0 < f {
		goto ar
	}
as:
	if f < 0 {
		D = o
		goto f
	}
	goto K
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y&2 != 0 {
		goto at
	}
	ag = aI
au:
	A = x
	B = z<<1 + ag
	ah = o + 1
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if uint32(p) <= 127 {
		goto aw
	}
ax:
	ai = 0
ay:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ai)
	C = 1
	aj = ah - C
	if C < aj {
		A = A + C
		B = B + 2
		ah = aj
		goto av
	}
	goto as
at:
	ag = l1 + 6
	goto au
aw:
	aJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8188)+uint32(_consts[77])))
	if int32(uint32(aJ)>>(uint(p)%32))&1 != 0 {
		ai = p
		goto ay
	}
	goto ax
L:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(x+f))) = uint8(aK)
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto b
O:
	m.StepsLeft = c - 1
	aP = Fn8850(m, Z, F, ak, k)
	a = m.M
	c = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < aQ {
		goto Q
	}
	al = aP
	goto P
R:
	q = am
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+64))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = aR - 1
	an = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if an != 0 {
		q = an
		goto az
	}
	goto S
T:
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
	goto U
V:
	m.StepsLeft = c - 1
	Fn1062(m, r)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto ak
al:
	*(*int32)(unsafe.Add(a, _consts[81])) = 1
	m.StepsLeft = c - 1
	Fn10822(m)
	a = m.M
	c = m.StepsLeft
	goto am
an:
	m.StepsLeft = c - 1
	a3 = Fn8593(m, as, l1)
	a = m.M
	c = m.StepsLeft
	I = a3
	goto ao
ap:
	t = 25907828
	goto aq
r:
	at = J
	goto s
}
func Fn10798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aV, c, aW, K, L, k, l, n, aX, aY, N, O, aZ, f, a0 int32
	var o, P, a1, p, Q, R, S, q, T, U, r, g, s, t, V, W int32
	var u, X, Y, Z, aa, ab, ac, a2, ad, ae, a3, af, v, a4, a5, d int32
	var a6, a7, ag, ah, ai, a8, h, i, a9, aj, ak, ba, al, am, bb, an int32
	var bc, ao, w, ap, aq, x, ar, as, bd, y, at, be, z, au, bf, av int32
	var aw, A, ax, bg, ay, az, bh, bi, bj, bk, aA, aB, B, aC, aD, aE int32
	var aF, C, aG, aH, bl, D, aI, bm, E, aJ, F, j, bn, aK, aL, G int32
	var aM, aN, aO, H, aP, aQ, bo, I, aR, bp, J, aS, bq, aT int32
	var aU, br, bs int64
	_ = bk
	e = 0
	aV = m.G0
	c = aV - 128
	m.G0 = c
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < aW {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K <= 0 {
		goto a
	}
	L = c + 96
	k = c + 36
	l = e
	n = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, _consts[83]))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = 2
	O = *(*int32)(unsafe.Add(a, uint32(aY+l<<(uint(N)%32))))
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	f = *(*int32)(unsafe.Add(a, uint32(aX+aZ<<(uint(N)%32))))
	if f != 0 {
		goto l
	}
	o = 0
m:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = a1
	Q = P
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if S != 0 {
		goto o
	}
	q = 8637602
p:
	if o == 0 {
		goto q
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if T == 0 {
		goto r
	}
	U = 1
	r = q + U
	g = f
	s = o - U
	t = T
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(s == V)|(base.B2i32(t != W)|base.B2i32(W == V)) != 0 {
		Z = g
		aa = t
		goto t
	}
	u = 1
	X = g + u
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Y != 0 {
		r = r + u
		g = X
		s = s - u
		t = Y
		goto s
	}
	Z = X
	aa = 0
t:
	ab = Z
	ac = aa
u:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ad = ac - a2
v:
	if ad != 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a3 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if af != 0 {
		goto x
	}
	v = 8637602
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	m.StepsLeft = b - 1
	a4 = Fn1018(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a4
	br = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = br
	a5 = m.G0
	d = a5 - 96
	m.G0 = d
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a6 {
		goto z
	}
	bs = *(*int64)(unsafe.Add(a, uint32(c)))
	a7 = *(*int32)(unsafe.Add(a, _consts[84]))
	if a7 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 1
	m.StepsLeft = b - 1
	Fn9562(m, l3)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[85])) = ah
	if ah <= 0 {
		goto c
	}
B:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	h = 25883410
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d + 45
	m.StepsLeft = b - 1
	Fn9570(m, c+16, d+8, l3)
	a = m.M
	b = m.StepsLeft
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if a9 == i {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aj == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
e:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ak != 25542640 {
		goto C
	}
D:
	m.G0 = d + 96
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ba
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = am
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(bb)
	if al == k {
		goto E
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
f:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao
	w = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if base.B2i32(w == ao)|base.B2i32(w == 25542640) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ap <= 0 {
		goto g
	}
	aq = 0
	x = aq
	ar = ap
	as = aq
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	y = *(*int32)(unsafe.Add(a, uint32(bd+x)))
	at = 0
	if base.B2i32(y == at)|base.B2i32(y == 25542640) == at {
		goto G
	}
	z = ar
H:
	au = as + 1
	if au < z {
		x = x + 4
		ar = z
		as = au
		goto F
	}
g:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if bf == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if av == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
h:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aw <= 0 {
		goto I
	}
	A = 0
	ax = aw
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ay = bg + A
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	bh = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bh * bi
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	bk = Fn9564(m, l0, bj, l3)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aA {
		B = 1
		goto K
	}
	aB = ax - 1
	if aB != 0 {
		A = A + 4
		ax = aB
		goto J
	}
	B = n
K:
	aC = 0
	aD = base.B2i32(aC < aA)
	aE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aE <= aC {
		F = aD
		j = B
		goto i
	}
	aF = 0
	C = aF
	aG = aE
	aH = aF
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+84))
	D = *(*int32)(unsafe.Add(a, uint32(bl+C)))
	aI = 0
	if base.B2i32(D == aI)|base.B2i32(D == 25542640) == aI {
		goto M
	}
	E = aG
N:
	aJ = aH + 1
	if aJ < E {
		C = C + 4
		aG = E
		aH = aJ
		goto L
	}
	F = aD
	j = B
i:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if bn == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aK == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
j:
	if F == 0 {
		goto O
	}
	if j&1 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aM = 0
	if base.B2i32(G == aM)|base.B2i32(G == 25542640) == aM {
		goto P
	}
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < aN {
		goto R
	}
S:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bq == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aT == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	a0 = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	o = a0
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto a
o:
	q = S
	goto p
q:
	ad = 0
	goto v
r:
	ab = f
	ac = 0
	goto u
w:
	ae = Q - 1
	if ae != 0 {
		p = p + 4
		Q = ae
		goto n
	}
	goto b
x:
	v = af
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	h = 25883410
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bs
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ai
	a8 = *(*int32)(unsafe.Add(a, _consts[86]))
	h = a8
	goto d
A:
	ag = *(*int32)(unsafe.Add(a, _consts[85]))
	if ag <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = L
	an = am << 2
	if an == 0 {
		goto f
	}
	base.MemoryCopy(m, L, k, an)
	goto f
G:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = be
	goto H
I:
	F = 0
	j = n
	goto i
M:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(c)+80))
	E = bm
	goto N
O:
	aL = l + 1
	if aL == K {
		goto a
	}
	l = aL
	n = j
	goto k
P:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	aO = 0
	H = aO
	aP = aN
	aQ = aO
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(bo+H)))
	aR = 0
	if base.B2i32(I == aR)|base.B2i32(I == 25542640) == aR {
		goto U
	}
	J = aP
V:
	aS = aQ + 1
	if aS < J {
		H = H + 4
		aP = J
		aQ = aS
		goto T
	}
	goto S
U:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = bp
	goto V
}
func Fn10891(m *base.Module, l0 int64, l1 int64, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var l, d, e, c, n, s, av, G, H, aw, t, o, I, u, v, J int32
	var ax, K, L, N, ay, O, az, P, Q, g, R, h, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, S, i, p, w, aY, T, U, aZ, x, q, V, y int32
	var z, W, a0, X, Y, Z, a1, aa, a2, ab, ac, A, r, a3, ad, ae int32
	var a4, af, B, C, ag, ah, D, E, ai, a5, aj, a6, ak, al, am, an int32
	var f, j, ao, k, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, ap, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, aq, bu, ar int32
	var F, as, at, au, bv int64
	l = 0
	F = 10000000
	as = base.I64_div_u_s(l0, F)
	at = base.I64_rem_u_s(as, F)
	d = base.I32_wrap_i64(at)
	au = l0 - as*F
	e = base.I32_wrap_i64(au)
	if 100000000000000 <= uint64(l0) {
		goto b
	}
	i = base.I32_wrap_i64(l1)
	if base.B2i32(at == 0) == 0 {
		goto c
	}
	if base.B2i32(au == 0) == 0 {
		goto d
	}
	B = l
e:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	ag = B + C
	ah = ag - 1
	if ah <= C {
		ar = ag
		goto f
	}
	D = ah
	E = C
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = i + E
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = D + i
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(a5)
	ak = 1
	al = E + ak
	am = D - ak
	if al < am {
		D = am
		E = al
		goto g
	}
	aq = B
h:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = bu + aq
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	m.StepsLeft = b
	return
a:
	j = 10
	ao = base.I32_div_u_s(e, j)
	k = 48
	a7 = e - ao*j | k
	*(*uint8)(unsafe.Add(a, uint32(an+f+6))) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a9 = base.I32_rem_u_s(ao, j)
	ba = a9 | k
	*(*uint8)(unsafe.Add(a, uint32(f+a8+5))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	bc = base.I32_div_u_s(e, int32(100))
	bd = base.I32_rem_u_s(bc, j)
	be = bd | k
	*(*uint8)(unsafe.Add(a, uint32(f+bb+4))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	bg = base.I32_div_u_s(e, int32(1000))
	ap = 65535
	bh = base.I32_rem_u_s(bg&ap, j)
	bi = bh | k
	*(*uint8)(unsafe.Add(a, uint32(f+bf+3))) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = base.I32_div_u_s(e, int32(10000))
	bl = base.I32_rem_u_s(bk&ap, j)
	bm = bl | k
	*(*uint8)(unsafe.Add(a, uint32(f+bj+2))) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(l2)))
	bo = base.I32_div_u_s(e, int32(100000))
	bp = base.I32_rem_u_s(bo&255, j)
	bq = bp | k
	*(*uint8)(unsafe.Add(a, uint32(f+bn+1))) = uint8(bq)
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	bs = base.I32_div_u_s(e, int32(1000000))
	bt = bs | k
	*(*uint8)(unsafe.Add(a, uint32(f+br))) = uint8(bt)
	aq = 7
	goto h
b:
	bv = base.I64_div_u_s(l0, int64(100000000000000))
	c = base.I32_wrap_i64(l1)
	n = base.I32_wrap_i64(bv)
	s = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = 10
	H = base.I32_div_u_s(n, G)
	aw = n - H*G | 48
	*(*uint8)(unsafe.Add(a, uint32(c+(s+av)))) = uint8(aw)
	t = s + 1
	if 9 < uint32(n) {
		n = H
		s = t
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = o + t
	if o < I-1 {
		goto j
	}
	P = o
k:
	Q = P + t
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	g = 10
	R = base.I32_div_u_s(d, g)
	h = 48
	aA = d - R*g | h
	*(*uint8)(unsafe.Add(a, uint32(c+Q+6))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = base.I32_rem_u_s(R, g)
	aD = aC | h
	*(*uint8)(unsafe.Add(a, uint32(c+aB+5))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = base.I32_div_u_s(d, int32(100))
	aG = base.I32_rem_u_s(aF, g)
	aH = aG | h
	*(*uint8)(unsafe.Add(a, uint32(c+aE+4))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	aJ = base.I32_div_u_s(d, int32(1000))
	aK = base.I32_rem_u_s(aJ, g)
	aL = aK | h
	*(*uint8)(unsafe.Add(a, uint32(c+aI+3))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = base.I32_div_u_s(d, int32(10000))
	aO = base.I32_rem_u_s(aN, g)
	aP = aO | h
	*(*uint8)(unsafe.Add(a, uint32(c+aM+2))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = base.I32_div_u_s(d, int32(100000))
	aS = base.I32_rem_u_s(aR, g)
	aT = aS | h
	*(*uint8)(unsafe.Add(a, uint32(c+aQ+1))) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	aV = base.I32_div_u_s(d, int32(1000000))
	aW = aV | h
	*(*uint8)(unsafe.Add(a, uint32(c+aU))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = aX + 7
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	an = S
	f = c
	goto a
j:
	u = o
	v = I
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = c + u
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = 1
	L = v - K
	N = L + c
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ax)
	O = u + K
	if O < v-2 {
		u = O
		v = L
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = az
	goto k
c:
	p = d
	w = l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = 10
	U = base.I32_div_u_s(p, T)
	aZ = p - U*T | 48
	*(*uint8)(unsafe.Add(a, uint32(i+(w+aY)))) = uint8(aZ)
	x = w + 1
	if 9 < uint32(p) {
		p = U
		w = x
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = x + q
	if q < V-1 {
		goto n
	}
	ab = q
o:
	ac = ab + x
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac
	an = ac
	f = i
	goto a
n:
	y = V
	z = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = i + z
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = 1
	Y = y - X
	Z = Y + i
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(a0)
	aa = z + X
	if aa < y-2 {
		y = Y
		z = aa
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = a2
	goto o
d:
	A = l
	r = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = 10
	ae = base.I32_div_u_s(r, ad)
	a4 = r - ae*ad | 48
	*(*uint8)(unsafe.Add(a, uint32(i+(A+a3)))) = uint8(a4)
	af = A + 1
	if 9 < uint32(r) {
		A = af
		r = ae
		goto q
	}
	B = af
	goto e
}
