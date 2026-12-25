//go:build !arm64 && !amd64

package p97

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p96"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn72(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a7, c, am, an, ao, o, p, C, a8, K, a9, ba, T, U, bb int32
	var bc, ap, D, bd, be, aq, E, bf, q, y, ar, as, V, bg, bh, z int32
	var bi, bj, bk, at, bl, bm, bn, au, F, bo, r, A, av, aw, W, bp int32
	var bq, B, br, bs, bt, ax, bu, bv, bw, ay, G, bx, h, by, bz, bA int32
	var bB, bC, bD, H, az, aA, t, u, bE, bF, g, bG, X, bH, L, bI int32
	var Y, bJ, aB, j, d, k, N, aC, bK, O, bL, aD, bM, I, aE, l int32
	var aF, aG, aH, Z, bN, P, Q, bO, bP, bQ, bR, R, bS, bT, aa, bU int32
	var bV, aI, bW, e, ab, bX, ac, aJ, ad, bY, ae, aK, aL, bZ, af, b0 int32
	var b1, aM, b2, b3, b4, aN, b5, b6, b7, aO, ag, aP, ah, b8, b9, aQ int32
	var ca, cb, cc, cd, ce, ai, aj, ak, cf, aR, cg, aS, ch, ci, cj, ck int32
	var aT, i, f, cl, cm, cn, co, cp, aU, aV, cq, aW, aX, cr, S, cs int32
	var aY, ct, aZ, cu, cv, al, a0, a1, a2, cw, cx, cy, cz, cA, cB int32
	var J, n, s, a3, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, v int64
	var w, a4, cN, a5, a6 int64
	_, _, _, _, _, _, _, _, _, _ = bd, bf, bg, bo, bp, bx, b8, b9, cs, cL
	x = 0
	J = 0
	a7 = m.G0
	c = a7 - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	am = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	an = l0
	ao = am
	o = x
	p = x
	n = J
	s = J
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ao) <= uint32(an) {
		goto c
	}
	C = c + 48
	a8 = m.G0
	K = a8 - 16
	m.G0 = K
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(ba) <= uint32(a9) {
		U = 0
		goto d
	}
	m.StepsLeft = b - 1
	T = Fn33(m, C, K+8)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		U = T
		goto d
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	cC = int64(uint64(a3) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(C)+8)) = uint32(cC)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = base.I32_wrap_i64(a3) & 7
	U = T
d:
	m.G0 = K + 16
	if U == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch bb - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	h = c + 48
	by = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch by {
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
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = bD
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	az = H
r:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aA) < uint32(az) {
		goto s
	}
t:
	t = o
	u = p
	v = n
	w = s
a:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	an = bF
	ao = bE
	o = t
	p = u
	n = v
	s = w
	goto g
u:
	g = c + 36
	bG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	X = c + 80
	bH = int32(*(*int8)(unsafe.Add(a, uint32(c)+91)))
	if bH < 0 {
		goto v
	}
	L = X
w:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Y = c - -64
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bJ < 0 {
		goto x
	}
	aB = Y
y:
	j = m.G0
	d = j + -64
	m.G0 = d
	k = base.I32_wrap_i64(s)
	if k != 0 {
		goto z
	}
A:
	aC = 8393586
	m.StepsLeft = b - 1
	bK = Fn1018(m, aC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, aC, bK)
	a = m.M
	b = m.StepsLeft
B:
	m.G0 = d - -64
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	i = c + 24
	f = c + 12
	cl = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if aT <= cl {
		goto C
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn618(m, f, cn, co)
	a = m.M
	b = m.StepsLeft
D:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if aU < 0 {
		goto E
	}
	aV = aU
F:
	if aV != 0 {
		goto G
	}
H:
	cu = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if cu < 0 {
		goto I
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a0 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	a5 = base.I64_extend_i32_u(a0) | base.I64_extend_i32_u(al)<<32
L:
	a6 = a5
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a2 != 0 {
		goto N
	}
O:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if cw < 0 {
		goto P
	}
Q:
	cy = int32(*(*int8)(unsafe.Add(a, uint32(Y)+11)))
	if cy < 0 {
		goto R
	}
S:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(X)+11)))
	if cA < 0 {
		goto T
	}
U:
	m.G0 = c + 96
	m.StepsLeft = b
	return a6
c:
	goto u
m:
	bw = m.G0
	ay = 16
	G = bw - ay
	m.G0 = G
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	m.StepsLeft = b - 1
	bx = Fn33(m, c+48, G+8)
	a = m.M
	b = m.StepsLeft
	cK = *(*int64)(unsafe.Add(a, uint32(G)+8))
	m.G0 = G + ay
	t = o
	u = base.I32_wrap_i64(cK)
	v = n
	w = s
	goto a
l:
	r = c + 36
	A = c + 48
	m.StepsLeft = b - 1
	cI = Fn28(m, A)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.I32_wrap_i64(cI)
	if uint32(av) < uint32(aw+W) {
		goto V
	}
	m.StepsLeft = b - 1
	Fn609(m, r, aw, W)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bq + W
W:
	B = c - -64
	br = int32(*(*int8)(unsafe.Add(a, uint32(B)+11)))
	if br < 0 {
		goto X
	}
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bt
	cJ = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(B))) = cJ
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ax)
	bu = int32(*(*int8)(unsafe.Add(a, uint32(r)+11)))
	if bu < 0 {
		goto Z
	}
aa:
	t = o
	u = p
	v = n
	w = s
	goto a
k:
	bn = m.G0
	au = 16
	F = bn - au
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	m.StepsLeft = b - 1
	bo = Fn33(m, c+48, F+8)
	a = m.M
	b = m.StepsLeft
	cH = *(*int64)(unsafe.Add(a, uint32(F)+8))
	m.G0 = F + au
	t = base.I32_wrap_i64(cH)
	u = p
	v = n
	w = s
	goto a
j:
	q = c + 36
	y = c + 48
	m.StepsLeft = b - 1
	cF = Fn28(m, y)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(y)+4))
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	V = base.I32_wrap_i64(cF)
	if uint32(ar) < uint32(as+V) {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn609(m, q, as, V)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bh + V
ac:
	z = c + 80
	bi = int32(*(*int8)(unsafe.Add(a, uint32(z)+11)))
	if bi < 0 {
		goto ad
	}
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bk
	cG = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(z))) = cG
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+11)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(at)
	bl = int32(*(*int8)(unsafe.Add(a, uint32(q)+11)))
	if bl < 0 {
		goto af
	}
ag:
	t = o
	u = p
	v = n
	w = s
	goto a
i:
	be = m.G0
	aq = 16
	E = be - aq
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 0
	m.StepsLeft = b - 1
	bf = Fn33(m, c+48, E+8)
	a = m.M
	b = m.StepsLeft
	cE = *(*int64)(unsafe.Add(a, uint32(E)+8))
	m.G0 = E + aq
	t = o
	u = p
	v = cE
	w = s
	goto a
h:
	bc = m.G0
	ap = 16
	D = bc - ap
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	m.StepsLeft = b - 1
	bd = Fn33(m, c+48, D+8)
	a = m.M
	b = m.StepsLeft
	cD = *(*int64)(unsafe.Add(a, uint32(D)+8))
	m.G0 = D + ap
	t = o
	u = p
	v = n
	w = cD
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	m.StepsLeft = b - 1
	bg = Fn40(m, q, 8637602)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto ae
af:
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto ag
V:
	*(*int32)(unsafe.Add(a, uint32(A))) = av
	m.StepsLeft = b - 1
	bp = Fn40(m, r, 8637602)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 0
	goto Y
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	goto aa
q:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	H = bC + 4
	goto b
p:
	m.StepsLeft = b - 1
	cM = Fn28(m, h)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	H = bB + base.I32_wrap_i64(cM)
	goto b
o:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	H = bA + 8
	goto b
n:
	m.StepsLeft = b - 1
	cL = Fn28(m, h)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	az = bz
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	goto t
v:
	L = bG
	goto w
x:
	aB = bI
	goto y
ah:
	if n == 0 {
		O = x
		goto e
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(n))+16))
	if a4&-4294967296 != -498216206336 {
		O = x
		goto e
	}
	O = base.I32_wrap_i64(a4)
e:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = N + 12
	bL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j + -12
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bL
	if O == 0 {
		goto ai
	}
	I = j + -24
	if L != 0 {
		goto aj
	}
	aE = 8637602
ak:
	if L != 0 {
		goto al
	}
	l = 0
am:
	if uint32(l) < 2147483639 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if N != 0 {
		goto ah
	}
	goto A
f:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	goto B
ai:
	aD = 8393663
	m.StepsLeft = b - 1
	bM = Fn1018(m, aD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, aD, bM)
	a = m.M
	b = m.StepsLeft
	goto f
aj:
	aE = L
	goto ak
al:
	l = o
	goto am
ao:
	P = j + -32
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	R = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(R)+792))
	*(*int32)(unsafe.Add(a, uint32(R)+792)) = bS + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = R
	bT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+84)) = bT
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -523986010112
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa + 52
	bU = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	*(*int32)(unsafe.Add(a, uint32(aa)+52)) = j + -48
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	aI = j + -40
	m.StepsLeft = b - 1
	bW = Fn91(m, bV, aB, p, aI)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -523986010112
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 52
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+52))
	*(*int32)(unsafe.Add(a, uint32(af)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	aM = j + -56
	m.StepsLeft = b - 1
	Fn92(m, b1, aI, aM)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+51)))
	if b4 < 0 {
		goto aq
	}
	aN = j + -24
ar:
	m.StepsLeft = b - 1
	b5 = Fn5491(m, b2, j+-4, aN, aM)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		goto as
	}
	aQ = 8393788
	m.StepsLeft = b - 1
	ca = Fn1018(m, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, aQ, ca)
	a = m.M
	b = m.StepsLeft
at:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
au:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = ak
	if ak != 0 {
		goto av
	}
	aR = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(ai)+84)) = aR
	if aj != 0 {
		goto ax
	}
ay:
	aS = j + -24
	ch = int32(*(*int8)(unsafe.Add(a, uint32(aS)+11)))
	if ch < 0 {
		goto az
	}
aA:
	goto f
an:
	if uint32(l) <= 10 {
		goto aB
	}
	aF = 2147483640
	aG = l & aF
	m.StepsLeft = b - 1
	aH = Fn909(m, aG+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aG - aF
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	Z = aH
aC:
	if l != 0 {
		goto aD
	}
aE:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+l))) = uint8(bN)
	goto ao
aB:
	*(*uint8)(unsafe.Add(a, uint32(I)+11)) = uint8(l)
	Z = I
	goto aC
aD:
	base.MemoryCopy(m, Z, aE, l)
	goto aE
ap:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e)+1100)) = 0
	ab = e + 1104
	bX = *(*int32)(unsafe.Add(a, uint32(e)+1104))
	if ab == bX {
		goto aF
	}
aG:
	*(*int64)(unsafe.Add(a, uint32(e)+1120)) = -523986010112
	ad = e + 1128
	bY = *(*int32)(unsafe.Add(a, uint32(e)+1128))
	if ad == bY {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
	aL = 8393548
	m.StepsLeft = b - 1
	bZ = Fn1018(m, aL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, aL, bZ)
	a = m.M
	b = m.StepsLeft
	goto au
aF:
	*(*int64)(unsafe.Add(a, uint32(e)+1120)) = -523986010112
	ac = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1104)) = ac + 3936
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)+3940))
	*(*int32)(unsafe.Add(a, uint32(e)+1108)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+3940)) = ab
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1128)) = ae + 3816
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+3820))
	*(*int32)(unsafe.Add(a, uint32(e)+1132)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+3820)) = ad
	goto aI
aq:
	aN = b3
	goto ar
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	b7 = m.G0
	aO = 16
	ag = b7 - aO
	m.G0 = ag
	m.StepsLeft = b - 1
	aP = Fn40(m, g, 8627935)
	a = m.M
	b = m.StepsLeft
	ah = ag + 4
	m.StepsLeft = b - 1
	Fn84(m, ah, b6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn96(m, ah, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b8 = Fn610(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b9 = Fn612(m, aP, 8393828)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + aO
	goto at
av:
	cf = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	aR = cf
	goto aw
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(aj)+792))
	*(*int32)(unsafe.Add(a, uint32(aj)+792)) = cg - 1
	goto ay
az:
	ci = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
	goto aA
C:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cm
	cN = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cN
	goto D
E:
	aV = cp
	goto F
G:
	m.StepsLeft = b - 1
	Fn34(m, i, 1, 2)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if aW < 0 {
		goto aJ
	}
	aX = aW
aK:
	m.StepsLeft = b - 1
	Fn35(m, i, base.I64_extend_i32_u(aX))
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	S = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	cs = base.B2i32(S < 0)
	if S < 0 {
		goto aL
	}
	aY = f
aM:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S < 0 {
		goto aN
	}
	aZ = S
aO:
	m.StepsLeft = b - 1
	Fn46(m, i, aY, aZ)
	a = m.M
	b = m.StepsLeft
	goto H
aJ:
	aX = cq
	goto aK
aL:
	aY = cr
	goto aM
aN:
	aZ = ct
	goto aO
I:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	if al == 0 {
		a5 = 0
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	a6 = 0
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto O
P:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Fn1062(m, cB)
	a = m.M
	b = m.StepsLeft
	goto U
}
func Fn73(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, b0, e, aR, aS, aT, E, F, b1, T, b2, b3, as, at, b4, b5 int32
	var aU, G, b6, o, v, aV, aW, au, b7, b8, w, b9, ca, cb, aX, cc int32
	var cd, ce, aY, H, cf, i, cg, ch, ci, cj, ck, cl, I, aZ, a0, U int32
	var cm, cn, l, co, av, cp, V, cq, f, x, cr, a1, cs, d, a2, n int32
	var a3, a4, a5, aw, ct, J, cu, W, cv, K, cw, ax, X, a6, L, cx int32
	var N, cy, a7, Y, a8, a9, s, ay, cz, cA, cB, O, ba, bb, cC, cD int32
	var cE, bc, bd, be, bf, bg, bh, y, cF, Z, cG, az, cH, aA, bi, bj int32
	var aB, cI, bk, bl, z, cJ, bm, bn, cK, cL, cM, bo, cN, cO, P, cP int32
	var A, aa, cQ, ab, bp, cR, bq, aC, cS, cT, cU, br, aD, cV, ac, ad int32
	var cW, cX, cY, ae, cZ, c0, g, bs, c1, p, c2, af, c3, bt, c4, bu int32
	var aE, c5, Q, c6, ag, c7, t, u, c8, aF, aG, c9, da, db, bv, ah int32
	var B, ai, dc, q, dd, de, df, aH, dg, aj, dh, bw, di, ak, bx, by int32
	var dj, dk, dl, dm, dn, do, dp, al, dq, r, dr, ds, dt, am, du, an int32
	var dv, bz, dw, ao, bA, bB, dx, dy, k, bC, dz, c, dA, C, dB, bD int32
	var bE, bF, bG, dC, aI, dD, bH, dE, bI, dF, dG, dH, dI, dJ, dK, dL int32
	var bJ, aJ, dM, ap, bK, dN, dO, aK, R, dP, dQ, D, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, aL, aM, aN, d0, bL, d1, d2, d3, bM, d4, d5 int32
	var bN, j, h, d6, d7, d8, d9, ea, bO, bP, eb, bQ, bR, ec, aq, ed int32
	var bS, ee, bT, ef, eg, aO, bU, bV, bW, eh, ei, ej, ek int32
	var aP, S, bX, el, em, en, eo, ep, eq, er, ar, es, bY, bZ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b6, b7, cf, cv, cG, cP, c3, c6, dh, dv, dP, dQ, dR, dS, dT, ed
	_ = eq
	aQ = 0
	aP = 0
	b0 = m.G0
	e = b0 - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aQ
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aP
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aP
	aR = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	aS = l0
	aT = aR
	E = aQ
	S = aP
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aT) <= uint32(aS) {
		goto d
	}
	F = e + 48
	b1 = m.G0
	T = b1 - 16
	m.G0 = T
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(b3) <= uint32(b2) {
		at = 0
		goto e
	}
	m.StepsLeft = b - 1
	as = Fn33(m, F, T+8)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		at = as
		goto e
	}
	bX = *(*int64)(unsafe.Add(a, uint32(T)+8))
	el = int64(uint64(bX) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(F)+8)) = uint32(el)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = base.I32_wrap_i64(bX) & 7
	at = as
e:
	m.G0 = T + 16
	if at == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	switch b4 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	i = e + 48
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	switch cg {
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
	cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = cl
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	aZ = I
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(a0) < uint32(aZ) {
		goto s
	}
t:
	U = E
	ar = S
b:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aS = cn
	aT = cm
	E = U
	S = ar
	goto j
u:
	l = e + 36
	co = *(*int32)(unsafe.Add(a, uint32(e)+64))
	av = e - -64
	cp = int32(*(*int8)(unsafe.Add(a, uint32(e)+75)))
	if cp < 0 {
		goto v
	}
	V = av
w:
	cq = m.G0
	f = cq - 80
	m.G0 = f
	x = base.I32_wrap_i64(S)
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = x
	if x != 0 {
		goto x
	}
y:
	a1 = 8393617
	m.StepsLeft = b - 1
	cs = Fn1018(m, a1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, l, a1, cs)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = f + 80
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	j = e + 24
	h = e + 12
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	if bN <= d6 {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	Fn618(m, h, d8, d9)
	a = m.M
	b = m.StepsLeft
B:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if bO < 0 {
		goto C
	}
	bP = bO
D:
	if bP != 0 {
		goto E
	}
F:
	ef = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if ef < 0 {
		goto G
	}
H:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bU == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	bY = base.I64_extend_i32_u(bU) | base.I64_extend_i32_u(aO)<<32
J:
	bZ = bY
K:
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if bW != 0 {
		goto L
	}
M:
	eh = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	if eh < 0 {
		goto N
	}
O:
	ej = int32(*(*int8)(unsafe.Add(a, uint32(av)+11)))
	if ej < 0 {
		goto P
	}
Q:
	m.G0 = e + 80
	m.StepsLeft = b
	return bZ
d:
	goto u
m:
	ce = m.G0
	aY = 16
	H = ce - aY
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	m.StepsLeft = b - 1
	cf = Fn33(m, e+48, H+8)
	a = m.M
	b = m.StepsLeft
	ep = *(*int64)(unsafe.Add(a, uint32(H)+8))
	m.G0 = H + aY
	U = base.I32_wrap_i64(ep)
	ar = S
	goto b
l:
	o = e + 36
	v = e + 48
	m.StepsLeft = b - 1
	en = Fn28(m, v)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	au = base.I32_wrap_i64(en)
	if uint32(aV) < uint32(aW+au) {
		goto R
	}
	m.StepsLeft = b - 1
	Fn609(m, o, aW, au)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b8 + au
S:
	w = e - -64
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(w)+11)))
	if b9 < 0 {
		goto T
	}
U:
	cb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cb
	eo = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(w))) = eo
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+11)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aX)
	cc = int32(*(*int8)(unsafe.Add(a, uint32(o)+11)))
	if cc < 0 {
		goto V
	}
W:
	U = E
	ar = S
	goto b
k:
	b5 = m.G0
	aU = 16
	G = b5 - aU
	m.G0 = G
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	m.StepsLeft = b - 1
	b6 = Fn33(m, e+48, G+8)
	a = m.M
	b = m.StepsLeft
	em = *(*int64)(unsafe.Add(a, uint32(G)+8))
	m.G0 = G + aU
	U = E
	ar = em
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	m.StepsLeft = b - 1
	b7 = Fn40(m, o, 8637602)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto U
V:
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
	goto W
q:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	I = ck + 4
	goto a
p:
	m.StepsLeft = b - 1
	er = Fn28(m, i)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	I = cj + base.I32_wrap_i64(er)
	goto a
o:
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	I = ci + 8
	goto a
n:
	m.StepsLeft = b - 1
	eq = Fn28(m, i)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = ch
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	goto t
v:
	V = co
	goto w
X:
	d = f - -64
	if V != 0 {
		goto Y
	}
	a2 = 8637602
Z:
	if V != 0 {
		goto aa
	}
	n = 0
ab:
	if uint32(n) < 2147483639 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if cr != 0 {
		goto X
	}
	goto y
Y:
	a2 = V
	goto Z
aa:
	n = E
	goto ab
ad:
	J = 8628174
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	cv = base.B2i32(W < 0)
	if W < 0 {
		goto ae
	}
	K = d
af:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W < 0 {
		goto ag
	}
	ax = W
ah:
	m.StepsLeft = b - 1
	X = Fn1018(m, J)
	a = m.M
	b = m.StepsLeft
	if uint32(X) < uint32(ax) {
		goto ai
	}
	a6 = ax
aj:
	L = K + a6
	cx = m.G0
	N = cx - 16
	m.G0 = N
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+15)) = uint8(cy)
	a7 = N + 4
	Y = J + X
	if J == Y {
		goto c
	}
	a8 = Y - J
	if L-K < a8 {
		goto c
	}
	a9 = 1
	s = L
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8+K-a9 == s {
		goto c
	}
	ay = s - 1
	cz = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(Y-a9))))
	m.StepsLeft = b - 1
	cB = Fn174(m, cz, cA)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		s = ay
		goto f
	}
	O = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = O + Y
	if J != ba-1 {
		goto al
	}
	bc = s + O - 1
	bd = s
am:
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(a7))) = bc
	be = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.G0 = N + 16
	bf = be - K
	if be == L {
		goto an
	}
	bg = bf
ao:
	if X != 0 {
		goto ap
	}
	bh = bf
aq:
	if bh == 0 {
		goto ar
	}
as:
	cU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = br
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aD + 12
	cV = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = f + 52
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = cV
	ac = f + 44
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(br)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	ae = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)+792))
	*(*int32)(unsafe.Add(a, uint32(ae)+792)) = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = ae
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+84)) = c0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 76
	g = f + 28
	bs = 8629915
	m.StepsLeft = b - 1
	c1 = Fn1018(m, bs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, g, bs, c1)
	a = m.M
	b = m.StepsLeft
	p = f - -64
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	af = int32(*(*int8)(unsafe.Add(a, uint32(p)+11)))
	c3 = base.B2i32(af < 0)
	if af < 0 {
		goto at
	}
	bt = p
au:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if af < 0 {
		goto av
	}
	bu = af
aw:
	m.StepsLeft = b - 1
	Fn614(m, g, bt, bu)
	a = m.M
	b = m.StepsLeft
	aE = 8582980
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	c6 = base.B2i32(Q < 0)
	if Q < 0 {
		goto ax
	}
	ag = 10
ay:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Q < 0 {
		goto az
	}
	t = Q
aA:
	m.StepsLeft = b - 1
	u = Fn1018(m, aE)
	a = m.M
	b = m.StepsLeft
	if uint32(ag-t) < uint32(u) {
		goto aB
	}
	if u != 0 {
		goto aC
	}
g:
	bv = 16
	ah = f + bv
	B = f + 40
	ai = 0
	dc = m.G0
	q = dc - 80
	m.G0 = q
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.StepsLeft = b - 1
	aH = Fn1093(m, q+bv, df)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aH)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = 8572970
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(ai)
	dg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(p)+11)))
	dh = base.B2i32(aj < ai)
	if aj < ai {
		goto aD
	}
	bw = aj
aE:
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	if aj < ai {
		goto aF
	}
	ak = p
aG:
	if ak != 0 {
		goto aH
	}
	bx = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bx
	if ak != 0 {
		goto aJ
	}
	by = 8637777
aK:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = by
	dj = *(*int32)(unsafe.Add(a, uint32(B)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.StepsLeft = b - 1
	dm = Fn6954(m, dl, aH, q+4)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	m.StepsLeft = b - 1
	Fn1113(m, dp)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn116(m, q+4)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 80
	if dm != 0 {
		goto aL
	}
	aJ = 8578998
aM:
	m.StepsLeft = b - 1
	dM = Fn1018(m, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, ah, aJ, dM)
	a = m.M
	b = m.StepsLeft
	ap = f + 4
	bK = 8637602
	m.StepsLeft = b - 1
	dN = Fn1018(m, bK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, ap, bK, dN)
	a = m.M
	b = m.StepsLeft
	dO = m.G0
	aK = dO - 16
	m.G0 = aK
	m.StepsLeft = b - 1
	R = Fn40(m, l, 8573402)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dP = Fn612(m, R, 8500503)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dQ = Fn612(m, R, 8582551)
	a = m.M
	b = m.StepsLeft
	D = aK + 4
	m.StepsLeft = b - 1
	Fn85(m, D, 8415160, ah, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, R, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dR = Fn610(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn85(m, D, 8455847, ap, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn86(m, R, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dS = Fn610(m, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dT = Fn612(m, R, 8393935)
	a = m.M
	b = m.StepsLeft
	m.G0 = aK + 16
	dU = int32(*(*int8)(unsafe.Add(a, uint32(ap)+11)))
	if dU < 0 {
		goto aN
	}
aO:
	dW = int32(*(*int8)(unsafe.Add(a, uint32(ah)+11)))
	if dW < 0 {
		goto aP
	}
aQ:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if dY < 0 {
		goto aR
	}
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+88)) = aN
	if aN != 0 {
		goto aT
	}
	bL = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(aL)+84)) = bL
	if aM != 0 {
		goto aV
	}
aW:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	bM = f - -64
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(bM)+11)))
	if d4 < 0 {
		goto aX
	}
aY:
	goto z
ac:
	if uint32(n) <= 10 {
		goto aZ
	}
	a3 = 2147483640
	a4 = n & a3
	m.StepsLeft = b - 1
	a5 = Fn909(m, a4+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a4 - a3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	aw = a5
a0:
	if n != 0 {
		goto a1
	}
a2:
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+n))) = uint8(ct)
	goto ad
aZ:
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(n)
	aw = d
	goto a0
a1:
	base.MemoryCopy(m, aw, a2, n)
	goto a2
ae:
	K = cu
	goto af
ag:
	ax = cw
	goto ah
ai:
	a6 = X
	goto aj
c:
	bc = L
	bd = L
	goto am
al:
	bb = 2
	cC = int32(*(*int8)(unsafe.Add(a, uint32(s+O-bb))))
	cD = int32(*(*int8)(unsafe.Add(a, uint32(ba-bb))))
	m.StepsLeft = b - 1
	cE = Fn174(m, cC, cD)
	a = m.M
	b = m.StepsLeft
	if cE != 0 {
		O = O - 1
		goto ak
	}
	s = ay
	goto f
an:
	bg = -1
	goto ao
ap:
	bh = bg
	goto aq
ar:
	y = 0
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	cG = base.B2i32(Z < y)
	if Z < y {
		goto a3
	}
	az = Z
a4:
	if uint32(y) <= uint32(az) {
		goto a5
	}
	aB = -1
a6:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+68))
	bk = int32(*(*int8)(unsafe.Add(a, uint32(f)+75)))
	if bk < 0 {
		goto a7
	}
	bl = bk
a8:
	if aB == -1 {
		goto a9
	}
	z = aB
ba:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if bm < 0 {
		goto bb
	}
	bn = bm
bc:
	if 0 <= uint32(bn) {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn169(m, 8493326)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	az = cF
	goto a4
a5:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z < y {
		goto be
	}
	aA = d
bf:
	m.StepsLeft = b - 1
	bi = Fn1010(m, aA+y, 10, az-y)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		goto bg
	}
	bj = -1
bh:
	aB = bj
	goto a6
be:
	aA = cH
	goto bf
bg:
	bj = bi - aA
	goto bh
a7:
	bl = cI
	goto a8
a9:
	z = bl
	goto ba
h:
	goto as
bb:
	bn = cJ
	goto bc
bd:
	if z == -1 {
		goto bi
	}
	if z != 0 {
		goto bj
	}
bk:
	goto h
bi:
	cK = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if cK < 0 {
		goto bl
	}
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(cM)
	bo = d
bm:
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(cN)
	goto h
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = cL
	goto bm
bj:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	cP = base.B2i32(P < 0)
	if P < 0 {
		goto bn
	}
	A = P
bo:
	if uint32(A) < uint32(z) {
		goto bp
	}
	aa = z
bq:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if P < 0 {
		goto br
	}
	ab = d
bs:
	if uint32(z) < uint32(A) {
		goto bt
	}
	bq = P
bu:
	aC = A - aa
	if base.I32_extend8_s(bq) < 0 {
		goto bv
	}
	cS = aC & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(cS)
bw:
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+ab))) = uint8(cT)
	goto bk
bn:
	A = cO
	goto bo
bp:
	aa = A
	goto bq
br:
	ab = cQ
	goto bs
bt:
	bp = A - aa
	if bp != 0 {
		goto bx
	}
by:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	bq = cR
	goto bu
bx:
	base.MemoryCopy(m, ab, ab+aa, bp)
	goto by
bv:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
	goto bw
at:
	bt = c2
	goto au
av:
	bu = c4
	goto aw
ax:
	ag = c5&2147483647 - 1
	goto ay
az:
	t = c7
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn613(m, g, ag, u+t-ag, t, t, u, aE)
	a = m.M
	b = m.StepsLeft
	goto g
aC:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q < 0 {
		goto bz
	}
	aF = g
bA:
	if u != 0 {
		goto bB
	}
bC:
	aG = u + t
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if c9 < 0 {
		goto bD
	}
	da = aG & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(da)
bE:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(aG+aF))) = uint8(db)
	goto g
bz:
	aF = c8
	goto bA
bB:
	base.MemoryCopy(m, aF+t, aE, u)
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aG
	goto bE
aD:
	bw = dg
	goto aE
aF:
	ak = di
	goto aG
aH:
	bx = bw
	goto aI
aJ:
	by = ak
	goto aK
aL:
	al = 0
	dq = m.G0
	r = dq - 80
	m.G0 = r
	dr = *(*int32)(unsafe.Add(a, uint32(B)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	m.StepsLeft = b - 1
	am = Fn1093(m, r+16, dt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = 8572970
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(al)
	du = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	dv = base.B2i32(an < al)
	if an < al {
		goto bF
	}
	bz = an
bG:
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	if an < al {
		goto bH
	}
	ao = g
bI:
	if ao != 0 {
		goto bJ
	}
	bA = 0
bK:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bA
	if ao != 0 {
		goto bL
	}
	bB = 8637777
bM:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bB
	dx = *(*int32)(unsafe.Add(a, uint32(B)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	k = *(*int32)(unsafe.Add(a, uint32(dy)))
	bC = 4
	dz = m.G0
	c = dz - 128
	m.G0 = c
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(am)+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = k + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = C
	dB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = dB
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = C
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = k + 184
	bD = *(*int32)(unsafe.Add(a, uint32(k)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bD + 7456
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + bC
	bE = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if bE != 0 {
		goto bN
	}
bO:
	aI = 1
i:
	dD = *(*int32)(unsafe.Add(a, uint32(k+aI<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dD
	bH = c + 4
	m.StepsLeft = b - 1
	dE = Fn2972(m, k, bH, am, r+bC, (dA|12)&255)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dE
	bI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bI != 0 {
		goto bP
	}
bQ:
	m.StepsLeft = b - 1
	Fn3107(m, c+4)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+116))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	m.G0 = c + 128
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	m.StepsLeft = b - 1
	Fn1113(m, dL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn116(m, r+4)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 80
	if dG != 0 {
		goto bR
	}
	bJ = 8578743
bS:
	aJ = bJ
	goto aM
bF:
	bz = du
	goto bG
bH:
	ao = dw
	goto bI
bJ:
	bA = bz
	goto bK
bL:
	bB = ao
	goto bM
bN:
	bF = 2
	bG = *(*int32)(unsafe.Add(a, uint32(bD)+568))
	if bG == 0 {
		aI = bF
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bE)+296))
	if dC != bG {
		aI = bF
		goto i
	}
	goto bO
bP:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.StepsLeft = b - 1
	Fn3111(m, bH, bI, dF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	goto bQ
bR:
	bJ = 8578998
	goto bS
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn1062(m, dV)
	a = m.M
	b = m.StepsLeft
	goto aO
aP:
	dX = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
	goto aQ
aR:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	d0 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bL = d0
	goto aU
aV:
	d1 = *(*int32)(unsafe.Add(a, uint32(aM)+792))
	*(*int32)(unsafe.Add(a, uint32(aM)+792)) = d1 - 1
	goto aW
aX:
	d5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.StepsLeft = b - 1
	Fn1062(m, d5)
	a = m.M
	b = m.StepsLeft
	goto aY
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d7
	es = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(h))) = es
	goto B
C:
	bP = ea
	goto D
E:
	m.StepsLeft = b - 1
	Fn34(m, j, 1, 2)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if bQ < 0 {
		goto bT
	}
	bR = bQ
bU:
	m.StepsLeft = b - 1
	Fn35(m, j, base.I64_extend_i32_u(bR))
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	ed = base.B2i32(aq < 0)
	if aq < 0 {
		goto bV
	}
	bS = h
bW:
	ee = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aq < 0 {
		goto bX
	}
	bT = aq
bY:
	m.StepsLeft = b - 1
	Fn46(m, j, bS, bT)
	a = m.M
	b = m.StepsLeft
	goto F
bT:
	bR = eb
	goto bU
bV:
	bS = ec
	goto bW
bX:
	bT = ee
	goto bY
G:
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn1062(m, eg)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	if aO == 0 {
		bY = 0
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	bZ = 0
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto M
N:
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn1062(m, ei)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	ek = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	Fn1062(m, ek)
	a = m.M
	b = m.StepsLeft
	goto Q
}
func Fn335(m *base.Module, l0 int32, l1 int64, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var e, aO, b, q, T, r, s, f, j, t, U, V, W, X, Y, Z int32
	var u, v, g, w, aa, x, y, z, A, B, ab, C, ac, D, E, F int32
	var G, ad, H, ae, af, ag, ah, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, ai, aj, ak, al, am, an, ao, ap, a2, a3 int32
	var aq, I, J, ar, as, at, c, au, K, av, k, L, aw, ax, ay, az int64
	var l, aA, N, aB, aC, aD, aE, n, h, aF, aG, aH, o, O, aI, p int64
	var P, i, Q, aJ, R, aK, aL, aM, S, aN int64
	e = 0
	aO = m.G0
	b = aO - 16
	aq = (l1 + 12794432) & 16777215
	I = base.I64_extend_i32_s(l2)
	J = I + 2147483999
	ar = base.I64_div_u_s(J, int64(100))
	as = int64(uint64(J) >> 2)
	at = base.I64_div_u_s(J, int64(400))
	c = 86400000
	au = (I*365-ar+as+at)*c - l1 - 45057197749440001
	K = 31556952000
	av = base.I64_div_s(au, K)
	k = 63
	L = l1 + ((au-av*K)>>(uint(k)%64)+av)*K + 63081531840000
	aw = L >> (uint(k) % 64)
	ax = base.I64_div_s(L, c)
	ay = aw + ax
	az = ay*c - aq - 63082800000001
	l = 2551442876
	aA = base.I64_div_s(az, l)
	N = aq + ((az-aA*l)>>(uint(k)%64)+aA)*l + 63082886400000
	aB = N >> (uint(k) % 64)
	aC = base.I64_div_s(N, c)
	aD = (aB&c+(N-aC*c))&4294967295 + l
	aE = base.I64_div_u_s(aD, c)
	n = ay
	h = aE + (aC + aB)
	q = -2
	T = base.I32_wrap_i64(aD - aE*c)
	r = e
	s = base.I32_wrap_i64(L - ax*c + aw&c)
	for {
		d--
		if d < 0 {
			d = base.StepsOut(m, d)
		}
		if base.B2i32(n < h)|r == 0 {
			o = n
			f = q
			j = 1
			t = s
		} else {
			aF = base.I64_extend_i32_u(s) + 2629746000
			aG = 86400000
			aH = base.I64_div_u_s(aF, aG)
			o = n + aH
			f = q + 1
			j = r
			t = base.I32_wrap_i64(aF - aH*aG)
		}
		U = T - 1743524420
		V = 86400000
		W = base.I32_div_u_s(U, V)
		X = U - W*V
		O = h + base.I64_extend_i32_u(W)
		Y = 0
		if base.B2i32(j|base.B2i32(o < O) == Y)|base.B2i32(f < Y) != 0 {
			n = o
			h = O
			q = f
			T = X
			r = j
			s = t
			continue
		}
		break
		break
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+5)) = aI
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	Z = 0
	if uint32(f) <= 11 {
		P = o
		Q = O
		R = h
		v = Z
		w = f
		x = X
		z = j
		B = t
		C = e
		p = P
		i = Q
		aJ = R
		u = v
		g = w
		aa = x
		y = z
		A = B
		ab = C
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			ac = g + u&1
			if uint32(ac) <= 12 {
				*(*uint8)(unsafe.Add(a, uint32(b+ac))) = uint8(base.B2i32(i-aJ == 30))
			} else {
			}
			if base.B2i32(p < i)|y != 0 {
				aK = base.I64_extend_i32_u(A) + 2629746000
				aL = 86400000
				aM = base.I64_div_u_s(aK, aL)
				S = p + aM
				E = u
				F = g + 1
				G = y
				ad = base.I32_wrap_i64(aK - aM*aL)
				H = ab
			} else {
				D = 1
				S = p
				E = D
				F = g
				G = D
				ad = A
				H = g + D
			}
			ae = aa - 1743524420
			af = 86400000
			ag = base.I32_div_u_s(ae, af)
			aN = i + base.I64_extend_i32_u(ag)
			if base.B2i32(G|base.B2i32(S < aN) == 0)|base.B2i32(F < 12) != 0 {
				P = S
				Q = aN
				R = i
				v = E
				w = F
				x = ae - ag*af
				z = G
				B = ad
				C = H
				p = P
				i = Q
				aJ = R
				u = v
				g = w
				aa = x
				y = z
				A = B
				ab = C
				continue
			}
			break
			break
		}
		if E&1 != 0 {
			ah = H & 255 << 13
		} else {
			ah = 0
		}
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
		aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
		ai = a1 << 11
		aj = ah
		ak = aY << 10
		al = aP | aQ<<1 | aR<<2 | aS<<3 | aT<<4 | aU<<5 | aV<<6 | aW<<7
		am = aX << 12
		an = aZ << 9
		ao = a0 << 8
	} else {
		ai = Z
		aj = e
		ak = e
		al = e
		am = e
		an = e
		ao = e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	ap = aj | (base.I32_wrap_i64(I*32403+ar-(as+at)+h)<<17+2118123520)&8257536 | ao | an | ak | ai | am
	a2 = int32(uint32(ap) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0+6))) = uint8(a2)
	a3 = ap&65280 | al&255
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a3)
	m.StepsLeft = d
	return
}
func Fn627(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, e, c, h, f, i, j int32
	_ = j
	m.StepsLeft = a - 1
	d = Fn1044(m, l0)
	b = m.M
	a = m.StepsLeft
	if d != 0 {
		g = m.G0
		e = 16
		c = g - e
		m.G0 = c
		*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8530321
		*(*int32)(unsafe.Add(b, uint32(c))) = d
		h = m.G0
		f = h - e
		m.G0 = f
		*(*int32)(unsafe.Add(b, uint32(f)+12)) = c
		i = *(*int32)(unsafe.Add(b, _consts[0]))
		m.StepsLeft = a - 1
		j = Fn1052(m, i, 8627643, c)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn10872(m)
		b = m.M
		a = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.StepsLeft = a
		return
	}
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ag, c, H, o, I, ah, p, J, ai, aj, q, ak, e, al, am int32
	var r, K, an, ao, s, t, ap, aq, L, ar, as, N, at, d, au, av int32
	var aw, ax, ay, az, aA, O, u, aB, P, j, Q, v, aC, g, R, S int32
	var T, w, aD, aE, h, aF, aG, x, f, k, y, z, aH, U, aI, aJ int32
	var aK, V, aL, W, l, X, aM, aN, aO, aP, aQ, A, B, i, aR, Y int32
	var Z, aS, aa, ab, aT, ac, ad, aU, ae, af, C, D, E, F, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var G int64
	_, _, _, _ = ao, aF, aH, aO
	n = 0
	ag = m.G0
	c = ag - 432
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l6
	H = c + 320
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = H
	o = 16
	I = c + o
	ah = m.G0
	p = ah - o
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = I
	m.StepsLeft = b - 1
	J = Fn996(m, H, 100, 8498558, I)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + o
	if 100 <= uint32(J) {
		goto e
	}
	f = J
	k = c + 208
	y = n
	z = n
f:
	m.StepsLeft = b - 1
	aH = Fn805(m, c+204, l3+28)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(c)+204))
	aI = 25946928
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aI
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if aJ != -1 {
		goto g
	}
h:
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	V = aK - 1
	aL = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32((aL-W)>>2) <= uint32(V) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(W+V<<2)))
	if l == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+316))
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, X, X+f, k)
	a = m.M
	b = m.StepsLeft
	if 0 < f {
		goto i
	}
	A = n
j:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = B
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = G
	m.StepsLeft = b - 1
	Fn790(m, l2, A, c+204, c+200, c+199, c+198, c+184, c+168, c+152, c+148)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if i < f {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+163)))
	if ac < 0 {
		goto l
	}
	ad = ac
m:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c)+179)))
	if ae < 0 {
		goto n
	}
	af = ae
o:
	C = i + ad + af + 2
p:
	if uint32(C) < 101 {
		goto q
	}
	m.StepsLeft = b - 1
	D = Fn1061(m, C)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto a
	}
	E = D
	F = D
r:
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(c)+199)))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(c)+198)))
	m.StepsLeft = b - 1
	Fn791(m, F, c+44, c+40, aV, k, f+k, l, A, c+200, aW, aX, c+184, c+168, c+152, i)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	a0 = Fn734(m, l1, F, aY, aZ, l3, l4)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto s
	}
t:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(c)+163)))
	if a1 < 0 {
		goto u
	}
v:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+179)))
	if a3 < 0 {
		goto w
	}
x:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(c)+195)))
	if a5 < 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn806(m, c+204)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto A
	}
B:
	if z != 0 {
		goto C
	}
D:
	m.G0 = c + 432
	m.StepsLeft = b
	return a0
c:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518526, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if ai&1 != 0 {
		goto b
	}
	aj = 25946740
	q = 0
	ak = m.G0
	e = ak - 32
	m.G0 = e
	al = base.AtomicLoad32_8u(m, aj, q)
	if al == q {
		goto E
	}
	L = q
F:
	m.G0 = e + 32
	if L == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ar = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ar
	as = 25946740
	N = 0
	at = m.G0
	d = at - 48
	m.G0 = d
	au = 1
	base.AtomicStore32_8(m, as, N, au)
	m.StepsLeft = b - 1
	av = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if av == N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(c))) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l6
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	O = 8498558
	u = 0
	aB = m.G0
	P = 16
	j = aB - P
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	m.StepsLeft = b - 1
	Q = Fn953(m, aA)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = m.G0
	g = aC - P
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	R = -1
	m.StepsLeft = b - 1
	S = Fn996(m, u, u, O, v)
	a = m.M
	b = m.StepsLeft
	if S < u {
		h = R
		goto d
	}
	T = S + 1
	m.StepsLeft = b - 1
	w = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+316))) = w
	if w == 0 {
		h = R
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	aE = Fn996(m, w, T, O, aD)
	a = m.M
	b = m.StepsLeft
	h = aE
d:
	m.G0 = g + 16
	if Q != 0 {
		goto H
	}
I:
	m.G0 = j + 16
	if h == -1 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	x = Fn1061(m, h)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto a
	}
	f = h
	k = x
	y = x
	z = aG
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, e+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	am = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto K
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if r&2 != 0 {
		goto L
	}
	t = r
M:
	if t != 1 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	aq = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto J
	}
	L = base.B2i32(t != 1)
	goto F
L:
	K = r
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = K | 4
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(an)
	m.StepsLeft = b - 1
	ao = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if s&2 != 0 {
		K = s
		goto P
	}
	t = s
	goto M
N:
	ap = 2
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(ap)
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	ax = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(ax)
	m.StepsLeft = b - 1
	ay = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto R
	}
	if aw&4 != 0 {
		goto S
	}
T:
	m.G0 = d + 48
	goto b
S:
	m.StepsLeft = b - 1
	az = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto Q
	}
	goto T
H:
	m.StepsLeft = b - 1
	aF = Fn953(m, Q)
	a = m.M
	b = m.StepsLeft
	goto I
g:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 168
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = c + 48
	m.StepsLeft = b - 1
	Fn605(m, 25946928, c+184, 186)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+316))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	A = base.B2i32(aQ == 45)
	goto j
k:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+163)))
	if Y < 0 {
		goto U
	}
	Z = Y
V:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+179)))
	if aa < 0 {
		goto W
	}
	ab = aa
X:
	C = i + (f-i)<<1 + Z + ab + 1
	goto p
U:
	Z = aR
	goto V
W:
	ab = aS
	goto X
l:
	ad = aT
	goto m
n:
	af = aU
	goto o
q:
	E = 0
	F = c + 48
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ag, c, H, o, I, ah, p, J, ai, aj, q, ak, e, al, am int32
	var r, K, an, ao, s, t, ap, aq, L, ar, as, N, at, d, au, av int32
	var aw, ax, ay, az, aA, O, u, aB, P, j, Q, v, aC, g, R, S int32
	var T, w, aD, aE, h, aF, aG, x, f, k, y, z, aH, U, aI, aJ int32
	var aK, V, aL, W, l, X, aM, aN, aO, aP, aQ, A, B, i, aR, Y int32
	var Z, aS, aa, ab, aT, ac, ad, aU, ae, af, C, D, E, F, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var G int64
	_, _, _, _ = ao, aF, aH, aO
	n = 0
	ag = m.G0
	c = ag - 1056
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l6
	H = c + 944
	*(*int32)(unsafe.Add(a, uint32(c)+940)) = H
	o = 16
	I = c + o
	ah = m.G0
	p = ah - o
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = I
	m.StepsLeft = b - 1
	J = Fn996(m, H, 100, 8498558, I)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + o
	if 100 <= uint32(J) {
		goto e
	}
	f = J
	k = c + 528
	y = n
	z = n
f:
	m.StepsLeft = b - 1
	aH = Fn805(m, c+524, l3+28)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(c)+524))
	aI = 25946920
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = aI
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[5]))))
	if aJ != -1 {
		goto g
	}
h:
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	V = aK - 1
	aL = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32((aL-W)>>2) <= uint32(V) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(W+V<<2)))
	if l == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+940))
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+48))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, X, X+f, k)
	a = m.M
	b = m.StepsLeft
	if 0 < f {
		goto i
	}
	A = n
j:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = B
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = G
	m.StepsLeft = b - 1
	Fn794(m, l2, A, c+524, c+520, c+516, c+512, c+496, c+480, c+464, c+460)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if i < f {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+468))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c)+475)))
	if ac < 0 {
		goto l
	}
	ad = ac
m:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+484))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c)+491)))
	if ae < 0 {
		goto n
	}
	af = ae
o:
	C = i + ad + af + 2
p:
	if uint32(C) < 101 {
		goto q
	}
	m.StepsLeft = b - 1
	D = Fn1061(m, C<<2)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto a
	}
	E = D
	F = D
r:
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+516))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+512))
	m.StepsLeft = b - 1
	Fn795(m, F, c+44, c+40, aV, k, k+f<<2, l, A, c+520, aW, aX, c+496, c+480, c+464, i)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	a0 = Fn749(m, l1, F, aY, aZ, l3, l4)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto s
	}
t:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(c)+475)))
	if a1 < 0 {
		goto u
	}
v:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+491)))
	if a3 < 0 {
		goto w
	}
x:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(c)+507)))
	if a5 < 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn806(m, c+524)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto A
	}
B:
	if z != 0 {
		goto C
	}
D:
	m.G0 = c + 1056
	m.StepsLeft = b
	return a0
c:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	Fn624(m, 8518526, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = base.AtomicLoad32_8u(m, int32(25946740), int32(0))
	if ai&1 != 0 {
		goto b
	}
	aj = 25946740
	q = 0
	ak = m.G0
	e = ak - 32
	m.G0 = e
	al = base.AtomicLoad32_8u(m, aj, q)
	if al == q {
		goto E
	}
	L = q
F:
	m.G0 = e + 32
	if L == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ar = Fn952(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = ar
	as = 25946740
	N = 0
	at = m.G0
	d = at - 48
	m.G0 = d
	au = 1
	base.AtomicStore32_8(m, as, N, au)
	m.StepsLeft = b - 1
	av = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if av == N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, d+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(c))) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l6
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	O = 8498558
	u = 0
	aB = m.G0
	P = 16
	j = aB - P
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	m.StepsLeft = b - 1
	Q = Fn953(m, aA)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = m.G0
	g = aC - P
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	R = -1
	m.StepsLeft = b - 1
	S = Fn996(m, u, u, O, v)
	a = m.M
	b = m.StepsLeft
	if S < u {
		h = R
		goto d
	}
	T = S + 1
	m.StepsLeft = b - 1
	w = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+940))) = w
	if w == 0 {
		h = R
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	aE = Fn996(m, w, T, O, aD)
	a = m.M
	b = m.StepsLeft
	h = aE
d:
	m.G0 = g + 16
	if Q != 0 {
		goto H
	}
I:
	m.G0 = j + 16
	if h == -1 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+940))
	m.StepsLeft = b - 1
	x = Fn1061(m, h<<2)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto a
	}
	f = h
	k = x
	y = x
	z = aG
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, e)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, e+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	am = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto K
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if r&2 != 0 {
		goto L
	}
	t = r
M:
	if t != 1 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	aq = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto J
	}
	L = base.B2i32(t != 1)
	goto F
L:
	K = r
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = K | 4
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(an)
	m.StepsLeft = b - 1
	ao = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	if s&2 != 0 {
		K = s
		goto P
	}
	t = s
	goto M
N:
	ap = 2
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(ap)
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	ax = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(ax)
	m.StepsLeft = b - 1
	ay = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto R
	}
	if aw&4 != 0 {
		goto S
	}
T:
	m.G0 = d + 48
	goto b
S:
	m.StepsLeft = b - 1
	az = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto Q
	}
	goto T
H:
	m.StepsLeft = b - 1
	aF = Fn953(m, Q)
	a = m.M
	b = m.StepsLeft
	goto I
g:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 480
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = c + 48
	m.StepsLeft = b - 1
	Fn605(m, 25946920, c+496, 186)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+940))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	A = base.B2i32(aQ == 45)
	goto j
k:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+468))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+475)))
	if Y < 0 {
		goto U
	}
	Z = Y
V:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+484))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c)+491)))
	if aa < 0 {
		goto W
	}
	ab = aa
X:
	C = i + (f-i)<<1 + Z + ab + 1
	goto p
U:
	Z = aR
	goto V
W:
	ab = aS
	goto X
l:
	ad = aT
	goto m
n:
	af = aU
	goto o
q:
	E = 0
	F = c + 48
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+464))
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto v
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+480))
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+496))
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn972(m *base.Module, l0 int32, l1 int32) int32 {
	var bm uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, W, X, Y, bn, q, B, bo, Z, aa, ab, ac, C, ad, D, ae int32
	var af, r, ag, bp, ah, ai, aj, bq, k, br, ak, al, am, bs, an, E int32
	var ao, ap, bt, aq, F, G, ar, e, bu, as, H, at, au, bv, bw, I int32
	var av, f, bx, aw, by, l, n, J, ax, s, g, ay, bz, t, bA, az int32
	var aA, bB, aB, aC, bC, o, h, aD, bD, aE, K, aF, aG, u, aH, bE int32
	var aI, bF, i, aJ, aK, bG, aL, bH, aM, aN, bI, bJ, aO, bK, bL, v int32
	var d, bM, j, aP, w, aQ, aR, bN, x, L, bO, aS, aT, aU, aV, N int32
	var aW, O, aX, aY, y, aZ, bP, a0, a1, a2, bQ, a3, c, a4, a5, a6 int32
	var bR, a7, P, Q, a8, a9, bS, ba, bT, bU, bb, bc, bd, bV, be, bf int32
	var bW, p, bg, bh, bX, bY, R, bZ, bi, b0, b1, S, b2, b3, z, b4 int32
	var b5, A, b6, T int32
	var U, bj, bk, bl int64
	_, _, _, _, _, _ = br, bT, bV, b1, b5, b6
	V = 8535796
	W = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	X = 4
	Y = W & 255
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(Y == bn)|0 == 0 {
		goto j
	}
	ad = V
	D = X
k:
	if D == 0 {
		goto l
	}
	ae = ad
	af = D
m:
	r = ae
	ag = af
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if W&255 == bp {
		goto o
	}
	ah = 1
	ai = ag - ah
	if ai != 0 {
		r = r + ah
		ag = ai
		goto n
	}
l:
	aj = 0
p:
	if aj == 0 {
		goto q
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	br = base.B2i32(k == 114)
	if k == 114 {
		goto r
	}
	ak = 268435456
s:
	al = 43
	m.StepsLeft = b - 1
	am = Fn1014(m, l1, al)
	a = m.M
	b = m.StepsLeft
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bs == al {
		goto t
	}
	an = 0
u:
	if an != 0 {
		goto v
	}
	E = ak
w:
	ao = 120
	m.StepsLeft = b - 1
	ap = Fn1014(m, l1, ao)
	a = m.M
	b = m.StepsLeft
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bt == ao {
		goto x
	}
	aq = 0
y:
	if aq != 0 {
		goto z
	}
	F = E
A:
	if k == 114 {
		goto B
	}
	G = F | 4096
C:
	if k == 119 {
		goto D
	}
	ar = G
E:
	e = ar | base.B2i32(k == 97)
	bu = m.G0
	as = 16
	H = bu - as
	m.G0 = H
	at = m.G1
	au = at + 44
	bv = *(*int32)(unsafe.Add(a, uint32(at+48)))
	bw = m.G0
	I = bw - as
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bv
	m.StepsLeft = b - 1
	Fn924(m)
	a = m.M
	b = m.StepsLeft
	av = l0 - 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = av + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bx == 47 {
		av = f
		goto F
	}
	m.StepsLeft = b - 1
	Fn1029(m, 25948556)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	if aw == 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, _consts[9]))
	l = 0
	n = -1
	J = aw
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = by + J<<3
	s = *(*int32)(unsafe.Add(a, uint32(ax-8)))
	m.StepsLeft = b - 1
	g = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(n != -1)&base.B2i32(uint32(g) <= uint32(l)) != 0 {
		o = l
		h = n
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(g == 0)&base.B2i32(ay != 47) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bz = Fn1011(m, f, s, g)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		o = l
		h = n
		goto a
	}
	if g != 0 {
		goto I
	}
	aB = ay
J:
	aC = aB & 255
	if aC == 47 {
		goto d
	}
	if aC != 0 {
		o = l
		h = n
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = s
	bC = *(*int32)(unsafe.Add(a, uint32(ax-4)))
	o = g
	h = bC
a:
	aD = J - 1
	if aD != 0 {
		l = o
		n = h
		J = aD
		goto H
	}
	m.StepsLeft = b - 1
	Fn1030(m, 25948556)
	a = m.M
	b = m.StepsLeft
	if h != -1 {
		goto K
	}
L:
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(bD+40))) = 44
	u = -1
M:
	m.G0 = I + 16
	aH = -1
	if u == aH {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(au)))
	bF = m.G0
	i = bF - 32
	m.G0 = i
	aJ = int32(uint32(e&503316480-33554432) >> 25)
	if uint32(aJ) <= 9 {
		goto O
	}
P:
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(bG+40))) = 28
	v = -1
b:
	m.G0 = i + 32
	d = v
Q:
	m.G0 = H + 16
	if d < 0 {
		T = 0
		goto e
	}
	bM = m.G0
	j = bM - 32
	m.G0 = j
	aP = 8535796
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	aQ = 4
	aR = w & 255
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(aR == bN)|0 == 0 {
		goto R
	}
	aW = aP
	O = aQ
S:
	if O == 0 {
		goto T
	}
	aX = aW
	aY = O
U:
	y = aX
	aZ = aY
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if w&255 == bP {
		goto W
	}
	a0 = 1
	a1 = aZ - a0
	if a1 != 0 {
		y = y + a0
		aZ = a1
		goto V
	}
T:
	a2 = 0
X:
	if a2 == 0 {
		goto Y
	}
	a3 = 0
	m.StepsLeft = b - 1
	c = Fn1061(m, 1160)
	a = m.M
	b = m.StepsLeft
	if c == a3 {
		A = a3
		goto f
	}
	a4 = 0
	base.MemoryFill(m, c, a4, int32(128))
	a5 = 43
	m.StepsLeft = b - 1
	a6 = Fn1014(m, l1, a5)
	a = m.M
	b = m.StepsLeft
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if bR == a5 {
		goto Z
	}
	a7 = a4
aa:
	if a7 == 0 {
		goto ab
	}
	Q = 0
ac:
	a8 = 101
	m.StepsLeft = b - 1
	a9 = Fn1014(m, l1, a8)
	a = m.M
	b = m.StepsLeft
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if bS == a8 {
		goto ad
	}
	ba = 0
ae:
	if ba != 0 {
		goto af
	}
	bb = w
ag:
	if bb&255 == 97 {
		goto ah
	}
	bf = Q
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 136
	if bf&8 != 0 {
		goto g
	}
	bW = m.G0
	p = bW - 32
	m.G0 = p
	m.StepsLeft = b - 1
	bg = Fn919(m, d, p+8)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		R = bg
		goto c
	}
	bh = 59
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bX != 2 {
		R = bh
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if bY&36 != 0 {
		R = bh
		goto c
	}
	bi = 1
aj:
	m.G0 = p + 32
	if bi == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 10
g:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 462
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 463
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 464
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 465
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if b0 == 0 {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn1029(m, 25950272)
	a = m.M
	b = m.StepsLeft
	b1 = 25950276
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = S
	if S != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, _consts[11])) = c
	b2 = 25950272
	b3 = *(*int32)(unsafe.Add(a, _consts[12]))
	if 0 <= b3 {
		goto h
	}
ao:
	bm++
	if bm&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	b4 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[12])), base.Ui32(z), base.Ui32(z+2147483647)))
	if z != b4 {
		goto ao
	}
	if z == -2147483647 {
		goto h
	}
	b5 = base.AtomicNotify(m, b2, int32(0), int32(1))
h:
	A = c
f:
	m.G0 = j + 32
	if A != 0 {
		T = A
		goto e
	}
	m.StepsLeft = b - 1
	b6 = Fn917(m, d)
	a = m.M
	b = m.StepsLeft
ap:
	T = 0
e:
	m.StepsLeft = b
	return T
j:
	q = V
	B = X
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = bo ^ Y*16843009
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		ae = q
		af = B
		goto m
	}
	ab = 4
	ac = q + ab
	C = B - ab
	if 3 < uint32(C) {
		q = ac
		B = C
		goto aq
	}
	ad = ac
	D = C
	goto k
o:
	aj = r
	goto p
q:
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(bq+40))) = 28
	goto ap
r:
	ak = 67108864
	goto s
t:
	an = am
	goto u
v:
	E = 335544320
	goto w
x:
	aq = ap
	goto y
z:
	F = E | 16384
	goto A
B:
	G = F
	goto C
D:
	ar = G | 32768
	goto E
K:
	aE = o + f - 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = aE + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aF == 47 {
		aE = K
		goto ar
	}
	if aF != 0 {
		goto as
	}
	aG = 8582255
at:
	*(*int32)(unsafe.Add(a, uint32(au))) = aG
	u = h
	goto M
G:
	m.StepsLeft = b - 1
	Fn1030(m, 25948556)
	a = m.M
	b = m.StepsLeft
	goto L
I:
	t = g
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(t+(s-1)))))
	if bA != 47 {
		aA = t
		goto av
	}
	az = t - 1
	if az != 0 {
		t = az
		goto au
	}
	aA = 0
av:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f+aA))))
	aB = bB
	goto J
as:
	aG = K
	goto at
N:
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(bE+40))) = 44
	d = aH
	goto Q
i:
	m.StepsLeft = b - 1
	aL = Fn919(m, u, i+8)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto aw
	}
	aM = -1
	aN = 4095
	bl = *(*int64)(unsafe.Add(a, uint32(i)+24))
	m.StepsLeft = b - 1
	bI = Fn1018(m, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bJ = m.Wasi_snapshot_preview1.Path_open(m, u, int32(uint32(e^aM)>>24)&1, aI, bI, int32(uint32(e)>>12)&aN, bk&bl, bl, e&aN, i+4)
	a = m.M
	b = m.StepsLeft
	aO = bJ & 65535
	if aO != 0 {
		goto ax
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = bL
	goto b
ay:
	if e&67108864 != 0 {
		goto az
	}
	U = -4211012
aA:
	if e&268435456 != 0 {
		goto aB
	}
	bj = U
aC:
	bk = bj
	goto i
O:
	aK = int32(1) << (uint(aJ) % 32)
	if aK&642 != 0 {
		goto ay
	}
	if aK&9 != 0 {
		bk = -4211012
		goto i
	}
	goto P
az:
	U = -4194626
	goto aA
aB:
	bj = U | 4194625
	goto aC
aw:
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(bH+40))) = aL
	v = -1
	goto b
ax:
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(bK+40))) = aO
	v = aM
	goto b
R:
	x = aP
	L = aQ
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	aS = bO ^ aR*16843009
	aT = -2139062144
	if (16843008-aS|aS)&aT != aT {
		aX = x
		aY = L
		goto U
	}
	aU = 4
	aV = x + aU
	N = L - aU
	if 3 < uint32(N) {
		x = aV
		L = N
		goto aD
	}
	aW = aV
	O = N
	goto S
W:
	a2 = y
	goto X
Y:
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ+40))) = 28
	A = 0
	goto f
Z:
	a7 = a6
	goto aa
ab:
	if w == 114 {
		goto aE
	}
	P = 4
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
	goto ac
aE:
	P = 8
	goto aF
ad:
	ba = a9
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	m.StepsLeft = b - 1
	bT = Fn911(m, d, 2, j+16)
	a = m.M
	b = m.StepsLeft
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bb = bU
	goto ag
ah:
	bc = 0
	m.StepsLeft = b - 1
	bd = Fn911(m, d, 3, bc)
	a = m.M
	b = m.StepsLeft
	if bd&1 == bc {
		goto aG
	}
aH:
	be = Q | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	bf = be
	goto ai
aG:
	*(*int32)(unsafe.Add(a, uint32(j))) = bd | 1
	m.StepsLeft = b - 1
	bV = Fn911(m, d, 4, j)
	a = m.M
	b = m.StepsLeft
	goto aH
c:
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bZ+40))) = R
	bi = 0
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = -1
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(S)+48)) = c
	goto an
}
func Fn1234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, r, W, X, d, Y, Z, aa, s, A, ab, B, ac, ad, ae int32
	var k, l, C, af, D, ag, ah, ai, aj, t, E, ak, F, G, al, am int32
	var p, H, an, I, J, K, ao, q, L, N, ap, O, u, P, Q, e int32
	var f, v, n, w, x, o, y, aq, z, R, S int64
	var ar, g, T, h, as, i, U, j float64
	V = m.G0
	c = V - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	if base.B2i32(d == 25454080)|base.B2i32(d == 25454032)|(base.B2i32(d == 25454056)|base.B2i32(d == 25489032))|base.B2i32(d == 25489056) == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(aa) <= 1 {
		goto k
	}
	s = Z + 8
l:
	f = *(*int64)(unsafe.Add(a, uint32(s)))
	if f&-2147483648 == -541165879296 {
		goto m
	}
	v = f & -4294967296
	if v == -523986010112 {
		k = d
		l = r
		n = 0
		goto d
	}
	if v == -541165879296 {
		h = base.F64_convert_i32_s(base.I32_wrap_i64(f))
		goto b
	}
	if uint64(f) < 18446743528248705024 {
		goto n
	}
	if v != -489626271744 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	if A&2048 == 0 {
		goto e
	}
	h = base.F64_convert_i32_u(int32(uint32(A) >> 16))
b:
	if base.F64_lt(h, float64(0))|base.F64_ge(h, float64(9.007199254740992e+15)) == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
p:
	e = 0
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
j:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8463164
	*(*int32)(unsafe.Add(a, uint32(c))) = 8402521
	m.StepsLeft = b - 1
	Fn11038(m, l0, 69, c, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
d:
	C = 0
	if base.B2i32(base.B2i32(k == 25454080)|base.B2i32(k == 25454032) == C)&base.B2i32(k != 25454056) == C {
		goto q
	}
	if k == 25489056 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l+24)))
	t = aj
f:
	w = base.I64_extend_i32_u(t)
	if uint64(w) < uint64(n) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 3 <= uint32(ak) {
		goto t
	}
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	H = 0
	if base.B2i32(base.B2i32(p == 25454080)|base.B2i32(p == 25454032) == H)&base.B2i32(p != 25454056) == H {
		goto v
	}
	if p == 25489056 {
		goto g
	}
w:
	R = w - n
x:
	S = R
	Q = 0
y:
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(n)
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(S)
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(Q)
	e = 1
	goto a
k:
	s = 8637704
	goto l
m:
	k = d
	l = r
	n = f & 2147483647
	goto d
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	k = ae
	l = B
	n = base.I64_trunc_sat_f64_u(h)
	goto d
n:
	g = base.F64_reinterpret_i64(f)
z:
	if base.F64_eq(g, float64(0)) != 0 {
		h = float64(0)
		goto b
	}
	if base.F64_eq(g, g) != 0 {
		goto A
	}
	T = float64(0)
B:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		h = T
		goto b
	}
	h = base.F64_add(base.F64_trunc(g), float64(0))
	goto b
e:
	m.StepsLeft = b - 1
	ab = Fn1672(m, l0, s, c+24)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto p
	}
	ar = *(*float64)(unsafe.Add(a, uint32(c)+24))
	g = ar
	goto z
A:
	T = g
	goto B
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l+40))))
	if af&8 == 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(l+24)))
		t = ag
		goto f
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 602, D, 1)
	a = m.M
	b = m.StepsLeft
	e = D
	goto a
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l+16)))
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)+8))))
	t = ai
	goto f
s:
	E = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 25, E, 1)
	a = m.M
	b = m.StepsLeft
	e = E
	goto a
g:
	S = 0
	Q = 1
	goto y
C:
	P = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 23, P, 1)
	a = m.M
	b = m.StepsLeft
	e = P
	goto a
D:
	if x&-2147483648 == -541165879296 {
		goto E
	}
	I = 16
	J = F + I
	K = c + 24
	ao = m.G0
	q = ao - I
	m.G0 = q
	o = *(*int64)(unsafe.Add(a, uint32(J)))
	y = o & -4294967296
	if y == -523986010112 {
		goto F
	}
	if y == -541165879296 {
		j = base.F64_convert_i32_s(base.I32_wrap_i64(o))
		goto c
	}
	if uint64(o) < 18446743528248705024 {
		goto G
	}
	if y != -489626271744 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o))))
	if L&2048 == 0 {
		goto h
	}
	j = base.F64_convert_i32_u(int32(uint32(L) >> 16))
c:
	if base.F64_lt(j, float64(0))|base.F64_ge(j, float64(9.007199254740992e+15)) != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = base.I64_trunc_sat_f64_u(j)
I:
	u = 1
i:
	m.G0 = q + 16
	if u == 0 {
		e = 0
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	z = aq
J:
	if uint64(w) < uint64(z+n) {
		goto C
	}
	R = z
	goto x
t:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if x&-4294967296 != -523986010112 {
		goto D
	}
	goto u
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G+40))))
	if an&16 == 0 {
		goto w
	}
	goto g
E:
	z = x & 2147483647
	goto J
F:
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	goto I
G:
	i = base.F64_reinterpret_i64(o)
K:
	if base.F64_eq(i, float64(0)) != 0 {
		j = float64(0)
		goto c
	}
	if base.F64_eq(i, i) != 0 {
		goto L
	}
	U = float64(0)
M:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(i)&9223372036854775807) {
		j = U
		goto c
	}
	j = base.F64_add(base.F64_trunc(i), float64(0))
	goto c
h:
	N = 0
	m.StepsLeft = b - 1
	ap = Fn1672(m, l0, J, q+8)
	a = m.M
	b = m.StepsLeft
	if ap == N {
		u = N
		goto i
	}
	as = *(*float64)(unsafe.Add(a, uint32(q)+8))
	i = as
	goto K
L:
	U = i
	goto M
H:
	O = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 596, O)
	a = m.M
	b = m.StepsLeft
	u = O
	goto i
}
func Fn1326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, c, f, ax, ay, az, L, aA, aB, aC, j, aD, aE, aF, aG, aH int32
	var N, aI, aJ, h, O, P, l, Q, R, aK, aL, aM, r, S, T, aN int32
	var n, s, U, aO, t, V, W, aP, aQ, aR, aS, o, aT, u, v, d int32
	var X, aU, e, aV, aW, aX, Y, aY, aZ, a0, a1, a2, a3, a4, w, a5 int32
	var a6, a7, a8, a9, Z, ba, bb, x, y, aa, z, bc, ab, k, p, bd int32
	var A, be, bf, bg, bh, bi, bj, bk, bl, bm, ac, ad, ae, af, ag, ah int32
	var bn, ai, B, C, D, aj, bo, ak, al, E, bp, bq, br, bs, bt, am int32
	var bu, bv, g, bw, bx, F, G, H, I, by, bz, bA int32
	var J, an, bB, q, ao, K, ap, aq, ar, i, as, at, au int64
	var av float64
	_, _, _ = aB, aE, by
	aw = m.G0
	c = aw - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	if f != 0 {
		goto l
	}
m:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	an = J & -4294967296
	if an == -498216206336 {
		goto n
	}
	if J&-17179869184 == -532575944704 {
		goto o
	}
	m.StepsLeft = b - 1
	aJ = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	h = aJ
p:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	O = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	if h == 0 {
		goto q
	}
	l = c + 24
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if aK == 25358736 {
		goto r
	}
	m.StepsLeft = b - 1
	aM = Fn1138(m, l0, l, c+8)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if aN != 25358736 {
		o = r
		goto e
	}
	n = r
	s = T
	U = S
t:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aO&4 != 0 {
		o = n
		goto e
	}
	t = 0
	V = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if V == t {
		u = t
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(W)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+56)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+36))
	if V != aR {
		o = n
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(W)+1152))
	if aS == 0 {
		u = t
		goto f
	}
	o = n
e:
	m.StepsLeft = b - 1
	aT = Fn1136(m, o)
	a = m.M
	b = m.StepsLeft
	u = aT
f:
	v = l2 + 16
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if u|base.B2i32(4294967295 < uint64(q)) != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aU&2 != 0 {
		goto c
	}
	e = base.I32_wrap_i64(q)
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW != 25358736 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = aX - 16
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aY&2 == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if uint32(aZ) <= uint32(l1+e) {
		goto c
	}
g:
	m.StepsLeft = b - 1
	a0 = Fn1141(m, d, l0, e, l1)
	a = m.M
	b = m.StepsLeft
	switch a0 {
	case 0:
		g = 0
		goto a
	case 1:
		goto u
	case 2:
		goto c
	default:
	}
v:
	E = l1 + e
	aq = base.I64_extend_i32_u(E)
	if E < 0 {
		goto w
	}
	ar = aq | -541165879296
x:
	*(*int64)(unsafe.Add(a, uint32(l2))) = ar
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs == 25358736 {
		goto y
	}
	m.StepsLeft = b - 1
	bt = Fn1146(m, l0, l, aq)
	a = m.M
	b = m.StepsLeft
	g = bt
a:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = g
	G = bx
	H = bw
h:
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if I != 0 {
		goto z
	}
A:
	m.G0 = c + 32
	m.StepsLeft = b
	return F
l:
	ax = 8506399
	ay = 8489959
	az = c + 28
	L = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aA) <= uint32(L) {
		goto B
	}
C:
	aB = 4
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	j = aC + L*40
	aD = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(ax))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(ay))
	aE = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(az))
	aF = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(aF))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(aD))
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	aH = aG + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(aH))
	goto m
B:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto C
n:
	h = base.I32_wrap_i64(J)
	goto p
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if an == -532575944704 {
		goto D
	}
	N = 8529440
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 16
	F = 0
	G = aI
	H = l0 + 12
	goto h
D:
	N = 8480040
	goto E
q:
	F = 0
	G = P
	H = O
	goto h
r:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(aL-4))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bB
	n = h
	s = R
	U = Q
	goto t
s:
	g = 0
	goto a
c:
	i = q + base.I64_extend_i32_u(l1)
	if 9007199254740992 <= uint64(i) {
		goto F
	}
	m.StepsLeft = b - 1
	bu = Fn1163(m, l0, l, q, l1, v)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto G
	}
	av = base.F64_convert_i64_u(i)
	as = base.I64_reinterpret_f64(av)
	if base.F64_ne(av, base.F64_convert_i32_s(base.I32_wrap_i64(i))) != 0 {
		goto H
	}
	at = i | -541165879296
I:
	if 2147483647 < uint64(i) {
		goto J
	}
	au = at
K:
	*(*int64)(unsafe.Add(a, uint32(l2))) = au
	m.StepsLeft = b - 1
	bv = Fn1146(m, l0, l, i)
	a = m.M
	b = m.StepsLeft
	g = bv
	goto a
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 != 25358736 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = a4 - 16
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if uint32(l1+e) < uint32(a5) {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a6
i:
	if l1 == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7&-1048576)+32))
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)+8))))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a9 != 0 {
		goto L
	}
	ah = l1 << 3
	if ah != 0 {
		goto M
	}
N:
	bn = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if bn != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = ai + e<<3
	C = l1
	D = 0 - e
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int64)(unsafe.Add(a, uint32(B)))
	if uint64(ap) < 18446743571198377984 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ap)&-1048576)))
	if aj == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ai-16)))
	m.StepsLeft = b - 1
	Fn1174(m, aj, d, 1, int32(uint32(bo)>>21)-D, C)
	a = m.M
	b = m.StepsLeft
P:
	goto v
d:
	goto P
L:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(Z-16)))
	x = e + int32(uint32(bb)>>21)
	y = v
	aa = l1
	z = e << 3
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = bc + z
	ao = *(*int64)(unsafe.Add(a, uint32(ab)))
	if uint64(ao) < 18446743571198377984 {
		goto b
	}
	k = base.I32_wrap_i64(ao)
	p = k & -1048576
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if bd != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+32))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if be == 0 {
		goto b
	}
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(bf)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if bg == 1 {
		goto R
	}
S:
	bk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, bk, k, bm)
	a = m.M
	b = m.StepsLeft
b:
	K = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = K
	if uint64(K) < 18446743571198377984 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K)&-1048576)))
	if ac == 0 {
		goto k
	}
	ad = 1
	m.StepsLeft = b - 1
	Fn1174(m, ac, d, ad, x, ad)
	a = m.M
	b = m.StepsLeft
k:
	ae = 8
	af = 1
	ag = aa - af
	if ag != 0 {
		x = x + af
		y = y + ae
		aa = ag
		z = z + ae
		goto Q
	}
	goto d
R:
	bh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+68))
	bj = *(*int32)(unsafe.Add(a, uint32(ba+172)))
	if bi != bj {
		goto b
	}
	goto S
M:
	base.MemoryCopy(m, Z+e<<3, v, ah)
	goto N
j:
	ak = 1
	al = C - ak
	if al != 0 {
		B = B + 8
		C = al
		D = D - ak
		goto O
	}
	goto d
w:
	ar = base.I64_reinterpret_f64(base.F64_convert_i32_u(E))
	goto x
y:
	g = 1
	goto a
F:
	am = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 595, am, 1)
	a = m.M
	b = m.StepsLeft
	g = am
	goto a
G:
	g = 0
	goto a
H:
	at = as
	goto I
J:
	au = as
	goto K
z:
	by = 8
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	bA = bz - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(I)+8)), uint32(bA))
	goto A
}
func Fn1336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, E, r, d, ae, af, F, G, ag, s, H, ah, h, j, ai, t int32
	var aj, ak, al, am, an, ao, ap, aq, ar, I, as, J, K, k, u, at int32
	var au, L, av, c, l, e, N, v, f, O, aw, ax, P, w, x, y int32
	var Q, ay, az, aA, aB, aC, R, aD, S, T, aE, z, U, aF, i, n int32
	var aG, A, aH, aI, aJ, aK, aL, aM, aN, aO, aP, V, aQ, W, B, C int32
	var X, aR, Y, D, g, Z, aS, aT, aU, aV, aa int32
	var ab, o, p, ac, q int64
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = ad - 16
	r = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(l2) < uint32(r) {
		goto h
	}
	d = r
i:
	if d == 0 {
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ae&128 == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = af - 16
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(d) < uint32(G) {
		goto k
	}
	J = F
l:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = d
	K = 0
	k = K
	u = K
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int64)(unsafe.Add(a, uint32(at+k)))
	au = base.B2i32(o&-4294967296 == -506806140928)
	if au&base.B2i32(base.I32_wrap_i64(o) != 1) != 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(L-16)))
	if o&-4294967296 == -506806140928 {
		goto o
	}
	p = o
p:
	*(*int64)(unsafe.Add(a, uint32(k+L))) = p
	if uint64(p) < 18446743571198377984 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p)&-1048576)))
	if c == 0 {
		goto c
	}
	l = 1
	e = u + int32(uint32(av)>>21)
	N = *(*int32)(unsafe.Add(a, uint32(c)+188))
	v = l0 | l
	if N != v {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(f) {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+196))
	P = ax + f
	if uint32(P) < uint32(e) {
		goto d
	}
	w = e + l
	x = P
r:
	if uint32(e) < uint32(f) {
		goto s
	}
	y = f
t:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = y
	if uint32(w) < uint32(x) {
		goto u
	}
	Q = w
v:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = Q - y
c:
	R = u + 1
	if d != R {
		k = k + 8
		u = R
		goto m
	}
f:
	if uint32(l2) <= uint32(r) {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = aD - 16
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(l2) < uint32(T) {
		goto w
	}
	W = S
x:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = l2
	B = (l2 - d) & 3
	if B != 0 {
		goto y
	}
	D = d
z:
	if 4294967292 < uint32(d-l2) {
		goto g
	}
	g = D << 3
	Z = l2 - D
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = -523986010112
	*(*int64)(unsafe.Add(a, uint32(aS+g))) = q
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(aT+g+8))) = q
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(aU+g+16))) = q
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(aV+g+24))) = q
	aa = Z - 4
	if aa != 0 {
		g = g + 32
		Z = aa
		goto A
	}
g:
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = l2
	goto i
j:
	m.StepsLeft = b - 1
	Fn1182(m, l0, l1, 0, d)
	a = m.M
	b = m.StepsLeft
	goto f
k:
	ag = m.G1
	s = d << 3
	H = G - d
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int64)(unsafe.Add(a, uint32(ah+s)))
	if uint64(ab) < 18446743571198377984 {
		goto a
	}
	h = base.I32_wrap_i64(ab)
	j = h & -1048576
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if ai != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if aj == 0 {
		goto a
	}
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ak)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if al == 1 {
		goto C
	}
D:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, ap, h, ar)
	a = m.M
	b = m.StepsLeft
a:
	I = H - 1
	if I != 0 {
		s = s + 8
		H = I
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = as - 16
	goto l
C:
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+68))
	ao = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	if an != ao {
		goto a
	}
	goto D
o:
	p = -523986010112
	goto p
d:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if ay != 1 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if az != 0 {
		goto e
	}
	if N != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = v
	aB = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aB) < uint32(aC) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, c, 21)
	a = m.M
	b = m.StepsLeft
e:
	goto c
q:
	O = e + l
	if uint32(O) < uint32(f) {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+196))
	w = O
	x = aw + f
	goto r
s:
	y = e
	goto t
u:
	Q = x
	goto v
G:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	aA = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto G
	}
	goto F
w:
	aE = m.G1
	z = l2 << 3
	U = T - l2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int64)(unsafe.Add(a, uint32(aF+z)))
	if uint64(ac) < 18446743571198377984 {
		goto b
	}
	i = base.I32_wrap_i64(ac)
	n = i & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if aG != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if aH == 0 {
		goto b
	}
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(aI)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if aJ == 1 {
		goto I
	}
J:
	aN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, aN, i, aP)
	a = m.M
	b = m.StepsLeft
b:
	V = U - 1
	if V != 0 {
		z = z + 8
		U = V
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = aQ - 16
	goto x
I:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	aM = *(*int32)(unsafe.Add(a, uint32(aE+172)))
	if aL != aM {
		goto b
	}
	goto J
y:
	C = d << 3
	X = B
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(aR+C))) = -523986010112
	Y = X - 1
	if Y != 0 {
		C = C + 8
		X = Y
		goto K
	}
	D = B + d
	goto z
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, S, T, r, n, s, o, t, p, u, U, V, W, v int32
	var w, x, f, h, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var y, z, A, i, B, j, C, aj, k, D, ak, al, E, F, g, G int32
	var am, an, H, l, ao, ap, aq, ar, I, J, as, at, au, av, K, q int32
	var L, N, O int32
	var aw, P, ax, ay, Q, az, aA, R, aB int64
	_, _, _, _, _ = W, Z, ac, af, ai
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8500900
	e = l0 + 16
	aw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aw
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if T == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ax = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if P == ax {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
b:
	r = *(*int32)(unsafe.Add(a, uint32(e)+120))
	if r == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+116))
	s = r << 2
	o = s - 4
	t = 12
	if o&t != t {
		goto h
	}
	x = n
i:
	if uint32(o) < 12 {
		goto c
	}
	f = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 8413418
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l1, f, h)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+4, h)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+8, h)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l1, f+12, h)
	a = m.M
	b = m.StepsLeft
	y = f + 16
	if y != n+s {
		f = y
		goto j
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if z != 0 {
		goto k
	}
l:
	m.G0 = c - -64
	m.StepsLeft = b
	return
h:
	p = n
	u = 0 - (int32(uint32(o)>>2)+1)&3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l1, p, 8413418)
	a = m.M
	b = m.StepsLeft
	v = p + 4
	w = u + 1
	if w != 0 {
		p = v
		u = w
		goto m
	}
	x = v
	goto i
k:
	A = *(*int32)(unsafe.Add(a, uint32(e)+192))
	i = A
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == 0 {
		goto o
	}
	if j == 0 {
		goto a
	}
	g = C
	G = j << 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8500586
	aA = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aA
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	b = m.StepsLeft
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if an == 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if R == aB {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = R
d:
	H = g + 8
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	switch l & 7 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
e:
	L = 16
	N = G - L
	if N != 0 {
		g = g + L
		G = N
		goto p
	}
a:
	O = i + 8
	if O != A+z<<3 {
		i = O
		goto n
	}
	goto l
o:
	if j == 0 {
		goto a
	}
	k = C
	D = j << 3
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8413418
	ay = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ay
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	b = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if al == 0 {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	az = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if Q == az {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = Q
f:
	E = 8
	F = D - E
	if F != 0 {
		k = k + E
		D = F
		goto s
	}
	goto a
g:
	if q == l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	goto e
r:
	J = 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l ^ J
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+28))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8525215)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if au != 0 {
		goto t
	}
	K = 2
u:
	q = K
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8525215)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aq != 0 {
		goto v
	}
	I = 2
w:
	q = I
	goto g
v:
	I = ar
	goto w
t:
	K = av | J
	goto u
}
func Fn1785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ar, b, as, h, at, au, f, G, av, v, j, aw, H, ax, ay int32
	var az, aA, aB, aC, w, aD, aE, aF, I, aG, aH, aI, aJ, aK, aL, aM int32
	var J, aN, aO, aP, aQ, aR, aS, aT, aU, aV, K, aW, x, L, n, aX int32
	var aY, aZ, a0, y, a1, d, k, a2, a3, N, a4, a5, a6, o, O, P int32
	var p, a7, Q, z, a8, a9, ba, bb, bc, R, S, bd, be, bf, bg, q int32
	var T, U, r, bh, A, bi, bj, bk, bl, bm, B, bn, e, l, bo, bp int32
	var V, bq, br, bs, s, W, X, t, bt, Y, C, bu, bv, bw, bx, by int32
	var Z, aa, bz, bA, bB, bC, D, ab, ac, bD, ad, bE, bF, bG, bH, bI int32
	var bJ, ae, bK, bL, bM, E, bN, bO, bP, bQ, bR, bS, af, ag, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, i, g, b5, b6, b7, ah int32
	var ai, b8, b9, ca, cb, cc, aj, cd, ce, F, cf, cg, ch, ci, ak, cj int32
	var ck, al, cl, cm, am, cn, co, an, cp, cq, ao int32
	var ap, aq, cr, cs int64
	_, _ = bX, cc
	u = 0
	ar = m.G0
	b = ar - 160
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h = as + 72
	at = 25374704
	au = m.G0
	f = au - 48
	m.G0 = f
	G = 1
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	if av == u {
		x = G
		goto a
	}
	v = f + 44
	j = at
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + 36
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aw
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = H
	m.StepsLeft = c - 1
	ax = Fn1091(m, l0, f+12, v)
	a = m.M
	c = m.StepsLeft
	if ax != 0 {
		goto i
	}
j:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
k:
	x = 0
a:
	m.G0 = f + 48
	if x != 0 {
		goto l
	}
	ao = u
m:
	m.G0 = b + 160
	m.StepsLeft = c
	return ao
n:
	x = G
	goto a
b:
	K = j + 20
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	if aW != 0 {
		j = K
		goto h
	}
	goto n
o:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aP
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(J) | -498216206336
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(j+14))))
	m.StepsLeft = c - 1
	aR = Fn6838(m, l0, h, v, f+24, aQ&64511)
	a = m.M
	c = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aR != 0 {
		goto b
	}
	goto k
i:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+45)))
	if aE == 0 {
		goto p
	}
q:
	if aC&-33554432 != -1610612736 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[16])))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+184))
	if w != aK {
		goto c
	}
d:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	goto b
c:
	m.StepsLeft = c - 1
	J = Fn1092(m, l0, j, v)
	a = m.M
	c = m.StepsLeft
	if J != 0 {
		goto o
	}
	goto j
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	I = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[16])))
	aG = *(*int32)(unsafe.Add(a, uint32(I)+1832))
	if w == aG {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(I)+1900))
	if w == aH {
		goto d
	}
	goto q
l:
	L = 48
	n = l0 + L
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[16])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+1428))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 92
	y = b + 100
	a1 = m.G0
	d = a1 - L
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	switch k & 7 {
	case 0:
		o = k
		goto e
	default:
	case 4:
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 + 52
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a3
	N = 1
	if k&N != 0 {
		goto s
	}
	ap = -523986010112
t:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ap
	m.StepsLeft = c - 1
	a4 = Fn6726(m, l0, d+40)
	a = m.M
	c = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	o = a4
e:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	O = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	if o == 0 {
		goto u
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 12
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a7
	Q = 8637760
	m.StepsLeft = c - 1
	z = Fn6769(m, l0, 824, 2, p, Q, d+28, Q, p, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	if z != 0 {
		goto v
	}
	S = p
w:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q = S
	T = bg
	U = bf
x:
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	m.G0 = d + 48
	if q != 0 {
		goto y
	}
	an = u
z:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	ao = an
	goto m
r:
	m.StepsLeft = c - 1
	a2 = Fn6772(m, l0, k&-8, 0)
	a = m.M
	c = m.StepsLeft
	o = a2
	goto e
s:
	ap = base.I64_extend_i32_u(int32(uint32(k)>>(uint(N)%32))) | -541165879296
	goto t
u:
	q = 0
	T = P
	U = O
	goto x
v:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 + 52
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(z) | -498216206336
	m.StepsLeft = c - 1
	a9 = Fn6838(m, l0, h, y, d+40, 8)
	a = m.M
	c = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	if a9 != 0 {
		goto A
	}
	R = 0
B:
	S = R
	goto w
A:
	R = ba
	goto B
y:
	*(*int64)(unsafe.Add(a, uint32(q+32))) = 25430120
	r = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(q) | -498216206336
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	A = 0
	m.StepsLeft = c - 1
	bi = Fn6838(m, l0, l1, y, b+80, A)
	a = m.M
	c = m.StepsLeft
	if bi != 0 {
		goto C
	}
	am = A
D:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	co = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	an = am
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[16])))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+1424))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 60
	B = b + 68
	bn = m.G0
	e = bn - 48
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(B)))
	switch l & 7 {
	case 0:
		s = l
		goto f
	default:
	case 4:
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l0 + 52
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bp
	V = 1
	if l&V != 0 {
		goto F
	}
	aq = -523986010112
G:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aq
	m.StepsLeft = c - 1
	bq = Fn6726(m, l0, e+40)
	a = m.M
	c = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	s = bq
f:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	W = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	if s == 0 {
		goto H
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0 + 12
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bt
	Y = 8637760
	m.StepsLeft = c - 1
	C = Fn6769(m, l0, 825, 1, t, Y, e+28, Y, t, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	if C != 0 {
		goto I
	}
	aa = t
J:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	D = aa
	ab = bC
	ac = bB
K:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	m.G0 = e + 48
	if D != 0 {
		goto L
	}
	al = A
M:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	am = al
	goto D
E:
	m.StepsLeft = c - 1
	bo = Fn6772(m, l0, l&-8, 0)
	a = m.M
	c = m.StepsLeft
	s = bo
	goto f
F:
	aq = base.I64_extend_i32_u(int32(uint32(l)>>(uint(V)%32))) | -541165879296
	goto G
H:
	D = 0
	ab = X
	ac = W
	goto K
I:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l0 + 52
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bu
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(C) | -498216206336
	m.StepsLeft = c - 1
	bv = Fn6838(m, l0, h, B, e+40, 8)
	a = m.M
	c = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	by = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if bv != 0 {
		goto N
	}
	Z = 0
O:
	aa = Z
	goto J
N:
	Z = bw
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(D) | -498216206336
	ad = 0
	m.StepsLeft = c - 1
	bE = Fn6838(m, l0, l1, B, b+48, ad)
	a = m.M
	c = m.StepsLeft
	if bE != 0 {
		goto P
	}
	ak = ad
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	al = ak
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 9221120237041090560
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 9218868437227405312
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[16])))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+1220))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = b + 120
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	m.StepsLeft = c - 1
	bK = Fn6838(m, l0, l1, b+128, b+32, 14)
	a = m.M
	c = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	E = 0
	if bK == E {
		F = E
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[16])))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+1220))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ae | 4
	cr = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
	bS = 597
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	af = b + 112
	ag = b + 116
	m.StepsLeft = c - 1
	bT = Fn7000(m, l0, h, af, b+136, ag)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	if bT != 0 {
		goto R
	}
S:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	F = E
g:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	ak = F
	goto Q
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[16])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+856))
	i = m.G0
	g = i + -64
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0 + 48
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i + -56
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = -1
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cs = *(*int64)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i + -40 | 4
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = 0
	b7 = 597
	*(*uint16)(unsafe.Add(a, uint32(g)+40)) = uint16(b7)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = cs
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = b6
	ah = i + -48
	ai = i + -44
	m.StepsLeft = c - 1
	b8 = Fn7000(m, l0, h, ah, i+-24, ai)
	a = m.M
	c = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	if b8 != 0 {
		goto U
	}
V:
	aj = 0
W:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	m.G0 = g - -64
	F = aj
	goto g
R:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bW == 0 {
		goto T
	}
	m.StepsLeft = c - 1
	bX = Fn1070(m, ag, l0, h, af)
	a = m.M
	c = m.StepsLeft
	goto S
U:
	cb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cb == 0 {
		aj = 1
		goto W
	}
	m.StepsLeft = c - 1
	cc = Fn1070(m, ai, l0, h, ah)
	a = m.M
	c = m.StepsLeft
	goto V
}
func Fn1791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var K, aY, c, o, L, aZ, N, O, a0, d, b, P, Q, R, S, a1 int32
	var a2, a3, T, x, a4, a5, a6, U, a7, a8, y, a9, V, W, X, Y int32
	var ba, bb, z, bc, Z, aa, ab, ac, bd, be, A, bf, ad, ae, af, B int32
	var bg, ag, ah, ai, aj, bh, bi, p, bj, ak, al, am, bk, an, ao, ap int32
	var aq, bl, bm, C, bn, ar, as, at, q, bo, au, av, aw, bp, ax, ay int32
	var az, aA, bq, br, j, bs, aB, aC, aD, bt, aE, aF, aG, bu, aH, aI int32
	var aJ, aK, bv, bw, f, bx, by, bz, bA, bB, bC, bD, bE, bF, r, aL int32
	var bG, D, bH, E, bI, F, k, aM, G, aN, bJ, aO, bK, aP, bL, bM int32
	var bN, aQ, s, H, bO, aR, aS, aT, I, t, bP, bQ, aU, aV, bR, l int32
	var h, aW, i, aX, bS, g int32
	var J, bT, u, bU, n float64
	var v, w int64
	K = 0
	aY = m.G0
	c = aY - 48
	m.G0 = c
	if l2 == 10 {
		goto h
	}
	if uint32(l1) < uint32(l2) {
		goto i
	}
	if uint32(l2*l2) <= uint32(l1) {
		goto j
	}
	aN = base.I32_div_s(l1, l2)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[19]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+uint32(_consts[20]))))
	if aO == 255 {
		g = K
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1-l2*aN)+uint32(_consts[19]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[20]))))
	if aP == 255 {
		g = K
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[21])))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+aO<<8+aP<<2)))
	g = bN
a:
	m.G0 = c + 48
	m.StepsLeft = e
	return g
c:
	aW = 0
	m.StepsLeft = e - 1
	i = Fn5977(m, l0, c, l-c, aW)
	a = m.M
	e = m.StepsLeft
	if i == aW {
		g = i
		goto a
	}
	if base.B2i32(l2 != 10)|base.B2i32(l1 < 0)|base.B2i32(65535 < uint32(l1)) != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX&2048 != 0 {
		goto d
	}
	bS = l1<<16 | aX | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(bS))
d:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*float64)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	g = i
	goto a
h:
	if !(256 <= uint32(l1)) {
		bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[21])))
		bz = *(*int32)(unsafe.Add(a, uint32(by+l1<<2)+uint32(_consts[22])))
		g = bz
		goto a
	}
	J = base.F64_convert_i32_s(l1)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	L = *(*int32)(unsafe.Add(a, uint32(o)+892))
	if L == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+888))
	if aZ != 10 {
		goto e
	}
	bT = *(*float64)(unsafe.Add(a, uint32(o)+880))
	if base.F64_eq(bT, J) != 0 {
		g = L
		goto a
	}
e:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(N)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	O = o + 880
	if l1 < N {
		goto k
	}
	d = l1
	b = c
l:
	P = c + 33
	Q = P - b
	if Q <= 9 {
		goto m
	}
n:
	if uint32(d) <= 999999 {
		goto o
	}
	if uint32(d) <= 99999999 {
		goto p
	}
	C = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto q
	}
	j = 1
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(j)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bs)
	aB = d - C*100000000
	aC = 1000000
	aD = base.I32_div_u_s(aB, aC)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<(uint(j)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bt)
	aE = aB - aD*aC
	aF = 10000
	aG = base.I32_div_u_s(aE, aF)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<(uint(j)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bu)
	aH = aE - aG*aF
	aI = 65535
	aJ = 100
	aK = base.I32_div_u_s(aH&aI, aJ)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(j)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bv)
	bw = int32(*(*uint16)(unsafe.Add(a, uint32((aH-aK*aJ)&aI<<(uint(j)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bw)
	f = b + 10
b:
	l = f
	h = O
	n = J
	goto c
k:
	a0 = 45
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a0)
	d = 0 - l1
	b = c | 1
	goto l
m:
	R = 1
	S = int32(uint32((32-base.I32_clz(d|R))*1233) >> 12)
	a1 = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[17])))
	if Q < S-base.B2i32(uint32(d) < uint32(a1))+R {
		l = P
		h = O
		n = J
		goto c
	}
	goto n
o:
	if uint32(d) <= 9999 {
		goto r
	}
	y = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto s
	}
	z = 1
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(z)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bc)
	Z = d - y*10000
	aa = 65535
	ab = 100
	ac = base.I32_div_u_s(Z&aa, ab)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(z)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bd)
	be = int32(*(*uint16)(unsafe.Add(a, uint32((Z-ac*ab)&aa<<(uint(z)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(be)
	f = b + 6
	goto b
r:
	if uint32(d) <= 99 {
		goto t
	}
	T = d & 65535
	x = base.I32_div_u_s(T, int32(100))
	if uint32(d) <= 999 {
		goto u
	}
	U = 1
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(U)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(a7)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32((d-x*100)&65535<<(uint(U)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(a8)
	f = b + 4
	goto b
t:
	if !(uint32(d) <= 9) {
		a3 = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[18]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(a3)
		f = b + 2
		goto b
	}
	a2 = d | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a2)
	f = b + 1
	goto b
u:
	a4 = x | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a4)
	a5 = base.I32_rem_u_s(T, int32(100))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(a6)
	f = b + 3
	goto b
s:
	a9 = y | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a9)
	V = base.I32_rem_u_s(d, int32(10000))
	W = 100
	X = base.I32_div_u_s(V, W)
	Y = 1
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(Y)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ba)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32((V-X*W)&65535<<(uint(Y)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bb)
	f = b + 5
	goto b
p:
	A = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		p = 1
		bj = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(p)%32))+uint32(_consts[18]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(bj)
		ak = d - A*1000000
		al = 10000
		am = base.I32_div_u_s(ak, al)
		bk = int32(*(*uint16)(unsafe.Add(a, uint32(am<<(uint(p)%32))+uint32(_consts[18]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bk)
		an = ak - am*al
		ao = 65535
		ap = 100
		aq = base.I32_div_u_s(an&ao, ap)
		bl = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(p)%32))+uint32(_consts[18]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bl)
		bm = int32(*(*uint16)(unsafe.Add(a, uint32((an-aq*ap)&ao<<(uint(p)%32))+uint32(_consts[18]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bm)
		f = b + 8
		goto b
	}
	bf = A + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bf)
	ad = base.I32_rem_u_s(d, int32(1000000))
	ae = 10000
	af = base.I32_div_u_s(ad, ae)
	B = 1
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(af<<(uint(B)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bg)
	ag = ad - af*ae
	ah = 65535
	ai = 100
	aj = base.I32_div_u_s(ag&ah, ai)
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<(uint(B)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bh)
	bi = int32(*(*uint16)(unsafe.Add(a, uint32((ag-aj*ai)&ah<<(uint(B)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bi)
	f = b + 7
	goto b
q:
	bn = C | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bn)
	ar = base.I32_rem_u_s(d, int32(100000000))
	as = 1000000
	at = base.I32_div_u_s(ar, as)
	q = 1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(q)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(bo)
	au = ar - at*as
	av = 10000
	aw = base.I32_div_u_s(au, av)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<(uint(q)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(bp)
	ax = au - aw*av
	ay = 65535
	az = 100
	aA = base.I32_div_u_s(ax&ay, az)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<(uint(q)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(bq)
	br = int32(*(*uint16)(unsafe.Add(a, uint32((ax-aA*az)&ay<<(uint(q)%32))+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(br)
	f = b + 9
	goto b
i:
	if !(l1 <= 9) {
		bD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[21])))
		bF = *(*int32)(unsafe.Add(a, uint32(bE+(l1+87)&65535<<2)+uint32(_consts[23])))
		g = bF
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[21])))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+l1<<2)+uint32(_consts[22])))
	g = bC
	goto a
v:
	if l1 < 0 {
		goto w
	}
	aU = l1
	aV = c
x:
	m.StepsLeft = e - 1
	Fn1797(m, c+40, aV, E, aU, l2)
	a = m.M
	e = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	l = bR
	h = D
	n = u
	goto c
f:
	I = aS - 1
	t = aT
y:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bP)
	if base.B2i32(uint32(t) < 16) == 0 {
		I = I - 1
		t = int32(uint32(t) >> 4)
		goto y
	}
	l = G
	h = D
	n = u
	goto c
z:
	aQ = G
	s = k
A:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	H = aQ - 2
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1&510)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bO)
	aR = int32(uint32(s) >> 8)
	if 65791 < uint32(s) {
		aQ = H
		s = aR
		goto A
	}
	aS = H
	aT = aR
	goto f
j:
	u = base.F64_convert_i32_s(l1)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+892))
	if aL == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)+888))
	if l2 != bG {
		goto g
	}
	bU = *(*float64)(unsafe.Add(a, uint32(r)+880))
	if base.F64_eq(bU, u) != 0 {
		g = aL
		goto a
	}
g:
	D = r + 880
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bH)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	E = c + 33
	if l2 != 16 {
		goto v
	}
	if l1 < 0 {
		goto B
	}
	F = c
	k = l1
C:
	aM = int32(uint32(35-base.I32_clz(k|1)) >> 2)
	if E-F < aM {
		l = E
		h = D
		n = u
		goto c
	}
	G = F + aM
	if 257 <= uint32(k) {
		goto z
	}
	aS = G
	aT = k
	goto f
B:
	bI = 45
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bI)
	F = c | 1
	k = 0 - l1
	goto C
w:
	bQ = 45
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bQ)
	aU = 0 - l1
	aV = c | 1
	goto x
}
func Fn1832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, ai, b, aj, A, B, C, D, ak, o, E, al, F, am, an, ao int32
	var G, ap, aq, ar, H, j, I, k, J, K, p, L, N, as, q, at int32
	var r, h, s, t, O, au, i, u, P, Q, R, v, S, T, av, d int32
	var l, f, U, w, g, V, aw, ax, W, x, y, z, X, ay, az, aA int32
	var aB, aC, Y, Z, aD, aE, aF, aG, aa, ab, ac, ad, aH, aI, ae, aJ int32
	var n, aK int32
	var af, ag, ah, aL int64
	e = 0
	ai = m.G0
	b = ai - 160
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25358704
	B = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	C = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	D = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 100
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	E = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l2 & 124
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+147)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = b + 72
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	m.StepsLeft = c - 1
	am = Fn6680(m, F, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if G != 0 {
		goto c
	}
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if am != 0 {
		goto e
	}
	ad = e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25358724
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C != ae {
		goto g
	}
h:
	m.G0 = b + 160
	m.StepsLeft = c
	return ad
c:
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
	goto d
i:
	aJ = m.G0
	n = aJ - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	m.StepsLeft = c - 1
	aK = Fn10873(m, 8584077, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = aK
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = 0
	m.StepsLeft = c - 1
	j = Fn1181(m, l0, ar, H, H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	if j != 0 {
		goto j
	}
	aa = I
	ab = e
	ac = o
k:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aa
	ad = ab
	goto f
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J-12)))
	if uint32(K) < uint32(k) {
		goto l
	}
	q = k
m:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 52
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	if q != 0 {
		goto n
	}
o:
	aL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = aL | -498216206336
	Z = 1
p:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = aF
	ab = Z
	ac = aG
	goto k
l:
	p = J + K<<3
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = -506806140927
	L = p + 8
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if L != N+k<<3 {
		p = L
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(N-12))) = k
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q = as
	goto m
n:
	r = 0
	h = r
	s = r
	t = r
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(O) <= uint32(h) {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = *(*int32)(unsafe.Add(a, uint32(au+s)))
	if i&1 != 0 {
		goto s
	}
	Q = i & 6
	if Q != 0 {
		goto t
	}
	R = i
u:
	if Q != 0 {
		goto v
	}
	af = -489626271744
w:
	v = R
	ag = af
x:
	ah = ag | base.I64_extend_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	av = *(*int32)(unsafe.Add(a, uint32(T-16)))
	*(*int64)(unsafe.Add(a, uint32(t+T))) = ah
	d = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if d != 0 {
		goto y
	}
z:
	Y = h + 1
	if q != Y {
		h = Y
		s = s + 4
		t = t + 8
		goto r
	}
	goto o
s:
	u = 0
	m.StepsLeft = c - 1
	P = Fn1778(m, l0, int32(uint32(i)>>1), u)
	a = m.M
	c = m.StepsLeft
	if P == u {
		Z = u
		goto p
	}
	v = P
	ag = -489626271744
	goto x
t:
	R = i ^ 4
	goto u
v:
	af = -485331304448
	goto w
y:
	l = 1
	f = h + int32(uint32(av)>>21)
	U = *(*int32)(unsafe.Add(a, uint32(d)+188))
	w = S | l
	if U != w {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(f) < uint32(g) {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+196))
	W = ax + g
	if uint32(W) < uint32(f) {
		goto a
	}
	x = f + l
	y = W
B:
	if uint32(f) < uint32(g) {
		goto C
	}
	z = g
D:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = z
	if uint32(x) < uint32(y) {
		goto E
	}
	X = x
F:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = X - z
G:
	goto z
a:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if ay != 1 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if az != 0 {
		goto b
	}
	if U != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = w
	aB = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aB) < uint32(aC) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
b:
	goto G
A:
	V = f + l
	if uint32(V) < uint32(g) {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+196))
	x = V
	y = aw + g
	goto B
C:
	z = f
	goto D
E:
	X = y
	goto F
J:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = c - 1
	aA = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aA == 0 {
		goto J
	}
	goto I
g:
	m.StepsLeft = c - 1
	Fn1062(m, ae)
	a = m.M
	c = m.StepsLeft
	goto h
}
func Fn2151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, c, f, aF, aG, aH, Z, aI, aJ, aK, o, aL, aM, aN, aO, aP int32
	var z, aQ, aR, aS, aT, aU, aV, aa, p, I, aW, aX, J, aY, K, aZ int32
	var ab, a0, a1, a2, a3, a4, L, ac, ad, a5, a6, a7, a8, a9, A, B int32
	var ba, g, bb, bc, C, q, bd, be, N, bf, bg, ae, bh, af, D, O int32
	var bi, bj, ag, bk, bl, bm, ah, ai, bn, bo, d, bp, bq, br, bs, bt int32
	var bu, bv, bw, aj, bx, ak, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, e, n, al, bK, E, am, F, an, P, ao, ap, bL, aq, ar int32
	var bM, r, s, bN, bO, bP, as, at, bQ, j, G, au, bR, bS, Q, bT int32
	var R, S, t, bU, T, u, bV, U, av, bW, aw, ax, bX, bY, ay, bZ int32
	var b0, b1, h, b2, v, b3, w, b4, b5, V, b6, b7, b8 int32
	var H, W, az, b9, ca, aA, X, cb, i, k, aB, x, aC, cc int64
	var cd, l, aD, y, Y float64
	_, _, _ = aJ, aM, b6
	aE = m.G0
	c = aE - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	if f != 0 {
		goto p
	}
q:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = H & -4294967296
	if W != -498216206336 {
		goto r
	}
	z = base.I32_wrap_i64(H)
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != 25380952 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[26])))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+32))
	aa = aV | 4
	p = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if aW&16 == 0 {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if aX&8 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if K == 0 {
		L = J
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if aZ == 0 {
		L = J
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ab == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[16])))
	m.StepsLeft = b - 1
	a2 = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, a1, aa, p)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	L = a4
i:
	ac = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ac != 0 {
		p = ac
		goto s
	}
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[16])))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	A = c + 24
	B = 0
	ba = m.G0
	g = ba - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(B)
	m.StepsLeft = b - 1
	bb = Fn6859(m, l0, z, a9, g+12, g)
	a = m.M
	b = m.StepsLeft
	if bb == B {
		D = B
		goto g
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bc == 0 {
		goto u
	}
	az = *(*int64)(unsafe.Add(a, uint32(g)))
	C = base.I32_wrap_i64(az)
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch base.I32_wrap_i64(int64(uint64(az)>>32))&255 - 3 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	if C&24 != 0 {
		D = B
		goto g
	}
	N = int32(uint32(C) >> 8)
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ae = int32(uint32(bg)>>6) & 31
	if uint32(N) < uint32(ae) {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = bh + (N-ae)<<3
y:
	ca = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(A))) = ca
j:
	D = 1
g:
	m.G0 = g + 16
	if D == 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aA&-4294967296 != -498216206336 {
		goto a
	}
	O = base.I32_wrap_i64(aA)
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ag = *(*int32)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(ag != 25515568)&base.B2i32(ag != 25515592) != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bk&96 != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O+24)))
	if bl != 1021 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z+16)))
	n = bm
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	al = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + al
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + al
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bK
	E = 0
	if n == E {
		w = E
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if l1 != 0 {
		goto z
	}
	F = 8637704
A:
	aB = *(*int64)(unsafe.Add(a, uint32(F)))
	if aB&-4294967296 == -541165879296 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	P = c + 40
	x = *(*int64)(unsafe.Add(a, uint32(F)))
	aC = x & -4294967296
	if aC == -541165879296 {
		goto C
	}
	if uint64(x) < 18446743528248705024 {
		goto D
	}
	if aC != -489626271744 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	if ao&2048 == 0 {
		goto l
	}
	y = base.F64_convert_i32_u(int32(uint32(ao) >> 16))
e:
	*(*float64)(unsafe.Add(a, uint32(P))) = y
	aq = 1
E:
	if aq == 0 {
		w = E
		goto d
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+40))
	ar = 0
	if base.B2i32(base.F64_ge(Y, float64(0)) == ar)|base.B2i32(base.F64_lt(Y, base.F64_convert_i32_u(am)) == ar) != 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r = base.I32_trunc_sat_f64_u(Y)
	s = bM
F:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[21])))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bP&16 != 0 {
		j = s
		G = r
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if uint32(r) < uint32(at) {
		goto G
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = bQ
	G = r - at
n:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if au&16 == 0 {
		goto H
	}
	Q = au
I:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if Q&64 != 0 {
		goto J
	}
	R = bT
K:
	if Q&1024 == 0 {
		goto L
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(R+G))))
	ay = bY
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(bO+ay<<2)+uint32(_consts[23])))
	v = bZ
h:
	if v == 0 {
		w = E
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(v) | -489626271744
N:
	w = 1
d:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if V != 0 {
		goto O
	}
P:
	m.G0 = c + 48
	m.StepsLeft = b
	return w
p:
	aF = 8506935
	aG = 8430710
	aH = c + 36
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aI) <= uint32(Z) {
		goto Q
	}
R:
	aJ = 4
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	o = aK + Z*40
	aL = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(aF))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+4)), uint32(aG))
	aM = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+8)), uint32(aH))
	aN = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+32)), uint32(aN))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+24)), uint32(aL))
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	aP = aO + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(aP))
	goto q
Q:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto R
a:
	bo = m.G0
	d = bo - 16
	m.G0 = d
	X = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if X&-4294967296 == -498216206336 {
		goto S
	}
	i = X
T:
	k = i & -4294967296
	if k != -541165879296 {
		goto U
	}
	m.StepsLeft = b - 1
	bt = Fn1778(m, l0, base.I32_wrap_i64(i), 0)
	a = m.M
	b = m.StepsLeft
	e = bt
b:
	m.G0 = d + 16
	n = e
	goto k
V:
	if H&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8430710
	*(*int32)(unsafe.Add(a, uint32(c))) = 8494651
	if W == -532575944704 {
		goto W
	}
	ah = 8529440
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	ai = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + ai
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + ai
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bn
	w = 0
	goto d
r:
	if W != -489626271744 {
		goto V
	}
	n = base.I32_wrap_i64(H)
	goto k
Y:
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ad)
	m.StepsLeft = b - 1
	a5 = Fn6859(m, l0, p, aa, c+40, c+24)
	a = m.M
	b = m.StepsLeft
	if a5 == ad {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if a6 != 0 {
		goto a
	}
	goto t
c:
	goto Y
u:
	*(*int64)(unsafe.Add(a, uint32(A))) = -523986010112
	goto j
w:
	m.StepsLeft = b - 1
	be = Fn6155(m, q, C, A)
	a = m.M
	b = m.StepsLeft
	D = be
	goto g
v:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b9 = *(*int64)(unsafe.Add(a, uint32(bd+C<<3)))
	*(*int64)(unsafe.Add(a, uint32(A))) = b9
	goto j
x:
	af = q + N<<3 + 16
	goto y
W:
	ah = 8480040
	goto X
Z:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[16])))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+1300))
	e = bJ
	goto b
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	e = 0
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bp
	m.StepsLeft = b - 1
	bq = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto aa
	}
	cb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	i = cb
	goto T
ab:
	if uint64(i) <= 18446743528248705023 {
		goto ac
	}
	if k <= -493921239041 {
		goto ad
	}
	if k != -493921239040 {
		goto ae
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	by = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = by
	m.StepsLeft = b - 1
	bz = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	e = bz
	goto b
U:
	if k != -489626271744 {
		goto ab
	}
	e = base.I32_wrap_i64(i)
	goto b
ac:
	m.StepsLeft = b - 1
	bu = Fn1790(m, l0, base.F64_reinterpret_i64(i), 10)
	a = m.M
	b = m.StepsLeft
	e = bu
	goto b
o:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[16])))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+2112))
	e = bE
	goto b
ad:
	if k == -532575944704 {
		goto Z
	}
	if k != -515396075520 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[16])))
	if base.I32_wrap_i64(i) != 0 {
		goto af
	}
	aj = 544
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(bw+aj)))
	e = bx
	goto b
af:
	aj = 1876
	goto ag
ae:
	if k != -485331304448 {
		goto o
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ak)
	a = m.M
	b = m.StepsLeft
	e = ak
	goto b
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(b3)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cc | -489626271744
	goto N
z:
	F = l2 + 16
	goto A
B:
	an = base.I32_wrap_i64(aB)
	if uint32(an) < uint32(am) {
		r = an
		s = n
		goto F
	}
	goto m
C:
	y = base.F64_convert_i32_s(base.I32_wrap_i64(x))
	goto e
D:
	l = base.F64_reinterpret_i64(x)
ah:
	if base.F64_eq(l, float64(0)) != 0 {
		y = float64(0)
		goto e
	}
	if base.F64_eq(l, l) != 0 {
		goto ai
	}
	aD = float64(0)
aj:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(l)&9223372036854775807) {
		y = aD
		goto e
	}
	y = base.F64_add(base.F64_trunc(l), float64(0))
	goto e
l:
	ap = 0
	m.StepsLeft = b - 1
	bL = Fn1672(m, l0, F, P)
	a = m.M
	b = m.StepsLeft
	if bL == ap {
		aq = ap
		goto E
	}
	cd = *(*float64)(unsafe.Add(a, uint32(P)))
	l = cd
	goto ah
ai:
	aD = l
	goto aj
G:
	j = as
	G = r
	goto n
H:
	m.StepsLeft = b - 1
	bR = Fn5955(m, j, l0)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		bS = *(*int32)(unsafe.Add(a, uint32(j)))
		Q = bS
		goto I
	}
	v = 0
	goto h
J:
	R = j + 8
	goto K
f:
	if h == 0 {
		goto ak
	}
	b2 = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(b2))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	v = h
	goto h
al:
	m.StepsLeft = b - 1
	b1 = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	h = b1
	goto f
am:
	m.StepsLeft = b - 1
	b0 = Fn3395(m, l0, 2, 44, 16, T)
	a = m.M
	b = m.StepsLeft
	h = b0
	goto f
L:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R+G<<1))))
	if uint32(S) < 256 {
		ay = S
		goto M
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1312)))
	if bU == 0 {
		goto al
	}
	T = t + 1448
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	av = U + 24
	if uint32(bV) < uint32(av) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	*(*int32)(unsafe.Add(a, uint32(U))) = T | 2
	bW = *(*int32)(unsafe.Add(a, uint32(t)+1464))
	aw = bW + 1
	*(*int32)(unsafe.Add(a, uint32(t)+1464)) = aw
	ax = U + 8
	if aw != 200 {
		h = ax
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1456)) = bX
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = T
	h = ax
	goto f
ak:
	v = 0
	goto h
O:
	b6 = 8
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	b8 = b7 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+8)), uint32(b8))
	goto P
}
func Fn2513(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, e, aJ, p, h, q, aK, i, j, aL, x, r, aM, U, k int32
	var V, l, y, aN, aO, z, aP, aQ, A, aR, aS, B, W, s, aT, aU int32
	var aV, C, aW, aX, D, X, Y, aY, aZ, a0, a1, a2, a3, E, a4, a5 int32
	var Z, F, a6, a7, a8, a9, ba, G, aa, bb, t, d, ab, bc, bd, ac int32
	var ad, H, ae, be, af, u, I, ag, J, K, ah, ai, aj, L, ak, al int32
	var N, am, O, P, Q, bf, an, ao, R, bg, ap, aq, bh, ar, bi, bj int32
	var bk, as, at, v, n, f, bl, o, bm, au, g, av, bn, bo, aw, ax int32
	var bp, S, ay, az, bq, br, w, bs, aA, aB, bt, T, bu, bv, bw int32
	var aC, aD, aE, aF, bx, aG, by, aH, bz int64
	_, _, _ = a2, a8, bw
	aI = m.G0
	c = aI - 80
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if e != 0 {
		goto h
	}
	p = 0
i:
	h = e + p<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	q = h + p<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	if e == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(aK) {
		x = e
		r = h
		goto d
	}
	i = p<<2 + e + 8
	j = e + 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(i) {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aL) < 2 {
		i = i + 8
		j = j + 4
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	x = j
	r = i
d:
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 32
	if r != q {
		goto m
	}
n:
	o = c + 4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+20)))
	if bm != 1 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bz = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = bz + 256
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	aw = 32 - bo
	ax = int32(1) << (uint(aw) % 32)
	bp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bp != 0 {
		goto o
	}
	S = 0
p:
	if uint32(av+bn) < uint32(int32(uint32(S*3)>>2)) {
		goto b
	}
	ay = 2
	if uint32(av) < uint32(int32(uint32(S)>>(uint(ay)%32))) {
		goto q
	}
	az = ax
r:
	m.StepsLeft = b - 1
	bq = Fn2497(m, g, az, 0)
	a = m.M
	b = m.StepsLeft
	if bq != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2534(m, g)
	a = m.M
	b = m.StepsLeft
b:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(o)+21)))
	if br != 1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aA = bs << 2
	if 12 <= uint32(aA) {
		goto s
	}
	T = 4
t:
	bu = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bu == 0 {
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if int32(uint32(T)>>(uint(32-bv)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bw = Fn2497(m, w, T, 0)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
h:
	p = int32(1) << (uint(32-aJ) % 32)
	goto i
j:
	x = 0
	r = h
	goto d
m:
	U = x
	k = r
	V = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int64)(unsafe.Add(a, uint32(l+40)))
	if aC&-4294967296 == -523986010112 {
		goto e
	}
	y = base.I32_wrap_i64(aC)
	if y == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32, int32))(m, y, l1)
	a = m.M
	b = m.StepsLeft
e:
	aD = *(*int64)(unsafe.Add(a, uint32(l+48)))
	if aD&-4294967296 == -523986010112 {
		goto f
	}
	z = base.I32_wrap_i64(aD)
	if z == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, z, l1)
	a = m.M
	b = m.StepsLeft
f:
	aE = *(*int64)(unsafe.Add(a, uint32(l+56)))
	if aE&-4294967296 == -523986010112 {
		goto g
	}
	A = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if aR == A {
		goto v
	}
	B = A
	W = A
w:
	s = base.I32_wrap_i64(aE)
	aF = *(*int64)(unsafe.Add(a, uint32(s)))
	if uint64(aF) < 18446743571198377984 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn3523(m, l1, l, base.I32_wrap_i64(aF))
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8426540
	bx = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bx
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 63
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 76
	m.StepsLeft = b - 1
	Fn3522(m, c+40, c - -64, c+28)
	a = m.M
	b = m.StepsLeft
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if aV == 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(c)+40))
	by = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if aG == by {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = aG
a:
	if B != 0 {
		goto x
	}
y:
	C = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if aW == C {
		goto z
	}
	D = C
	X = C
A:
	Y = s + 8
	aY = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	aZ = Fn3523(m, l1, l, aY)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto B
	}
C:
	if D == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(D)+104)) = X
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a3
	E = 0
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if a4 == E {
		goto D
	}
	Z = E
	F = E
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+40, 8397195)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto F
	}
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a9 != ba {
		goto H
	}
	as = U
	at = k
	v = V
I:
	n = as + 4
	f = at + 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(f) {
		goto K
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(bl) < 2 {
		n = n + 4
		f = f + 8
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if f != v {
		U = n
		k = f
		V = v
		goto u
	}
	goto n
v:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	B = l1
	W = aS
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(B)+104)) = W
	goto y
z:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	D = l1
	X = aX
	goto A
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, l1, Y, 8409454)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	Z = a5
	F = l1
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(F)+104)) = Z
	goto G
H:
	G = c + 4
	aa = c + 40
	bb = m.G0
	t = bb - 16
	m.G0 = t
	d = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aH = *(*int64)(unsafe.Add(a, uint32(G)))
	ab = base.I32_wrap_i64(aH)
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int64)(unsafe.Add(a, uint32(ab))) = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = aH
	bd = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	Fn2560(m, d, t+8)
	a = m.M
	b = m.StepsLeft
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ad = 32 - ac
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = -2
	be = *(*int32)(unsafe.Add(a, uint32(aa)))
	af = be * -480352335
	if uint32(af) <= 1 {
		goto L
	}
	u = af & ae
M:
	I = int32(uint32(u) >> (uint(ac) % 32))
	ag = 2
	J = H + I<<(uint(ag)%32)
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(K) < uint32(ag) {
		goto N
	}
	ai = -1
	aj = I
	L = 1
	ak = J
	al = K
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al | N
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = (aj + L) & int32(int64(ai<<(uint(ad)%32))^int64(ai))
	P = am + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(N) < uint32(Q) {
		aj = O
		L = L + N
		ak = P
		al = Q
		goto O
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	an = P
	ao = Q
	R = am + int32(1)<<(uint(32-bf)%32)<<2 + O<<3
P:
	if ao == 1 {
		goto Q
	}
	aq = u
R:
	*(*int32)(unsafe.Add(a, uint32(an))) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(R))) = bd
	bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bh + ar
	*(*uint8)(unsafe.Add(a, uint32(G)+20)) = uint8(ar)
	m.G0 = t + 16
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = bk
	at = bj
	v = bi
	goto I
L:
	u = ae
	goto M
N:
	if H != 0 {
		goto S
	}
	ah = 0
T:
	an = J
	ao = K
	R = H + ah<<2 + I<<3
	goto P
S:
	ah = int32(1) << (uint(ad) % 32)
	goto T
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bg - ap
	aq = u | ap
	goto R
o:
	S = ax
	goto p
q:
	az = ay << (uint(aw) % 32)
	goto r
s:
	aB = 1
	bt = base.I32_div_u_s(aA|2, int32(3))
	T = aB << (uint(0-base.I32_clz(bt-aB)) % 32)
	goto t
}
func Fn2520(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, S, T, U, V, W, X, c, Y, j, q, k, Z, f, g, aa int32
	var l, h, z, r, A, ab, ac, ad, n, i, ae, B, s, C, t, D int32
	var u, E, af, ag, ah, F, G, H, d, o, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, I, J, v, K, w, L, x, N, au, av int32
	var aw, O, P, Q, e, p, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, R, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = U, X, ad, ah, ak, an, aq, at, aw, az, aC, aF, aI
	y = 0
	S = *(*int32)(unsafe.Add(b, uint32(l1)))
	T = *(*int32)(unsafe.Add(b, uint32(S)+12))
	m.StepsLeft = a - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+12, 8429882)
	b = m.M
	a = m.StepsLeft
	V = *(*int32)(unsafe.Add(b, uint32(l1)))
	W = *(*int32)(unsafe.Add(b, uint32(V)+12))
	m.StepsLeft = a - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+72, 8442406)
	b = m.M
	a = m.StepsLeft
	c = *(*int32)(unsafe.Add(b, uint32(l0)+216))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+208)))
	if c != 0 {
		goto d
	}
	j = y
e:
	q = c + j<<2
	k = q + j<<3
	if c == 0 {
		l = y
		h = q
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)))
	if 1 < uint32(Z) {
		goto f
	}
	f = j<<2 + c + 8
	g = c + 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) <= uint32(f) {
		l = g
		h = f
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(g)))
	if uint32(aa) < 2 {
		f = f + 8
		g = g + 4
		goto g
	}
	l = g
	h = f
a:
	if h != k {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	if B == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	C = B << 5
	t = C - 32
	D = 96
	if t&D != D {
		goto j
	}
	H = s
k:
	if uint32(t) < 96 {
		goto b
	}
	d = H
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 8511030
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	aj = *(*int32)(unsafe.Add(b, uint32(ai)+12))
	m.StepsLeft = a - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, o)
	b = m.M
	a = m.StepsLeft
	al = *(*int32)(unsafe.Add(b, uint32(l1)))
	am = *(*int32)(unsafe.Add(b, uint32(al)+12))
	m.StepsLeft = a - 1
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+32, o)
	b = m.M
	a = m.StepsLeft
	ao = *(*int32)(unsafe.Add(b, uint32(l1)))
	ap = *(*int32)(unsafe.Add(b, uint32(ao)+12))
	m.StepsLeft = a - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l1, d - -64, o)
	b = m.M
	a = m.StepsLeft
	ar = *(*int32)(unsafe.Add(b, uint32(l1)))
	as = *(*int32)(unsafe.Add(b, uint32(ar)+12))
	m.StepsLeft = a - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+96, o)
	b = m.M
	a = m.StepsLeft
	I = d + 128
	if I != C+s {
		d = I
		goto l
	}
b:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	if J == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	K = J << 5
	w = K - 32
	L = 96
	if w&L != L {
		goto m
	}
	Q = v
n:
	if uint32(w) < 96 {
		goto c
	}
	e = Q
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 8511030
	ax = *(*int32)(unsafe.Add(b, uint32(l1)))
	ay = *(*int32)(unsafe.Add(b, uint32(ax)+12))
	m.StepsLeft = a - 1
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, p)
	b = m.M
	a = m.StepsLeft
	aA = *(*int32)(unsafe.Add(b, uint32(l1)))
	aB = *(*int32)(unsafe.Add(b, uint32(aA)+12))
	m.StepsLeft = a - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, l1, e+32, p)
	b = m.M
	a = m.StepsLeft
	aD = *(*int32)(unsafe.Add(b, uint32(l1)))
	aE = *(*int32)(unsafe.Add(b, uint32(aD)+12))
	m.StepsLeft = a - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, l1, e - -64, p)
	b = m.M
	a = m.StepsLeft
	aG = *(*int32)(unsafe.Add(b, uint32(l1)))
	aH = *(*int32)(unsafe.Add(b, uint32(aG)+12))
	m.StepsLeft = a - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, l1, e+96, p)
	b = m.M
	a = m.StepsLeft
	R = e + 128
	if R != K+v {
		e = R
		goto o
	}
c:
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+232))
	aK = *(*int32)(unsafe.Add(b, uint32(aJ)+12))
	m.StepsLeft = a - 1
	m.T0[aK].(func(*base.Module, int32, int32))(m, l0+232, l1)
	b = m.M
	a = m.StepsLeft
	aL = *(*int32)(unsafe.Add(b, uint32(l0)+496))
	aM = *(*int32)(unsafe.Add(b, uint32(aL)+12))
	m.StepsLeft = a - 1
	m.T0[aM].(func(*base.Module, int32, int32))(m, l0+496, l1)
	b = m.M
	a = m.StepsLeft
	aN = *(*int32)(unsafe.Add(b, uint32(l0)+584))
	aO = *(*int32)(unsafe.Add(b, uint32(aN)+12))
	m.StepsLeft = a - 1
	m.T0[aO].(func(*base.Module, int32, int32))(m, l0+584, l1)
	b = m.M
	a = m.StepsLeft
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	aQ = *(*int32)(unsafe.Add(b, uint32(aP)+12))
	m.StepsLeft = a - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, l0+320, l1)
	b = m.M
	a = m.StepsLeft
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+408))
	aS = *(*int32)(unsafe.Add(b, uint32(aR)+12))
	m.StepsLeft = a - 1
	m.T0[aS].(func(*base.Module, int32, int32))(m, l0+408, l1)
	b = m.M
	a = m.StepsLeft
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+672))
	aU = *(*int32)(unsafe.Add(b, uint32(aT)+12))
	m.StepsLeft = a - 1
	m.T0[aU].(func(*base.Module, int32, int32))(m, l0+672, l1)
	b = m.M
	a = m.StepsLeft
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+760))
	aW = *(*int32)(unsafe.Add(b, uint32(aV)+12))
	m.StepsLeft = a - 1
	m.T0[aW].(func(*base.Module, int32, int32))(m, l0+760, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
d:
	j = int32(1) << (uint(32-Y) % 32)
	goto e
f:
	l = c
	h = q
	goto a
h:
	z = l
	r = h
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 4
	ab = *(*int32)(unsafe.Add(b, uint32(l1)))
	ac = *(*int32)(unsafe.Add(b, uint32(ab)+12))
	m.StepsLeft = a - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, l1, r+A, 8511213)
	b = m.M
	a = m.StepsLeft
	n = z + A
	i = r + 8
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) <= uint32(i) {
		goto r
	}
	ae = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(ae) < 2 {
		n = n + 4
		i = i + 8
		goto q
	}
r:
	if i != k {
		z = n
		r = i
		goto p
	}
	goto i
j:
	u = s
	E = 0 - (int32(uint32(t)>>5)+1)&3
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(l1)))
	ag = *(*int32)(unsafe.Add(b, uint32(af)+12))
	m.StepsLeft = a - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, l1, u, 8511030)
	b = m.M
	a = m.StepsLeft
	F = u + 32
	G = E + 1
	if G != 0 {
		u = F
		E = G
		goto s
	}
	H = F
	goto k
m:
	x = v
	N = 0 - (int32(uint32(w)>>5)+1)&3
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(l1)))
	av = *(*int32)(unsafe.Add(b, uint32(au)+12))
	m.StepsLeft = a - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, l1, x, 8511030)
	b = m.M
	a = m.StepsLeft
	O = x + 32
	P = N + 1
	if P != 0 {
		x = O
		N = P
		goto t
	}
	Q = O
	goto n
}
func Fn2605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, a1, Y, g, Z, a2, a3, h, F, aa, ab, a4, e, ac, k, l int32
	var ad, ae, af, a5, a6, ag, G, a7, a8, a9, ah, ai, aj, ak, ba, al int32
	var bb, bc, bd, t, be, bf, bg, am, an, c, u, ao, o, v, bh, H int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, d, ap, w, bs, bt, aq int32
	var I, ar, as, at, bu, bv, bw, bx, by, bz, au, bA, bB, i, av, bC int32
	var bD, bE, bF, bG, J, aw, bH, bI, bJ, K, bK, bL, bM, bN, ax, L int32
	var bO, bP, ay, p, az, aA, aB, bQ, bR, bS, aC, aD, bT, aE, q, aF int32
	var aG, aH, bU, bV, bW, aI, aJ, aK, aL, aM, bX, f, bY, x, bZ, b0 int32
	var y, aN, N, b1, r, b2, z, b3, b4, A, O, P, Q, b5, b6, R int32
	var s, B, C, S, b7, b8, b9, D, aO, E, aP, ca, aQ, aR, aS, cb int32
	var cc, aT, cd, ce, j, aU, cf, cg, ch, ci, cj, T, aV, ck, cl, cm int32
	var U, cn, co, V, aW, aX, cp, cq, n, W, cr int32
	var aY, aZ, a0 int64
	_, _, _, _ = bB, bK, ce, cn
	X = 0
	a1 = m.G0
	Y = 16
	g = a1 - Y
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	a2 = 25396048
	a3 = m.G0
	h = a3 - Y
	m.G0 = h
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aa == Z {
		goto o
	}
	e = aa
p:
	switch e {
	case 0, 9, 10, 11:
		goto q
	case 1:
		goto r
	case 2, 3, 4:
		k = 0
		l = e
		goto a
	case 5, 6, 7:
		goto s
	default:
	case 13, 14, 15:
		goto t
	case 17, 18, 19:
		goto u
	case 21, 22, 23:
		goto v
	case 25, 26, 27:
		ac = e
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cq = m.G0
	n = cq - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8579281
	W = n + 32
	m.StepsLeft = b - 1
	Fn3720(m, W, 8452071, n+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Fn973(m, cr, 8631474, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = W
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
x:
	if c == 0 {
		goto b
	}
	u = c + 16
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	aY = *(*int64)(unsafe.Add(a, uint32(c+24)))
	if uint64(aY) < 18446743571198377984 {
		goto d
	}
	o = base.I32_wrap_i64(aY)
	v = o & -1048576
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if bh != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if bi == 0 {
		goto d
	}
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(bj)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if bk == 1 {
		goto y
	}
z:
	bp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	br = *(*int32)(unsafe.Add(a, uint32(bq<<2)+uint32(_consts[13])))
	m.StepsLeft = b - 1
	Fn3508(m, bp, o, br)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(ao) | -498216206336
	d = *(*int32)(unsafe.Add(a, uint32(ao&-1048576)))
	if d == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if ap != c {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if 2 <= uint32(w) {
		goto A
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aq = bt + w
	if aq == 0 {
		goto g
	}
	I = aq
B:
	ar = base.B2i32(w != 0)
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ar
	as = 2
	if uint32(I) <= uint32(as) {
		goto C
	}
	at = I
D:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = at - ar
e:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ax = bN & 1984
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l2+4))))
	if bO == 0 {
		goto E
	}
	if ax != 0 {
		goto F
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = bT
G:
	a0 = *(*int64)(unsafe.Add(a, uint32(aE)))
	if a0&-4294967296 == -523986010112 {
		goto H
	}
	q = base.I32_wrap_i64(a0)
	aF = 0
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	aH = *(*int32)(unsafe.Add(a, uint32(aG&-1048576)+32))
	bU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+8))))
	if base.B2i32(q == aF)|base.B2i32(bU == aF) != 0 {
		f = q
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aG)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if aI == 0 {
		f = q
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+36))
	if aJ == 0 {
		f = q
		goto c
	}
	aK = q
	aL = aJ
	aM = aH
I:
	bX = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32))(m, bX, c)
	a = m.M
	b = m.StepsLeft
	f = aK
c:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(L)
	if L == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if bY != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(L&-1048576)))
	if x == 0 {
		goto b
	}
	if f != 0 {
		goto J
	}
K:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+240))
	if c == b0 {
		goto b
	}
	y = c & -4096
	aN = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aN == 25952916 {
		goto L
	}
	aW = aN
M:
	aX = aW + int32(uint32(c)>>6)&60
	cp = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = int32(int64(cp) | int64(int32(1)<<(uint(int32(uint32(c)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(x)+240)) = c
	goto b
a:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[29]))
	if ae == ad {
		G = ad
		goto j
	}
	af = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if a5 == af {
		G = af
		goto j
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if a6&128 != 0 {
		goto N
	}
	ag = 1
O:
	G = ag
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	ah = Fn5881(m, l0, a2, a7, a8, k, a9)
	a = m.M
	b = m.StepsLeft
	ai = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aj
	if ah != 0 {
		goto P
	}
	am = aj
	an = ai
	c = X
Q:
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	m.G0 = h + 16
	goto x
s:
	k = 2
	l = e
	goto a
i:
	k = 16
	l = ac
	goto a
o:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if 16 < uint32(ab) {
		ac = 25
		goto i
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[31]))))
	e = a4
	goto p
v:
	k = 12
	l = e
	goto a
u:
	k = 8
	l = e
	goto a
r:
	k = 7
	l = e
	goto a
t:
	k = 6
	l = e
	goto a
q:
	k = 4
	l = e
	goto a
N:
	ag = 2
	goto O
P:
	ak = 1
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if ba != 0 {
		t = ak
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[29]))
	if al == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if bb == 0 {
		goto k
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if bc&16 == 0 {
		t = ak
		goto h
	}
k:
	if F == 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	t = bd & 1
h:
	m.StepsLeft = b - 1
	be = Fn1633(m, l0, (l+G)&255, t, h+12, F)
	a = m.M
	b = m.StepsLeft
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = bg
	an = bf
	c = be
	goto Q
R:
	t = 0
	goto h
y:
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+68))
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn+172)))
	if bm != bo {
		goto d
	}
	goto z
g:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bu != 1 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if bv != 0 {
		goto e
	}
	if ap != 0 {
		goto S
	}
T:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = c
	bx = *(*int32)(unsafe.Add(a, uint32(d)+172))
	by = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bx) < uint32(by) {
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if bz == 0 {
		goto U
	}
V:
	i = *(*int32)(unsafe.Add(a, uint32(d)+256))
	av = *(*int32)(unsafe.Add(a, uint32(i)+144))
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+968))
	if bD == 3 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+204))
	if bE != 99 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(i)+20))
	J = bG - 1
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(aw) <= uint32(J) {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+J<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(i))) = bI - -1048576
	bJ = *(*int32)(unsafe.Add(a, uint32(av)))
	K = *(*int32)(unsafe.Add(a, uint32(bJ)+68))
	bK = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(K)+1260)), base.Ui32(int32(1))))
	bL = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+1276)), uint32(bL))
	m.StepsLeft = b - 1
	Fn7353(m, K)
	a = m.M
	b = m.StepsLeft
l:
	goto e
A:
	if w != 2 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+196))
	I = bs + 2
	goto B
C:
	at = as
	goto D
S:
	m.StepsLeft = b - 1
	bw = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto w
	}
	goto T
U:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(au)
	bA = *(*int32)(unsafe.Add(a, uint32(d)+252))
	bB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bA)+2284)), base.Ui32(au)))
	goto V
W:
	m.StepsLeft = b - 1
	Fn10874(m, J, aw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if ax != 0 {
		goto X
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = bP
Y:
	aZ = *(*int64)(unsafe.Add(a, uint32(ay)))
	if aZ&-4294967296 == -523986010112 {
		goto Z
	}
	p = base.I32_wrap_i64(aZ)
	az = 0
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c)))))
	aB = *(*int32)(unsafe.Add(a, uint32(aA&-1048576)+32))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)+8))))
	if base.B2i32(p == az)|base.B2i32(bQ == az) != 0 {
		f = p
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aA)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aC = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if aC == 0 {
		f = p
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	if aD != 0 {
		aK = p
		aL = aD
		aM = aB
		goto I
	}
	f = p
	goto c
X:
	ay = u
	goto Y
Z:
	f = 0
	goto c
F:
	aE = u
	goto G
H:
	f = 0
	goto c
J:
	bZ = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if bZ != 0 {
		goto b
	}
	goto K
L:
	N = x + 232
	b1 = *(*int32)(unsafe.Add(a, uint32(y&-1048576)+32))
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	if b2 == 0 {
		goto aa
	}
	z = *(*int32)(unsafe.Add(a, uint32(N)))
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if uint32(b3) <= 71 {
		goto ab
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(A)+4))
	P = (0-O)&7 + O
	Q = P + 72
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if base.B2i32(uint32(b5) < uint32(Q))|base.B2i32(uint32(Q) < uint32(O)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Q
	if P != 0 {
		s = P
		goto ac
	}
m:
	m.StepsLeft = b - 1
	b6 = Fn2611(m, z, 72)
	a = m.M
	b = m.StepsLeft
	R = b6
ad:
	if R == 0 {
		goto ae
	}
	s = R
ac:
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	base.MemoryFill(m, s+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	B = *(*int32)(unsafe.Add(a, uint32(N)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C != 0 {
		goto af
	}
ag:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if b8 == 0 {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	D = b9
n:
	aO = 0
	if D != 0 {
		goto ah
	}
	aS = aO
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if uint32(aS) < uint32(cb) {
		goto f
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[33]))))
	if cc == 0 {
		goto aj
	}
ak:
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+144))
	cf = *(*int32)(unsafe.Add(a, uint32(aU)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+968))
	if cg == 3 {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)+204))
	if ch != 99 {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	T = cj - 1
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(aV) <= uint32(T) {
		goto al
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+T<<2)))
	*(*int32)(unsafe.Add(a, uint32(j)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(j))) = cl - -1048576
	cm = *(*int32)(unsafe.Add(a, uint32(aU)))
	U = *(*int32)(unsafe.Add(a, uint32(cm)+68))
	cn = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(U)+1260)), base.Ui32(int32(1))))
	co = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U)+1276)), uint32(co))
	m.StepsLeft = b - 1
	Fn7353(m, U)
	a = m.M
	b = m.StepsLeft
f:
	V = s
am:
	if V == 0 {
		goto b
	}
	aW = V
	goto M
aa:
	V = 0
	goto am
al:
	m.StepsLeft = b - 1
	Fn10874(m, T, aV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	b4 = Fn2612(m, z, 72)
	a = m.M
	b = m.StepsLeft
	R = b4
	goto ad
af:
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if S != C {
		D = S
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if b7 != C+16 {
		D = S
		goto n
	}
	goto ag
ah:
	E = D
	aP = aO
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aQ = ca + (aP - E) - 16
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if aR != 0 {
		E = aR
		aP = aQ
		goto an
	}
	aS = aQ
	goto ai
aj:
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[33]))) = uint8(aT)
	cd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	ce = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cd)+2284)), base.Ui32(aT)))
	goto ak
}
func Fn2660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aA = Fn3324(m, O, c+31, z)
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
	aD = Fn3324(m, O, c+31, A)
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
	a3 = Fn2682(m, l0, p, r, c+8, s)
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
	aL = *(*int32)(unsafe.Add(a, uint32(o&65535*12)+uint32(_consts[36])))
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
	be = Fn2683(m, l0, d, l1, at, au, p, as, au, l4, base.B2i32(r == 13))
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
func Fn2751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, f, ab, ac, g, s, t, u, ad, ae, v, w, af, ag, h int32
	var ah, ai, i, x, y, z, aj, ak, A, B, al, am, j, an, ao, k int32
	var C, D, E, ap, aq, F, G, ar, as, l, at, au, n, H, I, J int32
	var av, aw, K, L, ax, N, ay, Y, az, o, aA, aB, p, O, P, Q int32
	var aC, aD, R, S, aE, aF, q, aG, aH, r, T, U, V, aI, aJ, W int32
	var X, aK, d, c, e, aL, aM, aN, aO int32
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	switch Z - 1014 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	case 5:
		goto r
	case 16:
		goto s
	}
t:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if uint32(aG) <= 19 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	U = (0-T)&7 + T
	V = U + 20
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if base.B2i32(uint32(aI) < uint32(V))|base.B2i32(uint32(V) < uint32(T)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = V
	if U != 0 {
		X = U
		goto d
	}
c:
	m.StepsLeft = b - 1
	aJ = Fn2611(m, q, 20)
	a = m.M
	b = m.StepsLeft
	W = aJ
v:
	if W != 0 {
		X = W
		goto d
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN)+73)) = uint8(aO)
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aM = aL & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(e)<<32
	m.StepsLeft = b
	return c
r:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	Y = ay - 1014
	if base.B2i32(6 < uint32(Y))|base.B2i32(int32(1)<<(uint(Y)%32)&85 == 0) != 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(N)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if uint32(aA) <= 19 {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = (0-O)&7 + O
	Q = P + 20
	aC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if base.B2i32(uint32(aC) < uint32(Q))|base.B2i32(uint32(Q) < uint32(O)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Q
	if P != 0 {
		S = P
		goto f
	}
e:
	m.StepsLeft = b - 1
	aD = Fn2611(m, o, 20)
	a = m.M
	b = m.StepsLeft
	R = aD
x:
	if R != 0 {
		S = R
		goto f
	}
	goto b
q:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(at) <= 19 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = (0-H)&7 + H
	J = I + 20
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(av) < uint32(J))|base.B2i32(uint32(J) < uint32(H)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = J
	if I != 0 {
		L = I
		goto h
	}
g:
	m.StepsLeft = b - 1
	aw = Fn2611(m, l, 20)
	a = m.M
	b = m.StepsLeft
	K = aw
z:
	if K != 0 {
		L = K
		goto h
	}
	goto b
p:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(an) <= 19 {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+4))
	D = (0-C)&7 + C
	E = D + 20
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(ap) < uint32(E))|base.B2i32(uint32(E) < uint32(C)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = E
	if D != 0 {
		G = D
		goto j
	}
i:
	m.StepsLeft = b - 1
	aq = Fn2611(m, j, 20)
	a = m.M
	b = m.StepsLeft
	F = aq
B:
	if F != 0 {
		G = F
		goto j
	}
	goto b
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(ah) <= 19 {
		goto C
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = (0-x)&7 + x
	z = y + 20
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if base.B2i32(uint32(aj) < uint32(z))|base.B2i32(uint32(z) < uint32(x)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	if y != 0 {
		B = y
		goto l
	}
k:
	m.StepsLeft = b - 1
	ak = Fn2611(m, h, 20)
	a = m.M
	b = m.StepsLeft
	A = ak
D:
	if A != 0 {
		B = A
		goto l
	}
	goto b
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if uint32(ab) <= 19 {
		goto E
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = (0-s)&7 + s
	u = t + 20
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(uint32(ad) < uint32(u))|base.B2i32(uint32(u) < uint32(s)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	if t != 0 {
		w = t
		goto n
	}
m:
	m.StepsLeft = b - 1
	ae = Fn2611(m, f, 20)
	a = m.M
	b = m.StepsLeft
	v = ae
F:
	if v != 0 {
		w = v
		goto n
	}
	goto b
n:
	af = 1064
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(af)
	d = l2
	c = w
	e = aa
	goto a
E:
	m.StepsLeft = b - 1
	ac = Fn2612(m, f, 20)
	a = m.M
	b = m.StepsLeft
	v = ac
	goto F
l:
	al = 1065
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(al)
	d = l2
	c = B
	e = ag
	goto a
C:
	m.StepsLeft = b - 1
	ai = Fn2612(m, h, 20)
	a = m.M
	b = m.StepsLeft
	A = ai
	goto D
j:
	ar = 1065
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(ar)
	d = l2
	c = G
	e = am
	goto a
A:
	m.StepsLeft = b - 1
	ao = Fn2612(m, j, 20)
	a = m.M
	b = m.StepsLeft
	F = ao
	goto B
h:
	ax = 1066
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(ax)
	d = l2
	c = L
	e = as
	goto a
y:
	m.StepsLeft = b - 1
	au = Fn2612(m, l, 20)
	a = m.M
	b = m.StepsLeft
	K = au
	goto z
f:
	aE = 1067
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(aE)
	d = N
	c = S
	e = az
	goto a
w:
	m.StepsLeft = b - 1
	aB = Fn2612(m, o, 20)
	a = m.M
	b = m.StepsLeft
	R = aB
	goto x
d:
	aK = 1068
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(aK)
	d = l2
	c = X
	e = aF
	goto a
u:
	m.StepsLeft = b - 1
	aH = Fn2612(m, q, 20)
	a = m.M
	b = m.StepsLeft
	W = aH
	goto v
}
func Fn3152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, c, ao, l, C, n, ap, g, h, aq, i, o, d, W, ar, as int32
	var at, X, au, p, Y, q, D, Z, r, e, s, E, av, F, f, aw int32
	var aa, ax, ay, G, H, az, aA, aB, aC, aD, aE, aF, aG, t, I, aH int32
	var u, J, ab, v, w, aI, ac, ad, K, aJ, L, N, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, x, O, aS, P, Q, aT, y, z, aU, R, ae, af int32
	var aV, ag, S, T, j, aW, ah, U, aX, aY, ai, aj, k, A, aZ, V int32
	var ak, al, am, a0, B, a1 int32
	var a2, a3, a4 int64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if an == 1 {
		goto n
	}
o:
	m.StepsLeft = b
	return 1
p:
	am = 0
	a0 = m.G0
	B = a0 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(B))) = am
	m.StepsLeft = b - 1
	a1 = Fn10873(m, 8584077, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = a1
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c != 0 {
		goto r
	}
	l = 0
s:
	C = c + l<<2
	n = C + l*84
	if c == 0 {
		i = C
		o = 0
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1 < uint32(ap) {
		goto t
	}
	g = c + 4
	h = l<<2 + c + 84
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(h) {
		i = h
		o = g
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aq) < 2 {
		g = g + 4
		h = h + 84
		goto u
	}
	i = h
	o = g
b:
	if i != n {
		goto v
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = 1
	m.StepsLeft = b - 1
	Fn3153(m, ak, ak+V*12, base.I32_clz(V)<<(uint(al)%32)^62, al)
	a = m.M
	b = m.StepsLeft
	goto o
r:
	l = int32(1) << (uint(32-ao) % 32)
	goto s
t:
	i = C
	o = c
	goto b
v:
	d = i
	W = o
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if ar == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if as == 0 {
		goto i
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	if at == 0 {
		goto q
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(d)+72))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X == au {
		goto z
	}
	ah = X
A:
	U = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	if U == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = 12
	aj = aY + U*ai
	*(*int64)(unsafe.Add(a, uint32(aj-8))) = a2
	*(*int32)(unsafe.Add(a, uint32(aj-ai))) = aX
i:
	k = d + 84
	A = W + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(k) {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aZ) < 2 {
		k = k + 84
		A = A + 4
		goto B
	}
C:
	if k != n {
		d = k
		W = A
		goto y
	}
	goto w
z:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = l1 + 16
	if p == Y {
		r = 10
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		r = 1
		goto j
	}
	if 89478485 < uint32(q) {
		goto D
	}
	D = 1
	Z = q * 24
	r = q<<(uint(D)%32) | base.B2i32(11 < uint32(D<<(uint(0-base.I32_clz(Z-D))%32)-Z))
j:
	e = r * 12
	m.StepsLeft = b - 1
	s = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if p != Y {
		goto E
	}
	if s != 0 {
		u = s
		J = p
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E&1 != 0 {
		goto F
	}
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+73)) = uint8(av)
	j = 0
a:
	if j == 0 {
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = aW
	goto A
c:
	j = T
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = S
	T = 1
	goto c
E:
	if s == 0 {
		goto H
	}
	P = s
	Q = p
I:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aT == 0 {
		goto J
	}
	y = P
	z = Q
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aU
	a4 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(y))) = a4
	R = 12
	ae = z + R
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ae) < uint32(af+aV*R) {
		y = y + R
		z = ae
		goto K
	}
	ag = af
L:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	S = P
	goto d
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		S = u
		goto d
	}
	v = u
	w = J
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aI
	a3 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = a3
	ac = 12
	ad = w + ac
	if uint32(ad) < uint32(J+ab*12) {
		v = v + ac
		w = ad
		goto M
	}
	S = u
	goto d
F:
	G = 0
	H = E & -2
	az = *(*int32)(unsafe.Add(a, uint32(H)+112))
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA+172)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+112))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+968))
	if aD != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, az+832)
	a = m.M
	b = m.StepsLeft
	switch G {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
D:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F&1 == 0 {
		ay = 1
		*(*uint8)(unsafe.Add(a, uint32(F)+74)) = uint8(ay)
		j = 0
		goto a
	}
	f = F & -2
	if f != 0 {
		goto Q
	}
R:
	j = 0
	goto a
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+160))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = aw + aa
	m.StepsLeft = b - 1
	Fn1069(m, f, 129, 0)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(f)+160))
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = ax - aa
	goto R
S:
	if I == 0 {
		T = G
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = I
	J = aH
	goto k
l:
	goto S
e:
	I = 0
	goto l
f:
	if t != 0 {
		I = t
		goto l
	}
	if H == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, H)
	a = m.M
	b = m.StepsLeft
	goto e
N:
	m.StepsLeft = b - 1
	aG = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	t = aG
	goto f
P:
	m.StepsLeft = b - 1
	aF = Fn1064(m, G, e)
	a = m.M
	b = m.StepsLeft
	t = aF
	goto f
O:
	m.StepsLeft = b - 1
	aE = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	t = aE
	goto f
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K&1 == 0 {
		goto T
	}
	L = 0
	N = K & -2
	aK = *(*int32)(unsafe.Add(a, uint32(N)+112))
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL+172)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+968))
	if aO != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3511(m, aK+832)
	a = m.M
	b = m.StepsLeft
	switch L {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+73)) = uint8(aJ)
	j = 0
	goto a
X:
	if O == 0 {
		T = L
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = O
	Q = aS
	goto I
m:
	goto X
g:
	O = 0
	goto m
h:
	if x != 0 {
		O = x
		goto m
	}
	if N == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6684(m, N)
	a = m.M
	b = m.StepsLeft
	goto g
U:
	m.StepsLeft = b - 1
	aR = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	x = aR
	goto h
W:
	m.StepsLeft = b - 1
	aQ = Fn1064(m, L, e)
	a = m.M
	b = m.StepsLeft
	x = aQ
	goto h
V:
	m.StepsLeft = b - 1
	aP = Fn1063(m, e, 1)
	a = m.M
	b = m.StepsLeft
	x = aP
	goto h
J:
	ag = Q
	goto L
G:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b
	return 1
}
func Fn3262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a7, c, af, e, a8, w, a9, x, ba, bb, bc, bd, be, j, bf int32
	var bg, bh, bi, bj, k, bk, ag, g, d, bl, ah, ai, h, aj, l, ak int32
	var y, al, z, am, an, A, bm, bn, ao, B, C, ap, D, aq, ar, as int32
	var bo, f, E, F, G, H, at, au, I, bp, av, aw, ax, n, bq, ay int32
	var az, J, K, br, bs, aA, aB, bt, aC, bu, aD, L, N, aE, O, aF int32
	var aG, bv, aH, aI, bw, aJ, o, aK, aL, aM, aN, p, P, aO, Q, R int32
	var aP, aQ, S, aR, aS, aT, T, aU, U, V, W, bx, aV, aW, X, aX int32
	var by, aY, aZ, bz, bA, bB, a0, bC, bD, Y, Z, a1, bE, a2, q, r int32
	var s, aa, bF, a3, ab, a4, a5, bG, bH, bI, bJ, ac int32
	var a6, bK, bL, bM, ad, ae, bN, bO, t, u, bP, v int64
	i = 0
	a7 = m.G0
	c = a7 - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l3
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if af != 0 {
		d = af
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if w == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+140))
	k = *(*int32)(unsafe.Add(a, uint32(bj+w<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = w - 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+392)))
	if bk == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ag == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
g:
	base.MemoryFill(m, k, int32(0), int32(393))
	g = k
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	if g != 0 {
		d = g
		goto f
	}
	ac = 0
i:
	m.G0 = c + 48
	m.StepsLeft = b
	return ac
b:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if bl != 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = aw << 4
	if aw != 0 {
		goto r
	}
s:
	az = i
	J = ax | 8
t:
	K = J + d
	if az != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l2
	if J == 392 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = l2
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_u(l3)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if bC == 0 {
		goto w
	}
	goto b
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = a9 + 1
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ba) < uint32(x) {
		goto x
	}
y:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if uint32(bc) < uint32(x) {
		goto z
	}
A:
	m.StepsLeft = b - 1
	j = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		base.MemoryFill(m, j, int32(0), int32(400))
		bf = *(*int32)(unsafe.Add(a, uint32(e)))
		bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(bf+bg<<2))) = j
		bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = bh + 1
		g = j
		goto h
	}
j:
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(a8)+73)) = uint8(bi)
	g = 0
	goto h
x:
	m.StepsLeft = b - 1
	bb = Fn2953(m, e, 1)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto j
	}
	goto y
z:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+144))
	m.StepsLeft = b - 1
	be = Fn2953(m, e+140, x-bd)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto j
	}
	goto A
c:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(bI)+73)) = uint8(bJ)
	ac = 0
	goto i
a:
	ac = 1
	goto i
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l2
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+392)))
	if bG == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bH = Fn3261(m, a5, c+16, c+40, c+36)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		goto c
	}
	goto a
l:
	if ab != 0 {
		goto B
	}
	a4 = a3
C:
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = base.I64_extend_i32_u(l3)
	goto a
d:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	if q == aa {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(bF) < 2 {
		goto k
	}
	a3 = 0
	ab = s
	goto l
e:
	Y = base.I32_wrap_i64(int64(uint64(v) >> 32))
	Z = base.I32_wrap_i64(v)
	if Z == 0 {
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1 < uint32(bE) {
		goto E
	}
	a2 = 0
F:
	q = Z
	r = Y
	s = a2
	goto d
q:
	ah = -2
	ai = l2 * -1640531527
	if uint32(ai) <= 1 {
		goto G
	}
	h = ai & ah
H:
	aj = 0
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == aj {
		q = i
		r = i
		s = aj
		goto d
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(d)))
	ak = base.I32_wrap_i64(a6) & 255
	y = int32(uint32(h) >> (uint(ak) % 32))
	al = 2
	z = l + y<<(uint(al)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	am = 32 - ak
	an = l + int32(1)<<(uint(am)%32)<<(uint(al)%32) + y<<4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto I
	}
	if A&-2 != h {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	if l2 != bm {
		goto m
	}
	bL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	v = bL
	goto e
G:
	h = ah
	goto H
I:
	bK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	v = bK
	goto e
m:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bn)
	ao = -1
	bM = *(*int64)(unsafe.Add(a, uint32(c)+40))
	B = l
	C = 1
	ap = y
	D = A
	aq = z
	ar = i
	ad = a6
	ae = bM
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = c + 40
	if ar != 0 {
		f = B
		E = as
		t = ad
		u = ae
		F = 1
		goto n
	}
	if D == 1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = D | 1
	bO = *(*int64)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = bo
	E = c + 8
	t = bO
	u = ae
	F = 0
n:
	G = (C + ap) & int32(int64(ao<<(uint(am)%32))^int64(ao))
	H = f + G<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	if f != 0 {
		goto L
	}
	at = 0
M:
	au = f + at<<2 + G<<4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		goto N
	}
	av = E
O:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = u
	bP = *(*int64)(unsafe.Add(a, uint32(av)))
	v = bP
	goto e
K:
	bN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	f = B
	E = as
	t = ad
	u = bN
	F = 1
	goto n
L:
	at = int32(1) << (uint(32-base.I32_wrap_i64(t)&255) % 32)
	goto M
o:
	B = f
	C = C + 1
	ap = G
	D = I
	aq = H
	ar = F
	ad = t
	ae = u
	goto J
N:
	if I&-2 != h {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(au)))
	if l2 != bp {
		goto o
	}
	av = c + 8
	goto O
P:
	az = 1
	J = n + 8
	goto t
r:
	n = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n+(d+8))))
	if l2 == bq {
		goto P
	}
	ay = n + 16
	if ax != ay {
		n = ay
		goto Q
	}
	goto s
u:
	a3 = K
	ab = 0
	goto l
v:
	m.StepsLeft = b - 1
	br = Fn2773(m, d)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+392)))
	if bs == 0 {
		goto b
	}
	aA = c + 40
	aB = 0
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	L = 32 - aD
	N = int32(1) << (uint(L) % 32)
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE != 0 {
		goto R
	}
	O = aB
S:
	if uint32(int32(uint32(O*3)>>2)) <= uint32(aC+bu) {
		goto T
	}
	aJ = aD
	o = aE
	aK = L
	aL = N
U:
	aM = -2
	aN = bt * -1640531527
	if uint32(aN) <= 1 {
		goto V
	}
	p = aN & aM
W:
	P = int32(uint32(p) >> (uint(aJ) % 32))
	aO = 2
	Q = o + P<<(uint(aO)%32)
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(R) < uint32(aO) {
		goto X
	}
	aQ = -1
	S = 1
	aR = P
	aS = Q
	aT = R
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT | T
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = (S + aR) & int32(int64(aQ<<(uint(aK)%32))^int64(aQ))
	V = aU + U<<2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(T) < uint32(W) {
		S = S + T
		aR = U
		aS = V
		aT = W
		goto Y
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aV = V
	aW = W
	X = aU + int32(1)<<(uint(32-bx)%32)<<2 + U<<4
Z:
	aX = 1
	if aW == aX {
		goto aa
	}
	aZ = p
ab:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aZ
	bz = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bB + 1
	a0 = aX
ac:
	if a0 != 0 {
		goto a
	}
	goto c
R:
	O = N
	goto S
T:
	aF = 2
	if uint32(aC) < uint32(int32(uint32(O)>>(uint(aF)%32))) {
		goto ad
	}
	aG = N
ae:
	m.StepsLeft = b - 1
	bv = Fn2954(m, d, aG)
	a = m.M
	b = m.StepsLeft
	if bv == 2 {
		a0 = aB
		goto ac
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aI = 32 - aH
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = aH
	o = bw
	aK = aI
	aL = int32(1) << (uint(aI) % 32)
	goto U
ad:
	aG = aF << (uint(L) % 32)
	goto ae
V:
	p = aM
	goto W
X:
	if o != 0 {
		goto af
	}
	aP = 0
ag:
	aV = Q
	aW = R
	X = o + aP<<2 + P<<4
	goto Z
af:
	aP = aL
	goto ag
aa:
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by - aY
	aZ = p | aY
	goto ab
w:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
	goto a
D:
	a1 = 0
	q = a1
	r = Y
	s = a1
	goto d
E:
	a2 = Z
	goto F
B:
	a4 = ab
	goto C
}
func Fn3724(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, bE, c, bF, bG, K, bH, g, bI, bJ, L, av, bK, bL, N, O int32
	var bM, bN, aw, bO, ax, bP, f, bQ, bR, bS, bT, bU, bV, ay, n, P int32
	var bW, az, aA, o, aB, bX, aC, Q, p, h, bY, aD, bZ, d, aE, i int32
	var q, R, aF, S, r, b0, aG, aH, aI, aJ, s, aK, aL, aM, T, aN int32
	var aO, aP, U, t, u, aQ, b1, V, aR, aS, aT, v, aU, aV, b2, W int32
	var X, Y, aW, w, b3, aX, b4, b5, Z, x, j, b6, aY, b7, aa, e int32
	var aZ, k, y, ab, a0, ac, z, b8, a1, a2, a3, a4, A, a5, a6, a7 int32
	var ad, a8, a9, ba, ae, B, C, bb, b9, af, bc, bd, be, D, bf, bg int32
	var ca, ag, ah, ai, bh, E, cb, aj, cc, F, cd, bi, ce, cf, bj, ak int32
	var bk, G, cg, al, bl, bm, bn, ch, bo, bp, bq, am, H, br, ci, an int32
	var ao, bs, ap, cj, ck, bt, bu, l, aq, bv, I, bw, bx, cl, ar int32
	var J, by, bz, cm, bA, as, at, cn int64
	var bB, bC, bD float64
	_, _ = bL, cj
	au = 0
	bE = m.G0
	c = bE - 240
	m.G0 = c
	bF = base.AtomicLoad32_8u(m, int32(25953032), au)
	if bF&1 != 0 {
		goto c
	}
	bG = 25953032
	K = 0
	bH = m.G0
	g = bH - 32
	m.G0 = g
	bI = base.AtomicLoad32_8u(m, bG, K)
	if bI == K {
		goto k
	}
	aw = K
l:
	m.G0 = g + 32
	if aw == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[37])) = 50000
	bO = 25953032
	ax = 0
	bP = m.G0
	f = bP - 48
	m.G0 = f
	bQ = 1
	base.AtomicStore32_8(m, bO, ax, bQ)
	m.StepsLeft = b - 1
	bR = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bR == ax {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 34359738368
	ay = c + 208
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ay
	n = au
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = n << 4
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[38]))))
	J = *(*int64)(unsafe.Add(a, uint32(l0+n<<3)))
	by = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[39]))))
	if az != 127 {
		goto o
	}
	as = by
p:
	if J == int64(-9223372036854775807-1) {
		goto a
	}
	if J != 9223372036854775807 {
		goto q
	}
	bC = math.Float64frombits(uint64(0x7ff0000000000000))
r:
	*(*float64)(unsafe.Add(a, uint32(c+48))) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8637602
	bX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bX
	aC = bW << 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	Q = c - -64
	m.StepsLeft = b - 1
	Fn11037(m, Q, c+32, 127, 8630195, 128)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn1018(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn1061(m, p+1)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto s
	}
t:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if aD == bZ {
		goto u
	}
	aX = aD
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(b4+aX<<2))) = h
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = b5 + 1
	if as == 0 {
		goto a
	}
	at = J - as
	cn = *(*int64)(unsafe.Add(a, _consts[37]))
	if at <= cn {
		goto a
	}
	if at != 9223372036854775807 {
		goto w
	}
	bD = math.Float64frombits(uint64(0x7ff0000000000000))
x:
	*(*float64)(unsafe.Add(a, uint32(c+16))) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8461302
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 2
	Z = c - -64
	m.StepsLeft = b - 1
	Fn11037(m, Z, c, 127, 8630195, 128)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	x = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn1061(m, x+1)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto y
	}
z:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+200))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if aY == b7 {
		goto A
	}
	bi = aY
B:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(ce+bi<<2))) = j
	cf = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = cf + 1
a:
	bj = n + 1
	if bj != 127 {
		n = bj
		goto n
	}
	ak = c + 196
	bk = 0
	G = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if G != 0 {
		goto C
	}
	am = bk
D:
	m.StepsLeft = b - 1
	H = Fn1061(m, am+1)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto h
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(H+am))) = uint8(br)
	if G == br {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ak)))
	an = ci
	ao = H
	bs = G
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(an)))
	if ap != 0 {
		goto F
	}
	bt = 0
G:
	bu = bs - 1
	if bu != 0 {
		an = an + 4
		ao = bt + ao
		bs = bu
		goto E
	}
h:
	l = H
b:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+196))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if bv != 0 {
		goto H
	}
	ar = aq
I:
	if ar != ay {
		goto J
	}
K:
	m.G0 = c + 240
	m.StepsLeft = b
	return l
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, g+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	bJ = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bJ != 0 {
		goto M
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if L&2 != 0 {
		goto N
	}
	O = L
O:
	if O != 1 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	bN = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto L
	}
	aw = base.B2i32(O != 1)
	goto l
N:
	av = L
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = av | 4
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(bK)
	m.StepsLeft = b - 1
	bL = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if N&2 != 0 {
		av = N
		goto R
	}
	O = N
	goto O
P:
	bM = 2
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(bM)
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bT = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(bT)
	m.StepsLeft = b - 1
	bU = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		goto T
	}
	if bS&4 != 0 {
		goto U
	}
V:
	m.G0 = f + 48
	goto c
U:
	m.StepsLeft = b - 1
	bV = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto S
	}
	goto V
W:
	cc = m.G0
	F = cc - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 127
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	m.StepsLeft = b - 1
	cd = Fn10873(m, 8584077, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = cd
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aA = az
	bz = by
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = aA & 255
	if 127 <= uint32(o) {
		goto W
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l0+o<<3)))
	bA = cm + bz
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o<<4)+uint32(_consts[42]))))
	if aB != 127 {
		aA = aB
		bz = bA
		goto X
	}
	as = bA
	goto p
q:
	bB = base.F64_mul(base.F64_div(base.F64_convert_i64_s(J), float64(1e+09)), float64(1000))
	if base.F64_ge(bB, float64(0.001)) == 0 {
		goto a
	}
	bC = bB
	goto r
s:
	if p != 0 {
		goto Y
	}
Z:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(h+p))) = uint8(bY)
	goto t
Y:
	base.MemoryCopy(m, h, Q, p)
	goto Z
A:
	e = c + 196
	aZ = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != c+208 {
		goto aa
	}
	m.StepsLeft = b - 1
	ab = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto ab
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a0 == 0 {
		goto i
	}
	ac = ab
	z = k
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	a1 = 4
	a2 = z + a1
	if uint32(a2) < uint32(k+a0<<2) {
		ac = ac + a1
		z = a2
		goto ac
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a3 == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	A = a4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	if a5 != 0 {
		goto ae
	}
af:
	a6 = A + 4
	if uint32(a6) < uint32(a4+a3<<2) {
		A = a6
		goto ad
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
ag:
	bh = 1
ah:
	E = bh
d:
	if E != 0 {
		goto ai
	}
	aj = 0
	if j == aj {
		l = aj
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	l = aj
	goto b
aj:
	aa = 0
	if h == aa {
		l = aa
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	l = aa
	goto b
u:
	d = c + 196
	aE = 0
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != c+208 {
		goto ak
	}
	m.StepsLeft = b - 1
	R = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto al
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aF == 0 {
		goto j
	}
	S = R
	r = i
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	aG = 4
	aH = r + aG
	if uint32(aH) < uint32(i+aF<<2) {
		S = S + aG
		r = aH
		goto am
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aI == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	s = aJ
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	if aK != 0 {
		goto ao
	}
ap:
	aL = s + 4
	if uint32(aL) < uint32(aJ+aI<<2) {
		s = aL
		goto an
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(d))) = R
aq:
	aW = 1
ar:
	w = aW
e:
	if w == 0 {
		goto aj
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aX = b3
	goto v
f:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	goto aq
as:
	T = 1
	aN = 0
	aO = 3
	aP = q << (uint(aO) % 32)
	U = q<<(uint(T)%32) | base.B2i32(uint32(aO) < uint32(T<<(uint(aN-base.I32_clz(aP-T))%32)-aP))
	m.StepsLeft = b - 1
	t = Fn1061(m, U<<2)
	a = m.M
	b = m.StepsLeft
	if t == aN {
		aW = aE
		goto ar
	}
	u = aE
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = u + i
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	*(*int32)(unsafe.Add(a, uint32(u+t))) = b1
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = V + aR<<2
	aT = u + 4
	if uint32(i+aT) < uint32(aS) {
		u = aT
		goto at
	}
	if aR == 0 {
		goto au
	}
	v = V
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	if aU != 0 {
		goto aw
	}
ax:
	aV = v + 4
	if uint32(aV) < uint32(aS) {
		v = aV
		goto av
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	W = b2
	X = t
	Y = U
	goto f
ay:
	m.StepsLeft = b - 1
	aM = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		W = i
		X = aM
		Y = 1
		goto f
	}
	w = 0
	goto e
ak:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == 0 {
		goto ay
	}
	if uint32(q) < 268435456 {
		goto as
	}
	w = 0
	goto e
al:
	w = 0
	goto e
ao:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto ap
au:
	W = V
	X = t
	Y = U
	goto f
aw:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto ax
w:
	bD = base.F64_mul(base.F64_div(base.F64_convert_i64_s(at), float64(1e+09)), float64(1000))
	goto x
y:
	if x != 0 {
		goto az
	}
aA:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+x))) = uint8(b6)
	goto z
az:
	base.MemoryCopy(m, j, Z, x)
	goto aA
g:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	goto ag
aB:
	ad = 1
	a8 = 0
	a9 = 3
	ba = y << (uint(a9) % 32)
	ae = y<<(uint(ad)%32) | base.B2i32(uint32(a9) < uint32(ad<<(uint(a8-base.I32_clz(ba-ad))%32)-ba))
	m.StepsLeft = b - 1
	B = Fn1061(m, ae<<2)
	a = m.M
	b = m.StepsLeft
	if B == a8 {
		bh = aZ
		goto ah
	}
	C = aZ
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = C + k
	b9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	*(*int32)(unsafe.Add(a, uint32(C+B))) = b9
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = af + bc<<2
	be = C + 4
	if uint32(k+be) < uint32(bd) {
		C = be
		goto aC
	}
	if bc == 0 {
		goto aD
	}
	D = af
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	if bf != 0 {
		goto aF
	}
aG:
	bg = D + 4
	if uint32(bg) < uint32(bd) {
		D = bg
		goto aE
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = ca
	ah = B
	ai = ae
	goto g
aH:
	m.StepsLeft = b - 1
	a7 = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		ag = k
		ah = a7
		ai = 1
		goto g
	}
	E = 0
	goto d
aa:
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == 0 {
		goto aH
	}
	if uint32(y) < 268435456 {
		goto aB
	}
	E = 0
	goto d
ab:
	E = 0
	goto d
ae:
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
	goto af
aD:
	ag = af
	ah = B
	ai = ae
	goto g
aF:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto aG
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bi = cb
	goto B
C:
	cg = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = cg
	bl = G
	bm = bk
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	if bn != 0 {
		goto aJ
	}
	bo = 0
aK:
	bp = bo + bm
	bq = bl - 1
	if bq != 0 {
		al = al + 4
		bl = bq
		bm = bp
		goto aI
	}
	am = bp
	goto D
aJ:
	m.StepsLeft = b - 1
	ch = Fn1018(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = ch
	goto aK
F:
	m.StepsLeft = b - 1
	cj = Fn1016(m, ao, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ck = Fn1018(m, ap)
	a = m.M
	b = m.StepsLeft
	bt = ck
	goto G
H:
	I = aq
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if bw != 0 {
		goto aM
	}
aN:
	bx = I + 4
	if uint32(bx) < uint32(aq+bv<<2) {
		I = bx
		goto aL
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ar = cl
	goto I
aM:
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	goto aN
J:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto K
}
func Fn3748(m *base.Module, l0 int32, l1 int32) {
	var bT uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bU, d, h, av, e, Q, bV, c, aw, bW, p, bX, R, ax, ay, az int32
	var bY, aA, bZ, b0, q, S, aB, aC, aD, b1, aE, b2, b3, r, T, aF int32
	var aG, aH, b4, aI, b5, U, b6, b7, V, b8, b9, aJ, W, aK, aL, aM int32
	var ca, cb, aN, X, aO, aP, cc, cd, aQ, ce, G, H, cf, aR, Y, aS int32
	var aT, cg, ch, aU, ci, Z, j, aV, cj, aa, aW, i, ab, I, aX, ck int32
	var aY, aZ, J, cl, a0, a1, a2, a3, ac, ad, ae, af, ag, cm, ah, K int32
	var cn, ai, aj, co, a4, ak, a5, cp, cq, cr, cs, a6, ct, al, a7, am int32
	var an, L, f, cu, s, cv, t, a8, a9, ba, cw, bb, cx, cy, cz, cA int32
	var u, v, bc, bd, be, cB, bf, cC, cD, cE, cF, w, x, bg, bh, bi int32
	var cG, bj, cH, cI, cJ, cK, o, ao, cL, N, y, bk, ap, cM, bl, z int32
	var O, bm, cN, cO, bn, bo, cP, cQ, bp, cR, cS, bq, cT, cU, cV, cW int32
	var aq, cX, cY, br, cZ, bs, c0, ar, bt, as, bu, c1, c2, bv, bw, c3 int32
	var bx, by, g, c4, A, c5, B, bz, bA, bB, c6, bC, c7, c8, c9, da int32
	var C, D, bD, bE, bF, db, bG, dc, dd, de, df, E, F, bH, bI, bJ int32
	var dg, bK, dh, di, dj, k, bL, l, bM, n, bN, P, dk, dl, dm, dn int32
	var do, dp, bO, bP, dq, dr, bQ, ds, dt, bR, du, dv, dw, dx, at, dy int32
	var dz, bS, dA int32
	var au, dB int64
	_, _, _, _, _, _ = cn, cX, cZ, c2, dy, dA
	bU = m.G0
	d = bU - 144
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = h + 3492
	e = h + 3296
	Q = d + 16
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	au = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = au
	bV = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bV
	c = d + 48
	aw = 4096
	bW = m.G0
	p = bW - 16
	m.G0 = p
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bX != 0 {
		goto h
	}
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b0 != 0 {
		goto o
	}
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b3 != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	m.G0 = p + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	V = b6 + b7
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = V
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(b8) < uint32(V) {
		goto s
	}
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b9 != 0 {
		goto u
	}
v:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cb != 0 {
		goto w
	}
x:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if aQ != 0 {
		goto y
	}
z:
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	G = h + 3304
	H = d + 56
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cf != 0 {
		goto A
	}
B:
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ch
	if aU != 0 {
		goto C
	}
D:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ci
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	*(*int64)(unsafe.Add(a, uint32(h)+3468)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(h)+3464))
	*(*int32)(unsafe.Add(a, uint32(h)+3464)) = 0
	dB = *(*int64)(unsafe.Add(a, uint32(h)+3456))
	*(*int64)(unsafe.Add(a, uint32(h)+3456)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 112
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 34359738368
	aV = *(*int32)(unsafe.Add(a, uint32(h)+3484))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	cj = *(*int32)(unsafe.Add(a, uint32(h)+3488))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cj
	aa = *(*int32)(unsafe.Add(a, uint32(h)+3480))
	if av != aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	aW = aV << 2
	if aW == 0 {
		goto i
	}
	base.MemoryCopy(m, Q, aa, aW)
i:
	*(*int32)(unsafe.Add(a, uint32(h)+3480)) = av
	*(*int64)(unsafe.Add(a, uint32(h)+3484)) = 34359738368
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = 0
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = I & 128
	ck = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = I & 15
	if aY == ab {
		ad = ab
		ae = ab
		goto b
	}
	aZ = m.G1
	J = aZ + 52
	cl = *(*int32)(unsafe.Add(a, uint32(J)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cl != a0&1073741823 {
		ai = 63
		goto c
	}
	if I&3 != 1 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if a1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = a1 - 1
	aj = 0
F:
	if aj == 0 {
		goto G
	}
	cO = m.G1
	bn = 40
	*(*int32)(unsafe.Add(a, uint32(cO+bn))) = aj
	bo = 8530192
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+bn)))
	m.StepsLeft = b - 1
	bp = Fn927(m, cQ)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, _consts[44]))
	if cR < 0 {
		goto H
	}
	m.StepsLeft = b - 1
	cS = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bq = cS
I:
	cT = *(*int32)(unsafe.Add(a, _consts[45]))
	cU = *(*int32)(unsafe.Add(a, _consts[46]))
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if cV == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	cW = Fn1018(m, bo)
	a = m.M
	b = m.StepsLeft
	aq = 25925896
	m.StepsLeft = b - 1
	cX = Fn985(m, bo, cW, 1, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aq)
	a = m.M
	b = m.StepsLeft
J:
	m.StepsLeft = b - 1
	cY = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	br = 25925896
	m.StepsLeft = b - 1
	cZ = Fn985(m, bp, cY, 1, br)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, br)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = cU
	*(*int32)(unsafe.Add(a, _consts[45])) = cT
	if base.B2i32(bq == 0) == 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dp = m.G1
	bO = 40
	*(*int32)(unsafe.Add(a, uint32(dp+bO))) = bx
	bP = 8530256
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq+bO)))
	m.StepsLeft = b - 1
	bQ = Fn927(m, dr)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, _consts[44]))
	if ds < 0 {
		goto N
	}
	m.StepsLeft = b - 1
	dt = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bR = dt
O:
	du = *(*int32)(unsafe.Add(a, _consts[45]))
	dv = *(*int32)(unsafe.Add(a, _consts[46]))
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if dw == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	dx = Fn1018(m, bP)
	a = m.M
	b = m.StepsLeft
	at = 25925896
	m.StepsLeft = b - 1
	dy = Fn985(m, bP, dx, 1, at)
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
P:
	m.StepsLeft = b - 1
	dz = Fn1018(m, bQ)
	a = m.M
	b = m.StepsLeft
	bS = 25925896
	m.StepsLeft = b - 1
	dA = Fn985(m, bQ, dz, 1, bS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = dv
	*(*int32)(unsafe.Add(a, _consts[45])) = du
	if base.B2i32(bR == 0) == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.G0 = d + 144
	m.StepsLeft = b
	return
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ax
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if az != 0 {
		goto T
	}
	aA = ay
U:
	if aA == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, R)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bZ != 0 {
		goto h
	}
	goto n
T:
	m.StepsLeft = b - 1
	Fn2133(m, az)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bY
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto W
o:
	q = d + 56
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aB
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aD != 0 {
		goto Y
	}
	aE = aC
Z:
	if aE == 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, S)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b2 != 0 {
		goto X
	}
	goto p
Y:
	m.StepsLeft = b - 1
	Fn2133(m, aD)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = b1
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto ab
q:
	r = d + 64
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aF
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aH != 0 {
		goto ad
	}
	aI = aG
ae:
	if aI == 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, T)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b5 != 0 {
		goto ac
	}
	goto r
ad:
	m.StepsLeft = b - 1
	Fn2133(m, aH)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	aI = b4
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto ag
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	goto t
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	if W != 0 {
		goto ah
	}
	aL = d + 64
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aJ
	if aM == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2133(m, aM)
	a = m.M
	b = m.StepsLeft
d:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ca
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto v
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	if aK == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2133(m, aK)
	a = m.M
	b = m.StepsLeft
	goto d
w:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if X != 0 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aP == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2133(m, aP)
	a = m.M
	b = m.StepsLeft
e:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto x
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aN
	if aO == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2133(m, aO)
	a = m.M
	b = m.StepsLeft
	goto e
y:
	m.StepsLeft = b - 1
	Fn2133(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	if Y != 0 {
		goto aj
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aR
	if aT == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2133(m, aT)
	a = m.M
	b = m.StepsLeft
f:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto B
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR
	if aS == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2133(m, aS)
	a = m.M
	b = m.StepsLeft
	goto f
C:
	m.StepsLeft = b - 1
	Fn2133(m, aU)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	goto i
k:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bs != 0 {
		goto ak
	}
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bx = Fn1044(m, c3)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q != by {
		goto am
	}
an:
	if j != 0 {
		goto ao
	}
ap:
	g = d + 48
	c4 = m.G0
	A = c4 - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c5 != 0 {
		goto l
	}
aq:
	da = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if da != 0 {
		goto ar
	}
as:
	df = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if df != 0 {
		goto at
	}
au:
	m.G0 = A + 16
	k = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	if k != 0 {
		goto av
	}
aw:
	l = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	if l != 0 {
		goto ax
	}
ay:
	n = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	if n != 0 {
		goto az
	}
aA:
	P = *(*int32)(unsafe.Add(a, uint32(h)+3300))
	if P != 0 {
		goto aB
	}
aC:
	dm = *(*int32)(unsafe.Add(a, uint32(h)+3308))
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)+3468))
	do = *(*int32)(unsafe.Add(a, uint32(h)+3484))
	if dn|do != 0 {
		goto a
	}
	goto S
c:
	aj = ai
	goto F
b:
	af = i + 4
aD:
	bT++
	if bT&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	cm = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(ag), base.Ui32(ad)))
	if ag != cm {
		goto aD
	}
	ah = 0
	if base.B2i32(aY == ah)|base.B2i32(aX == ah) == ah {
		goto aE
	}
aF:
	K = 0
	if base.B2i32(ck == K)&base.B2i32(K <= ag) != 0 {
		ai = K
		goto c
	}
	cn = base.AtomicNotify(m, af, int32(0), int32(1))
	ai = K
	goto c
j:
	if aX != 0 {
		goto aG
	}
aH:
	a2 = a0 << 1 & (I << 29) >> 31 & 2147483647
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ac
	if ac == aZ+124 {
		ad = a2
		ae = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ac-4))) = a3
	ad = a2
	ae = J
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = i + 16
	goto aH
aE:
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = 0
	goto aF
G:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if co != 0 {
		goto aI
	}
aJ:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	if j != 0 {
		goto aK
	}
	a7 = al
aL:
	am = a7 << 2
	an = j + am
	L = an + am
	f = d + 48
	cu = m.G0
	s = cu - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cv != 0 {
		goto m
	}
aM:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cA != 0 {
		goto aN
	}
aO:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cF != 0 {
		goto aP
	}
aQ:
	m.G0 = s + 16
	if j == 0 {
		N = al
		y = an
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1 < uint32(cK) {
		N = j
		y = an
		goto g
	}
	o = j + 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = o + am
	if uint32(L) <= uint32(ao) {
		N = o
		y = ao
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(cL) < 2 {
		o = o + 4
		goto aR
	}
	N = o
	y = ao
g:
	if y == L {
		goto k
	}
	bk = N
	ap = y
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
	bl = 4
	z = ap + bl
	O = bk + bl
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(L) <= uint32(z) {
		goto aU
	}
	bm = 4
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(cN) < 2 {
		z = z + bm
		O = O + bm
		goto aT
	}
aU:
	if z != L {
		bk = O
		ap = z
		goto aS
	}
	goto k
aI:
	a4 = 0
	ak = a4
	a5 = a4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+ak)))
	cr = *(*int32)(unsafe.Add(a, _consts[49]))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+324))
	m.StepsLeft = b - 1
	m.T0[cs].(func(*base.Module, int32))(m, cq)
	a = m.M
	b = m.StepsLeft
	a6 = a5 + 1
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a6) < uint32(ct) {
		ak = ak + 4
		a5 = a6
		goto aV
	}
	goto aJ
aK:
	a7 = int32(1) << (uint(32-base.I32_wrap_i64(dB)&255) % 32)
	goto aL
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if ba != 0 {
		goto aW
	}
	bb = a9
aX:
	if bb == 0 {
		goto aY
	}
aZ:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cx + (t - cy)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, t)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cz != 0 {
		goto m
	}
	goto aM
aW:
	m.StepsLeft = b - 1
	Fn2133(m, ba)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = cw
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto aZ
aN:
	u = d + 56
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bc
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if be != 0 {
		goto a1
	}
	bf = bd
a2:
	if bf == 0 {
		goto a3
	}
a4:
	cC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cC + (v - cD)
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, v)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cE != 0 {
		goto a0
	}
	goto aO
a1:
	m.StepsLeft = b - 1
	Fn2133(m, be)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	bf = cB
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto a4
aP:
	w = d + 64
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bi != 0 {
		goto a6
	}
	bj = bh
a7:
	if bj == 0 {
		goto a8
	}
a9:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = cH + (x - cI)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, x)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cJ != 0 {
		goto a5
	}
	goto aQ
a6:
	m.StepsLeft = b - 1
	Fn2133(m, bi)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	bj = cG
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto a9
H:
	bq = 0
	goto I
K:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto L
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = c0
	bt = bs << 2
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	bu = 1
	c1 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(as))), base.Ui32(bu)))
	if c1 == bu {
		goto bb
	}
bc:
	bv = 4
	bw = bt - bv
	if bw != 0 {
		ar = ar + bv
		bt = bw
		goto ba
	}
	goto al
bb:
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto bc
am:
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto ap
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bz
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bB != 0 {
		goto bd
	}
	bC = bA
be:
	if bC == 0 {
		goto bf
	}
bg:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c7 + (B - c8)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, B)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c9 != 0 {
		goto l
	}
	goto aq
bd:
	m.StepsLeft = b - 1
	Fn2133(m, bB)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = c6
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto bg
ar:
	C = d + 56
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bF != 0 {
		goto bi
	}
	bG = bE
bj:
	if bG == 0 {
		goto bk
	}
bl:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+36))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = dc + (D - dd)
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, D)
	a = m.M
	b = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if de != 0 {
		goto bh
	}
	goto as
bi:
	m.StepsLeft = b - 1
	Fn2133(m, bF)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(C)))
	bG = db
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto bl
at:
	E = d + 64
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bJ != 0 {
		goto bn
	}
	bK = bI
bo:
	if bK == 0 {
		goto bp
	}
bq:
	dh = *(*int32)(unsafe.Add(a, uint32(g)+36))
	di = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = dh + (F - di)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, F)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if dj != 0 {
		goto bm
	}
	goto au
bn:
	m.StepsLeft = b - 1
	Fn2133(m, bJ)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	bK = dg
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto bq
av:
	if k != 0 {
		goto br
	}
bs:
	goto aw
br:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 16
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if bL != 0 {
		goto bt
	}
bu:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2133(m, bL)
	a = m.M
	b = m.StepsLeft
	goto bu
ax:
	if l != 0 {
		goto bv
	}
bw:
	goto ay
bv:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 16
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if bM != 0 {
		goto bx
	}
by:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn2133(m, bM)
	a = m.M
	b = m.StepsLeft
	goto by
az:
	if n != 0 {
		goto bz
	}
bA:
	goto aA
bz:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 16
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if bN != 0 {
		goto bB
	}
bC:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn2133(m, bN)
	a = m.M
	b = m.StepsLeft
	goto bC
aB:
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	if dk != P {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if dl != P+16 {
		goto a
	}
	goto aC
N:
	bR = 0
	goto O
Q:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn3860(m *base.Module, l0 int32, l1 int32) {
	var F uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, l, c, a5, a6, f, a7, s, G, aa, a8, t, u, a9, ab, ac int32
	var ad, n, ba, ae, g, af, bb, bc, ag, ah, bd, H, ai, aj, be, bf int32
	var v, bg, ak, al, bh, I, bi, bj, bk, am, bl, w, o, bm, bn, bo int32
	var bp, bq, br, an, ao, bs, ap, x, bt, bu, bv, e, aq, bw, bx, by int32
	var bz, bA, bB, bC, J, y, bD, bE, K, p, ar, bF, bG, bH, as, bI int32
	var bJ, at, h, bK, bL, bM, au, z, i, bN, d, av, bO, q, bP, aw int32
	var j, ax, bQ, bR, ay, az, bS, L, aA, aB, bT, bU, A, bV, aC, aD int32
	var bW, N, bX, bY, bZ, b0, O, B, aE, b1, aF, aG, C, b2, aH, aI int32
	var aJ, aK, P, Q, R, aL, S, b3, T, D, b4, U, V, b5, r, b6 int32
	var aM, k, aN, b7, b8, aO, aP, b9, W, aQ, aR, ca, cb, E, cc, aS int32
	var aT, cd, X, ce, cf, cg, ch, aU, aV, ci, cj, aW, ck, cl, aX, cm int32
	var cn, co, cp, Y, cq, cr, aY, cs, ct, aZ, a0, cu, cv, a1, cw, cx int32
	var a2, cy, cz, cA, cB, Z, cC, cD, a3, cE int32
	var cF, cG, cH, cI, cJ int64
	_, _, _, _, _, _, _, _ = bk, bZ, b4, cg, cq, cs, cC, cE
	a4 = 0
	l = m.G0
	c = l + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a5 != 0 {
		goto o
	}
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if f != 0 {
		goto q
	}
	s = 0
r:
	G = f + s<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	aa = G + s<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	if f == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(a8) {
		goto l
	}
	t = f + 4
	u = s<<2 + f + 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aa) <= uint32(u) {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(a9) < 2 {
		t = t + 4
		u = u + 8
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
l:
	cF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cG
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ab)
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ac)
	ad = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	n = l + -56
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(n)+20)))
	if ba != ac {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cH = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = cH + 256
	g = *(*int32)(unsafe.Add(a, uint32(n)+16))
	af = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	ag = 32 - bc
	ah = int32(1) << (uint(ag) % 32)
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bd != 0 {
		goto u
	}
	H = 0
v:
	if uint32(af+bb) < uint32(int32(uint32(H*3)>>2)) {
		goto d
	}
	ai = 2
	if uint32(af) < uint32(int32(uint32(H)>>(uint(ai)%32))) {
		goto w
	}
	aj = ah
x:
	m.StepsLeft = b - 1
	be = Fn3862(m, g, aj)
	a = m.M
	b = m.StepsLeft
	if be != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3866(m, g)
	a = m.M
	b = m.StepsLeft
d:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+21)))
	if bf != 1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ak = bg << 2
	if 12 <= uint32(ak) {
		goto y
	}
	I = 4
z:
	bi = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bi == 0 {
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if int32(uint32(I)>>(uint(32-bj)%32)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bk = Fn3862(m, v, I)
	a = m.M
	b = m.StepsLeft
e:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if am == bl {
		goto m
	}
	w = am
	o = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bn)
	if bm == 0 {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	m.StepsLeft = b - 1
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, l1, w, 8397245)
	a = m.M
	b = m.StepsLeft
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if br == an {
		goto C
	}
	if ao == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ap = bs
D:
	x = *(*int32)(unsafe.Add(a, uint32(ap)))
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+4)))
	if bu&48 != 0 {
		h = o
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bv&1 != 0 {
		h = o
		goto a
	}
	e = x
E:
	F++
	if F&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if bw&48 != 0 {
		goto F
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by != 25437567 {
		goto G
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+672))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bA == bC {
		goto H
	}
	J = 0
	y = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if y == J {
		p = J
		goto b
	}
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if bD&1 != 0 {
		goto I
	}
	K = y
J:
	if K != 0 {
		e = K
		goto E
	}
	p = J
b:
	if p == x {
		goto K
	}
L:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(as)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(bI)+2320)) = uint8(as)
	h = o
a:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if bK == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	au = *(*int32)(unsafe.Add(a, uint32(c)+40))
	z = bM + 4
	i = bL + 8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	if uint32(au) <= uint32(i) {
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bN) < 2 {
		z = z + 4
		i = i + 8
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	if i != au {
		w = i
		o = h
		goto A
	}
	if h == 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	av = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto O
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if bO != 0 {
		goto P
	}
Q:
	O = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	aE = B & 128
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	aF = B & 15
	if aF == O {
		Q = O
		R = O
		goto g
	}
	aG = m.G1
	C = aG + 52
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if b2 != aH&1073741823 {
		U = 63
		goto h
	}
	if B&3 != 1 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if aI == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = aI - 1
	V = 0
R:
	if V != 0 {
		goto S
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if b5 == 0 {
		goto c
	}
m:
	r = l + -32
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+20)))
	if b6 != 1 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cJ = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = cJ + 256
	k = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	aO = 32 - b8
	aP = int32(1) << (uint(aO) % 32)
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if b9 != 0 {
		goto T
	}
	W = 0
U:
	if uint32(aN+b7) < uint32(int32(uint32(W*3)>>2)) {
		goto i
	}
	aQ = 2
	if uint32(aN) < uint32(int32(uint32(W)>>(uint(aQ)%32))) {
		goto V
	}
	aR = aP
W:
	m.StepsLeft = b - 1
	ca = Fn3862(m, k, aR)
	a = m.M
	b = m.StepsLeft
	if ca != 2 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3866(m, k)
	a = m.M
	b = m.StepsLeft
i:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+21)))
	if cb != 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aS = cc << 2
	if 12 <= uint32(aS) {
		goto X
	}
	X = 4
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if ce == 0 {
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if int32(uint32(X)>>(uint(32-cf)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cg = Fn3862(m, E, X)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
o:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(a6)
	goto p
q:
	s = int32(1) << (uint(32-a7) % 32)
	goto r
u:
	H = ah
	goto v
w:
	aj = ai << (uint(ag) % 32)
	goto x
y:
	al = 1
	bh = base.I32_div_u_s(ak|2, int32(3))
	I = al << (uint(0-base.I32_clz(bh-al)) % 32)
	goto z
f:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ct = m.G1
	aZ = 40
	*(*int32)(unsafe.Add(a, uint32(ct+aZ))) = V
	a0 = 8530192
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu+aZ)))
	m.StepsLeft = b - 1
	a1 = Fn927(m, cv)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, _consts[44]))
	if cw < 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	cx = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a2 = cx
aa:
	cy = *(*int32)(unsafe.Add(a, _consts[45]))
	cz = *(*int32)(unsafe.Add(a, _consts[46]))
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if cA == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cB = Fn1018(m, a0)
	a = m.M
	b = m.StepsLeft
	Z = 25925896
	m.StepsLeft = b - 1
	cC = Fn985(m, a0, cB, 1, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, Z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, Z)
	a = m.M
	b = m.StepsLeft
ab:
	m.StepsLeft = b - 1
	cD = Fn1018(m, a1)
	a = m.M
	b = m.StepsLeft
	a3 = 25925896
	m.StepsLeft = b - 1
	cE = Fn985(m, a1, cD, 1, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = cz
	*(*int32)(unsafe.Add(a, _consts[45])) = cy
	if base.B2i32(a2 == 0) == 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ch = m.G1
	aU = 40
	*(*int32)(unsafe.Add(a, uint32(ch+aU))) = av
	aV = 8530256
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci+aU)))
	m.StepsLeft = b - 1
	aW = Fn927(m, cj)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, _consts[44]))
	if ck < 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cl = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aX = cl
af:
	cm = *(*int32)(unsafe.Add(a, _consts[45]))
	cn = *(*int32)(unsafe.Add(a, _consts[46]))
	co = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if co == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	cp = Fn1018(m, aV)
	a = m.M
	b = m.StepsLeft
	Y = 25925896
	m.StepsLeft = b - 1
	cq = Fn985(m, aV, cp, 1, Y)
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
ag:
	m.StepsLeft = b - 1
	cr = Fn1018(m, aW)
	a = m.M
	b = m.StepsLeft
	aY = 25925896
	m.StepsLeft = b - 1
	cs = Fn985(m, aW, cr, 1, aY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[46])) = cn
	*(*int32)(unsafe.Add(a, _consts[45])) = cm
	if base.B2i32(aX == 0) == 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if ao == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn2560(m, bJ, l+-32)
	a = m.M
	b = m.StepsLeft
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(at)
	h = at
	goto a
B:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bo)
	ap = w
	goto D
F:
	p = e
	goto b
G:
	p = e
	goto b
H:
	p = e
	goto b
I:
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	K = bE & -8
	goto J
K:
	ar = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(ar)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+148))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		h = o
		goto a
	}
	goto L
P:
	q = l + -32
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+20)))
	if bP != 1 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cI = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = cI + 256
	j = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	ay = 32 - bR
	az = int32(1) << (uint(ay) % 32)
	bS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bS != 0 {
		goto aj
	}
	L = 0
ak:
	if uint32(ax+bQ) < uint32(int32(uint32(L*3)>>2)) {
		goto j
	}
	aA = 2
	if uint32(ax) < uint32(int32(uint32(L)>>(uint(aA)%32))) {
		goto al
	}
	aB = az
am:
	m.StepsLeft = b - 1
	bT = Fn3862(m, j, aB)
	a = m.M
	b = m.StepsLeft
	if bT != 2 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3866(m, j)
	a = m.M
	b = m.StepsLeft
j:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(q)+21)))
	if bU != 1 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aC = bV << 2
	if 12 <= uint32(aC) {
		goto an
	}
	N = 4
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bX == 0 {
		goto k
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if int32(uint32(N)>>(uint(32-bY)%32)) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bZ = Fn3862(m, A, N)
	a = m.M
	b = m.StepsLeft
k:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(b0)
	goto Q
aj:
	L = az
	goto ak
al:
	aB = aA << (uint(ay) % 32)
	goto am
an:
	aD = 1
	bW = base.I32_div_u_s(aC|2, int32(3))
	N = aD << (uint(0-base.I32_clz(bW-aD)) % 32)
	goto ao
h:
	V = U
	goto R
g:
	aL = d + 5332
ap:
	F++
	if F&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	b3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aL))), base.Ui32(S), base.Ui32(Q)))
	if S != b3 {
		goto ap
	}
	T = 0
	if base.B2i32(aF == T)|base.B2i32(aE == T) == T {
		goto aq
	}
ar:
	D = 0
	if base.B2i32(b1 == D)&base.B2i32(D <= S) != 0 {
		U = D
		goto h
	}
	b4 = base.AtomicNotify(m, aL, int32(0), int32(1))
	U = D
	goto h
n:
	if aE != 0 {
		goto as
	}
at:
	aJ = aH << 1 & (B << 29) >> 31 & 2147483647
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	if P == aG+124 {
		Q = aJ
		R = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(P-4))) = aK
	Q = aJ
	R = C
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = d + 5344
	goto at
aq:
	*(*int32)(unsafe.Add(a, uint32(R)+80)) = 0
	goto ar
T:
	W = aP
	goto U
V:
	aR = aQ << (uint(aO) % 32)
	goto W
X:
	aT = 1
	cd = base.I32_div_u_s(aS|2, int32(3))
	X = aT << (uint(0-base.I32_clz(cd-aT)) % 32)
	goto Y
ae:
	aX = 0
	goto af
ah:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ai
Z:
	a2 = 0
	goto aa
ac:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ad
}
func Fn4075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, j, p, U, B, V, W, q, k, C, i, X, D, Y, E int32
	var Z, aa, F, h, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, G, r, ar, as, at, H, au, f, I, av, aw, J int32
	var ax, K, s, ay, az, aA, aB, aC, aD, L, aE, e, l, t, N, aF int32
	var O, P, aG, Q, aH, u, aI, aJ, aK, aL, R, n, aM, aN, o, v int32
	var w, x, aO, aP, y, d, aQ, aR, aS, z, S, aT, aU, g, A, aV int32
	_, _, _, _, _, _ = Y, ag, ah, ak, aq, at
	T = m.G0
	c = T - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if j != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -4294967296
h:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if V == 1 {
		goto i
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		z = l2
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = L + 1
	if L&63 != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+1080))
	e = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	l = *(*int32)(unsafe.Add(a, uint32(e)+104))
	t = l + 1
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = t
	N = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if uint32(N) <= uint32(t) {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if uint32(c) <= uint32(aF) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = l
a:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if aK == 1 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	m.StepsLeft = b - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	z = aS
b:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != 0 {
		goto l
	}
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return z
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c + 4
	goto h
n:
	U = *(*int32)(unsafe.Add(a, uint32(p)+4))
	B = U + 1
	goto d
g:
	p = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	if p != 0 {
		goto n
	}
	B = -1
	goto d
i:
	W = m.G0
	q = W - 16
	m.G0 = q
	k = c + 4
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	i = *(*int32)(unsafe.Add(a, uint32(C)+20))
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 < X {
		goto o
	}
	F = C
p:
	h = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if ab == 1 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	ah = Fn3887(m, i, 8629136, 2)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	al = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if al == 1 {
		goto s
	}
t:
	G = 12
	r = q + G
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	as = *(*int32)(unsafe.Add(a, uint32(ar-G)))
	m.StepsLeft = b - 1
	at = Fn805(m, r, i+as+28)
	a = m.M
	b = m.StepsLeft
	H = 25946928
	au = m.G0
	f = au - 16
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if av != -1 {
		goto u
	}
v:
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	J = aw - 1
	ax = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(J) < uint32((ax-K)>>2) {
		goto w
	}
x:
	m.StepsLeft = b - 1
	Fn667(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	D = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Y = Fn3887(m, i, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	E = D + 1
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if E < Z {
		D = E
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = aa
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 31
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	ad = Fn3887(m, ac, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	af = Fn658(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ag = Fn3887(m, af, 8478658, 1)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	an = Fn3887(m, am, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	ap = Fn658(m, an, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aq = Fn3887(m, ap, 8478658, 1)
	a = m.M
	b = m.StepsLeft
	goto t
z:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, s, 10)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn659(m, i, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn651(m, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 16
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.StepsLeft = b - 1
	Fn605(m, H, f+8, 186)
	a = m.M
	b = m.StepsLeft
	goto v
A:
	m.G0 = f + 16
	goto z
w:
	s = *(*int32)(unsafe.Add(a, uint32(K+J<<2)))
	if s != 0 {
		goto A
	}
	goto x
B:
	aU = m.G0
	g = aU - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8402548
	A = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, A, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Fn973(m, aV, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = A
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if O != 0 {
		goto C
	}
D:
	u = 1
e:
	if uint32(N) <= uint32(t) {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e+92+u<<2)))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = l
	if uint32(aI) < uint32(c) {
		goto a
	}
F:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(aJ)
	goto a
C:
	P = 2
	aG = *(*int32)(unsafe.Add(a, uint32(e)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(aG)+568))
	if Q == 0 {
		u = P
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(O)+296))
	if aH != Q {
		u = P
		goto e
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = l
	goto F
k:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	n = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if uint32(aM) <= 43 {
		goto G
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	w = (0-v)&7 + v
	x = w + 44
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(uint32(aO) < uint32(x))|base.B2i32(uint32(x) < uint32(v)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = x
	if w != 0 {
		d = w
		goto H
	}
f:
	m.StepsLeft = b - 1
	aP = Fn2611(m, n, 44)
	a = m.M
	b = m.StepsLeft
	y = aP
I:
	if y == 0 {
		goto B
	}
	d = y
H:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = -65536
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 25407368
	z = d
	goto b
G:
	m.StepsLeft = b - 1
	aN = Fn2612(m, n, 44)
	a = m.M
	b = m.StepsLeft
	y = aN
	goto I
l:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aT
	goto m
}
func Fn4321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, a3, b, a4, a5, a6, a7, a8, a9, ba, f, bb, B, bc, T, bd int32
	var d, h, be, q, bf, r, C, U, V, W, X, bg, l, bh, bi, bj int32
	var Y, bk, bl, bm, i, bn, s, bo, t, D, Z, aa, ab, ac, bp, n int32
	var bq, br, bs, ad, bt, bu, bv, E, ae, F, bw, bx, by, G, bz, bA int32
	var u, bB, bC, af, bD, v, bE, ag, bF, H, bG, ah, ai, bH, aj, ak int32
	var al, bI, o, bJ, am, bK, an, ao, I, bL, ap, aq, bM, p, w, ar int32
	var as, at, J, bN, bO, au, e, j, av, k, bP, aw, ax, x, K, bQ int32
	var bR, bS, ay, L, bT, bU, bV, az, aA, aB, bW, aC, bX, bY, g, aD int32
	var N, aE, aF, y, O, aG, aH, aI, aJ, bZ, aK, aL, aM, P, aN, Q int32
	var aO, b0, aP, aQ, b1, aR, aS, b2, aT, aU, b3, aV, aW, aX, z, A int32
	var b4, aY, aZ, R, a0, b5, a1, b6, b7, b8 int32
	var a2 int64
	_, _ = bH, bP
	S = 0
	a3 = m.G0
	b = a3 - 176
	m.G0 = b
	a4 = *(*int32)(unsafe.Add(a, _consts[58]))
	if a4 == S {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[59]))
	if a5 == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a6 == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[61]))
	if a7 == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[62]))
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)))))
	if a9 < 4 {
		goto b
	}
	ba = m.G0
	f = ba - 32
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 6
	B = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	bc = *(*int32)(unsafe.Add(a, uint32(B)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bc
	T = *(*int32)(unsafe.Add(a, uint32(B)+120))
	if T != 0 {
		goto n
	}
o:
	d = f + 4
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if be&15 == 1 {
		goto p
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bh == 0 {
		goto f
	}
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(bi)
f:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = bj & 15
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y
	switch Y - 3 {
	case 0, 5:
		goto q
	default:
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
q:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm == 2 {
		goto r
	}
s:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ae = E & 3
	if 2 <= uint32(ae) {
		goto t
	}
	G = E & -4
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if bz&1 != 0 {
		goto u
	}
	u = G
v:
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	if bB&1 != 0 {
		goto w
	}
	af = u
x:
	bD = *(*int32)(unsafe.Add(a, uint32(af+32)))
	v = bD
g:
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = v
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	ag = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if ag != 0 {
		goto y
	}
	H = S
z:
	bG = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25355336
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	ai = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	m.StepsLeft = c - 1
	bH = Fn10906(m, b+160, l2, l3)
	a = m.M
	c = m.StepsLeft
	aj = 99
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if uint32(aj) <= uint32(ak) {
		goto A
	}
	al = ak
B:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+al))) = uint8(bI)
	o = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a2 = *(*int64)(unsafe.Add(a, uint32(bJ+24)))
	if a2&-4294967296 == -523986010112 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a2))+60))
	if am != 0 {
		goto D
	}
	an = ah
E:
	ao = 0
	I = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if I != 0 {
		goto F
	}
	ap = ao
G:
	aq = bG + H
	bM = *(*int32)(unsafe.Add(a, uint32(o)+36))
	p = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if H != 0 {
		goto H
	}
	aY = o
	aZ = ao
I:
	R = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a0 = 3
	if R&a0 == a0 {
		goto J
	}
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R&-4)+124))))
	a1 = b5
K:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b6
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq - ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	m.StepsLeft = c - 1
	Fn4977(m, 33, 8452401, b)
	a = m.M
	c = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
b:
	m.G0 = b + 176
	m.StepsLeft = c
	return
C:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 7
	bd = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bd
	goto o
p:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 7 < uint32(q) {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	r = bf - h
	if int32(1)<<(uint(q)%32)&147 != 0 {
		goto i
	}
	if q == 2 {
		goto L
	}
	if q != 6 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(h-4)))
	switch C - 7 {
	case 0, 3, 4:
		goto M
	default:
	case 2:
		goto i
	}
	U = r - 12
	if uint32(C) < 13 {
		l = U
		goto c
	}
	V = -1
	W = C << 5
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[63]))))
	bg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[64])))
	l = U - (base.I32_popcnt(int32(int64(V<<(uint(X<<1)%32))^int64(V))&bg&357913941)+X)<<2
c:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = base.I64_extend_i32_u(l) | 4294967296
	goto f
L:
	l = r - 12
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8600828
	base.Wasm_trap_unreachable()
	for {
	}
M:
	l = r - 16
	goto c
i:
	l = r - 16
	goto c
r:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bn&15 == 1 {
		goto N
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bq == 0 {
		goto j
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(br)
j:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = bs & 15
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	switch ad - 3 {
	case 0, 5:
		goto O
	default:
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
O:
	goto s
N:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 7 < uint32(s) {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	t = bo - i
	if int32(1)<<(uint(s)%32)&147 != 0 {
		goto l
	}
	if s == 2 {
		goto P
	}
	if s != 6 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(i-4)))
	switch D - 7 {
	case 0, 3, 4:
		goto Q
	default:
	case 2:
		goto l
	}
	Z = t - 12
	if uint32(D) < 13 {
		n = Z
		goto d
	}
	aa = -1
	ab = D << 5
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[63]))))
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[64])))
	n = Z - (base.I32_popcnt(int32(int64(aa<<(uint(ac<<1)%32))^int64(aa))&bp&357913941)+ac)<<2
d:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = base.I64_extend_i32_u(n) | 4294967296
	goto j
P:
	n = t - 12
	goto d
k:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8600828
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	n = t - 16
	goto d
l:
	n = t - 16
	goto d
R:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if ae == 3 {
		goto R
	}
	F = E & -4
	bw = 0
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	if bx&1 == bw {
		v = F
		goto g
	}
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)))))
	v = by & -8
	goto g
u:
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	u = bA & -8
	goto v
w:
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)))))
	af = bC & -8
	goto x
y:
	bF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	H = bF + 33
	goto z
A:
	al = aj
	goto B
D:
	bK = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bK
	goto E
F:
	bL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ap = bL + 33
	goto G
H:
	w = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ar = 33
	as = w + ar
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	J = as + at
	bN = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(w+32))))
	au = J + (bN - (at + int32(uint32(bO)>>2)&12)) - ar
	if J == au {
		goto S
	}
	e = J
	j = p
	av = 0
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if k == -128 {
		A = j
		goto e
	}
	bP = base.B2i32(k < 0)
	if k < 0 {
		goto U
	}
	aw = 15
V:
	ax = av + aw&k
	if aq-as < ax {
		A = j
		goto e
	}
	if k < 0 {
		goto W
	}
	x = int32(uint32(k&240) >> 4)
X:
	switch x {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto ac
	default:
		g = j
	}
a:
	aD = 1
	N = e + aD
	if aD<<(uint(x)%32)&482 != 0 {
		z = N
		goto m
	}
	aE = 3
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x<<(uint(aE)%32))+uint32(_consts[65]))))
	y = base.I32_extend8_s(aF)
	if aF&aE != 0 {
		goto ad
	}
	P = N
	aN = y
ae:
	if uint32(y-1) < 3 {
		z = P
		goto m
	}
	Q = P
	aO = aN
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	if b0 < 0 {
		goto ag
	}
	aP = 1
ah:
	aQ = Q + aP
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if b1 < 0 {
		goto ai
	}
	aR = 1
aj:
	aS = aQ + aR
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	if b2 < 0 {
		goto ak
	}
	aT = 1
al:
	aU = aS + aT
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	if b3 < 0 {
		goto am
	}
	aV = 1
an:
	aW = aU + aV
	aX = aO - 4
	if aX != 0 {
		Q = aW
		aO = aX
		goto af
	}
	z = aW
m:
	if z != au {
		e = z
		j = g
		av = ax
		goto T
	}
	A = g
e:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aY = b4
	aZ = A
	goto I
S:
	A = p
	goto e
U:
	aw = 127
	goto V
Y:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if !(bY < 0) {
	}
	g = j
	goto a
aa:
	aC = j + 1
	bX = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 0 <= bX {
		g = aC
		goto a
	}
	g = aC
	goto a
Z:
	g = j + 1
	goto a
ac:
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if L < 0 {
		goto ao
	}
	az = L
	aA = 1
ap:
	aB = p + az
	bW = int32(*(*int8)(unsafe.Add(a, uint32(e+1+aA))))
	if 0 <= bW {
		g = aB
		goto a
	}
	g = aB
	goto a
ab:
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if K < 0 {
		goto aq
	}
	ay = K
ar:
	g = ay + p
	goto a
W:
	x = 8
	goto X
aq:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	ay = bQ | (bR<<16 | K&127<<24 | bS<<8)
	goto ar
ao:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	az = bT | (bU<<16 | L&127<<24 | bV<<8)
	aA = 4
	goto ap
ad:
	O = N
	aG = y
	aH = y & 3
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = 1
	aJ = aG - aI
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if bZ < 0 {
		goto at
	}
	aK = aI
au:
	aL = O + aK
	aM = aH - 1
	if aM != 0 {
		O = aL
		aG = aJ
		aH = aM
		goto as
	}
	P = aL
	aN = aJ
	goto ae
at:
	aK = 4
	goto au
ag:
	aP = 4
	goto ah
ai:
	aR = 4
	goto aj
ak:
	aT = 4
	goto al
am:
	aV = 4
	goto an
J:
	a1 = int32(uint32(R) >> 2)
	goto K
}
func Fn4329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aE, b, aF, aG, aH, S, T, aI, d, n, U, V, aJ, aK, o, z int32
	var W, A, aL, i, B, X, Y, aM, C, aN, Z, aO, D, aP, aa, ab int32
	var aQ, p, aR, aS, aT, aU, t, ac, aV, E, aW, ad, aX, aY, aZ, a0 int32
	var a1, ae, af, a2, a3, a4, a5, ag, ah, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, F, bg, G, ai, H, aj, bh, ak, g, al, bi, bj, bk int32
	var bl, f, u, v, I, J, bm, bn, am, bo, an, ao, K, L, bp, bq int32
	var ap, br, aq, bs, bt, bu, bv, bw, w, x, y, bx, by, bz, bA, ar int32
	var as, bB, bC, bD, bE, at, au, bF, e, q, av, aw, bG, bH, r, N int32
	var ax, O, bI, j, P, ay, az, bJ, Q, bK, aA, bL, R, bM, aB, aC int32
	var bN, s, bO, bP, bQ, bR, h int32
	var k, aD, bS, bT, bU, bV, bW, l int64
	aE = m.G0
	b = aE - 48
	m.G0 = b
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if aF == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if aV&16 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if ad&16 == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 25511648 {
		goto l
	}
	aD = *(*int64)(unsafe.Add(a, uint32(t+40)))
	if aD == -515396075519 {
		goto c
	}
	if aD&-4294967296 != -502511173632 {
		goto m
	}
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bS | -498216206336
	ae = b + 40
	af = b + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	ag = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if ag != 0 {
		goto n
	}
o:
	m.StepsLeft = c - 1
	a6 = Fn6978(m, l0, l1, ae, af, l5)
	a = m.M
	c = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if a6 != 0 {
		goto b
	}
	h = 0
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return h
k:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 48
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + S
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	T = 0
	aI = m.G0
	d = aI - S
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(b+40)))
	U = n & 7
	if U == T {
		goto p
	}
	V = 1
	if n&V != 0 {
		k = base.I64_extend_i32_u(int32(uint32(n)>>(uint(V)%32))) | -541165879296
		goto d
	}
	if U != 4 {
		k = -523986010112
		goto d
	}
	k = base.I64_extend_i32_u(n&-8) | -485331304448
d:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	if k&-4294967296 == -489626271744 {
		o = base.I32_wrap_i64(k)
		goto q
	}
	m.StepsLeft = c - 1
	aK = Fn5996(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	o = aK
q:
	z = 0
	if o == z {
		p = z
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if W&16 == 0 {
		goto r
	}
	i = o
	B = W
s:
	X = i + 8
	Y = B & 64
	if B&1024 != 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Y != 0 {
		goto u
	}
	D = aO
v:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D + aP<<1
	aa = d + 28
	m.StepsLeft = c - 1
	Fn6418(m, aa, l0, d+20)
	a = m.M
	c = m.StepsLeft
	ab = aa
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = aQ
g:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	m.G0 = d + 32
	if p != 0 {
		goto x
	}
y:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	h = T
	goto a
p:
	k = base.I64_extend_i32_u(n) | -489626271744
	goto d
r:
	m.StepsLeft = c - 1
	A = Fn5955(m, o, l0)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		p = z
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	i = A
	B = aL
	goto s
t:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Y != 0 {
		goto z
	}
	C = aM
A:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C + aN
	Z = d + 28
	m.StepsLeft = c - 1
	Fn6424(m, Z, l0, d+20)
	a = m.M
	c = m.StepsLeft
	ab = Z
	goto w
z:
	C = X
	goto A
u:
	D = X
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	m.StepsLeft = c - 1
	Fn11038(m, l0, 1, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, p)
	a = m.M
	c = m.StepsLeft
	goto y
b:
	ar = 1
	as = *(*int32)(unsafe.Add(a, uint32(l3)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[16])))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+436))
	if as == bD {
		h = ar
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l5)))
	if bW != -506806140928 {
		h = ar
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 48
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	at = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE
	au = 0
	bF = m.G0
	e = bF - at
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(b+40)))
	av = q & 7
	if av == au {
		goto B
	}
	aw = 1
	if q&aw != 0 {
		l = base.I64_extend_i32_u(int32(uint32(q)>>(uint(aw)%32))) | -541165879296
		goto e
	}
	if av != 4 {
		l = -523986010112
		goto e
	}
	l = base.I64_extend_i32_u(q&-8) | -485331304448
e:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bG
	if l&-4294967296 == -489626271744 {
		r = base.I32_wrap_i64(l)
		goto C
	}
	m.StepsLeft = c - 1
	bH = Fn5996(m, l0, e+8)
	a = m.M
	c = m.StepsLeft
	r = bH
C:
	N = 0
	if r == N {
		s = N
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if ax&16 == 0 {
		goto D
	}
	j = r
	P = ax
E:
	ay = j + 8
	az = P & 64
	if P&1024 != 0 {
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if az != 0 {
		goto G
	}
	R = bL
H:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R + bM<<1
	aB = e + 28
	m.StepsLeft = c - 1
	Fn6418(m, aB, l0, e+20)
	a = m.M
	c = m.StepsLeft
	aC = aB
I:
	bN = *(*int32)(unsafe.Add(a, uint32(aC)))
	s = bN
h:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	m.G0 = e + 32
	if s != 0 {
		goto J
	}
K:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	h = au
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 12
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 48
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	bl = m.G0
	f = bl - 16
	m.G0 = f
	u = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(b+40))))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bU | -498216206336
	if g&24 == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(l5))) = -523986010112
	if g&16 == 0 {
		goto M
	}
N:
	m.StepsLeft = c - 1
	bu = Fn7009(m, l0, l2, f+8, b+28, g, l5)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = bw
	x = bu
	y = bv
f:
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	m.G0 = f + 16
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	if x != 0 {
		goto b
	}
	h = 0
	goto a
j:
	H = int32(uint32(ai) >> 8)
	aj = int32(uint32(ad)>>6) & 31
	if uint32(H) < uint32(aj) {
		goto O
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ak = bh + (H-aj)<<3
P:
	bT = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bT
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G&24 != 0 {
		g = G
		al = t
		goto i
	}
	ai = G
	goto j
m:
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if F&24 == 0 {
		ai = F
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t+24)))
	g = F
	al = bg
	goto i
Q:
	m.StepsLeft = c - 1
	bb = m.T0[ah].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, ae, af, l5)
	a = m.M
	c = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bb != 0 {
		goto b
	}
	h = 0
	goto a
n:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ah != 0 {
		goto Q
	}
	goto o
O:
	ak = E + H<<3 + 16
	goto P
L:
	I = int32(uint32(g) >> 8)
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	am = int32(uint32(bn)>>6) & 31
	if uint32(I) < uint32(am) {
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)+8))
	an = bo + (I-am)<<3
S:
	bV = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bV
	w = v
	x = 1
	y = u
	goto f
R:
	an = J + I<<3 + 16
	goto S
M:
	ao = 1
	if g&8 == 0 {
		w = v
		x = ao
		y = u
		goto f
	}
	K = int32(uint32(g) >> 8)
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ap = int32(uint32(bq)>>6) & 31
	if uint32(K) < uint32(ap) {
		goto T
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aq = br + (K-ap)<<3
U:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt == 0 {
		w = v
		x = ao
		y = u
		goto f
	}
	goto N
T:
	aq = L + K<<3 + 16
	goto U
B:
	l = base.I64_extend_i32_u(q) | -489626271744
	goto e
D:
	m.StepsLeft = c - 1
	O = Fn5955(m, r, l0)
	a = m.M
	c = m.StepsLeft
	if O == 0 {
		s = N
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	j = O
	P = bI
	goto E
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if az != 0 {
		goto V
	}
	Q = bJ
W:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q
	bK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q + bK
	aA = e + 28
	m.StepsLeft = c - 1
	Fn6424(m, aA, l0, e+20)
	a = m.M
	c = m.StepsLeft
	aC = aA
	goto I
V:
	Q = ay
	goto W
G:
	R = ay
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	m.StepsLeft = c - 1
	Fn11038(m, l0, 100, b+16, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, s)
	a = m.M
	c = m.StepsLeft
	goto K
}
func Fn4780(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, f, R, S, T, U, V, o, W, X, Y, Z, aa, ab, ac, ad int32
	var h, ae, p, af, q, r, b, ag, s, t, u, i, v, ah, ai, aj int32
	var w, ak, al, am, x, an, ao, j, ap, aq, ar, y, as, at, au, av int32
	var aw, z, g, A, ax, ay, az, B, aA, aB, aC, d, C, D, aD, aE int32
	var aF, E, aG, aH, aI, F, aJ, aK, k, aL, aM, aN, G, aO, aP, aQ int32
	var aR, aS, H, aT, e, I, J, aU, aV, aW, K, aX, aY, aZ, L, a0 int32
	var a1, l, a2, a3, a4, N, a5, O, a6, a7, P, a8, a9, Q int32
	switch l1 - 212 {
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
	case 7:
		goto j
	case 8:
		goto k
	case 9, 11, 12, 13, 14, 15, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		goto l
	case 10:
		goto m
	case 16:
		goto n
	case 17:
		goto o
	case 28:
		goto p
	case 29:
		goto q
	default:
	}
	switch l1 - 70 {
	case 0:
		n = 25532864
		goto b
	case 1:
		goto r
	default:
	}
l:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8592807
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
a:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if R == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	o = V
u:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if f == Z {
		goto v
	}
	Q = 0
w:
	m.StepsLeft = c
	return Q
b:
	f = n
	goto a
r:
	n = 25532840
	goto b
o:
	f = 25489032
	goto a
n:
	f = 25454032
	goto a
m:
	f = 25377320
	goto a
k:
	f = 25377296
	goto a
q:
	f = 25361928
	goto a
p:
	f = 25358576
	goto a
j:
	f = 25455504
	goto a
i:
	f = 25515424
	goto a
h:
	f = 25515496
	goto a
g:
	f = 25515448
	goto a
f:
	f = 25515472
	goto a
e:
	f = 25376952
	goto a
d:
	f = 25376928
	goto a
c:
	f = 25515400
	goto a
t:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = S
	goto u
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+296))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac<<3)+uint32(_consts[66]))))
	if ad&16 != 0 {
		goto x
	}
y:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	r = int32(uint32(q) >> 8)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch q & 255 {
	case 0, 3, 4, 5, 6:
		goto z
	default:
	case 2:
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = ag
	t = r&255 - 1
B:
	u = t + s
	if 256 <= u {
		goto s
	}
	i = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == ah {
		goto C
	}
	w = v
D:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = 107
	*(*uint8)(unsafe.Add(a, uint32(w+ak))) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = am + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	j = x
E:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ap == j {
		goto F
	}
	y = j
G:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(y+as))) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au + 1
H:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw + z
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g + z
	m.StepsLeft = c - 1
	Fn4706(m, b, g)
	a = m.M
	c = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == ax {
		goto I
	}
	B = A
J:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(B+aA))) = uint8(u)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB + 1
K:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = d + 16
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if D == aD {
		goto L
	}
	E = D
M:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(E+aG))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	k = F
N:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aL == k {
		goto O
	}
	G = k
P:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(G+aO))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aQ + 1
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+68))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aS + H
	m.StepsLeft = c - 1
	Fn4706(m, d, g)
	a = m.M
	c = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = c - 1
	Fn11169(m, aT, g, f, H, 0, 29)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = e + 16
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if J == aU {
		goto R
	}
	K = J
S:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = 45
	*(*uint8)(unsafe.Add(a, uint32(K+aX))) = uint8(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	L = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	l = L
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a2 == l {
		goto U
	}
	N = l
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N+a5))) = uint8(O)
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a6 + O
W:
	P = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = a8 + P
	m.StepsLeft = c - 1
	Fn4706(m, e, g)
	a = m.M
	c = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a9)+308)) = 8434975
	Q = P
	goto w
x:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+64))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = ae + p
	af = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = af + p
	goto y
A:
	s = 0
	t = r & 255
	goto B
z:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
X:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = ao
	goto E
C:
	m.StepsLeft = c - 1
	ai = Fn1773(m, i, 1)
	a = m.M
	c = m.StepsLeft
	if ai == 0 {
		goto X
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = aj
	goto D
Y:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(av)
	goto H
F:
	m.StepsLeft = c - 1
	aq = Fn1773(m, i, 1)
	a = m.M
	c = m.StepsLeft
	if aq == 0 {
		goto Y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = ar
	goto G
Z:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aC)
	goto K
I:
	m.StepsLeft = c - 1
	ay = Fn1773(m, i, 1)
	a = m.M
	c = m.StepsLeft
	if ay == 0 {
		goto Z
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = az
	goto J
aa:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = aK
	goto N
L:
	m.StepsLeft = c - 1
	aE = Fn11088(m, C, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aE == 0 {
		goto aa
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	E = aF
	goto M
ab:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aR)
	goto Q
O:
	m.StepsLeft = c - 1
	aM = Fn11088(m, C, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aM == 0 {
		goto ab
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = aN
	goto P
ac:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = a1
	goto T
R:
	m.StepsLeft = c - 1
	aV = Fn11088(m, I, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aV == 0 {
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	K = aW
	goto S
ad:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(a7)
	goto W
U:
	m.StepsLeft = c - 1
	a3 = Fn11088(m, I, 1, 64)
	a = m.M
	c = m.StepsLeft
	if a3 == 0 {
		goto ad
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	N = a4
	goto V
}
func Fn5082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, b, d, V, W, q, r, X, Y, s, t, Z, aa, i, ab, u int32
	var ac, ad, ae, v, af, ag, ah, g, w, x, e, ai, aj, j, ak, al int32
	var am, an, k, ao, ap, y, z, aq, ar, as, A, B, C, at, au, av int32
	var D, E, aw, F, ax, ay, az, G, aA, H, I, aB, aC, aD, l, aE int32
	var aF, J, K, L, n, aG, aH, f, aI, aJ, h, aK, aL, aM, aN, N int32
	var aO, aP int32
	var aQ, aR, aS, o, O, aT, aU, p, P, Q, R, aV, S, aW, T int64
	U = m.G0
	b = U - 128
	m.G0 = b
	d = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(W+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 116
	if q == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(X+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 116
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 88
	s = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	t = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16])))
	i = b + 96
	m.StepsLeft = c - 1
	ab = Fn5083(m, l1, b+124, aa+712, i)
	a = m.M
	c = m.StepsLeft
	if ab == t {
		h = t
		goto c
	}
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+100)))
	if aR<<32 == -523986010112 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 36
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+124)))
	o = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aS | o
	O = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1 + 56
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT | o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	w = b + 80
	x = 16
	e = b + x
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(ai-x))) = aU
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(aj-8))) = p
	if p&-4294967296 != o {
		goto d
	}
	j = base.I32_wrap_i64(p)
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+6)))
	if an&2 == 0 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(i)))
	if P&-4294967296 != -498216206336 {
		goto a
	}
	k = base.I32_wrap_i64(P)
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	y = *(*int32)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(y != 25515568)&base.B2i32(y != 25515592) != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if Q&96 != 0 {
		goto a
	}
	z = base.I32_wrap_i64(Q)
	if z&128|base.B2i32(z&7 == 6) != 0 {
		goto a
	}
	R = int64(*(*uint32)(unsafe.Add(a, uint32(k+32))))
	if R == 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(R))+8)))
	if aq&14 == 0 {
		goto d
	}
a:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(j+56)))
	A = *(*int32)(unsafe.Add(a, uint32(as)+840))
	if A != 0 {
		goto i
	}
	B = j
j:
	*(*int64)(unsafe.Add(a, uint32(ar-8))) = base.I64_extend_i32_u(B) | -498216206336
d:
	m.StepsLeft = c - 1
	C = Fn5155(m, l1, e, 0, g)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto k
	}
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if C == 0 {
		f = g
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if S&-38654705664 != -532575944704 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if aw&48 == 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(E)+8))
	G = az & 2
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(base.B2i32(G == 0))
	if G != 0 {
		H = D
		goto e
	}
	T = S
o:
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(T)
	f = 1
b:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	h = f
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	N = h
p:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	m.G0 = b + 128
	m.StepsLeft = c
	return N
g:
	r = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, r, 1)
	a = m.M
	c = m.StepsLeft
	N = r
	goto p
h:
	u = 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	v = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if v != u {
		*(*int32)(unsafe.Add(a, uint32(l3))) = v
		h = u
		goto c
	}
	m.StepsLeft = c - 1
	af = Fn5002(m, l1, b+112, l3)
	a = m.M
	c = m.StepsLeft
	h = af
	goto c
i:
	B = A
	goto j
k:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int64)(unsafe.Add(a, uint32(at-16)))
	*(*int64)(unsafe.Add(a, uint32(w))) = aV
	goto l
m:
	m.StepsLeft = c - 1
	Fn11038(m, l1, 438, 0, 1)
	a = m.M
	c = m.StepsLeft
	f = g
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(H)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	l = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if l != 1 {
		goto q
	}
	m.StepsLeft = c - 1
	aE = Fn5002(m, l1, b+112, b+24)
	a = m.M
	c = m.StepsLeft
	if aE == 0 {
		n = I
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	J = aF
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K != J {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = K
	n = 1
f:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	f = n
	goto b
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	H = aA
	goto e
n:
	F = 0
	m.StepsLeft = c - 1
	ax = Fn5034(m, l1, b+112, b+15)
	a = m.M
	c = m.StepsLeft
	if ax == F {
		f = F
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if ay != 1 {
		goto t
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	T = aW
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	J = l
	goto r
s:
	L = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 439, L, 1)
	a = m.M
	c = m.StepsLeft
	n = L
	goto f
}
func Fn5395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, ax, b, i, ay, K, az, L, N, aA, O, s, e, P, Q, f int32
	var d, R, aB, j, S, t, T, U, u, V, W, v, g, w, aC, aD int32
	var x, k, X, aE, l, Y, n, Z, o, y, aa, aF, aG, z, aH, aI int32
	var ab, ac, ad, ae, af, A, ag, ah, aJ, aK, p, aL, aM, aN, aO, aP int32
	var aQ, aR, q, B, aS, aT, aU, ai, aj, C, D, E, aV, aW, ak, al int32
	var am, an, h, aX, aY, F, aZ, a0, a1, a2, G, a3, a4, ao, ap, a5 int32
	var a6, a7, aq, ar, as, a8, H, a9, ba, at, bb, bc, bd, be, bf, bg int32
	var bh, bi, I, bj, bk, bl, bm, bn, bo, bp, bq, J, au, av, aw, br int64
	r = 0
	ax = m.G0
	b = ax - 176
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0 + 12
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ay
	bh = *(*int64)(unsafe.Add(a, uint32(i+16)))
	K = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bh
	az = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	L = b + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	bi = *(*int64)(unsafe.Add(a, uint32(i+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	N = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 28
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 | O
	s = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8
	e = N >> (uint(O) % 32)
	I = base.I64_extend_i32_u(e) + base.I64_extend_i32_u(l1)
	if 500001 <= uint64(I) {
		goto i
	}
	Q = base.I32_wrap_i64(I)
	f = Q + 2
	if 7 <= uint64(I) {
		goto j
	}
	ab = s
	ac = r
k:
	ad = b + 152
	ae = 3
	af = ab + ac<<(uint(ae)%32)
	A = af
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = -523986010112
	ag = A + 8
	if uint32(ag) < uint32(af+f<<(uint(ae)%32)) {
		A = ag
		goto l
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ + f
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK + 16
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if uint32(e) <= 3 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p+40)))
	q = ah
	B = 0
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aS) <= uint32(B) {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	bo = *(*int64)(unsafe.Add(a, uint32(aU+q)))
	*(*int64)(unsafe.Add(a, uint32(aT+q))) = bo
	ai = B + 1
	if e != ai {
		q = q + 8
		B = ai
		goto n
	}
c:
	if l1 != 0 {
		goto o
	}
p:
	an = 8
	h = b + an
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	bq = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(aX-16))) = bq
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int64)(unsafe.Add(a, uint32(b+136)))
	*(*int64)(unsafe.Add(a, uint32(aY-an))) = J
	if J&-4294967296 != -498216206336 {
		goto d
	}
	F = base.I32_wrap_i64(J)
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+6)))
	if a2&2 == 0 {
		goto d
	}
	au = *(*int64)(unsafe.Add(a, uint32(ad)))
	if au&-4294967296 != -498216206336 {
		goto b
	}
	G = base.I32_wrap_i64(au)
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ao = *(*int32)(unsafe.Add(a, uint32(a4)))
	if base.B2i32(ao != 25515568)&base.B2i32(ao != 25515592) != 0 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(G+16)))
	if av&96 != 0 {
		goto b
	}
	ap = base.I32_wrap_i64(av)
	if ap&128|base.B2i32(ap&7 == 6) != 0 {
		goto b
	}
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(G+32))))
	if aw == 0 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aw))+8)))
	if a5&14 == 0 {
		goto d
	}
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(F+56)))
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+840))
	if aq != 0 {
		goto q
	}
	ar = F
r:
	*(*int64)(unsafe.Add(a, uint32(a6-8))) = base.I64_extend_i32_u(ar) | -498216206336
d:
	m.StepsLeft = c - 1
	as = Fn5155(m, l0, h, 0, 0)
	a = m.M
	c = m.StepsLeft
	if as != 0 {
		goto s
	}
t:
	H = as
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8637672
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s != at {
		goto u
	}
v:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	be = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	m.G0 = b + 176
	m.StepsLeft = c
	return H
a:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
i:
	P = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 118, P, 1)
	a = m.M
	c = m.StepsLeft
	H = P
	goto e
j:
	d = b + 40
	R = b + 64
	if f == 1 {
		goto w
	}
x:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = 1
	if f == S {
		goto y
	}
	u = f + j
	if base.B2i32(uint32(u) < uint32(f))|base.B2i32(134217727 < uint32(u)) != 0 {
		v = 0
		goto f
	}
	V = 1
	W = 3
	v = int32(uint32(V<<(uint(0-base.I32_clz(u<<(uint(W)%32)-V))%32)) >> (uint(W) % 32))
f:
	g = v
g:
	if g == 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aD != R {
		goto A
	}
	x = g
B:
	m.StepsLeft = c - 1
	k = Fn163(m, d, x)
	a = m.M
	c = m.StepsLeft
	if k != 0 {
		goto C
	}
D:
	z = base.B2i32(k != 0)
h:
	if z == 0 {
		goto E
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ab = aI
	ac = aH
	goto k
A:
	m.StepsLeft = c - 1
	n = Fn163(m, d, g)
	a = m.M
	c = m.StepsLeft
	if n != 0 {
		goto F
	}
G:
	z = base.B2i32(n != 0)
	goto h
w:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aB == R {
		x = 16
		goto B
	}
	goto x
y:
	if j == 0 {
		v = S
		goto f
	}
	if 134217727 < uint32(j) {
		g = 0
		goto g
	}
	t = 1
	T = j << (uint(t) % 32)
	U = T << 3
	g = base.B2i32(7 < uint32(t<<(uint(0-base.I32_clz(U-t))%32)-U)) | T
	goto g
z:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w&1 != 0 {
		goto H
	}
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+74)) = uint8(aC)
I:
	z = 0
	goto h
H:
	m.StepsLeft = c - 1
	Fn6732(m, w&-2)
	a = m.M
	c = m.StepsLeft
	goto I
C:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = 0
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = l + X
	if !(uint32(Y) < uint32(X+aE<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
		goto D
	}
	bj = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(l+k))) = bj
	l = l + 8
	goto J
F:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = 0
	y = Z
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = o + Z
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(aa) < uint32(y+aF<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, y)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
		goto G
	}
	bk = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(o+n))) = bk
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = o + 8
	y = aG
	goto K
E:
	H = 0
	goto e
m:
	if uint32(N) < 2 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(p+40)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = bl
	if uint32(e) < 2 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aN) < 2 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(p+48)))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = bm
	if e == 2 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aP) < 3 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(p+56)))
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = bn
	goto c
o:
	aj = l1
	C = e << 3
	D = e
	E = l2 + 16
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aV) <= uint32(D) {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(aW+C))) = bp
	ak = 1
	al = 8
	am = aj - ak
	if am != 0 {
		aj = am
		C = C + al
		D = D + ak
		E = E + al
		goto L
	}
	goto p
q:
	ar = aq
	goto r
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	br = *(*int64)(unsafe.Add(a, uint32(a8-16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = br
	goto t
u:
	m.StepsLeft = c - 1
	Fn1062(m, at)
	a = m.M
	c = m.StepsLeft
	goto v
}
func Fn5468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bZ, f, q, r, am, an, b0, n, b1, b2, b3, ao, u, ap, aq, D int32
	var ar, E, F, o, G, as, d, s, at, b4, b5, au, av, b6, H, aw int32
	var ax, b7, ay, I, J, az, K, aA, aB, b8, b9, aC, aD, aE, aF, aG int32
	var L, aH, aI, v, aJ, aK, w, N, aL, aM, O, aN, aO, aP, P, aQ int32
	var Q, R, S, ca, aR, aS, aT, aU, aV, cb, aW, aX, cc, cd, aY, ce int32
	var cf, aZ, cg, ch, a0, a1, ci, a2, cj, a3, a4, c, ck, a5, cl, cm int32
	var a6, cn, a7, p, T, e, t, a8, co, cp, a9, ba, cq, U, bb, bc int32
	var cr, bd, V, W, be, X, bf, bg, cs, ct, bh, bi, bj, bk, bl, Y int32
	var bm, bn, x, bo, bp, y, Z, bq, br, aa, bs, bt, bu, ab, bv, ac int32
	var ad, ae, cu, bw, bx, by, bz, bA, cv, bB, bC, cw, cx, bD, cy, cz int32
	var bE, k, bF, bG, cA, bH, cB, cC, h, cD, cE, cF, bI, bJ, cG, bK int32
	var bL, af, i, cH, cI, ag, cJ, cK, cL, bM, bN, cM, ah, cN, cO, cP int32
	var bO, z, cQ, bP, ai, bQ, aj, bR, ak, bS, cR, bT, bU, bV, bW, g int32
	var cS, l, cT, cU, cV, cW, cX, cY, cZ, bX, c0, c1, c2, c3, c4, al int32
	var c5, c6, j, c7, c8, bY, A int32
	var B, C int64
	_, _, _, _, _, _, _ = cB, cC, cD, cE, cQ, c0, c5
	bZ = m.G0
	f = bZ - 16
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(l6)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r&1 == 0 {
		goto k
	}
l:
	n = q | 4
b:
	if l4&28 != 4 {
		goto m
	}
	u = n
n:
	if l4&1 != 0 {
		D = u
		goto e
	}
	ap = u | 8192
	if l4&4 != 0 {
		goto o
	}
	aq = ap
p:
	if l4&8 == 0 {
		D = aq
		goto e
	}
	D = ap
e:
	*(*int32)(unsafe.Add(a, uint32(l6))) = D | l4<<3&16
	ar = l4&255 | l5<<8
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(E) <= 7 {
		goto q
	}
	a4 = 0
	m.StepsLeft = b - 1
	c = Fn3396(m, l0, 34)
	a = m.M
	b = m.StepsLeft
	if c == a4 {
		A = a4
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l3)))
	a5 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(a5))
	B = 8589934594
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = B
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cl
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 16777215
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cm != 0 {
		goto r
	}
	a6 = 96
s:
	cn = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(a6))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ck
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(a7)+40))
	if p == cn {
		j = a7
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	e = p + 16
	t = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a8 = t & 7
	if a8 != 0 {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = 192
	if cp&a9 == a9 {
		goto u
	}
	ba = 20
v:
	cq = *(*int32)(unsafe.Add(a, uint32(t+ba)))
	U = cq
f:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	V = 32 - bd
	W = int32(1) << (uint(V) % 32)
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be != 0 {
		goto w
	}
	X = bb
x:
	if uint32(int32(uint32(X*3)>>2)) <= uint32(bc+cr) {
		goto y
	}
	bj = bd
	bk = V
	bl = W
	Y = be
z:
	bm = -2
	bn = U * -1640531527
	if uint32(bn) <= 1 {
		goto A
	}
	x = bn & bm
B:
	bo = int32(uint32(x) >> (uint(bj) % 32))
	bp = 2
	y = Y + bo<<(uint(bp)%32)
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(Z) < uint32(bp) {
		goto C
	}
	br = -1
	aa = 1
	bs = y
	bt = bo
	bu = Z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu | ab
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = (aa + bt) & int32(int64(br<<(uint(bk)%32))^int64(br))
	ad = bv + ac<<2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ab) < uint32(ae) {
		aa = aa + ab
		bs = ad
		bt = ac
		bu = ae
		goto D
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bw = 2
	bx = ad
	by = ae
	bz = bv + int32(1)<<(uint(32-cu)%32)<<(uint(bw)%32) + ac<<(uint(bw)%32)
E:
	bA = 1
	if by == bA {
		goto F
	}
	bC = x
G:
	*(*int32)(unsafe.Add(a, uint32(bx))) = bC
	cw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cx + 1
	bD = bA
H:
	if bD == 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if T != cy {
		goto I
	}
	bE = p
J:
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = c
K:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if bF == 0 {
		j = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bF
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 0
	bG = -1048576
	cA = *(*int32)(unsafe.Add(a, uint32(k&bG)+32))
	bH = 40
	cB = 48
	cC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cA)+48)), base.Ui32(bH)))
	h = *(*int32)(unsafe.Add(a, uint32(c&bG)+32))
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	cE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h)+48)), base.Ui32(bH)))
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if uint32(cF) < uint32(bI) {
		j = k
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	cG = *(*int32)(unsafe.Add(a, uint32(bJ)+968))
	if cG != 0 {
		j = k
		goto a
	}
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+48))))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if bL == -1 {
		goto L
	}
	af = bL
M:
	if uint32(bK) < uint32(af) {
		j = k
		goto a
	}
	i = bJ + 832
	cH = 5
	cI = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cI+172)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+968))
	if cK != 0 {
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	bM = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2349)) = uint16(bM)
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2348)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(i)+2351)) = uint8(bM)
	*(*int64)(unsafe.Add(a, uint32(i)+2340)) = base.I64_extend_i32_u(bK) | base.I64_extend_i32_u(af)<<32
	if cL == bN {
		goto N
	}
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2316)) = uint8(c2)
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if c3 != 99 {
		goto d
	}
O:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+3196)), uint32(cH))
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(c4)+68))
	c5 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(al)+1260)), base.Ui32(int32(2))))
	c6 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al)+1276)), uint32(c6))
	m.StepsLeft = b - 1
	Fn7353(m, al)
	a = m.M
	b = m.StepsLeft
d:
	j = k
a:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c7
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 16777215
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c8
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bY
	A = bY
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return A
k:
	am = r & 6
	if am != 0 {
		goto P
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if b0&2 == 0 {
		n = q
		goto b
	}
	goto l
P:
	if am != 4 {
		n = q
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r&-8)+4))
	if base.B2i32(9 < uint32(an))|base.B2i32(int32(1)<<(uint(an)%32)&769 == 0) != 0 {
		n = q
		goto b
	}
	n = q | 8
	goto b
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[16])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+1476))
	if r == b3 {
		goto Q
	}
	ao = n | 512
R:
	u = ao
	goto n
Q:
	ao = n
	goto R
o:
	aq = u
	goto p
g:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	A = 0
	goto c
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if o != 0 {
		goto S
	}
	a0 = F
	a1 = E
T:
	ci = *(*int32)(unsafe.Add(a, uint32(l3)))
	a2 = a0 + a1<<2
	*(*int32)(unsafe.Add(a, uint32(a2)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj + a3
	A = a3
	goto c
S:
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	as = F | E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = as
	d = o + 16
	s = *(*int32)(unsafe.Add(a, uint32(f+12)))
	at = s & 7
	if at != 0 {
		goto U
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	au = 192
	if b5&au == au {
		goto V
	}
	av = 20
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(s+av)))
	H = b6
h:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	I = 32 - ay
	J = int32(1) << (uint(I) % 32)
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az != 0 {
		goto X
	}
	K = aw
Y:
	if uint32(int32(uint32(K*3)>>2)) <= uint32(ax+b7) {
		goto Z
	}
	aE = ay
	aF = I
	aG = J
	L = az
aa:
	aH = -2
	aI = H * -1640531527
	if uint32(aI) <= 1 {
		goto ab
	}
	v = aI & aH
ac:
	aJ = int32(uint32(v) >> (uint(aE) % 32))
	aK = 2
	w = L + aJ<<(uint(aK)%32)
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(N) < uint32(aK) {
		goto ad
	}
	aM = -1
	O = 1
	aN = w
	aO = aJ
	aP = N
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP | P
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = (O + aO) & int32(int64(aM<<(uint(aF)%32))^int64(aM))
	R = aQ + Q<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(P) < uint32(S) {
		O = O + P
		aN = R
		aO = Q
		aP = S
		goto ae
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aR = 2
	aS = R
	aT = S
	aU = aQ + int32(1)<<(uint(32-ca)%32)<<(uint(aR)%32) + Q<<(uint(aR)%32)
af:
	aV = 1
	if aT == aV {
		goto ag
	}
	aX = v
ah:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aX
	cc = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cd + 1
	aY = aV
ai:
	if aY == 0 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if G != ce {
		goto aj
	}
	aZ = o
ak:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = as
al:
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = ch
	a1 = cg
	goto T
U:
	if at != 4 {
		H = s * -1640531527
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(s^4)+8))
	H = b4
	goto h
V:
	av = 28
	goto W
X:
	K = J
	goto Y
Z:
	aA = 2
	if uint32(ax) < uint32(int32(uint32(K)>>(uint(aA)%32))) {
		goto am
	}
	aB = J
an:
	m.StepsLeft = b - 1
	b8 = Fn1135(m, d, aB)
	a = m.M
	b = m.StepsLeft
	if b8 == 2 {
		aY = aw
		goto ai
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aD = 32 - aC
	aE = aC
	aF = aD
	aG = int32(1) << (uint(aD) % 32)
	L = b9
	goto aa
am:
	aB = aA << (uint(I) % 32)
	goto an
ab:
	v = aH
	goto ac
ad:
	if L != 0 {
		goto ao
	}
	aL = 0
ap:
	aS = w
	aT = N
	aU = w + aL<<2
	goto af
ao:
	aL = aG
	goto ap
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cb - aW
	aX = v | aW
	goto ah
aj:
	cf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cf != G {
		goto al
	}
	aZ = o + 8
	goto ak
r:
	a6 = 112
	goto s
t:
	if a8 != 4 {
		U = t * -1640531527
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(t^4)+8))
	U = co
	goto f
u:
	ba = 28
	goto v
w:
	X = W
	goto x
y:
	bf = 2
	if uint32(bc) < uint32(int32(uint32(X)>>(uint(bf)%32))) {
		goto aq
	}
	bg = W
ar:
	m.StepsLeft = b - 1
	cs = Fn1135(m, e, bg)
	a = m.M
	b = m.StepsLeft
	if cs == 2 {
		bD = bb
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bi = 32 - bh
	bj = bh
	bk = bi
	bl = int32(1) << (uint(bi) % 32)
	Y = ct
	goto z
aq:
	bg = bf << (uint(V) % 32)
	goto ar
A:
	x = bm
	goto B
C:
	if Y != 0 {
		goto as
	}
	bq = 0
at:
	bx = y
	by = Z
	bz = y + bq<<2
	goto E
as:
	bq = bl
	goto at
F:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cv - bB
	bC = x | bB
	goto G
I:
	cz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cz != T {
		goto K
	}
	bE = p + 8
	goto J
L:
	af = bI
	goto M
N:
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = *(*int32)(unsafe.Add(a, uint32(cM)+68))
	if ah != ag {
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+968))
	if cO&-2 == 2 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(cP)+3668)) = uint8(bO)
	z = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	cQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(z)+4020)), base.Ui32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(z)+944))
	if bP == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)+940))
	bQ = bP << 2
	aj = bQ - 4
	bR = 28
	if aj&bR != bR {
		goto au
	}
	bW = ai
av:
	if uint32(aj) < 28 {
		goto j
	}
	g = bW
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(cS)+2316)) = uint8(l)
	cT = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*uint8)(unsafe.Add(a, uint32(cT)+2316)) = uint8(l)
	cU = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(cU)+2316)) = uint8(l)
	cV = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(cV)+2316)) = uint8(l)
	cW = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*uint8)(unsafe.Add(a, uint32(cW)+2316)) = uint8(l)
	cX = *(*int32)(unsafe.Add(a, uint32(g+20)))
	*(*uint8)(unsafe.Add(a, uint32(cX)+2316)) = uint8(l)
	cY = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*uint8)(unsafe.Add(a, uint32(cY)+2316)) = uint8(l)
	cZ = *(*int32)(unsafe.Add(a, uint32(g+28)))
	*(*uint8)(unsafe.Add(a, uint32(cZ)+2316)) = uint8(l)
	bX = g + 32
	if bX != ai+bQ {
		g = bX
		goto aw
	}
j:
	c0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z)+4020)), base.Ui32(int32(1))))
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+3196))))
	if c1 == 99 {
		goto O
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
au:
	ak = ai
	bS = 0 - (int32(uint32(aj)>>2)+1)&7
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ak)))
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(cR)+2316)) = uint8(bT)
	bU = ak + 4
	bV = bS + bT
	if bV != 0 {
		ak = bU
		bS = bV
		goto ax
	}
	bW = bU
	goto av
}
func Fn5630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var V, b, W, f, x, X, Y, Z, aa, h, r, ab, ac, ad, i, y int32
	var ae, z, af, ag, ah, ai, aj, ak, d, s, al, A, am, B, C, an int32
	var ao, D, E, ap, aq, l, j, ar, as, at, au, o, av, aw, F, ax int32
	var ay, az, aA, aB, k, G, aC, H, aD, aE, aF, aG, aH, aI, e, t int32
	var aJ, I, aK, J, K, aL, aM, L, N, aN, aO, n, g, aP, aQ, aR int32
	var aS, O, aT, aU, aV, aW, P, q, Q, u, v, aX, R, aY, aZ, a0 int32
	var S, T, a1, a2, w, a3, a4 int32
	var p, a5, U int64
	V = m.G0
	b = V - 80
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	f = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p&-4294967296 != -498216206336 {
		goto j
	}
	r = base.I32_wrap_i64(p)
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != 25488168 {
		goto k
	}
	o = r
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 24
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	if o == F {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 25488168 {
		goto n
	}
	k = o
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aC&48 != 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aD != 25437567 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+672))
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aF == aH {
		goto r
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aI != 0 {
		n = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if e == 0 {
		n = e
		goto b
	}
	t = e & -1048576
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aJ != 0 {
		n = e
		goto b
	}
	I = t - -64
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(e)>>6)&16380-256)))))
	J = int32(uint32(e) >> 3)
	if int32(uint32(aK)>>(uint(J)%32))&1 != 0 {
		n = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+32))
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if aL != 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aM == 1 {
		n = e
		goto b
	}
	L = 1
	N = J&131071 + L
	aN = 0
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(N)>>3)&32764-256)))))
	if int32(uint32(aO)>>(uint(N)%32))&L == aN {
		n = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	n = e
b:
	g = n
d:
	if g != 0 {
		goto t
	}
u:
	if g != 0 {
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 68
	P = aS
	q = 0
	Q = f
w:
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	if q == 0 {
		S = u
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aX&8 != 0 {
		goto x
	}
y:
	R = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.StepsLeft = c - 1
	a0 = Fn6433(m, aZ, l0, b+36)
	a = m.M
	c = m.StepsLeft
	if a0 == R {
		T = R
		goto z
	}
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	U = a5 | -489626271744
A:
	*(*int64)(unsafe.Add(a, uint32(l2))) = U
	T = 1
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	w = T
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	m.G0 = b + 80
	m.StepsLeft = c
	return w
j:
	if 18446743528248705024 <= uint64(p) {
		goto B
	}
	x = 0
C:
	switch x {
	case 0, 2:
		h = 8463970
		goto a
	default:
	case 4:
		goto D
	case 6:
		goto E
	case 8:
		goto F
	case 10:
		goto G
	case 12:
		goto H
	case 13:
		goto I
	case 14:
		goto J
	case 15:
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	m.StepsLeft = c - 1
	Fn11038(m, l0, 55, b+16, 1)
	a = m.M
	c = m.StepsLeft
	w = 0
	goto g
F:
	h = 8477382
	goto a
G:
	h = 8534366
	goto a
H:
	X = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	h = aa
	goto a
I:
	h = 8411591
	goto a
K:
	h = 8479425
	goto a
J:
	h = 8493787
	goto a
D:
	h = 8480040
	goto a
E:
	h = 8529440
	goto a
B:
	x = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	U = -532575944704
	goto A
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	m.StepsLeft = c - 1
	aU = Fn5631(m, l0, aw, b+76, 0, b+67)
	a = m.M
	c = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	P = aV
	q = aU
	Q = aW
	goto w
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8602900
	*(*int32)(unsafe.Add(a, uint32(b))) = 8511202
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 1)
	a = m.M
	c = m.StepsLeft
	w = 0
	goto g
k:
	i = r
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ae&48 != 0 {
		goto M
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if af != 25437567 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i&-1048576)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+672))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == aj {
		goto O
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if ak != 0 {
		l = 0
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if d == 0 {
		l = d
		goto c
	}
	s = d & -1048576
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al != 0 {
		l = d
		goto c
	}
	A = s - -64
	am = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(d)>>6)&16380-256)))))
	B = int32(uint32(d) >> 3)
	if int32(uint32(am)>>(uint(B)%32))&1 != 0 {
		l = d
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+32))
	an = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if an != 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ao == 1 {
		l = d
		goto c
	}
	D = 1
	E = B&131071 + D
	ap = 0
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(E)>>3)&32764-256)))))
	if int32(uint32(aq)>>(uint(E)%32))&D == ap {
		l = d
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
	l = d
c:
	j = l
e:
	if j != 0 {
		goto Q
	}
R:
	if j == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 25488168 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = au
	goto l
M:
	j = i
	goto e
N:
	j = i
	goto e
O:
	j = i
	goto e
P:
	m.StepsLeft = c - 1
	Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	j = d
	goto e
Q:
	if i != j {
		i = j
		goto L
	}
	goto R
m:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	S = ay
	goto f
n:
	O = o
	goto h
p:
	g = k
	goto d
q:
	g = k
	goto d
r:
	g = k
	goto d
s:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	g = e
	goto d
t:
	if k != g {
		k = g
		goto o
	}
	goto u
v:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == 25488168 {
		O = g
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = c - 1
	Fn3402(m, l0, v)
	a = m.M
	c = m.StepsLeft
	goto y
}
func Fn5635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, b, Y, o, y, Z, aa, ab, ac, g, r, ad, ae, af, h, z int32
	var ag, A, ah, ai, aj, ak, al, am, d, s, an, B, ao, C, D, ap int32
	var aq, E, F, ar, as, k, i, at, au, av, aw, n, ax, ay, G, az int32
	var aA, aB, aC, j, H, aD, I, aE, aF, aG, aH, aI, aJ, e, t, aK int32
	var J, aL, K, L, aM, aN, N, O, aO, aP, l, f, aQ, aR, aS, aT int32
	var P, aU, Q, R, aV, aW, S, u, v, aX, aY, T, aZ, a0, a1, U int32
	var V, a2, a3, w, a4, a5 int32
	var p, W, x, a6, q int64
	X = m.G0
	b = X - 80
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p&-4294967296 != -498216206336 {
		goto n
	}
	r = base.I32_wrap_i64(p)
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != 25488168 {
		goto o
	}
	n = r
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 24
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	if n == G {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 25488168 {
		goto q
	}
	j = n
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if aD&48 != 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if aE != 25437567 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+672))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aG == aI {
		goto u
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if aJ != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		l = e
		goto b
	}
	t = e & -1048576
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if aK != 0 {
		l = e
		goto b
	}
	J = t - -64
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(e)>>6)&16380-256)))))
	K = int32(uint32(e) >> 3)
	if int32(uint32(aL)>>(uint(K)%32))&1 != 0 {
		l = e
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+32))
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if aM != 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if aN == 1 {
		l = e
		goto b
	}
	N = 1
	O = K&131071 + N
	aO = 0
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(O)>>3)&32764-256)))))
	if int32(uint32(aP)>>(uint(O)%32))&N == aO {
		l = e
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
	l = e
b:
	f = l
d:
	if f != 0 {
		goto w
	}
x:
	if f == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 25488168 {
		P = f
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8608198
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	m.G0 = b + 80
	m.StepsLeft = c
	return w
n:
	if 18446743528248705024 <= uint64(p) {
		goto y
	}
	y = 0
z:
	switch y {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto A
	case 6:
		goto B
	case 8:
		goto C
	case 10:
		goto D
	case 12:
		goto E
	case 13:
		goto F
	case 14:
		goto G
	case 15:
		goto H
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
	w = 0
	goto g
C:
	g = 8477382
	goto a
D:
	g = 8534366
	goto a
E:
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(p))))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	g = ac
	goto a
F:
	g = 8411591
	goto a
H:
	g = 8479425
	goto a
G:
	g = 8493787
	goto a
A:
	g = 8480040
	goto a
B:
	g = 8529440
	goto a
y:
	y = base.I32_wrap_i64(int64(uint64(p)>>32)) & 15
	goto z
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	w = V
	goto g
e:
	*(*int64)(unsafe.Add(a, uint32(l2))) = q
	V = 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	q = -532575944704
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	Q = 0
	m.StepsLeft = c - 1
	R = Fn5631(m, l0, ay, b+76, Q, b+67)
	a = m.M
	c = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 52
	if R == Q {
		U = S
		goto k
	}
	W = *(*int64)(unsafe.Add(a, uint32(R+48)))
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	x = -532575944704
	u = base.I32_wrap_i64(W)
	if W&-4294967296 != x {
		goto I
	}
	v = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	if v == 0 {
		q = x
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aX&8 != 0 {
		goto K
	}
l:
	T = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.StepsLeft = c - 1
	a1 = Fn6433(m, a0, l0, b+36)
	a = m.M
	c = m.StepsLeft
	if a1 == T {
		V = T
		goto j
	}
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	q = a6 | -489626271744
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8600946
	*(*int32)(unsafe.Add(a, uint32(b))) = 8511202
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 1)
	a = m.M
	c = m.StepsLeft
	w = 0
	goto g
o:
	h = r
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if ag&48 != 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if ah != 25437567 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h&-1048576)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+672))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aj == al {
		goto O
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if am != 0 {
		k = 0
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if d == 0 {
		k = d
		goto c
	}
	s = d & -1048576
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if an != 0 {
		k = d
		goto c
	}
	B = s - -64
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(d)>>6)&16380-256)))))
	C = int32(uint32(d) >> 3)
	if int32(uint32(ao)>>(uint(C)%32))&1 != 0 {
		k = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)+32))
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+8))))
	if ap != 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aq == 1 {
		k = d
		goto c
	}
	E = 1
	F = C&131071 + E
	ar = 0
	as = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(F)>>3)&32764-256)))))
	if int32(uint32(as)>>(uint(F)%32))&E == ar {
		k = d
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
	k = d
c:
	i = k
f:
	if i != 0 {
		goto Q
	}
R:
	if i == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av != 25488168 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = aw
	goto p
M:
	i = h
	goto f
N:
	i = h
	goto f
O:
	i = h
	goto f
P:
	m.StepsLeft = c - 1
	Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	i = d
	goto f
Q:
	if h != i {
		h = i
		goto L
	}
	goto R
h:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	U = aT
	goto k
q:
	P = n
	goto i
s:
	f = j
	goto d
t:
	f = j
	goto d
u:
	f = j
	goto d
v:
	m.StepsLeft = c - 1
	Fn3537(m, e)
	a = m.M
	c = m.StepsLeft
	f = e
	goto d
w:
	if j != f {
		j = f
		goto r
	}
	goto x
I:
	v = u
	goto J
K:
	m.StepsLeft = c - 1
	Fn3402(m, l0, u)
	a = m.M
	c = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aY == 0 {
		q = x
		goto e
	}
	goto l
	goto l
}
func Fn5656(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, z, e, A, au, av, B, C, aw, l, D, E, ax, F, n, G int32
	var H, f, I, ay, i, J, K, az, L, aA, N, aB, O, j, P, aC int32
	var Q, R, S, T, U, V, g, h, W, X, o, p, Y, q, Z, aa int32
	var ab, r, ac, ad, s, ae, af, t, u, ag, ah, ai, aj, d, c, ak int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, v, w, al int32
	var am, an, aQ, k, aR, ao, ap, aS, x, aT, aU, aV int32
	var aW, aq, ar, as, aX, aY, aZ, a0, y int64
	_ = aV
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if at != 1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(z))) = aW + 256
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = 32 - av
	C = int32(1) << (uint(B) % 32)
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aw != 0 {
		goto d
	}
	l = 0
e:
	if uint32(A+au) < uint32(int32(uint32(l*3)>>2)) {
		goto a
	}
	D = 2
	if uint32(A) < uint32(int32(uint32(l)>>(uint(D)%32))) {
		goto f
	}
	E = C
g:
	m.StepsLeft = b - 1
	ax = Fn5650(m, e, E)
	a = m.M
	b = m.StepsLeft
	if ax != 2 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	aq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aq + 256
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n == F {
		goto a
	}
	G = 32 - base.I32_wrap_i64(aq)&255
	H = int32(1) << (uint(G) % 32)
	if 2 <= uint32(G) {
		goto h
	}
	j = n
	P = H
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC & -2
	Q = P - 1
	if Q != 0 {
		j = j + 4
		P = Q
		goto i
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R == 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(e)))
	S = base.I32_wrap_i64(ar) & 255
	T = 32 - S
	U = T
	V = S
	g = R
	h = 0
	W = int32(1) << (uint(T) % 32)
	as = ar
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 2
	o = g + h<<(uint(X)%32)
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = 0
	if base.B2i32(uint32(X) <= uint32(p))&base.B2i32(p&1 == Y) == Y {
		goto l
	}
	q = int32(uint32(p) >> (uint(V) % 32))
	Z = g + q<<2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa&1 != 0 {
		goto m
	}
	t = q
	u = Z
	ag = aa
n:
	if t == h {
		goto c
	}
	ah = 2
	ai = g + W<<(uint(ah)%32)
	aj = 24
	d = ai + t*aj
	c = ai + h*aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if uint32(ah) <= uint32(ag) {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aL
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aZ
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
c:
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	*(*int32)(unsafe.Add(a, uint32(u))) = aN | 1
	a0 = *(*int64)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = aP
	w = h
	y = a0
p:
	if v == 0 {
		goto a
	}
	al = base.I32_wrap_i64(y) & 255
	am = 32 - al
	an = int32(1) << (uint(am) % 32)
	if uint32(w) < uint32(an) {
		U = am
		V = al
		g = v
		h = w
		W = an
		as = y
		goto k
	}
a:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aQ != 1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ao = aR << 2
	if 12 <= uint32(ao) {
		goto q
	}
	x = 4
r:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aT == 0 {
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if int32(uint32(x)>>(uint(32-aU)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aV = Fn5650(m, k, x)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
d:
	l = C
	goto e
f:
	E = D << (uint(B) % 32)
	goto g
h:
	f = n
	I = H & -4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	i = -2
	*(*int32)(unsafe.Add(a, uint32(f))) = ay & i
	J = 4
	K = f + J
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = az & i
	L = f + 8
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aA & i
	N = f + 12
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aB & i
	O = I - J
	if O != 0 {
		f = f + 16
		I = O
		goto s
	}
	goto j
l:
	v = g
	w = h + 1
	y = as
	goto p
m:
	ab = -1
	r = 1
	ac = q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	s = (r + ac) & int32(int64(ab<<(uint(U)%32))^int64(ab))
	ae = g + s<<2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af&ad != 0 {
		r = r + ad
		ac = s
		goto t
	}
	t = s
	u = ae
	ag = af
	goto n
o:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aX = *(*int64)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aY
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	goto c
q:
	ap = 1
	aS = base.I32_div_u_s(ao|2, int32(3))
	x = ap << (uint(0-base.I32_clz(aS-ap)) % 32)
	goto r
}
func Fn6011(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, c, a9, ba, bb, d, A, B, av, bc, q, aw, C, bd, af, ag int32
	var ax, r, ay, D, be, bf, E, bg, bh, bi, az, bj, ah, F, bk, bl int32
	var k, aA, bm, aB, bn, bo, bp, e, G, H, aC, bq, s, aD, I, br int32
	var ai, aj, aE, t, aF, J, bs, bt, K, bu, bv, bw, aG, bx, ak, L int32
	var by, bz, l, aH, bA, aI, bB, aJ, bC, bD, f, N, O, aK, bE, u int32
	var aL, P, bF, al, am, aM, v, aN, Q, bG, bH, R, bI, bJ, bK, aO int32
	var bL, an, S, bM, bN, n, aP, bO, aQ, bP, bQ, bR, g, T, U, aR int32
	var bS, w, aS, V, bT, ao, ap, aT, x, aU, W, bU, bV, X, bW, bX int32
	var bY, aV, bZ, aq, Y, b0, b1, o, aW, b2, aX, b3, b4, b5, h, Z int32
	var aa, aY, b6, y, aZ, ab, b7, ar, as, a0, z, a1, ac, b8, b9, ad int32
	var ca, cb, cc, a2, cd, at, ae, ce, cf, p, a3, cg, a4, ch, ci, cj int32
	var ck, cl, i int32
	var j, a5, a6 int64
	var au, a7 float64
	a8 = m.G0
	c = a8 - 16
	m.G0 = c
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	a5 = j & -4294967296
	if a5 != -541165879296 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = j&4294967295 | -281462091808768
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ba == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bb == 0 {
		goto c
	}
	d = l0 + 4
	A = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 8 - A
	av = c + 12
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bc != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
w:
	if uint64(j) <= 18446743528248705023 {
		goto x
	}
	a6 = int64(uint64(j+532575944704) >> 32)
	if 9 < uint64(a6) {
		goto i
	}
	switch base.I32_wrap_i64(a6) - 1 {
	case 0, 2, 4, 5, 6, 7:
		goto i
	case 1:
		goto y
	case 3:
		goto z
	case 8:
		goto A
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = -281474976710656
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bQ == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bR == 0 {
		goto c
	}
	g = l0 + 4
	T = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 8 - T
	aR = c + 12
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bS != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if a5 != -489626271744 {
		goto w
	}
	m.StepsLeft = b - 1
	a9 = Fn6007(m, l0, -65532, base.I32_wrap_i64(j))
	a = m.M
	b = m.StepsLeft
	i = a9
	goto a
j:
	i = base.B2i32(k != 0)
	goto a
D:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, bn)
	a = m.M
	b = m.StepsLeft
	goto j
d:
	if k != 0 {
		goto E
	}
	goto D
F:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto d
G:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if q == 0 {
		goto H
	}
	aw = l0 + 8
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	af = bd + C*12
	ag = *(*int32)(unsafe.Add(a, uint32(af-4)))
	ax = af - 8
	r = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ag) < uint32(r) {
		goto G
	}
	if r == ag {
		goto k
	}
	ay = ag - r
	if uint32(ay) < uint32(B) {
		goto I
	}
	D = B
J:
	*(*int32)(unsafe.Add(a, uint32(ax))) = D + r
	be = *(*int32)(unsafe.Add(a, uint32(af-12)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bf + D
	*(*int32)(unsafe.Add(a, uint32(av))) = D
	k = be + r
	goto d
k:
	m.StepsLeft = b - 1
	E = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto K
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bg == C {
		goto L
	}
	az = C
M:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = bj + az*12
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = q
	if uint32(q) < uint32(B) {
		goto N
	}
	F = B
O:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(ah))) = E
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	bl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bl + F
	*(*int32)(unsafe.Add(a, uint32(av))) = F
	k = E
	goto d
I:
	D = ay
	goto J
K:
	k = 0
	goto d
L:
	m.StepsLeft = b - 1
	bh = Fn2399(m, aw)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = bi
	goto M
N:
	F = q
	goto O
E:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aA != 0 {
		goto P
	}
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = bm + A
	if uint32(aB) < 8 {
		A = aB
		goto u
	}
	goto j
P:
	base.MemoryCopy(m, k, A+c, aA)
	goto Q
x:
	au = base.F64_reinterpret_i64(j)
	if base.F64_ne(au, au) != 0 {
		goto R
	}
	a7 = au
S:
	*(*float64)(unsafe.Add(a, uint32(c))) = a7
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bo == 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bp == 0 {
		goto c
	}
	e = l0 + 4
	G = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 8 - G
	aC = c + 12
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bq != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a7 = math.Float64frombits(uint64(0x7ff8000000000000))
	goto S
l:
	i = base.B2i32(l != 0)
	goto a
V:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, bB)
	a = m.M
	b = m.StepsLeft
	goto l
e:
	if l != 0 {
		goto W
	}
	goto V
X:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	l = 0
	goto e
Y:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
U:
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if s == 0 {
		goto Z
	}
	aD = l0 + 8
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(aD)))
	ai = br + I*12
	aj = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	aE = ai - 8
	t = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(aj) < uint32(t) {
		goto Y
	}
	if t == aj {
		goto m
	}
	aF = aj - t
	if uint32(aF) < uint32(H) {
		goto aa
	}
	J = H
ab:
	*(*int32)(unsafe.Add(a, uint32(aE))) = J + t
	bs = *(*int32)(unsafe.Add(a, uint32(ai-12)))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bt + J
	*(*int32)(unsafe.Add(a, uint32(aC))) = J
	l = bs + t
	goto e
m:
	m.StepsLeft = b - 1
	K = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto ac
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bu == I {
		goto ad
	}
	aG = I
ae:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = bx + aG*12
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = s
	if uint32(s) < uint32(H) {
		goto af
	}
	L = H
ag:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ak))) = K
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = by + 1
	bz = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bz + L
	*(*int32)(unsafe.Add(a, uint32(aC))) = L
	l = K
	goto e
aa:
	J = aF
	goto ab
ac:
	l = 0
	goto e
ad:
	m.StepsLeft = b - 1
	bv = Fn2399(m, aD)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		goto X
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = bw
	goto ae
af:
	L = s
	goto ag
W:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aH != 0 {
		goto ah
	}
ai:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = bA + G
	if uint32(aI) < 8 {
		G = aI
		goto T
	}
	goto l
ah:
	base.MemoryCopy(m, l, G+c, aH)
	goto ai
i:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn6010(m, cj, ck, 3, cl)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto a
A:
	m.StepsLeft = b - 1
	ci = Fn6008(m, l0, -65507, base.I32_wrap_i64(j))
	a = m.M
	b = m.StepsLeft
	i = ci
	goto a
y:
	*(*int64)(unsafe.Add(a, uint32(c))) = -281470681743360
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b4 == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b5 == 0 {
		goto c
	}
	h = l0 + 4
	Z = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 8 - Z
	aY = c + 12
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b6 != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(j) != aJ)) | -281466386776064
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bC == aJ {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bD == 0 {
		goto c
	}
	f = l0 + 4
	N = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 8 - N
	aK = c + 12
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bE != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8596613
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i = base.B2i32(n != 0)
	goto a
an:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, bP)
	a = m.M
	b = m.StepsLeft
	goto n
f:
	if n != 0 {
		goto ao
	}
	goto an
ap:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	n = 0
	goto f
aq:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
am:
	u = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if u == 0 {
		goto ar
	}
	aL = l0 + 8
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if P == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aL)))
	al = bF + P*12
	am = *(*int32)(unsafe.Add(a, uint32(al-4)))
	aM = al - 8
	v = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(am) < uint32(v) {
		goto aq
	}
	if v == am {
		goto o
	}
	aN = am - v
	if uint32(aN) < uint32(O) {
		goto as
	}
	Q = O
at:
	*(*int32)(unsafe.Add(a, uint32(aM))) = Q + v
	bG = *(*int32)(unsafe.Add(a, uint32(al-12)))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bH + Q
	*(*int32)(unsafe.Add(a, uint32(aK))) = Q
	n = bG + v
	goto f
o:
	m.StepsLeft = b - 1
	R = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto au
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bI == P {
		goto av
	}
	aO = P
aw:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = bL + aO*12
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = u
	if uint32(u) < uint32(O) {
		goto ax
	}
	S = O
ay:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(an))) = R
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bM + 1
	bN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bN + S
	*(*int32)(unsafe.Add(a, uint32(aK))) = S
	n = R
	goto f
as:
	Q = aN
	goto at
au:
	n = 0
	goto f
av:
	m.StepsLeft = b - 1
	bJ = Fn2399(m, aL)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		goto ap
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = bK
	goto aw
ax:
	S = u
	goto ay
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP != 0 {
		goto az
	}
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = bO + N
	if uint32(aQ) < 8 {
		N = aQ
		goto al
	}
	goto n
az:
	base.MemoryCopy(m, n, N+c, aP)
	goto aA
p:
	i = base.B2i32(o != 0)
	goto a
aB:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, b3)
	a = m.M
	b = m.StepsLeft
	goto p
g:
	if o != 0 {
		goto aC
	}
	goto aB
aD:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto g
aE:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
C:
	w = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if w == 0 {
		goto aF
	}
	aS = l0 + 8
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aS)))
	ao = bT + V*12
	ap = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	aT = ao - 8
	x = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(ap) < uint32(x) {
		goto aE
	}
	if x == ap {
		goto q
	}
	aU = ap - x
	if uint32(aU) < uint32(U) {
		goto aG
	}
	W = U
aH:
	*(*int32)(unsafe.Add(a, uint32(aT))) = W + x
	bU = *(*int32)(unsafe.Add(a, uint32(ao-12)))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bV + W
	*(*int32)(unsafe.Add(a, uint32(aR))) = W
	o = bU + x
	goto g
q:
	m.StepsLeft = b - 1
	X = Fn1061(m, w)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto aI
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bW == V {
		goto aJ
	}
	aV = V
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = bZ + aV*12
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = w
	if uint32(w) < uint32(U) {
		goto aL
	}
	Y = U
aM:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aq))) = X
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b0 + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b1 + Y
	*(*int32)(unsafe.Add(a, uint32(aR))) = Y
	o = X
	goto g
aG:
	W = aU
	goto aH
aI:
	o = 0
	goto g
aJ:
	m.StepsLeft = b - 1
	bX = Fn2399(m, aS)
	a = m.M
	b = m.StepsLeft
	if bX == 0 {
		goto aD
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = bY
	goto aK
aL:
	Y = w
	goto aM
aC:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aW != 0 {
		goto aN
	}
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = b2 + T
	if uint32(aX) < 8 {
		T = aX
		goto B
	}
	goto p
aN:
	base.MemoryCopy(m, o, T+c, aW)
	goto aO
r:
	i = base.B2i32(p != 0)
	goto a
aP:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6684(m, ch)
	a = m.M
	b = m.StepsLeft
	goto r
h:
	if p != 0 {
		goto aQ
	}
	goto aP
aR:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	p = 0
	goto h
aS:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8597097
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8583107
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	y = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if y == 0 {
		goto aT
	}
	aZ = l0 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ab == 0 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ar = b7 + ab*12
	as = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	a0 = ar - 8
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(as) < uint32(z) {
		goto aS
	}
	if z == as {
		goto s
	}
	a1 = as - z
	if uint32(a1) < uint32(aa) {
		goto aU
	}
	ac = aa
aV:
	*(*int32)(unsafe.Add(a, uint32(a0))) = ac + z
	b8 = *(*int32)(unsafe.Add(a, uint32(ar-12)))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b9 + ac
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac
	p = b8 + z
	goto h
s:
	m.StepsLeft = b - 1
	ad = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		goto aW
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ca == ab {
		goto aX
	}
	a2 = ab
aY:
	cd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = cd + a2*12
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = y
	if uint32(y) < uint32(aa) {
		goto aZ
	}
	ae = aa
a0:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(at))) = ad
	ce = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ce + 1
	cf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = cf + ae
	*(*int32)(unsafe.Add(a, uint32(aY))) = ae
	p = ad
	goto h
aU:
	ac = a1
	goto aV
aW:
	p = 0
	goto h
aX:
	m.StepsLeft = b - 1
	cb = Fn2399(m, aZ)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto aR
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = cc
	goto aY
aZ:
	ae = y
	goto a0
aQ:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a3 != 0 {
		goto a1
	}
a2:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = cg + Z
	if uint32(a4) < 8 {
		Z = a4
		goto aj
	}
	goto r
a1:
	base.MemoryCopy(m, p, Z+c, a3)
	goto a2
}
func Fn6364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, b, A, n, o, B, C, D, E, p, q, j, F, G, H, I int32
	var r, s, J, K, L, N, O, P, Q, R, S, T, i, k, l, U int32
	var t, g, V, W, u, e, X, Y, Z, aa, ab, ac, ad, ae, af, v int32
	var d, ag, ah, ai, aj, ak, al, am, an, ao, w, x, f, ap, aq int32
	var ar, y, z, as, at int64
	h = m.G0
	b = h + -64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = h + -48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	o = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + -32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	p = h + -4
	q = h + -24
	j = h + -40
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	r = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if r != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	J = Fn6978(m, l0, l1, q, p, j)
	a = m.M
	c = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if J != 0 {
		goto c
	}
	f = 0
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	m.G0 = b - -64
	m.StepsLeft = c
	return f
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	z = y & -4294967296
	if z != -489626271744 {
		goto g
	}
	l = base.I32_wrap_i64(y)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if U&16 != 0 {
		g = l
		goto d
	}
	m.StepsLeft = c - 1
	t = Fn5955(m, l, l0)
	a = m.M
	c = m.StepsLeft
	if t != 0 {
		g = t
		goto d
	}
	f = 0
	goto b
h:
	m.StepsLeft = c - 1
	P = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, q, p, j)
	a = m.M
	c = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if P != 0 {
		goto c
	}
	f = 0
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 0 {
		goto h
	}
	goto f
g:
	if z == -523986010112 {
		goto i
	}
	i = 0
	m.StepsLeft = c - 1
	k = Fn6416(m, l0, i, j, 25355324)
	a = m.M
	c = m.StepsLeft
	if k == i {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	m.StepsLeft = c - 1
	Fn11038(m, l0, 53, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
	f = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = 1
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch V - 6 {
	case 0:
		goto j
	default:
	case 3:
		goto k
	}
a:
	x = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 613, x, 1)
	a = m.M
	c = m.StepsLeft
	f = x
	goto b
k:
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v&64 != 0 {
		goto l
	}
	d = af
m:
	if v&1024 == 0 {
		goto n
	}
	as = *(*int64)(unsafe.Add(a, uint32(d)))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if as^8247555700833870178|(at^108) != 0 {
		goto a
	}
o:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	f = w
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u&64 != 0 {
		goto p
	}
	e = W
q:
	if u&1024 == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if ad^1702060386|(ae^13366) != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = 1
	goto b
p:
	e = g + 8
	goto q
r:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if X != 98 {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if Y != 97 {
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if Z != 115 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if aa != 101 {
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if ab != 54 {
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if ac == 52 {
		goto s
	}
	goto a
l:
	d = g + 8
	goto m
n:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if ag != 98 {
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if ah != 97 {
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ai != 115 {
		goto a
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if aj != 101 {
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if ak != 54 {
		goto a
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if al != 52 {
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if am != 117 {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+14)))
	if an != 114 {
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if ao == 108 {
		goto o
	}
	goto a
	goto a
}
func Fn6394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, w, d, x, y, z, e, f, A, B, C, D, g, E, F int32
	var h, i, G, H, j, k, I, J, l, n, K, L, o, p, N, O int32
	var q, r, P, Q, s, t, R, S, u, v, T, U int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 64512 < uint32(b) {
		w = b
		goto d
	}
	if base.I32_extend16_s(b) < 0 {
		goto B
	}
	w = b | -32768
d:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if 64512 < uint32(c) {
		x = c
		goto e
	}
	if base.I32_extend16_s(c) < 0 {
		x = c ^ -1
		goto e
	}
	x = c | -32768
e:
	if uint32(x&65535) <= uint32(w&65535) {
		goto C
	}
	if 64512 < uint32(d) {
		C = d
		goto f
	}
	if base.I32_extend16_s(d) < 0 {
		C = d ^ -1
		goto f
	}
	C = d | -32768
f:
	if 64512 < uint32(b) {
		D = b
		goto g
	}
	if base.I32_extend16_s(b) < 0 {
		D = b ^ -1
		goto g
	}
	D = b | -32768
g:
	if uint32(C&65535) < uint32(D&65535) {
		goto D
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(c)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if 64512 < uint32(g) {
		E = g
		goto h
	}
	if base.I32_extend16_s(g) < 0 {
		goto E
	}
	E = g | -32768
h:
	if 64512 < uint32(c) {
		F = c
		goto i
	}
	if base.I32_extend16_s(c) < 0 {
		F = c ^ -1
		goto i
	}
	F = c | -32768
i:
	if uint32(F&65535) <= uint32(E&65535) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(g)
F:
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(c)
a:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if 64512 < uint32(i) {
		G = i
		goto j
	}
	if base.I32_extend16_s(i) < 0 {
		goto G
	}
	G = i | -32768
j:
	if 64512 < uint32(h) {
		H = h
		goto k
	}
	if base.I32_extend16_s(h) < 0 {
		H = h ^ -1
		goto k
	}
	H = h | -32768
k:
	if uint32(H&65535) <= uint32(G&65535) {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(i)
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(h)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if 64512 < uint32(k) {
		I = k
		goto l
	}
	if base.I32_extend16_s(k) < 0 {
		goto H
	}
	I = k | -32768
l:
	if 64512 < uint32(j) {
		J = j
		goto m
	}
	if base.I32_extend16_s(j) < 0 {
		J = j ^ -1
		goto m
	}
	J = j | -32768
m:
	if uint32(J&65535) <= uint32(I&65535) {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(j)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 64512 < uint32(n) {
		K = n
		goto n
	}
	if base.I32_extend16_s(n) < 0 {
		goto I
	}
	K = n | -32768
n:
	if 64512 < uint32(l) {
		L = l
		goto o
	}
	if base.I32_extend16_s(l) < 0 {
		L = l ^ -1
		goto o
	}
	L = l | -32768
o:
	if uint32(L&65535) <= uint32(K&65535) {
		goto c
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(l)
c:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if 64512 < uint32(p) {
		N = p
		goto p
	}
	if base.I32_extend16_s(p) < 0 {
		goto J
	}
	N = p | -32768
p:
	if 64512 < uint32(o) {
		O = o
		goto q
	}
	if base.I32_extend16_s(o) < 0 {
		O = o ^ -1
		goto q
	}
	O = o | -32768
q:
	if uint32(O&65535) <= uint32(N&65535) {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(o)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if 64512 < uint32(r) {
		P = r
		goto r
	}
	if base.I32_extend16_s(r) < 0 {
		goto K
	}
	P = r | -32768
r:
	if 64512 < uint32(q) {
		Q = q
		goto s
	}
	if base.I32_extend16_s(q) < 0 {
		Q = q ^ -1
		goto s
	}
	Q = q | -32768
s:
	if uint32(Q&65535) <= uint32(P&65535) {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(r)
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(q)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if 64512 < uint32(t) {
		R = t
		goto t
	}
	if base.I32_extend16_s(t) < 0 {
		goto L
	}
	R = t | -32768
t:
	if 64512 < uint32(s) {
		S = s
		goto u
	}
	if base.I32_extend16_s(s) < 0 {
		S = s ^ -1
		goto u
	}
	S = s | -32768
u:
	if uint32(S&65535) <= uint32(R&65535) {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(s)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 64512 < uint32(v) {
		T = v
		goto v
	}
	if base.I32_extend16_s(v) < 0 {
		goto M
	}
	T = v | -32768
v:
	if 64512 < uint32(u) {
		U = u
		goto w
	}
	if base.I32_extend16_s(u) < 0 {
		U = u ^ -1
		goto w
	}
	U = u | -32768
w:
	if uint32(U&65535) <= uint32(T&65535) {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(u)
b:
	return
B:
	w = b ^ -1
	goto d
C:
	if 64512 < uint32(d) {
		y = d
		goto x
	}
	if base.I32_extend16_s(d) < 0 {
		y = d ^ -1
		goto x
	}
	y = d | -32768
x:
	if 64512 < uint32(b) {
		z = b
		goto y
	}
	if base.I32_extend16_s(b) < 0 {
		z = b ^ -1
		goto y
	}
	z = b | -32768
y:
	if uint32(z&65535) <= uint32(y&65535) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(b)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 64512 < uint32(f) {
		A = f
		goto z
	}
	if base.I32_extend16_s(f) < 0 {
		goto N
	}
	A = f | -32768
z:
	if 64512 < uint32(e) {
		B = e
		goto A
	}
	if base.I32_extend16_s(e) < 0 {
		B = e ^ -1
		goto A
	}
	B = e | -32768
A:
	if uint32(B&65535) <= uint32(A&65535) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(e)
	goto a
N:
	A = f ^ -1
	goto z
D:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(d)
	goto F
E:
	E = g ^ -1
	goto h
G:
	G = i ^ -1
	goto j
H:
	I = k ^ -1
	goto l
I:
	K = n ^ -1
	goto n
J:
	N = p ^ -1
	goto p
K:
	P = r ^ -1
	goto r
L:
	R = t ^ -1
	goto t
M:
	T = v ^ -1
	goto v
}
func Fn6593(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, al, a8, am, j, a9, ba, an, bb, bc, ao, bd, be, ap, K, s int32
	var bf, bg, bh, bi, bj, bk, L, bl, bm, aq, d, t, bn, n, ar, as int32
	var u, at, N, O, au, av, aw, ax, bo, ay, az, aA, aB, P, Q, R int32
	var aC, bp, aD, aE, aF, S, bq, br, bs, e, T, bt, v, k, bu, bv int32
	var bw, bx, by, o, w, bz, aG, x, bA, y, U, p, g, z, bB, bC int32
	var V, W, bD, bE, A, bF, B, bG, C, X, l, D, bH, Y, Z, bI int32
	var h, aH, bJ, bK, bL, bM, bN, bO, aa, bP, bQ, aI, f, E, bR, q int32
	var aJ, aK, F, aL, ab, ac, aM, aN, aO, aP, bS, aQ, aR, aS, aT, ad int32
	var ae, af, aU, bT, aV, aW, aX, ag, bU, bV, bW, c, aY, G, H, aZ int32
	var I, bX, bY, a0, bZ, a1, b0, b1, b2, b3, a2, ah, a3, b4, b5, b6 int32
	var a4, b7, b8, b9, ca, cb, cc, ai, a5, aj, cd, ce, cf, ak, cg, ch int32
	var J, ci, cj, a6, ck, r, cl, cm, cn, co, a7, cp, cq, cr int32
	_, _, _, _ = bz, bD, bE, bH
	i = l0 + 44
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch al {
	case 0:
		goto h
	case 1:
		goto s
	case 2:
		goto t
	default:
		ah = al
	}
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a3 == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+340))
	a4 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if a4 == 0 {
		goto i
	}
	if ah == 2 {
		goto v
	}
w:
	if ah == 1 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ca == 0 {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	a5 = ai & 3
	if 2 <= uint32(a5) {
		goto z
	}
	ak = ai & -4
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	if cg&1 != 0 {
		goto A
	}
	J = ak
B:
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if ci&1 != 0 {
		goto C
	}
	a6 = J
D:
	ck = *(*int32)(unsafe.Add(a, uint32(a6+32)))
	r = ck
d:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	a7 = cn + 4
E:
	cp = *(*int32)(unsafe.Add(a, uint32(a7)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+296))
	m.StepsLeft = b - 1
	cr = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, a3, cq)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		goto r
	}
i:
	m.StepsLeft = b
	return l0
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a2 == 0 {
		goto i
	}
	ah = a2
	goto u
G:
	if s == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	goto e
t:
	m.StepsLeft = b - 1
	Fn6594(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+40)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+48))
	if bc != j {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	ap = 0
	K = ap
	s = ap
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	if base.B2i32(a8 == am)&(ba&base.B2i32(an != am)) == 0 {
		goto G
	}
	if s == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch bh {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto L
	default:
		goto h
	}
I:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(j)+28))
	K = ao
	s = be
	goto J
K:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bg
	m.StepsLeft = b - 1
	Fn6591(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+48))
	if I == bY {
		goto M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a0
	bZ = *(*int32)(unsafe.Add(a, uint32(I)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bZ
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a1
	if a1 != 0 {
		goto N
	}
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b1
	m.StepsLeft = b - 1
	Fn6591(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
l:
	m.StepsLeft = b - 1
	Fn6594(m, l0)
	a = m.M
	b = m.StepsLeft
	goto f
m:
	if aZ != 2 {
		goto j
	}
	goto l
g:
	if H == an {
		goto e
	}
	aZ = G
	goto m
P:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aI = bP - bQ
	f = 0
	E = *(*int32)(unsafe.Add(a, uint32(bO)+48))
	if E == f {
		c = f
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bR == 0 {
		c = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aJ = -2
	aK = aa * -480352335
	if uint32(aK) <= 1 {
		goto Q
	}
	F = aK & aJ
R:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	ab = int32(uint32(F) >> (uint(aL) % 32))
	ac = *(*int32)(unsafe.Add(a, uint32(q+ab<<2)))
	if ac == 0 {
		c = f
		goto a
	}
	aM = 32 - aL
	if q != 0 {
		goto S
	}
	aN = 0
T:
	aO = q + aN<<2
	if F == ac&-2 {
		goto U
	}
V:
	aQ = -1
	aR = int32(int64(aQ<<(uint(aM)%32)) ^ int64(aQ))
	aS = aR & (ab + 1)
	aT = *(*int32)(unsafe.Add(a, uint32(q+aS<<2)))
	if aT == 0 {
		c = f
		goto a
	}
	ad = 2
	ae = aT
	af = aS
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ae&-2 {
		goto X
	}
Y:
	aV = (ad + af) & aR
	aW = *(*int32)(unsafe.Add(a, uint32(q+aV<<2)))
	if aW != 0 {
		ad = ad + 1
		ae = aW
		af = aV
		goto W
	}
	c = f
a:
	if c != 0 {
		goto Z
	}
	aY = 0
aa:
	G = 2
	H = aY
	goto g
ab:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	G = 2
	H = bN - 32 | 3
	goto g
n:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	G = 2
	H = bM - 48 | 1
	goto g
o:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if bK != 1 {
		goto ab
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bL != 1 {
		goto P
	}
	goto n
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = 1
	H = bJ
	goto g
L:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if bi == 1 {
		goto ac
	}
	T = 0
	bt = m.G0
	v = bt - 32
	m.G0 = v
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+292))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+12)))
	if bv != 1 {
		h = T
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	if bw&1 != 0 {
		h = T
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+20))
	by = *(*int32)(unsafe.Add(a, uint32(k)+320))
	if uint32(bx) < uint32(by) {
		h = T
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+44))
	w = 1
	bz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+280)), base.Ui32(w)))
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+276))))
	x = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if x != 0 {
		goto ad
	}
ae:
	bD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+280)), base.Ui32(int32(1))))
	h = w
c:
	m.G0 = v + 32
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		aZ = aH
		goto m
	}
	switch aH - 1 {
	case 0:
		goto k
	case 1:
		goto o
	default:
		goto h
	}
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bj == 1 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aq = bl - bm
	d = 0
	t = *(*int32)(unsafe.Add(a, uint32(bk)+48))
	if t == d {
		e = d
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if bn == 0 {
		e = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ar = -2
	as = L * -480352335
	if uint32(as) <= 1 {
		goto af
	}
	u = as & ar
ag:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	N = int32(uint32(u) >> (uint(at) % 32))
	O = *(*int32)(unsafe.Add(a, uint32(n+N<<2)))
	if O == 0 {
		e = d
		goto b
	}
	au = 32 - at
	if n != 0 {
		goto ah
	}
	av = 0
ai:
	aw = n + av<<2
	if u == O&-2 {
		goto aj
	}
ak:
	ay = -1
	az = int32(int64(ay<<(uint(au)%32)) ^ int64(ay))
	aA = az & (N + 1)
	aB = *(*int32)(unsafe.Add(a, uint32(n+aA<<2)))
	if aB == 0 {
		e = d
		goto b
	}
	P = 2
	Q = aB
	R = aA
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == Q&-2 {
		goto am
	}
an:
	aD = (P + R) & az
	aE = *(*int32)(unsafe.Add(a, uint32(n+aD<<2)))
	if aE != 0 {
		P = P + 1
		Q = aE
		R = aD
		goto al
	}
	e = d
b:
	if e == 0 {
		goto l
	}
	goto o
af:
	u = ar
	goto ag
ah:
	av = int32(1) << (uint(au) % 32)
	goto ai
p:
	if uint32(aF) < 2 {
		e = d
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if uint32(bq) <= uint32(aq) {
		e = d
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(br+aq<<2)))
	e = bs
	goto b
aj:
	ax = aw + N*20
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bo == L {
		aF = O
		S = ax
		goto p
	}
	goto ak
am:
	aC = aw + R*20
	bp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bp == L {
		aF = Q
		S = aC
		goto p
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn10874(m, l, A)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	Fn10874(m, p, x)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k)+280)), base.Ui32(int32(1))))
	A = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if A == 0 {
		h = w
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	B = o - bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+128))
	C = 0
	X = A
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(uint32(X-C)>>1) + C
	if uint32(A) <= uint32(l) {
		goto ao
	}
	D = *(*int32)(unsafe.Add(a, uint32(bG+l<<2)))
	if D != B {
		goto as
	}
	m.StepsLeft = b - 1
	Fn7090(m, v+12, g+104, l, g+84)
	a = m.M
	b = m.StepsLeft
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+20)))
	h = base.B2i32(bI != 7)
	goto c
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(aG)))
	y = 0
	U = x
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(uint32(U-y)>>1) + y
	if uint32(x) <= uint32(p) {
		goto ap
	}
	g = *(*int32)(unsafe.Add(a, uint32(bA+p<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = base.B2i32(uint32(o) < uint32(z))
	if bB == 0 {
		goto au
	}
av:
	if uint32(o) < uint32(z) {
		goto aw
	}
	V = U
ax:
	if uint32(o) < uint32(z) {
		goto ay
	}
	W = p + 1
az:
	if V != W {
		y = W
		U = V
		goto at
	}
	goto ae
au:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(o) < uint32(z+bC) {
		goto aq
	}
	goto av
aw:
	V = p
	goto ax
ay:
	W = y
	goto az
as:
	bH = base.B2i32(uint32(B) < uint32(D))
	if uint32(B) < uint32(D) {
		goto aA
	}
	Y = X
aB:
	if uint32(B) < uint32(D) {
		goto aC
	}
	Z = l + 1
aD:
	if Y != Z {
		C = Z
		X = Y
		goto ar
	}
	h = w
	goto c
aA:
	Y = l
	goto aB
aC:
	Z = C
	goto aD
Q:
	F = aJ
	goto R
S:
	aN = int32(1) << (uint(aM) % 32)
	goto T
q:
	if uint32(aX) < 2 {
		c = f
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if uint32(bU) <= uint32(aI) {
		c = f
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+aI<<2)))
	c = bW
	goto a
U:
	aP = aO + ab*20
	bS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if bS == aa {
		aX = ac
		ag = aP
		goto q
	}
	goto V
X:
	aU = aO + af*20
	bT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bT == aa {
		aX = ae
		ag = aU
		goto q
	}
	goto Y
Z:
	aY = c | 2
	goto aa
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a0
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto O
H:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b3
	m.StepsLeft = b - 1
	Fn6591(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
aE:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a7 = co + 12
	goto E
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if b7 == 2 {
		goto aE
	}
	goto w
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	r = b9
	goto d
y:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	r = cb
	goto d
z:
	if a5 == 3 {
		goto F
	}
	aj = ai & -4
	cd = 0
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	if ce&1 == cd {
		r = aj
		goto d
	}
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	r = cf & -8
	goto d
A:
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	J = ch & -8
	goto B
C:
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	a6 = cj & -8
	goto D
}
func Fn6625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ap, b, aq, ar, G, as, at, au, H, I, av, aw, ax, ay, r, az int32
	var J, aA, aB, aC, aD, aE, K, L, t, N, i, aF, l, aG, h, u int32
	var aH, aI, aJ, aK, aL, O, n, P, aM, aN, Q, R, S, aO, T, aP int32
	var aQ, aR, U, V, W, v, aS, w, aT, aU, e, X, aV, x, o, aW int32
	var Y, aX, aY, aZ, a0, a1, a2, y, a3, a4, a5, Z, a6, a7, a8, a9 int32
	var ba, bb, bc, aa, bd, be, bf, bg, bh, bi, bj, bk, bl, ab, bm, z int32
	var ac, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ad, ae, af, bx, c int32
	var ag, by, ah, bz, bA, bB, bC, ai, bD, aj, ak, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, al, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, am, f, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, p, cd, j, g, s, ce, A, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, B, C, cp, q, cq, cr, k, cs, ct, cu, cv, D, E, F int32
	var an, cw, cx int32
	var cy, cz, ao int64
	ap = m.G0
	b = ap - 80
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	G = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy | -498216206336
	as = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[16])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+236))
	H = 48
	I = l0 + H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + H
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	m.StepsLeft = d - 1
	aw = Fn6838(m, l0, l2, b+56, b+40, 2)
	a = m.M
	d = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if aw != 0 {
		goto k
	}
	an = 0
l:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	m.G0 = b + 80
	m.StepsLeft = d
	return an
k:
	r = aq + 72
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(az+56)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)+656))
	if aA != 0 {
		goto m
	}
	m.StepsLeft = d - 1
	aB = Fn6632(m, l0, r, 82, 1)
	a = m.M
	d = m.StepsLeft
	if aB == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+56)))
	K = aE
o:
	L = *(*int32)(unsafe.Add(a, uint32(K)+660))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	if L == 0 {
		goto p
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aF = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	l = b + 48
	aG = m.G0
	h = aG - 16
	m.G0 = h
	u = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if u == i {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+56)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if u != aK {
		goto d
	}
	m.StepsLeft = d - 1
	aL = Fn5435(m, l0, l)
	a = m.M
	d = m.StepsLeft
	v = aL
q:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	if v == 0 {
		k = i
		goto b
	}
	w = b + 16
	aT = 25513008
	aU = m.G0
	e = aU - 48
	m.G0 = e
	X = 1
	aV = *(*int32)(unsafe.Add(a, _consts[67]))
	if aV == 0 {
		z = X
		goto e
	}
	x = e + 44
	o = aT
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aW
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Y
	m.StepsLeft = d - 1
	aX = Fn1091(m, l0, e+12, x)
	a = m.M
	d = m.StepsLeft
	if aX != 0 {
		goto s
	}
t:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+36))
	be = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
u:
	z = 0
e:
	m.G0 = e + 48
	if z == 0 {
		k = i
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[16])))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(bn)+652)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[26])))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq | 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cz | -489626271744
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	m.StepsLeft = d - 1
	bs = Fn6838(m, l0, w, b+76, b+56, 2)
	a = m.M
	d = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bs == 0 {
		k = i
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = 2
	bx = m.G0
	c = bx - 80
	m.G0 = c
	ag = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ag
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	ah = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	ao = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(ae) | ao
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ad) | ao
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[16])))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+1480))
	ai = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aj = c + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bD
	ak = c + 76
	m.StepsLeft = d - 1
	bE = Fn6838(m, l0, c - -64, ak, c+32, af)
	a = m.M
	d = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bE != 0 {
		goto v
	}
	al = 0
w:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	m.G0 = c + 80
	if al == 0 {
		k = i
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[16])))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+2408))
	bZ = m.G0
	am = 32
	f = bZ - am
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0 + 48
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[26])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b3 | 4
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(bY) | -489626271744
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b4
	m.StepsLeft = d - 1
	b5 = Fn6838(m, l0, l2, f+28, f+8, 2)
	a = m.M
	d = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	m.G0 = f + am
	if b5 == 0 {
		k = i
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(ca+56)))
	p = cc + 788
	cd = m.G0
	j = cd - 16
	m.G0 = j
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if g == 0 {
		goto c
	}
	s = g & -1048576
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if ce != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)+32))
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if cf == 0 {
		goto c
	}
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(cg)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if ch == 1 {
		goto x
	}
y:
	cm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	co = *(*int32)(unsafe.Add(a, uint32(cn<<2)+uint32(_consts[13])))
	m.StepsLeft = d - 1
	Fn3508(m, cm, g, co)
	a = m.M
	d = m.StepsLeft
c:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	if B == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if C == 0 {
		goto f
	}
	if g != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	m.StepsLeft = d - 1
	Fn1422(m, C, C+128, j+8, 20)
	a = m.M
	d = m.StepsLeft
a:
	m.G0 = j + 16
	k = 1
b:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = k
	E = cv
	F = cu
g:
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	an = D
	goto l
m:
	K = J
	goto o
n:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	D = 0
	E = aC
	F = l0 + 12
	goto g
p:
	D = 0
	E = N
	F = t
	goto g
B:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if O == 45 {
		goto C
	}
	n = O
D:
	if base.B2i32(28 <= uint32(n))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(n)%32))&1 == 0) != 0 {
		goto B
	}
	P = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aN = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[68])))
	m.StepsLeft = d - 1
	Q = Fn5881(m, l0, 25377512, aM, u, aN, P)
	a = m.M
	d = m.StepsLeft
	R = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = S
	if Q != 0 {
		goto E
	}
	U = P
	V = S
	W = R
F:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	v = U
	goto q
C:
	n = 2
	goto D
E:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	T = 0
	m.StepsLeft = d - 1
	aP = Fn1633(m, l0, n, base.B2i32(aO != T), h+12, T)
	a = m.M
	d = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = aP
	V = aR
	W = aQ
	goto F
G:
	z = X
	goto e
h:
	ab = o + 20
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bm != 0 {
		o = ab
		goto r
	}
	goto G
H:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bf
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(aa) | -498216206336
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(o+14))))
	m.StepsLeft = d - 1
	bh = Fn6838(m, l0, w, x, e+24, bg&64511)
	a = m.M
	d = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bh != 0 {
		goto h
	}
	goto u
s:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+44))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+45)))
	if a4 == 0 {
		goto I
	}
J:
	if a2&-33554432 != -1610612736 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[16])))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+184))
	if y != ba {
		goto i
	}
j:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	goto h
i:
	m.StepsLeft = d - 1
	aa = Fn1092(m, l0, o, x)
	a = m.M
	d = m.StepsLeft
	if aa != 0 {
		goto H
	}
	goto t
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[16])))
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)+1832))
	if y == a6 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+1900))
	if y == a7 {
		goto j
	}
	goto J
v:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[16])))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bK
	m.StepsLeft = d - 1
	bL = Fn6838(m, l0, c+52, ak, c+16, af)
	a = m.M
	d = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	al = bL
	goto w
x:
	ci = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+68))
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck+172)))
	if cj != cl {
		goto c
	}
	goto y
f:
	if g == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if cq != 1 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if p == cr {
		goto K
	}
	m.StepsLeft = d - 1
	Fn1413(m, q+128, j+12)
	a = m.M
	d = m.StepsLeft
	goto a
z:
	cp = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if cp != 0 {
		goto a
	}
	goto A
K:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = 0
	goto a
}
func Fn6749(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var F, b, c, G, h, v, f, i, j, w, H, I, x, J, y, d int32
	var K, k, z, L, N, l, A, O, n, B, P, o, C, g, Q, R int32
	var S, T, U, V, W, p, D, X, Y, q, E, r, Z, aa, ab, ac int32
	var ad, ae, s, t, u int32
	var af, ag, ah int64
	F = m.G0
	b = F - 48
	m.G0 = b
	c = l0 + 1128
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if c == G {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	i = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if f == 0 {
		goto e
	}
	w = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if I == w {
		goto f
	}
	x = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(f) | -498216206336
	d = l0 + 1104
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if d == K {
		goto g
	}
	l = 0
	A = y
h:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	af = *(*int64)(unsafe.Add(a, uint32(l0)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	if l != 0 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	P = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if c == P {
		goto k
	}
l:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = e - 1
	S = Fn1079(m, R, l0, b+8)
	a = m.M
	e = m.StepsLeft
	if S == g {
		r = g
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = e - 1
	V = Fn1079(m, U, l0, b+24)
	a = m.M
	e = m.StepsLeft
	if V == 0 {
		r = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if d == W {
		goto m
	}
n:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = ag
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if c == Y {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = X
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ah
	r = 1
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = r
	t = ae
	u = ad
b:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	m.G0 = b + 48
	m.StepsLeft = e
	return s
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = h + 3816
	v = *(*int32)(unsafe.Add(a, uint32(h)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = v
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+3820)) = c
	goto d
q:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1))) = -532575944704
	s = 1
	t = j
	u = i
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(f) | -498216206336
	s = w
	t = j
	u = i
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = k + 3936
	z = *(*int32)(unsafe.Add(a, uint32(k)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+3940)) = d
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	l = base.B2i32(N == d)
	A = L
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	if l == 0 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = n + 3936
	B = *(*int32)(unsafe.Add(a, uint32(n)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = B
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+3940)) = d
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = o + 3816
	C = *(*int32)(unsafe.Add(a, uint32(o)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = C
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+3820)) = c
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = p + 3936
	D = *(*int32)(unsafe.Add(a, uint32(p)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = D
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+3940)) = d
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = q + 3816
	E = *(*int32)(unsafe.Add(a, uint32(q)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = E
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+3820)) = c
	goto p
}
func Fn6845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, B, l, aq, C, ar, D, as, E, F, at, G, au, n, av int32
	var o, aw, H, I, J, ax, K, ay, az, aA, L, aB, aC, e, N, aD int32
	var aE, aF, aG, aH, c, p, O, aI, aJ, q, r, aK, aL, g, s, j int32
	var t, P, Q, aM, aN, R, aO, f, u, aP, S, aQ, v, T, aR, aS int32
	var aT, U, aU, V, W, X, aV, Y, Z, aW, aX, aa, ab, ac, aY, d int32
	var ad, ae, aZ, w, a0, af, x, y, a1, z, ag, a2, a3, ah, k, ai int32
	var a4, a5, aj, ak, a6, al, a7, am, an, a8, A, ao, ap, a9 int32
	_ = aQ
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if B&48 == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(aC)))
	N = 0
	if base.B2i32(base.B2i32(e == 25520512)|base.B2i32(e == 25520464) == N)&base.B2i32(e != 25520488) == N {
		goto k
	}
	if base.B2i32(uint32(e) < 25494368)|base.B2i32(25494656 <= uint32(e)) != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if aD == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 644
	m.StepsLeft = b
	return 1
j:
	l = m.G0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	C = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = C
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	D = base.B2i32(uint32(ar) <= uint32(C))
	if D == 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if E != 0 {
		goto p
	}
q:
	n = 1
c:
	if D == 0 {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1304)))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+1304)) = uint8(H)
	I = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, I, H)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(J < 2)|base.B2i32(J == 3) == 0 {
		goto t
	}
u:
	*(*uint8)(unsafe.Add(a, uint32(o)+1304)) = uint8(aw)
	L = I
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aB - 1
	m.G0 = l
	m.StepsLeft = b
	return L
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+44))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	L = aA
	goto v
n:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(as) < uint32(l) {
		goto d
	}
	goto o
p:
	F = 2
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	G = *(*int32)(unsafe.Add(a, uint32(at)+568))
	if G == 0 {
		n = F
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)+296))
	if au != G {
		n = F
		goto c
	}
	goto q
r:
	av = *(*int32)(unsafe.Add(a, uint32(l0+92+n<<2)))
	if uint32(av) < uint32(l) {
		goto d
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 644
	m.StepsLeft = b
	return 1
b:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aG&2 != 0 {
		goto w
	}
	if B&16 != 0 {
		goto x
	}
	aa = i
	ab = h
	ac = e
y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if aY&16 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+2328))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+2332))
	if uint32(ad) < uint32(ae) {
		goto z
	}
	w = ae << 1
	if 8192 < uint32(w) {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+2324))
	af = 8
	if uint32(w) <= uint32(af) {
		goto A
	}
	x = w
B:
	m.StepsLeft = b - 1
	y = Fn1064(m, a0, x<<2)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2324)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+2332)) = x
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+2328))
	z = a1
	ag = y
C:
	*(*int32)(unsafe.Add(a, uint32(d)+2328)) = z + 1
	*(*int32)(unsafe.Add(a, uint32(ag+z<<2))) = ab
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ai&2 != 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = 31
	m.StepsLeft = b - 1
	a6 = Fn5878(m, l0, l1, ai|2, a5, int32(uint32(aj)>>6)&(aj<<27>>(uint(ak)%32))&ak)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = al
	an = a7
F:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if a8&16 == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if base.B2i32(A == 25516576)|base.B2i32(A == 25516600) != 0 {
		goto g
	}
	ao = 16
	ap = A - ao
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a9 | ao
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return 1
l:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE-16))))
	if aF&8 != 0 {
		goto b
	}
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return 1
x:
	m.StepsLeft = b - 1
	aH = Fn6848(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto G
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(p == 25516576)|base.B2i32(p == 25516600) != 0 {
		goto h
	}
	O = p - 16
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 2097152 <= uint32(aI) {
		goto H
	}
	q = O
I:
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == aK {
		goto h
	}
	aL = m.G0
	g = aL - 16
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(s == 25516576)|base.B2i32(s == 25516600) != 0 {
		goto a
	}
	j = s - 16
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if t&1 != 0 {
		goto a
	}
	if uint32(t) < 2097152 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = int32(uint32(t) >> 21)
	aM = base.I32_div_u_s(P+Q+2, int32(3))
	if uint32(aM) <= uint32(P) {
		f = Q
		u = j
		goto i
	}
	m.StepsLeft = b - 1
	Fn6982(m, c)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = aN - 16
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	f = int32(uint32(aO) >> 21)
	u = R
i:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	m.StepsLeft = b - 1
	aQ = Fn6990(m, l0, r+f, S, g+12)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = f + aP + 2
	if v == T {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = aT - 16
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 3
	m.StepsLeft = b - 1
	W = Fn3686(m, aR, aS, c, U-int32(uint32(aU)>>18)&16376, T<<(uint(V)%32), v<<(uint(V)%32))
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto K
	}
	X = W + f<<3
	*(*int32)(unsafe.Add(a, uint32(X+8))) = v - f - 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X + 16
a:
	m.G0 = g + 16
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aV-8))) = r
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aa = Z
	ab = Y
	ac = aX
	goto y
G:
	m.StepsLeft = b
	return 0
H:
	m.StepsLeft = b - 1
	Fn6982(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = aJ - 16
	goto I
J:
	f = 0
	u = j
	goto i
K:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6687(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+576))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto e
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+2324))
	z = ad
	ag = aZ
	goto C
A:
	x = af
	goto B
D:
	am = ah
	an = k
	goto F
E:
	m.StepsLeft = b
	return 0
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, x, d, ad, y, ae, af, c, ag, z, ah, A, ai, B, C, aj int32
	var D, ak, p, al, q, am, E, F, G, an, f, ao, H, ap, aq, ar int32
	var as, at, au, I, av, aw, J, ax, ay, az, aA, e, i, K, L, aB int32
	var k, r, N, s, aC, g, t, O, P, aD, u, aE, Q, aF, v, aG int32
	var R, S, aH, j, aI, aJ, aK, aL, T, aM, aN, aO, aP, U, V, aQ int32
	var W, aR, aS, aT, aU, aV, aW, aX, h, aY, X, aZ, a0, Y, Z, a1 int32
	var aa, a2, a3, a4, ab, w, a5, l int32
	var n, o int64
	ac = m.G0
	x = 48
	d = ac - x
	m.G0 = d
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ae&x == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if Y == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if Z == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d | 4
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = 25377396
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, d+16)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto l
	}
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	l = aa
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return l
k:
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	z = ag + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = z
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	A = base.B2i32(uint32(ah) <= uint32(z))
	if A == 0 {
		goto n
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if B != 0 {
		goto p
	}
q:
	p = 1
g:
	if A == 0 {
		goto r
	}
s:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1304)))
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+1304)) = uint8(E)
	F = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, F, E)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(G < 2)|base.B2i32(G == 3) == 0 {
		goto t
	}
u:
	*(*uint8)(unsafe.Add(a, uint32(q)+1304)) = uint8(am)
	h = F
b:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aY - X
	m.G0 = c + 32
	l = h & X
	goto c
h:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ao)
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H&7 != 4 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H&-8)+4))
	if ap != -3 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+68))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		h = 1
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25436380
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if at == 0 {
		goto v
	}
	I = 1
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	m.StepsLeft = b - 1
	J = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, l0, l1, l2, I, I, c+17)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	if J != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if ax&1 != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 1 < ay {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az == 2 {
		goto w
	}
	aA = m.G0
	e = aA - 32
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = i & 7
	if K == 0 {
		goto x
	}
	L = 1
	if i&L != 0 {
		n = base.I64_extend_i32_u(int32(uint32(i)>>(uint(L)%32))) | -541165879296
		goto d
	}
	if K != 4 {
		n = -523986010112
		goto d
	}
	n = base.I64_extend_i32_u(i&-8) | -485331304448
d:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aB
	m.StepsLeft = b - 1
	k = Fn6046(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	r = 0
	if k == r {
		j = r
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if N&16 == 0 {
		goto y
	}
	g = k
	t = N
z:
	O = g + 8
	P = t & 64
	if t&1024 != 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if P != 0 {
		goto B
	}
	v = aF
C:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v + aG<<1
	R = e + 28
	m.StepsLeft = b - 1
	Fn6418(m, R, l0, e+20)
	a = m.M
	b = m.StepsLeft
	S = R
D:
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	j = aH
j:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	m.G0 = e + 32
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn11038(m, l0, 125, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
a:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aK == 0 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T&7 != 4 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T&-8)+4))
	if aM != -3 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+64))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto e
	}
	U = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	if W == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aS = Fn6849(m, l0, c+28, l2, l3)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	h = aS
	goto b
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(ai) < uint32(c) {
		goto h
	}
	goto o
p:
	C = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+568))
	if D == 0 {
		p = C
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(B)+296))
	if ak != D {
		p = C
		goto g
	}
	goto q
r:
	al = *(*int32)(unsafe.Add(a, uint32(l0+92+p<<2)))
	if uint32(al) < uint32(c) {
		goto h
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto u
v:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(au)
	goto a
w:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	n = base.I64_extend_i32_u(i) | -489626271744
	goto d
y:
	m.StepsLeft = b - 1
	s = Fn5955(m, k, l0)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		j = r
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	g = s
	t = aC
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if P != 0 {
		goto G
	}
	u = aD
H:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u + aE
	Q = e + 28
	m.StepsLeft = b - 1
	Fn6424(m, Q, l0, e+20)
	a = m.M
	b = m.StepsLeft
	S = Q
	goto D
G:
	u = O
	goto H
B:
	v = O
	goto C
E:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	h = aL
	goto b
e:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	h = aX
	goto b
F:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	h = 1
	goto b
f:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ab)
	m.StepsLeft = b - 1
	w = Fn6997(m, l0, l1, l2, d)
	a = m.M
	b = m.StepsLeft
	if w == ab {
		l = w
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(a5 != 0))
	l = w
	goto c
l:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(base.B2i32(a2 != 0))
	goto m
}
func Fn6878(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, D, f, g, n, aC, d, aD, o, aE, E, F, G, aF, p, H int32
	var aG, I, J, K, aH, q, L, aI, N, O, P, aJ, aK, Q, aL, aM int32
	var r, aN, R, S, aO, aP, T, s, U, aQ, aR, aS, h, V, W, X int32
	var i, Y, Z, aa, ab, ac, ad, t, ae, af, ag, ah, aT, j, aU, u int32
	var ai, aV, aW, aj, v, ak, aX, aY, al, aZ, am, a0, a1, a2, an, a3 int32
	var k, a4, ao, a5, a6, w, ap, a7, a8, aq, x, a9, ba, bb, ar, bc int32
	var y, as, at, bd, au, z, A, be, av, aw, l, B, C, bf, e, ax int32
	var bg, c int32
	var bh, ay, bi, bj, az, aA int64
	aB = m.G0
	D = 16
	f = aB - D
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n&D != 0 {
		goto h
	}
	if n&32 == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(a3)))
	if base.B2i32(k != 25520488)&base.B2i32(k != 25520512) == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-4))))
	if ba&1 != 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+15)))
	if bc != 3 {
		goto l
	}
	y = 0
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	az = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	if 238 <= uint64(az&510) {
		goto m
	}
	as = y
n:
	at = as & 255
	if uint32(at) <= 16 {
		goto o
	}
	au = 0
p:
	aA = bj * base.I64_extend_i32_u(au)
	z = base.I32_wrap_i64(aA)
	A = z + 8
	be = base.B2i32(uint32(A) < uint32(z))
	if uint32(A) < uint32(z) {
		goto q
	}
	av = A
r:
	aw = base.I32_wrap_i64(int64(uint64(aA) >> 32))
	if aw != 0 {
		goto s
	}
	l = av
t:
	B = l - base.B2i32(l != 0)
	C = B&-8 + 8
	bf = base.B2i32(uint32(C) < uint32(B))
	if uint32(C) < uint32(B) {
		goto u
	}
	e = C
v:
	if base.B2i32(uint32(e) < 8)|bf|(aw|base.B2i32(l == 0))|be != 0 {
		goto w
	}
	if 4294967279 < uint32(e) {
		goto x
	}
	ax = (0-e)&7 + e
	if 135 < uint32(ax) {
		goto y
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>3))+uint32(_consts[31]))))
	c = bg
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c & 255
w:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619459
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if d == 25358736 {
		goto A
	}
	if base.B2i32(d != 25515568)&base.B2i32(d != 25515592) == 0 {
		goto B
	}
	if base.B2i32(uint32(d) < 25493792)|base.B2i32(25494080 <= uint32(d)) == 0 {
		goto C
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>6)&31)+uint32(_consts[31]))))
	u = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai == u {
		v = u
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if aV == 0 {
		v = u
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aW&128 != 0 {
		goto D
	}
	aj = 1
E:
	v = aj
c:
	c = v + aU
	goto a
A:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = aD - 16
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	E = o - int32(uint32(aE)>>18)&16376
	F = 2
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G != 0 {
		goto F
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if K == 0 {
		c = F
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	q = aH
	L = K << 2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(E-aI) <= 1048575 {
		goto d
	}
	N = 4
	O = L - N
	if O != 0 {
		q = q + N
		L = O
		goto H
	}
	c = F
	goto a
d:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 14 < uint32(P) {
		goto I
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[69]))))
	c = aJ
	goto a
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = aF
	H = G << 2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(E-aG) <= 1048575 {
		goto d
	}
	I = 4
	J = H - I
	if J != 0 {
		p = p + I
		H = J
		goto J
	}
	goto G
I:
	c = 5
	goto a
B:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	c = int32(uint32(aK)>>3) & 1
	goto a
C:
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(l0+20))))
	if bh<<32 == -498216206336 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if ay&-4294967296 != -523986010112 {
		goto L
	}
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	af = aR
N:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+5))))
	if uint32(ag) <= 16 {
		ah = ag
		goto e
	}
	j = 27
b:
	c = j & 255
	goto a
K:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aL)>>6)&31)+uint32(_consts[31]))))
	r = 0
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S == r {
		s = r
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if aO == 0 {
		s = r
		goto f
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(R)+6)))
	if aP&128 != 0 {
		goto O
	}
	T = 1
P:
	s = T
f:
	j = s + aM
	goto b
O:
	T = 2
	goto P
e:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[31]))))
	j = aT + 2
	goto b
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	V = 25494368
	if uint32(h) < uint32(V) {
		goto R
	}
	W = V
S:
	if uint32(h) < 25494080 {
		goto T
	}
	X = W
U:
	i = base.I32_div_s(h-X, int32(24))
	Y = 0
	Z = base.B2i32(int32(base.Ui32(int32(28671))>>(uint(i)%32))&1 == Y)
	if base.B2i32(14 < uint32(i))|Z == Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if base.I32_wrap_i64(ay) == l0+48 {
		goto Q
	}
	goto M
W:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
R:
	W = 25494080
	goto S
T:
	X = 25493792
	goto U
V:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[70])))
	if 96 < uint32(aa*ab) {
		af = h
		goto N
	}
	if base.B2i32(14 < uint32(i))|Z != 0 {
		goto W
	}
	ac = 1
	ad = aa * ab
	if uint32(ad) <= uint32(ac) {
		goto X
	}
	t = ad
Y:
	ae = (0-t)&7 + t
	if 103 < uint32(ae) {
		j = 27
		goto b
	}
	ah = int32(uint32(ae)>>3) + 4
	goto e
X:
	t = ac
	goto Y
D:
	aj = 2
	goto E
i:
	bi = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bi
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aY+5))))
	if uint32(al) <= 15 {
		goto Z
	}
	am = 25
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, ak, f+8)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto ab
	}
	an = 1
ac:
	c = am + an
	goto a
Z:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[71]))))
	am = aZ
	goto aa
ab:
	an = 2
	goto ac
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+15)))
	if a5 != 2 {
		goto z
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+93)))
	w = 0
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ap == w {
		x = w
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if a7 == 0 {
		x = w
		goto g
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
	if a8&128 != 0 {
		goto ad
	}
	aq = 1
ae:
	x = aq
g:
	c = x + a6
	goto a
ad:
	aq = 2
	goto ae
k:
	c = 5
	goto a
m:
	as = base.I32_wrap_i64(int64(uint64(az)>>1)) - 111
	goto n
o:
	bd = *(*int32)(unsafe.Add(a, uint32(at<<2)+uint32(_consts[72])))
	au = bd
	goto p
q:
	av = y
	goto r
s:
	l = 8
	goto t
u:
	e = y
	goto v
x:
	c = 2
	goto a
y:
	c = 25
	goto a
}
func Fn7026(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, i, B, t, n, Y, Z, d, e, aa, g, C, ab, ac, ad, ae int32
	var af, ag, ah, ai, D, E, aj, ak, al, am, o, c, an, ao, ap, aq int32
	var F, ar, G, as, H, at, au, av, aw, I, ax, ay, J, az, K, L int32
	var aA, bi, aB, p, N, aC, q, bj, bk, f, bl, r, aD, O, aE, u int32
	var aF, aG, aH, aI, P, aJ, aK, aL, bm, aM, aN, aO, aP, aQ, Q, R int32
	var S, aR, bn, aS, aT, aU, T, U, aV, bo, bp, aW, aX, bq, br, v int32
	var bs, j, k, aY, bt, aZ, w, a0, bu, V, a1, bv, a2, a3, a4, bw int32
	var W, a5, bx, a6, a7, by, bz, bA, bB, bC, bD, bE, bF, x, l, y int32
	var bG, a8, z, X, a9, bH, ba, bb, bc, bd, s, bI, bJ, be, A int32
	var bf, bg, h int64
	_ = bs
	bh = m.G0
	i = bh - 16
	m.G0 = i
	B = 2
	if 1073741824 < uint32(l1) {
		A = B
		goto d
	}
	bf = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(bf)>>32)) != 0 {
		A = B
		goto d
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	n = Fn1061(m, base.I32_wrap_i64(bf))
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		A = B
		goto d
	}
	if l1 == 0 {
		goto e
	}
	Y = l1 & 7
	Z = n + l1<<2
	if uint32(l1) < 8 {
		goto j
	}
	d = n
	e = Z
	aa = l1 & 2147483640
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(d+4))) = g
	C = 8
	*(*int64)(unsafe.Add(a, uint32(e+C))) = h
	*(*int32)(unsafe.Add(a, uint32(d+C))) = g
	ab = 16
	*(*int64)(unsafe.Add(a, uint32(e+ab))) = h
	*(*int32)(unsafe.Add(a, uint32(d+12))) = g
	ac = 24
	*(*int64)(unsafe.Add(a, uint32(e+ac))) = h
	*(*int32)(unsafe.Add(a, uint32(d+ab))) = g
	ad = 32
	*(*int64)(unsafe.Add(a, uint32(e+ad))) = h
	*(*int32)(unsafe.Add(a, uint32(d+20))) = g
	*(*int64)(unsafe.Add(a, uint32(e+40))) = h
	*(*int32)(unsafe.Add(a, uint32(d+ac))) = g
	*(*int64)(unsafe.Add(a, uint32(e+48))) = h
	*(*int32)(unsafe.Add(a, uint32(d+28))) = g
	*(*int64)(unsafe.Add(a, uint32(e+56))) = h
	ae = d + ad
	af = e - -64
	ag = aa - C
	if ag != 0 {
		d = ae
		e = af
		aa = ag
		goto k
	}
	if Y == 0 {
		goto e
	}
	ah = ae
	ai = af
l:
	D = ah
	E = ai
	aj = Y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	ak = aj - 1
	if ak != 0 {
		D = D + 4
		E = E + 8
		aj = ak
		goto m
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto n
	}
	al = base.I32_clz(l1 - 1)
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(al) | bg&-256 + 256
	if t != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	A = 1
d:
	m.G0 = i + 16
	m.StepsLeft = b
	return A
j:
	ah = n
	ai = Z
	goto l
n:
	al = 32
	goto o
p:
	am = int32(1) << (uint(32-base.I32_wrap_i64(bg)&255) % 32)
	o = t
	c = t + am<<2
	an = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ao) < 2 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aq = 32 - ap
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = ao & -2
	G = int32(uint32(ar) >> (uint(ap) % 32))
	as = 2
	H = F + G<<(uint(as)%32)
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(at) < uint32(as) {
		goto s
	}
	av = -1
	aw = H
	I = 1
	ax = G
	ay = at
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay | J
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = (I + ax) & int32(int64(av<<(uint(aq)%32))^int64(av))
	L = az + K<<2
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(J) < uint32(aA) {
		aw = L
		I = I + J
		ax = K
		ay = aA
		goto t
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aB = L
	p = az + int32(1)<<(uint(32-bi)%32)<<2 + K<<3
u:
	*(*int32)(unsafe.Add(a, uint32(aB))) = ar
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if N != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
g:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(bE) < 2 {
		goto f
	}
	bF = m.G0
	x = bF - 16
	m.G0 = x
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if l != 0 {
		goto w
	}
x:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(bd&-1048576)))
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = c
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if bI != 1 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+156))
	if c == bJ {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1413(m, s+128, x+12)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = x + 16
f:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	be = an + 1
	if be != am {
		o = o + 4
		c = c + 8
		an = be
		goto r
	}
	goto q
s:
	if F != 0 {
		goto z
	}
	au = 0
A:
	aB = H
	p = F + au<<2 + G<<3
	goto u
z:
	au = int32(1) << (uint(aq) % 32)
	goto A
v:
	aC = N & -1048576
	q = *(*int32)(unsafe.Add(a, uint32(aC)))
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if bj != 1 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if c == bk {
		goto B
	}
	f = q + 128
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bl == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = -2
	O = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aE = O * -480352335
	if uint32(aE) <= 1 {
		goto C
	}
	u = aE & aD
D:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aG = int32(uint32(u) >> (uint(aF) % 32))
	aH = aG << 2
	aI = r + aH
	P = *(*int32)(unsafe.Add(a, uint32(aI)))
	if P == 0 {
		goto a
	}
	aJ = 32 - aF
	if r != 0 {
		goto E
	}
	aK = 0
F:
	aL = r + aK<<2
	if u == P&-2 {
		goto G
	}
H:
	aM = -1
	aN = int32(int64(aM<<(uint(aJ)%32)) ^ int64(aM))
	aO = aN & (aG + 1)
	aP = r + aO<<2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto a
	}
	Q = 2
	R = aQ
	S = aO
	aR = aP
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == R&-2 {
		goto J
	}
K:
	aS = (Q + S) & aN
	aT = r + aS<<2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != 0 {
		Q = Q + 1
		R = aU
		S = aS
		aR = aT
		goto I
	}
a:
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	j = *(*int32)(unsafe.Add(a, uint32(aC)))
	if j == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	k = j + 128
	aY = i + 12
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if bt != 1 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	w = *(*int32)(unsafe.Add(a, uint32(j)+256))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if a0 != 0 {
		goto L
	}
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if a4 != 0 {
		goto N
	}
O:
	by = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if by != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(bB) < uint32(bC) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 20)
	a = m.M
	b = m.StepsLeft
c:
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = 0
	goto a
C:
	u = aD
	goto D
E:
	aK = int32(1) << (uint(aJ) % 32)
	goto F
h:
	if uint32(T) < 2 {
		goto a
	}
	if T&1 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
S:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = 1
	aX = bp - aW
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aX
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if br != 0 {
		goto T
	}
	v = 0
U:
	if base.B2i32(uint32(v) < 5)|base.B2i32(uint32(int32(uint32(v)>>2)) < uint32(aX)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bs = Fn1135(m, f, int32(uint32(v)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
G:
	bm = *(*int32)(unsafe.Add(a, uint32(aH+aL)))
	if bm == O {
		T = P
		U = aI
		goto h
	}
	goto H
J:
	bn = *(*int32)(unsafe.Add(a, uint32(aL+S<<2)))
	if bn == O {
		T = R
		U = aR
		goto h
	}
	goto K
R:
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bo + aV
	goto S
T:
	v = aW << (uint(32-bq) % 32)
	goto U
V:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	V = bu
	a1 = a0 << 2
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aZ-bv) <= 1048575 {
		goto c
	}
	a2 = 4
	a3 = a1 - a2
	if a3 != 0 {
		V = V + a2
		a1 = a3
		goto W
	}
	goto M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(w)+80))
	W = bw
	a5 = a4 << 2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(aZ-bx) <= 1048575 {
		goto c
	}
	a6 = 4
	a7 = a5 - a6
	if a7 != 0 {
		W = W + a6
		a5 = a7
		goto X
	}
	goto O
P:
	m.StepsLeft = b - 1
	bz = Fn1535(m, k, j+156)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto V
	}
	goto Q
w:
	y = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if y != 0 {
		goto Y
	}
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if bc != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto x
Y:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	a8 = int32(1) << (uint(32-bG) % 32)
	z = a8<<2 + y + 16
	X = y
	a9 = a8
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(bH) < 2 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z-12)))
	if z == ba {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
i:
	bb = a9 - 1
	if bb != 0 {
		z = z + 32
		X = X + 4
		a9 = bb
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto ab
y:
	*(*int32)(unsafe.Add(a, uint32(s)+156)) = 0
	goto b
}
func Fn7123(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, d, y, I, ar, z, J, K, L, j, A, N, O, P, c, k int32
	var B, Q, R, as, l, n, at, au, S, o, T, av, aw, ax, U, ay int32
	var V, az, W, p, C, e, f, aA, aB, aC, aD, X, Y, aE, aF, aG int32
	var aH, aI, Z, aa, aJ, ab, ac, ad, h, D, E, q, aK, ae, af, aL int32
	var F, aM, aN, ag, aO, r, aP, aQ, s, aR, aS, t, aT, aU, u, aV int32
	var G, ah, aW, ai, v, aj, aX, aY, aZ, ak, a0, a1, al, g, am, a2 int32
	var w, a3, an, ao, a4, x, a5 int32
	var a6, i, ap, a7, a8, a9, ba, H int64
	aq = m.G0
	d = aq - 32
	m.G0 = d
	y = 1
	if l1&3 == 0 {
		g = y
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if I == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	z = base.I32_wrap_i64(l1)
	J = z & 3
	switch J - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		g = y
	}
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
c:
	a4 = m.G0
	x = a4 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(x))) = ao - 1
	m.StepsLeft = b - 1
	a5 = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = a5
	base.Wasm_trap_unreachable()
	for {
	}
g:
	am = 0
	a2 = m.G0
	w = a2 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	m.StepsLeft = b - 1
	a3 = Fn10873(m, 8584077, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = a3
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = 4
	O = ar + I<<(uint(N)%32)
	P = 8
	c = l0 + 16
	k = 0
	B = j<<3 - P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(J == 1) == 0 {
		goto l
	}
	i = int64(uint64(l1) >> 2)
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = k + l
	at = *(*int32)(unsafe.Add(a, uint32(O-P)))
	if n == at {
		goto n
	}
	ah = n - 1
	if uint32(l) <= uint32(ah) {
		an = l
		ao = n
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = aW + ah<<3
	H = *(*int64)(unsafe.Add(a, uint32(ai)))
	if H&510 == 256 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aj == 0 {
		goto o
	}
	ak = aj
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	m.StepsLeft = b - 1
	a1 = Fn7388(m, v, a0, ak, d+8, d)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto e
	}
	g = 0
	goto a
i:
	K = z & -4
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L == 0 {
		g = y
		goto a
	}
	j = L
	A = K
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = 1
	A = z & -4
	goto d
q:
	g = 1
	goto a
l:
	Q = *(*int32)(unsafe.Add(a, uint32(A)+4))
	R = k + j
	if uint32(Q) <= uint32(R-1) {
		an = Q
		ao = R
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	a6 = *(*int64)(unsafe.Add(a, uint32(as+B)))
	i = a6
	goto m
b:
	al = k - 1
	if j+al != 0 {
		k = al
		B = B - 8
		goto k
	}
	goto q
n:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O-N))))
	if au == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	ap = 256
t:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	V = d + 24
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	W = 3
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	C = az + n<<(uint(W)%32) - p
	e = C >> (uint(W) % 32)
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == f {
		goto u
	}
	if f == 0 {
		goto v
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(p+f<<3-8)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF == f {
		goto w
	}
	Z = p
	aa = f
x:
	*(*int64)(unsafe.Add(a, uint32(aa<<3+Z))) = a8
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 1
	ac = aJ + ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	ad = f - ab
	if uint32(e) < uint32(ad) {
		goto y
	}
	F = ac
z:
	if uint32(F) <= uint32(e) {
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(aM+C))) = ba
B:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	G = aN + C
f:
	if G != 0 {
		goto b
	}
	g = 0
	goto a
r:
	if l != 0 {
		goto C
	}
	S = 8485692
D:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if T != 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	U = av + aw - ax
F:
	m.StepsLeft = b - 1
	ay = Fn7050(m, o, U, S)
	a = m.M
	b = m.StepsLeft
	g = ay
	goto a
C:
	S = 8484990
	goto D
E:
	U = T
	goto F
s:
	ap = i
	goto t
G:
	aU = m.G0
	u = aU - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	m.StepsLeft = b - 1
	aV = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = aV
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aS = m.G0
	t = aS - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t))) = h - 1
	m.StepsLeft = b - 1
	aT = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = aT
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aQ = m.G0
	s = aQ - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	m.StepsLeft = b - 1
	aR = Fn10873(m, 8584077, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = aR
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ag = 0
	aO = m.G0
	r = aO - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	m.StepsLeft = b - 1
	aP = Fn10873(m, 8584077, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = aP
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aA == e {
		goto I
	}
	X = p
	Y = e
J:
	a7 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(X+Y<<3))) = a7
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aE + 1
	goto B
I:
	m.StepsLeft = b - 1
	aB = Fn11044(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		G = 0
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aD
	Y = aC
	goto J
w:
	m.StepsLeft = b - 1
	aG = Fn11044(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		G = 0
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = aH
	aa = aI
	goto x
y:
	h = ad
	D = f<<3 - 8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = h - 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(q) <= uint32(E) {
		goto H
	}
	if uint32(q) <= uint32(h) {
		goto G
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = aK + D
	af = 8
	a9 = *(*int64)(unsafe.Add(a, uint32(ae-af)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = a9
	if uint32(e) < uint32(E) {
		h = E
		D = D - af
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = aL
	goto z
e:
	if l2 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(ai))) = i
	goto b
o:
	aX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = aX + aY - aZ
	goto p
}
func Fn7263(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, b, K, u, L, n, v, N, d, w, x, O, o, P, Q, R int32
	var y, S, z, T, U, p, V, W, q, g, X, e, Y, A, Z, aa int32
	var ab, B, ac, C, ad, ae, D, af, ag, r, ah, ai, h, aj, ak, s int32
	var al, am, an, i, ao, ap, j, aq int32
	var E, k, F, t, G, ar int64
	var H, as, l, I, f float64
	J = m.G0
	b = J - 80
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(K-8)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(v) <= 1 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int64)(unsafe.Add(a, uint32(O)))
	if E&-4294967296 == -498216206336 {
		goto g
	}
h:
	y = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 405, y, 3)
	a = m.M
	c = m.StepsLeft
	s = y
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	m.G0 = b + 80
	m.StepsLeft = c
	return s
i:
	ap = m.G0
	j = ap - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	m.StepsLeft = c - 1
	aq = Fn10873(m, 8584077, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = aq
	base.Wasm_trap_unreachable()
	for {
	}
j:
	an = m.G0
	i = an - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	m.StepsLeft = c - 1
	ao = Fn10873(m, 8584077, i)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = ao
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619528
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = m.G0
	d = N - 144
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 2
	w = d + 96
	m.StepsLeft = c - 1
	Fn1068(m, w, d+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	x = d + 48
	m.StepsLeft = c - 1
	Fn1068(m, x, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8452466
	*(*int32)(unsafe.Add(a, uint32(d))) = 8491999
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, d)
	a = m.M
	c = m.StepsLeft
	m.G0 = d + 144
	s = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	S = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if S != o {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(U) <= 1 {
		goto n
	}
	p = T + 8
o:
	k = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(k) <= 18446743536838639615 {
		goto p
	}
	m.StepsLeft = c - 1
	V = Fn1672(m, l0, p, b+32)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		goto q
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+32))
	l = as
r:
	F = base.I64_reinterpret_f64(l)
	if F == int64(-9223372036854775807-1) {
		f = float64(0)
		goto c
	}
	if 9218868437227405311 < uint64(F&9223372036854775807) {
		goto d
	}
	I = float64(0)
	if base.F64_eq(l, I) != 0 {
		f = I
		goto c
	}
	f = base.F64_add(base.F64_trunc(l), float64(0))
c:
	if base.F64_lt(f, float64(0)) != 0 {
		goto d
	}
	if base.F64_gt(f, float64(4.294967295e+09)) == 0 {
		goto s
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8400389
	*(*int32)(unsafe.Add(a, uint32(b))) = 25519340
	m.StepsLeft = c - 1
	Fn11038(m, l0, 382, b, 3)
	a = m.M
	c = m.StepsLeft
q:
	h = 0
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	s = h
	goto b
g:
	o = base.I32_wrap_i64(E)
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 25520368 {
		goto l
	}
	goto h
m:
	z = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 408, z, 3)
	a = m.M
	c = m.StepsLeft
	h = z
	goto a
s:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = *(*int32)(unsafe.Add(a, uint32(W+16)))
	g = *(*int32)(unsafe.Add(a, uint32(q)+4))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if X != 1 {
		goto k
	}
	e = base.I32_wrap_i64(base.I64_trunc_sat_f64_u(f))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(Y) <= uint32(e) {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(A) <= uint32(e) {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+e<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(B) <= uint32(e) {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	t = *(*int64)(unsafe.Add(a, uint32(ac+e<<3)))
	G = t & 510
	if base.B2i32(G != 232)&base.B2i32(G != 210) == 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	D = 0
	m.StepsLeft = c - 1
	af = Fn7433(m, l0, aa+ae, b+8, b+40)
	a = m.M
	c = m.StepsLeft
	if af == D {
		r = D
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(ag-16))) = ar
	r = 1
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	h = r
	goto a
n:
	p = 8637704
	goto o
p:
	if uint64(k) < 18446743528248705024 {
		goto v
	}
	H = base.F64_convert_i32_s(base.I32_wrap_i64(k))
w:
	l = H
	goto r
v:
	H = base.F64_reinterpret_i64(k)
	goto w
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8400389
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25519340
	m.StepsLeft = c - 1
	Fn11038(m, l0, 378, b+16, 3)
	a = m.M
	c = m.StepsLeft
	h = 0
	goto a
u:
	C = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 402, C, 3)
	a = m.M
	c = m.StepsLeft
	r = C
	goto e
}
func Fn7422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var ao, h, i, b, f, C, u, D, E, F, v, G, H, I, w, J int32
	var K, L, x, N, O, y, l, n, o, p, e, P, j, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, q int32
	var r, s, t, ai, ap, aq, z, ar, aj, as, at, au, av, aw, ax, c int32
	var d, ay, az, A, aA, ak, B, al, am, an, k int32
	ao = m.G0
	h = ao - 16
	m.G0 = h
	i = 8523174
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == f {
		c = b
		d = i
		goto a
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	u = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	D = C & 255
	if 0 <= C {
		goto e
	}
	if b == u {
		c = b
		d = i
		goto a
	}
	E = D & 127
	F = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	v = f + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	G = F & 255
	if 0 <= F {
		goto f
	}
	if b == v {
		c = b
		d = i
		goto a
	}
	H = G<<7&16256 | E
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	w = f + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	J = I & 255
	if 0 <= I {
		goto g
	}
	if b == w {
		c = b
		d = i
		goto a
	}
	K = J<<14&2080768 | H
	L = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	x = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	N = L & 255
	if 0 <= L {
		goto h
	}
	if b == x {
		c = b
		d = i
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	y = f + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	if 15 < uint32(O) {
		goto i
	}
	e = y
	P = N<<21&266338304 | O<<28 | K
j:
	if P != 0 {
		goto k
	}
	j = 8496978
	if b == e {
		c = b
		d = j
		goto a
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	R = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	S = Q & 255
	T = 0
	if T <= Q {
		goto l
	}
	if R == b {
		c = b
		d = j
		goto a
	}
	U = S & 127
	V = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	W = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	X = V & 255
	if 0 <= V {
		goto m
	}
	if W == b {
		c = b
		d = j
		goto a
	}
	Y = X<<7&16256 | U
	Z = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	aa = e + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = Z & 255
	if 0 <= Z {
		goto n
	}
	if aa == b {
		c = b
		d = j
		goto a
	}
	ac = ab<<14&2080768 | Y
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	ae = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = ad & 255
	if 0 <= ad {
		goto o
	}
	if ae == b {
		c = b
		d = j
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ah = e + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
	if 15 < uint32(ag) {
		c = ah
		d = j
		goto a
	}
	t = af<<21&266338304 | ag<<28 | ac
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if uint32(ap) <= uint32(t) {
		goto q
	}
	z = 1
	ar = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(ar+t<<2)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+15)))
	if as != z {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+31)))
	if av != 0 {
		k = z
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(aj)+164))
	if aw == 0 {
		k = z
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = ax
	d = 8495206
a:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = az + c - ay
	A = 0
	aA = m.G0
	ak = 16
	B = aA - ak
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	m.StepsLeft = g - 1
	al = Fn5133(m, 8452102, h)
	a = m.M
	g = m.StepsLeft
	m.G0 = B + ak
	if al == 0 {
		k = A
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	if an == 0 {
		k = A
		goto b
	}
	m.StepsLeft = g - 1
	Fn1062(m, an)
	a = m.M
	g = m.StepsLeft
	k = A
b:
	m.G0 = h + 16
	m.StepsLeft = g
	return k
c:
	e = l
	P = int32(int64(n<<(uint(o)%32)) | int64(p))
	goto j
e:
	l = u
	n = D
	o = 0
	p = 0
	goto c
f:
	l = v
	n = G
	o = 7
	p = E
	goto c
g:
	l = w
	n = J
	o = 14
	p = H
	goto c
h:
	l = x
	n = N
	o = 21
	p = K
	goto c
i:
	c = y
	d = i
	goto a
k:
	c = e
	d = 8523157
	goto a
d:
	t = int32(int64(r<<(uint(q)%32)) | int64(s))
	goto p
l:
	q = 0
	r = S
	s = T
	goto d
m:
	q = 7
	r = X
	s = U
	goto d
n:
	q = 14
	r = ab
	s = Y
	goto d
o:
	q = 21
	r = af
	s = ac
	goto d
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = aq
	d = 8448488
	goto a
r:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = at
	d = 8507700
	goto a
}
func Fn7428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, c, l, d, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, aI, g, w, aJ, aK, aL, T, U, V, p, q, r int32
	var s, W, X, aM, h, x, aN, aO, aP, Y, Z, aa, ab, ac, n, e int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, aQ, i, y, aR, aS, aT, av, aw, ax, t, u, v, o, ay int32
	var aU, j, z, aV, aW, aX, az, aA, aB, aC, aY, k, A, aZ, a0, a1 int32
	var aD, aE, aF, a2, B, aG, f int32
	aH = m.G0
	c = aH - 80
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == d {
		goto b
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	D = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	E = C & 255
	if 0 <= C {
		goto k
	}
	if l == D {
		goto b
	}
	F = E & 127
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	H = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	I = G & 255
	if 0 <= G {
		goto l
	}
	if l == H {
		goto b
	}
	J = I<<7&16256 | F
	K = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	L = d + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	N = K & 255
	if 0 <= K {
		goto m
	}
	if l == L {
		goto b
	}
	O = N<<14&2080768 | J
	P = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	Q = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = P & 255
	if 0 <= P {
		goto n
	}
	if l == Q {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 5
	if 15 < uint32(S) {
		goto b
	}
	s = R<<21&266338304 | S<<28 | O
o:
	if uint32(s) <= uint32(l3) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	W = 16
	X = c + W
	aM = m.G0
	h = aM - W
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	m.StepsLeft = b - 1
	x = Fn5133(m, 8445832, X)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto q
	}
r:
	m.G0 = h + 16
	f = 0
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
s:
	ab = s
	ac = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == e {
		goto c
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ae = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = ad & 255
	ag = 0
	if ag <= ad {
		goto u
	}
	if n == ae {
		goto c
	}
	ah = af & 127
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aj = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = ai & 255
	if 0 <= ai {
		goto v
	}
	if n == aj {
		goto c
	}
	al = ak<<7&16256 | ah
	am = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	an = e + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = am & 255
	if 0 <= am {
		goto w
	}
	if n == an {
		goto c
	}
	ap = ao<<14&2080768 | al
	aq = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	ar = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = aq & 255
	if 0 <= aq {
		goto x
	}
	if n == ar {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 5
	if 15 < uint32(at) {
		goto c
	}
	o = as<<21&266338304 | at<<28 | ap
y:
	if uint32(l3) <= uint32(o) {
		goto z
	}
	if uint32(o) < uint32(ac) {
		goto A
	}
	m.StepsLeft = b - 1
	a2 = Fn7426(m, l0, l1, l2, c+72)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto B
	}
	B = 1
	aG = ab - B
	if aG != 0 {
		ab = aG
		ac = o + B
		goto t
	}
	f = B
	goto a
d:
	s = int32(int64(q<<(uint(p)%32)) | int64(r))
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	aI = m.G0
	g = aI - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	m.StepsLeft = b - 1
	w = Fn5133(m, 8445850, c)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto C
	}
D:
	m.G0 = g + 16
	f = 0
	goto a
k:
	p = 0
	q = E
	r = 0
	goto d
l:
	p = 7
	q = I
	r = F
	goto d
m:
	p = 14
	q = N
	r = J
	goto d
n:
	p = 21
	q = R
	r = O
	goto d
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + aL - aJ
	m.StepsLeft = b - 1
	T = Fn5132(m, 8452102, g)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	if V == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto D
p:
	if s != 0 {
		goto s
	}
	f = 1
	goto a
q:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h))) = aO + aP - aN
	m.StepsLeft = b - 1
	Y = Fn5132(m, 8452102, h)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y
	if aa == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto r
e:
	o = int32(int64(u<<(uint(t)%32)) | int64(v))
	goto y
c:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	au = c + 32
	aQ = m.G0
	i = aQ - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = au
	m.StepsLeft = b - 1
	y = Fn5133(m, 8400175, au)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto E
	}
F:
	m.G0 = i + 16
	f = 0
	goto a
u:
	t = 0
	u = af
	v = ag
	goto e
v:
	t = 7
	u = ak
	v = ah
	goto e
w:
	t = 14
	u = ao
	v = al
	goto e
x:
	t = 21
	u = as
	v = ap
	goto e
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + aT - aR
	m.StepsLeft = b - 1
	av = Fn5132(m, 8452102, i)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	if ax == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
h:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto F
z:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	ay = c - -64
	aU = m.G0
	j = aU - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ay
	m.StepsLeft = b - 1
	z = Fn5133(m, 8516604, ay)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		goto G
	}
H:
	m.G0 = j + 16
	f = 0
	goto a
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(j))) = aW + aX - aV
	m.StepsLeft = b - 1
	az = Fn5132(m, 8452102, j)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	if aB == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto H
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	aC = c + 48
	aY = m.G0
	k = aY - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aC
	m.StepsLeft = b - 1
	A = Fn5133(m, 8400153, aC)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto I
	}
J:
	m.G0 = k + 16
	f = 0
	goto a
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = a0 + a1 - aZ
	m.StepsLeft = b - 1
	aD = Fn5132(m, 8452102, k)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	if aF == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
j:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto J
B:
	f = 0
	goto a
}
func Fn7447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, A, q, ak, h, al, B, am, r, an, C, D, ao, ap, aq int32
	var ar, as, at, s, E, F, G, H, I, au, av, aw, J, ax, ay, t int32
	var az, aA, k, aB, aC, aD, aE, aF, u, K, aG, aH, l, aI, d, aJ int32
	var n, aK, L, g, aL, N, aM, aN, v, O, P, aO, aP, aQ, i, aR int32
	var aS, Q, R, S, aT, aU, aV, T, U, V, o, aW, aX, W, f, X int32
	var aY, aZ, Y, a0, a1, w, a2, Z, a3, a4, a5, a6, a7, a8, a9, ba int32
	var aa, bb, bc, ab, ac, bd, be, bf, bg, bh, bi, ad, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, x, bu, p, bv, ae, bw, bx, y int32
	var af, ag, ah, by, bz, z, j, ai, aj, bA, bB, bC, bD int64
	e = m.G0
	b = e + -64
	m.G0 = b
	A = 1
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ak&A != 0 {
		x = q
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(q-8)))
	if af&-4294967296 != -498216206336 {
		x = q
		goto b
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+60)) = uint32(af)
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = e + -12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	if 97 <= uint32(l1) {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	r = am + 72
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	C = *(*int32)(unsafe.Add(a, uint32(an+56)))
	D = l1 << 3
	ao = *(*int32)(unsafe.Add(a, uint32(C+D)))
	if ao == 0 {
		goto j
	}
	s = B
	E = C
k:
	F = *(*int32)(unsafe.Add(a, uint32(E+D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	if F == 0 {
		ae = s
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + -24
	H = e + -48
	I = G
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if au != 0 {
		goto m
	}
	J = I
n:
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	t = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if t != 1 {
		goto o
	}
	m.StepsLeft = c - 1
	az = Fn5002(m, l0, H, H)
	a = m.M
	c = m.StepsLeft
	if az == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = aA
p:
	if k == 0 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if k != aB {
		I = k
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	u = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	K = *(*int32)(unsafe.Add(a, uint32(u)+1004))
	if K == 0 {
		goto r
	}
	aa = K
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa | 4
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + -36
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + -56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bB | -498216206336
	m.StepsLeft = c - 1
	ab = Fn6838(m, l0, e+-4, e+-28, e+-48, 6)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto t
	}
u:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	ad = ab
v:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	y = ad
f:
	m.G0 = b - -64
	m.StepsLeft = c
	return y
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	y = 0
	goto f
i:
	bu = m.G0
	p = bu - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(p))) = l1
	m.StepsLeft = c - 1
	bv = Fn10873(m, 8584077, p)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[14])) = bv
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(l3))))
	*(*int64)(unsafe.Add(a, uint32(x-16))) = bD | -498216206336
	y = A
	goto f
j:
	m.StepsLeft = c - 1
	ap = Fn6632(m, l0, r, l1, 1)
	a = m.M
	c = m.StepsLeft
	if ap != 0 {
		ar = *(*int32)(unsafe.Add(a, uint32(r)))
		as = *(*int32)(unsafe.Add(a, uint32(ar+56)))
		at = *(*int32)(unsafe.Add(a, uint32(h)))
		s = at
		E = as
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = aq
	goto d
q:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = bt
	goto b
g:
	ad = 0
	goto v
e:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	goto g
m:
	m.StepsLeft = c - 1
	av = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if av == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = aw
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	k = t
	goto p
r:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[16])))
	l = 0
	aI = m.G0
	d = aI - 32
	m.G0 = d
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	n = *(*int32)(unsafe.Add(a, uint32(aH+888)))
	if n == l {
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aK&8 != 0 {
		goto w
	}
	m.StepsLeft = c - 1
	L = Fn6706(m, l0, n)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	if L != 0 {
		goto c
	}
	o = l
x:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	m.G0 = d + 32
	f = *(*int32)(unsafe.Add(a, uint32(u)+1004))
	if f == 0 {
		goto a
	}
	X = f & -1048576
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f-8)))
	Y = aZ & -4
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a0)+8))))
	if a1 == 0 {
		goto a
	}
	w = f & -1048576
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w|int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(a2)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w)+32))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if a3 == 1 {
		goto A
	}
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[13])))
	m.StepsLeft = c - 1
	Fn3508(m, a8, f, ba)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(u)+1004)) = o
	if o == 0 {
		goto g
	}
	aa = o
	goto s
C:
	W = 0
	m.StepsLeft = c - 1
	Fn10874(m, W, W)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+824)))
	if aL == 0 {
		goto h
	}
	by = *(*int64)(unsafe.Add(a, uint32(g)+816))
	bz = *(*int64)(unsafe.Add(a, uint32(g)+808))
	z = bz
	j = by
E:
	*(*int64)(unsafe.Add(a, uint32(g)+808)) = j
	ai = z<<23 ^ z
	aj = int64(uint64(j)>>26) ^ int64(uint64(ai)>>17) ^ j ^ ai
	*(*int64)(unsafe.Add(a, uint32(g)+816)) = aj
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(P)+944))
	if aO == O {
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(P)+940))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aQ
	m.StepsLeft = c - 1
	i = Fn3396(m, l0, 38)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = v
	if v != 0 {
		goto H
	}
	Q = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
	R = l0 + 28
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	if i != 0 {
		goto J
	}
	T = S
	U = l
	V = R
K:
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	o = U
	goto x
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	goto c
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = d + 16
	m.StepsLeft = c - 1
	Fn943(m, N)
	a = m.M
	c = m.StepsLeft
	ag = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = c - 1
	Fn943(m, N)
	a = m.M
	c = m.StepsLeft
	ah = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if ag|ah == 0 {
		goto h
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+824)))
	if aM != 0 {
		goto D
	}
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+824)) = uint8(aN)
	z = ag
	j = ah
	goto E
F:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(aR))
	bA = aj + j
	*(*uint32)(unsafe.Add(a, uint32(i)+8)) = uint32(bA)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = -1
	goto G
H:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Q = aS
	goto I
J:
	m.StepsLeft = c - 1
	aT = Fn6029(m, l0, d+24)
	a = m.M
	c = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = aU
	U = aT
	V = aV
	goto K
y:
	Y = X + 32
	goto z
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+68))
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+172)))
	if a5 != a7 {
		goto a
	}
	goto B
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = *(*int64)(unsafe.Add(a, uint32(ac-8)))
	*(*int64)(unsafe.Add(a, uint32(ac-16))) = bC
	goto u
}
func Fn7473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, b, k, K, L, N, s, t, O, l, P, Q, R, u, v, S int32
	var n, T, U, V, w, x, W, o, h, i, p, q, j, y, X, z int32
	var d, f, g, Y, Z, A, aa, ab, B, C, D, ac, E, r, ad, F int32
	var G, ae, af, H, I, e int32
	var ag, ah, ai, aj int64
	J = m.G0
	b = J - 80
	m.G0 = b
	switch l1 - 4 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		l = 800
		goto c
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		n = 1116
		goto d
	case 6:
		goto o
	case 7:
		goto p
	default:
		k = 1196
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25524632
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	ag = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	m.StepsLeft = c - 1
	N = Fn7685(m, l0, l2, L+k, b+48, 540, b+76)
	a = m.M
	c = m.StepsLeft
	if N != 0 {
		goto q
	}
	e = 0
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return e
r:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8601144
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = 0
	goto a
b:
	if i == 0 {
		goto s
	}
	p = 1
	q = h
t:
	if q&255 == 3 {
		y = p
		goto i
	}
	d = q
	f = p
	g = 0
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25524744
	A = 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	aj = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	aa = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(A)%32))+uint32(_consts[74])))
	m.StepsLeft = c - 1
	ab = Fn7685(m, l0, l2, Z+aa, b+32, 540, b+76)
	a = m.M
	c = m.StepsLeft
	if ab == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(B) < 2 {
		goto u
	}
	if base.B2i32(f == 0)|(g^1) != 0 {
		E = f
		goto j
	}
	D = 554
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	m.StepsLeft = c - 1
	Fn11038(m, l0, D, b, 1)
	a = m.M
	c = m.StepsLeft
	e = 0
	goto a
f:
	h = o
	i = 1
	goto b
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25524708
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	ai = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	m.StepsLeft = c - 1
	V = Fn7685(m, l0, l2, n+U, b+56, 540, b+76)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		goto h
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 3 < uint32(x) {
		h = w
		i = w
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[76]))))
	o = W
	goto f
p:
	n = 1228
	goto d
o:
	n = 1104
	goto d
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25524664
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	ah = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	m.StepsLeft = c - 1
	R = Fn7685(m, l0, l2, Q+l, b+40, 540, b+76)
	a = m.M
	c = m.StepsLeft
	if R != 0 {
		goto w
	}
	e = 0
	goto a
n:
	l = 1620
	goto c
m:
	l = 1164
	goto c
l:
	k = 292
	goto g
k:
	k = 2036
	goto g
q:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 2 < uint32(t) {
		h = s
		i = s
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[73]))))
	o = O
	goto f
w:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 4 < uint32(v) {
		h = u
		i = u
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[77]))))
	o = S
	goto f
i:
	X = base.B2i32(8 < uint32(l1))
	if 8 < uint32(l1) {
		goto x
	}
	z = y
y:
	d = 3
	f = z
	g = X
	goto e
z:
	j = 0
	if 1 < uint32((l5-3)&255) {
		d = l3
		f = j
		g = j
		goto e
	}
	if uint32(l1-9) < 4294967294 {
		y = j
		goto i
	}
	d = 3
	f = 1
	g = j
	goto e
s:
	if l3 != 3 {
		goto z
	}
	p = base.B2i32(uint32(l1-6) < 3)
	q = l4
	goto t
x:
	z = 0
	goto y
j:
	r = 255
	ad = base.B2i32(uint32((l5-5)&r) < 254)
	if ad|base.B2i32(uint32((d-3)&r) < 2) == 0 {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(l6)+1)) = uint8(E)
	if uint32((l5-5)&r) < 254 {
		goto B
	}
	H = 4
C:
	if uint32(l1-9) < 4294967294 {
		goto D
	}
	I = H
E:
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(I)
	e = 1
	goto a
u:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[78]))))
	if g&base.B2i32(C == 1) == 0 {
		E = C
		goto j
	}
	D = 552
	goto v
A:
	F = d & 255
	if 3 <= uint32(F) {
		goto r
	}
	G = 2
	ae = *(*int32)(unsafe.Add(a, uint32(F<<(uint(G)%32))+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(G)%32))+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	m.StepsLeft = c - 1
	Fn11038(m, l0, 551, b+16, 1)
	a = m.M
	c = m.StepsLeft
	e = 0
	goto a
B:
	H = d
	goto C
D:
	I = d
	goto E
}
func Fn8050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aD, e, aE, aF, aG, aH, f, k, aI, P, b, aJ, aK, Q, j int32
	var aL, aM, aN, aO, aP, aQ, R, h, aR, aS, aT, aU, aV, aW, aX, aY int32
	var S, g, aZ, a0, a1, a2, a3, a4, a5, a6, a7, T, i, a8, a9, ba int32
	var bb, bc, bd, be, U, V, bf, n, bg, W, bh, bi, X, o, p, q int32
	var Y, Z, aa, r, ab, ac, bj, s, bk, ad, bl, bm, ae, t, u, v int32
	var af, ag, ah, w, ai, aj, bn, x, bo, ak, bp, bq, al, y, z, A int32
	var am, an, ao, B, ap, aq, br, C, bs, ar, bt, bu, as, D, E, F int32
	var at, au, av, G, aw, ax, bv, H, bw, ay, bx, by, az, I, J, K int32
	var aA, aB, aC, L, N, O, d, bz, bA int32
	l = 0
	aD = m.G0
	e = aD - 32
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[16])))
	m.StepsLeft = c - 1
	aH = Fn8046(m, l0, l1, aG+1596, e+28)
	a = m.M
	c = m.StepsLeft
	if aH == l {
		d = l
		goto b
	}
	f = 1
	k = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if k == 0 {
		d = f
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aI&16 != 0 {
		b = k
		goto d
	}
	m.StepsLeft = c - 1
	P = Fn5955(m, k, l0)
	a = m.M
	c = m.StepsLeft
	if P != 0 {
		b = P
		goto d
	}
	d = 0
b:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	m.G0 = e + 32
	m.StepsLeft = c
	return d
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch aJ - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
a:
	U = 8481580
	V = 8
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bf != V {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n&1024 != 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n&64 != 0 {
		goto o
	}
	X = bi
p:
	o = X
	p = U
	q = 7
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Y != Z {
		goto r
	}
	aa = 1
	if q != 0 {
		o = o + 2
		p = p + aa
		q = q - aa
		goto q
	}
r:
	r = base.B2i32(Y == Z)
e:
	if r != 0 {
		goto s
	}
	ab = 8456269
	ac = 9
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bj != ac {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&1024 != 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s&64 != 0 {
		goto v
	}
	ae = bm
w:
	t = ae
	u = ab
	v = 8
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if af != ag {
		goto y
	}
	ah = 1
	if v != 0 {
		t = t + 2
		u = u + ah
		v = v - ah
		goto x
	}
y:
	w = base.B2i32(af == ag)
f:
	if w != 0 {
		goto z
	}
	ai = 8523567
	aj = 10
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bn != aj {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x&1024 != 0 {
		goto B
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x&64 != 0 {
		goto C
	}
	al = bq
D:
	y = al
	z = ai
	A = 9
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if am != an {
		goto F
	}
	ao = 1
	if A != 0 {
		y = y + 2
		z = z + ao
		A = A - ao
		goto E
	}
F:
	B = base.B2i32(am == an)
g:
	if B != 0 {
		goto G
	}
	ap = 8533506
	aq = 9
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if br != aq {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C&1024 != 0 {
		goto I
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C&64 != 0 {
		goto J
	}
	as = bu
K:
	D = as
	E = ap
	F = 8
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if at != au {
		goto M
	}
	av = 1
	if F != 0 {
		D = D + 2
		E = E + av
		F = F - av
		goto L
	}
M:
	G = base.B2i32(at == au)
h:
	if G != 0 {
		goto N
	}
	aw = 8476827
	ax = 8
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bv != ax {
		goto O
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H&1024 != 0 {
		goto P
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H&64 != 0 {
		goto Q
	}
	az = by
R:
	I = az
	J = aw
	K = 7
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aA != aB {
		goto T
	}
	aC = 1
	if K != 0 {
		I = I + 2
		J = J + aC
		K = K - aC
		goto S
	}
T:
	L = base.B2i32(aA == aB)
i:
	if L != 0 {
		goto U
	}
	N = 0
	m.StepsLeft = c - 1
	O = Fn5450(m, l0, b, 34)
	a = m.M
	c = m.StepsLeft
	if O == N {
		d = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e))) = 8519445
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, e, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
	d = N
	goto b
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T&64 != 0 {
		goto V
	}
	i = a7
W:
	if T&1024 == 0 {
		goto X
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if bd^1853190772|(be^99) != 0 {
		goto a
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	d = f
	goto b
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S&64 != 0 {
		goto Z
	}
	g = aY
aa:
	if S&1024 == 0 {
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if a5^1634760805|(a6^25710) != 0 {
		goto a
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	d = f
	goto b
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R&64 != 0 {
		goto ad
	}
	h = aQ
ae:
	if R&1024 == 0 {
		goto af
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if aW^1869573222|(aX^114) != 0 {
		goto c
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	d = f
	goto b
j:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q&64 != 0 {
		goto ah
	}
	j = aK
ai:
	if Q&1024 == 0 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP != 1818846563 {
		goto a
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	d = f
	goto b
ah:
	j = b + 8
	goto ai
aj:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if aL != 99 {
		goto a
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	if aM != 101 {
		goto a
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if aN != 105 {
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if aO == 108 {
		goto ak
	}
	goto a
ad:
	h = b + 8
	goto ae
af:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if aR != 102 {
		goto c
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if aS != 108 {
		goto c
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if aT != 111 {
		goto c
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if aU != 111 {
		goto c
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if aV == 114 {
		goto ag
	}
	goto c
Z:
	g = b + 8
	goto aa
ab:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aZ != 101 {
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if a0 != 120 {
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if a1 != 112 {
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if a2 != 97 {
		goto a
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if a3 != 110 {
		goto a
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if a4 == 100 {
		goto ac
	}
	goto a
V:
	i = b + 8
	goto W
X:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if a8 != 116 {
		goto a
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if a9 != 114 {
		goto a
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if ba != 117 {
		goto a
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if bb != 110 {
		goto a
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	if bc != 99 {
		goto a
	}
	goto Y
m:
	r = 0
	goto e
n:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n&64 != 0 {
		goto al
	}
	W = bg
am:
	m.StepsLeft = c - 1
	bh = Fn1011(m, U, W, V)
	a = m.M
	c = m.StepsLeft
	r = base.B2i32(bh == 0)
	goto e
al:
	W = b + 8
	goto am
o:
	X = b + 8
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 4
	d = f
	goto b
t:
	w = 0
	goto f
u:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s&64 != 0 {
		goto an
	}
	ad = bk
ao:
	m.StepsLeft = c - 1
	bl = Fn1011(m, ab, ad, ac)
	a = m.M
	c = m.StepsLeft
	w = base.B2i32(bl == 0)
	goto f
an:
	ad = b + 8
	goto ao
v:
	ae = b + 8
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	d = f
	goto b
A:
	B = 0
	goto g
B:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x&64 != 0 {
		goto ap
	}
	ak = bo
aq:
	m.StepsLeft = c - 1
	bp = Fn1011(m, ai, ak, aj)
	a = m.M
	c = m.StepsLeft
	B = base.B2i32(bp == 0)
	goto g
ap:
	ak = b + 8
	goto aq
C:
	al = b + 8
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 6
	d = f
	goto b
H:
	G = 0
	goto h
I:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C&64 != 0 {
		goto ar
	}
	ar = bs
as:
	m.StepsLeft = c - 1
	bt = Fn1011(m, ap, ar, aq)
	a = m.M
	c = m.StepsLeft
	G = base.B2i32(bt == 0)
	goto h
ar:
	ar = b + 8
	goto as
J:
	as = b + 8
	goto K
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	d = f
	goto b
O:
	L = 0
	goto i
P:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H&64 != 0 {
		goto at
	}
	ay = bw
au:
	m.StepsLeft = c - 1
	bx = Fn1011(m, aw, ay, ax)
	a = m.M
	c = m.StepsLeft
	L = base.B2i32(bx == 0)
	goto i
at:
	ay = b + 8
	goto au
Q:
	az = b + 8
	goto R
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	d = f
	goto b
}
func Fn8053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, b, af, H, I, ag, ah, ai, J, aj, K, L, A, ak, al, am int32
	var an, N, O, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, d int32
	var aA, aB, aC, aD, aE, aF, aG, aH, P, aI, Q, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, g, q, r, aV, R, n, aW, aX, S int32
	var o, aY, aZ, a0, a1, a2, B, s, t, a3, j, T, C, a4, u, D int32
	var U, V, W, a5, a6, X, a7, a8, a9, ba, bb, bc, bd, v, w, be int32
	var k, Y, E, bf, x, F, Z, aa, ab, bg, bh, ac, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, h, br, bs int32
	var bt, p, ad, G, bu, i, l, y, z int64
	var e, f float64
	ae = m.G0
	b = ae - 112
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	H = b + 80
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	I = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[16])))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+624))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	J = 48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + J
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0 + J
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	K = b + 108
	L = b + 56
	A = b + 88
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	N = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if N != 0 {
		goto k
	}
l:
	m.StepsLeft = c - 1
	ao = Fn6978(m, l0, l1, L, K, A)
	a = m.M
	c = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if ao != 0 {
		goto d
	}
	h = 0
a:
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	m.G0 = b + 112
	m.StepsLeft = c
	return h
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ad = p & -4294967296
	if ad == -523986010112 {
		goto m
	}
	if 18446743536838639616 <= uint64(p) {
		goto n
	}
	if uint64(p) < 18446743528248705024 {
		goto o
	}
	e = base.F64_convert_i32_s(base.I32_wrap_i64(p))
p:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(e)&9223372036854775807) {
		goto q
	}
	f = base.F64_floor(e)
	if base.F64_lt(f, float64(0))|base.F64_gt(f, float64(9)) != 0 {
		goto r
	}
	bp = base.I32_trunc_sat_f64_u(f)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bp)
e:
	h = 1
	goto a
s:
	m.StepsLeft = c - 1
	at = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, L, K, A)
	a = m.M
	c = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(b)+100))
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if at != 0 {
		goto d
	}
	h = 0
	goto a
k:
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O != 0 {
		goto s
	}
	goto l
m:
	ay = 255
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ay)
	goto e
f:
	bq = 255
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bq)
	goto e
n:
	if ad == -489626271744 {
		goto t
	}
	az = m.G0
	d = az - 16
	m.G0 = d
	G = *(*int64)(unsafe.Add(a, uint32(A)))
	if G&-4294967296 == -498216206336 {
		goto u
	}
	i = G
v:
	l = i & -4294967296
	if l != -541165879296 {
		goto w
	}
	m.StepsLeft = c - 1
	aE = Fn1778(m, l0, base.I32_wrap_i64(i), 0)
	a = m.M
	c = m.StepsLeft
	g = aE
b:
	m.G0 = d + 16
	q = g
x:
	r = 0
	if q == r {
		h = r
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aV&16 == 0 {
		goto y
	}
	n = q
z:
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aW != 4 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S&64 != 0 {
		goto A
	}
	o = aX
B:
	if S&1024 == 0 {
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a2 == 1869903201 {
		goto f
	}
c:
	m.StepsLeft = c - 1
	B = Fn5450(m, l0, n, 34)
	a = m.M
	c = m.StepsLeft
	if B == 0 {
		h = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8434066
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b+32, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
	h = r
	goto a
t:
	q = base.I32_wrap_i64(p)
	goto x
D:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[16])))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+1300))
	g = aU
	goto b
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	g = 0
	goto b
u:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aA
	m.StepsLeft = c - 1
	aB = Fn6869(m, l0, 3, d+8)
	a = m.M
	c = m.StepsLeft
	if aB == 0 {
		goto E
	}
	bu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	i = bu
	goto v
F:
	if uint64(i) <= 18446743528248705023 {
		goto G
	}
	if l <= -493921239041 {
		goto H
	}
	if l != -493921239040 {
		goto I
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(i)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aJ
	m.StepsLeft = c - 1
	aK = Fn5390(m, l0, d+8, 10)
	a = m.M
	c = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	g = aK
	goto b
w:
	if l != -489626271744 {
		goto F
	}
	g = base.I32_wrap_i64(i)
	goto b
G:
	m.StepsLeft = c - 1
	aF = Fn1790(m, l0, base.F64_reinterpret_i64(i), 10)
	a = m.M
	c = m.StepsLeft
	g = aF
	goto b
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[16])))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+2112))
	g = aP
	goto b
H:
	if l == -532575944704 {
		goto D
	}
	if l != -515396075520 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[16])))
	if base.I32_wrap_i64(i) != 0 {
		goto J
	}
	P = 544
K:
	aI = *(*int32)(unsafe.Add(a, uint32(aH+P)))
	g = aI
	goto b
J:
	P = 1876
	goto K
I:
	if l != -485331304448 {
		goto g
	}
	Q = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, Q)
	a = m.M
	c = m.StepsLeft
	g = Q
	goto b
y:
	m.StepsLeft = c - 1
	R = Fn5955(m, q, l0)
	a = m.M
	c = m.StepsLeft
	if R == 0 {
		h = r
		goto a
	}
	n = R
	goto z
A:
	o = n + 8
	goto B
C:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if aY != 97 {
		goto c
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	if aZ != 117 {
		goto c
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if a0 != 116 {
		goto c
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if a1 != 111 {
		goto c
	}
	goto f
o:
	e = base.F64_reinterpret_i64(p)
	goto p
q:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	s = 0
	t = b + 48
	a3 = m.G0
	j = a3 - 16
	m.G0 = j
	if base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == s)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(e)&9223372036854775807))|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == s)|base.F64_ne(e, base.F64_trunc(e))) == s {
		goto L
	}
	a8 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if a8&1 != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	a9 = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if a9 == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 6
	*(*int64)(unsafe.Add(a, _consts[81])) = 94489280506
	ba = 101
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(ba)
	*(*int32)(unsafe.Add(a, _consts[83])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[84])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[85])) = 9
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	m.StepsLeft = c - 1
	Fn10886(m, e, j+4)
	a = m.M
	c = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(bb+bc))) = uint8(bd)
M:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = 8434066
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b, 1)
	a = m.M
	c = m.StepsLeft
	h = s
	goto a
L:
	T = b + 79
	C = base.I32_trunc_sat_f64_s(e)
	if 0 <= C {
		goto N
	}
	a4 = 45
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a4)
	u = 0 - C
	D = b + 49
O:
	U = T - D
	if U <= 9 {
		goto P
	}
Q:
	m.StepsLeft = c - 1
	a6 = Fn622(m, D, u)
	a = m.M
	c = m.StepsLeft
	X = a6
R:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(a7)
	goto M
N:
	u = C
	D = t
	goto O
P:
	V = 1
	W = int32(uint32((32-base.I32_clz(u|V))*1233) >> 12)
	a5 = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[17])))
	if U < W-base.B2i32(uint32(u) < uint32(a5))+V {
		X = T
		goto R
	}
	goto Q
r:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	v = 0
	w = b + 48
	be = m.G0
	k = be - 16
	m.G0 = k
	if base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == v)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807))|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == v)|base.F64_ne(f, base.F64_trunc(f))) == v {
		goto S
	}
	bj = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bj&1 != 0 {
		goto i
	}
	m.StepsLeft = c - 1
	bk = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if bk == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, _consts[80])) = 6
	*(*int64)(unsafe.Add(a, _consts[81])) = 94489280506
	bl = 101
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(bl)
	*(*int32)(unsafe.Add(a, _consts[83])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[84])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[85])) = 9
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
i:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	m.StepsLeft = c - 1
	Fn10886(m, f, k+4)
	a = m.M
	c = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+bn))) = uint8(bo)
T:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8434066
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b+16, 1)
	a = m.M
	c = m.StepsLeft
	h = v
	goto a
S:
	Y = b + 79
	E = base.I32_trunc_sat_f64_s(f)
	if 0 <= E {
		goto U
	}
	bf = 45
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bf)
	x = 0 - E
	F = b + 49
V:
	Z = Y - F
	if Z <= 9 {
		goto W
	}
j:
	m.StepsLeft = c - 1
	bh = Fn622(m, F, x)
	a = m.M
	c = m.StepsLeft
	ac = bh
X:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bi)
	goto T
U:
	x = E
	F = w
	goto V
W:
	aa = 1
	ab = int32(uint32((32-base.I32_clz(x|aa))*1233) >> 12)
	bg = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[17])))
	if Z < ab-base.B2i32(uint32(x) < uint32(bg))+aa {
		ac = Y
		goto X
	}
	goto j
	goto j
}
func Fn8098(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, V, b, W, z, k, l, n, o, A, B, C, X, Y, Z, D int32
	var p, aa, E, ab, F, ac, G, ad, H, I, J, ae, af, ag, K, ah int32
	var q, r, ai, s, t, aj, L, ak, e, h, d, N, g, O, al, am int32
	var P, u, v, w, Q, an, ao, ap, aq, ar, as, at, R, S, f, au int32
	var av, aw, ax int32
	var j, ay, T, U, i, az, aA, aB, x int64
	y = 0
	V = m.G0
	b = V - 160
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 8
	k = *(*int32)(unsafe.Add(a, uint32(W-z)))
	l = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l & 255
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = int32(uint32(l)>>(uint(z)%32)) & 15
	j = *(*int64)(unsafe.Add(a, uint32(k+24)))
	n = base.I32_wrap_i64(j)
	o = 1023
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n & o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = int32(uint32(n)>>10) & o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = int32(uint32(n)>>20) & o
	A = 63
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = base.I32_wrap_i64(int64(uint64(j)>>30)) & A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = base.I32_wrap_i64(int64(uint64(j)>>36)) & A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = base.I32_wrap_i64(int64(uint64(j)>>42)) & 31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25524824
	B = 56
	C = l0 + B
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(k+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + B | 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z != 0 {
		goto g
	}
	D = 8637704
h:
	p = b + 52
	m.StepsLeft = c - 1
	aa = Fn8288(m, l0, D, p)
	a = m.M
	c = m.StepsLeft
	if aa == 0 {
		f = y
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ab) < 2 {
		q = E
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(F)+8))
	U = T & -4294967296
	if U == -523986010112 {
		q = 0
		goto d
	}
	if U != -498216206336 {
		goto i
	}
	H = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	I = base.I32_wrap_i64(T)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	if I == 0 {
		R = J
		S = H
		goto e
	}
	m.StepsLeft = c - 1
	ae = Fn8055(m, l0, b+128, b+36)
	a = m.M
	c = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	K = 0
	if ae == K {
		f = K
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = ah
d:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	m.StepsLeft = c - 1
	ai = Fn8284(m, l0, p, b+84, b+120)
	a = m.M
	c = m.StepsLeft
	if ai == r {
		goto j
	}
	s = 0
	t = b + 120
	m.StepsLeft = c - 1
	aj = Fn8292(m, l0, t, p, b+84, q, b+16)
	a = m.M
	c = m.StepsLeft
	if aj == s {
		f = s
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	ak = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	m.StepsLeft = c - 1
	e = Fn6851(m, l0, 25542440, 8637760, t)
	a = m.M
	c = m.StepsLeft
	if e == L {
		f = s
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(e+16))) = base.F64_convert_i64_s(az)
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = aA | -541165879296
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aB | -498216206336
	h = 2
	x = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = x
	if uint64(x) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x)&-1048576)))
	if d == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if N != e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(h) < uint32(g) {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+196))
	P = am + g
	if uint32(P) < uint32(h) {
		goto c
	}
	u = 3
	v = P
l:
	if uint32(h) < uint32(g) {
		goto m
	}
	w = g
n:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = w
	if uint32(u) < uint32(v) {
		goto o
	}
	Q = u
p:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = Q - w
q:
	as = int32(*(*int8)(unsafe.Add(a, uint32(b)+72)))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = base.I64_extend_i32_u(as) | -539018395648
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(at-16))) = base.I64_extend_i32_u(e) | -498216206336
	f = 1
a:
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	m.G0 = b + 160
	m.StepsLeft = c
	return f
g:
	D = Y
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	f = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = c - 1
	ac = Fn6542(m, l0, F+8, b+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8510982
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if G != 0 {
		goto r
	}
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = ad
	S = l0 + 12
	goto e
r:
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
	goto s
j:
	f = 0
	goto a
t:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto q
c:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if an != 1 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if ao != 0 {
		goto b
	}
	if N != 0 {
		goto u
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = e
	aq = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aq) < uint32(ar) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto b
k:
	O = 3
	if uint32(O) < uint32(g) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+196))
	u = O
	v = al + g
	goto l
m:
	w = h
	goto n
o:
	Q = v
	goto p
u:
	m.StepsLeft = c - 1
	ap = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if ap == 0 {
		goto t
	}
	goto f
	goto f
}
func Fn8186(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, b, n, ac, o, p, z, q, A, B, C, ad, ae, D, af, E int32
	var F, G, ag, r, ah, ai, H, aj, ak, al, am, j, an, ao, ap, I int32
	var aq, ar, J, s, as, at, au, f, av, aw, ax, ay, az, t, e, k int32
	var aA, aB, aC, aD, K, h, aE, L, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, u, v, w, x, aP, d, N, y, O, P, aQ, aR, aS, aT int32
	var i, aU, Q, R, aV, S, aW, aX, aY, g, aZ, T, U, V, a0, W int32
	var X, Y int32
	var l, Z, aa int64
	ab = m.G0
	b = ab - 128
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(n-8)))
	l = *(*int64)(unsafe.Add(a, uint32(ac+16)))
	o = base.I32_wrap_i64(l)
	p = 1023
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o & p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = int32(uint32(o)>>10) & p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = int32(uint32(o)>>20) & p
	z = 63
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = base.I32_wrap_i64(int64(uint64(l)>>30)) & z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = base.I32_wrap_i64(int64(uint64(l)>>36)) & z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = base.I32_wrap_i64(int64(uint64(l)>>42)) & 31
	q = 3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	A = 1
	B = 11
	C = 255
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad == 0 {
		u = q
		v = A
		w = B
		x = C
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(n)))
	aa = Z & -4294967296
	if aa == -523986010112 {
		u = q
		v = A
		w = B
		x = C
		goto b
	}
	if aa != -498216206336 {
		goto m
	}
	E = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	F = base.I32_wrap_i64(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	if F == 0 {
		W = G
		X = E
		goto g
	}
	ag = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(ag)
	r = b + 96
	m.StepsLeft = c - 1
	ah = Fn8053(m, l0, r, b+87)
	a = m.M
	c = m.StepsLeft
	if ah == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	ai = Fn8050(m, l0, r, b+100)
	a = m.M
	c = m.StepsLeft
	if ai == 0 {
		goto h
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[16])))
	m.StepsLeft = c - 1
	am = Fn8046(m, l0, r, al+1688, b+56)
	a = m.M
	c = m.StepsLeft
	if am != 0 {
		goto n
	}
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
i:
	Y = 0
p:
	m.G0 = b + 128
	m.StepsLeft = c
	return Y
g:
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	goto i
b:
	m.StepsLeft = c - 1
	Fn8026(m, b+48, b+104, v, w, u)
	a = m.M
	c = m.StepsLeft
	aP = m.G0
	d = aP - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25954168
	N = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+120)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 343597383688
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = 77309411329
	y = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 | 1
	m.StepsLeft = c - 1
	Fn8296(m, d+N, b+56, x)
	a = m.M
	c = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if O == P {
		goto q
	}
	if 1073741823 <= uint32(O-P) {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if aW == 1 {
		goto s
	}
	m.StepsLeft = c - 1
	aY = Fn5138(m, d+8, S, 0)
	a = m.M
	c = m.StepsLeft
	g = aY
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	switch aZ - 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
e:
	m.G0 = d + 128
	if g != 0 {
		goto v
	}
w:
	Y = base.B2i32(g != 0)
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	m.StepsLeft = c - 1
	ae = Fn6542(m, l0, n, b+48)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+32, 2)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if D != 0 {
		goto x
	}
y:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = af
	X = l0 + 12
	goto g
x:
	m.StepsLeft = c - 1
	Fn1062(m, D)
	a = m.M
	c = m.StepsLeft
	goto y
f:
	e = b + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	switch t - 1 {
	case 0, 1, 2, 3, 4, 5:
		goto z
	case 6:
		goto A
	case 7:
		goto j
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	default:
	}
	K = 255
	h = k & K
	if h == K {
		goto E
	}
	if h == 0 {
		goto j
	}
	L = k & 255
	if uint32(L) <= 3 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k)
	if uint32(L) <= 6 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 11
	aH = *(*int32)(unsafe.Add(a, uint32((0-h)<<2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aH
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	u = aO
	v = aJ
	w = aK
	x = aL
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	goto i
H:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
k:
	s = 0
	m.StepsLeft = c - 1
	as = Fn8047(m, l0, J, s, b+80)
	a = m.M
	c = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	if as == s {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f == 0 {
		t = s
		goto f
	}
	if uint32(f-12) <= 4294967289 {
		goto I
	}
	if f != 6 {
		t = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8422299
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8452592
	m.StepsLeft = c - 1
	Fn11038(m, l0, 723, b+16, 1)
	a = m.M
	c = m.StepsLeft
	goto c
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if j == 0 {
		goto J
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ap&16 != 0 {
		J = j
		goto k
	}
	m.StepsLeft = c - 1
	I = Fn5955(m, j, l0)
	a = m.M
	c = m.StepsLeft
	if I != 0 {
		J = I
		goto k
	}
	goto o
J:
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	t = 0
	goto f
I:
	if 6 <= uint32(f) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8422299
	av = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b, 1)
	a = m.M
	c = m.StepsLeft
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967304
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aI)
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967307
	aD = 9
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aD)
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967306
	aC = 6
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aC)
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967305
	aB = 3
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aB)
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967303
	aA = 254
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aA)
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 4294967307
	aE = 255
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aE)
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 9
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k)
	aF = *(*int32)(unsafe.Add(a, uint32((3-h)<<2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10
	aG = *(*int32)(unsafe.Add(a, uint32((6-h)<<2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aG
	goto a
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[16])))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+448))
	g = aT
	goto d
r:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+160))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = aU + Q
	R = 0
	m.StepsLeft = c - 1
	Fn1069(m, i, 129, R)
	a = m.M
	c = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(i)+160))
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = aV - Q
	g = R
	goto d
s:
	m.StepsLeft = c - 1
	aX = Fn5137(m, d+8, S, 0)
	a = m.M
	c = m.StepsLeft
	g = aX
	goto d
l:
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
	goto e
u:
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if U == y {
		goto e
	}
	V = U
	goto l
t:
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if T != y {
		V = T
		goto l
	}
	goto e
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(a0-16))) = base.I64_extend_i32_u(g) | -489626271744
	goto w
}
func Fn8277(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var c, d, b, H, I, Z, aa, ab, ac, ad, J, j, K, L, ae, k int32
	var i, N, O, P, Q, R, S, T, U, V, l, W, af, n, g, X int32
	var h, Y, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var f, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, au, av int32
	c = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	H = d + -56
	m.StepsLeft = e - 1
	Fn8317(m, H, l1)
	a = m.M
	e = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I == c {
		goto g
	}
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = I
b:
	m.G0 = b - -64
	m.StepsLeft = e
	return
h:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = Y
	goto b
k:
	base.MemoryFill(m, l0, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = O
	goto b
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = 116
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(ac)
	ad = 21536
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ad)
	J = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = j + J
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(L) < uint32(K) {
		goto d
	}
	if uint32(L) <= uint32(j) {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(ae+j<<1))))
	if k == 32 {
		i = H
		goto c
	}
	if k == 84 {
		i = d + -55
		goto c
	}
	if k != 116 {
		i = d + -53
		goto c
	}
	i = d + -54
c:
	N = d + -56
	if i-N == 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	m.StepsLeft = e - 1
	Fn8318(m, N, l1)
	a = m.M
	e = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(V) < uint32(l+1) {
		goto l
	}
	if uint32(V) <= uint32(l) {
		goto h
	}
	W = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(af+l<<1))))
	switch n - 43 {
	case 0:
		goto m
	case 1:
		goto e
	case 2:
		goto n
	default:
	}
	if n == 90 {
		g = d + -56
		goto a
	}
	if n != 122 {
		goto e
	}
	g = d + -55
a:
	if g-(d+-56) != 4 {
		goto o
	}
	X = W
p:
	h = 0
	o = h
	p = h
	q = h
	r = X
	s = h
	t = P
	u = Q
	v = R
	w = S
	x = T
	y = U
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
	F = c
	G = h
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+92)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = F
	goto b
d:
	f = 0
	o = f
	p = f
	q = f
	r = J
	s = f
	t = f
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
	F = c
	G = f
	goto f
o:
	m.StepsLeft = e - 1
	Fn8319(m, d+-56, l1, l2)
	a = m.M
	e = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y != 0 {
		goto j
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+29)))
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	o = ar
	p = as
	q = aq
	r = W
	s = ap
	t = P
	u = Q
	v = R
	w = S
	x = T
	y = U
	z = ai
	A = aj
	B = ak
	C = al
	D = am
	E = an
	F = ao
	G = at
	goto f
l:
	X = 0
	goto p
n:
	g = d + -53
	goto a
m:
	g = d + -54
	goto a
e:
	g = d + -52
	goto a
}
func Fn8314(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var aY, l, A, n, g, b, o, Z, aZ, aa, ab, ac, a0, ad, ae, v int32
	var af, B, a1, f, w, h, ag, a2, ah, ai, aj, a3, ak, C, i, al int32
	var am, D, a4, j, x, an, ao, a5, ap, aq, ar, a6, as, at, p, au int32
	var k, d, q, a7, e, r, E, av, F, a8, G, s, aw, ax, y, ay int32
	var az, H, t, I, a9, aA, aB, aC, z, J, u, K, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, L, aM, aN, aO, aP, N, aQ, ba, bb, O, P int32
	var aR, bc, aS, aT, bd, aU, aV, aW, Q, R, S, T, U, aX int32
	var V, W, X, Y int64
	aY = m.G0
	l = aY - 16
	m.G0 = l
	A = 769
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = n + 2
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < uint32(g) {
		v = A
		goto c
	}
	if uint32(b) <= uint32(n) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = o + n
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = aZ - 48
	if 9 < uint32(aa&255) {
		v = A
		goto c
	}
	ab = b - n
	if uint32(ab) <= uint32(b) {
		goto o
	}
	ac = 0
p:
	if ac == 1 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	ad = a0 - 48
	if 9 < uint32(ad&255) {
		v = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	ae = ad + aa*10
	if uint32(ae&255) < 24 {
		goto q
	}
	v = 775
c:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
b:
	m.G0 = l + 16
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
q:
	af = 0
	B = n + 3
	if uint32(b) < uint32(B) {
		f = g
		w = af
		goto h
	}
	if uint32(b) <= uint32(g) {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+o))))
	if a1 != 58 {
		f = g
		w = af
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	f = B
	w = 1
h:
	h = f + 2
	if uint32(b) < uint32(h) {
		goto d
	}
	if uint32(b) <= uint32(f) {
		goto a
	}
	ag = f + o
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = a2 - 48
	if 9 < uint32(ah&255) {
		goto d
	}
	ai = b - f
	if uint32(ai) <= uint32(b) {
		goto r
	}
	aj = 0
s:
	if aj == 1 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	ak = a3 - 48
	if 9 < uint32(ak&255) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	C = ak + ah*10
	if uint32(C&255) < 60 {
		goto t
	}
	al = 776
u:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al
	goto b
o:
	ac = ab
	goto p
v:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 805
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	aX = 255
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae & aX
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T & aX
	goto b
t:
	am = 0
	D = f + 3
	if uint32(b) < uint32(D) {
		j = h
		x = am
		goto i
	}
	if uint32(b) <= uint32(h) {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+o))))
	if a4 != 58 {
		j = h
		x = am
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	j = D
	x = 1
i:
	an = j + 2
	if uint32(b) < uint32(an) {
		goto f
	}
	if uint32(b) <= uint32(j) {
		goto a
	}
	ao = j + o
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = a5 - 48
	if 9 < uint32(ap&255) {
		goto f
	}
	aq = b - j
	if uint32(aq) <= uint32(b) {
		goto w
	}
	ar = 0
x:
	if ar == 1 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	as = a6 - 48
	if 9 < uint32(as&255) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an
	at = as + ap*10
	if uint32(at&255) < 61 {
		goto y
	}
	au = 778
z:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = au
	goto b
d:
	i = 0
	if w == i {
		Q = i
		R = i
		S = i
		T = i
		U = i
		goto e
	}
	al = 770
	goto u
r:
	aj = ai
	goto s
y:
	if x != w {
		goto v
	}
	k = l + 8
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d) < uint32(q+2) {
		goto A
	}
	a7 = m.G0
	e = a7 - 16
	r = q + 1
	if uint32(d) < uint32(r) {
		goto j
	}
	if uint32(d) <= uint32(q) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(E+q))))
	switch av - 44 {
	case 0:
		goto B
	default:
	case 2:
		F = e + 12
		goto k
	}
	F = e + 14
k:
	if F-(e+12) == 2 {
		goto j
	}
	if uint32(d) <= uint32(r) {
		goto g
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+E))))
	if uint32((a8-48)&255) < 10 {
		goto C
	}
j:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
l:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if bb == 0 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = 1000
	bc = base.I32_rem_s(P, aR)
	aS = 1000000
	aT = base.I32_div_s(P, aS)
	bd = base.I32_div_s(P-aT*aS, aR)
	aU = aT
	aV = bc
	aW = bd
E:
	Q = aU
	R = aV
	S = aW
	T = C
	U = at & 255
	goto e
f:
	p = 0
	if x == p {
		Q = p
		R = p
		S = p
		T = C
		U = p
		goto e
	}
	au = 771
	goto z
w:
	ar = aq
	goto x
A:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto l
g:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
C:
	switch av - 44 {
	case 0:
		goto F
	default:
	case 2:
		G = e + 14
		goto m
	}
	G = e + 16
m:
	if G-(e+14) != 2 {
		goto G
	}
	s = q
H:
	if d == s {
		goto I
	}
	ax = 0
	y = d - s
	if uint32(y) <= uint32(d) {
		goto J
	}
	ay = ax
K:
	az = 9
	if uint32(az) <= uint32(y) {
		goto L
	}
	H = y
M:
	t = ax
	I = 0
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t == ay {
		goto g
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t+(s+E)))))
	aA = (a9 - 48) & 255
	if 9 < uint32(aA) {
		z = t
		J = I
		goto O
	}
	aB = I*10 + aA
	aC = t + 1
	if H != aC {
		t = aC
		I = aB
		goto N
	}
	z = H
	J = aB
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z + s
	if 8 < uint32(z) {
		N = J
		goto n
	}
	u = z
	K = J
P:
	aD = (1 - u) & 7
	if aD == 0 {
		goto Q
	}
	aE = u
	aF = K
	aG = aD
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aH = 1
	aI = aE + aH
	aJ = aF * 10
	aK = aG - aH
	if aK != 0 {
		aE = aI
		aF = aJ
		aG = aK
		goto R
	}
	aL = aI
	L = aJ
S:
	if uint32(u-2) < 7 {
		N = L
		goto n
	}
	aM = aL - 9
	aN = L
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aO = aN * 100000000
	aP = aM + 8
	if aP != 0 {
		aM = aP
		aN = aO
		goto T
	}
	N = aO
n:
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+5)) = uint16(aQ)
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(aQ)
	goto l
B:
	F = e + 13
	goto k
F:
	G = e + 15
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	s = r
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	aw = 0
	u = aw
	K = aw
	goto P
J:
	ay = y
	goto K
L:
	H = az
	goto M
Q:
	aL = u
	L = K
	goto S
D:
	O = 0
	aU = O
	aV = O
	aW = O
	goto E
}
func Fn8318(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	a := m.M
	var aZ, l, H, n, g, b, o, ac, ad, ae, af, ag, ah, u, a0, v int32
	var I, a1, f, w, h, ai, aj, ak, al, am, an, x, i, ao, ap, J int32
	var a2, j, y, aq, ar, as, at, au, av, aw, K, p, ax, k, d, q int32
	var a3, e, r, L, ay, N, a4, O, s, az, aA, z, aB, aC, P, Q int32
	var A, R, aD, aE, aF, S, B, T, t, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, U, aP, aQ, aR, aS, V, aT, a5, a6, W, X, aU, a7, aV int32
	var aW, a8, C, D, E, F, G, aX, aY int32
	var Y, Z, aa, ab int64
	_ = a0
	aZ = m.G0
	l = aZ - 16
	m.G0 = l
	H = 769
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = n + 2
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < uint32(g) {
		v = H
		goto d
	}
	if uint32(b) <= uint32(n) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = o + n<<1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if 9 < uint32((ad-48)&65535) {
		v = H
		goto d
	}
	ae = b - n
	if uint32(ae) <= uint32(b) {
		goto o
	}
	af = 0
p:
	if af == 1 {
		goto a
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(ac+2))))
	if 9 < uint32((ag-48)&65535) {
		v = H
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	ah = 15
	u = ad&ah*10 + ag&ah
	a0 = base.B2i32(uint32(u) < 24)
	if uint32(u) < 24 {
		goto q
	}
	v = 775
d:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
b:
	m.G0 = l + 16
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = n + 3
	if uint32(b) < uint32(I) {
		f = g
		w = 0
		goto h
	}
	if uint32(b) <= uint32(g) {
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(o+g<<1))))
	if a1 != 58 {
		f = g
		w = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	f = I
	w = 1
h:
	h = f + 2
	if uint32(b) < uint32(h) {
		goto e
	}
	if uint32(b) <= uint32(f) {
		goto a
	}
	ai = o + f<<1
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if 9 < uint32((aj-48)&65535) {
		goto e
	}
	ak = b - f
	if uint32(ak) <= uint32(b) {
		goto r
	}
	al = 0
s:
	if al == 1 {
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(ai+2))))
	if 9 < uint32((am-48)&65535) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	an = 15
	x = aj&an*10 + am&an
	if uint32(x) < 60 {
		goto t
	}
	ao = 776
u:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	goto b
o:
	af = ae
	goto p
v:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 805
	goto b
c:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	if uint32(u) < 24 {
		goto w
	}
	aY = aX
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	goto b
t:
	ap = 0
	J = f + 3
	if uint32(b) < uint32(J) {
		j = h
		y = ap
		goto i
	}
	if uint32(b) <= uint32(h) {
		goto a
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(o+h<<1))))
	if a2 != 58 {
		j = h
		y = ap
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	j = J
	y = 1
i:
	aq = j + 2
	if uint32(b) < uint32(aq) {
		goto f
	}
	if uint32(b) <= uint32(j) {
		goto a
	}
	ar = o + j<<1
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if 9 < uint32((as-48)&65535) {
		goto f
	}
	at = b - j
	if uint32(at) <= uint32(b) {
		goto y
	}
	au = 0
z:
	if au == 1 {
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(ar+2))))
	if 9 < uint32((av-48)&65535) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	aw = 15
	K = as&aw*10 + av&aw
	if uint32(K) < 61 {
		goto A
	}
	ax = 778
B:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ax
	goto b
e:
	i = 0
	if w == i {
		C = i
		D = i
		E = i
		F = i
		G = i
		goto c
	}
	ao = 770
	goto u
r:
	al = ak
	goto s
A:
	if y != w {
		goto v
	}
	k = l + 8
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(d) < uint32(q+2) {
		goto C
	}
	a3 = m.G0
	e = a3 - 16
	r = q + 1
	if uint32(d) < uint32(r) {
		goto j
	}
	if uint32(d) <= uint32(q) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(L+q<<1))))
	switch ay - 44 {
	case 0:
		goto D
	default:
	case 2:
		N = e + 12
		goto k
	}
	N = e + 14
k:
	if N-(e+12) == 2 {
		goto j
	}
	if uint32(d) <= uint32(r) {
		goto g
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(L+r<<1))))
	if uint32((a4-48)&65535) < 10 {
		goto E
	}
j:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
l:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if a6 == 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = 1000
	a7 = base.I32_rem_s(X, aU)
	aV = 1000000
	aW = base.I32_div_s(X, aV)
	a8 = base.I32_div_s(X-aW*aV, aU)
	C = aW
	D = a7
	E = K
	F = x
	G = a8
	goto c
f:
	p = 0
	if y == p {
		C = p
		D = p
		E = p
		F = x
		G = p
		goto c
	}
	ax = 771
	goto B
y:
	au = at
	goto z
C:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto l
g:
	*(*int32)(unsafe.Add(a, _consts[14])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
E:
	switch ay - 44 {
	case 0:
		goto G
	default:
	case 2:
		O = e + 14
		goto m
	}
	O = e + 16
m:
	if O-(e+14) != 2 {
		goto H
	}
	s = q
I:
	if d == s {
		goto J
	}
	aA = 0
	z = d - s
	if uint32(z) <= uint32(d) {
		goto K
	}
	aB = aA
L:
	aC = 9
	if uint32(aC) <= uint32(z) {
		goto M
	}
	P = z
N:
	Q = 0
	A = aA
	R = L + s<<1
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if A == aB {
		goto g
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if 9 < uint32((aD-48)&65535) {
		S = Q
		B = A
		goto P
	}
	aE = Q*10 + aD&15
	aF = A + 1
	if P != aF {
		Q = aE
		A = aF
		R = R + 2
		goto O
	}
	S = aE
	B = P
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B + s
	if 8 < uint32(B) {
		V = S
		goto n
	}
	T = S
	t = B
Q:
	aG = (1 - t) & 7
	if aG == 0 {
		goto R
	}
	aH = t
	aI = T
	aJ = aG
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = 1
	aL = aH + aK
	aM = aI * 10
	aN = aJ - aK
	if aN != 0 {
		aH = aL
		aI = aM
		aJ = aN
		goto S
	}
	aO = aL
	U = aM
T:
	if uint32(t-2) < 7 {
		V = U
		goto n
	}
	aP = aO - 9
	aQ = U
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aR = aQ * 100000000
	aS = aP + 8
	if aS != 0 {
		aP = aS
		aQ = aR
		goto U
	}
	V = aR
n:
	aT = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+5)) = uint16(aT)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(aT)
	goto l
D:
	N = e + 13
	goto k
G:
	O = e + 15
	goto m
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	s = r
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	az = 0
	T = az
	t = az
	goto Q
K:
	aB = z
	goto L
M:
	P = aC
	goto N
R:
	aO = t
	U = T
	goto T
F:
	W = 0
	C = W
	D = W
	E = K
	F = x
	G = W
	goto c
w:
	aY = u
	goto x
}
func Fn8448(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, l, Q, n, R, o, S, T, p, U, q, V, r, W, X int32
	var s, Y, t, Z, u, aa, ab, v, ac, w, ad, x, ae, af, y, ag int32
	var z, ah, A, ai, aj, B, ak, C, al, D, am, an, E, ao, F, ap int32
	var G, aq, c, f, H, g, I, ar, d, h, J, i, K, as, e, j int32
	var L, k, N int32
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25543032
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if O&4 == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+544))
		l = P - 4
		Q = *(*int32)(unsafe.Add(a, uint32(l)))
		n = Q - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(l0)+544))
			o = R - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 25837860
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+468)))
	if S&4 == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+480))
		p = T - 4
		U = *(*int32)(unsafe.Add(a, uint32(p)))
		q = U - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			V = *(*int32)(unsafe.Add(a, uint32(l0)+480))
			r = V - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = 25837860
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+404)))
	if W&4 == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l0)+416))
		s = X - 4
		Y = *(*int32)(unsafe.Add(a, uint32(s)))
		t = Y - 1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		if t != 0 {
		} else {
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+416))
			u = Z - 4
			if u == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = 25837860
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	if aa&4 == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+352))
		v = ab - 4
		ac = *(*int32)(unsafe.Add(a, uint32(v)))
		w = ac - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			ad = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			x = ad - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 25837860
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if ae&4 == 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(l0)+280))
		y = af - 4
		ag = *(*int32)(unsafe.Add(a, uint32(y)))
		z = ag - 1
		*(*int32)(unsafe.Add(a, uint32(y))) = z
		if z != 0 {
		} else {
			ah = *(*int32)(unsafe.Add(a, uint32(l0)+280))
			A = ah - 4
			if A == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 25837860
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if ai&4 == 0 {
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		B = aj - 4
		ak = *(*int32)(unsafe.Add(a, uint32(B)))
		C = ak - 1
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		if C != 0 {
		} else {
			al = *(*int32)(unsafe.Add(a, uint32(l0)+212))
			D = al - 4
			if D == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 25837860
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if am&4 == 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		E = an - 4
		ao = *(*int32)(unsafe.Add(a, uint32(E)))
		F = ao - 1
		*(*int32)(unsafe.Add(a, uint32(E))) = F
		if F != 0 {
		} else {
			ap = *(*int32)(unsafe.Add(a, uint32(l0)+144))
			G = ap - 4
			if G == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, G)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 25543456
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if aq != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+8))
			H = 0
			if base.B2i32(f == H)|base.B2i32(f == 25542640) == H {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			g = *(*int32)(unsafe.Add(a, uint32(c)+4))
			I = 0
			if base.B2i32(g == I)|base.B2i32(g == 25542640) == I {
				m.StepsLeft = b - 1
				Fn1062(m, g)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 25543456
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if ar != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		if d == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)+8))
			J = 0
			if base.B2i32(h == J)|base.B2i32(h == 25542640) == J {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(d)+4))
			K = 0
			if base.B2i32(i == K)|base.B2i32(i == 25542640) == K {
				m.StepsLeft = b - 1
				Fn1062(m, i)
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if as != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(e)+8))
			L = 0
			if base.B2i32(j == L)|base.B2i32(j == 25542640) == L {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			k = *(*int32)(unsafe.Add(a, uint32(e)+4))
			N = 0
			if base.B2i32(k == N)|base.B2i32(k == 25542640) == N {
				m.StepsLeft = b - 1
				Fn1062(m, k)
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
func Fn8449(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, P, l, Q, n, R, o, S, T, p, U, q, V, r, W, X int32
	var s, Y, t, Z, u, aa, ab, v, ac, w, ad, x, ae, af, y, ag int32
	var z, ah, A, ai, aj, B, ak, C, al, D, am, an, E, ao, F, ap int32
	var G, aq, c, f, H, g, I, ar, d, h, J, i, K, as, e, j int32
	var L, k, N int32
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25543032
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+532)))
	if O&4 == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l0)+544))
		l = P - 4
		Q = *(*int32)(unsafe.Add(a, uint32(l)))
		n = Q - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = n
		if n != 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(l0)+544))
			o = R - 4
			if o == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, o)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 25837860
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+468)))
	if S&4 == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+480))
		p = T - 4
		U = *(*int32)(unsafe.Add(a, uint32(p)))
		q = U - 1
		*(*int32)(unsafe.Add(a, uint32(p))) = q
		if q != 0 {
		} else {
			V = *(*int32)(unsafe.Add(a, uint32(l0)+480))
			r = V - 4
			if r == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, r)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+400)) = 25837860
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+404)))
	if W&4 == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l0)+416))
		s = X - 4
		Y = *(*int32)(unsafe.Add(a, uint32(s)))
		t = Y - 1
		*(*int32)(unsafe.Add(a, uint32(s))) = t
		if t != 0 {
		} else {
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+416))
			u = Z - 4
			if u == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, u)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = 25837860
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+340)))
	if aa&4 == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+352))
		v = ab - 4
		ac = *(*int32)(unsafe.Add(a, uint32(v)))
		w = ac - 1
		*(*int32)(unsafe.Add(a, uint32(v))) = w
		if w != 0 {
		} else {
			ad = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			x = ad - 4
			if x == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, x)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 25837860
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if ae&4 == 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(l0)+280))
		y = af - 4
		ag = *(*int32)(unsafe.Add(a, uint32(y)))
		z = ag - 1
		*(*int32)(unsafe.Add(a, uint32(y))) = z
		if z != 0 {
		} else {
			ah = *(*int32)(unsafe.Add(a, uint32(l0)+280))
			A = ah - 4
			if A == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, A)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 25837860
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if ai&4 == 0 {
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		B = aj - 4
		ak = *(*int32)(unsafe.Add(a, uint32(B)))
		C = ak - 1
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		if C != 0 {
		} else {
			al = *(*int32)(unsafe.Add(a, uint32(l0)+212))
			D = al - 4
			if D == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 25837860
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if am&4 == 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		E = an - 4
		ao = *(*int32)(unsafe.Add(a, uint32(E)))
		F = ao - 1
		*(*int32)(unsafe.Add(a, uint32(E))) = F
		if F != 0 {
		} else {
			ap = *(*int32)(unsafe.Add(a, uint32(l0)+144))
			G = ap - 4
			if G == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, G)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 25543456
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if aq != 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)+8))
			H = 0
			if base.B2i32(f == H)|base.B2i32(f == 25542640) == H {
				m.StepsLeft = b - 1
				Fn1062(m, f)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			g = *(*int32)(unsafe.Add(a, uint32(c)+4))
			I = 0
			if base.B2i32(g == I)|base.B2i32(g == 25542640) == I {
				m.StepsLeft = b - 1
				Fn1062(m, g)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 25543456
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if ar != 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		if d == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(d)+8))
			J = 0
			if base.B2i32(h == J)|base.B2i32(h == 25542640) == J {
				m.StepsLeft = b - 1
				Fn1062(m, h)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			i = *(*int32)(unsafe.Add(a, uint32(d)+4))
			K = 0
			if base.B2i32(i == K)|base.B2i32(i == 25542640) == K {
				m.StepsLeft = b - 1
				Fn1062(m, i)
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if as != 2 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(e)+8))
			L = 0
			if base.B2i32(j == L)|base.B2i32(j == 25542640) == L {
				m.StepsLeft = b - 1
				Fn1062(m, j)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			k = *(*int32)(unsafe.Add(a, uint32(e)+4))
			N = 0
			if base.B2i32(k == N)|base.B2i32(k == 25542640) == N {
				m.StepsLeft = b - 1
				Fn1062(m, k)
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
	if l0 != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, l0)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn8456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, e, y, af, z, A, B, u, ag, C, D, ah, ai, bP, aj, c int32
	var bQ, f, E, bR, F, bS, G, ak, H, I, al, bT, am, an, ao, ap int32
	var aq, ar, as, g, h, at, bU, au, bV, av, bW, aw, bX, v, bY, bZ int32
	var b0, b1, ax, ay, az, b2, b3, b4, aA, b5, aB, b6, aC, b7, b8, b9 int32
	var aD, ca, aE, cb, aF, J, K, aG, cc, aH, cd, aI, ce, aJ, cf, cg int32
	var L, N, ch, o, ci, cj, ck, aK, aL, O, cl, cm, cn, aM, co, cp int32
	var aN, aO, aP, cq, cr, cs, aQ, ct, aR, cu, aS, cv, cw, l, P, cx int32
	var p, cy, cz, cA, aT, aU, Q, cB, cC, cD, aV, cE, cF, aW, aX, aY int32
	var cG, cH, cI, aZ, cJ, a0, cK, a1, cL, cM, a2, R, cN, cO, n, cP int32
	var cQ, a3, a4, w, cR, S, cS, q, cT, cU, cV, a5, a6, T, cW, cX int32
	var cY, a7, cZ, c0, a8, a9, ba, c1, c2, c3, bb, c4, bc, c5, bd, c6 int32
	var c7, c8, s, U, be, V, bf, W, c9, r, da, db, dc, bg, bh, X int32
	var dd, de, df, bi, dg, dh, bj, bk, bl, di, dj, dk, bm, dl, bn, dm int32
	var bo, dn, do, t, Y, bp, Z, bq, dp, dq, d, dr, i, aa, ds, ab int32
	var dt, ac, br, ad, ae, bs, du, bt, bu, bv, bw, bx, by, bz, j, k int32
	var bA, dv, bB, dw, bC, dx, bD, dy, x, dz, dA, dB, dC, bE, bF, bG int32
	var dD, dE, dF, bH, dG, bI, dH, bJ, dI, bK, dJ, dK, dL, bL, dM, bM int32
	var dN, bN int32
	var dO, dP int64
	_, _, _, _, _ = cq, cG, c1, di, dJ
	bO = m.G0
	e = bO - 80
	m.G0 = e
	y = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(y == 0)|base.B2i32(y != af) != 0 {
		C = y
		D = af
		goto q
	}
	z = 8409832
	A = l1 + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if u == 0 {
		C = u
		D = B
		goto q
	}
	ag = 1
	if u == B {
		z = z + ag
		A = A + ag
		goto u
	}
	C = u
	D = B
q:
	if C-D != 0 {
		goto v
	}
w:
	c = e + 8
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if l1 != 0 {
		goto x
	}
b:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if b8&4 == 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aD = b9 - 4
	ca = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = ca - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aF = cb - 4
	if aF == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
c:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(J)
	K = base.I32_extend16_s(J)
	if J&2 != 0 {
		goto y
	}
	dO = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = dO
	if 0 <= K {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cf
a:
	m.G0 = e + 80
	m.StepsLeft = b
	return l2
z:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if cg == 513 {
		goto A
	}
B:
	l = l0 + 44
	P = 0
	cx = m.G0
	p = cx - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = P
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch cz {
	case 0:
		Q = 8637602
		goto d
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ah = 95
	m.StepsLeft = b - 1
	ai = Fn1014(m, l1, ah)
	a = m.M
	b = m.StepsLeft
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bP == ah {
		goto E
	}
	aj = 0
F:
	if aj == 0 {
		goto z
	}
	goto w
E:
	aj = ai
	goto F
x:
	m.StepsLeft = b - 1
	f = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	E = 0
	m.StepsLeft = b - 1
	bR = Fn8754(m, c, f, f, E, E, E)
	a = m.M
	b = m.StepsLeft
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bR != 0 {
		goto G
	}
	if F&4 == 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = b4 - 4
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = b6 - 4
	if aC == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
e:
	b7 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(b7)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
G:
	if 0 < f {
		goto H
	}
	az = F
I:
	b2 = az&31 | f<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(b2)
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	b3 = ay | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(b3)
	goto b
H:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F&2 != 0 {
		goto K
	}
	G = bS
L:
	ak = f & 7
	if ak == 0 {
		goto M
	}
	H = l1
	I = G
	al = ak
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(bT)
	am = I + 2
	an = 1
	ao = H + an
	ap = al - an
	if ap != 0 {
		H = ao
		I = am
		al = ap
		goto N
	}
	aq = ao
	ar = am
	as = f & -8
O:
	if 8 <= uint32(f) {
		goto P
	}
Q:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(f) {
		goto J
	}
	az = ay
	goto I
K:
	G = e + 14
	goto L
M:
	aq = l1
	ar = G
	as = f
	goto O
P:
	g = aq
	h = ar
	at = as + 8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bU)
	au = 2
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	*(*uint16)(unsafe.Add(a, uint32(h+au))) = uint16(bV)
	av = 4
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g+au))))
	*(*uint16)(unsafe.Add(a, uint32(h+av))) = uint16(bW)
	aw = 6
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	*(*uint16)(unsafe.Add(a, uint32(h+aw))) = uint16(bX)
	v = 8
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g+av))))
	*(*uint16)(unsafe.Add(a, uint32(h+v))) = uint16(bY)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	*(*uint16)(unsafe.Add(a, uint32(h+10))) = uint16(bZ)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+aw))))
	*(*uint16)(unsafe.Add(a, uint32(h+12))) = uint16(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	*(*uint16)(unsafe.Add(a, uint32(h+14))) = uint16(b1)
	ax = at - v
	if v < ax {
		g = g + v
		h = h + 16
		at = ax
		goto R
	}
	goto Q
y:
	if c == l2 {
		goto r
	}
	aG = K >> 5 << 1
	if aG == 0 {
		goto r
	}
	base.MemoryCopy(m, l2+6, e+14, aG)
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if K&4 == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = cc - 4
	cd = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cd - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if aI != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = ce - 4
	if aJ == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	L = l0 + 44
	N = 0
	ch = m.G0
	o = ch - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	switch cj {
	case 0:
		O = 8637602
		goto f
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
U:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cw&1 == 0 {
		goto a
	}
	goto B
f:
	m.StepsLeft = b - 1
	cl = Fn8533(m, ci, O, 8408959, N, l1, o+8, o+12)
	a = m.M
	b = m.StepsLeft
	cm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cm <= 0 {
		goto V
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cr&4 == 0 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aQ = cs - 4
	ct = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = ct - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aS = cu - 4
	if aS == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
g:
	cv = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cv)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
W:
	m.G0 = o + 16
	goto U
S:
	O = l0 + 67
	goto f
T:
	ck = *(*int32)(unsafe.Add(a, uint32(L)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if aK != 0 {
		goto X
	}
	aL = 8637602
Y:
	O = aL
	goto f
X:
	aL = aK
	goto Y
V:
	cn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aM&1 != 0 {
		goto Z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aN = base.I32_extend16_s(aM)
	if aN < 0 {
		goto aa
	}
	aO = aN >> 5
ab:
	aP = aO
ac:
	m.StepsLeft = b - 1
	cq = Fn8759(m, l2, 0, aP, cl, 0, cn)
	a = m.M
	b = m.StepsLeft
	goto W
Z:
	co = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(co)
	aP = 0
	goto ac
aa:
	aO = cp
	goto ab
ad:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cM&1 == 0 {
		goto a
	}
	a2 = 8637602
	R = 0
	m.StepsLeft = b - 1
	cN = Fn8485(m, e+8, a2, R, R, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = l1
	m.StepsLeft = b - 1
	cO = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cO
	dP = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e))) = dP
	m.StepsLeft = b - 1
	n = Fn8479(m, cN, e, 1)
	a = m.M
	b = m.StepsLeft
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	switch cP {
	case 0:
		w = a2
		goto h
	case 1:
		goto ae
	case 2:
		goto af
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	cB = Fn8533(m, cy, Q, 8447456, P, l1, p+8, p+12)
	a = m.M
	b = m.StepsLeft
	cC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if cC <= 0 {
		goto ag
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cH&4 == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aZ = cI - 4
	cJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 != 0 {
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a1 = cK - 4
	if a1 == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
i:
	cL = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cL)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
ah:
	m.G0 = p + 16
	goto ad
C:
	Q = l0 + 67
	goto d
D:
	cA = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if aT != 0 {
		goto ai
	}
	aU = 8637602
aj:
	Q = aU
	goto d
ai:
	aU = aT
	goto aj
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aV&1 != 0 {
		goto ak
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aW = base.I32_extend16_s(aV)
	if aW < 0 {
		goto al
	}
	aX = aW >> 5
am:
	aY = aX
an:
	m.StepsLeft = b - 1
	cG = Fn8759(m, l2, 0, aY, cB, 0, cD)
	a = m.M
	b = m.StepsLeft
	goto ah
ak:
	cE = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cE)
	aY = 0
	goto an
al:
	aX = cF
	goto am
h:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if cR != 513 {
		goto s
	}
	S = 0
	cS = m.G0
	q = cS - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = S
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch cU {
	case 0:
		T = 8637602
		goto j
	case 1:
		goto ao
	case 2:
		goto ap
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	w = n + 19
	goto h
af:
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if a3 != 0 {
		goto aq
	}
	a4 = 8637602
ar:
	w = a4
	goto h
aq:
	a4 = a3
	goto ar
s:
	W = 0
	c9 = m.G0
	r = c9 - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = W
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch db {
	case 0:
		X = 8637602
		goto k
	case 1:
		goto as
	case 2:
		goto at
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if c7&1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 25543456
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if c8 != 2 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if s == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)+8))
	be = 0
	if base.B2i32(U == be)|base.B2i32(U == 25542640) == be {
		goto av
	}
aw:
	V = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bf = 0
	if base.B2i32(V == bf)|base.B2i32(V == 25542640) == bf {
		goto ax
	}
ay:
	if s == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	m.StepsLeft = b - 1
	cW = Fn8533(m, cT, T, 8408959, S, w, q+8, q+12)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cX <= 0 {
		goto az
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if c2&4 == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bb = c3 - 4
	c4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	if bc != 0 {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bd = c5 - 4
	if bd == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
l:
	c6 = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(c6)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
aA:
	m.G0 = q + 16
	goto au
ao:
	T = l0 + 67
	goto j
ap:
	cV = *(*int32)(unsafe.Add(a, uint32(l)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if a5 != 0 {
		goto aB
	}
	a6 = 8637602
aC:
	T = a6
	goto j
aB:
	a6 = a5
	goto aC
az:
	cY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if a7&1 != 0 {
		goto aD
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a8 = base.I32_extend16_s(a7)
	if a8 < 0 {
		goto aE
	}
	a9 = a8 >> 5
aF:
	ba = a9
aG:
	m.StepsLeft = b - 1
	c1 = Fn8759(m, l2, 0, ba, cW, 0, cY)
	a = m.M
	b = m.StepsLeft
	goto aA
aD:
	cZ = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cZ)
	ba = 0
	goto aG
aE:
	a9 = c0
	goto aF
av:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto ay
aH:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25543456
	do = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if do != 2 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if t == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bp = 0
	if base.B2i32(Y == bp)|base.B2i32(Y == 25542640) == bp {
		goto aI
	}
aJ:
	Z = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bq = 0
	if base.B2i32(Z == bq)|base.B2i32(Z == 25542640) == bq {
		goto aK
	}
aL:
	if t == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
m:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if dp&1 == 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if dq != 768 {
		goto a
	}
	d = e + 8
	dr = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dr)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if l1 != 0 {
		goto aM
	}
n:
	bK = 0
	m.StepsLeft = b - 1
	dJ = Fn8750(m, l2, d, bK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dK&4 == bK {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = dL - 4
	dM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = dM - 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bN = dN - 4
	if bN == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	m.StepsLeft = b - 1
	dd = Fn8533(m, da, X, 8447456, W, w, r+8, r+12)
	a = m.M
	b = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if de <= 0 {
		goto aN
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if dj&4 == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bm = dk - 4
	dl = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = dl - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bo = dm - 4
	if bo == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
o:
	dn = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(dn)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
aO:
	m.G0 = r + 16
	goto aH
as:
	X = l0 + 67
	goto k
at:
	dc = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if bg != 0 {
		goto aP
	}
	bh = 8637602
aQ:
	X = bh
	goto k
aP:
	bh = bg
	goto aQ
aN:
	df = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if bi&1 != 0 {
		goto aR
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bj = base.I32_extend16_s(bi)
	if bj < 0 {
		goto aS
	}
	bk = bj >> 5
aT:
	bl = bk
aU:
	m.StepsLeft = b - 1
	di = Fn8759(m, l2, 0, bl, dd, 0, df)
	a = m.M
	b = m.StepsLeft
	goto aO
aR:
	dg = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(dg)
	bl = 0
	goto aU
aS:
	bk = dh
	goto aT
aI:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto aL
aM:
	m.StepsLeft = b - 1
	i = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = 0
	m.StepsLeft = b - 1
	ds = Fn8754(m, d, i, i, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ds != 0 {
		goto aV
	}
	if ab&4 == 0 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = dF - 4
	dG = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = dG - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	if bI != 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = dH - 4
	if bJ == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
p:
	dI = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dI)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto n
aV:
	if 0 < i {
		goto aW
	}
	bG = ab
aX:
	dD = bG&31 | i<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dD)
	goto n
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	dE = bF | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dE)
	goto n
aW:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab&2 != 0 {
		goto aZ
	}
	ac = dt
a0:
	br = i & 7
	if br == 0 {
		goto a1
	}
	ad = l1
	ae = ac
	bs = br
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(du)
	bt = ae + 2
	bu = 1
	bv = ad + bu
	bw = bs - bu
	if bw != 0 {
		ad = bv
		ae = bt
		bs = bw
		goto a2
	}
	bx = bv
	by = bt
	bz = i & -8
a3:
	if 8 <= uint32(i) {
		goto a4
	}
t:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(i) {
		goto aY
	}
	bG = bF
	goto aX
aZ:
	ac = e + 14
	goto a0
a1:
	bx = l1
	by = ac
	bz = i
	goto a3
a4:
	j = bx
	k = by
	bA = bz + 8
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(dv)
	bB = 2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	*(*uint16)(unsafe.Add(a, uint32(k+bB))) = uint16(dw)
	bC = 4
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(j+bB))))
	*(*uint16)(unsafe.Add(a, uint32(k+bC))) = uint16(dx)
	bD = 6
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	*(*uint16)(unsafe.Add(a, uint32(k+bD))) = uint16(dy)
	x = 8
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(j+bC))))
	*(*uint16)(unsafe.Add(a, uint32(k+x))) = uint16(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	*(*uint16)(unsafe.Add(a, uint32(k+10))) = uint16(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(j+bD))))
	*(*uint16)(unsafe.Add(a, uint32(k+12))) = uint16(dB)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	*(*uint16)(unsafe.Add(a, uint32(k+14))) = uint16(dC)
	bE = bA - x
	if x < bE {
		j = j + x
		k = k + 16
		bA = bE
		goto a5
	}
	goto t
	goto t
}
func Fn9285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ar, c, d, as, e, f, at, g, h, au, i, j, av, k, l, aw int32
	var n, o, ax, p, q, ay, r, s, az, t, u, aA, v, w, aB, x int32
	var y, aC, z, A, aD, B, C, aE, D, E, aF, F, G, aG, H, I int32
	var aH, J, K, aI, L, N, aJ, O, P, aK, Q, R, aL, S, T, aM int32
	var U, V, aN, W, X, aO, Y, Z, aP, aa, ab, aQ, ac, ad, aR, ae int32
	var af, aS, ag, ah, aT, ai, aj, aU, ak, al, aV, am, an, aW, ao, ap int32
	var aX, aq int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = at, av, ax, az, aB, aD, aF, aH, aJ, aL, aN, aP, aR, aT, aV, aX
	ar = m.G0
	c = ar - 16
	m.G0 = c
	d = int32(*(*int8)(unsafe.Add(b, uint32(l0)+16)))
	if 0 < d {
		as = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
		e = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(as)
			f = 1
			m.StepsLeft = a - 1
			at = Fn8749(m, l1, c+14, 0, f)
			b = m.M
			a = m.StepsLeft
			g = e - f
			if g != 0 {
				e = g
				continue
			}
			break
			break
		}
	} else {
	}
	h = int32(*(*int8)(unsafe.Add(b, uint32(l0)+17)))
	if 0 < h {
		au = int32(*(*int8)(unsafe.Add(b, uint32(l0)+1)))
		i = h
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(au)
			j = 1
			m.StepsLeft = a - 1
			av = Fn8749(m, l1, c+14, 0, j)
			b = m.M
			a = m.StepsLeft
			k = i - j
			if k != 0 {
				i = k
				continue
			}
			break
			break
		}
	} else {
	}
	l = int32(*(*int8)(unsafe.Add(b, uint32(l0)+18)))
	if 0 < l {
		aw = int32(*(*int8)(unsafe.Add(b, uint32(l0)+2)))
		n = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aw)
			o = 1
			m.StepsLeft = a - 1
			ax = Fn8749(m, l1, c+14, 0, o)
			b = m.M
			a = m.StepsLeft
			p = n - o
			if p != 0 {
				n = p
				continue
			}
			break
			break
		}
	} else {
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(l0)+19)))
	if 0 < q {
		ay = int32(*(*int8)(unsafe.Add(b, uint32(l0)+3)))
		r = q
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(ay)
			s = 1
			m.StepsLeft = a - 1
			az = Fn8749(m, l1, c+14, 0, s)
			b = m.M
			a = m.StepsLeft
			t = r - s
			if t != 0 {
				r = t
				continue
			}
			break
			break
		}
	} else {
	}
	u = int32(*(*int8)(unsafe.Add(b, uint32(l0)+20)))
	if 0 < u {
		aA = int32(*(*int8)(unsafe.Add(b, uint32(l0)+4)))
		v = u
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aA)
			w = 1
			m.StepsLeft = a - 1
			aB = Fn8749(m, l1, c+14, 0, w)
			b = m.M
			a = m.StepsLeft
			x = v - w
			if x != 0 {
				v = x
				continue
			}
			break
			break
		}
	} else {
	}
	y = int32(*(*int8)(unsafe.Add(b, uint32(l0)+21)))
	if 0 < y {
		aC = int32(*(*int8)(unsafe.Add(b, uint32(l0)+5)))
		z = y
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aC)
			A = 1
			m.StepsLeft = a - 1
			aD = Fn8749(m, l1, c+14, 0, A)
			b = m.M
			a = m.StepsLeft
			B = z - A
			if B != 0 {
				z = B
				continue
			}
			break
			break
		}
	} else {
	}
	C = int32(*(*int8)(unsafe.Add(b, uint32(l0)+22)))
	if 0 < C {
		aE = int32(*(*int8)(unsafe.Add(b, uint32(l0)+6)))
		D = C
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aE)
			E = 1
			m.StepsLeft = a - 1
			aF = Fn8749(m, l1, c+14, 0, E)
			b = m.M
			a = m.StepsLeft
			F = D - E
			if F != 0 {
				D = F
				continue
			}
			break
			break
		}
	} else {
	}
	G = int32(*(*int8)(unsafe.Add(b, uint32(l0)+23)))
	if 0 < G {
		aG = int32(*(*int8)(unsafe.Add(b, uint32(l0)+7)))
		H = G
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aG)
			I = 1
			m.StepsLeft = a - 1
			aH = Fn8749(m, l1, c+14, 0, I)
			b = m.M
			a = m.StepsLeft
			J = H - I
			if J != 0 {
				H = J
				continue
			}
			break
			break
		}
	} else {
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(l0)+24)))
	if 0 < K {
		aI = int32(*(*int8)(unsafe.Add(b, uint32(l0)+8)))
		L = K
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aI)
			N = 1
			m.StepsLeft = a - 1
			aJ = Fn8749(m, l1, c+14, 0, N)
			b = m.M
			a = m.StepsLeft
			O = L - N
			if O != 0 {
				L = O
				continue
			}
			break
			break
		}
	} else {
	}
	P = int32(*(*int8)(unsafe.Add(b, uint32(l0)+25)))
	if 0 < P {
		aK = int32(*(*int8)(unsafe.Add(b, uint32(l0)+9)))
		Q = P
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aK)
			R = 1
			m.StepsLeft = a - 1
			aL = Fn8749(m, l1, c+14, 0, R)
			b = m.M
			a = m.StepsLeft
			S = Q - R
			if S != 0 {
				Q = S
				continue
			}
			break
			break
		}
	} else {
	}
	T = int32(*(*int8)(unsafe.Add(b, uint32(l0)+26)))
	if 0 < T {
		aM = int32(*(*int8)(unsafe.Add(b, uint32(l0)+10)))
		U = T
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aM)
			V = 1
			m.StepsLeft = a - 1
			aN = Fn8749(m, l1, c+14, 0, V)
			b = m.M
			a = m.StepsLeft
			W = U - V
			if W != 0 {
				U = W
				continue
			}
			break
			break
		}
	} else {
	}
	X = int32(*(*int8)(unsafe.Add(b, uint32(l0)+27)))
	if 0 < X {
		aO = int32(*(*int8)(unsafe.Add(b, uint32(l0)+11)))
		Y = X
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aO)
			Z = 1
			m.StepsLeft = a - 1
			aP = Fn8749(m, l1, c+14, 0, Z)
			b = m.M
			a = m.StepsLeft
			aa = Y - Z
			if aa != 0 {
				Y = aa
				continue
			}
			break
			break
		}
	} else {
	}
	ab = int32(*(*int8)(unsafe.Add(b, uint32(l0)+28)))
	if 0 < ab {
		aQ = int32(*(*int8)(unsafe.Add(b, uint32(l0)+12)))
		ac = ab
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aQ)
			ad = 1
			m.StepsLeft = a - 1
			aR = Fn8749(m, l1, c+14, 0, ad)
			b = m.M
			a = m.StepsLeft
			ae = ac - ad
			if ae != 0 {
				ac = ae
				continue
			}
			break
			break
		}
	} else {
	}
	af = int32(*(*int8)(unsafe.Add(b, uint32(l0)+29)))
	if 0 < af {
		aS = int32(*(*int8)(unsafe.Add(b, uint32(l0)+13)))
		ag = af
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aS)
			ah = 1
			m.StepsLeft = a - 1
			aT = Fn8749(m, l1, c+14, 0, ah)
			b = m.M
			a = m.StepsLeft
			ai = ag - ah
			if ai != 0 {
				ag = ai
				continue
			}
			break
			break
		}
	} else {
	}
	aj = int32(*(*int8)(unsafe.Add(b, uint32(l0)+30)))
	if 0 < aj {
		aU = int32(*(*int8)(unsafe.Add(b, uint32(l0)+14)))
		ak = aj
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aU)
			al = 1
			m.StepsLeft = a - 1
			aV = Fn8749(m, l1, c+14, 0, al)
			b = m.M
			a = m.StepsLeft
			am = ak - al
			if am != 0 {
				ak = am
				continue
			}
			break
			break
		}
	} else {
	}
	an = int32(*(*int8)(unsafe.Add(b, uint32(l0)+31)))
	if 0 < an {
		aW = int32(*(*int8)(unsafe.Add(b, uint32(l0)+15)))
		ao = an
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*uint16)(unsafe.Add(b, uint32(c)+14)) = uint16(aW)
			ap = 1
			m.StepsLeft = a - 1
			aX = Fn8749(m, l1, c+14, 0, ap)
			b = m.M
			a = m.StepsLeft
			aq = ao - ap
			if aq != 0 {
				ao = aq
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return l1
}
func Fn9517(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, as, e, o, d, at, R, S, p, au, T, av, q, U, aw, j int32
	var ax, f, r, s, ay, t, u, v, w, x, y, az, aA, V, W, X int32
	var k, aB, g, z, c, aC, aD, Y, Z, aa, A, B, l, ab, C, ac int32
	var ad, ae, aE, D, n, aF, af, aG, E, aH, aI, ag, aJ, aK, F int32
	var h, G, H, I, J, ah, ai, aj, K, L, N, ak, al, am, aL, an int64
	var aM, aN, aO, O, ao, ap, aP, aq, aQ, P, Q, ar int64
	i = 0
	h = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as == 1 {
		goto h
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if base.B2i32(G == 0) == 0 {
		goto i
	}
j:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(F)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	m.StepsLeft = b
	return
b:
	if g != 25542640 {
		goto k
	}
l:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = Q
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	if w < x {
		goto m
	}
	X = x
n:
	k = X - v
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB + v
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	z = k + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = z - 1
	if c <= 0 {
		goto p
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(z+g-2))))
	if aC == 0 {
		z = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	if 16 < uint32(c) {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aD != 1 {
		goto d
	}
	Y = c & 3
	Z = 0
	if uint32(Z-c) <= 4294967292 {
		goto q
	}
	ao = h
	ab = c
r:
	C = ab + g - 1
	ac = Y
	ap = ao
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int64(*(*int8)(unsafe.Add(a, uint32(C))))
	aq = aP | ap<<4
	ad = 1
	ae = ac - ad
	if ae != 0 {
		C = C - ad
		ac = ae
		ap = aq
		goto s
	}
	Q = aq
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < e {
		goto t
	}
	if e != 0 {
		v = i
		w = i
		x = e
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = aw
e:
	if j != 25542640 {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(ax)
	goto j
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
	if at == 0 {
		goto x
	}
	if d == e {
		j = o
		goto e
	}
	S = 0
	p = S
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	T = au + p
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+T))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(av)
	q = p + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q < S-d+U {
		p = q
		goto y
	}
	v = d
	w = q
	x = U
	goto c
x:
	R = d + 1
	if e != R {
		d = R
		goto w
	}
	j = o
	goto e
u:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto v
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f <= 0 {
		u = f
		goto f
	}
	H = base.I64_extend_i32_u(f)
	r = i
	I = h
	J = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 15
	if base.B2i32(int64(uint64(G)>>(uint(J)%64))&ah != 0)&base.B2i32(uint64(I) <= uint64(ah)) != 0 {
		s = r
		goto A
	}
	ai = J + 4
	if H<<2 != ai {
		r = r + 1
		I = I + 1
		J = ai
		goto z
	}
	s = f
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay + s
	aj = int64(uint64(G) >> (uint(base.I64_extend_i32_u(s<<2)) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aj
	t = f
	K = H
	L = H<<2 - 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(int64(uint64(aj)>>(uint(L)%64))&15 != 0)&base.B2i32(K <= 16) != 0 {
		u = t
		goto f
	}
	N = 1
	ak = K - N
	if uint64(N) < uint64(ak+N) {
		t = t - 1
		K = ak
		L = L - 4
		goto B
	}
	u = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	goto a
m:
	y = w
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(az+y))) = uint8(aA)
	V = y + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if V < W {
		y = V
		goto C
	}
	X = W
	goto n
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	D = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(40)))
	m.StepsLeft = b - 1
	n = Fn1061(m, D)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n-4))))
	af = 0
	if base.B2i32(aF&3 == af)|base.B2i32(D == af) != 0 {
		goto g
	}
	base.MemoryFill(m, n, int32(0), D)
g:
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	if c <= 0 {
		goto a
	}
	E = 0
	P = aQ
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aI = base.I32_wrap_i64(P) & 15
	*(*uint8)(unsafe.Add(a, uint32(aH+E))) = uint8(aI)
	ag = E + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag < aJ {
		E = ag
		P = int64(uint64(P) >> 4)
		goto D
	}
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k >> 31 & k
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aE != 0 {
		Q = h
		goto b
	}
	goto d
q:
	aa = c + g
	A = Z
	al = h
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 8
	B = A + aa
	aL = int64(*(*int8)(unsafe.Add(a, uint32(B-1))))
	an = 4
	aM = int64(*(*int8)(unsafe.Add(a, uint32(B-2))))
	aN = int64(*(*int8)(unsafe.Add(a, uint32(B-3))))
	l = A - 4
	aO = int64(*(*int8)(unsafe.Add(a, uint32(l+aa))))
	O = (al<<(uint(am)%64)|aL<<(uint(an)%64)|aM)<<(uint(am)%64) | aN<<(uint(an)%64) | aO
	if l != 0-c&28 {
		A = l
		al = O
		goto E
	}
	if Y == 0 {
		Q = O
		goto b
	}
	ao = O
	ab = l + c
	goto r
k:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto l
}
func Fn9539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aA, Q, R, S, aB, d, aC, t, T, aD, u, v, aE, j, w int32
	var U, x, V, aF, aG, W, k, l, e, y, X, Y, z, Z, aa, aH int32
	var A, ab, aI, B, ac, aJ, ad, aK, aL, aM, ae, n, o, f, C, af int32
	var ag, D, ah, ai, aN, E, aj, aO, F, ak, aP, al, aQ, aR, aS, am int32
	var an, aT, aU, G, aV, aW, ao, ap, aX, aY, p, aZ, aq, a0, a1, ar int32
	var H, as, a2, a3, a4, I, J, a5, a6, a7, at, a8, g, q, h, a9 int32
	var r, K, au, L, av, ba, bb, bc, bd, be, bf, bg, bh, bi, N, bj int32
	var s, O, aw, P, ax, bk, ay int32
	var i, az, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+108)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -2
	aA = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	Q = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+38)) = uint8(Q)
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	R = 25879776
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(Q)
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	S = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = i
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = S
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = i
	aB = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(aB)
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 25543456
	*(*uint8)(unsafe.Add(a, uint32(l0)+188)) = uint8(c)
	d = l0 + 184
	aC = m.G0
	t = aC - 32
	m.G0 = t
	T = *(*int32)(unsafe.Add(a, _consts[91]))
	if T == 0 {
		goto n
	}
	u = T
o:
	if d == u {
		goto p
	}
	v = l0 + 188
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aE != 2 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if j == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = 0
	if base.B2i32(w == U)|base.B2i32(w == 25542640) == U {
		goto q
	}
r:
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = 0
	if base.B2i32(x == V)|base.B2i32(x == 25542640) == V {
		goto s
	}
t:
	if j == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
a:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aF)
	m.StepsLeft = b - 1
	Fn8478(m, v, u+4)
	a = m.M
	b = m.StepsLeft
p:
	m.G0 = t + 32
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = az
	bl = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bl
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aG
	W = 16
	k = l0 + W
	l = l1 + W
	if k != l {
		goto u
	}
v:
	ae = 28
	n = l0 + ae
	o = l1 + ae
	if n != o {
		goto w
	}
x:
	am = 40
	base.MemoryCopy(m, l0+am, l1+am, int32(69))
	an = l0 + 120
	aT = base.B2i32(l0 == l1)
	if l0 == l1 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	switch aU - 1 {
	case 0, 1:
		goto y
	default:
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = ao
	ap = 1
	if uint32(ap) < uint32(ao-ap) {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aX
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
e:
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(an))) = bn
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aY
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if p == 0 {
		goto g
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aZ == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if aq == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
h:
	if p == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = a1
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ar
	if aT == ar {
		goto z
	}
A:
	at = l0 + 172
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a8
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(at))) = bo
	g = l1 + 184
	if d == g {
		goto b
	}
	ay = 188
	q = l1 + ay
	h = l0 + ay
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a9 != 2 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if r == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	au = 0
	if base.B2i32(K == au)|base.B2i32(K == 25542640) == au {
		goto B
	}
C:
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	av = 0
	if base.B2i32(L == av)|base.B2i32(L == 25542640) == av {
		goto D
	}
E:
	if r == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
c:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch bb {
	case 0:
		goto b
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = 0
	m.StepsLeft = b - 1
	aD = Fn8475(m, t+28)
	a = m.M
	b = m.StepsLeft
	u = aD
	goto o
q:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if e == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+52))
	X = 0
	if base.B2i32(y == X)|base.B2i32(y == 25542640) == X {
		goto H
	}
I:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < Y {
		goto J
	}
K:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aJ == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ad == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
j:
	if e == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
i:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+10)))
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(aL)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(aM)
	goto v
H:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	z = 0
	Z = Y
	aa = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(aH+z)))
	ab = 0
	if base.B2i32(A == ab)|base.B2i32(A == 25542640) == ab {
		goto M
	}
	B = Z
N:
	ac = aa + 1
	if ac < B {
		z = z + 4
		Z = B
		aa = ac
		goto L
	}
	goto K
M:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = aI
	goto N
w:
	f = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if f == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+52))
	af = 0
	if base.B2i32(C == af)|base.B2i32(C == 25542640) == af {
		goto O
	}
P:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < ag {
		goto Q
	}
R:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aP == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if al == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, al)
	a = m.M
	b = m.StepsLeft
l:
	if f == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+10)))
	*(*uint8)(unsafe.Add(a, uint32(n)+10)) = uint8(aR)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(aS)
	goto x
O:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto P
Q:
	D = 0
	ah = ag
	ai = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aN+D)))
	aj = 0
	if base.B2i32(E == aj)|base.B2i32(E == 25542640) == aj {
		goto T
	}
	F = ah
U:
	ak = ai + 1
	if ak < F {
		D = D + 4
		ah = F
		ai = ak
		goto S
	}
	goto R
T:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = aO
	goto U
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if G == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	goto f
z:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	as = 0
	if base.B2i32(H == as)|base.B2i32(H == 25542640) == as {
		goto V
	}
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = a2
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+152)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = a4
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if base.B2i32(J == I)|base.B2i32(J == 25542640) == I {
		goto X
	}
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a5
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+164)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = a7
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = 0
	goto A
V:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto Y
m:
	if d != l2 {
		goto Z
	}
aa:
	m.StepsLeft = b
	return l0
b:
	goto m
B:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	bq = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(h))) = bt
	goto b
G:
	bc = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bd = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bc
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(g)+13))
	*(*int32)(unsafe.Add(a, uint32(d)+13)) = bf
	bp = *(*int64)(unsafe.Add(a, uint32(g)+5))
	*(*int64)(unsafe.Add(a, uint32(d)+5)) = bp
	bg = *(*int32)(unsafe.Add(a, uint32(g)+17))
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = bg
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(g)+21)))
	*(*uint16)(unsafe.Add(a, uint32(d)+21)) = uint16(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(g)+23))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = bi
	goto m
Z:
	N = l0 + 188
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bj != 2 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if s == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aw = 0
	if base.B2i32(O == aw)|base.B2i32(O == 25542640) == aw {
		goto ab
	}
ac:
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = 0
	if base.B2i32(P == ax)|base.B2i32(P == 25542640) == ax {
		goto ad
	}
ae:
	if s == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
d:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bk)
	m.StepsLeft = b - 1
	Fn8478(m, N, l2+4)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto ae
}
func Fn9581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, c, O, a4, d, P, Q, R, S, a5, q, T, a6, a7, a8, U int32
	var V, W, a9, l, n, ba, X, Y, Z, aa, h, bb, bc, bd, r, ab int32
	var be, bf, bg, ac, bh, bi, ad, ae, af, s, bj, bk, bl, ag, t, bm int32
	var ah, bn, i, ai, u, j, aj, v, ak, o, al, am, k, an, w, x int32
	var y, ao, z, ap, aq, p, ar, as, at, bo, f, A, au, av, aw, B int32
	var ax, ay, bp, C, az, bq, D, aA, br, aB, g, aC, e, aD, aE, bs int32
	var E, aF, aG, bt, bu, aH, bv, aI, F, aJ, aK, aL, G, aM, aN, bw int32
	var H, aO, bx, I, aP, by, aQ, J, aR, aS, aT, K, aU, aV, bz, L int32
	var aW, bA, N, aX, bB, aY int32
	var aZ, a0, a1, a2, bC, bD, bE int64
	_ = bg
	a3 = m.G0
	c = a3 - 144
	m.G0 = c
	O = c + 72
	a4 = m.G0
	d = a4 - 96
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P != 0 {
		goto n
	}
	Q = -1
	R = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if R < 0 {
		q = Q
		goto c
	}
	S = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if S < 0 {
		q = Q
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[92])))
	q = a5 + S
c:
	T = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[93])))
	m.StepsLeft = b - 1
	a6 = Fn1018(m, T)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a7 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[94]))
	if a8 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 1
	m.StepsLeft = b - 1
	Fn9562(m, l3)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[95])) = V
	if V <= 0 {
		goto d
	}
q:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	l = 25883410
e:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d + 45
	m.StepsLeft = b - 1
	Fn9570(m, O, d+8, l3)
	a = m.M
	b = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if ba == n {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if X == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
f:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if Y == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = d + 96
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aZ
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(Z)
	aa = 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aZ
	m.StepsLeft = b - 1
	h = Fn9569(m, l2, c+aa, l3)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bb == 2 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if bc == 2 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 0 < bd {
		goto r
	}
s:
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+128))
	a1 = 0
	a2 = *(*int64)(unsafe.Add(a, uint32(h)+56))
	if base.B2i32(a0 == a1)|base.B2i32(a2 == a1) == 0 {
		goto t
	}
	ae = base.I32_wrap_i64(a0)
	af = base.I32_wrap_i64(a2)
	if af < ae {
		goto u
	}
	s = af
v:
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = base.I64_extend_i32_s(s)
	if s == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
y:
	m.StepsLeft = b - 1
	Fn9563(m, c+72, l3)
	a = m.M
	b = m.StepsLeft
	bk = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(bk)
	bl = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879776
	ag = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if ag != 0 {
		goto z
	}
	t = 8637602
A:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = t
	m.StepsLeft = b - 1
	bm = Fn1018(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bm
	bC = *(*int64)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c))) = bC
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	i = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 5 {
		g = 6
		goto a
	}
	ai = 2
	u = *(*int32)(unsafe.Add(a, uint32(i<<(uint(ai)%32))+uint32(_consts[92])))
	j = i + 1
	aj = *(*int32)(unsafe.Add(a, uint32(j<<(uint(ai)%32))+uint32(_consts[92])))
	if aj <= u {
		g = j
		goto a
	}
	v = aj
	ak = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = ak
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = o + v
	am = 2
	k = base.I32_div_s(al, am)
	an = *(*int32)(unsafe.Add(a, uint32(k<<(uint(am)%32))+uint32(_consts[93])))
	m.StepsLeft = b - 1
	w = Fn1018(m, an)
	a = m.M
	b = m.StepsLeft
	if w <= 0 {
		goto E
	}
	x = an
	y = ah
	ao = w
	z = bn
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto i
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if ap < aq {
		goto G
	}
	if aq < ap {
		goto i
	}
	p = 1
	ar = ao - p
	if ar != 0 {
		x = x + p
		y = y - p
		ao = ar
		z = z + p
		goto F
	}
	as = w
H:
	if ah <= as {
		goto I
	}
G:
	at = k + 1
	if at < v {
		o = at
		goto D
	}
	g = j
a:
	if g != 24 {
		i = g
		goto B
	}
	aC = 0
J:
	if aC != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aJ = 0
	if base.B2i32(F == aJ)|base.B2i32(F == 25542640) == aJ {
		goto M
	}
N:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < aK {
		goto O
	}
P:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if by == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aQ == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aR = 0
	if base.B2i32(J == aR)|base.B2i32(J == 25542640) == aR {
		goto Q
	}
R:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < aS {
		goto S
	}
T:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if bB == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aY == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = c + 144
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn9505(m, O, P, l3)
	a = m.M
	b = m.StepsLeft
	goto g
o:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	l = 25883410
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
	W = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	a9 = *(*int32)(unsafe.Add(a, _consts[96]))
	l = a9
	goto e
p:
	U = *(*int32)(unsafe.Add(a, _consts[95]))
	if U <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	goto q
h:
	bv = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(bv)
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879776
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
r:
	r = 0
	ab = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be+r)))
	m.StepsLeft = b - 1
	bg = Fn9564(m, c+72, bf, l3)
	a = m.M
	b = m.StepsLeft
	ac = ab + 1
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ac < bh {
		r = r + 4
		ab = ac
		goto U
	}
	goto s
t:
	bi = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(bi)
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25879776
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
u:
	s = ae
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bj < 2 {
		goto y
	}
	goto x
z:
	t = ag
	goto A
I:
	if al < -1 {
		g = j
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(i)
	bo = k - u
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bo)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto V
	}
W:
	aC = 1
	goto J
X:
	if o < k {
		v = k
		ak = o
		goto C
	}
	g = j
	goto a
i:
	goto X
E:
	as = 0
	goto H
V:
	A = *(*int32)(unsafe.Add(a, uint32(f)+52))
	au = 0
	if base.B2i32(A == au)|base.B2i32(A == 25542640) == au {
		goto Y
	}
Z:
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 0 < av {
		goto aa
	}
ab:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if br == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aB == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
l:
	if f != 25542640 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto W
Y:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	aw = 0
	B = aw
	ax = aw
	ay = av
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(bp+B)))
	az = 0
	if base.B2i32(C == az)|base.B2i32(C == 25542640) == az {
		goto af
	}
	D = ay
ag:
	aA = ax + 1
	if aA < D {
		B = B + 4
		ax = aA
		ay = D
		goto ae
	}
	goto ab
af:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = bq
	goto ag
ac:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto ad
K:
	bD = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(e))) = bD
	aD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aE
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bs)
	E = c + 92
	if aD == E {
		goto ah
	}
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = E
m:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bu
	bE = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bE
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aH
	goto L
ah:
	aF = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	aG = aE << 2
	if aG == 0 {
		goto m
	}
	base.MemoryCopy(m, aF, E, aG)
	goto m
M:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto N
O:
	aL = 0
	G = aL
	aM = aL
	aN = aK
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(bw+G)))
	aO = 0
	if base.B2i32(H == aO)|base.B2i32(H == 25542640) == aO {
		goto aj
	}
	I = aN
ak:
	aP = aM + 1
	if aP < I {
		G = G + 4
		aM = aP
		aN = I
		goto ai
	}
	goto P
aj:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = bx
	goto ak
Q:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	aT = 0
	K = aT
	aU = aT
	aV = aS
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+80))
	L = *(*int32)(unsafe.Add(a, uint32(bz+K)))
	aW = 0
	if base.B2i32(L == aW)|base.B2i32(L == 25542640) == aW {
		goto am
	}
	N = aV
an:
	aX = aU + 1
	if aX < N {
		K = K + 4
		aU = aX
		aV = N
		goto al
	}
	goto T
am:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	N = bA
	goto an
}
func Fn9719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, j, k, D, r, aa, E, s, l, F, G, ab, t, ac, ad int32
	var ae, c, u, af, v, n, f, o, H, ag, d, ah, w, I, ai, x int32
	var J, y, K, L, aj, N, ak, al, p, am, O, q, an, ao, P, ap int32
	var g, aq, ar, as, at, Q, au, R, av, S, aw, ax, ay, az, z, aA int32
	var aB, A, aC, aD, T, h, U, B, aE, aF, aG, V, i, W, X, Y int32
	var aH, aI, aJ int32
	var Z int64
	_ = ar
	if l0 == l1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	if 0 < C {
		goto a
	}
	e = l0 + 16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto c
	}
	k = -1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 12
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+28))
	E = k
	s = k*D + D
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = E + 1
	if aa <= l {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	G = s + 12
	ab = *(*int32)(unsafe.Add(a, uint32(F+s)))
	if ab < 0 {
		E = l
		s = G
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(G+F-8)))
	if t == 0 {
		k = l
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	k = l
	goto e
a:
	m.StepsLeft = b
	return l0
c:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae <= 0 {
		goto j
	}
k:
	o = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G0
	d = ag - 96
	m.G0 = d
	if H == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ah {
		goto b
	}
	w = -1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+28))
	x = w*12 + 8
	J = w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = J + 1
	if ai <= y {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	L = x + 12
	aj = *(*int32)(unsafe.Add(a, uint32(K+x+4)))
	if aj < 0 {
		x = L
		J = y
		goto m
	}
	N = L + K
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	al = *(*int32)(unsafe.Add(a, uint32(N-4)))
	m.StepsLeft = b - 1
	p = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto n
	}
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(p))) = 25837860
	O = 0
	m.StepsLeft = b - 1
	q = Fn8750(m, p, al, O)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an <= O {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 96
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < az {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != 0 {
		goto t
	}
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if V == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto v
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25543456
	X = 4
	Y = i + X
	m.StepsLeft = b - 1
	Fn8478(m, Y, V+X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if aI == W {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aJ != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto a
i:
	m.StepsLeft = b - 1
	Fn8591(m, r)
	a = m.M
	b = m.StepsLeft
	if j == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto c
j:
	m.StepsLeft = b - 1
	c = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	o = 0
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 63
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4771
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5635
	o = c
	goto f
w:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5633
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5634
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	af = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 127
	m.StepsLeft = b - 1
	v = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if v == u {
		goto x
	}
	n = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = n + v
	Z = 2147483649
	*(*int64)(unsafe.Add(a, uint32(f))) = Z
	*(*int64)(unsafe.Add(a, uint32(f+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(f+24))) = Z
	if 1487 < uint32(n) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(f+36))) = 2147483649
	n = n + 48
	goto z
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto b
o:
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25837860
	m.StepsLeft = b - 1
	P = Fn8750(m, d+20, ak, 0)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	g = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = q
	m.StepsLeft = b - 1
	Fn8594(m, d+92, ap, d+16, d+12, 3, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P))) = 25837860
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if as&4 == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Q = at - 4
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = au - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+36))
	S = av - 4
	if S == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
d:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw <= 0 {
		w = y
		goto l
	}
	goto b
A:
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	m.StepsLeft = b - 1
	ar = Fn8750(m, g, P, 0)
	a = m.M
	b = m.StepsLeft
	goto B
p:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	goto s
t:
	m.StepsLeft = b - 1
	h = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	goto u
C:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 25893048
	m.StepsLeft = b - 1
	B = Fn9963(m, h, T)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aE <= U {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	goto D
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto g
}
func Fn10085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, Y, b, r, q, Z, B, C, n, D, s, j, E, aa, ab, ac int32
	var t, ad, ae, af, u, o, ag, v, ah, ai, e, aj, w, F, ak, al int32
	var h, x, am, d, an, G, H, ao, p, I, J, ap, aq, ar, K, L int32
	var as, N, at, au, av, aw, k, ax, ay, O, az, P, aA, Q, g, aB int32
	var aC, R, aD, S, aE, T, aF, aG, U, aH, V, aI, W, aJ, X, l int32
	var i, y, z, A int64
	_ = am
	f = 0
	Y = m.G0
	b = Y - 320
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if r == f {
		l = f
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if q < 0 {
		l = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if B < 0 {
		goto k
	}
	C = B >> 5
l:
	if C <= q {
		l = f
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 25542748
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(n)
	D = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+180)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+244)) = uint16(s)
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+304)) = uint16(n)
	j = b + 316
	E = *(*int32)(unsafe.Add(a, uint32(r)+996))
	if E == n {
		goto m
	}
	u = E
n:
	o = b + 104
	m.StepsLeft = c - 1
	Fn10320(m, u, l1, q, o, j)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ag <= 0 {
		goto o
	}
p:
	g = f
a:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 25837860
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+244)))
	if aB&4 == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	R = aC - 4
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aD - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	T = aE - 4
	if T == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, T)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 25837860
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	if aF&4 == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	U = aG - 4
	aH = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aH - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	W = aI - 4
	if W == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25882208
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if aJ != 1 {
		l = g
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if X == 25542640 {
		l = g
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, X)
	a = m.M
	c = m.StepsLeft
	l = g
b:
	m.G0 = b + 320
	m.StepsLeft = c
	return l
k:
	C = Z
	goto l
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+156))
	m.StepsLeft = c - 1
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	t = Fn10315(m, r+8, ac, 1, j)
	a = m.M
	c = m.StepsLeft
	if t == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(ae)+996)) = t
	af = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if 0 < af {
		g = f
		goto a
	}
	u = t
	goto n
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(ad)+996)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 7
	g = f
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if v <= 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ah&256 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25872580
	e = b + 8
	aj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if w&64 != 0 {
		goto r
	}
	if w&128 != 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ak|aj&16 != 0 {
		goto h
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if al&1 == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn9332(m, e)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
c:
	m.StepsLeft = c - 1
	d = Fn1061(m, 112)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto t
	}
	G = b + 304
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	H = b + 8
	ao = m.G0
	p = ao - 16
	m.G0 = p
	m.StepsLeft = c - 1
	I = Fn1061(m, 20)
	a = m.M
	c = m.StepsLeft
	if I != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879608
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 2
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = A
	m.StepsLeft = c - 1
	Fn9333(m, d+8, H)
	a = m.M
	c = m.StepsLeft
	N = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = N
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if N < at {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25896072
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	au = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if au <= 0 {
		k = d
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	m.StepsLeft = c - 1
	m.T0[aw].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	k = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25872580
	m.StepsLeft = c - 1
	Fn9332(m, b+8)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 25837860
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ax&4 == 0 {
		g = k
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = ay - 4
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	P = az - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		g = k
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Q = aA - 4
	if Q == 25542640 {
		g = k
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
	g = k
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = v + q
	goto p
r:
	m.StepsLeft = c - 1
	Fn9332(m, e)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 9221120237041090560
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	goto c
s:
	m.StepsLeft = c - 1
	Fn9332(m, e)
	a = m.M
	c = m.StepsLeft
	F = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	if w&F == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 9218868437227405312
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -4503599627370496
	goto c
h:
	m.StepsLeft = c - 1
	h = Fn1061(m, 64)
	a = m.M
	c = m.StepsLeft
	if h != 0 {
		goto v
	}
w:
	m.StepsLeft = c - 1
	Fn9337(m, e, h)
	a = m.M
	c = m.StepsLeft
	goto c
v:
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+56)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = x
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25882208
	m.StepsLeft = c - 1
	am = Fn9515(m, h, o)
	a = m.M
	c = m.StepsLeft
	goto w
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if 0 < an {
		k = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 7
	k = f
	goto f
u:
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
	m.StepsLeft = c - 1
	ap = Fn9558(m, I, p+12, j)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879608
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 2
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = z
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(aq)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = z
	m.StepsLeft = c - 1
	Fn9333(m, d+8, H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ap
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < ar {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if int32(1)<<(uint(K)%32)&38 != 0 {
		goto x
	}
	L = 0
y:
	if L != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
j:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	goto i
x:
	L = base.B2i32(uint32(K) <= 5)
	goto y
}
func Fn10184(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, T, aA, aB, aC, aD, aE, U, aF, aG, V, W, g, aH, aI, X int32
	var Y, h, n, Z, aa, o, p, q, i, ab, r, s, aJ, aK, t, u int32
	var aL, aM, aN, f, j, v, ac, w, k, c, d, x, aO, aP, aQ, aR int32
	var ad, aS, ae, aT, y, z, aU, A, af, aV, ag, aW, ah, ai, B, C int32
	var D, aj, ak, al, E, am, F, G, an, aX, H, ao, aY, I, ap, aZ int32
	var J, aq, a0, K, ar, a1, L, as, a2, a3, at, l, au, a4, a5, a6 int32
	var a7, N, av, a8, e, O, aw, ax, P, ay, Q, R, a9, ba, S int32
	if l0 == l1 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = 4
	aA = *(*int32)(unsafe.Add(a, uint32(az-T)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC-T)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aB != aE {
		goto b
	}
	U = 8637602
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+132)))
	switch aF {
	case 0:
		g = U
		goto d
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
t:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(n == 0)|base.B2i32(n != Z) != 0 {
		r = n
		s = Z
		goto f
	}
	aa = 1
	o = g + aa
	p = h + aa
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if i == 0 {
		r = i
		s = q
		goto f
	}
	ab = 1
	if i == q {
		o = o + ab
		p = p + ab
		goto u
	}
	r = i
	s = q
f:
	if r-s != 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+184)))
	if aJ != aK {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if u == 0 {
		goto v
	}
	if t == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	m.StepsLeft = b - 1
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, u, t)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto g
	}
	goto b
w:
	h = l0 + 147
	goto e
d:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	switch aH {
	case 0:
		h = U
		goto e
	case 1:
		goto w
	case 2:
		goto x
	default:
		goto t
	}
r:
	g = l1 + 147
	goto d
s:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if V != 0 {
		goto y
	}
	W = 8637602
z:
	g = W
	goto d
y:
	W = V
	goto z
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	X = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if X != 0 {
		goto A
	}
	Y = 8637602
B:
	h = Y
	goto e
A:
	Y = X
	goto B
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	v = 0
	if base.B2i32(f == v)|base.B2i32(j == v) != 0 {
		S = base.B2i32(f|j == v)
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac == 0 {
		Q = f
		R = j
		goto i
	}
	w = f
	k = j
	c = ac
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		goto b
	}
	x = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if aO != aP {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if aQ != aR {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if ad&1 != 0 {
		goto D
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if ae&1 != 0 {
		e = x
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = base.I32_extend16_s(ad)
	if y < 0 {
		goto E
	}
	z = y >> 5
F:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = base.I32_extend16_s(ae)
	if A < 0 {
		goto G
	}
	af = A >> 5
H:
	if z != af {
		e = x
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if y&2 != 0 {
		goto I
	}
	ag = aV
J:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if A&2 != 0 {
		goto K
	}
	ah = aW
L:
	ai = z << 1
	B = 0
	if ai == B {
		F = B
		goto j
	}
	C = ag
	D = ah
	aj = ai
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ak == al {
		goto N
	}
	F = ak - al
j:
	if F != 0 {
		e = x
		goto c
	}
O:
	G = *(*int32)(unsafe.Add(a, uint32(d)+80))
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if an != 0 {
		goto P
	}
	if G == 0 {
		goto k
	}
a:
	O = 0
l:
	if O == 0 {
		Q = w
		R = k
		goto i
	}
	aw = 4
	ax = k + aw
	P = w + aw
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if ay != 0 {
		w = P
		k = ax
		c = ay
		goto C
	}
	Q = P
	R = ax
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a9 != 0 {
		S = 0
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = base.B2i32(ba == 0)
h:
	m.StepsLeft = b
	return S
v:
	if t == 0 {
		goto g
	}
	goto b
c:
	O = e
	goto l
D:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aS&1 != 0 {
		goto O
	}
	goto a
E:
	z = aT
	goto F
G:
	af = aU
	goto H
I:
	ag = c + 10
	goto J
K:
	ah = d + 10
	goto L
N:
	E = 1
	am = aj - E
	if am != 0 {
		C = C + E
		D = D + E
		aj = am
		goto M
	}
	F = B
	goto j
k:
	H = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ao != 0 {
		goto Q
	}
	if H == 0 {
		goto m
	}
	goto a
R:
	m.StepsLeft = b - 1
	aX = Fn10221(m, an, G)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		goto k
	}
	goto a
P:
	if G != 0 {
		goto R
	}
	goto a
m:
	I = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ap != 0 {
		goto S
	}
	if I == 0 {
		goto n
	}
	goto a
Q:
	if H == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aY = Fn10221(m, ao, H)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto m
	}
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(d)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aq != 0 {
		goto T
	}
	if J == 0 {
		goto o
	}
	goto a
S:
	if I == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aZ = Fn10221(m, ap, I)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto n
	}
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(d)+96))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if ar != 0 {
		goto U
	}
	if K == 0 {
		goto p
	}
	goto a
T:
	if J == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn10221(m, aq, J)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto o
	}
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(d)+100))
	as = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if as != 0 {
		goto V
	}
	if L != 0 {
		e = 0
		goto c
	}
W:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if a3 == 0 {
		O = 1
		goto l
	}
	at = 0
	l = at
	au = at
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+l)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+l)))
	m.StepsLeft = b - 1
	N = Fn10221(m, a5, a7)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		e = N
		goto c
	}
	av = au + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(av) < uint32(a8) {
		l = l + 4
		au = av
		goto X
	}
	e = N
	goto c
U:
	if K == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a1 = Fn10221(m, ar, K)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto p
	}
	goto a
V:
	if L == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a2 = Fn10221(m, as, L)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto W
	}
	e = 0
	goto c
}
func Fn10190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aE, g, t, aF, aG, aH, aI, I, J, K, L, u, aJ, N, h int32
	var c, aK, d, v, aL, w, aM, x, O, y, z, P, aN, Q, R, S int32
	var T, U, V, W, e, f, X, aO, Y, aP, Z, aQ, aa, aR, k, aS int32
	var aT, aU, aV, ab, ac, ad, aW, aX, aY, ae, aZ, af, a0, ag, a1, a2 int32
	var ah, i, ai, aj, a3, ak, a4, a5, al, j, l, A, am, an, a6, a7 int32
	var ao, ap, B, C, D, aq, ar, a8, E, n, a9, as, o, at, ba, bb int32
	var p, F, au, bc, av, q, aw, bd, be, ax, bf, bg, r, G, ay, bh int32
	var az, s, aA, bi, bj, bk, aB, bl, aC, bm, aD int32
	H = 0
	aE = m.G0
	g = aE - 80
	m.G0 = g
	if l2 < H {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if t == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	if aH <= l2 {
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	switch aI {
	case 0:
		h = 8637602
		goto b
	case 1:
		goto j
	case 2:
		goto k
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
	m.G0 = g + 80
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bj&4 == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = bk - 4
	bl = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bl - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	if aC != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = bm - 4
	if aD == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	bf = *(*int32)(unsafe.Add(a, uint32(ax)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	m.StepsLeft = b - 1
	r = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, ax, ao, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if r != 0 {
		goto m
	}
	bi = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bi)
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	goto f
o:
	be = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(be)
	goto g
c:
	bd = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto a
b:
	c = g + 16
	aK = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if h != 0 {
		goto p
	}
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ah < 0 {
		goto q
	}
	i = ah >> 5
r:
	if i < -2 {
		goto h
	}
	ai = 1
	aj = 0
	m.StepsLeft = b - 1
	a3 = Fn8754(m, c, i+ai, -1, ai, aj, aj)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto s
	}
	j = H
t:
	if i < 0 {
		goto h
	}
	l = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = l << 1
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(j+A))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	m.StepsLeft = b - 1
	ao = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, an, j)
	a = m.M
	b = m.StepsLeft
	if am <= ao {
		goto l
	}
	if l != 0 {
		goto v
	}
	ap = -1
w:
	B = l
	C = A + (j - 2)
	D = A + (j - 4)
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) < 2 {
		goto y
	}
	aq = 2
	ar = B - 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if a8 != 95 {
		B = ar
		C = C - aq
		D = D - aq
		goto x
	}
	E = D
	n = ar
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if a9 != 95 {
		o = n
		goto i
	}
	as = 1
	if as < n {
		E = E - 2
		n = n - as
		goto z
	}
	o = 0
i:
	if 0 <= o {
		l = o
		goto u
	}
h:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	ba = *(*int32)(unsafe.Add(a, uint32(at)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	m.StepsLeft = b - 1
	p = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, at, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	if p == 0 {
		goto o
	}
	F = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = F + 2
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(p+F))))
	if bc != 0 {
		F = au
		goto A
	}
	av = 1
	q = (au - 2) >> (uint(av) % 32)
	if q <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	aw = 65512
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + av
	goto g
j:
	h = l3 + 19
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J != 0 {
		h = J
		goto b
	}
	K = 8637602
	L = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if L != 0 {
		goto D
	}
	u = K
E:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aJ == 64 {
		goto F
	}
	N = u
G:
	h = N
	goto b
D:
	u = L
	goto E
F:
	N = K
	goto G
p:
	m.StepsLeft = b - 1
	d = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	v = 0
	m.StepsLeft = b - 1
	aL = Fn8754(m, c, d, d, v, v, v)
	a = m.M
	b = m.StepsLeft
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aL != 0 {
		goto H
	}
	if w&4 == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = aY - 4
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = a0 - 4
	if ag == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
e:
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a1)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
H:
	if 0 < d {
		goto I
	}
	ad = w
J:
	aW = ad&31 | d<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aW)
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	aX = ac | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aX)
	goto d
I:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w&2 != 0 {
		goto L
	}
	x = aM
M:
	O = d & 7
	if O == 0 {
		goto N
	}
	y = h
	z = x
	P = O
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aN)
	Q = z + 2
	R = 1
	S = y + R
	T = P - R
	if T != 0 {
		y = S
		z = Q
		P = T
		goto O
	}
	U = S
	V = Q
	W = d & -8
P:
	if 8 <= uint32(d) {
		goto Q
	}
R:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(d) {
		goto K
	}
	ad = ac
	goto J
L:
	x = g + 22
	goto M
N:
	U = h
	V = x
	W = d
	goto P
Q:
	e = U
	f = V
	X = W + 8
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aO)
	Y = 2
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*uint16)(unsafe.Add(a, uint32(f+Y))) = uint16(aP)
	Z = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+Y))))
	*(*uint16)(unsafe.Add(a, uint32(f+Z))) = uint16(aQ)
	aa = 6
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*uint16)(unsafe.Add(a, uint32(f+aa))) = uint16(aR)
	k = 8
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e+Z))))
	*(*uint16)(unsafe.Add(a, uint32(f+k))) = uint16(aS)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	*(*uint16)(unsafe.Add(a, uint32(f+10))) = uint16(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e+aa))))
	*(*uint16)(unsafe.Add(a, uint32(f+12))) = uint16(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	*(*uint16)(unsafe.Add(a, uint32(f+14))) = uint16(aV)
	ab = X - k
	if k < ab {
		e = e + k
		f = f + 16
		X = ab
		goto S
	}
	goto R
q:
	i = a2
	goto r
s:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	a4 = ak&15 | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ak&2 != 0 {
		goto T
	}
	al = a5
U:
	j = al
	goto t
T:
	al = g + 22
	goto U
v:
	ap = 0
	goto w
y:
	o = ap
	goto i
B:
	aw = q<<5 | 8
	goto C
m:
	G = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = G + 2
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(r+G))))
	if bh != 0 {
		G = ay
		goto V
	}
	az = 1
	s = (ay - 2) >> (uint(az) % 32)
	if s <= 1023 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	aA = 65512
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + az
	goto n
W:
	aA = s<<5 | 8
	goto X
}
func Fn10380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aT, aU, bW, aV, ac, bX, ad, bY, ae, aW, bZ, af, w, x, b0, aX int32
	var y, b1, aY, aZ, a0, d, ag, ah, a1, b2, a2, b3, z, b4, A, a3 int32
	var a4, b5, b6, a5, a6, c, b7, a7, a8, b8, a9, ai, ba, b9, ca, cb int32
	var cc, cd, B, C, ce, aj, ak, cf, al, e, am, cg, bb, D, bc, E int32
	var bd, ch, ci, F, G, cj, an, ao, ck, ap, f, aq, cl, be, H, bf int32
	var I, bg, g, ar, bh, cm, as, at, bi, J, K, cn, au, av, co, aw int32
	var h, ax, bj, L, bk, i, cp, ay, N, bl, r, bm, cq, bn, cr, cs int32
	var j, ct, az, cu, aA, bo, cv, aB, O, P, cw, bp, Q, cx, bq, br int32
	var bs, k, aC, aD, bt, cy, bu, cz, R, cA, S, bv, bw, cB, cC, bx int32
	var by, s, cD, bz, bA, cE, aE, l, aF, bB, cF, aG, aH, bC, T, U int32
	var cG, aI, aJ, cH, aK, n, aL, bD, V, bE, o, cI, aM, W, bF, t int32
	var bG, cJ, bH, cK, cL, p, cM, aN, cN, aO, bI, cO, aP, X, Y, cP int32
	var bJ, Z, cQ, bK, bL, bM, q, aQ, aR, bN, cR, bO, cS, aa, cT, ab int32
	var bP, bQ, cU, cV, bR, bS, u, cW, bT, bU, cX, v, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, bV, c6, c7, aS int32
	_, _ = b9, c0
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if base.B2i32(aU&192 == aT)&base.B2i32(bW == 1)|aU&8 != 0 {
		aS = aT
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = l0 + 4
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	ad = 0
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = bY - ae
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	af = int32(*(*int16)(unsafe.Add(a, uint32(ac)+4)))
	if af < ad {
		goto s
	}
	w = af >> 5
t:
	if aW < w {
		goto u
	}
	x = w
v:
	if x <= 0 {
		c = ad
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if af&2 != 0 {
		goto w
	}
	aX = b0
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	aZ = base.I32_extend16_s(aY)
	if aZ < 0 {
		goto y
	}
	a0 = aZ >> 5
z:
	d = ad
	ag = aX
	ah = ae << 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 65535
	if uint32(d+ae) < uint32(a0) {
		goto B
	}
	z = a1
C:
	if uint32(d) < uint32(w) {
		goto D
	}
	A = a1
E:
	a3 = 0
	if base.B2i32(bX == a3)|base.B2i32(z == A) == a3 {
		goto F
	}
	if z != A {
		c = d
		goto e
	}
G:
	a5 = 2
	a6 = d + 1
	if x != a6 {
		d = a6
		ag = ag + a5
		ah = ah + a5
		goto A
	}
	c = x
e:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = base.B2i32(c == b7-a7)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if a9 < 0 {
		goto H
	}
	ai = a9 >> 5
I:
	if base.B2i32(c != ai)|a8 != 0 {
		aS = a8 | base.B2i32(c == ai)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c + a7
	ba = l0 + 240
	m.StepsLeft = b - 1
	b9 = Fn10323(m, ba, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ca == cb {
		goto a
	}
	m.StepsLeft = b - 1
	cc = Fn8579(m, 11)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cd = Fn10566(m, l1, cc)
	a = m.M
	b = m.StepsLeft
	if cd != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	ch = Fn8579(m, 12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ci = Fn10566(m, l1, ch)
	a = m.M
	b = m.StepsLeft
	if ci != 0 {
		goto K
	}
	g = l0 + 312
	ar = 0
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bh&1 != 0 {
		j = ar
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = base.I32_extend16_s(bh)
	if as < 0 {
		goto L
	}
	at = as >> 5
M:
	if at == 0 {
		j = ar
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bi == J {
		j = ar
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+8))
	au = int32(*(*int16)(unsafe.Add(a, uint32(K)+4)))
	if au < 0 {
		goto N
	}
	av = au >> 5
O:
	if uint32(av) <= uint32(J) {
		L = 65535
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if au&2 != 0 {
		goto P
	}
	aw = co
Q:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(aw+J<<1))))
	if h&64512 != 55296 {
		L = h
		goto f
	}
	ax = J + 1
	if bi <= ax {
		L = h
		goto f
	}
	if ax == av {
		i = h
		goto g
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(aw+ax<<1))))
	if bj&64512 != 56320 {
		i = h
		goto g
	}
	i = h<<10 + bj - 56613888
g:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if as&2 != 0 {
		goto R
	}
	ay = cp
S:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if base.B2i32(at == 1)|base.B2i32(N&64512 != 55296) != 0 {
		r = N
		goto q
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+2)))
	if bl&64512 != 56320 {
		r = N
		goto q
	}
	r = N<<10 + bl - 56613888
q:
	bm = base.B2i32(r == i)
	if r == i {
		j = bm
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cq&1 == 0 {
		j = bm
		goto b
	}
	bn = 1
	m.StepsLeft = b - 1
	cr = Fn8555(m, i, bn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cs = Fn8555(m, r, bn)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(cr == cs)
b:
	if j != 0 {
		goto T
	}
	aE = 1
	l = l0 + 376
	aF = 0
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if bB&aE != 0 {
		p = aF
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = base.I32_extend16_s(bB)
	if aG < 0 {
		goto U
	}
	aH = aG >> 5
V:
	if aH == 0 {
		p = aF
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bC == T {
		p = aF
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(U)+4)))
	if aI < 0 {
		goto W
	}
	aJ = aI >> 5
X:
	if uint32(aJ) <= uint32(T) {
		V = 65535
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if aI&2 != 0 {
		goto Y
	}
	aK = cH
Z:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(aK+T<<1))))
	if n&64512 != 55296 {
		V = n
		goto h
	}
	aL = T + 1
	if bC <= aL {
		V = n
		goto h
	}
	if aL == aJ {
		o = n
		goto i
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aK+aL<<1))))
	if bD&64512 != 56320 {
		o = n
		goto i
	}
	o = n<<10 + bD - 56613888
i:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aG&2 != 0 {
		goto aa
	}
	aM = cI
ab:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if base.B2i32(aH == 1)|base.B2i32(W&64512 != 55296) != 0 {
		t = W
		goto r
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+2)))
	if bF&64512 != 56320 {
		t = W
		goto r
	}
	t = W<<10 + bF - 56613888
r:
	bG = base.B2i32(t == o)
	if t == o {
		p = bG
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if cJ&1 == 0 {
		p = bG
		goto c
	}
	bH = 1
	m.StepsLeft = b - 1
	cK = Fn8555(m, o, bH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cL = Fn8555(m, t, bH)
	a = m.M
	b = m.StepsLeft
	p = base.B2i32(cK == cL)
c:
	if p == 0 {
		v = aE
		goto d
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aN = 0
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = cN - aO
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if aP < aN {
		goto ac
	}
	X = aP >> 5
ad:
	if bI < X {
		goto ae
	}
	Y = X
af:
	if Y <= 0 {
		u = aN
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aP&2 != 0 {
		goto ag
	}
	bJ = cP
ah:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	bL = base.I32_extend16_s(bK)
	if bL < 0 {
		goto ai
	}
	bM = bL >> 5
aj:
	q = aN
	aQ = bJ
	aR = aO << 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 65535
	if uint32(q+aO) < uint32(bM) {
		goto al
	}
	aa = bN
am:
	if uint32(q) < uint32(X) {
		goto an
	}
	ab = bN
ao:
	bP = 0
	if base.B2i32(cM == bP)|base.B2i32(aa == ab) == bP {
		goto ap
	}
	if aa != ab {
		u = q
		goto j
	}
aq:
	bR = 2
	bS = q + 1
	if Y != bS {
		q = bS
		aQ = aQ + bR
		aR = aR + bR
		goto ak
	}
	u = Y
j:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	bT = int32(*(*int16)(unsafe.Add(a, uint32(l0)+380)))
	if bT < 0 {
		goto ar
	}
	bU = bT >> 5
as:
	if u != bU {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cX + u
	v = aE
d:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cY == cZ {
		goto a
	}
	m.StepsLeft = b - 1
	c0 = Fn10323(m, ba, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c1 == c2 {
		goto a
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(c4)
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	bV = Fn10376(m, l0+68, l1, l2, base.I32_extend8_s(v))
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(c3)
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c6 != c5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aV
	aS = bV
p:
	m.StepsLeft = b
	return aS
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aV
	m.StepsLeft = b
	return 1
s:
	w = bZ
	goto t
u:
	x = aW
	goto v
w:
	aX = l0 + 10
	goto x
y:
	a0 = b1
	goto z
B:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aY&2 != 0 {
		goto au
	}
	a2 = b2
av:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2+ah))))
	z = b3
	goto C
au:
	a2 = y + 6
	goto av
D:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	A = b4
	goto E
F:
	a4 = 1
	m.StepsLeft = b - 1
	b5 = Fn8555(m, z, a4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b6 = Fn8555(m, A, a4)
	a = m.M
	b = m.StepsLeft
	if b5 == b6 {
		goto G
	}
	c = d
	goto e
H:
	ai = b8
	goto I
J:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(C)+4)))
	if aj < 0 {
		goto aw
	}
	ak = aj >> 5
ax:
	if uint32(ak) <= uint32(B) {
		D = 65535
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aj&2 != 0 {
		goto ay
	}
	al = cf
az:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(al+B<<1))))
	if e&64512 != 55296 {
		D = e
		goto k
	}
	am = B + 1
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cg <= am {
		D = e
		goto k
	}
	if am == ak {
		E = e
		goto l
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(al+am<<1))))
	if bb&64512 != 56320 {
		E = e
		goto l
	}
	E = e<<10 + bb - 56613888
l:
	if uint32(E) < 65536 {
		goto aA
	}
	bd = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bd + B
	v = 255
	goto d
k:
	if D&63488 == 55296 {
		goto aC
	}
	bc = D
aD:
	E = bc
	goto l
aw:
	ak = ce
	goto ax
ay:
	al = C + 6
	goto az
aC:
	bc = -1
	goto aD
aA:
	bd = 1
	goto aB
K:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(G)+4)))
	if an < 0 {
		goto aE
	}
	ao = an >> 5
aF:
	if uint32(ao) <= uint32(F) {
		H = 65535
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if an&2 != 0 {
		goto aG
	}
	ap = ck
aH:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(ap+F<<1))))
	if f&64512 != 55296 {
		H = f
		goto m
	}
	aq = F + 1
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cl <= aq {
		H = f
		goto m
	}
	if aq == ao {
		I = f
		goto n
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ap+aq<<1))))
	if be&64512 != 56320 {
		I = f
		goto n
	}
	I = f<<10 + be - 56613888
n:
	if uint32(I) < 65536 {
		goto aI
	}
	bg = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bg + F
	v = 1
	goto d
m:
	if H&63488 == 55296 {
		goto aK
	}
	bf = H
aL:
	I = bf
	goto n
aE:
	ao = cj
	goto aF
aG:
	ap = G + 6
	goto aH
aK:
	bf = -1
	goto aL
aI:
	bg = 1
	goto aJ
L:
	at = cm
	goto M
f:
	if L&63488 == 55296 {
		goto aM
	}
	bk = L
aN:
	i = bk
	goto g
N:
	av = cn
	goto O
P:
	aw = K + 6
	goto Q
aM:
	bk = -1
	goto aN
R:
	ay = l0 + 318
	goto S
T:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	az = 0
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = cu - aA
	cv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if aB < az {
		goto aO
	}
	O = aB >> 5
aP:
	if bo < O {
		goto aQ
	}
	P = O
aR:
	if P <= 0 {
		s = az
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aB&2 != 0 {
		goto aS
	}
	bp = cw
aT:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	br = base.I32_extend16_s(bq)
	if br < 0 {
		goto aU
	}
	bs = br >> 5
aV:
	k = az
	aC = bp
	aD = aA << 1
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 65535
	if uint32(k+aA) < uint32(bs) {
		goto aX
	}
	R = bt
aY:
	if uint32(k) < uint32(O) {
		goto aZ
	}
	S = bt
a0:
	bv = 0
	if base.B2i32(ct == bv)|base.B2i32(R == S) == bv {
		goto a1
	}
	if R != S {
		s = k
		goto o
	}
a2:
	bx = 2
	by = k + 1
	if P != by {
		k = by
		aC = aC + bx
		aD = aD + bx
		goto aW
	}
	s = P
o:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bz = int32(*(*int16)(unsafe.Add(a, uint32(l0)+316)))
	if bz < 0 {
		goto a3
	}
	bA = bz >> 5
a4:
	if s != bA {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cE + s
	v = 255
	goto d
aO:
	O = cv
	goto aP
aQ:
	P = bo
	goto aR
aS:
	bp = l0 + 318
	goto aT
aU:
	bs = cx
	goto aV
aX:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if bq&2 != 0 {
		goto a5
	}
	bu = cy
a6:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(bu+aD))))
	R = cz
	goto aY
a5:
	bu = Q + 6
	goto a6
aZ:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	S = cA
	goto a0
a1:
	bw = 1
	m.StepsLeft = b - 1
	cB = Fn8555(m, R, bw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cC = Fn8555(m, S, bw)
	a = m.M
	b = m.StepsLeft
	if cB == cC {
		goto a2
	}
	s = k
	goto o
a3:
	bA = cD
	goto a4
U:
	aH = cF
	goto V
h:
	if V&63488 == 55296 {
		goto a7
	}
	bE = V
a8:
	o = bE
	goto i
W:
	aJ = cG
	goto X
Y:
	aK = U + 6
	goto Z
a7:
	bE = -1
	goto a8
aa:
	aM = l0 + 382
	goto ab
ac:
	X = cO
	goto ad
ae:
	Y = bI
	goto af
ag:
	bJ = l0 + 382
	goto ah
ai:
	bM = cQ
	goto aj
al:
	cR = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if bK&2 != 0 {
		goto a9
	}
	bO = cR
ba:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(bO+aR))))
	aa = cS
	goto am
a9:
	bO = Z + 6
	goto ba
an:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	ab = cT
	goto ao
ap:
	bQ = 1
	m.StepsLeft = b - 1
	cU = Fn8555(m, aa, bQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cV = Fn8555(m, ab, bQ)
	a = m.M
	b = m.StepsLeft
	if cU == cV {
		goto aq
	}
	u = q
	goto j
ar:
	bU = cW
	goto as
at:
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = c7 | 8
	m.StepsLeft = b
	return bV
}
func Fn10509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bo, j, bp, bq, al, br, n, bs, v, am, bt, bu, d, O, P int32
	var an, Q, R, w, ao, S, bv, bw, T, bx, U, e, by, bz, f, bA int32
	var ap, bB, bC, bD, aq, ar, x, bE, as, V, at, y, au, bF, bG, av int32
	var bH, bI, g, bJ, aw, bK, bL, bM, ax, ay, z, bN, az, W, aA, A int32
	var aB, bO, bP, aC, B, bQ, aD, X, aE, C, aF, aG, bR, bS, aH, bT int32
	var aI, aJ, aK, aL, Y, bU, aM, h, bV, c, bW, aN, aO, aP, Z, aQ int32
	var aR, aS, aa, aT, ab, aU, ac, aV, aW, o, q, D, aX, aY, aZ, ad int32
	var a0, a1, ae, E, a2, af, F, G, ag, a3, a4, a5, a6, bX, bY, bZ int32
	var ah, b0, b1, ai, s, r, b2, p, b3, a7, b4, H, b5, b6, a8, a9 int32
	var i, ba, t, aj, I, bb, J, bc, K, bd, ak, b7, be, bf, L, N int32
	var k, bg, bh, bi, bj, bk, b8, bl, b9, ca, cb, bm, cc, bn, l int32
	_ = b7
	u = 0
	bo = m.G0
	j = bo - 224
	m.G0 = j
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u < bp {
		l = u
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[97]))
	if bq != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = 1
	br = m.G0
	n = br - 128
	m.G0 = n
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bs {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[98])) = v
	am = 0
	bt = 4
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bu <= am {
		goto v
	}
w:
	T = 0
l:
	bx = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(bx))) = T
	U = 0
	m.StepsLeft = b - 1
	e = Fn8848(m, U, U, 8448157, 2, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+124)) = 25904724
	by = 8445926
	bz = m.G0
	f = bz - 144
	m.G0 = f
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U < bA {
		goto h
	}
	ap = f + 32
	base.MemoryFill(m, ap, int32(0), int32(112))
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if bB != 0 {
		goto x
	}
	aq = e
y:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, aq, f+12, n+124, l1)
	a = m.M
	b = m.StepsLeft
z:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ar != 0 {
		goto A
	}
B:
	V = *(*int32)(unsafe.Add(a, uint32(f)+40))
	at = 0
	if base.B2i32(V == at)|base.B2i32(V == 25542640) == at {
		goto C
	}
D:
	y = *(*int32)(unsafe.Add(a, uint32(f)+48))
	au = 0
	if base.B2i32(y == 25542640)|base.B2i32(y == au)|base.B2i32(y == f+52) == au {
		goto E
	}
F:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if bF != 19700503 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+132))
	if bG != 19641227 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, f+32)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = f + 144
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25904652
	av = 0
	base.MemoryFill(m, n+12, av, int32(100))
	bH = 8637602
	bI = m.G0
	g = bI - 144
	m.G0 = g
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if av < bJ {
		goto i
	}
	aw = g + 32
	base.MemoryFill(m, aw, int32(0), int32(112))
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if bK != 0 {
		goto G
	}
	ax = e
H:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, ax, g+12, n+8, l1)
	a = m.M
	b = m.StepsLeft
I:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if ay != 0 {
		goto J
	}
K:
	W = *(*int32)(unsafe.Add(a, uint32(g)+40))
	aA = 0
	if base.B2i32(W == aA)|base.B2i32(W == 25542640) == aA {
		goto L
	}
M:
	A = *(*int32)(unsafe.Add(a, uint32(g)+48))
	aB = 0
	if base.B2i32(A == 25542640)|base.B2i32(A == aB)|base.B2i32(A == g+52) == aB {
		goto N
	}
O:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if bO != 19700503 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if bP != 19641227 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, g+32)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = g + 144
	*(*int32)(unsafe.Add(a, _consts[101])) = 6319
	*(*int32)(unsafe.Add(a, _consts[102])) = 1363
	if e == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC != 0 {
		goto P
	}
Q:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = 0
	if base.B2i32(X == aE)|base.B2i32(X == 25542640) == aE {
		goto R
	}
S:
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = 0
	if base.B2i32(C == 25542640)|base.B2i32(C == aF)|base.B2i32(C == e+20) == aF {
		goto T
	}
U:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aG
	bR = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(bR != 19700503) != 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if bS != 19641227 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = n + 128
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[103])) = aH
	if 0 < aH {
		l = u
		goto a
	}
V:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch bT {
	case 0:
		h = 8637602
		goto d
	case 1:
		goto W
	case 2:
		goto X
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
	m.G0 = j + 224
	m.StepsLeft = b
	return l
s:
	al = *(*int32)(unsafe.Add(a, _consts[103]))
	if al <= 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	l = u
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto u
v:
	m.StepsLeft = b - 1
	d = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1056964608
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = O
	P = O * 12
	if P == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Q = Fn1061(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q == 0 {
		goto aa
	}
	R = Q
ab:
	w = R
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 0
	ao = w + 12
	if uint32(ao) < uint32(P+R) {
		w = ao
		goto ac
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(O), float32(0.5)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S < bw {
		goto m
	}
	T = d
	goto l
Y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	T = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto w
aa:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto m
Z:
	an = 25542640
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	R = an
	goto ab
x:
	m.StepsLeft = b - 1
	bC = Fn8850(m, e, by, ap, l1)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bD {
		goto z
	}
	aq = bC
	goto y
A:
	x = ar
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)+64))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bE - 1
	as = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if as != 0 {
		x = as
		goto ad
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	m.StepsLeft = b - 1
	bL = Fn8850(m, e, bH, aw, l1)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bM {
		goto I
	}
	ax = bL
	goto H
J:
	z = ay
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)+64))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bN - 1
	az = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if az != 0 {
		z = az
		goto ae
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	B = aC
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+64))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bQ - 1
	aD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aD != 0 {
		B = aD
		goto af
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto U
d:
	m.StepsLeft = b - 1
	bV = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	if uint32(bV) <= 156 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	l = 0
	goto a
W:
	h = l0 + 19
	goto d
X:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if aJ != 0 {
		h = aJ
		goto d
	}
	aK = 8637602
	aL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aL != 0 {
		goto ah
	}
	Y = aK
ai:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bU == 64 {
		goto aj
	}
	aM = Y
ak:
	h = aM
	goto d
ah:
	Y = aL
	goto ai
aj:
	aM = aK
	goto ak
ag:
	c = j - -64
	if (h^c)&3 != 0 {
		goto al
	}
	if h&3 == 0 {
		o = h
		q = c
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aN)
	if aN == 0 {
		goto b
	}
	aO = 1
	aP = c + aO
	Z = h + aO
	if Z&3 == 0 {
		goto am
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aQ)
	if aQ == 0 {
		goto b
	}
	aR = 2
	aS = c + aR
	aa = h + aR
	if aa&3 == 0 {
		goto an
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	if aT == 0 {
		goto b
	}
	ab = 3
	aU = c + ab
	ac = h + ab
	if ac&ab == 0 {
		goto ao
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aV)
	if aV == 0 {
		goto b
	}
	aW = 4
	o = h + aW
	q = c + aW
e:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = -2139062144
	if (16843008-D|D)&aX != aX {
		af = o
		F = D
		G = q
		goto n
	}
	aY = o
	aZ = D
	ad = q
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ
	a0 = 4
	a1 = ad + a0
	ae = aY + a0
	E = *(*int32)(unsafe.Add(a, uint32(ae)))
	a2 = -2139062144
	if (16843008-E|E)&a2 == a2 {
		aY = ae
		aZ = E
		ad = a1
		goto ap
	}
	af = ae
	F = E
	G = a1
n:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(F)
	if F&255 == 0 {
		goto b
	}
	ag = af + 1
	a3 = G
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 1
	a5 = a3 + a4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a6)
	if a6 != 0 {
		ag = ag + a4
		a3 = a5
		goto aq
	}
b:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bX == 0 {
		goto ar
	}
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[98]))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.StepsLeft = b - 1
	ai = Fn8593(m, b1, c)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto as
	}
	s = j + 8
	r = 0
	b2 = m.G0
	p = b2 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(s))) = j + 17
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < b3 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25543276
	if c != 0 {
		i = c
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[91]))
	if a7 == 0 {
		goto at
	}
	H = a7
au:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	switch b5 {
	case 0:
		i = 8637602
		goto f
	case 1:
		goto av
	case 2:
		goto aw
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	af = h
	F = bW
	G = c
	goto n
am:
	o = Z
	q = aP
	goto e
an:
	o = aa
	q = aS
	goto e
ao:
	o = ac
	q = aU
	goto e
ar:
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	goto o
as:
	if ai <= 0 {
		l = ah
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, _consts[98]))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	bm = cb + ai*100
	cc = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if cc != -1 {
		goto ax
	}
	bn = 0
ay:
	l = bn
	goto a
az:
	k = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if k == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bg {
		goto g
	}
	if 157 < uint32(k) {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bh == c {
		goto p
	}
	if k == 0 {
		goto q
	}
	base.MemoryCopy(m, c, bh, k)
q:
	if uint32(k) <= 156 {
		goto aA
	}
	if k == 157 {
		goto aB
	}
	bj = 15
aC:
	bk = bj
aD:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
g:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if b8 == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bl == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
r:
	if k == 0 {
		l = ah
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b9 != 0 {
		goto o
	}
	l = ah
	goto a
j:
	m.G0 = p + 16
	goto az
f:
	m.StepsLeft = b - 1
	ba = Fn1022(m, i, 95)
	a = m.M
	b = m.StepsLeft
	t = ba - i
	if ba != 0 {
		goto aE
	}
	aj = 0
aF:
	if aj <= 0 {
		goto j
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((I-65)&255) < 26 {
		goto aG
	}
	bb = I
aH:
	if base.B2i32(I == 0)|base.B2i32(bb != 117) != 0 {
		L = t
		N = r
		goto k
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32((J-65)&255) < 26 {
		goto aI
	}
	bc = J
aJ:
	if base.B2i32(J == 0)|base.B2i32(bc != 110) != 0 {
		L = t
		N = r
		goto k
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if uint32((K-65)&255) < 26 {
		goto aK
	}
	bd = K
aL:
	if base.B2i32(K == 0)|base.B2i32(bd != 100) != 0 {
		L = t
		N = r
		goto k
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	b7 = base.B2i32(ak == 95)
	if ak == 95 {
		goto aM
	}
	be = t
aN:
	if ak == 95 {
		goto aO
	}
	bf = 0
aP:
	L = be
	N = bf
k:
	m.StepsLeft = b - 1
	Fn8467(m, p+4, i+N, L)
	a = m.M
	b = m.StepsLeft
	goto j
at:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	m.StepsLeft = b - 1
	b4 = Fn8475(m, p+12)
	a = m.M
	b = m.StepsLeft
	H = b4
	goto au
av:
	i = H + 19
	goto f
aw:
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if a8 != 0 {
		goto aQ
	}
	a9 = 8637602
aR:
	i = a9
	goto f
aQ:
	a9 = a8
	goto aR
aE:
	aj = t
	goto aF
aG:
	bb = I | 32
	goto aH
aI:
	bc = J | 32
	goto aJ
aK:
	bd = K | 32
	goto aL
aM:
	be = aj - 3
	goto aN
aO:
	bf = 3
	goto aP
p:
	if k < 0 {
		goto g
	}
	goto q
aA:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(bi)
	if bg == -124 {
		bk = bi
		goto aD
	}
	goto g
aB:
	bj = -124
	goto aC
ax:
	bn = bm
	goto ay
}
func Fn10629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aH, g, aI, aJ, o, Q, R, aK, G, S, H, aL, aM, d, T int32
	var aN, q, r, aO, h, aP, U, V, aQ, W, aR, x, X, Y, s, aS int32
	var Z, aT, aU, I, aa, aV, aW, y, J, ab, aX, aY, aZ, t, ac, a0 int32
	var a1, a2, ad, a3, ae, a4, af, a5, u, ag, k, e, f, ah, a6, l int32
	var a7, K, ai, aj, ak, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, c, p, i, bk, z, bl, bm, v, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, j, bw, al, A, bx, am, L, an, B, ao, ap, by, bz, aq int32
	var C, bA, ar, N, as, D, at, au, bB, bC, O, bD, bE, bF, av, bG int32
	var bH, bI, w, aw, E, bJ, bK, ax, bL, ay, bM, az, bN, bO, n, F int32
	var bP, aA, aB, bQ, bR, bS, aC, bT, bU, aD, aE, aF, bV, bW, bX int32
	var aG int64
	_, _ = a0, bV
	P = 0
	aH = m.G0
	g = aH - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if aI == P {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, _consts[113]))
	if aw <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bJ&4 == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ax = bK - 4
	bL = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bL - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	az = bM - 4
	if az == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
d:
	bN = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bN)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bO <= 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
r:
	m.G0 = g + 16
	m.StepsLeft = b
	return l2
o:
	*(*int32)(unsafe.Add(a, _consts[102])) = 1363
	aJ = 1
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(aJ)
	*(*int32)(unsafe.Add(a, _consts[107])) = 6399
	m.StepsLeft = b - 1
	o = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto s
	}
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aG
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(o))) = 25907660
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(R)
	*(*int32)(unsafe.Add(a, _consts[108])) = o
	aK = *(*int32)(unsafe.Add(a, _consts[109]))
	if aK != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
	S = 0
	m.StepsLeft = b - 1
	Fn10595(m, S, g+8)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, _consts[110])) = H
	if S < H {
		w = H
		goto c
	}
u:
	aL = *(*int32)(unsafe.Add(a, _consts[111]))
	aM = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	d = Fn1061(m, 124)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 32
	aN = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = 25906384
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 68
	r = g + 8
	aO = m.G0
	h = aO - 80
	m.G0 = h
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if q < aP {
		u = q
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if U == 0 {
		u = q
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+120))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if aQ <= V {
		u = q
		goto e
	}
	W = 2
	aR = *(*int32)(unsafe.Add(a, uint32(U+V<<(uint(W)%32))))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = x
	m.StepsLeft = b - 1
	X = Fn8848(m, x, x, 8575778, W, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Y = Fn8855(m, X, 8445920, X, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn8847(m, Y, aR, h+76, r)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if x < aS {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25837860
	if s == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if -1 <= y {
		goto y
	}
z:
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aZ)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
k:
	m.StepsLeft = b - 1
	a0 = Fn8750(m, d+4, h+12, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25837860
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if a1&4 == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ad = a2 - 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	af = a4 - 4
	if af == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
g:
	m.StepsLeft = b - 1
	Fn8838(m, Y)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = a5 + 1
	u = d + 4
e:
	m.G0 = h + 80
	if u != 0 {
		goto A
	}
B:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	m.StepsLeft = b - 1
	m.T0[bH].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = bI
c:
	*(*int32)(unsafe.Add(a, _consts[113])) = w
	goto j
s:
	Q = 7
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	w = Q
	goto c
t:
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	if G <= 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	w = G
	goto c
v:
	T = 7
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	w = T
	goto c
w:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	if Z&1 != 0 {
		goto C
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = base.I32_extend16_s(Z)
	if I < 0 {
		goto D
	}
	aa = I >> 5
E:
	if aa == 0 {
		goto g
	}
	aV = I & 30
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(aV)
	goto g
C:
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(aT)
	goto g
D:
	aa = aU
	goto E
x:
	aW = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aW)
	goto k
l:
	if t <= 1023 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = t
	ac = 65512
G:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = s
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t + 1
	goto k
y:
	if y == -1 {
		goto H
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(s+y<<1))))
	if aY == 0 {
		t = y
		goto l
	}
	goto z
H:
	J = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = J + 2
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(J+s))))
	if aX != 0 {
		J = ab
		goto I
	}
	t = (ab - 2) >> 1
	goto l
F:
	ac = t<<5 | 8
	goto G
A:
	ag = u
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	e = g + 12
	m.StepsLeft = b - 1
	f = Fn8848(m, k, k, 8575778, 2, e)
	a = m.M
	b = m.StepsLeft
	ah = 8445920
	a6 = m.G0
	l = a6 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah
	if e == k {
		c = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < a7 {
		c = k
		goto b
	}
	if f == 0 {
		goto K
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if base.B2i32(K&-268435456 != 536870912)&base.B2i32(K&-536870912 != 1073741824) == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	c = k
b:
	m.G0 = l + 16
	m.StepsLeft = b - 1
	p = Fn10597(m, c, ag, e)
	a = m.M
	b = m.StepsLeft
	i = 0
	bk = m.G0
	z = bk - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	if e == i {
		j = i
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < bl {
		j = i
		goto a
	}
	if c == 0 {
		goto M
	}
	if p < 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if bm <= p {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch int32(uint32(v) >> 28) {
	case 0, 6:
		goto N
	case 1, 7, 14:
		goto O
	case 2, 4, 5:
		goto P
	case 3:
		goto Q
	case 8, 9:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	j = i
a:
	m.G0 = z + 16
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if al != 0 {
		goto S
	}
T:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = 0
	if base.B2i32(L == an)|base.B2i32(L == 25542640) == an {
		goto U
	}
V:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = 0
	if base.B2i32(B == 25542640)|base.B2i32(B == ao)|base.B2i32(B == c+20) == ao {
		goto W
	}
X:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	by = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(by != 19700503) != 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bz != 19641227 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
h:
	if f == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq != 0 {
		goto Y
	}
Z:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = 0
	if base.B2i32(N == as)|base.B2i32(N == 25542640) == as {
		goto aa
	}
ab:
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	at = 0
	if base.B2i32(D == 25542640)|base.B2i32(D == at)|base.B2i32(D == f+20) == at {
		goto ac
	}
ad:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = au
	bB = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(f == 25542640)|base.B2i32(bB != 19700503) != 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if bC != 19641227 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
i:
	O = 0
	if base.B2i32(j == O)|base.B2i32(O < bw) == O {
		goto ae
	}
af:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+28))
	m.StepsLeft = b - 1
	av = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, d, g+8)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		ag = av
		goto J
	}
	goto B
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	c = k
	goto b
L:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = l + 8
	m.StepsLeft = b - 1
	ak = Fn8891(m, ai+20, K, l+4, aj)
	a = m.M
	b = m.StepsLeft
	if ak == -1 {
		goto ag
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bi = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	bj = Fn8846(m, ai, ak, bg, -1, bh, bi, 0, k, e)
	a = m.M
	b = m.StepsLeft
	c = bj
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	c = k
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if a8 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	a9 = Fn8856(m, f, aj, l+12, e)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ba {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	be = *(*int32)(unsafe.Add(a, uint32(f+16)))
	m.StepsLeft = b - 1
	bf = Fn8846(m, a9, bb, bc, -1, bd, be, 0, k, e)
	a = m.M
	b = m.StepsLeft
	c = bf
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	j = i
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	j = i
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	j = i
	goto a
Q:
	m.StepsLeft = b - 1
	bv = Fn8843(m, c, v, p, i, e)
	a = m.M
	b = m.StepsLeft
	j = bv
	goto a
R:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bt = Fn8894(m, bs+20, v, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bu = Fn8843(m, c, bt, p, i, e)
	a = m.M
	b = m.StepsLeft
	j = bu
	goto a
P:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bq = Fn8892(m, bp+20, v, p, z+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	br = Fn8843(m, c, bq, p, i, e)
	a = m.M
	b = m.StepsLeft
	j = br
	goto a
N:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bo = Fn8876(m, bn+20, v, i)
	a = m.M
	b = m.StepsLeft
	j = bo
	goto a
S:
	A = al
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)+64))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bx - 1
	am = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if am != 0 {
		A = am
		goto ah
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto X
Y:
	C = aq
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+64))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bA - 1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ar != 0 {
		C = ar
		goto ai
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	bD = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	Fn10688(m, bD, j, j, g+8)
	a = m.M
	b = m.StepsLeft
	goto af
aj:
	bS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aC&1 != 0 {
		goto ak
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aD = base.I32_extend16_s(aC)
	if aD < 0 {
		goto al
	}
	aE = aD >> 5
am:
	aF = aE
an:
	m.StepsLeft = b - 1
	bV = Fn8759(m, l2, 0, aF, bS, 0, -1)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	m.StepsLeft = b - 1
	m.T0[bX].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB + E
	goto r
p:
	m.StepsLeft = b - 1
	n = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto ao
	}
ap:
	F = *(*int32)(unsafe.Add(a, _consts[108]))
	bP = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bP != 0 {
		goto aq
	}
ar:
	aA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aA != 0 {
		goto as
	}
at:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	m.StepsLeft = b - 1
	m.T0[bR].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	goto q
ao:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 25906984
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn10689(m, F, g+8)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	Fn10690(m, F, aA, l0, E, E, n, g+8)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 0 < aB {
		goto aj
	}
	goto at
ak:
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bT)
	aF = 0
	goto an
al:
	aE = bU
	goto am
}
func Fn10690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, ag, ah, ai, aj, ak, al, am, k, l, an, v, ao, q, w int32
	var d, x, y, ap, z, e, aq, ar, r, A, as, B, at, C, D, au int32
	var E, F, s, G, H, I, n, J, av, K, L, N, O, f, P, aw int32
	var ax, g, t, Q, R, ay, S, u, T, U, V, W, X, o, Y, Z int32
	var aa, az, ab, aA, ac, h, aB, ad, aC, ae, aD, af, i, j int32
	_ = aw
	p = m.G0
	c = p + -64
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ag {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah != 0 {
		goto i
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if k < 0 {
		goto k
	}
	l = k >> 5
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if an != 0 {
		goto m
	}
	if uint32(l4) < uint32(l) {
		goto n
	}
	C = 65535
o:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	if D == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 65535
	s = au + E&F*12
	G = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	H = C & F
	if G == H {
		goto q
	}
	if uint32(H) < uint32(G) {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(s)+8)))
	if I != 0 {
		E = I
		goto p
	}
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l5)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, l4-l3, l1, l6)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < al {
		goto a
	}
	goto j
k:
	l = am
	goto l
b:
	m.StepsLeft = b - 1
	Fn10690(m, l0, i, l2, l3, l4+j, l5, l6)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	P = 0
	m.StepsLeft = b - 1
	aw = Fn8793(m, c)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if g < P {
		goto r
	}
	t = g >> 5
s:
	if 0 < t {
		goto t
	}
	h = l1
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if g&4 == 0 {
		i = h
		j = f
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = aB - 4
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aC - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		i = h
		j = f
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = aD - 4
	if af == 25542640 {
		i = h
		j = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	i = h
	j = f
	goto b
e:
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(L)
	f = N
	goto d
f:
	J = 2
	if 1114111 < uint32(n) {
		f = J
		goto d
	}
	av = int32(uint32(n)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(av)
	K = n&1023 | -9216
	L = 66
	N = J
	O = p + -56
	goto e
m:
	v = p + -58
	if uint32(l) <= uint32(l4) {
		e = 65535
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if k&2 != 0 {
		goto v
	}
	q = ao
w:
	w = q + l4<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if d&63488 != 55296 {
		e = d
		goto c
	}
	if d&1024 == 0 {
		goto x
	}
	if l4 <= 0 {
		e = d
		goto c
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(w-2))))
	if z&64512 == 55296 {
		goto y
	}
	e = d
c:
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	A = e
z:
	K = A
	L = 34
	N = 1
	O = v
	goto e
y:
	ar = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	r = d + z<<10 - 56613888
	if 65535 < uint32(r) {
		n = r
		goto f
	}
	A = r
	goto z
v:
	q = l2 + 6
	goto w
x:
	x = l4 + 1
	if l == x {
		e = d
		goto c
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(q+x<<1))))
	if y&64512 != 56320 {
		e = d
		goto c
	}
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	n = d<<10 + y - 56613888
	goto f
n:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if k&2 != 0 {
		goto A
	}
	B = as
B:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l4<<1+B))))
	C = at
	goto o
A:
	B = l2 + 6
	goto B
q:
	i = s
	j = 1
	goto b
r:
	t = ax
	goto s
t:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&2 != 0 {
		goto C
	}
	R = Q
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = l1
	u = P
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S)+6)))
	if T == 0 {
		goto g
	}
	U = 1
	V = u + U
	W = int32(*(*uint16)(unsafe.Add(a, uint32(R+u<<(uint(U)%32)))))
	X = T
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = ay + X&65535*12
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if W == Y {
		goto G
	}
	if uint32(W) < uint32(Y) {
		goto g
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	if Z != 0 {
		X = Z
		goto F
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if g&4 == 0 {
		goto a
	}
	aa = Q - 4
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = az - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = aA - 4
	if ac == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	R = v
	goto D
h:
	h = o
	goto u
G:
	if V != t {
		S = o
		u = V
		goto E
	}
	goto h
	goto h
}
func Fn10715(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bL, d, o, af, ag, bM, ah, bN, y, ai, i, bO, bP, aj, j, ak int32
	var z, bQ, bR, al, bS, am, A, bT, bU, an, bV, c, bW, f, bX, ao int32
	var q, B, O, k, ap, P, C, aq, ar, as, at, Q, bY, bZ, b0, au int32
	var av, aw, R, ax, e, ay, az, aA, aB, S, aC, aD, aE, aF, T, aG int32
	var aH, aI, aJ, aK, U, r, aL, D, b1, b2, aM, V, aN, s, l, E int32
	var aO, b3, aP, aQ, t, aR, aS, aT, p, W, X, Y, F, aU, b4, aV int32
	var b5, b6, b7, G, aW, aX, aY, g, u, aZ, b8, H, b9, ca, a0, cb int32
	var cc, cd, h, Z, I, a1, ce, cf, a2, cg, a3, ch, a4, ci, a5, a6 int32
	var J, a7, n, aa, a8, a9, ba, ab, cj, bb, K, ck, bc, bd, be, ac int32
	var bf, bg, bh, cl, bi, bj, bk, bl, bm, cm, bn, bo, L, v, ad, cn int32
	var bp, bq, co, br, N, bs, bt, ae, bu, bv, bw, bx, cp, by, cq, bz int32
	var bA, w, bB, x, cr, cs, bC, ct, bD, cu, bE, cv, cw, bF, cx, bG int32
	var cy, bH, cz, cA, bI, cB, bJ, cC, bK, cD int32
	_, _, _, _, _ = bN, bO, bS, bX, cp
	bL = m.G0
	d = bL - 160
	m.G0 = d
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(o) < 32 {
		goto f
	}
	if o&1 != 0 {
		goto u
	}
	af = o & 2
	ag = l0 + 6
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = o >> 5
	bN = base.B2i32(o < 0)
	if o < 0 {
		goto v
	}
	y = ah
w:
	ai = y & (y >> 31)
	i = y - ai
	bO = base.B2i32(i < 4)
	if i < 4 {
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af != 0 {
		goto x
	}
	aj = bP
y:
	j = ai<<1 + aj
	if j != 25907860 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25907860
f:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ce&4 == 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a2 = cf - 4
	cg = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cg - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a3 != 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = ch - 4
	if a4 == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
h:
	ci = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(ci)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
p:
	m.G0 = d + 160
	m.StepsLeft = b
	return l1
q:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if a5&1 != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = base.I32_extend16_s(a5)
	a7 = J >> 5
	if J < 0 {
		goto B
	}
	n = a7
C:
	aa = n & (n >> 31)
	a8 = n - aa
	if n < a8 {
		goto D
	}
	a9 = a8
E:
	ba = 0
	if ba <= n {
		goto F
	}
	ab = ba
G:
	if ab <= 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J&2 != 0 {
		goto H
	}
	bb = cj
I:
	K = ab<<1 - 2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(K+(aa<<1+bb)))))
	if ck != 47 {
		goto K
	}
	bd = 1
	be = (aa<<(uint(bd)%32) + K) >> (uint(bd) % 32)
	if be <= 0 {
		goto d
	}
	ac = be + 1
	if n <= ac {
		goto d
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if bf&1 != 0 {
		goto L
	}
	bi = bf
	bj = J
	bk = a6
	bl = a7
M:
	bm = 0
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = base.I32_extend16_s(bi)
	if bn < bm {
		goto N
	}
	bo = bn >> 5
O:
	if bj < 0 {
		goto P
	}
	L = bl
Q:
	if ac < L {
		goto R
	}
	v = L
S:
	ad = L - v
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if bp&2 != 0 {
		goto T
	}
	bq = cn
U:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	br = base.I32_extend16_s(bp)
	if br < 0 {
		goto V
	}
	N = br >> 5
W:
	if v < N {
		goto X
	}
	bs = N
Y:
	bt = 0
	if bt <= v {
		goto Z
	}
	ae = bt
aa:
	bu = N - ae
	if ad < bu {
		goto ab
	}
	bv = bu
ac:
	bw = 0
	if bw <= ad {
		goto ad
	}
	bx = bw
ae:
	m.StepsLeft = b - 1
	cp = Fn8759(m, l1, bm, bo, bq, ae, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 6225954
	by = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2097186
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = by
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bz < 0 {
		goto af
	}
	bA = bz >> 5
ag:
	w = d + 96
	bB = 1
	x = d + 32
	m.StepsLeft = b - 1
	Fn8777(m, l1, bA, w, bB, x, bB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x))) = 25837860
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cr&4 == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bC = cs - 4
	ct = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = ct - 1
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bD != 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bE = cu - 4
	if bE == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(w))) = 25837860
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cv&4 == 0 {
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bF = cw - 4
	cx = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = cx - 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bG != 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bH = cy - 4
	if bH == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
j:
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25907872
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25907860
	goto q
g:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af != 0 {
		goto ah
	}
	c = bV
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o < 0 {
		goto aj
	}
	f = ah
ak:
	bX = 25907888
	ao = 7
	if base.B2i32(c == 0)|base.B2i32(f < -1) != 0 {
		goto a
	}
	if f&ao < 0 {
		goto al
	}
	e = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	if base.B2i32(e&-2048 == 55296)|1 == 0 {
		goto am
	}
	t = 14
	if f < 0 {
		goto an
	}
	if f < ao {
		goto a
	}
	aX = f << 1
	if aX == 12 {
		goto a
	}
	aY = c + aX
	g = c
	u = c + t
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = g + 2
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if b8 != e {
		goto k
	}
	H = 2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(g+H))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(H)+uint32(_consts[114]))))
	if b9 != ca {
		goto k
	}
	a0 = H + 2
	if t != a0 {
		H = a0
		goto ap
	}
	if base.B2i32(e&64512 != 56320)|base.B2i32(c == g) == 0 {
		goto aq
	}
ar:
	if u == aY {
		h = g
		goto b
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(u-2))))
	if cc&-1024 != 55296 {
		h = g
		goto b
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if cd&64512 != 56320 {
		h = g
		goto b
	}
k:
	if aZ != aY-t+2 {
		g = aZ
		u = u + 2
		goto ao
	}
a:
	h = 0
b:
	I = h
r:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25907872
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25907860
	a1 = 0
	if base.B2i32(I == a1)|base.B2i32(I-c <= a1) != 0 {
		goto q
	}
	goto f
v:
	y = bM
	goto w
as:
	bS = base.B2i32(i < 8)
	if i < 8 {
		goto g
	}
	if j != 25907872 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25907872
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25907860
	goto f
x:
	aj = ag
	goto y
z:
	if i < 4 {
		goto av
	}
	ak = 4
aw:
	z = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(z+j))))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[115]))))
	if bQ != bR {
		goto as
	}
	al = z + 2
	if uint32(j+al) < uint32(j+ak<<1) {
		z = al
		goto ax
	}
	goto A
av:
	ak = i
	goto aw
at:
	if i < 8 {
		goto ay
	}
	am = 8
az:
	A = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(A+j))))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(A)+uint32(_consts[116]))))
	if bT != bU {
		goto g
	}
	an = A + 2
	if uint32(j+an) < uint32(j+am<<1) {
		A = an
		goto aA
	}
	goto au
ay:
	am = i
	goto az
ah:
	c = ag
	goto ai
aj:
	f = bW
	goto ak
l:
	I = Z
	goto r
al:
	q = int32(*(*uint16)(unsafe.Add(a, _consts[114])))
	if q == 0 {
		Z = c
		goto l
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	O = int32(*(*uint16)(unsafe.Add(a, _consts[117])))
	if O|base.B2i32(q&63488 == 55296) == 0 {
		goto aB
	}
	if B&65535 == 0 {
		goto a
	}
	k = c
	ap = B
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = k + 2
	if ap&65535 != q {
		goto m
	}
	if O != 0 {
		goto aD
	}
	Q = P
aE:
	if base.B2i32(q&64512 != 56320)|base.B2i32(c == k) == 0 {
		goto aF
	}
aG:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(Q-2))))
	if bZ&64512 != 55296 {
		h = k
		goto b
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if b0&64512 != 56320 {
		h = k
		goto b
	}
m:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if au != 0 {
		k = P
		ap = au
		goto aC
	}
	goto a
aH:
	av = c
	aw = B
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw&65535 == 0 {
		goto a
	}
	R = av + 2
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if ax != q {
		av = R
		aw = ax
		goto aI
	}
	h = R
	goto b
aB:
	if B&65535 != q {
		goto aH
	}
	Z = c
	goto l
aD:
	C = 2
	aq = O
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(k+C))))
	if ar == 0 {
		goto a
	}
	if ar != aq&65535 {
		goto m
	}
	as = C + 2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(C)+uint32(_consts[117]))))
	if at != 0 {
		C = as
		aq = at
		goto aJ
	}
	Q = k + as
	goto aE
aF:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(k-2))))
	if bY&64512 == 55296 {
		goto m
	}
	goto aG
am:
	if f < 0 {
		goto aK
	}
	if f == 0 {
		goto a
	}
	E = c
	aO = f << 1
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if e == b3 {
		Z = E
		goto l
	}
	aP = 2
	aQ = aO - aP
	if aQ != 0 {
		E = E + aP
		aO = aQ
		goto aL
	}
	goto a
aK:
	if e&63488 != 55296 {
		goto aM
	}
	aD = 0
	if c == aD {
		l = aD
		goto c
	}
	aE = 0
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aF == aE {
		l = aE
		goto c
	}
	T = c + 2
	if aF == e {
		goto aN
	}
	aI = 0
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aJ == aI {
		l = aI
		goto c
	}
	aK = aJ
	U = e & 56320
aO:
	r = c
	aL = aK
	D = T
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL != e {
		goto s
	}
	if U == 55296 {
		goto aQ
	}
	if U != 56320 {
		l = D
		goto c
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if b1&64512 == 55296 {
		goto s
	}
	l = D
c:
	I = l
	goto r
e:
	l = s
	goto c
aM:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ay == e {
		s = c
		goto e
	}
	az = c
	aA = ay
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 0
	if aA == aB {
		l = aB
		goto c
	}
	S = az + 2
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if aC != e {
		az = S
		aA = aC
		goto aR
	}
	s = S
	goto e
aN:
	aG = 55296
	if e&56320 != aG {
		s = c
		goto e
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if aH&64512 == 56320 {
		aK = aH
		U = aG
		goto aO
	}
	s = c
	goto e
aS:
	l = 0
	goto c
t:
	aN = 2
	if V != 0 {
		r = r + aN
		aL = V
		D = D + aN
		goto aP
	}
	goto aS
aQ:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(r+4))))
	if aM&64512 == 56320 {
		V = aM
		goto t
	}
	s = r + 2
	goto e
s:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(r+4))))
	V = b2
	goto t
an:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aR == 0 {
		goto a
	}
	aS = c + t
	aT = aR
	p = c
	W = c + 2
	X = aS
	Y = aS - 2
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT&65535 != e {
		goto n
	}
	F = 2
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(p+F))))
	if aU == 0 {
		goto a
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[114]))))
	if aU != b4 {
		goto n
	}
	aV = F + 2
	if t != aV {
		F = aV
		goto aU
	}
	if base.B2i32(c == p)|base.B2i32(e&64512 != 56320) == 0 {
		goto aV
	}
aW:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if b6&64512 != 55296 {
		h = p
		goto b
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if b7&64512 != 56320 {
		h = p
		goto b
	}
n:
	G = 2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if aW != 0 {
		aT = aW
		p = p + G
		W = W + G
		X = X + G
		Y = Y + G
		goto aT
	}
	goto a
aV:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(p-2))))
	if b5&64512 == 55296 {
		goto n
	}
	goto aW
aq:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(g-2))))
	if cb&64512 == 55296 {
		goto k
	}
	goto ar
d:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cz&4 == 0 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bI = cA - 4
	cB = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = cB - 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	if bJ != 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bK = cC - 4
	if bK == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
o:
	cD = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(cD)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto p
B:
	n = a6
	goto C
D:
	a9 = n
	goto E
F:
	ab = a9
	goto G
H:
	bb = l0 + 6
	goto I
K:
	bc = K - 2
	if bc != -2 {
		K = bc
		goto J
	}
	goto d
L:
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(bg)
	bh = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bi = bg
	bj = bh
	bk = cl
	bl = bh >> 5
	goto M
N:
	bo = cm
	goto O
P:
	L = bk
	goto Q
R:
	v = ac
	goto S
T:
	bq = l0 + 6
	goto U
V:
	N = co
	goto W
X:
	bs = v
	goto Y
Z:
	ae = bs
	goto aa
ab:
	bv = ad
	goto ac
ad:
	bx = bv
	goto ae
af:
	bA = cq
	goto ag
}
func Fn10792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, f, K, L, N, O, k, o, P, p, Q, aK, R, S, T, c int32
	var g, h, U, aL, V, t, u, aM, aN, v, aO, W, X, w, aP, x int32
	var y, z, Y, A, B, aQ, Z, aR, aa, aS, ab, aT, ac, ad, ae, af int32
	var aU, aV, i, C, D, ag, d, ah, l, E, q, r, aW, ai, aX, aj int32
	var aY, ak, aZ, al, am, an, a0, a1, ao, a2, ap, a3, aq, a4, a5, ar int32
	var a6, as, a7, at, F, au, a8, n, av, aw, ax, G, ay, e, az, H int32
	var I, a9, aA, ba, aB, bb, aC, bc, bd, aD, be, aE, bf, aF, J, aG int32
	var bg, s, aH, aI, j int32
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	if l2 != 0 {
		goto o
	}
	K = 1
p:
	L = 0
	if base.B2i32(K == L)|base.B2i32(l2 < L) != 0 {
		goto q
	}
	if uint32(l2) < 5 {
		i = l3
		goto i
	}
	N = l2 << 6
	if 67108863 < uint32(l2) {
		goto r
	}
	O = N | 4
s:
	m.StepsLeft = b - 1
	k = Fn1061(m, O)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto t
	}
	w = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w < aP {
		j = w
		goto a
	}
	x = w
u:
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if y == 0 {
		goto j
	}
	z = y - 4
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y != 0 {
		goto v
	}
w:
	if z == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = x
	if x != 0 {
		goto k
	}
	ae = 7
x:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ae
	j = 0
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
i:
	if l1 != 0 {
		goto y
	}
	if l2 == 0 {
		j = i
		goto a
	}
	G = l0
	ay = l2
	e = i
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = az
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if H&16 == 0 {
		goto A
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	aI = ay - 1
	if aI != 0 {
		G = G + 4
		ay = aI
		e = e - -64
		goto z
	}
	j = i
	goto a
k:
	af = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l5)))
	if af < aU {
		j = af
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = aV
	goto i
o:
	K = l0
	goto p
q:
	ae = 1
	goto x
r:
	O = -1
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(k))) = l2
	o = k + 4
	P = l2 & 7
	if P != 0 {
		goto B
	}
	T = o
C:
	if 7 <= uint32((l2-1)&67108863) {
		goto D
	}
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aL <= 0 {
		x = o
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto k
B:
	p = o
	Q = P
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 25837860
	aK = 2
	*(*uint16)(unsafe.Add(a, uint32(p+4))) = uint16(aK)
	R = p - -64
	S = Q - 1
	if S != 0 {
		p = R
		Q = S
		goto H
	}
	T = R
	goto C
D:
	c = T
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 25837860
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c+448))) = g
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = g
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = g
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = g
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = g
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = g
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = g
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(h)
	U = c + 512
	if U != o+N {
		c = U
		goto I
	}
	goto E
F:
	t = V << 6
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = t + k
	*(*int32)(unsafe.Add(a, uint32(u-60))) = 25837860
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u-56))))
	if aM&4 == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u-44)))
	v = aN - 4
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	W = aO - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
m:
	X = t + -64
	if X != 0 {
		t = X
		goto J
	}
	goto G
v:
	A = Y << 6
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A + y
	*(*int32)(unsafe.Add(a, uint32(B+-64))) = 25837860
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B-60))))
	if aQ&4 == 0 {
		goto b
	}
	Z = B - 48
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aR - 4
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aS - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	ac = aT - 4
	if ac == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
b:
	ad = A + -64
	if ad != 0 {
		A = ad
		goto K
	}
	goto w
y:
	if l2 == 0 {
		j = i
		goto a
	}
	C = l0
	D = l1
	ag = l2
	d = i
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	E = int32(uint32(l) >> 31)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if q&16 == 0 {
		goto M
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ah
	aw = 4
	ax = ag - 1
	if ax != 0 {
		C = C + aw
		D = D + aw
		ag = ax
		d = d - -64
		goto L
	}
	j = i
	goto a
M:
	r = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if r == 0 {
		goto N
	}
	al = -1
	am = base.B2i32(l == al)
	an = 0
	if am&base.B2i32(E == an)|base.B2i32(l < al) == an {
		goto O
	}
P:
	if q&4 == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = a1 - 4
	a2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = a3 - 4
	if aq == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
d:
	a4 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a4)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto c
N:
	if q&4 == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = aW - 4
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = aX - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = aY - 4
	if ak == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
e:
	aZ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aZ)
	goto c
n:
	if q&4 == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = a5 - 4
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = a7 - 4
	if at == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
f:
	if l == -1 {
		goto Q
	}
	n = l
R:
	if n <= 1023 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	av = 65512
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + base.B2i32(E != 0)
	goto c
O:
	if am|base.B2i32(E == 0) != 0 {
		goto n
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(r+l<<1))))
	if a0 == 0 {
		goto n
	}
	goto P
Q:
	F = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = F + 2
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(r+F))))
	if a8 != 0 {
		F = au
		goto U
	}
	n = (au - 2) >> 1
	goto R
S:
	av = n<<5 | 8
	goto T
A:
	I = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if I == 0 {
		goto V
	}
	if H&4 == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = bd - 4
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = be - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = bf - 4
	if aF == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
g:
	J = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = J + 2
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(I+J))))
	if bg != 0 {
		J = aG
		goto W
	}
	s = (aG - 2) >> 1
	if s <= 1023 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	aH = 65512
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s + 1
	goto l
V:
	if H&4 == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = a9 - 4
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = ba - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = bb - 4
	if aC == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
h:
	bc = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bc)
	goto l
X:
	aH = s<<5 | 8
	goto Y
}
func Fn10992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	b := m.M
	var k, af, j, g, c, ag, d, n, ah, h, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, f, l, G, ai int32
	var i, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, a int32
	k = 0
	if l1 < k {
		goto d
	}
	j = l1
e:
	if j <= 0 {
		a = k
		goto a
	}
	g = l0
	c = k
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ag == 45 {
		goto f
	}
	if c != 0 {
		goto g
	}
	f = g
h:
	l = g + 1
	if l-l0 < j {
		g = l
		c = f
		goto c
	}
	G = l - f
	if G < 0 {
		goto i
	}
	i = G
j:
	if uint32(l2) < uint32(i-l3) {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	I = 255
	J = base.B2i32(uint32((H-48)&I) < 10) | base.B2i32(uint32((H&223-65)&I) < 26)
	if base.B2i32(J == 0)|base.B2i32(i == 1) != 0 {
		a = J
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	L = 255
	N = base.B2i32(uint32((K-48)&L) < 10) | base.B2i32(uint32((K&223-65)&L) < 26)
	if base.B2i32(N == 0)|base.B2i32(i == 2) != 0 {
		a = N
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(f)+2)))
	P = 255
	Q = base.B2i32(uint32((O-48)&P) < 10) | base.B2i32(uint32((O&223-65)&P) < 26)
	if base.B2i32(Q == 0)|base.B2i32(i == 3) != 0 {
		a = Q
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(f)+3)))
	S = 255
	T = base.B2i32(uint32((R-48)&S) < 10) | base.B2i32(uint32((R&223-65)&S) < 26)
	if base.B2i32(T == 0)|base.B2i32(i == 4) != 0 {
		a = T
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	V = 255
	W = base.B2i32(uint32((U-48)&V) < 10) | base.B2i32(uint32((U&223-65)&V) < 26)
	if base.B2i32(W == 0)|base.B2i32(i == 5) != 0 {
		a = W
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(f)+5)))
	Y = 255
	Z = base.B2i32(uint32((X-48)&Y) < 10) | base.B2i32(uint32((X&223-65)&Y) < 26)
	if base.B2i32(Z == 0)|base.B2i32(i == 6) != 0 {
		a = Z
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(f)+6)))
	ab = 255
	ac = base.B2i32(uint32((aa-48)&ab) < 10) | base.B2i32(uint32((aa&223-65)&ab) < 26)
	if base.B2i32(ac == 0)|base.B2i32(i == 7) != 0 {
		a = ac
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(f)+7)))
	ae = 255
	a = base.B2i32(uint32((ad-48)&ae) < 10) | base.B2i32(uint32((ad&223-65)&ae) < 26)
a:
	m.StepsLeft = e
	return a
d:
	m.StepsLeft = e - 1
	af = Fn1018(m, l0)
	b = m.M
	e = m.StepsLeft
	j = af
	goto e
f:
	d = 0
	if c == d {
		a = d
		goto a
	}
	n = g - c
	if n < 0 {
		goto l
	}
	h = n
m:
	if uint32(l2) < uint32(h-l3) {
		a = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	p = 255
	if base.B2i32(10 <= uint32((o-48)&p))&base.B2i32(25 < uint32((o&-33-65)&p)) != 0 {
		a = d
		goto a
	}
	if h == 1 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	r = 255
	if base.B2i32(10 <= uint32((q-48)&r))&base.B2i32(25 < uint32((q&-33-65)&r)) != 0 {
		a = d
		goto a
	}
	if h == 2 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	t = 255
	if base.B2i32(10 <= uint32((s-48)&t))&base.B2i32(25 < uint32((s&-33-65)&t)) != 0 {
		a = d
		goto a
	}
	if h == 3 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	v = 255
	if base.B2i32(10 <= uint32((u-48)&v))&base.B2i32(25 < uint32((u&-33-65)&v)) != 0 {
		a = d
		goto a
	}
	if h == 4 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	x = 255
	if base.B2i32(10 <= uint32((w-48)&x))&base.B2i32(25 < uint32((w&-33-65)&x)) != 0 {
		a = d
		goto a
	}
	if h == 5 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+5)))
	z = 255
	if base.B2i32(10 <= uint32((y-48)&z))&base.B2i32(25 < uint32((y&-33-65)&z)) != 0 {
		a = d
		goto a
	}
	if h == 6 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	B = 255
	if base.B2i32(10 <= uint32((A-48)&B))&base.B2i32(25 < uint32((A&-33-65)&B)) != 0 {
		a = d
		goto a
	}
	if h == 7 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	D = 255
	if base.B2i32(9 < uint32((C-48)&D))&base.B2i32(25 < uint32((C&223-65)&D)) != 0 {
		a = d
		goto a
	}
	E = g + 1
	if E-l0 < j {
		g = E
		c = d
		goto c
	}
	a = d
	goto a
l:
	m.StepsLeft = e - 1
	ah = Fn1018(m, c)
	b = m.M
	e = m.StepsLeft
	h = ah
	goto m
b:
	F = g + 1
	if F-l0 < j {
		g = F
		c = d
		goto c
	}
	a = d
	goto a
g:
	f = c
	goto h
i:
	m.StepsLeft = e - 1
	ai = Fn1018(m, f)
	b = m.M
	e = m.StepsLeft
	i = ai
	goto j
k:
	m.StepsLeft = e
	return 0
}
