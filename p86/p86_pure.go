//go:build !arm64 && !amd64

package p86

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p85"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn87(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bI, c, aw, bJ, P, bK, ax, bL, ay, Q, bM, bN, az, h, R int32
	var aA, aB, S, bO, q, T, aC, aD, bP, U, bQ, aE, bR, V, bS, aF int32
	var aG, bT, D, W, bU, bV, r, v, bW, aH, w, s, aI, X, aJ, bX int32
	var aK, aL, aM, aN, k, t, x, aO, Y, aP, aQ, aR, aS, Z, aT, aU int32
	var E, y, aV, aW, i, aX, aY, aZ, aa, bY, d, a0, bZ, F, ab, ac int32
	var b0, z, b1, G, b2, l, n, b3, ad, ae, b4, b5, b6, e, af, ag int32
	var b7, H, b8, a1, b9, a2, ca, I, cb, a3, cc, a4, a5, cd, g, ce int32
	var a6, cf, f, cg, ah, A, ch, ci, cj, a7, a8, a9, J, ba, ai, bb int32
	var bc, bd, aj, ak, ck, be, cl, cm, cn, co, al, cp, B, cq, K, cr int32
	var o, p, cs, am, an, ct, cu, cv, bf, cw, cx, bg, ao, bh, cy, ap int32
	var aq, bi, u, bj, j, bk, bl, bm, ar, cz, bn, cA, cB, bo, cC, bp int32
	var as, cD, L, cE, N, cF, bq, cG, br, bs, cH, bt, cI, bu, at, cJ int32
	var bv, bw, cK, cL, bx, cM, cN, by, bz, cO, cP, bA, cQ, O, bB, bC int32
	var bD, cR, cS, cT, cU, bE, cV, cW, au, bF, cX, cY, cZ, bG, c0, c1 int32
	var c2, c3 int32
	var av, bH, c4 int64
	_, _, _, _, _ = b1, b8, cb, cq, cF
	C = 0
	bI = m.G0
	c = bI - 160
	m.G0 = c
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = l0 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 148
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bJ
	av = *(*int64)(unsafe.Add(a, uint32(aw+48)))
	P = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = av
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bK
	if av&-4294967296 != -489626271744 {
		goto k
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+124)) = uint32(av)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = l0 + 24
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bM
	bN = m.G0
	az = 16
	h = bN - az
	m.G0 = h
	R = *(*int32)(unsafe.Add(a, uint32(c+124)))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if aA&az == 0 {
		goto l
	}
	q = R
	T = aA
m:
	aC = q + 8
	aD = T & 64
	if T&1024 != 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aD != 0 {
		goto o
	}
	V = bR
p:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = V
	bS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V + bS<<1
	aF = h + 12
	m.StepsLeft = b - 1
	Fn6418(m, aF, l0, h+4)
	a = m.M
	b = m.StepsLeft
	aG = aF
q:
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	D = bT
r:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = D
	if D == 0 {
		au = C
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bU&16 == 0 {
		goto s
	}
	r = W
t:
	if r == 0 {
		au = C
		goto a
	}
	v = c + 100
	bW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if aH&64 != 0 {
		goto u
	}
	w = bW
v:
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aH&1024 != 0 {
		goto w
	}
	aM = 0
	if s == aM {
		i = aM
		goto d
	}
	aN = w + s<<1
	k = w
	t = s
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if uint32(x) < 128 {
		E = k
		y = t
		goto b
	}
	if x&63488 != 55296 {
		goto y
	}
	aO = 56320
	if x&aO != aO {
		goto z
	}
A:
	E = k
	y = t + 2
b:
	aV = E + 2
	if uint32(aV) < uint32(aN) {
		k = aV
		t = y
		goto x
	}
	aW = y
B:
	i = aW
d:
	if uint32(i) < 2147483639 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	m.G0 = c + 160
	m.StepsLeft = b
	return bG
k:
	ax = 0
	bL = m.G0
	ay = 16
	Q = bL - ay
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8397321, 1, ax)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + ay
	bG = C
	goto e
l:
	aB = 0
	m.StepsLeft = b - 1
	S = Fn5955(m, R, l0)
	a = m.M
	b = m.StepsLeft
	if S == aB {
		D = aB
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(S)))
	q = S
	T = bO
	goto m
n:
	bP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aD != 0 {
		goto D
	}
	U = bP
E:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = U
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U + bQ
	aE = h + 12
	m.StepsLeft = b - 1
	Fn6424(m, aE, l0, h+4)
	a = m.M
	b = m.StepsLeft
	aG = aE
	goto q
D:
	U = aC
	goto E
o:
	V = aC
	goto p
a:
	bF = c + 112
	cX = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(c)+116))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	bG = au
	goto e
s:
	m.StepsLeft = b - 1
	bV = Fn5955(m, W, l0)
	a = m.M
	b = m.StepsLeft
	r = bV
	goto t
u:
	w = r + 8
	goto v
w:
	aI = 0
	if s == aI {
		i = aI
		goto d
	}
	X = w
	aJ = s
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aK = aJ + int32(uint32(bX)>>7)
	aL = X + 1
	if uint32(aL) < uint32(w+s) {
		X = aL
		aJ = aK
		goto F
	}
	aW = aK
	goto B
G:
	E = k
	y = t + 2
	goto b
f:
	Z = int32(uint32(aS) >> 11)
	aT = aR
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = aT + 1
	if Z != 0 {
		Z = int32(uint32(Z) >> 5)
		aT = aU
		goto H
	}
	E = aQ
	y = aU
	goto b
y:
	aQ = k
	aR = t
	aS = x
	goto f
I:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if aP&64512 != 56320 {
		goto G
	}
	aQ = Y
	aR = t - 1
	aS = x<<10 + aP - 56613888
	goto f
z:
	Y = k + 2
	if Y != aN {
		goto I
	}
	goto A
J:
	d = c + 88
	a0 = 8539854
	m.StepsLeft = b - 1
	bZ = Fn1018(m, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, d, a0, bZ)
	a = m.M
	b = m.StepsLeft
	F = C
	ab = l2 + 16
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 == F {
		goto L
	}
	if F != 0 {
		goto M
	}
N:
	m.StepsLeft = b - 1
	Fn90(m, l0, ab, d)
	a = m.M
	b = m.StepsLeft
	F = F + 1
	ab = ab + 8
	goto K
C:
	if uint32(i) <= 10 {
		goto O
	}
	aX = 2147483640
	aY = i & aX
	m.StepsLeft = b - 1
	aZ = Fn909(m, aY+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aY - aX
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	aa = aZ
P:
	if i != 0 {
		goto Q
	}
R:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+i))) = uint8(bY)
	goto J
O:
	*(*uint8)(unsafe.Add(a, uint32(v)+11)) = uint8(i)
	aa = v
	goto P
Q:
	base.MemoryCopy(m, aa, D, i)
	goto R
g:
	cQ = m.G0
	O = cQ - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = e
	bB = O + 12
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD != 0 {
		goto S
	}
T:
	m.G0 = O + 16
	cT = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if cT < 0 {
		goto U
	}
V:
	bE = c + 100
	cV = int32(*(*int8)(unsafe.Add(a, uint32(bE)+11)))
	if cV < 0 {
		goto W
	}
X:
	au = bA
	goto a
h:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	u = c - -64
	bj = 1
	j = g - bj
	if uint32(j) < 2147483639 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if g != 0 {
		aq = a6
		goto h
	}
	bf = 0
	cw = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(c)+111)))
	if cx < bf {
		goto aa
	}
	bg = c + 100
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bg
	ao = 16
	bh = c + ao
	cy = m.G0
	ap = cy - ao
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bh
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8452332, 3, bh)
	a = m.M
	b = m.StepsLeft
	m.G0 = ap + ao
	bA = bf
	goto g
L:
	ac = 8539784
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	b1 = base.B2i32(z < 0)
	if z < 0 {
		goto ac
	}
	G = 10
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z < 0 {
		goto ae
	}
	l = z
af:
	m.StepsLeft = b - 1
	n = Fn1018(m, ac)
	a = m.M
	b = m.StepsLeft
	if uint32(G-l) < uint32(n) {
		goto ag
	}
	if n != 0 {
		goto ah
	}
i:
	e = c + 76
	af = 4096
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	ag = Fn10869(m, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + ag
	m.StepsLeft = b - 1
	Fn157(m, e, af)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	H = int32(*(*int8)(unsafe.Add(a, uint32(c)+111)))
	b8 = base.B2i32(H < 0)
	if H < 0 {
		goto ai
	}
	a1 = c + 100
aj:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if H < 0 {
		goto ak
	}
	a2 = H
al:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	cb = base.B2i32(I < 0)
	if I < 0 {
		goto am
	}
	a3 = d
an:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I < 0 {
		goto ao
	}
	a4 = I
ap:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	g = m.Env.Go_host_call(m, a1, a2, a3, a4, int64(0), a5, cd-a5)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(g) <= uint32(ce-a6) {
		goto Z
	}
	cf = m.G0
	f = cf - 16
	m.G0 = f
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	A = cg - ah
	if uint32(A) < uint32(g) {
		goto aq
	}
	if uint32(A) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g + ah
c:
	m.G0 = f + 16
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	m.Env.Go_host_result(m, cn)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = co
	goto h
ac:
	G = b0&2147483647 - 1
	goto ad
ae:
	l = b2
	goto af
ag:
	m.StepsLeft = b - 1
	Fn613(m, d, G, n+l-G, l, l, n, ac)
	a = m.M
	b = m.StepsLeft
	goto i
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if z < 0 {
		goto ar
	}
	ad = d
as:
	if n != 0 {
		goto at
	}
au:
	ae = n + l
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if b4 < 0 {
		goto av
	}
	b5 = ae & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(b5)
aw:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+ad))) = uint8(b6)
	goto i
ar:
	ad = b3
	goto as
at:
	base.MemoryCopy(m, ad+l, ac, n)
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	goto aw
ai:
	a1 = b7
	goto aj
ak:
	a2 = b9
	goto al
am:
	a3 = ca
	goto an
ao:
	a4 = cc
	goto ap
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(g) <= uint32(ch-ah) {
		goto ax
	}
	if g < 0 {
		goto ay
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = ci - cj
	a8 = a7 << 1
	if uint32(g) < uint32(a8) {
		goto az
	}
	a9 = g
aA:
	if 1073741823 <= uint32(a7) {
		goto aB
	}
	J = a9
aC:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(f))) = bH
	if J != 0 {
		goto aD
	}
	ai = 0
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J + ai
	bb = A + ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bb
	bc = g - A
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = bc
	ak = bd
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bc + bd
	m.StepsLeft = b - 1
	Fn158(m, e, f)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1062(m, cm)
	a = m.M
	b = m.StepsLeft
	goto c
ax:
	m.StepsLeft = b - 1
	Fn157(m, e, g-A)
	a = m.M
	b = m.StepsLeft
	goto c
ay:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
az:
	a9 = a8
	goto aA
aB:
	J = 2147483647
	goto aC
aD:
	m.StepsLeft = b - 1
	ba = Fn10869(m, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	ai = ba
	goto aE
aG:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(ck)
	be = 1
	aj = aj - be
	ak = ak + be
	goto aF
M:
	al = 8582551
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	cq = base.B2i32(B < 0)
	if B < 0 {
		goto aH
	}
	K = 10
aI:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B < 0 {
		goto aJ
	}
	o = B
aK:
	m.StepsLeft = b - 1
	p = Fn1018(m, al)
	a = m.M
	b = m.StepsLeft
	if uint32(K-o) < uint32(p) {
		goto aL
	}
	if p != 0 {
		goto aM
	}
j:
	goto N
aH:
	K = cp&2147483647 - 1
	goto aI
aJ:
	o = cr
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn613(m, d, K, p+o-K, o, o, p, al)
	a = m.M
	b = m.StepsLeft
	goto j
aM:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if B < 0 {
		goto aN
	}
	am = d
aO:
	if p != 0 {
		goto aP
	}
aQ:
	an = p + o
	ct = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if ct < 0 {
		goto aR
	}
	cu = an & 127
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(cu)
aS:
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(an+am))) = uint8(cv)
	goto j
aN:
	am = cs
	goto aO
aP:
	base.MemoryCopy(m, am+o, al, p)
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	goto aS
aa:
	bg = cw
	goto ab
aT:
	if bi == 69 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -523986010112
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cD
	L = 0
	cE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	N = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	cF = base.B2i32(N < L)
	if N < L {
		goto aV
	}
	bq = c - -64
aW:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if N < L {
		goto aX
	}
	br = N
aY:
	bs = c + 56
	m.StepsLeft = b - 1
	cH = Fn91(m, l0, bq, br, bs)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cJ
	bv = c + 40
	m.StepsLeft = b - 1
	Fn92(m, l0, bs, bv)
	a = m.M
	b = m.StepsLeft
	bw = base.B2i32(bi != 84)
	if bw == 0 {
		goto a0
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l2))) = c4
a1:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	bx = bw
a2:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	by = bx
a3:
	bz = c - -64
	cO = int32(*(*int8)(unsafe.Add(a, uint32(bz)+11)))
	if cO < 0 {
		goto a4
	}
a5:
	bA = by
	goto g
Y:
	if uint32(j) <= 10 {
		goto a6
	}
	bk = 2147483640
	bl = j & bk
	m.StepsLeft = b - 1
	bm = Fn909(m, bl+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bl - bk
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	ar = bm
a7:
	if j != 0 {
		goto a8
	}
a9:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+j))) = uint8(cz)
	goto aT
a6:
	*(*uint8)(unsafe.Add(a, uint32(u)+11)) = uint8(j)
	ar = u
	goto a7
a8:
	base.MemoryCopy(m, ar, aq+bj, j)
	goto a9
aU:
	bn = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if cB < bn {
		goto ba
	}
	bo = u
bb:
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	cC = m.G0
	bp = 16
	as = cC - bp
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = c
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8452465, 3, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + bp
	by = bn
	goto a3
ba:
	bo = cA
	goto bb
aV:
	bq = cE
	goto aW
aX:
	br = cG
	goto aY
aZ:
	bt = 0
	cI = m.G0
	bu = 16
	at = cI - bu
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bt
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8415134, 1, bt)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + bu
	bx = L
	goto a2
a0:
	m.StepsLeft = b - 1
	Fn6748(m, l0, bv, 1)
	a = m.M
	b = m.StepsLeft
	goto a1
a4:
	cP = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	goto a5
S:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bD
	cR = *(*int32)(unsafe.Add(a, uint32(bB)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	cW = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.StepsLeft = b - 1
	Fn1062(m, cW)
	a = m.M
	b = m.StepsLeft
	goto X
}
func Fn743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, c, D, ay, az, aA, E, aB, F, d, G, aC, aD, aE, H, aF int32
	var I, h, aG, aH, J, aI, aJ, aK, K, L, e, u, aL, aM, aN, aO int32
	var aP, N, O, aQ, aR, aS, aT, P, j, k, Q, R, S, l, aU, T int32
	var v, f, g, aV, U, V, aW, aX, aY, aZ, a0, W, n, o, a1, a2 int32
	var X, Y, Z, a3, a4, a5, aa, w, p, i, ab, ac, x, a6, ad, a7 int32
	var ae, a8, af, ag, a9, ah, ai, y, z, ba, bb, bc, bd, aj, A, ak int32
	var B, al, am, q, r, be, bf, an, ao, ap, s, aq, bg, bh, bi, ar int32
	var as, bj, bk, bl, at, au, C, t, bm, bn, bo, bp, bq, av, aw, br int32
	var bs int32
	_, _, _ = aZ, a6, bp
	ax = m.G0
	c = ax - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	ay = 25946928
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if az != -1 {
		goto i
	}
j:
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aA - 1
	aB = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32((aB-F)>>2) <= uint32(E) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(F+E<<2)))
	if d == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l6)))
	aC = 25946984
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if aD != -1 {
		goto k
	}
l:
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	H = aE - 1
	aF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32((aF-I)>>2) <= uint32(H) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(I+H<<2)))
	if h == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32))(m, c+12, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l5))) = l3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch J - 43 {
	case 0, 2:
		goto m
	default:
		e = l0
	}
n:
	u = l2 - e
	if u < 2 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aL != 48 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aM|32 != 120 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, d, 48)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = N + O
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aP)
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+28))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = P + O
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aT)
	j = e + 2
	if uint32(l2) <= uint32(j) {
		goto o
	}
	k = j
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	R = 255
	if base.B2i32(10 <= uint32((Q-48)&R))&base.B2i32(5 < uint32((Q|32-97)&R)) != 0 {
		f = k
		g = j
		goto c
	}
	S = k + 1
	if S != l2 {
		k = S
		goto p
	}
	f = e + u
	g = j
c:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if U < 0 {
		goto q
	}
	V = U
r:
	if V == 0 {
		goto s
	}
	if f == g {
		goto e
	}
	W = f - 1
	if uint32(W) <= uint32(g) {
		goto e
	}
	n = W
	o = g
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a1)
	X = 1
	Y = o + X
	Z = n - X
	if uint32(Y) < uint32(Z) {
		n = Z
		o = Y
		goto t
	}
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	if uint32(g) < uint32(f) {
		goto u
	}
v:
	B = l3 + (g - l0)
	al = *(*int32)(unsafe.Add(a, uint32(l5)))
	if B == al {
		goto d
	}
	am = al - 1
	if uint32(am) <= uint32(B) {
		goto d
	}
	q = B
	r = am
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(be)
	an = 1
	ao = q + an
	ap = r - an
	if uint32(ao) < uint32(ap) {
		q = ao
		r = ap
		goto w
	}
d:
	if uint32(l2) <= uint32(f) {
		t = f
		goto f
	}
	s = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if aq == 46 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+28))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, aq)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = at + au
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bl)
	C = s + au
	if C != l2 {
		s = C
		goto x
	}
	t = C
f:
	bm = *(*int32)(unsafe.Add(a, uint32(l5)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+32))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, t, l2, bm)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(l5)))
	av = bq + (l2 - t)
	*(*int32)(unsafe.Add(a, uint32(l5))) = av
	if l1 == l2 {
		goto z
	}
	aw = l3 + (l1 - l0)
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aw
	br = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if br < 0 {
		goto B
	}
C:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946928, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto j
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
	Fn605(m, 25946984, c+28, 186)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	m.StepsLeft = b - 1
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, d, base.I32_extend8_s(J))
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l5)))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = K + L
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aK)
	e = l0 + L
	goto n
b:
	if uint32(l2) <= uint32(e) {
		goto D
	}
	l = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 9 < uint32((aU-48)&255) {
		v = l
		goto g
	}
	T = l + 1
	if T != l2 {
		l = T
		goto E
	}
	v = e + u
g:
	f = v
	g = e
	goto c
o:
	f = j
	g = j
	goto c
D:
	v = e
	goto g
q:
	V = aV
	goto r
s:
	aW = *(*int32)(unsafe.Add(a, uint32(l5)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, g, f, aW)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a0 + (f - g)
	goto d
u:
	aa = 0
	w = g
	p = aa
	i = aa
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = c + 12
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	a6 = base.B2i32(x < 0)
	if x < 0 {
		goto G
	}
	ad = ac
H:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(ad+i))))
	if a7 <= 0 {
		y = p
		z = i
		goto h
	}
	if x < 0 {
		goto I
	}
	ae = ac
J:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(ae+i))))
	if p != a8 {
		y = p
		z = i
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = af + 1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(a5)
	ag = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if ah < ag {
		goto K
	}
	ai = ah
L:
	y = ag
	z = i + base.B2i32(uint32(i) < uint32(ai-1))
h:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(l5)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = aj + A
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bd)
	ak = w + A
	if ak != f {
		w = ak
		p = y + A
		i = z
		goto F
	}
	goto v
G:
	ad = ab
	goto H
I:
	ae = ab
	goto J
K:
	ai = a9
	goto L
y:
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l5)))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = ar + as
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bi)
	t = s + as
	goto f
z:
	aw = av
	goto A
B:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	goto C
}
func Fn1503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ak, b, p, F, al, am, an, ao, ap, f, G, aq, H, ar, as, at int32
	var au, av, aw, d, w, ax, I, ay, J, K, az, aA, L, N, aB, aC int32
	var h, e, aD, aE, aF, O, aG, aH, aI, aJ, g, aK, x, aL, P, y int32
	var Q, aM, R, aN, i, z, aO, aP, S, T, U int32
	var n, aQ, k, q, r, j, V, W, X, Y, Z, s, aa, ab, ac, ad int64
	var l int64
	var A, ae, af, aR, t, B, C, ag, D, ah, u, ai, v, aj, o, E float64
	ak = m.G0
	b = ak - 48
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n&-4294967296 != -498216206336 {
		k = n
		goto d
	}
	p = base.I32_wrap_i64(n)
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 25361976 {
		goto l
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if an&48 != 0 {
		k = n
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap != 25437567 {
		k = n
		goto d
	}
	f = p
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aq&48 != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ar != 25437567 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+672))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if at == av {
		goto p
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aw != 0 {
		h = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		h = d
		goto b
	}
	w = d & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if ax != 0 {
		h = d
		goto b
	}
	I = w - -64
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(d)>>6)&16380-256)))))
	J = int32(uint32(d) >> 3)
	if int32(uint32(ay)>>(uint(J)%32))&1 != 0 {
		h = d
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)+32))
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if az != 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aA == 1 {
		h = d
		goto b
	}
	L = 1
	N = J&131071 + L
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(N)>>3)&32764-256)))))
	if int32(uint32(aC)>>(uint(N)%32))&L == aB {
		h = d
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
	h = d
b:
	e = h
c:
	if e != 0 {
		goto r
	}
s:
	if e == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == 25361976 {
		x = e
		goto e
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = aQ
d:
	if 18446743528248705024 <= uint64(k) {
		goto u
	}
	O = 0
v:
	switch O {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto w
	case 6:
		goto x
	case 8:
		goto y
	case 10:
		goto z
	case 12:
		goto A
	case 13:
		goto B
	case 14:
		goto C
	case 15:
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	m.G0 = b + 48
	m.StepsLeft = c
	return S
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + 12
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	P = 16
	A = *(*float64)(unsafe.Add(a, uint32(x+P)))
	if l1 != 0 {
		goto E
	}
	y = 8637704
F:
	q = *(*int64)(unsafe.Add(a, uint32(y)))
	if uint64(q) <= 18446743536838639615 {
		goto G
	}
	Q = 0
	m.StepsLeft = c - 1
	aM = Fn1672(m, l0, y, b+24)
	a = m.M
	c = m.StepsLeft
	if aM == Q {
		z = Q
		goto g
	}
H:
	if uint32(l1) < 2 {
		goto h
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(r) <= 18446743536838639615 {
		goto I
	}
	R = 0
	m.StepsLeft = c - 1
	aN = Fn1672(m, l0, l2+24, b+16)
	a = m.M
	c = m.StepsLeft
	if aN == R {
		z = R
		goto g
	}
h:
	if base.F64_ne(A, A) != 0 {
		goto J
	}
	j = base.I64_trunc_sat_f64_s(A)
	V = 86400000
	W = base.I64_div_s(j, V)
	if 2 <= uint32(l1) {
		goto K
	}
	X = base.I64_rem_s(j, int64(1000))
	t = base.F64_convert_i32_s(base.I32_wrap_i64(X>>63)&1000 + base.I32_wrap_i64(X))
L:
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(t)&9223372036854775807) {
		u = math.Float64frombits(uint64(0x7ff8000000000000))
		goto i
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(B)&9223372036854775807) {
		u = math.Float64frombits(uint64(0x7ff8000000000000))
		goto i
	}
	C = float64(0)
	if base.F64_eq(t, C) != 0 {
		goto M
	}
	ag = base.F64_add(base.F64_trunc(t), C)
N:
	Y = 3600000
	Z = base.I64_div_s(j, Y)
	s = 63
	aa = base.I64_rem_s((j-Z*Y)>>(uint(s)%64)+Z, int64(24))
	ab = 60000
	ac = base.I64_div_s(j, ab)
	ad = base.I64_rem_s((j-ac*ab)>>(uint(s)%64)+ac, int64(60))
	D = float64(0)
	if base.F64_eq(B, D) != 0 {
		goto O
	}
	ah = base.F64_mul(base.F64_add(base.F64_trunc(B), D), float64(1000))
P:
	u = base.F64_add(ag, base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(aa>>(uint(s)%64))&24+base.I32_wrap_i64(aa)), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64(ad>>(uint(s)%64))&60+base.I32_wrap_i64(ad)), float64(60000))), ah))
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = -523986010112
	*(*int64)(unsafe.Add(a, uint32(i+72))) = l
	*(*int64)(unsafe.Add(a, uint32(i - -64))) = l
	*(*int64)(unsafe.Add(a, uint32(i+56))) = l
	*(*int64)(unsafe.Add(a, uint32(i+48))) = l
	*(*int64)(unsafe.Add(a, uint32(i+40))) = l
	*(*int64)(unsafe.Add(a, uint32(i+32))) = l
	ai = math.Float64frombits(uint64(0x7ff8000000000000))
	if uint64(base.I64_reinterpret_f64(u)&9223372036854775807) < 9218868437227405312 {
		goto Q
	}
	v = ai
R:
	if base.F64_le(base.F64_abs(v), float64(8.64e+15)) == 0 {
		o = math.Float64frombits(uint64(0xffffffffffffffff))
		goto j
	}
	aj = float64(0)
	if base.F64_eq(v, aj) != 0 {
		o = aj
		goto j
	}
	o = base.F64_add(base.F64_trunc(v), float64(0))
j:
	if base.F64_ne(o, o) != 0 {
		goto S
	}
	E = o
T:
	*(*float64)(unsafe.Add(a, uint32(i+16))) = E
	*(*float64)(unsafe.Add(a, uint32(l2))) = E
U:
	z = 1
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = z
	T = aO
	U = aP
	goto f
k:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	S = 0
	T = aK
	U = l0 + 12
	goto f
l:
	x = p
	goto e
n:
	e = f
	goto c
o:
	e = f
	goto c
p:
	e = f
	goto c
q:
	m.StepsLeft = c - 1
	Fn3537(m, d)
	a = m.M
	c = m.StepsLeft
	e = d
	goto c
r:
	if f != e {
		f = e
		goto m
	}
	goto s
t:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8448998
	*(*int32)(unsafe.Add(a, uint32(b))) = 8503635
	m.StepsLeft = c - 1
	Fn11038(m, l0, 3, b, 2)
	a = m.M
	c = m.StepsLeft
	goto k
y:
	g = 8477382
	goto a
z:
	g = 8534366
	goto a
A:
	aG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	g = aJ
	goto a
B:
	g = 8411591
	goto a
D:
	g = 8479425
	goto a
C:
	g = 8493787
	goto a
w:
	g = 8480040
	goto a
x:
	g = 8529440
	goto a
u:
	O = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto v
E:
	y = l2 + P
	goto F
G:
	if uint64(q) < 18446743528248705024 {
		goto V
	}
	ae = base.F64_convert_i32_s(base.I32_wrap_i64(q))
W:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = ae
	goto H
V:
	ae = base.F64_reinterpret_i64(q)
	goto W
I:
	if uint64(r) < 18446743528248705024 {
		goto X
	}
	af = base.F64_convert_i32_s(base.I32_wrap_i64(r))
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = af
	goto h
X:
	af = base.F64_reinterpret_i64(r)
	goto Y
J:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
	goto U
K:
	aR = *(*float64)(unsafe.Add(a, uint32(b)+16))
	t = aR
	goto L
M:
	ag = C
	goto N
O:
	ah = D
	goto P
Q:
	v = base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64((j-W*V)>>63+W)), float64(8.64e+07)), u)
	goto R
S:
	E = ai
	goto T
}
func Fn1579(m *base.Module, l0 float64, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, P, Q, q, r, R, k, s, S, h, T, U, t, f, u int32
	var l, V, W int32
	var c, X, d, Y, v, w, Z, aa, ab, ac, ad, n, o, ae, x, af int64
	var ag, ah, y, aK, z, ai int64
	var aj, ak, A, al, B, am, aL, aM, an, ao, ap, C, aq, ar, as, at float64
	var aN, aO, au, av, e, D, E, aw, aP, aQ, F, aR, aS, aT, aU, aV float64
	var aW, ax, G, H, I, ay, aX, aY, aZ, az, aA, aB, a0, a1, i, J float64
	var a2, a3, a4, a5, a6, K, aC, L, aD, g, p, aE, aF, aG, aH, aI float64
	var aJ, j float64
	N = 0
	c = base.I64_reinterpret_f64(l1)
	X = 52
	O = 2047
	P = base.I32_wrap_i64(int64(uint64(c)>>(uint(X)%64))) & O
	Q = P - 1086
	d = base.I64_reinterpret_f64(l0)
	q = base.I32_wrap_i64(int64(uint64(d) >> (uint(X) % 64)))
	if base.B2i32(4294967167 < uint32(Q))&base.B2i32(4294965250 <= uint32(q-O)) != 0 {
		o = d
		f = N
		goto d
	}
	Y = 1
	v = c << (uint(Y) % 64)
	if 18437736874454810623 <= uint64(v-Y) {
		goto f
	}
	Z = 1
	if 18437736874454810623 <= uint64(d<<(uint(Z)%64)-Z) {
		goto g
	}
	if d < 0 {
		goto h
	}
	n = d
	U = q
	t = N
i:
	if uint32(Q) <= 4294967167 {
		goto j
	}
	if U != 0 {
		o = n
		f = t
		goto d
	}
	o = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15)))&9223372036854775807 - 234187180623265792
	f = t
d:
	ae = -134217728
	an = base.F64_reinterpret_i64(c & ae)
	x = o - 4604531861337669632
	af = o - x&-4503599627370496
	ao = base.F64_reinterpret_i64((af + 2147483648) & -4294967296)
	u = base.I32_wrap_i64(int64(uint64(x)>>45)) & 127 << 5
	ap = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	C = base.F64_add(base.F64_mul(ao, ap), float64(-1))
	aq = *(*float64)(unsafe.Add(a, _consts[6]))
	ar = base.F64_mul(C, aq)
	as = base.F64_mul(C, ar)
	ag = 52
	at = base.F64_convert_i64_s(x >> (uint(ag) % 64))
	aN = *(*float64)(unsafe.Add(a, _consts[7]))
	aO = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	au = base.F64_add(base.F64_mul(at, aN), aO)
	av = base.F64_mul(ap, base.F64_sub(base.F64_reinterpret_i64(af), ao))
	e = base.F64_add(C, av)
	D = base.F64_add(au, e)
	E = base.F64_add(as, D)
	aw = base.F64_mul(aq, e)
	aP = *(*float64)(unsafe.Add(a, _consts[9]))
	aQ = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	F = base.F64_mul(e, aw)
	aR = *(*float64)(unsafe.Add(a, _consts[11]))
	aS = *(*float64)(unsafe.Add(a, _consts[12]))
	aT = *(*float64)(unsafe.Add(a, _consts[13]))
	aU = *(*float64)(unsafe.Add(a, _consts[14]))
	aV = *(*float64)(unsafe.Add(a, _consts[15]))
	aW = *(*float64)(unsafe.Add(a, _consts[16]))
	ax = base.F64_add(base.F64_add(base.F64_add(as, base.F64_sub(D, E)), base.F64_add(base.F64_mul(av, base.F64_add(ar, aw)), base.F64_add(base.F64_add(base.F64_mul(at, aP), aQ), base.F64_add(e, base.F64_sub(au, D))))), base.F64_mul(base.F64_mul(e, F), base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(F, base.F64_add(base.F64_mul(e, aR), aS)), base.F64_add(base.F64_mul(e, aT), aU))), base.F64_add(base.F64_mul(e, aV), aW))))
	G = base.F64_add(E, ax)
	H = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & ae)
	I = base.F64_mul(an, H)
	ah = base.I64_reinterpret_f64(I)
	l = base.I32_wrap_i64(int64(uint64(ah)>>(uint(ag)%64))) & 2047
	if uint32(l-969) < 63 {
		V = l
		goto e
	}
	if uint32(l) <= 968 {
		goto k
	}
	if uint32(l) < 1033 {
		V = 0
		goto e
	}
	if ah < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aY = Fn1576(m, f, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aY
a:
	m.StepsLeft = b
	return j
f:
	aj = float64(1)
	if base.B2i32(v == 0)|base.B2i32(d == 4607182418800017408) != 0 {
		j = aj
		goto a
	}
	w = d << 1
	if base.B2i32(uint64(v) < 18437736874454810625)&base.B2i32(uint64(w) <= 18437736874454810624) == 0 {
		goto m
	}
	if w == 9214364837600034816 {
		j = aj
		goto a
	}
	if base.B2i32(c < 0)^base.B2i32(uint64(w) < 9214364837600034816) != 0 {
		goto n
	}
	ak = base.F64_mul(l1, l1)
o:
	m.StepsLeft = b
	return ak
m:
	m.StepsLeft = b
	return base.F64_add(l0, l1)
n:
	ak = float64(0)
	goto o
g:
	A = base.F64_mul(l0, l0)
	if d < 0 {
		goto p
	}
	B = A
q:
	if 0 <= c {
		j = B
		goto a
	}
	m.StepsLeft = b
	return base.F64_div(float64(1), B)
p:
	r = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(r) < 1023 {
		k = 0
		goto b
	}
	if 1075 < uint32(r) {
		k = 2
		goto b
	}
	aa = 1
	ab = aa << (uint(base.I64_extend_i32_u(1075-r)) % 64)
	if (ab-aa)&c != 0 {
		k = 0
		goto b
	}
	if c&ab == 0 {
		goto r
	}
	R = 1
s:
	k = R
b:
	if k == 1 {
		goto t
	}
	al = A
u:
	B = al
	goto q
r:
	R = 2
	goto s
t:
	al = base.F64_neg(A)
	goto u
h:
	s = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if uint32(s) < 1023 {
		h = 0
		goto c
	}
	if 1075 < uint32(s) {
		h = 2
		goto c
	}
	ac = 1
	ad = ac << (uint(base.I64_extend_i32_u(1075-s)) % 64)
	if (ad-ac)&c != 0 {
		h = 0
		goto c
	}
	if c&ad == 0 {
		goto v
	}
	S = 1
w:
	h = S
c:
	if h == 0 {
		goto x
	}
	if h == 1 {
		goto y
	}
	T = 0
z:
	n = base.I64_reinterpret_f64(l0) & 9223372036854775807
	U = q & 2047
	t = T
	goto i
v:
	S = 2
	goto w
x:
	am = base.F64_sub(l0, l0)
	m.StepsLeft = b
	return base.F64_div(am, am)
y:
	T = 262144
	goto z
j:
	if base.B2i32(uint32(P) < 958)|base.B2i32(n == 4607182418800017408) != 0 {
		j = float64(1)
		goto a
	}
	if base.B2i32(c < 0) == base.B2i32(4607182418800017408 < uint64(n)) {
		m.StepsLeft = b - 1
		aM = Fn1576(m, 0, float64(1.2882297539194267e-231))
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return aM
	}
	m.StepsLeft = b - 1
	aL = Fn1576(m, 0, float64(3.105036184601418e+231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aL
e:
	aZ = *(*float64)(unsafe.Add(a, _consts[17]))
	az = *(*float64)(unsafe.Add(a, _consts[18]))
	aA = base.F64_add(base.F64_mul(I, aZ), az)
	aB = base.F64_sub(aA, az)
	a0 = *(*float64)(unsafe.Add(a, _consts[19]))
	a1 = *(*float64)(unsafe.Add(a, _consts[20]))
	i = base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(l1, an), H), base.F64_mul(l1, base.F64_add(base.F64_add(ax, base.F64_sub(E, G)), base.F64_sub(G, H)))), base.F64_add(base.F64_mul(aB, a0), base.F64_add(base.F64_mul(aB, a1), I)))
	J = base.F64_mul(i, i)
	a2 = *(*float64)(unsafe.Add(a, _consts[21]))
	a3 = *(*float64)(unsafe.Add(a, _consts[22]))
	a4 = *(*float64)(unsafe.Add(a, _consts[23]))
	a5 = *(*float64)(unsafe.Add(a, _consts[24]))
	y = base.I64_reinterpret_f64(aA)
	W = base.I32_wrap_i64(y) << 4 & 2032
	a6 = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[25])))
	K = base.F64_add(base.F64_mul(base.F64_mul(J, J), base.F64_add(base.F64_mul(i, a2), a3)), base.F64_add(base.F64_mul(J, base.F64_add(base.F64_mul(i, a4), a5)), base.F64_add(a6, i)))
	aK = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[26])))
	z = aK + (y+base.I64_extend_i32_u(f))<<45
	if V == 0 {
		goto A
	}
	aJ = base.F64_reinterpret_i64(z)
	j = base.F64_add(base.F64_mul(aJ, K), aJ)
	goto a
k:
	if f != 0 {
		goto B
	}
	ay = float64(1)
C:
	m.StepsLeft = b
	return ay
B:
	ay = float64(-1)
	goto C
l:
	m.StepsLeft = b - 1
	aX = Fn1576(m, f, float64(1.2882297539194267e-231))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aX
A:
	if y&2147483648 == 0 {
		goto D
	}
	ai = z + 4602678819172646912
	L = base.F64_reinterpret_i64(ai)
	aD = base.F64_mul(L, K)
	g = base.F64_add(aD, L)
	if base.F64_lt(base.F64_abs(g), float64(1)) != 0 {
		goto E
	}
	aH = g
F:
	aI = base.F64_mul(aH, float64(2.2250738585072014e-308))
G:
	m.StepsLeft = b
	return aI
D:
	aC = base.F64_reinterpret_i64(z - 4544132024016830464)
	aI = base.F64_mul(base.F64_add(base.F64_mul(aC, K), aC), float64(5.486124068793689e+303))
	goto G
E:
	if base.F64_lt(g, float64(0)) != 0 {
		goto H
	}
	p = float64(1)
I:
	aE = base.F64_add(g, p)
	aF = base.F64_sub(base.F64_add(aE, base.F64_add(base.F64_add(aD, base.F64_sub(L, g)), base.F64_add(g, base.F64_sub(p, aE)))), p)
	if base.F64_eq(aF, float64(0)) != 0 {
		goto J
	}
	aG = aF
K:
	aH = aG
	goto F
H:
	p = float64(-1)
	goto I
J:
	aG = base.F64_reinterpret_i64(ai & int64(-9223372036854775807-1))
	goto K
}
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bF, c, bG, bH, aj, q, bI, bJ, k, ak, l, al, bK, am, w, an int32
	var bL, H, ao, bM, ap, aq, ar, bN, I, as, bO, at, au, bP, bQ, bR int32
	var bS, bT, av, bU, bV, bW, f, g, x, aw, J, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, ax, K, ay, r, b7, az, b8, d, b9, s, aA int32
	var L, aB, y, aC, aD, aE, aF, N, aG, aH, aI, ca, aJ, aK, aL, aM int32
	var aN, O, P, Q, aO, cb, aP, aQ, aR, R, S, aS, cc, cd, aT, aU int32
	var ce, cf, z, cg, n, t, ch, j, A, ci, aV, aW, T, cj, aX, aY int32
	var ck, aZ, a0, U, cl, a1, a2, V, B, a3, C, cm, cn, W, co, o int32
	var p, a4, cp, a5, D, a6, cq, X, a7, cr, a8, a9, ba, cs, Y, bb int32
	var ct, bc, bd, cu, cv, cw, cx, cy, cz, cA, cB, be, h, E, bf, Z int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, bg, aa, bh, u, cM, bi int32
	var cN, e, cO, v, bj, ab, bk, F, bl, bm, bn, bo, ac, bp, bq, br int32
	var cP, bs, bt, bu, bv, bw, ad, ae, af, bx, cQ, by, bz, bA, ag, ah int32
	var bB, cR, cS, bC, bD, cT, cU, G, cV, cW, cX, i, cY, cZ int32
	var ai, bE int64
	_, _ = cg, cV
	bF = m.G0
	c = bF - 48
	m.G0 = c
	bG = *(*int32)(unsafe.Add(a, uint32(l3)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+16)))
	aj = 24
	q = *(*int32)(unsafe.Add(a, uint32(bH+aj)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(bJ+aj)))
	if ai&-4294967296 == -489626271744 {
		goto g
	}
	bE = ai & 255
	if bE == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	if q == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if k == 0 {
		goto c
	}
	ak = 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + ak
	l = k + 128
	al = c + 12
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if bK != 1 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	w = *(*int32)(unsafe.Add(a, uint32(k)+256))
	an = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if an != 0 {
		goto m
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if ar != 0 {
		goto o
	}
p:
	bP = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if bP != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bS) < uint32(bT) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, ak)
	a = m.M
	b = m.StepsLeft
c:
	if bE == 2 {
		goto s
	}
	av = 770
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bU == 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	f = Fn1702(m, l0, l2, c+12, c+20)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto w
	}
x:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		i = f
		goto b
	}
	x = g & -1048576
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if aw == 0 {
		goto y
	}
	r = aw
z:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	az = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	if b7 != 1 {
		i = f
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+156))
	if az == b8 {
		goto A
	}
	d = r + 128
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b9 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = -2
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aB = L * -480352335
	if uint32(aB) <= 1 {
		goto B
	}
	y = aB & aA
C:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aD = int32(uint32(y) >> (uint(aC) % 32))
	aE = aD << 2
	aF = s + aE
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	if N == 0 {
		goto d
	}
	aG = 32 - aC
	if s != 0 {
		goto D
	}
	aH = 0
E:
	aI = s + aH<<2
	if y == N&-2 {
		goto F
	}
G:
	aJ = -1
	aK = int32(int64(aJ<<(uint(aG)%32)) ^ int64(aJ))
	aL = aK & (aD + 1)
	aM = s + aL<<2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		goto d
	}
	O = 2
	P = aN
	Q = aL
	aO = aM
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == P&-2 {
		goto I
	}
J:
	aP = (O + Q) & aK
	aQ = s + aP<<2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != 0 {
		O = O + 1
		P = aR
		Q = aP
		aO = aQ
		goto H
	}
d:
	i = f
b:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	m.G0 = c + 48
	m.StepsLeft = b
	return i
K:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = base.I32_wrap_i64(ai)
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if t&512 == 0 {
		C = n
		goto h
	}
	if t&2048 != 0 {
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if t&64 != 0 {
		goto M
	}
	j = ch
N:
	A = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if t&1024 != 0 {
		goto O
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aZ = (ck + 208) & 255
	if uint32(A) < 2 {
		B = aZ
		goto f
	}
	a0 = aZ
	U = j + 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	a1 = a0*10 + (cl+208)&255
	a2 = U + 2
	if uint32(a2) < uint32(j+A<<1) {
		a0 = a1
		U = a2
		goto P
	}
	V = a1
Q:
	if V < 0 {
		C = n
		goto h
	}
	B = V
f:
	a3 = 1
	C = B<<(uint(a3)%32) | a3
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1 + 48
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cm
	m.StepsLeft = b - 1
	Fn6985(m, c+12, q, l1, C)
	a = m.M
	b = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cn == 0 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(W&-1048576)))
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 4
	p = o + 128
	a4 = c + 44
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if cp != 1 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	D = *(*int32)(unsafe.Add(a, uint32(o)+256))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a6 != 0 {
		goto R
	}
S:
	ba = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if ba != 0 {
		goto T
	}
U:
	cu = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if cu != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(cx) < uint32(cy) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, o, 20)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if cz == 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	be = Fn1702(m, l0, l2, c+44, c+4)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		goto Z
	}
aa:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h == 0 {
		goto a
	}
	E = h & -1048576
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if bf == 0 {
		goto ab
	}
	u = bf
ac:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	bi = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bi
	if cM != 1 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(u)+156))
	if bi == cN {
		goto ad
	}
	e = u + 128
	cO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cO == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = -2
	ab = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bk = ab * -480352335
	if uint32(bk) <= 1 {
		goto ae
	}
	F = bk & bj
af:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bm = int32(uint32(F) >> (uint(bl) % 32))
	bn = bm << 2
	bo = v + bn
	ac = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ac == 0 {
		goto a
	}
	bp = 32 - bl
	if v != 0 {
		goto ag
	}
	bq = 0
ah:
	br = v + bq<<2
	if F == ac&-2 {
		goto ai
	}
aj:
	bs = -1
	bt = int32(int64(bs<<(uint(bp)%32)) ^ int64(bs))
	bu = bt & (bm + 1)
	bv = v + bu<<2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == 0 {
		goto a
	}
	ad = 2
	ae = bw
	af = bu
	bx = bv
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == ae&-2 {
		goto al
	}
am:
	by = (ad + af) & bt
	bz = v + by<<2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA != 0 {
		ad = ad + 1
		ae = bA
		af = by
		bx = bz
		goto ak
	}
a:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	i = be
	goto b
an:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	H = bL
	ao = an << 2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(am-bM) <= 1048575 {
		goto c
	}
	ap = 4
	aq = ao - ap
	if aq != 0 {
		H = H + ap
		ao = aq
		goto ao
	}
	goto n
o:
	bN = *(*int32)(unsafe.Add(a, uint32(w)+80))
	I = bN
	as = ar << 2
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(am-bO) <= 1048575 {
		goto c
	}
	at = 4
	au = as - at
	if au != 0 {
		I = I + at
		as = au
		goto ap
	}
	goto p
q:
	m.StepsLeft = b - 1
	bQ = Fn1535(m, l, k+156)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto an
	}
	goto r
s:
	av = 1026
	goto t
u:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 27
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV
	goto v
w:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	J = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+8))))
	if bX == 0 {
		i = f
		goto b
	}
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(bY)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		K = g
		goto i
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if bZ == 1 {
		goto aq
	}
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, b4, g, b6)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ax == 0 {
		i = f
		goto b
	}
	K = ax
i:
	ay = *(*int32)(unsafe.Add(a, uint32(K&-1048576)))
	if ay == 0 {
		i = f
		goto b
	}
	r = ay
	goto z
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+68))
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+172)))
	if b1 != b3 {
		K = g
		goto i
	}
	goto ar
A:
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = 0
	i = f
	goto b
B:
	y = aA
	goto C
D:
	aH = int32(1) << (uint(aG) % 32)
	goto E
j:
	if uint32(R) < 2 {
		goto d
	}
	if R&1 != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
at:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = 1
	aU = cd - aT
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aU
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cf != 0 {
		goto au
	}
	z = 0
av:
	if base.B2i32(uint32(z) < 5)|base.B2i32(uint32(int32(uint32(z)>>2)) < uint32(aU)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	cg = Fn1135(m, d, int32(uint32(z)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
F:
	ca = *(*int32)(unsafe.Add(a, uint32(aE+aI)))
	if ca == L {
		R = N
		S = aF
		goto j
	}
	goto G
I:
	cb = *(*int32)(unsafe.Add(a, uint32(aI+Q<<2)))
	if cb == L {
		R = P
		S = aO
		goto j
	}
	goto J
as:
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aS
	cc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cc + aS
	goto at
au:
	z = aT << (uint(32-ce) % 32)
	goto av
L:
	B = int32(uint32(t) >> 16)
	goto f
M:
	j = n + 8
	goto N
O:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aV = (ci - 48) & 255
	if uint32(A) < 2 {
		B = aV
		goto f
	}
	aW = aV
	T = j + 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aX = aW*10 + (cj-48)&255
	aY = T + 1
	if uint32(aY) < uint32(j+A) {
		aW = aX
		T = aY
		goto aw
	}
	V = aX
	goto Q
ax:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	X = cq
	a7 = a6 << 2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(a5-cr) <= 1048575 {
		goto e
	}
	a8 = 4
	a9 = a7 - a8
	if a9 != 0 {
		X = X + a8
		a7 = a9
		goto ay
	}
	goto S
T:
	cs = *(*int32)(unsafe.Add(a, uint32(D)+80))
	Y = cs
	bb = ba << 2
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(a5-ct) <= 1048575 {
		goto e
	}
	bc = 4
	bd = bb - bc
	if bd != 0 {
		Y = Y + bc
		bb = bd
		goto az
	}
	goto U
V:
	m.StepsLeft = b - 1
	cv = Fn1535(m, p, o+156)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		goto ax
	}
	goto W
X:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 27
	*(*int32)(unsafe.Add(a, uint32(l0))) = cA
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(E)+32))
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+8))))
	if cC == 0 {
		goto a
	}
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(cD)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		aa = h
		goto k
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if cE == 1 {
		goto aA
	}
aB:
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, cJ, h, cL)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bg == 0 {
		goto a
	}
	aa = bg
k:
	bh = *(*int32)(unsafe.Add(a, uint32(aa&-1048576)))
	if bh == 0 {
		goto a
	}
	u = bh
	goto ac
aA:
	cF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+68))
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH+172)))
	if cG != cI {
		aa = h
		goto k
	}
	goto aB
ad:
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = 0
	goto a
ae:
	F = bj
	goto af
ag:
	bq = int32(1) << (uint(bp) % 32)
	goto ah
l:
	if uint32(ag) < 2 {
		goto a
	}
	if ag&1 != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
aD:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = 1
	bD = cS - bC
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bD
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU != 0 {
		goto aE
	}
	G = 0
aF:
	if base.B2i32(uint32(G) < 5)|base.B2i32(uint32(int32(uint32(G)>>2)) < uint32(bD)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cV = Fn1135(m, e, int32(uint32(G)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ai:
	cP = *(*int32)(unsafe.Add(a, uint32(bn+br)))
	if cP == ab {
		ag = ac
		ah = bo
		goto l
	}
	goto aj
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(br+af<<2)))
	if cQ == ab {
		ag = ae
		ah = bx
		goto l
	}
	goto am
aC:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB
	cR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cR + bB
	goto aD
aE:
	G = bC << (uint(32-cT) % 32)
	goto aF
}
func Fn1883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, c, j, aF, aG, aH, Q, aI, aJ, aK, u, aL, aM, aN, aO, aP int32
	var w, R, aQ, aR, aS, aT, aU, g, S, aV, T, aW, aX, aY, aZ, a0 int32
	var a1, e, E, a2, U, a3, V, W, a4, a5, X, Y, a6, a7, l, f int32
	var Z, a8, a9, ba, aa, ab, bb, bc, bd, be, h, ac, ad, ae, bf, af int32
	var ag, bg, bh, bi, ah, ai, bj, bk, F, bl, r, bm, bn, G, aj, bo int32
	var bp, H, I, bq, br, ak, bs, J, bt, bu, k, bv, bw, bx, by, bz int32
	var bA, bB, x, s, al, am, an, K, ao, ap, aq, ar, as, bC, at, au int32
	var bD, av, bE, L, y, z, A, bF, n, aw, N, bG, B, O, ax, ay int32
	var az, bH, bI, aA, bJ, bK, bL, bM, bN, bO, bP, i, P, bQ, bR, bS int32
	var o, bT, t, bU, C, v, aB, bV, bW, bX, D int64
	var bY, p, aC, d, q, aD float64
	_, _, _, _ = aJ, aM, bp, bQ
	aE = m.G0
	c = aE - 176
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	if j != 0 {
		goto n
	}
o:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 18446743536838639616 <= uint64(o) {
		goto p
	}
	C = o
q:
	if l1 != 0 {
		goto r
	}
	ag = 0
s:
	if uint64(C) < 18446743528248705024 {
		goto t
	}
	q = base.F64_convert_i32_s(base.I32_wrap_i64(C))
u:
	if base.F64_ne(q, q) != 0 {
		goto v
	}
	aD = base.F64_abs(q)
	if base.F64_eq(aD, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	if base.F64_ge(aD, float64(1e+21)) != 0 {
		goto x
	}
	bj = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bj&1 != 0 {
		goto g
	}
	bk = 25959620
	F = 0
	bl = m.G0
	r = bl - 32
	m.G0 = r
	bm = base.AtomicLoad32_8u(m, bk, F)
	if bm == F {
		goto y
	}
	ak = F
z:
	m.G0 = r + 32
	if ak == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	bs = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(bs)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	J = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = J
	bt = 25959620
	bu = m.G0
	k = bu - 48
	m.G0 = k
	bv = 1
	base.AtomicStore32_8(m, bt, J, bv)
	m.StepsLeft = b - 1
	bw = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bw == J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, k+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aF = 8506806
	aG = 8525895
	aH = c + 28
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aI) <= uint32(Q) {
		goto B
	}
C:
	aJ = 4
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+4))))
	u = aK + Q*40
	aL = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u))), uint32(aF))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+4)), uint32(aG))
	aM = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+8)), uint32(aH))
	aN = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+32)), uint32(aN))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+24)), uint32(aL))
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	aP = aO + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(aP))
	goto o
B:
	m.StepsLeft = b - 1
	Fn5250(m, j)
	a = m.M
	b = m.StepsLeft
	goto C
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P != 0 {
		goto D
	}
E:
	m.G0 = c + 176
	m.StepsLeft = b
	return i
p:
	if o&-4294967296 != -498216206336 {
		t = o
		goto h
	}
	w = base.I32_wrap_i64(o)
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR == 25377272 {
		goto F
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if aS&48 != 0 {
		t = o
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU != 25437567 {
		t = o
		goto h
	}
	g = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if aV&48 != 0 {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aW != 25437567 {
		goto I
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+672))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if aY == a0 {
		goto J
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if a1 != 0 {
		l = 0
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if e == 0 {
		l = e
		goto d
	}
	E = e & -1048576
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a2 != 0 {
		l = e
		goto d
	}
	U = E - -64
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(e)>>6)&16380-256)))))
	V = int32(uint32(e) >> 3)
	if int32(uint32(a3)>>(uint(V)%32))&1 != 0 {
		l = e
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+32))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)+8))))
	if a4 != 0 {
		goto K
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if a5 == 1 {
		l = e
		goto d
	}
	X = 1
	Y = V&131071 + X
	a6 = 0
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(Y)>>3)&32764-256)))))
	if int32(uint32(a7)>>(uint(Y)%32))&X == a6 {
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
		goto L
	}
M:
	if f == 0 {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ba == 25377272 {
		ac = f
		goto j
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = bT
h:
	aa = 0
	if 18446743528248705024 <= uint64(t) {
		goto O
	}
	ab = aa
P:
	switch ab {
	case 0, 2:
		h = 8463970
		goto b
	default:
	case 4:
		goto Q
	case 6:
		goto R
	case 8:
		goto S
	case 10:
		goto T
	case 12:
		goto U
	case 13:
		goto V
	case 14:
		goto W
	case 15:
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bU = *(*int64)(unsafe.Add(a, uint32(ac+16)))
	C = bU
	goto q
F:
	ac = w
	goto j
H:
	f = g
	goto e
I:
	f = g
	goto e
J:
	f = g
	goto e
K:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	f = e
	goto e
L:
	if g != f {
		g = f
		goto G
	}
	goto M
N:
	Z = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, Z, 1)
	a = m.M
	b = m.StepsLeft
	i = Z
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8525895
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8464366
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c+16, 2)
	a = m.M
	b = m.StepsLeft
	i = aa
	goto a
S:
	h = 8477382
	goto b
T:
	h = 8534366
	goto b
U:
	bb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t))))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	h = be
	goto b
V:
	h = 8411591
	goto b
X:
	h = 8479425
	goto b
W:
	h = 8493787
	goto b
Q:
	h = 8480040
	goto b
R:
	h = 8529440
	goto b
O:
	ab = base.I32_wrap_i64(int64(uint64(t)>>32)) & 15
	goto P
Y:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8594781
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = D
	z = 0
	A = c + 48
	bF = m.G0
	n = bF - 16
	m.G0 = n
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == z)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == z)|base.F64_ne(d, base.F64_trunc(d))) == z {
		goto aa
	}
	bK = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bK&1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bL = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	bM = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(bM)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
k:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	m.StepsLeft = b - 1
	Fn10886(m, d, n+4)
	a = m.M
	b = m.StepsLeft
	bN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(bN+bO))) = uint8(bP)
ab:
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn11038(m, l0, 113, c, 1)
	a = m.M
	b = m.StepsLeft
	i = z
	goto a
l:
	i = 0
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	ad = l2 + 16
	v = *(*int64)(unsafe.Add(a, uint32(ad)))
	aB = v & -4294967296
	if aB == -541165879296 {
		goto ac
	}
	if uint64(v) < 18446743528248705024 {
		goto ad
	}
	if aB != -489626271744 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v))))
	if ae&2048 == 0 {
		goto m
	}
	d = base.F64_convert_i32_u(int32(uint32(ae) >> 16))
f:
	af = 0
	if base.B2i32(base.F64_ge(d, float64(0)) == af)|base.B2i32(base.F64_le(d, float64(100)) == af) != 0 {
		goto Z
	}
	ag = base.I32_trunc_sat_f64_s(d)
	goto s
ac:
	d = base.F64_convert_i32_s(base.I32_wrap_i64(v))
	goto f
ad:
	p = base.F64_reinterpret_i64(v)
ae:
	if base.F64_eq(p, float64(0)) != 0 {
		d = float64(0)
		goto f
	}
	if base.F64_eq(p, p) != 0 {
		goto af
	}
	aC = float64(0)
ag:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(p)&9223372036854775807) {
		d = aC
		goto f
	}
	d = base.F64_add(base.F64_trunc(p), float64(0))
	goto f
m:
	m.StepsLeft = b - 1
	bf = Fn1672(m, l0, ad, c+32)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto l
	}
	bY = *(*float64)(unsafe.Add(a, uint32(c)+32))
	p = bY
	goto ae
af:
	aC = p
	goto ag
t:
	q = base.F64_reinterpret_i64(C)
	goto u
v:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[35])))
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(bh)+1220)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bV | -489626271744
	i = 1
	goto a
w:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[35])))
	if base.F64_gt(q, float64(0)) == 0 {
		bX = int64(*(*uint32)(unsafe.Add(a, uint32(ah)+1236)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = bX | -489626271744
		i = 1
		goto a
	}
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(ah)+856)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bW | -489626271744
	i = 1
	goto a
x:
	m.StepsLeft = b - 1
	ai = Fn1790(m, l0, q, 10)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ai) | -489626271744
	i = 1
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 128
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 48
	m.StepsLeft = b - 1
	bB = Fn10888(m, 25959584, q, ag, c+32)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto Y
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	s = *(*int32)(unsafe.Add(a, uint32(c)+40))
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(x+s))) = uint8(al)
	if uint32(s) <= 2 {
		goto ah
	}
	if uint32(s) < 1073741823 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bC + at
	au = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, au)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bD - at
	y = au
ai:
	if y != 0 {
		goto aj
	}
ak:
	i = base.B2i32(y != 0)
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(r))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, r+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	bn = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto am
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if G&2 != 0 {
		goto an
	}
	I = G
ao:
	if I != 1 {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	br = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto al
	}
	ak = base.B2i32(I != 1)
	goto z
an:
	aj = G
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = aj | 4
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(bo)
	m.StepsLeft = b - 1
	bp = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if H&2 != 0 {
		aj = H
		goto ar
	}
	I = H
	goto ao
ap:
	bq = 2
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(bq)
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(k))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, k)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, k+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	by = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(by)
	m.StepsLeft = b - 1
	bz = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto at
	}
	if bx&4 != 0 {
		goto au
	}
av:
	m.G0 = k + 48
	goto g
au:
	m.StepsLeft = b - 1
	bA = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto as
	}
	goto av
i:
	y = L
	goto ai
c:
	m.StepsLeft = b - 1
	bE = Fn5977(m, l0, x, s, al)
	a = m.M
	b = m.StepsLeft
	L = bE
	goto i
aw:
	av = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	if av != 0 {
		L = av
		goto i
	}
	goto c
ah:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if s == 0 {
		goto aw
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[38])))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if s == 1 {
		goto ax
	}
	if base.I32_extend8_s(K) < 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[39]))))
	if ao == 255 {
		goto c
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(x)+1)))
	if ap < 0 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[39]))))
	if aq == 255 {
		goto c
	}
	ar = an + ao<<8 + aq<<2
ay:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		goto c
	}
	L = as
	goto i
ax:
	ar = an + K<<2 + 16384
	goto ay
aj:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(y) | -489626271744
	goto ak
aa:
	aw = c + 79
	N = base.I32_trunc_sat_f64_s(d)
	if 0 <= N {
		goto az
	}
	bG = 45
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bG)
	B = 0 - N
	O = c + 49
aA:
	ax = aw - O
	if ax <= 9 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	bI = Fn622(m, O, B)
	a = m.M
	b = m.StepsLeft
	aA = bI
aD:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bJ)
	goto ab
az:
	B = N
	O = A
	goto aA
aB:
	ay = 1
	az = int32(uint32((32-base.I32_clz(B|ay))*1233) >> 12)
	bH = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[40])))
	if ax < az-base.B2i32(uint32(B) < uint32(bH))+ay {
		aA = aw
		goto aD
	}
	goto aC
D:
	bQ = 8
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	bS = bR - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(P)+8)), uint32(bS))
	goto E
}
func Fn1884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, aG, l, U, q, e, r float64
	var aH, c, i, aI, aJ, aK, V, aL, aM, aN, w, aO, aP, aQ, aR, aS int32
	var y, W, aT, aU, aV, aW, aX, g, X, aY, Y, aZ, a0, a1, a2, a3 int32
	var a4, d, E, a5, Z, a6, aa, ab, a7, a8, ac, ad, a9, ba, n, f int32
	var ae, bb, bc, bd, af, ag, be, bf, bg, bh, h, ah, F, ai, aj, bi int32
	var bj, bk, bl, ak, z, s, bm, o, al, G, bn, A, H, am, an, ao int32
	var bo, bp, ap, bq, br, bs, bt, bu, bv, bw, bx, by, I, bz, t, bA int32
	var bB, J, aq, bC, bD, K, L, bE, bF, ar, bG, N, bH, bI, j, bJ int32
	var bK, bL, bM, bN, bO, as, at, bP, u, bQ, au, O, av, aw, P, ax int32
	var ay, az, aA, aB, bR, aC, aD, bS, aE, bT, Q, B, aF, bU, bV, k int32
	var R, bW, bX, bY int32
	var p, bZ, v, b0, C, x, S, b1, b2, b3, D, b4 int64
	_, _, _, _ = aM, aP, bD, bW
	T = float64(0)
	aH = m.G0
	c = aH - 192
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	if i != 0 {
		goto n
	}
o:
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 18446743536838639616 <= uint64(p) {
		goto p
	}
	C = p
q:
	F = l2 + 16
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	if l1 == 0 {
		e = T
		goto j
	}
	x = *(*int64)(unsafe.Add(a, uint32(F)))
	S = x & -4294967296
	if S == -523986010112 {
		e = T
		goto j
	}
	if S == -541165879296 {
		q = base.F64_convert_i32_s(base.I32_wrap_i64(x))
		goto e
	}
	if uint64(x) < 18446743528248705024 {
		goto r
	}
	if S != -489626271744 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	if ai&2048 == 0 {
		goto k
	}
	q = base.F64_convert_i32_u(int32(uint32(ai) >> 16))
e:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = q
	e = q
j:
	if uint64(C) < 18446743528248705024 {
		goto s
	}
	r = base.F64_convert_i32_s(base.I32_wrap_i64(C))
t:
	if base.F64_ne(r, r) != 0 {
		goto u
	}
	if base.F64_eq(base.F64_abs(r), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	if base.F64_le(e, float64(100))&base.F64_ge(e, float64(0)) == 0 {
		goto w
	}
	bx = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bx&1 != 0 {
		goto g
	}
	by = 25959620
	I = 0
	bz = m.G0
	t = bz - 32
	m.G0 = t
	bA = base.AtomicLoad32_8u(m, by, I)
	if bA == I {
		goto x
	}
	ar = I
y:
	m.G0 = t + 32
	if ar == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	bG = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(bG)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	N = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = N
	bH = 25959620
	bI = m.G0
	j = bI - 48
	m.G0 = j
	bJ = 1
	base.AtomicStore32_8(m, bH, N, bJ)
	m.StepsLeft = b - 1
	bK = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bK == N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, j+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aI = 8506806
	aJ = 8482886
	aK = c + 48
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aL) <= uint32(V) {
		goto A
	}
B:
	aM = 4
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+4))))
	w = aN + V*40
	aO = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(aI))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w)+4)), uint32(aJ))
	aP = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w)+8)), uint32(aK))
	aQ = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w)+32)), uint32(aQ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w)+24)), uint32(aO))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	aS = aR + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(aS))
	goto o
A:
	m.StepsLeft = b - 1
	Fn5250(m, i)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8594781
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if R != 0 {
		goto D
	}
E:
	m.G0 = c + 192
	m.StepsLeft = b
	return k
p:
	if p&-4294967296 != -498216206336 {
		v = p
		goto h
	}
	y = base.I32_wrap_i64(p)
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 25377272 {
		goto F
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if aV&48 != 0 {
		v = p
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX != 25437567 {
		v = p
		goto h
	}
	g = y
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if aY&48 != 0 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aZ != 25437567 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+672))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a1 == a3 {
		goto J
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+9)))
	if a4 != 0 {
		n = 0
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if d == 0 {
		n = d
		goto d
	}
	E = d & -1048576
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a5 != 0 {
		n = d
		goto d
	}
	Z = E - -64
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(d)>>6)&16380-256)))))
	aa = int32(uint32(d) >> 3)
	if int32(uint32(a6)>>(uint(aa)%32))&1 != 0 {
		n = d
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E)+32))
	a7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)+8))))
	if a7 != 0 {
		goto K
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if a8 == 1 {
		n = d
		goto d
	}
	ac = 1
	ad = aa&131071 + ac
	a9 = 0
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(ad)>>3)&32764-256)))))
	if int32(uint32(ba)>>(uint(ad)%32))&ac == a9 {
		n = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
d:
	f = n
f:
	if f != 0 {
		goto L
	}
M:
	if f == 0 {
		goto N
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd == 25377272 {
		ah = f
		goto l
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = bZ
h:
	af = 0
	if 18446743528248705024 <= uint64(v) {
		goto O
	}
	ag = af
P:
	switch ag {
	case 0, 2:
		h = 8463970
		goto a
	default:
	case 4:
		goto Q
	case 6:
		goto R
	case 8:
		goto S
	case 10:
		goto T
	case 12:
		goto U
	case 13:
		goto V
	case 14:
		goto W
	case 15:
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b0 = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	C = b0
	goto q
F:
	ah = y
	goto l
H:
	f = g
	goto f
I:
	f = g
	goto f
J:
	f = g
	goto f
K:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	f = d
	goto f
L:
	if g != f {
		g = f
		goto G
	}
	goto M
N:
	ae = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, ae, 1)
	a = m.M
	b = m.StepsLeft
	k = ae
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8482886
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8464366
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c+16, 2)
	a = m.M
	b = m.StepsLeft
	k = af
	goto b
S:
	h = 8477382
	goto a
T:
	h = 8534366
	goto a
U:
	be = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v))))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	h = bh
	goto a
V:
	h = 8411591
	goto a
X:
	h = 8479425
	goto a
W:
	h = 8493787
	goto a
Q:
	h = 8480040
	goto a
R:
	h = 8529440
	goto a
O:
	ag = base.I32_wrap_i64(int64(uint64(v)>>32)) & 15
	goto P
r:
	l = base.F64_reinterpret_i64(x)
Y:
	if base.F64_eq(l, float64(0)) != 0 {
		q = float64(0)
		goto e
	}
	if base.F64_eq(l, l) != 0 {
		goto Z
	}
	U = float64(0)
aa:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(l)&9223372036854775807) {
		q = U
		goto e
	}
	q = base.F64_add(base.F64_trunc(l), float64(0))
	goto e
k:
	aj = 0
	m.StepsLeft = b - 1
	bi = Fn1672(m, l0, F, c+40)
	a = m.M
	b = m.StepsLeft
	if bi == aj {
		k = aj
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(c)+40))
	l = aG
	goto Y
Z:
	U = l
	goto aa
s:
	r = base.F64_reinterpret_i64(C)
	goto t
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[35])))
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(bk)+1220)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b1 | -489626271744
	k = 1
	goto b
v:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[35])))
	if base.F64_gt(r, float64(0)) == 0 {
		b3 = int64(*(*uint32)(unsafe.Add(a, uint32(ak)+1236)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = b3 | -489626271744
		k = 1
		goto b
	}
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(ak)+856)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b2 | -489626271744
	k = 1
	goto b
w:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = D
	z = 0
	s = c - -64
	bm = m.G0
	o = bm - 16
	m.G0 = o
	if base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == z)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(e)&9223372036854775807))|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == z)|base.F64_ne(e, base.F64_trunc(e))) == z {
		goto ab
	}
	br = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if br&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	bs = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, _consts[28])) = 6
	*(*int64)(unsafe.Add(a, _consts[29])) = 94489280506
	bt = 101
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(bt)
	*(*int32)(unsafe.Add(a, _consts[31])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[32])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[33])) = 9
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
m:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	m.StepsLeft = b - 1
	Fn10886(m, e, o+4)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(bu+bv))) = uint8(bw)
ac:
	m.G0 = o + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn11038(m, l0, 113, c, 1)
	a = m.M
	b = m.StepsLeft
	k = z
	goto b
ab:
	al = s + 31
	G = base.I32_trunc_sat_f64_s(e)
	if 0 <= G {
		goto ad
	}
	bn = 45
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bn)
	A = 0 - G
	H = s + 1
ae:
	am = al - H
	if am <= 9 {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	bp = Fn622(m, H, A)
	a = m.M
	b = m.StepsLeft
	ap = bp
ah:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bq)
	goto ac
ad:
	A = G
	H = s
	goto ae
af:
	an = 1
	ao = int32(uint32((32-base.I32_clz(A|an))*1233) >> 12)
	bo = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[40])))
	if am < ao-base.B2i32(uint32(A) < uint32(bo))+an {
		ap = al
		goto ah
	}
	goto ag
g:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 128
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c - -64
	if l1 != 0 {
		goto ai
	}
	at = -1
aj:
	m.StepsLeft = b - 1
	bP = Fn10889(m, 25959584, r, at, c+52)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(u+bQ))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = -1
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(u) <= 2 {
		goto ak
	}
	if uint32(u) < 1073741823 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bR + aC
	aD = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, aD)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bS - aC
	B = aD
al:
	if B != 0 {
		goto am
	}
an:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 <= aF {
		goto ao
	}
ap:
	k = base.B2i32(B != 0)
	goto b
aq:
	*(*int32)(unsafe.Add(a, uint32(t))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, t+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	bB = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		goto ar
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if J&2 != 0 {
		goto as
	}
	L = J
at:
	if L != 1 {
		goto au
	}
av:
	m.StepsLeft = b - 1
	bF = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		goto aq
	}
	ar = base.B2i32(L != 1)
	goto y
as:
	aq = J
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = aq | 4
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(bC)
	m.StepsLeft = b - 1
	bD = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	K = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if K&2 != 0 {
		aq = K
		goto aw
	}
	L = K
	goto at
au:
	bE = 2
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(bE)
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, j+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	bM = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(bM)
	m.StepsLeft = b - 1
	bN = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto ay
	}
	if bL&4 != 0 {
		goto az
	}
aA:
	m.G0 = j + 48
	goto g
az:
	m.StepsLeft = b - 1
	bO = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto ax
	}
	goto aA
ai:
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+4)))
	if b4<<32 == -523986010112 {
		goto aB
	}
	as = base.I32_trunc_sat_f64_s(e)
aC:
	at = as
	goto aj
aB:
	as = -1
	goto aC
i:
	B = Q
	goto al
c:
	m.StepsLeft = b - 1
	bT = Fn5977(m, l0, O, u, au)
	a = m.M
	b = m.StepsLeft
	Q = bT
	goto i
aD:
	aE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[37])))
	if aE != 0 {
		Q = aE
		goto i
	}
	goto c
ak:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if u == 0 {
		goto aD
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[38])))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if u == 1 {
		goto aE
	}
	if base.I32_extend8_s(P) < 0 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[39]))))
	if ax == 255 {
		goto c
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(O)+1)))
	if ay < 0 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[39]))))
	if az == 255 {
		goto c
	}
	aA = aw + ax<<8 + az<<2
aF:
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 0 {
		goto c
	}
	Q = aB
	goto i
aE:
	aA = aw + P<<2 + 16384
	goto aF
am:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(B) | -489626271744
	goto an
ao:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(bU+aF))) = uint8(bV)
	goto ap
D:
	bW = 8
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)+8))))
	bY = bX - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R)+8)), uint32(bY))
	goto E
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, o, c, j, bo, bp, bq, ao, br, bs, bt, t, bu, bv, bw, bx int32
	var by, bz, bA, bB, ap, bC, d, bD, bE, bF, bG, bH, bI, bJ, bK, aq int32
	var bL, ar, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, i, p int32
	var bY, bZ, b0, b1, B, as, at, u, b2, b3, au, v, e, av, I, J int32
	var aw, b4, ax, K, ay, az, f, aA, b5, aB, aC, b6, b7, b8, L, q int32
	var b9, aD, aE, ca, aF, aG, cb, aH, aI, aJ, aK, N, cc, aL, w, aM int32
	var cd, aN, C, D, ce, cf, cg, O, aO, ch, ci, aP, P, Q, cj, ck int32
	var R, x, aQ, S, E, aR, cl, T, cm, cn, co, aS, aT, aU, U, aV int32
	var V, W, cp, aW, aX, X, aY, g, cq, aZ, a0, cr, cs, ct, Y, r int32
	var cu, a1, a2, cv, a3, a4, cw, a5, a6, a7, a8, Z, cx, a9, y, ba int32
	var cy, bb, F, G, cz, cA, cB, aa, bc, cC, cD, bd, ab, ac, cE, cF int32
	var H, l, be, ad, h, cG, ae, cH, cI, cJ, z, cK, af, cL, cM, bf int32
	var cN, cO, ag, bg, s, bh, cP, bi, bj, cQ, bk, cR, A, cS, cT, cU int32
	var cV, cW, ah, bl, cX, cY, bm, cZ, c0, ai, aj, ak, al, c1, c2, c3 int32
	var bn, am, c4, k, n int64
	_, _, _, _, _, _ = bs, bv, ci, cD, cY, c1
	an = 0
	o = m.G0
	c = o + -64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	if j != 0 {
		goto x
	}
y:
	if l1 == 0 {
		goto z
	}
	ap = l2 + 16
	bn = *(*int64)(unsafe.Add(a, uint32(ap)))
	if bn&-4294967296 == -489626271744 {
		goto A
	}
	bC = m.G0
	d = bC - 16
	m.G0 = d
	am = *(*int64)(unsafe.Add(a, uint32(ap)))
	if am&-4294967296 == -498216206336 {
		goto B
	}
	k = am
C:
	n = k & -4294967296
	if n != -541165879296 {
		goto D
	}
	m.StepsLeft = b - 1
	bH = Fn1778(m, l0, base.I32_wrap_i64(k), 0)
	a = m.M
	b = m.StepsLeft
	i = bH
a:
	m.G0 = d + 16
	p = i
E:
	if p == 0 {
		goto F
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bZ&16 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	b1 = Fn5955(m, p, l0)
	a = m.M
	b = m.StepsLeft
	B = b1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = B
	as = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = at
	if B != 0 {
		u = B
		goto h
	}
	ai = at
	aj = 0
	ak = as
i:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ai
	al = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if al != 0 {
		goto I
	}
J:
	m.G0 = c - -64
	m.StepsLeft = b
	return aj
x:
	bo = 8509105
	bp = 0
	bq = o + -4
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(br) <= uint32(ao) {
		goto K
	}
L:
	bs = 4
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+4))))
	t = bt + ao*40
	bu = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(bo))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+4)), uint32(bp))
	bv = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+8)), uint32(bq))
	bw = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+32)), uint32(bw))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+24)), uint32(bu))
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	by = bx + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(by))
	goto y
K:
	m.StepsLeft = b - 1
	Fn5250(m, j)
	a = m.M
	b = m.StepsLeft
	goto L
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o + -36
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25380888
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if au&64 != 0 {
		goto M
	}
	v = b3
N:
	e = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if au&1024 != 0 {
		goto O
	}
	if e != 0 {
		goto P
	}
	g = an
Q:
	if e == g {
		s = e
		goto b
	}
	if uint32(g) < 25 {
		ab = 1
		goto j
	}
	if 1073741823 <= uint32(g) {
		goto R
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+1308)))
	if ct != 1 {
		goto c
	}
	Y = (g + 7) & 2147483640
	if 1024 < uint32(Y) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = a1 + Y
	if uint32(cu) < uint32(a2) {
		goto S
	}
	a5 = a1
	a6 = a2
T:
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	F = a5
	G = 1
f:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch cz - 2 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	ab = 1
j:
	ac = ab
l:
	if ac == 0 {
		A = 0
		goto d
	}
	if e != 0 {
		goto W
	}
X:
	s = g
b:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cP = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if cP == s {
		goto Y
	}
	bi = 0
	m.StepsLeft = b - 1
	bj = Fn5992(m, c, l0, s)
	a = m.M
	b = m.StepsLeft
	if bj == bi {
		A = bi
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(bj) | -489626271744
Z:
	A = 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25380888
	cS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch cU - 2 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ai = c0
	aj = A
	ak = cZ
	goto i
z:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[35])))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+2112))
	B = bB
	goto H
A:
	p = base.I32_wrap_i64(bn)
	goto E
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[35])))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+1300))
	i = bX
	goto a
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	i = 0
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bD
	m.StepsLeft = b - 1
	bE = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto ad
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	k = c4
	goto C
ae:
	if uint64(k) <= 18446743528248705023 {
		goto af
	}
	if n <= -493921239041 {
		goto ag
	}
	if n != -493921239040 {
		goto ah
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bM
	m.StepsLeft = b - 1
	bN = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	i = bN
	goto a
D:
	if n != -489626271744 {
		goto ae
	}
	i = base.I32_wrap_i64(k)
	goto a
af:
	m.StepsLeft = b - 1
	bI = Fn1790(m, l0, base.F64_reinterpret_i64(k), 10)
	a = m.M
	b = m.StepsLeft
	i = bI
	goto a
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[35])))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+2112))
	i = bS
	goto a
ag:
	if n == -532575944704 {
		goto ac
	}
	if n != -515396075520 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[35])))
	if base.I32_wrap_i64(k) != 0 {
		goto ai
	}
	aq = 544
aj:
	bL = *(*int32)(unsafe.Add(a, uint32(bK+aq)))
	i = bL
	goto a
ai:
	aq = 1876
	goto aj
ah:
	if n != -485331304448 {
		goto n
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ar)
	a = m.M
	b = m.StepsLeft
	i = ar
	goto a
F:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + -16
	ai = bY
	aj = 0
	ak = l0 + 24
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0 + 24
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b0
	u = p
	goto h
M:
	v = u + 8
	goto N
o:
	if l0 != 0 {
		goto ak
	}
al:
	A = 0
	goto d
O:
	if e != 0 {
		goto am
	}
	f = an
an:
	if e == f {
		s = e
		goto b
	}
	aA = 0
	if uint32(f) < 25 {
		P = 1
		goto p
	}
	if 1073741823 <= uint32(f) {
		goto ao
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+1308)))
	if b8 != 1 {
		goto e
	}
	L = (f + 7) & 2147483640
	if 1024 < uint32(L) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = aD + L
	if uint32(b9) < uint32(aE) {
		goto ap
	}
	aH = aD
	aI = aE
aq:
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	C = aH
	D = 1
g:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch ce - 2 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	P = 1
p:
	Q = P
r:
	if Q == 0 {
		A = aA
		goto d
	}
	if e == 0 {
		goto at
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ck != 0 {
		goto au
	}
	R = c
av:
	x = aA
	aQ = e
	S = v
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aR = base.I32_extend8_s(E)
	if aR < 0 {
		goto s
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[41]))))
	if cl == 0 {
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(x+R))) = uint8(aR)
	aS = x + 1
ax:
	aT = 1
	aU = aQ - aT
	if aU != 0 {
		x = aS
		aQ = aU
		S = S + aT
		goto aw
	}
	s = f
	goto b
am:
	av = e
	I = v
	J = e
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if 0 <= aw {
		goto az
	}
aA:
	ax = J + 2
	if 1073741823 <= uint32(ax) {
		goto o
	}
	K = ax
aB:
	ay = 1
	az = av - ay
	if az != 0 {
		av = az
		I = I + ay
		J = K
		goto ay
	}
	f = K
	goto an
az:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[41]))))
	if b4 != 0 {
		K = J
		goto aB
	}
	goto aA
ao:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b5 + aB
	aC = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, aC)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b6 - aB
	Q = aC
	goto r
e:
	if uint32(f) <= 513 {
		goto aC
	}
	m.StepsLeft = b - 1
	w = Fn1061(m, f+9)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	aM = 1
	cd = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(w))), uint32(aM))
	aN = w + 8
	*(*uint8)(unsafe.Add(a, uint32(aN+f))) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = f + aM
	C = aN
	D = 3
	goto g
ap:
	m.StepsLeft = b - 1
	ca = Fn3680(m, q)
	a = m.M
	b = m.StepsLeft
	if ca != 99 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = aF + L
	cb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(cb) < uint32(aG) {
		goto e
	}
	aH = aF
	aI = aG
	goto aq
aC:
	aJ = 2
	m.StepsLeft = b - 1
	aK = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		C = aK
		D = aJ
		goto g
	}
	N = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	aL = Fn5610(m, cc, N, f, N, l0)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		C = aL
		D = aJ
		goto g
	}
	P = N
	goto p
aD:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = 0
	goto r
t:
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	goto q
as:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	O = cg - 8
	aO = 1
	ch = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(aO)))
	if ch != aO {
		goto q
	}
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	aP = O
	goto t
ar:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aP = cf
	goto t
at:
	s = f
	goto b
au:
	R = cj
	goto av
s:
	T = x + R
	cm = 37
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cm)
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(E&15)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>4))+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(co)
	aS = x + 3
	goto ax
P:
	U = v
	aV = e
	V = e
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if uint32(W) <= 127 {
		goto aF
	}
aG:
	if uint32(W) < 256 {
		goto aH
	}
	aW = 5
aI:
	aX = aW + V
	if 1073741823 <= uint32(aX) {
		goto o
	}
	X = aX
aJ:
	aY = aV - 1
	if aY != 0 {
		U = U + 2
		aV = aY
		V = X
		goto aE
	}
	g = X
	goto Q
aF:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[41]))))
	if cp != 0 {
		X = V
		goto aJ
	}
	goto aG
aH:
	aW = 2
	goto aI
R:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cq + aZ
	a0 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, a0)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cr - aZ
	ac = a0
	goto l
c:
	if uint32(g) <= 513 {
		goto aK
	}
	m.StepsLeft = b - 1
	y = Fn1061(m, g+9)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	ba = 1
	cy = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y))), uint32(ba))
	bb = y + 8
	*(*uint8)(unsafe.Add(a, uint32(bb+g))) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g + ba
	F = bb
	G = 3
	goto f
S:
	m.StepsLeft = b - 1
	cv = Fn3680(m, r)
	a = m.M
	b = m.StepsLeft
	if cv != 99 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	a4 = a3 + Y
	cw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(cw) < uint32(a4) {
		goto c
	}
	a5 = a3
	a6 = a4
	goto T
aK:
	a7 = 2
	m.StepsLeft = b - 1
	a8 = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		F = a8
		G = a7
		goto f
	}
	Z = 0
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	a9 = Fn5610(m, cx, Z, g, Z, l0)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		F = a9
		G = a7
		goto f
	}
	ab = Z
	goto j
aL:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = 0
	goto l
u:
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	goto k
V:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aa = cB - 8
	bc = 1
	cC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aa))), base.Ui32(bc)))
	if cC != bc {
		goto k
	}
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	bd = aa
	goto u
U:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bd = cA
	goto u
W:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cF != 0 {
		goto aM
	}
	H = c
aN:
	l = 0
	be = e
	ad = v
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if uint32(h) <= 127 {
		goto aP
	}
	if 255 < uint32(h) {
		goto aQ
	}
aR:
	ae = l + H
	cH = 37
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(ae+2))) = uint8(cI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(ae+1))) = uint8(cJ)
	ag = l + 3
v:
	bg = be - 1
	if bg != 0 {
		l = ag
		be = bg
		ad = ad + 2
		goto aO
	}
	goto X
aM:
	H = cE
	goto aN
aQ:
	z = l + H
	cK = 29989
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(cK)
	af = 15
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(h&af)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(z+5))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>12))+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(z+2))) = uint8(cM)
	bf = 4
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(bf)%32))&af)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(z+bf))) = uint8(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>8)&af)+uint32(_consts[42]))))
	*(*uint8)(unsafe.Add(a, uint32(z+3))) = uint8(cO)
	ag = l + 6
	goto v
aP:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[41]))))
	if cG == 0 {
		goto aR
	}
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(h)
	ag = l + 1
	goto v
Y:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(bh) | -489626271744
	goto Z
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cQ + bk
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cR - bk
	goto al
w:
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	goto m
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ah = cW - 8
	bl = 1
	cX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ah))), base.Ui32(bl)))
	if cX != bl {
		goto m
	}
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)))))
	bm = ah
	goto w
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bm = cV
	goto w
I:
	c1 = 8
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+8))))
	c3 = c2 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al)+8)), uint32(c3))
	goto J
}
func Fn2497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, by, A, al, x, i, bz, bA, bB, bC, am, an, bD, ao, ap, H int32
	var j, bE, bF, I, bG, bH, bI, aq, ar, bJ, J, bK, bL, bM, as, B int32
	var bN, at, K, au, L, av, N, aw, bO, ax, ay, az, aA, d, bP, l int32
	var bQ, bR, bS, bT, bU, bV, bW, aB, bX, bY, bZ, b0, b1, O, b2, b3 int32
	var s, y, e, b4, b5, b6, b7, aC, aD, b8, aE, aF, P, k, b9, ca int32
	var Q, cb, cc, cd, aG, aH, ce, R, cf, cg, ch, aI, C, ci, aJ, S int32
	var aK, T, aL, U, aM, cj, aN, aO, aP, aQ, f, ck, n, cl, cm, cn int32
	var co, cp, cq, cr, aR, cs, ct, cu, cv, cw, V, cx, cy, D, cz, aS int32
	var aT, cA, cB, cC, cD, cE, cF, W, E, o, cG, cH, cI, cJ, aU, aV int32
	var cK, aW, aX, X, c, aY, aZ, g, h, a0, p, Y, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, Z, aa, a9, ba, bb, cL, bc, bd, be, z, q, bf int32
	var bg, bh, bi, ab, bj, ac, bk, ad, bl, bm, bn, ae, bo, bp, bq, af int32
	var br, ag, ah, bs, cM, bt, ai, cN, bu, cO, cP, t, F, cQ, aj, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, u, G, c0, ak, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, bv, da, db, v int32
	var bw, bx, r, dc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bA, bB, bN, bX, b2, b4, b5, b6, ci, cs, cx, cG, cH, cI, db
	w = 2
	if 1073741824 < uint32(l1) {
		v = w
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto p
	}
	bx = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(bx)>>32)) != 0 {
		v = w
		goto c
	}
	s = base.I32_wrap_i64(bx)
	m.StepsLeft = b - 1
	y = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto q
	}
	D = 0
	cz = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cz+172)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	cA = *(*int32)(unsafe.Add(a, uint32(aT)+68))
	if aS != cA {
		W = D
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+968))
	if cC != 0 {
		W = D
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, aT+832)
	a = m.M
	b = m.StepsLeft
	switch D {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return v
a:
	if l1 == 0 {
		goto j
	}
	aY = l1 & 7
	aZ = c + l1<<2
	if uint32(l1) < 8 {
		goto u
	}
	g = aZ
	h = c
	a0 = l1 & 2147483640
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
	a1 = 16
	*(*int64)(unsafe.Add(a, uint32(g+a1))) = r
	*(*int32)(unsafe.Add(a, uint32(h+12))) = p
	a2 = 24
	*(*int64)(unsafe.Add(a, uint32(g+a2))) = r
	*(*int32)(unsafe.Add(a, uint32(h+a1))) = p
	a3 = 32
	*(*int64)(unsafe.Add(a, uint32(g+a3))) = r
	*(*int32)(unsafe.Add(a, uint32(h+20))) = p
	*(*int64)(unsafe.Add(a, uint32(g+40))) = r
	*(*int32)(unsafe.Add(a, uint32(h+a2))) = p
	*(*int64)(unsafe.Add(a, uint32(g+48))) = r
	*(*int32)(unsafe.Add(a, uint32(h+28))) = p
	*(*int64)(unsafe.Add(a, uint32(g+56))) = r
	a4 = h + a3
	a5 = g - -64
	a6 = a0 - Y
	if a6 != 0 {
		g = a5
		h = a4
		a0 = a6
		goto v
	}
	if aY == 0 {
		goto j
	}
	a7 = a5
	a8 = a4
w:
	Z = a7
	aa = a8
	a9 = aY
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 0
	ba = a9 - 1
	if ba != 0 {
		Z = Z + 8
		aa = aa + 4
		a9 = ba
		goto x
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if uint32(l1) < 2 {
		goto y
	}
	bb = base.I32_clz(l1 - 1)
z:
	dc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(bb) | dc&-256 + 256
	if A != 0 {
		goto A
	}
B:
	v = 1
	goto c
p:
	bw = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(bw)>>32)) != 0 {
		v = w
		goto c
	}
	al = base.I32_wrap_i64(bw)
	m.StepsLeft = b - 1
	x = Fn1061(m, al)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		v = w
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = 48
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(al)))
	bC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	am = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(bC) < uint32(am) {
		c = x
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	bD = *(*int32)(unsafe.Add(a, uint32(an)+968))
	if bD != 0 {
		c = x
		goto a
	}
	ao = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if ap == -1 {
		goto C
	}
	H = ap
D:
	if uint32(ao) < uint32(H) {
		c = x
		goto a
	}
	j = an + 832
	bE = 5
	bF = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(bF+172)))
	bG = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+968))
	if bH != 0 {
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(aq)
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(ao) | base.I64_extend_i32_u(H)<<32
	if bI == ar {
		goto E
	}
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(bZ)
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if b0 != 99 {
		goto f
	}
F:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(bE))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	O = *(*int32)(unsafe.Add(a, uint32(b1)+68))
	b2 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(O)+1260)), base.Ui32(int32(2))))
	b3 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O)+1276)), uint32(b3))
	m.StepsLeft = b - 1
	Fn7353(m, O)
	a = m.M
	b = m.StepsLeft
f:
	c = x
	goto a
C:
	H = am
	goto D
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(bJ)+68))
	if J != I {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+968))
	if bL&-2 == 2 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)+112))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+3668)) = uint8(as)
	B = *(*int32)(unsafe.Add(a, uint32(J)+112))
	bN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(B)+4020)), base.Ui32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(B)+944))
	if at == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(B)+940))
	au = at << 2
	L = au - 4
	av = 28
	if L&av != av {
		goto G
	}
	aA = K
H:
	if uint32(L) < 28 {
		goto l
	}
	d = aA
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(bP)+2316)) = uint8(l)
	bQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2316)) = uint8(l)
	bR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(bR)+2316)) = uint8(l)
	bS = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(bS)+2316)) = uint8(l)
	bT = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(bT)+2316)) = uint8(l)
	bU = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint8)(unsafe.Add(a, uint32(bU)+2316)) = uint8(l)
	bV = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint8)(unsafe.Add(a, uint32(bV)+2316)) = uint8(l)
	bW = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(bW)+2316)) = uint8(l)
	aB = d + 32
	if aB != K+au {
		d = aB
		goto I
	}
l:
	bX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B)+4020)), base.Ui32(int32(1))))
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if bY == 99 {
		goto F
	}
	goto f
k:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
G:
	N = K
	aw = 0 - (int32(uint32(L)>>2)+1)&7
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(bO)+2316)) = uint8(ax)
	ay = N + 4
	az = aw + ax
	if az != 0 {
		N = ay
		aw = az
		goto J
	}
	aA = ay
	goto H
q:
	b4 = 48
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	b6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e)+48)), base.Ui32(s)))
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(b7) < uint32(aC) {
		c = y
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)+968))
	if b8 != 0 {
		c = y
		goto a
	}
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aF == -1 {
		goto K
	}
	P = aF
L:
	if uint32(aE) < uint32(P) {
		c = y
		goto a
	}
	k = aD + 832
	b9 = 5
	ca = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ca+172)))
	cb = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+968))
	if cc != 0 {
		goto g
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+2349)) = uint16(aG)
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2348)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(k)+2351)) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint32(k)+2340)) = base.I64_extend_i32_u(aE) | base.I64_extend_i32_u(P)<<32
	if cd == aH {
		goto M
	}
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2316)) = uint8(cu)
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if cv != 99 {
		goto g
	}
N:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+3196)), uint32(b9))
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(cw)+68))
	cx = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(V)+1260)), base.Ui32(int32(2))))
	cy = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+1276)), uint32(cy))
	m.StepsLeft = b - 1
	Fn7353(m, V)
	a = m.M
	b = m.StepsLeft
g:
	c = y
	goto a
K:
	P = aC
	goto L
M:
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(ce)+68))
	if R != Q {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+968))
	if cg&-2 == 2 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)+112))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(ch)+3668)) = uint8(aI)
	C = *(*int32)(unsafe.Add(a, uint32(R)+112))
	ci = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+944))
	if aJ == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(C)+940))
	aK = aJ << 2
	T = aK - 4
	aL = 28
	if T&aL != aL {
		goto O
	}
	aQ = S
P:
	if uint32(T) < 28 {
		goto n
	}
	f = aQ
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(ck)+2316)) = uint8(n)
	cl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(cl)+2316)) = uint8(n)
	cm = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(cm)+2316)) = uint8(n)
	cn = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(cn)+2316)) = uint8(n)
	co = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(co)+2316)) = uint8(n)
	cp = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(cp)+2316)) = uint8(n)
	cq = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(cq)+2316)) = uint8(n)
	cr = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(cr)+2316)) = uint8(n)
	aR = f + 32
	if aR != S+aK {
		f = aR
		goto Q
	}
n:
	cs = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C)+4020)), base.Ui32(int32(1))))
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+3196))))
	if ct == 99 {
		goto N
	}
	goto g
m:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
O:
	U = S
	aM = 0 - (int32(uint32(T)>>2)+1)&7
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(cj)+2316)) = uint8(aN)
	aO = U + 4
	aP = aM + aN
	if aP != 0 {
		U = aO
		aM = aP
		goto R
	}
	aQ = aO
	goto P
h:
	if E == 0 {
		v = w
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = 48
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	cI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(o)+48)), base.Ui32(s)))
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if uint32(cJ) < uint32(aU) {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	cK = *(*int32)(unsafe.Add(a, uint32(aV)+968))
	if cK != 0 {
		goto i
	}
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+48))))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+68))
	if aX == -1 {
		goto S
	}
	X = aX
T:
	if uint32(aW) < uint32(X) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3485(m, aV+832, o, 5, aW, X)
	a = m.M
	b = m.StepsLeft
i:
	c = E
	goto a
e:
	E = W
	goto h
r:
	m.StepsLeft = b - 1
	cF = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	W = cF
	goto e
t:
	m.StepsLeft = b - 1
	cE = Fn1064(m, D, s)
	a = m.M
	b = m.StepsLeft
	E = cE
	goto h
s:
	m.StepsLeft = b - 1
	cD = Fn1063(m, s, 1)
	a = m.M
	b = m.StepsLeft
	E = cD
	goto h
S:
	X = aU
	goto T
u:
	a7 = aZ
	a8 = c
	goto w
y:
	bb = 32
	goto z
A:
	cL = m.G1
	bc = cL + 172
	bd = 32 - by
	be = int32(1) << (uint(bd) % 32)
	z = A
	q = A + be<<2
	bf = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bg) < 2 {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bi = 32 - bh
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bj = bg & -2
	ac = int32(uint32(bj) >> (uint(bh) % 32))
	bk = 2
	ad = ab + ac<<(uint(bk)%32)
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(bl) < uint32(bk) {
		goto V
	}
	bn = -1
	ae = 1
	bo = ad
	bp = ac
	bq = bl
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq | af
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = (ae + bp) & int32(int64(bn<<(uint(bi)%32))^int64(bn))
	ah = br + ag<<2
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(af) < uint32(bs) {
		ae = ae + af
		bo = ah
		bp = ag
		bq = bs
		goto W
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bt = ah
	ai = br + int32(1)<<(uint(32-cM)%32)<<2 + ag<<3
X:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bj
	cN = *(*int32)(unsafe.Add(a, uint32(q)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(cP) < 2 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if t == 0 {
		goto d
	}
	F = t & -1048576
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if cQ != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)+32))
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)+8))))
	if cR == 0 {
		goto d
	}
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(cS)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto d
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if cT == 1 {
		goto Y
	}
Z:
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, cX, t, cZ)
	a = m.M
	b = m.StepsLeft
d:
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if u == 0 {
		goto b
	}
	G = u & -1048576
	c0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if c0 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(G)+32))
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	if c1 == 0 {
		goto b
	}
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(c2)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto b
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if c3 == 1 {
		goto aa
	}
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, c7, u, c9)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	bv = bf + 1
	if bv != be {
		z = z + 4
		q = q + 8
		bf = bv
		goto U
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(da)+48)), base.Ui32(int32(12)<<(uint(bd)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto B
V:
	if ab != 0 {
		goto ab
	}
	bm = 0
ac:
	bt = ad
	ai = ab + bm<<2 + ac<<3
	goto X
ab:
	bm = int32(1) << (uint(bi) % 32)
	goto ac
Y:
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+68))
	cW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cV != cW {
		goto d
	}
	goto Z
aa:
	c4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+68))
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if c5 != c6 {
		goto b
	}
	goto o
	goto o
}
func Fn2661(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aY, c, v, I, J, K, w, aZ, x, a0, L, a1, a2, g, N int32
	var O, P, a3, Q, R, a4, a5, S, i, T, U, V, W, a6, X, Y int32
	var a7, a8, Z, j, y, z, aa, a9, ba, bb, bc, bd, ab, be, ac, ad int32
	var bf, bg, bh, ae, bi, bj, af, bk, bl, bm, ag, bn, bo, ah, bp, bq int32
	var br, ai, bs, bt, aj, ak, bu, al, am, bv, an, bw, ao, ap, bx, aq int32
	var ar, by, as, bz, at, bA, au, av, bB, aw, bC, bD, h, ax, ay, az int32
	var bE, aA, aB, bF, bG, aC, k, aD, aE, aF, aG, bH, aH, aI, bI, bJ int32
	var aJ, l, bK, aK, bL, aL, A, n, B, o, p, aM, aN, aO, bM, bN int32
	var bO, r, bP, q, s, bQ, bR, t, C, D, E, bS, bT, F, bU, bV int32
	var e, aP, aQ, aR, aS, bW, bX, bY, aT, d, bZ, b0, aU, aV, aW, G int32
	var b1, u, b2 int32
	var H, b3, aX, b4, b5, b6 int64
	f = 0
	aY = m.G0
	c = aY - 128
	m.G0 = c
	H = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = H
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = v
	I = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	J = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	K = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	x = 16
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c + x
	a0 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w + x
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aZ
	L = l0 + 628
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b3 = *(*int64)(unsafe.Add(a, uint32(L+a1<<5)))
	a2 = m.G0
	g = a2 - x
	m.G0 = g
	N = l0 + 948
	O = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if O != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	a4 = Fn3324(m, N, g+14, 2)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto h
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	S = a5
i:
	if S&255 == 15 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
h:
	j = 0
b:
	m.G0 = g + 16
	if j == 0 {
		d = f
		goto a
	}
	y = l0 + 624
	z = l0 + 948
	aa = j
	aX = b3
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a9 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bc = Fn3324(m, z, c+15, 1)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		d = f
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bd + ab
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (be - ab) & 3
m:
	m.StepsLeft = b - 1
	ac = Fn2685(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		d = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ad == bf {
		goto n
	}
	ae = ad
o:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(bi+ae<<2))) = aa
	bj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bj + 1
	af = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if af == bk {
		goto p
	}
	ag = af
q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(bn+ag<<2))) = ac
	bo = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bo + 1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ah == bp {
		goto r
	}
	ai = ah
s:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint32)(unsafe.Add(a, uint32(bs+ai<<2))) = uint32(aX)
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bt + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aj != 0 {
		goto t
	}
	am = c + 127
	m.StepsLeft = b - 1
	bv = Fn3324(m, z, am, 1)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		d = f
		goto a
	}
	an = am
u:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bw == 31 {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bK + aK
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bL - aK) & 3
	aL = 0
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if A-1 < 0 {
		d = f
		goto a
	}
	n = A<<2 - 4
	B = A
	o = aL
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = B - 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aM) <= uint32(p) {
		G = aM
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(aN) <= uint32(p) {
		G = aN
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(aO) <= uint32(p) {
		G = aO
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+n)))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+96))
	r = *(*int32)(unsafe.Add(a, uint32(bO+n)))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	q = *(*int32)(unsafe.Add(a, uint32(bP+n)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if uint32(bQ) <= 27 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D = (0-C)&7 + C
	E = D + 28
	bS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(bS) < uint32(E))|base.B2i32(uint32(E) < uint32(C)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	if D != 0 {
		e = D
		goto f
	}
e:
	m.StepsLeft = b - 1
	bT = Fn2611(m, s, 28)
	a = m.M
	b = m.StepsLeft
	F = bT
z:
	if F != 0 {
		e = F
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+73)) = uint8(bV)
	d = 0
a:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if K != aU {
		goto A
	}
B:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if J != aV {
		goto C
	}
D:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if I != aW {
		goto E
	}
F:
	m.G0 = c + 128
	m.StepsLeft = b
	return d
d:
	b1 = m.G0
	u = b1 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u))) = B - 1
	m.StepsLeft = b - 1
	b2 = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = b2
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = 0
	T = 1
	m.StepsLeft = b - 1
	U = Fn2649(m, l0, i, l1, T, i, T)
	a = m.M
	b = m.StepsLeft
	if U == i {
		j = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if V != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a7 = Fn3324(m, N, g+15, 2)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		j = i
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	Z = a8
H:
	if Z != 16 {
		goto I
	}
	j = U
	goto b
g:
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = O - P
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Q = (a3 + P) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(R)
	S = R
	goto i
G:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = V - W
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	X = (a6 + W) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+X<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(Y)
	Z = Y
	goto H
I:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	j = i
	goto b
l:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y+(ba+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bb)
	goto m
n:
	m.StepsLeft = b - 1
	bg = Fn11117(m, c+92, 8, 32)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		d = f
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ae = bh
	goto o
p:
	m.StepsLeft = b - 1
	bl = Fn11117(m, c+60, 8, 32)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		d = f
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ag = bm
	goto q
r:
	m.StepsLeft = b - 1
	bq = Fn11117(m, c+28, 8, 32)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		d = f
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ai = br
	goto s
t:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aj - ak
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	al = (bu + ak) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = al
	an = y + al<<5
	goto u
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ao != 0 {
		goto J
	}
	ar = c + 127
	m.StepsLeft = b - 1
	by = Fn3324(m, z, ar, 1)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		d = f
		goto a
	}
	as = ar
K:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bz != 30 {
		goto L
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b4 = *(*int64)(unsafe.Add(a, uint32(L+bC<<5)))
	bD = m.G0
	h = bD - 16
	m.G0 = h
	ax = l0 + 948
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ay != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bF = Fn3324(m, ax, h+14, 2)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto N
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	aC = bG
O:
	if aC&255 == 15 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
N:
	l = 0
c:
	m.G0 = h + 16
	if l != 0 {
		aa = l
		aX = b4
		goto k
	}
	d = f
	goto a
J:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ao - ap
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aq = (bx + ap) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aq
	as = y + aq<<5
	goto K
L:
	at = l0 + 756
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bA + au
	av = l0 + 752
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = (bB - au) & 3
	m.StepsLeft = b - 1
	aw = Fn2685(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		aL = aw
		goto w
	}
	d = f
	goto a
P:
	k = 0
	aD = 1
	m.StepsLeft = b - 1
	aE = Fn2649(m, l0, k, l1, aD, k, aD)
	a = m.M
	b = m.StepsLeft
	if aE == k {
		l = k
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aF != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bI = Fn3324(m, ax, h+15, 2)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		l = k
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	aJ = bJ
R:
	if aJ != 16 {
		goto S
	}
	l = aE
	goto c
M:
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ay - az
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aA = (bE + az) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aA<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(aB)
	aC = aB
	goto O
Q:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aF - aG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aH = (bH + aG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aH<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(aI)
	aJ = aI
	goto R
S:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	l = k
	goto c
T:
	d = e
	goto a
f:
	if q != 0 {
		goto U
	}
	aP = o
V:
	if r != 0 {
		goto W
	}
	aQ = aP
X:
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(aQ)+4)))
	if q != 0 {
		goto Y
	}
	aR = r
Z:
	if o != 0 {
		goto aa
	}
	aS = aR
ab:
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(aS)+8)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = b5 | b6<<32
	bW = 1049
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bW)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bY = bX & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bN
	if aT < p {
		n = n - 4
		B = p
		o = e
		goto x
	}
	goto T
y:
	m.StepsLeft = b - 1
	bR = Fn2612(m, s, 28)
	a = m.M
	b = m.StepsLeft
	F = bR
	goto z
U:
	aP = q
	goto V
W:
	aQ = r
	goto X
Y:
	aR = q
	goto Z
aa:
	aS = o
	goto ab
A:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto F
}
func Fn2849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aY, c, v, I, J, K, w, aZ, x, a0, L, a1, a2, g, N int32
	var O, P, a3, Q, R, a4, a5, S, i, T, U, V, W, a6, X, Y int32
	var a7, a8, Z, j, y, z, aa, a9, ba, bb, bc, bd, ab, be, ac, ad int32
	var bf, bg, bh, ae, bi, bj, af, bk, bl, bm, ag, bn, bo, ah, bp, bq int32
	var br, ai, bs, bt, aj, ak, bu, al, am, bv, an, bw, ao, ap, bx, aq int32
	var ar, by, as, bz, at, bA, au, av, bB, aw, bC, bD, h, ax, ay, az int32
	var bE, aA, aB, bF, bG, aC, k, aD, aE, aF, aG, bH, aH, aI, bI, bJ int32
	var aJ, l, bK, aK, bL, aL, A, n, B, o, p, aM, aN, aO, bM, bN int32
	var bO, r, bP, q, s, bQ, bR, t, C, D, E, bS, bT, F, bU, bV int32
	var e, aP, aQ, aR, aS, bW, bX, bY, aT, d, bZ, b0, aU, aV, aW, G int32
	var b1, u, b2 int32
	var H, b3, aX, b4, b5, b6 int64
	f = 0
	aY = m.G0
	c = aY - 128
	m.G0 = c
	H = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = H
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = v
	I = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	J = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	K = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	x = 16
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c + x
	a0 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w + x
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aZ
	L = l0 + 628
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b3 = *(*int64)(unsafe.Add(a, uint32(L+a1<<5)))
	a2 = m.G0
	g = a2 - x
	m.G0 = g
	N = l0 + 948
	O = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if O != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	a4 = Fn3351(m, N, g+14, 2)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto h
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	S = a5
i:
	if S&255 == 15 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
h:
	j = 0
b:
	m.G0 = g + 16
	if j == 0 {
		d = f
		goto a
	}
	y = l0 + 624
	z = l0 + 948
	aa = j
	aX = b3
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a9 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bc = Fn3351(m, z, c+15, 1)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		d = f
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bd + ab
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (be - ab) & 3
m:
	m.StepsLeft = b - 1
	ac = Fn2870(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		d = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ad == bf {
		goto n
	}
	ae = ad
o:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(bi+ae<<2))) = aa
	bj = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bj + 1
	af = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if af == bk {
		goto p
	}
	ag = af
q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(bn+ag<<2))) = ac
	bo = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bo + 1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ah == bp {
		goto r
	}
	ai = ah
s:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*uint32)(unsafe.Add(a, uint32(bs+ai<<2))) = uint32(aX)
	bt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bt + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aj != 0 {
		goto t
	}
	am = c + 127
	m.StepsLeft = b - 1
	bv = Fn3351(m, z, am, 1)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		d = f
		goto a
	}
	an = am
u:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bw == 31 {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bK + aK
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bL - aK) & 3
	aL = 0
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if A-1 < 0 {
		d = f
		goto a
	}
	n = A<<2 - 4
	B = A
	o = aL
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = B - 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(aM) <= uint32(p) {
		G = aM
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(aN) <= uint32(p) {
		G = aN
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(aO) <= uint32(p) {
		G = aO
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+n)))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+96))
	r = *(*int32)(unsafe.Add(a, uint32(bO+n)))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	q = *(*int32)(unsafe.Add(a, uint32(bP+n)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if uint32(bQ) <= 27 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D = (0-C)&7 + C
	E = D + 28
	bS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(bS) < uint32(E))|base.B2i32(uint32(E) < uint32(C)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	if D != 0 {
		e = D
		goto f
	}
e:
	m.StepsLeft = b - 1
	bT = Fn2611(m, s, 28)
	a = m.M
	b = m.StepsLeft
	F = bT
z:
	if F != 0 {
		e = F
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+73)) = uint8(bV)
	d = 0
a:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if K != aU {
		goto A
	}
B:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if J != aV {
		goto C
	}
D:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if I != aW {
		goto E
	}
F:
	m.G0 = c + 128
	m.StepsLeft = b
	return d
d:
	b1 = m.G0
	u = b1 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(u))) = B - 1
	m.StepsLeft = b - 1
	b2 = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = b2
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = 0
	T = 1
	m.StepsLeft = b - 1
	U = Fn2838(m, l0, i, l1, T, i, T)
	a = m.M
	b = m.StepsLeft
	if U == i {
		j = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if V != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a7 = Fn3351(m, N, g+15, 2)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		j = i
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	Z = a8
H:
	if Z != 16 {
		goto I
	}
	j = U
	goto b
g:
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = O - P
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Q = (a3 + P) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(R)
	S = R
	goto i
G:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = V - W
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	X = (a6 + W) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+X<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(Y)
	Z = Y
	goto H
I:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	j = i
	goto b
l:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y+(ba+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bb)
	goto m
n:
	m.StepsLeft = b - 1
	bg = Fn11117(m, c+92, 8, 32)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		d = f
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ae = bh
	goto o
p:
	m.StepsLeft = b - 1
	bl = Fn11117(m, c+60, 8, 32)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		d = f
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ag = bm
	goto q
r:
	m.StepsLeft = b - 1
	bq = Fn11117(m, c+28, 8, 32)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		d = f
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ai = br
	goto s
t:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aj - ak
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	al = (bu + ak) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = al
	an = y + al<<5
	goto u
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ao != 0 {
		goto J
	}
	ar = c + 127
	m.StepsLeft = b - 1
	by = Fn3351(m, z, ar, 1)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		d = f
		goto a
	}
	as = ar
K:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bz != 30 {
		goto L
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b4 = *(*int64)(unsafe.Add(a, uint32(L+bC<<5)))
	bD = m.G0
	h = bD - 16
	m.G0 = h
	ax = l0 + 948
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ay != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bF = Fn3351(m, ax, h+14, 2)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto N
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	aC = bG
O:
	if aC&255 == 15 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn2644(m, l0, 268, 0)
	a = m.M
	b = m.StepsLeft
N:
	l = 0
c:
	m.G0 = h + 16
	if l != 0 {
		aa = l
		aX = b4
		goto k
	}
	d = f
	goto a
J:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ao - ap
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aq = (bx + ap) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aq
	as = y + aq<<5
	goto K
L:
	at = l0 + 756
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bA + au
	av = l0 + 752
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = (bB - au) & 3
	m.StepsLeft = b - 1
	aw = Fn2870(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		aL = aw
		goto w
	}
	d = f
	goto a
P:
	k = 0
	aD = 1
	m.StepsLeft = b - 1
	aE = Fn2838(m, l0, k, l1, aD, k, aD)
	a = m.M
	b = m.StepsLeft
	if aE == k {
		l = k
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aF != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bI = Fn3351(m, ax, h+15, 2)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		l = k
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	aJ = bJ
R:
	if aJ != 16 {
		goto S
	}
	l = aE
	goto c
M:
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ay - az
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aA = (bE + az) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aA<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(aB)
	aC = aB
	goto O
Q:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aF - aG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aH = (bH + aG) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aH<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(aI)
	aJ = aI
	goto R
S:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 261, 0)
	a = m.M
	b = m.StepsLeft
	l = k
	goto c
T:
	d = e
	goto a
f:
	if q != 0 {
		goto U
	}
	aP = o
V:
	if r != 0 {
		goto W
	}
	aQ = aP
X:
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(aQ)+4)))
	if q != 0 {
		goto Y
	}
	aR = r
Z:
	if o != 0 {
		goto aa
	}
	aS = aR
ab:
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(aS)+8)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = b5 | b6<<32
	bW = 1049
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bW)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bY = bX & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bN
	if aT < p {
		n = n - 4
		B = p
		o = e
		goto x
	}
	goto T
y:
	m.StepsLeft = b - 1
	bR = Fn2612(m, s, 28)
	a = m.M
	b = m.StepsLeft
	F = bR
	goto z
U:
	aP = q
	goto V
W:
	aQ = r
	goto X
Y:
	aR = q
	goto Z
aa:
	aS = o
	goto ab
A:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto B
C:
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
	goto D
E:
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto F
}
func Fn3072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, s, J, ar, K, L, N, n, O, e, as, at, au, av, P int32
	var t, aw, ax, ay, az, u, aA, aB, Q, R, o, d, i, aC, aD, k int32
	var f, aE, aF, S, aG, T, U, j, aH, aI, p, aJ, q, aK, aL, aM int32
	var aN, l, aO, aP, aQ, aR, v, V, aS, aT, aU, aV, aW, W, aX, aY int32
	var X, Y, aZ, g, w, a0, x, Z, a1, a2, a3, aa, a4, a5, ab, a6 int32
	var y, ac, a7, a8, a9, ad, ba, bb, ae, bc, bd, z, be, bf, bg, A int32
	var af, bh, bi, bj, ag, bk, bl, bm, B, bn, r, bo, h, ah, bp, bq int32
	var br, ai, bs, aj, bt, bu, bv, C, bw, ak, bx, by, bz, al, bA, bB int32
	var bC, D, bD, bE, am, an, ao, E, ap, bF, bG, bH, aq, bI, bJ, bK int32
	var F, G, bL, c, bM, bN int32
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if I != 0 {
		goto k
	}
	N = H
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = n + 5
	if O < 0 {
		goto b
	}
	e = l0 + 12
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(at-n) <= 4 {
		goto m
	}
	P = O
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	t = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = aw + t
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = 106
	*(*uint8)(unsafe.Add(a, uint32(ax+n))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	u = az + t
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = u
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(aA) < uint32(u) {
		goto o
	}
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aB+n)+1)) = as - N
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q == 0 {
		c = t
		goto a
	}
	R = 0
	o = R
	d = Q
	i = R
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch aC - 1034 {
	case 0, 1, 2, 8, 9, 10, 11:
		goto h
	default:
	case 63:
		goto q
	}
	z = 0
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	bf = Fn2985(m, l0, be)
	a = m.M
	b = m.StepsLeft
	if bf == z {
		c = z
		goto a
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bg != 1024 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = A + 1
	if af < 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == bh {
		goto r
	}
	ag = af
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = 109
	*(*uint8)(unsafe.Add(a, uint32(bk+A))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	B = bm + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = B
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(B) <= uint32(bn) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = B
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o&1 != 0 {
		goto t
	}
	ak = h + 5
	if ak < 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bx-h) <= 4 {
		goto u
	}
	al = ak
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = 107
	*(*uint8)(unsafe.Add(a, uint32(bA+h))) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	D = bC - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = D
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bD) < uint32(D) {
		goto w
	}
x:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bE+h)+1)) = i
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if am != 0 {
		goto y
	}
	m.StepsLeft = b
	return 1
k:
	s = I
	J = H
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	K = J + base.B2i32(ar == 1097)
	L = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if L != 0 {
		s = L
		J = K
		goto z
	}
	N = K
	goto l
c:
	m.StepsLeft = b
	return 0
b:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(bM)+74)) = uint8(bN)
	goto c
m:
	m.StepsLeft = b - 1
	au = Fn11124(m, e, 5, 128)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = av + 5
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	goto p
a:
	m.StepsLeft = b
	return c
A:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = E + 1
	if ap < 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == bF {
		goto B
	}
	aq = ap
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = 226
	*(*uint8)(unsafe.Add(a, uint32(bI+E))) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	F = 1
	G = bK - F
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = G
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(G) <= uint32(bL) {
		c = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = G
	c = F
	goto a
e:
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if an != 0 {
		goto D
	}
	goto A
h:
	r = 0
	m.StepsLeft = b - 1
	bo = Fn3021(m, l0, d, r, r)
	a = m.M
	b = m.StepsLeft
	if bo == r {
		c = r
		goto a
	}
	goto i
q:
	if o&1 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aD = Fn3000(m, l0, base.F64_convert_i32_u(i))
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		goto c
	}
E:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if aE != 1 {
		j = f
		goto f
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aF != 1028 {
		j = 0
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if aG != 1030 {
		j = 0
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if uint32(T-536870917) < 3 {
		goto F
	}
	U = 0
G:
	j = U
f:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	aI = Fn2985(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		c = f
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	aJ = Fn3021(m, l0, k, p, p)
	a = m.M
	b = m.StepsLeft
	if aJ == p {
		g = p
		goto d
	}
	if uint32(j) < 2 {
		g = 1
		goto d
	}
	if j != 3 {
		goto H
	}
	l = 0
	aO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	m.StepsLeft = b - 1
	aR = Fn3021(m, l0, aQ, l, l)
	a = m.M
	b = m.StepsLeft
	if aR == l {
		g = l
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = v + 1
	if V < 0 {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == aU {
		goto J
	}
	W = V
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = 231
	*(*uint8)(unsafe.Add(a, uint32(aX+v))) = uint8(aY)
	X = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(Y) <= uint32(aZ) {
		g = X
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = Y
	g = X
d:
	w = g
j:
	if w == 0 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn3056(m, l0, j)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = x + 2
	if Z < 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(a1-x) <= 1 {
		goto L
	}
	aa = Z
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aa
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = 1000
	*(*uint16)(unsafe.Add(a, uint32(a4+x))) = uint16(a5)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(a6) < uint32(ab) {
		goto N
	}
O:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = y + 2
	if ac < 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(a7-y) <= 1 {
		goto P
	}
	ad = ac
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = 1000
	*(*uint16)(unsafe.Add(a, uint32(ba+y))) = uint16(bb)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bc) < uint32(ae) {
		goto R
	}
S:
	m.StepsLeft = b - 1
	bd = Fn3057(m, l0)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		c = f
		goto a
	}
	goto e
F:
	U = T - 536870916
	goto G
H:
	q = 0
	aK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	m.StepsLeft = b - 1
	aN = Fn3021(m, l0, aM, q, q)
	a = m.M
	b = m.StepsLeft
	if aN == q {
		g = q
		goto d
	}
	w = 1
	goto j
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(aS)+74)) = uint8(aT)
	w = 0
	goto j
J:
	m.StepsLeft = b - 1
	aV = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		g = l
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = aW + 1
	goto K
L:
	m.StepsLeft = b - 1
	a2 = Fn11124(m, e, 2, 128)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		c = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = a3 + 2
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ab
	goto O
P:
	m.StepsLeft = b - 1
	a8 = Fn11124(m, e, 2, 128)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		c = f
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = a9 + 2
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ae
	goto S
r:
	m.StepsLeft = b - 1
	bi = Fn11124(m, e, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		c = z
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = bj + 1
	goto s
t:
	ah = h + 1
	if ah < 0 {
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == bp {
		goto T
	}
	ai = ah
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = bs + aj
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bu = 108
	*(*uint8)(unsafe.Add(a, uint32(bt+h))) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	C = bv - aj
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = C
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(C) <= uint32(bw) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = C
	goto e
T:
	m.StepsLeft = b - 1
	bq = Fn11124(m, e, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = br + 1
	goto U
u:
	m.StepsLeft = b - 1
	by = Fn11124(m, e, 5, 128)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = bz + 5
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = D
	goto x
y:
	o = 0
	d = am
	i = i + 1
	goto g
D:
	ao = 1
	o = ao
	d = an
	i = i + ao
	goto g
B:
	m.StepsLeft = b - 1
	bG = Fn11124(m, e, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = bH + 1
	goto C
}
func Fn3178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ac, aP, aQ, p, d, c, ad, i, aR, e, E, F, ae, af, aS, q int32
	var f, ag, ah, aT, G, H, I, r, ai, aj, ak, J, al, am, K, an int32
	var ao, L, j, k, ap, l, n, s, aq, ar, aU, as, t, o, at, au int32
	var u, N, O, P, av, aw, ax, Q, ay, az, R, aA, aB, v, w, S int32
	var T, x, h, U, aC, y, aV, g, aD, aE, aW, V, W, X, z, aF int32
	var aG, aH, Y, aI, aJ, Z, aK, aL, A, aa, B, aM, ab, aN, aO, C int32
	var D int32
	_, _ = aT, aW
	ac = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aP != aQ {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = l1 + 12
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aR&1 != 0 {
		goto n
	}
	if i == 0 {
		goto f
	}
	ar = p & 65535
	if base.B2i32(ar == 0)&base.B2i32(uint32(d) <= uint32(c)) != 0 {
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ar != 0 {
		T = p
		x = c
		goto g
	}
	as = 1
	t = c + as
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	at = base.I32_extend8_s(o)
	if 0 <= at {
		T = at
		x = t
		goto g
	}
	au = o & 224
	if au == 192 {
		goto o
	}
	if o&240 == 224 {
		goto p
	}
	if o&248 != 240 {
		goto a
	}
	u = 3
	N = 65536
	O = ac
	P = 7
h:
	if d-t < u {
		goto a
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if -65 < av {
		goto a
	}
	aw = o & P
	ax = aw << 6
	Q = ax | av&63
	if au == 192 {
		goto q
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	if -65 < ay {
		goto a
	}
	az = Q << 6
	R = az | ay&63
	if O != 0 {
		goto r
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	if -65 < aA {
		goto a
	}
	aB = R << 6
	v = aB
	w = aB | aA&63
	S = R
i:
	if base.B2i32(S&32736 == 864)|base.B2i32(1114111 < uint32(v))|base.B2i32(uint32(w) < uint32(N)) != 0 {
		goto a
	}
	if 65535 < uint32(v) {
		goto s
	}
	T = w
	x = u + t
g:
	if T&65535 != aU {
		goto b
	}
	if i == 1 {
		C = x
		D = 0
		goto d
	}
	h = x
	U = l1 + 13
	aC = i - 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(h) {
		goto b
	}
	y = h + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aD = base.I32_extend8_s(g)
	if 0 <= aD {
		goto u
	}
	aE = 0
	aW = base.B2i32(g&224 == 192)
	if g&224 == 192 {
		goto v
	}
	if g&240 == 224 {
		goto w
	}
	if g&248 != 240 {
		goto a
	}
	V = 7
	W = 65536
	X = aE
	z = 3
j:
	if d-y < z {
		goto a
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if -65 < aF {
		goto a
	}
	aG = g & V
	aH = aG << 6
	Y = aH | aF&63
	if g&224 == 192 {
		goto x
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	if -65 < aI {
		goto a
	}
	aJ = Y << 6
	Z = aJ | aI&63
	if X != 0 {
		goto y
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(h+3))))
	if -65 < aK {
		goto a
	}
	aL = Z << 6
	A = aL | aK&63
	aa = Z
	B = aL
k:
	if base.B2i32(aa&32736 == 864)|base.B2i32(1114111 < uint32(B))|base.B2i32(uint32(A) < uint32(W)) != 0 {
		goto a
	}
	if 65535 < uint32(B) {
		goto z
	}
	aM = A
	ab = y + z
A:
	if aM&65535 != aV {
		goto b
	}
	aN = 1
	aO = aC - aN
	if aO != 0 {
		h = ab
		U = U + aN
		aC = aO
		goto t
	}
	C = ab
	D = 0
d:
	m.StepsLeft = b
	return base.B2i32(D&65535 == 0) & base.B2i32(uint32(d) <= uint32(C))
f:
	C = c
	D = p
	goto d
a:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return 0
n:
	if i == 0 {
		goto f
	}
	e = c
	E = p
	F = ad
	ae = i
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = E & 65535
	if af|base.B2i32(uint32(e) < uint32(d)) == 0 {
		goto C
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if af != 0 {
		goto D
	}
	q = e + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ag = base.I32_extend8_s(f)
	if 0 <= ag {
		goto E
	}
	ah = 0
	aT = base.B2i32(f&224 == 192)
	if f&224 == 192 {
		goto F
	}
	if f&240 == 224 {
		goto G
	}
	if f&248 != 240 {
		goto c
	}
	G = 7
	H = 65536
	I = ah
	r = 3
l:
	if d-q < r {
		goto c
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if -65 < ai {
		goto c
	}
	aj = f & G
	ak = aj << 6
	J = ak | ai&63
	if f&224 == 192 {
		goto H
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	if -65 < al {
		goto c
	}
	am = J << 6
	K = am | al&63
	if I != 0 {
		goto I
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	if -65 < an {
		goto c
	}
	ao = K << 6
	L = K
	j = ao | an&63
	k = ao
m:
	if base.B2i32(L&32736 == 864)|base.B2i32(1114111 < uint32(k))|base.B2i32(uint32(j) < uint32(H)) != 0 {
		goto c
	}
	ap = q + r
	if uint32(k) <= 65535 {
		goto J
	}
	l = ap
	n = j&1023 | -9216
	s = int32(uint32(k)>>10) - 10304
e:
	if aS != s&65535 {
		goto b
	}
	aq = ae - 1
	if aq != 0 {
		e = l
		E = n
		F = F + 2
		ae = aq
		goto B
	}
	C = l
	D = n
	goto d
C:
	m.StepsLeft = b
	return 0
D:
	l = e
	n = 0
	s = E
	goto e
E:
	l = q
	n = 0
	s = ag
	goto e
F:
	G = 31
	H = 128
	I = ah
	r = 1
	goto l
G:
	G = 15
	H = 2048
	I = 1
	r = 2
	goto l
H:
	L = aj
	j = J
	k = ak
	goto m
I:
	L = J
	j = K
	k = am
	goto m
J:
	l = ap
	n = 0
	s = j
	goto e
o:
	u = as
	N = 128
	O = ac
	P = 31
	goto h
p:
	u = 2
	N = 2048
	O = 1
	P = 15
	goto h
q:
	v = ax
	w = Q
	S = aw
	goto i
r:
	v = az
	w = R
	S = Q
	goto i
s:
	m.StepsLeft = b
	return 0
u:
	aM = aD
	ab = y
	goto A
v:
	V = 31
	W = 128
	X = aE
	z = 1
	goto j
w:
	V = 15
	W = 2048
	X = 1
	z = 2
	goto j
x:
	A = Y
	aa = aG
	B = aH
	goto k
y:
	A = Z
	aa = Y
	B = aJ
	goto k
z:
	m.StepsLeft = b
	return 0
}
func Fn3214(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, n, k, y, z, b, f, A, g, B, C, D, E, F, G, h int32
	var q, H, I, J, K, e, l, L, N, O, P, r, Q, s, R, t int32
	var S, T, U, u, V, W, X, v, Y, w, x, Z, af, aa, i, ag int32
	var ah, ai, aj, ak, al, am, an, ab, ac, o int32
	var ad, ae, c, j, ao, ap, aq int64
	p = 2
	if 1073741824 < uint32(l1) {
		o = p
		goto a
	}
	ad = base.I64_extend_i32_u(l1) * 52
	if base.I32_wrap_i64(int64(uint64(ad)>>32)) != 0 {
		o = p
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = d - 1
	k = Fn1061(m, base.I32_wrap_i64(ad))
	a = m.M
	d = m.StepsLeft
	if k == 0 {
		o = p
		goto a
	}
	if l1 == 0 {
		goto c
	}
	y = l1 & 7
	z = k + l1<<2
	if uint32(l1) < 8 {
		goto d
	}
	b = z
	f = k
	A = l1 & 2147483640
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(f+4))) = g
	*(*int64)(unsafe.Add(a, uint32(b+88))) = c
	*(*int64)(unsafe.Add(a, uint32(b+80))) = c
	*(*int64)(unsafe.Add(a, uint32(b+72))) = c
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	B = 8
	*(*int32)(unsafe.Add(a, uint32(f+B))) = g
	*(*int64)(unsafe.Add(a, uint32(b+136))) = c
	*(*int64)(unsafe.Add(a, uint32(b+128))) = c
	*(*int64)(unsafe.Add(a, uint32(b+120))) = c
	*(*int64)(unsafe.Add(a, uint32(b+112))) = c
	*(*int64)(unsafe.Add(a, uint32(b+104))) = c
	*(*int64)(unsafe.Add(a, uint32(b+96))) = c
	*(*int32)(unsafe.Add(a, uint32(f+12))) = g
	*(*int64)(unsafe.Add(a, uint32(b+184))) = c
	*(*int64)(unsafe.Add(a, uint32(b+176))) = c
	*(*int64)(unsafe.Add(a, uint32(b+168))) = c
	*(*int64)(unsafe.Add(a, uint32(b+160))) = c
	*(*int64)(unsafe.Add(a, uint32(b+152))) = c
	*(*int64)(unsafe.Add(a, uint32(b+144))) = c
	*(*int32)(unsafe.Add(a, uint32(f+16))) = g
	*(*int64)(unsafe.Add(a, uint32(b+232))) = c
	*(*int64)(unsafe.Add(a, uint32(b+224))) = c
	*(*int64)(unsafe.Add(a, uint32(b+216))) = c
	*(*int64)(unsafe.Add(a, uint32(b+208))) = c
	*(*int64)(unsafe.Add(a, uint32(b+200))) = c
	*(*int64)(unsafe.Add(a, uint32(b+192))) = c
	*(*int32)(unsafe.Add(a, uint32(f+20))) = g
	*(*int64)(unsafe.Add(a, uint32(b+280))) = c
	*(*int64)(unsafe.Add(a, uint32(b+272))) = c
	*(*int64)(unsafe.Add(a, uint32(b+264))) = c
	*(*int64)(unsafe.Add(a, uint32(b+256))) = c
	*(*int64)(unsafe.Add(a, uint32(b+248))) = c
	*(*int64)(unsafe.Add(a, uint32(b+240))) = c
	*(*int32)(unsafe.Add(a, uint32(f+24))) = g
	*(*int64)(unsafe.Add(a, uint32(b+328))) = c
	*(*int64)(unsafe.Add(a, uint32(b+320))) = c
	*(*int64)(unsafe.Add(a, uint32(b+312))) = c
	*(*int64)(unsafe.Add(a, uint32(b+304))) = c
	*(*int64)(unsafe.Add(a, uint32(b+296))) = c
	*(*int64)(unsafe.Add(a, uint32(b+288))) = c
	*(*int32)(unsafe.Add(a, uint32(f+28))) = g
	*(*int64)(unsafe.Add(a, uint32(b+376))) = c
	*(*int64)(unsafe.Add(a, uint32(b+368))) = c
	*(*int64)(unsafe.Add(a, uint32(b+360))) = c
	*(*int64)(unsafe.Add(a, uint32(b+352))) = c
	*(*int64)(unsafe.Add(a, uint32(b+344))) = c
	*(*int64)(unsafe.Add(a, uint32(b+336))) = c
	C = f + 32
	D = b + 384
	E = A - B
	if E != 0 {
		b = D
		f = C
		A = E
		goto e
	}
	if y == 0 {
		goto c
	}
	F = D
	G = C
f:
	h = F
	q = G
	H = y
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(h))) = j
	I = H - 1
	if I != 0 {
		h = h + 48
		q = q + 4
		H = I
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto h
	}
	J = base.I32_clz(l1 - 1)
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(J) | ae&-256 + 256
	if n != 0 {
		goto j
	}
k:
	m.StepsLeft = d - 1
	Fn1062(m, n)
	a = m.M
	d = m.StepsLeft
	o = 1
a:
	m.StepsLeft = d
	return o
d:
	F = z
	G = k
	goto f
h:
	J = 32
	goto i
j:
	K = int32(1) << (uint(32-base.I32_wrap_i64(ae)&255) % 32)
	e = n + K<<2
	l = n
	L = 0
l:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(N) < 2 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	P = 32 - O
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = N & -2
	s = int32(uint32(Q) >> (uint(O) % 32))
	R = 2
	t = r + s<<(uint(R)%32)
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(S) < uint32(R) {
		goto m
	}
	U = -1
	u = 1
	V = t
	W = s
	X = S
n:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = X | v
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = (u + W) & int32(int64(U<<(uint(P)%32))^int64(U))
	x = Y + w<<2
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(v) < uint32(Z) {
		u = u + v
		V = x
		W = w
		X = Z
		goto n
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aa = x
	i = Y + int32(1)<<(uint(32-af)%32)<<2 + w*48
o:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Q
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ao = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ao
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	ap = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ap&-256 + 286
	ak = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ak
	aq = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aq
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if al != 0 {
		goto p
	}
q:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(an) < 2 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ab == 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn1062(m, ab)
	a = m.M
	d = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	ac = L + 1
	if ac != K {
		e = e + 48
		l = l + 4
		L = ac
		goto l
	}
	goto k
m:
	if r != 0 {
		goto r
	}
	T = 0
s:
	aa = t
	i = r + T<<2 + s*48
	goto o
r:
	T = int32(1) << (uint(P) % 32)
	goto s
p:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(am)
	goto q
}
func Fn3390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, z, A, B, C, D, i, E, j, F, G, H, c, I, J, k int32
	var K, l, L, N, O, d, P, Q, n, R, o, S, T, U, e, V int32
	var W, p, X, q, Y, Z, aa, f, ab, ac, r, ad, s, ae, af, ag int32
	var g, ah, ai, t, aj, u, ak, al, am, h, an, ao, v, ap, w, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, x, aN, aO, aP, aQ, aR int64
	var y int64
	var aS float64
	b = 0
	aD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aE&-256 + 286
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == b {
	} else {
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		j = int32(4) << (uint(32-E) % 32)
		if j == 0 {
		} else {
			base.MemoryFill(m, i, int32(0), j)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aF
	F = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = H
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = c
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = aG&-256 + 286
	I = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if k == c {
	} else {
		K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
		l = int32(4) << (uint(32-K) % 32)
		if l == 0 {
		} else {
			base.MemoryFill(m, k, int32(0), l)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+44)) = 0
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aH
	L = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = O
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = d
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = aI&-256 + 286
	P = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if n == d {
	} else {
		R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
		o = int32(4) << (uint(32-R) % 32)
		if o == 0 {
		} else {
			base.MemoryFill(m, n, int32(0), o)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+76)) = 0
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aJ
	S = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = U
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = e
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = aK&-256 + 286
	V = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if p == e {
	} else {
		X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
		q = int32(4) << (uint(32-X) % 32)
		if q == 0 {
		} else {
			base.MemoryFill(m, p, int32(0), q)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+108)) = 0
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aL
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aa
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = f
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l1)+128)) = aM&-256 + 286
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+156)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if r == f {
	} else {
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+128)))
		s = int32(4) << (uint(32-ad) % 32)
		if s == 0 {
		} else {
			base.MemoryFill(m, r, int32(0), s)
		}
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+140)) = x
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = aN
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ag
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+168)) = g
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+160))
	*(*int64)(unsafe.Add(a, uint32(l1)+160)) = aO&-256 + 286
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = ai
	aP = *(*int64)(unsafe.Add(a, uint32(l1)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+188)) = aP
	*(*int32)(unsafe.Add(a, uint32(l1)+196)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+188)) = x
	t = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if t == g {
	} else {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+160)))
		u = int32(4) << (uint(32-aj) % 32)
		if u == 0 {
		} else {
			base.MemoryFill(m, t, int32(0), u)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+172)) = 0
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = aQ
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = am
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+208)) = h
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = aR&-256 + 286
	an = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = ao
	*(*int32)(unsafe.Add(a, uint32(l1)+228)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if v == h {
	} else {
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
		w = int32(4) << (uint(32-ap) % 32)
		if w == 0 {
		} else {
			base.MemoryFill(m, v, int32(0), w)
		}
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+212)) = y
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	*(*int32)(unsafe.Add(a, uint32(l1)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+244))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = ax
	aS = *(*float64)(unsafe.Add(a, uint32(l1)+264))
	*(*float64)(unsafe.Add(a, uint32(l0)+264)) = aS
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+272)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+272)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+273)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+273)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+274)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+274)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+273)))
	if aB == 1 {
		aC = 0
		*(*uint16)(unsafe.Add(a, uint32(l1)+272)) = uint16(aC)
	} else {
	}
	return l0
}
func Fn3810(m *base.Module, l0 int32, l1 int32) int32 {
	var D uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var br, f, bs, bt, bu, bv, E, aq, ar, bw, bx, by, as, e, bz, F int32
	var bA, bB, bC, G, at, bD, bE, au, bF, av, H, d, aw, ax, ay, bG int32
	var I, bH, bI, J, az, aA, K, L, aB, aC, bJ, bK, aD, aE, aF, aG int32
	var aH, bL, aI, aJ, aK, c, aL, N, t, bM, O, bN, bO, P, Q, aM int32
	var u, aN, aO, aP, bP, bQ, aQ, aR, aS, bR, aT, aU, bS, bT, aV, aW int32
	var R, aX, S, v, T, aY, U, bU, bV, bW, aZ, V, W, bX, a0, w int32
	var x, a1, bY, a2, a3, bZ, a4, X, a5, Y, b0, a6, a7, a8, Z, b1 int32
	var a9, ba, bb, aa, b2, bc, bd, l, be, b3, ab, ac, ad, b4, bf, ae int32
	var b5, b6, b7, b8, bg, bh, bi, n, o, b9, af, bj, ca, y, cb, ag int32
	var cc, cd, ce, ah, cf, cg, ch, i, z, p, bk, bl, bm, g, ci, j int32
	var q, A, cj, ai, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, aj, cu int32
	var r, cv, cw, bn, ak, bo, cx, s, al, cy, cz, am, cA, B, cB, an int32
	var cC, ao, cD, h, bp, cE, cF int32
	var C, cG, cH, cI, bq, k, ap int64
	_, _, _, _, _ = bE, bP, ce, ch, cE
	br = m.G0
	f = br - 48
	m.G0 = f
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if bs == 0 {
		goto t
	}
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(bv)+3552))
	if E != 0 {
		goto u
	}
v:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(bg)
	bh = base.B2i32(E == bg)
w:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bi != 0 {
		goto x
	}
y:
	m.G0 = f + 48
	m.StepsLeft = b
	return bh
t:
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bu + 832
	goto h
z:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto z
f:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if cF != 0 {
		goto h
	}
	goto e
g:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	if o == 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+1756))
	if b9 != 0 {
		ah = o
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+192))
	if af == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(af)+196))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if bj != ca {
		goto d
	}
	y = af
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y)+1756))
	if cb != 0 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)+192))
	if ag == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ag)+196))
	if cc == bj {
		y = ag
		goto A
	}
d:
	cd = 4020
	ce = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+4020)), base.Ui32(int32(1))))
	h = n + cd
a:
	bp = 0
	cE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(int32(1))))
	*(*int32)(unsafe.Add(a, uint32(e)+3552)) = bp
	*(*uint8)(unsafe.Add(a, uint32(e)+3608)) = uint8(bp)
	goto f
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq != 0 {
		goto C
	}
D:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ar)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	m.StepsLeft = b - 1
	by = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, ar, l1)
	a = m.M
	b = m.StepsLeft
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if by != 0 {
		goto E
	}
	if as == 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+3552))
	if b8 != 0 {
		bh = 0
		goto w
	}
	goto v
C:
	*(*int32)(unsafe.Add(a, uint32(aq))) = E
	goto D
E:
	if as == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+3552))
	F = *(*int32)(unsafe.Add(a, uint32(bz)+196))
	*(*int32)(unsafe.Add(a, uint32(e)+3552)) = F
	bA = *(*int32)(unsafe.Add(a, uint32(e)+3536))
	*(*int32)(unsafe.Add(a, uint32(e)+3536)) = bA + 1
	if F == 0 {
		goto F
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3236)))
	if bC == 0 {
		goto G
	}
H:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3608)))
	if bD != 1 {
		goto f
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = C
	m.StepsLeft = b - 1
	bE = Fn3480(m, e+4680, f+8)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(e)+2612))
	if au != 0 {
		goto I
	}
J:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+3552))
	if aK == 0 {
		goto g
	}
	c = aK
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
	aL = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c)+8)), uint32(aL))
	N = aL
L:
	D++
	if D&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+392+N<<2)))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bM == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if O&65535 == 0 {
		goto j
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[44]))))
	P = O
	Q = O
M:
	D++
	if D&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = P & 65535
	u = aM + t
	aN = u&-1048576 | 64
	aO = 256
	aP = aN + int32(uint32(u)>>6)&16380 - aO
	bP = 0
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)))))
	aQ = -2
	aR = 3
	aS = int32(uint32(u) >> (uint(aR) % 32))
	bR = bQ & base.I32_rotl(aQ, aS)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aP))), uint32(bR))
	aT = aS&131071 + 1
	aU = aN + int32(uint32(aT)>>(uint(aR)%32))&32764 - aO
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)))))
	bT = bS & base.I32_rotl(aQ, aT)
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aU))), uint32(bT))
	if int32(uint32(Q)>>16) == aM {
		goto N
	}
	aW = Q
	R = P + bO
O:
	if R&65535 != 0 {
		P = R
		Q = aW
		goto M
	}
j:
	aX = N + 1
	if aX != 45 {
		N = aX
		goto L
	}
	S = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = c + S
	T = *(*int32)(unsafe.Add(a, uint32(v+752)))
	if T != 0 {
		goto Q
	}
R:
	aZ = S + 4
	if aZ != 180 {
		S = aZ
		goto P
	}
	V = -1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	if W != 0 {
		goto S
	}
	a4 = 0
T:
	*(*int64)(unsafe.Add(a, uint32(c)+1844)) = 0
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1848)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+1840)) = X
	cI = *(*int64)(unsafe.Add(a, uint32(c)+1832))
	*(*int64)(unsafe.Add(a, uint32(c)+1832)) = cI&-256 + 286
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+1740))
	if a5 == X {
		goto k
	}
	Y = a5
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Y)+20)), uint32(b0))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if a6&1 != 0 {
		goto k
	}
	a7 = a6 & -2
	if a7 != 0 {
		Y = a7
		goto U
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+1744))
	if a8 == 0 {
		goto l
	}
	Z = a8
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z)+20)), uint32(b1))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if a9&1 != 0 {
		goto l
	}
	ba = a9 & -2
	if ba != 0 {
		Z = ba
		goto V
	}
l:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+1748))
	if bb == 0 {
		goto m
	}
	aa = bb
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa)+20)), uint32(b2))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bc&1 != 0 {
		goto X
	}
	bd = bc & -2
	if bd != 0 {
		aa = bd
		goto W
	}
X:
	l = *(*int32)(unsafe.Add(a, uint32(c)+1748))
	if l == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+1744))
	if be == 0 {
		goto Y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	ab = -2
	ac = b3 & ab
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	bf = b4 & ab
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ad&ab)+8)) = ad&1 | bf
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+1748)) = 0
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if ae == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)+196))
	if b5 == b6 {
		c = ae
		goto K
	}
	goto g
F:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+3608)) = uint8(bB)
	goto f
G:
	G = F
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G)+196)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(G)+192))
	if at != 0 {
		G = at
		goto aa
	}
	goto H
I:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+2608))
	av = au << 2
	H = bF
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aw
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ay = 4096
	bG = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bG == ay {
		K = ax
		L = ay
		goto n
	}
	m.StepsLeft = b - 1
	I = Fn1064(m, ax, 16384)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto ac
	}
	J = 4096
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = I
	az = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if uint32(az) <= uint32(J) {
		goto ad
	}
	aA = az
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aA
	K = I
	L = 4096
n:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aC = L - aB
	if aC != 0 {
		goto af
	}
ag:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if bJ == 2 {
		goto o
	}
	bK = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(bK)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if aE|aF != 0 {
		goto ah
	}
	aG = 0
	if aD&1 == aG {
		goto o
	}
	aH = aG
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aF
	cG = *(*int64)(unsafe.Add(a, uint32(d)+36))
	cH = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = cH
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = cG
	bL = aH & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(bL)
o:
	m.StepsLeft = b - 1
	Fn3505(m, d)
	a = m.M
	b = m.StepsLeft
	aI = 4
	aJ = av - aI
	if aJ != 0 {
		av = aJ
		H = H + aI
		goto ab
	}
	goto J
ac:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+40))
	K = bH
	L = bI
	goto n
ad:
	aA = J
	goto ae
af:
	base.MemoryFill(m, K+aB<<2, int32(159), aC)
	goto ag
ah:
	aH = aD ^ 1
	goto ai
N:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	aW = aV
	R = aV
	goto O
Q:
	aY = v + 572
	U = *(*int32)(unsafe.Add(a, uint32(aY)))
	if U == 0 {
		goto aj
	}
	bU = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(v+752)))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = bU
ak:
	*(*int32)(unsafe.Add(a, uint32(v+752))) = 0
	goto R
aj:
	*(*int32)(unsafe.Add(a, uint32(aY))) = T
	goto ak
S:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1832)))
	a0 = int32(1) << (uint(32-bX) % 32)
	w = W
	x = a0<<2 + W + 16
	a1 = a0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bY) < 2 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x-12)))
	if x == a2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	a3 = a1 - 1
	if a3 != 0 {
		w = w + 4
		x = x + 24
		a1 = a3
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	a4 = bZ
	goto T
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+1744)) = l
	goto Z
x:
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	goto y
i:
	cf = *(*int32)(unsafe.Add(a, uint32(ah)+1752))
	cg = 4020
	ch = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+4020)), base.Ui32(int32(1))))
	i = n + cg
	z = cf
	p = ah
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if bl != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = 0
	ak = z + 4
	bo = *(*int32)(unsafe.Add(a, uint32(p)+1752))
	if uint32(bo) <= uint32(ak) {
		goto ao
	}
ap:
	s = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if s == 0 {
		h = i
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)+196))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+196))
	if al != cy {
		h = i
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)+1756))
	if cz != 0 {
		goto aq
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+192))
	if am == 0 {
		h = i
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(am)+196))
	if cA != al {
		h = i
		goto a
	}
	B = am
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(B)+1756))
	if cB != 0 {
		ao = B
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(B)+192))
	if an == 0 {
		h = i
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(an)+196))
	if al == cC {
		B = an
		goto ar
	}
	h = i
	goto a
B:
	ah = y
	goto i
am:
	bm = bl
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bm + 32
	bq = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = -523986010112
	if 18446743571198377984 <= uint64(bq) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = -523986010112
au:
	bn = base.I32_wrap_i64(bq)
	if bn != 0 {
		bm = bn
		goto as
	}
	goto an
at:
	ci = m.G0
	j = ci - 16
	m.G0 = j
	k = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(k) < 18446743571198377984 {
		goto c
	}
	q = base.I32_wrap_i64(k)
	A = q & -1048576
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if cj != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)+32))
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	if ck == 0 {
		goto c
	}
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(cl)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if cm == 1 {
		goto av
	}
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, cr, q, ct)
	a = m.M
	b = m.StepsLeft
c:
	ap = *(*int64)(unsafe.Add(a, uint32(f+40)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	if uint64(ap) < 18446743571198377984 {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ap)&-1048576)))
	if aj == 0 {
		goto s
	}
	if 18446743571198377984 <= uint64(k) {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, aj, aj, j+8, 19)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = j + 16
	goto au
av:
	cn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+68))
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp+172)))
	if co != cq {
		goto c
	}
	goto aw
s:
	if uint64(k) < 18446743571198377984 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if cv != 1 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if g == cw {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1413(m, r, j+12)
	a = m.M
	b = m.StepsLeft
	goto b
ax:
	cu = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k)&-1048576)))
	if cu != 0 {
		goto b
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	goto b
ao:
	cx = *(*int32)(unsafe.Add(a, uint32(p)+1756))
	if uint32(ak) < uint32(bo+cx<<2) {
		z = ak
		goto q
	}
	goto ap
r:
	cD = *(*int32)(unsafe.Add(a, uint32(ao)+1752))
	z = cD
	p = ao
	goto q
aq:
	ao = s
	goto r
}
func Fn3840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, c, y, bb, q, Y, r, g, bc, bd, be, bf, Z, aa, bg, ab int32
	var ac, E, h, bh, bi, F, bj, bk, bl, ad, ae, bm, G, bn, bo, bp int32
	var af, z, bq, ag, H, ah, I, ai, J, aj, br, ak, al, am, an, d int32
	var bs, i, bt, bu, bv, bw, bx, by, bz, ao, bA, bB, bC, bD, bE, K int32
	var bF, bG, A, s, j, bH, bI, bJ, bK, ap, aq, bL, ar, as, L, at int32
	var au, t, B, k, av, aw, ax, ay, az, e, f, aA, l, N, aB, aC int32
	var aD, aE, aF, aG, aH, aI, O, P, aJ, aK, aL, aM, u, bM, aN, C int32
	var aO, aP, Q, aQ, R, aR, S, aS, aT, aU, aV, aW, T, aX, U, aY int32
	var V, W, aZ, bN, a0, X, D, bO, a1, bP, bQ, bR, a2, o, v, bS int32
	var bT, a3, bU, bV, bW, a4, bX, bY, bZ, b0, b1, b2, b3, b4, p, w int32
	var b5, b6, a5, b7, b8, b9, a6, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, a7, cl, cm, x int32
	var a8, a9, n, cn int64
	_, _, _, _, _, _, _, _, _, _ = bc, bd, be, bq, bA, bF, bH, bI, bJ, cm
	ba = m.G0
	c = ba - 16
	m.G0 = c
	y = 2
	if 1073741824 < uint32(l1) {
		x = y
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto l
	}
	a9 = base.I64_extend_i32_u(l1) * 12
	if base.B2i32(int64(uint64(a9)>>32) == 0) == 0 {
		goto m
	}
	A = base.I32_wrap_i64(a9)
	m.StepsLeft = b - 1
	s = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto n
	}
	at = 0
	m.StepsLeft = b - 1
	au = Fn3833(m, l0, A)
	a = m.M
	b = m.StepsLeft
	if au == at {
		t = at
		goto c
	}
	m.StepsLeft = b - 1
	Fn1132(m, l0, A)
	a = m.M
	b = m.StepsLeft
	t = au
c:
	B = t
g:
	if B == 0 {
		x = y
		goto b
	}
	k = B
d:
	av = 32 - bb
	aw = int32(1) << (uint(av) % 32)
	if q != 0 {
		goto o
	}
	ax = 0
p:
	if l1 == 0 {
		goto h
	}
	ay = l1 & 7
	az = k + l1<<2
	if uint32(l1) < 8 {
		goto q
	}
	e = k
	f = az
	aA = l1 & 2147483640
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(e+4))) = l
	N = 8
	*(*int64)(unsafe.Add(a, uint32(f+N))) = n
	*(*int32)(unsafe.Add(a, uint32(e+N))) = l
	aB = 16
	*(*int64)(unsafe.Add(a, uint32(f+aB))) = n
	*(*int32)(unsafe.Add(a, uint32(e+12))) = l
	aC = 24
	*(*int64)(unsafe.Add(a, uint32(f+aC))) = n
	*(*int32)(unsafe.Add(a, uint32(e+aB))) = l
	aD = 32
	*(*int64)(unsafe.Add(a, uint32(f+aD))) = n
	*(*int32)(unsafe.Add(a, uint32(e+20))) = l
	*(*int64)(unsafe.Add(a, uint32(f+40))) = n
	*(*int32)(unsafe.Add(a, uint32(e+aC))) = l
	*(*int64)(unsafe.Add(a, uint32(f+48))) = n
	*(*int32)(unsafe.Add(a, uint32(e+28))) = l
	*(*int64)(unsafe.Add(a, uint32(f+56))) = n
	aE = e + aD
	aF = f - -64
	aG = aA - N
	if aG != 0 {
		e = aE
		f = aF
		aA = aG
		goto r
	}
	if ay == 0 {
		goto h
	}
	aH = aE
	aI = aF
s:
	O = aH
	P = aI
	aJ = ay
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	aK = aJ - 1
	if aK != 0 {
		O = O + 4
		P = P + 8
		aJ = aK
		goto t
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	if uint32(l1) < 2 {
		goto u
	}
	aL = base.I32_clz(l1 - 1)
v:
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aL) | cn&-256 + 256
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + ax<<2
	if q != 0 {
		goto w
	}
x:
	x = 1
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return x
l:
	a8 = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(a8)>>32)) != 0 {
		x = y
		goto b
	}
	Y = base.I32_wrap_i64(a8)
	m.StepsLeft = b - 1
	r = Fn1061(m, Y)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		x = y
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = 48
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	be = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(Y)))
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(bf) < uint32(Z) {
		k = r
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+968))
	if bg != 0 {
		k = r
		goto d
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if ac == -1 {
		goto y
	}
	E = ac
z:
	if uint32(ab) < uint32(E) {
		k = r
		goto d
	}
	h = aa + 832
	bh = 5
	bi = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bi+172)))
	bj = *(*int32)(unsafe.Add(a, uint32(F)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+968))
	if bk != 0 {
		goto f
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(ad)
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(ab) | base.I64_extend_i32_u(E)<<32
	if bl == ae {
		goto A
	}
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(bC)
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if bD != 99 {
		goto f
	}
B:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(bh))
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(bE)+68))
	bF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(K)+1260)), base.Ui32(int32(2))))
	bG = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+1276)), uint32(bG))
	m.StepsLeft = b - 1
	Fn7353(m, K)
	a = m.M
	b = m.StepsLeft
f:
	k = r
	goto d
y:
	E = Z
	goto z
A:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(bm)+68))
	if G != F {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)+112))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+968))
	if bo&-2 == 2 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)+112))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+3668)) = uint8(af)
	z = *(*int32)(unsafe.Add(a, uint32(G)+112))
	bq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(z)+4020)), base.Ui32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)+944))
	if ag == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(z)+940))
	ah = ag << 2
	I = ah - 4
	ai = 28
	if I&ai != ai {
		goto C
	}
	an = H
D:
	if uint32(I) < 28 {
		goto j
	}
	d = an
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+2316)) = uint8(i)
	bt = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*uint8)(unsafe.Add(a, uint32(bt)+2316)) = uint8(i)
	bu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(bu)+2316)) = uint8(i)
	bv = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(bv)+2316)) = uint8(i)
	bw = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(bw)+2316)) = uint8(i)
	bx = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint8)(unsafe.Add(a, uint32(bx)+2316)) = uint8(i)
	by = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint8)(unsafe.Add(a, uint32(by)+2316)) = uint8(i)
	bz = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(bz)+2316)) = uint8(i)
	ao = d + 32
	if ao != H+ah {
		d = ao
		goto E
	}
j:
	bA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z)+4020)), base.Ui32(int32(1))))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if bB == 99 {
		goto B
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
C:
	J = H
	aj = 0 - (int32(uint32(I)>>2)+1)&7
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(br)+2316)) = uint8(ak)
	al = J + 4
	am = aj + ak
	if am != 0 {
		J = al
		aj = am
		goto F
	}
	an = al
	goto D
m:
	B = 0
	goto g
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = 48
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	bJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32(A)))
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(bK) < uint32(ap) {
		t = s
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	bL = *(*int32)(unsafe.Add(a, uint32(aq)+968))
	if bL != 0 {
		t = s
		goto c
	}
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	as = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if as == -1 {
		goto G
	}
	L = as
H:
	if uint32(ar) < uint32(L) {
		t = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn3485(m, aq+832, j, 5, ar, L)
	a = m.M
	b = m.StepsLeft
	B = s
	goto g
G:
	L = ap
	goto H
o:
	ax = aw
	goto p
q:
	aH = k
	aI = az
	goto s
u:
	aL = 32
	goto v
w:
	aM = aw
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = c + 8
	bM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(aN) < 2 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	aP = 32 - aO
	Q = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aQ = aN & -2
	R = int32(uint32(aQ) >> (uint(aO) % 32))
	aR = 2
	S = Q + R<<(uint(aR)%32)
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(aS) < uint32(aR) {
		goto J
	}
	aU = -1
	aV = R
	aW = S
	T = 1
	aX = aS
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX | U
	aY = *(*int32)(unsafe.Add(a, uint32(C)+16))
	V = (aV + T) & int32(int64(aU<<(uint(aP)%32))^int64(aU))
	W = aY + V<<2
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(U) < uint32(aZ) {
		aV = V
		aW = W
		T = T + U
		aX = aZ
		goto K
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	a0 = W
	X = aY + int32(1)<<(uint(32-bN)%32)<<2 + V<<3
L:
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aQ
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	*(*int32)(unsafe.Add(a, uint32(X))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(bR) < 2 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	o = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if o == 0 {
		goto e
	}
	v = o & -1048576
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if bS == 0 {
		goto M
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o-8)))
	a3 = bT & -4
N:
	bU = *(*int32)(unsafe.Add(a, uint32(a3)))
	bV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU)+8))))
	if bV == 0 {
		goto e
	}
	bW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(bW)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+16)))
	if bX == 1 {
		goto O
	}
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, b2, o, b4)
	a = m.M
	b = m.StepsLeft
e:
	p = *(*int32)(unsafe.Add(a, uint32(a2)))
	if p == 0 {
		goto a
	}
	w = p & -1048576
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b5 == 0 {
		goto Q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p-8)))
	a5 = b6 & -4
R:
	b7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b7)+8))))
	if b8 == 0 {
		goto a
	}
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(b9)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+16)))
	if ca == 1 {
		goto S
	}
k:
	cf = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, cf, p, ch)
	a = m.M
	b = m.StepsLeft
a:
	ci = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cj + 8
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck + 4
	a7 = aM - 1
	if a7 != 0 {
		aM = a7
		goto I
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cl)+48)), base.Ui32(int32(12)<<(uint(av)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto x
J:
	if Q != 0 {
		goto T
	}
	aT = 0
U:
	a0 = S
	X = Q + aT<<2 + R<<3
	goto L
T:
	aT = int32(1) << (uint(aP) % 32)
	goto U
M:
	a3 = v + 32
	goto N
O:
	bY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+68))
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+172)))
	if bZ != b1 {
		goto e
	}
	goto P
Q:
	a5 = w + 32
	goto R
S:
	cb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+68))
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd+172)))
	if cc != ce {
		goto a
	}
	goto k
	goto k
}
func Fn3845(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, E, c, F, aG, aH, G, H, aI, s, I, J, aJ, K, t, L int32
	var N, f, O, aK, p, P, Q, aL, R, aM, S, aN, T, q, U, aO int32
	var V, W, X, Y, Z, aa, j, ab, k, ac, u, v, ad, ae, af, d int32
	var w, ag, ah, ai, x, aj, ak, y, al, am, an, ao, z, e, ap, aP int32
	var aQ, aR, aq, g, l, aS, aT, ar, aU, aV, aW, as, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, h, n, a7, a8, at, a9, ba, bb, au, bc int32
	var bd, be, bf, bg, bh, bi, bj, i, o, bk, bl, av, bm, bn, bo, aw int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, A, B, ax, ay, az int32
	var bA, r, bB, aA, aB, bC, C, bD, bE, bF int32
	var bG, aC, aD, aE, bH, bI, D int64
	_ = bF
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if aF != 1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bG = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(E))) = bG + 256
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = 32 - aH
	H = int32(1) << (uint(G) % 32)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI != 0 {
		goto f
	}
	s = 0
g:
	if uint32(F+aG) < uint32(int32(uint32(s*3)>>2)) {
		goto a
	}
	I = 2
	if uint32(F) < uint32(int32(uint32(s)>>(uint(I)%32))) {
		goto h
	}
	J = H
i:
	m.StepsLeft = b - 1
	aJ = Fn3846(m, c, J)
	a = m.M
	b = m.StepsLeft
	if aJ != 2 {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	aC = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aC + 256
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == K {
		goto a
	}
	L = 32 - base.I32_wrap_i64(aC)&255
	N = int32(1) << (uint(L) % 32)
	if 2 <= uint32(L) {
		goto j
	}
	q = t
	U = N
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aO & -2
	V = U - 1
	if V != 0 {
		q = q + 4
		U = V
		goto k
	}
l:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	X = base.I32_wrap_i64(aD) & 255
	Y = 32 - X
	Z = Y
	aa = X
	j = W
	ab = int32(1) << (uint(Y) % 32)
	k = 0
	aE = aD
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 2
	u = j + k<<(uint(ac)%32)
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	ad = 0
	if base.B2i32(uint32(ac) <= uint32(v))&base.B2i32(v&1 == ad) == ad {
		goto n
	}
	ae = 2
	af = j + ab<<(uint(ae)%32)
	d = af + k*12
	w = int32(uint32(v) >> (uint(aa) % 32))
	ag = j + w<<(uint(ae)%32)
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah&1 != 0 {
		goto o
	}
	an = w
	ao = ah
	z = ag
p:
	e = af + an*12
	if e == d {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if 1 < uint32(ao) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	bH = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bH
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto b
	}
	o = i & -1048576
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if bk == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i-8)))
	av = bl & -4
s:
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)+8))))
	if bn == 0 {
		goto b
	}
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(bo)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+32))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if bp == 1 {
		goto t
	}
u:
	bu = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, bu, i, bw)
	a = m.M
	b = m.StepsLeft
b:
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(u))) = by
	*(*int32)(unsafe.Add(a, uint32(z))) = bx | 1
	bI = *(*int64)(unsafe.Add(a, uint32(c)))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = bz
	B = k
	D = bI
v:
	if A == 0 {
		goto a
	}
	ax = base.I32_wrap_i64(D) & 255
	ay = 32 - ax
	az = int32(1) << (uint(ay) % 32)
	if uint32(B) < uint32(az) {
		Z = ay
		aa = ax
		j = A
		ab = az
		k = B
		aE = D
		goto m
	}
a:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if bA != 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aA = bB << 2
	if 12 <= uint32(aA) {
		goto w
	}
	C = 4
x:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bD == 0 {
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if int32(uint32(C)>>(uint(32-bE)%32)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bF = Fn3846(m, r, C)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b
	return
f:
	s = H
	goto g
h:
	J = I << (uint(G) % 32)
	goto i
j:
	f = t
	O = N & -4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	p = -2
	*(*int32)(unsafe.Add(a, uint32(f))) = aK & p
	P = 4
	Q = f + P
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL & p
	R = f + 8
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aM & p
	S = f + 12
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aN & p
	T = O - P
	if T != 0 {
		f = f + 16
		O = T
		goto y
	}
	goto l
n:
	A = j
	B = k + 1
	D = aE
	goto v
o:
	ai = -1
	x = 1
	aj = w
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	y = (x + aj) & int32(int64(ai<<(uint(Z)%32))^int64(ai))
	al = j + y<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am&ak != 0 {
		x = x + ak
		aj = y
		goto z
	}
	an = y
	ao = am
	z = al
	goto p
q:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == aq {
		goto c
	}
	l = g & -1048576
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aS == 0 {
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g-8)))
	ar = aT & -4
B:
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)+8))))
	if aV == 0 {
		goto c
	}
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(aW)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	if aX == 1 {
		goto C
	}
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, a2, g, a4)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto d
	}
	n = h & -1048576
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a7 == 0 {
		goto E
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h-8)))
	at = a8 & -4
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(at)))
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)+8))))
	if ba == 0 {
		goto d
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(bb)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+32))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	if bc == 1 {
		goto G
	}
H:
	bh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, bh, h, bj)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	goto b
A:
	ar = l + 32
	goto B
C:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+68))
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+172)))
	if aZ != a1 {
		goto c
	}
	goto D
E:
	at = n + 32
	goto F
G:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf+172)))
	if be != bg {
		goto d
	}
	goto H
r:
	av = o + 32
	goto s
t:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+68))
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs+172)))
	if br != bt {
		goto b
	}
	goto u
w:
	aB = 1
	bC = base.I32_div_u_s(aA|2, int32(3))
	C = aB << (uint(0-base.I32_clz(bC-aB)) % 32)
	goto x
}
func Fn3944(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b5, c, au, av, aw, ax, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, u, Q, cm, ay, h, az, i, cn, R, v int32
	var S, w, p, aA, aB, aC, aD, aE, x, aF, co, T, aG, aH, aI, cp int32
	var cq, aJ, aK, y, U, V, W, X, cr, cs, ct, cu, cv, Y, Z, cw int32
	var cx, cy, j, cz, aL, cA, aM, cB, aN, cC, aO, aP, cD, aQ, cE, aR int32
	var cF, aS, cG, aT, cH, aU, cI, cJ, cK, aV, z, aW, aX, q, aY, aZ int32
	var a0, a1, d, a2, a3, a4, aa, A, cL, B, cM, cN, C, ab, ac, ad int32
	var cO, cP, ae, k, cQ, cR, cS, a5, cT, a6, cU, cV, a7, a8, a9, ba int32
	var bb, bc, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, bd, D, be, bf, r, bg, bh, bi, bj, e, bk int32
	var bl, bm, af, E, df, F, dg, dh, G, ag, ah, ai, di, dj, aj, l int32
	var dk, dl, dm, bn, dn, bo, do, dp, bp, bq, br, bs, bt, bu, dq, dr int32
	var ds, dt, du, dv, dw, bv, H, bw, bx, s, by, bz, bA, bB, f, bC int32
	var bD, bE, ak, I, dx, J, dy, dz, K, al, am, an, dA, dB, ao, n int32
	var dC, dD, dE, bF, dF, bG, dG, dH, bH, bI, bJ, bK, bL, bM, dI, dJ int32
	var dK, dL, dM, dN, dO, bN, L, bO, bP, t, bQ, bR, bS, bT, g, bU int32
	var bV, bW, ap, N, dP, O, dQ, dR, P, aq, ar, as, dS, dT, at, o int32
	var dU, dV, dW, bX, dX, bY, dY, dZ, bZ, b0, b1, b2, b3, b4, d0, d1 int32
	var d2 int32
	var d3 int64
	b5 = m.G0
	c = b5 - 16
	m.G0 = c
	au = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = u + 92
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(cm-ay) < uint32(Q) {
		goto o
	}
	aJ = u
	aK = ay
p:
	y = l0 + 72
	if au != 0 {
		goto q
	}
	U = y
r:
	if av != 0 {
		goto s
	}
	V = y
t:
	if aw != 0 {
		goto u
	}
	W = y
v:
	if ax != 0 {
		goto w
	}
	X = y
x:
	cr = 60
	*(*uint8)(unsafe.Add(a, uint32(aJ+aK))) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(cs+ct+2))) = uint16(cl)
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(cu+cv+4))) = uint16(ck)
	Y = -8
	Z = 8
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cy = *(*int32)(unsafe.Add(a, uint32(cj)))
	j = cy + Y
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(j+13))))
	if cz != 0 {
		goto z
	}
	aL = 0
A:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(j+12))))
	aM = 0
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j+14))))
	if cB != 0 {
		goto B
	}
	aN = aM
C:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(j+15))))
	if cC != 0 {
		goto D
	}
	aO = 0
E:
	aP = 16
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(j+aP))))
	if cD != 0 {
		goto F
	}
	aQ = 0
G:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j+17))))
	if cE != 0 {
		goto H
	}
	aR = 0
I:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(j+18))))
	if cF != 0 {
		goto J
	}
	aS = 0
K:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(j+19))))
	if cG != 0 {
		goto L
	}
	aT = 0
M:
	cH = aL | base.B2i32(cA != aM) | aN | aO | aQ | aR | aS | aT
	*(*uint8)(unsafe.Add(a, uint32(cw+cx+Z))) = uint8(cH)
	aU = Y + 8
	if uint32(aU) < 120 {
		Y = aU
		Z = Z + 1
		goto y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(cI+cJ+24))) = ci
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aV = cK + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	z = *(*int32)(unsafe.Add(a, uint32(X)))
	if z&1 != 0 {
		goto N
	}
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aV << (uint(ba) % 32)
	if uint32(z) < 4294967294 {
		goto O
	}
	bb = 0
P:
	bc = bb
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(cW+cX+28))) = bc
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(cY+cZ+32))) = uint16(ch)
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c0+c1+36))) = cg
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c2+c3+40))) = cf
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(c4+c5+44))) = uint16(ce)
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c6+c7+48))) = cd
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(c8+c9+52))) = uint16(cc)
	da = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(da+db+56))) = cb
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(dc+dd+60))) = ca
	de = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bd = de - -64
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bd
	D = *(*int32)(unsafe.Add(a, uint32(W)))
	if D&1 != 0 {
		goto R
	}
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = bd << (uint(bs) % 32)
	if uint32(D) < 4294967294 {
		goto S
	}
	bt = 0
T:
	bu = bt
U:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(dq+dr - -64))) = bu
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(ds+dt+68))) = b9
	du = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(du+dv+72))) = b8
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bv = dw + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bv
	H = *(*int32)(unsafe.Add(a, uint32(V)))
	if H&1 != 0 {
		goto V
	}
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv << (uint(bK) % 32)
	if uint32(H) < 4294967294 {
		goto W
	}
	bL = 0
X:
	bM = bL
Y:
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(dI+dJ+76))) = bM
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(dK+dL+80))) = b7
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(dM+dN+84))) = b6
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bN = dO + 88
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bN
	L = *(*int32)(unsafe.Add(a, uint32(U)))
	if L&1 != 0 {
		goto Z
	}
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bN << (uint(b2) % 32)
	if uint32(L) < 4294967294 {
		goto aa
	}
	b3 = 0
ab:
	b4 = b3
ac:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d0+d1+88))) = b4
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d2 + 92
	m.G0 = c + 16
	m.StepsLeft = b
	return
o:
	h = l0 + 32
	az = 1024
	if uint32(Q) < uint32(az) {
		i = az
		goto b
	}
	if uint32(Q) <= 1048576 {
		i = int32(1) << (uint(0-base.I32_clz(u+91)) % 32)
		goto b
	}
	i = (u + 1048667) & -1048576
b:
	cn = m.G0
	R = cn - 32
	m.G0 = R
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = v - S
	if uint32(w) < uint32(i) {
		goto ad
	}
	if uint32(w) <= uint32(i) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i + S
a:
	m.G0 = R + 32
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aJ = cq
	aK = cp
	goto p
ae:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	p = i - w
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(p) <= uint32(aA-v) {
		goto af
	}
	if i < 0 {
		goto ae
	}
	aB = aA - S
	aC = aB << 1
	if uint32(i) < uint32(aC) {
		goto ag
	}
	aD = i
ah:
	if 1073741823 <= uint32(aB) {
		goto ai
	}
	aE = aD
aj:
	m.StepsLeft = b - 1
	x = Fn3894(m, R+12, aE, w, l0+48)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if p != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aF + p
	co = *(*int32)(unsafe.Add(a, uint32(x)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = co + (T - aG)
	aI = aG - T
	if aI != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aH
	d3 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = d3
	goto a
af:
	if p != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v + p
	goto a
ao:
	base.MemoryFill(m, v, int32(0), p)
	goto ap
ag:
	aD = aC
	goto ah
ai:
	aE = 2147483647
	goto aj
ak:
	base.MemoryFill(m, aF, int32(0), p)
	goto al
am:
	base.MemoryCopy(m, aH, T, aI)
	goto an
q:
	U = au
	goto r
s:
	V = av
	goto t
u:
	W = aw
	goto v
w:
	X = ax
	goto x
z:
	aL = 2
	goto A
B:
	aN = 4
	goto C
D:
	aO = 8
	goto E
F:
	aQ = aP
	goto G
H:
	aR = 32
	goto I
J:
	aS = 64
	goto K
L:
	aT = -128
	goto M
N:
	aW = int32(uint32(z) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	aX = c + 8
	q = l0 + 56
	aY = c + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aZ == 0 {
		goto aq
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	d = aZ
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a1 < a2 {
		goto ar
	}
	if a1 <= a2 {
		goto as
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a4 != 0 {
		d = a4
		goto c
	}
	aa = d
	A = d + 4
d:
	cL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	B = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if uint32(cM) <= 23 {
		goto at
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ac = (0-ab)&7 + ab
	ad = ac + 24
	cO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if base.B2i32(uint32(cO) < uint32(ad))|base.B2i32(uint32(ad) < uint32(ab)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ad
	if ac != 0 {
		k = ac
		goto au
	}
e:
	m.StepsLeft = b - 1
	cP = Fn2611(m, B, 24)
	a = m.M
	b = m.StepsLeft
	ae = cP
av:
	if ae == 0 {
		goto aw
	}
	k = ae
au:
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cR
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	cS = *(*int32)(unsafe.Add(a, uint32(q)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if a5 != 0 {
		goto ax
	}
	a6 = k
ay:
	cU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	Fn3977(m, cU, a6)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cV + a7
	a8 = k
	a9 = a7
az:
	*(*uint8)(unsafe.Add(a, uint32(aX)+4)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(aX))) = a8
	bc = aW
	goto Q
aw:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	a0 = l0 + 60
	aa = a0
	A = a0
	goto d
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 != 0 {
		d = a3
		goto c
	}
	aa = d
	A = d
	goto d
as:
	a8 = d
	a9 = 0
	goto az
at:
	m.StepsLeft = b - 1
	cN = Fn2612(m, B, 24)
	a = m.M
	b = m.StepsLeft
	ae = cN
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	a6 = cT
	goto ay
O:
	bb = int32(uint32(z) >> (uint(ba) % 32))
	goto P
R:
	be = int32(uint32(D) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	bf = c + 8
	r = l0 + 56
	bg = c + 4
	bh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bh == 0 {
		goto aA
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bg)))
	e = bh
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bj < bk {
		goto aB
	}
	if bj <= bk {
		goto aC
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bm != 0 {
		e = bm
		goto f
	}
	af = e
	E = e + 4
g:
	df = *(*int32)(unsafe.Add(a, uint32(r)+8))
	F = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if uint32(dg) <= 23 {
		goto aD
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = (0-ag)&7 + ag
	ai = ah + 24
	di = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if base.B2i32(uint32(di) < uint32(ai))|base.B2i32(uint32(ai) < uint32(ag)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	if ah != 0 {
		l = ah
		goto aE
	}
h:
	m.StepsLeft = b - 1
	dj = Fn2611(m, F, 24)
	a = m.M
	b = m.StepsLeft
	aj = dj
aF:
	if aj == 0 {
		goto aG
	}
	l = aj
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = dl
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	bn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if bn != 0 {
		goto aH
	}
	bo = l
aI:
	do = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	Fn3977(m, do, bo)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dp + bp
	bq = l
	br = bp
aJ:
	*(*uint8)(unsafe.Add(a, uint32(bf)+4)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(bf))) = bq
	bu = be
	goto U
aG:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bi = l0 + 60
	af = bi
	E = bi
	goto g
aB:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if bl != 0 {
		e = bl
		goto f
	}
	af = e
	E = e
	goto g
aC:
	bq = e
	br = 0
	goto aJ
aD:
	m.StepsLeft = b - 1
	dh = Fn2612(m, F, 24)
	a = m.M
	b = m.StepsLeft
	aj = dh
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	bo = dn
	goto aI
S:
	bt = int32(uint32(D) >> (uint(bs) % 32))
	goto T
V:
	bw = int32(uint32(H) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	bx = c + 8
	s = l0 + 56
	by = c + 4
	bz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bz == 0 {
		goto aK
	}
	bB = *(*int32)(unsafe.Add(a, uint32(by)))
	f = bz
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bB < bC {
		goto aL
	}
	if bB <= bC {
		goto aM
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bE != 0 {
		f = bE
		goto i
	}
	ak = f
	I = f + 4
j:
	dx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	J = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if uint32(dy) <= 23 {
		goto aN
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(K)+4))
	am = (0-al)&7 + al
	an = am + 24
	dA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if base.B2i32(uint32(dA) < uint32(an))|base.B2i32(uint32(an) < uint32(al)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = an
	if am != 0 {
		n = am
		goto aO
	}
k:
	m.StepsLeft = b - 1
	dB = Fn2611(m, J, 24)
	a = m.M
	b = m.StepsLeft
	ao = dB
aP:
	if ao == 0 {
		goto aQ
	}
	n = ao
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dD
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	dE = *(*int32)(unsafe.Add(a, uint32(s)))
	bF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if bF != 0 {
		goto aR
	}
	bG = n
aS:
	dG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Fn3977(m, dG, bG)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dH + bH
	bI = n
	bJ = bH
aT:
	*(*uint8)(unsafe.Add(a, uint32(bx)+4)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(bx))) = bI
	bM = bw
	goto Y
aQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	bA = l0 + 60
	ak = bA
	I = bA
	goto j
aL:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if bD != 0 {
		f = bD
		goto i
	}
	ak = f
	I = f
	goto j
aM:
	bI = f
	bJ = 0
	goto aT
aN:
	m.StepsLeft = b - 1
	dz = Fn2612(m, J, 24)
	a = m.M
	b = m.StepsLeft
	ao = dz
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	dF = *(*int32)(unsafe.Add(a, uint32(I)))
	bG = dF
	goto aS
W:
	bL = int32(uint32(H) >> (uint(bK) % 32))
	goto X
Z:
	bO = int32(uint32(L) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	bP = c + 8
	t = l0 + 56
	bQ = c + 4
	bR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bR == 0 {
		goto aU
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	g = bR
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bT < bU {
		goto aV
	}
	if bT <= bU {
		goto aW
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bW != 0 {
		g = bW
		goto l
	}
	ap = g
	N = g + 4
m:
	dP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	O = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if uint32(dQ) <= 23 {
		goto aX
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ar = (0-aq)&7 + aq
	as = ar + 24
	dS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if base.B2i32(uint32(dS) < uint32(as))|base.B2i32(uint32(as) < uint32(aq)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = as
	if ar != 0 {
		o = ar
		goto aY
	}
n:
	m.StepsLeft = b - 1
	dT = Fn2611(m, O, 24)
	a = m.M
	b = m.StepsLeft
	at = dT
aZ:
	if at == 0 {
		goto a0
	}
	o = at
aY:
	dU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = dV
	*(*int32)(unsafe.Add(a, uint32(N))) = o
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if bX != 0 {
		goto a1
	}
	bY = o
a2:
	dY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	Fn3977(m, dY, bY)
	a = m.M
	b = m.StepsLeft
	dZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = dZ + bZ
	b0 = o
	b1 = bZ
a3:
	*(*uint8)(unsafe.Add(a, uint32(bP)+4)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(bP))) = b0
	b4 = bO
	goto ac
a0:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	bS = l0 + 60
	ap = bS
	N = bS
	goto m
aV:
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if bV != 0 {
		g = bV
		goto l
	}
	ap = g
	N = g
	goto m
aW:
	b0 = g
	b1 = 0
	goto a3
aX:
	m.StepsLeft = b - 1
	dR = Fn2612(m, O, 24)
	a = m.M
	b = m.StepsLeft
	at = dR
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	bY = dX
	goto a2
aa:
	b3 = int32(uint32(L) >> (uint(b2) % 32))
	goto ab
}
func Fn4776(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bA, l, bB, bC, bD, ai, aj, G, bE, ak, bF, bG, bH, u, al int32
	var bI, H, am, I, bJ, bK, bL, J, bM, bN, v, bO, bP, an, bQ, ao int32
	var ap, bR, bS, w, aq, ar, bT, as, bU, bV, K, at, L, bW, bX, bY int32
	var N, bZ, b0, x, b1, b2, au, b3, O, b4, av, b5, aw, ax, ay, j int32
	var az, b6, b7, g, aA, y, n, b8, b9, ca, aB, cb, aC, aD, aE, aF int32
	var cc, aG, cd, ce, cf, P, aH, aI, f, cg, Q, ch, R, aJ, S, ci int32
	var T, aK, U, r, cj, ck, cl, cm, z, cn, aL, co, aM, cp, cq, cr int32
	var cs, ct, cu, aN, o, V, aO, aP, cv, cw, A, B, cx, aQ, cy, cz int32
	var cA, aR, aS, aT, aU, W, cB, aV, cC, aW, X, aX, aY, c, aZ, a0 int32
	var cD, a1, cE, cF, s, a2, cG, cH, cI, a3, cJ, cK, cL, a4, cM, cN int32
	var Y, cO, cP, cQ, a5, cR, a6, cS, cT, cU, a7, cV, cW, cX, a8, cY int32
	var cZ, c0, t, c1, i, c2, C, c3, c4, a9, ba, bb, D, bc, Z, bd int32
	var E, c5, be, aa, bf, ab, c6, c7, c8, c9, bg, bh, bi, p, F, bj int32
	var da, db, dc, bk, bl, bm, dd, ac, de, q, d, bn, bo, df, dg, dh int32
	var bp, di, dj, dk, bq, dl, dm, ad, dn, do, dp, br, dq, dr, ds, dt int32
	var du, e, bs, bt, dv, dw, dx, bu, dy, dz, dA, bv, dB, dC, ae, dD int32
	var dE, dF, bw, dG, bx, dH, dI, dJ, dK, k int32
	var af, dL, by, dM, dN, ag, ah, bz int64
	h = 0
	bA = m.G0
	l = bA - 16
	m.G0 = l
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if bB == h {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ai = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	if 1 < uint32(aj) {
		k = h
		goto a
	}
	if aj != 1 {
		goto f
	}
	dL = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+4)))
	if dL<<32 == -498216206336 {
		U = h
		r = h
		goto d
	}
	k = h
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return k
o:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+296))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl<<3)+uint32(_consts[45]))))
	if cm&16 != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	aM = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if cp == 0 {
		goto r
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ct-4)))
	aN = cu
s:
	if aN == 0 {
		goto t
	}
	t = 3
	c1 = m.G0
	i = c1 - 32
	m.G0 = i
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if ba == t {
		goto u
	}
	if a9 != 25455664 {
		goto g
	}
	bb = C + 16
	D = 0
v:
	ag = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	if ag&4294967294 == 0 {
		p = t
		F = D
		goto e
	}
	if D != 0 {
		goto w
	}
	bc = -3
x:
	Z = bc + t
	bd = base.I32_wrap_i64(ag) >> 1
	if uint32(Z) < uint32(bd) {
		ab = Z
		bz = ag
		goto h
	}
	bg = Z
	bh = bd
	bi = D
y:
	p = bg - bh + 3
	F = bi
e:
	switch ba - 1 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8587116
	base.Wasm_trap_unreachable()
	for {
	}
B:
	by = 32
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(by)%64))))+4)))
	if dM<<(uint(by)%64) != -498216206336 {
		k = h
		goto a
	}
	U = h
	r = h
	goto d
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+296))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	switch ak - 58 {
	case 0, 1, 48, 53, 59, 60, 61, 62, 63, 64, 73, 74:
		goto i
	default:
	}
	if 251 <= uint32((ak+120)&255) {
		goto i
	}
	k = h
	goto a
C:
	if base.B2i32(af&1 == 0) == 0 {
		goto B
	}
	goto f
n:
	af = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	if af&4294967294 == 0 {
		goto C
	}
	k = h
	goto a
i:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+88))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+796))
	if bH != 0 {
		k = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(G)+300))
	al = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(al)+92))
	if bI == 0 {
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(al)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	w = bS
E:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ar&3 != 0 {
		goto F
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	as = bT
G:
	if as != 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	if bU != 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w&-1048576)+32))
	ay = bV + 1400
H:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = az
	b6 = 9
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(b6)
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	b7 = m.G0
	g = b7 - 16
	m.G0 = g
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aA == 45 {
		goto I
	}
	y = aA
J:
	switch y - 2 {
	case 0:
		n = az
		goto b
	default:
	case 3:
		goto K
	case 7:
		goto L
	case 11:
		goto M
	case 15:
		goto N
	case 19:
		goto O
	case 23:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
D:
	H = *(*int32)(unsafe.Add(a, uint32(u)+60))
	am = H & 3
	if 2 <= uint32(am) {
		goto Q
	}
	J = H & -4
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if bM&1 != 0 {
		goto R
	}
	v = J
S:
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if bO&1 != 0 {
		goto T
	}
	an = v
U:
	bQ = *(*int32)(unsafe.Add(a, uint32(an+32)))
	ao = bQ
V:
	ap = ao
W:
	w = ap
	goto E
X:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if am == 3 {
		goto X
	}
	I = H & -4
	bJ = 0
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	if bK&1 == bJ {
		ao = I
		goto V
	}
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	ap = bL & -8
	goto W
R:
	bN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	v = bN & -8
	goto S
T:
	bP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	an = bP & -8
	goto U
j:
	K = *(*int32)(unsafe.Add(a, uint32(u)+60))
	at = K & 3
	if 2 <= uint32(at) {
		goto Y
	}
	N = K & -4
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if bZ&1 != 0 {
		goto Z
	}
	x = N
aa:
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if b1&1 != 0 {
		goto ab
	}
	au = x
ac:
	b3 = *(*int32)(unsafe.Add(a, uint32(au+32)))
	O = b3
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+296))
	av = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if av != 0 {
		goto ad
	}
	aw = 0
ae:
	m.StepsLeft = b - 1
	ax = Fn4983(m, aq, w, b4-aw)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		k = h
		goto a
	}
	ay = ax
	goto H
F:
	as = 0
	goto G
Y:
	if at == 3 {
		goto o
	}
	L = K & -4
	bW = 0
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if bX&1 == bW {
		O = L
		goto k
	}
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	O = bY & -8
	goto k
Z:
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	x = b0 & -8
	goto aa
ab:
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	au = b2 & -8
	goto ac
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aw = b5 + 33
	goto ae
af:
	if P != 0 {
		U = ay
		r = P
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+1100))
	if 2 <= cg {
		goto ag
	}
ah:
	k = 0
	goto a
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+56)))
	aB = *(*int32)(unsafe.Add(a, uint32(ca+n<<2)+876))
	if aB != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	aC = Fn5434(m, j, y)
	a = m.M
	b = m.StepsLeft
	aD = j + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	if aC == 0 {
		goto aj
	}
	aF = g + 12
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = 0
	m.StepsLeft = b - 1
	cd = Fn1633(m, j, y, base.B2i32(cc != aG), aF, aG)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = cd
	aH = cf
	aI = ce
al:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	m.G0 = g + 16
	goto af
K:
	n = 1
	goto b
P:
	n = 6
	goto b
O:
	n = 5
	goto b
N:
	n = 4
	goto b
M:
	n = 3
	goto b
L:
	n = 2
	goto b
I:
	y = 2
	goto J
aj:
	P = 0
	aH = aE
	aI = aD
	goto al
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j + 20
	cb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cb
	aF = g + 12
	goto ak
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+1100)) = 0
	Q = f + 1104
	ch = *(*int32)(unsafe.Add(a, uint32(f)+1104))
	if Q == ch {
		goto am
	}
an:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	S = f + 1128
	ci = *(*int32)(unsafe.Add(a, uint32(f)+1128))
	if S == ci {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = 0
	goto ah
am:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	R = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1104)) = R + 3936
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+3940))
	*(*int32)(unsafe.Add(a, uint32(f)+1108)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+3940)) = Q
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1128)) = T + 3816
	aK = *(*int32)(unsafe.Add(a, uint32(T)+3820))
	*(*int32)(unsafe.Add(a, uint32(f)+1132)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+3820)) = S
	goto ap
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(z)+64))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = cn + aL
	co = *(*int32)(unsafe.Add(a, uint32(z)+72))
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = co + aL
	goto q
l:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dK)+308)) = 8453745
	k = 1
	goto a
r:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aN = cq
	goto s
t:
	o = *(*int32)(unsafe.Add(a, uint32(r)))
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aO = 1023
	aP = int32(uint32(V)>>11) & aO
	if aP != aO {
		goto aq
	}
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(cw+5))))
	B = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if B == 0 {
		W = A
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aQ = cx&15 - 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cy&8 != 0 {
		goto ar
	}
	cA = *(*int32)(unsafe.Add(a, uint32(B+aQ<<2)+44))
	aR = cA
as:
	aS = int32(uint32(aR) >> 8)
	if aS == 16777215 {
		W = A
		goto m
	}
	aT = aS + 1
	if uint32(A) < uint32(aT) {
		goto at
	}
	aU = A
au:
	W = aU
m:
	cB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	cC = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = cC
	X = W
	aX = cB
	aY = aV
av:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = int32(uint32(aX)>>6) & 31
	if uint32(aZ) < uint32(X) {
		goto aw
	}
	a0 = X
ax:
	cD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a1 = 16
	cE = *(*int32)(unsafe.Add(a, uint32(cD-a1)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aW)>>6)&31)+uint32(_consts[46]))))
	s = c + a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a2 == cG {
		goto ay
	}
	a3 = a2
az:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cK = 141
	*(*uint8)(unsafe.Add(a, uint32(a3+cJ))) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = cL + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a4
	Y = a4
aA:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if cO == Y {
		goto aB
	}
	a5 = Y
aC:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5+cR))) = uint8(a6)
	cS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cS + a6
aD:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cU + 1
	m.StepsLeft = b - 1
	Fn4709(m, s, a0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4709(m, s, cE)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a7 == cV {
		goto aE
	}
	a8 = a7
aF:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(a8+cY))) = uint8(cF)
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cZ + 1
aG:
	m.StepsLeft = b - 1
	Fn4707(m, c, base.I64_extend_i32_u(aY), 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, c, base.I64_extend_i32_u(U), 12)
	a = m.M
	b = m.StepsLeft
	goto l
aq:
	aW = V
	X = aP
	aX = V
	aY = o
	goto av
ar:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(B+aQ<<1)+36)))
	aR = cz
	goto as
at:
	aU = aT
	goto au
aw:
	a0 = aZ
	goto ax
aH:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = cN
	goto aA
ay:
	m.StepsLeft = b - 1
	cH = Fn1773(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		goto aH
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a3 = cI
	goto az
aI:
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cT)
	goto aD
aB:
	m.StepsLeft = b - 1
	cP = Fn1773(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		goto aI
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = cQ
	goto aC
aJ:
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(c0)
	goto aG
aE:
	m.StepsLeft = b - 1
	cW = Fn1773(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		goto aJ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = cX
	goto aF
aK:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = d + 16
	bo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	df = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bo == df {
		goto aL
	}
	bp = bo
aM:
	di = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(bp+di))) = uint8(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bq = dk + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bq
	ad = bq
aN:
	dn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dn == ad {
		goto aO
	}
	br = ad
aP:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(br+dq))) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ds + 1
aQ:
	du = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = du + 1
	m.StepsLeft = b - 1
	Fn4706(m, d, q)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = e + 16
	bt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bt == dv {
		goto aR
	}
	bu = bt
aS:
	dy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dz = 45
	*(*uint8)(unsafe.Add(a, uint32(bu+dy))) = uint8(dz)
	dA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bv = dA + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bv
	ae = bv
aT:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dD == ae {
		goto aU
	}
	bw = ae
aV:
	dG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(bw+dG))) = uint8(bx)
	dH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dH + bx
aW:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = dJ + 1
	m.StepsLeft = b - 1
	Fn4706(m, e, q)
	a = m.M
	b = m.StepsLeft
	goto l
c:
	m.G0 = i + 32
	goto aK
h:
	if bz&4294967288 == 0 {
		goto aX
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	c9 = Fn4829(m, c8, aM, ab)
	a = m.M
	b = m.StepsLeft
	q = c9
	goto c
g:
	E = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	be = *(*int32)(unsafe.Add(a, uint32(c5)))
	if be == E {
		p = t
		F = E
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(be+24)))
	if ah&4294967294 == 0 {
		p = t
		F = E
		goto e
	}
	aa = 0
	bf = base.I32_wrap_i64(ah) >> 1
	if uint32(bf) <= uint32(aa) {
		bg = aa
		bh = bf
		bi = E
		goto y
	}
	ab = aa
	bz = ah
	goto h
u:
	if a9 != 25455664 {
		goto g
	}
	dN = *(*int64)(unsafe.Add(a, uint32(C+24)))
	bb = C + 16
	D = base.B2i32(dN&4294967294 != 0)
	goto v
w:
	bc = -2
	goto x
aX:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	c7 = Fn4759(m, c6, aM, ab<<3+40)
	a = m.M
	b = m.StepsLeft
	q = c7
	goto c
A:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto aY
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ac
	m.StepsLeft = b - 1
	de = Fn4830(m, bl, p&255, bk-ac, i+16)
	a = m.M
	b = m.StepsLeft
	q = de
	goto c
z:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = bj
	da = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bj
	m.StepsLeft = b - 1
	dc = Fn4830(m, db, p&255, da, i+8)
	a = m.M
	b = m.StepsLeft
	q = dc
	goto c
aY:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bm
	m.StepsLeft = b - 1
	dd = Fn4830(m, bl, p&255, bk, i+12)
	a = m.M
	b = m.StepsLeft
	q = dd
	goto c
aZ:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = dm
	goto aN
aL:
	m.StepsLeft = b - 1
	dg = Fn11088(m, bn, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dg == 0 {
		goto aZ
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bp = dh
	goto aM
a0:
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(dt)
	goto aQ
aO:
	m.StepsLeft = b - 1
	do = Fn11088(m, bn, 1, 64)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		goto a0
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = dp
	goto aP
a1:
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = dC
	goto aT
aR:
	m.StepsLeft = b - 1
	dw = Fn11088(m, bs, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dw == 0 {
		goto a1
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bu = dx
	goto aS
a2:
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(dI)
	goto aW
aU:
	m.StepsLeft = b - 1
	dE = Fn11088(m, bs, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		goto a2
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bw = dF
	goto aV
}
func Fn4777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, y, at, g, au, z, o, A, B, C, D, av, aw, E, p, F int32
	var G, q, H, I, J, K, j, ax, ay, az, aA, k, aB, L, aC, aD int32
	var N, d, h, aE, O, aF, aG, aH, P, aI, aJ, aK, Q, aL, aM, r int32
	var aN, aO, aP, R, aQ, aR, aS, aT, aU, S, i, T, aV, aW, aX, U int32
	var aY, aZ, a0, V, a1, a2, a3, W, a4, a5, a6, X, a7, a8, s, a9 int32
	var ba, bb, Y, bc, bd, be, bf, bg, e, Z, aa, bh, bi, bj, ab, bk int32
	var bl, bm, ac, bn, bo, t, bp, bq, br, ad, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, u, c, f, ae, l, bB, bC, af, bD, bE, bF, ag, bG int32
	var bH, v, bI, bJ, bK, ah, bL, bM, bN, bO, bP, ai, bQ, bR, bS, aj int32
	var bT, bU, bV, bW, bX, ak, bY, bZ, b0, al, b1, b2, w, b3, b4, b5 int32
	var am, b6, b7, b8, b9, ca, an, cb, cc, cd, ao, ce, cf, cg, ch, ap int32
	var x int32
	var aq, ar, as int64
	_ = aD
	n = l1
	y = 0
	at = m.G0
	g = at - 16
	m.G0 = g
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if au == y {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	E = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E-4)))
	F = 0
	G = base.B2i32(p != F)
	if p == F {
		j = G
		goto a
	}
	q = E
	H = p
	I = G
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int64)(unsafe.Add(a, uint32(q)))
	if 18446743536838639615 < uint64(as) {
		x = 0
		goto c
	}
	J = base.B2i32(18446743532543672319 < uint64(as)) & I
	K = H - 1
	if K != 0 {
		q = q + 8
		H = K
		I = J
		goto e
	}
	j = J
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+296))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az<<3)+uint32(_consts[45]))))
	if aA&16 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	aD = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if N == 2 {
		goto h
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bx != 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4831(m, g+12, by, N)
	a = m.M
	b = m.StepsLeft
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if bz == 0 {
		goto j
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	u = bA
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = c + 16
	ae = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j != 0 {
		goto l
	}
	if l == ae {
		goto m
	}
	ak = l
n:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bZ = 217
	*(*uint8)(unsafe.Add(a, uint32(ak+bY))) = uint8(bZ)
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = al
	w = al
o:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b3 == w {
		goto p
	}
	am = w
q:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(am+b6))) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b8 + 1
r:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ca + 1
	m.StepsLeft = b - 1
	Fn4706(m, c, u)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if an == cb {
		goto s
	}
	ao = an
t:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(ao+ce))) = uint8(n)
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cf + 1
b:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto u
	}
	ap = 8398003
v:
	*(*int32)(unsafe.Add(a, uint32(ch)+308)) = ap
	x = 1
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
j:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	z = base.I32_wrap_i64(aq)
	if z == 0 {
		j = y
		goto a
	}
	o = base.I32_wrap_i64(int64(uint64(aq) >> 32))
	A = z
	B = 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int64)(unsafe.Add(a, uint32(o)))
	if 18446743536838639615 < uint64(ar) {
		x = 0
		goto c
	}
	C = base.B2i32(18446743532543672319 < uint64(ar)) & B
	D = A - 1
	if D != 0 {
		o = o + 8
		A = D
		B = C
		goto w
	}
	j = C
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+64))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aB + L
	aC = *(*int32)(unsafe.Add(a, uint32(k)+72))
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = aC + L
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = d + 16
	aE = 0
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if O == aF {
		goto x
	}
	P = O
y:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = 107
	*(*uint8)(unsafe.Add(a, uint32(P+aI))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Q = aK + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	r = Q
z:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aN == r {
		goto A
	}
	R = r
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(R+aQ))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aS + 1
C:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+68))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aU + S
	i = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = i + S
	m.StepsLeft = b - 1
	Fn4706(m, d, i)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if T == aV {
		goto D
	}
	U = T
E:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(U+aY))) = uint8(aE)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aZ + 1
F:
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if V == a1 {
		goto G
	}
	W = V
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(W+a4))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	s = X
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a9 == s {
		goto J
	}
	Y = s
K:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+bc))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = be + 1
L:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bg + 1
	m.StepsLeft = b - 1
	Fn4706(m, d, i)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = e + 16
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aa == bh {
		goto M
	}
	ab = aa
N:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bl = 98
	*(*uint8)(unsafe.Add(a, uint32(ab+bk))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ac = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	t = ac
O:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bp == t {
		goto P
	}
	ad = t
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+bs))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bu + 1
R:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bw + 1
	m.StepsLeft = b - 1
	Fn4706(m, e, i)
	a = m.M
	b = m.StepsLeft
	u = i
	goto k
S:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = aM
	goto z
x:
	m.StepsLeft = b - 1
	aG = Fn1773(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	P = aH
	goto y
T:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aT)
	goto C
A:
	m.StepsLeft = b - 1
	aO = Fn1773(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	R = aP
	goto B
U:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(a0)
	goto F
D:
	m.StepsLeft = b - 1
	aW = Fn1773(m, h, 1)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = aX
	goto E
V:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	s = a8
	goto I
G:
	m.StepsLeft = b - 1
	a2 = Fn11088(m, h, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		goto V
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = a3
	goto H
W:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(bf)
	goto L
J:
	m.StepsLeft = b - 1
	ba = Fn11088(m, h, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto W
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Y = bb
	goto K
X:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	t = bo
	goto O
M:
	m.StepsLeft = b - 1
	bi = Fn11088(m, Z, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = bj
	goto N
Y:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bv)
	goto R
P:
	m.StepsLeft = b - 1
	bq = Fn11088(m, Z, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto Y
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ad = br
	goto Q
l:
	if l == ae {
		goto Z
	}
	af = l
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bE = 216
	*(*uint8)(unsafe.Add(a, uint32(af+bD))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = bF + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	v = ag
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bI == v {
		goto ac
	}
	ah = v
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+bL))) = uint8(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bN + 1
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bP + 1
	m.StepsLeft = b - 1
	Fn4706(m, c, u)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ai == bQ {
		goto af
	}
	aj = ai
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(aj+bT))) = uint8(n)
	bU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bU + 1
	goto b
ah:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = bH
	goto ab
Z:
	m.StepsLeft = b - 1
	bB = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto ah
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	af = bC
	goto aa
ai:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bO)
	goto ae
ac:
	m.StepsLeft = b - 1
	bJ = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		goto ai
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = bK
	goto ad
aj:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bV)
	goto b
af:
	m.StepsLeft = b - 1
	bR = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto aj
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = bS
	goto ag
ak:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = b2
	goto o
m:
	m.StepsLeft = b - 1
	bW = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto ak
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = bX
	goto n
al:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(b9)
	goto r
p:
	m.StepsLeft = b - 1
	b4 = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		goto al
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = b5
	goto q
am:
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cg)
	goto b
s:
	m.StepsLeft = b - 1
	cc = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		goto am
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ao = cd
	goto t
u:
	ap = 8397899
	goto v
}
func Fn4907(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, f, e, h, H, p, I, i, J, K, j, q, L, N, O int32
	var P, Q, r, R, k, S, T, l, s, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, t, g, aC, aD, aE int32
	var aF, u, v, aG, aH, aI, aJ, w, n, aK, x, aL, aM, aN, aO, y int32
	var z, aP, aQ, aR, o, A, B, aS, aT, aU, C, D, E int32
	var aV, F, aW, aX, G, aY int64
	_, _, _, _, _, _, _, _, _ = O, W, aa, ag, al, ap, av, aA, aU
	d = m.G0
	b = d + -64
	m.G0 = b
	f = l0 + 26
	e = 0
	h = l2 + 8
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h+H))))
	switch p - 3 {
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
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	default:
	case 11:
		goto p
	case 12:
		goto q
	case 14:
		goto r
	}
a:
	if uint32(p) < 13 {
		goto s
	}
	E = 8
t:
	e = E + e
	h = h + 1
	goto e
r:
	m.G0 = b - -64
	m.StepsLeft = c
	return
o:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	o = *(*int32)(unsafe.Add(a, uint32(l1+aR+e)))
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(A) < 8 {
		goto a
	}
	B = -4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A & B
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	m.StepsLeft = c - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+-32, 8409585)
	a = m.M
	c = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if C == D&B {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D&3 | C
	goto a
q:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aN != 1 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8500813
	z = l1 + aO + e
	aX = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aX
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -60
	m.StepsLeft = c - 1
	Fn3522(m, d+-32, d+-16, d+-44)
	a = m.M
	c = m.StepsLeft
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aP == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if G == aY {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = G
b:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aQ)
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + -60
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25428336
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8500766
	x = l1 + aK + e
	aV = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aV
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -49
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -4
	m.StepsLeft = c - 1
	Fn3522(m, d+-32, d+-16, d+-44)
	a = m.M
	c = m.StepsLeft
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aM == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if F == aW {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = F
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto a
n:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	t = l1 + aB + e
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	switch g & 7 {
	case 0:
		goto u
	default:
		goto a
	case 4:
		goto v
	}
m:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.StepsLeft = c - 1
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+ax+e, 8518652)
	a = m.M
	c = m.StepsLeft
	goto a
l:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aq != 1 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	m.StepsLeft = c - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+ar+e, 8409406)
	a = m.M
	c = m.StepsLeft
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aw)
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + -32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25428336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+24))
	m.StepsLeft = c - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+am+e, 8493420)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + -32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25428336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	m.StepsLeft = c - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+ai+e, 8479167)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto a
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab != 1 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.StepsLeft = c - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+ac+e, 8425767)
	a = m.M
	c = m.StepsLeft
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ah)
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + -32
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25428336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.StepsLeft = c - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+X+e, 8425732)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto a
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if P != 1 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	r = l1 + Q + e
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if R == 0 {
		goto a
	}
	k = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if S == k {
		goto w
	}
	l = k
	s = k
x:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = c - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 8508795)
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = s
	goto a
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25428336
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + -32
	i = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if J == i {
		goto y
	}
	j = i
	q = i
z:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = c - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1+I+e, 8508666)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto a
y:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	j = l0
	q = K
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = q
	goto B
w:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	l = l0
	s = T
	goto x
d:
	if n == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	goto a
v:
	v = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g ^ v
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	m.StepsLeft = c - 1
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+-32, 8525271)
	a = m.M
	c = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI != 0 {
		goto C
	}
	w = 2
D:
	n = w
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	m.StepsLeft = c - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+-32, 8525271)
	a = m.M
	c = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 0 {
		goto E
	}
	u = 2
F:
	n = u
	goto d
E:
	u = aF
	goto F
C:
	w = aJ | v
	goto D
s:
	E = 4
	goto t
}
func Fn4973(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bu, F, G, bv, ao, bw, bx, by, bz, c, i, ap, bA, h, d int32
	var f, bB, bC, H, bD, bE, aq, I, ar, as, bF, bG, at, J, au, av int32
	var bH, bI, aw, bJ, v, bK, ax, K, ay, az, bL, bM, aA, bN, L, bO int32
	var N, aB, w, O, aC, aD, x, bP, aE, bQ, P, aF, aG, bR, Q, aH int32
	var R, aI, aJ, bS, bT, bU, aK, aL, aM, aN, S, aO, aP, T, k, e int32
	var g, bV, bW, U, bX, bY, aQ, V, aR, aS, bZ, b0, aT, W, aU, aV int32
	var b1, b2, aW, b3, y, b4, aX, X, aY, aZ, b5, b6, a0, b7, Y, b8 int32
	var Z, a1, z, aa, a2, a3, A, b9, a4, ca, ab, a5, a6, cb, ac, a7 int32
	var ad, a8, a9, cc, cd, ce, ba, bb, bc, bd, be, l, r, cf, cg, bf int32
	var ch, ci, cj, bg, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, B, cu int32
	var cv, bh, cw, cx, cy, cz, cA, ae, cB, cC, bi, af, s, cD, q, j int32
	var C, cE, ag, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, ah, ai, cP int32
	var t, cQ, cR, cS, bj, cT, n, bk, aj, bl, bm, bn, ak, bo, o, al int32
	var bp, D, bq, cU, br, cV, am, p, u, cW, cX, bs, cY, cZ, c0, bt int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, an, da, db, dc int32
	_, _, _, _, _ = bx, by, bU, ce, cy
	E = l0 & -1048576
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = bu & -4
	G = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if G == 0 {
		c = F
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if bv != 0 {
		c = F
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(E)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bw == 5 {
		goto v
	}
w:
	by = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ao)+48)), base.Ui32(G)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = bz & -4
m:
	i = *(*int32)(unsafe.Add(a, uint32(E)+32))
	ap = 0
	bA = m.G0
	h = bA - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ap
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	f = c + 56
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+36))
	H = bB + bC
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = H
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if uint32(bD) < uint32(H) {
		goto x
	}
y:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bE != 0 {
		goto z
	}
A:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if bG != 0 {
		goto B
	}
C:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = bI
	if aw != 0 {
		goto D
	}
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = bJ
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	v = c + 64
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if bK != 0 {
		goto F
	}
G:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = bM
	if aA != 0 {
		goto H
	}
I:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = bN
	L = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
	bO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if bO == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if aB&-4 != 108 {
		goto J
	}
K:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aG == 0 {
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Q = bR
	aH = aG << 2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	aI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(aI) < 8 {
		goto o
	}
	aJ = -4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aI & aJ
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	m.StepsLeft = b - 1
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, N, h+8, 8409585)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aK == aL&aJ {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aL&3 | aK
o:
	aM = 4
	aN = aH - aM
	if aN != 0 {
		Q = Q + aM
		aH = aN
		goto L
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if S == 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if aO == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(S+8)))
	T = aP
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	g = k + 8
	bV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+36))
	U = bV + bW
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))) = U
	bX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	if uint32(bX) < uint32(U) {
		goto N
	}
O:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bY != 0 {
		goto P
	}
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if b0 != 0 {
		goto R
	}
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))) = b2
	if aW != 0 {
		goto T
	}
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))) = b3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	y = k + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	if b4 != 0 {
		goto V
	}
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))) = b6
	if a0 != 0 {
		goto X
	}
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = b7
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if b8 == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if a1&-4 != 108 {
		goto Z
	}
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if a6 == 0 {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)+60))
	ac = cb
	a7 = a6 << 2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if uint32(a8) < 8 {
		goto r
	}
	a9 = -4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a8 & a9
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	m.StepsLeft = b - 1
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, Z, h+8, 8409585)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ba == bb&a9 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bb&3 | ba
r:
	bc = 4
	bd = a7 - bc
	if bd != 0 {
		ac = ac + bc
		a7 = bd
		goto ab
	}
q:
	be = T + 4
	if be != aP+aO<<2 {
		T = be
		goto M
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		goto c
	}
	r = l & -1048576
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	if cf == 0 {
		goto ac
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l-8)))
	bf = cg & -4
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(bf)))
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ch)+8))))
	if ci == 0 {
		goto c
	}
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(cj)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)+32))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	if ck == 1 {
		goto ae
	}
af:
	cp = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, cp, l, cr)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(cs) < 6 {
		goto e
	}
	ct = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if ct == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(B)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+48))
	m.StepsLeft = b - 1
	m.T0[cv].(func(*base.Module, int32, int32, int32, int32))(m, h+8, B, c+24, 8505847)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bh == 0 {
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	m.StepsLeft = b - 1
	cy = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, B, bh, 8521935)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(cz) < 6 {
		goto f
	}
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+8))))
	if cA == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ae)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	m.StepsLeft = b - 1
	m.T0[cC].(func(*base.Module, int32, int32, int32, int32))(m, h+8, ae, c+28, 8505847)
	a = m.M
	b = m.StepsLeft
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bi == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4921(m, bi, ae)
	a = m.M
	b = m.StepsLeft
f:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = af
	s = c + 20
	cD = m.G0
	q = cD - 16
	m.G0 = q
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	if j == af {
		goto b
	}
	C = j & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if cE != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C)+32))
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	if cF == 0 {
		goto b
	}
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(cG)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto b
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if cH == 1 {
		goto ag
	}
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, cM, j, cO)
	a = m.M
	b = m.StepsLeft
b:
	ah = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if ai == 0 {
		goto s
	}
	if j != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = s
	m.StepsLeft = b - 1
	Fn1422(m, ai, ai+128, q+8, 20)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = q + 16
	m.G0 = h + 16
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = bj
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	n = c + 48
	bk = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if bk != 4 {
		goto ak
	}
al:
	aj = c + 56
	m.StepsLeft = b - 1
	Fn2610(m, aj)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	if bl != 0 {
		goto am
	}
an:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	if bm != 0 {
		goto ao
	}
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	if bn != 0 {
		goto aq
	}
ar:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	if ak != 0 {
		goto as
	}
at:
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if o != 0 {
		goto au
	}
av:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c9 != 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an == c {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(da))) = an
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = db
t:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	dc = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(dc))
	m.StepsLeft = b
	return
v:
	bx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ao)+56)), base.Ui32(G)))
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))) = H
	goto y
z:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	if I != 0 {
		goto aw
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = aq
	if as == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2133(m, as)
	a = m.M
	b = m.StepsLeft
g:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = bF
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	goto A
aw:
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aq
	if ar == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2133(m, ar)
	a = m.M
	b = m.StepsLeft
	goto g
B:
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = 0
	if J != 0 {
		goto ax
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if av == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2133(m, av)
	a = m.M
	b = m.StepsLeft
h:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = 0
	goto C
ax:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = at
	if au == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2133(m, au)
	a = m.M
	b = m.StepsLeft
	goto h
D:
	m.StepsLeft = b - 1
	Fn2133(m, aw)
	a = m.M
	b = m.StepsLeft
	goto E
F:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = 0
	if K != 0 {
		goto ay
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if az == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2133(m, az)
	a = m.M
	b = m.StepsLeft
i:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = 0
	goto G
ay:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ax
	if ay == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2133(m, ay)
	a = m.M
	b = m.StepsLeft
	goto i
H:
	m.StepsLeft = b - 1
	Fn2133(m, aA)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	w = ap
	O = aB
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+156+w<<2)))
	aD = O + (c + 48) + w*20
	if aC != aD {
		goto aA
	}
	P = O
aB:
	aF = w + 1
	if uint32(aF) < uint32(int32(uint32(P-108)>>2)) {
		w = aF
		O = P
		goto az
	}
	goto K
aA:
	x = aC
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	Fn4907(m, N, x, bP)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aE != aD {
		x = aE
		goto aC
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	P = bQ
	goto aB
N:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))) = U
	goto O
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	if V != 0 {
		goto aD
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = aQ
	if aS == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn2133(m, aS)
	a = m.M
	b = m.StepsLeft
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto Q
aD:
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ
	if aR == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn2133(m, aR)
	a = m.M
	b = m.StepsLeft
	goto j
R:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))) = 0
	if W != 0 {
		goto aE
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aV == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2133(m, aV)
	a = m.M
	b = m.StepsLeft
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))) = 0
	goto S
aE:
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aT
	if aU == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2133(m, aU)
	a = m.M
	b = m.StepsLeft
	goto k
T:
	m.StepsLeft = b - 1
	Fn2133(m, aW)
	a = m.M
	b = m.StepsLeft
	goto U
V:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))) = 0
	if X != 0 {
		goto aF
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aZ == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn2133(m, aZ)
	a = m.M
	b = m.StepsLeft
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = 0
	goto W
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aX
	if aY == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn2133(m, aY)
	a = m.M
	b = m.StepsLeft
	goto l
X:
	m.StepsLeft = b - 1
	Fn2133(m, a0)
	a = m.M
	b = m.StepsLeft
	goto Y
Z:
	z = 0
	aa = a1
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+108+z<<2)))
	a3 = aa + k + z*20
	if a2 != a3 {
		goto aH
	}
	ab = aa
aI:
	a5 = z + 1
	if uint32(a5) < uint32(int32(uint32(ab-108)>>2)) {
		z = a5
		aa = ab
		goto aG
	}
	goto aa
aH:
	A = a2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	Fn4907(m, Z, A, b9)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if a4 != a3 {
		A = a4
		goto aJ
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+84))
	ab = ca
	goto aI
ac:
	bf = r + 32
	goto ad
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+68))
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn+172)))
	if cm != co {
		goto c
	}
	goto af
ag:
	cI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+68))
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK+172)))
	if cJ != cL {
		goto b
	}
	goto ah
s:
	if j == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if t == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if cQ != 1 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if s == cR {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn1413(m, t+128, q+12)
	a = m.M
	b = m.StepsLeft
	goto a
ai:
	cP = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if cP != 0 {
		goto a
	}
	goto aj
aK:
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = 0
	goto a
ak:
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	m.StepsLeft = b - 1
	Fn2133(m, bl)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2133(m, bm)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2133(m, bn)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if bo != 8 {
		goto aL
	}
aM:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto at
aL:
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	goto aM
au:
	if o != 0 {
		goto aN
	}
aO:
	goto av
aN:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bp != 0 {
		goto aP
	}
	am = al
aQ:
	if am != 4 {
		goto aR
	}
aS:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto d
	}
	u = p & -1048576
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if cW == 0 {
		goto aT
	}
	cX = *(*int32)(unsafe.Add(a, uint32(p-8)))
	bs = cX & -4
aU:
	cY = *(*int32)(unsafe.Add(a, uint32(bs)))
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cY)+8))))
	if cZ == 0 {
		goto d
	}
	c0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(c0)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(u)+32))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+16)))
	if c1 == 1 {
		goto aV
	}
u:
	c6 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, c6, p, c8)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto aO
aP:
	D = al
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	if bq != 0 {
		goto aX
	}
aY:
	br = D + 4
	if uint32(br) < uint32(al+bp<<2) {
		D = br
		goto aW
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = cV
	goto aQ
aX:
	m.StepsLeft = b - 1
	cU = Fn4971(m, bq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	goto aY
aR:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	bs = u + 32
	goto aU
aV:
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+68))
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+172)))
	if c3 != c5 {
		goto d
	}
	goto u
	goto u
}
func Fn4984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, ah, C, f, D, ai, E, g, aj, F, h, ak, al, am, an, ao int32
	var i, ap, aq, j, G, a0, ar, k, H, a1, l, as, at, au, av, n int32
	var I, a2, J, aw, K, o, ax, L, p, ay, az, c, N, aA, q, O int32
	var P, Q, aB, aC, a3, R, aD, S, r, aE, T, s, aF, aG, U, aH int32
	var V, t, aI, aJ, u, aK, aL, aM, v, W, a4, aN, X, aO, w, aP int32
	var x, Y, a5, aQ, y, Z, a6, aa, aR, z, aS, ab, ac, aT, aU, a7 int32
	var ad, aV, ae, A, aW, af, B, aX, aY, ag, aZ, d int32
	e = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ah == e {
		c = e
		goto a
	}
	C = ah << 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if l1 != 0 {
		goto h
	}
	if l2 == 0 {
		c = e
		goto a
	}
	J = f
	aw = C
	K = e
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ax&1 == 0 {
		p = K
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if L&251658240 == 83886080 {
		p = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ax & -4
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = (L+16777216)&251658240 | L&-251658241
	p = 1
c:
	ay = 4
	az = aw - ay
	if az != 0 {
		J = J + ay
		aw = az
		K = p
		goto i
	}
	c = p
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N == 0 {
		d = c
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if aA == 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(N+8)))
	O = q + aA<<2
	if l1 != 0 {
		goto j
	}
	if l2 == 0 {
		d = c
		goto b
	}
	ab = q
	ac = c
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT - -64)))
	if aU != 0 {
		goto l
	}
	ag = ac
m:
	aZ = ab + 4
	if aZ != O {
		ab = aZ
		ac = ag
		goto k
	}
	d = ag
b:
	m.StepsLeft = b
	return d
h:
	if l2 == 0 {
		goto n
	}
	am = C - 4
	if am == 0 {
		goto o
	}
	an = 1
	ao = int32(uint32(am)>>2) + an
	i = f
	ap = 0
	aq = ao & 2147483646
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if G&251658240 != 83886080 {
		goto q
	}
	ar = ap
r:
	k = *(*int32)(unsafe.Add(a, uint32(i+4)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if H&251658240 != 83886080 {
		goto s
	}
	l = ar
t:
	as = i + 8
	at = aq - 2
	if at != 0 {
		i = as
		ap = l
		aq = at
		goto p
	}
	if ao&an == 0 {
		c = l
		goto a
	}
	au = as
	av = l
u:
	n = *(*int32)(unsafe.Add(a, uint32(au)))
	I = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if I&251658240 == 83886080 {
		c = av
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a2 & -4
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = (I+16777216)&251658240 | I&-251658241
	c = 1
	goto a
n:
	D = f
	ai = C
	E = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aj&1 != 0 {
		h = E
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if F&251658240 == 83886080 {
		h = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj & -4
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = (F+16777216)&251658240 | F&-251658241
	h = 1
d:
	ak = 4
	al = ai - ak
	if al != 0 {
		D = D + ak
		ai = al
		E = h
		goto v
	}
	c = h
	goto a
o:
	au = f
	av = 0
	goto u
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a0 & -4
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = (G+16777216)&251658240 | G&-251658241
	ar = 1
	goto r
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a1 & -4
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = (H+16777216)&251658240 | H&-251658241
	l = 1
	goto t
j:
	if l2 == 0 {
		goto w
	}
	V = q
	t = c
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI - -64)))
	if aJ == 0 {
		z = t
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(aI+60)))
	aK = aJ << 2
	aL = 4
	aM = aK - aL
	if aM&aL != 0 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if W&251658240 != 83886080 {
		goto z
	}
	aN = t
A:
	X = aN
	aO = u + 4
B:
	if aM == 0 {
		z = X
		goto e
	}
	w = aO
	aP = X
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Y&251658240 != 83886080 {
		goto D
	}
	aQ = aP
E:
	y = *(*int32)(unsafe.Add(a, uint32(w+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Z&251658240 != 83886080 {
		goto F
	}
	aa = aQ
G:
	aR = w + 8
	if aR != u+aK {
		w = aR
		aP = aa
		goto C
	}
	z = aa
e:
	aS = V + 4
	if aS != O {
		V = aS
		t = z
		goto x
	}
	d = z
	goto b
w:
	P = q
	Q = c
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB - -64)))
	if aC != 0 {
		goto I
	}
	U = Q
J:
	aH = P + 4
	if aH != O {
		P = aH
		Q = U
		goto H
	}
	d = U
	goto b
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(aB+60)))
	R = a3
	aD = aC << 2
	S = Q
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aE&1 != 0 {
		s = S
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if T&251658240 == 83886080 {
		s = S
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aE & -4
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = (T+16777216)&251658240 | T&-251658241
	s = 1
f:
	aF = 4
	aG = aD - aF
	if aG != 0 {
		R = R + aF
		aD = aG
		S = s
		goto K
	}
	U = s
	goto J
y:
	X = t
	aO = u
	goto B
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = a4 & -4
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = (W+16777216)&251658240 | W&-251658241
	aN = 1
	goto A
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a5 & -4
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = (Y+16777216)&251658240 | Y&-251658241
	aQ = 1
	goto E
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a6 & -4
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = (Z+16777216)&251658240 | Z&-251658241
	aa = 1
	goto G
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(aT+60)))
	ad = a7
	aV = aU << 2
	ae = ac
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aW&1 == 0 {
		B = ae
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if af&251658240 == 83886080 {
		B = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aW & -4
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = (af+16777216)&251658240 | af&-251658241
	B = 1
g:
	aX = 4
	aY = aV - aX
	if aY != 0 {
		ad = ad + aX
		aV = aY
		ae = B
		goto L
	}
	ag = B
	goto m
}
func Fn5097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var au, b, E, av, aw, F, G, ax, ay, d, H, az, aA, p, aB, g int32
	var aC, aD, aE, aF, I, J, aG, aH, aI, h, q, K, aJ, L, N, O int32
	var P, Q, aK, R, r, i, S, aL, aM, s, aN, aO, aP, aQ, t, aR int32
	var aS, T, U, aT, aU, aV, V, W, X, aW, aX, aY, aZ, a0, Y, u int32
	var v, a1, a2, a3, a4, a5, w, a6, a7, a8, a9, Z, ba, x, bb, bc int32
	var bd, be, j, y, aa, bf, bg, ab, bh, ac, bi, bj, bk, ad, bl, bm int32
	var k, z, ae, bn, bo, bp, bq, e, l, br, bs, bt, bu, af, bv, bw int32
	var n, bx, by, bz, bA, ag, bB, bC int32
	var bD, bE, ah, ai, aj, bF, ak, al, am, an, ao, bG, A, ap, aq, ar int64
	var bH, f, B, C, D, o int64
	var as, at float64
	au = m.G0
	b = au - 176
	m.G0 = b
	E = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(aw+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 84
	if F == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = *(*int64)(unsafe.Add(a, uint32(ax+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(bD)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 84
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 56
	d = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	H = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[35])))
	p = b - -64
	m.StepsLeft = c - 1
	aB = Fn5083(m, l1, b+92, aA+768, p)
	a = m.M
	c = m.StepsLeft
	if aB == H {
		n = H
		goto d
	}
	g = b + 80
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+68)))
	if bE<<32 == -523986010112 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h&1 != 0 {
		goto k
	}
	L = h & 6
	if L != 0 {
		goto l
	}
	N = h
m:
	if L != 0 {
		goto n
	}
	ah = -489626271744
o:
	O = N
	ai = ah
	P = b + 40
p:
	aj = ai | base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	ak = -498216206336
	al = bF | ak
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	am = int64(*(*uint32)(unsafe.Add(a, uint32(b)+92)))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	if am == 0 {
		goto q
	}
	an = am | ak
r:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = an
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 160
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + Q
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 116
	ao = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358400
	R = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	i = b + 96
	S = b + 32
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(aL-16))) = bG
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int64)(unsafe.Add(a, uint32(b+168)))
	*(*int64)(unsafe.Add(a, uint32(aM-Q))) = A
	if A&-4294967296 != -498216206336 {
		goto e
	}
	s = base.I32_wrap_i64(A)
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+6)))
	if aQ&2 == 0 {
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(p)))
	if ap&-4294967296 != -498216206336 {
		goto a
	}
	t = base.I32_wrap_i64(ap)
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	T = *(*int32)(unsafe.Add(a, uint32(aS)))
	if base.B2i32(T != 25515568)&base.B2i32(T != 25515592) != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(t+16)))
	if aq&96 != 0 {
		goto a
	}
	U = base.I32_wrap_i64(aq)
	if U&128|base.B2i32(U&7 == 6) != 0 {
		goto a
	}
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(t+32))))
	if ar == 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ar))+8)))
	if aT&14 == 0 {
		goto e
	}
a:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	aV = *(*int32)(unsafe.Add(a, uint32(s+56)))
	V = *(*int32)(unsafe.Add(a, uint32(aV)+840))
	if V != 0 {
		goto s
	}
	W = s
t:
	*(*int64)(unsafe.Add(a, uint32(aU-8))) = base.I64_extend_i32_u(W) | -498216206336
e:
	m.StepsLeft = c - 1
	X = Fn5155(m, l1, i, 0, r)
	a = m.M
	c = m.StepsLeft
	if X != 0 {
		goto u
	}
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if X == 0 {
		l = r
		goto f
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+32))
	B = f & -4294967296
	if B != -541165879296 {
		goto w
	}
	if base.I32_wrap_i64(f) == 0 {
		goto b
	}
	e = 1
c:
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(e)
	l = 1
f:
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	af = l
x:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	n = af
d:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	by = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA
	ag = n
y:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	m.G0 = b + 176
	m.StepsLeft = c
	return ag
i:
	G = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, G, 1)
	a = m.M
	c = m.StepsLeft
	ag = G
	goto y
j:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	I = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if I == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J != 0 {
		m.StepsLeft = c - 1
		aG = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, g, l3, l4)
		a = m.M
		c = m.StepsLeft
		n = aG
		goto d
	}
z:
	m.StepsLeft = c - 1
	aH = Fn7006(m, l1, g, l3, l4)
	a = m.M
	c = m.StepsLeft
	n = aH
	goto d
k:
	q = 0
	m.StepsLeft = c - 1
	K = Fn1778(m, l1, int32(uint32(h)>>1), q)
	a = m.M
	c = m.StepsLeft
	if K == q {
		af = q
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	O = K
	ai = -489626271744
	P = aJ
	goto p
l:
	N = h ^ 4
	goto m
n:
	ah = -485331304448
	goto o
q:
	an = -532575944704
	goto r
s:
	W = V
	goto t
u:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = *(*int64)(unsafe.Add(a, uint32(aW-16)))
	*(*int64)(unsafe.Add(a, uint32(S))) = bH
	goto v
b:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 96 | 4
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25377396
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	x = 0
	m.StepsLeft = c - 1
	bb = Fn6846(m, l1, g, l3, b+112)
	a = m.M
	c = m.StepsLeft
	if bb != 0 {
		goto A
	}
	aa = x
B:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	l = aa
	goto f
C:
	if f&-17179869184 == -532575944704 {
		goto b
	}
	if uint64(f) <= 18446743528248705023 {
		goto D
	}
	Y = 1
	if B == -485331304448 {
		e = Y
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(S)))
	D = C & -4294967296
	if D != -493921239040 {
		goto E
	}
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(C))+4))
	Z = base.B2i32(a9 != 0)
G:
	if Z != 0 {
		e = Y
		goto c
	}
	goto b
w:
	if B != -515396075520 {
		goto C
	}
	if base.I32_wrap_i64(f) == 0 {
		goto b
	}
	e = 1
	goto c
D:
	as = base.F64_reinterpret_i64(f)
	at = float64(0)
	if base.F64_gt(as, at)|base.F64_lt(as, at) == 0 {
		goto b
	}
	e = 1
	goto c
H:
	u = base.I32_wrap_i64(C)
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if a1&48 != 0 {
		w = v
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 != 25437567 {
		w = v
		goto g
	}
	m.StepsLeft = c - 1
	a4 = Fn5119(m, u)
	a = m.M
	c = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	w = a5
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	Z = base.B2i32(a8&64 == 0)
	goto G
E:
	if D == -489626271744 {
		goto F
	}
	if D == -498216206336 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	e = x
	goto c
I:
	ab = b + 160
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if bi&48 == 0 {
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(base.B2i32(bk&2 == 0))
	ad = 1
K:
	if ad != 0 {
		goto L
	}
	ae = x
M:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	l = ae
	goto f
A:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if bc == 0 {
		goto h
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if bd&2 != 0 {
		goto I
	}
	be = m.G0
	j = be - 32
	m.G0 = j
	m.StepsLeft = c - 1
	y = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if y != 0 {
		goto N
	}
O:
	m.G0 = j + 32
	aa = 0
	goto B
N:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	m.StepsLeft = c - 1
	Fn1071(m, l1, 455, j)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, y)
	a = m.M
	c = m.StepsLeft
	goto O
J:
	m.StepsLeft = c - 1
	bj = Fn5034(m, l1, g, ab)
	a = m.M
	c = m.StepsLeft
	ad = bj
	goto K
L:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if bl != 0 {
		goto h
	}
	bm = m.G0
	k = bm - 32
	m.G0 = k
	m.StepsLeft = c - 1
	z = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto P
	}
Q:
	m.G0 = k + 32
	ae = 0
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	m.StepsLeft = c - 1
	Fn1071(m, l1, 453, k)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, z)
	a = m.M
	c = m.StepsLeft
	goto Q
}
func Fn5196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, b, w, x, aa, ab, ac, o, ad, ae, p, l, y, z, af, A int32
	var q, ag, ah, ai, aj, B, i int32
	var r, s, C, D, E, F, G, n, H, t, I, J, K, u, j, L int64
	var N, k, O, P, Q, R, ak, v, S, T, U int64
	var d, V, e, W, f, g, X, Y, al, h float64
	Z = m.G0
	b = Z - 32
	m.G0 = b
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = r & -4294967296
	if s == -541165879296 {
		goto g
	}
	if base.B2i32(s == -493921239040)|base.B2i32(uint64(r) < 18446743536838639616) != 0 {
		goto a
	}
	if s == -498216206336 {
		goto h
	}
i:
	m.StepsLeft = c - 1
	ac = Fn1672(m, l0, l1, b+16)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+16))
	E = base.I64_reinterpret_f64(d)
	F = E & 9223372036854775807
	G = 9218868437227405312
	o = 0
	if base.B2i32(E == int64(-9223372036854775807-1))|base.B2i32(F == G)|base.B2i32(uint64(G) < uint64(F))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == o)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == o)|base.F64_ne(d, base.F64_trunc(d))) == o {
		goto j
	}
	if base.F64_ne(d, d) != 0 {
		goto k
	}
	V = d
l:
	*(*float64)(unsafe.Add(a, uint32(l1))) = V
a:
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(n) < 18446743536838639616 {
		j = n
		goto d
	}
	H = n & -4294967296
	if H == -493921239040 {
		j = n
		goto d
	}
	if H == -498216206336 {
		goto m
	}
n:
	m.StepsLeft = c - 1
	ae = Fn1672(m, l0, l2, b+16)
	a = m.M
	c = m.StepsLeft
	if ae == 0 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+16))
	I = base.I64_reinterpret_f64(e)
	J = I & 9223372036854775807
	K = 9218868437227405312
	p = 0
	if base.B2i32(I == int64(-9223372036854775807-1))|base.B2i32(J == K)|base.B2i32(uint64(K) < uint64(J))|base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == p)|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == p)|base.F64_ne(e, base.F64_trunc(e))) == p {
		goto o
	}
	if base.F64_ne(e, e) != 0 {
		goto p
	}
	W = e
q:
	u = base.I64_reinterpret_f64(W)
r:
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
	j = u
d:
	L = -4294967296
	N = j & L
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	if k&L != -493921239040 {
		goto s
	}
	if N == -493921239040 {
		goto t
	}
u:
	y = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 693, y, 1)
	a = m.M
	c = m.StepsLeft
	i = y
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return i
e:
	i = 0
	goto b
g:
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	if C&-4294967296 != -541165879296 {
		goto a
	}
	w = base.I32_wrap_i64(r)
	if w < 0 {
		goto a
	}
	x = base.I32_wrap_i64(C)
	if x <= 0 {
		goto a
	}
	aa = base.I32_rem_u_s(w, x)
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(aa) | -541165879296
	i = 1
	goto b
h:
	m.StepsLeft = c - 1
	ab = Fn6869(m, l0, 4, l1)
	a = m.M
	c = m.StepsLeft
	if ab == 0 {
		i = 0
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(uint64(D) < 18446743536838639616)|base.B2i32(D&-4294967296 == -493921239040) != 0 {
		goto a
	}
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(d)) | -541165879296
	goto a
k:
	V = math.Float64frombits(uint64(0x7ff8000000000000))
	goto l
m:
	m.StepsLeft = c - 1
	ad = Fn6869(m, l0, 4, l2)
	a = m.M
	c = m.StepsLeft
	if ad == 0 {
		goto v
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(uint64(t) < 18446743536838639616)|base.B2i32(t&-4294967296 == -493921239040) != 0 {
		j = t
		goto d
	}
	goto n
v:
	i = 0
	goto b
o:
	u = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(e)) | -541165879296
	goto r
p:
	W = math.Float64frombits(uint64(0x7ff8000000000000))
	goto q
c:
	B = 0
	v = base.I64_reinterpret_f64(h)
	S = v & 9223372036854775807
	T = 9218868437227405312
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == B)|(base.B2i32(v == int64(-9223372036854775807-1))|base.B2i32(S == T)|base.B2i32(uint64(T) < uint64(S)))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == B)|base.F64_ne(h, base.F64_trunc(h))) != 0 {
		goto w
	}
	U = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(h)) | -541165879296
x:
	*(*int64)(unsafe.Add(a, uint32(l3))) = U
	i = 1
	goto b
y:
	m.StepsLeft = c - 1
	al = Fn578(m, g, f)
	a = m.M
	c = m.StepsLeft
	h = al
	goto c
f:
	h = base.F64_copysign(float64(0), g)
	goto c
t:
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(k)
	z = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	m.StepsLeft = c - 1
	q = Fn5372(m, l0, b+24, b+12)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto z
	}
A:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	i = base.B2i32(q != 0)
	goto b
s:
	if N == -493921239040 {
		goto u
	}
	if uint64(j) < 18446743528248705024 {
		goto B
	}
	f = base.F64_convert_i32_s(base.I32_wrap_i64(j))
C:
	if base.F64_eq(f, float64(0)) != 0 {
		h = math.Float64frombits(uint64(0x7ff8000000000000))
		goto c
	}
	if uint64(k) < 18446743528248705024 {
		goto D
	}
	g = base.F64_convert_i32_s(base.I32_wrap_i64(k))
E:
	O = 9223372036854775807
	P = 9218868437227405311
	X = float64(-9.223372036854776e+18)
	l = 0
	Y = float64(9.223372036854775e+18)
	if base.B2i32(uint64(P) < uint64(base.I64_reinterpret_f64(g)&O))|base.B2i32(base.F64_ge(g, X) == l)|(base.B2i32(base.F64_le(g, Y) == l)|base.F64_ne(g, base.F64_trunc(g)))|(base.B2i32(base.F64_ge(f, X) == l)|base.B2i32(uint64(P) < uint64(base.I64_reinterpret_f64(f)&O))|(base.B2i32(base.F64_le(f, Y) == l)|base.F64_ne(f, base.F64_trunc(f)))) != 0 {
		goto y
	}
	Q = base.I64_trunc_sat_f64_s(f)
	if Q == -1 {
		goto f
	}
	R = base.I64_rem_s(base.I64_trunc_sat_f64_s(g), Q)
	if R == 0 {
		goto f
	}
	h = base.F64_convert_i64_s(R)
	goto c
B:
	f = base.F64_reinterpret_i64(j)
	goto C
D:
	g = base.F64_reinterpret_i64(k)
	goto E
z:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(q) | -493921239040
	goto A
w:
	U = v
	goto x
}
func Fn5226(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, ag, c, ah, a0, ai, aj, w, ak, a1, al, a2, J, l int32
	var a3, a4, d, a5, t, am, a6, K, an, L, a7, a8, a9, N, ba, bb int32
	var x, bc, bd, ao, be, bf, bg, y, bh, ap, O, bi, bj, aq, bk, h int32
	var P, Q, ar, bl, bm, bn, bo, g, as, bp, at, bq, R, au, br, e int32
	var bs, i, S, bt, f, bu, av, bv, T, aw, U, bw, n, o, bx, j int32
	var z, by, ax, ay, V, bz, az, aA, bA, aB, aC, W, bB, aD, aE, X int32
	var A, aF, Y, aG, Z, bC, p, bD, bE, aa, aH, aI, ab, bF, q, r int32
	var bG, k, B, bH, aJ, aK, ac, bI, aL, aM, bJ, aN, aO, ad, bK, aP int32
	var aQ, ae, C, aR, aS, aT, bL, u, bM, bN, bO, bP, aU, aV, bQ, bR int32
	var s, bS, bT, bU, bV, aW, bW, bX, aX int32
	var bY, bZ, aY, D, b0, E, v, b1, F, af, b2, aZ, b3 int64
	G = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = l0
	I = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = l1
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = ag
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(G-ai))) = 4294967296
	aj = 12
	w = G - aj
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 48
	*(*int32)(unsafe.Add(a, uint32(ah))) = w
	ak = G - 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = w
	al = *(*int32)(unsafe.Add(a, uint32(c)+112))
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+60))
	*(*int32)(unsafe.Add(a, uint32(al)+60)) = ak
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = H + ai
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	a4 = m.G0
	d = a4 - 32
	m.G0 = d
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a5 + ag
	t = I + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	am = *(*int32)(unsafe.Add(a, uint32(J)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)+92))
	if a6 == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	y = bg
f:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if bh&32 == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ap&3 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	if O == 0 {
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(O)+68)))
	if bi != 1 {
		goto c
	}
	bj = 2
	*(*uint8)(unsafe.Add(a, uint32(O)+68)) = uint8(bj)
c:
	aq = 0
	m.StepsLeft = b - 1
	Fn4321(m, c, l2, 8477514, aq)
	a = m.M
	b = m.StepsLeft
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(t)+4)))
	if bY<<32 != -498216206336 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4325(m, 8477514, c, J, l2, 10, l, d+28)
	a = m.M
	b = m.StepsLeft
	as = 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c + as
	b0 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(b0)
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + at
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bp
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bq)
	R = d + 24
	au = d + 15
	br = m.G0
	e = br - at
	m.G0 = e
	bs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bs
	i = e + as
	E = *(*int64)(unsafe.Add(a, uint32(l)))
	v = E & -4294967296
	if v <= -489626271745 {
		goto q
	}
	if v == -485331304448 {
		goto r
	}
	if v != -489626271744 {
		goto g
	}
	aa = base.I32_wrap_i64(E)
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aH&8 == 0 {
		goto s
	}
	q = aH
	r = aa
t:
	if q&512 == 0 {
		u = r
		goto d
	}
	if q&2048 != 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if q&64 != 0 {
		goto v
	}
	k = bG
w:
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if q&1024 != 0 {
		goto x
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aN = (bJ + 208) & 255
	if uint32(B) < 2 {
		C = aN
		goto h
	}
	aO = aN
	ad = k + 2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	aP = aO*10 + (bK+208)&255
	aQ = ad + 2
	if uint32(aQ) < uint32(k+B<<1) {
		aO = aP
		ad = aQ
		goto y
	}
	ae = aP
z:
	if ae < 0 {
		u = r
		goto d
	}
	C = ae
h:
	aR = 1
	u = C<<(uint(aR)%32) | aR
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
k:
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aU = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	if aU == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if aV == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bQ = m.T0[aV].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, R, i, au)
	a = m.M
	b = m.StepsLeft
	s = bQ
e:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	m.G0 = e + 16
	if s != 0 {
		goto A
	}
B:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	aW = s
C:
	m.G0 = d + 32
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(bX)+60)) = a2
	aZ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aZ
	if aW != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = b
	return -506806140916
o:
	K = *(*int32)(unsafe.Add(a, uint32(J)+60))
	an = K & 3
	if 2 <= uint32(an) {
		goto E
	}
	N = K & -4
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if ba&1 != 0 {
		goto F
	}
	x = N
G:
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	if bc&1 != 0 {
		goto H
	}
	ao = x
I:
	be = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	y = be
	goto f
J:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if an == 3 {
		goto J
	}
	L = K & -4
	a7 = 0
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if a8&1 == a7 {
		y = L
		goto f
	}
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	y = a9 & -8
	goto f
F:
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	x = bb & -8
	goto G
H:
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)))))
	ao = bd & -8
	goto I
p:
	bk = m.G0
	h = bk - 32
	m.G0 = h
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(l)+4)))
	aY = -489626271744
	D = *(*int64)(unsafe.Add(a, uint32(t)))
	if base.B2i32(bZ<<32 != aY)|base.B2i32(D&-4294967296 != aY) == 0 {
		goto K
	}
	if 18446743528248705024 <= uint64(D) {
		goto L
	}
	ar = 0
M:
	switch ar {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto N
	case 6:
		goto O
	case 8:
		goto P
	case 10:
		goto Q
	case 12:
		goto R
	case 13:
		goto S
	case 14:
		goto T
	case 15:
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aW = aq
	goto C
i:
	m.G0 = h + 32
	goto V
K:
	m.StepsLeft = b - 1
	P = Fn5169(m, c, l)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Q = Fn5169(m, c, t)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto i
W:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	m.StepsLeft = b - 1
	Fn1071(m, c, 97, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto X
a:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	m.StepsLeft = b - 1
	Fn1069(m, c, 96, h+16)
	a = m.M
	b = m.StepsLeft
	goto i
P:
	g = 8477382
	goto a
Q:
	g = 8534366
	goto a
R:
	bl = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D))))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	g = bo
	goto a
S:
	g = 8411591
	goto a
U:
	g = 8479425
	goto a
T:
	g = 8493787
	goto a
N:
	g = 8480040
	goto a
O:
	g = 8529440
	goto a
L:
	ar = base.I32_wrap_i64(int64(uint64(D)>>32)) & 15
	goto M
r:
	u = base.I32_wrap_i64(E) | 4
	goto d
g:
	m.StepsLeft = b - 1
	bL = Fn6727(m, c, l, i)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto k
	}
	s = 0
	goto e
Y:
	aS = base.I32_wrap_i64(E)
	if aS < 0 {
		goto g
	}
	aT = 1
	u = aS<<(uint(aT)%32) | aT
	goto d
q:
	if v == -541165879296 {
		goto Y
	}
	if v != -498216206336 {
		goto g
	}
	S = 0
	bt = m.G0
	f = bt - 16
	m.G0 = f
	b1 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(f))) = c + 52
	bu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bu
	av = f + 8
	m.StepsLeft = b - 1
	bv = Fn6869(m, c, 3, av)
	a = m.M
	b = m.StepsLeft
	if bv == S {
		p = S
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(f)+8))
	af = F & -4294967296
	if af != -541165879296 {
		goto Z
	}
	aG = base.I32_wrap_i64(F)
	if aG < 0 {
		goto m
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG<<(uint(Z)%32) | Z
	p = Z
b:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	m.G0 = f + 16
	if p != 0 {
		goto k
	}
	s = 0
	goto e
m:
	m.StepsLeft = b - 1
	bC = Fn6727(m, c, av, i)
	a = m.M
	b = m.StepsLeft
	p = bC
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(i))) = base.I32_wrap_i64(F) | 4
	p = 1
	goto b
Z:
	if af == -485331304448 {
		goto aa
	}
	if af != -489626271744 {
		goto m
	}
	T = base.I32_wrap_i64(F)
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if aw&8 == 0 {
		goto ab
	}
	n = aw
	o = T
ac:
	if n&512 == 0 {
		Y = o
		goto n
	}
	if n&2048 != 0 {
		goto ad
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if n&64 != 0 {
		goto ae
	}
	j = bx
af:
	z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if n&1024 != 0 {
		goto ag
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	aB = (bA + 208) & 255
	if uint32(z) < 2 {
		A = aB
		goto j
	}
	aC = aB
	W = j + 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	aD = aC*10 + (bB+208)&255
	aE = W + 2
	if uint32(aE) < uint32(j+z<<1) {
		aC = aD
		W = aE
		goto ah
	}
	X = aD
ai:
	if X < 0 {
		Y = o
		goto n
	}
	A = X
j:
	aF = 1
	Y = A<<(uint(aF)%32) | aF
n:
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	p = 1
	goto b
ab:
	m.StepsLeft = b - 1
	U = Fn6706(m, c, T)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		p = S
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	n = bw
	o = U
	goto ac
ad:
	A = int32(uint32(n) >> 16)
	goto j
ae:
	j = o + 8
	goto af
ag:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ax = (by - 48) & 255
	if uint32(z) < 2 {
		A = ax
		goto j
	}
	ay = ax
	V = j + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	az = ay*10 + (bz-48)&255
	aA = V + 1
	if uint32(aA) < uint32(j+z) {
		ay = az
		V = aA
		goto aj
	}
	X = az
	goto ai
s:
	aI = 0
	m.StepsLeft = b - 1
	ab = Fn6706(m, c, aa)
	a = m.M
	b = m.StepsLeft
	if ab == aI {
		s = aI
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	q = bF
	r = ab
	goto t
u:
	C = int32(uint32(q) >> 16)
	goto h
v:
	k = r + 8
	goto w
x:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aJ = (bH - 48) & 255
	if uint32(B) < 2 {
		C = aJ
		goto h
	}
	aK = aJ
	ac = k + 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aL = aK*10 + (bI-48)&255
	aM = ac + 1
	if uint32(aM) < uint32(k+B) {
		aK = aL
		ac = aM
		goto ak
	}
	ae = aL
	goto z
l:
	m.StepsLeft = b - 1
	bR = Fn7006(m, c, R, i, au)
	a = m.M
	b = m.StepsLeft
	s = bR
	goto e
A:
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*int64)(unsafe.Add(a, uint32(a3+72))) = b2 | -515396075520
	goto B
D:
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b3 = *(*int64)(unsafe.Add(a, uint32(aX)+72))
	*(*int64)(unsafe.Add(a, uint32(aX)+72)) = -523986010112
	m.StepsLeft = b
	return b3
}
func Fn5456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, P, Q, d, c, s, ba, bb, bc, bd, be, R, l, S, bf, T int32
	var U, bg, bh, V, bi, W, X, Y, bj, bk, t, bl, Z, bm, bn, aa int32
	var bo, bp, bq, br, bs, bt, bu, ab, bv, ac, ad, ae, bw, bx, af, by int32
	var ag, ah, u, v, bz, h, bA, ai, w, aj, ak, al, x, bB, bC, am int32
	var bD, bE, an, bF, bG, bH, bI, ao, y, bJ, bK, bL, ap, bM, n, aq int32
	var z, j, ar, bN, bO, as, at, bP, A, au, av, p, aw, ax, ay, B int32
	var az, aA, aB, aC, C, q, D, bQ, bR, bS, bT, aD, aE, aF, aG, aH int32
	var E, F, G, aI, H, I, aJ, aK, bU, bV, bW, bX, aL, aM, aN, aO int32
	var aP, g, k, o, r, bY, aQ, bZ, aR, aS, aT, b0, b1, b2, b3, b4 int32
	var aU, b5, b6, b7, b8, b9, aV, ca, aW, aX, aY, cb, cc, aZ, cd, a0 int32
	var a1, J, K, ce, i, cf, a2, L, a3, a4, a5, N, cg, ch, a6, ci int32
	var cj, a7, ck, cl, cm, cn, a8, O, co, cp, cq, a9, e int32
	_, _ = bJ, co
	f = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P&8 != 0 {
		goto l
	}
	Q = 76
m:
	d = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if d == 0 {
		e = f
		goto a
	}
	if P&128 == 0 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bM == 0 {
		e = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = 255
	z = (l1 + aq) & aq
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = j & 7
	if ar != 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	as = 192
	if bO&as == as {
		goto p
	}
	at = 20
q:
	bP = *(*int32)(unsafe.Add(a, uint32(j+at)))
	A = bP
e:
	au = 5
	av = (z ^ base.I32_rotl((base.I32_rotl(A, au)^l3)*-1640531527, au)) * -480352335
	if uint32(av) <= 1 {
		goto r
	}
	p = av & -2
s:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ax = int32(uint32(p) >> (uint(aw) % 32))
	ay = ax << 2
	B = *(*int32)(unsafe.Add(a, uint32(n+ay)))
	if B == 0 {
		e = f
		goto a
	}
	az = 32 - aw
	if n != 0 {
		goto t
	}
	aA = 0
u:
	aB = n + aA<<2
	if B&-2 != p {
		goto c
	}
	aC = ay + aB
	C = *(*int32)(unsafe.Add(a, uint32(aC)))
	if C&7 != z {
		goto c
	}
	q = C & -8
	D = (C + 1) & 7
	bQ = *(*int32)(unsafe.Add(a, uint32(q+D<<2)+4))
	if bQ != j {
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bR&8 != 0 {
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q+D<<2)+44))
	aD = bT
w:
	if aD == l3 {
		aO = aC
		aP = B
		goto f
	}
c:
	aE = -1
	aF = int32(int64(aE<<(uint(az)%32)) ^ int64(aE))
	aG = aF & (ax + 1)
	aH = *(*int32)(unsafe.Add(a, uint32(n+aG<<2)))
	if aH == 0 {
		e = f
		goto a
	}
	E = aG
	F = 2
	G = aH
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G&-2 != p {
		goto d
	}
	aI = aB + E<<2
	H = *(*int32)(unsafe.Add(a, uint32(aI)))
	if H&7 != z {
		goto d
	}
	I = H & -8
	aJ = (H + 1) & 7
	aK = I + aJ<<2
	bU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bU != j {
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bV&8 != 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	aL = bX
z:
	if aL == l3 {
		aO = aI
		aP = G
		goto f
	}
d:
	aM = (E + F) & aF
	aN = *(*int32)(unsafe.Add(a, uint32(n+aM<<2)))
	if aN != 0 {
		E = aM
		F = F + 1
		G = aN
		goto x
	}
	e = f
a:
	m.StepsLeft = b
	return e
l:
	Q = 52
	goto m
n:
	if l1-1 != d&7 {
		e = f
		goto a
	}
	c = d & -8
	s = l1 & 7
	ba = *(*int32)(unsafe.Add(a, uint32(c+s<<2)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ba != bb {
		e = f
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bc&8 != 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+s<<2)+44))
	R = be
B:
	if R != l3 {
		e = f
		goto a
	}
	l = d & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bf != 4 {
		goto g
	}
	T = 0
	U = c & -1048576
	bg = *(*int32)(unsafe.Add(a, uint32(U)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if bh != 4 {
		t = T
		goto h
	}
	V = U - -64
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(c)>>6)&16380-256)))))
	W = int32(uint32(c) >> 3)
	if int32(uint32(bi)>>(uint(W)%32))&1 != 0 {
		t = T
		goto h
	}
	X = 1
	Y = W&131071 + X
	bj = 0
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(Y)>>3)&32764-256)))))
	t = base.B2i32(int32(uint32(bk)>>(uint(Y)%32))&X == bj)
h:
	if t == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn5457(m, l0, bl+840, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
A:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c+s<<1)+36)))
	R = bd
	goto B
g:
	Z = l | 32
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if bm != 0 {
		goto C
	}
	aa = Z
D:
	bo = *(*int32)(unsafe.Add(a, uint32(aa)))
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bo)+8))))
	if bp != 0 {
		goto E
	}
	ab = l - -64
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(d)>>6)&16380-256)))))
	ac = int32(uint32(d) >> 3)
	if int32(uint32(bv)>>(uint(ac)%32))&1 != 0 {
		goto F
	}
	ad = 1
	ae = ac&131071 + ad
	bw = 0
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(ae)>>3)&32764-256)))))
	if int32(uint32(bx)>>(uint(ae)%32))&ad == bw {
		goto G
	}
	af = 7
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[27])))
	if uint32(af) <= uint32(ag) {
		goto H
	}
	ah = ag
I:
	u = ah | c
	v = 0
	bz = m.G0
	h = bz - 16
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(v)
	bA = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bA+172)))
	if ai != 0 {
		goto J
	}
	al = v
K:
	x = u & -1048576
	bB = *(*int32)(unsafe.Add(a, uint32(x)))
	if bB == 0 {
		goto L
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u&-8-8)))
	am = bC & -4
M:
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	if bE != 1 {
		goto N
	}
	ao = al
O:
	if ao == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if y == 0 {
		goto i
	}
	bJ = 8
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	bL = bK - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(y)+8)), uint32(bL))
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
C:
	bn = *(*int32)(unsafe.Add(a, uint32(c-8)))
	aa = bn & -4
	goto D
E:
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(bq)>>(uint(int32(uint32(d)>>3))%32))&1 == 0 {
		br = *(*int32)(unsafe.Add(a, uint32(Z)))
		bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
		bu = *(*int32)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[27])))
		m.StepsLeft = b - 1
		Fn3508(m, bs, c, bu)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return c
	}
	m.StepsLeft = b
	return c
F:
	m.StepsLeft = b
	return c
G:
	m.StepsLeft = b
	return c
H:
	ah = af
	goto I
J:
	w = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	if w != 0 {
		goto P
	}
Q:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ak)
	al = ak
	goto K
P:
	aj = 0
	m.StepsLeft = b - 1
	Fn1154(m, w, 8495374, aj, h+8, 31, aj)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	ap = 0
	m.StepsLeft = b - 1
	Fn10874(m, ap, ap)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	am = x + 32
	goto M
N:
	an = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(an)+3444))
	if bF == 0 {
		goto R
	}
	bG = *(*int32)(unsafe.Add(a, uint32(an)+3440))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.StepsLeft = b - 1
	Fn3524(m, bH, u)
	a = m.M
	b = m.StepsLeft
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	ao = bI
	goto O
o:
	if ar != 4 {
		A = j * -1640531527
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j^4)+8))
	A = bN
	goto e
p:
	at = 28
	goto q
r:
	p = -2
	goto s
t:
	aA = int32(1) << (uint(az) % 32)
	goto u
f:
	if uint32(aP) < 2 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = g & -8
	o = g & -1048576
	r = *(*int32)(unsafe.Add(a, uint32(o)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bY == 4 {
		goto S
	}
	if k == 0 {
		e = f
		goto a
	}
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b2 != 0 {
		goto T
	}
	aU = r
U:
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)+8))))
	if b5 != 0 {
		goto V
	}
	aV = o - -64
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV+int32(uint32(g)>>6)&16380-256)))))
	aW = int32(uint32(g) >> 3)
	if int32(uint32(ca)>>(uint(aW)%32))&1 != 0 {
		goto b
	}
	aX = 1
	aY = aW&131071 + aX
	cb = 0
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV+int32(uint32(aY)>>3)&32764-256)))))
	if int32(uint32(cc)>>(uint(aY)%32))&aX == cb {
		goto b
	}
	aZ = 7
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cd<<2)+uint32(_consts[27])))
	if uint32(aZ) <= uint32(a0) {
		goto W
	}
	a1 = a0
X:
	J = a1 | k
	K = 0
	ce = m.G0
	i = ce - 16
	m.G0 = i
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(K)
	cf = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cf+172)))
	if a2 != 0 {
		goto Y
	}
	a5 = K
Z:
	N = J & -1048576
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if cg == 0 {
		goto aa
	}
	ch = *(*int32)(unsafe.Add(a, uint32(J&-8-8)))
	a6 = ch & -4
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(a6)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if cj != 1 {
		goto ac
	}
	a8 = a5
ad:
	if a8 == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if O == 0 {
		goto k
	}
	co = 8
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)+8))))
	cq = cp - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(O)+8)), uint32(cq))
k:
	m.G0 = i + 16
b:
	e = k
	goto a
v:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(q+D<<1)+36)))
	aD = bS
	goto w
y:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(I+aJ<<1)+36)))
	aL = bW
	goto z
S:
	aQ = o - -64
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ+int32(uint32(g)>>6)&16380-256)))))
	aR = int32(uint32(g) >> 3)
	if int32(uint32(bZ)>>(uint(aR)%32))&1 != 0 {
		goto j
	}
	aS = 1
	aT = aR&131071 + aS
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ+int32(uint32(aT)>>3)&32764-256)))))
	if int32(uint32(b0)>>(uint(aT)%32))&aS != 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5457(m, l0, b1+840, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(k-8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3&-4)))
	aU = b4
	goto U
V:
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(b6)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, b7, k, b9)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	a1 = aZ
	goto X
Y:
	L = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	if L != 0 {
		goto ae
	}
af:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(a4)
	a5 = a4
	goto Z
ae:
	a3 = 0
	m.StepsLeft = b - 1
	Fn1154(m, L, 8495374, a3, i+8, 31, a3)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	a9 = 0
	m.StepsLeft = b - 1
	Fn10874(m, a9, a9)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	a6 = N + 32
	goto ab
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(a7)+3444))
	if ck == 0 {
		goto ag
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a7)+3440))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.StepsLeft = b - 1
	Fn3524(m, cm, J)
	a = m.M
	b = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	a8 = cn
	goto ad
}
func Fn6391(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, U, V, f, c, W, g, X, Y, Z, s, t, aa, ab, ac int64
	var ad, u, ae, af, h, d, ag, i, ah, ai, aj, v, w, ak, al, am int64
	var an, x, ao, ap, y, z, aq, ar, A, j, as, at, B, au, av, k int64
	var e, aw, l, ax, ay, az, C, D, aA, aB, aC, aD, E, aE, aF, n int64
	var aG, o, aH, aQ, F, aI, aR, G, aJ, aS, H, aK int64
	var aT, aU, I, Q, p, J, aV, aW, aX, K, N, aY, aZ, aL, O, aM int32
	var P, aN, aO, aP, R, a0, a1, S, a2, a3, T, a4, a5, L, a6, a7 int32
	var a8, a9 int32
	switch (l1 - l0) >> 3 {
	case 0, 1:
		goto a
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	default:
	}
	aX = 16
	K = l0 + 8
	N = l0 + aX
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	e = *(*int64)(unsafe.Add(a, uint32(K)))
	if 18442240474082181120 < uint64(e) {
		aw = e
		goto f
	}
	if e < 0 {
		goto ab
	}
	aw = e | int64(-9223372036854775807-1)
f:
	l = *(*int64)(unsafe.Add(a, uint32(N)))
	if 18442240474082181120 < uint64(k) {
		ax = k
		goto g
	}
	if k < 0 {
		ax = k ^ -1
		goto g
	}
	ax = k | int64(-9223372036854775807-1)
g:
	if uint64(ax) <= uint64(aw) {
		goto ac
	}
	if 18442240474082181120 < uint64(l) {
		aC = l
		goto h
	}
	if l < 0 {
		aC = l ^ -1
		goto h
	}
	aC = l | int64(-9223372036854775807-1)
h:
	if 18442240474082181120 < uint64(e) {
		aD = e
		goto i
	}
	if e < 0 {
		aD = e ^ -1
		goto i
	}
	aD = e | int64(-9223372036854775807-1)
i:
	if uint64(aC) < uint64(aD) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(K))) = k
	E = *(*int64)(unsafe.Add(a, uint32(N)))
	if 18442240474082181120 < uint64(E) {
		aE = E
		goto j
	}
	if E < 0 {
		goto ae
	}
	aE = E | int64(-9223372036854775807-1)
j:
	if 18442240474082181120 < uint64(k) {
		aF = k
		goto k
	}
	if k < 0 {
		aF = k ^ -1
		goto k
	}
	aF = k | int64(-9223372036854775807-1)
k:
	if uint64(aF) <= uint64(aE) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = E
af:
	*(*int64)(unsafe.Add(a, uint32(N))) = k
c:
	aY = l0 + 24
	if aY == l1 {
		goto a
	}
	aL = N
	aM = aX
	aN = aY
	aP = 0
	aZ = aL
	O = aM
	P = aN
	aO = aP
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int64)(unsafe.Add(a, uint32(P)))
	if 18442240474082181120 < uint64(n) {
		aG = n
		goto l
	}
	if n < 0 {
		goto ah
	}
	aG = n | int64(-9223372036854775807-1)
l:
	o = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if 18442240474082181120 < uint64(o) {
		aH = o
		goto m
	}
	if o < 0 {
		goto ai
	}
	aH = o | int64(-9223372036854775807-1)
m:
	if uint64(aH) <= uint64(aG) {
		a7 = aO
		goto n
	}
	if 18442240474082181121 <= uint64(n) {
		goto aj
	}
	if n < 0 {
		goto ak
	}
	aS = o
	T = O
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = l0 + T
	*(*int64)(unsafe.Add(a, uint32(a4+8))) = aS
	if T == 0 {
		L = l0
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(a4-8)))
	if 18442240474082181120 < uint64(H) {
		aK = H
		goto o
	}
	if H < 0 {
		goto am
	}
	aK = H | int64(-9223372036854775807-1)
o:
	a5 = T - 8
	if uint64(n|int64(-9223372036854775807-1)) < uint64(aK) {
		aS = H
		T = a5
		goto al
	}
	L = l0 + a5 + 8
b:
	*(*int64)(unsafe.Add(a, uint32(L))) = n
	a6 = aO + 1
	if a6 != 8 {
		a7 = a6
		goto n
	}
	m.StepsLeft = b
	return base.B2i32(P+8 == l1)
a:
	m.StepsLeft = b
	return 1
aa:
	aW = 8
	m.StepsLeft = b - 1
	Fn6390(m, l0, l0+aW, l0+16, l0+24, l1-aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
Z:
	p = l0 + 8
	J = l0 + 16
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	d = *(*int64)(unsafe.Add(a, uint32(p)))
	if 18442240474082181120 < uint64(d) {
		ag = d
		goto p
	}
	if d < 0 {
		goto an
	}
	ag = d | int64(-9223372036854775807-1)
p:
	i = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18442240474082181120 < uint64(h) {
		ah = h
		goto q
	}
	if h < 0 {
		ah = h ^ -1
		goto q
	}
	ah = h | int64(-9223372036854775807-1)
q:
	if uint64(ah) <= uint64(ag) {
		goto ao
	}
	if 18442240474082181120 < uint64(i) {
		am = i
		goto r
	}
	if i < 0 {
		am = i ^ -1
		goto r
	}
	am = i | int64(-9223372036854775807-1)
r:
	if 18442240474082181120 < uint64(d) {
		an = d
		goto s
	}
	if d < 0 {
		an = d ^ -1
		goto s
	}
	an = d | int64(-9223372036854775807-1)
s:
	if uint64(am) < uint64(an) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(p))) = h
	x = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18442240474082181120 < uint64(x) {
		ao = x
		goto t
	}
	if x < 0 {
		goto aq
	}
	ao = x | int64(-9223372036854775807-1)
t:
	if 18442240474082181120 < uint64(h) {
		ap = h
		goto u
	}
	if h < 0 {
		ap = h ^ -1
		goto u
	}
	ap = h | int64(-9223372036854775807-1)
u:
	if uint64(ap) <= uint64(ao) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = x
ar:
	*(*int64)(unsafe.Add(a, uint32(J))) = h
d:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aV = l1 - 8
	z = *(*int64)(unsafe.Add(a, uint32(aV)))
	if 18442240474082181120 < uint64(z) {
		aq = z
		goto v
	}
	if z < 0 {
		goto as
	}
	aq = z | int64(-9223372036854775807-1)
v:
	if 18442240474082181120 < uint64(y) {
		ar = y
		goto w
	}
	if y < 0 {
		ar = y ^ -1
		goto w
	}
	ar = y | int64(-9223372036854775807-1)
w:
	if uint64(ar) <= uint64(aq) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = z
	*(*int64)(unsafe.Add(a, uint32(aV))) = y
	A = *(*int64)(unsafe.Add(a, uint32(p)))
	j = *(*int64)(unsafe.Add(a, uint32(J)))
	if 18442240474082181120 < uint64(j) {
		as = j
		goto x
	}
	if j < 0 {
		goto at
	}
	as = j | int64(-9223372036854775807-1)
x:
	if 18442240474082181120 < uint64(A) {
		at = A
		goto y
	}
	if A < 0 {
		at = A ^ -1
		goto y
	}
	at = A | int64(-9223372036854775807-1)
y:
	if uint64(at) <= uint64(as) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18442240474082181120 < uint64(j) {
		au = j
		goto z
	}
	if j < 0 {
		au = j ^ -1
		goto z
	}
	au = j | int64(-9223372036854775807-1)
z:
	if 18442240474082181120 < uint64(B) {
		av = B
		goto A
	}
	if B < 0 {
		av = B ^ -1
		goto A
	}
	av = B | int64(-9223372036854775807-1)
A:
	if uint64(av) <= uint64(au) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = b
	return 1
Y:
	aU = 8
	I = l0 + aU
	Q = l1 - aU
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	c = *(*int64)(unsafe.Add(a, uint32(I)))
	if 18442240474082181120 < uint64(c) {
		W = c
		goto B
	}
	if c < 0 {
		goto au
	}
	W = c | int64(-9223372036854775807-1)
B:
	g = *(*int64)(unsafe.Add(a, uint32(Q)))
	if 18442240474082181120 < uint64(f) {
		X = f
		goto C
	}
	if f < 0 {
		X = f ^ -1
		goto C
	}
	X = f | int64(-9223372036854775807-1)
C:
	if uint64(X) <= uint64(W) {
		goto av
	}
	if 18442240474082181120 < uint64(g) {
		ac = g
		goto D
	}
	if g < 0 {
		ac = g ^ -1
		goto D
	}
	ac = g | int64(-9223372036854775807-1)
D:
	if 18442240474082181120 < uint64(c) {
		ad = c
		goto E
	}
	if c < 0 {
		ad = c ^ -1
		goto E
	}
	ad = c | int64(-9223372036854775807-1)
E:
	if uint64(ac) < uint64(ad) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(I))) = f
	u = *(*int64)(unsafe.Add(a, uint32(Q)))
	if 18442240474082181120 < uint64(u) {
		ae = u
		goto F
	}
	if u < 0 {
		goto ax
	}
	ae = u | int64(-9223372036854775807-1)
F:
	if 18442240474082181120 < uint64(f) {
		af = f
		goto G
	}
	if f < 0 {
		af = f ^ -1
		goto G
	}
	af = f | int64(-9223372036854775807-1)
G:
	if uint64(af) <= uint64(ae) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = u
ay:
	*(*int64)(unsafe.Add(a, uint32(Q))) = f
e:
	m.StepsLeft = b
	return 1
X:
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	aT = l1 - 8
	r = *(*int64)(unsafe.Add(a, uint32(aT)))
	if 18442240474082181120 < uint64(r) {
		U = r
		goto H
	}
	if r < 0 {
		goto az
	}
	U = r | int64(-9223372036854775807-1)
H:
	if 18442240474082181120 < uint64(q) {
		V = q
		goto I
	}
	if q < 0 {
		V = q ^ -1
		goto I
	}
	V = q | int64(-9223372036854775807-1)
I:
	if uint64(V) <= uint64(U) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	*(*int64)(unsafe.Add(a, uint32(aT))) = q
	m.StepsLeft = b
	return 1
az:
	U = r ^ -1
	goto H
au:
	W = c ^ -1
	goto B
av:
	if 18442240474082181120 < uint64(g) {
		Y = g
		goto J
	}
	if g < 0 {
		Y = g ^ -1
		goto J
	}
	Y = g | int64(-9223372036854775807-1)
J:
	if 18442240474082181120 < uint64(c) {
		Z = c
		goto K
	}
	if c < 0 {
		Z = c ^ -1
		goto K
	}
	Z = c | int64(-9223372036854775807-1)
K:
	if uint64(Z) <= uint64(Y) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = g
	*(*int64)(unsafe.Add(a, uint32(Q))) = c
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	t = *(*int64)(unsafe.Add(a, uint32(I)))
	if 18442240474082181120 < uint64(t) {
		aa = t
		goto L
	}
	if t < 0 {
		goto aA
	}
	aa = t | int64(-9223372036854775807-1)
L:
	if 18442240474082181120 < uint64(s) {
		ab = s
		goto M
	}
	if s < 0 {
		ab = s ^ -1
		goto M
	}
	ab = s | int64(-9223372036854775807-1)
M:
	if uint64(ab) <= uint64(aa) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	*(*int64)(unsafe.Add(a, uint32(I))) = s
	goto e
aA:
	aa = t ^ -1
	goto L
aw:
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto ay
ax:
	ae = u ^ -1
	goto F
an:
	ag = d ^ -1
	goto p
ao:
	if 18442240474082181120 < uint64(i) {
		ai = i
		goto N
	}
	if i < 0 {
		ai = i ^ -1
		goto N
	}
	ai = i | int64(-9223372036854775807-1)
N:
	if 18442240474082181120 < uint64(d) {
		aj = d
		goto O
	}
	if d < 0 {
		aj = d ^ -1
		goto O
	}
	aj = d | int64(-9223372036854775807-1)
O:
	if uint64(aj) <= uint64(ai) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = i
	*(*int64)(unsafe.Add(a, uint32(J))) = d
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	w = *(*int64)(unsafe.Add(a, uint32(p)))
	if 18442240474082181120 < uint64(w) {
		ak = w
		goto P
	}
	if w < 0 {
		goto aB
	}
	ak = w | int64(-9223372036854775807-1)
P:
	if 18442240474082181120 < uint64(v) {
		al = v
		goto Q
	}
	if v < 0 {
		al = v ^ -1
		goto Q
	}
	al = v | int64(-9223372036854775807-1)
Q:
	if uint64(al) <= uint64(ak) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	*(*int64)(unsafe.Add(a, uint32(p))) = v
	goto d
aB:
	ak = w ^ -1
	goto P
ap:
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto ar
aq:
	ao = x ^ -1
	goto t
as:
	aq = z ^ -1
	goto v
at:
	as = j ^ -1
	goto x
ab:
	aw = e ^ -1
	goto f
ac:
	if 18442240474082181120 < uint64(l) {
		ay = l
		goto R
	}
	if l < 0 {
		ay = l ^ -1
		goto R
	}
	ay = l | int64(-9223372036854775807-1)
R:
	if 18442240474082181120 < uint64(e) {
		az = e
		goto S
	}
	if e < 0 {
		az = e ^ -1
		goto S
	}
	az = e | int64(-9223372036854775807-1)
S:
	if uint64(az) <= uint64(ay) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = l
	*(*int64)(unsafe.Add(a, uint32(N))) = e
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	D = *(*int64)(unsafe.Add(a, uint32(K)))
	if 18442240474082181120 < uint64(D) {
		aA = D
		goto T
	}
	if D < 0 {
		goto aC
	}
	aA = D | int64(-9223372036854775807-1)
T:
	if 18442240474082181120 < uint64(C) {
		aB = C
		goto U
	}
	if C < 0 {
		aB = C ^ -1
		goto U
	}
	aB = C | int64(-9223372036854775807-1)
U:
	if uint64(aB) <= uint64(aA) {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	*(*int64)(unsafe.Add(a, uint32(K))) = C
	goto c
aC:
	aA = D ^ -1
	goto T
ad:
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto af
ae:
	aE = E ^ -1
	goto j
ah:
	aG = n ^ -1
	goto l
ai:
	aH = o ^ -1
	goto m
n:
	a8 = 8
	a9 = P + a8
	if a9 != l1 {
		aL = P
		aM = O + a8
		aN = a9
		aP = a7
		aZ = aL
		O = aM
		P = aN
		aO = aP
		goto ag
	}
	goto a
aj:
	aQ = o
	R = O
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = l0 + R
	*(*int64)(unsafe.Add(a, uint32(a0+8))) = aQ
	if R == 0 {
		L = l0
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(a0-8)))
	if 18442240474082181120 < uint64(F) {
		aI = F
		goto V
	}
	if F < 0 {
		goto aE
	}
	aI = F | int64(-9223372036854775807-1)
V:
	a1 = R - 8
	if uint64(n) < uint64(aI) {
		aQ = F
		R = a1
		goto aD
	}
	L = l0 + a1 + 8
	goto b
aE:
	aI = F ^ -1
	goto V
ak:
	aR = o
	S = O
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = l0 + S
	*(*int64)(unsafe.Add(a, uint32(a2+8))) = aR
	if S == 0 {
		L = l0
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(a2-8)))
	if 18442240474082181120 < uint64(G) {
		aJ = G
		goto W
	}
	if G < 0 {
		goto aG
	}
	aJ = G | int64(-9223372036854775807-1)
W:
	a3 = S - 8
	if uint64(n^-1) < uint64(aJ) {
		aR = G
		S = a3
		goto aF
	}
	L = l0 + a3 + 8
	goto b
aG:
	aJ = G ^ -1
	goto W
am:
	aK = H ^ -1
	goto o
}
func Fn6440(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, f, a5, J, h, K, a6, a7, L, N, a8, q, O, P, a9, Q int32
	var r, R, S, j, T, ba, n, U, V, bb, W, bc, X, bd, Y, o int32
	var Z, be, aa, ab, ac, ad, g, ae, af, k, l, ag, ah, s, t, ai int32
	var u, aj, ak, al, v, am, an, w, ao, ap, x, y, aq, ar, as, at int32
	var i, c, d, au, bf, z, bg, bh, bi, av, aw, bj, bk, bl, ax, ay int32
	var az, bm, A, bn, bo, bp, bq, br, bs, aA, bt, e, aB, bu, bv, bw int32
	var bx, aC, by, bz, bA, aD, bB, bC, bD, bE, bF, bG, aE, bH, aF, bI int32
	var aG, bJ, bK, bL, bM, aH, bN, bO, bP, aI, bQ, bR, bS, bT, bU, bV int32
	var aJ, bW, aK, bX, aL, bY, bZ, b0, aM, b1, b2, b3, b4, b5, b6, B int32
	var aN, aO, b7, b8, b9, aP, aQ, aR, ca, C, cb, cc, cd, ce, aS, cf int32
	var aT, aU, cg, ch, aV, D, ci, cj, ck, aW, cl, cm, cn, co, cp, cq int32
	var E, F, aX, aY, aZ, cr, p, cs, a0, a1, ct, G, cu, cv, cw int32
	var cx, a2, a3, a4, cy, cz, cA, cB, cC, cD, cE, cF, H int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bl, bp, bw, bD, bL, bS, b0, b3, b9, cd, ck, cn, cw
	I = m.G0
	f = I + -64
	m.G0 = f
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if a5 != 1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cx = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cx + 256
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	L = 32 - a7
	N = int32(1) << (uint(L) % 32)
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a8 != 0 {
		goto h
	}
	q = 0
i:
	if uint32(K+a6) < uint32(int32(uint32(q*3)>>2)) {
		goto a
	}
	O = 2
	if uint32(K) < uint32(int32(uint32(q)>>(uint(O)%32))) {
		goto j
	}
	P = N
k:
	m.StepsLeft = b - 1
	a9 = Fn6434(m, h, P, 0)
	a = m.M
	b = m.StepsLeft
	if a9 != 2 {
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Q
	a2 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = a2 + 256
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if r == Q {
		goto a
	}
	R = 32 - base.I32_wrap_i64(a2)&255
	S = int32(1) << (uint(R) % 32)
	if 2 <= uint32(R) {
		goto l
	}
	o = r
	Z = S
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = be & -2
	aa = Z - 1
	if aa != 0 {
		o = o + 4
		Z = aa
		goto m
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ab == 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ac = base.I32_wrap_i64(a3) & 255
	ad = 32 - ac
	g = I + -48
	ae = ad
	af = ac
	k = ab
	l = 0
	ag = int32(1) << (uint(ad) % 32)
	a4 = a3
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 2
	s = k + l<<(uint(ah)%32)
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = 0
	if base.B2i32(uint32(ah) <= uint32(t))&base.B2i32(t&1 == ai) == ai {
		goto p
	}
	u = int32(uint32(t) >> (uint(af) % 32))
	aj = k + u<<2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak&1 != 0 {
		goto q
	}
	x = u
	y = aj
	aq = ak
r:
	if x == l {
		goto b
	}
	ar = 2
	as = k + ag<<(uint(ar)%32)
	at = 56
	i = as + x*at
	c = as + l*at
	d = c + 8
	if uint32(ar) <= uint32(aq) {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = b5
	cC = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = cC
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	cD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cD
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aN == B {
		goto t
	}
	aQ = aN << 2
	if 12 <= uint32(aQ) {
		goto u
	}
	C = 4
v:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cb == 0 {
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if int32(uint32(C)>>(uint(32-cc)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cd = Fn1130(m, d, C, 0)
	a = m.M
	b = m.StepsLeft
c:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = ce
	aS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = aS
	cf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aT == 4 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = aT
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aV
	D = aV
x:
	switch D {
	case 0, 4:
		goto y
	default:
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ck = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ci)+48)), base.Ui32(cj<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
y:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aW == 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cl)+48)), base.Ui32(int32(12)<<(uint(32-cm)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
b:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	*(*int32)(unsafe.Add(a, uint32(y))) = co | 1
	cF = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	E = cq
	F = l
	H = cF
z:
	if E == 0 {
		goto a
	}
	aX = base.I32_wrap_i64(H) & 255
	aY = 32 - aX
	aZ = int32(1) << (uint(aY) % 32)
	if uint32(F) < uint32(aZ) {
		ae = aY
		af = aX
		k = E
		l = F
		ag = aZ
		a4 = H
		goto o
	}
a:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if cr != 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a0 = cs << 2
	if 12 <= uint32(a0) {
		goto A
	}
	G = 4
B:
	cu = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cu == 0 {
		goto d
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if int32(uint32(G)>>(uint(32-cv)%32)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	cw = Fn6434(m, p, G, 0)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = f - -64
	m.StepsLeft = b
	return
h:
	q = N
	goto i
j:
	P = O << (uint(L) % 32)
	goto k
l:
	j = r
	T = S & -4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	n = -2
	*(*int32)(unsafe.Add(a, uint32(j))) = ba & n
	U = 4
	V = j + U
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bb & n
	W = j + 8
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bc & n
	X = j + 12
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bd & n
	Y = T - U
	if Y != 0 {
		j = j + 16
		T = Y
		goto C
	}
	goto n
p:
	E = k
	F = l + 1
	H = a4
	goto z
q:
	al = -1
	v = 1
	am = u
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	w = (v + am) & int32(int64(al<<(uint(ae)%32))^int64(al))
	ao = k + w<<2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap&an != 0 {
		v = v + an
		am = w
		goto D
	}
	x = w
	y = ao
	aq = ap
	goto r
s:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bf
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	cy = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cy
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if av == z {
		goto E
	}
	ay = av << 2
	if 12 <= uint32(ay) {
		goto F
	}
	A = 4
G:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bn == 0 {
		goto e
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if int32(uint32(A)>>(uint(32-bo)%32)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bp = Fn1130(m, d, A, 0)
	a = m.M
	b = m.StepsLeft
e:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bs
	aA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aA != 4 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aA
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	e = i + 8
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aB != 0 {
		goto J
	}
K:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	cA = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cA
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = b - 1
	Fn6435(m, e)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	switch aD {
	case 0, 4:
		goto L
	default:
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bB)+48)), base.Ui32(bC<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
L:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bG
	aE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aE == 4 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 4
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aG != 0 {
		goto N
	}
O:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	cB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cB
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b - 1
	Fn6435(m, g)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	switch aI {
	case 0, 4:
		goto P
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bQ)+48)), base.Ui32(bR<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
P:
	bT = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bT
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bV
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aJ == 4 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = 4
g:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+52))
	switch aL {
	case 0, 4:
		goto R
	default:
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+60))
	b0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bY)+48)), base.Ui32(bZ<<2)))
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
R:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aM == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	b3 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b1)+48)), base.Ui32(int32(12)<<(uint(32-b2)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto b
E:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aw != 0 {
		goto S
	}
T:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax
	cz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cz&-256 + 286
	goto e
S:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bj)+48)), base.Ui32(int32(12)<<(uint(32-bk)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto T
F:
	az = 1
	bm = base.I32_div_u_s(ay|2, int32(3))
	A = az << (uint(0-base.I32_clz(bm-az)) % 32)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 4
	goto I
J:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bw = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bu)+48)), base.Ui32(int32(12)<<(uint(32-bv)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aB)
	a = m.M
	b = m.StepsLeft
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 4
	bH = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aF = bH << 2
	if aF == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	base.MemoryCopy(m, int32(4), bI, aF)
	goto f
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bJ)+48)), base.Ui32(int32(12)<<(uint(32-bK)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 4
	bW = *(*int32)(unsafe.Add(a, uint32(g)+40))
	aK = bW << 2
	if aK == 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+36))
	base.MemoryCopy(m, int32(4), bX, aK)
	goto g
t:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aO != 0 {
		goto U
	}
V:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP
	cE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cE&-256 + 286
	goto c
U:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	b9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b7)+48)), base.Ui32(int32(12)<<(uint(32-b8)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto V
u:
	aR = 1
	ca = base.I32_div_u_s(aQ|2, int32(3))
	C = aR << (uint(0-base.I32_clz(ca-aR)) % 32)
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 4
	aU = aS << 2
	if aU != 0 {
		goto W
	}
X:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+44))
	D = ch
	goto x
W:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	base.MemoryCopy(m, int32(4), cg, aU)
	goto X
A:
	a1 = 1
	ct = base.I32_div_u_s(a0|2, int32(3))
	G = a1 << (uint(0-base.I32_clz(ct-a1)) % 32)
	goto B
}
func Fn6506(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b9, k, I, ca, z, as, r, i, cb, cc, cd, ce, at, au, cf, av int32
	var aw, J, j, cg, ch, K, ci, cj, ck, ax, ay, cl, L, cm, cn, co int32
	var az, A, cp, aA, N, aB, O, aC, P, aD, cq, aE, aF, aG, aH, e int32
	var cr, l, cs, ct, cu, cv, cw, cx, cy, aI, cz, cA, cB, cC, cD, Q int32
	var cE, cF, aJ, aK, c, f, aL, n, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var s, R, aU, aV, aW, aX, aY, t, o, aZ, a0, a1, a2, S, a3, T int32
	var a4, U, a5, a6, a7, V, a8, a9, ba, W, bb, X, Y, bc, cG, bd int32
	var B, Z, be, u, aa, bf, v, cH, cI, g, cJ, w, bg, ab, bh, C int32
	var bi, bj, bk, bl, ac, bm, bn, bo, cK, bp, bq, br, bs, bt, ad, ae int32
	var af, bu, cL, bv, bw, bx, ag, ah, by, cM, cN, bz, bA, cO, cP, D int32
	var cQ, p, q, bB, cR, bC, E, bD, cS, ai, bE, cT, bF, bG, bH, cU int32
	var aj, bI, cV, bJ, bK, cW, cX, cY, cZ, c0, c1, bL, x, c2, c3, h int32
	var c4, y, bM, ak, bN, F, bO, bP, bQ, bR, al, bS, bT, bU, c5, bV int32
	var bW, bX, bY, bZ, am, an, ao, b0, c6, b1, b2, b3, ap, aq, b4, c7 int32
	var c8, b5, b6, c9, da, G, db, b7, dc, dd, H int32
	var b8, d, ar, de, df, dg int64
	_, _, _, _, _, _, _, _, _ = cb, cc, cd, cp, cz, cE, cQ, db, dd
	b9 = m.G0
	k = b9 - 16
	m.G0 = k
	I = 2
	if 1073741824 < uint32(l1) {
		H = I
		goto e
	}
	b8 = base.I64_extend_i32_u(l1) * 28
	if base.I32_wrap_i64(int64(uint64(b8)>>32)) != 0 {
		H = I
		goto e
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = base.I32_wrap_i64(b8)
	m.StepsLeft = b - 1
	r = Fn1061(m, as)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		H = I
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = 48
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	cd = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(as)))
	ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	at = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(ce) < uint32(at) {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = *(*int32)(unsafe.Add(a, uint32(au)+968))
	if cf != 0 {
		goto c
	}
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aw == -1 {
		goto l
	}
	J = aw
m:
	if uint32(av) < uint32(J) {
		goto c
	}
	j = au + 832
	cg = 5
	ch = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ch+172)))
	ci = *(*int32)(unsafe.Add(a, uint32(K)+112))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+968))
	if cj != 0 {
		goto c
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+2349)) = uint16(ax)
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+2348)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(j)+2351)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(j)+2340)) = base.I64_extend_i32_u(av) | base.I64_extend_i32_u(J)<<32
	if ck == ay {
		goto n
	}
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(cB)
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if cC != 99 {
		goto c
	}
o:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+3196)), uint32(cg))
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(cD)+68))
	cE = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Q)+1260)), base.Ui32(int32(2))))
	cF = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q)+1276)), uint32(cF))
	m.StepsLeft = b - 1
	Fn7353(m, Q)
	a = m.M
	b = m.StepsLeft
c:
	if l1 == 0 {
		goto f
	}
	aJ = l1 & 7
	aK = r + l1<<2
	if uint32(l1) < 8 {
		goto p
	}
	c = aK
	f = r
	aL = l1 & 2147483640
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(f+4))) = n
	*(*int64)(unsafe.Add(a, uint32(c+40))) = d
	aM = 32
	*(*int64)(unsafe.Add(a, uint32(c+aM))) = d
	aN = 24
	*(*int64)(unsafe.Add(a, uint32(c+aN))) = d
	aO = 8
	*(*int32)(unsafe.Add(a, uint32(f+aO))) = n
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = d
	*(*int32)(unsafe.Add(a, uint32(f+12))) = n
	*(*int64)(unsafe.Add(a, uint32(c+88))) = d
	*(*int64)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(f+16))) = n
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+96))) = d
	*(*int32)(unsafe.Add(a, uint32(f+20))) = n
	*(*int64)(unsafe.Add(a, uint32(c+136))) = d
	*(*int64)(unsafe.Add(a, uint32(c+128))) = d
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int32)(unsafe.Add(a, uint32(f+aN))) = n
	*(*int64)(unsafe.Add(a, uint32(c+160))) = d
	*(*int64)(unsafe.Add(a, uint32(c+152))) = d
	*(*int64)(unsafe.Add(a, uint32(c+144))) = d
	*(*int32)(unsafe.Add(a, uint32(f+28))) = n
	*(*int64)(unsafe.Add(a, uint32(c+184))) = d
	*(*int64)(unsafe.Add(a, uint32(c+176))) = d
	*(*int64)(unsafe.Add(a, uint32(c+168))) = d
	aP = f + aM
	aQ = c + 192
	aR = aL - aO
	if aR != 0 {
		c = aQ
		f = aP
		aL = aR
		goto q
	}
	if aJ == 0 {
		goto f
	}
	aS = aQ
	aT = aP
r:
	s = aS
	R = aT
	aU = aJ
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ar
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(s))) = ar
	aV = aU - 1
	if aV != 0 {
		s = s + 24
		R = R + 4
		aU = aV
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if uint32(l1) < 2 {
		goto t
	}
	aW = base.I32_clz(l1 - 1)
u:
	de = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(aW) | de&-256 + 256
	if z != 0 {
		goto v
	}
w:
	H = 1
e:
	m.G0 = k + 16
	m.StepsLeft = b
	return H
l:
	J = at
	goto m
n:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(cl)+68))
	if L != K {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(K)+112))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+968))
	if cn&-2 == 2 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)+112))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(co)+3668)) = uint8(az)
	A = *(*int32)(unsafe.Add(a, uint32(L)+112))
	cp = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(A)+4020)), base.Ui32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(A)+944))
	if aA == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+940))
	aB = aA << 2
	O = aB - 4
	aC = 28
	if O&aC != aC {
		goto x
	}
	aH = N
y:
	if uint32(O) < 28 {
		goto h
	}
	e = aH
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(cr)+2316)) = uint8(l)
	cs = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*uint8)(unsafe.Add(a, uint32(cs)+2316)) = uint8(l)
	ct = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*uint8)(unsafe.Add(a, uint32(ct)+2316)) = uint8(l)
	cu = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*uint8)(unsafe.Add(a, uint32(cu)+2316)) = uint8(l)
	cv = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*uint8)(unsafe.Add(a, uint32(cv)+2316)) = uint8(l)
	cw = *(*int32)(unsafe.Add(a, uint32(e+20)))
	*(*uint8)(unsafe.Add(a, uint32(cw)+2316)) = uint8(l)
	cx = *(*int32)(unsafe.Add(a, uint32(e+24)))
	*(*uint8)(unsafe.Add(a, uint32(cx)+2316)) = uint8(l)
	cy = *(*int32)(unsafe.Add(a, uint32(e+28)))
	*(*uint8)(unsafe.Add(a, uint32(cy)+2316)) = uint8(l)
	aI = e + 32
	if aI != N+aB {
		e = aI
		goto z
	}
h:
	cz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(A)+4020)), base.Ui32(int32(1))))
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+3196))))
	if cA == 99 {
		goto o
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
x:
	P = N
	aD = 0 - (int32(uint32(O)>>2)+1)&7
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+2316)) = uint8(aE)
	aF = P + 4
	aG = aD + aE
	if aG != 0 {
		P = aF
		aD = aG
		goto A
	}
	aH = aF
	goto y
p:
	aS = aK
	aT = r
	goto r
t:
	aW = 32
	goto u
v:
	aX = 32 - ca
	aY = int32(1) << (uint(aX) % 32)
	t = z
	o = z + aY<<2
	aZ = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(a0) < 2 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	a2 = 32 - a1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = a0 & -2
	T = int32(uint32(a3) >> (uint(a1) % 32))
	a4 = 2
	U = S + T<<(uint(a4)%32)
	a5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(a5) < uint32(a4) {
		goto C
	}
	a7 = -1
	V = 1
	a8 = U
	a9 = T
	ba = a5
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba | W
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = (V + a9) & int32(int64(a7<<(uint(a2)%32))^int64(a7))
	Y = bb + X<<2
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(W) < uint32(bc) {
		V = V + W
		a8 = Y
		a9 = X
		ba = bc
		goto D
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bd = Y
	B = bb + int32(1)<<(uint(32-cG)%32)<<2 + X*24
E:
	*(*int32)(unsafe.Add(a, uint32(bd))) = a3
	df = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(B))) = dg
	Z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	be = 16
	u = o + be
	aa = B + be
	if Z != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(c1) < 2 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if bL == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(bL&-1048576)))
	if x == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if c2 != 1 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)+156))
	if u == c3 {
		goto G
	}
	h = x + 128
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c4 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = -2
	ak = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bN = ak * -480352335
	if uint32(bN) <= 1 {
		goto H
	}
	F = bN & bM
I:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bP = int32(uint32(F) >> (uint(bO) % 32))
	bQ = bP << 2
	bR = y + bQ
	al = *(*int32)(unsafe.Add(a, uint32(bR)))
	if al == 0 {
		goto a
	}
	bS = 32 - bO
	if y != 0 {
		goto J
	}
	bT = 0
K:
	bU = y + bT<<2
	if F == al&-2 {
		goto L
	}
M:
	bV = -1
	bW = int32(int64(bV<<(uint(bS)%32)) ^ int64(bV))
	bX = bW & (bP + 1)
	bY = y + bX<<2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ == 0 {
		goto a
	}
	am = 2
	an = bZ
	ao = bX
	b0 = bY
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == an&-2 {
		goto O
	}
P:
	b1 = (am + ao) & bW
	b2 = y + b1<<2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3 != 0 {
		am = am + 1
		an = b3
		ao = b1
		b0 = b2
		goto N
	}
a:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	b7 = aZ + 1
	if b7 != aY {
		t = t + 4
		o = o + 24
		aZ = b7
		goto B
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	dd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dc)+48)), base.Ui32(int32(28)<<(uint(aX)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto w
C:
	if S != 0 {
		goto Q
	}
	a6 = 0
R:
	bd = U
	B = S + a6<<2 + T*24
	goto E
Q:
	a6 = int32(1) << (uint(a2) % 32)
	goto R
F:
	bf = Z & -1048576
	v = *(*int32)(unsafe.Add(a, uint32(bf)))
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if cH != 1 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(v)+156))
	if u == cI {
		goto S
	}
	g = v + 128
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if cJ == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = -2
	ab = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bh = ab * -480352335
	if uint32(bh) <= 1 {
		goto T
	}
	C = bh & bg
U:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bj = int32(uint32(C) >> (uint(bi) % 32))
	bk = bj << 2
	bl = w + bk
	ac = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ac == 0 {
		goto b
	}
	bm = 32 - bi
	if w != 0 {
		goto V
	}
	bn = 0
W:
	bo = w + bn<<2
	if C == ac&-2 {
		goto X
	}
Y:
	bp = -1
	bq = int32(int64(bp<<(uint(bm)%32)) ^ int64(bp))
	br = bq & (bj + 1)
	bs = w + br<<2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt == 0 {
		goto b
	}
	ad = 2
	ae = bt
	af = br
	bu = bs
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == ae&-2 {
		goto aa
	}
ab:
	bv = (ad + af) & bq
	bw = w + bv<<2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx != 0 {
		ad = ad + 1
		ae = bx
		af = bv
		bu = bw
		goto Z
	}
b:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	p = *(*int32)(unsafe.Add(a, uint32(bf)))
	if p == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	q = p + 128
	bB = k + 8
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if cR != 1 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	E = *(*int32)(unsafe.Add(a, uint32(p)+256))
	bD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bD != 0 {
		goto ac
	}
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if bH != 0 {
		goto ae
	}
af:
	cW = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if cW != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(cZ) < uint32(c0) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 20)
	a = m.M
	b = m.StepsLeft
d:
	goto i
S:
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = 0
	goto b
T:
	C = bg
	goto U
V:
	bn = int32(1) << (uint(bm) % 32)
	goto W
j:
	if uint32(ag) < 2 {
		goto b
	}
	if ag&1 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
aj:
	cN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = 1
	bA = cN - bz
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bA
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cP != 0 {
		goto ak
	}
	D = 0
al:
	if base.B2i32(uint32(D) < 5)|base.B2i32(uint32(int32(uint32(D)>>2)) < uint32(bA)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cQ = Fn1135(m, g, int32(uint32(D)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
X:
	cK = *(*int32)(unsafe.Add(a, uint32(bk+bo)))
	if cK == ab {
		ag = ac
		ah = bl
		goto j
	}
	goto Y
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(bo+af<<2)))
	if cL == ab {
		ag = ae
		ah = bu
		goto j
	}
	goto ab
ai:
	by = 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = by
	cM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cM + by
	goto aj
ak:
	D = bz << (uint(32-cO) % 32)
	goto al
am:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ai = cS
	bE = bD << 2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(bC-cT) <= 1048575 {
		goto d
	}
	bF = 4
	bG = bE - bF
	if bG != 0 {
		ai = ai + bF
		bE = bG
		goto an
	}
	goto ad
ae:
	cU = *(*int32)(unsafe.Add(a, uint32(E)+80))
	aj = cU
	bI = bH << 2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(bC-cV) <= 1048575 {
		goto d
	}
	bJ = 4
	bK = bI - bJ
	if bK != 0 {
		aj = aj + bJ
		bI = bK
		goto ao
	}
	goto af
ag:
	m.StepsLeft = b - 1
	cX = Fn1535(m, q, p+156)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		goto am
	}
	goto ah
G:
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = 0
	goto a
H:
	F = bM
	goto I
J:
	bT = int32(1) << (uint(bS) % 32)
	goto K
k:
	if uint32(ap) < 2 {
		goto a
	}
	if ap&1 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
aq:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = 1
	b6 = c8 - b5
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b6
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if da != 0 {
		goto ar
	}
	G = 0
as:
	if base.B2i32(uint32(G) < 5)|base.B2i32(uint32(int32(uint32(G)>>2)) < uint32(b6)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	db = Fn1135(m, h, int32(uint32(G)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
L:
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ+bU)))
	if c5 == ak {
		ap = al
		aq = bR
		goto k
	}
	goto M
O:
	c6 = *(*int32)(unsafe.Add(a, uint32(bU+ao<<2)))
	if c6 == ak {
		ap = an
		aq = b0
		goto k
	}
	goto P
ap:
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b4
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c7 + b4
	goto aq
ar:
	G = b5 << (uint(32-c9) % 32)
	goto as
}
func Fn6922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, i, aE, I, aF, aG, aH, n, o, J, t, u, aI, K, aJ, aK int32
	var aL, aM, aN, aO, aP, p, L, aQ, aR, v, j, N, O, g, c, P int32
	var d, Q, R, S, T, U, V, W, X, w, k, Y, Z, aa, ab, ac int32
	var l, f, ad, ae, af, ag, x, ah, y, ai, z, aj, ak, al, am, A int32
	var an, ao, B, ap, C, D, aq, aS, ar, h, aT, aU, aV, aW, as, at int32
	var au, E, q, aX, av, aw, aY, F, ax, r, ay, az, aZ, G, aA, H int32
	var aB, aC, e, aD, a0 int64
	if 1073741825 <= uint32(l1) {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 != 0 {
		goto j
	}
	aC = base.I64_extend_i32_u(l1) * 24
	if base.B2i32(int64(uint64(aC)>>32) == 0) == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aR = Fn1061(m, base.I32_wrap_i64(aC))
	a = m.M
	b = m.StepsLeft
	v = aR
l:
	if v != 0 {
		j = v
		goto e
	}
	m.StepsLeft = b
	return 2
a:
	m.StepsLeft = b
	return H
i:
	if l2 == 0 {
		H = 2
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s&1 == 0 {
		aG = 1
		*(*uint8)(unsafe.Add(a, uint32(s)+74)) = uint8(aG)
		m.StepsLeft = b
		return 2
	}
	i = s & -2
	if i != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return 2
m:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+160))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = aE + I
	m.StepsLeft = b - 1
	Fn1069(m, i, 129, 0)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(i)+160))
	*(*int32)(unsafe.Add(a, uint32(i)+160)) = aF - I
	goto n
e:
	if l1 == 0 {
		goto f
	}
	N = l1 & 7
	O = j + l1<<2
	if uint32(l1) < 8 {
		goto o
	}
	g = j
	c = O
	P = l1 & 2147483640
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(g+4))) = d
	*(*int32)(unsafe.Add(a, uint32(c+36))) = d
	Q = 28
	*(*int64)(unsafe.Add(a, uint32(c+Q))) = e
	R = 20
	*(*int64)(unsafe.Add(a, uint32(c+R))) = e
	S = 8
	*(*int32)(unsafe.Add(a, uint32(g+S))) = d
	*(*int32)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = e
	*(*int64)(unsafe.Add(a, uint32(c+40))) = e
	*(*int32)(unsafe.Add(a, uint32(g+12))) = d
	*(*int32)(unsafe.Add(a, uint32(c+76))) = d
	*(*int64)(unsafe.Add(a, uint32(c+68))) = e
	*(*int64)(unsafe.Add(a, uint32(c+60))) = e
	*(*int32)(unsafe.Add(a, uint32(g+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+96))) = d
	*(*int64)(unsafe.Add(a, uint32(c+88))) = e
	*(*int64)(unsafe.Add(a, uint32(c+80))) = e
	*(*int32)(unsafe.Add(a, uint32(g+R))) = d
	*(*int32)(unsafe.Add(a, uint32(c+116))) = d
	*(*int64)(unsafe.Add(a, uint32(c+108))) = e
	*(*int64)(unsafe.Add(a, uint32(c+100))) = e
	*(*int32)(unsafe.Add(a, uint32(g+24))) = d
	*(*int32)(unsafe.Add(a, uint32(c+136))) = d
	*(*int64)(unsafe.Add(a, uint32(c+128))) = e
	*(*int64)(unsafe.Add(a, uint32(c+120))) = e
	*(*int32)(unsafe.Add(a, uint32(g+Q))) = d
	*(*int32)(unsafe.Add(a, uint32(c+156))) = d
	*(*int64)(unsafe.Add(a, uint32(c+148))) = e
	*(*int64)(unsafe.Add(a, uint32(c+140))) = e
	T = g + 32
	U = c + 160
	V = P - S
	if V != 0 {
		g = T
		c = U
		P = V
		goto p
	}
	if N == 0 {
		goto f
	}
	W = T
	X = U
q:
	w = W
	k = X
	Y = N
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Z
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(k))) = aD
	aa = Y - 1
	if aa != 0 {
		w = w + 4
		k = k + 20
		Y = aa
		goto r
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	if uint32(l1) < 2 {
		goto s
	}
	ab = base.I32_clz(l1 - 1)
t:
	a0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(ab) | a0&-256 + 256
	if n != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	H = 1
	goto a
j:
	aB = base.I64_extend_i32_u(l1) * 24
	if base.I32_wrap_i64(int64(uint64(aB)>>32)) != 0 {
		H = 2
		goto a
	}
	o = base.I32_wrap_i64(aB)
	m.StepsLeft = b - 1
	J = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		j = J
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t&1 == 0 {
		aQ = 1
		*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(aQ)
		m.StepsLeft = b
		return 2
	}
	u = t & -2
	aI = *(*int32)(unsafe.Add(a, uint32(u)+112))
	K = 0
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+172)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+968))
	if aM != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, aI+832)
	a = m.M
	b = m.StepsLeft
	switch K {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
z:
	v = L
	goto l
g:
	goto z
b:
	L = 0
	goto g
c:
	if p != 0 {
		L = p
		goto g
	}
	if u == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, u)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	m.StepsLeft = b - 1
	aP = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	p = aP
	goto c
y:
	m.StepsLeft = b - 1
	aO = Fn1064(m, K, o)
	a = m.M
	b = m.StepsLeft
	p = aO
	goto c
x:
	m.StepsLeft = b - 1
	aN = Fn1063(m, o, 1)
	a = m.M
	b = m.StepsLeft
	p = aN
	goto c
k:
	m.StepsLeft = b
	return 2
o:
	W = j
	X = O
	goto q
s:
	ab = 32
	goto t
u:
	ac = int32(1) << (uint(32-aH) % 32)
	l = n
	f = n + ac<<2
	ad = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ae) < 2 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ag = 32 - af
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = ae & -2
	y = int32(uint32(ah) >> (uint(af) % 32))
	ai = 2
	z = x + y<<(uint(ai)%32)
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(aj) < uint32(ai) {
		goto B
	}
	al = -1
	am = z
	A = 1
	an = y
	ao = aj
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(am))) = ao | B
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = (A + an) & int32(int64(al<<(uint(ag)%32))^int64(al))
	D = ap + C<<2
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(B) < uint32(aq) {
		am = D
		A = A + B
		an = C
		ao = aq
		goto C
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ar = D
	h = ap + int32(1)<<(uint(32-aS)%32)<<2 + C*20
D:
	*(*int32)(unsafe.Add(a, uint32(ar))) = ah
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aW
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if as == 4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aY) < 2 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ax != 0 {
		goto F
	}
	G = F
G:
	if G == 4 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	aA = ad + 1
	if aA != ac {
		l = l + 4
		f = f + 20
		ad = aA
		goto A
	}
	goto v
B:
	if x != 0 {
		goto H
	}
	ak = 0
I:
	ar = z
	h = x + ak<<2 + y*20
	goto D
H:
	ak = int32(1) << (uint(ag) % 32)
	goto I
E:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if at == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = 4
	q = au
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	av = 4
	aw = q + av
	if uint32(aw) < uint32(au+at<<2) {
		E = E + av
		q = aw
		goto J
	}
	goto h
F:
	r = F
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if ay != 0 {
		goto L
	}
M:
	az = r + 4
	if uint32(az) < uint32(F+ax<<2) {
		r = az
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = aZ
	goto G
L:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto M
}
func Fn7202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cS, p, y, cT, G, aH, z, k, cU, cV, cW, cX, aI, aJ, cY, aK int32
	var aL, T, l, cZ, c0, U, c1, c2, c3, aM, aN, c4, V, c5, c6, c7 int32
	var aO, H, c8, aP, W, aQ, X, aR, Y, aS, c9, aT, aU, aV, aW, f int32
	var da, q, db, dc, dd, de, df, dg, dh, aX, di, dj, dk, dl, dm, Z int32
	var dn, do, u, A, g, dp, dq, dr, ds, aY, aZ, dt, a0, a1, aa, n int32
	var du, dv, ab, dw, dx, dy, a2, a3, dz, ac, dA, dB, dC, a4, I, dD int32
	var a5, ad, a6, ae, a7, af, a8, dE, a9, ba, bb, bc, h, dF, r, dG int32
	var dH, dI, dJ, dK, dL, dM, bd, dN, dO, dP, dQ, dR, ag, dS, dT, J int32
	var dU, be, bf, dV, dW, dX, dY, dZ, d0, ah, K, s, d1, d2, d3, d4 int32
	var bg, bh, d5, bi, bj, ai, d, bk, bl, e, bm, c, t, bn, aj, bo int32
	var bp, bq, br, bs, ak, bt, bu, bv, al, am, bw, bx, by, bz, bA, bB int32
	var bC, B, o, bD, bE, bF, bG, bH, bI, bJ, bK, L, bL, bM, bN, an int32
	var bO, bP, bQ, ao, bR, bS, bT, ap, bU, d6, bV, N, aq, bW, C, d7 int32
	var d8, i, d9, D, bX, ar, bY, O, bZ, b0, b1, b2, as, b3, b4, b5 int32
	var ea, b6, b7, b8, b9, ca, at, au, av, cb, eb, cc, cd, ce, aw, ax int32
	var cf, ec, ed, cg, ch, ee, ef, P, eg, v, w, ci, eh, cj, Q, ck int32
	var ei, ay, cl, ej, cm, cn, co, ek, az, cp, el, cq, cr, em, en, eo int32
	var ep, eq, er, cs, E, es, et, j, eu, F, ct, aA, cu, R, cv, cw int32
	var cx, cy, aB, cz, cA, cB, ev, cC, cD, cE, cF, cG, aC, aD, aE, cH int32
	var ew, cI, cJ, cK, aF, aG, cL, ex, ey, cM, cN, ez, eA, S, eB, cO int32
	var cP, cQ, cR, eC, eD, eE, eF, eG, x int32
	var eH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cU, cV, cW, c8, di, dn, dp, dq, dr, dD, dN, dS, d1, d2, d3, eg
	_, _, _ = eB, eF, eG
	cS = m.G0
	p = cS - 16
	m.G0 = p
	y = 2
	if 1073741824 < uint32(l1) {
		x = y
		goto d
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto s
	}
	if 536870911 < uint32(l1) {
		x = y
		goto d
	}
	u = l1 << 3
	m.StepsLeft = b - 1
	A = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		goto t
	}
	J = 0
	dU = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dU+172)))
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	dV = *(*int32)(unsafe.Add(a, uint32(bf)+68))
	if be != dV {
		ah = J
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(be)+112))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+968))
	if dX != 0 {
		ah = J
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, bf+832)
	a = m.M
	b = m.StepsLeft
	switch J {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = p + 16
	m.StepsLeft = b
	return x
b:
	if l1 == 0 {
		goto k
	}
	bk = l1 & 7
	bl = l1 << 2
	if uint32(l1) < 8 {
		goto x
	}
	e = d
	bm = l1 & 2147483640
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	t = e + bl
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(e+bn))) = c
	*(*int32)(unsafe.Add(a, uint32(t+bn))) = c
	aj = 8
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = c
	*(*int32)(unsafe.Add(a, uint32(t+aj))) = c
	bo = 12
	*(*int32)(unsafe.Add(a, uint32(e+bo))) = c
	*(*int32)(unsafe.Add(a, uint32(t+bo))) = c
	bp = 16
	*(*int32)(unsafe.Add(a, uint32(e+bp))) = c
	*(*int32)(unsafe.Add(a, uint32(t+bp))) = c
	bq = 20
	*(*int32)(unsafe.Add(a, uint32(e+bq))) = c
	*(*int32)(unsafe.Add(a, uint32(t+bq))) = c
	br = 24
	*(*int32)(unsafe.Add(a, uint32(e+br))) = c
	*(*int32)(unsafe.Add(a, uint32(t+br))) = c
	bs = 28
	*(*int32)(unsafe.Add(a, uint32(e+bs))) = c
	*(*int32)(unsafe.Add(a, uint32(t+bs))) = c
	ak = e + 32
	bt = bm - aj
	if bt != 0 {
		e = ak
		bm = bt
		goto y
	}
	if bk == 0 {
		goto k
	}
	bu = ak
	bv = ak + l1<<2
z:
	al = bu
	am = bv
	bw = bk
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = bx
	*(*int32)(unsafe.Add(a, uint32(am))) = bx
	by = 4
	bz = bw - 1
	if bz != 0 {
		al = al + by
		am = am + by
		bw = bz
		goto A
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	if uint32(l1) < 2 {
		goto B
	}
	bA = base.I32_clz(l1 - 1)
C:
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(bA) | eH&-256 + 256
	if G != 0 {
		goto D
	}
E:
	x = 1
	goto d
s:
	if 536870911 < uint32(l1) {
		x = y
		goto d
	}
	aH = l1 << 3
	m.StepsLeft = b - 1
	z = Fn1061(m, aH)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		x = y
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = 48
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	cW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(aH)))
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(cX) < uint32(aI) {
		d = z
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	cY = *(*int32)(unsafe.Add(a, uint32(aJ)+968))
	if cY != 0 {
		d = z
		goto b
	}
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if aL == -1 {
		goto F
	}
	T = aL
G:
	if uint32(aK) < uint32(T) {
		d = z
		goto b
	}
	l = aJ + 832
	cZ = 5
	c0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(c0+172)))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+112))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+968))
	if c2 != 0 {
		goto g
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+2349)) = uint16(aM)
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2348)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(l)+2351)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(l)+2340)) = base.I64_extend_i32_u(aK) | base.I64_extend_i32_u(T)<<32
	if c3 == aN {
		goto H
	}
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2316)) = uint8(dk)
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if dl != 99 {
		goto g
	}
I:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+3196)), uint32(cZ))
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(dm)+68))
	dn = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Z)+1260)), base.Ui32(int32(2))))
	do = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Z)+1276)), uint32(do))
	m.StepsLeft = b - 1
	Fn7353(m, Z)
	a = m.M
	b = m.StepsLeft
g:
	d = z
	goto b
F:
	T = aI
	goto G
H:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(c4)+68))
	if V != U {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(U)+112))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+968))
	if c6&-2 == 2 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(V)+112))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(c7)+3668)) = uint8(aO)
	H = *(*int32)(unsafe.Add(a, uint32(V)+112))
	c8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(H)+4020)), base.Ui32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(H)+944))
	if aP == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(H)+940))
	aQ = aP << 2
	X = aQ - 4
	aR = 28
	if X&aR != aR {
		goto J
	}
	aW = W
K:
	if uint32(X) < 28 {
		goto m
	}
	f = aW
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(da)+2316)) = uint8(q)
	db = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(db)+2316)) = uint8(q)
	dc = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(dc)+2316)) = uint8(q)
	dd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(dd)+2316)) = uint8(q)
	de = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(de)+2316)) = uint8(q)
	df = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(df)+2316)) = uint8(q)
	dg = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(dg)+2316)) = uint8(q)
	dh = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(dh)+2316)) = uint8(q)
	aX = f + 32
	if aX != W+aQ {
		f = aX
		goto L
	}
m:
	di = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(H)+4020)), base.Ui32(int32(1))))
	dj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if dj == 99 {
		goto I
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Y = W
	aS = 0 - (int32(uint32(X)>>2)+1)&7
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(c9)+2316)) = uint8(aT)
	aU = Y + 4
	aV = aS + aT
	if aV != 0 {
		Y = aU
		aS = aV
		goto M
	}
	aW = aU
	goto K
t:
	dp = 48
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	dr = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(u)))
	ds = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(ds) < uint32(aY) {
		d = A
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)+968))
	if dt != 0 {
		d = A
		goto b
	}
	a0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if a1 == -1 {
		goto N
	}
	aa = a1
O:
	if uint32(a0) < uint32(aa) {
		d = A
		goto b
	}
	n = aZ + 832
	du = 5
	dv = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(dv+172)))
	dw = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+968))
	if dx != 0 {
		goto h
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	a2 = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+2349)) = uint16(a2)
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2348)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(n)+2351)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(n)+2340)) = base.I64_extend_i32_u(a0) | base.I64_extend_i32_u(aa)<<32
	if dy == a3 {
		goto P
	}
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(dP)
	dQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if dQ != 99 {
		goto h
	}
Q:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+3196)), uint32(du))
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = *(*int32)(unsafe.Add(a, uint32(dR)+68))
	dS = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ag)+1260)), base.Ui32(int32(2))))
	dT = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag)+1276)), uint32(dT))
	m.StepsLeft = b - 1
	Fn7353(m, ag)
	a = m.M
	b = m.StepsLeft
h:
	d = A
	goto b
N:
	aa = aY
	goto O
P:
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(dz)+68))
	if ac != ab {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+968))
	if dB&-2 == 2 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(dC)+3668)) = uint8(a4)
	I = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	dD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(I)+4020)), base.Ui32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+944))
	if a5 == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(I)+940))
	a6 = a5 << 2
	ae = a6 - 4
	a7 = 28
	if ae&a7 != a7 {
		goto R
	}
	bc = ad
S:
	if uint32(ae) < 28 {
		goto o
	}
	h = bc
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(dF)+2316)) = uint8(r)
	dG = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*uint8)(unsafe.Add(a, uint32(dG)+2316)) = uint8(r)
	dH = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*uint8)(unsafe.Add(a, uint32(dH)+2316)) = uint8(r)
	dI = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*uint8)(unsafe.Add(a, uint32(dI)+2316)) = uint8(r)
	dJ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*uint8)(unsafe.Add(a, uint32(dJ)+2316)) = uint8(r)
	dK = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*uint8)(unsafe.Add(a, uint32(dK)+2316)) = uint8(r)
	dL = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*uint8)(unsafe.Add(a, uint32(dL)+2316)) = uint8(r)
	dM = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint8)(unsafe.Add(a, uint32(dM)+2316)) = uint8(r)
	bd = h + 32
	if bd != ad+a6 {
		h = bd
		goto T
	}
o:
	dN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I)+4020)), base.Ui32(int32(1))))
	dO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if dO == 99 {
		goto Q
	}
	goto h
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
R:
	af = ad
	a8 = 0 - (int32(uint32(ae)>>2)+1)&7
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(af)))
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(dE)+2316)) = uint8(a9)
	ba = af + 4
	bb = a8 + a9
	if bb != 0 {
		af = ba
		a8 = bb
		goto U
	}
	bc = ba
	goto S
i:
	if K == 0 {
		x = y
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = 48
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	d3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(u)))
	d4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if uint32(d4) < uint32(bg) {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bh)+968))
	if d5 != 0 {
		goto j
	}
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if bj == -1 {
		goto V
	}
	ai = bj
W:
	if uint32(bi) < uint32(ai) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3485(m, bh+832, s, 5, bi, ai)
	a = m.M
	b = m.StepsLeft
j:
	d = K
	goto b
f:
	K = ah
	goto i
u:
	m.StepsLeft = b - 1
	d0 = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	ah = d0
	goto f
w:
	m.StepsLeft = b - 1
	dZ = Fn1064(m, J, u)
	a = m.M
	b = m.StepsLeft
	K = dZ
	goto i
v:
	m.StepsLeft = b - 1
	dY = Fn1063(m, u, 1)
	a = m.M
	b = m.StepsLeft
	K = dY
	goto i
V:
	ai = bg
	goto W
x:
	bu = d
	bv = bl + d
	goto z
B:
	bA = 32
	goto C
D:
	bB = 32 - cT
	bC = int32(1) << (uint(bB) % 32)
	B = G
	o = G + bC<<2
	bD = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bE) < 2 {
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bG = 32 - bF
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bI = bE & -2
	bJ = int32(uint32(bI) >> (uint(bF) % 32))
	bK = 2
	L = bH + bJ<<(uint(bK)%32)
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(bL) < uint32(bK) {
		goto Y
	}
	bN = -1
	an = 1
	bO = L
	bP = bJ
	bQ = bL
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ | ao
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = (an + bP) & int32(int64(bN<<(uint(bG)%32))^int64(bN))
	bT = bS << 2
	ap = bR + bT
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(ao) < uint32(bU) {
		an = an + ao
		bO = ap
		bP = bS
		bQ = bU
		goto Z
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bV = ap
	N = bR + int32(1)<<(uint(32-d6)%32)<<2 + bT
aa:
	*(*int32)(unsafe.Add(a, uint32(bV))) = bI
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if aq != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
p:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(er) < 2 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if cs == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(cs&-1048576)))
	if E == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	es = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if es != 1 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)+156))
	if o == et {
		goto ac
	}
	j = E + 128
	eu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eu == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ct = -2
	aA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	cu = aA * -480352335
	if uint32(cu) <= 1 {
		goto ad
	}
	R = cu & ct
ae:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	cw = int32(uint32(R) >> (uint(cv) % 32))
	cx = cw << 2
	cy = F + cx
	aB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if aB == 0 {
		goto a
	}
	cz = 32 - cv
	if F != 0 {
		goto af
	}
	cA = 0
ag:
	cB = F + cA<<2
	if R == aB&-2 {
		goto ah
	}
ai:
	cC = -1
	cD = int32(int64(cC<<(uint(cz)%32)) ^ int64(cC))
	cE = cD & (cw + 1)
	cF = F + cE<<2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cG == 0 {
		goto a
	}
	aC = 2
	aD = cG
	aE = cE
	cH = cF
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == aD&-2 {
		goto ak
	}
al:
	cI = (aC + aE) & cD
	cJ = F + cI<<2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if cK != 0 {
		aC = aC + 1
		aD = cK
		aE = cI
		cH = cJ
		goto aj
	}
a:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	cO = 4
	cP = bD + 1
	if cP != bC {
		B = B + cO
		o = o + cO
		bD = cP
		goto X
	}
	cQ = int32(8) << (uint(bB) % 32)
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC+160)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+16))
	if eE == 5 {
		goto am
	}
an:
	eG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cR)+48)), base.Ui32(cQ)))
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto E
Y:
	if bH != 0 {
		goto ao
	}
	bM = 0
ap:
	bV = L
	N = L + bM<<2
	goto aa
ao:
	bM = int32(1) << (uint(bG) % 32)
	goto ap
ab:
	bW = aq & -1048576
	C = *(*int32)(unsafe.Add(a, uint32(bW)))
	if C == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if d7 != 1 {
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(C)+156))
	if o == d8 {
		goto aq
	}
	i = C + 128
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d9 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bX = -2
	ar = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bY = ar * -480352335
	if uint32(bY) <= 1 {
		goto ar
	}
	O = bY & bX
as:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b0 = int32(uint32(O) >> (uint(bZ) % 32))
	b1 = b0 << 2
	b2 = D + b1
	as = *(*int32)(unsafe.Add(a, uint32(b2)))
	if as == 0 {
		goto c
	}
	b3 = 32 - bZ
	if D != 0 {
		goto at
	}
	b4 = 0
au:
	b5 = D + b4<<2
	if O == as&-2 {
		goto av
	}
aw:
	b6 = -1
	b7 = int32(int64(b6<<(uint(b3)%32)) ^ int64(b6))
	b8 = b7 & (b0 + 1)
	b9 = D + b8<<2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca == 0 {
		goto c
	}
	at = 2
	au = ca
	av = b8
	cb = b9
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == au&-2 {
		goto ay
	}
az:
	cc = (at + av) & b7
	cd = D + cc<<2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ce != 0 {
		at = at + 1
		au = ce
		av = cc
		cb = cd
		goto ax
	}
c:
	*(*int32)(unsafe.Add(a, uint32(N))) = aq
	v = *(*int32)(unsafe.Add(a, uint32(bW)))
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = N
	w = v + 128
	ci = p + 8
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if eh != 1 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+256))
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ck != 0 {
		goto aA
	}
aB:
	co = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if co != 0 {
		goto aC
	}
aD:
	em = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if em != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if uint32(ep) < uint32(eq) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, v, 20)
	a = m.M
	b = m.StepsLeft
e:
	goto p
aq:
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = 0
	goto c
ar:
	O = bX
	goto as
at:
	b4 = int32(1) << (uint(b3) % 32)
	goto au
q:
	if uint32(aw) < 2 {
		goto c
	}
	if aw&1 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
aH:
	ed = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cg = 1
	ch = ed - cg
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ch
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ef = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ef != 0 {
		goto aI
	}
	P = 0
aJ:
	if base.B2i32(uint32(P) < 5)|base.B2i32(uint32(int32(uint32(P)>>2)) < uint32(ch)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	eg = Fn1135(m, i, int32(uint32(P)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
av:
	ea = *(*int32)(unsafe.Add(a, uint32(b1+b5)))
	if ea == ar {
		aw = as
		ax = b2
		goto q
	}
	goto aw
ay:
	eb = *(*int32)(unsafe.Add(a, uint32(b5+av<<2)))
	if eb == ar {
		aw = au
		ax = cb
		goto q
	}
	goto az
aG:
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cf
	ec = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ec + cf
	goto aH
aI:
	P = cg << (uint(32-ee) % 32)
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	ei = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ay = ei
	cl = ck << 2
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(cj-ej) <= 1048575 {
		goto e
	}
	cm = 4
	cn = cl - cm
	if cn != 0 {
		ay = ay + cm
		cl = cn
		goto aL
	}
	goto aB
aC:
	ek = *(*int32)(unsafe.Add(a, uint32(Q)+80))
	az = ek
	cp = co << 2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(cj-el) <= 1048575 {
		goto e
	}
	cq = 4
	cr = cp - cq
	if cr != 0 {
		az = az + cq
		cp = cr
		goto aM
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	en = Fn1535(m, w, v+156)
	a = m.M
	b = m.StepsLeft
	if en == 0 {
		goto aK
	}
	goto aF
ac:
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = 0
	goto a
ad:
	R = ct
	goto ae
af:
	cA = int32(1) << (uint(cz) % 32)
	goto ag
r:
	if uint32(aF) < 2 {
		goto a
	}
	if aF&1 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
aO:
	ey = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cM = 1
	cN = ey - cM
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cN
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	eA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eA != 0 {
		goto aP
	}
	S = 0
aQ:
	if base.B2i32(uint32(S) < 5)|base.B2i32(uint32(int32(uint32(S)>>2)) < uint32(cN)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eB = Fn1135(m, j, int32(uint32(S)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ah:
	ev = *(*int32)(unsafe.Add(a, uint32(cx+cB)))
	if ev == aA {
		aF = aB
		aG = cy
		goto r
	}
	goto ai
ak:
	ew = *(*int32)(unsafe.Add(a, uint32(cB+aE<<2)))
	if ew == aA {
		aF = aD
		aG = cH
		goto r
	}
	goto al
aN:
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cL
	ex = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ex + cL
	goto aO
aP:
	S = cM << (uint(32-ez) % 32)
	goto aQ
am:
	eF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cR)+56)), base.Ui32(cQ)))
	goto an
}
func Fn7276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e3, c, bQ, e4, bR, e5, bS, d, e, e6, X, bT, bU, e7, e8 int32
	var bV, bW, e9, fa, fb, bX, bY, fc, r, L, fd, s, Y, fe, bZ, aR int32
	var b0, ff, b1, b2, fg, b3, aS, b4, fh, b5, b6, aT, Z, b7, aU, fi int32
	var aa, b8, aV, fj, ab, b9, ca, fk, fl, cb, cc, fm, fn, fo, cd, ce int32
	var fp, t, N, fq, u, ac, fr, cf, aW, cg, fs, ch, ci, ft, cj, aX int32
	var ck, fu, cl, cm, aY, ad, cn, aZ, fv, ae, co, a0, fw, af, cp, cq int32
	var fx, fy, cr, cs, fz, fA, fB, ct, cu, fC, v, O, fD, w, ag, fE int32
	var cv, a1, cw, fF, cx, cy, fG, cz, a2, cA, fH, cB, cC, a3, ah, cD int32
	var a4, fI, ai, cE, a5, fJ, aj, cF, cG, fK, fL, cH, cI, fM, fN, fO int32
	var cJ, cK, fP, x, P, fQ, y, ak, fR, cL, a6, cM, fS, cN, cO, fT int32
	var cP, a7, cQ, fU, cR, cS, a8, al, cT, a9, fV, am, cU, ba, fW, an int32
	var cV, cW, fX, fY, cX, cY, fZ, f0, f1, cZ, c0, f2, z, Q, f3, A int32
	var ao, f4, c1, bb, c2, f5, c3, c4, f6, c5, bc, c6, f7, c7, c8, bd int32
	var ap, c9, be, f8, aq, da, bf, f9, ar, db, dc, ga, gb, dd, de, gc int32
	var gd, ge, df, dg, gf, B, R, gg, C, as, gh, dh, bg, di, gi, dj int32
	var dk, gj, dl, bh, dm, gk, dn, do, bi, at, dp, bj, gl, au, dq, bk int32
	var gm, av, dr, ds, gn, gp, dt, du, gq, gr, gs, dv, dw, gt, D, S int32
	var gu, E, aw, gv, dx, bl, dy, gw, dz, dA, gx, dB, bm, dC, gy, dD int32
	var dE, bn, ax, dF, bo, gz, ay, dG, bp, gA, az, dH, dI, gB, gC, dJ int32
	var dK, gD, gE, gF, dL, dM, gG, F, T, gH, G, aA, gI, dN, bq, dO int32
	var gJ, dP, dQ, gK, dR, br, dS, gL, dT, dU, bs, aB, dV, bt, gM, aC int32
	var dW, bu, gN, aD, dX, dY, gO, gP, dZ, d0, gQ, gR, gS, d1, d2, gT int32
	var H, U, gU, I, aE, gV, d3, bv, d4, gW, d5, d6, gX, d7, bw, d8 int32
	var gY, d9, ea, bx, aF, eb, by, gZ, aG, ec, bz, g0, aH, ed, ee, g1 int32
	var g2, ef, eg, g3, g4, g5, eh, ei, g6, J, V, g7, K, aI, g8, ej int32
	var bA, ek, g9, el, em, ha, en, bB, eo, hb, ep, eq, bC, aJ, er, bD int32
	var hc, aK, es, hd, et, he, eu, hf, hg, hh, hi, ev, ew, bE, hj, i int32
	var hk, ex, ey, hl, ez, aL, hm, l, bF, eA, eB, hn, j, eC, o, p int32
	var eD, eE, eF, ho, hp, eG, bG, hq, hr, hs, eH, eI, eJ, eK, ht, eL int32
	var hu, hv, hw, aM, hx, hy, hz, eM, eN, bH, eO, hA, hB, hC, aN, hD int32
	var hE, aO, eP, W, aP, hF, bI, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, f, eQ, hQ, hR, hS, bJ, eR, eS, hT, hU, hV, hW, hX, hY, eT int32
	var hZ, h0, n, eU, h1, h2, h3, h4, h5, bK, eV, h6, h7, h8, bL, h9 int32
	var ia, ib, q, bM, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, aQ int32
	var io, eW, ip, eX, bN, iq, k, eY, ir, is, it, eZ, iu, bO, e0, e1 int32
	var iv, bP, iw, ix, h, iy, iz, iA, iB int32
	var e2 int64
	_, _, _, _ = hk, hB, h0, h9
	g = 0
	e3 = m.G0
	c = e3 - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	bQ = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bQ
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e4
	bR = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e5
	bS = 25518096
	d = c + 40
	e = c + 28
	e6 = m.G0
	X = e6 - 16
	m.G0 = X
	bT = 552
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e7 = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+56)))
	bV = *(*int32)(unsafe.Add(a, uint32(bT+e8)))
	if bV == g {
		goto R
	}
	bY = bV
S:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(bY) | -498216206336
	m.StepsLeft = b - 1
	fc = Fn1018(m, bS)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	m.StepsLeft = b - 1
	r = Fn6707(m, l0, bS, fc, X+8)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto T
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if L&512 == 0 {
		aU = r
		goto z
	}
	if L&2048 != 0 {
		goto U
	}
	fd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if L&64 != 0 {
		goto V
	}
	s = fd
W:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if L&1024 != 0 {
		goto X
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	b3 = (fg + 208) & 255
	if uint32(Y) < 2 {
		Z = b3
		goto e
	}
	aS = s + 2
	b4 = b3
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	b5 = b4*10 + (fh+208)&255
	b6 = aS + 2
	if uint32(b6) < uint32(s+Y<<1) {
		aS = b6
		b4 = b5
		goto Y
	}
	aT = b5
Z:
	if aT < 0 {
		aU = r
		goto z
	}
	Z = aT
e:
	b7 = 1
	aU = Z<<(uint(b7)%32) | b7
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	m.StepsLeft = b - 1
	fi = Fn6838(m, l0, l1, e, d, 0)
	a = m.M
	b = m.StepsLeft
	aa = fi
f:
	m.G0 = X + 16
	if aa == 0 {
		h = g
		goto a
	}
	b8 = 25518308
	aV = 0
	fj = m.G0
	ab = fj - 16
	m.G0 = ab
	b9 = 576
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fk = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	fl = *(*int32)(unsafe.Add(a, uint32(fk+56)))
	cb = *(*int32)(unsafe.Add(a, uint32(b9+fl)))
	if cb == aV {
		goto aa
	}
	ce = cb
ab:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ce) | -498216206336
	m.StepsLeft = b - 1
	fp = Fn1018(m, b8)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 0
	m.StepsLeft = b - 1
	t = Fn6707(m, l0, b8, fp, ab+8)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto ac
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if N&512 == 0 {
		aZ = t
		goto A
	}
	if N&2048 != 0 {
		goto ad
	}
	fq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if N&64 != 0 {
		goto ae
	}
	u = fq
af:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if N&1024 != 0 {
		goto ag
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	cj = (ft + 208) & 255
	if uint32(ac) < 2 {
		ad = cj
		goto g
	}
	aX = u + 2
	ck = cj
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	cl = ck*10 + (fu+208)&255
	cm = aX + 2
	if uint32(cm) < uint32(u+ac<<1) {
		aX = cm
		ck = cl
		goto ah
	}
	aY = cl
ai:
	if aY < 0 {
		aZ = t
		goto A
	}
	ad = aY
g:
	cn = 1
	aZ = ad<<(uint(cn)%32) | cn
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	m.StepsLeft = b - 1
	fv = Fn6838(m, l0, l1, e, d, 0)
	a = m.M
	b = m.StepsLeft
	ae = fv
h:
	m.G0 = ab + 16
	if ae == 0 {
		h = g
		goto a
	}
	co = 25518392
	a0 = 0
	fw = m.G0
	af = fw - 16
	m.G0 = af
	cp = 584
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fx = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	fy = *(*int32)(unsafe.Add(a, uint32(fx+56)))
	cr = *(*int32)(unsafe.Add(a, uint32(cp+fy)))
	if cr == a0 {
		goto aj
	}
	cu = cr
ak:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(cu) | -498216206336
	m.StepsLeft = b - 1
	fC = Fn1018(m, co)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	m.StepsLeft = b - 1
	v = Fn6707(m, l0, co, fC, af+8)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto al
	}
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O&512 == 0 {
		a4 = v
		goto B
	}
	if O&2048 != 0 {
		goto am
	}
	fD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if O&64 != 0 {
		goto an
	}
	w = fD
ao:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if O&1024 != 0 {
		goto ap
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	cz = (fG + 208) & 255
	if uint32(ag) < 2 {
		ah = cz
		goto i
	}
	a2 = w + 2
	cA = cz
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	cB = cA*10 + (fH+208)&255
	cC = a2 + 2
	if uint32(cC) < uint32(w+ag<<1) {
		a2 = cC
		cA = cB
		goto aq
	}
	a3 = cB
ar:
	if a3 < 0 {
		a4 = v
		goto B
	}
	ah = a3
i:
	cD = 1
	a4 = ah<<(uint(cD)%32) | cD
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	m.StepsLeft = b - 1
	fI = Fn6838(m, l0, l1, e, d, 0)
	a = m.M
	b = m.StepsLeft
	ai = fI
j:
	m.G0 = af + 16
	if ai == 0 {
		h = g
		goto a
	}
	cE = 25518652
	a5 = 0
	fJ = m.G0
	aj = fJ - 16
	m.G0 = aj
	cF = 592
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fK = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	fL = *(*int32)(unsafe.Add(a, uint32(fK+56)))
	cH = *(*int32)(unsafe.Add(a, uint32(cF+fL)))
	if cH == a5 {
		goto as
	}
	cK = cH
at:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(cK) | -498216206336
	m.StepsLeft = b - 1
	fP = Fn1018(m, cE)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 0
	m.StepsLeft = b - 1
	x = Fn6707(m, l0, cE, fP, aj+8)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto au
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if P&512 == 0 {
		a9 = x
		goto C
	}
	if P&2048 != 0 {
		goto av
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if P&64 != 0 {
		goto aw
	}
	y = fQ
ax:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if P&1024 != 0 {
		goto ay
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	cP = (fT + 208) & 255
	if uint32(ak) < 2 {
		al = cP
		goto k
	}
	a7 = y + 2
	cQ = cP
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	cR = cQ*10 + (fU+208)&255
	cS = a7 + 2
	if uint32(cS) < uint32(y+ak<<1) {
		a7 = cS
		cQ = cR
		goto az
	}
	a8 = cR
aA:
	if a8 < 0 {
		a9 = x
		goto C
	}
	al = a8
k:
	cT = 1
	a9 = al<<(uint(cT)%32) | cT
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	m.StepsLeft = b - 1
	fV = Fn6838(m, l0, l1, e, d, 0)
	a = m.M
	b = m.StepsLeft
	am = fV
l:
	m.G0 = aj + 16
	if am == 0 {
		h = g
		goto a
	}
	cU = 25518924
	ba = 0
	fW = m.G0
	an = fW - 16
	m.G0 = an
	cV = 600
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fX = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+56)))
	cX = *(*int32)(unsafe.Add(a, uint32(cV+fY)))
	if cX == ba {
		goto aB
	}
	c0 = cX
aC:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(c0) | -498216206336
	m.StepsLeft = b - 1
	f2 = Fn1018(m, cU)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 0
	m.StepsLeft = b - 1
	z = Fn6707(m, l0, cU, f2, an+8)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto aD
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if Q&512 == 0 {
		be = z
		goto D
	}
	if Q&2048 != 0 {
		goto aE
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if Q&64 != 0 {
		goto aF
	}
	A = f3
aG:
	ao = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if Q&1024 != 0 {
		goto aH
	}
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	c5 = (f6 + 208) & 255
	if uint32(ao) < 2 {
		ap = c5
		goto m
	}
	bc = A + 2
	c6 = c5
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	c7 = c6*10 + (f7+208)&255
	c8 = bc + 2
	if uint32(c8) < uint32(A+ao<<1) {
		bc = c8
		c6 = c7
		goto aI
	}
	bd = c7
aJ:
	if bd < 0 {
		be = z
		goto D
	}
	ap = bd
m:
	c9 = 1
	be = ap<<(uint(c9)%32) | c9
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	m.StepsLeft = b - 1
	f8 = Fn6838(m, l0, l1, e, d, 0)
	a = m.M
	b = m.StepsLeft
	aq = f8
n:
	m.G0 = an + 16
	if aq == 0 {
		h = g
		goto a
	}
	da = 8456123
	bf = 0
	f9 = m.G0
	ar = f9 - 16
	m.G0 = ar
	db = 184
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ga = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+56)))
	dd = *(*int32)(unsafe.Add(a, uint32(db+gb)))
	if dd == bf {
		goto aK
	}
	dg = dd
aL:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(dg) | -498216206336
	m.StepsLeft = b - 1
	gf = Fn1018(m, da)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 0
	m.StepsLeft = b - 1
	B = Fn6707(m, l0, da, gf, ar+8)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto aM
	}
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if R&512 == 0 {
		bj = B
		goto E
	}
	if R&2048 != 0 {
		goto aN
	}
	gg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if R&64 != 0 {
		goto aO
	}
	C = gg
aP:
	as = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if R&1024 != 0 {
		goto aQ
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	dl = (gj + 208) & 255
	if uint32(as) < 2 {
		at = dl
		goto o
	}
	bh = C + 2
	dm = dl
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	dn = dm*10 + (gk+208)&255
	do = bh + 2
	if uint32(do) < uint32(C+as<<1) {
		bh = do
		dm = dn
		goto aR
	}
	bi = dn
aS:
	if bi < 0 {
		bj = B
		goto E
	}
	at = bi
o:
	dp = 1
	bj = at<<(uint(dp)%32) | dp
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	m.StepsLeft = b - 1
	gl = Fn6838(m, l0, l1, e, d, 0)
	a = m.M
	b = m.StepsLeft
	au = gl
p:
	m.G0 = ar + 16
	if au == 0 {
		h = g
		goto a
	}
	dq = 8455980
	bk = 0
	gm = m.G0
	av = gm - 16
	m.G0 = av
	dr = 192
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gn = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+56)))
	dt = *(*int32)(unsafe.Add(a, uint32(dr+gp)))
	if dt == bk {
		goto aT
	}
	dw = dt
aU:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(dw) | -498216206336
	m.StepsLeft = b - 1
	gt = Fn1018(m, dq)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 0
	m.StepsLeft = b - 1
	D = Fn6707(m, l0, dq, gt, av+8)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto aV
	}
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if S&512 == 0 {
		bo = D
		goto F
	}
	if S&2048 != 0 {
		goto aW
	}
	gu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if S&64 != 0 {
		goto aX
	}
	E = gu
aY:
	aw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if S&1024 != 0 {
		goto aZ
	}
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	dB = (gx + 208) & 255
	if uint32(aw) < 2 {
		ax = dB
		goto q
	}
	bm = E + 2
	dC = dB
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	dD = dC*10 + (gy+208)&255
	dE = bm + 2
	if uint32(dE) < uint32(E+aw<<1) {
		bm = dE
		dC = dD
		goto a0
	}
	bn = dD
a1:
	if bn < 0 {
		bo = D
		goto F
	}
	ax = bn
q:
	dF = 1
	bo = ax<<(uint(dF)%32) | dF
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	m.StepsLeft = b - 1
	gz = Fn6838(m, l0, l1, e, d, 0)
	a = m.M
	b = m.StepsLeft
	ay = gz
r:
	m.G0 = av + 16
	if ay == 0 {
		h = g
		goto a
	}
	dG = 8456110
	bp = 0
	gA = m.G0
	az = gA - 16
	m.G0 = az
	dH = 200
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gB = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+56)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dH+gC)))
	if dJ == bp {
		goto a2
	}
	dM = dJ
a3:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(dM) | -498216206336
	m.StepsLeft = b - 1
	gG = Fn1018(m, dG)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 0
	m.StepsLeft = b - 1
	F = Fn6707(m, l0, dG, gG, az+8)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto a4
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if T&512 == 0 {
		bt = F
		goto G
	}
	if T&2048 != 0 {
		goto a5
	}
	gH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if T&64 != 0 {
		goto a6
	}
	G = gH
a7:
	aA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if T&1024 != 0 {
		goto a8
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	dR = (gK + 208) & 255
	if uint32(aA) < 2 {
		aB = dR
		goto s
	}
	br = G + 2
	dS = dR
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	dT = dS*10 + (gL+208)&255
	dU = br + 2
	if uint32(dU) < uint32(G+aA<<1) {
		br = dU
		dS = dT
		goto a9
	}
	bs = dT
ba:
	if bs < 0 {
		bt = F
		goto G
	}
	aB = bs
s:
	dV = 1
	bt = aB<<(uint(dV)%32) | dV
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	m.StepsLeft = b - 1
	gM = Fn6838(m, l0, l1, e, d, 0)
	a = m.M
	b = m.StepsLeft
	aC = gM
t:
	m.G0 = az + 16
	if aC == 0 {
		h = g
		goto a
	}
	dW = 25519164
	bu = 0
	gN = m.G0
	aD = gN - 16
	m.G0 = aD
	dX = 608
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gO = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	gP = *(*int32)(unsafe.Add(a, uint32(gO+56)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dX+gP)))
	if dZ == bu {
		goto bb
	}
	d2 = dZ
bc:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(d2) | -498216206336
	m.StepsLeft = b - 1
	gT = Fn1018(m, dW)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 0
	m.StepsLeft = b - 1
	H = Fn6707(m, l0, dW, gT, aD+8)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto bd
	}
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if U&512 == 0 {
		by = H
		goto H
	}
	if U&2048 != 0 {
		goto be
	}
	gU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if U&64 != 0 {
		goto bf
	}
	I = gU
bg:
	aE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if U&1024 != 0 {
		goto bh
	}
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	d7 = (gX + 208) & 255
	if uint32(aE) < 2 {
		aF = d7
		goto u
	}
	bw = I + 2
	d8 = d7
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	d9 = d8*10 + (gY+208)&255
	ea = bw + 2
	if uint32(ea) < uint32(I+aE<<1) {
		bw = ea
		d8 = d9
		goto bi
	}
	bx = d9
bj:
	if bx < 0 {
		by = H
		goto H
	}
	aF = bx
u:
	eb = 1
	by = aF<<(uint(eb)%32) | eb
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	m.StepsLeft = b - 1
	gZ = Fn6838(m, l0, l1, e, d, 0)
	a = m.M
	b = m.StepsLeft
	aG = gZ
v:
	m.G0 = aD + 16
	if aG == 0 {
		h = g
		goto a
	}
	ec = 25519340
	bz = 0
	g0 = m.G0
	aH = g0 - 16
	m.G0 = aH
	ed = 632
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g1 = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1+56)))
	ef = *(*int32)(unsafe.Add(a, uint32(ed+g2)))
	if ef == bz {
		goto bk
	}
	ei = ef
bl:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(ei) | -498216206336
	m.StepsLeft = b - 1
	g6 = Fn1018(m, ec)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 0
	m.StepsLeft = b - 1
	J = Fn6707(m, l0, ec, g6, aH+8)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto bm
	}
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if V&512 == 0 {
		bD = J
		goto I
	}
	if V&2048 != 0 {
		goto bn
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if V&64 != 0 {
		goto bo
	}
	K = g7
bp:
	aI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if V&1024 != 0 {
		goto bq
	}
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	en = (ha + 208) & 255
	if uint32(aI) < 2 {
		aJ = en
		goto w
	}
	bB = K + 2
	eo = en
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	ep = eo*10 + (hb+208)&255
	eq = bB + 2
	if uint32(eq) < uint32(K+aI<<1) {
		bB = eq
		eo = ep
		goto br
	}
	bC = ep
bs:
	if bC < 0 {
		bD = J
		goto I
	}
	aJ = bC
w:
	er = 1
	bD = aJ<<(uint(er)%32) | er
I:
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	m.StepsLeft = b - 1
	hc = Fn6838(m, l0, l1, e, d, 0)
	a = m.M
	b = m.StepsLeft
	aK = hc
x:
	m.G0 = aH + 16
	if aK == 0 {
		h = g
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hd = *(*int32)(unsafe.Add(a, uint32(es)+72))
	et = *(*int32)(unsafe.Add(a, uint32(hd+56)))
	he = *(*int32)(unsafe.Add(a, uint32(et)+608))
	if he != 0 {
		goto bt
	}
	eu = es + 72
	m.StepsLeft = b - 1
	hf = Fn6632(m, l0, eu, 76, 1)
	a = m.M
	b = m.StepsLeft
	if hf == 0 {
		goto bu
	}
	hh = *(*int32)(unsafe.Add(a, uint32(eu)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh+56)))
	ev = hi
bv:
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+612))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ew
	bE = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bE
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hj
	if ew != 0 {
		goto bw
	}
bx:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bP = g
J:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	h = bP
a:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB
	m.G0 = c + 80
	m.StepsLeft = b
	return h
R:
	bW = bU + 72
	m.StepsLeft = b - 1
	e9 = Fn6632(m, l0, bW, 69, 1)
	a = m.M
	b = m.StepsLeft
	if e9 == 0 {
		aa = g
		goto f
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bW)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+56)))
	bX = *(*int32)(unsafe.Add(a, uint32(bT+fb)))
	if bX == 0 {
		aa = g
		goto f
	}
	bY = bX
	goto S
T:
	aa = 0
	goto f
U:
	Z = int32(uint32(L) >> 16)
	goto e
V:
	s = r + 8
	goto W
X:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bZ = (fe - 48) & 255
	if uint32(Y) < 2 {
		Z = bZ
		goto e
	}
	aR = s + 1
	b0 = bZ
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	b1 = b0*10 + (ff-48)&255
	b2 = aR + 1
	if uint32(b2) < uint32(s+Y) {
		aR = b2
		b0 = b1
		goto by
	}
	aT = b1
	goto Z
aa:
	cc = ca + 72
	m.StepsLeft = b - 1
	fm = Fn6632(m, l0, cc, 72, 1)
	a = m.M
	b = m.StepsLeft
	if fm == 0 {
		ae = aV
		goto h
	}
	fn = *(*int32)(unsafe.Add(a, uint32(cc)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn+56)))
	cd = *(*int32)(unsafe.Add(a, uint32(b9+fo)))
	if cd == 0 {
		ae = aV
		goto h
	}
	ce = cd
	goto ab
ac:
	ae = 0
	goto h
ad:
	ad = int32(uint32(N) >> 16)
	goto g
ae:
	u = t + 8
	goto af
ag:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cf = (fr - 48) & 255
	if uint32(ac) < 2 {
		ad = cf
		goto g
	}
	aW = u + 1
	cg = cf
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ch = cg*10 + (fs-48)&255
	ci = aW + 1
	if uint32(ci) < uint32(u+ac) {
		aW = ci
		cg = ch
		goto bz
	}
	aY = ch
	goto ai
aj:
	cs = cq + 72
	m.StepsLeft = b - 1
	fz = Fn6632(m, l0, cs, 73, 1)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		ai = a0
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cs)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA+56)))
	ct = *(*int32)(unsafe.Add(a, uint32(cp+fB)))
	if ct == 0 {
		ai = a0
		goto j
	}
	cu = ct
	goto ak
al:
	ai = 0
	goto j
am:
	ah = int32(uint32(O) >> 16)
	goto i
an:
	w = v + 8
	goto ao
ap:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cv = (fE - 48) & 255
	if uint32(ag) < 2 {
		ah = cv
		goto i
	}
	a1 = w + 1
	cw = cv
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cx = cw*10 + (fF-48)&255
	cy = a1 + 1
	if uint32(cy) < uint32(w+ag) {
		a1 = cy
		cw = cx
		goto bA
	}
	a3 = cx
	goto ar
as:
	cI = cG + 72
	m.StepsLeft = b - 1
	fM = Fn6632(m, l0, cI, 74, 1)
	a = m.M
	b = m.StepsLeft
	if fM == 0 {
		am = a5
		goto l
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cI)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+56)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cF+fO)))
	if cJ == 0 {
		am = a5
		goto l
	}
	cK = cJ
	goto at
au:
	am = 0
	goto l
av:
	al = int32(uint32(P) >> 16)
	goto k
aw:
	y = x + 8
	goto ax
ay:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cL = (fR - 48) & 255
	if uint32(ak) < 2 {
		al = cL
		goto k
	}
	a6 = y + 1
	cM = cL
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	cN = cM*10 + (fS-48)&255
	cO = a6 + 1
	if uint32(cO) < uint32(y+ak) {
		a6 = cO
		cM = cN
		goto bB
	}
	a8 = cN
	goto aA
aB:
	cY = cW + 72
	m.StepsLeft = b - 1
	fZ = Fn6632(m, l0, cY, 75, 1)
	a = m.M
	b = m.StepsLeft
	if fZ == 0 {
		aq = ba
		goto n
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cY)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+56)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cV+f1)))
	if cZ == 0 {
		aq = ba
		goto n
	}
	c0 = cZ
	goto aC
aD:
	aq = 0
	goto n
aE:
	ap = int32(uint32(Q) >> 16)
	goto m
aF:
	A = z + 8
	goto aG
aH:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	c1 = (f4 - 48) & 255
	if uint32(ao) < 2 {
		ap = c1
		goto m
	}
	bb = A + 1
	c2 = c1
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	c3 = c2*10 + (f5-48)&255
	c4 = bb + 1
	if uint32(c4) < uint32(A+ao) {
		bb = c4
		c2 = c3
		goto bC
	}
	bd = c3
	goto aJ
aK:
	de = dc + 72
	m.StepsLeft = b - 1
	gc = Fn6632(m, l0, de, 23, 1)
	a = m.M
	b = m.StepsLeft
	if gc == 0 {
		au = bf
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(de)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd+56)))
	df = *(*int32)(unsafe.Add(a, uint32(db+ge)))
	if df == 0 {
		au = bf
		goto p
	}
	dg = df
	goto aL
aM:
	au = 0
	goto p
aN:
	at = int32(uint32(R) >> 16)
	goto o
aO:
	C = B + 8
	goto aP
aQ:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	dh = (gh - 48) & 255
	if uint32(as) < 2 {
		at = dh
		goto o
	}
	bg = C + 1
	di = dh
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	dj = di*10 + (gi-48)&255
	dk = bg + 1
	if uint32(dk) < uint32(C+as) {
		bg = dk
		di = dj
		goto bD
	}
	bi = dj
	goto aS
aT:
	du = ds + 72
	m.StepsLeft = b - 1
	gq = Fn6632(m, l0, du, 24, 1)
	a = m.M
	b = m.StepsLeft
	if gq == 0 {
		ay = bk
		goto r
	}
	gr = *(*int32)(unsafe.Add(a, uint32(du)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+56)))
	dv = *(*int32)(unsafe.Add(a, uint32(dr+gs)))
	if dv == 0 {
		ay = bk
		goto r
	}
	dw = dv
	goto aU
aV:
	ay = 0
	goto r
aW:
	ax = int32(uint32(S) >> 16)
	goto q
aX:
	E = D + 8
	goto aY
aZ:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dx = (gv - 48) & 255
	if uint32(aw) < 2 {
		ax = dx
		goto q
	}
	bl = E + 1
	dy = dx
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	dz = dy*10 + (gw-48)&255
	dA = bl + 1
	if uint32(dA) < uint32(E+aw) {
		bl = dA
		dy = dz
		goto bE
	}
	bn = dz
	goto a1
a2:
	dK = dI + 72
	m.StepsLeft = b - 1
	gD = Fn6632(m, l0, dK, 25, 1)
	a = m.M
	b = m.StepsLeft
	if gD == 0 {
		aC = bp
		goto t
	}
	gE = *(*int32)(unsafe.Add(a, uint32(dK)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+56)))
	dL = *(*int32)(unsafe.Add(a, uint32(dH+gF)))
	if dL == 0 {
		aC = bp
		goto t
	}
	dM = dL
	goto a3
a4:
	aC = 0
	goto t
a5:
	aB = int32(uint32(T) >> 16)
	goto s
a6:
	G = F + 8
	goto a7
a8:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	dN = (gI - 48) & 255
	if uint32(aA) < 2 {
		aB = dN
		goto s
	}
	bq = G + 1
	dO = dN
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	dP = dO*10 + (gJ-48)&255
	dQ = bq + 1
	if uint32(dQ) < uint32(G+aA) {
		bq = dQ
		dO = dP
		goto bF
	}
	bs = dP
	goto ba
bb:
	d0 = dY + 72
	m.StepsLeft = b - 1
	gQ = Fn6632(m, l0, d0, 76, 1)
	a = m.M
	b = m.StepsLeft
	if gQ == 0 {
		aG = bu
		goto v
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d0)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+56)))
	d1 = *(*int32)(unsafe.Add(a, uint32(dX+gS)))
	if d1 == 0 {
		aG = bu
		goto v
	}
	d2 = d1
	goto bc
bd:
	aG = 0
	goto v
be:
	aF = int32(uint32(U) >> 16)
	goto u
bf:
	I = H + 8
	goto bg
bh:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	d3 = (gV - 48) & 255
	if uint32(aE) < 2 {
		aF = d3
		goto u
	}
	bv = I + 1
	d4 = d3
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	d5 = d4*10 + (gW-48)&255
	d6 = bv + 1
	if uint32(d6) < uint32(I+aE) {
		bv = d6
		d4 = d5
		goto bG
	}
	bx = d5
	goto bj
bk:
	eg = ee + 72
	m.StepsLeft = b - 1
	g3 = Fn6632(m, l0, eg, 79, 1)
	a = m.M
	b = m.StepsLeft
	if g3 == 0 {
		aK = bz
		goto x
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(eg)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+56)))
	eh = *(*int32)(unsafe.Add(a, uint32(ed+g5)))
	if eh == 0 {
		aK = bz
		goto x
	}
	ei = eh
	goto bl
bm:
	aK = 0
	goto x
bn:
	aJ = int32(uint32(V) >> 16)
	goto w
bo:
	K = J + 8
	goto bp
bq:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ej = (g8 - 48) & 255
	if uint32(aI) < 2 {
		aJ = ej
		goto w
	}
	bA = K + 1
	ek = ej
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	el = ek*10 + (g9-48)&255
	em = bA + 1
	if uint32(em) < uint32(K+aI) {
		bA = em
		ek = el
		goto bH
	}
	bC = el
	goto bs
bw:
	i = *(*int32)(unsafe.Add(a, _consts[55]))
	if i != 0 {
		goto bI
	}
bJ:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ex
	ey = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ey)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	hl = 25520368
	ez = 16
	aL = c + 48
	hm = m.G0
	l = hm - ez
	m.G0 = l
	bF = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if eA == ey {
		goto bK
	}
	j = eA
bL:
	switch j {
	case 0, 9, 10, 11:
		goto bM
	case 1:
		goto bN
	case 2, 3, 4:
		o = 0
		p = j
		goto b
	case 5, 6, 7:
		goto bO
	default:
	case 13, 14, 15:
		goto bP
	case 17, 18, 19:
		goto bQ
	case 21, 22, 23:
		goto bR
	case 25, 26, 27:
		eC = j
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	ev = et
	goto bv
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hg
	goto bx
bI:
	hk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(int32(1))))
	goto bJ
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bH
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eO
	if bH == 0 {
		goto bT
	}
	hA = 0
	hB = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(int32(1))))
	hC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(hC+16))) = base.I64_extend_i32_u(i)
	aN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+68))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	if aN == hA {
		goto bU
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	eP = aO + 16
	e2 = *(*int64)(unsafe.Add(a, uint32(eP)))
	if uint64(e2) < 18446743571198377984 {
		goto d
	}
	W = base.I32_wrap_i64(e2)
	aP = W & -1048576
	hF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if hF != 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	hG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bI)+8))))
	if hG == 0 {
		goto d
	}
	hH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP+int32(uint32(W)>>6)&16380-192)))))
	if int32(uint32(hH)>>(uint(int32(uint32(W)>>3))%32))&1 != 0 {
		goto d
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+16)))
	if hI == 1 {
		goto bV
	}
bW:
	hN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(W&-4096)+4)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, hN, W, hP)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(eP))) = base.I64_extend_i32_u(aN) | -498216206336
	f = *(*int32)(unsafe.Add(a, uint32(aN&-1048576)))
	if f == 0 {
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if eQ != aO {
		goto bX
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+192))
	switch hQ {
	case 0:
		goto bY
	case 1:
		goto bZ
	default:
	}
bX:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if hT != 1 {
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aO&-1048576)))
	if hU != 0 {
		goto c
	}
	if eQ != 0 {
		goto b0
	}
b1:
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = aO
	hW = *(*int32)(unsafe.Add(a, uint32(f)+172))
	hX = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(hW) < uint32(hX) {
		goto c
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if hY == 0 {
		goto b2
	}
b3:
	n = *(*int32)(unsafe.Add(a, uint32(f)+256))
	eU = *(*int32)(unsafe.Add(a, uint32(n)+144))
	h1 = *(*int32)(unsafe.Add(a, uint32(eU)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+968))
	if h2 == 3 {
		goto c
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(n)+204))
	if h3 != 99 {
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bK = h5 - 1
	eV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(eV) <= uint32(bK) {
		goto b4
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6+bK<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(n))) = h7 - -1048576
	h8 = *(*int32)(unsafe.Add(a, uint32(eU)))
	bL = *(*int32)(unsafe.Add(a, uint32(h8)+68))
	h9 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bL)+1260)), base.Ui32(int32(1))))
	ia = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bL)+1276)), uint32(ia))
	m.StepsLeft = b - 1
	Fn7353(m, bL)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bR
	id = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[35])))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+964))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ih
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bQ
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(aN) | -498216206336
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ii
	m.StepsLeft = b - 1
	ij = Fn6838(m, l0, l1, c+76, c+56, 3)
	a = m.M
	b = m.StepsLeft
	ik = *(*int32)(unsafe.Add(a, uint32(c)+48))
	il = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ik))) = il
	im = *(*int32)(unsafe.Add(a, uint32(c)+68))
	in = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(im))) = in
	aQ = ij
L:
	if i == 0 {
		bP = aQ
		goto J
	}
	io = 0
	eW = 1
	ip = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(eW)))
	if ip == eW {
		goto b5
	}
b6:
	bP = aQ
	goto J
b:
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[56]))
	if eE == eD {
		bG = eD
		goto M
	}
	eF = 0
	ho = *(*int32)(unsafe.Add(a, uint32(eE)+24))
	if ho == eF {
		bG = eF
		goto M
	}
	hp = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if hp&128 != 0 {
		goto b7
	}
	eG = 1
b8:
	bG = eG
M:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hr = *(*int32)(unsafe.Add(a, uint32(c+ez)))
	hs = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.StepsLeft = b - 1
	eH = Fn5881(m, l0, hl, hq, hr, o, hs)
	a = m.M
	b = m.StepsLeft
	eI = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = eH
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = eJ
	if eH != 0 {
		goto b9
	}
	eM = eJ
	eN = eI
	bH = ex
ca:
	*(*int32)(unsafe.Add(a, uint32(eN))) = eM
	m.G0 = l + 16
	goto bS
bO:
	o = 2
	p = j
	goto b
K:
	o = 16
	p = eC
	goto b
bK:
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if 16 < uint32(eB) {
		eC = 25
		goto K
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[46]))))
	j = hn
	goto bL
bR:
	o = 12
	p = j
	goto b
bQ:
	o = 8
	p = j
	goto b
bN:
	o = 7
	p = j
	goto b
bP:
	o = 6
	p = j
	goto b
bM:
	o = 4
	p = j
	goto b
b7:
	eG = 2
	goto b8
b9:
	eK = 1
	ht = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ht != 0 {
		aM = eK
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, _consts[56]))
	if eL == 0 {
		goto N
	}
	hu = *(*int32)(unsafe.Add(a, uint32(eL)+24))
	if hu == 0 {
		goto N
	}
	hv = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if hv&16 == 0 {
		aM = eK
		goto y
	}
N:
	if bF == 0 {
		goto cb
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aM = hw & 1
y:
	m.StepsLeft = b - 1
	hx = Fn1633(m, l0, (p+bG)&255, aM, l+12, bF)
	a = m.M
	b = m.StepsLeft
	hy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eM = hz
	eN = hy
	bH = hx
	goto ca
cb:
	aM = 0
	goto y
bT:
	*(*int32)(unsafe.Add(a, uint32(bE))) = eO
	aQ = 0
	goto L
bU:
	aQ = 0
	goto L
bV:
	hJ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+68))
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL+172)))
	if hK != hM {
		goto d
	}
	goto bW
O:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	eR = 1
	if uint32(bJ) <= uint32(eR) {
		goto cc
	}
	eS = bJ
cd:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = eS
	goto c
bY:
	hS = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bJ = hS
	goto O
bZ:
	hR = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bJ = hR + 1
	goto O
cc:
	eS = eR
	goto cd
ce:
	ib = m.G0
	q = ib - 1056
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 8579281
	bM = q + 32
	m.StepsLeft = b - 1
	Fn3720(m, bM, 8452071, q+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	ic = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	Fn973(m, ic, 8631474, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = bM
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	m.StepsLeft = b - 1
	hV = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if hV == 0 {
		goto ce
	}
	goto b1
b2:
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(eT)
	hZ = *(*int32)(unsafe.Add(a, uint32(f)+252))
	h0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hZ)+2284)), base.Ui32(eT)))
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn10874(m, bK, eV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eX != i+20 {
		goto cf
	}
cg:
	bN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bN == 0 {
		goto P
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bN)))
	k = bN - iq
	eY = 1
	ir = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(eY)))
	if ir != eY {
		goto P
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if is == 1 {
		goto ch
	}
ci:
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eZ != 0 {
		goto cj
	}
ck:
	iu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iu != 0 {
		goto cl
	}
Q:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
P:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto b6
cf:
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
	goto cg
ch:
	it = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(it)
	m.StepsLeft = b - 1
	Fn3820(m, k)
	a = m.M
	b = m.StepsLeft
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn1062(m, eZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto ck
cl:
	bO = k + 16
	e0 = io
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, bO)
	a = m.M
	b = m.StepsLeft
	e1 = e0 + 1
	iv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(e1) < uint32(iv) {
		bO = bO + 312
		e0 = e1
		goto cm
	}
	goto Q
	goto Q
}
func Fn7312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var f uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bE, e, bF, n, Z, d, aa, bG, ab, u, bH, dB, bI, bJ, v int32
	var dC, bK, bL, bM, bN, ac, ad, ae, af, ag, dD, ah, w, dE, ai, aj int32
	var j, bO, dF, g, bP, bQ, ak, al, bR, bS, am, an, ao, ap, aq, x int32
	var bT, bU, ar, as, bV, r, dG, bW, dH, dI, bX, bY, bZ, dJ, dK, b0 int32
	var y, z, dL, dM, b1, dN, A, b2, at, B, b3, dO, b4, b5, C, dP int32
	var b6, b7, b8, b9, au, av, aw, ax, ay, dQ, az, D, dR, aA, aB, k int32
	var E, o, dS, h, ca, cb, aC, aD, cc, cd, aE, aF, aG, aH, aI, F int32
	var ce, cf, aJ, aK, cg, s, dT, ch, dU, dV, ci, dW, cj, ck, aL, G int32
	var cl, dX, cm, cn, H, dY, co, cp, cq, cr, aM, aN, aO, aP, aQ, dZ int32
	var aR, I, d0, aS, aT, d1, d2, cs, aU, J, ct, d3, cu, cv, K, d4 int32
	var cw, cx, cy, cz, aV, aW, aX, aY, aZ, d5, a0, L, d6, a1, a2, cA int32
	var a3, N, cB, d7, cC, cD, O, d8, cE, cF, cG, cH, a4, a5, a6, a7 int32
	var a8, d9, a9, P, ea, ba, bb, cI, cJ, cK, eb, cL, ec, ed, cM, Q int32
	var p, ee, cN, ef, cO, eg, bc, R, cP, eh, cQ, cR, S, ei, cS, cT int32
	var cU, cV, bd, be, bf, bg, bh, ej, bi, T, ek, bj, bk, el, cW, em int32
	var en, cX, bl, U, cY, eo, cZ, c0, V, ep, c1, c2, c3, c4, bm, bn int32
	var bo, bp, bq, eq, br, W, er, bs, X, es, et, c5, l, c6, eu, i int32
	var c7, c8, bt, bu, c9, da, bv, bw, bx, by, bz, Y, db, dc, bA, bB int32
	var dd, t, ev, de, ew, ex, ey, df, ez, dg, eA, dh, eB, di, dj, eC int32
	var dk, eD, dl, eE, dm, eF, dn, eG, do, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, dp, eR, dq, eS, q, dr, eT, ds, eU, eV, dt, eW, eX int32
	var du, eY, eZ, e0, e1, bC, e2, e3, dv, e4, dw, e5, dx, e6, e7, dy int32
	var e8, e9, dz, fa, fb, fc, fd, bD, fe, ff, dA, fg int32
	_, _, _, _, _, _, _, _, _, _, _ = dE, dR, d0, d6, ea, ek, er, e2, e4, fe, fg
	c = l0 + 40
	m.StepsLeft = b - 1
	bE = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto N
	}
	cK = bE
O:
	eb = m.G1
	*(*int32)(unsafe.Add(a, uint32(eb+40))) = cK
a:
	ds = 8530256
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU+40)))
	m.StepsLeft = b - 1
	dt = Fn927(m, eV)
	a = m.M
	b = m.StepsLeft
	eW = *(*int32)(unsafe.Add(a, _consts[60]))
	if eW < 0 {
		goto P
	}
	m.StepsLeft = b - 1
	eX = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	du = eX
Q:
	eY = *(*int32)(unsafe.Add(a, _consts[61]))
	eZ = *(*int32)(unsafe.Add(a, _consts[62]))
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if e0 == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	e1 = Fn1018(m, ds)
	a = m.M
	b = m.StepsLeft
	bC = 25925896
	m.StepsLeft = b - 1
	e2 = Fn985(m, ds, e1, 1, bC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bC)
	a = m.M
	b = m.StepsLeft
R:
	m.StepsLeft = b - 1
	e3 = Fn1018(m, dt)
	a = m.M
	b = m.StepsLeft
	dv = 25925896
	m.StepsLeft = b - 1
	e4 = Fn985(m, dt, e3, 1, dv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[62])) = eZ
	*(*int32)(unsafe.Add(a, _consts[61])) = eY
	if base.B2i32(du == 0) == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dx = 8530192
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+40)))
	m.StepsLeft = b - 1
	dy = Fn927(m, e7)
	a = m.M
	b = m.StepsLeft
	e8 = *(*int32)(unsafe.Add(a, _consts[60]))
	if e8 < 0 {
		goto U
	}
	m.StepsLeft = b - 1
	e9 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dz = e9
V:
	fa = *(*int32)(unsafe.Add(a, _consts[61]))
	fb = *(*int32)(unsafe.Add(a, _consts[62]))
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if fc == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	fd = Fn1018(m, dx)
	a = m.M
	b = m.StepsLeft
	bD = 25925896
	m.StepsLeft = b - 1
	fe = Fn985(m, dx, fd, 1, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bD)
	a = m.M
	b = m.StepsLeft
W:
	m.StepsLeft = b - 1
	ff = Fn1018(m, dy)
	a = m.M
	b = m.StepsLeft
	dA = 25925896
	m.StepsLeft = b - 1
	fg = Fn985(m, dy, ff, 1, dA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[62])) = fb
	*(*int32)(unsafe.Add(a, _consts[61])) = fa
	if base.B2i32(dz == 0) == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
w:
	e5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e5+40))) = dw
	goto c
x:
	eT = m.G1
	*(*int32)(unsafe.Add(a, uint32(eT+40))) = dr
	goto c
b:
	m.StepsLeft = b
	return q & 1
y:
	q = 0
	goto b
h:
	m.StepsLeft = b - 1
	Fn5423(m, l0)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+332)) = 4294967296
	m.StepsLeft = b - 1
	dp = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if dp != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	m.StepsLeft = b - 1
	dq = Fn1046(m, c)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		goto aa
	}
	goto h
ab:
	eQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(eQ+40))) = X
	goto c
ac:
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(eP+40))) = cX
	goto a
ad:
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(eO+40))) = bk
	goto c
ae:
	eN = m.G1
	*(*int32)(unsafe.Add(a, uint32(eN+40))) = cN
	goto a
af:
	eM = m.G1
	*(*int32)(unsafe.Add(a, uint32(eM+40))) = cA
	goto a
ag:
	eL = m.G1
	*(*int32)(unsafe.Add(a, uint32(eL+40))) = cs
	goto a
ah:
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(eK+40))) = ck
	goto a
ai:
	eJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(eJ+40))) = b2
	goto a
aj:
	eI = m.G1
	*(*int32)(unsafe.Add(a, uint32(eI+40))) = aj
	goto c
ak:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8601754
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598459
	base.Wasm_trap_unreachable()
	for {
	}
am:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(eu) < uint32(c6+d) {
		goto an
	}
	de = c6
ao:
	if d != 0 {
		goto ap
	}
aq:
	ex = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ex + d
	q = 1
	goto b
ar:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ec = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Q = ec + ed - cM
	if uint32(Q) < uint32(d) {
		goto as
	}
	p = d
at:
	if p != 0 {
		goto au
	}
av:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ee + p
	m.StepsLeft = b - 1
	cN = Fn1044(m, e)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		goto ae
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = ef
	cO = 1
	m.StepsLeft = b - 1
	eg = Fn11036(m, l0+192, cO, cO)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		goto d
	}
	bc = 0
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	cP = R & 128
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cQ = R & 15
	if cQ == bc {
		be = bc
		bf = bc
		goto i
	}
	cR = m.G1
	S = cR + 52
	ei = *(*int32)(unsafe.Add(a, uint32(S)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ei != cS&1073741823 {
		bj = 63
		goto j
	}
	if R&3 != 1 {
		goto A
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cT == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cT - 1
	bk = 0
aw:
	if bk != 0 {
		goto ad
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	em = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	if el != em+en {
		q = 1
		goto b
	}
	m.StepsLeft = b - 1
	cX = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 2
	bl = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	cY = U & 128
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cZ = U & 15
	if cZ == bl {
		bn = bl
		bo = bl
		goto k
	}
	c0 = m.G1
	V = c0 + 52
	ep = *(*int32)(unsafe.Add(a, uint32(V)+20))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ep != c1&1073741823 {
		bs = 63
		goto l
	}
	if U&3 != 1 {
		goto B
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if c2 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c2 - 1
	X = 0
ax:
	if X != 0 {
		goto ab
	}
	es = base.B2i32(uint32(d) <= uint32(Q))
	if uint32(d) <= uint32(Q) {
		goto ay
	}
	m.StepsLeft = b - 1
	et = Fn7312(m, l0, n+p, d-p)
	a = m.M
	b = m.StepsLeft
	c5 = et
az:
	q = c5 | es
	goto b
N:
	e = l0 + 164
	bF = l0 + 148
	Z = l1
	aa = l2
	n = Z
	d = aa
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ab = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = u & 128
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = u & 15
	if bI == ab {
		ad = ab
		ae = ab
		goto m
	}
	bJ = m.G1
	v = bJ + 52
	dC = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dC != bK&1073741823 {
		ai = 63
		goto n
	}
	if u&3 != 1 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bL == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bL - 1
	aj = 0
aB:
	if aj != 0 {
		goto aj
	}
	if bG != 0 {
		goto aC
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(dF) < uint32(bO+d) {
		goto aD
	}
	bW = bO
aE:
	if d != 0 {
		goto aF
	}
aG:
	dI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dI + d
	bX = 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	m.StepsLeft = b - 1
	dK = Fn7411(m, bZ, bZ+dJ, bF)
	a = m.M
	b = m.StepsLeft
	if dK == 0 {
		q = bX
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	y = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	dL = base.B2i32(y == z)
	if dL == 0 {
		goto aH
	}
	b1 = y
aI:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	A = dN - b1
	if 1073741825 <= uint32(A) {
		goto aJ
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	E = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(E) < uint32(A) {
		goto aK
	}
	ci = A
aL:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ci
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	cj = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cj
	m.StepsLeft = b - 1
	ck = Fn1044(m, e)
	a = m.M
	b = m.StepsLeft
	if ck != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = cj
	aL = 0
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = G & 128
	dX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cm = G & 15
	if cm == aL {
		aN = aL
		aO = aL
		goto o
	}
	cn = m.G1
	H = cn + 52
	dY = *(*int32)(unsafe.Add(a, uint32(H)+20))
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dY != co&1073741823 {
		aS = 63
		goto p
	}
	if G&3 != 1 {
		goto D
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cp == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cp - 1
	aT = 0
aM:
	if aT != 0 {
		dw = aT
		goto w
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	d2 = Fn6659(m, d1, l0)
	a = m.M
	b = m.StepsLeft
	if d2 == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	cA = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if cA != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
	a3 = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = N & 128
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cC = N & 15
	if cC == a3 {
		a5 = a3
		a6 = a3
		goto q
	}
	cD = m.G1
	O = cD + 52
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d8 != cE&1073741823 {
		ba = 63
		goto r
	}
	if N&3 != 1 {
		goto E
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cF == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cF - 1
	bb = 0
aO:
	if bb != 0 {
		dw = bb
		goto w
	}
	if y == z {
		q = bX
		goto b
	}
	cI = y - z
	m.StepsLeft = b - 1
	cJ = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		Z = n + d - cI
		aa = cI
		n = Z
		d = aa
		goto aA
	}
	cK = cJ
	goto O
n:
	aj = ai
	goto aB
m:
	af = l0 + 44
aP:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	dD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(ag), base.Ui32(ad)))
	if ag != dD {
		goto aP
	}
	ah = 0
	if base.B2i32(bI == ah)|base.B2i32(bH == ah) == ah {
		goto aQ
	}
aR:
	w = 0
	if base.B2i32(dB == w)&base.B2i32(w <= ag) != 0 {
		ai = w
		goto n
	}
	dE = base.AtomicNotify(m, af, int32(0), int32(1))
	ai = w
	goto n
C:
	if bH != 0 {
		goto aS
	}
aT:
	bM = bK << 1 & (u << 29) >> 31 & 2147483647
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ac
	if ac == bJ+124 {
		ad = bM
		ae = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ac-4))) = bN
	ad = bM
	ae = v
	goto m
aS:
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = l0 + 56
	goto aT
aQ:
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = 0
	goto aR
aC:
	switch bG - 1 {
	case 0:
		goto ar
	case 1:
		goto am
	case 2:
		goto al
	default:
		goto ak
	}
aD:
	g = j + 4
	bP = 1
	if d != bP {
		goto aU
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 1 {
		ar = bP
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if an == 0 {
		goto aV
	}
	if 1073741823 < uint32(an) {
		goto aW
	}
	ao = 1
	ap = an << (uint(ao) % 32)
	aq = am
	x = ap | base.B2i32(ap != ao<<(uint(0-base.I32_clz(ap-ao))%32))
G:
	m.StepsLeft = b - 1
	bT = Fn1064(m, aq, x)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	bU = 1
aY:
	r = bU
e:
	if r == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bW = dG
	goto aE
F:
	m.StepsLeft = b - 1
	as = Fn1061(m, ar)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto aZ
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bV != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	r = 1
	goto e
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = bQ + d
	if base.B2i32(uint32(ak) < uint32(bQ))|base.B2i32(1073741823 < uint32(ak)) != 0 {
		bU = 0
		goto aY
	}
	al = 1
	bR = al << (uint(0-base.I32_clz(ak-al)) % 32)
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if bS != al {
		aq = bS
		x = bR
		goto G
	}
	ar = bR
	goto F
aV:
	aq = am
	x = 1
	goto G
aW:
	r = 0
	goto e
aX:
	r = 0
	goto e
aZ:
	r = 0
	goto e
a0:
	base.MemoryCopy(m, as, int32(1), bV)
	goto a1
aF:
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	base.MemoryCopy(m, dH+bW, n, d)
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = z
	dM = *(*int32)(unsafe.Add(a, uint32(bF)))
	b1 = dM
	goto aI
aJ:
	*(*int64)(unsafe.Add(a, uint32(l0)+332)) = 4294967296
	m.StepsLeft = b - 1
	b2 = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	at = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	b3 = B & 128
	dO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b4 = B & 15
	if b4 == at {
		av = at
		aw = at
		goto s
	}
	b5 = m.G1
	C = b5 + 52
	dP = *(*int32)(unsafe.Add(a, uint32(C)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dP != b6&1073741823 {
		aA = 63
		goto t
	}
	if B&3 != 1 {
		goto H
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b7 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7 - 1
	aB = 0
a2:
	if aB == 0 {
		goto h
	}
	dr = aB
	goto x
t:
	aB = aA
	goto a2
s:
	ax = l0 + 44
a3:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	dQ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ax))), base.Ui32(ay), base.Ui32(av)))
	if ay != dQ {
		goto a3
	}
	az = 0
	if base.B2i32(b4 == az)|base.B2i32(b3 == az) == az {
		goto a4
	}
a5:
	D = 0
	if base.B2i32(dO == D)&base.B2i32(D <= ay) != 0 {
		aA = D
		goto t
	}
	dR = base.AtomicNotify(m, ax, int32(0), int32(1))
	aA = D
	goto t
H:
	if b3 != 0 {
		goto a6
	}
a7:
	b8 = b6 << 1 & (B << 29) >> 31 & 2147483647
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b9))) = au
	if au == b5+124 {
		av = b8
		aw = C
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(au-4))) = b9
	av = b8
	aw = C
	goto s
a6:
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = l0 + 56
	goto a7
a4:
	*(*int32)(unsafe.Add(a, uint32(aw)+80)) = 0
	goto a5
aK:
	o = A - E
	dS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(dS-E) < uint32(o) {
		goto a8
	}
	ch = E
a9:
	if o != 0 {
		goto ba
	}
bb:
	dV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ci = dV + o
	goto aL
a8:
	h = k + 4
	ca = 1
	if o != ca {
		goto bc
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if aE == 1 {
		aJ = ca
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aF == 0 {
		goto bd
	}
	if 1073741823 < uint32(aF) {
		goto be
	}
	aG = 1
	aH = aF << (uint(aG) % 32)
	aI = aE
	F = aH | base.B2i32(aH != aG<<(uint(0-base.I32_clz(aH-aG))%32))
J:
	m.StepsLeft = b - 1
	ce = Fn1064(m, aI, F)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	cf = 1
bg:
	s = cf
f:
	if s == 0 {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ch = dT
	goto a9
I:
	m.StepsLeft = b - 1
	aK = Fn1061(m, aJ)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto bh
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cg != 0 {
		goto bi
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	s = 1
	goto f
bc:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = cb + o
	if base.B2i32(uint32(aC) < uint32(cb))|base.B2i32(1073741823 < uint32(aC)) != 0 {
		cf = 0
		goto bg
	}
	aD = 1
	cc = aD << (uint(0-base.I32_clz(aC-aD)) % 32)
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if cd != aD {
		aI = cd
		F = cc
		goto J
	}
	aJ = cc
	goto I
bd:
	aI = aE
	F = 1
	goto J
be:
	s = 0
	goto f
bf:
	s = 0
	goto f
bh:
	s = 0
	goto f
bi:
	base.MemoryCopy(m, aK, int32(1), cg)
	goto bj
ba:
	dU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	base.MemoryFill(m, dU+ch, int32(0), o)
	goto bb
p:
	aT = aS
	goto aM
o:
	aP = l0 + 168
bk:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	dZ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aP))), base.Ui32(aQ), base.Ui32(aN)))
	if aQ != dZ {
		goto bk
	}
	aR = 0
	if base.B2i32(cm == aR)|base.B2i32(cl == aR) == aR {
		goto bl
	}
bm:
	I = 0
	if base.B2i32(dX == I)&base.B2i32(I <= aQ) != 0 {
		aS = I
		goto p
	}
	d0 = base.AtomicNotify(m, aP, int32(0), int32(1))
	aS = I
	goto p
D:
	if cl != 0 {
		goto bn
	}
bo:
	cq = co << 1 & (G << 29) >> 31 & 2147483647
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aM
	if aM == cn+124 {
		aN = cq
		aO = H
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aM-4))) = cr
	aN = cq
	aO = H
	goto o
bn:
	*(*int32)(unsafe.Add(a, uint32(H)+80)) = l0 + 180
	goto bo
bl:
	*(*int32)(unsafe.Add(a, uint32(aO)+80)) = 0
	goto bm
aN:
	*(*int64)(unsafe.Add(a, uint32(l0)+332)) = 4294967296
	m.StepsLeft = b - 1
	cs = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if cs != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	aU = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	ct = J & 128
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = J & 15
	if cu == aU {
		aW = aU
		aX = aU
		goto u
	}
	cv = m.G1
	K = cv + 52
	d4 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d4 != cw&1073741823 {
		a1 = 63
		goto v
	}
	if J&3 != 1 {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cx == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cx - 1
	a2 = 0
bp:
	if a2 == 0 {
		goto h
	}
	dr = a2
	goto x
v:
	a2 = a1
	goto bp
u:
	aY = l0 + 44
bq:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	d5 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aY))), base.Ui32(aZ), base.Ui32(aW)))
	if aZ != d5 {
		goto bq
	}
	a0 = 0
	if base.B2i32(cu == a0)|base.B2i32(ct == a0) == a0 {
		goto br
	}
bs:
	L = 0
	if base.B2i32(d3 == L)&base.B2i32(L <= aZ) != 0 {
		a1 = L
		goto v
	}
	d6 = base.AtomicNotify(m, aY, int32(0), int32(1))
	a1 = L
	goto v
K:
	if ct != 0 {
		goto bt
	}
bu:
	cy = cw << 1 & (J << 29) >> 31 & 2147483647
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aV
	if aV == cv+124 {
		aW = cy
		aX = K
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aV-4))) = cz
	aW = cy
	aX = K
	goto u
bt:
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = l0 + 56
	goto bu
br:
	*(*int32)(unsafe.Add(a, uint32(aX)+80)) = 0
	goto bs
r:
	bb = ba
	goto aO
q:
	a7 = l0 + 44
bv:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d9 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(a7))), base.Ui32(a8), base.Ui32(a5)))
	if a8 != d9 {
		goto bv
	}
	a9 = 0
	if base.B2i32(cC == a9)|base.B2i32(cB == a9) == a9 {
		goto bw
	}
bx:
	P = 0
	if base.B2i32(d7 == P)&base.B2i32(P <= a8) != 0 {
		ba = P
		goto r
	}
	ea = base.AtomicNotify(m, a7, int32(0), int32(1))
	ba = P
	goto r
E:
	if cB != 0 {
		goto by
	}
bz:
	cG = cE << 1 & (N << 29) >> 31 & 2147483647
	cH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a4
	if a4 == cD+124 {
		a5 = cG
		a6 = O
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a4-4))) = cH
	a5 = cG
	a6 = O
	goto q
by:
	*(*int32)(unsafe.Add(a, uint32(O)+80)) = l0 + 56
	goto bz
bw:
	*(*int32)(unsafe.Add(a, uint32(a6)+80)) = 0
	goto bx
as:
	p = Q
	goto at
au:
	base.MemoryCopy(m, cM, n, p)
	goto av
j:
	bk = bj
	goto aw
i:
	bg = l0 + 168
bA:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ej = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bg))), base.Ui32(bh), base.Ui32(be)))
	if bh != ej {
		goto bA
	}
	bi = 0
	if base.B2i32(cQ == bi)|base.B2i32(cP == bi) == bi {
		goto bB
	}
bC:
	T = 0
	if base.B2i32(eh == T)&base.B2i32(T <= bh) != 0 {
		bj = T
		goto j
	}
	ek = base.AtomicNotify(m, bg, int32(0), int32(1))
	bj = T
	goto j
A:
	if cP != 0 {
		goto bD
	}
bE:
	cU = cS << 1 & (R << 29) >> 31 & 2147483647
	cV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bd
	if bd == cR+124 {
		be = cU
		bf = S
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bd-4))) = cV
	be = cU
	bf = S
	goto i
bD:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = l0 + 180
	goto bE
bB:
	*(*int32)(unsafe.Add(a, uint32(bf)+80)) = 0
	goto bC
l:
	X = bs
	goto ax
k:
	bp = l0 + 44
bF:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	eq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bp))), base.Ui32(bq), base.Ui32(bn)))
	if bq != eq {
		goto bF
	}
	br = 0
	if base.B2i32(cZ == br)|base.B2i32(cY == br) == br {
		goto bG
	}
bH:
	W = 0
	if base.B2i32(eo == W)&base.B2i32(W <= bq) != 0 {
		bs = W
		goto l
	}
	er = base.AtomicNotify(m, bp, int32(0), int32(1))
	bs = W
	goto l
B:
	if cY != 0 {
		goto bI
	}
bJ:
	c3 = c1 << 1 & (U << 29) >> 31 & 2147483647
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bm
	if bm == c0+124 {
		bn = c3
		bo = V
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bm-4))) = c4
	bn = c3
	bo = V
	goto k
bI:
	*(*int32)(unsafe.Add(a, uint32(V)+80)) = l0 + 56
	goto bJ
bG:
	*(*int32)(unsafe.Add(a, uint32(bo)+80)) = 0
	goto bH
ay:
	c5 = X
	goto az
bK:
	*(*int64)(unsafe.Add(a, uint32(l0)+332)) = 4294967296
	ey = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0)+356)), uint32(ey))
	m.StepsLeft = b - 1
	df = Fn1044(m, e)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		goto bL
	}
	dg = 1
	m.StepsLeft = b - 1
	eA = Fn11036(m, l0+192, dg, dg)
	a = m.M
	b = m.StepsLeft
	if eA != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	dh = Fn1046(m, e)
	a = m.M
	b = m.StepsLeft
	if dh != 0 {
		goto bM
	}
	di = l0 + 244
	m.StepsLeft = b - 1
	dj = Fn1044(m, di)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		goto bN
	}
	dk = 1
	m.StepsLeft = b - 1
	eD = Fn11036(m, l0+280, dk, dk)
	a = m.M
	b = m.StepsLeft
	if eD != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	dl = Fn1046(m, di)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	dm = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if dm != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 3
	dn = 1
	m.StepsLeft = b - 1
	eG = Fn11036(m, l0+68, dn, dn)
	a = m.M
	b = m.StepsLeft
	if eG != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	do = Fn1046(m, c)
	a = m.M
	b = m.StepsLeft
	if do != 0 {
		goto bQ
	}
	goto y
an:
	i = l + 4
	c7 = 1
	if d != c7 {
		goto bR
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if bv == 1 {
		bA = c7
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bw == 0 {
		goto bS
	}
	if 1073741823 < uint32(bw) {
		goto bT
	}
	bx = 1
	by = bw << (uint(bx) % 32)
	bz = bv
	Y = by | base.B2i32(by != bx<<(uint(0-base.I32_clz(by-bx))%32))
M:
	m.StepsLeft = b - 1
	db = Fn1064(m, bz, Y)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i))) = db
	dc = 1
bV:
	t = dc
g:
	if t == 0 {
		goto bK
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l)+8))
	de = ev
	goto ao
L:
	m.StepsLeft = b - 1
	bB = Fn1061(m, bA)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto bW
	}
	dd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if dd != 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	t = 1
	goto g
bR:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = c8 + d
	if base.B2i32(uint32(bt) < uint32(c8))|base.B2i32(1073741823 < uint32(bt)) != 0 {
		dc = 0
		goto bV
	}
	bu = 1
	c9 = bu << (uint(0-base.I32_clz(bt-bu)) % 32)
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if da != bu {
		bz = da
		Y = c9
		goto M
	}
	bA = c9
	goto L
bS:
	bz = bv
	Y = 1
	goto M
bT:
	t = 0
	goto g
bU:
	t = 0
	goto g
bW:
	t = 0
	goto g
bX:
	base.MemoryCopy(m, bB, int32(1), dd)
	goto bY
ap:
	ew = *(*int32)(unsafe.Add(a, uint32(l)+4))
	base.MemoryCopy(m, ew+de, n, d)
	goto aq
bL:
	ez = m.G1
	*(*int32)(unsafe.Add(a, uint32(ez+40))) = df
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(eB+40))) = dh
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(eC+40))) = dj
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(eE+40))) = dl
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	eF = m.G1
	*(*int32)(unsafe.Add(a, uint32(eF+40))) = dm
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(eH+40))) = do
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eR = m.G1
	*(*int32)(unsafe.Add(a, uint32(eR+40))) = dp
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	eS = m.G1
	*(*int32)(unsafe.Add(a, uint32(eS+40))) = dq
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
P:
	du = 0
	goto Q
S:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto T
U:
	dz = 0
	goto V
X:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto Y
}
func Fn7401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, l, q, e, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, u, aq, bw, bx, by, ar, bz, v, w, x, as int32
	var n, r, f, at, au, av, aw, s, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, y, z, A, h, aK, bA, B, aL, bB, bC, bD int32
	var aM, bE, aN, bF, C, aO, bG, bH, bI, aP, bJ, bK, bL, D, aQ, bM int32
	var bN, bO, aR, bP, bQ, E, aS, bR, bS, bT, aT, bU, aU, t, bV, F int32
	var aV, bW, bX, bY, aW, bZ, aX, b0, b1, G, aY, b2, b3, b4, aZ, b5 int32
	var a0, o, b6, i, a1, H, b7, a2, b8, b9, ca, cb, cc, cd, a3, a4 int32
	var ce, cf, I, a5, cg, ch, ci, a6, cj, J, a7, ck, j, a8, K, cl int32
	var a9, cm, cn, co, cp, cq, cr, ba, bb, cs, ct, L, bc, cu, cv, cw int32
	var bd, cx, N, be, p, O, bf, cy, bg, cz, bh, cA, V, cB, k, bi int32
	var P, cC, bj, cD, cE, cF, cG, cH, cI, bk, bl, cJ, cK, Q, bm, cL int32
	var cM, cN, bn, cO, R, bo, c, cP, S, cQ, cR, T, cS, cT, U, cU int32
	var bp, bq, br, cV, W, bs, bt, cW, X, bu, Y, cX, Z, bv int64
	g = m.G0
	d = g + -64
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if q == e {
		goto b
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ab = e + 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	ac = aa & 255
	if 0 <= aa {
		goto o
	}
	if ab == q {
		goto b
	}
	ad = ac & 127
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	af = e + 2
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	ag = ae & 255
	if 0 <= ae {
		goto p
	}
	if af == q {
		goto b
	}
	ah = ag<<7&16256 | ad
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	aj = e + 3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aj
	ak = ai & 255
	if 0 <= ai {
		goto q
	}
	if aj == q {
		goto b
	}
	al = ak<<14&2080768 | ah
	am = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	an = e + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = an
	ao = am & 255
	if 0 <= am {
		goto r
	}
	if an == q {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e + 5
	if 15 < uint32(ap) {
		goto b
	}
	as = ao<<21&266338304 | ap<<28 | al
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if r == f {
		goto t
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	au = f + 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = au
	av = at & 255
	aw = 0
	if aw <= at {
		goto u
	}
	s = 0
	if r == au {
		c = s
		goto a
	}
	ax = av & 127
	ay = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	az = f + 2
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = az
	aA = ay & 255
	if 0 <= ay {
		goto v
	}
	if r == az {
		c = s
		goto a
	}
	aB = aA<<7&16256 | ax
	aC = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	aD = f + 3
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aD
	aE = aC & 255
	if 0 <= aC {
		goto w
	}
	if r == aD {
		c = s
		goto a
	}
	aF = aE<<14&2080768 | aB
	aG = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	aH = f + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aH
	aI = aG & 255
	if 0 <= aG {
		goto x
	}
	if r == aH {
		c = s
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f + 5
	if 15 < uint32(aJ) {
		c = s
		goto a
	}
	h = aI<<21&266338304 | aJ<<28 | aF
y:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 != 0 {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	if uint32(bQ) <= uint32(h) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(t)+164))
	if uint32(bV) <= uint32(aU) {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if uint32(aX) <= uint32(h) {
		goto C
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+160))
	bp = *(*int64)(unsafe.Add(a, uint32(b0+aU<<3)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+48))
	bq = *(*int64)(unsafe.Add(a, uint32(b1+h*112)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aY == 0 {
		goto D
	}
	aZ = aY
E:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bq
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = bp
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bp
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bq
	m.StepsLeft = b - 1
	b5 = Fn7388(m, G, t, aZ, g+-24, g+-32)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		goto k
	}
	c = 0
a:
	m.G0 = d - -64
	m.StepsLeft = b
	return c
F:
	cT = m.G0
	U = cT - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	m.StepsLeft = b - 1
	cU = Fn10873(m, 8584077, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cU
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cR = m.G0
	T = cR - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(T))) = p
	m.StepsLeft = b - 1
	cS = Fn10873(m, 8584077, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cS
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cP = m.G0
	S = cP - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	m.StepsLeft = b - 1
	cQ = Fn10873(m, 8584077, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cQ
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = int32(int64(v<<(uint(w)%32)) | int64(x))
	goto s
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aq != 0 {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = bw + bx - by
I:
	m.StepsLeft = b - 1
	bz = Fn7050(m, u, ar, 8400095)
	a = m.M
	b = m.StepsLeft
	c = bz
	goto a
o:
	v = ac
	w = 0
	x = 0
	goto c
p:
	v = ag
	w = 7
	x = ad
	goto c
q:
	v = ak
	w = 14
	x = ah
	goto c
r:
	v = ao
	w = 21
	x = al
	goto c
H:
	ar = aq
	goto I
t:
	c = 0
	goto a
d:
	h = int32(int64(A<<(uint(y)%32)) | int64(z))
	goto y
u:
	y = 0
	z = aw
	A = av
	goto d
v:
	y = 7
	z = ax
	A = aA
	goto d
w:
	y = 14
	z = aB
	A = aE
	goto d
x:
	y = 21
	z = aF
	A = aI
	goto d
k:
	br = 254
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 510
	a0 = 0
	o = g + -8
	b6 = m.G0
	i = b6 - 32
	m.G0 = i
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if a1 != 0 {
		goto J
	}
l:
	a7 = 0
	m.StepsLeft = b - 1
	Fn10874(m, a7, a7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bA = *(*int32)(unsafe.Add(a, uint32(aK)+68))
	if uint32(bA) <= uint32(h) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+176)))
	if bF == 0 {
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aN)+172))
	if uint32(bK) < uint32(bL) {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aQ != 0 {
		goto M
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	aR = bM + bN - bO
N:
	m.StepsLeft = b - 1
	bP = Fn7050(m, D, aR, 8516738)
	a = m.M
	b = m.StepsLeft
	c = bP
	goto a
K:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aL != 0 {
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(B)))
	aM = bB + bC - bD
P:
	m.StepsLeft = b - 1
	bE = Fn7050(m, B, aM, 8422217)
	a = m.M
	b = m.StepsLeft
	c = bE
	goto a
O:
	aM = aL
	goto P
L:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aO != 0 {
		goto Q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	aP = bG + bH - bI
R:
	m.StepsLeft = b - 1
	bJ = Fn7050(m, C, aP, 8471701)
	a = m.M
	b = m.StepsLeft
	c = bJ
	goto a
Q:
	aP = aO
	goto R
M:
	aR = aQ
	goto N
A:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aS != 0 {
		goto S
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(E)))
	aT = bR + bS - bT
T:
	m.StepsLeft = b - 1
	bU = Fn7050(m, E, aT, 8422259)
	a = m.M
	b = m.StepsLeft
	c = bU
	goto a
S:
	aT = aS
	goto T
B:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if aV != 0 {
		goto U
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	aW = bW + bX - bY
V:
	m.StepsLeft = b - 1
	bZ = Fn7050(m, F, aW, 8516777)
	a = m.M
	b = m.StepsLeft
	c = bZ
	goto a
U:
	aW = aV
	goto V
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	aZ = b2 + b3 - b4
	goto E
W:
	if J == 0 {
		c = a0
		goto a
	}
	bt = 254
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bt
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bt
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 510
	ck = m.G0
	j = ck - 32
	m.G0 = j
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if a8 != 0 {
		goto X
	}
m:
	be = 0
	m.StepsLeft = b - 1
	Fn10874(m, be, be)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = i + 32
	goto W
f:
	W = *(*int64)(unsafe.Add(a, uint32(o)))
	if W&510 == 256 {
		J = 1
		goto e
	}
	bs = *(*int64)(unsafe.Add(a, uint32(g+-40)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if a5 == 0 {
		goto Y
	}
	a6 = a5
Z:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(i))) = bs
	m.StepsLeft = b - 1
	cj = Fn7388(m, I, cf, a6, i+8, i)
	a = m.M
	b = m.StepsLeft
	J = cj
	goto e
J:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	a2 = b7 + a1<<4
	b8 = *(*int32)(unsafe.Add(a, uint32(a2-8)))
	if H == b8 {
		goto aa
	}
	if H == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cV = *(*int64)(unsafe.Add(a, uint32(cd+H<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cV
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a3 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a3 - 1
	goto f
ab:
	if H != 0 {
		goto ac
	}
	a4 = 8485692
ad:
	m.StepsLeft = b - 1
	ce = Fn7124(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto f
	}
	J = 0
	goto e
aa:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2-4))))
	if b9 != 1 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 256
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cb+1) <= uint32(ca) {
		goto f
	}
	m.StepsLeft = b - 1
	cc = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		goto f
	}
	J = 0
	goto e
ac:
	a4 = 8484990
	goto ad
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = cg + ch - ci
	goto Z
ae:
	if N == 0 {
		c = a0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 != 0 {
		goto af
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)+52))
	if uint32(bg) <= uint32(p) {
		goto F
	}
	cz = *(*int32)(unsafe.Add(a, uint32(O)+48))
	bh = cz + p*112
ag:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cA == 1 {
		goto ah
	}
	Y = 254
ai:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 510
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
	V = g + -8
	cB = m.G0
	k = cB - 32
	m.G0 = k
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+564))
	if bi != 0 {
		goto aj
	}
n:
	bo = 0
	m.StepsLeft = b - 1
	Fn10874(m, bo, bo)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = j + 32
	goto ae
h:
	X = *(*int64)(unsafe.Add(a, uint32(o)))
	if X&510 == 256 {
		N = 1
		goto g
	}
	bu = *(*int64)(unsafe.Add(a, uint32(g+-48)))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if bc == 0 {
		goto ak
	}
	bd = bc
al:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bu
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(j))) = bu
	m.StepsLeft = b - 1
	cx = Fn7388(m, L, ct, bd, j+8, j)
	a = m.M
	b = m.StepsLeft
	N = cx
	goto g
X:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	a9 = cl + a8<<4
	cm = *(*int32)(unsafe.Add(a, uint32(a9-8)))
	if K == cm {
		goto am
	}
	if K == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cW = *(*int64)(unsafe.Add(a, uint32(cr+K<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cW
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ba == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ba - 1
	goto h
an:
	if K != 0 {
		goto ao
	}
	bb = 8485692
ap:
	m.StepsLeft = b - 1
	cs = Fn7124(m, l0, bb)
	a = m.M
	b = m.StepsLeft
	if cs != 0 {
		goto h
	}
	N = 0
	goto g
am:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a9-4))))
	if cn != 1 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 256
	co = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cp+1) <= uint32(co) {
		goto h
	}
	m.StepsLeft = b - 1
	cq = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if cq != 0 {
		goto h
	}
	N = 0
	goto g
ao:
	bb = 8484990
	goto ap
ak:
	cu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	bd = cu + cv - cw
	goto al
af:
	bf = *(*int32)(unsafe.Add(a, uint32(O)+68))
	if uint32(bf) <= uint32(p) {
		goto G
	}
	cy = *(*int32)(unsafe.Add(a, uint32(O)+64))
	bh = cy + p*48
	goto ag
ah:
	Y = 252
	goto ai
aq:
	c = R
	goto a
i:
	m.G0 = k + 32
	goto aq
j:
	Z = *(*int64)(unsafe.Add(a, uint32(V)))
	if Z&510 == 256 {
		R = 1
		goto i
	}
	bv = *(*int64)(unsafe.Add(a, uint32(g+-56)))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if bm == 0 {
		goto ar
	}
	bn = bm
as:
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bv
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(k))) = bv
	m.StepsLeft = b - 1
	cO = Fn7388(m, Q, cK, bn, k+8, k)
	a = m.M
	b = m.StepsLeft
	R = cO
	goto i
aj:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	bj = cC + bi<<4
	cD = *(*int32)(unsafe.Add(a, uint32(bj-8)))
	if P == cD {
		goto at
	}
	if P == 0 {
		goto n
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cX = *(*int64)(unsafe.Add(a, uint32(cI+P<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(V))) = cX
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bk == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bk - 1
	goto j
au:
	if P != 0 {
		goto av
	}
	bl = 8485692
aw:
	m.StepsLeft = b - 1
	cJ = Fn7124(m, l0, bl)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		goto j
	}
	R = 0
	goto i
at:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bj-4))))
	if cE != 1 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(V))) = 256
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cG+1) <= uint32(cF) {
		goto j
	}
	m.StepsLeft = b - 1
	cH = Fn7082(m, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		goto j
	}
	R = 0
	goto i
av:
	bl = 8484990
	goto aw
ar:
	cL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	bn = cL + cM - cN
	goto as
}
func Fn7575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, g, c, Z, bI, aa, ab, C, aB, t, D, aC, bJ, bK, aD, aE int32
	var ac, u, ad, bL, E, aF, F, k, v, h, G, bM, H, ae, I, bN int32
	var J, af, K, bO, aG, L, ag, N, bP, aH, i, j, w, bQ, O, ah int32
	var bR, aI, aJ, aK, aL, ai, aM, aj, l, n, P, aN, bS, aO, aP, o int32
	var aQ, bT, aR, aS, aT, x, bU, bV, bW, aU, aV, bX, aW, bY, Q, R int32
	var ak, y, aX, al, S, bZ, b0, b1, aY, b2, b3, aZ, a0, b4, b5, b6 int32
	var a1, b7, b8, b9, am, ca, cb, cc, a2, cd, ce, cf, z, T, cg, a3 int32
	var p, d, ch, ci, cj, an, ck, a4, a5, a6, ao, ap, cl, aq, a7, a8 int32
	var a9, ba, bb, e, f, cm, bc, cn, bd, co, be, cp, bf, cq, bg, cr int32
	var bh, cs, bi, ct, bj, bk, cu, cv, cw, ar, cx, as, at, cy, bl, cz int32
	var au, av, bm, U, cA, A, cB, cC, bn, cD, cE, bo, bp, bq, br, bs int32
	var V, aw, q, bt, r, bu, s, W, bv, cF, cG, bw, bx, ax, B, by int32
	var bz, bA, cH, cI, cJ, cK, bB, bC, cL, bD, ay, bE, az, bF, aA, cM int32
	var X, cN, bG int32
	var cO, bH int64
	Y = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == Y {
		goto m
	}
	bI = 117
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 137438953473
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | aa
	ab = g + -32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	C = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aB = C << 2
	t = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if C == 0 {
		ac = t
		goto d
	}
	D = t
	aC = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bK&223 == 85 {
		ac = D
		goto d
	}
	aD = 4
	aE = aC - aD
	if aE != 0 {
		D = D + aD
		aC = aE
		goto n
	}
	Q = aa
	R = Z
	ak = 0
	y = Y
e:
	if R != 0 {
		goto o
	}
	U = Q
p:
	if y != 0 {
		goto q
	}
	bp = U
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	bq = 1
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if br != 0 {
		goto s
	}
	bs = bq
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	cO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = cO
	bH = *(*int64)(unsafe.Add(a, uint32(c)))
	V = base.I32_wrap_i64(bH)
	aw = V + 1
	m.StepsLeft = b - 1
	q = Fn909(m, aw)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto u
	}
v:
	if V != 0 {
		goto w
	}
x:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(V+q))) = uint8(bt)
	r = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bu = r << 2
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if r == bt {
		ax = s
		goto f
	}
	W = s
	bv = bu
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if cG&223 == 85 {
		ax = W
		goto f
	}
	bw = 4
	bx = bv - bw
	if bx != 0 {
		W = W + bw
		bv = bx
		goto y
	}
z:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if cH == r {
		goto A
	}
	bB = s
	bC = r
B:
	*(*int32)(unsafe.Add(a, uint32(bC<<2+bB))) = q
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = cL + 1
	ay = 0
g:
	bE = ay & 255
	if bE&1 == 0 {
		az = bq
		goto C
	}
	if uint32(bE) < 2 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
a:
	az = 0
C:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bF == ab {
		aA = az
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	aA = az
h:
	m.G0 = c - -64
	m.StepsLeft = b
	return aA
D:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cM = m.G0
	X = cM - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(X))) = u
	m.StepsLeft = b - 1
	cN = Fn10873(m, 8584077, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cN
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aA = 1
	goto h
d:
	if ac == aB+t {
		goto F
	}
	u = (ac - t) >> 2
G:
	if u < 0 {
		goto H
	}
	if uint32(C) <= uint32(u) {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t+u<<2)))
	if ad == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bL = Fn1018(m, ad)
	a = m.M
	b = m.StepsLeft
	E = ad
	aF = bL
J:
	F = aF + E
	k = E
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = k + 1
	h = F - v
	G = 0
	if base.B2i32(v&3 == G)|base.B2i32(h == G) == G {
		goto L
	}
	i = v
	j = h
	w = base.B2i32(h != G)
c:
	if w == 0 {
		goto i
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(45 == bQ)|base.B2i32(uint32(j) < 4) == 0 {
		goto M
	}
	aM = i
	aj = j
N:
	if aj == 0 {
		goto i
	}
	l = aM
	n = aj
b:
	P = l
	aN = n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 45 == bS {
		goto P
	}
	aO = 1
	aP = aN - aO
	if aP != 0 {
		P = P + aO
		aN = aP
		goto O
	}
i:
	o = 0
Q:
	if o == 0 {
		aR = F
		goto R
	}
	aQ = o + 3
	if F != aQ {
		goto S
	}
T:
	aR = o
R:
	aS = 1
	aT = E + aS
	x = aR - aT
	if uint32(x-32) <= 4294967262 {
		goto U
	}
	aU = ab
	aV = aS
V:
	if x != 0 {
		goto W
	}
X:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = bX + x
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aW
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Q = aW
	R = bY
	ak = F
	y = o
	goto e
F:
	u = -1
	goto G
H:
	Q = aa
	R = Z
	ak = 0
	y = Y
	goto e
I:
	E = 1
	aF = 0
	goto J
L:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bM == 45 {
		goto Y
	}
	H = h - 1
	ae = 0
	I = k + 2
	if base.B2i32(I&3 == ae)|base.B2i32(H == ae) != 0 {
		i = I
		j = H
		w = base.B2i32(H != ae)
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bN == 45 {
		l = I
		n = H
		goto b
	}
	J = h - 2
	af = 0
	bG = 3
	K = k + bG
	if base.B2i32(K&bG == af)|base.B2i32(J == af) != 0 {
		i = K
		j = J
		w = base.B2i32(J != af)
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bO == 45 {
		l = K
		n = J
		goto b
	}
	aG = 3
	L = h - aG
	ag = 0
	N = k + 4
	if base.B2i32(N&aG == ag)|base.B2i32(L == ag) != 0 {
		i = N
		j = L
		w = base.B2i32(L != ag)
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bP == 45 {
		l = N
		n = L
		goto b
	}
	aH = h - 4
	i = k + 5
	j = aH
	w = base.B2i32(aH != 0)
	goto c
Y:
	l = v
	n = h
	goto b
M:
	O = i
	ah = j
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = bR ^ 757935405
	aJ = -2139062144
	if (16843008-aI|aI)&aJ != aJ {
		l = O
		n = ah
		goto b
	}
	aK = 4
	aL = O + aK
	ai = ah - aK
	if 3 < uint32(ai) {
		O = aL
		ah = ai
		goto Z
	}
	aM = aL
	aj = ai
	goto N
P:
	o = P
	goto Q
S:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bT != 45 {
		k = o
		goto K
	}
	goto T
U:
	m.StepsLeft = b - 1
	bU = Fn11124(m, g+-48, x, 64)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = bV
	aV = bW
	goto V
W:
	base.MemoryCopy(m, aU+aV, aT, x)
	goto X
o:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = Q
	S = aX
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bZ == al {
		goto ab
	}
	aY = al
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b3 = 45
	*(*uint8)(unsafe.Add(a, uint32(aY+b2))) = uint8(b3)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(b4) < uint32(aZ+3) {
		goto ad
	}
	a1 = a0
ae:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	*(*uint16)(unsafe.Add(a, uint32(a1+b7))) = uint16(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = b9 + 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am
	ca = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ca == am {
		goto af
	}
	a2 = am
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = 45
	*(*uint8)(unsafe.Add(a, uint32(a2+cd))) = uint8(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = cf + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if a3&64 != 0 {
		goto ah
	}
	p = cg
ai:
	d = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if a3&1024 != 0 {
		goto aj
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(cu) < uint32(z+d) {
		goto ak
	}
	ar = z
al:
	if d == 0 {
		au = ar
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = cx + ar
	at = p
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cy)
	bl = at + 2
	if uint32(bl) < uint32(p+d<<1) {
		as = as + 1
		at = bl
		goto am
	}
k:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = cz
j:
	av = au + d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	bm = S + 8
	if bm != aX+R<<3 {
		al = av
		S = bm
		goto aa
	}
	U = av
	goto p
ab:
	m.StepsLeft = b - 1
	b0 = Fn11124(m, g+-48, 1, 64)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aY = b1
	goto ac
ad:
	m.StepsLeft = b - 1
	b5 = Fn11124(m, g+-48, 2, 64)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = b6
	goto ae
af:
	m.StepsLeft = b - 1
	cb = Fn11124(m, g+-48, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = cc
	goto ag
ah:
	p = T + 8
	goto ai
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(ch) < uint32(z+d) {
		goto an
	}
	an = z
ao:
	if d == 0 {
		au = an
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = ck + an
	a5 = d & 7
	if a5 == 0 {
		goto ap
	}
	a6 = a5
	ao = a4
	ap = p
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(cl)
	aq = 1
	a7 = ao + aq
	a8 = ap + aq
	a9 = a6 - aq
	if a9 != 0 {
		a6 = a9
		ao = a7
		ap = a8
		goto aq
	}
	ba = a7
	bb = a8
ar:
	if uint32(d) < 8 {
		goto k
	}
	e = ba
	f = bb
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cm)
	bc = 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(f+bc))))
	*(*uint8)(unsafe.Add(a, uint32(e+bc))) = uint8(cn)
	bd = 2
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f+bd))))
	*(*uint8)(unsafe.Add(a, uint32(e+bd))) = uint8(co)
	be = 3
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f+be))))
	*(*uint8)(unsafe.Add(a, uint32(e+be))) = uint8(cp)
	bf = 4
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(f+bf))))
	*(*uint8)(unsafe.Add(a, uint32(e+bf))) = uint8(cq)
	bg = 5
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(f+bg))))
	*(*uint8)(unsafe.Add(a, uint32(e+bg))) = uint8(cr)
	bh = 6
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(f+bh))))
	*(*uint8)(unsafe.Add(a, uint32(e+bh))) = uint8(cs)
	bi = 7
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(f+bi))))
	*(*uint8)(unsafe.Add(a, uint32(e+bi))) = uint8(ct)
	bj = 8
	bk = f + bj
	if bk != d+p {
		e = e + bj
		f = bk
		goto as
	}
	goto k
an:
	m.StepsLeft = b - 1
	ci = Fn11124(m, g+-48, d, 64)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	an = cj
	goto ao
ap:
	ba = a4
	bb = p
	goto ar
ak:
	m.StepsLeft = b - 1
	cv = Fn11124(m, g+-48, d, 64)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ar = cw
	goto al
q:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = ak - y
	if uint32(cA) < uint32(U+A) {
		goto at
	}
	bn = U
au:
	if A != 0 {
		goto av
	}
aw:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bo = cE + A
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bo
	bp = bo
	goto r
at:
	m.StepsLeft = b - 1
	cB = Fn11124(m, g+-48, A, 64)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = cC
	goto au
av:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, cD+bn, y, A)
	goto aw
s:
	bs = br
	goto t
u:
	base.MemoryFill(m, q, int32(0), aw)
	goto v
w:
	base.MemoryCopy(m, q, base.I32_wrap_i64(int64(uint64(bH)>>32)), V)
	goto x
l:
	ay = bD
	goto g
f:
	if ax == bu+s {
		goto ax
	}
	B = (ax - s) >> 2
ay:
	if B < 0 {
		goto z
	}
	if uint32(B) < uint32(r) {
		goto az
	}
	m.StepsLeft = b - 1
	Fn10874(m, B, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	B = -1
	goto ay
az:
	by = s + B<<2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = q
	bA = 0
	if bz == bA {
		bD = bA
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	ay = 0
	goto g
aA:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	bD = 3
	goto l
A:
	m.StepsLeft = b - 1
	cI = Fn2186(m, l1+52)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		goto aA
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bB = cJ
	bC = cK
	goto B
}
func Fn7583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, c, F, a7, a8, ai, a9, aj, ak, al, ba, bb, bc, am, bd int32
	var an, be, G, bf, h, bg, bh, bi, bj, H, o, bk, bl, bm, bn, ao int32
	var bo, bp, bq, I, br, ap, aq, J, bs, bt, p, ar, bu, bv, bw, as int32
	var bx, at, by, au, bz, bA, K, av, aw, L, bB, bC, ax, u, bD, bE int32
	var bF, bG, N, bH, i, bI, bJ, bK, bL, O, q, bM, bN, bO, bP, ay int32
	var bQ, bR, bS, P, bT, az, aA, Q, bU, bV, r, bW, d, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, aB, b5, aC, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, j, v, ci, cj, aD, aE, ck, cl, cm, aF, aG, aH int32
	var f, aI, z, R, S, g, aJ, cn, co, cp, cq, w, aK, aL, s, A int32
	var cr, aM, cs, aN, ct, cu, aO, cv, aP, T, U, V, aQ, aR, aS, aT int32
	var cw, W, cx, aU, cy, cz, aV, X, Y, Z, aW, aX, aY, aZ, B, x int32
	var C, a0, cA, cB, cC, cD, a1, a2, cE, a3, cF, cG, a4, cH, cI, aa int32
	var ab, ac, D, cJ, cK, t int32
	var E, ad, cL, cM, y, cN, ae, af, a5, cO, cP, ag, ah, cQ, l, n int64
	var a6, cR int64
	k = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	ad = E & -4294967296
	if ad == -523986010112 {
		goto p
	}
	if ad != -498216206336 {
		goto q
	}
	G = base.I32_wrap_i64(E)
	bf = m.G0
	h = bf - 16
	m.G0 = h
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi == 25529704 {
		goto r
	}
	H = G
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	o = Fn5120(m, H)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto t
	}
u:
	if o == 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm != 25529704 {
		p = 0
		goto f
	}
	cL = *(*int64)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 24
	*(*uint32)(unsafe.Add(a, uint32(h)+12)) = uint32(cL)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bn
	ao = 3
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.StepsLeft = b - 1
	bq = Fn6433(m, bp, l0, h+12)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		J = ao
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if br&16 == 0 {
		goto w
	}
	aq = I
x:
	J = aq
j:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	p = J
f:
	m.G0 = h + 16
	if p&1 != 0 {
		t = k
		goto c
	}
	if p != 0 {
		goto y
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	y = cM
z:
	if y&-4294967296 != -498216206336 {
		goto A
	}
	K = base.I32_wrap_i64(y)
B:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	av = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aw
	if K == 0 {
		aa = aw
		ab = av
		ac = k
		goto k
	}
	L = e + -16
	m.StepsLeft = b - 1
	bB = Fn1138(m, l0, L, e+-32)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		a4 = k
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 52
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + -48
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC
	cN = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(cN == 0) == 0 {
		goto D
	}
E:
	a3 = 1
F:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	a4 = a3
C:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aa = cI
	ab = cH
	ac = a4
k:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	t = ac
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return t
p:
	t = 1
	goto c
d:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	t = D
	goto c
A:
	if y&-17179869184 == -532575944704 {
		goto G
	}
	m.StepsLeft = b - 1
	bA = Fn6871(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	K = bA
	goto B
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ar == bu {
		goto H
	}
	as = ar
I:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(bx+as<<2))) = p
	at = 1
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = by + at
	t = at
	goto c
q:
	if ad != -489626271744 {
		y = E
		goto z
	}
	F = base.I32_wrap_i64(E)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a7&16 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	ai = Fn5955(m, F, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + -48
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a9
	if ai == 0 {
		D = k
		goto d
	}
	aj = e + -40
K:
	m.StepsLeft = b - 1
	ak = Fn7584(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		D = k
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if al == ba {
		goto L
	}
	am = al
M:
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(bd+am<<2))) = ak
	an = 1
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = be + an
	D = an
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + 24
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + -48
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8
	aj = e + -40
	goto K
L:
	m.StepsLeft = b - 1
	bb = Fn11117(m, l2, 16, 64)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		D = k
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = bc
	goto M
r:
	bj = *(*int32)(unsafe.Add(a, uint32(G+16)))
	p = bj
	goto f
t:
	if H != o {
		H = o
		goto s
	}
	goto u
v:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, 0)
	a = m.M
	b = m.StepsLeft
	p = 3
	goto f
w:
	m.StepsLeft = b - 1
	ap = Fn5955(m, I, l0)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		J = ao
		goto j
	}
	aq = ap
	goto x
H:
	m.StepsLeft = b - 1
	bv = Fn11117(m, l2, 16, 64)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		t = k
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = bw
	goto I
G:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if y&-519691042816 == -532575944704 {
		goto N
	}
	au = 8529440
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -24
	aa = bz
	ab = l0 + 12
	ac = k
	goto k
N:
	au = 8480040
	goto O
b:
	a3 = 0
	goto F
D:
	ax = e + -40
	u = l0 + 24
	ae = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bD != 0 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	bF = Fn1139(m, l0, L, L, ae, e+-49, ax)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if bG != 0 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(c)+24))
	a5 = af & -4294967296
	if a5 != -498216206336 {
		goto S
	}
	N = base.I32_wrap_i64(af)
	bH = m.G0
	i = bH - 16
	m.G0 = i
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK == 25529704 {
		goto T
	}
	O = N
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	q = Fn5120(m, O)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto V
	}
W:
	if q == 0 {
		goto X
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO != 25529704 {
		r = 0
		goto h
	}
	cO = *(*int64)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 24
	*(*uint32)(unsafe.Add(a, uint32(i)+12)) = uint32(cO)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bP
	ay = 3
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.StepsLeft = b - 1
	bS = Fn6433(m, bR, l0, i+12)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		Q = ay
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bT&16 == 0 {
		goto Y
	}
	aA = P
Z:
	Q = aA
l:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	r = Q
h:
	m.G0 = i + 16
	if r&1 != 0 {
		goto b
	}
	if r != 0 {
		f = r
		goto aa
	}
	cP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ag = cP
ab:
	if ag&-4294967296 == -489626271744 {
		goto ac
	}
	bW = m.G0
	d = bW - 16
	m.G0 = d
	ah = *(*int64)(unsafe.Add(a, uint32(ax)))
	if ah&-4294967296 == -498216206336 {
		goto ad
	}
	l = ah
ae:
	n = l & -4294967296
	if n != -541165879296 {
		goto af
	}
	m.StepsLeft = b - 1
	b1 = Fn1778(m, l0, base.I32_wrap_i64(l), 0)
	a = m.M
	b = m.StepsLeft
	j = b1
a:
	m.G0 = d + 16
	v = j
ag:
	if v == 0 {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ci&16 != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	aD = Fn5955(m, v, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aE
	if aD != 0 {
		goto m
	}
	aF = aE
	aG = 0
	aH = u
ai:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aF
	f = aG
aa:
	if f == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 0 {
		goto aj
	}
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cA == z {
		goto al
	}
	a1 = aI
	a2 = z
am:
	*(*int32)(unsafe.Add(a, uint32(a1+a2<<2))) = f
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cE + 1
g:
	a6 = ae + 1
	cR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if uint64(a6) < uint64(cR) {
		ae = a6
		goto P
	}
	goto E
Q:
	m.StepsLeft = b - 1
	bE = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto b
	}
	goto R
S:
	if a5 == -489626271744 {
		ag = af
		goto ab
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 538, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
T:
	bL = *(*int32)(unsafe.Add(a, uint32(N+16)))
	r = bL
	goto h
V:
	if O != q {
		O = q
		goto U
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 124, 0)
	a = m.M
	b = m.StepsLeft
	r = 3
	goto h
Y:
	m.StepsLeft = b - 1
	az = Fn5955(m, P, l0)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		Q = ay
		goto l
	}
	aA = az
	goto Z
ac:
	v = base.I32_wrap_i64(ag)
	goto ag
an:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[35])))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+1300))
	j = ch
	goto a
ao:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	j = 0
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bX
	m.StepsLeft = b - 1
	bY = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		goto ao
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	l = cQ
	goto ae
ap:
	if uint64(l) <= 18446743528248705023 {
		goto aq
	}
	if n <= -493921239041 {
		goto ar
	}
	if n != -493921239040 {
		goto as
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b6
	m.StepsLeft = b - 1
	b7 = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	j = b7
	goto a
af:
	if n != -489626271744 {
		goto ap
	}
	j = base.I32_wrap_i64(l)
	goto a
aq:
	m.StepsLeft = b - 1
	b2 = Fn1790(m, l0, base.F64_reinterpret_i64(l), 10)
	a = m.M
	b = m.StepsLeft
	j = b2
	goto a
n:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[35])))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+2112))
	j = cc
	goto a
ar:
	if n == -532575944704 {
		goto an
	}
	if n != -515396075520 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[35])))
	if base.I32_wrap_i64(l) != 0 {
		goto at
	}
	aB = 544
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+aB)))
	j = b5
	goto a
at:
	aB = 1876
	goto au
as:
	if n != -485331304448 {
		goto n
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, aC)
	a = m.M
	b = m.StepsLeft
	j = aC
	goto a
m:
	m.StepsLeft = b - 1
	ck = Fn7584(m, l0, e+-4)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aF = cl
	aG = ck
	aH = cm
	goto ai
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cj
	goto m
aj:
	R = aI
	S = z<<2 - 4
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	if f == g {
		goto g
	}
	aJ = 0
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cn != co {
		C = aJ
		goto o
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cp&8 != 0 {
		goto aw
	}
ax:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	aK = 1024
	aL = w & aK
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A&aK == 0 {
		goto ay
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A&64 != 0 {
		goto az
	}
	W = cw
aA:
	if aL != 0 {
		goto aB
	}
	if s == 0 {
		goto aC
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w&64 != 0 {
		goto aD
	}
	aV = cz
aE:
	X = aV
	Y = s - 1
	Z = W
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aY = base.B2i32(aW == aX)
	if aW != aX {
		B = aY
		goto i
	}
	aZ = 1
	if Y != 0 {
		X = X + 2
		Y = Y - aZ
		Z = Z + aZ
		goto aF
	}
	B = aY
i:
	x = B
e:
	C = x
o:
	if C == 0 {
		goto aG
	}
aH:
	if C != 0 {
		goto g
	}
	goto ak
aw:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cq&8 != 0 {
		C = aJ
		goto o
	}
	goto ax
ay:
	if aL == 0 {
		goto aI
	}
	if s == 0 {
		goto aJ
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w&64 != 0 {
		goto aK
	}
	aO = cu
aL:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A&64 != 0 {
		goto aM
	}
	aP = cv
aN:
	T = aP
	U = s - 1
	V = aO
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aS = base.B2i32(aQ == aR)
	if aQ != aR {
		B = aS
		goto i
	}
	aT = 1
	if U != 0 {
		T = T + 2
		U = U - aT
		V = V + aT
		goto aO
	}
	B = aS
	goto i
aI:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A&64 != 0 {
		goto aP
	}
	aM = cr
aQ:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w&64 != 0 {
		goto aR
	}
	aN = cs
aS:
	m.StepsLeft = b - 1
	ct = Fn1011(m, aM, aN, s<<1)
	a = m.M
	b = m.StepsLeft
	x = base.B2i32(ct == 0)
	goto e
aP:
	aM = f + 8
	goto aQ
aR:
	aN = g + 8
	goto aS
aJ:
	x = 1
	goto e
aK:
	aO = g + 8
	goto aL
aM:
	aP = f + 8
	goto aN
az:
	W = f + 8
	goto aA
aB:
	cx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w&64 != 0 {
		goto aT
	}
	aU = cx
aU:
	m.StepsLeft = b - 1
	cy = Fn1011(m, W, aU, s)
	a = m.M
	b = m.StepsLeft
	x = base.B2i32(cy == 0)
	goto e
aT:
	aU = g + 8
	goto aU
aC:
	x = 1
	goto e
aD:
	aV = g + 8
	goto aE
aG:
	a0 = 4
	if S != 0 {
		R = R + a0
		S = S - a0
		goto av
	}
	goto aH
al:
	m.StepsLeft = b - 1
	cB = Fn11117(m, l2, 16, 64)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a1 = cD
	a2 = cC
	goto am
}
func Fn7624(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aH, b, aI, N, O, P, aJ, aK, q, aL, r, aM, aN, aO, Q, R int32
	var aP, s, aQ, aR, S, aS, aT, t, e, aU, T, U, aV, u, V, aW int32
	var k, l, aX, v, aY, aZ, a0, a1, a2, a3, a4, a5, a6, W, a7, X int32
	var Y, Z, aa, a8, a9, ba, w, x, ab, ac, ad, ae, af, y, ag, ah int32
	var ai, z, bb, bc, bd, f, aj, n, be, d, bf, bg, bh, ak, bi, bj int32
	var bk, bl, bm, al, am, g, bn, h, j, bo, bp, A, an, ao, B, ap int32
	var aq, ar, as, at, bq, au, av, br, aw, bs, C, D, bt, bu, ax, bv int32
	var E, ay, F, bw, bx, by, G, i, az, H, bz, aA, bA, aB, o, bB int32
	var bC, p, bD, bE, bF, I, bG, bH int32
	var aC, aD, aE, J, K, aF, bI, aG, L, bJ, bK int64
	aH = m.G0
	b = aH - 96
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(aI-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	O = 12
	P = l0 + O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aC = *(*int64)(unsafe.Add(a, uint32(N+32)))
	aD = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	if aC&-4294967296 == aD {
		goto j
	}
	q = base.I32_wrap_i64(aC)
	if q == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn7638(m, b+32, q, 8537536)
	a = m.M
	c = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aL != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	m.StepsLeft = c - 1
	aM = Fn7639(m, l0, b+20, b+72)
	a = m.M
	c = m.StepsLeft
	if aM == r {
		p = r
		goto k
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+73)))
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(aO)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	m.StepsLeft = c - 1
	R = Fn1190(m, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	if R != 0 {
		goto q
	}
	o = 0
e:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	p = o
k:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	if p == 0 {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bF-16))) = base.I64_extend_i32_u(p) | -498216206336
	I = 1
l:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	m.G0 = b + 96
	m.StepsLeft = c
	return I
s:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 754974720
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(a9)
	ba = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ba)
	if Q != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	m.StepsLeft = c - 1
	w = Fn10780(m, b+32, 1, b+24)
	a = m.M
	c = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 7 {
		goto w
	}
	ab = 4
x:
	ac = 0
	if ac < x {
		goto y
	}
	ad = ac
z:
	switch ad - 1 {
	case 0, 2:
		goto A
	case 1:
		goto B
	case 3:
		goto C
	default:
	}
	af = 0
	if x <= af {
		goto D
	}
	y = af
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 8589934591
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 52
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	if y == ag {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ah == 0 {
		goto a
	}
	ai = b + 48
	m.StepsLeft = c - 1
	z = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, w, ai, b+24)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if z == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < bb {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bc == 0 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 1
	f = z
	K = 0
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aj = 8537536
	n = 0
	be = m.G0
	d = be - 48
	m.G0 = d
	if 0|base.B2i32(f == n) != 0 {
		g = n
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if bf == 0 {
		g = n
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bg == 0 {
		g = n
		goto d
	}
	m.StepsLeft = c - 1
	bh = Fn1018(m, aj)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ak = Fn1018(m, f)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aj
	aF = base.I64_extend_i32_u(f) | base.I64_extend_i32_u(ak)<<32
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	bI = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(d))) = aF
	m.StepsLeft = c - 1
	Fn8650(m, d+36, d+8, d)
	a = m.M
	c = m.StepsLeft
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if bi == 1 {
		goto G
	}
	m.StepsLeft = c - 1
	bk = Fn8657(m, f, ak)
	a = m.M
	c = m.StepsLeft
	if bk != 0 {
		am = f
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if bm&1 != 0 {
		goto H
	}
	al = 0
I:
	g = al
d:
	m.G0 = d + 48
	if g == 0 {
		goto J
	}
	m.StepsLeft = c - 1
	bn = Fn1018(m, g)
	a = m.M
	c = m.StepsLeft
	aG = K | base.I64_extend_i32_u(bn)
	L = base.I64_extend_i32_u(g) << 32
K:
	h = base.I32_wrap_i64(int64(uint64(L) >> 32))
	j = base.I32_wrap_i64(aG)
	switch j - 7 {
	case 0:
		goto L
	default:
	case 5:
		goto M
	}
n:
	A = 0
	if uint32(j) <= 2 {
		goto N
	}
	if uint32(j) < 1073741823 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bq + au
	av = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, av)
	a = m.M
	c = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = br - au
	D = av
O:
	if D == 0 {
		G = A
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(D) | -489626271744
	m.StepsLeft = c - 1
	bt = Fn1173(m, l0, b - -64, b+24)
	a = m.M
	c = m.StepsLeft
	if bt == 0 {
		G = A
		goto f
	}
o:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bu == 0 {
		goto P
	}
Q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	bv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(bv)))
	if E == ax {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ay == 0 {
		goto a
	}
	m.StepsLeft = c - 1
	F = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, E, ai, b+24)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	if F == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < bw {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if bx == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 1
	f = F
	K = L
	goto F
p:
	s = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	S = Fn5972(m, l0, q, aQ, aR, s)
	a = m.M
	c = m.StepsLeft
	if S == s {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(S) | -489626271744
	t = 0
	m.StepsLeft = c - 1
	e = Fn1181(m, l0, 1, t, t)
	a = m.M
	c = m.StepsLeft
	if e == t {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = aU - 16
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if 2 <= uint32(U) {
		goto S
	}
	X = T
T:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int64)(unsafe.Add(a, uint32(b+88)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = J
	if uint64(J) < 18446743571198377984 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(J)&-1048576)))
	if Z == 0 {
		goto g
	}
	aa = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(Y-16)))
	m.StepsLeft = c - 1
	Fn1174(m, Z, e, aa, int32(uint32(a8)>>21), aa)
	a = m.M
	c = m.StepsLeft
g:
	p = e
	goto k
R:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	I = s
	goto l
S:
	aV = m.G1
	u = 8
	V = U - 1
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int64)(unsafe.Add(a, uint32(aW+u)))
	if uint64(aE) < 18446743571198377984 {
		goto c
	}
	k = base.I32_wrap_i64(aE)
	l = k & -1048576
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if aX != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aY == 0 {
		goto c
	}
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(aZ)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if a0 == 1 {
		goto V
	}
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[27])))
	m.StepsLeft = c - 1
	Fn3508(m, a4, k, a6)
	a = m.M
	c = m.StepsLeft
c:
	W = V - 1
	if W != 0 {
		u = u + 8
		V = W
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = a7 - 16
	goto T
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(aV+172)))
	if a2 != a3 {
		goto c
	}
	goto W
u:
	base.MemoryCopy(m, b+32|4, b+68, Q)
	goto v
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ae = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, ae, 1)
	a = m.M
	c = m.StepsLeft
	o = ae
	goto e
B:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	o = 0
	goto e
w:
	ab = 2
	goto x
y:
	ad = ab
	goto z
D:
	y = w
	goto E
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if i == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if az != 0 {
		goto X
	}
	if i == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
h:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G != 0 {
		goto Y
	}
	aB = 0
Z:
	o = aB
	goto e
a:
	G = 1
	goto f
m:
	g = am
	goto d
G:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	am = bj
	goto m
H:
	al = bl
	goto I
J:
	aG = K
	L = 4294967296
	goto K
M:
	bJ = *(*int64)(unsafe.Add(a, uint32(h)))
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(h+8))))
	if bJ^3270573672907961193|(bK^1634953074) == 0 {
		goto o
	}
	goto n
L:
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(h+3)))
	if bo^1634497385|(bp^1667853665) != 0 {
		goto n
	}
	goto o
i:
	D = C
	goto O
b:
	m.StepsLeft = c - 1
	bs = Fn5977(m, l0, h, j, A)
	a = m.M
	c = m.StepsLeft
	C = bs
	goto i
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[37])))
	if aw != 0 {
		C = aw
		goto i
	}
	goto b
N:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		goto aa
	}
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[38])))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if j == 1 {
		goto ab
	}
	if base.I32_extend8_s(B) < 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[39]))))
	if ap == 255 {
		goto b
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	if aq < 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[39]))))
	if ar == 255 {
		goto b
	}
	as = ao + ap<<8 + ar<<2
ac:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto b
	}
	C = at
	goto i
ab:
	as = ao + B<<2 + 16384
	goto ac
P:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 8589934591
	goto Q
X:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(H == 0)|base.B2i32(H == 25542640) != 0 {
		goto ad
	}
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = bz
ae:
	m.StepsLeft = c - 1
	m.T0[aA].(func(*base.Module, int32))(m, i)
	a = m.M
	c = m.StepsLeft
	goto h
ad:
	aA = az
	goto ae
Y:
	aB = bA
	goto Z
r:
	I = 0
	goto l
}
func Fn7705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, aQ, b, aR, A, k, T, U, V, aS, aT, aU, aV, aW, W, B int32
	var aX, X, aY, Y, Z, n, aZ, C, a0, l, a1, aa, ab, u, a2, D int32
	var ac, a3, p, v, a4, E, a5, a6, a7, a8, a9, ba, bb, bc, bd, ad int32
	var be, ae, bf, F, G, H, I, af, bg, bh, ag, ah, ai, aj, bi, J int32
	var bj, bk, ak, w, q, al, r, x, bl, K, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, d, am, o, an, bw, bx, ao, L, N, O, ap, by int32
	var bz, bA, bB, bC, s, P, aq, bD, ar, Q, as, bE, bF, t, bG, bH int32
	var bI, bJ, g, at, au, bK, av, bL, bM, bN, h, aw, ax, bO, ay, bP int32
	var bQ, bR, i, az, aA, bS, aB, R, bT, bU, bV, bW, bX, j, f, e int32
	var bY, bZ, y, b0, b1, aC, b2, b3, aD int32
	var b4, aE, aF, S, aG, aH, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, aI, aJ, aK, aL, cg, aM, ch, ci, cj, ck, cl, cm, cn, aN, aO int64
	var co int64
	var aP float64
	z = 0
	aQ = m.G0
	b = aQ - 144
	m.G0 = b
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b4 != -506806140923 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = b + 56
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	T = b - -64
	U = l2 + 16
	V = *(*int32)(unsafe.Add(a, uint32(U+l1<<3)))
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V != aS {
		goto m
	}
	W = A
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	aX = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	m.StepsLeft = c - 1
	X = Fn6851(m, l0, 25532912, T, b+80)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	if X == B {
		y = z
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 84
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25380808
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 | 1
	Y = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	if l1 != 0 {
		goto o
	}
	Z = 8637704
p:
	n = b + 92
	m.StepsLeft = c - 1
	aZ = Fn7583(m, l0, Z, n)
	a = m.M
	c = m.StepsLeft
	if aZ != 0 {
		goto q
	}
	J = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25380808
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y != ak {
		goto s
	}
t:
	if J == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(J) | -498216206336
	q = 0
	al = w + 16
	aF = *(*int64)(unsafe.Add(a, uint32(al)))
	if uint64(aF) < 18446743571198377984 {
		goto c
	}
	r = base.I32_wrap_i64(aF)
	x = r & -1048576
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if bl != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	if bm == 0 {
		goto c
	}
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(bn)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if bo == 1 {
		goto u
	}
v:
	bt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu<<2)+uint32(_consts[27])))
	m.StepsLeft = c - 1
	Fn3508(m, bt, r, bv)
	a = m.M
	c = m.StepsLeft
c:
	S = *(*int64)(unsafe.Add(a, uint32(b+80)))
	*(*int64)(unsafe.Add(a, uint32(al))) = S
	if uint64(S) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(S)&-1048576)))
	if d == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if am != w {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(q) < uint32(o) {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+196))
	ao = bx + o
	if uint32(ao) < uint32(q) {
		goto i
	}
	L = 1
	N = ao
x:
	if uint32(q) < uint32(o) {
		goto y
	}
	O = o
z:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = O
	if uint32(L) < uint32(N) {
		goto A
	}
	ap = L
B:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ap - O
C:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+83)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+102)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 6
	if uint32(l1) < 2 {
		goto j
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	aH = aG & -4294967296
	if aH == -523986010112 {
		goto j
	}
	if aH == -498216206336 {
		goto D
	}
	P = l2 + 24
	b5 = *(*int64)(unsafe.Add(a, uint32(P)))
	if b5&-17179869184 == -532575944704 {
		goto E
	}
	m.StepsLeft = c - 1
	bD = Fn6871(m, l0, P)
	a = m.M
	c = m.StepsLeft
	ar = bD
F:
	Q = ar
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	if Q == 0 {
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25530196
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 2
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	t = b + 40
	m.StepsLeft = c - 1
	bG = Fn7685(m, l0, t, bF+1032, b+8, 540, b+76)
	a = m.M
	c = m.StepsLeft
	if bG == 0 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[35])))
	bJ = m.G0
	g = bJ - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 25532632
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 2
	b7 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = b7
	m.StepsLeft = c - 1
	at = Fn7685(m, l0, t, bI+1888, g+8, 540, g+28)
	a = m.M
	c = m.StepsLeft
	if at != 0 {
		goto I
	}
J:
	m.G0 = g + 32
	if at == 0 {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[35])))
	bN = m.G0
	h = bN - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 25532652
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 4
	b8 = *(*int64)(unsafe.Add(a, uint32(h)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b8
	m.StepsLeft = c - 1
	aw = Fn7685(m, l0, t, bM+1288, h+8, 540, h+28)
	a = m.M
	c = m.StepsLeft
	if aw != 0 {
		goto K
	}
L:
	m.G0 = h + 32
	if aw == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[35])))
	bR = m.G0
	i = bR - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 25532688
	b9 = *(*int64)(unsafe.Add(a, uint32(i)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b9
	m.StepsLeft = c - 1
	az = Fn7685(m, l0, t, bQ+212, i+8, 540, i+28)
	a = m.M
	c = m.StepsLeft
	if az != 0 {
		goto M
	}
N:
	m.G0 = i + 32
	if az == 0 {
		goto e
	}
	R = 0
	bT = int32(*(*int8)(unsafe.Add(a, uint32(b)+101)))
	m.StepsLeft = c - 1
	bU = Fn7682(m, l0, b+80, t, R, 3, bT)
	a = m.M
	c = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	if bU == R {
		y = R
		goto g
	}
	ca = int64(*(*int8)(unsafe.Add(a, uint32(b)+101)))
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	cc = int64(*(*int8)(unsafe.Add(a, uint32(b)+102)))
	aJ = ca << 41
	aK = cb << 40
	aL = cc << 43
O:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = b + 80
	f = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(f) <= 99 {
		goto P
	}
	if uint32(f) <= 999 {
		goto Q
	}
	if uint32(f) <= 2499 {
		goto R
	}
	if f == 2500 {
		goto S
	}
	if f == 5000 {
		goto T
	}
f:
	e = 25531806
a:
	cg = int64(*(*int8)(unsafe.Add(a, uint32(j)+4)))
	aM = 16
	ch = int64(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	ci = int64(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	cj = int64(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	ck = int64(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(j)+8)))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	cn = int64(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	aN = cg<<(uint(aM)%64) + 65536 | (ch<<9 + 512 | (base.I64_extend_i32_s((e-25531776)>>1) | (ci<<4 - aM))) | cj<<23 | ck<<28 | cl<<33 | cm<<37 | cn<<39 | aK | aJ | aL
	aP = base.F64_reinterpret_i64(aN)
	if base.F64_ne(aP, aP) != 0 {
		goto U
	}
	aO = aN
V:
	*(*int64)(unsafe.Add(a, uint32(bX+24))) = aO
	co = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = co | -498216206336
	y = 1
g:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	aC = y
W:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	aD = aC
X:
	m.G0 = b + 144
	m.StepsLeft = c
	return aD
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8446089
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+16, 1)
	a = m.M
	c = m.StepsLeft
	aD = z
	goto X
m:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	m.StepsLeft = c - 1
	aT = Fn6852(m, l0, b+88, 56, T)
	a = m.M
	c = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	if aT == 0 {
		aC = z
		goto W
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	W = aW
	goto n
o:
	Z = U
	goto p
q:
	C = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = c - 1
	l = Fn1181(m, l0, a0, C, C)
	a = m.M
	c = m.StepsLeft
	if l == C {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aa = a1 - 16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	u = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(u) < uint32(ab) {
		goto Y
	}
	ae = aa
Z:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = u
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bf == 0 {
		goto k
	}
	F = 0
	G = F
	H = F
	I = F
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(af-16)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bh+G)))
	*(*int64)(unsafe.Add(a, uint32(af+H))) = base.I64_extend_i32_u(ag) | -489626271744
	ah = *(*int32)(unsafe.Add(a, uint32(ag&-1048576)))
	if ah != 0 {
		goto ab
	}
ac:
	aj = I + 1
	bi = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aj) < uint32(bi) {
		G = G + 4
		H = H + 8
		I = aj
		goto aa
	}
k:
	J = l
	goto r
Y:
	a2 = m.G1
	D = u << 3
	ac = ab - u
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aE = *(*int64)(unsafe.Add(a, uint32(a3+D)))
	if uint64(aE) < 18446743571198377984 {
		goto d
	}
	p = base.I32_wrap_i64(aE)
	v = p & -1048576
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a4 != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)+32))
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if a5 == 0 {
		goto d
	}
	a6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(a6)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if a7 == 1 {
		goto ae
	}
af:
	bb = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[27])))
	m.StepsLeft = c - 1
	Fn3508(m, bb, p, bd)
	a = m.M
	c = m.StepsLeft
d:
	ad = ac - 1
	if ad != 0 {
		D = D + 8
		ac = ad
		goto ad
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ae = be - 16
	goto Z
ae:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+68))
	ba = *(*int32)(unsafe.Add(a, uint32(a2+172)))
	if a9 != ba {
		goto d
	}
	goto af
ab:
	ai = 1
	m.StepsLeft = c - 1
	Fn1174(m, ah, l, ai, I+int32(uint32(bg)>>21), ai)
	a = m.M
	c = m.StepsLeft
	goto ac
s:
	m.StepsLeft = c - 1
	Fn1062(m, ak)
	a = m.M
	c = m.StepsLeft
	goto t
h:
	y = 0
	goto g
u:
	bp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br+172)))
	if bq != bs {
		goto c
	}
	goto v
ag:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto C
i:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if by != 1 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if bz != 0 {
		goto b
	}
	if am != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = w
	bB = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bB) < uint32(bC) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto b
w:
	an = 1
	if uint32(an) < uint32(o) {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+196))
	L = an
	N = bw + o
	goto x
y:
	O = q
	goto z
A:
	ap = N
	goto B
ah:
	m.StepsLeft = c - 1
	bA = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if bA == 0 {
		goto ag
	}
	goto ai
e:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	goto h
j:
	cd = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+95)) = cd
	ce = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cf
	aI = 0
	aJ = aI
	aK = 0
	aL = aI
	goto O
D:
	Q = base.I32_wrap_i64(aG)
	goto G
E:
	aq = 0
	m.StepsLeft = c - 1
	Fn6734(m, l0, P, aq)
	a = m.M
	c = m.StepsLeft
	ar = aq
	goto F
I:
	au = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(au) <= 1 {
		goto aj
	}
	av = 0
ak:
	*(*uint8)(unsafe.Add(a, uint32(b+100))) = uint8(av)
	goto J
aj:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[72]))))
	av = bK
	goto ak
K:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if uint32(ax) <= 3 {
		goto al
	}
	ay = 0
am:
	*(*uint8)(unsafe.Add(a, uint32(b+101))) = uint8(ay)
	goto L
al:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[73]))))
	ay = bO
	goto am
M:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if uint32(aA) <= 1 {
		goto an
	}
	aB = 0
ao:
	*(*uint8)(unsafe.Add(a, uint32(b+102))) = uint8(aB)
	goto N
an:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[74]))))
	aB = bS
	goto ao
T:
	e = 25531804
	goto a
S:
	e = 25531802
	goto a
ap:
	e = 25531798
	goto a
aq:
	e = 25531794
	goto a
ar:
	e = 25531790
	goto a
as:
	e = 25531788
	goto a
at:
	e = 25531786
	goto a
au:
	e = 25531784
	goto a
av:
	e = 25531782
	goto a
aw:
	e = 25531780
	goto a
ax:
	e = 25531778
	goto a
P:
	switch f - 1 {
	case 0:
		e = 25531776
		goto a
	case 1:
		goto ax
	default:
		goto f
	case 4:
		goto aw
	case 9:
		goto av
	case 19:
		goto au
	case 24:
		goto at
	case 49:
		goto as
	}
Q:
	if uint32(f) <= 249 {
		goto ay
	}
	if f == 250 {
		goto aq
	}
	if f != 500 {
		goto f
	}
	e = 25531796
	goto a
ay:
	if f == 100 {
		goto ar
	}
	if f != 200 {
		goto f
	}
	e = 25531792
	goto a
R:
	if f == 1000 {
		goto ap
	}
	if f != 2000 {
		goto f
	}
	e = 25531800
	goto a
U:
	aO = 9221120237041090560
	goto V
}
func Fn7708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, aW, b, aX, C, h, aa, ab, ac, aY, aZ, a0, a1, a2, ad, D int32
	var a3, ae, a4, af, ag, k, a5, E, a6, i, a7, ah, ai, t, a8, F int32
	var aj, a9, o, u, ba, G, bb, bc, bd, be, bf, bg, bh, bi, bj, ak int32
	var bk, al, bl, H, I, J, K, am, bm, bn, an, ao, ap, aq, bo, L int32
	var bp, bq, ar, v, p, as, q, w, br, N, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, d, at, l, au, bC, bD, av, O, P, Q, aw, bE int32
	var bF, bG, bH, bI, R, ax, bJ, ay, S, az, bK, bL, x, aA, bM, y int32
	var bN, bO, aB, z, r, aC, s, A, bP, T, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, e, aD, n, aE, b0, b1, aF, U, V, W, aG, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, f, aH, aI, ca, aJ, cb, cc, cd, g int32
	var aK, aL, ce, aM, cf, cg, ch, ci, cj, ck, aN, cl, cm, cn, co, cp int32
	var cq, j, cr, cs, aO, ct, cu, aP int32
	var cv, aQ, aR, X, aS, aT, aU, cw, cx, aV, Y, cy, cz, Z int64
	B = 0
	aW = m.G0
	b = aW - 144
	m.G0 = b
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cv != -506806140923 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = b + 60
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	aa = b + 68
	ab = l2 + 16
	ac = *(*int32)(unsafe.Add(a, uint32(ab+l1<<3)))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac != aY {
		goto m
	}
	ad = C
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	a3 = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	m.StepsLeft = c - 1
	ae = Fn6851(m, l0, 25532936, aa, b+80)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	if ae == D {
		j = B
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 84
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25380808
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 | 1
	af = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	if l1 != 0 {
		goto o
	}
	ag = 8637704
p:
	k = b + 92
	m.StepsLeft = c - 1
	a5 = Fn7583(m, l0, ag, k)
	a = m.M
	c = m.StepsLeft
	if a5 != 0 {
		goto q
	}
	L = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25380808
	bp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af != ar {
		goto s
	}
t:
	if L == 0 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(L) | -498216206336
	p = 0
	as = v + 16
	aR = *(*int64)(unsafe.Add(a, uint32(as)))
	if uint64(aR) < 18446743571198377984 {
		goto d
	}
	q = base.I32_wrap_i64(aR)
	w = q & -1048576
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if br != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if bs == 0 {
		goto d
	}
	bt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(bt)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto d
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if bu == 1 {
		goto v
	}
w:
	bz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA<<2)+uint32(_consts[27])))
	m.StepsLeft = c - 1
	Fn3508(m, bz, q, bB)
	a = m.M
	c = m.StepsLeft
d:
	X = *(*int64)(unsafe.Add(a, uint32(b+80)))
	*(*int64)(unsafe.Add(a, uint32(as))) = X
	if uint64(X) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(X)&-1048576)))
	if d == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if at != v {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(p) < uint32(l) {
		goto x
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+196))
	av = bD + l
	if uint32(av) < uint32(p) {
		goto g
	}
	O = 1
	P = av
y:
	if uint32(p) < uint32(l) {
		goto z
	}
	Q = l
A:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = Q
	if uint32(O) < uint32(P) {
		goto B
	}
	aw = O
C:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aw - Q
D:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 2
	aS = -541165879294
	if uint32(l1) < 2 {
		Z = aS
		goto i
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	aU = aT & -4294967296
	if aU == -523986010112 {
		Z = aS
		goto i
	}
	if aU == -498216206336 {
		goto E
	}
	R = l2 + 24
	cw = *(*int64)(unsafe.Add(a, uint32(R)))
	if cw&-17179869184 == -532575944704 {
		goto F
	}
	m.StepsLeft = c - 1
	bJ = Fn6871(m, l0, R)
	a = m.M
	c = m.StepsLeft
	ay = bJ
G:
	S = ay
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	if S == 0 {
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25530196
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	cx = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	x = b + 88
	aA = b + 72
	m.StepsLeft = c - 1
	bM = Fn7685(m, l0, x, bL+1032, b+8, 540, aA)
	a = m.M
	c = m.StepsLeft
	if bM == 0 {
		goto J
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 24
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN
	m.StepsLeft = c - 1
	bO = Fn7687(m, l0, x, 6, b+36)
	a = m.M
	c = m.StepsLeft
	if bO == y {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aB != 0 {
		goto K
	}
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[35])))
	b9 = m.G0
	f = b9 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25532740
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 3
	cy = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cy
	m.StepsLeft = c - 1
	aH = Fn7685(m, l0, x, b8+1740, f+8, 540, f+28)
	a = m.M
	c = m.StepsLeft
	if aH != 0 {
		goto M
	}
N:
	m.G0 = f + 32
	if aH == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[35])))
	cd = m.G0
	g = cd - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 25532772
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 2
	cz = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cz
	m.StepsLeft = c - 1
	aK = Fn7685(m, l0, x, cc+1308, g+8, 540, g+28)
	a = m.M
	c = m.StepsLeft
	if aK != 0 {
		goto O
	}
P:
	m.G0 = g + 32
	cf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	if aK == 0 {
		j = y
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Z = base.I64_extend_i32_u(cj|ck<<2) | -541165879296
i:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(aN+32))) = Z
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aN) | -498216206336
	j = 1
a:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	aO = j
Q:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	aP = aO
R:
	m.G0 = b + 144
	m.StepsLeft = c
	return aP
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8430264
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+16, 1)
	a = m.M
	c = m.StepsLeft
	aP = B
	goto R
m:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	m.StepsLeft = c - 1
	aZ = Fn6852(m, l0, b+88, 57, aa)
	a = m.M
	c = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if aZ == 0 {
		aO = B
		goto Q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = a2
	goto n
o:
	ag = ab
	goto p
q:
	E = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = c - 1
	i = Fn1181(m, l0, a6, E, E)
	a = m.M
	c = m.StepsLeft
	if i == E {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ah = a7 - 16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(t) < uint32(ai) {
		goto S
	}
	al = ah
T:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = t
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bl == 0 {
		goto k
	}
	H = 0
	I = H
	J = H
	K = H
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(am-16)))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bn+I)))
	*(*int64)(unsafe.Add(a, uint32(am+J))) = base.I64_extend_i32_u(an) | -489626271744
	ao = *(*int32)(unsafe.Add(a, uint32(an&-1048576)))
	if ao != 0 {
		goto V
	}
W:
	aq = K + 1
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(aq) < uint32(bo) {
		I = I + 4
		J = J + 8
		K = aq
		goto U
	}
k:
	L = i
	goto r
S:
	a8 = m.G1
	F = t << 3
	aj = ai - t
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int64)(unsafe.Add(a, uint32(a9+F)))
	if uint64(aQ) < 18446743571198377984 {
		goto e
	}
	o = base.I32_wrap_i64(aQ)
	u = o & -1048576
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if ba != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if bb == 0 {
		goto e
	}
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(bc)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto e
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if bd == 1 {
		goto Y
	}
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi<<2)+uint32(_consts[27])))
	m.StepsLeft = c - 1
	Fn3508(m, bh, o, bj)
	a = m.M
	c = m.StepsLeft
e:
	ak = aj - 1
	if ak != 0 {
		F = F + 8
		aj = ak
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = bk - 16
	goto T
Y:
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+68))
	bg = *(*int32)(unsafe.Add(a, uint32(a8+172)))
	if bf != bg {
		goto e
	}
	goto Z
V:
	ap = 1
	m.StepsLeft = c - 1
	Fn1174(m, ao, i, ap, K+int32(uint32(bm)>>21), ap)
	a = m.M
	c = m.StepsLeft
	goto W
s:
	m.StepsLeft = c - 1
	Fn1062(m, ar)
	a = m.M
	c = m.StepsLeft
	goto t
u:
	j = 0
	goto a
v:
	bv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+68))
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx+172)))
	if bw != by {
		goto d
	}
	goto w
aa:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto D
g:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if bE != 1 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v&-1048576)))
	if bF != 0 {
		goto b
	}
	if at != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = v
	bH = *(*int32)(unsafe.Add(a, uint32(d)+172))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(bH) < uint32(bI) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto b
x:
	au = 1
	if uint32(au) < uint32(l) {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+196))
	O = au
	P = bC + l
	goto y
z:
	Q = p
	goto A
B:
	aw = P
	goto C
ab:
	m.StepsLeft = c - 1
	bG = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if bG == 0 {
		goto aa
	}
	goto ac
j:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	co = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	j = y
	goto a
J:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	j = 0
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	j = 0
	goto a
E:
	S = base.I32_wrap_i64(aT)
	goto H
F:
	ax = 0
	m.StepsLeft = c - 1
	Fn6734(m, l0, R, ax)
	a = m.M
	c = m.StepsLeft
	ay = ax
	goto G
K:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(aB) | -489626271744
	r = 1
	aC = z + 24
	aV = *(*int64)(unsafe.Add(a, uint32(aC)))
	if uint64(aV) < 18446743571198377984 {
		goto f
	}
	s = base.I32_wrap_i64(aV)
	A = s & -1048576
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if bP != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(A)+32))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+8))))
	if bQ == 0 {
		goto f
	}
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(bR)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto f
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if bS == 1 {
		goto ad
	}
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY<<2)+uint32(_consts[27])))
	m.StepsLeft = c - 1
	Fn3508(m, bX, s, bZ)
	a = m.M
	c = m.StepsLeft
f:
	Y = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = Y
	if uint64(Y) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y)&-1048576)))
	if e == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aD != z {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(r) < uint32(n) {
		goto af
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aF = b1 + n
	if uint32(aF) < uint32(r) {
		goto h
	}
	U = 2
	V = aF
ag:
	if uint32(r) < uint32(n) {
		goto ah
	}
	W = n
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = W
	if uint32(U) < uint32(V) {
		goto aj
	}
	aG = U
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aG - W
al:
	goto L
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+68))
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV+172)))
	if bU != bW {
		goto f
	}
	goto ae
am:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto al
h:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if b2 != 1 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if b3 != 0 {
		goto c
	}
	if aD != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = z
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(b5) < uint32(b6) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto c
af:
	aE = 2
	if uint32(aE) < uint32(n) {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	U = aE
	V = b0 + n
	goto ag
ah:
	W = r
	goto ai
aj:
	aG = V
	goto ak
an:
	m.StepsLeft = c - 1
	b4 = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if b4 == 0 {
		goto am
	}
	goto ao
M:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(aI) <= 2 {
		goto ap
	}
	aJ = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aJ
	goto N
ap:
	ca = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[75])))
	aJ = ca
	goto aq
O:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if uint32(aL) <= 1 {
		goto ar
	}
	aM = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aM
	goto P
ar:
	ce = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[76])))
	aM = ce
	goto as
}
func Fn8034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, b, w, o, P, p, Q, R, x, y, S, e, q, T, U, V int32
	var W, X, Y, r, f, g, z, Z, A, B, C, D, aa, ab, ac, ad int32
	var ae, j, af, ag, ah, ai, E, d, aj, ak, k int32
	var al, l, n, F, G, h, am int64
	var H, an, s, I, ao, t, u, J, ap, v, i, K, L, N float64
	O = m.G0
	b = O - 112
	m.G0 = b
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al != -506806140923 {
		goto h
	}
	w = l2 + 16
	if l1 != 0 {
		goto i
	}
	o = 8637704
j:
	l = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(l) <= 18446743536838639615 {
		goto k
	}
	m.StepsLeft = c - 1
	P = Fn1672(m, l0, o, b+56)
	a = m.M
	c = m.StepsLeft
	if P == 0 {
		goto l
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+56))
	s = an
m:
	if uint64(base.I64_reinterpret_f64(s)&9223372036854775807) < 9218868437227405312 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8488334
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b, 1)
	a = m.M
	c = m.StepsLeft
l:
	k = 0
e:
	m.G0 = b + 112
	m.StepsLeft = c
	return k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8399368
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+48, 1)
	a = m.M
	c = m.StepsLeft
	k = 0
	goto e
n:
	if uint32(l1) <= 1 {
		goto o
	}
	p = l2 + 24
p:
	n = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(n) <= 18446743536838639615 {
		goto q
	}
	m.StepsLeft = c - 1
	Q = Fn1672(m, l0, p, b+56)
	a = m.M
	c = m.StepsLeft
	if Q == 0 {
		goto r
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+56))
	t = ao
s:
	if uint64(base.I64_reinterpret_f64(t)&9223372036854775807) < 9218868437227405312 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8399302
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+16, 1)
	a = m.M
	c = m.StepsLeft
r:
	k = 0
	goto e
i:
	o = w
	goto j
k:
	if uint64(l) < 18446743528248705024 {
		goto u
	}
	H = base.F64_convert_i32_s(base.I32_wrap_i64(l))
v:
	s = H
	goto m
u:
	H = base.F64_reinterpret_i64(l)
	goto v
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + x | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	u = float64(1972)
	if uint32(l1) < 3 {
		i = u
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	G = F & -4294967296
	if G == -523986010112 {
		goto f
	}
	if G != -489626271744 {
		goto w
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+88)) = uint32(F)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 24
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	m.StepsLeft = c - 1
	U = Fn7777(m, l0, b+88, b+72)
	a = m.M
	c = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if U != 0 {
		goto f
	}
	d = 0
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	k = d
	goto e
o:
	p = 8637704
	goto p
q:
	if uint64(n) < 18446743528248705024 {
		goto x
	}
	I = base.F64_convert_i32_s(base.I32_wrap_i64(n))
y:
	t = I
	goto s
x:
	I = base.F64_reinterpret_i64(n)
	goto y
b:
	K = float64(0)
	L = base.F64_add(base.F64_trunc(s), K)
	N = base.F64_add(base.F64_trunc(t), K)
	m.StepsLeft = c - 1
	Y = Fn7798(m, l0, i, L, N)
	a = m.M
	c = m.StepsLeft
	if Y == 0 {
		goto z
	}
	r = base.I32_trunc_sat_f64_s(N)
	f = base.I32_trunc_sat_f64_s(L)
	g = base.I32_trunc_sat_f64_s(i)
	if uint32(g+271820) < 547580 {
		goto c
	}
	if g < 0 {
		goto A
	}
	if g != 275760 {
		goto d
	}
	if f == 9 {
		goto B
	}
	z = base.B2i32(f < 10)
C:
	if z != 0 {
		goto c
	}
d:
	E = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 759, E, 1)
	a = m.M
	c = m.StepsLeft
	d = E
	goto a
f:
	if l1 == 3 {
		i = u
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if h&-4294967296 == -523986010112 {
		i = u
		goto b
	}
	if uint64(h) <= 18446743536838639615 {
		goto D
	}
	m.StepsLeft = c - 1
	X = Fn1672(m, l0, l2+40, b+80)
	a = m.M
	c = m.StepsLeft
	if X == 0 {
		goto E
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+80))
	v = ap
F:
	if uint64(base.I64_reinterpret_f64(v)&9223372036854775807) < 9218868437227405312 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8464644
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+32, 1)
	a = m.M
	c = m.StepsLeft
E:
	d = 0
	goto a
w:
	y = 0
	S = m.G0
	e = S - 16
	m.G0 = e
	m.StepsLeft = c - 1
	q = Fn6416(m, l0, y, l2+32, 25355324)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto H
	}
I:
	m.G0 = e + 16
	d = y
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	m.StepsLeft = c - 1
	Fn1071(m, l0, 53, e)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	goto I
G:
	i = base.F64_add(base.F64_trunc(v), float64(0))
	goto b
D:
	if uint64(h) < 18446743528248705024 {
		goto J
	}
	J = base.F64_convert_i32_s(base.I32_wrap_i64(h))
K:
	v = J
	goto F
J:
	J = base.F64_reinterpret_i64(h)
	goto K
z:
	d = 0
	goto a
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = b + 100
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	C = b + 108
	D = *(*int32)(unsafe.Add(a, uint32(w+l1<<3)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D != aa {
		goto L
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ae = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	m.StepsLeft = c - 1
	j = Fn6851(m, l0, 25540512, C, b+80)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		goto M
	}
N:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	d = 0
	goto a
B:
	if 14 <= r {
		goto d
	}
	goto c
O:
	if r <= 18 {
		goto d
	}
	goto c
A:
	if g != -271821 {
		goto d
	}
	if f == 4 {
		goto O
	}
	z = base.B2i32(3 < f)
	goto C
M:
	*(*int64)(unsafe.Add(a, uint32(j+16))) = base.I64_extend_i32_u(f<<8|g<<12|r) | -541165879296
	am = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(j+24))) = am
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(j) | -498216206336
	d = 1
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	m.StepsLeft = c - 1
	ab = Fn6852(m, l0, b+88, 92, C)
	a = m.M
	c = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ab == 0 {
		goto N
	}
	goto g
	goto g
}
func Fn8041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, b, w, o, P, p, Q, R, x, y, S, e, q, T, U, V int32
	var W, X, Y, r, f, g, z, Z, A, B, C, D, aa, ab, ac, ad int32
	var ae, j, af, ag, ah, ai, E, d, aj, ak, k int32
	var al, l, n, F, G, h, am int64
	var H, an, s, I, ao, t, u, J, ap, v, i, K, L, N float64
	O = m.G0
	b = O - 112
	m.G0 = b
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al != -506806140923 {
		goto h
	}
	w = l2 + 16
	if l1 != 0 {
		goto i
	}
	o = 8637704
j:
	l = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(l) <= 18446743536838639615 {
		goto k
	}
	m.StepsLeft = c - 1
	P = Fn1672(m, l0, o, b+56)
	a = m.M
	c = m.StepsLeft
	if P == 0 {
		goto l
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+56))
	s = an
m:
	if uint64(base.I64_reinterpret_f64(s)&9223372036854775807) < 9218868437227405312 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8464644
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b, 1)
	a = m.M
	c = m.StepsLeft
l:
	k = 0
e:
	m.G0 = b + 112
	m.StepsLeft = c
	return k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8488388
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+48, 1)
	a = m.M
	c = m.StepsLeft
	k = 0
	goto e
n:
	if uint32(l1) <= 1 {
		goto o
	}
	p = l2 + 24
p:
	n = *(*int64)(unsafe.Add(a, uint32(p)))
	if uint64(n) <= 18446743536838639615 {
		goto q
	}
	m.StepsLeft = c - 1
	Q = Fn1672(m, l0, p, b+56)
	a = m.M
	c = m.StepsLeft
	if Q == 0 {
		goto r
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+56))
	t = ao
s:
	if uint64(base.I64_reinterpret_f64(t)&9223372036854775807) < 9218868437227405312 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8488334
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+16, 1)
	a = m.M
	c = m.StepsLeft
r:
	k = 0
	goto e
i:
	o = w
	goto j
k:
	if uint64(l) < 18446743528248705024 {
		goto u
	}
	H = base.F64_convert_i32_s(base.I32_wrap_i64(l))
v:
	s = H
	goto m
u:
	H = base.F64_reinterpret_i64(l)
	goto v
t:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + x | 4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	u = float64(1)
	if uint32(l1) < 3 {
		i = u
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	G = F & -4294967296
	if G == -523986010112 {
		goto f
	}
	if G != -489626271744 {
		goto w
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+88)) = uint32(F)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 24
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	m.StepsLeft = c - 1
	U = Fn7777(m, l0, b+88, b+72)
	a = m.M
	c = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if U != 0 {
		goto f
	}
	d = 0
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	k = d
	goto e
o:
	p = 8637704
	goto p
q:
	if uint64(n) < 18446743528248705024 {
		goto x
	}
	I = base.F64_convert_i32_s(base.I32_wrap_i64(n))
y:
	t = I
	goto s
x:
	I = base.F64_reinterpret_i64(n)
	goto y
b:
	K = float64(0)
	L = base.F64_add(base.F64_trunc(s), K)
	N = base.F64_add(base.F64_trunc(t), K)
	m.StepsLeft = c - 1
	Y = Fn7798(m, l0, L, N, i)
	a = m.M
	c = m.StepsLeft
	if Y == 0 {
		goto z
	}
	r = base.I32_trunc_sat_f64_s(i)
	f = base.I32_trunc_sat_f64_s(N)
	g = base.I32_trunc_sat_f64_s(L)
	if uint32(g+271820) < 547580 {
		goto c
	}
	if g < 0 {
		goto A
	}
	if g != 275760 {
		goto d
	}
	if f == 10 {
		goto B
	}
	z = base.B2i32(f < 10)
C:
	if z != 0 {
		goto c
	}
d:
	E = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 760, E, 1)
	a = m.M
	c = m.StepsLeft
	d = E
	goto a
f:
	if l1 == 3 {
		i = u
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if h&-4294967296 == -523986010112 {
		i = u
		goto b
	}
	if uint64(h) <= 18446743536838639615 {
		goto D
	}
	m.StepsLeft = c - 1
	X = Fn1672(m, l0, l2+40, b+80)
	a = m.M
	c = m.StepsLeft
	if X == 0 {
		goto E
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+80))
	v = ap
F:
	if uint64(base.I64_reinterpret_f64(v)&9223372036854775807) < 9218868437227405312 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8399302
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+32, 1)
	a = m.M
	c = m.StepsLeft
E:
	d = 0
	goto a
w:
	y = 0
	S = m.G0
	e = S - 16
	m.G0 = e
	m.StepsLeft = c - 1
	q = Fn6416(m, l0, y, l2+32, 25355324)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto H
	}
I:
	m.G0 = e + 16
	d = y
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8493781
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	m.StepsLeft = c - 1
	Fn1071(m, l0, 53, e)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	goto I
G:
	i = base.F64_add(base.F64_trunc(v), float64(0))
	goto b
D:
	if uint64(h) < 18446743528248705024 {
		goto J
	}
	J = base.F64_convert_i32_s(base.I32_wrap_i64(h))
K:
	v = J
	goto F
J:
	J = base.F64_reinterpret_i64(h)
	goto K
z:
	d = 0
	goto a
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = b + 100
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	C = b + 108
	D = *(*int32)(unsafe.Add(a, uint32(w+l1<<3)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D != aa {
		goto L
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ae = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	m.StepsLeft = c - 1
	j = Fn6851(m, l0, 25540536, C, b+80)
	a = m.M
	c = m.StepsLeft
	if j != 0 {
		goto M
	}
N:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	d = 0
	goto a
B:
	if 0 < r {
		goto d
	}
	goto c
O:
	if r <= 0 {
		goto d
	}
	goto c
A:
	if g != -271821 {
		goto d
	}
	if f == 4 {
		goto O
	}
	z = base.B2i32(3 < f)
	goto C
M:
	*(*int64)(unsafe.Add(a, uint32(j+16))) = base.I64_extend_i32_u(f<<8|g<<12|r) | -541165879296
	am = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(j+24))) = am
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(j) | -498216206336
	d = 1
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	m.StepsLeft = c - 1
	ab = Fn6852(m, l0, b+88, 93, C)
	a = m.M
	c = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ab == 0 {
		goto N
	}
	goto g
	goto g
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, C, ah, g, n, c, ai, aj, h, D, E, ak, F, al, e, i int32
	var am, G, o, H, I, J, f, j, an, K, p, L, N, ao, q, k int32
	var ap, O, r, P, Q, v, aq, R, s, ar, l, w, as, at, au, S int32
	var T, av, aw, ax, d, x, ay, U, az, V, aA, W, aB, aC, X, aD int32
	var y, z, aE, aF, aG, t, Y, aH, Z, aa, A, ab, aI, u, ac, aJ int32
	var ad, ae, B, af int32
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < ag {
		goto b
	}
	C = l1 | l2
	if C < 0 {
		goto l
	}
	if C == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah + 1
	if l1 != l2 {
		goto m
	}
n:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(7 < l2)|base.B2i32(5 < uint32(l1-1)) == 0 {
		goto o
	}
	J = 60
	if base.B2i32(J < l1)|base.B2i32(J < l2) == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ao-c <= 4 {
		goto q
	}
	l = c
r:
	w = l + 1
	if l1 <= 60 {
		d = w
		x = l1<<6 | 28672
		goto d
	}
	if uint32(l1) <= 32767 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = 1
	T = 32768
	av = int32(uint32(l1)>>15) | T
	*(*uint16)(unsafe.Add(a, uint32(au+w<<(uint(S)%32)))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = l1 | T
	*(*uint16)(unsafe.Add(a, uint32(aw+l<<(uint(S)%32)+4))) = uint16(ax)
	d = l + 3
	x = int32(uint32(l1)>>24)&64 | 32640
d:
	if l2 < 61 {
		y = l2
		z = d
		goto e
	}
	if uint32(l2) <= 32767 {
		goto t
	}
	V = d << 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = 32768
	aB = int32(uint32(l2)>>15) | W
	*(*uint16)(unsafe.Add(a, uint32(V+aA))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = 2
	aD = l2 | W
	*(*uint16)(unsafe.Add(a, uint32(aC+V+X))) = uint16(aD)
	y = int32(uint32(l2)>>30) | 62
	z = d + X
e:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = x | y
	*(*uint16)(unsafe.Add(a, uint32(aE+aF<<1))) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
b:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	m.StepsLeft = b
	return
f:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B + af
	*(*uint16)(unsafe.Add(a, uint32(ae+B<<(uint(af)%32)))) = uint16(E)
	m.StepsLeft = b
	return
g:
	ac = c << 1
	if ac != 0 {
		goto u
	}
v:
	if am|base.B2i32(e == 25542640) == 0 {
		goto w
	}
	ad = c
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	ae = u
	B = ad
	goto f
h:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A + ab
	aI = l1<<6 | l2 | 28672
	*(*uint16)(unsafe.Add(a, uint32(aa+A<<(uint(ab)%32)))) = uint16(aI)
	m.StepsLeft = b
	return
i:
	Y = c << 1
	if Y != 0 {
		goto y
	}
z:
	if an|base.B2i32(f == 25542640) == 0 {
		goto A
	}
	Z = c
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	aa = t
	A = Z
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	m.StepsLeft = b
	return
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = l2 - l1
	if 0 < n {
		goto C
	}
	if base.B2i32(-2147483648-g <= n)|base.B2i32(0 <= g) == 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + n
	goto n
C:
	if g < 0 {
		goto j
	}
	if uint32(g^2147483647) < uint32(n) {
		goto a
	}
	goto j
o:
	if c <= 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai+c<<1-2))))
	h = aj
E:
	D = 511
	E = l2<<9 | l1<<12
	if base.B2i32(h&D == D)|base.B2i32(uint32(h-28671) < 4294942721)|base.B2i32(E != h&32256) == 0 {
		goto F
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < i {
		goto G
	}
	am = base.B2i32(e == l0+24)
	if e == l0+24 {
		goto H
	}
	if i == 2147483647 {
		goto a
	}
	if 1073741822 < i {
		goto I
	}
	G = i << 1
J:
	o = G
K:
	if o-i <= 4 {
		goto a
	}
	H = o << 1
	if H == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	I = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		u = I
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	m.StepsLeft = b
	return
D:
	h = 65535
	goto E
F:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = 1
	al = h + F
	*(*uint16)(unsafe.Add(a, uint32(ak+c<<(uint(F)%32)-2))) = uint16(al)
	m.StepsLeft = b
	return
G:
	ae = e
	B = c
	goto f
H:
	o = 2000
	goto K
I:
	G = 2147483647
	goto J
L:
	u = 25542640
	goto g
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c < j {
		goto M
	}
	an = base.B2i32(f == l0+24)
	if f == l0+24 {
		goto N
	}
	if j == 2147483647 {
		goto a
	}
	if 1073741822 < j {
		goto O
	}
	K = j << 1
P:
	p = K
Q:
	if p-j <= 4 {
		goto a
	}
	L = p << 1
	if L == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	N = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		t = N
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	m.StepsLeft = b
	return
M:
	aa = f
	A = c
	goto h
N:
	p = 2000
	goto Q
O:
	K = 2147483647
	goto P
R:
	t = 25542640
	goto i
q:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = base.B2i32(k == l0+24)
	if k == l0+24 {
		goto S
	}
	if q == 2147483647 {
		goto T
	}
	if 1073741822 < q {
		goto U
	}
	O = q << 1
V:
	r = O
W:
	if r-q <= 4 {
		goto X
	}
	P = r << 1
	if P == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Q = Fn1061(m, P)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		v = Q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	s = 0
c:
	if s == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = ar
	goto r
S:
	r = 2000
	goto W
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	s = 0
	goto c
U:
	O = 2147483647
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	s = 0
	goto c
k:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = aq << 1
	if R != 0 {
		goto Z
	}
aa:
	if ap|base.B2i32(k == 25542640) == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	s = 1
	goto c
Y:
	v = 25542640
	goto k
Z:
	base.MemoryCopy(m, v, k, R)
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto ac
s:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = l1 | 32768
	*(*uint16)(unsafe.Add(a, uint32(as+w<<1))) = uint16(at)
	d = l + 2
	x = 32576
	goto d
t:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = 1
	az = l2 | 32768
	*(*uint16)(unsafe.Add(a, uint32(ay+d<<(uint(U)%32)))) = uint16(az)
	y = 61
	z = d + U
	goto e
y:
	base.MemoryCopy(m, t, f, Y)
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = aH
	goto B
u:
	base.MemoryCopy(m, u, e, ac)
	goto v
w:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ad = aJ
	goto x
}
func Fn8563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var am, x, aQ, aR, K, L, aS, aT, aU, y, an, ao, g, d, N, z int32
	var A, B, C, O, ap, aq, ar, as, at, aV, o, aW, au, P, aX, av int32
	var D, j, aw, ax, Q, k, c, R, p, E, l, F, aY, S, ay, aZ int32
	var az, aA, a0, i, a1, aB, T, n, U, a2, a3, a4, h, a5, G, e int32
	var H, V, W, X, aC, a6, Y, Z, aD, aE, a7, aF, a8, aa, ab, aG int32
	var aH, a9, aI, ba, ac, ad, aJ, aK, aL, bb, aM, ae, I, q, r, s int32
	var t, u, aN, v, af, ag, J, ah, ai, bc, bd, aj, ak, be, bf, bg int32
	var w, bh, aO, aP, f, al int32
	am = 0
	if 1114111 < uint32(l1) {
		f = -1
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ <= l1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = l1
	N = ao
	z = am
	A = g
	B = am
	C = ao
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if O != 0 {
		goto n
	}
	ap = 0
o:
	if base.B2i32(65535 < d)|ap == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto q
	}
	at = 2040
r:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(as+int32(uint32(d)>>13)&524286+at))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(as+int32(uint32(d)>>8)&62+aV<<1))))
	if base.B2i32(C != o)|base.B2i32(d-l1 < 512) == 0 {
		goto s
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if aW == o {
		goto t
	}
	av = int32(uint32(d)>>4) & 31
	D = o
	j = 16
	aw = o
	ax = 32
u:
	Q = 1
	k = j - Q
	c = d
	R = N
	p = z
	E = A
	l = av
	F = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) <= 32767 {
		goto w
	}
	S = 1
	ay = an + D&32767<<(uint(Q)%32) + l&2147483640<<(uint(S)%32) + l>>3<<(uint(S)%32)
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	az = l << (uint(S) % 32) & 14
	aA = 2
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(az+ay+aA))))
	i = aZ<<(uint(az+aA)%32)&196608 | a0
x:
	if base.B2i32(i != R)|base.B2i32(c-l1 < j) == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a1 == i {
		goto z
	}
	n = i + c&k
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch x {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		h = -1
	}
c:
	if F != 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == a5 {
		goto E
	}
	G = h
F:
	if l2 == 0 {
		e = h
		H = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	e = h
	H = G
h:
	V = 1
	W = c + V
	if W&k == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch x {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	if e != -1 {
		f = c
		goto a
	}
	aM = W
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = aM + 1
	if ae&k != 0 {
		aM = ae
		goto K
	}
	q = ae
	r = i
	s = -1
	t = H
	u = V
d:
	aN = l + 1
	if aN < ax {
		c = q
		R = r
		p = s
		E = t
		l = aN
		F = u
		goto v
	}
	v = q
	af = r
	ag = s
	J = t
	ah = u
	ai = aw
i:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v < bc {
		d = v
		N = af
		z = ag
		A = J
		B = ah
		C = ai
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = bd - 2
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch x {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
		w = -1
	}
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if w == bh {
		goto O
	}
	aO = w
P:
	if J == aO {
		goto Q
	}
	aP = v - 1
R:
	f = aP
a:
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b
	return al - 1
l:
	if l2 == 0 {
		f = 1114111
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = aR - 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch x {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
		y = -1
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	m.StepsLeft = b
	return 1114111
U:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	y = aU
	goto g
T:
	aT = *(*int32)(unsafe.Add(a, uint32(L+K<<2)))
	y = aT
	goto g
S:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(L+K<<1))))
	y = aS
	goto g
n:
	ap = base.B2i32(4096 <= d)
	goto o
p:
	aq = 64
	if O != 0 {
		goto V
	}
	ar = 1024
W:
	av = d >> 6
	D = 0
	j = aq
	aw = C
	ax = ar
	goto u
V:
	ar = aq
	goto W
q:
	at = 128
	goto r
s:
	v = d + 512
	af = N
	ag = z
	J = A
	ah = B
	ai = C
	goto i
t:
	if B != 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l2 == 0 {
		P = au
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	P = au
j:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = d&-512 + 512
	af = aX
	ag = P
	J = g
	ah = 1
	ai = o
	goto i
X:
	if g == A {
		P = z
		goto j
	}
	al = d
	goto f
w:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(an+D<<(uint(Q)%32)+l<<1))))
	i = aY
	goto x
y:
	q = c + j
	r = R
	s = p
	t = E
	u = F
	goto d
z:
	if F != 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l2 == 0 {
		T = aB
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	T = aB
k:
	q = (c + j) & (0 - j)
	r = i
	s = T
	t = g
	u = 1
	goto d
Y:
	if g == E {
		T = p
		goto k
	}
	al = c
	goto f
C:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+U))))
	h = a4
	goto c
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(U+n<<2)))
	h = a3
	goto c
A:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(U+n<<1))))
	h = a2
	goto c
D:
	if p != h {
		al = c
		goto f
	}
	e = p
	H = E
	goto h
E:
	G = g
	goto F
b:
	q = I
	r = i
	s = e
	t = H
	u = V
	goto d
G:
	I = W
	goto b
J:
	aI = n + X
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if e != ba {
		f = c
		goto a
	}
	ac = c
	ad = aI + 2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = ac + 2
	if aJ&k != 0 {
		goto aa
	}
	I = aJ
	goto b
I:
	aF = n<<2 + X
	a8 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if a8 != e {
		f = c
		goto a
	}
	aa = c
	ab = aF + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = aa + 2
	if aG&k != 0 {
		goto ac
	}
	I = aG
	goto b
H:
	aC = n<<1 + X
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(aC+2))))
	if e != a6 {
		f = c
		goto a
	}
	Y = c
	Z = aC + 4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = Y + 2
	if aD&k == 0 {
		I = aD
		goto b
	}
	aE = Y + 1
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if a7 == e {
		Y = aE
		Z = Z + 2
		goto ad
	}
	f = aE
	goto a
ac:
	aH = aa + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a9 == e {
		aa = aH
		ab = ab + 4
		goto ab
	}
	f = aH
	goto a
aa:
	aK = 1
	aL = ac + aK
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bb == e {
		ac = aL
		ad = ad + aK
		goto Z
	}
	f = aL
	goto a
N:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ak))))
	w = bg
	goto e
M:
	bf = *(*int32)(unsafe.Add(a, uint32(ak+aj<<2)))
	w = bf
	goto e
L:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(ak+aj<<1))))
	w = be
	goto e
O:
	aO = g
	goto P
Q:
	aP = 1114111
	goto R
}
func Fn8793(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var c7, b, k, c8, bl, f, c9, da, bm, bn, db, bo, ag, bp, dc, bq int32
	var ah, I, dd, br, ai, J, bs, o, bt, bu, de, df, dg, dh, bv, di int32
	var bw, dj, bx, dk, dl, aj, ak, by, dm, bz, bA, al, bB, dn, am, an int32
	var K, ao, do, bC, dp, dq, bD, bE, dr, ap, L, N, ds, aq, dt, du int32
	var bF, dv, bG, dw, bH, dx, bI, bJ, ar, dy, dz, x, dA, dB, c, dC int32
	var as, bK, dD, dE, bL, dF, dG, dH, dI, at, bM, bN, dJ, dK, O, au int32
	var p, bO, y, l, bP, P, dL, av, aw, ax, ay, z, bQ, bR, az, aA int32
	var aB, A, aC, aD, dM, dN, bS, q, g, dO, bT, bU, bV, aE, bW, dP int32
	var bX, aF, aG, bY, dQ, bZ, dR, dS, b0, b1, r, Q, aH, aI, b2, dT int32
	var b3, dU, dV, b4, b5, aJ, R, dW, b6, b7, aK, b8, b9, ca, B, aL int32
	var cb, h, S, cc, cd, ce, aM, aN, cf, dX, dY, dZ, cg, ch, s, aO int32
	var T, aP, aQ, ci, d0, cj, d1, d2, ck, cl, C, U, V, cm, W, cn int32
	var aR, d3, d4, d5, d6, d7, d, d8, aS, d9, aT, co, ea, eb, cp, ec int32
	var ed, ee, ef, aU, cq, cr, eg, eh, X, aV, t, cs, D, n, ct, Y int32
	var ei, aW, aX, aY, aZ, E, cu, cv, a0, a1, a2, F, a3, a4, ej, ek int32
	var cw, u, i, el, cx, cy, cz, a5, cA, em, cB, a6, a7, cC, en, cD int32
	var eo, ep, cE, cF, v, Z, a8, a9, cG, eq, cH, er, es, cI, cJ, ba int32
	var aa, et, cK, cL, bb, cM, cN, cO, G, bc, cP, j, ab, cQ, cR, cS int32
	var bd, be, cT, eu, ev, ew, cU, cV, w, bf, ac, bg, bh, cW, ex, cX int32
	var ey, ez, cY, cZ, H, ad, ae, c0, af, c1, bi, c2, eA, eB, eC, eD int32
	var eE, c3, eF, c4, eG, c5, eH, bj int32
	var c6, bk int64
	_ = d7
	c7 = m.G0
	b = c7 - 688
	m.G0 = b
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if base.B2i32(uint32(k) < 32)|k&17 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = base.I32_extend16_s(k)
	if bl < 0 {
		goto F
	}
	f = bl >> 5
G:
	if k&8 != 0 {
		goto H
	}
	if k&4 == 0 {
		goto I
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	da = *(*int32)(unsafe.Add(a, uint32(c9-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	if da != 1 {
		goto m
	}
J:
	if 59 <= f {
		goto n
	}
	bm = 0
K:
	bn = l0 + 6
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = k & 2
	if bo != 0 {
		goto L
	}
	ag = db
M:
	if f <= 0 {
		goto o
	}
	bp = f << 1
	if bp == 0 {
		goto o
	}
	base.MemoryCopy(m, b+48, ag, bp)
o:
	if bm == 0 {
		goto N
	}
	ah = 29
	I = 0
	m.StepsLeft = e - 1
	dd = Fn8754(m, l0, ah, ah, I, I, I)
	a = m.M
	e = m.StepsLeft
	if dd == I {
		goto a
	}
	br = bn
	ai = ah
O:
	J = 0
	bs = b + 48
	m.StepsLeft = e - 1
	o = Fn8898(m, -1, J, br, ai, bs, J, f, J, b+684)
	a = m.M
	e = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bt <= J {
		goto P
	}
	if bt == 15 {
		goto Q
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dg&4 == 0 {
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = dh - 4
	di = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = di - 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bw != 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bx = dj - 4
	if bx == 25542640 {
		goto f
	}
	m.StepsLeft = e - 1
	Fn1062(m, bx)
	a = m.M
	e = m.StepsLeft
f:
	dk = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dk)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
a:
	m.G0 = b + 688
	m.StepsLeft = e
	return l0
F:
	f = c8
	goto G
g:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if base.B2i32(bj == aj)|base.B2i32(bj == 25542640) != 0 {
		goto a
	}
	m.StepsLeft = e - 1
	Fn1062(m, bj)
	a = m.M
	e = m.StepsLeft
	goto a
p:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if eD&4 == 0 {
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c3 = eE - 4
	eF = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = eF - 1
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	if c4 != 0 {
		goto h
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c5 = eG - 4
	if c5 == 25542640 {
		goto h
	}
	m.StepsLeft = e - 1
	Fn1062(m, c5)
	a = m.M
	e = m.StepsLeft
h:
	eH = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(eH)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto g
q:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if eC <= 0 {
		goto g
	}
	goto p
R:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(N) <= 1023 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	eB = c2 | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(eB)
	goto a
T:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if 0 < bI {
		goto U
	}
V:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+26)) = bk
	dz = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(dz)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	dA = *(*int32)(unsafe.Add(a, uint32(b)+468))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	dB = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bk
	c = b + 8
	dC = *(*int32)(unsafe.Add(a, uint32(b+684)))
	if x < dC {
		W = x
		goto c
	}
	as = b + 26
	bK = int32(*(*int8)(unsafe.Add(a, uint32(c)+18)))
	if 0 < bK {
		goto W
	}
	at = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(bK == at)|base.B2i32(bM <= at) == at {
		goto X
	}
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(dK)
	O = bM
Y:
	if 0 < O {
		goto Z
	}
aa:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= au {
		goto r
	}
	bO = 1
	y = au + bO
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = au << (uint(bO) % 32)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l+bP))))
	if uint32(P) <= 4095 {
		goto ab
	}
	q = y
	g = P
ac:
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dO)
	if uint32(g) <= 28671 {
		goto ad
	}
	bX = int32(uint32(g) >> 6)
	aF = bX & 63
	if uint32(aF) < 61 {
		r = q
		Q = aF
		goto s
	}
	aG = l + q<<1
	if aF == 61 {
		goto ae
	}
	bZ = 2
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(aG+bZ))))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	b0 = q + bZ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b0
	b1 = 32767
	r = b0
	Q = dR&b1 | (bX<<30&1073741824 | dS&b1<<15)
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	aH = g & 63
	if uint32(aH) < 61 {
		aJ = r
		R = aH
		goto t
	}
	aI = l + r<<1
	if aH == 61 {
		goto af
	}
	b3 = 2
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(aI+b3))))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	b4 = r + b3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b4
	b5 = 32767
	aJ = b4
	R = dU&b5 | (g<<30&1073741824 | dV&b5<<15)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if dW != 0 {
		aK = aJ
		b8 = Q
		b9 = R
		goto u
	}
d:
	aR = 1
v:
	if aR == 0 {
		goto q
	}
ag:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = e - 1
	d7 = Fn8759(m, l0, d3, d4, b+48, d5, d6)
	a = m.M
	e = m.StepsLeft
	d = b + 8
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(b)+24)))
	aS = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(b+684)))
	if aS < d9 {
		af = aS
		goto e
	}
	aT = b + 26
	co = int32(*(*int8)(unsafe.Add(a, uint32(d)+18)))
	if 0 < co {
		goto ah
	}
	aU = 0
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(co == aU)|base.B2i32(cq <= aU) == aU {
		goto ai
	}
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(eh)
	X = cq
aj:
	if 0 < X {
		goto ak
	}
al:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t <= aV {
		goto w
	}
	cs = 1
	D = aV + cs
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	ct = aV << (uint(cs) % 32)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(n+ct))))
	if uint32(Y) <= 4095 {
		goto am
	}
	u = D
	i = Y
an:
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(el)
	if uint32(i) <= 28671 {
		goto ao
	}
	cB = int32(uint32(i) >> 6)
	a6 = cB & 63
	if uint32(a6) < 61 {
		v = u
		Z = a6
		goto x
	}
	a7 = n + u<<1
	if a6 == 61 {
		goto ap
	}
	cD = 2
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(a7+cD))))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	cE = u + cD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cE
	cF = 32767
	v = cE
	Z = eo&cF | (cB<<30&1073741824 | ep&cF<<15)
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z
	a8 = i & 63
	if uint32(a8) < 61 {
		ba = v
		aa = a8
		goto y
	}
	a9 = n + v<<1
	if a8 == 61 {
		goto aq
	}
	cH = 2
	er = int32(*(*uint16)(unsafe.Add(a, uint32(a9+cH))))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	cI = v + cH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cI
	cJ = 32767
	ba = cI
	aa = er&cJ | (i<<30&1073741824 | es&cJ<<15)
y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if et != 0 {
		bb = ba
		cM = Z
		cN = aa
		goto z
	}
b:
	bi = 1
A:
	if bi != 0 {
		goto ag
	}
	goto q
i:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ao
	m.StepsLeft = e - 1
	do = Fn8754(m, l0, K, K, ao, b+460, 1)
	a = m.M
	e = m.StepsLeft
	if do == ao {
		goto a
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = bC
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	bD = dq & 2
	if bD != 0 {
		goto ar
	}
	bE = dp
as:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bD != 0 {
		goto at
	}
	ap = dr
au:
	L = 0
	m.StepsLeft = e - 1
	N = Fn8898(m, -1, bC, bE, ap, an, L, f, L, b+684)
	a = m.M
	e = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(b)+684))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if base.B2i32(aq == L)|base.B2i32(aq == 25542640) == L {
		goto av
	}
aw:
	if base.B2i32(ds <= 0)&base.B2i32(N <= ap) != 0 {
		goto R
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dt&4 == 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bF = du - 4
	dv = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = dv - 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG
	if bG != 0 {
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = dw - 4
	if bH == 25542640 {
		goto j
	}
	m.StepsLeft = e - 1
	Fn1062(m, bH)
	a = m.M
	e = m.StepsLeft
j:
	dx = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dx)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto a
n:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 100
	aj = b + 484
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = c6
	if k&2 != 0 {
		goto ax
	}
	ak = dl
ay:
	by = 0
	m.StepsLeft = e - 1
	dm = Fn8898(m, -1, 16384, b+48, 200, ak, by, f, b+460, b+684)
	a = m.M
	e = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(b)+684))
	if bz <= by {
		goto az
	}
	bB = bz
aA:
	if bB != 15 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+472))
	am = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if base.B2i32(am == aj)|base.B2i32(am == 25542640) == 0 {
		goto aB
	}
aC:
	an = ak
	K = f + dn
	goto i
m:
	if 28 < f {
		goto n
	}
	bm = 1
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	goto m
I:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = 0
	goto J
L:
	ag = bn
	goto M
N:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bo != 0 {
		goto aD
	}
	bq = dc
aE:
	br = ag
	ai = bq
	goto O
aD:
	bq = 29
	goto aE
P:
	if ai < o {
		an = bs
		K = o
		goto i
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if !(uint32(o) <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
		df = bu | 65504
		*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(df)
		goto a
	}
	de = bu&31 | o<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(de)
	goto a
Q:
	an = b + 48
	K = o
	goto i
ax:
	ak = l0 + 6
	goto ay
az:
	if uint32(dm) <= 200 {
		goto aF
	}
	al = 15
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = al
	bB = al
	goto aA
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if bA <= 0 {
		goto T
	}
	al = bA
	goto aG
aB:
	m.StepsLeft = e - 1
	Fn1062(m, am)
	a = m.M
	e = m.StepsLeft
	goto aC
ar:
	bE = l0 + 6
	goto as
at:
	ap = 29
	goto au
av:
	m.StepsLeft = e - 1
	Fn1062(m, aq)
	a = m.M
	e = m.StepsLeft
	goto aw
U:
	bJ = bI + f
	ar = 0
	m.StepsLeft = e - 1
	dy = Fn8754(m, l0, bJ, bJ, 1, ar, ar)
	a = m.M
	e = m.StepsLeft
	if dy == ar {
		goto g
	}
	goto V
r:
	cn = 0
	*(*uint16)(unsafe.Add(a, uint32(as)+8)) = uint16(cn)
	*(*int64)(unsafe.Add(a, uint32(as))) = 0
	aR = cn
	goto v
c:
	aR = W
	goto v
W:
	dD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dD + dE
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if dF != 0 {
		goto aH
	}
aI:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dH + bL
	dI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = dI
	goto Y
aH:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dG + bL
	goto aI
X:
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(bN)
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dJ + bN
	goto d
Z:
	if O == 1 {
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O - 1
	goto d
ab:
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(dL)
	av = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	if p <= y {
		aB = y
		A = av
		aC = P
		aD = x
		goto B
	}
	aw = y
	ax = av
	ay = bP + l + 2
aJ:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	bQ = base.B2i32(4095 < uint32(z))
	if 4095 < uint32(z) {
		aB = aw
		A = ax
		aC = z
		aD = bQ
		goto B
	}
	bR = 1
	az = aw + bR
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	aA = ax + z + bR
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	if az != p {
		aw = az
		ax = aA
		ay = ay + 2
		goto aJ
	}
	aB = p
	A = aA
	aC = z
	aD = bQ
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	dM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dM + A
	dN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dN + A
	if aD == 0 {
		goto r
	}
	bS = aB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bS
	q = bS
	g = aC
	goto ac
u:
	if p <= aK {
		goto d
	}
	ca = 1
	B = aK
	aL = b8
	cb = b9
aK:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l+B<<1))))
	if uint32(h) < 4096 {
		W = ca
		goto c
	}
	S = B + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if uint32(h) <= 28671 {
		goto aL
	}
	ce = int32(uint32(h) >> 6)
	aM = ce & 63
	if uint32(aM) < 61 {
		s = S
		aO = aM
		goto C
	}
	aN = l + S<<1
	if aM == 61 {
		goto aM
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(aN+2))))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	cg = B + 3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cg
	ch = 32767
	s = cg
	aO = dY&ch | (ce<<30&1073741824 | dZ&ch<<15)
C:
	T = aO + aL
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	aP = h & 63
	if uint32(aP) < 61 {
		goto aN
	}
	aQ = l + s<<1
	if aP == 61 {
		goto aO
	}
	cj = 2
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+cj))))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	ck = s + cj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ck
	cl = 32767
	C = ck
	U = d1&cl | (h<<30&1073741824 | d2&cl<<15)
	V = T
k:
	cm = U + cb
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cm
	if C < p {
		B = C
		aL = V
		cb = cm
		goto aK
	}
	W = ca
	goto c
aP:
	b6 = aE * bW
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b6
	b7 = aE * bT
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7
	aK = q
	b8 = b7
	b9 = b6
	goto u
ad:
	bT = int32(uint32(g) >> 12)
	bU = 1
	bV = g & 511
	aE = bV + bU
	bW = int32(uint32(g)>>9) & 7
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if dP != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bT
	if bV == 0 {
		W = bU
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	goto d
ae:
	bY = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bY
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	r = bY
	Q = dQ & 32767
	goto s
af:
	b2 = r + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b2
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	aJ = b2
	R = dT & 32767
	goto t
aL:
	cc = h&511 + 1
	cd = cc*int32(uint32(h)>>12) + aL
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cd
	C = S
	U = int32(uint32(h)>>9) & 7 * cc
	V = cd
	goto k
aM:
	cf = B + 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cf
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	s = cf
	aO = dX & 32767
	goto C
aN:
	C = s
	U = aP
	V = T
	goto k
aO:
	ci = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ci
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	C = ci
	U = d0 & 32767
	V = T
	goto k
w:
	c1 = 0
	*(*uint16)(unsafe.Add(a, uint32(aT)+8)) = uint16(c1)
	*(*int64)(unsafe.Add(a, uint32(aT))) = 0
	bi = c1
	goto A
e:
	bi = af
	goto A
ah:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ea + eb
	cp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ec != 0 {
		goto aQ
	}
aR:
	ee = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ee + cp
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = ef
	goto aj
aQ:
	ed = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ed + cp
	goto aR
ai:
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cr)
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eg + cr
	goto b
ak:
	if X == 1 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X - 1
	goto b
am:
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(ei)
	aW = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aW
	if t <= D {
		a2 = D
		F = aW
		a3 = Y
		a4 = aS
		goto D
	}
	aX = D
	aY = aW
	aZ = ct + n + 2
aS:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	cu = base.B2i32(4095 < uint32(E))
	if 4095 < uint32(E) {
		a2 = aX
		F = aY
		a3 = E
		a4 = cu
		goto D
	}
	cv = 1
	a0 = aX + cv
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	a1 = aY + E + cv
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a1
	if a0 != t {
		aX = a0
		aY = a1
		aZ = aZ + 2
		goto aS
	}
	a2 = t
	F = a1
	a3 = E
	a4 = cu
D:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	if d8 == 0 {
		goto b
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ej + F
	ek = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ek + F
	if a4 == 0 {
		goto w
	}
	cw = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cw
	u = cw
	i = a3
	goto an
z:
	if t <= bb {
		goto b
	}
	cO = 1
	G = bb
	bc = cM
	cP = cN
aT:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(n+G<<1))))
	if uint32(j) < 4096 {
		af = cO
		goto e
	}
	ab = G + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	if uint32(j) <= 28671 {
		goto aU
	}
	cS = int32(uint32(j) >> 6)
	bd = cS & 63
	if uint32(bd) < 61 {
		w = ab
		bf = bd
		goto E
	}
	be = n + ab<<1
	if bd == 61 {
		goto aV
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(be+2))))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	cU = G + 3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cU
	cV = 32767
	w = cU
	bf = ev&cV | (cS<<30&1073741824 | ew&cV<<15)
E:
	ac = bf + bc
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac
	bg = j & 63
	if uint32(bg) < 61 {
		goto aW
	}
	bh = n + w<<1
	if bg == 61 {
		goto aX
	}
	cX = 2
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(bh+cX))))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	cY = w + cX
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cY
	cZ = 32767
	H = cY
	ad = ey&cZ | (j<<30&1073741824 | ez&cZ<<15)
	ae = ac
l:
	c0 = ad + cP
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c0
	if H < t {
		G = H
		bc = ae
		cP = c0
		goto aT
	}
	af = cO
	goto e
aY:
	cK = a5 * cA
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cK
	cL = a5 * cx
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cL
	bb = u
	cM = cL
	cN = cK
	goto z
ao:
	cx = int32(uint32(i) >> 12)
	cy = 1
	cz = i & 511
	a5 = cz + cy
	cA = int32(uint32(i)>>9) & 7
	em = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if em != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cx
	if cz == 0 {
		af = cy
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5
	goto b
ap:
	cC = u + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cC
	en = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	v = cC
	Z = en & 32767
	goto x
aq:
	cG = v + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cG
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	ba = cG
	aa = eq & 32767
	goto y
aU:
	cQ = j&511 + 1
	cR = cQ*int32(uint32(j)>>12) + bc
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cR
	H = ab
	ad = int32(uint32(j)>>9) & 7 * cQ
	ae = cR
	goto l
aV:
	cT = G + 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cT
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	w = cT
	bf = eu & 32767
	goto E
aW:
	H = w
	ad = bg
	ae = ac
	goto l
aX:
	cW = w + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cW
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	H = cW
	ad = ex & 32767
	ae = ac
	goto l
S:
	eA = c2&31 | N<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(eA)
	goto a
}
func Fn8919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, o, z, p, j, A, q, k, B, r, g, s, d, t, u, C int32
	var v, l, D, w, n, h, x, E, y, i, F, c, e, f int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(l2 == a)|base.B2i32(244 < l3) != 0 {
		c = a
		goto a
	}
	if 240 <= l3 {
		goto d
	}
	if 224 <= l3 {
		goto e
	}
	if l3 < 194 {
		c = a
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a))))
	y = (E ^ -128) & 255
	if 63 < uint32(y) {
		c = a
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = a + 1
	return l3<<6 + y - 12288
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	return e
a:
	e = -1
	f = c
	goto b
c:
	F = *(*int32)(unsafe.Add(b, uint32((i-a)<<2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	return F
d:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(o)>>4))+uint32(_consts[77]))))
	p = l3 & 7
	if int32(uint32(z)>>(uint(p)%32))&1 == 0 {
		c = a
		goto a
	}
	j = a + 1
	if l2 == j {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0+j))))
	q = A ^ 128
	if 63 < uint32(q) {
		c = j
		goto a
	}
	k = a + 2
	if l2 == k {
		c = l2
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(k+l0))))
	r = (B ^ -128) & 255
	if 63 < uint32(r) {
		c = k
		goto a
	}
	g = a + 3
	s = o<<12&258048 | p<<18
	d = s | (q<<6 | r)
	if base.B2i32(uint32(d) < 64976)|1 != 0 {
		e = d
		f = g
		goto b
	}
	if uint32(d) < 65008 {
		i = g
		goto c
	}
	t = 65534
	if d&t != t {
		e = d
		f = g
		goto b
	}
	if uint32(s) < 1114112 {
		i = g
		goto c
	}
	e = d
	f = g
	goto b
f:
	c = l2
	goto a
e:
	u = l3 & 15
	C = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[79]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a))))
	if int32(uint32(C)>>(uint(int32(uint32(v)>>5))%32))&1 == 0 {
		c = a
		goto a
	}
	l = a + 1
	if l2 == l {
		c = l2
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l+l0))))
	w = (D ^ -128) & 255
	if 63 < uint32(w) {
		c = l
		goto a
	}
	n = a + 2
	h = v<<6&4032 | u<<12 | w
	if base.B2i32(uint32(h) < 64976)|1 != 0 {
		e = h
		f = n
		goto b
	}
	x = 65534
	if base.B2i32(h&x == x)|base.B2i32(uint32(h) < 65008) != 0 {
		i = n
		goto c
	}
	e = h
	f = n
	goto b
}
func Fn9063(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b1, c, b2, b3, t, ac, aK, ad, aL, b4, ae, u, D, aM, af, v int32
	var b5, E, l, f, aN, ag, aO, aP, F, b6, aQ, ah, aR, aS, aT, aU int32
	var w, ai, aV, aj, aW, n, G, H, I, J, d, ak, al, aX, am, b7 int32
	var o, b8, b9, g, K, x, aY, ca, L, aZ, cb, cc, a0, cd, a1, a2 int32
	var an, N, ce, a3, a4, a5, a6, a7, O, P, a8, Q, cf, a9, R, cg int32
	var ba, ao, bb, ch, ci, bc, bd, be, cj, ck, cl, bf, cm, bg, cn, bh int32
	var co, j, bi, bj, cp, p, ap, S, q, aq, ar, as, cq, cr, bk, bl int32
	var at, au, av, cs, ct, bm, bn, aw, ax, bo, cu, cv, cw, cx, cy, cz int32
	var bp, bq, br, T, bs, bt, bu, bv, bw, k, ay, az, bx, aA, cA, r int32
	var cB, cC, h, U, y, by, cD, V, bz, cE, cF, bA, cG, bB, bC, aB int32
	var W, cH, bD, bE, bF, bG, bH, X, Y, bI, Z, cI, bJ, aa, cJ, bK int32
	var aC, bL, cK, cL, bM, bN, bO, cM, cN, cO, bP, cP, bQ, cQ, bR, cR int32
	var cS, z, aD, bS, aE, bT, cT, e, aF, cU, i, ab, cV, cW, cX, bU int32
	var cY, bV, cZ, A, s, c0, B, aG, bW, aH, bX, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, C, aI, bY, aJ, bZ, db, b0 int32
	var dc, dd, de, df, dg, dh int64
	_ = cX
	b1 = m.G0
	c = b1 - 144
	m.G0 = c
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b2&1 != 0 {
		goto B
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 97
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ae
	u = l0 + 6
	D = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	af = aM & 2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = base.I32_extend16_s(aM)
	if E < 0 {
		goto D
	}
	l = E >> 5
E:
	if D < l {
		goto F
	}
	f = l
G:
	aN = 0
	if aN < f {
		goto H
	}
	ag = aN
I:
	if l <= ag {
		goto b
	}
	if af != 0 {
		goto J
	}
	aO = v
K:
	aP = 1
	F = ag << (uint(aP) % 32)
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(F+aO))))
	if b6 != 64 {
		goto M
	}
	ah = F >> 1
	if ah < 0 {
		goto b
	}
	if E&17 == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	aR = 1
	aS = 0
	G = aS
	H = aS
	I = aR
	J = u + f<<(uint(aR)%32)
c:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	d = c + 88
	ak = c + 20
	al = c + 84
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+4)))
	am = base.I32_extend16_s(aX)
	if aX&17 != 0 {
		o = 0
		goto n
	}
	if am&2 != 0 {
		o = c + 26
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	o = b7
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 0 < b8 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if am < 0 {
		goto P
	}
	g = am >> 5
Q:
	K = o
	x = g
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x < 0 {
		goto S
	}
	if x == 0 {
		goto o
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	L = ca
	aZ = x - 1
T:
	if uint32(L&65535) <= 127 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(al))) = 26
W:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ck&4 == 0 {
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bf = cl - 4
	cm = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = cm - 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if bg != 0 {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bh = cn - 4
	if bh == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
e:
	co = *(*int32)(unsafe.Add(a, uint32(c)+140))
	j = co + 2
	bi = 0
	bj = c + 84
	cp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bi < cp {
		aw = bi
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j <= p {
		aw = 1
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+52))
	S = ap + 1
	q = j + p
	if base.B2i32(q <= j)|base.B2i32(q <= 0) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aq = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto p
	}
	if ap < 0 {
		goto q
	}
	if S < p {
		goto X
	}
	ar = p
Y:
	if ar < q {
		goto Z
	}
	as = q
aa:
	if as == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, aq, cq, as)
q:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cr == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, bk)
	a = m.M
	b = m.StepsLeft
r:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	ax = bl
s:
	if ax != 0 {
		goto ab
	}
ac:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if cz <= 0 {
		D = ah + 1
		goto C
	}
ad:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cS != 2 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if z == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bS = 0
	if base.B2i32(aD == bS)|base.B2i32(aD == 25542640) == bS {
		goto ae
	}
af:
	aE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bT = 0
	if base.B2i32(aE == bT)|base.B2i32(aE == 25542640) == bT {
		goto ag
	}
ah:
	if z == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
g:
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(cT)
a:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if db == 0 {
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if b0 == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = c + 144
	m.StepsLeft = b
	return l1
B:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if b3 != 2 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if t == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aK = 0
	if base.B2i32(ac == aK)|base.B2i32(ac == 25542640) == aK {
		goto ai
	}
aj:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aL = 0
	if base.B2i32(ad == aL)|base.B2i32(ad == 25542640) == aL {
		goto ak
	}
al:
	if t == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
i:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(b4)
	goto h
ai:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	e = c + 20
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	cU = m.G0
	i = cU - 16
	m.G0 = i
	if aF != 0 {
		goto an
	}
	bU = *(*int32)(unsafe.Add(a, _consts[80]))
	if bU == 0 {
		goto ao
	}
	bV = bU
ap:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(cZ)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, c+24, bV+4)
	a = m.M
	b = m.StepsLeft
aq:
	m.G0 = i + 16
	if l1 == e {
		goto j
	}
	A = c + 24
	s = l1 + 4
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if c0 != 2 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if B == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bW = 0
	if base.B2i32(aG == bW)|base.B2i32(aG == 25542640) == bW {
		goto ar
	}
as:
	aH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bX = 0
	if base.B2i32(aH == bX)|base.B2i32(aH == 25542640) == bX {
		goto at
	}
au:
	if B == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
k:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(c1)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch c2 {
	case 0:
		goto j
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
ax:
	if E&17 == 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	bp = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bp)
	bq = 0
	bu = bq
	bv = bq
	bw = u + f<<(uint(bp)%32)
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw
	k = c + 88
	ay = c + 20
	az = c + 84
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+4)))
	aA = base.I32_extend16_s(bx)
	if bx&17 != 0 {
		r = 0
		goto t
	}
	if aA&2 != 0 {
		r = c + 26
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	r = cA
t:
	cB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 0 < cB {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if aA < 0 {
		goto aB
	}
	h = aA >> 5
aC:
	U = r
	y = h
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y < 0 {
		goto aE
	}
	if y == 0 {
		goto u
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	V = cD
	bz = y - 1
aF:
	if uint32(V&65535) <= 127 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(az))) = 26
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cN&4 == 0 {
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bP = cO - 4
	cP = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = cP - 1
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bQ != 0 {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bR = cQ - 4
	if bR == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
m:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if cR <= 0 {
		goto am
	}
	goto ad
b:
	goto ax
D:
	l = b5
	goto E
F:
	f = D
	goto G
H:
	ag = f
	goto I
J:
	aO = u
	goto K
M:
	aQ = F + 2
	if l<<(uint(aP)%32) != aQ {
		F = aQ
		goto L
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	aU = 1
	w = aT + f<<(uint(aU)%32)
	ai = ah - D
	aV = l - f
	if ai < aV {
		goto aJ
	}
	aj = aV
aK:
	aW = 0
	if aW <= ai {
		goto aL
	}
	n = aW
aM:
	if n < 0 {
		goto aN
	}
	if uint32(n) <= 1023 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	G = w
	H = aj
	I = 65512
	J = w
	goto c
N:
	if af != 0 {
		aT = u
		goto v
	}
	if v != 0 {
		aT = v
		goto v
	}
	goto O
aJ:
	aj = ai
	goto aK
aL:
	n = aj
	goto aM
aN:
	G = 0
	H = 0
	I = aU
	J = w
	goto c
aO:
	G = w
	H = n
	I = n<<5 | 8
	J = w
	goto c
d:
	goto W
P:
	g = b9
	goto Q
o:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a0 = 0
	m.StepsLeft = b - 1
	cd = Fn8438(m, d, g+cc+1, a0, al)
	a = m.M
	b = m.StepsLeft
	if cd == a0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < g {
		goto aP
	}
	bc = a2
	bd = a1
aQ:
	be = bd + g
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = be
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(be+bc))) = uint8(cj)
	goto d
S:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if aY != 0 {
		L = aY
		aZ = x
		goto T
	}
	goto o
U:
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(cb)>>(uint(L)%32))&1 != 0 {
		K = K + 2
		x = aZ
		goto R
	}
	goto V
aP:
	an = a1 + a2
	if g&1 != 0 {
		goto aR
	}
	a5 = an
	a6 = o
	a7 = g
aS:
	if g != 1 {
		goto aT
	}
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bc = ch
	bd = ci
	goto aQ
aR:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(N) <= 127 {
		goto aV
	}
aW:
	a3 = 0
aX:
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a3)
	a4 = 1
	a5 = an + a4
	a6 = o + 2
	a7 = g - a4
	goto aS
aV:
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(ce)>>(uint(N)%32))&1 != 0 {
		a3 = N
		goto aX
	}
	goto aW
aT:
	O = a5
	P = a6
	a8 = a7 + 2
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if uint32(Q) <= 127 {
		goto aZ
	}
a0:
	a9 = 0
a1:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(a9)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P+2))))
	if uint32(R) <= 127 {
		goto a2
	}
a3:
	ba = 0
a4:
	*(*uint8)(unsafe.Add(a, uint32(O+1))) = uint8(ba)
	ao = 2
	bb = a8 - ao
	if ao < bb {
		O = O + ao
		P = P + 4
		a8 = bb
		goto aY
	}
	goto aU
aZ:
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(cf)>>(uint(Q)%32))&1 != 0 {
		a9 = Q
		goto a1
	}
	goto a0
a2:
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(R)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(cg)>>(uint(R)%32))&1 != 0 {
		ba = R
		goto a4
	}
	goto a3
f:
	ax = aw
	goto s
p:
	if j <= 0 {
		goto w
	}
	m.StepsLeft = b - 1
	at = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto w
	}
	if ap < 0 {
		goto x
	}
	if S < p {
		goto a5
	}
	au = p
a6:
	if au < j {
		goto a7
	}
	av = j
a8:
	if av == 0 {
		goto x
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, at, cs, av)
x:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ct == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if bm == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
y:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	ax = bn
	goto s
X:
	ar = S
	goto Y
Z:
	as = ar
	goto aa
w:
	*(*int32)(unsafe.Add(a, uint32(bj))) = 7
	aw = 0
	goto f
a5:
	au = S
	goto a6
a7:
	av = au
	goto a8
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bo + 1
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	cv = 64
	*(*uint8)(unsafe.Add(a, uint32(bo+cu))) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+140))
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(cw+cx))) = uint8(cy)
	goto ac
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	T = l - f
	if uint32(T) <= 1023 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
	bs = 65512
ba:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bs)
	bt = f<<1 + br
	bu = T
	bv = bt
	bw = bt
	goto aA
ay:
	if af != 0 {
		goto bb
	}
	if v != 0 {
		br = v
		goto z
	}
	goto az
bb:
	br = u
	goto z
a9:
	bs = T<<5 | 8
	goto ba
l:
	goto aI
aB:
	h = cC
	goto aC
u:
	cF = *(*int32)(unsafe.Add(a, uint32(k)+52))
	bA = 0
	m.StepsLeft = b - 1
	cG = Fn8438(m, k, h+cF+1, bA, az)
	a = m.M
	b = m.StepsLeft
	if cG == bA {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < h {
		goto bc
	}
	bM = bC
	bN = bB
bd:
	bO = bN + h
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bO
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(bO+bM))) = uint8(cM)
	goto l
aE:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if by != 0 {
		V = by
		bz = y
		goto aF
	}
	goto u
aG:
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(cE)>>(uint(V)%32))&1 != 0 {
		U = U + 2
		y = bz
		goto aD
	}
	goto aH
bc:
	aB = bB + bC
	if h&1 != 0 {
		goto be
	}
	bF = aB
	bG = r
	bH = h
bf:
	if h != 1 {
		goto bg
	}
bh:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+52))
	bM = cK
	bN = cL
	goto bd
be:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(W) <= 127 {
		goto bi
	}
bj:
	bD = 0
bk:
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bD)
	bE = 1
	bF = aB + bE
	bG = r + 2
	bH = h - bE
	goto bf
bi:
	cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(W)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(cH)>>(uint(W)%32))&1 != 0 {
		bD = W
		goto bk
	}
	goto bj
bg:
	X = bF
	Y = bG
	bI = bH + 2
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if uint32(Z) <= 127 {
		goto bm
	}
bn:
	bJ = 0
bo:
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bJ)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Y+2))))
	if uint32(aa) <= 127 {
		goto bp
	}
bq:
	bK = 0
br:
	*(*uint8)(unsafe.Add(a, uint32(X+1))) = uint8(bK)
	aC = 2
	bL = bI - aC
	if aC < bL {
		X = X + aC
		Y = Y + 4
		bI = bL
		goto bl
	}
	goto bh
bm:
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(cI)>>(uint(Z)%32))&1 != 0 {
		bJ = Z
		goto bo
	}
	goto bn
bp:
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(cJ)>>(uint(aa)%32))&1 != 0 {
		bK = aa
		goto br
	}
	goto bq
ae:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto ah
an:
	ab = 0
	m.StepsLeft = b - 1
	cV = Fn8485(m, e, 8637602, ab, ab, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aF
	m.StepsLeft = b - 1
	cW = Fn1018(m, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cW
	dc = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = dc
	m.StepsLeft = b - 1
	cX = Fn8479(m, cV, i, ab)
	a = m.M
	b = m.StepsLeft
	goto aq
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	cY = Fn8475(m, i+8)
	a = m.M
	b = m.StepsLeft
	bV = cY
	goto ap
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25543456
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if da != 2 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if C == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bY = 0
	if base.B2i32(aI == bY)|base.B2i32(aI == 25542640) == bY {
		goto bs
	}
bt:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bZ = 0
	if base.B2i32(aJ == bZ)|base.B2i32(aJ == 25542640) == bZ {
		goto bu
	}
bv:
	if C == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	goto A
ar:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto as
at:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	de = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(s))) = dh
	goto j
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c4 = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(c4)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c3
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+13))
	*(*int32)(unsafe.Add(a, uint32(l1)+13)) = c6
	dd = *(*int64)(unsafe.Add(a, uint32(e)+5))
	*(*int64)(unsafe.Add(a, uint32(l1)+5)) = dd
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+17))
	*(*int32)(unsafe.Add(a, uint32(l1)+17)) = c7
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+21)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(c8)
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+23))
	*(*int32)(unsafe.Add(a, uint32(l1)+23)) = c9
	goto A
bs:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto bv
}
func Fn9123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, p, l, K, L, d, aN, t, N, u, aO, O, P, aP, Q int32
	var v, R, S, w, x, T, aQ, U, aR, V, h, f, W, aS, aT, aU int32
	var aV, aW, aX, aY, X, Y, Z, aa, y, aZ, q, ab, a0, a1, a2, a3 int32
	var i, ac, ad, a4, z, ae, A, a5, af, ag, a6, ah, r, ai, aj, ak int32
	var B, C, al, a7, am, a8, an, j, n, a9, ba, ao, ap, aq, ar, D int32
	var bb, as, bc, bd, be, bf, at, au, av, e, bg, E, aw, F, bh, ax int32
	var ay, bi, az, G, aA, aB, H, I, aC, aD, bj, aE, bk, aF, k, o int32
	var bl, bm, aG, aH, aI, aJ, J, bn, aK, bo, bp, bq, br, aL, aM, g int32
	s = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p <= s {
		goto k
	}
	if l1 == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = ad * 12
	ae = ad
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = ae + 1
	if a4 <= A {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	af = 12
	ag = z + af
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+z+af)))
	if a6 < 0 {
		z = ag
		ae = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah == 0 {
		goto c
	}
	j = ag + ah
n:
	n = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= a9 {
		goto o
	}
p:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	as = bb - 1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = as
	if as != 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bc - 1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bd != 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
d:
	at = 1
	if p == at {
		g = at
		goto a
	}
	au = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	E = av * 12
	aw = av
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = aw + 1
	if bg <= F {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = 12
	ay = E + ax
	bi = *(*int32)(unsafe.Add(a, uint32(bh+E+ax)))
	if bi < 0 {
		E = ay
		aw = F
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if az == 0 {
		goto e
	}
	k = ay + az
t:
	o = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 <= bl {
		goto u
	}
v:
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = bn - 1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aK
	if aK != 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bo - 1
	bp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bp == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
f:
	aL = 1
	aM = au + aL
	if aM != p {
		au = aM
		goto r
	}
	g = aL
a:
	m.StepsLeft = b
	return base.I32_extend8_s(g)
k:
	m.StepsLeft = b
	return 0
l:
	l = s
	K = s
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = L * 12
	N = L
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = N + 1
	if aN <= u {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	O = 12
	P = t + O
	aP = *(*int32)(unsafe.Add(a, uint32(aO+t+O)))
	if aP < 0 {
		t = P
		N = u
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q == 0 {
		goto g
	}
	h = P + Q
z:
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aS == 0 {
		goto A
	}
B:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aU != 0 {
		goto C
	}
D:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 <= aX {
		goto E
	}
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = 1
	ab = aZ - q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ab
	if ab != 0 {
		i = q
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a0 - 1
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a1 != 0 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	i = q
b:
	ac = K + 1
	if ac != p {
		l = i
		K = ac
		goto x
	}
	g = i
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	v = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if v < R {
		goto H
	}
	S = v
I:
	w = 0
	x = v
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == S {
		g = l
		goto a
	}
	T = w + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	U = x + 12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+x)))
	if aR < 0 {
		w = T
		x = U
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T - 1
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if V == 0 {
		g = l
		goto a
	}
	h = V + U - 12
	goto z
H:
	S = R
	goto I
A:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == aT {
		i = l
		goto b
	}
	goto B
C:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aV != 1 {
		i = l
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aW != 0 {
		i = l
		goto b
	}
	goto D
E:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aY - 1
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if Y == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Z == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
h:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = 0
	if base.B2i32(aa == y)|base.B2i32(X == y) == y {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 2147483648
	goto F
K:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	goto L
G:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	i = q
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	r = 0
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if r < ai {
		goto M
	}
	aj = r
N:
	ak = 0
	B = ak
	C = ak
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == aj {
		g = r
		goto a
	}
	al = B + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	am = C + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+C)))
	if a8 < 0 {
		B = al
		C = am
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al - 1
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an == 0 {
		g = r
		goto a
	}
	j = an + am - 12
	goto n
M:
	aj = ai
	goto N
o:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ba - 1
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ap == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aq == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, aq)
	a = m.M
	b = m.StepsLeft
i:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = 0
	if base.B2i32(ar == D)|base.B2i32(ao == D) == D {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 2147483648
	goto p
P:
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, ao)
	a = m.M
	b = m.StepsLeft
	goto Q
q:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	G = 0
	aA = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if G < aA {
		goto R
	}
	aB = G
S:
	H = 0
	I = G
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	if H == aB {
		g = aC
		goto a
	}
	aD = H + 1
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = I + 12
	bk = *(*int32)(unsafe.Add(a, uint32(bj+I)))
	if bk < 0 {
		H = aD
		I = aE
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD - 1
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF == 0 {
		g = aC
		goto a
	}
	k = aF + aE - 12
	goto t
R:
	aB = aA
	goto S
u:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bm - 1
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aH == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aI == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32))(m, aI)
	a = m.M
	b = m.StepsLeft
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = 0
	if base.B2i32(aJ == J)|base.B2i32(aG == J) == J {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 2147483648
	goto v
U:
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32))(m, aG)
	a = m.M
	b = m.StepsLeft
	goto V
w:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn9302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, bK, c, d, J, aI, K, aJ, aK, L, aL, N, aM, aN, O, aO int32
	var aP, P, aQ, aR, Q, aS, g, k, h, s, bL, R, x, y, S, aT int32
	var T, aU, aV, U, z, V, A, aW, aX, aY, W, X, B, aZ, Y, a0 int32
	var a1, Z, i, l, a2, a3, a4, bM, n, aa, a5, ab, ac, ad, C, a6 int32
	var ae, af, ag, a7, ah, ai, aj, D, a8, ak, al, a9, bN, am, bO, bP int32
	var bQ, bR, ba, bS, bT, bU, bV, bW, bX, bb, bY, bZ, b0, b1, b2, e int32
	var o, b3, b4, b5, bc, bd, be, bf, E, bg, an, ao, bh, ap, b6, b7 int32
	var bi, aq, bj, ar, as, bk, b8, at, au, av, F, aw, b9, ca, bl, bm int32
	var ax, ay, az, aA, bn, aB, bo, cb, bp, cc, cd, bq, t, br, ce, cf int32
	var u, bs, G, H, cg, ch, bt, v, aC, f, ci, cj, ck, q, aD, cl int32
	var bu, cm, bv, cn, bw, co, bx, cp, by, cq, bz, cr, j, bA, bB, cs int32
	var w, r, ct, bC, bD, bE, I, cu, cv, aE, bF, cw, cx, cy, bG, aF int32
	var cz, cA, p, cB, bH, cC, bI, cD, bJ int32
	var aG, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	aH = 0
	bK = m.G0
	c = bK - 176
	m.G0 = c
	d = c + 80
	J = 24
	if (d^l1)&3 != 0 {
		goto r
	}
	if l1&3 == 0 {
		goto s
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aI)
	if aI == 0 {
		goto t
	}
	K = c + 81
	aJ = 23
	aK = 0
	L = l1 + 1
	if base.B2i32(L&3 == aK)|0 == aK {
		goto u
	}
	g = aJ
	k = L
	h = K
	s = 1
e:
	if s == 0 {
		Z = h
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bL == 0 {
		goto v
	}
	if uint32(g) < 4 {
		z = g
		V = k
		A = h
		goto j
	}
	R = g
	x = k
	y = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	aT = -2139062144
	if (16843008-S|S)&aT != aT {
		aW = R
		aX = x
		aY = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	T = 4
	aU = y + T
	aV = x + T
	U = R - T
	if 3 < uint32(U) {
		R = U
		x = aV
		y = aU
		goto w
	}
	z = U
	V = aV
	A = aU
j:
	if z == 0 {
		Z = A
		goto i
	}
	aW = z
	aX = V
	aY = A
x:
	W = aW
	X = aX
	B = aY
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aZ)
	if aZ == 0 {
		goto z
	}
	Y = 1
	a0 = B + Y
	a1 = W - Y
	if a1 != 0 {
		W = a1
		X = X + Y
		B = a0
		goto y
	}
	Z = a0
i:
	i = 0
	l = Z
b:
	if i != 0 {
		goto A
	}
B:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(a2)
	a3 = 45
	m.StepsLeft = b - 1
	a4 = Fn1014(m, d, a3)
	a = m.M
	b = m.StepsLeft
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if bM == a3 {
		goto C
	}
	n = a2
D:
	if n != 0 {
		goto E
	}
	am = aH
F:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO == 6386277 {
		e = aH
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bP|(bQ^1918985593) == 0 {
		goto G
	}
	aG = *(*int64)(unsafe.Add(a, uint32(d)))
	if aG == 32199698154616177 {
		goto H
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = c + 84
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if bR^1953394541|(bS^104) == 0 {
		goto I
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT|(bU^1801807223) == 0 {
		e = 4
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(d)))
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(c+88))))
	if cE^8020179002706978167|(cF^6845550) == 0 {
		goto J
	}
	if aG == 34165556108420471 {
		goto K
	}
	cG = *(*int64)(unsafe.Add(a, uint32(d)))
	cH = int64(*(*uint16)(unsafe.Add(a, uint32(c+88))))
	if cG^7018113890281677156|(cH^114) == 0 {
		goto L
	}
	cI = *(*int64)(unsafe.Add(a, uint32(d)))
	cJ = *(*int64)(unsafe.Add(a, uint32(c+87)))
	if cI^5726715485104727415|(cJ^29401415240476239) == 0 {
		e = 8
		goto a
	}
	if base.I32_wrap_i64(aG) == 7954788 {
		goto M
	}
	cK = *(*int64)(unsafe.Add(a, uint32(d)))
	cL = int64(*(*uint16)(unsafe.Add(a, uint32(c+88))))
	if cK^8028073590768886116|(cL^100) == 0 {
		goto N
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if bV|(bW^1920298856) == 0 {
		goto O
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = c + 83
	bY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bX^1970170221|(bY^6648949) == 0 {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bZ^1868785011|(b0^6581871) == 0 {
		goto Q
	}
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(c+96))))
	cN = *(*int64)(unsafe.Add(a, uint32(d)))
	cO = *(*int64)(unsafe.Add(a, uint32(c+88)))
	if cM|(cN^7957695015191409254|(cO^7236844123923377249)) == 0 {
		goto R
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1|(b2^1701736314) != 0 {
		goto c
	}
	e = 15
a:
	o = c + 152
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+44))
	m.StepsLeft = b - 1
	m.T0[b4].(func(*base.Module, int32, int32, int32))(m, o, l2, l4)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < b5 {
		goto c
	}
	bc = 8477026
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if be != 0 {
		goto S
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bk <= 0 {
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	au = bk
	av = bd
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(uint32(au+av) >> 1)
	aw = *(*int32)(unsafe.Add(a, uint32(b8+F<<2)))
	if 0 <= aw {
		goto V
	}
	ca = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bl = ca + aw&2147483647
W:
	m.StepsLeft = b - 1
	bm = Fn1015(m, bc, bl)
	a = m.M
	b = m.StepsLeft
	if bm < 0 {
		goto X
	}
	if bm == 0 {
		az = F
		aA = at
		goto k
	}
	ax = au
	ay = F + 1
Y:
	if ay < ax {
		au = ax
		av = ay
		goto U
	}
	t = 0
f:
	if t == 0 {
		goto c
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	m.StepsLeft = b - 1
	u = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+16, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	if u == br {
		goto Z
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if -1 <= G {
		goto aa
	}
ab:
	bt = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(bt)
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 0
	f = bt
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	ci = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ci {
		p = f
		goto d
	}
	cj = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	q = Fn8750(m, c+16, ck+e*192+am<<6+1080, 0)
	a = m.M
	b = m.StepsLeft
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if 32 <= uint32(aD) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	if aD&4 == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bx = co - 4
	cp = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = cp - 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	if by != 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bz = cq - 4
	if bz == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
h:
	if uint32(f&65535) < 32 {
		p = f
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	j = Fn8750(m, cr+e*192+am<<6+1080, c+80, 0)
	a = m.M
	b = m.StepsLeft
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if bA&17 != 0 {
		goto g
	}
	bB = j + 6
	cs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	w = base.I32_extend16_s(bA)
	if w < 0 {
		goto ad
	}
	r = w >> 5
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bC = w & 2
	if bC != 0 {
		goto af
	}
	bD = ct
ag:
	if r < bD {
		goto ah
	}
	if r == 2147483647 {
		goto g
	}
m:
	aE = 0
	bF = 1
	m.StepsLeft = b - 1
	cw = Fn8754(m, j, r+bF, -1, bF, aE, aE)
	a = m.M
	b = m.StepsLeft
	if cw == aE {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cy&2 != 0 {
		goto ai
	}
	bG = cx
aj:
	aF = bG
n:
	cz = 0
	*(*uint16)(unsafe.Add(a, uint32(aF+r<<1))) = uint16(cz)
g:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+84)))
	p = cA
d:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	if p&4 == 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bH = cB - 4
	cC = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = cC - 1
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI
	if bI != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bJ = cD - 4
	if bJ == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = c + 176
	m.StepsLeft = b
	return
r:
	z = J
	V = l1
	A = d
	goto j
s:
	g = J
	k = l1
	h = d
	s = 1
	goto e
t:
	i = J
	l = d
	goto b
u:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aL)
	if aL == 0 {
		i = aJ
		l = K
		goto b
	}
	N = c + 82
	aM = 22
	aN = 0
	O = l1 + 2
	if base.B2i32(O&3 == aN)|0 != aN {
		g = aM
		k = O
		h = N
		s = 1
		goto e
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aO)
	if aO == 0 {
		i = aM
		l = N
		goto b
	}
	aP = 3
	P = c + 83
	aQ = 21
	aR = 0
	Q = l1 + aP
	if base.B2i32(Q&aP == aR)|0 != aR {
		g = aQ
		k = Q
		h = P
		s = 1
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aS)
	if aS == 0 {
		i = aQ
		l = P
		goto b
	}
	g = 20
	k = l1 + 4
	h = c + 84
	s = 1
	goto e
v:
	i = g
	l = h
	goto b
z:
	i = W
	l = B
	goto b
A:
	base.MemoryFill(m, l, int32(0), i)
	goto B
C:
	n = a4
	goto D
E:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(aa == 0)|base.B2i32(aa != a5) != 0 {
		ae = aa
		af = a5
		goto o
	}
	ab = 8401855
	ac = n + 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if C == 0 {
		ae = C
		af = ad
		goto o
	}
	a6 = 1
	if C == ad {
		ab = ab + a6
		ac = ac + a6
		goto ak
	}
	ae = C
	af = ad
o:
	if ae-af != 0 {
		goto al
	}
	a9 = 2
am:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bN)
	am = a9
	goto F
al:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(ag == 0)|base.B2i32(ag != a7) != 0 {
		ak = ag
		al = a7
		goto p
	}
	ah = 8408911
	ai = n + 1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if D == 0 {
		ak = D
		al = aj
		goto p
	}
	a8 = 1
	if D == aj {
		ah = ah + a8
		ai = ai + a8
		goto an
	}
	ak = D
	al = aj
p:
	a9 = base.B2i32(ak-al == 0)
	goto am
G:
	e = 1
	goto a
H:
	e = 2
	goto a
I:
	e = 3
	goto a
J:
	e = 5
	goto a
K:
	e = 6
	goto a
L:
	e = 7
	goto a
M:
	e = 9
	goto a
N:
	e = 10
	goto a
O:
	e = 11
	goto a
P:
	e = 12
	goto a
Q:
	e = 13
	goto a
R:
	e = 14
	goto a
k:
	bn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bn != 0 {
		goto ao
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+az<<2)))
	bq = cd
ap:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bq
	t = 1
	goto f
S:
	bf = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bf <= 0 {
		goto aq
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(E)+20))
	an = bf
	ao = bd
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = an + ao
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(be+bh&-2))))
	if ap < bg {
		goto as
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bi = b7 + ap + (0 - bg)
at:
	aq = int32(uint32(bh) >> 1)
	m.StepsLeft = b - 1
	bj = Fn1015(m, bc, bi)
	a = m.M
	b = m.StepsLeft
	if bj < 0 {
		goto au
	}
	if bj == 0 {
		az = aq
		aA = E
		goto k
	}
	ar = an
	as = aq + 1
av:
	if as < ar {
		an = ar
		ao = as
		goto ar
	}
	t = 0
	goto f
aq:
	t = 0
	goto f
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bi = b6 + ap
	goto at
au:
	ar = aq
	as = ao
	goto av
T:
	t = 0
	goto f
V:
	b9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bl = b9 + aw
	goto W
X:
	ax = F
	ay = av
	goto Y
ao:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(bn+az<<1))))
	bo = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	if bo <= aB {
		goto aw
	}
	bp = aB
ax:
	bq = bp | 1610612736
	goto ap
aw:
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	bp = cb + (aB - bo)
	goto ax
Z:
	bs = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(bs)
	f = bs
	goto l
q:
	if v <= 1023 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = v
	aC = 65512
az:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = u
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = v + 1
	f = aC
	goto l
aa:
	if G == -1 {
		goto aA
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(u+G<<1))))
	if ch == 0 {
		v = G
		goto q
	}
	goto ab
aA:
	H = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(H+u))))
	if cg != 0 {
		H = H + 2
		goto aB
	}
	v = H >> 1
	goto q
ay:
	aC = v<<5 | 8
	goto az
ac:
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	if aD&4 == 0 {
		p = f
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bu = cl - 4
	cm = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = cm - 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		p = f
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bw = cn - 4
	if bw == 25542640 {
		p = f
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, bw)
	a = m.M
	b = m.StepsLeft
	p = f
	goto d
ad:
	r = cs
	goto ae
af:
	bD = 29
	goto ag
ah:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bC != 0 {
		goto aC
	}
	I = bE
aD:
	if w&8 != 0 {
		goto aE
	}
	if w&4 == 0 {
		aF = I
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bE-4)))
	if cv != 1 {
		goto m
	}
	aF = I
	goto n
aC:
	I = bB
	goto aD
aE:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(I+r<<1))))
	if cu != 0 {
		goto m
	}
	goto g
ai:
	bG = bB
	goto aj
}
func Fn10074(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, au, b, av, k, aw, ax, I, ay, J, az, K, aA, aB, L, aC int32
	var e, aD, aE, N, aF, O, P, t, aG, Q, R, S, u, l, T, v int32
	var w, U, V, x, y, z, aH, aI, aJ, aK, aL, W, X, aM, n, aN int32
	var f, aO, Y, A, aP, aQ, Z, aR, p, aa, aS, ab, ac, ad, h, ae int32
	var af, B, aT, aU, aV, aW, aX, aY, aZ, ag, q, g, ah, ai, o, a0 int32
	var r, C, a1, aj, a2, ak, a3, a4, a5, a6, al, a7, s, D, a8, a9 int32
	var am, ba, bb, bc, an, bd, be, bf, d, bg, bh, ao, ap, bi, aq, bj int32
	var ar, as int32
	var E, i, F int64
	var at, G, j float64
	_, _, _, _ = aF, aN, bf, bg
	H = 0
	au = m.G0
	b = au - 432
	m.G0 = b
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	if H < av {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k == 0 {
		goto o
	}
	if l3|base.F64_ne(l1, l1) != 0 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[84]))))
	if aB&1 == 0 {
		goto c
	}
	E = base.I64_reinterpret_f64(l1)
	at = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(l1), at) != 0 {
		G = at
		goto g
	}
	if E < 0 {
		G = base.F64_ceil(l1)
		goto g
	}
	G = base.F64_floor(l1)
g:
	if base.B2i32(9218868437227405312 < uint64(E&9223372036854775807))|(base.F64_le(l1, float64(-2.147483648e+09))|base.F64_gt(l1, float64(2.147483647e+09))|base.F64_ne(G, l1)) != 0 {
		goto c
	}
	L = base.I32_trunc_sat_f64_s(l1)
	aC = m.G0
	e = aC - 48
	m.G0 = e
	if base.I32_wrap_i64(int64(uint64(E)>>63)) != 0 {
		goto p
	}
	O = L
q:
	P = e + 42
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[85]))))
	if aG <= 0 {
		n = P
		goto h
	}
	Q = 1
	R = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[86]))))
	if R <= Q {
		goto r
	}
	S = R
s:
	u = O
	l = P
	T = t
	v = 0
	w = 0
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(u == 0)&base.B2i32(uint32(S&255) <= uint32(w&255)) != 0 {
		n = l
		goto h
	}
	if v&255 != 3 {
		x = l
		y = v + 1
		goto i
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T)+uint32(_consts[87]))))
	if U == 0 {
		x = l
		y = 4
		goto i
	}
	V = l - 2
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(U)
	x = V
	y = 1
i:
	m.StepsLeft = c - 1
	Fn1000(m, e+8, u)
	a = m.M
	c = m.StepsLeft
	z = x - 2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+uint32(_consts[88]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	aK = aI + aJ
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = base.I32_extend8_s(w + 1)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(X)+uint32(_consts[85]))))
	if W < aM {
		u = aL
		l = z
		T = X
		v = y
		w = W
		goto t
	}
	n = z
h:
	m.StepsLeft = c - 1
	aN = Fn8749(m, l2, n, 0, 13-(n-(e+16))>>1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	m.G0 = e + 48
b:
	m.G0 = b + 432
	m.StepsLeft = c
	return l2
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aw&4 == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	I = ax - 4
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	K = az - 4
	if K == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, K)
	a = m.M
	c = m.StepsLeft
d:
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aA)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	goto b
c:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(f)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+300)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25887292
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+352)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 8637602
	aO = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+370)) = uint8(aO)
	*(*uint16)(unsafe.Add(a, uint32(b)+368)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(f)
	if base.I64_reinterpret_f64(l1) < i {
		goto u
	}
	j = l1
	A = H
v:
	if base.F64_ne(j, j) != 0 {
		goto w
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto x
	}
	if base.F64_eq(j, float64(0)) != 0 {
		p = k
		goto e
	}
	Z = b + 296
	m.StepsLeft = c - 1
	Fn9530(m, Z, j)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9517(m, Z)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = aR
e:
	m.StepsLeft = c - 1
	Fn9548(m, p+752, b+8, l4)
	a = m.M
	c = m.StepsLeft
	if l3 == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aa {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25872948
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ac
	if ab < ac {
		goto y
	}
	ad = ab >> 5
z:
	m.StepsLeft = c - 1
	h = Fn1061(m, 20)
	a = m.M
	c = m.StepsLeft
	if h == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 25857492
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	m.StepsLeft = c - 1
	af = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = af
	if af == ae {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8
j:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = h
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+424)) = uint8(B)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = F
	m.StepsLeft = c - 1
	aT = Fn9495(m, b+8, b+400, B)
	a = m.M
	c = m.StepsLeft
	if aT == B {
		goto B
	}
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+408))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+376))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	m.StepsLeft = c - 1
	m.T0[aY].(func(*base.Module, int32, int32, int32, int32))(m, b+376, aU, aV, aW)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	aZ = Fn9495(m, b+8, b+400, 0)
	a = m.M
	c = m.StepsLeft
	if aZ != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25872948
	ag = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if ag == 0 {
		goto a
	}
	q = ag
D:
	g = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if base.B2i32(g == ah)|base.B2i32(ah < ai) != 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o == 0 {
		goto E
	}
	if o&3 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.StepsLeft = c - 1
	m.T0[a4].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 25837912
	ba = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bc != 0 {
		goto H
	}
	an = b + 16
I:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	be = *(*int32)(unsafe.Add(a, uint32(b+400)+4))
	m.StepsLeft = c - 1
	bf = Fn8749(m, be, ba<<1+an, 0, bd)
	a = m.M
	c = m.StepsLeft
	d = b + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = 25887292
	m.StepsLeft = c - 1
	bg = Fn9506(m, b+360)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 25882208
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+344)))
	if bh == 1 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25879664
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	if bi == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if aq == 25542640 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, aq)
	a = m.M
	c = m.StepsLeft
l:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bj != 1 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ar != 25542640 {
		goto L
	}
M:
	as = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if as == 25542640 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, as)
	a = m.M
	c = m.StepsLeft
m:
	goto b
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+uint32(_consts[89]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(aE)
	N = 0
	m.StepsLeft = c - 1
	aF = Fn8749(m, l2, e+16, N, 1)
	a = m.M
	c = m.StepsLeft
	O = N - L
	goto q
r:
	S = Q
	goto s
u:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(Y)
	j = base.F64_neg(l1)
	A = Y
	goto v
w:
	aP = A | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(aP)
	p = k
	goto e
x:
	aQ = A | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(aQ)
	p = k
	goto e
y:
	ad = aS
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 7
	goto j
B:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 25872948
	q = l3
	goto D
f:
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if D != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	if s != 0 {
		goto P
	}
	am = -1
Q:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = am
	goto a
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.StepsLeft = c - 1
	m.T0[a6].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	al = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if al < a7 {
		goto a
	}
	s = al
	goto f
n:
	if g == 0 {
		goto a
	}
	goto G
k:
	if ai <= 0 {
		s = g
		goto f
	}
	goto n
R:
	r = a0 + 12
	C = 2
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if C+1 < o {
		goto T
	}
	aj = 0
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(r-4)))
	if a2 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
	goto n
F:
	if o < 3 {
		s = g
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	goto R
T:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = a1
	goto U
V:
	ak = C + 4
	if o <= ak {
		goto k
	}
	r = r + 16
	C = ak
	goto S
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	m.StepsLeft = c - 1
	m.T0[a9].(func(*base.Module, int32))(m, D)
	a = m.M
	c = m.StepsLeft
	goto O
P:
	am = 0
	goto Q
H:
	an = bb
	goto I
J:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+336))
	if ao != 25542640 {
		goto W
	}
X:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+344)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = ap
	goto K
W:
	m.StepsLeft = c - 1
	Fn1062(m, ao)
	a = m.M
	c = m.StepsLeft
	goto X
L:
	m.StepsLeft = c - 1
	Fn1062(m, ar)
	a = m.M
	c = m.StepsLeft
	goto M
}
func Fn10185(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, l, C, c, n, aD, d, aE, o, e, aF, D, E, F, G, H int32
	var I, aG, aH, J, K, aI, aJ, aK, aL, L, p, N, aM, aN, O, P int32
	var aO, Q, aP, f, R, S, q, T, U, aQ, V, aR, aS, aT, r, W int32
	var aU, aV, g, aW, aX, X, Y, s, Z, aa, aY, ab, aZ, a0, a1, t int32
	var ac, h, a2, a3, ad, ae, u, af, ag, a4, ah, a5, a6, a7, v, ai int32
	var i, a8, a9, aj, ak, w, al, am, ba, an, bb, bc, bd, x, ao, j int32
	var be, bf, ap, aq, y, ar, as, bg, at, bh, bi, bj, z, au, k, bk int32
	var bl, av, aw, A, ax, ay, bm, az, bn, bo, bp, B, aA, aB int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int64
	var bG, bH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aG, aI, aK, aO, aS, aV, aX, a0, a3, a6, a9, bc, bf, bi, bl, bo
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	l = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if l == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(l)))
		if C == 0 {
		} else {
			c = C
			n = l + 4
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aD = m.G0
				d = aD - 16
				m.G0 = d
				aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
				o = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
				if o < 0 {
					e = aE
				} else {
					e = o >> 5
				}
				if e != 0 {
					aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
					if o&2 != 0 {
						D = c + 10
					} else {
						D = aF
					}
					E = e >> 31 & e
					F = e - E
					if e < F {
						G = e
					} else {
						G = F
					}
					H = 0
					if H <= e {
						I = G
					} else {
						I = H
					}
					m.StepsLeft = b - 1
					aG = Fn8749(m, l0, D, E, I)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				aH = 58
				*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(aH)
				J = 0
				K = 1
				m.StepsLeft = b - 1
				aI = Fn8749(m, l0, d+6, J, K)
				a = m.M
				b = m.StepsLeft
				aJ = 10
				*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(aJ)
				m.StepsLeft = b - 1
				aK = Fn8749(m, l0, d+8, J, K)
				a = m.M
				b = m.StepsLeft
				aL = *(*int32)(unsafe.Add(a, uint32(c)+72))
				if aL != 0 {
					L = 0
					p = L
					N = L
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						aM = *(*int32)(unsafe.Add(a, uint32(c)+68))
						aN = *(*int32)(unsafe.Add(a, uint32(aM+p)))
						m.StepsLeft = b - 1
						Fn10222(m, aN, l0)
						a = m.M
						b = m.StepsLeft
						O = 10
						*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(O)
						P = 1
						m.StepsLeft = b - 1
						aO = Fn8749(m, l0, d+O, 0, P)
						a = m.M
						b = m.StepsLeft
						Q = N + P
						aP = *(*int32)(unsafe.Add(a, uint32(c)+72))
						if uint32(Q) < uint32(aP) {
							p = p + 4
							N = Q
							continue
						}
						break
						break
					}
				} else {
				}
				f = *(*int32)(unsafe.Add(a, uint32(c)+80))
				if f == 0 {
				} else {
					bq = *(*int64)(unsafe.Add(a, uint32(f)))
					if uint64(bq+4) <= 2 {
						R = *(*int32)(unsafe.Add(a, uint32(c)+112))
						if R == 0 {
						} else {
							S = 0
							q = S
							T = S
							U = R
							for {
								b--
								if b < 0 {
									b = base.StepsOut(m, b)
								}
								aQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
								V = *(*int32)(unsafe.Add(a, uint32(aQ+q)))
								br = *(*int64)(unsafe.Add(a, uint32(V)))
								bs = *(*int64)(unsafe.Add(a, uint32(f)))
								if br == bs {
									m.StepsLeft = b - 1
									Fn10222(m, V, l0)
									a = m.M
									b = m.StepsLeft
									aR = 10
									*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aR)
									m.StepsLeft = b - 1
									aS = Fn8749(m, l0, d+12, 0, 1)
									a = m.M
									b = m.StepsLeft
									aT = *(*int32)(unsafe.Add(a, uint32(c)+112))
									r = aT
								} else {
									r = U
								}
								W = T + 1
								if uint32(W) < uint32(r) {
									q = q + 4
									T = W
									U = r
									continue
								}
								break
								break
							}
						}
					} else {
						m.StepsLeft = b - 1
						Fn10222(m, f, l0)
						a = m.M
						b = m.StepsLeft
						aU = 10
						*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(aU)
						m.StepsLeft = b - 1
						aV = Fn8749(m, l0, d+14, 0, 1)
						a = m.M
						b = m.StepsLeft
					}
				}
				g = *(*int32)(unsafe.Add(a, uint32(c)+84))
				if g == 0 {
				} else {
					bt = *(*int64)(unsafe.Add(a, uint32(g)))
					if 3 <= uint64(bt+4) {
						m.StepsLeft = b - 1
						Fn10222(m, g, l0)
						a = m.M
						b = m.StepsLeft
						aW = 10
						*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(aW)
						m.StepsLeft = b - 1
						aX = Fn8749(m, l0, d+14, 0, 1)
						a = m.M
						b = m.StepsLeft
					} else {
						X = *(*int32)(unsafe.Add(a, uint32(c)+112))
						if X == 0 {
						} else {
							Y = 0
							s = Y
							Z = Y
							aa = X
							for {
								b--
								if b < 0 {
									b = base.StepsOut(m, b)
								}
								aY = *(*int32)(unsafe.Add(a, uint32(c)+108))
								ab = *(*int32)(unsafe.Add(a, uint32(aY+s)))
								bu = *(*int64)(unsafe.Add(a, uint32(ab)))
								bv = *(*int64)(unsafe.Add(a, uint32(g)))
								if bu == bv {
									m.StepsLeft = b - 1
									Fn10222(m, ab, l0)
									a = m.M
									b = m.StepsLeft
									aZ = 10
									*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aZ)
									m.StepsLeft = b - 1
									a0 = Fn8749(m, l0, d+12, 0, 1)
									a = m.M
									b = m.StepsLeft
									a1 = *(*int32)(unsafe.Add(a, uint32(c)+112))
									t = a1
								} else {
									t = aa
								}
								ac = Z + 1
								if uint32(ac) < uint32(t) {
									s = s + 4
									Z = ac
									aa = t
									continue
								}
								break
								break
							}
						}
					}
				}
				h = *(*int32)(unsafe.Add(a, uint32(c)+88))
				if h == 0 {
				} else {
					bw = *(*int64)(unsafe.Add(a, uint32(h)))
					if 3 <= uint64(bw+4) {
						m.StepsLeft = b - 1
						Fn10222(m, h, l0)
						a = m.M
						b = m.StepsLeft
						a2 = 10
						*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(a2)
						m.StepsLeft = b - 1
						a3 = Fn8749(m, l0, d+14, 0, 1)
						a = m.M
						b = m.StepsLeft
					} else {
						ad = *(*int32)(unsafe.Add(a, uint32(c)+112))
						if ad == 0 {
						} else {
							ae = 0
							u = ae
							af = ae
							ag = ad
							for {
								b--
								if b < 0 {
									b = base.StepsOut(m, b)
								}
								a4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
								ah = *(*int32)(unsafe.Add(a, uint32(a4+u)))
								bx = *(*int64)(unsafe.Add(a, uint32(ah)))
								by = *(*int64)(unsafe.Add(a, uint32(h)))
								if bx == by {
									m.StepsLeft = b - 1
									Fn10222(m, ah, l0)
									a = m.M
									b = m.StepsLeft
									a5 = 10
									*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(a5)
									m.StepsLeft = b - 1
									a6 = Fn8749(m, l0, d+12, 0, 1)
									a = m.M
									b = m.StepsLeft
									a7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
									v = a7
								} else {
									v = ag
								}
								ai = af + 1
								if uint32(ai) < uint32(v) {
									u = u + 4
									af = ai
									ag = v
									continue
								}
								break
								break
							}
						}
					}
				}
				i = *(*int32)(unsafe.Add(a, uint32(c)+92))
				if i == 0 {
				} else {
					bz = *(*int64)(unsafe.Add(a, uint32(i)))
					if 3 <= uint64(bz+4) {
						m.StepsLeft = b - 1
						Fn10222(m, i, l0)
						a = m.M
						b = m.StepsLeft
						a8 = 10
						*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(a8)
						m.StepsLeft = b - 1
						a9 = Fn8749(m, l0, d+14, 0, 1)
						a = m.M
						b = m.StepsLeft
					} else {
						aj = *(*int32)(unsafe.Add(a, uint32(c)+112))
						if aj == 0 {
						} else {
							ak = 0
							w = ak
							al = ak
							am = aj
							for {
								b--
								if b < 0 {
									b = base.StepsOut(m, b)
								}
								ba = *(*int32)(unsafe.Add(a, uint32(c)+108))
								an = *(*int32)(unsafe.Add(a, uint32(ba+w)))
								bA = *(*int64)(unsafe.Add(a, uint32(an)))
								bB = *(*int64)(unsafe.Add(a, uint32(i)))
								if bA == bB {
									m.StepsLeft = b - 1
									Fn10222(m, an, l0)
									a = m.M
									b = m.StepsLeft
									bb = 10
									*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bb)
									m.StepsLeft = b - 1
									bc = Fn8749(m, l0, d+12, 0, 1)
									a = m.M
									b = m.StepsLeft
									bd = *(*int32)(unsafe.Add(a, uint32(c)+112))
									x = bd
								} else {
									x = am
								}
								ao = al + 1
								if uint32(ao) < uint32(x) {
									w = w + 4
									al = ao
									am = x
									continue
								}
								break
								break
							}
						}
					}
				}
				j = *(*int32)(unsafe.Add(a, uint32(c)+96))
				if j == 0 {
				} else {
					bC = *(*int64)(unsafe.Add(a, uint32(j)))
					if 3 <= uint64(bC+4) {
						m.StepsLeft = b - 1
						Fn10222(m, j, l0)
						a = m.M
						b = m.StepsLeft
						be = 10
						*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(be)
						m.StepsLeft = b - 1
						bf = Fn8749(m, l0, d+14, 0, 1)
						a = m.M
						b = m.StepsLeft
					} else {
						ap = *(*int32)(unsafe.Add(a, uint32(c)+112))
						if ap == 0 {
						} else {
							aq = 0
							y = aq
							ar = aq
							as = ap
							for {
								b--
								if b < 0 {
									b = base.StepsOut(m, b)
								}
								bg = *(*int32)(unsafe.Add(a, uint32(c)+108))
								at = *(*int32)(unsafe.Add(a, uint32(bg+y)))
								bD = *(*int64)(unsafe.Add(a, uint32(at)))
								bE = *(*int64)(unsafe.Add(a, uint32(j)))
								if bD == bE {
									m.StepsLeft = b - 1
									Fn10222(m, at, l0)
									a = m.M
									b = m.StepsLeft
									bh = 10
									*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bh)
									m.StepsLeft = b - 1
									bi = Fn8749(m, l0, d+12, 0, 1)
									a = m.M
									b = m.StepsLeft
									bj = *(*int32)(unsafe.Add(a, uint32(c)+112))
									z = bj
								} else {
									z = as
								}
								au = ar + 1
								if uint32(au) < uint32(z) {
									y = y + 4
									ar = au
									as = z
									continue
								}
								break
								break
							}
						}
					}
				}
				k = *(*int32)(unsafe.Add(a, uint32(c)+100))
				if k == 0 {
				} else {
					bF = *(*int64)(unsafe.Add(a, uint32(k)))
					if 3 <= uint64(bF+4) {
						m.StepsLeft = b - 1
						Fn10222(m, k, l0)
						a = m.M
						b = m.StepsLeft
						bk = 10
						*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(bk)
						m.StepsLeft = b - 1
						bl = Fn8749(m, l0, d+14, 0, 1)
						a = m.M
						b = m.StepsLeft
					} else {
						av = *(*int32)(unsafe.Add(a, uint32(c)+112))
						if av == 0 {
						} else {
							aw = 0
							A = aw
							ax = aw
							ay = av
							for {
								b--
								if b < 0 {
									b = base.StepsOut(m, b)
								}
								bm = *(*int32)(unsafe.Add(a, uint32(c)+108))
								az = *(*int32)(unsafe.Add(a, uint32(bm+A)))
								bG = *(*int64)(unsafe.Add(a, uint32(az)))
								bH = *(*int64)(unsafe.Add(a, uint32(k)))
								if bG == bH {
									m.StepsLeft = b - 1
									Fn10222(m, az, l0)
									a = m.M
									b = m.StepsLeft
									bn = 10
									*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(bn)
									m.StepsLeft = b - 1
									bo = Fn8749(m, l0, d+12, 0, 1)
									a = m.M
									b = m.StepsLeft
									bp = *(*int32)(unsafe.Add(a, uint32(c)+112))
									B = bp
								} else {
									B = ay
								}
								aA = ax + 1
								if uint32(aA) < uint32(B) {
									A = A + 4
									ax = aA
									ay = B
									continue
								}
								break
								break
							}
						}
					}
				}
				m.G0 = d + 16
				aB = *(*int32)(unsafe.Add(a, uint32(n)))
				if aB != 0 {
					c = aB
					n = n + 4
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn10926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, cT, c, cU, aV, aW, ab, aX, cV, cW, aY, aZ, cX, cY, am, a0 int32
	var a1, cZ, c0, c1, a2, a3, c2, c3, l, Q, c4, g, c5, c6, c7, c8 int32
	var c9, C, D, ac, a4, da, db, dc, R, dd, de, a5, an, a6, df, dg int32
	var dh, a7, ad, di, a8, U, a9, ba, n, E, ao, dj, F, S, L, dk int32
	var bb, bc, V, ap, dl, bd, be, dm, bf, W, aq, dn, bg, bh, bi, y int32
	var j, do, dp, dq, dr, ds, bj, ae, bk, k, d, bl, dt, du, dv, bm int32
	var dw, dx, dy, bn, bo, bp, dz, bq, af, br, z, dA, bs, dB, bt, A int32
	var G, ar, dC, i, T, o, dD, bu, bv, as, at, au, dE, bw, av, bx int32
	var by, aw, ax, bz, dF, bA, bB, bC, bD, bE, bF, q, r, dG, bG, dH int32
	var bH, dI, bI, dJ, bJ, dK, dL, dM, dN, bK, bL, dO, bM, ay, az, aA int32
	var dP, bN, aB, bO, bP, aC, aD, bQ, dQ, bR, bS, bT, bU, bV, bW, s int32
	var t, dR, bX, dS, bY, dT, bZ, dU, b0, dV, dW, dX, dY, b1, b2, b3 int32
	var B, h, dZ, d0, d1, d2, d3, b4, b5, aE, b6, aF, b7, b8, aG, aH int32
	var b9, d4, ca, cb, cc, cd, ce, cf, u, v, d5, cg, d6, ch, d7, ci int32
	var d8, cj, d9, ea, eb, ec, ck, cl, f, e, cm, ed, ee, ef, eg, cn int32
	var co, eh, ei, cp, cq, cr, ej, ek, el, em, cs, ct, p, en, cu, eo int32
	var ep, cv, eq, er, es, cw, et, eu, ev, cx, ew, ex, ey, cy, ez, aI int32
	var eA, N, eB, cz, cA, ag, eC, aJ, cB, eD, X, ah, eE, aK, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, eN, cC, eO, cD, eP, aL, aM, aN, aO, cE int32
	var eQ, eR, cF, cG, cH, cI, eS, aP, aQ, ai, eT, eU, cJ, Y, eV, eW int32
	var cK int32
	var aR, aS, eX, eY, eZ, e0, e1, cL, e2, e3, e4, e5, e6, Z, aj, w int64
	var H, aT, cM, O, I, e7, cN, cO, e8, aa, ak, x, J, aU, cP, P int64
	var K, e9, cQ, cR, fa, cS int64
	_, _ = dt, dx
	if uint32(l1) <= 1 {
		goto q
	}
	al = l2 + 24
r:
	cT = m.G0
	c = cT - 288
	m.G0 = c
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 136
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 25380808
	aV = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aV
	aW = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aW
	ab = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = cU
	if l1 != 0 {
		goto s
	}
	aX = 8637704
t:
	m.StepsLeft = b - 1
	cV = Fn7583(m, l0, aX, c+144)
	a = m.M
	b = m.StepsLeft
	if cV == 0 {
		Y = 0
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = c + 76
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25380808
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ab
	aY = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cW
	aR = *(*int64)(unsafe.Add(a, uint32(al)))
	aS = aR & -4294967296
	if aS != -523986010112 {
		goto u
	}
v:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	l = *(*int32)(unsafe.Add(a, uint32(c3+56)))
	Q = l + 936
	c4 = m.G0
	g = c4 - 16
	m.G0 = g
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5502(m, g+2, c5)
	a = m.M
	b = m.StepsLeft
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(l+944))))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(g+10))))
	eY = *(*int64)(unsafe.Add(a, uint32(Q)))
	eZ = *(*int64)(unsafe.Add(a, uint32(g)+2))
	if base.B2i32(base.I64_extend_i32_u(c6^c7)&65535|(eY^eZ) == 0) == 0 {
		goto w
	}
x:
	m.G0 = g + 16
	ac = l + 946
	a4 = int32(*(*uint16)(unsafe.Add(a, _consts[90])))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(l+954))))
	cL = *(*int64)(unsafe.Add(a, _consts[91]))
	e2 = *(*int64)(unsafe.Add(a, uint32(l)+946))
	if base.I64_extend_i32_u(a4^da)&65535|(cL^e2) == 0 {
		goto y
	}
z:
	R = c + 84
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+8)))
	*(*uint16)(unsafe.Add(a, uint32(c)+216)) = uint16(dd)
	e4 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = e4
	de = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if de != 0 {
		goto A
	}
B:
	aI = 0
	eA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	m.StepsLeft = b - 1
	N = Fn1181(m, l0, eA, aI, aI)
	a = m.M
	b = m.StepsLeft
	if N == aI {
		goto k
	}
	eB = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cz = eB - 16
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(ag) < uint32(cA) {
		goto C
	}
	cD = cz
D:
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = ag
	eP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if eP == 0 {
		goto k
	}
	aL = 0
	aM = aL
	aN = aL
	aO = aL
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cE-16)))
	eR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eR+aM)))
	*(*int64)(unsafe.Add(a, uint32(cE+aN))) = base.I64_extend_i32_u(cF) | -489626271744
	cG = *(*int32)(unsafe.Add(a, uint32(cF&-1048576)))
	if cG != 0 {
		goto F
	}
G:
	cI = aO + 1
	eS = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(cI) < uint32(eS) {
		aM = aM + 4
		aN = aN + 8
		aO = cI
		goto E
	}
k:
	ai = N
l:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25380808
	eT = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if cJ == aY {
		Y = ai
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
	Y = ai
j:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 25380808
	eV = *(*int32)(unsafe.Add(a, uint32(c)+136))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	cK = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if aW != cK {
		goto H
	}
I:
	m.G0 = c + 288
	if Y != 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return base.B2i32(Y != 0)
q:
	al = 8637704
	goto r
s:
	aX = l2 + 16
	goto t
g:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	ai = 0
	goto l
u:
	if aS == -498216206336 {
		goto L
	}
	if aR&-17179869184 == -532575944704 {
		goto M
	}
	m.StepsLeft = b - 1
	cY = Fn6871(m, l0, al)
	a = m.M
	b = m.StepsLeft
	am = cY
N:
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = am
	a0 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 256
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = a1
	if am == 0 {
		aP = a1
		aQ = a0
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 25530196
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 2
	eX = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eX
	m.StepsLeft = b - 1
	c1 = Fn7685(m, l0, c+264, c0+1032, c+56, 539, c+192)
	a = m.M
	b = m.StepsLeft
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if c1 == 0 {
		aP = a3
		aQ = a2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	goto v
L:
	am = base.I32_wrap_i64(aR)
	goto N
M:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8428180
	if aS == -532575944704 {
		goto O
	}
	aZ = 8529440
P:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aZ
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 256
	aP = cX
	aQ = l0 + 12
	goto g
O:
	aZ = 8480040
	goto P
w:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	*(*uint16)(unsafe.Add(a, uint32(Q)+8)) = uint16(c8)
	e0 = *(*int64)(unsafe.Add(a, uint32(g)+2))
	*(*int64)(unsafe.Add(a, uint32(Q))) = e0
	e1 = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(Q)+10)) = e1
	c9 = int32(*(*uint16)(unsafe.Add(a, _consts[90])))
	*(*uint16)(unsafe.Add(a, uint32(Q)+18)) = uint16(c9)
	C = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	D = g + 12
	m.StepsLeft = b - 1
	Fn2303(m, l+972, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	m.StepsLeft = b - 1
	Fn1585(m, l+976, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	m.StepsLeft = b - 1
	Fn2303(m, l+980, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	m.StepsLeft = b - 1
	Fn1585(m, l+984, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	m.StepsLeft = b - 1
	Fn2303(m, l+988, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	m.StepsLeft = b - 1
	Fn1585(m, l+992, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	m.StepsLeft = b - 1
	Fn1585(m, l+996, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	m.StepsLeft = b - 1
	Fn1585(m, Q - -64, D)
	a = m.M
	b = m.StepsLeft
	goto x
h:
	ai = 0
	goto l
y:
	*(*uint16)(unsafe.Add(a, uint32(c)+264)) = uint16(a4)
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = cL
	m.StepsLeft = b - 1
	db = Fn7586(m, l0, c+256)
	a = m.M
	b = m.StepsLeft
	if db == 0 {
		goto h
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+264)))
	*(*uint16)(unsafe.Add(a, uint32(ac)+8)) = uint16(dc)
	e3 = *(*int64)(unsafe.Add(a, uint32(c)+256))
	*(*int64)(unsafe.Add(a, uint32(ac))) = e3
	goto z
A:
	a5 = 0
	an = a5
	a6 = a5
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+199)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 0
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+216)))
	*(*uint16)(unsafe.Add(a, uint32(c)+232)) = uint16(dg)
	e5 = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = e5
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+234)) = uint8(dh)
	a7 = df + an
	ad = *(*int32)(unsafe.Add(a, uint32(a7)))
	di = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a8&64 != 0 {
		goto R
	}
	U = di
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if a8&1024 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = a9
	if U != 0 {
		goto U
	}
	bt = 2
V:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = bt
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e8
	A = c + 256
	G = c + 40
	ar = 0
	dC = m.G0
	i = dC - 16
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	aa = *(*int64)(unsafe.Add(a, uint32(G)))
	ak = int64(uint64(aa) >> 32)
	T = base.I32_wrap_i64(ak)
	o = base.I32_wrap_i64(aa)
	if ak != 2 {
		goto W
	}
	if uint64(aa) < 8589934592 {
		goto e
	}
	as = 2
X:
	at = as << 1
	au = ar
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(au+o))))
	if 26 <= uint32((dE-97)&65535) {
		goto e
	}
	bw = au + 2
	if at != bw {
		au = bw
		goto Y
	}
	av = at - 2
	bx = 14
	if av&bx == bx {
		goto Z
	}
	by = 1
	aw = o
	ax = i
	bz = 0 - (int32(uint32(av)>>(uint(by)%32))+by)&7
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(dF)
	bA = 1
	bB = ax + bA
	bC = aw + 2
	bD = bz + bA
	if bD != 0 {
		aw = bC
		ax = bB
		bz = bD
		goto aa
	}
	bE = bC
	bF = bB
ab:
	if 14 <= uint32(av) {
		goto ac
	}
ad:
	bL = as + base.B2i32(ak != 2)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = T - bL
	b3 = bL
ae:
	*(*int32)(unsafe.Add(a, uint32(G))) = o + b3<<1
	x = *(*int64)(unsafe.Add(a, uint32(G)))
	J = int64(uint64(x) >> 32)
	B = base.I32_wrap_i64(J)
	h = base.I32_wrap_i64(x)
	if x&-4294967296 != 17179869184 {
		goto af
	}
ag:
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if 25 < uint32((d0-65)&65535) {
		f = h
		e = B
		P = x
		K = J
		goto c
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	if 25 < uint32((d1-97)&65535) {
		f = h
		e = B
		P = x
		K = J
		goto c
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if 25 < uint32((d2-97)&65535) {
		f = h
		e = B
		P = x
		K = J
		goto c
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if 25 < uint32((d3-97)&65535) {
		f = h
		e = B
		P = x
		K = J
		goto c
	}
	b4 = i | 3
	b5 = 4
	if uint32(b5) <= uint32(B) {
		goto ah
	}
	aE = B
ai:
	b6 = aE << 1
	aF = b6 - 2
	b7 = 14
	if aF&b7 == b7 {
		goto aj
	}
	b8 = 1
	aG = h
	aH = b4
	b9 = (int32(uint32(aF)>>(uint(b8)%32)) + b8) & 7
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(d4)
	ca = 1
	cb = aH + ca
	cc = aG + 2
	cd = b9 - ca
	if cd != 0 {
		aG = cc
		aH = cb
		b9 = cd
		goto ak
	}
	ce = cc
	cf = cb
al:
	if 14 <= uint32(aF) {
		goto am
	}
an:
	cl = aE + base.B2i32(J != 4)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = B - cl
	*(*int32)(unsafe.Add(a, uint32(G))) = h + cl<<1
	aU = *(*int64)(unsafe.Add(a, uint32(G)))
	cP = int64(uint64(aU) >> 32)
	f = base.I32_wrap_i64(aU)
	e = base.I32_wrap_i64(cP)
	P = aU
	K = cP
c:
	if K != 2 {
		goto ao
	}
ap:
	if uint32(e) < 2 {
		p = e
		goto a
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 25 < uint32((ed-65)&65535) {
		p = e
		goto a
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if 25 < uint32((ee-65)&65535) {
		p = e
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(ef)
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(eg)
	cn = e - 2
	if uint32(cn) <= uint32(e) {
		goto aq
	}
	co = 0
ar:
	p = co - base.B2i32(e != 2)
a:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	*(*uint16)(unsafe.Add(a, uint32(A)+8)) = uint16(en)
	e9 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(A))) = e9
	cu = 0
	*(*uint16)(unsafe.Add(a, uint32(A)+17)) = uint16(cu)
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	*(*uint8)(unsafe.Add(a, uint32(A)+19)) = uint8(cu)
m:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if ep == 0 {
		goto n
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+264)))
	*(*uint16)(unsafe.Add(a, uint32(c)+248)) = uint16(cv)
	cR = *(*int64)(unsafe.Add(a, uint32(c)+256))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = cR
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cR
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(cv)
	fa = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fa
	eq = *(*int32)(unsafe.Add(a, uint32(c)+231))
	*(*int32)(unsafe.Add(a, uint32(c)+15)) = eq
	m.StepsLeft = b - 1
	er = Fn7587(m, l0, l3, c+24, c+8, c+192)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		goto h
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	if es == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+92))
	et = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cw == et {
		goto as
	}
	cx = cw
at:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ex = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(ew+cx<<2))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ey + 1
n:
	cy = a6 + 1
	ez = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if uint32(cy) < uint32(ez) {
		an = an + 4
		a6 = cy
		goto Q
	}
	goto B
R:
	U = ad + 8
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = a9
	if U != 0 {
		goto au
	}
	ba = 1
av:
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = ba
	e6 = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e6
	n = c + 256
	E = c + 48
	ao = 0
	dj = m.G0
	F = dj - 16
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(ao)
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	Z = *(*int64)(unsafe.Add(a, uint32(E)))
	aj = int64(uint64(Z) >> 32)
	S = base.I32_wrap_i64(aj)
	L = base.I32_wrap_i64(Z)
	if aj != 2 {
		goto aw
	}
	if uint64(Z) < 8589934592 {
		goto i
	}
	V = 2
ax:
	ap = ao
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(L+ap))))
	if 26 <= uint32((dl-97)&255) {
		goto i
	}
	bd = ap + 1
	if bd != V {
		ap = bd
		goto ay
	}
	if V != 0 {
		goto az
	}
aA:
	be = V + base.B2i32(aj != 2)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = S - be
	bi = be
aB:
	*(*int32)(unsafe.Add(a, uint32(E))) = L + bi
	w = *(*int64)(unsafe.Add(a, uint32(E)))
	H = int64(uint64(w) >> 32)
	y = base.I32_wrap_i64(H)
	j = base.I32_wrap_i64(w)
	if w&-4294967296 != 17179869184 {
		goto aC
	}
aD:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 25 < uint32((dp-65)&255) {
		k = j
		d = y
		O = w
		I = H
		goto d
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 25 < uint32((dq-97)&255) {
		k = j
		d = y
		O = w
		I = H
		goto d
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if 25 < uint32((dr-97)&255) {
		k = j
		d = y
		O = w
		I = H
		goto d
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if 25 < uint32((ds-97)&255) {
		k = j
		d = y
		O = w
		I = H
		goto d
	}
	bj = 4
	if uint32(bj) <= uint32(y) {
		goto aE
	}
	ae = y
aF:
	if ae != 0 {
		goto aG
	}
aH:
	bk = ae + base.B2i32(H != 4)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = y - bk
	*(*int32)(unsafe.Add(a, uint32(E))) = j + bk
	aT = *(*int64)(unsafe.Add(a, uint32(E)))
	cM = int64(uint64(aT) >> 32)
	k = base.I32_wrap_i64(aT)
	d = base.I32_wrap_i64(cM)
	O = aT
	I = cM
d:
	if I != 2 {
		goto aI
	}
aJ:
	dt = base.B2i32(uint32(d) < 2)
	if uint32(d) < 2 {
		z = d
		goto b
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 25 < uint32((du-65)&255) {
		z = d
		goto b
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 26 <= uint32((dv-65)&255) {
		z = d
		goto b
	}
	if uint32(d) < 2 {
		goto aK
	}
	bm = 2
aL:
	af = bm
	br = 2
aM:
	if af != 0 {
		goto aN
	}
aO:
	z = d - af - base.B2i32(br != d)
b:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(F)+8)))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(dA)
	e7 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(n))) = e7
	bs = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+17)) = uint16(bs)
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(bs)
o:
	goto m
au:
	ba = U
	goto av
i:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(n))) = cO
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cN
	*(*int64)(unsafe.Add(a, uint32(n))) = cN
	goto o
aP:
	if aj != 3 {
		goto aQ
	}
aR:
	bf = 3
	if uint32(bf) <= uint32(S) {
		goto aS
	}
	W = S
aT:
	aq = ao
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(L+aq))))
	if uint32((dn-97)&255) < 26 {
		goto aV
	}
	goto i
aw:
	if uint64(Z) < 12884901888 {
		goto p
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if dk != 45 {
		goto aP
	}
	bb = 2
	if uint32(bb) <= uint32(S) {
		goto aW
	}
	bc = S
aX:
	V = bc
	goto ax
aW:
	bc = bb
	goto aX
az:
	base.MemoryCopy(m, F, L, V)
	goto aA
aQ:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if dm != 45 {
		goto p
	}
	goto aR
aS:
	W = bf
	goto aT
aY:
	if W != 0 {
		goto aZ
	}
a0:
	bh = W + base.B2i32(17179869183 < uint64(Z))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = S - bh
	bi = bh
	goto aB
aV:
	bg = aq + 1
	if bg != W {
		aq = bg
		goto aU
	}
	goto aY
aZ:
	base.MemoryCopy(m, F, L, W)
	goto a0
aC:
	if uint64(w) < 21474836480 {
		k = j
		d = y
		O = w
		I = H
		goto d
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if do != 45 {
		k = j
		d = y
		O = w
		I = H
		goto d
	}
	goto aD
aE:
	ae = bj
	goto aF
aG:
	base.MemoryCopy(m, F|3, j, ae)
	goto aH
a1:
	if I != 3 {
		goto a2
	}
a3:
	dx = base.B2i32(uint32(d) < 3)
	if uint32(d) < 3 {
		z = d
		goto b
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bn = 48
	bo = 255
	bp = 9
	if base.B2i32(uint32(bp) < uint32((dy-bn)&bo))|base.B2i32(uint32(bp) < uint32((bl-bn)&bo)) != 0 {
		z = d
		goto b
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32((dz-48)&255) {
		z = d
		goto b
	}
	if uint32(d) < 3 {
		goto a4
	}
	bq = 3
a5:
	af = bq
	br = 3
	goto aM
aI:
	if uint64(O) < 12884901888 {
		z = d
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if bl != 45 {
		goto a1
	}
	goto aJ
aK:
	bm = d
	goto aL
a2:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	if dw != 45 {
		z = d
		goto b
	}
	goto a3
a4:
	bq = d
	goto a5
aN:
	base.MemoryCopy(m, F|7, k, af)
	goto aO
U:
	bt = U
	goto V
e:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cQ
	*(*int64)(unsafe.Add(a, uint32(A))) = cQ
	goto m
a6:
	if ak != 3 {
		goto a7
	}
a8:
	bM = 3
	if uint32(bM) <= uint32(T) {
		goto a9
	}
	ay = T
ba:
	az = ay << 1
	aA = ar
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(aA+o))))
	if 26 <= uint32((dP-97)&65535) {
		goto e
	}
	bN = aA + 2
	if az != bN {
		aA = bN
		goto bb
	}
	aB = az - 2
	bO = 14
	if aB&bO == bO {
		goto bc
	}
	bP = 1
	aC = o
	aD = i
	bQ = (int32(uint32(aB)>>(uint(bP)%32)) + bP) & 7
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(dQ)
	bR = 1
	bS = aD + bR
	bT = aC + 2
	bU = bQ - bR
	if bU != 0 {
		aC = bT
		aD = bS
		bQ = bU
		goto bd
	}
	bV = bT
	bW = bS
be:
	if 14 <= uint32(aB) {
		goto bf
	}
bg:
	b2 = ay + base.B2i32(17179869183 < uint64(aa))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = T - b2
	b3 = b2
	goto ae
W:
	if uint64(aa) < 12884901888 {
		goto e
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if dD != 45 {
		goto a6
	}
	bu = 2
	if uint32(bu) <= uint32(T) {
		goto bh
	}
	bv = T
bi:
	as = bv
	goto X
bh:
	bv = bu
	goto bi
Z:
	bE = o
	bF = i
	goto ab
ac:
	q = bE
	r = bF
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dG)
	bG = 2
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(q+bG))))
	*(*uint8)(unsafe.Add(a, uint32(r+1))) = uint8(dH)
	bH = 4
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(q+bH))))
	*(*uint8)(unsafe.Add(a, uint32(r+bG))) = uint8(dI)
	bI = 6
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+bI))))
	*(*uint8)(unsafe.Add(a, uint32(r+3))) = uint8(dJ)
	bJ = 8
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(q+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(r+bH))) = uint8(dK)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(q+10))))
	*(*uint8)(unsafe.Add(a, uint32(r+5))) = uint8(dL)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	*(*uint8)(unsafe.Add(a, uint32(r+bI))) = uint8(dM)
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(q+14))))
	*(*uint8)(unsafe.Add(a, uint32(r+7))) = uint8(dN)
	bK = q + 16
	if bK != o+at {
		q = bK
		r = r + bJ
		goto bj
	}
	goto ad
a7:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if dO != 45 {
		goto e
	}
	goto a8
a9:
	ay = bM
	goto ba
bc:
	bV = o
	bW = i
	goto be
bf:
	s = bV
	t = bW
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(dR)
	bX = 2
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(s+bX))))
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(dS)
	bY = 4
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(s+bY))))
	*(*uint8)(unsafe.Add(a, uint32(t+bX))) = uint8(dT)
	bZ = 6
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(s+bZ))))
	*(*uint8)(unsafe.Add(a, uint32(t+3))) = uint8(dU)
	b0 = 8
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(s+b0))))
	*(*uint8)(unsafe.Add(a, uint32(t+bY))) = uint8(dV)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(s+10))))
	*(*uint8)(unsafe.Add(a, uint32(t+5))) = uint8(dW)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(s+12))))
	*(*uint8)(unsafe.Add(a, uint32(t+bZ))) = uint8(dX)
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(s+14))))
	*(*uint8)(unsafe.Add(a, uint32(t+7))) = uint8(dY)
	b1 = s + 16
	if b1 != o+az {
		s = b1
		t = t + b0
		goto bk
	}
	goto bg
af:
	if uint64(x) < 21474836480 {
		f = h
		e = B
		P = x
		K = J
		goto c
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if dZ != 45 {
		f = h
		e = B
		P = x
		K = J
		goto c
	}
	goto ag
ah:
	aE = b5
	goto ai
aj:
	ce = h
	cf = b4
	goto al
am:
	u = ce
	v = cf
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(d5)
	cg = 2
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(u+cg))))
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(d6)
	ch = 4
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ch))))
	*(*uint8)(unsafe.Add(a, uint32(v+cg))) = uint8(d7)
	ci = 6
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ci))))
	*(*uint8)(unsafe.Add(a, uint32(v+3))) = uint8(d8)
	cj = 8
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(u+cj))))
	*(*uint8)(unsafe.Add(a, uint32(v+ch))) = uint8(d9)
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(u+10))))
	*(*uint8)(unsafe.Add(a, uint32(v+5))) = uint8(ea)
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(u+12))))
	*(*uint8)(unsafe.Add(a, uint32(v+ci))) = uint8(eb)
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(u+14))))
	*(*uint8)(unsafe.Add(a, uint32(v+7))) = uint8(ec)
	ck = u + 16
	if ck != h+b6 {
		u = ck
		v = v + cj
		goto bl
	}
	goto an
bm:
	if K != 3 {
		goto bn
	}
	if uint32(e) < 3 {
		p = e
		goto a
	}
bo:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	cp = 48
	cq = 65535
	cr = 9
	if base.B2i32(uint32(cr) < uint32((ei-cp)&cq))|base.B2i32(uint32(cr) < uint32((cm-cp)&cq)) != 0 {
		p = e
		goto a
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if 9 < uint32((ej-48)&65535) {
		p = e
		goto a
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(ek)
	el = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(el)
	em = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(em)
	cs = e - 3
	if uint32(cs) <= uint32(e) {
		goto bp
	}
	ct = 0
bq:
	p = ct - base.B2i32(e != 3)
	goto a
ao:
	if uint64(P) < 12884901888 {
		p = e
		goto a
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if cm != 45 {
		goto bm
	}
	goto ap
aq:
	co = cn
	goto ar
bn:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if eh != 45 {
		p = e
		goto a
	}
	if 2 < uint32(e) {
		goto bo
	}
	p = e
	goto a
bp:
	ct = cs
	goto bq
as:
	m.StepsLeft = b - 1
	eu = Fn11117(m, R, 16, 64)
	a = m.M
	b = m.StepsLeft
	if eu == 0 {
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cx = ev
	goto at
C:
	eC = m.G1
	aJ = ag << 3
	cB = cA - ag
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cS = *(*int64)(unsafe.Add(a, uint32(eD+aJ)))
	if uint64(cS) < 18446743571198377984 {
		goto f
	}
	X = base.I32_wrap_i64(cS)
	ah = X & -1048576
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eE != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	eF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)+8))))
	if eF == 0 {
		goto f
	}
	eG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(X)>>6)&16380-192)))))
	if int32(uint32(eG)>>(uint(int32(uint32(X)>>3))%32))&1 != 0 {
		goto f
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	if eH == 1 {
		goto bs
	}
bt:
	eL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(X&-4096)+4)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM<<2)+uint32(_consts[27])))
	m.StepsLeft = b - 1
	Fn3508(m, eL, X, eN)
	a = m.M
	b = m.StepsLeft
f:
	cC = cB - 1
	if cC != 0 {
		aJ = aJ + 8
		cB = cC
		goto br
	}
	eO = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cD = eO - 16
	goto D
bs:
	eI = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+68))
	eK = *(*int32)(unsafe.Add(a, uint32(eC+172)))
	if eJ != eK {
		goto f
	}
	goto bt
F:
	cH = 1
	m.StepsLeft = b - 1
	Fn1174(m, cG, N, cH, aO+int32(uint32(eQ)>>21), cH)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(Y) | -498216206336
	goto K
}
