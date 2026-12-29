//go:build !arm64 && !amd64

package p96

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p95"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn267(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bw, h, d, j, c, t, ao, F, X, Y, bx, u, ap, by, bz, bA int32
	var bB, aq, Z, bC, ar, bD, as, bE, at, bF, bG, bH, bI, au, av, bJ int32
	var bK, G, k, aw, ax, bL, v, aa, bM, w, ay, bN, bO, bP, bQ, az int32
	var aA, ab, bR, aB, bS, aC, bT, aD, bU, bV, bW, bX, aE, aF, bY, bZ int32
	var H, l, b0, aG, aH, aI, x, b1, ac, aJ, aK, b2, aL, b3, y, ad int32
	var e, n, z, I, J, aM, ae, o, aN, aO, aP, aQ, aR, aS, aT, K int32
	var aU, L, b4, b5, af, aV, aW, aX, b6, b7, b8, b9, i, aY, aZ, ca int32
	var ag, a0, cb, cc, ah, a1, a2, cd, A, ai, f, p, B, N, O, a3 int32
	var aj, q, a4, a5, a6, a7, a8, a9, ba, P, bb, Q, ce, cf, bc, R int32
	var S, bd, cg, be, bf, bg, C, ch, ak, bh, bi, ci, bj, cj, D, al int32
	var g, r, E, T, U, bk, am, s, bl, bm, bn, bo, bp, bq, br, V int32
	var bs, W, ck, cl, an, bt, bu, bv, cm int32
	var cn int64
	_, _, _, _, _ = b1, ca, cc, ch, cn
	bw = m.G0
	h = bw - 16
	m.G0 = h
	d = l0 + 120
	j = l0 + 196
	c = l0 + 116
	t = l0 + 88
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 10 < uint32(F) {
		goto z
	}
	X = F
A:
	if X == 0 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(F) {
		goto C
	}
	ax = c
D:
	bL = *(*int32)(unsafe.Add(a, uint32(X<<3+ax-4)))
	if bL&1073741312 == 55296 {
		goto E
	}
	i = F
	aY = aw
	aZ = ao
F:
	ca = base.B2i32(10 < uint32(i))
	if 10 < uint32(i) {
		goto G
	}
	ag = c
H:
	if 10 < uint32(i) {
		goto I
	}
	a0 = i
J:
	if a0 != 0 {
		goto K
	}
L:
	cc = base.B2i32(10 < uint32(i))
	if 10 < uint32(i) {
		goto M
	}
	ah = j
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 10 < uint32(i) {
		goto O
	}
	a2 = 10
P:
	if a1 == a2 {
		goto Q
	}
	bc = ah
	R = ag
	S = a1
R:
	if S == 0 {
		goto p
	}
	bd = S << 3
	if bd == 0 {
		goto p
	}
	base.MemoryCopy(m, R+8, R, bd)
p:
	*(*int32)(unsafe.Add(a, uint32(bc))) = S + 1
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	m.StepsLeft = b - 1
	cn = Fn268(m, l0)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return
q:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	ch = base.B2i32(10 < uint32(C))
	if 10 < uint32(C) {
		goto S
	}
	ak = j
T:
	bh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 10 < uint32(C) {
		goto U
	}
	bi = 10
V:
	if bh != bi {
		goto W
	}
	cj = m.G0
	D = cj - 16
	m.G0 = D
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(g) {
		goto X
	}
	r = g
Y:
	if r == -1 {
		goto r
	}
	if r != 0 {
		goto Z
	}
	E = 0
aa:
	if E == -1 {
		goto r
	}
	T = E + 1
	if uint32(T) < uint32(r) {
		goto ab
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = 10
	if uint32(g) <= uint32(bk) {
		goto ac
	}
	am = g
ad:
	if 10 <= uint32(E) {
		goto ae
	}
	if 11 <= uint32(g) {
		goto af
	}
h:
	m.G0 = D + 16
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	an = d
	bt = ck
	bu = cl
ag:
	bv = bu + bt<<3
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(bv))) = bg
	cm = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = cm + 1
	if bf != 0 {
		goto y
	}
	goto a
ah:
	cg = base.B2i32(k&1073741312 == 55296)
	if k&1073741312 == 55296 {
		goto ai
	}
	be = 0
aj:
	bf = cg
	bg = be | G
	goto q
z:
	X = ao
	goto A
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if Y == bx {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = Y + 2
	u = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if uint32((u - -8192)&65535) <= 63487 {
		goto ak
	}
	aq = u & 65535
	if 56319 < uint32(aq) {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if Z == bC {
		goto i
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if ar&64512 != 56320 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 2
	bD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	as = aq<<10 + ar - 56613888
	m.StepsLeft = b - 1
	bE = Fn256(m, bD, as)
	a = m.M
	b = m.StepsLeft
	au = as
	av = bE
al:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = bJ
	k = bK
am:
	if G == 1114112 {
		goto a
	}
	if k&1073741568 != 55552 {
		goto ah
	}
	bf = 1
	bg = G | -16777216
	goto q
ak:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	by = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz+int32(uint32(u)>>5)&2046))))
	bB = *(*int32)(unsafe.Add(a, uint32(by+(bA+u&63)<<2)))
	G = u
	k = bB
	goto am
i:
	at = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+2046)))
	bH = *(*int32)(unsafe.Add(a, uint32(at)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(bG<<2+bH+244)))
	au = 65533
	av = bI
	goto al
C:
	ax = aw
	goto D
E:
	v = l0 + 88
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aa == bM {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aa + 2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if uint32((w - -8192)&65535) <= 63487 {
		goto ao
	}
	az = h + 8
	aA = w & 65535
	if 56319 < uint32(aA) {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ab == bR {
		goto j
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if aB&64512 != 56320 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ab + 2
	bS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aC = aA<<10 + aB - 56613888
	m.StepsLeft = b - 1
	bT = Fn256(m, bS, aC)
	a = m.M
	b = m.StepsLeft
	aE = aC
	aF = bT
ap:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(az))) = aE
	bY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = bY
	l = bZ
aq:
	if H == 1114112 {
		goto s
	}
	if l&1073741568 == 55552 {
		goto ar
	}
	b0 = base.B2i32(l&1073741312 == 55296)
	if l&1073741312 == 55296 {
		goto as
	}
	aG = 0
at:
	aH = b0
	aI = aG | H
au:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = base.B2i32(10 < uint32(x))
	if 10 < uint32(x) {
		goto av
	}
	ac = j
aw:
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 10 < uint32(x) {
		goto ax
	}
	aK = 10
ay:
	if aJ != aK {
		goto az
	}
	b3 = m.G0
	y = b3 - 16
	m.G0 = y
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(e) {
		goto aA
	}
	n = e
aB:
	if n == -1 {
		goto t
	}
	if n != 0 {
		goto aC
	}
	z = 0
aD:
	if z == -1 {
		goto t
	}
	I = z + 1
	if uint32(I) < uint32(n) {
		goto aE
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = 10
	if uint32(e) <= uint32(aM) {
		goto aF
	}
	ae = e
aG:
	if 10 <= uint32(z) {
		goto aH
	}
	if 11 <= uint32(e) {
		goto aI
	}
k:
	m.G0 = y + 16
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	af = d
	aV = b4
	aW = b5
aJ:
	aX = aW + aV<<3
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aX))) = aI
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b6 + 1
	if aH != 0 {
		goto an
	}
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	i = b9
	aY = b8
	aZ = b7
	goto F
ao:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO+int32(uint32(w)>>5)&2046))))
	bQ = *(*int32)(unsafe.Add(a, uint32(bN+(bP+w&63)<<2)))
	H = w
	l = bQ
	goto aq
j:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+2046)))
	bW = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bV<<2+bW+244)))
	aE = 65533
	aF = bX
	goto ap
ar:
	aH = 1
	aI = H | -16777216
	goto au
as:
	aG = l << 24
	goto at
av:
	ac = d
	goto aw
ax:
	aK = x
	goto ay
az:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(x) {
		goto aK
	}
	aL = c
aL:
	af = ac
	aV = aJ
	aW = aL
	goto aJ
aK:
	aL = b2
	goto aL
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	goto k
u:
	aU = e << 3
	if aU == 0 {
		L = K
		goto b
	}
	base.MemoryCopy(m, K, c, aU)
	L = K
	goto b
aI:
	aS = ad << 3
	if aS != 0 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ad
	aT = ae << 3
	if base.B2i32(536870911 < uint32(e))|base.B2i32(2147483645 <= uint32(aT)) == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, y+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	n = ad
	goto aB
aC:
	z = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(n)) % 32))
	goto aD
aF:
	ae = aM
	goto aG
aH:
	if e == I {
		goto k
	}
	if 536870910 < uint32(z) {
		goto l
	}
	o = I << 3
	if 2147483644 < uint32(o) {
		goto l
	}
	if uint32(e) < 11 {
		goto aP
	}
	if 536870911 < uint32(e) {
		goto l
	}
	if uint32(ae<<3) < 2147483645 {
		goto aQ
	}
l:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn193(m, 4, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	aR = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		K = aR
		goto u
	}
	goto c
aQ:
	if o == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	aQ = Fn1064(m, J, o)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		goto c
	}
	L = aQ
	goto b
aP:
	if o == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	aN = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		goto c
	}
	K = aN
	goto u
aS:
	aO = 0
	m.StepsLeft = b - 1
	aP = Fn10868(m, 4, aO)
	a = m.M
	b = m.StepsLeft
	if aP == aO {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	L = aP
	goto b
aM:
	base.MemoryCopy(m, c, J, aS)
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto k
G:
	ag = aY
	goto H
I:
	a0 = aZ
	goto J
K:
	cb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if cb&1073741312 != 55296 {
		goto a
	}
	goto L
M:
	ah = d
	goto N
O:
	a2 = i
	goto P
Q:
	cd = m.G0
	A = cd - 16
	m.G0 = A
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 10 < uint32(f) {
		goto aT
	}
	p = f
aU:
	if p == -1 {
		goto v
	}
	if p != 0 {
		goto aV
	}
	B = 0
aW:
	if B == -1 {
		goto v
	}
	N = B + 1
	if uint32(N) < uint32(p) {
		goto aX
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = 10
	if uint32(f) <= uint32(a3) {
		goto aY
	}
	aj = f
aZ:
	if 10 <= uint32(B) {
		goto a0
	}
	if 11 <= uint32(f) {
		goto a1
	}
m:
	m.G0 = A + 16
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = d
	R = cf
	S = ce
	goto R
d:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	goto m
w:
	bb = f << 3
	if bb == 0 {
		Q = P
		goto d
	}
	base.MemoryCopy(m, P, c, bb)
	Q = P
	goto d
a1:
	a9 = ai << 3
	if a9 != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ai
	ba = aj << 3
	if base.B2i32(536870911 < uint32(f))|base.B2i32(2147483645 <= uint32(ba)) == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, A+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	p = ai
	goto aU
aV:
	B = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(p)) % 32))
	goto aW
aY:
	aj = a3
	goto aZ
a0:
	if f == N {
		goto m
	}
	if 536870910 < uint32(B) {
		goto n
	}
	q = N << 3
	if 2147483644 < uint32(q) {
		goto n
	}
	if uint32(f) < 11 {
		goto a5
	}
	if 536870911 < uint32(f) {
		goto n
	}
	if uint32(aj<<3) < 2147483645 {
		goto a6
	}
n:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn193(m, 4, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	m.StepsLeft = b - 1
	a8 = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		P = a8
		goto w
	}
	goto e
a6:
	if q == 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	a7 = Fn1064(m, O, q)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto e
	}
	Q = a7
	goto d
a5:
	if q == 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	a4 = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto e
	}
	P = a4
	goto w
a8:
	a5 = 0
	m.StepsLeft = b - 1
	a6 = Fn10868(m, 4, a5)
	a = m.M
	b = m.StepsLeft
	if a6 == a5 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	Q = a6
	goto d
a2:
	base.MemoryCopy(m, c, O, a9)
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto m
ai:
	be = k << 24
	goto aj
S:
	ak = d
	goto T
U:
	bi = C
	goto V
W:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 10 < uint32(C) {
		goto a9
	}
	bj = c
ba:
	an = ak
	bt = bh
	bu = bj
	goto ag
a9:
	bj = ci
	goto ba
f:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	goto h
x:
	bs = g << 3
	if bs == 0 {
		W = V
		goto f
	}
	base.MemoryCopy(m, V, c, bs)
	W = V
	goto f
af:
	bq = al << 3
	if bq != 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = al
	br = am << 3
	if base.B2i32(536870911 < uint32(g))|base.B2i32(2147483645 <= uint32(br)) == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, D+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	r = al
	goto Y
Z:
	E = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(r)) % 32))
	goto aa
ac:
	am = bk
	goto ad
ae:
	if g == T {
		goto h
	}
	if 536870910 < uint32(E) {
		goto o
	}
	s = T << 3
	if 2147483644 < uint32(s) {
		goto o
	}
	if uint32(g) < 11 {
		goto be
	}
	if 536870911 < uint32(g) {
		goto o
	}
	if uint32(am<<3) < 2147483645 {
		goto bf
	}
o:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	Fn193(m, 4, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.StepsLeft = b - 1
	bp = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		V = bp
		goto x
	}
	goto g
bf:
	if s == 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	bo = Fn1064(m, U, s)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto g
	}
	W = bo
	goto f
be:
	if s == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	bl = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto g
	}
	V = bl
	goto x
bh:
	bm = 0
	m.StepsLeft = b - 1
	bn = Fn10868(m, 4, bm)
	a = m.M
	b = m.StepsLeft
	if bn == bm {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	W = bn
	goto f
bb:
	base.MemoryCopy(m, c, U, bq)
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto h
}
func Fn422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bf, r, e, aq, bg, s, K, t, ar, bh, bi, bj, bk, as, at, L int32
	var bl, au, bm, av, bn, aw, bo, bp, bq, br, ax, ay, bs, bt, x, l int32
	var bu, az, aA, bv, y, bw, g, N, aB, f, h, bx, aC, n, by, O int32
	var aD, P, Q, z, R, S, A, T, U, V, W, X, aE, aF, bz, B int32
	var Y, aG, bA, aH, aI, aJ, u, bB, Z, aK, aL, bC, aM, bD, v, aa int32
	var k, p, w, C, D, aN, ab, q, aO, aP, aQ, aR, aS, aT, aU, E int32
	var aV, F, bE, bF, ac, aW, aX, aY, bG, ad, bH, c, aZ, a0, bI, bJ int32
	var G, bK, i, j, bL, a1, o, bM, ae, a2, af, ag, H, ah, ai, I int32
	var aj, ak, al, am, an, a3, a4, bN, J, ao, a5, bO, a6, a7, a8, ap int32
	var bP, d int32
	var bQ, bR, a9, ba, bb, bS, bT, bc, bd, be int64
	_, _, _, _ = bu, bw, bB, bK
	bf = m.G0
	r = bf - 16
	m.G0 = r
	m.StepsLeft = b - 1
	e = Fn421(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aq == bg {
		goto d
	}
	s = l0 + 88
	K = aq
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = K + 2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if uint32((t - -8192)&65535) <= 63487 {
		goto o
	}
	as = r + 8
	at = t & 65535
	if 56319 < uint32(at) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if L == bl {
		goto e
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if au&64512 != 56320 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 2
	bm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	av = at<<10 + au - 56613888
	m.StepsLeft = b - 1
	bn = Fn256(m, bm, av)
	a = m.M
	b = m.StepsLeft
	ax = av
	ay = bn
p:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(as))) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+12))
	x = bs
	l = bt
q:
	if x == 1114112 {
		goto d
	}
	if l&1073741568 == 55552 {
		goto r
	}
	bu = base.B2i32(l&1073741312 == 55296)
	if l&1073741312 == 55296 {
		goto s
	}
	az = 0
t:
	aA = az | x
	if l&1073741312 == 55296 {
		aZ = aA
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	bw = base.B2i32(10 < uint32(y))
	if 10 < uint32(y) {
		goto u
	}
	g = y
v:
	if uint32(e) <= uint32(g) {
		goto w
	}
	ad = 21663940
	bH = m.G0
	c = bH - 32
	m.G0 = c
	if uint32(e) <= uint32(g) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	ba = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | ba
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | ba
	m.StepsLeft = b - 1
	Fn197(m, 8389200, c+16, ad)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = r + 16
	m.StepsLeft = b
	return
d:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	bK = base.B2i32(10 < uint32(G))
	if 10 < uint32(G) {
		goto y
	}
	i = G
z:
	if uint32(e) <= uint32(i) {
		goto A
	}
	ap = 21663956
	bP = m.G0
	d = bP - 32
	m.G0 = d
	if uint32(e) <= uint32(i) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bd = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | bd
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | bd
	m.StepsLeft = b - 1
	Fn197(m, 8389200, d+16, ap)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	goto d
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi+int32(uint32(t)>>5)&2046))))
	bk = *(*int32)(unsafe.Add(a, uint32(bh+(bj+t&63)<<2)))
	x = t
	l = bk
	goto q
e:
	aw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+2046)))
	bq = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bp<<2+bq+244)))
	ax = 65533
	ay = br
	goto p
h:
	m.StepsLeft = b - 1
	Fn419(m, l0, aZ, l)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if a0 != bI {
		K = a0
		goto n
	}
	goto C
r:
	aZ = x | -16777216
	goto h
s:
	az = l << 24
	goto t
u:
	g = bv
	goto v
w:
	N = l0 + 120
	aB = l0 + 196
	f = l0 + 116
	h = g - e
	if uint32(h) < 2 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(y) {
		goto D
	}
	aC = f
E:
	n = e<<3 + aC
	if 21 <= uint32(h) {
		goto F
	}
	T = n
	V = n + 8
	X = 0
	A = T
	U = V
	W = X
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aF = int32(uint32(aE) >> 24)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	if uint32(aF) < uint32(bz) {
		goto H
	}
I:
	aI = 8
	aJ = U + aI
	if aJ != n+h<<3 {
		T = U
		V = aJ
		X = W + aI
		A = T
		U = V
		W = X
		goto G
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(aB)))
	bB = base.B2i32(10 < uint32(u))
	if 10 < uint32(u) {
		goto J
	}
	Z = aB
K:
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 10 < uint32(u) {
		goto L
	}
	aL = 10
M:
	if aK != aL {
		goto N
	}
	bD = m.G0
	v = bD - 16
	m.G0 = v
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+80))
	if 10 < uint32(k) {
		goto O
	}
	p = k
P:
	if p == -1 {
		goto j
	}
	if p != 0 {
		goto Q
	}
	w = 0
R:
	if w == -1 {
		goto j
	}
	C = w + 1
	if uint32(C) < uint32(p) {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = 10
	if uint32(k) <= uint32(aN) {
		goto T
	}
	ab = k
U:
	if 10 <= uint32(w) {
		goto V
	}
	if 11 <= uint32(k) {
		goto W
	}
f:
	m.G0 = v + 16
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = N
	aW = bE
	aX = bF
X:
	aY = aX + aW<<3
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aY))) = aA
	bG = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bG + 1
	goto a
D:
	aC = bx
	goto E
F:
	by = m.G0
	O = by - 4096
	m.G0 = O
	aD = 1000000
	if uint32(aD) <= uint32(h) {
		goto Y
	}
	P = h
Z:
	Q = h - int32(uint32(h)>>1)
	if uint32(Q) < uint32(P) {
		goto aa
	}
	z = Q
ab:
	if 513 <= uint32(z) {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn423(m, n, h, O, 512, base.B2i32(uint32(h) < 65))
	a = m.M
	b = m.StepsLeft
ad:
	m.G0 = O + 4096
	goto i
ae:
	m.StepsLeft = b - 1
	Fn193(m, 4, R)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 21517600)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	P = aD
	goto Z
aa:
	z = P
	goto ab
ac:
	if 536870911 < uint32(Q) {
		goto k
	}
	R = z << 3
	if 2147483645 <= uint32(R) {
		goto k
	}
	m.StepsLeft = b - 1
	S = Fn1061(m, R)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn423(m, n, h, S, z, base.B2i32(uint32(h) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto ad
H:
	bQ = int64(*(*uint32)(unsafe.Add(a, uint32(A)+12)))
	B = W
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = n + B
	bR = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y+8))) = bR
	if B == 0 {
		aH = n
		goto ag
	}
	aG = B - 8
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(Y-5))))
	if uint32(aF) < uint32(bA) {
		B = aG
		goto af
	}
	aH = n + aG + 8
ag:
	*(*int64)(unsafe.Add(a, uint32(aH))) = base.I64_extend_i32_u(aE) | bQ<<32
	goto I
J:
	Z = N
	goto K
L:
	aL = u
	goto M
N:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 10 < uint32(u) {
		goto ah
	}
	aM = f
ai:
	ac = Z
	aW = aK
	aX = aM
	goto X
ah:
	aM = bC
	goto ai
b:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	goto f
l:
	aV = k << 3
	if aV == 0 {
		F = E
		goto b
	}
	base.MemoryCopy(m, E, f, aV)
	F = E
	goto b
W:
	aT = aa << 3
	if aT != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = aa
	aU = ab << 3
	if base.B2i32(536870911 < uint32(k))|base.B2i32(2147483645 <= uint32(aU)) == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	m.StepsLeft = b - 1
	Fn202(m, 25338922, 43, v+8, 22688760, 25336000)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn301(m, 25336048, 32, 25336080)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	p = aa
	goto P
Q:
	w = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(p)) % 32))
	goto R
T:
	ab = aN
	goto U
V:
	if k == C {
		goto f
	}
	if 536870910 < uint32(w) {
		goto g
	}
	q = C << 3
	if 2147483644 < uint32(q) {
		goto g
	}
	if uint32(k) < 11 {
		goto am
	}
	if 536870911 < uint32(k) {
		goto g
	}
	if uint32(ab<<3) < 2147483645 {
		goto an
	}
g:
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn193(m, 4, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	aS = Fn10868(m, 4, 0)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		E = aS
		goto l
	}
	goto c
an:
	if q == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	aR = Fn1064(m, D, q)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		goto c
	}
	F = aR
	goto b
am:
	if q == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	aO = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto c
	}
	E = aO
	goto l
ap:
	aP = 0
	m.StepsLeft = b - 1
	aQ = Fn10868(m, 4, aP)
	a = m.M
	b = m.StepsLeft
	if aQ == aP {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	F = aQ
	goto b
aj:
	base.MemoryCopy(m, f, D, aT)
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	bb = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | bb
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | bb
	m.StepsLeft = b - 1
	Fn197(m, 8389257, c+16, ad)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if base.B2i32(uint32(e) <= uint32(g))|base.B2i32(uint32(g) < uint32(g)) != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	a9 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(c+12) | a9
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(c+8) | a9
	m.StepsLeft = b - 1
	Fn197(m, 8389105, c+16, ad)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = bJ
	goto z
A:
	j = i - e
	if uint32(j) < 2 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 10 < uint32(G) {
		goto ar
	}
	a1 = l0 + 116
as:
	o = e<<3 + a1
	if 21 <= uint32(j) {
		goto at
	}
	aj = o
	al = o + 8
	an = 0
	I = aj
	ak = al
	am = an
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a4 = int32(uint32(a3) >> 24)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if uint32(a4) < uint32(bN) {
		goto av
	}
aw:
	a7 = 8
	a8 = ak + a7
	if a8 != o+j<<3 {
		aj = ak
		al = a8
		an = am + a7
		I = aj
		ak = al
		am = an
		goto au
	}
	goto a
ar:
	a1 = bL
	goto as
at:
	bM = m.G0
	ae = bM - 4096
	m.G0 = ae
	a2 = 1000000
	if uint32(a2) <= uint32(j) {
		goto ax
	}
	af = j
ay:
	ag = j - int32(uint32(j)>>1)
	if uint32(ag) < uint32(af) {
		goto az
	}
	H = ag
aA:
	if 513 <= uint32(H) {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn424(m, o, j, ae, 512, base.B2i32(uint32(j) < 65))
	a = m.M
	b = m.StepsLeft
aC:
	m.G0 = ae + 4096
	goto a
aD:
	m.StepsLeft = b - 1
	Fn193(m, 4, ah)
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
ax:
	af = a2
	goto ay
az:
	H = af
	goto aA
aB:
	if 536870911 < uint32(ag) {
		goto m
	}
	ah = H << 3
	if 2147483645 <= uint32(ah) {
		goto m
	}
	m.StepsLeft = b - 1
	ai = Fn1061(m, ah)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn424(m, o, j, ai, H, base.B2i32(uint32(j) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto aC
av:
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(I)+12)))
	J = am
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = o + J
	bT = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(ao+8))) = bT
	if J == 0 {
		a6 = o
		goto aF
	}
	a5 = J - 8
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ao-5))))
	if uint32(a4) < uint32(bO) {
		J = a5
		goto aE
	}
	a6 = o + a5 + 8
aF:
	*(*int64)(unsafe.Add(a, uint32(a6))) = base.I64_extend_i32_u(a3) | bS<<32
	goto aw
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	be = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | be
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | be
	m.StepsLeft = b - 1
	Fn197(m, 8389257, d+16, ap)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if base.B2i32(uint32(e) <= uint32(i))|base.B2i32(uint32(i) < uint32(i)) != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	bc = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | bc
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | bc
	m.StepsLeft = b - 1
	Fn197(m, 8389105, d+16, ap)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, C, an, be, ao, D, E, F, bf, ap, c, d, aq, G, e, f int32
	var bg, ar, g, h, bh, i, H, as, j, I, at, bi, au, av, aw, ax int32
	var k, bj, J, ay, bk, az, K, L, N, bl, aA, l, n, aB, O, o int32
	var p, bm, aC, q, r, bn, s, P, aD, t, Q, R, aE, bo, aF, aG int32
	var aH, aI, aJ, S, T, bp, aK, U, u, v, bq, aL, aM, V, W, br int32
	var aN, X, bs, Y, bt, aO, aP, Z, aQ, aa, bu, aR, w, bv, x, bw int32
	var aS, aT, ab, ac, bx, aU, ad, by, ae, bz, aV, aW, af, aX, ag, bA int32
	var aY, y, bB, z, bC, aZ, a0, ah, ai, bD, a1, aj, bE, ak, bF, a2 int32
	var a3, al, a4, am, bG, a5, A, bH, B, bI, a6, a7, a8 int32
	var a9, bJ, bK, ba, bb, bL, bM, bc, bN, bO, bP, bQ, bR, bS, bT, bU int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bf, bg, bh, bi, bl, bm, bn, bo, bq, bw, bC, bI
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = 24
	an = int32(uint32(bd) >> (uint(C) % 32))
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = int32(uint32(be) >> (uint(C) % 32))
	D = l0 + base.B2i32(uint32(an) < uint32(ao))<<3
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	bf = base.B2i32(uint32(E) < uint32(F))
	if uint32(E) < uint32(F) {
		ap = C
	} else {
		ap = 16
	}
	c = l0 + ap
	d = l0 + base.B2i32(uint32(ao) <= uint32(an))<<3
	if uint32(E) < uint32(F) {
		aq = 16
	} else {
		aq = 24
	}
	G = l0 + aq
	e = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bg = base.B2i32(uint32(e) < uint32(f))
	if uint32(e) < uint32(f) {
		ar = c
	} else {
		ar = d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	bh = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		i = D
	} else {
		i = ar
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if uint32(g) < uint32(h) {
		as = d
	} else {
		as = c
	}
	if uint32(e) < uint32(f) {
		j = G
	} else {
		j = as
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if uint32(g) < uint32(h) {
		at = c
	} else {
		at = D
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a9
	bi = base.B2i32(uint32(I) < uint32(H))
	if uint32(I) < uint32(H) {
		au = j
	} else {
		au = i
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bJ
	if uint32(I) < uint32(H) {
		av = i
	} else {
		av = j
	}
	bK = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bK
	aw = l2 + 24
	if uint32(e) < uint32(f) {
		ax = d
	} else {
		ax = G
	}
	ba = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = ba
	k = l0 + 32
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = 24
	ay = int32(uint32(bj) >> (uint(J) % 32))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	az = int32(uint32(bk) >> (uint(J) % 32))
	K = k + base.B2i32(uint32(ay) < uint32(az))<<3
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+59)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+51)))
	bl = base.B2i32(uint32(L) < uint32(N))
	if uint32(L) < uint32(N) {
		aA = J
	} else {
		aA = 16
	}
	l = k + aA
	n = k + base.B2i32(uint32(az) <= uint32(ay))<<3
	if uint32(L) < uint32(N) {
		aB = 16
	} else {
		aB = 24
	}
	O = k + aB
	o = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	bm = base.B2i32(uint32(o) < uint32(p))
	if uint32(o) < uint32(p) {
		aC = l
	} else {
		aC = n
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	bn = base.B2i32(uint32(q) < uint32(r))
	if uint32(q) < uint32(r) {
		s = K
	} else {
		s = aC
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if uint32(q) < uint32(r) {
		aD = n
	} else {
		aD = l
	}
	if uint32(o) < uint32(p) {
		t = O
	} else {
		t = aD
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	R = l2 + 32
	if uint32(q) < uint32(r) {
		aE = l
	} else {
		aE = K
	}
	bb = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(R))) = bb
	bo = base.B2i32(uint32(Q) < uint32(P))
	if uint32(Q) < uint32(P) {
		aF = t
	} else {
		aF = s
	}
	bL = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = bL
	if uint32(Q) < uint32(P) {
		aG = s
	} else {
		aG = t
	}
	bM = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = bM
	aH = l2 + 56
	if uint32(o) < uint32(p) {
		aI = n
	} else {
		aI = O
	}
	bc = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = bc
	aJ = 24
	S = int32(uint32(base.I32_wrap_i64(bb)) >> (uint(aJ) % 32))
	T = int32(uint32(base.I32_wrap_i64(a9)) >> (uint(aJ) % 32))
	bp = base.B2i32(uint32(S) < uint32(T))
	if uint32(S) < uint32(T) {
		aK = R
	} else {
		aK = l2
	}
	bN = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bN
	U = 24
	u = int32(uint32(base.I32_wrap_i64(bc)) >> (uint(U) % 32))
	v = int32(uint32(base.I32_wrap_i64(ba)) >> (uint(U) % 32))
	bq = base.B2i32(uint32(u) < uint32(v))
	if uint32(u) < uint32(v) {
		aL = U
	} else {
		aL = 56
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2+aL)))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = bO
	aM = 3
	V = R + bp<<(uint(aM)%32)
	W = l2 + base.B2i32(uint32(T) <= uint32(S))<<(uint(aM)%32)
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	aN = 24
	X = int32(uint32(br) >> (uint(aN) % 32))
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = int32(uint32(bs) >> (uint(aN) % 32))
	bt = base.B2i32(uint32(X) < uint32(Y))
	if uint32(X) < uint32(Y) {
		aO = V
	} else {
		aO = W
	}
	bP = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bP
	if uint32(u) < uint32(v) {
		aP = -8
	} else {
		aP = 0
	}
	Z = aw + aP
	if uint32(v) <= uint32(u) {
		aQ = -8
	} else {
		aQ = 0
	}
	aa = aH + aQ
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	aR = 24
	w = int32(uint32(bu) >> (uint(aR) % 32))
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = int32(uint32(bv) >> (uint(aR) % 32))
	bw = base.B2i32(uint32(w) < uint32(x))
	if uint32(w) < uint32(x) {
		aS = Z
	} else {
		aS = aa
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = bQ
	aT = 3
	ab = V + bt<<(uint(aT)%32)
	ac = W + base.B2i32(uint32(Y) <= uint32(X))<<(uint(aT)%32)
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	aU = 24
	ad = int32(uint32(bx) >> (uint(aU) % 32))
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = int32(uint32(by) >> (uint(aU) % 32))
	bz = base.B2i32(uint32(ad) < uint32(ae))
	if uint32(ad) < uint32(ae) {
		aV = ab
	} else {
		aV = ac
	}
	bR = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = bR
	if uint32(w) < uint32(x) {
		aW = -8
	} else {
		aW = 0
	}
	af = Z + aW
	if uint32(x) <= uint32(w) {
		aX = -8
	} else {
		aX = 0
	}
	ag = aa + aX
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	aY = 24
	y = int32(uint32(bA) >> (uint(aY) % 32))
	bB = *(*int32)(unsafe.Add(a, uint32(af)))
	z = int32(uint32(bB) >> (uint(aY) % 32))
	bC = base.B2i32(uint32(y) < uint32(z))
	if uint32(y) < uint32(z) {
		aZ = af
	} else {
		aZ = ag
	}
	bS = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = bS
	a0 = 3
	ah = ab + bz<<(uint(a0)%32)
	ai = ac + base.B2i32(uint32(ae) <= uint32(ad))<<(uint(a0)%32)
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	a1 = 24
	aj = int32(uint32(bD) >> (uint(a1) % 32))
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = int32(uint32(bE) >> (uint(a1) % 32))
	bF = base.B2i32(uint32(aj) < uint32(ak))
	if uint32(aj) < uint32(ak) {
		a2 = ah
	} else {
		a2 = ai
	}
	bT = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bT
	if uint32(y) < uint32(z) {
		a3 = -8
	} else {
		a3 = 0
	}
	al = af + a3
	if uint32(z) <= uint32(y) {
		a4 = -8
	} else {
		a4 = 0
	}
	am = ag + a4
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	a5 = 24
	A = int32(uint32(bG) >> (uint(a5) % 32))
	bH = *(*int32)(unsafe.Add(a, uint32(al)))
	B = int32(uint32(bH) >> (uint(a5) % 32))
	bI = base.B2i32(uint32(A) < uint32(B))
	if uint32(A) < uint32(B) {
		a6 = al
	} else {
		a6 = am
	}
	bU = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = bU
	if uint32(A) < uint32(B) {
		a7 = -8
	} else {
		a7 = 0
	}
	if uint32(B) <= uint32(A) {
		a8 = -8
	} else {
		a8 = 0
	}
	if base.B2i32(ai+base.B2i32(uint32(ak) <= uint32(aj))<<3 == al+a7+8)&base.B2i32(ah+bF<<3 == am+a8+8) == 0 {
		m.StepsLeft = b - 1
		Fn197(m, 21521804, 153, 21521880)
		a = m.M
		b = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.StepsLeft = b
		return
	}
}
func Fn439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var bp, ab, ac, bq, ad, ae, E, F, br, af, G, i, ag, H, j, k int32
	var bs, ah, e, b, f, bt, l, I, ai, n, J, o, bu, aj, bv, ak int32
	var bw, al, am, K, p, bx, an, ao, by, ap, aq, L, N, bz, ar, O int32
	var q, as, P, r, s, bA, at, g, c, h, bB, t, Q, au, u, R int32
	var av, v, bC, aw, bD, ax, bE, ay, az, S, aA, T, U, bF, aB, aC int32
	var w, x, bG, aD, aE, aF, aG, aH, aI, aJ, V, W, bH, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, y, z, bI, aS, aT, aU, aV, aW, aX, aY, X int32
	var Y, bJ, aZ, a0, a1, a2, a3, a4, a5, a6, A, B, bK, a7, a8, a9 int32
	var ba, bb, bc, bd, Z, aa, bL, be, bf, bg, bh, bi, bj, bk, bl, C int32
	var D, bM, bm, bn, bo int32
	_, _, _, _, _, _, _, _, _, _, _, _ = br, bs, bt, bu, bz, bA, bB, bC, bG, bI, bK, bM
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = 24
	ac = int32(uint32(bp) >> (uint(ab) % 32))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = int32(uint32(bq) >> (uint(ab) % 32))
	ae = l0 + base.B2i32(uint32(ac) < uint32(ad))<<2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	br = base.B2i32(uint32(E) < uint32(F))
	if uint32(E) < uint32(F) {
		af = 12
	} else {
		af = 8
	}
	G = l0 + af
	i = l0 + base.B2i32(uint32(ad) <= uint32(ac))<<2
	if uint32(E) < uint32(F) {
		ag = 8
	} else {
		ag = 12
	}
	H = l0 + ag
	j = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	bs = base.B2i32(uint32(j) < uint32(k))
	if uint32(j) < uint32(k) {
		ah = G
	} else {
		ah = i
	}
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	b = 24
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	bt = base.B2i32(uint32(int32(uint32(e)>>(uint(b)%32))) < uint32(int32(uint32(f)>>(uint(b)%32))))
	if uint32(int32(uint32(e)>>(uint(b)%32))) < uint32(int32(uint32(f)>>(uint(b)%32))) {
		l = ae
	} else {
		l = ah
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if uint32(int32(uint32(e)>>(uint(b)%32))) < uint32(int32(uint32(f)>>(uint(b)%32))) {
		ai = i
	} else {
		ai = G
	}
	if uint32(j) < uint32(k) {
		n = H
	} else {
		n = ai
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	if uint32(int32(uint32(e)>>(uint(b)%32))) < uint32(int32(uint32(f)>>(uint(b)%32))) {
		o = e
	} else {
		o = f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	bu = base.B2i32(uint32(J) < uint32(I))
	if uint32(J) < uint32(I) {
		aj = n
	} else {
		aj = l
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bv
	if uint32(J) < uint32(I) {
		ak = l
	} else {
		ak = n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bw
	al = l2 + 12
	if uint32(j) < uint32(k) {
		am = i
	} else {
		am = H
	}
	K = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	p = l0 + 16
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = 24
	ao = int32(uint32(bx) >> (uint(an) % 32))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = int32(uint32(by) >> (uint(an) % 32))
	aq = p + base.B2i32(uint32(ao) < uint32(ap))<<2
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bz = base.B2i32(uint32(L) < uint32(N))
	if uint32(L) < uint32(N) {
		ar = 12
	} else {
		ar = 8
	}
	O = p + ar
	q = p + base.B2i32(uint32(ap) <= uint32(ao))<<2
	if uint32(L) < uint32(N) {
		as = 8
	} else {
		as = 12
	}
	P = p + as
	r = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	bA = base.B2i32(uint32(r) < uint32(s))
	if uint32(r) < uint32(s) {
		at = O
	} else {
		at = q
	}
	g = *(*int32)(unsafe.Add(a, uint32(O)))
	c = 24
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	bB = base.B2i32(uint32(int32(uint32(g)>>(uint(c)%32))) < uint32(int32(uint32(h)>>(uint(c)%32))))
	if uint32(int32(uint32(g)>>(uint(c)%32))) < uint32(int32(uint32(h)>>(uint(c)%32))) {
		t = aq
	} else {
		t = at
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if uint32(int32(uint32(g)>>(uint(c)%32))) < uint32(int32(uint32(h)>>(uint(c)%32))) {
		au = q
	} else {
		au = O
	}
	if uint32(r) < uint32(s) {
		u = P
	} else {
		u = au
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	av = l2 + 16
	if uint32(int32(uint32(g)>>(uint(c)%32))) < uint32(int32(uint32(h)>>(uint(c)%32))) {
		v = g
	} else {
		v = h
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = v
	bC = base.B2i32(uint32(R) < uint32(Q))
	if uint32(R) < uint32(Q) {
		aw = u
	} else {
		aw = t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = bD
	if uint32(R) < uint32(Q) {
		ax = t
	} else {
		ax = u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = bE
	ay = l2 + 28
	if uint32(r) < uint32(s) {
		az = q
	} else {
		az = P
	}
	S = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = S
	aA = 24
	T = int32(uint32(v) >> (uint(aA) % 32))
	U = int32(uint32(o) >> (uint(aA) % 32))
	bF = base.B2i32(uint32(T) < uint32(U))
	if uint32(T) < uint32(U) {
		aB = v
	} else {
		aB = o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	aC = 24
	w = int32(uint32(S) >> (uint(aC) % 32))
	x = int32(uint32(K) >> (uint(aC) % 32))
	bG = base.B2i32(uint32(w) < uint32(x))
	if uint32(w) < uint32(x) {
		aD = K
	} else {
		aD = S
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aD
	aE = 2
	aF = av + bF<<(uint(aE)%32)
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = l2 + base.B2i32(uint32(U) <= uint32(T))<<(uint(aE)%32)
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = 24
	V = int32(uint32(aG) >> (uint(aJ) % 32))
	W = int32(uint32(aI) >> (uint(aJ) % 32))
	bH = base.B2i32(uint32(V) < uint32(W))
	if uint32(V) < uint32(W) {
		aK = aG
	} else {
		aK = aI
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aK
	if uint32(w) < uint32(x) {
		aL = -4
	} else {
		aL = 0
	}
	aM = al + aL
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(x) <= uint32(w) {
		aO = -4
	} else {
		aO = 0
	}
	aP = ay + aO
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = 24
	y = int32(uint32(aQ) >> (uint(aR) % 32))
	z = int32(uint32(aN) >> (uint(aR) % 32))
	bI = base.B2i32(uint32(y) < uint32(z))
	if uint32(y) < uint32(z) {
		aS = aN
	} else {
		aS = aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = aS
	aT = 2
	aU = aF + bH<<(uint(aT)%32)
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = aH + base.B2i32(uint32(W) <= uint32(V))<<(uint(aT)%32)
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = 24
	X = int32(uint32(aV) >> (uint(aY) % 32))
	Y = int32(uint32(aX) >> (uint(aY) % 32))
	bJ = base.B2i32(uint32(X) < uint32(Y))
	if uint32(X) < uint32(Y) {
		aZ = aV
	} else {
		aZ = aX
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ
	if uint32(y) < uint32(z) {
		a0 = -4
	} else {
		a0 = 0
	}
	a1 = aM + a0
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if uint32(z) <= uint32(y) {
		a3 = -4
	} else {
		a3 = 0
	}
	a4 = aP + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = 24
	A = int32(uint32(a5) >> (uint(a6) % 32))
	B = int32(uint32(a2) >> (uint(a6) % 32))
	bK = base.B2i32(uint32(A) < uint32(B))
	if uint32(A) < uint32(B) {
		a7 = a2
	} else {
		a7 = a5
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a7
	a8 = 2
	a9 = aU + bJ<<(uint(a8)%32)
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = aW + base.B2i32(uint32(Y) <= uint32(X))<<(uint(a8)%32)
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = 24
	Z = int32(uint32(ba) >> (uint(bd) % 32))
	aa = int32(uint32(bc) >> (uint(bd) % 32))
	bL = base.B2i32(uint32(Z) < uint32(aa))
	if uint32(Z) < uint32(aa) {
		be = ba
	} else {
		be = bc
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = be
	if uint32(A) < uint32(B) {
		bf = -4
	} else {
		bf = 0
	}
	bg = a1 + bf
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(B) <= uint32(A) {
		bi = -4
	} else {
		bi = 0
	}
	bj = a4 + bi
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = 24
	C = int32(uint32(bk) >> (uint(bl) % 32))
	D = int32(uint32(bh) >> (uint(bl) % 32))
	bM = base.B2i32(uint32(C) < uint32(D))
	if uint32(C) < uint32(D) {
		bm = bh
	} else {
		bm = bk
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bm
	if uint32(C) < uint32(D) {
		bn = -4
	} else {
		bn = 0
	}
	if uint32(D) <= uint32(C) {
		bo = -4
	} else {
		bo = 0
	}
	if base.B2i32(bb+base.B2i32(uint32(aa) <= uint32(Z))<<2 == bg+bn+4)&base.B2i32(a9+bL<<2 == bj+bo+4) == 0 {
		m.StepsLeft = d - 1
		Fn197(m, 21521804, 153, 21521880)
		a = m.M
		d = m.StepsLeft
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.StepsLeft = d
		return
	}
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var aT, l, aU, A, aV, ab, J, r, i, K, L, aW, ac, ad, ae, s int32
	var B, aX, C, N, af, ag, j, n, D, o, ah, e, c, aY, aZ, a0 int32
	var a1, a2, ai, aj, a3, a4, a5, O, P, a6, a7, a8, a9, ba, ak, g int32
	var al, E, bb, am, an, ao, t, u, p, bc, ap, bd, F, f, d, Q int32
	var be, aq, ar, as, v, bf, bg, bh, bi, bj, at, au, bk, bl, bm, R int32
	var S, bn, bo, bp, bq, br, av, k, bs, aw, bt, ax, T, bu, U, bv int32
	var V, bw, W, bx, ay, az, aA, w, aB, by, h, bz, aC, bA, aD, aE int32
	var X, aF, Y, bB, aG, aH, aI, aJ, bC, q, aK, bD, aL, x, bE, aM int32
	var bF, aN, bG, aO, aP, aQ, bH, G, H, bI, aR, Z, bJ, y, aa, aS int32
	var I, z int32
	var bK int64
	aT = m.G0
	l = aT - 16
	m.G0 = l
	aU = base.B2i32(l2 == l3)
	if l2 == l3 {
		J = l2
		goto f
	}
	A = l2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if aV == 0 {
		J = A
		goto f
	}
	ab = A + 4
	if ab != l3 {
		A = ab
		goto k
	}
	J = l3
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l2
	*(*int32)(unsafe.Add(a, uint32(l7))) = l5
	if aU|base.B2i32(l5 == l6) != 0 {
		I = l2
		goto e
	}
	r = l2
	i = l5
	K = J
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bK
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aW = m.G1
	ac = aW + 52
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	if L != 0 {
		goto m
	}
n:
	if ad == 25948868 {
		goto o
	}
	s = ad
p:
	B = 0
	aX = m.G0
	C = aX - 16
	m.G0 = C
	N = *(*int32)(unsafe.Add(a, uint32(l4)))
	af = (K - r) >> 2
	if base.B2i32(N == B)|base.B2i32(af == B) != 0 {
		t = i
		u = N
		p = B
		goto c
	}
	if i != 0 {
		goto q
	}
	ag = 0
r:
	j = i
	n = N
	D = B
	o = ag
	ah = af
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < 4 {
		goto t
	}
	e = j
u:
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if e != 0 {
		goto v
	}
	ak = 1
w:
	g = ak
a:
	if g == -1 {
		goto x
	}
	if j != 0 {
		goto y
	}
	al = o
	E = 0
z:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if bb == 0 {
		goto A
	}
	am = g + D
	an = n + 4
	ao = ah - 1
	if ao != 0 {
		j = E
		n = an
		D = am
		o = al
		ah = ao
		goto s
	}
	t = E
	u = an
	p = am
c:
	if t != 0 {
		goto B
	}
C:
	m.G0 = C + 16
	if s != 0 {
		goto D
	}
E:
	switch p + 1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l7)))
	V = bv + p
	*(*int32)(unsafe.Add(a, uint32(l7))) = V
	if V == l6 {
		goto H
	}
	if l3 == K {
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = m.G1
	ay = bx + 52
	az = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	if W != 0 {
		goto J
	}
K:
	if az == 25948868 {
		goto L
	}
	w = az
M:
	aB = l + 4
	by = 0
	if aB != 0 {
		goto N
	}
	h = 1
O:
	if w != 0 {
		goto P
	}
Q:
	if h == -1 {
		z = 2
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l7)))
	if uint32(l6-bA) < uint32(h) {
		z = 1
		goto d
	}
	if h == 0 {
		goto g
	}
	aD = h & 3
	if aD == 0 {
		goto R
	}
	aE = aD
	X = l + 4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l7)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = aF + Y
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bB)
	aG = X + Y
	aH = aE - Y
	if aH != 0 {
		aE = aH
		X = aG
		goto S
	}
	aI = aG
	aJ = h & -4
T:
	if 4 <= uint32(h) {
		goto U
	}
g:
	bH = *(*int32)(unsafe.Add(a, uint32(l4)))
	G = bH + 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	if G == l3 {
		Z = l3
		goto h
	}
	H = G
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if bI == 0 {
		goto W
	}
	aR = H + 4
	if aR != l3 {
		H = aR
		goto V
	}
	Z = l3
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(l7)))
	y = G
	aa = bJ
	aS = Z
X:
	if y == l3 {
		I = y
		goto e
	}
	if aa != l6 {
		r = y
		i = aa
		K = aS
		goto l
	}
	I = y
e:
	z = base.B2i32(I != l3)
d:
	m.G0 = l + 16
	m.StepsLeft = b
	return z
m:
	if L == -1 {
		goto Y
	}
	ae = L
Z:
	*(*int32)(unsafe.Add(a, uint32(ac)+92)) = ae
	goto n
Y:
	ae = 25948868
	goto Z
o:
	s = -1
	goto p
q:
	ag = l6 - i
	goto r
t:
	e = C + 12
	goto u
v:
	if uint32(c) <= 127 {
		goto aa
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+52)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 == 0 {
		goto ab
	}
	if uint32(c) <= 2047 {
		goto ac
	}
	if base.B2i32(c&-8192 != 57344)&base.B2i32(55296 <= uint32(c)) == 0 {
		goto ad
	}
	if uint32(c-65536) <= 1048575 {
		goto ae
	}
af:
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(ba+40))) = 25
	ak = -1
	goto w
aa:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	g = 1
	goto a
ab:
	if c&-128 != 57216 {
		goto af
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	g = 1
	goto a
ac:
	a1 = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a1)
	a2 = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a2)
	g = 2
	goto a
ad:
	ai = 63
	aj = 128
	a3 = c&ai | aj
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a3)
	a4 = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a4)
	a5 = int32(uint32(c)>>6)&ai | aj
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a5)
	g = 3
	goto a
ae:
	O = 63
	P = 128
	a6 = c&O | P
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(a6)
	a7 = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a7)
	a8 = int32(uint32(c)>>6)&O | P
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a8)
	a9 = int32(uint32(c)>>12)&O | P
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a9)
	g = 4
	goto a
x:
	t = j
	u = n
	p = -1
	goto c
y:
	if 3 < uint32(o) {
		goto i
	}
	if uint32(o) < uint32(g) {
		t = j
		u = n
		p = D
		goto c
	}
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, j, C+12, g)
i:
	al = o - g
	E = j + g
	goto z
A:
	t = E
	u = 0
	p = D
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	goto C
D:
	bc = m.G1
	if s != 0 {
		goto ag
	}
ah:
	goto E
ag:
	if s == -1 {
		goto ai
	}
	ap = s
aj:
	*(*int32)(unsafe.Add(a, uint32(bc+52)+92)) = ap
	goto ah
ai:
	ap = 25948868
	goto aj
U:
	q = aI
	aK = aJ
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aL = *(*int32)(unsafe.Add(a, uint32(l7)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = aL + x
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(q+x))))
	aM = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = aM + x
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	aN = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = aN + x
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(bF)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	aO = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = aO + x
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bG)
	aP = 4
	aQ = aK - aP
	if aQ != 0 {
		q = q + aP
		aK = aQ
		goto ak
	}
	goto g
H:
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = bC
	goto e
G:
	z = 1
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(l7))) = i
	bd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r == bd {
		U = r
		goto j
	}
	F = r
	f = i
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = m.G1
	aq = be + 52
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	if Q != 0 {
		goto am
	}
an:
	if ar == 25948868 {
		goto ao
	}
	v = ar
ap:
	if f != 0 {
		goto aq
	}
	av = 1
ar:
	k = av
b:
	if v != 0 {
		goto as
	}
at:
	if k == -1 {
		U = F
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l7)))
	ax = bt + k
	*(*int32)(unsafe.Add(a, uint32(l7))) = ax
	T = F + 4
	bu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if T != bu {
		F = T
		f = ax
		goto al
	}
	U = T
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = U
	z = 2
	goto d
am:
	if Q == -1 {
		goto au
	}
	as = Q
av:
	*(*int32)(unsafe.Add(a, uint32(aq)+92)) = as
	goto an
au:
	as = 25948868
	goto av
ao:
	v = -1
	goto ap
aq:
	if uint32(d) <= 127 {
		goto aw
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf+52)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh == 0 {
		goto ax
	}
	if uint32(d) <= 2047 {
		goto ay
	}
	if base.B2i32(d&-8192 != 57344)&base.B2i32(55296 <= uint32(d)) == 0 {
		goto az
	}
	if uint32(d-65536) <= 1048575 {
		goto aA
	}
aB:
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(br+40))) = 25
	av = -1
	goto ar
aw:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	k = 1
	goto b
ax:
	if d&-128 != 57216 {
		goto aB
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	k = 1
	goto b
ay:
	bi = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bi)
	bj = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bj)
	k = 2
	goto b
az:
	at = 63
	au = 128
	bk = d&at | au
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bk)
	bl = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bl)
	bm = int32(uint32(d)>>6)&at | au
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bm)
	k = 3
	goto b
aA:
	R = 63
	S = 128
	bn = d&R | S
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bn)
	bo = int32(uint32(d)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bo)
	bp = int32(uint32(d)>>6)&R | S
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bp)
	bq = int32(uint32(d)>>12)&R | S
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bq)
	k = 4
	goto b
as:
	bs = m.G1
	if v != 0 {
		goto aC
	}
aD:
	goto at
aC:
	if v == -1 {
		goto aE
	}
	aw = v
aF:
	*(*int32)(unsafe.Add(a, uint32(bs+52)+92)) = aw
	goto aD
aE:
	aw = 25948868
	goto aF
I:
	bw = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = bw
	aa = V
	aS = l3
	goto X
J:
	if W == -1 {
		goto aG
	}
	aA = W
aH:
	*(*int32)(unsafe.Add(a, uint32(ay)+92)) = aA
	goto K
aG:
	aA = 25948868
	goto aH
L:
	w = -1
	goto M
N:
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(by)
	h = 1
	goto O
P:
	bz = m.G1
	if w != 0 {
		goto aI
	}
aJ:
	goto Q
aI:
	if w == -1 {
		goto aK
	}
	aC = w
aL:
	*(*int32)(unsafe.Add(a, uint32(bz+52)+92)) = aC
	goto aJ
aK:
	aC = 25948868
	goto aL
R:
	aI = l + 4
	aJ = h
	goto T
W:
	Z = H
	goto h
}
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, L, bP, N, bQ, aS, ae, v, g, O, af, bR, aT, aU, aV, w int32
	var ag, ah, bS, c, x, y, P, n, ai, aj, o, p, ak, aW, al, j int32
	var am, Q, an, R, ao, z, q, r, A, B, ap, aq, aX, ar, aY, aZ int32
	var S, C, as, s, h, D, at, au, av, bT, bU, bV, a0, a1, a2, aw int32
	var ax, a3, a4, a5, a6, T, a7, ay, a8, U, a9, ba, bW, az, bb, d int32
	var bc, bX, bd, aA, be, i, bY, bZ, bf, b0, e, k, aB, b1, bg, bh int32
	var bi, E, V, bj, F, aC, aD, aE, b2, b3, b4, bk, bl, bm, aF, aG int32
	var bn, bo, bp, bq, W, br, aH, bs, X, bt, bu, b5, aI, bv, l, b6 int32
	var bw, bx, b7, by, aJ, b8, aK, b9, f, G, aL, ca, bz, bA, bB, H int32
	var I, Y, aM, aN, cb, cc, cd, bC, ce, bD, bE, Z, bF, aO, bG, aa int32
	var bH, bI, cf, bJ, bK, t, cg, bL, ch, ab, ci, u, ac, cj, bM, ck int32
	var aP, aQ, J, aR, bN, K, ad int32
	var cl int64
	bO = m.G0
	L = bO - 16
	m.G0 = L
	bP = base.B2i32(l3 == l2)
	if l3 == l2 {
		ae = l3
		goto k
	}
	N = l2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bQ == 0 {
		ae = N
		goto k
	}
	aS = N + 1
	if aS != l3 {
		N = aS
		goto r
	}
	ae = l3
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l2
	*(*int32)(unsafe.Add(a, uint32(l7))) = l5
	if bP|base.B2i32(l5 == l6) != 0 {
		K = l2
		goto e
	}
	v = l2
	g = l5
	O = ae
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = cl
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bR = m.G1
	aT = bR + 52
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+92))
	if af != 0 {
		goto t
	}
u:
	if aU == 25948868 {
		goto v
	}
	w = aU
w:
	ag = O - v
	ah = 0
	bS = m.G0
	c = bS - 1040
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if g != 0 {
		goto x
	}
	y = 256
y:
	if g != 0 {
		goto z
	}
	P = c + 16
A:
	if x == 0 {
		goto B
	}
	if y == 0 {
		goto C
	}
	n = y
	ai = ah
	aj = x
	o = ag
	p = P
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(uint32(o) >> 2)
	if base.B2i32(131 < uint32(o))|base.B2i32(uint32(n) <= uint32(ak)) == 0 {
		goto E
	}
	if uint32(ak) < uint32(n) {
		goto F
	}
	aW = n
G:
	m.StepsLeft = b - 1
	al = Fn961(m, p, c+12, aW, l1)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al == -1 {
		goto H
	}
	if p != c+16 {
		goto I
	}
	am = 0
J:
	Q = n - am
	an = p + am<<2
	if j != 0 {
		goto K
	}
	R = 0
L:
	ao = ai + al
	if j == 0 {
		z = Q
		q = ao
		r = j
		A = R
		B = an
		goto f
	}
	if Q != 0 {
		n = Q
		ai = ao
		aj = j
		o = R
		p = an
		goto D
	}
	z = Q
	q = ao
	r = j
	A = R
	B = an
f:
	if r == 0 {
		i = q
		goto a
	}
	ap = z
	aq = q
	aX = r
	ar = A
	aY = B
M:
	aZ = 0
	if base.B2i32(ap == aZ)|base.B2i32(ar == aZ) != 0 {
		i = aq
		goto a
	}
	S = aq
	C = aX
	as = ap - 1
	s = ar
	h = aY
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l1 != 0 {
		goto O
	}
	D = 25950260
P:
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if C == 0 {
		goto Q
	}
	if s == 0 {
		az = -2
		goto l
	}
	if at != 0 {
		goto R
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	av = base.I32_extend8_s(au)
	if 0 <= av {
		goto S
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT+52)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV == 0 {
		goto T
	}
	a0 = au - 194
	if 50 < uint32(a0) {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0<<2)+uint32(_consts[0])))
	a2 = s - 1
	if a2 == 0 {
		bb = a1
		goto m
	}
	aw = C + 1
	ax = a1
	a3 = a2
U:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	a5 = int32(uint32(a4) >> 3)
	if 7 < uint32(a5-16|(ax>>26+a5)) {
		goto h
	}
	a6 = 1
	T = a3 - a6
	a7 = ax
	ay = aw + a6
	a8 = a4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = a8&255 - 128 | a7<<6
	if 0 <= U {
		goto W
	}
	if T == 0 {
		bb = U
		goto m
	}
	a9 = 1
	ba = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if ba < -64 {
		T = T - a9
		a7 = U
		ay = ay + a9
		a8 = ba
		goto V
	}
h:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(bW+40))) = 25
	az = -1
l:
	d = az
b:
	bc = 2
	if uint32(d+bc) <= uint32(bc) {
		goto X
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = bX + d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	aA = S + 1
	if as == 0 {
		goto Y
	}
	be = s - d
	if be != 0 {
		S = aA
		C = bd
		as = as - 1
		s = be
		h = h + 4
		goto N
	}
	i = aA
a:
	if g != 0 {
		goto Z
	}
aa:
	m.G0 = c + 1040
	if w != 0 {
		goto ab
	}
ac:
	if i == -1 {
		goto ad
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l7)))
	f = b9 + i<<2
	*(*int32)(unsafe.Add(a, uint32(l7))) = f
	if f == l6 {
		goto ae
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l3 == O {
		aP = G
		aQ = f
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ca = m.G1
	bz = ca + 52
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	if aL != 0 {
		goto af
	}
ag:
	if bA == 25948868 {
		goto ah
	}
	H = bA
ai:
	if l1 != 0 {
		goto aj
	}
	I = 25950260
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if G == 0 {
		goto al
	}
	if Y != 0 {
		goto am
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aN = base.I32_extend8_s(aM)
	if 0 <= aN {
		goto an
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb+52)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == 0 {
		goto ao
	}
	bC = aM - 194
	if 50 < uint32(bC) {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(bC<<2)+uint32(_consts[0])))
	bK = ce
ap:
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	t = -2
c:
	if H != 0 {
		goto aq
	}
ar:
	if t != 0 {
		ad = 2
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l7)))
	ab = ch + 4
	*(*int32)(unsafe.Add(a, uint32(l7))) = ab
	ci = *(*int32)(unsafe.Add(a, uint32(l4)))
	u = ci + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	if u == l3 {
		aP = u
		aQ = ab
		goto n
	}
	ac = u
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cj == 0 {
		J = u
		aR = ab
		bN = ac
		goto at
	}
	bM = ac + 1
	if l3 != bM {
		ac = bM
		goto as
	}
	aP = u
	aQ = ab
n:
	J = aP
	aR = aQ
	bN = l3
at:
	if J == l3 {
		K = J
		goto e
	}
	if aR != l6 {
		v = J
		g = aR
		O = bN
		goto s
	}
	K = J
e:
	ad = base.B2i32(K != l3)
i:
	m.G0 = L + 16
	m.StepsLeft = b
	return ad
t:
	if af == -1 {
		goto au
	}
	aV = af
av:
	*(*int32)(unsafe.Add(a, uint32(aT)+92)) = aV
	goto u
au:
	aV = 25948868
	goto av
v:
	w = -1
	goto w
x:
	y = (l6 - g) >> 2
	goto y
z:
	P = g
	goto A
B:
	z = y
	q = ah
	r = x
	A = ag
	B = P
	goto f
C:
	z = y
	q = ah
	r = x
	A = ag
	B = P
	goto f
E:
	ap = n
	aq = ai
	aX = aj
	ar = o
	aY = p
	goto M
F:
	aW = ak
	goto G
H:
	z = 0
	q = -1
	r = j
	A = o
	B = p
	goto f
I:
	am = al
	goto J
K:
	R = aj + o - j
	goto L
O:
	D = l1
	goto P
m:
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	d = -2
	goto b
Q:
	if at != 0 {
		goto h
	}
	d = 0
	goto b
R:
	aw = C
	ax = at
	a3 = s
	goto U
S:
	if h != 0 {
		goto aw
	}
ax:
	d = base.B2i32(av != 0)
	goto b
aw:
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	goto ax
T:
	if h == 0 {
		az = 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av & 57343
	d = 1
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	if h != 0 {
		goto ay
	}
az:
	d = s - T
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	goto az
X:
	switch d + 1 {
	case 0:
		i = d
		goto a
	case 1:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	i = S
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = S
	goto a
Y:
	i = aA
	goto a
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bY
	goto aa
ab:
	bZ = m.G1
	if w != 0 {
		goto aB
	}
aC:
	goto ac
aB:
	if w == -1 {
		goto aD
	}
	bf = w
aE:
	*(*int32)(unsafe.Add(a, uint32(bZ+52)+92)) = bf
	goto aC
aD:
	bf = 25948868
	goto aE
ae:
	ck = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = ck
	goto e
aF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	ad = 2
	goto i
ad:
	*(*int32)(unsafe.Add(a, uint32(l7))) = g
	b0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b0 != v {
		goto aG
	}
	aK = v
aH:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
	K = aK
	goto e
aG:
	e = v
	k = g
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b1 = m.G1
	bg = b1 + 52
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	if aB != 0 {
		goto aJ
	}
aK:
	if bh == 25948868 {
		goto aL
	}
	E = bh
aM:
	V = O - e
	bj = L + 8
	if bj != 0 {
		goto aN
	}
	F = 25950260
aO:
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	if e == 0 {
		goto aP
	}
	if V == 0 {
		aI = -2
		goto o
	}
	if aC != 0 {
		goto aQ
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aE = base.I32_extend8_s(aD)
	if 0 <= aE {
		goto aR
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+52)+92))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 == 0 {
		goto aS
	}
	bk = aD - 194
	if 50 < uint32(bk) {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk<<2)+uint32(_consts[0])))
	bm = V - 1
	if bm == 0 {
		bv = bl
		goto p
	}
	aF = e + 1
	aG = bl
	bn = bm
aT:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bp = int32(uint32(bo) >> 3)
	if 7 < uint32(bp-16|(aG>>26+bp)) {
		goto j
	}
	bq = 1
	W = bn - bq
	br = aG
	aH = aF + bq
	bs = bo
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = bs&255 - 128 | br<<6
	if 0 <= X {
		goto aV
	}
	if W == 0 {
		bv = X
		goto p
	}
	bt = 1
	bu = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if bu < -64 {
		W = W - bt
		br = X
		aH = aH + bt
		bs = bu
		goto aU
	}
j:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b5+40))) = 25
	aI = -1
o:
	l = aI
d:
	if E != 0 {
		goto aW
	}
aX:
	switch l + 2 {
	case 0:
		goto aY
	case 1:
		goto aF
	case 2:
		bx = 1
		goto aZ
	default:
	}
	bx = l
aZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(l7)))
	by = b7 + 4
	*(*int32)(unsafe.Add(a, uint32(l7))) = by
	aJ = e + bx
	b8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aJ != b8 {
		e = aJ
		k = by
		goto aI
	}
	aK = aJ
	goto aH
aJ:
	if aB == -1 {
		goto a0
	}
	bi = aB
a1:
	*(*int32)(unsafe.Add(a, uint32(bg)+92)) = bi
	goto aK
a0:
	bi = 25948868
	goto a1
aL:
	E = -1
	goto aM
aN:
	F = bj
	goto aO
p:
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	l = -2
	goto d
aP:
	if aC != 0 {
		goto j
	}
	l = 0
	goto d
aQ:
	aF = e
	aG = aC
	bn = V
	goto aT
aR:
	if k != 0 {
		goto a2
	}
a3:
	l = base.B2i32(aE != 0)
	goto d
a2:
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	goto a3
aS:
	if k == 0 {
		aI = 1
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE & 57343
	l = 1
	goto d
aV:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	if k != 0 {
		goto a4
	}
a5:
	l = V - W
	goto d
a4:
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	goto a5
aW:
	b6 = m.G1
	if E != 0 {
		goto a6
	}
a7:
	goto aX
a6:
	if E == -1 {
		goto a8
	}
	bw = E
a9:
	*(*int32)(unsafe.Add(a, uint32(b6+52)+92)) = bw
	goto a7
a8:
	bw = 25948868
	goto a9
aY:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	ad = 1
	goto i
af:
	if aL == -1 {
		goto ba
	}
	bB = aL
bb:
	*(*int32)(unsafe.Add(a, uint32(bz)+92)) = bB
	goto ag
ba:
	bB = 25948868
	goto bb
ah:
	H = -1
	goto ai
aj:
	I = l1
	goto ak
q:
	t = bJ
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(cf+40))) = 25
	bJ = -1
	goto q
al:
	if Y != 0 {
		goto g
	}
	t = 0
	goto c
am:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bE = int32(uint32(bD) >> 3)
	if 7 < uint32(bE-16|(Y>>26+bE)) {
		goto g
	}
	Z = 0
	bF = Y
	aO = G + 1
	bG = bD
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = bG&255 - 128 | bF<<6
	if 0 <= aa {
		goto bd
	}
	if Z == 0 {
		bK = aa
		goto ap
	}
	bH = 1
	bI = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if bI < -64 {
		Z = Z - bH
		bF = aa
		aO = aO + bH
		bG = bI
		goto bc
	}
	goto g
an:
	if f != 0 {
		goto be
	}
bf:
	t = base.B2i32(aN != 0)
	goto c
be:
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	goto bf
ao:
	if f == 0 {
		bJ = 1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN & 57343
	t = 1
	goto c
bd:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if f != 0 {
		goto bg
	}
bh:
	t = 1 - Z
	goto c
bg:
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	goto bh
aq:
	cg = m.G1
	if H != 0 {
		goto bi
	}
bj:
	goto ar
bi:
	if H == -1 {
		goto bk
	}
	bL = H
bl:
	*(*int32)(unsafe.Add(a, uint32(cg+52)+92)) = bL
	goto bj
bk:
	bL = 25948868
	goto bl
}
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, u, a0, n, v, a1, Y, Z, a2, a3, w, x, a4, aa, a5, a6 int32
	var a7, ab, ac, ad, ae, G, i, H, af, ag, y, ah, o, a8, d, p int32
	var a9, ai, I, z, aj, ba, ak, bb, J, bc, q, al, am, K, an, bd int32
	var be, ao, bf, bg, bh, bi, g, bj, ap, L, aq, bk, ar, bl, as, N int32
	var at, bm, bn, au, av, bo, A, O, aw, bp, P, bq, c, B, br, bs int32
	var Q, bt, bu, bv, ax, C, l, bw, ay, az, bx, aA, aB, by, aC, aD int32
	var aE, bz, bA, bB, bC, j, r, bD, bE, aF, bF, bG, bH, aG, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, s, aH, aI, bR, aJ, aK, aL, e, aM int32
	var aN, R, aO, S, aP, aQ, bS, aR, aS, bT, bU, D, bV, E, bW, bX int32
	var bY, bZ, T, b0, b1, F, b2, b3, U, aT, b4, f, b5, aU, aV, t int32
	var b6, V, k, W, b7, b8, aW, aX, b9, ca, cb, cc, cd, ce, X int32
	var aY, h int64
	aZ = m.G0
	u = aZ - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l0
	if l1 == 0 {
		n = 17
		goto h
	}
	if 14 < uint32(l1) {
		n = 5
		goto h
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[1]))))
	n = a0
h:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Y = 1023
	Z = int32(uint32(a1)>>11) & Y
	if Z == Y {
		goto p
	}
	i = Z
q:
	if i != 0 {
		goto r
	}
	y = 0
s:
	ah = n & 255
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1311)))
	if a8 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bq = Fn3396(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	c = bq
e:
	B = 0
	if c == B {
		F = B
		goto f
	}
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(c))) = aY
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	bs = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(br))
	Q = n & 255
	if base.B2i32(28 <= uint32(Q))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(Q)%32))&1 == bs) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l1
	bt = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bt
	if l1 < 0 {
		goto v
	}
w:
	if y == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ax = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	C = y<<3 + 16
	if base.B2i32(ax == 0)|base.B2i32(1024 < uint32(C)) != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = ay + C
	if uint32(bw) < uint32(az) {
		goto y
	}
	aC = ay
	aD = az
z:
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	s = aC
A:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s + 16
	aH = 1
B:
	if aH == 0 {
		F = B
		goto f
	}
C:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(aI)+796))
	if bR != 0 {
		goto D
	}
E:
	if i == 0 {
		goto i
	}
	aJ = i & 7
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = 0
	if 8 <= uint32(i) {
		goto F
	}
	aO = aL
G:
	S = aK + aO<<3
	aP = aJ
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = -523986010112
	aQ = aP - 1
	if aQ != 0 {
		S = S + 8
		aP = aQ
		goto H
	}
i:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(bS-8)))
	if uint32(aR) < uint32(l1) {
		goto I
	}
J:
	F = c
f:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+796))
	if b3 != 0 {
		goto K
	}
j:
	m.G0 = u + 16
	m.StepsLeft = b
	return F
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(a3+5))))
	x = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if x == 0 {
		G = w
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aa = a4&15 - 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a5&8 != 0 {
		goto L
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x+aa<<2)+44))
	ab = a7
M:
	ac = int32(uint32(ab) >> 8)
	if ac == 16777215 {
		G = w
		goto k
	}
	ad = ac + 1
	if uint32(w) < uint32(ad) {
		goto N
	}
	ae = w
O:
	G = ae
k:
	i = G
	goto q
L:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(x+aa<<1)+36)))
	ab = a6
	goto M
N:
	ae = ad
	goto O
r:
	H = 16
	af = i<<3 + H
	if uint32(af) <= uint32(H) {
		goto P
	}
	ag = af
Q:
	y = int32(uint32(int32(1)<<(uint(0-base.I32_clz(ag-1))%32))>>3) - 2
	goto s
P:
	ag = H
	goto Q
t:
	d = o + 1400
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	I = ai + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[2]))))
	aj = I + z
	if uint32(aj) <= uint32(a9) {
		goto R
	}
	J = 0
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	al = Fn3680(m, q)
	a = m.M
	b = m.StepsLeft
	if al == 99 {
		goto S
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, bg+832, al)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bc+bh))))
	if bi != 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	L = ap + 8
	aq = L + z
	if uint32(aq) <= uint32(bj) {
		goto T
	}
	m.StepsLeft = b - 1
	bl = Fn3680(m, g)
	a = m.M
	b = m.StepsLeft
	if bl != 99 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	N = as + 8
	at = z + N
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bm) < uint32(at) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	*(*int32)(unsafe.Add(a, uint32(as))) = J | d
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = bn + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	if au != 200 {
		A = N
		goto b
	}
	av = N
U:
	O = g
	aw = av
V:
	bp = *(*int32)(unsafe.Add(a, uint32(O)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(O)+156)) = d
	P = aw
l:
	c = P
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	*(*int32)(unsafe.Add(a, uint32(ai))) = d
	ba = *(*int32)(unsafe.Add(a, uint32(o)+1416))
	ak = ba + 1
	*(*int32)(unsafe.Add(a, uint32(o)+1416)) = ak
	if ak != 200 {
		c = I
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+156))
	*(*int32)(unsafe.Add(a, uint32(o)+1408)) = bb
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = d
	c = I
	goto e
b:
	P = A
	goto l
S:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	K = am + 8
	an = K + z
	bd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(bd) < uint32(an) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	*(*int32)(unsafe.Add(a, uint32(am))) = J | d
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = be + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ao
	if ao != 200 {
		A = K
		goto b
	}
	O = q
	aw = K
	goto V
W:
	P = 0
	goto l
a:
	m.StepsLeft = b - 1
	bo = Fn3396(m, l0, n&255)
	a = m.M
	b = m.StepsLeft
	A = bo
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	*(*int32)(unsafe.Add(a, uint32(ap))) = J | d
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = bk + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	if ar == 200 {
		av = L
		goto U
	}
	A = L
	goto b
u:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, bu+24248, l0)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25516624
	goto C
g:
	m.StepsLeft = b - 1
	aE = Fn3406(m, bv+996, C, base.B2i32(ax != 0))
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		s = aE
		goto A
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+56)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+876))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto c
	}
	r = j & -1048576
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if bD == 0 {
		goto X
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j-8)))
	aF = bE & -4
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	bG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bF)+8))))
	if bG == 0 {
		goto c
	}
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(bH)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if bI == 1 {
		goto Z
	}
aa:
	bN = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, bN, j, bP)
	a = m.M
	b = m.StepsLeft
c:
	bQ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(bC))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25516624
	aH = bQ
	goto B
y:
	m.StepsLeft = b - 1
	bx = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if bx != 99 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = aA + C
	by = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(by) < uint32(aB) {
		goto g
	}
	aC = aA
	aD = aB
	goto z
X:
	aF = r + 32
	goto Y
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+68))
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL+172)))
	if bK != bM {
		goto c
	}
	goto aa
D:
	*(*int32)(unsafe.Add(a, uint32(aI)+248)) = c
	goto E
F:
	e = aK
	aM = aL
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	*(*int64)(unsafe.Add(a, uint32(e+56))) = h
	*(*int64)(unsafe.Add(a, uint32(e+48))) = h
	*(*int64)(unsafe.Add(a, uint32(e+40))) = h
	*(*int64)(unsafe.Add(a, uint32(e+32))) = h
	*(*int64)(unsafe.Add(a, uint32(e+24))) = h
	*(*int64)(unsafe.Add(a, uint32(e+16))) = h
	aN = 8
	*(*int64)(unsafe.Add(a, uint32(e+aN))) = h
	R = aM + aN
	if i&-8 != R {
		e = e - -64
		aM = R
		goto ab
	}
	if aJ == 0 {
		goto i
	}
	aO = R
	goto G
I:
	if aR != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+9)))
	if bT&64 == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aS)))
	D = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(D)+72))
	E = *(*int32)(unsafe.Add(a, uint32(bV+56)))
	bW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bW != c {
		goto ac
	}
	T = D + 1140
m:
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if b0 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, c)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	b1 = Fn6989(m, c, l0, l1)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		F = B
		goto f
	}
	goto J
ad:
	T = D + 1148
	goto m
ac:
	bX = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if bX != 0 {
		goto ae
	}
af:
	bZ = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if c != bZ {
		goto d
	}
	T = D + 1156
	goto m
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if c == bY {
		goto ad
	}
	goto af
K:
	U = u + 12
	aT = 0
	b4 = m.G0
	f = b4 - 16
	m.G0 = f
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	aU = *(*int32)(unsafe.Add(a, uint32(b5)+88))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+248))
	*(*int32)(unsafe.Add(a, uint32(aU)+248)) = aT
	if aV == aT {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+1100))
	if 1 < b6 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)+160))
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = V + 1
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+84))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1304)))
	if b7 != 0 {
		X = V
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if b8 == 4 {
		X = V
		goto o
	}
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+1304)) = uint8(aW)
	aX = 12
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k + aX
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aV
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(k)+88))
	m.StepsLeft = b - 1
	Fn5501(m, ca, k, f+aX)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+1304)) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(t)+160))
	X = ce - aW
o:
	*(*int32)(unsafe.Add(a, uint32(t)+160)) = X
n:
	m.G0 = f + 16
	goto j
	goto j
}
func Fn1265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, h, ao, ap, aq, ar, G, t, u, v, H, as, at, au, w, p int32
	var x, av, I, k, y, J, K, L, N, z, O, P, aw, Q, R, S int32
	var A, ax, ay, az, aA, aB, c, T, i, aC, aD, U, aE, aF, aG, aH int32
	var d, V, q, aI, aJ, W, aK, aL, aM, aN, aO, aP, aQ, aR, aS, l int32
	var X, Y, Z, B, aT, aa, aU, n, ab, ac, aV, aW, ad, aX, aY, ae int32
	var aZ, af, j int32
	var e, C, r, s, a0, o, ag, D, E, ah, F, ai, aj, ak, al int64
	var a1, f, am, g float64
	_ = aB
	an = m.G0
	h = an - 16
	m.G0 = h
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar == 25358440 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if u != 0 {
		goto k
	}
	v = 8637704
l:
	e = *(*int64)(unsafe.Add(a, uint32(v)))
	if e&-2147483648 == -541165879296 {
		goto m
	}
	C = e & -4294967296
	if C == -523986010112 {
		w = t
		p = u
		r = 0
		goto f
	}
	if C == -541165879296 {
		g = base.F64_convert_i32_s(base.I32_wrap_i64(e))
		goto c
	}
	if uint64(e) < 18446743528248705024 {
		goto n
	}
	if C != -489626271744 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e))))
	if H&2048 == 0 {
		goto h
	}
	g = base.F64_convert_i32_u(int32(uint32(H) >> 16))
c:
	if base.F64_lt(g, float64(0))|base.F64_ge(g, float64(9.007199254740992e+15)) == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
p:
	j = 0
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return j
j:
	G = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, G, 1)
	a = m.M
	b = m.StepsLeft
	j = G
	goto b
f:
	if uint32(p) <= 1 {
		goto q
	}
	x = w + 8
r:
	s = *(*int64)(unsafe.Add(a, uint32(x)))
	if s&-4294967296 == -541165879296 {
		goto s
	}
	if 18446743528248705024 <= uint64(s) {
		goto t
	}
	o = s
u:
	I = 0
	k = base.I32_wrap_i64(int64(uint64(o)>>52)) & 2047
	if base.B2i32(uint32(k) < 1023)|base.B2i32(1106 < uint32(k)) == I {
		goto v
	}
	P = I
w:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = P
	R = aw
x:
	if uint32(R) < 3 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int64)(unsafe.Add(a, uint32(S)+16))
	E = D & -4294967296
	if base.B2i32(E == -541165879296)|base.B2i32(E == -515396075520)|(base.B2i32(D&-17179869184 == -532575944704)|base.B2i32(uint64(D) < 18446743528248705024))|base.B2i32(E == -485331304448) != 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(S+16)))
	F = ah & -4294967296
	if F != -493921239040 {
		goto y
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if T != 0 {
		n = T
		goto e
	}
	i = 0
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC-16))))
	if aD&8 != 0 {
		d = i
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if ai&-4294967296 == -515396075520 {
		d = i
		goto a
	}
	U = base.I32_wrap_i64(ai)
	if U == 0 {
		d = i
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(U+40)))
	if base.B2i32(aj&8 == 0) == 0 {
		goto z
	}
	if aj&16 == 0 {
		d = i
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aE != 0 {
		d = i
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aF != 0 {
		d = i
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aG != 0 {
		d = 1
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	d = base.B2i32(aH != 0)
a:
	V = d
A:
	if V != 0 {
		goto B
	}
	q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI-16))))
	if aJ&8 == q {
		n = q
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM != 25489056 {
		n = q
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aN == 0 {
		n = q
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(W+16)))
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)+8))))
	aQ = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	if base.B2i32(uint32(l) < 25493792)|base.B2i32(25494656 <= uint32(l)) != 0 {
		goto C
	}
	X = 25494368
	if uint32(l) < uint32(X) {
		goto D
	}
	Y = X
E:
	if uint32(l) < 25494080 {
		goto F
	}
	Z = Y
G:
	B = base.I32_div_s(l-Z, int32(24))
	if base.B2i32(14 < uint32(B))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(B)%32))&1 == 0) != 0 {
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[7])))
	aa = aT
I:
	aU = base.I32_div_u_s(aP-aQ, aa)
	n = aU
e:
	ak = r + 1
	ab = 0
	if base.B2i32(base.B2i32(ak == 0) == ab)&base.B2i32(uint64(ak) <= uint64(base.I64_extend_i32_u(n))) == ab {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+40)))
	*(*uint8)(unsafe.Add(a, uint32(aW+base.I32_wrap_i64(r)))) = uint8(Q)
	j = 1
	goto b
k:
	v = t
	goto l
m:
	w = t
	p = u
	r = e & 2147483647
	goto f
o:
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = at
	p = au
	r = base.I64_trunc_sat_f64_u(g)
	goto f
n:
	f = base.F64_reinterpret_i64(e)
K:
	if base.F64_eq(f, float64(0)) != 0 {
		g = float64(0)
		goto c
	}
	if base.F64_eq(f, f) != 0 {
		goto L
	}
	am = float64(0)
M:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		g = am
		goto c
	}
	g = base.F64_add(base.F64_trunc(f), float64(0))
	goto c
h:
	m.StepsLeft = b - 1
	as = Fn1672(m, l0, v, h+8)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto p
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	f = a1
	goto K
L:
	am = f
	goto M
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX-16))))
	if aY&8 != 0 {
		goto g
	}
	al = *(*int64)(unsafe.Add(a, uint32(ad+16)))
	if al&-4294967296 == -515396075520 {
		goto g
	}
	ae = base.I32_wrap_i64(al)
	if ae == 0 {
		goto g
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+40))))
	if aZ&8 != 0 {
		af = 602
		goto N
	}
g:
	af = 605
N:
	m.StepsLeft = b - 1
	Fn1069(m, l0, af, 0)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto b
O:
	j = 0
	goto b
q:
	x = 8637704
	goto r
s:
	Q = base.I32_wrap_i64(s)
	R = p
	goto x
t:
	m.StepsLeft = b - 1
	av = Fn1672(m, l0, x, h+8)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto O
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	o = a0
	goto u
v:
	y = (k - 1023) & 65535
	J = 52
	if 1076 <= uint32(k) {
		goto P
	}
	ag = int64(uint64(o) >> (uint(base.I64_extend_i32_u(J-y)) % 64))
Q:
	K = base.I32_wrap_i64(ag)
	L = 1
	N = L << (uint(y) % 32)
	if uint32(k) < 1055 {
		goto R
	}
	z = K
S:
	if o < 0 {
		goto T
	}
	O = z
U:
	P = O
	goto w
P:
	ag = o << (uint(base.I64_extend_i32_u(y-J)) % 64)
	goto Q
R:
	z = int32(int64(K&(N-L)) + int64(N))
	goto S
T:
	O = 0 - z
	goto U
V:
	A = base.I32_wrap_i64(ah)
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if ay&48 != 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if aA != 25437567 {
		goto i
	}
	m.StepsLeft = b - 1
	aB = Fn5119(m, A)
	a = m.M
	b = m.StepsLeft
i:
	goto d
y:
	if F == -489626271744 {
		goto d
	}
	if F == -498216206336 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
z:
	V = 1
	goto A
H:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = 1
	goto I
D:
	Y = 25494080
	goto E
F:
	Z = 25493792
	goto G
J:
	ac = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 26, ac, 1)
	a = m.M
	b = m.StepsLeft
	j = ac
	goto b
}
func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, i, am, an, ao, ap, H, t, u, v, I, aq, ar, as, w, q int32
	var x, at, au, J, K, L, y, z, av, aw, ax, ay, az, A, aA, aB int32
	var aC, aD, N, e, c, O, j, aE, aF, P, aG, aH, aI, aJ, d, Q int32
	var r, aK, aL, R, aM, aN, aO, aP, aQ, aR, aS, aT, aU, n, S, T int32
	var U, B, aV, V, aW, o, W, aX, aY, C, X, Y, Z, aZ, a0, aa int32
	var a1, ab, k int32
	var f, D, p, s, l, E, F, G, ac, ad, ae, af int64
	var a2, g, ag, h, ah, a3, ai, aj, ak float64
	al = m.G0
	i = al - 16
	m.G0 = i
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 25358440 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if u != 0 {
		goto k
	}
	v = 8637704
l:
	f = *(*int64)(unsafe.Add(a, uint32(v)))
	if f&-2147483648 == -541165879296 {
		goto m
	}
	D = f & -4294967296
	if D == -523986010112 {
		w = t
		q = u
		p = 0
		goto f
	}
	if D == -541165879296 {
		h = base.F64_convert_i32_s(base.I32_wrap_i64(f))
		goto d
	}
	if uint64(f) < 18446743528248705024 {
		goto n
	}
	if D != -489626271744 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	if I&2048 == 0 {
		goto h
	}
	h = base.F64_convert_i32_u(int32(uint32(I) >> 16))
d:
	if base.F64_lt(h, float64(0))|base.F64_ge(h, float64(9.007199254740992e+15)) == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 596, 0, 1)
	a = m.M
	b = m.StepsLeft
p:
	k = 0
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return k
j:
	H = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 603, H, 1)
	a = m.M
	b = m.StepsLeft
	k = H
	goto c
f:
	if uint32(q) <= 1 {
		goto q
	}
	x = w + 8
r:
	s = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(s) <= 18446743536838639615 {
		goto s
	}
	m.StepsLeft = b - 1
	at = Fn1672(m, l0, x, i+8)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a3 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	J = au
	ai = a3
u:
	K = 0
	if uint32(J) < 3 {
		e = K
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int64)(unsafe.Add(a, uint32(L)+16))
	E = l & -4294967296
	if E != -541165879296 {
		goto v
	}
	e = base.B2i32(base.I32_wrap_i64(l) != 0)
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if O != 0 {
		o = O
		goto e
	}
	j = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE-16))))
	if aF&8 != 0 {
		d = j
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c+16)))
	if ac&-4294967296 == -515396075520 {
		d = j
		goto a
	}
	P = base.I32_wrap_i64(ac)
	if P == 0 {
		d = j
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(P+40)))
	if base.B2i32(ad&8 == 0) == 0 {
		goto w
	}
	if ad&16 == 0 {
		d = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aG != 0 {
		d = j
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if aH != 0 {
		d = j
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if aI != 0 {
		d = 1
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	d = base.B2i32(aJ != 0)
a:
	Q = d
x:
	if Q != 0 {
		goto y
	}
	r = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK-16))))
	if aL&8 == r {
		o = r
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != 25489056 {
		o = r
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if aP == 0 {
		o = r
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R+16)))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)+8))))
	aS = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	n = *(*int32)(unsafe.Add(a, uint32(aU)))
	if base.B2i32(uint32(n) < 25493792)|base.B2i32(25494656 <= uint32(n)) != 0 {
		goto z
	}
	S = 25494368
	if uint32(n) < uint32(S) {
		goto A
	}
	T = S
B:
	if uint32(n) < 25494080 {
		goto C
	}
	U = T
D:
	B = base.I32_div_s(n-U, int32(24))
	if base.B2i32(14 < uint32(B))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(B)%32))&1 == 0) != 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[7])))
	V = aV
F:
	aW = base.I32_div_u_s(aR-aS, V)
	o = aW
e:
	ae = p + 4
	if base.B2i32(uint64(p) <= uint64(ae))&base.B2i32(uint64(ae) <= uint64(base.I64_extend_i32_u(o))) == 0 {
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+40)))
	C = base.I32_reinterpret_f32(base.F32_demote_f64(ai))
	X = 16711935
	if e != 0 {
		goto H
	}
	Y = base.I32_rotr(C, int32(24))&X | base.I32_rotr(C&X, int32(8))
I:
	*(*int32)(unsafe.Add(a, uint32(aY+base.I32_wrap_i64(p)))) = Y
	k = 1
	goto c
k:
	v = t
	goto l
m:
	w = t
	q = u
	p = f & 2147483647
	goto f
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = ar
	q = as
	p = base.I64_trunc_sat_f64_u(h)
	goto f
n:
	g = base.F64_reinterpret_i64(f)
J:
	if base.F64_eq(g, float64(0)) != 0 {
		h = float64(0)
		goto d
	}
	if base.F64_eq(g, g) != 0 {
		goto K
	}
	ag = float64(0)
L:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		h = ag
		goto d
	}
	h = base.F64_add(base.F64_trunc(g), float64(0))
	goto d
h:
	m.StepsLeft = b - 1
	aq = Fn1672(m, l0, v, i+8)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto p
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(i)+8))
	g = a2
	goto J
K:
	ag = g
	goto L
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ-16))))
	if a0&8 != 0 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(Z+16)))
	if af&-4294967296 == -515396075520 {
		goto g
	}
	aa = base.I32_wrap_i64(af)
	if aa == 0 {
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+40))))
	if a1&8 != 0 {
		ab = 602
		goto M
	}
g:
	ab = 605
M:
	m.StepsLeft = b - 1
	Fn1069(m, l0, ab, 0)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto c
t:
	k = 0
	goto c
q:
	x = 8637704
	goto r
s:
	if uint64(s) < 18446743528248705024 {
		goto N
	}
	ah = base.F64_convert_i32_s(base.I32_wrap_i64(s))
O:
	J = q
	ai = ah
	goto u
N:
	ah = base.F64_reinterpret_i64(s)
	goto O
P:
	if l&-17179869184 == -532575944704 {
		e = K
		goto b
	}
	if uint64(l) <= 18446743528248705023 {
		goto Q
	}
	if E == -485331304448 {
		e = 1
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(L+16)))
	G = F & -4294967296
	if G != -493921239040 {
		goto R
	}
S:
	aD = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(F))+4))
	N = base.B2i32(aD != 0)
T:
	e = N
	goto b
v:
	if E != -515396075520 {
		goto P
	}
	e = base.B2i32(base.I32_wrap_i64(l) != 0)
	goto b
Q:
	aj = base.F64_reinterpret_i64(l)
	ak = float64(0)
	e = base.F64_gt(aj, ak) | base.F64_lt(aj, ak)
	goto b
U:
	y = base.I32_wrap_i64(F)
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if av&48 != 0 {
		A = z
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax != 25437567 {
		A = z
		goto i
	}
	m.StepsLeft = b - 1
	ay = Fn5119(m, y)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	A = az
i:
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	N = base.B2i32(aC&64 == 0)
	goto T
R:
	if G == -489626271744 {
		goto S
	}
	if G == -498216206336 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Q = 1
	goto x
E:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
z:
	V = 1
	goto F
A:
	T = 25494080
	goto B
C:
	U = 25493792
	goto D
G:
	W = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 26, W, 1)
	a = m.M
	b = m.StepsLeft
	k = W
	goto c
H:
	Y = C
	goto I
}
func Fn1322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var aL, b, g, aM, aN, aO, B, aP, aQ, aR, j, aS, aT, aU, aV, aW int32
	var h, C, D, n, aX, aY, aZ, a0, a1, E, a2, a3, a4, F, a5, i int32
	var a6, a7, G, H, a8, a9, ba, I, bb, bc, bd, q, d, r, J, be int32
	var c, bf, bg, K, s, bh, bi, bj, L, bk, bl, t, bm, N, O, P int32
	var Q, bn, bo, u, bp, R, S, T, U, bq, br, v, bs, V, W, X int32
	var w, bt, Y, Z, aa, ab, bu, bv, o, bw, ac, ad, ae, bx, af, ag int32
	var ah, ai, by, bz, x, bA, aj, ak, al, p, bB, am, an, ao, bC, ap int32
	var aq, ar, as, bD, bE, k, bF, at, au, av, bG, aw, ax, ay, bH, az int32
	var aA, aB, aC, bI, bJ, f, aD, aE, bK, bL, bM, aF, bN, bO, bP, l int32
	var bQ, bR, aG, y, z, bS, bT, bU int32
	var aH, A, aI, aJ, aK, bV, bW int64
	_, _, _ = aQ, aT, bS
	aL = m.G0
	b = aL - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	if g != 0 {
		goto h
	}
i:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aH&-4294967296 != -498216206336 {
		goto b
	}
	h = base.I32_wrap_i64(aH)
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	if base.B2i32(n != 25515568)&base.B2i32(n != 25515592) == 0 {
		goto j
	}
	if n == 25455664 {
		goto k
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if a1&48 == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if F == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if a5 != 0 {
		goto c
	}
b:
	m.StepsLeft = e - 1
	aG = Fn1186(m, l0, l1, l2+16, 8637760)
	a = m.M
	e = m.StepsLeft
	if aG == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aG) | -498216206336
	y = 1
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z != 0 {
		goto n
	}
o:
	m.G0 = b + 112
	m.StepsLeft = e
	return y
h:
	aM = 8398765
	aN = 8497337
	aO = b + 84
	B = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aP) <= uint32(B) {
		goto p
	}
q:
	aQ = 4
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+4))))
	j = aR + B*40
	aS = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(aM))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(aN))
	aT = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(aO))
	aU = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(aU))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(aS))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+8))))
	aW = aV + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g)+8)), uint32(aW))
	goto i
p:
	m.StepsLeft = e - 1
	Fn5250(m, g)
	a = m.M
	e = m.StepsLeft
	goto q
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0 + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25358400
	aI = base.I64_extend_i32_u(l1)
	if l1 < i {
		goto r
	}
	aJ = aI | -541165879296
s:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -506806140923
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	aK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	H = 0
	m.StepsLeft = e - 1
	a8 = Fn5158(m, l0, b+8, H)
	a = m.M
	e = m.StepsLeft
	if a8 == H {
		goto t
	}
	I = b + 80
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bV = *(*int64)(unsafe.Add(a, uint32(bb-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(bV)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25358400
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	if l1 == 0 {
		goto f
	}
	q = l0 + 48
	d = 0
	r = 1
	J = l2 + 8
u:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	if 0 <= d {
		goto v
	}
	c = b + 102
	if uint32(d) <= 999999 {
		goto w
	}
	if uint32(d) <= 99999999 {
		goto x
	}
	x = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto y
	}
	k = 1
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(k)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bF)
	at = d - x*100000000
	au = 1000000
	av = base.I32_div_u_s(at, au)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(av<<(uint(k)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bG)
	aw = at - av*au
	ax = 10000
	ay = base.I32_div_u_s(aw, ax)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<(uint(k)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bH)
	az = aw - ay*ax
	aA = 65535
	aB = 100
	aC = base.I32_div_u_s(az&aA, aB)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(k)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(bI)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32((az-aC*aB)&aA<<(uint(k)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(bJ)
	f = b + 112
a:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	m.StepsLeft = e - 1
	aD = Fn6707(m, l0, c, f-c, b+88)
	a = m.M
	e = m.StepsLeft
	if aD == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
A:
	aE = J + 8
	m.StepsLeft = e - 1
	bK = Fn6838(m, l0, I, b+16, aE, 1)
	a = m.M
	e = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	if bK != 0 {
		goto B
	}
	l = i
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	y = l
	goto e
g:
	if A&256 == 0 {
		goto b
	}
	goto c
j:
	A = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if A&96 != 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if aX != 483 {
		goto g
	}
	if A&256 == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aY == aZ {
		goto b
	}
	goto c
k:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+24))))
	if a0&1 == 0 {
		goto b
	}
	goto c
l:
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+136))
	m.StepsLeft = e - 1
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, E, h)
	a = m.M
	e = m.StepsLeft
	if a4 == 0 {
		goto b
	}
	goto c
r:
	aJ = base.I64_reinterpret_f64(base.F64_convert_i32_u(l1))
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25358400
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	l = i
	goto d
z:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	l = i
	goto d
f:
	m.StepsLeft = e - 1
	bN = Fn1146(m, l0, I, aI)
	a = m.M
	e = m.StepsLeft
	if bN == 0 {
		l = i
		goto d
	}
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bW | -498216206336
	l = 1
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	goto A
w:
	if uint32(d) <= 9999 {
		goto C
	}
	t = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto D
	}
	u = 1
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(t<<(uint(u)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bp)
	R = d - t*10000
	S = 65535
	T = 100
	U = base.I32_div_u_s(R&S, T)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(u)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bq)
	br = int32(*(*uint16)(unsafe.Add(a, uint32((R-U*T)&S<<(uint(u)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(br)
	f = b + 108
	goto a
C:
	if uint32(d) <= 99 {
		goto E
	}
	K = d & 65535
	s = base.I32_div_u_s(K, int32(100))
	if uint32(d) <= 999 {
		goto F
	}
	L = 1
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(s<<(uint(L)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bk)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32((d-s*100)&65535<<(uint(L)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bl)
	f = b + 106
	goto a
E:
	if !(uint32(d) <= 9) {
		bg = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[8]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bg)
		f = b + 104
		goto a
	}
	bf = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bf)
	f = b + 103
	goto a
F:
	bh = s | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bh)
	bi = base.I32_rem_u_s(K, int32(100))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bj)
	f = b + 105
	goto a
D:
	bm = t | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bm)
	N = base.I32_rem_u_s(d, int32(10000))
	O = 100
	P = base.I32_div_u_s(N, O)
	Q = 1
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(Q)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bn)
	bo = int32(*(*uint16)(unsafe.Add(a, uint32((N-P*O)&65535<<(uint(Q)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(bo)
	f = b + 107
	goto a
x:
	v = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		o = 1
		bw = int32(*(*uint16)(unsafe.Add(a, uint32(v<<(uint(o)%32))+uint32(_consts[8]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bw)
		ac = d - v*1000000
		ad = 10000
		ae = base.I32_div_u_s(ac, ad)
		bx = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<(uint(o)%32))+uint32(_consts[8]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bx)
		af = ac - ae*ad
		ag = 65535
		ah = 100
		ai = base.I32_div_u_s(af&ag, ah)
		by = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<(uint(o)%32))+uint32(_consts[8]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(by)
		bz = int32(*(*uint16)(unsafe.Add(a, uint32((af-ai*ah)&ag<<(uint(o)%32))+uint32(_consts[8]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(bz)
		f = b + 110
		goto a
	}
	bs = v + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bs)
	V = base.I32_rem_u_s(d, int32(1000000))
	W = 10000
	X = base.I32_div_u_s(V, W)
	w = 1
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(w)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bt)
	Y = V - X*W
	Z = 65535
	aa = 100
	ab = base.I32_div_u_s(Y&Z, aa)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<(uint(w)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(bu)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32((Y-ab*aa)&Z<<(uint(w)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(bv)
	f = b + 109
	goto a
y:
	bA = x | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bA)
	aj = base.I32_rem_u_s(d, int32(100000000))
	ak = 1000000
	al = base.I32_div_u_s(aj, ak)
	p = 1
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(p)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bB)
	am = aj - al*ak
	an = 10000
	ao = base.I32_div_u_s(am, an)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<(uint(p)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(bC)
	ap = am - ao*an
	aq = 65535
	ar = 100
	as = base.I32_div_u_s(ap&aq, ar)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(p)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(bD)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32((ap-as*ar)&aq<<(uint(p)%32))+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(bE)
	f = b + 111
	goto a
B:
	aF = d + 1
	if l1 == aF {
		goto f
	}
	d = aF
	r = r + 2
	J = aE
	goto u
m:
	y = 0
	goto e
n:
	bS = 8
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)+8))))
	bU = bT - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z)+8)), uint32(bU))
	goto o
}
func Fn1771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var S, h, y, k, q, T, z, r, s float64
	var i, j, U, V, W, A, X, B, c, Y, t, Z, e, C, D, aa int32
	var aA, l, ab, ac, E, F, u, G, ad, ae, af, ag, f, ah, ai, H int32
	var aj, aB, n, ak, al, I, d, v, w, am, an, ao, ap, aq, aC, o int32
	var ar, as, J, K, at, L, au, N, O, g, av, aD, p, aw, ax, P int32
	var Q, ay, R, az, x int32
	S = float64(0)
	if uint32(l1) <= uint32(l0) {
		goto i
	}
	i = l0
	h = S
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	U = j - 48
	V = 65535
	W = U & V
	if base.B2i32(uint32(W) < 10)|base.B2i32(uint32((j&-33-65)&V) < 26) == 0 {
		goto k
	}
	if uint32(W) <= 9 {
		A = U
		goto d
	}
	if uint32((j-65)&65535) <= 25 {
		goto l
	}
	A = j - 87
d:
	X = A & 255
	if l2 <= X {
		c = i
		k = h
		goto c
	}
	y = base.F64_add(base.F64_mul(h, base.F64_convert_i32_u(l2)), base.F64_convert_i32_u(X))
m:
	B = i + 2
	if uint32(B) < uint32(l1) {
		i = B
		h = y
		goto j
	}
	c = B
	k = y
c:
	*(*int32)(unsafe.Add(b, uint32(l4))) = c
	*(*float64)(unsafe.Add(b, uint32(l5))) = k
	if base.F64_lt(k, float64(9.007199254740992e+15)) != 0 {
		x = 1
		goto a
	}
	if l2 == 10 {
		x = 0
		goto a
	}
	Y = 1
	if l2&(l2-Y) != 0 {
		x = Y
		goto a
	}
	t = l2 >> 1
	Z = 0
	e = l0
	C = Z
	D = Z
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != 0 {
		goto o
	}
	if e == c {
		goto p
	}
	aa = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if aa != 95 {
		goto q
	}
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
	l = aA
	ab = e + 4
r:
	ac = l - 48
	if uint32(ac&65535) <= 9 {
		E = ac
		goto e
	}
	if uint32((l-65)&65535) <= 25 {
		goto s
	}
	E = l - 87
e:
	F = ab
	u = E & 255
	G = t
t:
	ad = G >> 1
	if G&u == 0 {
		e = F
		C = u
		D = ad
		goto n
	}
	ae = F
	af = u
	ag = ad
u:
	f = ae
	ah = af
	ai = 53
	H = ag
	q = float64(1)
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H != 0 {
		goto w
	}
	if f == c {
		s = q
		goto b
	}
	aj = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if aj != 95 {
		goto x
	}
	aB = int32(*(*uint16)(unsafe.Add(b, uint32(f)+2)))
	n = aB
	ak = f + 4
y:
	al = n - 48
	if uint32(al&65535) <= 9 {
		I = al
		goto f
	}
	if uint32((n-65)&65535) <= 25 {
		goto z
	}
	I = n - 87
f:
	d = ak
	v = I & 255
	w = t
A:
	am = w >> 1
	an = w & v
	if an != 0 {
		goto B
	}
	T = float64(0)
C:
	z = base.F64_add(base.F64_add(q, q), T)
	ao = 1
	ap = ai - ao
	if uint32(ao) < uint32(ap) {
		f = d
		ah = v
		ai = ap
		H = am
		q = z
		goto v
	}
	if 1 < uint32(w) {
		goto D
	}
	if d == c {
		s = z
		goto b
	}
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if aq != 95 {
		goto E
	}
	aC = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	o = aC
	ar = d + 4
F:
	as = o - 48
	if uint32(as&65535) <= 9 {
		J = as
		goto g
	}
	if uint32((o-65)&65535) <= 25 {
		goto G
	}
	J = o - 87
g:
	K = J & 255
	at = ar
	L = t
H:
	au = K
	N = 0
	O = L
	g = at
	r = float64(2)
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 2 <= uint32(O) {
		goto J
	}
	if g == c {
		goto K
	}
	av = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if av != 95 {
		goto L
	}
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(g)+2)))
	p = aD
	aw = g + 4
M:
	ax = p - 48
	if uint32(ax&65535) <= 9 {
		P = ax
		goto h
	}
	if uint32((p-65)&65535) <= 25 {
		goto N
	}
	P = p - 87
h:
	Q = P & 255
	ay = aw
	R = t
O:
	au = Q
	N = N | base.B2i32(Q&R != 0)
	O = R
	g = ay
	r = base.F64_add(r, r)
	goto I
a:
	m.StepsLeft = a
	return x
b:
	*(*float64)(unsafe.Add(b, uint32(l5))) = s
	x = 1
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(l4))) = l0
	s = S
	goto b
k:
	if l3 == 0 {
		c = i
		k = h
		goto c
	}
	if j == 95 {
		y = h
		goto m
	}
	c = i
	k = h
	goto c
l:
	A = j - 55
	goto d
o:
	F = e
	u = C
	G = D
	goto t
p:
	ae = c
	af = C
	ag = 0
	goto u
q:
	l = aa
	ab = e + 2
	goto r
s:
	E = l - 55
	goto e
w:
	d = f
	v = ah
	w = H
	goto A
x:
	n = aj
	ak = f + 2
	goto y
z:
	I = n - 55
	goto f
B:
	T = float64(1)
	goto C
D:
	K = v
	at = d
	L = am
	goto H
E:
	o = aq
	ar = d + 2
	goto F
G:
	J = o - 55
	goto g
K:
	az = 0
	s = base.F64_mul(r, base.F64_add(z, base.F64_convert_i32_u((base.B2i32(an != az)|N)&base.B2i32(K&L != az))))
	goto b
J:
	Q = au
	ay = g
	R = O >> 1
	goto O
L:
	p = av
	aw = g + 2
	goto M
N:
	P = p - 55
	goto h
}
func Fn1775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var T, h, y, k, q, U, z, r, s float64
	var i, j, A, B, az, C, V, W, c, X, t, Y, e, D, E, Z int32
	var aA, l, aa, ab, F, G, u, H, ac, ad, ae, af, f, ag, ah, I int32
	var ai, aB, n, aj, ak, J, d, v, w, al, am, an, ao, ap, aC, o int32
	var aq, ar, K, L, as, N, at, O, P, g, au, aD, p, av, aw, Q int32
	var R, ax, S, ay, x int32
	T = float64(0)
	if uint32(l1) <= uint32(l0) {
		goto i
	}
	i = l0
	h = T
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	A = j - 48
	B = 255
	az = base.B2i32(uint32(A&B) < 10)
	if az|base.B2i32(uint32((j&-33-65)&B) < 26) == 0 {
		goto k
	}
	if uint32(A&B) < 10 {
		C = A
		goto d
	}
	if uint32((j-65)&255) <= 25 {
		goto l
	}
	C = j - 87
d:
	V = C & 255
	if l2 <= V {
		c = i
		k = h
		goto c
	}
	y = base.F64_add(base.F64_mul(h, base.F64_convert_i32_u(l2)), base.F64_convert_i32_u(V))
m:
	W = i + 1
	if W != l1 {
		i = W
		h = y
		goto j
	}
	c = l1
	k = y
c:
	*(*int32)(unsafe.Add(b, uint32(l4))) = c
	*(*float64)(unsafe.Add(b, uint32(l5))) = k
	if base.F64_lt(k, float64(9.007199254740992e+15)) != 0 {
		x = 1
		goto a
	}
	if l2 == 10 {
		x = 0
		goto a
	}
	X = 1
	if l2&(l2-X) != 0 {
		x = X
		goto a
	}
	t = l2 >> 1
	Y = 0
	e = l0
	D = Y
	E = Y
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E != 0 {
		goto o
	}
	if e == c {
		goto p
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if Z != 95 {
		goto q
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	l = aA
	aa = e + 2
r:
	ab = l - 48
	if uint32(ab&255) < 10 {
		F = ab
		goto e
	}
	if uint32((l-65)&255) <= 25 {
		goto s
	}
	F = l - 87
e:
	G = aa
	u = F & 255
	H = t
t:
	ac = H >> 1
	if H&u == 0 {
		e = G
		D = u
		E = ac
		goto n
	}
	ad = G
	ae = u
	af = ac
u:
	f = ad
	ag = ae
	ah = 53
	I = af
	q = float64(1)
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I != 0 {
		goto w
	}
	if f == c {
		s = q
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ai != 95 {
		goto x
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	n = aB
	aj = f + 2
y:
	ak = n - 48
	if uint32(ak&255) < 10 {
		J = ak
		goto f
	}
	if uint32((n-65)&255) <= 25 {
		goto z
	}
	J = n - 87
f:
	d = aj
	v = J & 255
	w = t
A:
	al = w >> 1
	am = w & v
	if am != 0 {
		goto B
	}
	U = float64(0)
C:
	z = base.F64_add(base.F64_add(q, q), U)
	an = 1
	ao = ah - an
	if uint32(an) < uint32(ao) {
		f = d
		ag = v
		ah = ao
		I = al
		q = z
		goto v
	}
	if 1 < uint32(w) {
		goto D
	}
	if d == c {
		s = z
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ap != 95 {
		goto E
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	o = aC
	aq = d + 2
F:
	ar = o - 48
	if uint32(ar&255) < 10 {
		K = ar
		goto g
	}
	if uint32((o-65)&255) <= 25 {
		goto G
	}
	K = o - 87
g:
	L = K & 255
	as = aq
	N = t
H:
	at = L
	O = 0
	P = N
	g = as
	r = float64(2)
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 2 <= uint32(P) {
		goto J
	}
	if g == c {
		goto K
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if au != 95 {
		goto L
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	p = aD
	av = g + 2
M:
	aw = p - 48
	if uint32(aw&255) < 10 {
		Q = aw
		goto h
	}
	if uint32((p-65)&255) <= 25 {
		goto N
	}
	Q = p - 87
h:
	R = Q & 255
	ax = av
	S = t
O:
	at = R
	O = O | base.B2i32(R&S != 0)
	P = S
	g = ax
	r = base.F64_add(r, r)
	goto I
a:
	m.StepsLeft = a
	return x
b:
	*(*float64)(unsafe.Add(b, uint32(l5))) = s
	x = 1
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(l4))) = l0
	s = T
	goto b
k:
	if l3 == 0 {
		c = i
		k = h
		goto c
	}
	if j == 95 {
		y = h
		goto m
	}
	c = i
	k = h
	goto c
l:
	C = j - 55
	goto d
o:
	G = e
	u = D
	H = E
	goto t
p:
	ad = c
	ae = D
	af = 0
	goto u
q:
	l = Z
	aa = e + 1
	goto r
s:
	F = l - 55
	goto e
w:
	d = f
	v = ag
	w = I
	goto A
x:
	n = ai
	aj = f + 1
	goto y
z:
	J = n - 55
	goto f
B:
	U = float64(1)
	goto C
D:
	L = v
	as = d
	N = al
	goto H
E:
	o = ap
	aq = d + 1
	goto F
G:
	K = o - 55
	goto g
K:
	ay = 0
	s = base.F64_mul(r, base.F64_add(z, base.F64_convert_i32_u((base.B2i32(am != ay)|O)&base.B2i32(L&N != ay))))
	goto b
J:
	R = at
	ax = g
	S = P >> 1
	goto O
L:
	p = au
	av = g + 1
	goto M
N:
	Q = p - 55
	goto h
}
func Fn2116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, b, g, f, A, B, ai, C, aj, ak, al, D, am, an, p, i int32
	var ao, d, ap, E, e, q, aq, ar, as, at, au, av, r, s, F, t int32
	var aw, G, ax, ay, H, az, j, aA, aB, aC, I, aD, aE, l, aF, n int32
	var o, J, aG, aH, aI, K, aJ, L, aK, aL, aM, N, O, aN, aO, aP int32
	var aQ, aR, aS, u, aT, P, Q, aU, aV, aW, aX, aY, aZ, R, k, a0 int32
	var a1, v, a2, a3, a4, a5, w, a6, a7, S, T, a8, a9, ba, U, V int32
	var W, bb, bc, bd, h, be, bf, bg, bh, X int32
	var Y, bi, bj, Z, aa, bk, bl, ab, x, ac, ad, y, bm, bn, z, ae int64
	var af, ag, bo int64
	ah = m.G0
	b = ah - 112
	m.G0 = b
	if l1 != 0 {
		goto j
	}
	g = 8637704
k:
	f = l2 + 8
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Y&-4294967296 != -498216206336 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Y))))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if ai != 25380976 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aj = *(*int32)(unsafe.Add(a, uint32(C+1080)))
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C)+72))
	al = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	D = *(*int32)(unsafe.Add(a, uint32(al)+516))
	if D == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if am != D {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if an&15 != 0 {
		goto a
	}
	p = 8637704
	i = 0
	ao = m.G0
	d = ao - 32
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25378180
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	e = d + 20
	q = d + 16
	if l3 != 0 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if aq&64 != 0 {
		goto f
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if ar&2 == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+832)))
	if at&1 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	av = *(*int32)(unsafe.Add(a, uint32(au)+548))
	if av == 0 {
		goto m
	}
f:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = c - 1
	s = Fn1949(m, l0, r)
	a = m.M
	c = m.StepsLeft
	if s == r {
		j = i
		goto e
	}
	F = 16
	t = s + F
	bi = *(*int64)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	G = aw + F
	bj = *(*int64)(unsafe.Add(a, uint32(G)))
	Z = bi&4294967231 | bj&64
	aa = -541165879296
	*(*int64)(unsafe.Add(a, uint32(t))) = Z | aa
	bk = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(t))) = bk&128 | Z&4294967167 | aa
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	m.StepsLeft = c - 1
	ax = Fn1969(m, l0, q, p, g, e)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		j = i
		goto e
	}
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(d)+20)))
	ab = bl | -498216206336
n:
	*(*int64)(unsafe.Add(a, uint32(l2))) = ab
	j = 1
e:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	m.G0 = d + 32
	X = j
o:
	m.G0 = b + 112
	m.StepsLeft = c
	return X
j:
	g = l2 + 16
	goto k
a:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 52
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	x = *(*int64)(unsafe.Add(a, uint32(f)))
	ac = x & -4294967296
	if ac == -498216206336 {
		goto p
	}
	if x&-17179869184 == -532575944704 {
		goto q
	}
	m.StepsLeft = c - 1
	aE = Fn6871(m, l0, f)
	a = m.M
	c = m.StepsLeft
	l = aE
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	n = 0
	if l == n {
		h = n
		goto b
	}
	o = b + 40
	J = b + 28
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[9])))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+1772))
	K = 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0 + K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	L = b + 56
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if N != 0 {
		goto s
	}
t:
	m.StepsLeft = c - 1
	aN = Fn6978(m, l0, J, f, L, o)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aN != 0 {
		goto h
	}
	h = n
b:
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	X = h
	goto o
i:
	ab = -523986010112
	goto n
l:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = c - 1
	az = Fn1969(m, l0, q, p, g, e)
	a = m.M
	c = m.StepsLeft
	if az == H {
		j = i
		goto e
	}
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = c - 1
	ay = Fn1969(m, l0, q, p, g, e)
	a = m.M
	c = m.StepsLeft
	if ay != 0 {
		goto i
	}
	j = i
	goto e
p:
	l = base.I32_wrap_i64(x)
	goto r
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if ac == -532575944704 {
		goto u
	}
	I = 8529440
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 12
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	h = 0
	goto b
u:
	I = 8480040
	goto v
h:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if ad&-4294967296 != -498216206336 {
		goto c
	}
	u = base.I32_wrap_i64(ad)
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(aT)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if base.B2i32(Q != 25515568)&base.B2i32(Q != 25515592) != 0 {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	if aU&96 != 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u+24)))
	if aV != 1012 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aW != aX {
		goto c
	}
	m.StepsLeft = c - 1
	aY = Fn1957(m, l0, f, 8637704, g, l2, l3)
	a = m.M
	c = m.StepsLeft
	h = aY
	goto b
w:
	m.StepsLeft = c - 1
	aQ = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, J, f, L, o)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aQ == 0 {
		h = n
		goto b
	}
	goto h
s:
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O != 0 {
		goto w
	}
	goto t
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 68
	y = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25358400
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 96
	bm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	k = b + 48
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	bn = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(a0-16))) = bn
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(a1-8))) = z
	if z&-4294967296 != -498216206336 {
		goto g
	}
	v = base.I32_wrap_i64(z)
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+6)))
	if a5&2 == 0 {
		goto g
	}
	ae = *(*int64)(unsafe.Add(a, uint32(o)))
	if ae&-4294967296 != -498216206336 {
		goto d
	}
	w = base.I32_wrap_i64(ae)
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	S = *(*int32)(unsafe.Add(a, uint32(a7)))
	if base.B2i32(S != 25515568)&base.B2i32(S != 25515592) != 0 {
		goto d
	}
	af = *(*int64)(unsafe.Add(a, uint32(w+16)))
	if af&96 != 0 {
		goto d
	}
	T = base.I32_wrap_i64(af)
	if T&128|base.B2i32(T&7 == 6) != 0 {
		goto d
	}
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(w+32))))
	if ag == 0 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ag))+8)))
	if a8&14 == 0 {
		goto g
	}
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(v+56)))
	U = *(*int32)(unsafe.Add(a, uint32(ba)+840))
	if U != 0 {
		goto x
	}
	V = v
y:
	*(*int64)(unsafe.Add(a, uint32(a9-8))) = base.I64_extend_i32_u(V) | -498216206336
g:
	m.StepsLeft = c - 1
	W = Fn5155(m, l0, k, 0, R)
	a = m.M
	c = m.StepsLeft
	if W != 0 {
		goto z
	}
A:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	h = W
	goto b
x:
	V = U
	goto y
z:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	bo = *(*int64)(unsafe.Add(a, uint32(bb-16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bo
	goto A
}
func Fn2153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, c, f, aI, aJ, aK, ab, aL, aM, aN, o, aO, aP, aQ, aR, aS int32
	var z, aT, aU, aV, aW, aX, aY, ac, p, J, aZ, a0, K, a1, L, a2 int32
	var ad, a3, a4, a5, a6, a7, N, ae, af, a8, a9, ba, bb, bc, A, B int32
	var bd, g, be, bf, C, q, bg, bh, O, bi, bj, ag, bk, ah, D, P int32
	var bl, bm, ai, bn, bo, bp, aj, ak, bq, br, d, bs, bt, bu, bv, bw int32
	var bx, by, bz, al, bA, am, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, e, n, an, bN, E, Q, F, ao, ap, R, aq, ar, bO, as int32
	var at, bP, r, s, bQ, bR, bS, au, av, bT, j, G, aw, bU, bV, S int32
	var bW, T, U, t, bX, V, u, bY, W, ax, bZ, ay, az, b0, b1, aA int32
	var b2, b3, b4, h, b5, v, w, b6, b7, X, b8, b9, ca int32
	var H, Y, aB, cb, cc, aC, Z, cd, i, k, aD, x, aE int64
	var ce, l, aF, y, aa, aG, I float64
	_, _, _ = aM, aP, b8
	aH = m.G0
	c = aH - 48
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	if f != 0 {
		goto p
	}
q:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = H & -4294967296
	if Y != -498216206336 {
		goto r
	}
	z = base.I32_wrap_i64(H)
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV != 25380952 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[10])))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	ac = aY | 4
	p = z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if aZ&16 == 0 {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if a0&8 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	a1 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if L == 0 {
		N = K
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if a2 == 0 {
		N = K
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ad == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	a5 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, a4, ac, p)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	N = a7
i:
	ae = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if ae != 0 {
		p = ae
		goto s
	}
t:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[9])))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	A = c + 24
	B = 0
	bd = m.G0
	g = bd - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(B)
	m.StepsLeft = b - 1
	be = Fn6859(m, l0, z, bc, g+12, g)
	a = m.M
	b = m.StepsLeft
	if be == B {
		D = B
		goto g
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bf == 0 {
		goto u
	}
	aB = *(*int64)(unsafe.Add(a, uint32(g)))
	C = base.I32_wrap_i64(aB)
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch base.I32_wrap_i64(int64(uint64(aB)>>32))&255 - 3 {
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
	O = int32(uint32(C) >> 8)
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ag = int32(uint32(bj)>>6) & 31
	if uint32(O) < uint32(ag) {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ah = bk + (O-ag)<<3
y:
	cc = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(A))) = cc
j:
	D = 1
g:
	m.G0 = g + 16
	if D == 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aC&-4294967296 != -498216206336 {
		goto a
	}
	P = base.I32_wrap_i64(aC)
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ai = *(*int32)(unsafe.Add(a, uint32(bm)))
	if base.B2i32(ai != 25515568)&base.B2i32(ai != 25515592) != 0 {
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
	bp = *(*int32)(unsafe.Add(a, uint32(z+16)))
	n = bp
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	an = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + an
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + an
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	E = 0
	if n == E {
		w = E
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if l1 != 0 {
		goto z
	}
	F = 8637704
A:
	aD = *(*int64)(unsafe.Add(a, uint32(F)))
	if aD&-4294967296 == -541165879296 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	R = c + 40
	x = *(*int64)(unsafe.Add(a, uint32(F)))
	aE = x & -4294967296
	if aE == -541165879296 {
		goto C
	}
	if uint64(x) < 18446743528248705024 {
		goto D
	}
	if aE != -489626271744 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(x))))
	if aq&2048 == 0 {
		goto l
	}
	y = base.F64_convert_i32_u(int32(uint32(aq) >> 16))
e:
	*(*float64)(unsafe.Add(a, uint32(R))) = y
	as = 1
E:
	if as == 0 {
		w = E
		goto d
	}
	aa = *(*float64)(unsafe.Add(a, uint32(c)+40))
	aG = base.F64_convert_i32_u(Q)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto F
	}
	I = aa
G:
	at = 0
	if base.B2i32(base.F64_ge(I, float64(0)) == at)|base.B2i32(base.F64_lt(I, aG) == at) != 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r = base.I32_trunc_sat_f64_u(I)
	s = bP
H:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[11])))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bS&16 != 0 {
		j = s
		G = r
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)+8))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if uint32(r) < uint32(av) {
		goto I
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = bT
	G = r - av
n:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if aw&16 == 0 {
		goto J
	}
	S = aw
K:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if S&64 != 0 {
		goto L
	}
	T = bW
M:
	if S&1024 == 0 {
		goto N
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T+G))))
	aA = b1
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(bR+aA<<2)+uint32(_consts[12])))
	v = b2
h:
	if v == 0 {
		w = E
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(v) | -489626271744
P:
	w = 1
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if X != 0 {
		goto Q
	}
R:
	m.G0 = c + 48
	m.StepsLeft = b
	return w
p:
	aI = 8506935
	aJ = 8430644
	aK = c + 36
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aL) <= uint32(ab) {
		goto S
	}
T:
	aM = 4
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	o = aN + ab*40
	aO = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o))), uint32(aI))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+4)), uint32(aJ))
	aP = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+8)), uint32(aK))
	aQ = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+32)), uint32(aQ))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+24)), uint32(aO))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	aS = aR + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(aS))
	goto q
S:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto T
a:
	br = m.G0
	d = br - 16
	m.G0 = d
	Z = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if Z&-4294967296 == -498216206336 {
		goto U
	}
	i = Z
V:
	k = i & -4294967296
	if k != -541165879296 {
		goto W
	}
	m.StepsLeft = b - 1
	bw = Fn1778(m, l0, base.I32_wrap_i64(i), 0)
	a = m.M
	b = m.StepsLeft
	e = bw
b:
	m.G0 = d + 16
	n = e
	goto k
X:
	if H&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8430644
	*(*int32)(unsafe.Add(a, uint32(c))) = 8494651
	if Y == -532575944704 {
		goto Y
	}
	aj = 8529440
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	ak = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + ak
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bq
	w = 0
	goto d
r:
	if Y != -489626271744 {
		goto X
	}
	n = base.I32_wrap_i64(H)
	goto k
aa:
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(af)
	m.StepsLeft = b - 1
	a8 = Fn6859(m, l0, p, ac, c+40, c+24)
	a = m.M
	b = m.StepsLeft
	if a8 == af {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if a9 != 0 {
		goto a
	}
	goto t
c:
	goto aa
u:
	*(*int64)(unsafe.Add(a, uint32(A))) = -523986010112
	goto j
w:
	m.StepsLeft = b - 1
	bh = Fn6155(m, q, C, A)
	a = m.M
	b = m.StepsLeft
	D = bh
	goto g
v:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cb = *(*int64)(unsafe.Add(a, uint32(bg+C<<3)))
	*(*int64)(unsafe.Add(a, uint32(A))) = cb
	goto j
x:
	ah = q + O<<3 + 16
	goto y
Y:
	aj = 8480040
	goto Z
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[9])))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+1300))
	e = bM
	goto b
ac:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	e = 0
	goto b
U:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bs
	m.StepsLeft = b - 1
	bt = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto ac
	}
	cd = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	i = cd
	goto V
ad:
	if uint64(i) <= 18446743528248705023 {
		goto ae
	}
	if k <= -493921239041 {
		goto af
	}
	if k != -493921239040 {
		goto ag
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
W:
	if k != -489626271744 {
		goto ad
	}
	e = base.I32_wrap_i64(i)
	goto b
ae:
	m.StepsLeft = b - 1
	bx = Fn1790(m, l0, base.F64_reinterpret_i64(i), 10)
	a = m.M
	b = m.StepsLeft
	e = bx
	goto b
o:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[9])))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+2112))
	e = bH
	goto b
af:
	if k == -532575944704 {
		goto ab
	}
	if k != -515396075520 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[9])))
	if base.I32_wrap_i64(i) != 0 {
		goto ah
	}
	al = 544
ai:
	bA = *(*int32)(unsafe.Add(a, uint32(bz+al)))
	e = bA
	goto b
ah:
	al = 1876
	goto ai
ag:
	if k != -485331304448 {
		goto o
	}
	am = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, am)
	a = m.M
	b = m.StepsLeft
	e = am
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	goto P
z:
	F = l2 + 16
	goto A
B:
	ao = base.I32_wrap_i64(aD)
	ap = ao>>31&Q + ao
	if uint32(ap) < uint32(Q) {
		r = ap
		s = n
		goto H
	}
	goto m
C:
	y = base.F64_convert_i32_s(base.I32_wrap_i64(x))
	goto e
D:
	l = base.F64_reinterpret_i64(x)
aj:
	if base.F64_eq(l, float64(0)) != 0 {
		y = float64(0)
		goto e
	}
	if base.F64_eq(l, l) != 0 {
		goto ak
	}
	aF = float64(0)
al:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(l)&9223372036854775807) {
		y = aF
		goto e
	}
	y = base.F64_add(base.F64_trunc(l), float64(0))
	goto e
l:
	ar = 0
	m.StepsLeft = b - 1
	bO = Fn1672(m, l0, F, R)
	a = m.M
	b = m.StepsLeft
	if bO == ar {
		as = ar
		goto E
	}
	ce = *(*float64)(unsafe.Add(a, uint32(R)))
	l = ce
	goto aj
ak:
	aF = l
	goto al
F:
	I = base.F64_add(aa, aG)
	goto G
I:
	j = au
	G = r
	goto n
J:
	m.StepsLeft = b - 1
	bU = Fn5955(m, j, l0)
	a = m.M
	b = m.StepsLeft
	if bU != 0 {
		bV = *(*int32)(unsafe.Add(a, uint32(j)))
		S = bV
		goto K
	}
	v = 0
	goto h
L:
	T = j + 8
	goto M
f:
	if h == 0 {
		goto am
	}
	b5 = 80
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(b5))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	v = h
	goto h
an:
	m.StepsLeft = b - 1
	b4 = Fn3396(m, l0, 44)
	a = m.M
	b = m.StepsLeft
	h = b4
	goto f
ao:
	m.StepsLeft = b - 1
	b3 = Fn3395(m, l0, 2, 44, 16, V)
	a = m.M
	b = m.StepsLeft
	h = b3
	goto f
N:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T+G<<1))))
	if uint32(U) < 256 {
		aA = U
		goto O
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1312)))
	if bX == 0 {
		goto an
	}
	V = t + 1448
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = W + 24
	if uint32(bY) < uint32(ax) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	*(*int32)(unsafe.Add(a, uint32(W))) = V | 2
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+1464))
	ay = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(t)+1464)) = ay
	az = W + 8
	if ay != 200 {
		h = az
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1456)) = b0
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = V
	h = az
	goto f
am:
	v = 0
	goto h
Q:
	b8 = 8
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	ca = b9 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(X)+8)), uint32(ca))
	goto R
}
func Fn2780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, V, b, o, e, p, q, W, r, s, X, t, Y, Z, u, aa int32
	var f, v, w, x, ab, ac, y, z, ad, A, ae, B, h, C, D, E int32
	var F, G, af, H, I, i, ag, J, K, ah, j, ai, L, N, aj, ak int32
	var O, al, am, P, an, k, ao, ap, aq, ar, as, at, au, av, aw, Q int32
	var R, ax, S, T, ay, U, az, l, aA, aB, n, aC, aD, d int32
	var aE, aF int64
	g = 0
	V = m.G0
	b = V - 48
	m.G0 = b
	m.StepsLeft = c - 1
	o = Fn2781(m, l0, l1, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	if o == g {
		d = g
		goto a
	}
	e = l0 + 936
	p = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if p != 0 {
		goto h
	}
	s = b + 16
	m.StepsLeft = c - 1
	X = Fn3341(m, e, s, 1)
	a = m.M
	c = m.StepsLeft
	if X == 0 {
		d = g
		goto a
	}
	t = s
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Y != 3 {
		goto j
	}
	f = l0 + 624
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l3 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if v != 0 {
		goto l
	}
	m.StepsLeft = c - 1
	ab = Fn3341(m, e, b+47, 1)
	a = m.M
	c = m.StepsLeft
	if ab == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	y = 1
	z = ac + y
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = z
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	A = (ad - y) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = A
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	B = ae
	h = z
	C = A
m:
	if B&255 != 16 {
		goto d
	}
	if h != 0 {
		goto n
	}
	G = b + 16
	m.StepsLeft = c - 1
	af = Fn3341(m, e, G, 1)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if af == 0 {
		j = H
		goto f
	}
	I = G
	i = H
o:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ag == 16 {
		j = i
		goto f
	}
	J = 1
	K = i + J
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = K
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ah - J) & 3
	j = K
f:
	if j != 0 {
		goto p
	}
	N = 0
	m.StepsLeft = c - 1
	aj = Fn3341(m, e, b+47, N)
	a = m.M
	c = m.StepsLeft
	if aj == N {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ak + O
	al = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (al - O) & 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	P = am
q:
	if P&255 == 109 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b))) = 8475303
	m.StepsLeft = c - 1
	Fn11114(m, l0, 296, b, 1)
	a = m.M
	c = m.StepsLeft
e:
	d = 0
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return d
h:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = p - q
	W = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	r = (W + q) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = r
	t = l0 + r<<5 + 624
	goto i
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Z + u
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aa - u) & 3
	d = o
	goto a
b:
	d = 0
	goto a
r:
	n = 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aC + n
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aD - n) & 3
	d = n
	goto a
s:
	l = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aA + l
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aB - l) & 3
	d = l
	goto a
d:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	m.StepsLeft = c - 1
	ao = Fn2781(m, l0, l1, l2, l3, b+16)
	a = m.M
	c = m.StepsLeft
	if ao == k {
		goto b
	}
	if l4 == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if at != 1 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if au == 1 {
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l4)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if av != 1 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aw == 1 {
		goto c
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 1
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Q != 0 {
		goto u
	}
	T = b + 47
	m.StepsLeft = c - 1
	ay = Fn3341(m, e, T, 1)
	a = m.M
	c = m.StepsLeft
	if ay == 0 {
		goto b
	}
	U = T
v:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if az == 3 {
		goto k
	}
	goto s
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f+(w+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	B = x
	h = v
	C = w
	goto m
n:
	D = 1
	E = h - D
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = E
	F = (C + D) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = F
	I = f + F<<5
	i = E
	goto o
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f+(ai+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(L)
	P = L
	goto q
t:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap != 1 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn2623(m, aq, ar, as, 0)
	a = m.M
	c = m.StepsLeft
	goto b
u:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Q - R
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	S = (ax + R) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = S
	U = f + S<<5
	goto v
}
func Fn2808(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, b, n, u, v, w, x, Y, Z, y, z, aa, A, ab, o, B int32
	var C, D, E, F, ac, G, ad, ae, H, af, ag, I, ah, ai, aj, ak int32
	var J, p, al, am, K, an, ao, L, q, ap, N, r, aq, ar, d, O int32
	var P, Q, e, R, as, at, au, s, av, t, aw, ax, ay, az, aA, g int32
	var aB, aC, aD, aE, aF, h, aG, S, i, aH, aI, T, aJ, aK, U, j int32
	var V, k, aL, aM, aN, W, l, aO, aP, aQ, aR, aS, aT, aU, aV, f int32
	X = m.G0
	b = X - 96
	m.G0 = b
	n = l0 + 936
	u = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if u != 0 {
		goto g
	}
	x = 0
	m.StepsLeft = c - 1
	Y = Fn3341(m, n, b+95, 1)
	a = m.M
	c = m.StepsLeft
	if Y == x {
		f = x
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	y = 1
	z = Z + y
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	A = (aa - y) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = A
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	o = z
	B = A
	C = ab
h:
	if C == 29 {
		goto i
	}
	m.StepsLeft = c - 1
	aV = Fn2793(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	f = aV
a:
	m.G0 = b + 96
	m.StepsLeft = c
	return f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(v+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(w)
	o = u
	B = v
	C = w
	goto h
i:
	if o != 0 {
		goto j
	}
	F = b + 48
	m.StepsLeft = c - 1
	ac = Fn3341(m, n, F, 1)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		goto c
	}
	G = F
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ad == 29 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ae + H
	af = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (af - H) & 3
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if ah&1 == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440814
	m.StepsLeft = c - 1
	Fn11114(m, l0, 220, b, 1)
	a = m.M
	c = m.StepsLeft
	f = 0
	goto a
j:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o - D
	E = (B + D) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = E
	G = l0 + E<<5 + 624
	goto k
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aj != 0 {
		goto o
	}
	p = 0
	m.StepsLeft = c - 1
	al = Fn3341(m, n, b+94, p)
	a = m.M
	c = m.StepsLeft
	if al == p {
		f = p
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = am + K
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (an - K) & 3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	L = ao
p:
	if L&255 == 101 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q + 16
	ap = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(N)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = b + 48
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(ar)+80))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	Q = P + N
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = Q
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 20
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == e {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(R)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if s == 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+140))
	h = *(*int32)(unsafe.Add(a, uint32(aF+s<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = s - 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if aG == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, S)
	a = m.M
	c = m.StepsLeft
d:
	base.MemoryFill(m, h, int32(0), int32(393))
	i = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i == 0 {
		j = e
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+aH<<5+628)))
	T = 0
	m.StepsLeft = c - 1
	aJ = Fn2789(m, l0, aI, l1, T)
	a = m.M
	c = m.StepsLeft
	if aJ == T {
		j = e
		goto b
	}
	m.StepsLeft = c - 1
	aK = Fn2633(m, l0, b+48)
	a = m.M
	c = m.StepsLeft
	if aK != 0 {
		goto t
	}
	U = 0
u:
	j = U
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V != 0 {
		goto v
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W != 0 {
		goto x
	}
y:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	f = j
	goto a
l:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(I)+33)))
	if ai&64 == 0 {
		goto n
	}
	goto m
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(ak+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(J)
	L = J
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440785
	m.StepsLeft = c - 1
	Fn11114(m, l0, 220, b+16, 1)
	a = m.M
	c = m.StepsLeft
	f = 0
	goto a
r:
	as = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8409645
	m.StepsLeft = c - 1
	Fn11114(m, as, 133, b+32, 2)
	a = m.M
	c = m.StepsLeft
	j = e
	goto b
s:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aw) < uint32(t) {
		goto z
	}
A:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(ay) < uint32(t) {
		goto B
	}
C:
	m.StepsLeft = c - 1
	g = Fn1061(m, 400)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		base.MemoryFill(m, g, int32(0), int32(400))
		aB = *(*int32)(unsafe.Add(a, uint32(d)))
		aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(aB+aC<<2))) = g
		aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD + 1
		i = g
		goto e
	}
f:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+73)) = uint8(aE)
	i = 0
	goto e
z:
	m.StepsLeft = c - 1
	ax = Fn2953(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto f
	}
	goto A
B:
	az = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = c - 1
	aA = Fn2953(m, d+140, t-az)
	a = m.M
	c = m.StepsLeft
	if aA == 0 {
		goto f
	}
	goto C
t:
	U = 9
	goto u
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+700))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+704))
	*(*int32)(unsafe.Add(a, uint32(aL+aM<<2))) = V
	aN = *(*int32)(unsafe.Add(a, uint32(k)+704))
	*(*int32)(unsafe.Add(a, uint32(k)+704)) = aN + 1
	goto w
x:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+140))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(aO+aP<<2))) = W
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = aQ + 1
	goto y
}
func Fn2906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, V, b, o, e, p, q, W, r, s, X, t, Y, Z, u, aa int32
	var f, v, w, x, ab, ac, y, z, ad, A, ae, B, h, C, D, E int32
	var F, G, af, H, I, i, ag, J, K, ah, j, ai, L, N, aj, ak int32
	var O, al, am, P, an, k, ao, ap, aq, ar, as, at, au, av, aw, Q int32
	var R, ax, S, T, ay, U, az, l, aA, aB, n, aC, aD, d int32
	var aE, aF int64
	g = 0
	V = m.G0
	b = V - 48
	m.G0 = b
	m.StepsLeft = c - 1
	o = Fn2907(m, l0, l1, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
	if o == g {
		d = g
		goto a
	}
	e = l0 + 936
	p = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if p != 0 {
		goto h
	}
	s = b + 16
	m.StepsLeft = c - 1
	X = Fn3359(m, e, s, 1)
	a = m.M
	c = m.StepsLeft
	if X == 0 {
		d = g
		goto a
	}
	t = s
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Y != 3 {
		goto j
	}
	f = l0 + 624
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l3 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if v != 0 {
		goto l
	}
	m.StepsLeft = c - 1
	ab = Fn3359(m, e, b+47, 1)
	a = m.M
	c = m.StepsLeft
	if ab == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	y = 1
	z = ac + y
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = z
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	A = (ad - y) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = A
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	B = ae
	h = z
	C = A
m:
	if B&255 != 16 {
		goto d
	}
	if h != 0 {
		goto n
	}
	G = b + 16
	m.StepsLeft = c - 1
	af = Fn3359(m, e, G, 1)
	a = m.M
	c = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if af == 0 {
		j = H
		goto f
	}
	I = G
	i = H
o:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ag == 16 {
		j = i
		goto f
	}
	J = 1
	K = i + J
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = K
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ah - J) & 3
	j = K
f:
	if j != 0 {
		goto p
	}
	N = 0
	m.StepsLeft = c - 1
	aj = Fn3359(m, e, b+47, N)
	a = m.M
	c = m.StepsLeft
	if aj == N {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ak + O
	al = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (al - O) & 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	P = am
q:
	if P&255 == 109 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b))) = 8475303
	m.StepsLeft = c - 1
	Fn11114(m, l0, 296, b, 1)
	a = m.M
	c = m.StepsLeft
e:
	d = 0
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return d
h:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = p - q
	W = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	r = (W + q) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = r
	t = l0 + r<<5 + 624
	goto i
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Z + u
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aa - u) & 3
	d = o
	goto a
b:
	d = 0
	goto a
r:
	n = 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aC + n
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aD - n) & 3
	d = n
	goto a
s:
	l = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aA + l
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (aB - l) & 3
	d = l
	goto a
d:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	m.StepsLeft = c - 1
	ao = Fn2907(m, l0, l1, l2, l3, b+16)
	a = m.M
	c = m.StepsLeft
	if ao == k {
		goto b
	}
	if l4 == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if at != 1 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if au == 1 {
		goto g
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l4)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if av != 1 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if aw == 1 {
		goto c
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 1
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if Q != 0 {
		goto u
	}
	T = b + 47
	m.StepsLeft = c - 1
	ay = Fn3359(m, e, T, 1)
	a = m.M
	c = m.StepsLeft
	if ay == 0 {
		goto b
	}
	U = T
v:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if az == 3 {
		goto k
	}
	goto s
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f+(w+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	B = x
	h = v
	C = w
	goto m
n:
	D = 1
	E = h - D
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = E
	F = (C + D) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = F
	I = f + F<<5
	i = E
	goto o
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f+(ai+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(L)
	P = L
	goto q
t:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap != 1 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn2623(m, aq, ar, as, 0)
	a = m.M
	c = m.StepsLeft
	goto b
u:
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Q - R
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	S = (ax + R) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = S
	U = f + S<<5
	goto v
}
func Fn2932(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, b, n, u, v, w, x, Y, Z, y, z, aa, A, ab, o, B int32
	var C, D, E, F, ac, G, ad, ae, H, af, ag, I, ah, ai, aj, ak int32
	var J, p, al, am, K, an, ao, L, q, ap, N, r, aq, ar, d, O int32
	var P, Q, e, R, as, at, au, s, av, t, aw, ax, ay, az, aA, g int32
	var aB, aC, aD, aE, aF, h, aG, S, i, aH, aI, T, aJ, aK, U, j int32
	var V, k, aL, aM, aN, W, l, aO, aP, aQ, aR, aS, aT, aU, aV, f int32
	X = m.G0
	b = X - 96
	m.G0 = b
	n = l0 + 936
	u = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if u != 0 {
		goto g
	}
	x = 0
	m.StepsLeft = c - 1
	Y = Fn3359(m, n, b+95, 1)
	a = m.M
	c = m.StepsLeft
	if Y == x {
		f = x
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	y = 1
	z = Z + y
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	A = (aa - y) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = A
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	o = z
	B = A
	C = ab
h:
	if C == 29 {
		goto i
	}
	m.StepsLeft = c - 1
	aV = Fn2919(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	f = aV
a:
	m.G0 = b + 96
	m.StepsLeft = c
	return f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(v+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(w)
	o = u
	B = v
	C = w
	goto h
i:
	if o != 0 {
		goto j
	}
	F = b + 48
	m.StepsLeft = c - 1
	ac = Fn3359(m, n, F, 1)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		goto c
	}
	G = F
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ad == 29 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ae + H
	af = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (af - H) & 3
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if ah&1 == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440814
	m.StepsLeft = c - 1
	Fn11114(m, l0, 220, b, 1)
	a = m.M
	c = m.StepsLeft
	f = 0
	goto a
j:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = o - D
	E = (B + D) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = E
	G = l0 + E<<5 + 624
	goto k
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aj != 0 {
		goto o
	}
	p = 0
	m.StepsLeft = c - 1
	al = Fn3359(m, n, b+94, p)
	a = m.M
	c = m.StepsLeft
	if al == p {
		f = p
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = am + K
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (an - K) & 3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+94)))
	L = ao
p:
	if L&255 == 101 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q + 16
	ap = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(N)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = b + 48
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(ar)+80))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	Q = P + N
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = Q
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 20
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == e {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(R)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if s == 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+140))
	h = *(*int32)(unsafe.Add(a, uint32(aF+s<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = s - 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if aG == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, S)
	a = m.M
	c = m.StepsLeft
d:
	base.MemoryFill(m, h, int32(0), int32(393))
	i = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i == 0 {
		j = e
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+aH<<5+628)))
	T = 0
	m.StepsLeft = c - 1
	aJ = Fn2915(m, l0, aI, l1, T)
	a = m.M
	c = m.StepsLeft
	if aJ == T {
		j = e
		goto b
	}
	m.StepsLeft = c - 1
	aK = Fn2633(m, l0, b+48)
	a = m.M
	c = m.StepsLeft
	if aK != 0 {
		goto t
	}
	U = 0
u:
	j = U
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V != 0 {
		goto v
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W != 0 {
		goto x
	}
y:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	f = j
	goto a
l:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(I)+33)))
	if ai&64 == 0 {
		goto n
	}
	goto m
o:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(ak+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(J)
	L = J
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8440785
	m.StepsLeft = c - 1
	Fn11114(m, l0, 220, b+16, 1)
	a = m.M
	c = m.StepsLeft
	f = 0
	goto a
r:
	as = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8409645
	m.StepsLeft = c - 1
	Fn11114(m, as, 133, b+32, 2)
	a = m.M
	c = m.StepsLeft
	j = e
	goto b
s:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aw) < uint32(t) {
		goto z
	}
A:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(ay) < uint32(t) {
		goto B
	}
C:
	m.StepsLeft = c - 1
	g = Fn1061(m, 400)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		base.MemoryFill(m, g, int32(0), int32(400))
		aB = *(*int32)(unsafe.Add(a, uint32(d)))
		aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(aB+aC<<2))) = g
		aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD + 1
		i = g
		goto e
	}
f:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(au)+73)) = uint8(aE)
	i = 0
	goto e
z:
	m.StepsLeft = c - 1
	ax = Fn2953(m, d, 1)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto f
	}
	goto A
B:
	az = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = c - 1
	aA = Fn2953(m, d+140, t-az)
	a = m.M
	c = m.StepsLeft
	if aA == 0 {
		goto f
	}
	goto C
t:
	U = 9
	goto u
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+700))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+704))
	*(*int32)(unsafe.Add(a, uint32(aL+aM<<2))) = V
	aN = *(*int32)(unsafe.Add(a, uint32(k)+704))
	*(*int32)(unsafe.Add(a, uint32(k)+704)) = aN + 1
	goto w
x:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+140))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(aO+aP<<2))) = W
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+144))
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = aQ + 1
	goto y
}
func Fn3093(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, al, g, am, t, G, an, ao, ap, H, aq, ar, I, as, J, c int32
	var K, n, p, at, au, av, aw, L, ax, ay, N, az, e, u, O, aA int32
	var aB, aC, P, aD, aE, aF, Q, aG, i, v, R, aH, aI, aJ, S, aK int32
	var aL, T, aM, f, aN, aO, U, q, V, aP, aQ, aR, W, aS, aT, aU int32
	var w, aV, aW, X, Y, aX, aY, x, aZ, a0, a1, Z, a2, a3, a4, aa int32
	var a5, h, y, ab, a6, a7, a8, ac, a9, ba, bb, z, bc, d, bd, o int32
	var r, ad, be, bf, bg, bh, bi, ae, A, bj, bk, bl, af, bm, B, s int32
	var bn, bo, C, bp, D, ag, bq, j, E, ah, br, bs, bt, bu, bv, ai int32
	var bw, bx, aj, ak, by, k, l, bz, bA int32
	F = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	am = Fn3016(m, g)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		k = F
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = t + 1
	if G < 0 {
		l = g
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t == an {
		goto i
	}
	H = G
j:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	aq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = 89
	*(*uint8)(unsafe.Add(a, uint32(aq+t))) = uint8(ar)
	I = *(*int32)(unsafe.Add(a, uint32(g)+184))
	as = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(I) <= uint32(as) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = I
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(4 <= uint32(J-3))&base.B2i32(J != 9) != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = c + 12
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = n + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if at == 0 {
		goto k
	}
	if p < 0 {
		l = c
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n == aZ {
		goto l
	}
	Z = p
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Z
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = a2 + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = 49
	*(*uint8)(unsafe.Add(a, uint32(a3+n))) = uint8(a4)
	aa = *(*int32)(unsafe.Add(a, uint32(c)+184))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(a5) < uint32(aa) {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ab = y + 1
	if ab < 0 {
		l = h
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if y == a6 {
		goto p
	}
	ac = ab
q:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ac
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ba = 229
	*(*uint8)(unsafe.Add(a, uint32(a9+y))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(h)+184))
	z = bb + 2
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = z
	bc = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(z) <= uint32(bc) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = z
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bd != 0 {
		goto r
	}
	o = 91
s:
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = r + 1
	if ad < 0 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if r == bg {
		goto u
	}
	ae = ad
v:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ae
	A = o << 3
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[14]))))
	if bj&1 != 0 {
		goto w
	}
x:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(bl+r))) = uint8(o)
	af = int32(*(*int8)(unsafe.Add(a, uint32(A)+uint32(_consts[15]))))
	if 0 <= af {
		s = af
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(bm+r)+1)))
	if 3 <= uint32(o-131) {
		goto y
	}
	s = B + 3
e:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(A)+uint32(_consts[16]))))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+184))
	C = bn + (bo - s)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = C
	bp = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(bp) < uint32(C) {
		goto z
	}
A:
	D = 1
g:
	if D == 0 {
		k = 0
		goto b
	}
	ag = 1
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bq != ag {
		k = ag
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ah = E + 1
	if ah < 0 {
		goto B
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if E == bt {
		goto C
	}
	ai = ah
D:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ai
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bx = 231
	*(*uint8)(unsafe.Add(a, uint32(bw+E))) = uint8(bx)
	aj = 1
	ak = *(*int32)(unsafe.Add(a, uint32(j)+184))
	by = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(ak) <= uint32(by) {
		k = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = ak
	k = aj
b:
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
c:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(bz)+74)) = uint8(bA)
	goto a
i:
	m.StepsLeft = b - 1
	ao = Fn11124(m, g+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		k = F
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = ap + 1
	goto j
k:
	if p < 0 {
		l = c
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n == au {
		goto E
	}
	L = p
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = 231
	*(*uint8)(unsafe.Add(a, uint32(ax+n))) = uint8(ay)
	N = *(*int32)(unsafe.Add(a, uint32(c)+184))
	az = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(az) < uint32(N) {
		goto G
	}
H:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	O = u + 1
	if O < 0 {
		l = e
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if u == aA {
		goto I
	}
	P = O
J:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	aD = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = 49
	*(*uint8)(unsafe.Add(a, uint32(aE+u))) = uint8(aF)
	Q = *(*int32)(unsafe.Add(a, uint32(e)+184))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(aG) < uint32(Q) {
		goto K
	}
L:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	R = v + 1
	if R < 0 {
		l = i
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if v == aH {
		goto M
	}
	S = R
N:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = S
	aK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aL = 231
	*(*uint8)(unsafe.Add(a, uint32(aK+v))) = uint8(aL)
	T = *(*int32)(unsafe.Add(a, uint32(i)+184))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(aM) < uint32(T) {
		goto O
	}
P:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = 2
	aO = 0
	U = 3
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = q + 4
	if V < 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(aP-q) <= 3 {
		goto S
	}
	W = V
T:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = W
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = 230
	*(*uint8)(unsafe.Add(a, uint32(aS+q))) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(f)+184))
	w = aU + 1
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = w
	aV = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(aV) < uint32(w) {
		goto U
	}
V:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = aW + q
	*(*uint16)(unsafe.Add(a, uint32(X)+1)) = uint16(aN)
	*(*uint8)(unsafe.Add(a, uint32(X+3))) = uint8(aO)
	Y = U - 1
	if Y != 0 {
		U = Y
		goto Q
	}
	x = 1
h:
	if x != 0 {
		goto d
	}
	goto a
E:
	m.StepsLeft = b - 1
	av = Fn11124(m, K, 1, 128)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = aw + 1
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = N
	goto H
I:
	m.StepsLeft = b - 1
	aB = Fn11124(m, e+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	P = aC + 1
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = Q
	goto L
M:
	m.StepsLeft = b - 1
	aI = Fn11124(m, i+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	S = aJ + 1
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = T
	goto P
R:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+74)) = uint8(aY)
	x = 0
	goto h
S:
	m.StepsLeft = b - 1
	aQ = Fn2959(m, f+12, 4)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(f)+20))
		W = aR + 4
		goto T
	}
	x = 0
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = w
	goto V
l:
	m.StepsLeft = b - 1
	a0 = Fn11124(m, K, 1, 128)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = a1 + 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aa
	goto o
p:
	m.StepsLeft = b - 1
	a7 = Fn11124(m, h+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ac = a8 + 1
	goto q
r:
	o = 77
	goto s
t:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(be)+74)) = uint8(bf)
	D = 0
	goto g
u:
	m.StepsLeft = b - 1
	bh = Fn2959(m, d+12, 1)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
		ae = bi + 1
		goto v
	}
	D = 0
	goto g
w:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = bk + 1
	goto x
y:
	if o == 227 {
		s = B
		goto e
	}
	s = B + 2
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = C
	goto A
B:
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(br)+74)) = uint8(bs)
	goto a
C:
	m.StepsLeft = b - 1
	bu = Fn11124(m, j+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		k = 0
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ai = bv + 1
	goto D
}
func Fn3121(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bK, c, bL, bM, l, s, bN, bO, bP, au, K, bQ, bR, d, bS, t int32
	var A, av, bT, bU, bV, bW, bX, aw, L, bY, bZ, b0, ax, ay, b1, N int32
	var B, b2, b3, O, b4, P, n, az, Q, b5, u, o, p, b6, b7, v int32
	var aA, aB, C, aC, R, S, aD, aE, aF, aG, b8, aH, aI, aJ, aK, T int32
	var U, V, aL, b9, aM, aN, aO, D, aP, ca, aQ, aR, aS, aT, aU, W int32
	var aV, cb, aW, cc, aX, cd, ce, cf, aY, aZ, cg, q, X, j, h, w int32
	var r, ch, ci, x, a0, a1, E, a2, Y, Z, a3, a4, a5, a6, cj, a7 int32
	var a8, a9, ba, aa, ab, ac, bb, ck, bc, bd, be, F, bf, cl, bg, bh int32
	var bi, bj, bk, ad, bl, cm, bm, cn, bn, co, cp, cq, ae, bo, cr, y int32
	var i, bp, cs, ct, bq, G, z, af, br, bs, ag, ah, ai, aj, ak, cu int32
	var bt, bu, al, bv, bw, am, an, cv, bx, by, H, cw, bz, bA, ao, cx int32
	var cy, k, cz, e, ap, bB, cA, cB, cC, cD, cE, bC, cF, bD, cG, bE int32
	var cH, cI, aq, cJ, cK, g, ar, bF, cL, cM, cN, cO, cP, bG, cQ, cR int32
	var cS, as, at, cT, f, bH, cU, I, cV, bI, cW, J, cX int32
	var cY, cZ, bJ, c0, c1, c2 int64
	bK = m.G0
	c = bK - 48
	m.G0 = c
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l)+320))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+324))
	if s == bN {
		goto o
	}
	au = s
p:
	K = au + 1
	*(*int32)(unsafe.Add(a, uint32(l)+320)) = K
	if K == 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+316))
	*(*int32)(unsafe.Add(a, uint32(bQ+K<<2-4))) = bM | 1879048192
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bR == 0 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if Q&4 != 0 {
		q = n
		goto d
	}
	if Q&1 != 0 {
		goto s
	}
t:
	u = *(*int32)(unsafe.Add(a, uint32(n)+420))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+392)))
	if b6 != 0 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if aO == 0 {
		goto b
	}
	D = p + 8
	aP = aO << 4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if ca == o {
		aU = D
		W = 0
		goto g
	}
	aQ = 16
	aR = aP - aQ
	if aR != 0 {
		D = D + aQ
		aP = aR
		goto v
	}
b:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+24)))
	aX = 0
	if base.B2i32(cc == aX)|base.B2i32(o == 536871015) == aX {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
h:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ce != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3088(m, c+32, u, n, o)
	a = m.M
	b = m.StepsLeft
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aY = cf
y:
	if aY&255 == 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if cg == 2 {
		ae = aZ
		goto i
	}
	q = aZ
d:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	h = c + 32
	w = *(*int32)(unsafe.Add(a, uint32(q)+420))
	r = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(r)+392)))
	if ch != 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if be == 0 {
		goto c
	}
	F = r + 8
	bf = be << 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if cl == j {
		bk = F
		ad = X
		goto j
	}
	bg = 16
	bh = bf - bg
	if bh != 0 {
		F = F + bg
		bf = bh
		goto B
	}
c:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	bn = 0
	if base.B2i32(cn == bn)|base.B2i32(j == 536871015) == bn {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
k:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if cp == 0 {
		goto D
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = c2
E:
	k = 0
	m.StepsLeft = b - 1
	cz = Fn3142(m, c)
	a = m.M
	b = m.StepsLeft
	if cz == k {
		f = k
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bB = ap + 5
	if bB < 0 {
		goto F
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(cC-ap) <= 4 {
		goto G
	}
	bC = bB
H:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bC
	cF = *(*int32)(unsafe.Add(a, uint32(e)+300))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = cF + bD
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bE = cG + ap
	*(*int32)(unsafe.Add(a, uint32(bE)+1)) = s
	cH = 111
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(cH)
	cI = *(*int32)(unsafe.Add(a, uint32(e)+184))
	aq = cI + bD
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = aq
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(cJ) < uint32(aq) {
		goto I
	}
J:
	m.StepsLeft = b - 1
	cK = Fn3143(m, c)
	a = m.M
	b = m.StepsLeft
	if cK == 0 {
		f = k
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bF = ar + 1
	if bF < 0 {
		goto K
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ar == cN {
		goto L
	}
	bG = bF
M:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bG
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cR = 226
	*(*uint8)(unsafe.Add(a, uint32(cQ+ar))) = uint8(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(g)+184))
	as = 1
	at = cS - as
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = at
	cT = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(at) <= uint32(cT) {
		f = as
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = at
	f = as
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
N:
	bI = 0
	cW = m.G0
	J = cW - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	m.StepsLeft = b - 1
	cX = Fn10873(m, 8584077, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = cX
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bH = 0
	cU = m.G0
	I = cU - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	m.StepsLeft = b - 1
	cV = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = cV
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	bO = Fn1084(m, l+312, 1)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(l)+320))
		au = bP
		goto p
	}
	f = 0
	goto a
r:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bS == 7 {
		goto O
	}
	t = 111
P:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = A + 5
	if av < 0 {
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(bV-A) <= 4 {
		goto R
	}
	aw = av
S:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	L = t << 3
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[14]))))
	if bY&1 != 0 {
		goto T
	}
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = b0 + A
	*(*int32)(unsafe.Add(a, uint32(ax)+1)) = s
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(t)
	ay = int32(*(*int8)(unsafe.Add(a, uint32(L)+uint32(_consts[15]))))
	if 0 <= ay {
		B = ay
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b1+A)+1)))
	if 3 <= uint32(t-131) {
		goto V
	}
	B = N + 3
e:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(L)+uint32(_consts[16]))))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	O = b2 + (b3 - B)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = O
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(b4) < uint32(O) {
		goto W
	}
X:
	P = 1
l:
	f = P
	goto a
O:
	t = 115
	goto P
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(bT)+74)) = uint8(bU)
	P = 0
	goto l
R:
	m.StepsLeft = b - 1
	bW = Fn2959(m, d+12, 5)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		bX = *(*int32)(unsafe.Add(a, uint32(d)+20))
		aw = bX + 5
		goto S
	}
	P = 0
	goto l
T:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = bZ + 1
	goto U
V:
	if t == 227 {
		B = N
		goto e
	}
	B = N + 2
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = O
	goto X
D:
	m.StepsLeft = b - 1
	Fn3088(m, c+20, w, q, j)
	a = m.M
	b = m.StepsLeft
	goto E
i:
	bo = *(*int32)(unsafe.Add(a, uint32(ae)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	if cr&2 == 0 {
		goto Y
	}
	y = *(*int32)(unsafe.Add(a, uint32(bo)+40))
	i = y + 176
	bp = *(*int32)(unsafe.Add(a, uint32(y)+180))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+184))
	if bp == cs {
		goto Z
	}
	bz = bp
aa:
	bA = 1
	ao = bz + bA
	*(*int32)(unsafe.Add(a, uint32(y)+180)) = ao
	if ao == 0 {
		goto N
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(cx+ao<<2-4))) = s
	f = bA
	goto a
z:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = cq
	goto i
s:
	if Q&256 != 0 {
		q = n
		goto d
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(az)+33)))
	if b5&64 != 0 {
		q = n
		goto d
	}
	goto t
g:
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(aV)
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(aV)
	if W != 0 {
		goto ab
	}
	aW = aU
ac:
	cY = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = cY
	goto h
m:
	if uint32(aS) < 2 {
		goto b
	}
	aU = 0
	W = aT
	goto g
u:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if b7 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aA = -2
	aB = o * -1640531527
	if uint32(aB) <= 1 {
		goto ad
	}
	C = aB & aA
ae:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	R = int32(uint32(C) >> (uint(aC) % 32))
	S = *(*int32)(unsafe.Add(a, uint32(v+R<<2)))
	if S == 0 {
		goto b
	}
	aD = 32 - aC
	if v != 0 {
		goto af
	}
	aE = 0
ag:
	aF = v + aE<<2
	if C == S&-2 {
		goto ah
	}
ai:
	aH = -1
	aI = int32(int64(aH<<(uint(aD)%32)) ^ int64(aH))
	aJ = aI & (R + 1)
	aK = *(*int32)(unsafe.Add(a, uint32(v+aJ<<2)))
	if aK == 0 {
		goto b
	}
	T = 2
	U = aJ
	V = aK
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == V&-2 {
		goto ak
	}
al:
	aM = (T + U) & aI
	aN = *(*int32)(unsafe.Add(a, uint32(v+aM<<2)))
	if aN != 0 {
		T = T + 1
		U = aM
		V = aN
		goto aj
	}
	goto b
ad:
	C = aA
	goto ae
af:
	aE = int32(1) << (uint(aD) % 32)
	goto ag
ah:
	aG = aF + R<<4
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if o == b8 {
		aS = S
		aT = aG
		goto m
	}
	goto ai
ak:
	aL = aF + U<<4
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if o == b9 {
		aS = V
		aT = aL
		goto m
	}
	goto al
ab:
	aW = W
	goto ac
w:
	cd = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	cZ = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cZ
	goto h
x:
	bJ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bJ
	aY = base.I32_wrap_i64(bJ)
	goto y
j:
	bl = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+9)) = uint16(bl)
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(bl)
	if ad != 0 {
		goto am
	}
	bm = bk
an:
	c0 = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = c0
	goto k
n:
	if uint32(bi) < 2 {
		goto c
	}
	bk = 0
	ad = bj
	goto j
A:
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ci == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a0 = -2
	a1 = j * -1640531527
	if uint32(a1) <= 1 {
		goto ao
	}
	E = a1 & a0
ap:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Y = int32(uint32(E) >> (uint(a2) % 32))
	Z = *(*int32)(unsafe.Add(a, uint32(x+Y<<2)))
	if Z == 0 {
		goto c
	}
	a3 = 32 - a2
	if x != 0 {
		goto aq
	}
	a4 = 0
ar:
	a5 = x + a4<<2
	if E == Z&-2 {
		goto as
	}
at:
	a7 = -1
	a8 = int32(int64(a7<<(uint(a3)%32)) ^ int64(a7))
	a9 = a8 & (Y + 1)
	ba = *(*int32)(unsafe.Add(a, uint32(x+a9<<2)))
	if ba == 0 {
		goto c
	}
	aa = 2
	ab = a9
	ac = ba
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == ac&-2 {
		goto av
	}
aw:
	bc = (aa + ab) & a8
	bd = *(*int32)(unsafe.Add(a, uint32(x+bc<<2)))
	if bd != 0 {
		aa = aa + 1
		ab = bc
		ac = bd
		goto au
	}
	goto c
ao:
	E = a0
	goto ap
aq:
	a4 = int32(1) << (uint(a3) % 32)
	goto ar
as:
	a6 = a5 + Y<<4
	cj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if j == cj {
		bi = Z
		bj = a6
		goto n
	}
	goto at
av:
	bb = a5 + ab<<4
	ck = *(*int32)(unsafe.Add(a, uint32(bb)))
	if j == ck {
		bi = ac
		bj = bb
		goto n
	}
	goto aw
am:
	bm = ad
	goto an
C:
	co = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = co
	c1 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = c1
	goto k
Y:
	f = 1
	goto a
ax:
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(ct)+73)) = uint8(cy)
	f = 0
	goto a
Z:
	ct = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bq = 1
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if G == 4 {
		goto ay
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z == 0 {
		goto az
	}
	if 268435455 < uint32(z) {
		goto aA
	}
	af = 1
	br = 3
	bs = z << (uint(br) % 32)
	ag = z
	ah = z<<(uint(af)%32) | base.B2i32(uint32(br) < uint32(af<<(uint(0-base.I32_clz(bs-af))%32)-bs))
aB:
	m.StepsLeft = b - 1
	ai = Fn1061(m, ah<<2)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto aC
	}
	if ag != 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
aF:
	H = 1
f:
	if H == 0 {
		goto ax
	}
	cw = *(*int32)(unsafe.Add(a, uint32(y)+180))
	bz = cw
	goto aa
ay:
	m.StepsLeft = b - 1
	al = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto aG
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bv != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	goto aF
az:
	ag = 0
	ah = bq
	goto aB
aA:
	H = 0
	goto f
aC:
	H = 0
	goto f
aD:
	aj = G
	ak = ai
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cu
	bt = 4
	bu = aj + bt
	if uint32(bu) < uint32(G+ag<<2) {
		aj = bu
		ak = ak + bt
		goto aJ
	}
	goto aE
aG:
	H = 0
	goto f
aH:
	bw = 4
	am = bw
	an = al
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = cv
	bx = 4
	by = am + bx
	if uint32(by) < uint32(bv<<2+bw) {
		am = by
		an = an + bx
		goto aK
	}
	goto aI
F:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(cA)+74)) = uint8(cB)
	f = k
	goto a
G:
	m.StepsLeft = b - 1
	cD = Fn11124(m, e+12, 5, 128)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		f = k
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bC = cE + 5
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = aq
	goto J
K:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cM = 1
	*(*uint8)(unsafe.Add(a, uint32(cL)+74)) = uint8(cM)
	f = k
	goto a
L:
	m.StepsLeft = b - 1
	cO = Fn11124(m, g+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		f = k
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bG = cP + 1
	goto M
}
func Fn3189(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, d, k, g, f, e, aI, c, h, aJ, aK, i, K, L, l, N int32
	var v, w, O, P, Q, R, aL, S, T, U, V, x, y, z, W, aM int32
	var X, Y, Z, n, aa, aN, ab, ac, ad, ae, af, A, ag, aO, ah, aP int32
	var ai, aQ, aR, aj, aS, o, aT, aU, j, ak, al, p, am, q, B, an int32
	var ao, C, aV, ap, aq, ar, as, r, D, E, aW, at, au, av, aw, ax int32
	var aX, aY, aZ, a0, F, G, ay, az, H, aA, aB, I, a1, aC, a2, a3 int32
	var a4, a5, a6, a7, aD, a8, s, a9, ba, aE, bb, bc, bd, t, be, bf int32
	var J int32
	var bg, bh, u, bi, aF, aG, bj int64
	aH = m.G0
	d = aH - 32
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294901760
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(k)+420))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = l0 + 24
	aI = m.G0
	c = aI - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+392)))
	if aJ != 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if Z == 0 {
		goto a
	}
	n = h + 8
	aa = Z << 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if aN == f {
		af = n
		A = 0
		goto d
	}
	ab = 16
	ac = aa - ab
	if ac != 0 {
		n = n + ab
		aa = ac
		goto n
	}
a:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	ai = 0
	if base.B2i32(aP == ai)|base.B2i32(f == 536871015) == ai {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
e:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aR == 0 {
		goto p
	}
q:
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	aj = base.I32_wrap_i64(int64(uint64(u) >> 8))
	switch base.I32_wrap_i64(u)&255 - 5 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+400))
	o = aS + 304
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+72)))
	if aT != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(ag)
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ag)
	if A != 0 {
		goto u
	}
	ah = af
v:
	bg = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bg
	goto e
f:
	if uint32(ad) < 2 {
		goto a
	}
	af = 0
	A = ae
	goto d
m:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aK == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = -2
	L = f * -1640531527
	if uint32(L) <= 1 {
		goto w
	}
	l = L & K
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	v = int32(uint32(l) >> (uint(N) % 32))
	w = *(*int32)(unsafe.Add(a, uint32(i+v<<2)))
	if w == 0 {
		goto a
	}
	O = 32 - N
	if i != 0 {
		goto y
	}
	P = 0
z:
	Q = i + P<<2
	if l == w&-2 {
		goto A
	}
B:
	S = -1
	T = int32(int64(S<<(uint(O)%32)) ^ int64(S))
	U = T & (v + 1)
	V = *(*int32)(unsafe.Add(a, uint32(i+U<<2)))
	if V == 0 {
		goto a
	}
	x = 2
	y = U
	z = V
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == z&-2 {
		goto D
	}
E:
	X = (x + y) & T
	Y = *(*int32)(unsafe.Add(a, uint32(i+X<<2)))
	if Y != 0 {
		x = x + 1
		y = X
		z = Y
		goto C
	}
	goto a
w:
	l = K
	goto x
y:
	P = int32(1) << (uint(O) % 32)
	goto z
A:
	R = Q + v<<4
	aL = *(*int32)(unsafe.Add(a, uint32(R)))
	if f == aL {
		ad = w
		ae = R
		goto f
	}
	goto B
D:
	W = Q + y<<4
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	if f == aM {
		ad = z
		ae = W
		goto f
	}
	goto E
u:
	ah = A
	goto v
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	bh = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bh
	goto e
p:
	m.StepsLeft = b - 1
	Fn3088(m, c, g, k, f)
	a = m.M
	b = m.StepsLeft
	goto q
b:
	m.G0 = c + 16
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+21)) = uint16(s)
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(a9)
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(s)
	aG = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aG
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ba != 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aG
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bd
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	m.StepsLeft = b - 1
	bf = Fn3141(m, d)
	a = m.M
	b = m.StepsLeft
	if bf == t {
		J = s
		goto g
	}
G:
	J = 1
g:
	m.G0 = d + 32
	m.StepsLeft = b
	return J
h:
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(aD)
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(e))) = aF
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aD)
	goto b
H:
	aF = u&4294901760 | 17179870982
	goto h
I:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a6 == 0 {
		goto b
	}
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a7)
	goto b
s:
	if aj&255 == 8 {
		goto H
	}
	goto i
r:
	if aj&255 == 8 {
		aF = 17179870982
		goto h
	}
	goto i
j:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aY == 0 {
		goto I
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aZ == 8 {
		goto J
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a4 == 0 {
		goto b
	}
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a5)
	goto b
t:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if aU == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+56))
	ak = -2
	al = f * -1640531527
	if uint32(al) <= 1 {
		goto K
	}
	p = al & ak
L:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+48)))
	q = int32(uint32(p) >> (uint(am) % 32))
	B = *(*int32)(unsafe.Add(a, uint32(j+q<<2)))
	if B == 0 {
		goto c
	}
	an = 32 - am
	if j != 0 {
		goto M
	}
	ao = 0
N:
	C = j + ao<<2
	if p == B&-2 {
		goto O
	}
P:
	ap = -1
	aq = int32(int64(ap<<(uint(an)%32)) ^ int64(ap))
	ar = aq & (q + 1)
	as = *(*int32)(unsafe.Add(a, uint32(j+ar<<2)))
	if as == 0 {
		goto c
	}
	r = ar
	D = as
	E = 2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == D&-2 {
		goto R
	}
S:
	at = (r + E) & aq
	au = *(*int32)(unsafe.Add(a, uint32(j+at<<2)))
	if au != 0 {
		r = at
		D = au
		E = E + 1
		goto Q
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto j
T:
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+9)) = uint16(ax)
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ax)
	bi = *(*int64)(unsafe.Add(a, uint32(C+av*12)+4))
	*(*int64)(unsafe.Add(a, uint32(c))) = bi
	goto j
K:
	p = ak
	goto L
M:
	ao = int32(1) << (uint(an) % 32)
	goto N
k:
	if 1 < uint32(aw) {
		goto T
	}
	goto c
O:
	aV = *(*int32)(unsafe.Add(a, uint32(C+q*12)))
	if f == aV {
		av = q
		aw = B
		goto k
	}
	goto P
R:
	aW = *(*int32)(unsafe.Add(a, uint32(C+r*12)))
	if f == aW {
		av = r
		aw = D
		goto k
	}
	goto S
J:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	F = a0
	G = k
	ay = g
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az == 0 {
		goto V
	}
	aB = G
	I = az
W:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+28)))
	F = F + a1
	G = aB
	ay = I
	goto U
X:
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(aC)
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aC)
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(a3+F)&65535<<16 | 17179870983
	goto b
l:
	goto X
V:
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if H == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(H)+420))
	if aA == 0 {
		goto l
	}
	aB = H
	I = aA
	goto W
F:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 536871018
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	bj = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bj
	m.StepsLeft = b - 1
	bc = Fn3141(m, d)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		goto G
	}
	J = s
	goto g
}
func Fn3269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, c, u, H, e, f, v, I, ai, aj, bd, w, g, ak, J, K int32
	var d, L, al, N, be, x, h, am, an, bf, k, ao, ap, aq, ar, p int32
	var O, y, as, at, bg, au, P, z, bh, av, q, A, B, aw, Q, bi int32
	var l, ax, ay, R, bj, az, bk, S, aA, bl, aB, T, bm, aC, aD, aE int32
	var aF, U, bn, aG, bo, aH, aI, aJ, i, bp, aK, bq, aL, br, C, bs int32
	var aM, r, D, E, aN, V, bt, n, aO, aP, W, bu, aQ, bv, X, aR int32
	var bw, aS, Y, bx, aT, aU, aV, aW, Z, by, aX, bz, aY, aZ, a0, j int32
	var bA, a1, a2, bB, a3, bC, aa, F, a4, a5, a6, s, a7, ab, bD, ac int32
	var ad, bE, bF, bG, bH, bI, bJ, bK, bL, G, ae, bM, bN, a8, af, ag int32
	var o, a9, bO, ba, t, bb, ah int32
	bc = m.G0
	c = bc - 80
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e = u + (l2-H)<<1
	if l2 == H {
		g = e
		goto a
	}
	f = e
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 119 < uint32(e-f) {
		g = f
		goto a
	}
	v = f - 2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	switch I - 10 {
	case 0, 3:
		g = f
		goto a
	case 1, 2:
		goto s
	default:
	}
	if uint32(I-8232) < 2 {
		g = f
		goto a
	}
s:
	ai = I & 64512
	if ai == 55296 {
		g = f
		goto a
	}
	if ai == 56320 {
		goto t
	}
	w = v
u:
	if uint32(u) < uint32(w) {
		f = w
		goto r
	}
	g = w
a:
	ak = int32(uint32(e-g) >> 1)
	J = l2 - ak
	K = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(K) <= uint32(e) {
		h = e
		goto b
	}
	d = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 119 < uint32(d-e) {
		h = d
		goto b
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch L - 10 {
	case 0, 3:
		h = d
		goto b
	case 1, 2:
		goto w
	default:
	}
	if uint32(L-8232) < 2 {
		h = d
		goto b
	}
w:
	al = L & 64512
	if al == 56320 {
		h = d
		goto b
	}
	N = d + 2
	if al != 55296 {
		goto x
	}
	if base.B2i32(119 < uint32(N-e))|base.B2i32(uint32(K) <= uint32(N)) != 0 {
		h = d
		goto b
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if be&64512 != 56320 {
		h = d
		goto b
	}
	x = d + 4
y:
	if uint32(x) < uint32(K) {
		d = x
		goto v
	}
	h = x
b:
	am = 1
	an = int32(uint32(h-e)>>(uint(am)%32)) + l2
	if an == J {
		ah = am
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	k = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	ao = 1
	ap = u + (J-H)<<(uint(ao)%32)
	aq = an - J
	ar = ap + aq<<(uint(ao)%32)
	p = ap
	O = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = p + 2
	as = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if as != 13 {
		P = as
		z = y
		goto j
	}
	at = 10
	if uint32(ar) <= uint32(y) {
		P = at
		z = y
		goto j
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	if bg == 10 {
		goto A
	}
	au = y
B:
	P = at
	z = au
j:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bh == O {
		goto C
	}
	aK = O
D:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = 1
	*(*uint16)(unsafe.Add(a, uint32(bq+aK<<(uint(aL)%32)))) = uint16(P)
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = br + aL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	if uint32(z) < uint32(ar) {
		p = z
		O = C
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bs == C {
		goto E
	}
	a1 = C
F:
	a2 = 0
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = 1
	*(*uint16)(unsafe.Add(a, uint32(bB+a1<<(uint(a3)%32)))) = uint16(a2)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = bC + a3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != F {
		goto G
	}
	a4 = 0
	if aa < a4 {
		o = a4
		goto e
	}
	a5 = F
	a6 = aa
H:
	s = a6 << 1
	m.StepsLeft = b - 1
	a7 = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto I
	}
	a8 = a5
	af = a7
	ag = s
J:
	if ag != 0 {
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	o = af
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o
	if a9 != 0 {
		goto M
	}
	ba = o
N:
	if ba == 0 {
		t = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ak
	t = 1
f:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bb == k {
		ah = t
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
	ah = t
i:
	m.G0 = c + 80
	m.StepsLeft = b
	return ah
t:
	if base.B2i32(uint32(v) <= uint32(u))|base.B2i32(119 < uint32(e-v)) != 0 {
		g = f
		goto a
	}
	aj = f - 4
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if bd&64512 != 55296 {
		g = f
		goto a
	}
	w = aj
	goto u
x:
	x = N
	goto y
A:
	au = p + 4
	goto B
C:
	av = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == c+16 {
		goto O
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto P
	}
	if 536870911 < uint32(A) {
		goto Q
	}
	B = 1
	aw = A << 2
	l = A<<(uint(B)%32) | base.B2i32(uint32(B) < uint32(B<<(uint(0-base.I32_clz(aw-B))%32)-aw))
k:
	if c+16 == q {
		goto R
	}
	aD = 1
	aE = l << (uint(aD) % 32)
	m.StepsLeft = b - 1
	aF = Fn1064(m, q, aE)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		aI = aF
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&1 == 0 {
		goto S
	}
	aG = U & -2
	bo = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	m.StepsLeft = b - 1
	aH = Fn5610(m, bo, 2, aE, q, aG)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		aI = aH
		goto l
	}
	i = 0
c:
	if i == 0 {
		t = av
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = bp
	goto D
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&1 != 0 {
		goto T
	}
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+74)) = uint8(bi)
	i = 0
	goto c
O:
	l = 64
	goto k
P:
	l = 1
	goto k
T:
	m.StepsLeft = b - 1
	Fn6732(m, Q&-2)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto c
m:
	i = aJ
	goto c
R:
	ax = l << 1
	m.StepsLeft = b - 1
	ay = Fn1061(m, ax)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto U
	}
	aB = q
	T = ay
V:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = bm << 1
	if aC != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	i = 1
	goto c
U:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&1 == 0 {
		goto Y
	}
	az = R & -2
	bk = *(*int32)(unsafe.Add(a, uint32(az)+112))
	S = 0
	m.StepsLeft = b - 1
	aA = Fn5610(m, bk, S, ax, S, az)
	a = m.M
	b = m.StepsLeft
	if aA == S {
		aJ = av
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = bl
	T = aA
	goto V
Y:
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+73)) = uint8(bj)
	i = 0
	goto c
W:
	base.MemoryCopy(m, T, aB, aC)
	goto X
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	aJ = aD
	goto m
S:
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+73)) = uint8(bn)
	i = 0
	goto c
E:
	aM = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == c+16 {
		goto Z
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto aa
	}
	if 536870911 < uint32(D) {
		goto ab
	}
	E = 1
	aN = D << 2
	n = D<<(uint(E)%32) | base.B2i32(uint32(E) < uint32(E<<(uint(0-base.I32_clz(aN-E))%32)-aN))
n:
	if c+16 == r {
		goto ac
	}
	aU = 1
	aV = n << (uint(aU) % 32)
	m.StepsLeft = b - 1
	aW = Fn1064(m, r, aV)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		aZ = aW
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z&1 == 0 {
		goto ad
	}
	aX = Z & -2
	bz = *(*int32)(unsafe.Add(a, uint32(aX)+112))
	m.StepsLeft = b - 1
	aY = Fn5610(m, bz, 2, aV, r, aX)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		aZ = aY
		goto o
	}
	j = 0
d:
	if j == 0 {
		t = aM
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = bA
	goto F
ab:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&1 != 0 {
		goto ae
	}
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+74)) = uint8(bt)
	j = 0
	goto d
Z:
	n = 64
	goto n
aa:
	n = 1
	goto n
ae:
	m.StepsLeft = b - 1
	Fn6732(m, V&-2)
	a = m.M
	b = m.StepsLeft
	j = 0
	goto d
p:
	j = a0
	goto d
ac:
	aO = n << 1
	m.StepsLeft = b - 1
	aP = Fn1061(m, aO)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto af
	}
	aS = r
	Y = aP
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = bx << 1
	if aT != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	j = 1
	goto d
af:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&1 == 0 {
		goto aj
	}
	aQ = W & -2
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	X = 0
	m.StepsLeft = b - 1
	aR = Fn5610(m, bv, X, aO, X, aQ)
	a = m.M
	b = m.StepsLeft
	if aR == X {
		a0 = aM
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = bw
	Y = aR
	goto ag
aj:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+73)) = uint8(bu)
	j = 0
	goto d
ah:
	base.MemoryCopy(m, Y, aS, aT)
	goto ai
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	a0 = aU
	goto p
ad:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+73)) = uint8(by)
	j = 0
	goto d
G:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	if F == 0 {
		a5 = k
		a6 = a2
		goto H
	}
	o = F
	goto e
I:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&1 == 0 {
		goto ak
	}
	ac = 0
	ad = ab & -2
	bE = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF+172)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+968))
	if bI != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3511(m, bE+832)
	a = m.M
	b = m.StepsLeft
	switch ac {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+73)) = uint8(bD)
	o = 0
	goto e
ao:
	if ae == 0 {
		o = ac
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = bN
	af = ae
	ag = bM << 1
	goto J
q:
	goto ao
g:
	ae = 0
	goto q
h:
	if G != 0 {
		ae = G
		goto q
	}
	if ad == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6684(m, ad)
	a = m.M
	b = m.StepsLeft
	goto g
al:
	m.StepsLeft = b - 1
	bL = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	G = bL
	goto h
an:
	m.StepsLeft = b - 1
	bK = Fn1064(m, ac, s)
	a = m.M
	b = m.StepsLeft
	G = bK
	goto h
am:
	m.StepsLeft = b - 1
	bJ = Fn1063(m, s, 1)
	a = m.M
	b = m.StepsLeft
	G = bJ
	goto h
K:
	base.MemoryCopy(m, af, a8, ag)
	goto L
M:
	m.StepsLeft = b - 1
	Fn1062(m, a9)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ba = bO
	goto N
}
func Fn3438(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, e, v, w, x, y, z, f, A, B, C, r, s, S, T int32
	var U, t, d, i, j, k, D, l, V, E, n, o, F, G, u, H int32
	var I, J, g, K, L, N, h, O, P, Q, R, W, p, X int32
	q = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if c&1 == q {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)))
	if w != 0 {
		r = q
		s = w
		goto b
	}
	x = q
e:
	y = int32(-2) << (uint(x) % 32) & c
	if y == 0 {
		goto a
	}
	z = base.I32_ctz(y)
	if 16 < uint32(z) {
		goto a
	}
	f = z
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0+f<<2)))
	if A != 0 {
		r = f
		s = A
		goto b
	}
	if f == 16 {
		goto a
	}
	B = int32(-2) << (uint(f) % 32) & c
	if B == 0 {
		goto a
	}
	C = base.I32_ctz(B)
	if uint32(C) <= 16 {
		f = C
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	R = 1
	W = m.G0
	p = W - 16
	m.G0 = p
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = R
	*(*int32)(unsafe.Add(b, uint32(p))) = R
	m.StepsLeft = a - 1
	X = Fn10873(m, 8584077, p)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[5])) = X
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(b, uint32(l1)))
	U = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = r
	d = s
	i = S
	j = T
	k = U
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 1
	l = k + D
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = l
	V = *(*int32)(unsafe.Add(b, uint32(d)+8))
	E = d - V + 16
	n = i + E
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = n
	o = j - E
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	F = *(*int32)(unsafe.Add(b, uint32(d)))
	if F&D == 0 {
		goto h
	}
i:
	u = t + 1
	if u == 17 {
		goto a
	}
	if 32 <= uint32(u) {
		goto g
	}
	H = -1
	I = H << (uint(u) % 32) & c
	J = base.I32_ctz(I)
	if I != 0 {
		goto j
	}
	g = H
k:
	if 16 < uint32(g) {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0+g<<2)))
	if K != 0 {
		t = J
		d = K
		i = n
		j = o
		k = l
		goto c
	}
	if g == 16 {
		goto a
	}
	L = int32(-2) << (uint(g) % 32) & c
	if L == 0 {
		goto a
	}
	N = base.I32_ctz(L)
	if 16 < uint32(N) {
		goto a
	}
	h = N
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0+h<<2)))
	if O != 0 {
		t = h
		d = O
		i = n
		j = o
		k = l
		goto c
	}
	if h == 16 {
		goto a
	}
	P = int32(-2) << (uint(h) % 32) & c
	if P == 0 {
		goto a
	}
	Q = base.I32_ctz(P)
	if uint32(Q) <= 16 {
		h = Q
		goto l
	}
	goto a
d:
	if c == 0 {
		goto a
	}
	e = base.I32_ctz(c)
	if 16 < uint32(e) {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0+e<<2)))
	if v != 0 {
		r = e
		s = v
		goto b
	}
	if e == 16 {
		goto a
	}
	x = e
	goto e
h:
	G = F & -2
	if G != 0 {
		d = G
		i = n
		j = o
		k = l
		goto c
	}
	goto i
j:
	g = J
	goto k
}
func Fn3498(m *base.Module, l0 int32, l1 int32) {
	var k uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, u, aH, bN, aI, aJ, v, bO, aK, aL, aM, aN, K, L, N int32
	var O, P, bP, Q, w, bQ, R, S, bR, T, aO, bS, bT, bU, bV, aP int32
	var bW, c, U, aQ, aR, bX, aS, V, bY, p, bZ, aT, aU, q, W, x int32
	var aV, b0, aW, aX, y, b1, aY, aZ, a0, a1, X, Y, Z, a2, aa, b2 int32
	var ab, z, b3, ac, ad, ae, e, f, a3, a4, b4, b5, a5, a6, a7, a8 int32
	var af, g, h, a9, ba, ag, ah, A, bb, b6, bc, bd, B, b7, be, bf int32
	var bg, bh, ai, aj, ak, bi, al, b8, am, C, b9, an, ao, ap, i, j int32
	var bj, bk, bl, bm, bn, ca, aq, D, bo, cb, bp, bq, E, cc, br, bs int32
	var bt, bu, ar, as, at, bv, au, cd, av, F, ce, aw, ax, cf, bw, r int32
	var cg, ch, ci, cj, ck, ay, cl, cm, az, bx, by, l, cn, bz, aA, aB int32
	var G, co, n, aC, cp, H, s, bA, aD, cq, cr, bB, t, I, bC, cs int32
	var bD, ct, cu, cv, J, cw, bE, bF, cx, cy, bG, cz, cA, bH, cB, cC int32
	var cD, cE, aE, cF, cG, bI, cH, aF, cI, bJ, cJ, cK, bK, cL, cM, bL int32
	var cN, cO, cP, cQ, aG, cR, cS, bM, cT int32
	_, _, _, _, _, _, _, _, _ = bQ, b3, b9, ce, cl, cF, cH, cR, cT
	o = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = u & 128
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = u & 15
	if aI == o {
		L = o
		N = o
		goto a
	}
	aJ = m.G1
	v = aJ + 52
	bO = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bO != aK&1073741823 {
		R = 63
		goto b
	}
	if u&3 != 1 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aL == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL - 1
	S = 0
s:
	if S == 0 {
		goto t
	}
	J = S
c:
	cw = m.G1
	bE = 40
	*(*int32)(unsafe.Add(a, uint32(cw+bE))) = J
	bF = 8530192
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx+bE)))
	m.StepsLeft = b - 1
	bG = Fn927(m, cy)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, _consts[17]))
	if cz < 0 {
		goto u
	}
	m.StepsLeft = b - 1
	cA = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bH = cA
v:
	cB = *(*int32)(unsafe.Add(a, _consts[18]))
	cC = *(*int32)(unsafe.Add(a, _consts[19]))
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if cD == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	cE = Fn1018(m, bF)
	a = m.M
	b = m.StepsLeft
	aE = 25925896
	m.StepsLeft = b - 1
	cF = Fn985(m, bF, cE, 1, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aE)
	a = m.M
	b = m.StepsLeft
w:
	m.StepsLeft = b - 1
	cG = Fn1018(m, bG)
	a = m.M
	b = m.StepsLeft
	bI = 25925896
	m.StepsLeft = b - 1
	cH = Fn985(m, bG, cG, 1, bI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[19])) = cC
	*(*int32)(unsafe.Add(a, _consts[18])) = cB
	if base.B2i32(bH == 0) == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bJ = 8530256
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+40)))
	m.StepsLeft = b - 1
	bK = Fn927(m, cK)
	a = m.M
	b = m.StepsLeft
	cL = *(*int32)(unsafe.Add(a, _consts[17]))
	if cL < 0 {
		goto z
	}
	m.StepsLeft = b - 1
	cM = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bL = cM
A:
	cN = *(*int32)(unsafe.Add(a, _consts[18]))
	cO = *(*int32)(unsafe.Add(a, _consts[19]))
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if cP == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	cQ = Fn1018(m, bJ)
	a = m.M
	b = m.StepsLeft
	aG = 25925896
	m.StepsLeft = b - 1
	cR = Fn985(m, bJ, cQ, 1, aG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aG)
	a = m.M
	b = m.StepsLeft
B:
	m.StepsLeft = b - 1
	cS = Fn1018(m, bK)
	a = m.M
	b = m.StepsLeft
	bM = 25925896
	m.StepsLeft = b - 1
	cT = Fn985(m, bK, cS, 1, bM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[19])) = cO
	*(*int32)(unsafe.Add(a, _consts[18])) = cN
	if base.B2i32(bL == 0) == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cI = m.G1
	*(*int32)(unsafe.Add(a, uint32(cI+40))) = aF
	goto n
E:
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(cv+40))) = bw
	goto n
b:
	S = R
	goto s
a:
	O = d + 4
F:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	bP = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(P), base.Ui32(L)))
	if P != bP {
		goto F
	}
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(aH == Q) == Q {
		goto G
	}
H:
	w = 0
	if base.B2i32(bN == w)&base.B2i32(w <= P) != 0 {
		R = w
		goto b
	}
	bQ = base.AtomicNotify(m, O, int32(0), int32(1))
	R = w
	goto b
m:
	if aH != 0 {
		goto I
	}
J:
	aM = aK << 1 & (u << 29) >> 31 & 2147483647
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aN))) = K
	if K == aJ+124 {
		L = aM
		N = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K-4))) = aN
	L = aM
	N = v
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = d + 16
	goto J
G:
	*(*int32)(unsafe.Add(a, uint32(N)+80)) = 0
	goto H
t:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bR != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = c + 4472
	m.StepsLeft = b - 1
	aQ = Fn1044(m, U)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		aF = aQ
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if bX != 0 {
		goto M
	}
N:
	aq = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	bo = D & 128
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	bp = D & 15
	if bp == aq {
		as = aq
		at = aq
		goto e
	}
	bq = m.G1
	E = bq + 52
	cc = *(*int32)(unsafe.Add(a, uint32(E)+20))
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if cc != br&1073741823 {
		aw = 63
		goto f
	}
	if D&3 != 1 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if bs == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = bs - 1
	ax = 0
O:
	if ax != 0 {
		J = ax
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bw = Fn1044(m, cf)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3292)))
	if cg != 1 {
		goto g
	}
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+3292)) = uint8(ch)
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+3196))))
	if ci != 99 {
		goto g
	}
	cj = 15
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r)+3196)), uint32(cj))
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(ck)+68))
	cl = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ay)+1260)), base.Ui32(int32(2))))
	cm = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ay)+1276)), uint32(cm))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	bx = az + 24168
	m.StepsLeft = b - 1
	by = Fn1044(m, bx)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto P
	}
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(ct+40))) = by
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
K:
	T = 0
	aO = o
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+T)))
	bU = *(*int32)(unsafe.Add(a, _consts[26]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+324))
	m.StepsLeft = b - 1
	m.T0[bV].(func(*base.Module, int32))(m, bT)
	a = m.M
	b = m.StepsLeft
	aP = aO + 1
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aP) < uint32(bW) {
		T = T + 4
		aO = aP
		goto Q
	}
	goto L
M:
	aS = aR
	V = o
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aS)+108))
	p = *(*int32)(unsafe.Add(a, uint32(bY+V<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bZ == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+944))
	if aT != 0 {
		goto S
	}
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+960))
	if a8 != 0 {
		goto U
	}
V:
	ba = *(*int32)(unsafe.Add(a, uint32(p)+952))
	if ba == 0 {
		goto p
	}
	ag = ba
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	bb = A & 128
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	bc = A & 15
	if bc == ah {
		aj = ah
		ak = ah
		goto h
	}
	bd = m.G1
	B = bd + 52
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if b7 != be&1073741823 {
		an = 63
		goto i
	}
	if A&3 != 1 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if bf == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = bf - 1
	ao = 0
X:
	if ao != 0 {
		J = ao
		goto c
	}
	ap = -16128
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = ap + ag
	j = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i+16192))), uint32(j))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i+16196))), uint32(j))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i+16200))), uint32(j))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i+16204))), uint32(j))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i+16208))), uint32(j))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i+16212))), uint32(j))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i+16216))), uint32(j))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i+16220))), uint32(j))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i+16224))), uint32(j))
	bj = ap + 36
	if bj != 0 {
		ap = bj
		goto Y
	}
	m.StepsLeft = b - 1
	bk = Fn1044(m, U)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		aF = bk
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if bl != 0 {
		ag = bl
		goto W
	}
p:
	bm = V + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(bn)+112))
	if uint32(bm) < uint32(ca) {
		aS = bn
		V = bm
		goto R
	}
	goto N
S:
	aU = p + 944
	q = aT
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	aV = x & 128
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	aW = x & 15
	if aW == W {
		Y = W
		Z = W
		goto j
	}
	aX = m.G1
	y = aX + 52
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if b1 != aY&1073741823 {
		ac = 63
		goto k
	}
	if x&3 != 1 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if aZ == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = aZ - 1
	ad = 0
aa:
	if ad != 0 {
		J = ad
		goto c
	}
	ae = -16128
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = ae + q
	f = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e+16192))), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e+16196))), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e+16200))), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e+16204))), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e+16208))), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e+16212))), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e+16216))), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e+16220))), uint32(f))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e+16224))), uint32(f))
	a3 = ae + 36
	if a3 != 0 {
		ae = a3
		goto ab
	}
	m.StepsLeft = b - 1
	a4 = Fn1044(m, U)
	a = m.M
	b = m.StepsLeft
	if a4 != 0 {
		aF = a4
		goto d
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+28)))
	if b4 != 0 {
		goto ac
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if b5 != 0 {
		goto ad
	}
	a5 = aU
ae:
	a6 = a5
af:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 0 {
		q = a7
		goto Z
	}
	goto T
k:
	ad = ac
	goto aa
j:
	a2 = c + 4476
ag:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	b2 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(a2))), base.Ui32(aa), base.Ui32(Y)))
	if aa != b2 {
		goto ag
	}
	ab = 0
	if base.B2i32(aW == ab)|base.B2i32(aV == ab) == ab {
		goto ah
	}
ai:
	z = 0
	if base.B2i32(b0 == z)&base.B2i32(z <= aa) != 0 {
		ac = z
		goto k
	}
	b3 = base.AtomicNotify(m, a2, int32(0), int32(1))
	ac = z
	goto k
r:
	if aV != 0 {
		goto aj
	}
ak:
	a0 = aY << 1 & (x << 29) >> 31 & 2147483647
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(a1))) = X
	if X == aX+124 {
		Y = a0
		Z = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(X-4))) = a1
	Y = a0
	Z = y
	goto j
aj:
	*(*int32)(unsafe.Add(a, uint32(y)+80)) = c + 4488
	goto ak
ah:
	*(*int32)(unsafe.Add(a, uint32(Z)+80)) = 0
	goto ai
ac:
	a6 = aU
	goto af
ad:
	a5 = q + 12
	goto ae
U:
	af = -16128
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = af + a8
	h = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g+16192))), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g+16196))), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g+16200))), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g+16204))), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g+16208))), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g+16212))), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g+16216))), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g+16220))), uint32(h))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g+16224))), uint32(h))
	a9 = af + 36
	if a9 != 0 {
		af = a9
		goto al
	}
	goto V
i:
	ao = an
	goto X
h:
	bi = c + 4476
am:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	b8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bi))), base.Ui32(al), base.Ui32(aj)))
	if al != b8 {
		goto am
	}
	am = 0
	if base.B2i32(bc == am)|base.B2i32(bb == am) == am {
		goto an
	}
ao:
	C = 0
	if base.B2i32(b6 == C)&base.B2i32(C <= al) != 0 {
		an = C
		goto i
	}
	b9 = base.AtomicNotify(m, bi, int32(0), int32(1))
	an = C
	goto i
q:
	if bb != 0 {
		goto ap
	}
aq:
	bg = be << 1 & (A << 29) >> 31 & 2147483647
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ai
	if ai == bd+124 {
		aj = bg
		ak = B
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ai-4))) = bh
	aj = bg
	ak = B
	goto h
ap:
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = c + 4488
	goto aq
an:
	*(*int32)(unsafe.Add(a, uint32(ak)+80)) = 0
	goto ao
f:
	ax = aw
	goto O
e:
	bv = c + 4476
ar:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	cd = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bv))), base.Ui32(au), base.Ui32(as)))
	if au != cd {
		goto ar
	}
	av = 0
	if base.B2i32(bp == av)|base.B2i32(bo == av) == av {
		goto as
	}
at:
	F = 0
	if base.B2i32(cb == F)&base.B2i32(F <= au) != 0 {
		aw = F
		goto f
	}
	ce = base.AtomicNotify(m, bv, int32(0), int32(1))
	aw = F
	goto f
o:
	if bo != 0 {
		goto au
	}
av:
	bt = br << 1 & (D << 29) >> 31 & 2147483647
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ar
	if ar == bq+124 {
		as = bt
		at = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ar-4))) = bu
	as = bt
	at = E
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(E)+80)) = c + 4488
	goto av
as:
	*(*int32)(unsafe.Add(a, uint32(at)+80)) = 0
	goto at
g:
	m.StepsLeft = b
	return
aw:
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(cu+40))) = bD
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
P:
	l = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[29])))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[30]))))
	if l != 0 {
		goto ax
	}
	bz = 0
ay:
	aA = bz << 2
	aB = l + aA
	G = aB + aA
	if l == 0 {
		goto az
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1 < uint32(co) {
		H = l
		s = aB
		goto l
	}
	n = l + 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = n + aA
	if uint32(G) <= uint32(aC) {
		H = n
		s = aC
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(cp) < 2 {
		n = n + 4
		goto aA
	}
	H = n
	s = aC
l:
	if s != G {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	bD = Fn1046(m, bx)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		goto aw
	}
	goto g
ax:
	bz = int32(1) << (uint(32-cn) % 32)
	goto ay
az:
	H = 0
	s = aB
	goto l
aB:
	bA = H
	aD = s
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aD)))
	cr = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cq)+28)), uint32(cr))
	bB = 4
	t = aD + bB
	I = bA + bB
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(G) <= uint32(t) {
		goto aF
	}
	bC = 4
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cs) < 2 {
		t = t + bC
		I = I + bC
		goto aE
	}
aF:
	if t != G {
		bA = I
		aD = t
		goto aD
	}
	goto aC
u:
	bH = 0
	goto v
x:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto y
z:
	bL = 0
	goto A
C:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto D
}
func Fn4098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, ca, c, a1, a2, z, cb, cc, A, Y, Z, aa, cd, ce, ab, o int32
	var cf, ac, ad, cg, a3, ch, a4, B, ci, p, a5, C, cj, q, ck, cl int32
	var a6, cm, w, D, cn, co, E, ae, af, ag, cp, cq, ah, d, cr, ai int32
	var cs, aj, ct, ak, a7, cu, cv, al, a8, cw, a9, cx, ba, cy, bb, cz int32
	var cA, bc, bd, be, cB, cC, r, am, F, cD, cE, cF, bf, G, cG, cH int32
	var H, an, ao, ap, cI, cJ, aq, e, bg, ar, bh, bi, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, as, cS, cT, I, cU, cV, J, at, au, av, cW, cX int32
	var aw, bj, cY, K, cZ, c0, L, ax, ay, az, c1, c2, aA, bk, x, bl int32
	var g, bm, bn, k, bo, bp, bq, aB, N, s, c3, c4, br, c5, bs, c6 int32
	var c7, bt, c8, c9, da, aC, bu, db, bv, dc, bw, dd, bx, de, df, dg int32
	var dh, t, by, aD, O, di, dj, dk, bz, P, dl, dm, Q, aE, aF, aG int32
	var dn, do, aH, f, bA, aI, bB, bC, dp, dq, dr, ds, dt, du, dv, dw int32
	var aJ, dx, dy, R, dz, dA, S, aK, aL, aM, dB, dC, aN, bD, dD, T int32
	var dE, dF, U, aO, aP, aQ, dG, dH, aR, bE, y, bF, h, bG, bH, l int32
	var bI, bJ, bK, aS, V, u, dI, dJ, bL, dK, bM, dL, dM, bN, dN, dO int32
	var dP, aT, bO, dQ, bP, dR, bQ, dS, bR, dT, dU, dV, dW, dX, j, aU int32
	var bS, dY, dZ, bT, bU, aV, aW, bV, d0, d1, aX, aY, bW, bX, i, bY int32
	var bZ, n, b0, b1, b2, aZ, W, v, d2, d3, b3, d4, b4, d5, d6, b5 int32
	var d7, d8, d9, a0, b6, ea, b7, eb, b8, ec, b9, ed, ee, ef, eg int32
	_, _, _, _, _, _, _, _, _ = cy, cO, dd, df, dt, dS, dU, ec, ee
	X = 0
	ca = m.G0
	c = ca - 48
	m.G0 = c
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if base.B2i32(a1&144 == X)|base.B2i32(a1&1 == X) == X {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614520
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+1084))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	z = *(*int32)(unsafe.Add(a, uint32(a2)))
	cb = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if uint32(cb) <= 11 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Z = (0-Y)&7 + Y
	aa = Z + 12
	cd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if base.B2i32(uint32(cd) < uint32(aa))|base.B2i32(uint32(aa) < uint32(Y)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aa
	if Z != 0 {
		o = Z
		goto A
	}
d:
	m.StepsLeft = b - 1
	ce = Fn2611(m, z, 12)
	a = m.M
	b = m.StepsLeft
	ab = ce
B:
	if ab == 0 {
		goto C
	}
	o = ab
A:
	cf = *(*int32)(unsafe.Add(a, uint32(c+44)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad < ac {
		goto D
	}
	a3 = 0
E:
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	ch = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4079(m, 119, o, 1, ch)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a4 == -1 {
		goto F
	}
	p = a4
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a5 == -1 {
		goto H
	}
	q = a5
I:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(cl)
	a6 = 5
	cm = m.G0
	w = cm - 16
	m.G0 = w
	D = *(*int32)(unsafe.Add(a, uint32(ck)))
	cn = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if uint32(cn) <= 47 {
		goto J
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E)+4))
	af = (0-ae)&7 + ae
	ag = af + 48
	cp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(cp) < uint32(ag))|base.B2i32(uint32(ag) < uint32(ae)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	if af != 0 {
		d = af
		goto f
	}
e:
	m.StepsLeft = b - 1
	cq = Fn2611(m, D, 48)
	a = m.M
	b = m.StepsLeft
	ah = cq
K:
	if ah != 0 {
		d = ah
		goto f
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	cc = Fn2612(m, z, 12)
	a = m.M
	b = m.StepsLeft
	ab = cc
	goto B
D:
	m.StepsLeft = b - 1
	cg = Fn4037(m, cf, ac)
	a = m.M
	b = m.StepsLeft
	a3 = cg
	goto E
F:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 65535 <= B {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B + 1
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	p = B
	goto G
L:
	ci = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ci)
	goto M
H:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 65535 <= C {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C + 1
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	q = C
	goto I
N:
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(cj)
	goto O
P:
	ak = 1
	a7 = base.B2i32(l2 != a6)
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if cu == 1 {
		goto R
	}
S:
	r = c + 24
	am = ak & 1
	F = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(am)
	if am != 0 {
		goto T
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if uint32(cG) <= 59 {
		goto U
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ao = (0-an)&7 + an
	ap = ao + 60
	cI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(uint32(cI) < uint32(ap))|base.B2i32(uint32(ap) < uint32(an)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ap
	if ao != 0 {
		e = ao
		goto V
	}
g:
	m.StepsLeft = b - 1
	cJ = Fn2611(m, G, 60)
	a = m.M
	b = m.StepsLeft
	aq = cJ
W:
	if aq == 0 {
		goto X
	}
	e = aq
V:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bg
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cF)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = bg
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 2
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = 25407728
	ar = e
Y:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ar
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	if bh == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4053(m, bi, ar)
	a = m.M
	b = m.StepsLeft
h:
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if cK == 1 {
		goto Z
	}
aa:
	as = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	I = *(*int32)(unsafe.Add(a, uint32(as)))
	cU = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(cU) <= 15 {
		goto ab
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(J)+4))
	au = (0-at)&7 + at
	av = au + 16
	cW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if base.B2i32(uint32(cW) < uint32(av))|base.B2i32(uint32(av) < uint32(at)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = av
	if au != 0 {
		bj = au
		goto ac
	}
i:
	m.StepsLeft = b - 1
	cX = Fn2611(m, I, 16)
	a = m.M
	b = m.StepsLeft
	aw = cX
ad:
	if aw == 0 {
		goto ae
	}
	bj = aw
ac:
	m.StepsLeft = b - 1
	cY = Fn4155(m, bj, as, o, 0)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(as)))
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if uint32(cZ) <= 51 {
		goto af
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ay = (0-ax)&7 + ax
	az = ay + 52
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if base.B2i32(uint32(c1) < uint32(az))|base.B2i32(uint32(az) < uint32(ax)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = az
	if ay != 0 {
		bk = ay
		goto ag
	}
j:
	m.StepsLeft = b - 1
	c2 = Fn2611(m, K, 52)
	a = m.M
	b = m.StepsLeft
	aA = c2
ah:
	if aA == 0 {
		goto ai
	}
	bk = aA
ag:
	m.StepsLeft = b - 1
	x = Fn4035(m, bk, cY, 1, cS, cT)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	if bl == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(bl)))
	if g == 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bm == 0 {
		goto aj
	}
	k = bm
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(x) < uint32(bo) {
		goto ak
	}
	if uint32(x) <= uint32(bo) {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bq != 0 {
		k = bq
		goto k
	}
	aB = k
	N = k + 4
m:
	m.StepsLeft = b - 1
	s = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cr = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+44)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d))) = 25407544
	m.StepsLeft = b - 1
	ct = Fn3993(m, ai, w+12, w+8)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(aj)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ct
	m.G0 = w + 16
	goto P
J:
	m.StepsLeft = b - 1
	co = Fn2612(m, D, 48)
	a = m.M
	b = m.StepsLeft
	ah = co
	goto K
am:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	if bX == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(bX)))
	if i == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bY == 0 {
		goto an
	}
	n = bY
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(d) < uint32(b0) {
		goto ao
	}
	if uint32(d) <= uint32(b0) {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b2 != 0 {
		n = b2
		goto n
	}
	aZ = n
	W = n + 4
p:
	m.StepsLeft = b - 1
	v = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	al = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	a8 = 0
	cw = *(*int32)(unsafe.Add(a, uint32(al)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(cw)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if a8 < cx {
		goto aq
	}
ar:
	m.StepsLeft = b - 1
	cA = Fn3887(m, a9, 8628484, 11)
	a = m.M
	b = m.StepsLeft
	bc = ak & 1
	if bc != 0 {
		goto as
	}
	bd = 8532751
at:
	if bc != 0 {
		goto au
	}
	be = 9
av:
	m.StepsLeft = b - 1
	cB = Fn3887(m, cA, bd, be)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cC = Fn3887(m, cB, 8396513, 18)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3986(m, cC)
	a = m.M
	b = m.StepsLeft
	goto S
aq:
	ba = a8
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cy = Fn3887(m, a9, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	bb = ba + 1
	cz = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bb < cz {
		ba = bb
		goto aw
	}
	goto ar
as:
	bd = 8523192
	goto at
au:
	be = 10
	goto av
X:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	m.StepsLeft = b - 1
	cE = Fn4005(m, p, q, F, F, l1, cD)
	a = m.M
	b = m.StepsLeft
	ar = cE
	goto Y
U:
	m.StepsLeft = b - 1
	cH = Fn2612(m, G, 60)
	a = m.M
	b = m.StepsLeft
	aq = cH
	goto W
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	m.StepsLeft = b - 1
	cN = Fn4127(m, cM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cO = Fn3887(m, cN, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	Fn4070(m, cQ, cR)
	a = m.M
	b = m.StepsLeft
	goto aa
ai:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	cV = Fn2612(m, I, 16)
	a = m.M
	b = m.StepsLeft
	aw = cV
	goto ad
af:
	m.StepsLeft = b - 1
	c0 = Fn2612(m, K, 52)
	a = m.M
	b = m.StepsLeft
	aA = c0
	goto ah
a:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if c9 == 1 {
		goto ax
	}
ay:
	t = c + 4
	by = a7 & 1
	m.StepsLeft = b - 1
	aD = Fn4100(m, r, l0, x)
	a = m.M
	b = m.StepsLeft
	O = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aD
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(by)
	if by != 0 {
		goto az
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	bz = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	P = *(*int32)(unsafe.Add(a, uint32(bz)))
	dl = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if uint32(dl) <= 59 {
		goto aA
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q == 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aF = (0-aE)&7 + aE
	aG = aF + 60
	dn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if base.B2i32(uint32(dn) < uint32(aG))|base.B2i32(uint32(aG) < uint32(aE)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aG
	if aF != 0 {
		f = aF
		goto aB
	}
q:
	m.StepsLeft = b - 1
	do = Fn2611(m, P, 60)
	a = m.M
	b = m.StepsLeft
	aH = do
aC:
	if aH == 0 {
		goto aD
	}
	f = aH
aB:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bA
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = bA
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 2
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = 25407728
	aI = f
aE:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aI
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	if bB == 0 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4053(m, bC, aI)
	a = m.M
	b = m.StepsLeft
r:
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if dp == 1 {
		goto aF
	}
aG:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	R = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dz = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if uint32(dz) <= 15 {
		goto aH
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if S == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aL = (0-aK)&7 + aK
	aM = aL + 16
	dB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if base.B2i32(uint32(dB) < uint32(aM))|base.B2i32(uint32(aM) < uint32(aK)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aM
	if aL != 0 {
		bD = aL
		goto aI
	}
s:
	m.StepsLeft = b - 1
	dC = Fn2611(m, R, 16)
	a = m.M
	b = m.StepsLeft
	aN = dC
aJ:
	if aN == 0 {
		goto aK
	}
	bD = aN
aI:
	m.StepsLeft = b - 1
	dD = Fn4155(m, bD, aJ, o, 0)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dE = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if uint32(dE) <= 51 {
		goto aL
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if U == 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aP = (0-aO)&7 + aO
	aQ = aP + 52
	dG = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if base.B2i32(uint32(dG) < uint32(aQ))|base.B2i32(uint32(aQ) < uint32(aO)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aQ
	if aP != 0 {
		bE = aP
		goto aM
	}
t:
	m.StepsLeft = b - 1
	dH = Fn2611(m, T, 52)
	a = m.M
	b = m.StepsLeft
	aR = dH
aN:
	if aR == 0 {
		goto aO
	}
	bE = aR
aM:
	m.StepsLeft = b - 1
	y = Fn4035(m, bE, dD, 0, dx, dy)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	if bF == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(bF)))
	if h == 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bG == 0 {
		goto aP
	}
	l = bG
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(y) < uint32(bI) {
		goto aQ
	}
	if uint32(y) <= uint32(bI) {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bK != 0 {
		l = bK
		goto u
	}
	aS = l
	V = l + 4
w:
	m.StepsLeft = b - 1
	u = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto a
aj:
	bn = g + 4
	aB = bn
	N = bn
	goto m
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if bp != 0 {
		k = bp
		goto k
	}
	aB = k
	N = k
	goto m
al:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	br = *(*int32)(unsafe.Add(a, uint32(c4)))
	if br != 0 {
		goto aS
	}
	bs = s
aT:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	Fn3977(m, c6, bs)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c7 + bt
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c8 + bt
	goto l
aS:
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	bs = c5
	goto aT
ax:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	aC = *(*int32)(unsafe.Add(a, uint32(da)+16))
	bu = 0
	db = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(db)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bu < dc {
		goto aU
	}
aV:
	m.StepsLeft = b - 1
	df = Fn3887(m, bv, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	m.StepsLeft = b - 1
	Fn4070(m, dh, x)
	a = m.M
	b = m.StepsLeft
	goto ay
aU:
	bw = bu
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dd = Fn3887(m, bv, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	bx = bw + 1
	de = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bx < de {
		bw = bx
		goto aW
	}
	goto aV
aD:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
az:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	m.StepsLeft = b - 1
	dj = Fn4005(m, p, q, O, O, aD, di)
	a = m.M
	b = m.StepsLeft
	aI = dj
	goto aE
aA:
	m.StepsLeft = b - 1
	dm = Fn2612(m, P, 60)
	a = m.M
	b = m.StepsLeft
	aH = dm
	goto aC
aF:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+16))
	m.StepsLeft = b - 1
	ds = Fn4127(m, dr)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dt = Fn3887(m, ds, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	Fn4070(m, dv, dw)
	a = m.M
	b = m.StepsLeft
	goto aG
aO:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	dA = Fn2612(m, R, 16)
	a = m.M
	b = m.StepsLeft
	aN = dA
	goto aJ
aL:
	m.StepsLeft = b - 1
	dF = Fn2612(m, T, 52)
	a = m.M
	b = m.StepsLeft
	aR = dF
	goto aN
c:
	dO = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if dO == 1 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	dX = Fn4100(m, t, l0, y)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aU < bS {
		goto aZ
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bT = 1
	bU = bS<<(uint(bT)%32) | bT
	m.StepsLeft = b - 1
	aV = Fn11164(m, dZ, bU, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < aW {
		goto a0
	}
	aX = aW
a1:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aX + 1
	aY = aV + aX<<3
a2:
	*(*int32)(unsafe.Add(a, uint32(aY))) = dX
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bW
	if am != 0 {
		ak = bW
		a7 = base.B2i32(l2 == a6)
		goto Q
	}
	goto am
v:
	goto c
aP:
	bH = h + 4
	aS = bH
	V = bH
	goto w
aQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bJ != 0 {
		l = bJ
		goto u
	}
	aS = l
	V = l
	goto w
aR:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = dI
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if bL != 0 {
		goto a3
	}
	bM = u
a4:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn3977(m, dL, bM)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dM + bN
	dN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dN + bN
	goto v
a3:
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	dK = *(*int32)(unsafe.Add(a, uint32(V)))
	bM = dK
	goto a4
aX:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	aT = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	bO = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if bO < dR {
		goto a5
	}
a6:
	m.StepsLeft = b - 1
	dU = Fn3887(m, bP, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	m.StepsLeft = b - 1
	Fn4070(m, dW, y)
	a = m.M
	b = m.StepsLeft
	goto aY
a5:
	bQ = bO
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dS = Fn3887(m, bP, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	bR = bQ + 1
	dT = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if bR < dT {
		bQ = bR
		goto a7
	}
	goto a6
aZ:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aU + 1
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = dY + aU<<3
	goto a2
a0:
	bV = aW << 3
	if bV != 0 {
		goto a8
	}
a9:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = d1
	goto a1
a8:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, aV, d0, bV)
	goto a9
b:
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if d8 == 1 {
		goto ba
	}
bb:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
o:
	goto b
an:
	bZ = i + 4
	aZ = bZ
	W = bZ
	goto p
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b1 != 0 {
		n = b1
		goto n
	}
	aZ = n
	W = n
	goto p
ap:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = d2
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	b3 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if b3 != 0 {
		goto bc
	}
	b4 = v
bd:
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn3977(m, d5, b4)
	a = m.M
	b = m.StepsLeft
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d6 + b5
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d7 + b5
	goto o
bc:
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	d4 = *(*int32)(unsafe.Add(a, uint32(W)))
	b4 = d4
	goto bd
ba:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	a0 = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	b6 = 0
	ea = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	eb = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if b6 < eb {
		goto be
	}
x:
	m.StepsLeft = b - 1
	ee = Fn3887(m, b7, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	m.StepsLeft = b - 1
	Fn4070(m, eg, d)
	a = m.M
	b = m.StepsLeft
	goto bb
be:
	b8 = b6
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ec = Fn3887(m, b7, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	b9 = b8 + 1
	ed = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if b9 < ed {
		b8 = b9
		goto bf
	}
	goto x
	goto x
}
func Fn4278(m *base.Module, l0 int32, l1 int32) {
	var bx uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, I, aF, by, bz, J, bA, j, bB, bC, K, aG, bD, bE, L, N int32
	var bF, bG, aH, aI, bH, aJ, aK, aL, aM, aN, o, bI, bJ, aO, O, aP int32
	var bK, aQ, bL, f, bM, bN, bO, bP, bQ, bR, aR, bS, bT, bU, bV, bW int32
	var bX, P, p, aS, bY, aT, aU, q, bZ, aV, aW, aX, aY, Q, R, S int32
	var b0, T, b1, U, r, b2, V, W, b3, b4, aZ, a0, b5, b6, a1, b7 int32
	var b8, a2, b9, ca, cb, cc, X, cd, ce, a3, cf, cg, a4, a5, ch, ci int32
	var a6, cj, ck, a7, cl, cm, cn, co, Y, cp, cq, a8, cr, a9, s, Z int32
	var ba, aa, cs, ct, cu, ab, cv, t, u, bb, cw, v, bc, bd, ac, cx int32
	var w, x, be, y, bf, cy, i, z, d, ad, bg, cz, cA, bh, bi, ae int32
	var af, bj, cB, cC, ag, A, cD, cE, B, ah, ai, aj, cF, cG, ak, bk int32
	var cH, k, cI, bl, cJ, cK, bm, al, bn, cL, bo, bp, C, cM, cN, D int32
	var am, an, ao, cO, cP, ap, l, E, cQ, cR, F, aq, ar, as, cS, cT int32
	var at, bq, c, au, br, bs, cU, av, aw, cV, n, G, cW, cX, H, ax int32
	var ay, az, cY, cZ, aA, aB, bt, bu, c0, bv, bw, c1, c2, g, aC, c3 int32
	var c4, h, aD, c5 int32
	var aE int64
	_, _, _, _, _, _, _, _, _, _ = bE, bI, bV, bX, b2, cd, cf, cp, cr, cx
	e = l1
	I = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if base.B2i32(aF&144 == I)|base.B2i32(aF&1 == I) != 0 {
		goto e
	}
	by = base.AtomicLoad32_8u(m, int32(25953484), int32(0))
	if by&1 != 0 {
		goto a
	}
	bz = 25953484
	J = 0
	bA = m.G0
	j = bA - 32
	m.G0 = j
	bB = base.AtomicLoad32_8u(m, bz, J)
	if bB == J {
		goto m
	}
	aH = J
n:
	m.G0 = j + 32
	if aH == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn933(m, 25953304)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto o
	}
	aJ = 0
	base.MemoryFill(m, int32(25953328), aJ, int32(156))
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, _consts[32]))
	if aK == aJ {
		goto p
	}
	aM = aK
q:
	aN = *(*int32)(unsafe.Add(a, _consts[33]))
	if aN == 32 {
		goto r
	}
	aO = aM
	O = aN
s:
	*(*int32)(unsafe.Add(a, _consts[33])) = O + 1
	aP = aO + O<<2
	*(*int32)(unsafe.Add(a, uint32(aP+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = 2288
t:
	m.StepsLeft = b - 1
	Fn1030(m, 25948584)
	a = m.M
	b = m.StepsLeft
	bK = 25953484
	aQ = 0
	bL = m.G0
	f = bL - 48
	m.G0 = f
	bM = 1
	base.AtomicStore32_8(m, bK, aQ, bM)
	m.StepsLeft = b - 1
	bN = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bN == aQ {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, f+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bo == 0 {
		goto v
	}
	c = bo
w:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au < br {
		goto x
	}
	av = 1
	aw = br<<(uint(av)%32) | av
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = aw << (uint(av) % 32)
	if 0 <= n|aw {
		goto y
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if bf == 0 {
		goto e
	}
	cy = m.G0
	i = cy - 16
	m.G0 = i
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	m.StepsLeft = b - 1
	d = Fn3993(m, z, i+8, i+12)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad < bg {
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = 1
	bi = bg<<(uint(bh)%32) | bh
	m.StepsLeft = b - 1
	ae = Fn4037(m, cA, bi)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < af {
		goto A
	}
	ag = af
B:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag + 1
	*(*int64)(unsafe.Add(a, uint32(ae+ag<<3))) = base.I64_extend_i32_u(e) * 4294967297
C:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	cD = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if uint32(cD) <= 15 {
		goto D
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ai = (0-ah)&7 + ah
	aj = ai + 16
	cF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if base.B2i32(uint32(cF) < uint32(aj))|base.B2i32(uint32(aj) < uint32(ah)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aj
	if ai != 0 {
		bk = ai
		goto E
	}
g:
	m.StepsLeft = b - 1
	cG = Fn2611(m, A, 16)
	a = m.M
	b = m.StepsLeft
	ak = cG
F:
	if ak == 0 {
		goto G
	}
	bk = ak
E:
	m.StepsLeft = b - 1
	cH = Fn4155(m, bk, z, d, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4274(m, l0)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cI == bl {
		goto H
	}
	bm = bl
I:
	al = bm + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = al
	if al != 0 {
		goto J
	}
	bn = 0
	m.StepsLeft = b - 1
	Fn10874(m, bn, bn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if e < cv {
		y = I
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	u = t - 1
	bb = 2
	if base.B2i32(t == bb)|base.B2i32(t < bb) != 0 {
		y = u
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ab+t<<2-8)))
	if cw <= e {
		y = u
		goto b
	}
	v = int32(uint32(u) >> 1)
	bc = 0
	bd = u
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab+v<<2)))
	cx = base.B2i32(e < ac)
	if e < ac {
		goto M
	}
	w = v
N:
	if e < ac {
		goto O
	}
	x = bd
P:
	be = int32(uint32(w+x) >> 1)
	if w != be {
		v = be
		bc = w
		bd = x
		goto L
	}
	y = x
b:
	bf = y & 1
	goto f
Q:
	a9 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a9 == 0 {
		goto R
	}
	aa = a9
S:
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	m.StepsLeft = b - 1
	cu = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, aa, e)
	a = m.M
	b = m.StepsLeft
	bf = cu
	goto f
a:
	m.StepsLeft = b - 1
	aR = Fn1044(m, 25953304)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		goto T
	}
	b4 = m.G1
	aZ = 40
	*(*int32)(unsafe.Add(a, uint32(b4+aZ))) = aR
	a0 = 8530256
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+aZ)))
	m.StepsLeft = b - 1
	a1 = Fn927(m, b6)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, _consts[17]))
	if b7 < 0 {
		goto U
	}
	m.StepsLeft = b - 1
	b8 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a2 = b8
V:
	b9 = *(*int32)(unsafe.Add(a, _consts[18]))
	ca = *(*int32)(unsafe.Add(a, _consts[19]))
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if cb == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	cc = Fn1018(m, a0)
	a = m.M
	b = m.StepsLeft
	X = 25925896
	m.StepsLeft = b - 1
	cd = Fn985(m, a0, cc, 1, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, X)
	a = m.M
	b = m.StepsLeft
W:
	m.StepsLeft = b - 1
	ce = Fn1018(m, a1)
	a = m.M
	b = m.StepsLeft
	a3 = 25925896
	m.StepsLeft = b - 1
	cf = Fn985(m, a1, ce, 1, a3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[19])) = ca
	*(*int32)(unsafe.Add(a, _consts[18])) = b9
	if base.B2i32(a2 == 0) == 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, j)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, j+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	bC = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto aa
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if K&2 != 0 {
		goto ab
	}
	N = K
ac:
	if N != 1 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	bG = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bG != 0 {
		goto Z
	}
	aH = base.B2i32(N != 1)
	goto n
ab:
	aG = K
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = aG | 4
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(bD)
	m.StepsLeft = b - 1
	bE = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if L&2 != 0 {
		aG = L
		goto af
	}
	N = L
	goto ac
ad:
	bF = 2
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(bF)
	goto ae
o:
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(bH+40))) = aI
	m.StepsLeft = b - 1
	Fn990(m, 8530056)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605919
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aL = 25948596
	*(*int32)(unsafe.Add(a, _consts[32])) = aL
	aM = aL
	goto q
r:
	m.StepsLeft = b - 1
	o = Fn1063(m, 260, 1)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto t
	}
	bI = 25948588
	bJ = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	*(*int32)(unsafe.Add(a, _consts[32])) = o
	aO = o
	O = 0
	goto s
ag:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, f)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, f+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	bP = 1
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(bP)
	m.StepsLeft = b - 1
	bQ = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if bQ != 0 {
		goto ah
	}
	if bO&4 != 0 {
		goto ai
	}
aj:
	m.G0 = f + 48
	goto a
ai:
	m.StepsLeft = b - 1
	bR = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		goto ag
	}
	goto aj
ak:
	cg = m.G1
	a4 = 40
	*(*int32)(unsafe.Add(a, uint32(cg+a4))) = W
	a5 = 8530192
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch+a4)))
	m.StepsLeft = b - 1
	a6 = Fn927(m, ci)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, _consts[17]))
	if cj < 0 {
		goto al
	}
	m.StepsLeft = b - 1
	ck = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	a7 = ck
am:
	cl = *(*int32)(unsafe.Add(a, _consts[18]))
	cm = *(*int32)(unsafe.Add(a, _consts[19]))
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if cn == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	co = Fn1018(m, a5)
	a = m.M
	b = m.StepsLeft
	Y = 25925896
	m.StepsLeft = b - 1
	cp = Fn985(m, a5, co, 1, Y)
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
an:
	m.StepsLeft = b - 1
	cq = Fn1018(m, a6)
	a = m.M
	b = m.StepsLeft
	a8 = 25925896
	m.StepsLeft = b - 1
	cr = Fn985(m, a6, cq, 1, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[19])) = cm
	*(*int32)(unsafe.Add(a, _consts[18])) = cl
	if base.B2i32(a7 == 0) == 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bS == 0 {
		goto aq
	}
ar:
	bX = 25953304
	P = 0
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	aS = p & 128
	bY = *(*int32)(unsafe.Add(a, _consts[38]))
	aT = p & 15
	if aT == P {
		R = P
		S = P
		goto c
	}
	aU = m.G1
	q = aU + 52
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aV = *(*int32)(unsafe.Add(a, _consts[39]))
	if bZ != aV&1073741823 {
		V = 63
		goto d
	}
	if p&3 != 1 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, _consts[40]))
	if aW == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = aW - 1
	W = 0
as:
	if W != 0 {
		goto ak
	}
	b3 = 25953328
	goto Q
aq:
	aE = 0
	*(*int64)(unsafe.Add(a, _consts[34])) = aE
	*(*int64)(unsafe.Add(a, _consts[41])) = 4294967321
	*(*int32)(unsafe.Add(a, _consts[42])) = 25953380
	*(*int32)(unsafe.Add(a, _consts[43])) = 25808120
	bT = 25953328
	*(*int32)(unsafe.Add(a, _consts[44])) = 25808064
	*(*int64)(unsafe.Add(a, _consts[45])) = aE
	*(*int64)(unsafe.Add(a, _consts[46])) = aE
	*(*int64)(unsafe.Add(a, _consts[47])) = 4785074604081152
	bU = 0
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(bU)
	m.StepsLeft = b - 1
	bV = Fn8705(m, bT)
	a = m.M
	b = m.StepsLeft
	bW = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(bW)
	goto ar
d:
	W = V
	goto as
c:
	b0 = 25953308
at:
	bx++
	if bx&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, _consts[39]))
	b1 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[39])), base.Ui32(T), base.Ui32(R)))
	if T != b1 {
		goto at
	}
	U = 0
	if base.B2i32(aT == U)|base.B2i32(aS == U) == U {
		goto au
	}
av:
	r = 0
	if base.B2i32(bY == r)&base.B2i32(r <= T) != 0 {
		V = r
		goto d
	}
	b2 = base.AtomicNotify(m, b0, int32(0), int32(1))
	V = r
	goto d
h:
	if aS != 0 {
		goto aw
	}
ax:
	aX = aV << 1 & (p << 29) >> 31 & 2147483647
	aY = *(*int32)(unsafe.Add(a, _consts[49]))
	Q = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(aY))) = Q
	if Q == aU+124 {
		R = aX
		S = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Q-4))) = aY
	R = aX
	S = q
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = 25953320
	goto ax
au:
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = 0
	goto av
U:
	a2 = 0
	goto V
X:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto Y
al:
	a7 = 0
	goto am
ao:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ap
R:
	s = b3
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if Z == 0 {
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if ba == 0 {
		s = Z + 4
		goto ay
	}
	aa = ba
	goto S
M:
	w = bc
	goto N
O:
	x = v
	goto P
az:
	m.StepsLeft = b
	return
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad + 1
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(cz+ad<<3))) = base.I64_extend_i32_u(e) * 4294967297
	goto C
A:
	bj = af << 3
	if bj != 0 {
		goto aA
	}
aB:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = cC
	goto B
aA:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, ae, cB, bj)
	goto aB
G:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	cE = Fn2612(m, A, 16)
	a = m.M
	b = m.StepsLeft
	ak = cE
	goto F
J:
	cL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(cL+al<<2-4))) = cH
	m.G0 = i + 16
	goto az
aC:
	m.StepsLeft = b - 1
	Fn6691(m, 8487058)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	cJ = Fn4275(m, k)
	a = m.M
	b = m.StepsLeft
	if cJ == 0 {
		goto aC
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = cK
	goto I
aD:
	c4 = m.G0
	h = c4 - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8398187
	aD = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, aD, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	c5 = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Fn973(m, c5, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = aD
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	c2 = m.G0
	g = c2 - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8402548
	aC = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, aC, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	c3 = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Fn973(m, c3, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = aC
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(bp)))
	cM = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if uint32(cM) <= 11 {
		goto aF
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)+4))
	an = (0-am)&7 + am
	ao = an + 12
	cO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if base.B2i32(uint32(cO) < uint32(ao))|base.B2i32(uint32(ao) < uint32(am)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ao
	if an != 0 {
		l = an
		goto aG
	}
i:
	m.StepsLeft = b - 1
	cP = Fn2611(m, C, 12)
	a = m.M
	b = m.StepsLeft
	ap = cP
aH:
	if ap == 0 {
		goto aE
	}
	l = ap
aG:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 17179869184
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if uint32(cQ) <= 7 {
		goto aI
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ar = (0-aq)&7 + aq
	as = ar + 8
	cS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(cS) < uint32(as))|base.B2i32(uint32(as) < uint32(aq)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = as
	if ar != 0 {
		bq = ar
		goto aJ
	}
j:
	m.StepsLeft = b - 1
	cT = Fn2611(m, E, 8)
	a = m.M
	b = m.StepsLeft
	at = cT
aK:
	if at == 0 {
		goto aD
	}
	bq = at
aJ:
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	c = l
	goto w
aF:
	m.StepsLeft = b - 1
	cN = Fn2612(m, C, 12)
	a = m.M
	b = m.StepsLeft
	ap = cN
	goto aH
aI:
	m.StepsLeft = b - 1
	cR = Fn2612(m, E, 8)
	a = m.M
	b = m.StepsLeft
	at = cR
	goto aK
x:
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + bs
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint16)(unsafe.Add(a, uint32(cU+au<<(uint(bs)%32)))) = uint16(e)
	m.StepsLeft = b
	return
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv + bw
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint16)(unsafe.Add(a, uint32(c1+bv<<(uint(bw)%32)))) = uint16(e)
	m.StepsLeft = b
	return
aM:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if uint32(cW) < uint32(n) {
		goto aN
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ay = (0-ax)&7 + ax
	az = ay + n
	cY = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if base.B2i32(uint32(cY) < uint32(az))|base.B2i32(uint32(az) < uint32(ax)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = az
	if ay != 0 {
		aB = ay
		goto aO
	}
k:
	m.StepsLeft = b - 1
	cZ = Fn2611(m, G, n)
	a = m.M
	b = m.StepsLeft
	aA = cZ
aP:
	if aA == 0 {
		goto aM
	}
	aB = aA
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bt <= 0 {
		goto l
	}
	bu = bt << 1
	if bu == 0 {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, aB, c0, bu)
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	goto aL
aN:
	m.StepsLeft = b - 1
	cX = Fn2612(m, G, n)
	a = m.M
	b = m.StepsLeft
	aA = cX
	goto aP
}
func Fn4831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, l, c, n, N, O, P, o, Q, R, S, p, T, U, f, V int32
	var W, X, q, Y, Z, aa, ab, ac, r, d, s, ad, ae, af, t, ag int32
	var ah, ai, g, e, aj, ak, u, al, am, an, v, ao, ap, h, aq, ar int32
	var as, w, at, au, av, aw, ax, ay, az, aA, aB, aC, x, aD, aE, aF int32
	var aG, y, aH, aI, z, aJ, aK, aL, A, aM, aN, i, aO, aP, aQ, B int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, C, a1, a2, a3, D, a4 int32
	var a5, a6, E, a7, a8, a9, F, ba, bb, j, bc, bd, be, G, bf, bg int32
	var bh, bi, bj, bk, bl, H, bm, I, bn, J, bo, bp, k, bq, br, bs int32
	var K, bt, bu, bv, bw, bx, by int32
	L = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	l = L - 2
	if l < 256 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613440
	base.Wasm_trap_unreachable()
	for {
	}
a:
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(by)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(d)
	m.StepsLeft = b
	return
b:
	c = l1 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n == N {
		goto c
	}
	o = n
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = 107
	*(*uint8)(unsafe.Add(a, uint32(o+Q))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = p
	f = p
e:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if V == f {
		goto f
	}
	q = f
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(q+Y))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aa + 1
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = ac + r
	d = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = d + r
	m.StepsLeft = b - 1
	Fn4706(m, l1, d)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if s == ad {
		goto i
	}
	t = s
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(t+ag))) = uint8(l)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ah + 1
k:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	switch l2 - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if e == g {
		goto n
	}
	H = e
o:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(H+bm))) = uint8(I)
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	J = bn + I
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = J
	k = J
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bq == k {
		goto q
	}
	K = k
r:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(K+bt))) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bv + 1
s:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = bx + 1
	m.StepsLeft = b - 1
	Fn4706(m, l1, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
t:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = U
	goto e
c:
	m.StepsLeft = b - 1
	O = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = P
	goto d
u:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(ab)
	goto h
f:
	m.StepsLeft = b - 1
	W = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = X
	goto g
v:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(ai)
	goto k
i:
	m.StepsLeft = b - 1
	ae = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = af
	goto j
m:
	if e == g {
		goto w
	}
	z = e
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(z+aJ))) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	A = aL + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	i = A
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aO == i {
		goto z
	}
	B = i
A:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aR))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aT + 1
B:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = aV + 1
	m.StepsLeft = b - 1
	Fn4706(m, l1, d)
	a = m.M
	b = m.StepsLeft
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+336)))
	if aW == 0 {
		goto C
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	C = a0
D:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+306)))
	if a1 == 1 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn11171(m, l1, d, 0, 25)
	a = m.M
	b = m.StepsLeft
F:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if D == a4 {
		goto G
	}
	E = D
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a8 = 98
	*(*uint8)(unsafe.Add(a, uint32(E+a7))) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	F = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = F
	j = F
I:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bc == j {
		goto J
	}
	G = j
K:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(G+bf))) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bh + 1
L:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = bj + 1
	m.StepsLeft = b - 1
	Fn4706(m, l1, d)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	if e == g {
		goto M
	}
	u = e
N:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(u+al))) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = an + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = v
	h = v
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aq == h {
		goto P
	}
	w = h
Q:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(w+at))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = av + 1
R:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = ax + 1
	m.StepsLeft = b - 1
	Fn4706(m, l1, d)
	a = m.M
	b = m.StepsLeft
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+336)))
	if ay == 0 {
		goto S
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	x = aC
T:
	aD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 25454128 {
		goto U
	}
	y = 11
V:
	m.StepsLeft = b - 1
	Fn11171(m, l1, d, y, 25)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11171(m, l1, d, 20, 99)
	a = m.M
	b = m.StepsLeft
	goto a
W:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = ap
	goto O
M:
	m.StepsLeft = b - 1
	aj = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = ak
	goto N
X:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(aw)
	goto R
P:
	m.StepsLeft = b - 1
	ar = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = as
	goto Q
S:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	x = az
	goto T
U:
	y = 10
	goto V
Y:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	i = aN
	goto y
w:
	m.StepsLeft = b - 1
	aH = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto Y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	z = aI
	goto x
Z:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(aU)
	goto B
z:
	m.StepsLeft = b - 1
	aP = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	B = aQ
	goto A
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	C = aX
	goto D
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	Fn11169(m, l1, d, a3, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	goto F
aa:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = bb
	goto I
G:
	m.StepsLeft = b - 1
	a5 = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto aa
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	E = a6
	goto H
ab:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(bi)
	goto L
J:
	m.StepsLeft = b - 1
	bd = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto ab
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = be
	goto K
ac:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = bp
	goto p
n:
	m.StepsLeft = b - 1
	bk = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto ac
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = bl
	goto o
ad:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+60)) = uint8(bw)
	goto s
q:
	m.StepsLeft = b - 1
	br = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto ad
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = bs
	goto r
}
func Fn5126(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var Y, Z, i, o, l, z, A, B, p, v, aa, C, D, E, F, q int32
	var w, ab, G, H, I, g, c, J, ac, ad, ae, af, K, s, L, b int32
	var d, x, ag, ah, ai, N, O, aj, ak, P, Q, R, al, S, t, T int32
	var h, am, U, an int32
	var r, u, f, j, y, V, n, k, ao, W, X int64
	_, _ = ag, aj
	Y = 0
	Z = m.G0
	i = Z - 16
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	u = int64(uint64(r) >> 32)
	o = base.I32_wrap_i64(u)
	l = base.I32_wrap_i64(r)
	if u != 2 {
		goto i
	}
	if uint64(r) < 8589934592 {
		goto c
	}
	p = 2
j:
	v = 0
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v+l))))
	if 26 <= uint32((aa-97)&255) {
		goto c
	}
	C = v + 1
	if C != p {
		v = C
		goto k
	}
	if p != 0 {
		goto l
	}
m:
	D = p + base.B2i32(u != 2)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o - D
	I = D
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + l
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = int64(uint64(f) >> 32)
	g = base.I32_wrap_i64(j)
	c = base.I32_wrap_i64(f)
	if f&-4294967296 == 17179869184 {
		goto d
	}
	if uint64(f) < 21474836480 {
		b = g
		d = c
		n = f
		k = j
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J == 95 {
		goto d
	}
	if J != 45 {
		b = g
		d = c
		n = f
		k = j
		goto b
	}
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 25 < uint32((ac-65)&255) {
		b = g
		d = c
		n = f
		k = j
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 25 < uint32((ad-97)&255) {
		b = g
		d = c
		n = f
		k = j
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 25 < uint32((ae-97)&255) {
		b = g
		d = c
		n = f
		k = j
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 25 < uint32((af-97)&255) {
		b = g
		d = c
		n = f
		k = j
		goto b
	}
	K = 4
	if uint32(K) <= uint32(g) {
		goto o
	}
	s = g
p:
	if s != 0 {
		goto q
	}
r:
	L = s + base.B2i32(j != 4)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g - L
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + c
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	V = int64(uint64(y) >> 32)
	b = base.I32_wrap_i64(V)
	d = base.I32_wrap_i64(y)
	n = y
	k = V
b:
	if k == 2 {
		goto e
	}
	if uint64(n) < 12884901888 {
		h = b
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if x == 95 {
		goto e
	}
	if x != 45 {
		goto s
	}
e:
	ag = base.B2i32(uint32(b) < 2)
	if uint32(b) < 2 {
		h = b
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 25 < uint32((ah-65)&255) {
		h = b
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 26 <= uint32((ai-65)&255) {
		h = b
		goto a
	}
	if uint32(b) < 2 {
		goto t
	}
	N = 2
u:
	t = N
	T = 2
v:
	if t != 0 {
		goto w
	}
x:
	h = b - t - base.B2i32(T != b)
a:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(am)
	ao = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(U)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(U)
	m.StepsLeft = e
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	m.StepsLeft = e
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.StepsLeft = e
	return
y:
	if u == 3 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if E == 95 {
		goto g
	}
	if E != 45 {
		goto f
	}
g:
	F = 3
	if uint32(F) <= uint32(o) {
		goto z
	}
	q = o
A:
	w = 0
B:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w+l))))
	if uint32((ab-97)&255) < 26 {
		goto C
	}
	goto c
i:
	if uint64(r) < 12884901888 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if base.B2i32(z != 95)&base.B2i32(z != 45) != 0 {
		goto y
	}
	A = 2
	if uint32(A) <= uint32(o) {
		goto D
	}
	B = o
E:
	p = B
	goto j
D:
	B = A
	goto E
l:
	base.MemoryCopy(m, i, l, p)
	goto m
z:
	q = F
	goto A
F:
	if q != 0 {
		goto G
	}
H:
	H = q + base.B2i32(17179869183 < uint64(r))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = o - H
	I = H
	goto n
C:
	G = w + 1
	if G != q {
		w = G
		goto B
	}
	goto F
G:
	base.MemoryCopy(m, i, l, q)
	goto H
o:
	s = K
	goto p
q:
	base.MemoryCopy(m, i|3, c, s)
	goto r
s:
	if k == 3 {
		goto h
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if O == 95 {
		goto h
	}
	if O != 45 {
		h = b
		goto a
	}
h:
	aj = base.B2i32(uint32(b) < 3)
	if uint32(b) < 3 {
		h = b
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	P = 48
	Q = 255
	R = 9
	if base.B2i32(uint32(R) < uint32((ak-P)&Q))|base.B2i32(uint32(R) < uint32((x-P)&Q)) != 0 {
		h = b
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32((al-48)&255) {
		h = b
		goto a
	}
	if uint32(b) < 3 {
		goto I
	}
	S = 3
J:
	t = S
	T = 3
	goto v
t:
	N = b
	goto u
I:
	S = b
	goto J
w:
	base.MemoryCopy(m, i|7, d, t)
	goto x
}
func Fn5171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, C, b, D, E, d, F, G, H, o, g, I, h, p, i, J int32
	var j, q, k, K, r, L, N, O, s, t, P, Q, u, R, v, e int32
	var w, x, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, y, z, ah, ai, aj, ak, al, am, an, ao, ap, aq, l, ar, as int32
	var f, at, au, A int32
	var B, av, aw, ax int64
	_, _ = W, al
	n = 0
	C = m.G0
	b = C - 96
	m.G0 = b
	m.StepsLeft = c - 1
	Fn11038(m, l0, 807, n, 3)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if D != 3 {
		goto c
	}
	A = n
d:
	m.G0 = b + 96
	m.StepsLeft = c
	return A
c:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 52
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	d = 0
	m.StepsLeft = c - 1
	F = Fn6741(m, l0, b+32)
	a = m.M
	c = m.StepsLeft
	if F == d {
		f = d
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if B&-4294967296 != -498216206336 {
		f = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(B))))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	o = *(*int32)(unsafe.Add(a, uint32(H)))
	if base.B2i32(uint32(o) < 25511696)|base.B2i32(25512032 <= uint32(o)) != 0 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	g = l0 + 1104
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if g == I {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	i = l0 + 1128
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if i == J {
		goto g
	}
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = k
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + r
	av = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(av)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[9])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+496))
	s = 48
	t = l0 + s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	u = 56
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + u | 4
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	R = 119
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358768
	v = l0 + u
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	e = b + 20
	w = b + s
	x = b + 52
	m.StepsLeft = c - 1
	S = Fn7000(m, l0, e, w, b+72, x)
	a = m.M
	c = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if S != 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	l = k
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	f = l
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	A = f
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = h + 3936
	p = *(*int32)(unsafe.Add(a, uint32(h)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(h)+3940)) = g
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = j + 3816
	q = *(*int32)(unsafe.Add(a, uint32(j)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = q
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+3820)) = i
	goto h
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+1752))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 56 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = 0
	ag = 119
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	y = b + 48
	z = b + 52
	m.StepsLeft = c - 1
	ah = Fn7000(m, l0, e, y, b+72, z)
	a = m.M
	c = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if ah != 0 {
		goto l
	}
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	an = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	l = k
	goto b
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	W = Fn1070(m, x, l0, e, w)
	a = m.M
	c = m.StepsLeft
	goto j
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = aq
	goto b
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	al = Fn1070(m, z, l0, e, y)
	a = m.M
	c = m.StepsLeft
	goto m
}
func Fn5260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, P, d, Q, R, al, e, g, s, S, T, am, an, U, V, ao int32
	var ap, t, u, aq, W, ar, as, at, X, Y, Z, aa, y, z, au, av int32
	var ab, aw, A, p, v, ax, B, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, c, ac, i, ad, aI, aJ, ae, C, D, E, af, aK, aL, aM, aN int32
	var aO, aP, ag, aQ, aR, f, ah, aS, aT, aU, aV, aW, F, ai, aX, aY int32
	var aZ, G, a0, a1, j, a2, w, a3, H, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, k, q, x, bf, I, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, J, bq, r, br, bs, bt, h, K, bu int32
	var L, aj, N, l, bv, n, o, O int64
	_, _ = aR, a0
	ak = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	P = ak + l1<<3
	L = *(*int64)(unsafe.Add(a, uint32(P)+16))
	d = base.I32_wrap_i64(L)
	Q = base.B2i32(L&-4294967296 != -506806140928)
	if Q|base.B2i32(uint32(d) < 15) == 0 {
		goto k
	}
	if Q == 0 {
		goto l
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	if l&-4294967296 == -506806140928 {
		goto m
	}
	j = P + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if a2 != 0 {
		goto n
	}
	be = m.G0
	k = be - 16
	m.G0 = k
	o = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(o) < 18446743571198377984 {
		goto b
	}
	q = base.I32_wrap_i64(o)
	x = q & -1048576
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if bf != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(x)+32))
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	if bg == 0 {
		goto b
	}
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(bh)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if bi == 1 {
		goto o
	}
p:
	bn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, bn, q, bp)
	a = m.M
	b = m.StepsLeft
b:
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(j))) = O
	if uint64(O) < 18446743571198377984 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&-1048576)))
	if J == 0 {
		goto g
	}
	if 18446743571198377984 <= uint64(o) {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	m.StepsLeft = b - 1
	Fn1422(m, J, J, k+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = k + 16
c:
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8621032
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8621258
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bt = m.G0
	h = bt - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8579281
	K = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, K, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	bu = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Fn973(m, bu, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = K
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
k:
	R = 16
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+R))))
	if al&R == 0 {
		goto u
	}
	e = d - 14
	g = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	T = 48
	if S&T == T {
		goto v
	}
	U = 1023
	V = int32(uint32(S)>>11) & U
	if V != U {
		z = V
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(ap+5))))
	u = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if u == 0 {
		y = t
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	W = aq&15 - 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ar&8 != 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(u+W<<2)+44))
	X = at
x:
	Y = int32(uint32(X) >> 8)
	if Y == 16777215 {
		y = t
		goto i
	}
	Z = Y + 1
	if uint32(t) < uint32(Z) {
		goto y
	}
	aa = t
z:
	y = aa
i:
	z = y
h:
	if uint32(z) <= uint32(e) {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ab = int32(uint32(av)>>6) & 31
	if uint32(e) < uint32(ab) {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = aw + (e-ab)<<3
B:
	aj = *(*int64)(unsafe.Add(a, uint32(A)))
	if uint64(aj) < 18446743571198377984 {
		goto d
	}
	p = base.I32_wrap_i64(aj)
	v = p & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if ax != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if ay == 0 {
		goto d
	}
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(az)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if aA == 1 {
		goto C
	}
D:
	aF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, aF, p, aH)
	a = m.M
	b = m.StepsLeft
d:
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(A))) = N
	if uint64(N) < 18446743571198377984 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&-1048576)))
	if c == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ac != g {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if uint32(e) < uint32(i) {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	ae = aJ + i
	if uint32(ae) < uint32(e) {
		goto f
	}
	C = d - 13
	D = ae
F:
	if uint32(e) < uint32(i) {
		goto G
	}
	E = i
H:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = E
	if uint32(C) < uint32(D) {
		goto I
	}
	af = C
J:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = af - E
	m.StepsLeft = b
	return
v:
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(am-12)))
	z = an
	goto h
w:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(u+W<<1)+36)))
	X = as
	goto x
y:
	aa = Z
	goto z
A:
	A = g + e<<3 + 16
	goto B
C:
	aB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+68))
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD+172)))
	if aC != aE {
		goto d
	}
	goto D
f:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if aK != 1 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if aL != 0 {
		goto c
	}
	if ac != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = g
	aN = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(aN) < uint32(aO) {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if aP == 0 {
		goto M
	}
N:
	f = *(*int32)(unsafe.Add(a, uint32(c)+256))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+144))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+968))
	if aT == 3 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if aU != 99 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = aW - 1
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ai) <= uint32(F) {
		goto O
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+F<<2)))
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(f))) = aY - -1048576
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	G = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	a0 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(G)+1260)), base.Ui32(int32(1))))
	a1 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(G)+1276)), uint32(a1))
	m.StepsLeft = b - 1
	Fn7353(m, G)
	a = m.M
	b = m.StepsLeft
j:
	m.StepsLeft = b
	return
E:
	ad = d - 13
	if uint32(ad) < uint32(i) {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+196))
	C = ad
	D = aI + i
	goto F
G:
	E = e
	goto H
I:
	af = D
	goto J
K:
	m.StepsLeft = b - 1
	aM = Fn1126(m, c+160, c+188)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		goto s
	}
	goto L
M:
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(ag)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+252))
	aR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aQ)+2284)), base.Ui32(ag)))
	goto N
O:
	m.StepsLeft = b - 1
	Fn10874(m, F, ai)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if uint64(L) < 18446743571198377984 {
		n = l
		goto e
	}
	w = d & -1048576
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a3 != 0 {
		n = l
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)+32))
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)+8))))
	if a4 == 0 {
		n = l
		goto e
	}
	a5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(a5)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		n = l
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if a6 == 1 {
		goto P
	}
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, bb, d, bd)
	a = m.M
	b = m.StepsLeft
	bv = *(*int64)(unsafe.Add(a, uint32(l2)))
	n = bv
e:
	*(*int64)(unsafe.Add(a, uint32(j))) = n
	m.StepsLeft = b
	return
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+68))
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9+172)))
	if a8 != ba {
		n = l
		goto e
	}
	goto Q
o:
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+68))
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl+172)))
	if bk != bm {
		goto b
	}
	goto p
g:
	if uint64(o) < 18446743571198377984 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	br = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if br != 1 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if j == bs {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1413(m, r, k+12)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	bq = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(o)&-1048576)))
	if bq != 0 {
		goto a
	}
	goto r
R:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	goto a
}
func Fn5348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bo, d, ao, bp, bq, ap, br, i, c, r, bs, aq, bt, ar, as, bu int32
	var bv, f, bw, at, bx, au, av, by, bz, aw, F, bA, ax, ay, bB, bC int32
	var bD, bE, bF, bG, bH, N, bI, bJ, az, bK, O, aA, bL, bM, aB, aC int32
	var aD, v, bN, w, bO, n, P, bP, bQ, bR, bS, bT, aE, x, aF, bU int32
	var bV, aG, aH, aI, bW, aJ, bX, bY, bZ, aK, aL, aM, Q, b0, R, b1 int32
	var b2, e, aN, b3, S, y, b4, aO, b5, b6, b7, b8, b9, ca, T, cb int32
	var cc, cd, aP, ce, cf, cg, ch, ci, cj, ck, aQ, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, aR, cu, U, aS, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, z, cI, s, k, G, cJ, V, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, W, X, cU, A, cV, cW, H, cX, cY, cZ int32
	var c0, Y, Z, aa, aT, aU, c1, c2, c3, c4, aV, aW, ab, aX, c5, c6 int32
	var o, ac, aY, aZ, c7, l, a0, p, q, a1, a2, a3, c8, c9, a4, ad int32
	var da, db, dc, a5, a6, a7, a8, dd, a9, de, df, dg, I, dh, di, dj int32
	var ba, bb, j, B, bc, C, J, dk, ae, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, g, bd, t, be, dv, dw, bf, af, ag, ah, bg, dx, dy int32
	var dz, dA, dB, D, bh, E, K, dC, ai, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, h, bi, u, bj, dN, dO, bk, aj, ak, al, bl, dP, dQ int32
	var dR, dS, dT, L, dU, dV int32
	var dW, dX, bm, am, bn, an int64
	bo = m.G0
	d = bo - 32
	m.G0 = d
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bp = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+796))
	if ap != 0 {
		goto y
	}
	i = m.G0
	c = i + -64
	m.G0 = c
	r = ao + 72
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = *(*int32)(unsafe.Add(a, uint32(bs+56)))
	bt = *(*int32)(unsafe.Add(a, uint32(aq)+796))
	if bt == 0 {
		goto z
	}
	aT = 1
A:
	m.G0 = c - -64
	if aT == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+56)))
	aV = *(*int32)(unsafe.Add(a, uint32(c4)+796))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	if aV == 0 {
		goto C
	}
	aW = d + 28
D:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	aX = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c5 = 25454312
	c6 = m.G0
	o = c6 - 16
	m.G0 = o
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aY == aX {
		goto E
	}
	l = aY
F:
	switch l {
	case 0, 9, 10, 11:
		goto G
	case 1:
		goto H
	case 2, 3, 4:
		p = 0
		q = l
		goto a
	case 5, 6, 7:
		goto I
	default:
	case 13, 14, 15:
		goto J
	case 17, 18, 19:
		goto K
	case 21, 22, 23:
		goto L
	case 25, 26, 27:
		a0 = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	m.G0 = d + 32
	m.StepsLeft = b
	return L
C:
	L = 0
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = br
	aW = d + 28
	goto D
z:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+792))
	if ar != 0 {
		goto M
	}
	bv = m.G0
	f = bv - 32
	m.G0 = f
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*int32)(unsafe.Add(a, uint32(bw+56)))
	bx = *(*int32)(unsafe.Add(a, uint32(at)+792))
	if bx == 0 {
		goto N
	}
	az = 1
O:
	m.G0 = f + 32
	if az == 0 {
		goto P
	}
	O = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+56)))
	aB = *(*int32)(unsafe.Add(a, uint32(bM)+792))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -44
	if aB == 0 {
		goto Q
	}
	aC = O
	aD = i + -36
R:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	bN = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bN)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	w = i + -32
	bO = m.G0
	n = bO - 16
	m.G0 = n
	P = *(*int32)(unsafe.Add(a, uint32(aD)))
	if P == v {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+56)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	if P != bS {
		goto n
	}
	m.StepsLeft = b - 1
	bT = Fn5435(m, l0, w)
	a = m.M
	b = m.StepsLeft
	Q = bT
S:
	m.G0 = n + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b0
	if Q == 0 {
		H = v
		goto i
	}
	R = i + -48
	b1 = 25454336
	b2 = m.G0
	e = b2 - 48
	m.G0 = e
	aN = 1
	b3 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b3 == 0 {
		U = aN
		goto o
	}
	S = e + 44
	y = b1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b4
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aO
	m.StepsLeft = b - 1
	b5 = Fn1091(m, l0, e+12, S)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		goto U
	}
V:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
W:
	U = 0
o:
	m.G0 = e + 48
	if U == 0 {
		H = v
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cv = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[9])))
	dW = int64(*(*uint32)(unsafe.Add(a, uint32(cv)+92)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 48
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[10])))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = i + -12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cy | 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dW | -489626271744
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cz
	m.StepsLeft = b - 1
	cA = Fn6838(m, l0, R, i+-4, i+-24, 2)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	if cA == 0 {
		H = v
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(cF+56)))
	z = cH + 796
	cI = m.G0
	s = cI - 16
	m.G0 = s
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	if k == 0 {
		goto e
	}
	G = k & -1048576
	cJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if cJ != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(G)+32))
	cK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if cK == 0 {
		goto e
	}
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(cL)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto e
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if cM == 1 {
		goto X
	}
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, cR, k, cT)
	a = m.M
	b = m.StepsLeft
e:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	if W == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(W&-1048576)))
	if X == 0 {
		goto p
	}
	if k != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	m.StepsLeft = b - 1
	Fn1422(m, X, X+128, s+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = s + 16
	H = 1
i:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Y = cZ
	Z = H
	aa = c0
q:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa
	aT = Z
	goto A
Q:
	Y = O
	Z = 0
	aa = aA
	goto q
M:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar
	as = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bu
	aC = as
	aD = i + -36
	goto R
N:
	au = 12
	av = l0 + au
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	by = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bz
	F = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	bA = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(bA)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 1
	ax = f + 16
	m.StepsLeft = b - 1
	ay = Fn5436(m, l0, f+au, ax)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bD
	if ay == F {
		N = F
		goto r
	}
	m.StepsLeft = b - 1
	bE = Fn6866(m, l0, f+24, 25454832)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		N = F
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(bF+56)))
	m.StepsLeft = b - 1
	Fn1585(m, bH+792, aw)
	a = m.M
	b = m.StepsLeft
	N = 1
r:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	az = N
	goto O
P:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -44
	Y = l0 + 12
	Z = 0
	aa = bK
	goto q
ab:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aE == 45 {
		goto ac
	}
	x = aE
ad:
	if base.B2i32(28 <= uint32(x))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(x)%32))&1 == 0) != 0 {
		goto ab
	}
	aF = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[53])))
	m.StepsLeft = b - 1
	aG = Fn5881(m, l0, 25377512, bU, P, bV, aF)
	a = m.M
	b = m.StepsLeft
	aH = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aG
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aI
	if aG != 0 {
		goto ae
	}
	aK = aF
	aL = aI
	aM = aH
af:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL
	Q = aK
	goto S
ac:
	x = 2
	goto ad
ae:
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = 0
	m.StepsLeft = b - 1
	bX = Fn1633(m, l0, x, base.B2i32(bW != aJ), n+12, aJ)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aK = bX
	aL = bZ
	aM = bY
	goto af
ag:
	U = aN
	goto o
s:
	aR = y + 20
	cu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cu != 0 {
		y = aR
		goto T
	}
	goto ag
ah:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cn
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(aQ) | -498216206336
	co = int32(*(*uint16)(unsafe.Add(a, uint32(y+14))))
	m.StepsLeft = b - 1
	cp = Fn6838(m, l0, R, S, e+24, co&64511)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if cp != 0 {
		goto s
	}
	goto W
U:
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+45)))
	if cc == 0 {
		goto ai
	}
aj:
	if ca&-33554432 != -1610612736 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[9])))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+184))
	if T != ci {
		goto t
	}
u:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	goto s
t:
	m.StepsLeft = b - 1
	aQ = Fn1092(m, l0, y, S)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto ah
	}
	goto V
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[9])))
	ce = *(*int32)(unsafe.Add(a, uint32(aP)+1832))
	if T == ce {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aP)+1900))
	if T == cf {
		goto u
	}
	goto aj
X:
	cN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+68))
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+172)))
	if cO != cQ {
		goto e
	}
	goto Y
p:
	if k == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = z
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(A)+273)))
	if cV != 1 {
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)+156))
	if z == cW {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1413(m, A+128, s+12)
	a = m.M
	b = m.StepsLeft
	goto b
Z:
	cU = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if cU != 0 {
		goto b
	}
	goto aa
ak:
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = 0
	goto b
B:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c1
	L = aU
	goto h
al:
	if j == 0 {
		L = ab
		goto h
	}
	dX = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(d))) = dX | -498216206336
	B = 0
	bc = j + 16
	bm = *(*int64)(unsafe.Add(a, uint32(bc)))
	if uint64(bm) < 18446743571198377984 {
		goto f
	}
	C = base.I32_wrap_i64(bm)
	J = C & -1048576
	dk = *(*int32)(unsafe.Add(a, uint32(J)))
	if dk != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J)+32))
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if dl == 0 {
		goto f
	}
	dm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(C)>>6)&16380-192)))))
	if int32(uint32(dm)>>(uint(int32(uint32(C)>>3))%32))&1 != 0 {
		goto f
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if dn == 1 {
		goto am
	}
an:
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(C&-4096)+4)))
	du = *(*int32)(unsafe.Add(a, uint32(dt<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, ds, C, du)
	a = m.M
	b = m.StepsLeft
f:
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(bc))) = am
	if uint64(am) < 18446743571198377984 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(am)&-1048576)))
	if g == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bd != j {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(B) < uint32(t) {
		goto ao
	}
	dw = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bf = dw + t
	if uint32(bf) < uint32(B) {
		goto j
	}
	af = 1
	ag = bf
ap:
	if uint32(B) < uint32(t) {
		goto aq
	}
	ah = t
ar:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ah
	if uint32(af) < uint32(ag) {
		goto as
	}
	bg = af
at:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bg - ah
au:
	D = 1
	bh = j + 24
	bn = *(*int64)(unsafe.Add(a, uint32(bh)))
	if uint64(bn) < 18446743571198377984 {
		goto g
	}
	E = base.I32_wrap_i64(bn)
	K = E & -1048576
	dC = *(*int32)(unsafe.Add(a, uint32(K)))
	if dC != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(K)+32))
	dD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	if dD == 0 {
		goto g
	}
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(E)>>6)&16380-192)))))
	if int32(uint32(dE)>>(uint(int32(uint32(E)>>3))%32))&1 != 0 {
		goto g
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if dF == 1 {
		goto av
	}
aw:
	dK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(E&-4096)+4)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, dK, E, dM)
	a = m.M
	b = m.StepsLeft
g:
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(bh))) = an
	if uint64(an) < 18446743571198377984 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(an)&-1048576)))
	if h == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if bi != j {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(D) < uint32(u) {
		goto ax
	}
	dO = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bk = dO + u
	if uint32(bk) < uint32(D) {
		goto k
	}
	aj = 2
	ak = bk
ay:
	if uint32(D) < uint32(u) {
		goto az
	}
	al = u
aA:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = al
	if uint32(aj) < uint32(ak) {
		goto aB
	}
	bl = aj
aC:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = bl - al
aD:
	L = j
	goto h
a:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[54]))
	if a2 == a1 {
		ad = a1
		goto v
	}
	a3 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	if c8 == a3 {
		ad = a3
		goto v
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if c9&128 != 0 {
		goto aE
	}
	a4 = 1
aF:
	ad = a4
v:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	db = *(*int32)(unsafe.Add(a, uint32(aW)))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	a5 = Fn5881(m, l0, c5, da, db, p, dc)
	a = m.M
	b = m.StepsLeft
	a6 = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a5
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a7
	if a5 != 0 {
		goto aG
	}
	ba = a7
	bb = a6
	j = ab
aH:
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	m.G0 = o + 16
	goto al
I:
	p = 2
	q = l
	goto a
m:
	p = 16
	q = a0
	goto a
E:
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if 16 < uint32(aZ) {
		a0 = 25
		goto m
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[57]))))
	l = c7
	goto F
L:
	p = 12
	q = l
	goto a
K:
	p = 8
	q = l
	goto a
H:
	p = 7
	q = l
	goto a
J:
	p = 6
	q = l
	goto a
G:
	p = 4
	q = l
	goto a
aE:
	a4 = 2
	goto aF
aG:
	a8 = 1
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if dd != 0 {
		I = a8
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[54]))
	if a9 == 0 {
		goto w
	}
	de = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	if de == 0 {
		goto w
	}
	df = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if df&16 == 0 {
		I = a8
		goto l
	}
w:
	if ac == 0 {
		goto aI
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	I = dg & 1
l:
	m.StepsLeft = b - 1
	dh = Fn1633(m, l0, (q+ad)&255, I, o+12, ac)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = dj
	bb = di
	j = dh
	goto aH
aI:
	I = 0
	goto l
am:
	do = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+68))
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq+172)))
	if dp != dr {
		goto f
	}
	goto an
aJ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto au
j:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if dx != 1 {
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if dy != 0 {
		goto c
	}
	if bd != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = j
	dA = *(*int32)(unsafe.Add(a, uint32(g)+172))
	dB = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dA) < uint32(dB) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto c
ao:
	be = 1
	if uint32(be) < uint32(t) {
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)+196))
	af = be
	ag = dv + t
	goto ap
aq:
	ah = B
	goto ar
as:
	bg = ag
	goto at
aK:
	m.StepsLeft = b - 1
	dz = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if dz == 0 {
		goto aJ
	}
	goto aL
av:
	dG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+68))
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+172)))
	if dH != dJ {
		goto g
	}
	goto aw
aM:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aD
k:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if dP != 1 {
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if dQ != 0 {
		goto d
	}
	if bi != 0 {
		goto aN
	}
x:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = j
	dS = *(*int32)(unsafe.Add(a, uint32(h)+172))
	dT = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(dS) < uint32(dT) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto d
ax:
	bj = 2
	if uint32(bj) < uint32(u) {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aj = bj
	ak = dN + u
	goto ay
az:
	al = D
	goto aA
aB:
	bl = ak
	goto aC
aN:
	m.StepsLeft = b - 1
	dR = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if dR == 0 {
		goto aM
	}
	goto x
	goto x
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aD, b, aE, aF, u, aG, aH, aI, K, v, aJ, aK, aL, aM, n, aN int32
	var aO, L, N, aP, aQ, f, aR, O, aS, P, Q, aT, aU, R, s, aV int32
	var S, T, aW, aX, aY, aZ, a0, a1, a2, w, a3, a4, U, a5, x, V int32
	var a6, a7, W, X, Y, i, a8, j, a9, h, y, ba, bb, bc, bd, be int32
	var Z, o, aa, bf, bg, ab, ac, ad, bh, ae, bi, bj, bk, af, ag, ah int32
	var z, bl, A, bm, bn, e, ai, bo, B, p, bp, aj, bq, br, bs, bt int32
	var bu, bv, C, bw, bx, by, ak, bz, bA, bB, bC, bD, bE, bF, al, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, am, bP, D, an, bQ, bR, bS, bT int32
	var ao, bU, ap, aq, bV, bW, bX, bY, bZ, ar, as, at, b0, c, au, b1 int32
	var av, b2, b3, b4, b5, aw, b6, ax, ay, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, az, ch, ci, cj, ck, cl, cm, cn, co, aA, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, q, cC, k, g, t, cD int32
	var E, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, F, G, cO, r, cP int32
	var cQ, l, cR, cS, cT, cU, H, I, J, aB, cV, cW int32
	var cX, cY, aC, cZ int64
	aD = m.G0
	b = aD - 80
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 32
	u = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX | -498216206336
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[9])))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+236))
	K = 48
	v = l0 + K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	m.StepsLeft = d - 1
	aK = Fn6838(m, l0, l2, b+56, b+40, 2)
	a = m.M
	d = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aK != 0 {
		goto l
	}
	aB = 0
m:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	m.G0 = b + 80
	m.StepsLeft = d
	return aB
l:
	n = aE + 72
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+56)))
	L = *(*int32)(unsafe.Add(a, uint32(aO)+792))
	if L != 0 {
		goto n
	}
	aQ = m.G0
	f = aQ - 32
	m.G0 = f
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	O = *(*int32)(unsafe.Add(a, uint32(aR+56)))
	aS = *(*int32)(unsafe.Add(a, uint32(O)+792))
	if aS == 0 {
		goto o
	}
	U = 1
p:
	m.G0 = f + 32
	if U == 0 {
		goto q
	}
	x = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+56)))
	W = *(*int32)(unsafe.Add(a, uint32(a7)+792))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	if W == 0 {
		goto r
	}
	X = x
	Y = b + 28
s:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	a8 = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1
	j = b + 48
	a9 = m.G0
	h = a9 - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	if y == i {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+56)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if y != bd {
		goto d
	}
	m.StepsLeft = d - 1
	be = Fn5435(m, l0, j)
	a = m.M
	d = m.StepsLeft
	z = be
t:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	if z == 0 {
		l = i
		goto b
	}
	A = b + 16
	bm = 25454752
	bn = m.G0
	e = bn - 48
	m.G0 = e
	ai = 1
	bo = *(*int32)(unsafe.Add(a, _consts[58]))
	if bo == 0 {
		D = ai
		goto e
	}
	B = e + 44
	p = bm
u:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + 36
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bp
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aj
	m.StepsLeft = d - 1
	bq = Fn1091(m, l0, e+12, B)
	a = m.M
	d = m.StepsLeft
	if bq != 0 {
		goto v
	}
w:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
x:
	D = 0
e:
	m.G0 = e + 48
	if D == 0 {
		l = i
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(bQ)+96)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+36))
	ao = b + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT | 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cY | -489626271744
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	ap = b + 76
	aq = b + 56
	m.StepsLeft = d - 1
	bV = Fn6838(m, l0, A, ap, aq, 2)
	a = m.M
	d = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bV == 0 {
		l = i
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = 2
	b0 = m.G0
	c = b0 - 80
	m.G0 = c
	au = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = au
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as
	av = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	aC = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(as) | aC
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ar) | aC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[9])))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+1480))
	aw = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ax = c + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b6
	ay = c + 76
	m.StepsLeft = d - 1
	b7 = Fn6838(m, l0, c - -64, ay, c+32, at)
	a = m.M
	d = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	if b7 != 0 {
		goto y
	}
	az = 0
z:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	co = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	m.G0 = c + 80
	if az == 0 {
		l = i
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9])))
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(cp)+2412)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs | 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ | -489626271744
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct
	m.StepsLeft = d - 1
	cu = Fn6838(m, l0, l2, ap, aq, 2)
	a = m.M
	d = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	if cu == 0 {
		l = i
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(cz+56)))
	q = cB + 800
	cC = m.G0
	k = cC - 16
	m.G0 = k
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if g == 0 {
		goto c
	}
	t = g & -1048576
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if cD != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if cE == 0 {
		goto c
	}
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(cF)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if cG == 1 {
		goto A
	}
B:
	cL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM<<2)+uint32(_consts[6])))
	m.StepsLeft = d - 1
	Fn3508(m, cL, g, cN)
	a = m.M
	d = m.StepsLeft
c:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	if F == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if G == 0 {
		goto f
	}
	if g != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	m.StepsLeft = d - 1
	Fn1422(m, G, G+128, k+8, 20)
	a = m.M
	d = m.StepsLeft
a:
	m.G0 = k + 16
	l = 1
b:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = l
	I = cT
	J = cU
g:
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	aB = H
	goto m
r:
	H = 0
	I = x
	J = V
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	N = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	X = N
	Y = b + 28
	goto s
o:
	P = 12
	Q = l0 + P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	aT = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = f + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aU
	s = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	aV = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 1
	S = f + 16
	m.StepsLeft = d - 1
	T = Fn5436(m, l0, f+P, S)
	a = m.M
	d = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aY
	if T == s {
		w = s
		goto h
	}
	m.StepsLeft = d - 1
	aZ = Fn6866(m, l0, f+24, 25454832)
	a = m.M
	d = m.StepsLeft
	if aZ == 0 {
		w = s
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a0+56)))
	m.StepsLeft = d - 1
	Fn1585(m, a2+792, R)
	a = m.M
	d = m.StepsLeft
	w = 1
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	U = w
	goto p
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 20
	H = 0
	I = l0 + 12
	J = a5
	goto g
E:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Z == 45 {
		goto F
	}
	o = Z
G:
	if base.B2i32(28 <= uint32(o))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(o)%32))&1 == 0) != 0 {
		goto E
	}
	aa = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bg = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[53])))
	m.StepsLeft = d - 1
	ab = Fn5881(m, l0, 25377512, bf, y, bg, aa)
	a = m.M
	d = m.StepsLeft
	ac = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ad
	if ab != 0 {
		goto H
	}
	af = aa
	ag = ad
	ah = ac
I:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	z = af
	goto t
F:
	o = 2
	goto G
H:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = 0
	m.StepsLeft = d - 1
	bi = Fn1633(m, l0, o, base.B2i32(bh != ae), h+12, ae)
	a = m.M
	d = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = bi
	ag = bk
	ah = bj
	goto I
J:
	D = ai
	goto e
i:
	am = p + 20
	bP = *(*int32)(unsafe.Add(a, uint32(am)))
	if bP != 0 {
		p = am
		goto u
	}
	goto J
K:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bI
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(al) | -498216206336
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(p+14))))
	m.StepsLeft = d - 1
	bK = Fn6838(m, l0, A, B, e+24, bJ&64511)
	a = m.M
	d = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	if bK != 0 {
		goto i
	}
	goto x
v:
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+45)))
	if bx == 0 {
		goto L
	}
M:
	if bv&-33554432 != -1610612736 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[9])))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+184))
	if C != bD {
		goto j
	}
k:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	goto i
j:
	m.StepsLeft = d - 1
	al = Fn1092(m, l0, p, B)
	a = m.M
	d = m.StepsLeft
	if al != 0 {
		goto K
	}
	goto w
L:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[9])))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)+1832))
	if C == bz {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ak)+1900))
	if C == bA {
		goto k
	}
	goto M
y:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[9])))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cd
	m.StepsLeft = d - 1
	ce = Fn6838(m, l0, c+52, ay, c+16, at)
	a = m.M
	d = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	az = ce
	goto z
A:
	cH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+68))
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+172)))
	if cI != cK {
		goto c
	}
	goto B
f:
	if g == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if cP != 1 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+156))
	if q == cQ {
		goto N
	}
	m.StepsLeft = d - 1
	Fn1413(m, r+128, k+12)
	a = m.M
	d = m.StepsLeft
	goto a
C:
	cO = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if cO != 0 {
		goto a
	}
	goto D
N:
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = 0
	goto a
}
func Fn5457(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, I, J, K, L, N, O, o, P, p, c, e, q, av, aw, g int32
	var d, Q, ax, ay, R, S, az, r, T, U, h, V, W, X, s, t int32
	var Y, Z, aa, u, i, v, aA, aB, aC, aD, ab, ac, ad, ae, w, af int32
	var x, y, z, ag, A, B, ah, ai, aE, aF, aG, aH, aj, ak, C, al int32
	var am, D, an, aI, j, aJ, ao, E, aK, aL, k, aM, aN, ap, f, aO int32
	var aq, F, G, aP, l, H, aQ, n, aR, aS, aT, ar, as, aU, at, aV int32
	var aW, aX int32
	_, _, _ = aM, aW, aX
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = au & 8
	if I != 0 {
		goto g
	}
	J = 76
h:
	K = l2 + J
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N&8 != 0 {
		goto i
	}
	O = 76
j:
	o = l0 + O
	if N&128 == 0 {
		goto k
	}
	P = 7
	p = (L + 1) & P
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = L & P
	if I != 0 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2+p<<2)+44))
	g = aw
m:
	d = *(*int32)(unsafe.Add(a, uint32(l2+p<<2)+4))
	Q = d & 7
	if Q != 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	R = 192
	if ay&R == R {
		goto o
	}
	S = 20
p:
	az = *(*int32)(unsafe.Add(a, uint32(d+S)))
	r = az
e:
	T = 5
	U = (q ^ base.I32_rotl((g^base.I32_rotl(r, T))*-1640531527, T)) * -480352335
	if uint32(U) <= 1 {
		goto q
	}
	h = U & -2
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	W = int32(uint32(h) >> (uint(V) % 32))
	X = W << 2
	s = e + X
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		j = s
		goto a
	}
	Y = 32 - V
	if e != 0 {
		goto s
	}
	Z = 0
t:
	aa = e + Z<<2
	if t&-2 != h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(X+aa)))
	if u&7 != q {
		goto b
	}
	i = u & -8
	v = (u + 1) & 7
	aA = *(*int32)(unsafe.Add(a, uint32(i+v<<2)+4))
	if aA != d {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aB&8 != 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i+v<<2)+44))
	ab = aD
v:
	if ab == g {
		am = t
		D = s
		goto f
	}
b:
	ac = -1
	ad = int32(int64(ac<<(uint(Y)%32)) ^ int64(ac))
	ae = ad & (W + 1)
	w = e + ae<<2
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if af == 0 {
		j = w
		goto a
	}
	x = 2
	y = af
	z = ae
	ag = w
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y&-2 != h {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(aa+z<<2)))
	if A&7 != q {
		goto c
	}
	B = A & -8
	ah = (A + 1) & 7
	ai = B + ah<<2
	aE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aE != d {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aF&8 != 0 {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	aj = aH
y:
	if aj == g {
		am = y
		D = ag
		goto f
	}
c:
	ak = (x + z) & ad
	C = e + ak<<2
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	if al != 0 {
		x = x + 1
		y = al
		z = ak
		ag = C
		goto w
	}
	j = C
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = 1
	E = aJ - ao
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL != 0 {
		goto A
	}
	k = 0
B:
	if base.B2i32(uint32(k) < 5)|base.B2i32(uint32(int32(uint32(k)>>2)) < uint32(E)) != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aM = Fn1135(m, c, int32(uint32(k)>>1))
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = aN
D:
	if ap == 1 {
		goto E
	}
F:
	m.StepsLeft = b
	return
g:
	J = 52
	goto h
i:
	O = 52
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	m.StepsLeft = b
	return
l:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l2+p<<1)+36)))
	g = av
	goto m
n:
	if Q != 4 {
		r = d * -1640531527
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d^4)+8))
	r = ax
	goto e
o:
	S = 28
	goto p
q:
	h = -2
	goto r
s:
	Z = int32(1) << (uint(Y) % 32)
	goto t
f:
	if am&1 == 0 {
		j = D
		goto a
	}
	an = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = an
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI + an
	goto z
u:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(i+v<<1)+36)))
	ab = aC
	goto v
x:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(B+ah<<1)+36)))
	aj = aG
	goto y
A:
	k = ao << (uint(32-aK) % 32)
	goto B
C:
	ap = E
	goto D
E:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != 0 {
		goto G
	}
	aq = 0
H:
	F = aq << 2
	G = f + F
	if f == 0 {
		n = G
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1 < uint32(aP) {
		n = G
		goto d
	}
	l = f + 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = l + F
	if uint32(F+G) <= uint32(H) {
		n = H
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aQ) < 2 {
		l = l + 4
		goto I
	}
	n = H
d:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = aS & -129
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l0))), uint32(aT))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 0 {
		goto J
	}
K:
	as = l0 & -1048576
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if aU == 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	aq = int32(1) << (uint(32-aO) % 32)
	goto H
J:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	at = *(*int32)(unsafe.Add(a, uint32(as)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aV == 5 {
		goto N
	}
O:
	aX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(at)+48)), base.Ui32(int32(24))))
	goto M
N:
	aW = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(at)+56)), base.Ui32(int32(24))))
	goto O
}
func Fn5655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, g, ab, s, j, ac, ad, C, t, h, c, i, ae, af, ag, ah int32
	var ai, aj, ak, u, al, am, D, E, an, ao, ap, aq, ar, as, n, f int32
	var at, au, av, aw, ax, ay, az, aA, v, aB, aC, aD, F, aE, aF, aG int32
	var G, aH, aI, aJ, H, aK, bI, aL, w, I, aM, o, bJ, bK, d, bL int32
	var p, aN, J, aO, x, aP, aQ, aR, aS, K, aT, aU, aV, bM, aW, aX int32
	var aY, aZ, a0, L, N, O, a1, bN, a2, a3, a4, P, Q, a5, bO, bP int32
	var a6, a7, bQ, bR, y, bS, k, l, a8, bT, a9, z, ba, bU, R, bb int32
	var bV, bc, bd, be, bW, S, bf, bX, bg, bh, bY, bZ, b0, b1, b2, b3 int32
	var bi, q, b4, b5, e, b6, r, bj, T, bk, A, bl, bm, bn, bo, U int32
	var bp, bq, br, b7, bs, bt, bu, bv, bw, V, W, X, bx, b8, by, bz int32
	var bA, Y, Z, bB, b9, ca, bC, bD, cb, cc, B, cd, bE, bF, aa int32
	var bG int64
	_, _ = bS, cd
	bH = m.G0
	g = bH - 16
	m.G0 = g
	ab = 2
	if 536870911 < uint32(l1) {
		aa = ab
		goto d
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	j = Fn1061(m, l1<<3)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		aa = ab
		goto d
	}
	if l1 == 0 {
		goto e
	}
	ac = l1 & 7
	ad = l1 << 2
	C = j + ad
	if uint32(l1) < 8 {
		goto i
	}
	t = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = j + t
	c = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	i = C + t
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(h+ae))) = c
	*(*int32)(unsafe.Add(a, uint32(i+ae))) = c
	af = 8
	*(*int32)(unsafe.Add(a, uint32(h+af))) = c
	*(*int32)(unsafe.Add(a, uint32(i+af))) = c
	ag = 12
	*(*int32)(unsafe.Add(a, uint32(h+ag))) = c
	*(*int32)(unsafe.Add(a, uint32(i+ag))) = c
	ah = 16
	*(*int32)(unsafe.Add(a, uint32(h+ah))) = c
	*(*int32)(unsafe.Add(a, uint32(i+ah))) = c
	ai = 20
	*(*int32)(unsafe.Add(a, uint32(h+ai))) = c
	*(*int32)(unsafe.Add(a, uint32(i+ai))) = c
	aj = 24
	*(*int32)(unsafe.Add(a, uint32(h+aj))) = c
	*(*int32)(unsafe.Add(a, uint32(i+aj))) = c
	ak = 28
	*(*int32)(unsafe.Add(a, uint32(h+ak))) = c
	*(*int32)(unsafe.Add(a, uint32(i+ak))) = c
	u = t + 32
	if ad&2147483616 != u {
		t = u
		goto j
	}
	if ac == 0 {
		goto e
	}
	al = C + u
	am = j + u
k:
	D = am
	E = al
	an = ac
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	ap = 4
	aq = an - 1
	if aq != 0 {
		D = D + ap
		E = E + ap
		an = aq
		goto l
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto m
	}
	ar = base.I32_clz(l1 - 1)
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(ar) | bG&-256 + 256
	if s != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	aa = 1
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return aa
i:
	al = C
	am = j
	goto k
m:
	ar = 32
	goto n
o:
	as = int32(1) << (uint(32-base.I32_wrap_i64(bG)&255) % 32)
	n = s
	f = s + as<<2
	at = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(au) < 2 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aw = 32 - av
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = au & -2
	az = int32(uint32(ay) >> (uint(av) % 32))
	aA = 2
	v = ax + az<<(uint(aA)%32)
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aB) < uint32(aA) {
		goto r
	}
	aD = -1
	F = 1
	aE = az
	aF = aB
	aG = v
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF | G
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = (F + aE) & int32(int64(aD<<(uint(aw)%32))^int64(aD))
	aJ = aI << 2
	H = aH + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(G) < uint32(aK) {
		F = F + G
		aE = aI
		aF = aK
		aG = H
		goto s
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aL = H
	w = aH + int32(1)<<(uint(32-bI)%32)<<2 + aJ
t:
	*(*int32)(unsafe.Add(a, uint32(aL))) = ay
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if I != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(b3) < 2 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(bi&-1048576)))
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if b4 != 1 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if f == b5 {
		goto v
	}
	e = q + 128
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b6 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = -2
	T = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bk = T * -480352335
	if uint32(bk) <= 1 {
		goto w
	}
	A = bk & bj
x:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bm = int32(uint32(A) >> (uint(bl) % 32))
	bn = bm << 2
	bo = r + bn
	U = *(*int32)(unsafe.Add(a, uint32(bo)))
	if U == 0 {
		goto a
	}
	bp = 32 - bl
	if r != 0 {
		goto y
	}
	bq = 0
z:
	br = r + bq<<2
	if A == U&-2 {
		goto A
	}
B:
	bs = -1
	bt = int32(int64(bs<<(uint(bp)%32)) ^ int64(bs))
	bu = bt & (bm + 1)
	bv = r + bu<<2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == 0 {
		goto a
	}
	V = 2
	W = bw
	X = bu
	bx = bv
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == W&-2 {
		goto D
	}
E:
	by = (V + X) & bt
	bz = r + by<<2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA != 0 {
		V = V + 1
		W = bA
		X = by
		bx = bz
		goto C
	}
a:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	bE = 4
	bF = at + 1
	if bF != as {
		n = n + bE
		f = f + bE
		at = bF
		goto q
	}
	goto p
r:
	if ax != 0 {
		goto F
	}
	aC = 0
G:
	aL = v
	w = v + aC<<2
	goto t
F:
	aC = int32(1) << (uint(aw) % 32)
	goto G
u:
	aM = I & -1048576
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+273)))
	if bJ != 1 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if f == bK {
		goto H
	}
	d = o + 128
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bL == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = -2
	J = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aO = J * -480352335
	if uint32(aO) <= 1 {
		goto I
	}
	x = aO & aN
J:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aQ = int32(uint32(x) >> (uint(aP) % 32))
	aR = aQ << 2
	aS = p + aR
	K = *(*int32)(unsafe.Add(a, uint32(aS)))
	if K == 0 {
		goto b
	}
	aT = 32 - aP
	if p != 0 {
		goto K
	}
	aU = 0
L:
	aV = p + aU<<2
	if x == K&-2 {
		goto M
	}
N:
	aW = -1
	aX = int32(int64(aW<<(uint(aT)%32)) ^ int64(aW))
	aY = aX & (aQ + 1)
	aZ = p + aY<<2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 == 0 {
		goto b
	}
	L = 2
	N = a0
	O = aY
	a1 = aZ
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == N&-2 {
		goto P
	}
Q:
	a2 = (L + O) & aX
	a3 = p + a2<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 != 0 {
		L = L + 1
		N = a4
		O = a2
		a1 = a3
		goto O
	}
b:
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	if k == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	l = k + 128
	a8 = g + 8
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if bT != 1 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	z = *(*int32)(unsafe.Add(a, uint32(k)+256))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ba != 0 {
		goto R
	}
S:
	be = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if be != 0 {
		goto T
	}
U:
	bY = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if bY != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(b1) < uint32(b2) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 20)
	a = m.M
	b = m.StepsLeft
c:
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = 0
	goto b
I:
	x = aN
	goto J
K:
	aU = int32(1) << (uint(aT) % 32)
	goto L
g:
	if uint32(P) < 2 {
		goto b
	}
	if P&1 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = 1
	a7 = bP - a6
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a7
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bR != 0 {
		goto Z
	}
	y = 0
aa:
	if base.B2i32(uint32(y) < 5)|base.B2i32(uint32(int32(uint32(y)>>2)) < uint32(a7)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bS = Fn1135(m, d, int32(uint32(y)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
M:
	bM = *(*int32)(unsafe.Add(a, uint32(aR+aV)))
	if bM == J {
		P = K
		Q = aS
		goto g
	}
	goto N
P:
	bN = *(*int32)(unsafe.Add(a, uint32(aV+O<<2)))
	if bN == J {
		P = N
		Q = a1
		goto g
	}
	goto Q
X:
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bO + a5
	goto Y
Z:
	y = a6 << (uint(32-bQ) % 32)
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	R = bU
	bb = ba << 2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(a9-bV) <= 1048575 {
		goto c
	}
	bc = 4
	bd = bb - bc
	if bd != 0 {
		R = R + bc
		bb = bd
		goto ac
	}
	goto S
T:
	bW = *(*int32)(unsafe.Add(a, uint32(z)+80))
	S = bW
	bf = be << 2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(a9-bX) <= 1048575 {
		goto c
	}
	bg = 4
	bh = bf - bg
	if bh != 0 {
		S = S + bg
		bf = bh
		goto ad
	}
	goto U
V:
	m.StepsLeft = b - 1
	bZ = Fn1535(m, l, k+156)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto ab
	}
	goto W
v:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = 0
	goto a
w:
	A = bj
	goto x
y:
	bq = int32(1) << (uint(bp) % 32)
	goto z
h:
	if uint32(Y) < 2 {
		goto a
	}
	if Y&1 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
af:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = 1
	bD = ca - bC
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bD
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cc != 0 {
		goto ag
	}
	B = 0
ah:
	if base.B2i32(uint32(B) < 5)|base.B2i32(uint32(int32(uint32(B)>>2)) < uint32(bD)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn1135(m, e, int32(uint32(B)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(bn+br)))
	if b7 == T {
		Y = U
		Z = bo
		goto h
	}
	goto B
D:
	b8 = *(*int32)(unsafe.Add(a, uint32(br+X<<2)))
	if b8 == T {
		Y = W
		Z = bx
		goto h
	}
	goto E
ae:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b9 + bB
	goto af
ag:
	B = bC << (uint(32-cb) % 32)
	goto ah
}
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aK, c, aL, w, j, aM, aN, x, y, z, k, A, aO, B, aP int32
	var Z, aa, ab, g, aQ, C, e, d, ac, aR, l, ad, D, ae, af, E int32
	var ag, ah, F, f, G, aS, aT, H, n, ai, aU, o, aj, p, ak, q int32
	var I, al, aV, aW, J, aX, aY, am, an, K, ao, L, N, ap, aq, aZ int32
	var ar, as, at, au, r, av, a0, s, O, a1, P, a2, h, Q, a3, R int32
	var a4, a5, a6, aw, ax, a7, ay, a8, a9, az, aA, aB, S, ba, bb, aC int32
	var t int32
	var T, U, aD, bc, V, aE, W, bd, be, bf, u, aF, aG, bg, X, aH int64
	var aI, bh, Y, aJ, i int64
	v = 0
	aK = m.G0
	c = aK - 128
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	j = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if j == v {
		g = v
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+40)))
	x = w
	y = aN
	z = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int64)(unsafe.Add(a, uint32(x)))
	U = T & -4294967296
	if base.B2i32(U != -493921239040)&base.B2i32(U != -515396075520) != 0 {
		g = z
		goto c
	}
	if U == -493921239040 {
		goto i
	}
	W = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(T) != 0))
d:
	*(*int64)(unsafe.Add(a, uint32(y))) = W
	Z = 8
	aa = 1
	ab = z + aa
	if j != ab {
		x = x + Z
		y = y + Z
		z = ab
		goto h
	}
	t = aa
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return t
c:
	if g == j {
		t = 1
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | 1
	C = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aQ
	e = j - g
	if 9 <= uint32(e) {
		goto j
	}
	am = C
	an = 0
k:
	K = 3
	ao = w + g<<(uint(K)%32)
	L = an<<(uint(K)%32) + am
	N = ao
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(L))) = bf
	ap = 8
	aq = N + ap
	if uint32(aq) < uint32(ao+e<<(uint(K)%32)) {
		L = L + ap
		N = aq
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ar = aZ + e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar
	as = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	if ar == 0 {
		goto m
	}
	au = 0
	r = au
	av = au
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	u = *(*int64)(unsafe.Add(a, uint32(a0+r)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	aF = u & -4294967296
	if aF != -515396075520 {
		goto o
	}
	i = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(u) != 0))
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+40)))
	*(*int64)(unsafe.Add(a, uint32(a6+g<<3+r))) = i
	aw = 1
	ax = av + aw
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(ax) < uint32(a7) {
		r = r + 8
		av = ax
		goto n
	}
	ay = aw
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = a9
	aA = ay
	aB = a8
q:
	*(*int32)(unsafe.Add(a, uint32(aB))) = az
	S = aA
r:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8637672
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aC == C {
		t = S
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	t = S
	goto b
i:
	k = base.I32_wrap_i64(T)
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if A == 0 {
		W = 0
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(A) < 3 {
		goto s
	}
	B = aO
t:
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	if A != 1 {
		goto u
	}
	V = aD
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aP&8 != 0 {
		goto w
	}
	aE = V
x:
	W = aE
	goto d
s:
	B = k + 8
	goto t
u:
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(B)+4)))
	V = bc<<32 | aD
	goto v
w:
	aE = 0 - V
	goto x
j:
	d = c + 40
	ac = c + 64
	if e == 1 {
		goto y
	}
z:
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = 1
	if e == ad {
		goto A
	}
	E = e + l
	if base.B2i32(uint32(E) < uint32(e))|base.B2i32(134217727 < uint32(E)) != 0 {
		F = 0
		goto e
	}
	ag = 1
	ah = 3
	F = int32(uint32(ag<<(uint(0-base.I32_clz(E<<(uint(ah)%32)-ag))%32)) >> (uint(ah) % 32))
e:
	f = F
f:
	if f == 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aT != ac {
		goto C
	}
	H = f
D:
	m.StepsLeft = b - 1
	n = Fn163(m, d, H)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto E
	}
F:
	J = base.B2i32(n != 0)
g:
	if J == 0 {
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	am = aX
	an = aY
	goto k
C:
	m.StepsLeft = b - 1
	p = Fn163(m, d, f)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto H
	}
I:
	J = base.B2i32(p != 0)
	goto g
y:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aR == ac {
		H = 16
		goto D
	}
	goto z
A:
	if l == 0 {
		F = ad
		goto e
	}
	if 134217727 < uint32(l) {
		f = 0
		goto f
	}
	D = 1
	ae = l << (uint(D) % 32)
	af = ae << 3
	f = base.B2i32(7 < uint32(D<<(uint(0-base.I32_clz(af-D))%32)-af)) | ae
	goto f
B:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G&1 != 0 {
		goto J
	}
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+74)) = uint8(aS)
K:
	J = 0
	goto g
J:
	m.StepsLeft = b - 1
	Fn6732(m, G&-2)
	a = m.M
	b = m.StepsLeft
	goto K
E:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = o + ai
	if !(uint32(aj) < uint32(ai+aU<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
		goto F
	}
	bd = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(o+n))) = bd
	o = o + 8
	goto L
H:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = 0
	I = ak
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = q + ak
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(al) < uint32(I+aV<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, I)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
		goto I
	}
	be = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(q+p))) = be
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = q + 8
	I = aW
	goto M
G:
	S = 0
	goto r
m:
	az = at
	aA = 1
	aB = as
	goto q
N:
	m.StepsLeft = b - 1
	h = Fn5385(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto O
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Q == 0 {
		i = 0
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(Q) < 3 {
		goto P
	}
	R = a3
Q:
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(R))))
	if Q != 1 {
		goto R
	}
	Y = aI
S:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a4&8 != 0 {
		goto T
	}
	aJ = Y
U:
	i = aJ
	goto a
o:
	if aF != -493921239040 {
		goto N
	}
	s = base.I32_wrap_i64(u)
	O = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if O == 0 {
		i = 0
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(O) < 3 {
		goto V
	}
	P = a1
W:
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	if O != 1 {
		goto X
	}
	X = aG
Y:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a2&8 != 0 {
		goto Z
	}
	aH = X
aa:
	i = aH
	goto a
V:
	P = s + 8
	goto W
X:
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(P)+4)))
	X = bg<<32 | aG
	goto Y
Z:
	aH = 0 - X
	goto aa
O:
	ay = 0
	goto p
P:
	R = h + 8
	goto Q
R:
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(R)+4)))
	Y = bh<<32 | aI
	goto S
T:
	aJ = 0 - Y
	goto U
}
func Fn5992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var co, k, l, aI, e, x, cp, P, aJ, cq, aK, aL, cr, Q, cs, y int32
	var aM, R, aN, aO, ct, cu, aP, cv, cw, cx, cy, p, cz, S, aQ, aR int32
	var cA, aS, cB, T, aT, aU, cC, cD, aV, aW, cE, F, U, aX, cF, V int32
	var cG, q, f, z, cH, W, aY, cI, aZ, a0, cJ, X, cK, A, a1, Y int32
	var a2, a3, cL, cM, a4, cN, cO, cP, cQ, r, cR, Z, a5, a6, cS, a7 int32
	var cT, aa, a8, a9, cU, cV, ba, bb, cW, G, ab, bc, cX, ac, cY, i int32
	var cZ, c0, B, c1, ad, C, c2, ae, bd, c3, be, bf, c4, c5, c6, d int32
	var t, D, c7, bg, c8, af, bh, bi, c9, da, ag, db, c, u, bj, bk int32
	var dc, v, H, ah, bl, I, E, bm, ai, aj, bn, bo, bp, ak, al, bq int32
	var br, J, dd, bs, am, de, bt, bu, bv, df, dg, dh, bw, di, bx, dj int32
	var dk, dl, dm, dn, an, by, do, dp, dq, ao, dr, ds, dt, g, du, h int32
	var bz, bA, dv, bB, dw, bC, ap, aq, bD, ar, bE, bF, dx, dy, bG, bH int32
	var bI, bJ, bK, as, bL, bM, K, bN, bO, L, at, bP, bQ, au, bR, bS int32
	var bT, av, bU, aw, ax, ay, dz, bV, bW, bX, bY, bZ, dA, b0, b1, dB int32
	var dC, b2, dD, b3, dE, b4, dF, dG, dH, dI, dJ, az, b5, dK, dL, dM int32
	var aA, dN, dO, dP, dQ, dR, dS, n, dT, dU, dV, dW, b6, b7, dX, b8 int32
	var b9, aB, o, dY, dZ, aC, d0, d1, d2, ca, cb, d3, aD, d4, d5, d6 int32
	var cc, N, d7, cd, aE, ce, aF, cf, aG, cg, d8, ch, ci, cj, ck, j int32
	var d9, s, ea, eb, ec, ed, ee, ef, eg, cl, eh, ei, ej, ek, el, aH int32
	var em, en, cm, w, cn, eo, O, ep int32
	var eq, er, es, et, eu, ev int64
	_, _, _, _, _, _, _, _ = dr, dN, dT, dU, dV, d7, eh, em
	co = m.G0
	k = co - 16
	m.G0 = k
	if uint32(l2) <= 24 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l0 + 36
	B = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1312)))
	if 0 < uint32(c1) {
		goto u
	}
	m.StepsLeft = b - 1
	c6 = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	d = c6
g:
	if d != 0 {
		goto v
	}
w:
	if d == 0 {
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if da != 0 {
		goto y
	}
	dR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	dT = 48
	dU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	dV = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+48)), base.Ui32(dS)))
	dW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if uint32(dW) < uint32(b6) {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	dX = *(*int32)(unsafe.Add(a, uint32(b7)+968))
	if dX != 0 {
		goto a
	}
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	b9 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if b9 == -1 {
		goto z
	}
	aB = b9
A:
	if uint32(b8) < uint32(aB) {
		goto a
	}
	o = b7 + 832
	dY = 5
	dZ = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(dZ+172)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+968))
	if d1 != 0 {
		goto a
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+2349)) = uint16(ca)
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2348)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(o)+2351)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(o)+2340)) = base.I64_extend_i32_u(b8) | base.I64_extend_i32_u(aB)<<32
	if d2 == cb {
		goto B
	}
	ej = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2316)) = uint8(ej)
	ek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if ek != 99 {
		goto a
	}
C:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+3196)), uint32(dY))
	el = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(el)+68))
	em = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aH)+1260)), base.Ui32(int32(2))))
	en = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aH)+1276)), uint32(en))
	m.StepsLeft = b - 1
	Fn7353(m, aH)
	a = m.M
	b = m.StepsLeft
a:
	cm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(cm)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	w = d
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return w
D:
	cn = 0
	eo = m.G0
	O = eo - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(O))) = cn
	m.StepsLeft = b - 1
	ep = Fn10873(m, 8584077, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ep
	base.Wasm_trap_unreachable()
	for {
	}
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1312)))
	if uint32(l2) <= 8 {
		goto E
	}
	if aI != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	cY = Fn3396(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	i = cY
h:
	if i == 0 {
		w = 0
		goto b
	}
	c0 = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(c0))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l2
	er = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = et
	w = i
	goto b
G:
	cZ = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(cZ))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	eq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eq
	w = q
	goto b
E:
	if aI != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	cG = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	q = cG
i:
	if q != 0 {
		goto G
	}
	w = 0
	goto b
H:
	e = l + 1448
	x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = P + 24
	if uint32(aJ) <= uint32(cp) {
		goto I
	}
	Q = 2
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	aM = Fn3680(m, y)
	a = m.M
	b = m.StepsLeft
	if aM == 99 {
		goto J
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if cv != 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cw+832, aM)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, _consts[59]))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cs+cx))))
	if cy != 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	aQ = S + 8
	aR = S + 24
	if uint32(aR) <= uint32(cz) {
		goto K
	}
	m.StepsLeft = b - 1
	cB = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if cB != 99 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = T + 8
	aU = T + 24
	cC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(cC) < uint32(aU) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	*(*int32)(unsafe.Add(a, uint32(T))) = Q | e
	cD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = cD + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aV
	if aV != 200 {
		F = aT
		goto d
	}
	aW = aT
L:
	U = p
	aX = aW
M:
	cF = *(*int32)(unsafe.Add(a, uint32(U)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(U)+156)) = e
	V = aX
k:
	q = V
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	*(*int32)(unsafe.Add(a, uint32(P))) = e | 2
	cq = *(*int32)(unsafe.Add(a, uint32(l)+1464))
	aK = cq + 1
	*(*int32)(unsafe.Add(a, uint32(l)+1464)) = aK
	aL = P + 8
	if aK != 200 {
		q = aL
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(l)+1456)) = cr
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = e
	q = aL
	goto i
d:
	V = F
	goto k
J:
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = R + 8
	aO = R + 24
	ct = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(ct) < uint32(aO) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | e
	cu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = cu + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aP
	if aP != 200 {
		F = aN
		goto d
	}
	U = y
	aX = aN
	goto M
N:
	V = 0
	goto k
c:
	m.StepsLeft = b - 1
	cE = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	F = cE
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	*(*int32)(unsafe.Add(a, uint32(S))) = Q | e
	cA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aS = cA + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aS
	if aS == 200 {
		aW = aQ
		goto L
	}
	F = aQ
	goto d
F:
	f = l + 1448
	z = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	aY = W + 40
	if uint32(aY) <= uint32(cH) {
		goto O
	}
	X = 2
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	a1 = Fn3680(m, A)
	a = m.M
	b = m.StepsLeft
	if a1 == 99 {
		goto P
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if cN != 0 {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cO+832, a1)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, _consts[59]))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK+cP))))
	if cQ != 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = Z + 8
	a6 = Z + 40
	if uint32(a6) <= uint32(cR) {
		goto Q
	}
	m.StepsLeft = b - 1
	cT = Fn3680(m, r)
	a = m.M
	b = m.StepsLeft
	if cT != 99 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	a8 = aa + 8
	a9 = aa + 40
	cU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(cU) < uint32(a9) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	*(*int32)(unsafe.Add(a, uint32(aa))) = X | f
	cV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = cV + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ba
	if ba != 200 {
		G = a8
		goto f
	}
	bb = a8
R:
	ab = r
	bc = bb
S:
	cX = *(*int32)(unsafe.Add(a, uint32(ab)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(ab)+156)) = f
	ac = bc
l:
	i = ac
	goto h
O:
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	*(*int32)(unsafe.Add(a, uint32(W))) = f | 2
	cI = *(*int32)(unsafe.Add(a, uint32(l)+1464))
	aZ = cI + 1
	*(*int32)(unsafe.Add(a, uint32(l)+1464)) = aZ
	a0 = W + 8
	if aZ != 200 {
		i = a0
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+156))
	*(*int32)(unsafe.Add(a, uint32(l)+1456)) = cJ
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = f
	i = a0
	goto h
f:
	ac = G
	goto l
P:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	a2 = Y + 8
	a3 = Y + 40
	cL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(cL) < uint32(a3) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | f
	cM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = cM + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a4
	if a4 != 200 {
		G = a2
		goto f
	}
	ab = A
	bc = a2
	goto S
T:
	ac = 0
	goto l
e:
	m.StepsLeft = b - 1
	cW = Fn3396(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	G = cW
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	*(*int32)(unsafe.Add(a, uint32(Z))) = X | f
	cS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = cS + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a7
	if a7 == 200 {
		bb = a5
		goto R
	}
	G = a5
	goto f
u:
	ad = B + 1448
	C = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	bd = ae + 24
	if !(uint32(bd) <= uint32(c2)) {
		m.StepsLeft = b - 1
		c5 = Fn3395(m, l1, 2, 44, 16, ad)
		a = m.M
		b = m.StepsLeft
		d = c5
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | 2
	c3 = *(*int32)(unsafe.Add(a, uint32(B)+1464))
	be = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(B)+1464)) = be
	bf = ae + 8
	if be != 200 {
		d = bf
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+156))
	*(*int32)(unsafe.Add(a, uint32(B)+1456)) = c4
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = ad
	d = bf
	goto g
U:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	t = *(*int32)(unsafe.Add(a, uint32(k+8)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	c7 = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if c7|base.B2i32(bg != 1) == 0 {
		goto V
	}
	if bg == 3 {
		goto W
	}
	bh = 1040
X:
	bi = bh
Y:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(bi))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c9
	goto w
V:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	af = Fn1061(m, D)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		goto U
	}
	if D != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	bi = 1040
	goto Y
Z:
	base.MemoryCopy(m, af, c8, D)
	goto aa
W:
	bh = 5136
	goto X
x:
	w = 0
	goto b
y:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	db = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	switch db - 2 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		goto a
	}
m:
	dP = 1040
	dQ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(dP))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	w = dQ
	goto b
ab:
	dt = *(*int32)(unsafe.Add(a, uint32(ag)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	du = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = du
	h = g + 40
	bz = k + 12
	bA = 0
	dv = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ap = 32 - bC
	aq = int32(1) << (uint(ap) % 32)
	bD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bD != 0 {
		goto ad
	}
	ar = bA
ae:
	if uint32(int32(uint32(ar*3)>>2)) <= uint32(bB+dw) {
		goto af
	}
	bI = bC
	bJ = ap
	bK = aq
	as = bD
ag:
	bL = -2
	bM = dv * -480352335
	if uint32(bM) <= 1 {
		goto ah
	}
	K = bM & bL
ai:
	bN = int32(uint32(K) >> (uint(bI) % 32))
	bO = 2
	L = as + bN<<(uint(bO)%32)
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(at) < uint32(bO) {
		goto aj
	}
	bQ = -1
	au = 1
	bR = L
	bS = bN
	bT = at
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT | av
	bU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = (au + bS) & int32(int64(bQ<<(uint(bJ)%32))^int64(bQ))
	ax = bU + aw<<2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(av) < uint32(ay) {
		au = au + av
		bR = ax
		bS = aw
		bT = ay
		goto ak
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bV = 2
	bW = ax
	bX = ay
	bY = bU + int32(1)<<(uint(32-dz)%32)<<(uint(bV)%32) + aw<<(uint(bV)%32)
al:
	bZ = 1
	if bX == bZ {
		goto am
	}
	b1 = K
an:
	*(*int32)(unsafe.Add(a, uint32(bW))) = b1
	dB = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = dC + 1
	b2 = bZ
ao:
	if b2 == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+64))
	b3 = dD + dt
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = b3
	dE = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(b3) <= uint32(dE<<3) {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+144))
	dF = *(*int32)(unsafe.Add(a, uint32(b4)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+968))
	if dG == 3 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if dH != 99 {
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	az = dJ - 1
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(b5) <= uint32(az) {
		goto ap
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+az<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(g))) = dL - -1048576
	dM = *(*int32)(unsafe.Add(a, uint32(b4)))
	aA = *(*int32)(unsafe.Add(a, uint32(dM)+68))
	dN = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(aA)+1260)), base.Ui32(int32(1))))
	dO = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aA)+1276)), uint32(dO))
	m.StepsLeft = b - 1
	Fn7353(m, aA)
	a = m.M
	b = m.StepsLeft
n:
	goto a
ac:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	u = c + 868
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+872))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+876))
	if bk == dc {
		goto aq
	}
	bs = bk
ar:
	am = bs + 1
	*(*int32)(unsafe.Add(a, uint32(c)+872)) = am
	if am == 0 {
		goto D
	}
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	bt = de + am<<3
	bu = 8
	bv = bj - bu
	*(*int32)(unsafe.Add(a, uint32(bt-4))) = bv
	*(*int32)(unsafe.Add(a, uint32(bt-bu))) = d
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv)))))
	if 1 < uint32(df) {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bj-4)))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bw = dg + dh + 8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bw
	di = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if uint32(bw) <= uint32(di<<3) {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dj = *(*int32)(unsafe.Add(a, uint32(bx)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+968))
	if dk == 3 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if dl != 99 {
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = dn - 1
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(by) <= uint32(an) {
		goto as
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(do+an<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 32
	*(*int32)(unsafe.Add(a, uint32(c))) = dp - -1048576
	dq = *(*int32)(unsafe.Add(a, uint32(bx)))
	ao = *(*int32)(unsafe.Add(a, uint32(dq)+68))
	dr = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ao)+1260)), base.Ui32(int32(1))))
	ds = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ao)+1276)), uint32(ds))
	m.StepsLeft = b - 1
	Fn7353(m, ao)
	a = m.M
	b = m.StepsLeft
o:
	goto a
aq:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == c+880 {
		I = 16
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if H == 0 {
		I = 1
		goto p
	}
	if 134217727 < uint32(H) {
		goto at
	}
	ah = 1
	bl = H << 4
	I = H<<(uint(ah)%32) | base.B2i32(7 < uint32(ah<<(uint(0-base.I32_clz(bl-ah))%32)-bl))
p:
	m.StepsLeft = b - 1
	E = Fn1061(m, I<<3)
	a = m.M
	b = m.StepsLeft
	if c+880 == v {
		goto au
	}
	if E == 0 {
		goto av
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bp != 0 {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	J = 1
j:
	if J == 0 {
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+872))
	bs = dd
	goto ar
at:
	J = 0
	goto j
au:
	if E == 0 {
		goto ay
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bm == 0 {
		goto q
	}
	ai = E
	aj = v
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = eu
	bn = 8
	bo = aj + bn
	if uint32(bo) < uint32(v+bm<<3) {
		ai = ai + bn
		aj = bo
		goto az
	}
	goto q
ay:
	J = 0
	goto j
av:
	J = 0
	goto j
aw:
	ak = E
	al = v
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = ev
	bq = 8
	br = al + bq
	if uint32(br) < uint32(v+bp<<3) {
		ak = ak + bq
		al = br
		goto aA
	}
	goto ax
as:
	m.StepsLeft = b - 1
	Fn10874(m, an, by)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ar = aq
	goto ae
af:
	bE = 2
	if uint32(bB) < uint32(int32(uint32(ar)>>(uint(bE)%32))) {
		goto aB
	}
	bF = aq
aC:
	m.StepsLeft = b - 1
	dx = Fn1135(m, h, bF)
	a = m.M
	b = m.StepsLeft
	if dx == 2 {
		b2 = bA
		goto ao
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bH = 32 - bG
	bI = bG
	bJ = bH
	bK = int32(1) << (uint(bH) % 32)
	as = dy
	goto ag
aB:
	bF = bE << (uint(ap) % 32)
	goto aC
ah:
	K = bL
	goto ai
aj:
	if as != 0 {
		goto aD
	}
	bP = 0
aE:
	bW = L
	bX = at
	bY = L + bP<<2
	goto al
aD:
	bP = bK
	goto aE
am:
	dA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dA - b0
	b1 = K | b0
	goto an
ap:
	m.StepsLeft = b - 1
	Fn10874(m, az, b5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aB = b6
	goto A
B:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	aD = *(*int32)(unsafe.Add(a, uint32(d3)+68))
	if aD != aC {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+968))
	if d5&-2 == 2 {
		goto r
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(d6)+3668)) = uint8(cc)
	N = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	d7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(N)+4020)), base.Ui32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(N)+944))
	if cd == 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(N)+940))
	ce = cd << 2
	aF = ce - 4
	cf = 28
	if aF&cf != cf {
		goto aF
	}
	ck = aE
aG:
	if uint32(aF) < 28 {
		goto s
	}
	j = ck
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(j)))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(d9)+2316)) = uint8(s)
	ea = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(ea)+2316)) = uint8(s)
	eb = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(eb)+2316)) = uint8(s)
	ec = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(ec)+2316)) = uint8(s)
	ed = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(ed)+2316)) = uint8(s)
	ee = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(ee)+2316)) = uint8(s)
	ef = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(ef)+2316)) = uint8(s)
	eg = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(eg)+2316)) = uint8(s)
	cl = j + 32
	if cl != aE+ce {
		j = cl
		goto aH
	}
s:
	eh = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(N)+4020)), base.Ui32(int32(1))))
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if ei == 99 {
		goto C
	}
	goto a
r:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	aG = aE
	cg = 0 - (int32(uint32(aF)>>2)+1)&7
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(d8)+2316)) = uint8(ch)
	ci = aG + 4
	cj = cg + ch
	if cj != 0 {
		aG = ci
		cg = cj
		goto aI
	}
	ck = ci
	goto aG
}
func Fn6169(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a4, k, Q, a5, R, a6, a7, a8, a9, ba, bb, d, A, bc int32
	var S, bd, T, U, be, bf, V, W, bg, bh, n, i, X, bi, bj, q int32
	var Y, o, bk, B, r, bl, C, bm, Z, aa, bn, ab, bo, ac, bp, bq int32
	var br, ad, D, bs, ae, af, p, bt, bu, bv, s, bw, bx, by, bz, u int32
	var bA, ag, bB, bC, v, ah, bD, bE, e, ai, bF, aj, ak, al, am, an int32
	var bG, bH, bI, bJ, t, bK, bL, ao, ap, bM, bN, aq, ar, bO, bP, f int32
	var as, at, bQ, au, av, aw, ax, bR, bS, bT, ay, az, aA, bU, l, E int32
	var bV, bW, bX, bY, F, j, aB, aC, aD, bZ, G, b0, b1, H, b2, g int32
	var b3, aE, I, aF, b4, w, aG, aH, b5, aI, aJ, aK, aL, aM, b6, b7 int32
	var b8, aN, aO, aP, b9, x, ca, cb, aQ, aR, cc, cd, y, ce, cf, J int32
	var cg, aS, ch, ci, cj, ck, cl, aT, cm, cn, K, co, aU, L, cp, z int32
	var cq, cr, N, cs, ct, aV, cu, cv, O int32
	var aW, P, aX, aY, aZ, a0, a1, a2, a3 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if a5&48 != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a6 != 25437567 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+672))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if a8 == ba {
		goto o
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if bb != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if bc != 0 {
		n = d
		goto a
	}
	S = A - -64
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(d)>>6)&16380-256)))))
	T = int32(uint32(d) >> 3)
	if int32(uint32(bd)>>(uint(T)%32))&1 != 0 {
		n = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+32))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if be != 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bf == 1 {
		n = d
		goto a
	}
	V = 1
	W = T&131071 + V
	bg = 0
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(bh)>>(uint(W)%32))&V == bg {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto q
	}
r:
	if i == 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bk
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	m.StepsLeft = b - 1
	bl = Fn10915(m, l0, r, l2, l3, h+-16, h+-17, 8573815)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto u
	}
	aV = B
v:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	O = aV
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return O
m:
	i = k
	goto b
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
q:
	if k != i {
		k = i
		goto l
	}
	goto r
s:
	X = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, X, 1)
	a = m.M
	b = m.StepsLeft
	O = X
	goto e
t:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Y, 1)
	a = m.M
	b = m.StepsLeft
	O = Y
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bm
	if C != 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(bn+56)))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+224))
	if bo != 0 {
		goto x
	}
	ac = aa + 72
	m.StepsLeft = b - 1
	bp = Fn6632(m, l0, ac, 28, 1)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+56)))
	ad = br
z:
	D = *(*int32)(unsafe.Add(a, uint32(ad)+228))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = D
	af = bs
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	s = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bA = Fn6436(m, bz, l0, u)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto D
	}
	aU = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aU
	L = 0
	if K == L {
		z = L
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)+792))
	*(*int32)(unsafe.Add(a, uint32(K)+792)) = cp - 1
	z = L
c:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	N = z
f:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	aV = N
	goto v
w:
	ae = C
	af = Z
	goto B
x:
	ad = ab
	goto z
y:
	N = 0
	goto f
A:
	N = 0
	goto f
C:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	ah = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == ah)&base.B2i32(v != 25454056) == ah {
		goto F
	}
	if v != 25489056 {
		goto g
	}
G:
	aq = base.I32_wrap_i64(l2)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bP = m.G0
	f = bP - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if as != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	bU = Fn6094(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bU
I:
	E = 0
	if l == E {
		G = E
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(aq)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bO) | -515396075520
	m.StepsLeft = b - 1
	bW = Fn5318(m, l, l0, bV, aq, ar, 1)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		G = E
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX-16))))
	if bY&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	P = *(*int64)(unsafe.Add(a, uint32(j)+48))
	aB = base.I32_wrap_i64(P)
	aX = *(*int64)(unsafe.Add(a, uint32(j)))
	if aX&-4294967296 == -515396075520 {
		goto J
	}
	aC = base.I32_wrap_i64(aX) + F
K:
	aY = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	aD = base.I32_wrap_i64(aY)
	if uint32(aD) < uint32(aB) {
		goto L
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bZ != 0 {
		goto M
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	if uint32(aD) < uint32(base.I32_wrap_i64(a0)+aB) {
		goto N
	}
	a1 = a0 & 4294967295
O:
	a2 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = P & a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1 & a2
d:
	G = l
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto P
	}
Q:
	m.G0 = f + 16
	y = G
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto R
	}
	aS = 0
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aS
	if J != 0 {
		goto T
	}
U:
	if y == 0 {
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.StepsLeft = b - 1
	ck = Fn6436(m, cj, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ck != 0 {
		goto W
	}
	aT = 0
X:
	z = aT
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b2 = m.G0
	g = b2 - 16
	m.G0 = g
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b3 != 0 {
		w = 9
		goto j
	}
	aE = 1
	if uint32(H) <= uint32(aE) {
		goto Y
	}
	I = H
Z:
	aF = (0-I)&7 + I
	if 103 < uint32(aF) {
		w = 25
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>3))+uint32(_consts[60]))))
	w = b4
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	b9 = Fn6081(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b9
ab:
	if x != 0 {
		goto ac
	}
	aR = 0
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+796))
	if cd != 0 {
		goto ae
	}
af:
	m.G0 = g + 16
	y = aR
	goto i
F:
	aW = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if base.B2i32(aW&16 == 0) == 0 {
		goto G
	}
	if aW&128 == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bE = m.G0
	e = bE - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if ai != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	bJ = Fn6093(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bJ
k:
	if t != 0 {
		goto ah
	}
	ap = 0
ai:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+796))
	if bN != 0 {
		goto aj
	}
ak:
	m.G0 = e + 16
	y = ap
	goto i
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = 4
	m.StepsLeft = b - 1
	ak = Fn5881(m, l0, 25494080, bF, ai, aj, 8192)
	a = m.M
	b = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	if ak != 0 {
		an = 0
		m.StepsLeft = b - 1
		bG = Fn1633(m, l0, 9, an, e+12, an)
		a = m.M
		b = m.StepsLeft
		bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bH))) = bI
		t = bG
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	t = 0
	goto k
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bL = Fn5318(m, t, l0, bK, base.I32_wrap_i64(l2), bD, 1)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto al
	}
	ao = 0
am:
	ap = ao
	goto ai
al:
	ao = t
	goto am
aj:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto ak
H:
	at = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	au = Fn5881(m, l0, 25494368, bQ, as, 7, at)
	a = m.M
	b = m.StepsLeft
	av = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	if au != 0 {
		goto an
	}
	ay = at
	az = aw
	aA = av
ao:
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	l = ay
	goto I
an:
	ax = 0
	m.StepsLeft = b - 1
	bR = Fn1633(m, l0, 17, ax, f+12, ax)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = bR
	az = bT
	aA = bS
	goto ao
J:
	aC = F
	goto K
L:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aZ
	goto d
N:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a3
	goto d
M:
	a1 = aY - P
	goto O
P:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto Q
Y:
	I = aE
	goto Z
aa:
	aH = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = 4
	m.StepsLeft = b - 1
	aJ = Fn5881(m, l0, 25493792, b5, aG, aI, aH)
	a = m.M
	b = m.StepsLeft
	aK = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aJ
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aI
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	if aJ != 0 {
		goto ap
	}
	aN = aH
	aO = aL
	aP = aK
aq:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	x = aN
	goto ab
ap:
	aM = 0
	m.StepsLeft = b - 1
	b6 = Fn1633(m, l0, (w+2)&255, aM, g+12, aM)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = b6
	aO = b8
	aP = b7
	goto aq
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	cb = Fn5318(m, x, l0, ca, base.I32_wrap_i64(l2), H, 1)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto ar
	}
	aQ = 0
as:
	aR = aQ
	goto ad
ar:
	aQ = x
	goto as
ae:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto af
R:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = cg
	goto S
T:
	ch = *(*int32)(unsafe.Add(a, uint32(J)+792))
	*(*int32)(unsafe.Add(a, uint32(J)+792)) = ch - 1
	goto U
V:
	z = 0
	goto c
W:
	aT = cl
	goto X
D:
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = co
	goto E
}
func Fn6171(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a4, k, Q, a5, R, a6, a7, a8, a9, ba, bb, d, A, bc int32
	var S, bd, T, U, be, bf, V, W, bg, bh, n, i, X, bi, bj, q int32
	var Y, o, bk, B, r, bl, C, bm, Z, aa, bn, ab, bo, ac, bp, bq int32
	var br, ad, D, bs, ae, af, p, bt, bu, bv, s, bw, bx, by, bz, u int32
	var bA, ag, bB, bC, v, ah, bD, bE, e, ai, bF, aj, ak, al, am, an int32
	var bG, bH, bI, bJ, t, bK, bL, ao, ap, bM, bN, aq, ar, bO, bP, f int32
	var as, at, bQ, au, av, aw, ax, bR, bS, bT, ay, az, aA, bU, l, E int32
	var bV, bW, bX, bY, F, j, aB, aC, aD, bZ, G, b0, b1, H, b2, g int32
	var b3, aE, I, aF, b4, w, aG, aH, b5, aI, aJ, aK, aL, aM, b6, b7 int32
	var b8, aN, aO, aP, b9, x, ca, cb, aQ, aR, cc, cd, y, ce, cf, J int32
	var cg, aS, ch, ci, cj, ck, cl, aT, cm, cn, K, co, aU, L, cp, z int32
	var cq, cr, N, cs, ct, aV, cu, cv, O int32
	var aW, P, aX, aY, aZ, a0, a1, a2, a3 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if a5&48 != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a6 != 25437567 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+672))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if a8 == ba {
		goto o
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if bb != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if bc != 0 {
		n = d
		goto a
	}
	S = A - -64
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(d)>>6)&16380-256)))))
	T = int32(uint32(d) >> 3)
	if int32(uint32(bd)>>(uint(T)%32))&1 != 0 {
		n = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+32))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if be != 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bf == 1 {
		n = d
		goto a
	}
	V = 1
	W = T&131071 + V
	bg = 0
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(bh)>>(uint(W)%32))&V == bg {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto q
	}
r:
	if i == 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bk
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	m.StepsLeft = b - 1
	bl = Fn10915(m, l0, r, l2, l3, h+-16, h+-17, 8573766)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto u
	}
	aV = B
v:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	O = aV
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return O
m:
	i = k
	goto b
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
q:
	if k != i {
		k = i
		goto l
	}
	goto r
s:
	X = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, X, 1)
	a = m.M
	b = m.StepsLeft
	O = X
	goto e
t:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Y, 1)
	a = m.M
	b = m.StepsLeft
	O = Y
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bm
	if C != 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(bn+56)))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+232))
	if bo != 0 {
		goto x
	}
	ac = aa + 72
	m.StepsLeft = b - 1
	bp = Fn6632(m, l0, ac, 29, 1)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+56)))
	ad = br
z:
	D = *(*int32)(unsafe.Add(a, uint32(ad)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = D
	af = bs
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	s = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bA = Fn6436(m, bz, l0, u)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto D
	}
	aU = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aU
	L = 0
	if K == L {
		z = L
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)+792))
	*(*int32)(unsafe.Add(a, uint32(K)+792)) = cp - 1
	z = L
c:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	N = z
f:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	aV = N
	goto v
w:
	ae = C
	af = Z
	goto B
x:
	ad = ab
	goto z
y:
	N = 0
	goto f
A:
	N = 0
	goto f
C:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	ah = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == ah)&base.B2i32(v != 25454056) == ah {
		goto F
	}
	if v != 25489056 {
		goto g
	}
G:
	aq = base.I32_wrap_i64(l2)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bP = m.G0
	f = bP - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if as != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	bU = Fn6096(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bU
I:
	E = 0
	if l == E {
		G = E
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(aq)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bO) | -515396075520
	m.StepsLeft = b - 1
	bW = Fn5318(m, l, l0, bV, aq, ar, 1)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		G = E
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX-16))))
	if bY&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	P = *(*int64)(unsafe.Add(a, uint32(j)+48))
	aB = base.I32_wrap_i64(P)
	aX = *(*int64)(unsafe.Add(a, uint32(j)))
	if aX&-4294967296 == -515396075520 {
		goto J
	}
	aC = base.I32_wrap_i64(aX) + F
K:
	aY = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	aD = base.I32_wrap_i64(aY)
	if uint32(aD) < uint32(aB) {
		goto L
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bZ != 0 {
		goto M
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	if uint32(aD) < uint32(base.I32_wrap_i64(a0)+aB) {
		goto N
	}
	a1 = a0 & 4294967295
O:
	a2 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = P & a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1 & a2
d:
	G = l
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto P
	}
Q:
	m.G0 = f + 16
	y = G
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto R
	}
	aS = 0
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aS
	if J != 0 {
		goto T
	}
U:
	if y == 0 {
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.StepsLeft = b - 1
	ck = Fn6436(m, cj, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ck != 0 {
		goto W
	}
	aT = 0
X:
	z = aT
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b2 = m.G0
	g = b2 - 16
	m.G0 = g
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b3 != 0 {
		w = 9
		goto j
	}
	aE = 1
	if uint32(H) <= uint32(aE) {
		goto Y
	}
	I = H
Z:
	aF = (0-I)&7 + I
	if 103 < uint32(aF) {
		w = 25
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>3))+uint32(_consts[60]))))
	w = b4
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	b9 = Fn6082(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b9
ab:
	if x != 0 {
		goto ac
	}
	aR = 0
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+796))
	if cd != 0 {
		goto ae
	}
af:
	m.G0 = g + 16
	y = aR
	goto i
F:
	aW = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if base.B2i32(aW&16 == 0) == 0 {
		goto G
	}
	if aW&128 == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bE = m.G0
	e = bE - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if ai != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	bJ = Fn6095(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bJ
k:
	if t != 0 {
		goto ah
	}
	ap = 0
ai:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+796))
	if bN != 0 {
		goto aj
	}
ak:
	m.G0 = e + 16
	y = ap
	goto i
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = 4
	m.StepsLeft = b - 1
	ak = Fn5881(m, l0, 25494104, bF, ai, aj, 8192)
	a = m.M
	b = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	if ak != 0 {
		an = 0
		m.StepsLeft = b - 1
		bG = Fn1633(m, l0, 9, an, e+12, an)
		a = m.M
		b = m.StepsLeft
		bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bH))) = bI
		t = bG
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	t = 0
	goto k
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bL = Fn5318(m, t, l0, bK, base.I32_wrap_i64(l2), bD, 1)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto al
	}
	ao = 0
am:
	ap = ao
	goto ai
al:
	ao = t
	goto am
aj:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto ak
H:
	at = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	au = Fn5881(m, l0, 25494392, bQ, as, 7, at)
	a = m.M
	b = m.StepsLeft
	av = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	if au != 0 {
		goto an
	}
	ay = at
	az = aw
	aA = av
ao:
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	l = ay
	goto I
an:
	ax = 0
	m.StepsLeft = b - 1
	bR = Fn1633(m, l0, 17, ax, f+12, ax)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = bR
	az = bT
	aA = bS
	goto ao
J:
	aC = F
	goto K
L:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aZ
	goto d
N:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a3
	goto d
M:
	a1 = aY - P
	goto O
P:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto Q
Y:
	I = aE
	goto Z
aa:
	aH = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = 4
	m.StepsLeft = b - 1
	aJ = Fn5881(m, l0, 25493816, b5, aG, aI, aH)
	a = m.M
	b = m.StepsLeft
	aK = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aJ
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aI
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	if aJ != 0 {
		goto ap
	}
	aN = aH
	aO = aL
	aP = aK
aq:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	x = aN
	goto ab
ap:
	aM = 0
	m.StepsLeft = b - 1
	b6 = Fn1633(m, l0, (w+2)&255, aM, g+12, aM)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = b6
	aO = b8
	aP = b7
	goto aq
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	cb = Fn5318(m, x, l0, ca, base.I32_wrap_i64(l2), H, 1)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto ar
	}
	aQ = 0
as:
	aR = aQ
	goto ad
ar:
	aQ = x
	goto as
ae:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto af
R:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = cg
	goto S
T:
	ch = *(*int32)(unsafe.Add(a, uint32(J)+792))
	*(*int32)(unsafe.Add(a, uint32(J)+792)) = ch - 1
	goto U
V:
	z = 0
	goto c
W:
	aT = cl
	goto X
D:
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = co
	goto E
}
func Fn6173(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a4, k, R, a5, S, a6, a7, a8, a9, ba, bb, d, A, bc int32
	var T, bd, U, V, be, bf, W, X, bg, bh, n, i, Y, bi, bj, q int32
	var Z, o, bk, B, r, aa, bl, C, bm, ab, ac, bn, ad, bo, ae, bp int32
	var bq, br, af, D, bs, ag, ah, p, bt, bu, bv, s, bw, bx, by, bz int32
	var u, bA, ai, bB, bC, v, aj, bD, bE, e, ak, bF, al, am, an, ao int32
	var ap, bG, bH, bI, bJ, t, bK, bL, aq, ar, bM, bN, as, at, bO, bP int32
	var f, au, av, bQ, aw, ax, ay, az, bR, bS, bT, aA, aB, aC, bU, l int32
	var E, bV, bW, bX, bY, F, j, aD, G, H, bZ, aE, aF, I, b0, b1 int32
	var aG, b2, g, b3, J, aH, K, aI, b4, w, aJ, aK, b5, aL, aM, aN int32
	var aO, aP, b6, b7, b8, aQ, aR, aS, b9, x, ca, cb, aT, aU, cc, cd int32
	var y, ce, cf, L, cg, aV, ch, ci, cj, ck, cl, aW, cm, cn, N, co int32
	var aX, O, cp, z, cq, cr, P, cs, ct, aY, cu, cv, Q int32
	var aZ, a0, a1, a2, a3 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if a5&48 != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if a6 != 25437567 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+672))
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if a8 == ba {
		goto p
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if bb != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if bc != 0 {
		n = d
		goto a
	}
	T = A - -64
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(d)>>6)&16380-256)))))
	U = int32(uint32(d) >> 3)
	if int32(uint32(bd)>>(uint(U)%32))&1 != 0 {
		n = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+32))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if be != 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bf == 1 {
		n = d
		goto a
	}
	W = 1
	X = U&131071 + W
	bg = 0
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(X)>>3)&32764-256)))))
	if int32(uint32(bh)>>(uint(X)%32))&W == bg {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto r
	}
s:
	if i == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bk
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	aa = 1
	m.StepsLeft = b - 1
	bl = Fn10916(m, l0, r, l2, l3, h+-16, h+-17, aa, 8574734, 8578224, aa, 1)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto v
	}
	aY = B
w:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	Q = aY
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return Q
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	i = k
	goto b
q:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
r:
	if k != i {
		k = i
		goto m
	}
	goto s
t:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, Y, 1)
	a = m.M
	b = m.StepsLeft
	Q = Y
	goto e
u:
	Z = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Z, 1)
	a = m.M
	b = m.StepsLeft
	Q = Z
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bm
	if C != 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(bn+56)))
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+240))
	if bo != 0 {
		goto y
	}
	ae = ac + 72
	m.StepsLeft = b - 1
	bp = Fn6632(m, l0, ae, 30, 1)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+56)))
	af = br
A:
	D = *(*int32)(unsafe.Add(a, uint32(af)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = D
	ah = bs
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	s = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bA = Fn6436(m, bz, l0, u)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto D
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto E
	}
	aX = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	O = 0
	if N == O {
		z = O
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(N)+792))
	*(*int32)(unsafe.Add(a, uint32(N)+792)) = cp - 1
	z = O
c:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	P = z
f:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	aY = P
	goto w
x:
	ag = C
	ah = ab
	goto C
y:
	af = ad
	goto A
z:
	P = 0
	goto f
B:
	P = 0
	goto f
D:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	aj = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == aj)&base.B2i32(v != 25454056) == aj {
		goto G
	}
	if v != 25489056 {
		goto g
	}
H:
	as = base.I32_wrap_i64(l2)
	at = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bP = m.G0
	f = bP - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if au != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bU = Fn6098(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bU
J:
	E = 0
	if l == E {
		I = E
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(as)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(at)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bO) | -515396075520
	m.StepsLeft = b - 1
	bW = Fn5318(m, l, l0, bV, as, at, 2)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		I = E
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX-16))))
	if bY&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	a0 = *(*int64)(unsafe.Add(a, uint32(j)))
	if a0&-4294967296 == -515396075520 {
		goto K
	}
	aD = base.I32_wrap_i64(a0) + F
L:
	G = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	H = base.I32_wrap_i64(a1)
	if uint32(G) < uint32(H) {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bZ != 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if uint32(H+aE<<1) <= uint32(G) {
		aF = aE
		goto i
	}
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a3
d:
	I = l
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto O
	}
P:
	m.G0 = f + 16
	y = I
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto Q
	}
	aV = 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	if L != 0 {
		goto S
	}
T:
	if y == 0 {
		goto U
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.StepsLeft = b - 1
	ck = Fn6436(m, cj, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ck != 0 {
		goto V
	}
	aW = 0
W:
	z = aW
	goto c
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b2 = m.G0
	g = b2 - 16
	m.G0 = g
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b3 != 0 {
		w = 9
		goto k
	}
	J = 1
	aH = aG << (uint(J) % 32)
	if uint32(aH) <= uint32(J) {
		goto X
	}
	K = aH
Y:
	aI = (0-K)&7 + K
	if 103 < uint32(aI) {
		w = 25
		goto k
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>3))+uint32(_consts[60]))))
	w = b4
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aJ != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	b9 = Fn6083(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b9
aa:
	if x != 0 {
		goto ab
	}
	aU = 0
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+796))
	if cd != 0 {
		goto ad
	}
ae:
	m.G0 = g + 16
	y = aU
	goto j
G:
	aZ = *(*int64)(unsafe.Add(a, uint32(ai+40)))
	if base.B2i32(aZ&16 == 0) == 0 {
		goto H
	}
	if aZ&128 == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bE = m.G0
	e = bE - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if ak != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bJ = Fn6097(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bJ
l:
	if t != 0 {
		goto ag
	}
	ar = 0
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+796))
	if bN != 0 {
		goto ai
	}
aj:
	m.G0 = e + 16
	y = ar
	goto j
af:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = 4
	m.StepsLeft = b - 1
	am = Fn5881(m, l0, 25494128, bF, ak, al, 8192)
	a = m.M
	b = m.StepsLeft
	an = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + al
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	if am != 0 {
		ap = 0
		m.StepsLeft = b - 1
		bG = Fn1633(m, l0, 9, ap, e+12, ap)
		a = m.M
		b = m.StepsLeft
		bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bH))) = bI
		t = bG
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	t = 0
	goto l
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bL = Fn5318(m, t, l0, bK, base.I32_wrap_i64(l2), bD, 2)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto ak
	}
	aq = 0
al:
	ar = aq
	goto ah
ak:
	aq = t
	goto al
ai:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto aj
I:
	av = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	aw = Fn5881(m, l0, 25494416, bQ, au, 7, av)
	a = m.M
	b = m.StepsLeft
	ax = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	if aw != 0 {
		goto am
	}
	aA = av
	aB = ay
	aC = ax
an:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	l = aA
	goto J
am:
	az = 0
	m.StepsLeft = b - 1
	bR = Fn1633(m, l0, 17, az, f+12, az)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = bR
	aB = bT
	aC = bS
	goto an
K:
	aD = F
	goto L
M:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a1 & 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aF)
	goto d
N:
	aF = int32(uint32(G-H) >> 1)
	goto i
O:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto P
X:
	K = J
	goto Y
Z:
	aK = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aL = 4
	m.StepsLeft = b - 1
	aM = Fn5881(m, l0, 25493840, b5, aJ, aL, aK)
	a = m.M
	b = m.StepsLeft
	aN = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aM
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aL
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	if aM != 0 {
		goto ao
	}
	aQ = aK
	aR = aO
	aS = aN
ap:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	x = aQ
	goto aa
ao:
	aP = 0
	m.StepsLeft = b - 1
	b6 = Fn1633(m, l0, (w+2)&255, aP, g+12, aP)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = b6
	aR = b8
	aS = b7
	goto ap
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	cb = Fn5318(m, x, l0, ca, base.I32_wrap_i64(l2), aG, 2)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto aq
	}
	aT = 0
ar:
	aU = aT
	goto ac
aq:
	aT = x
	goto ar
ad:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = cg
	goto R
S:
	ch = *(*int32)(unsafe.Add(a, uint32(L)+792))
	*(*int32)(unsafe.Add(a, uint32(L)+792)) = ch - 1
	goto T
U:
	z = 0
	goto c
V:
	aW = cl
	goto W
E:
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aX = co
	goto F
}
func Fn6175(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a4, k, R, a5, S, a6, a7, a8, a9, ba, bb, d, A, bc int32
	var T, bd, U, V, be, bf, W, X, bg, bh, n, i, Y, bi, bj, q int32
	var Z, o, bk, B, r, aa, bl, C, bm, ab, ac, bn, ad, bo, ae, bp int32
	var bq, br, af, D, bs, ag, ah, p, bt, bu, bv, s, bw, bx, by, bz int32
	var u, bA, ai, bB, bC, v, aj, bD, bE, e, ak, bF, al, am, an, ao int32
	var ap, bG, bH, bI, bJ, t, bK, bL, aq, ar, bM, bN, as, at, bO, bP int32
	var f, au, av, bQ, aw, ax, ay, az, bR, bS, bT, aA, aB, aC, bU, l int32
	var E, bV, bW, bX, bY, F, j, aD, G, H, bZ, aE, aF, I, b0, b1 int32
	var aG, b2, g, b3, J, aH, K, aI, b4, w, aJ, aK, b5, aL, aM, aN int32
	var aO, aP, b6, b7, b8, aQ, aR, aS, b9, x, ca, cb, aT, aU, cc, cd int32
	var y, ce, cf, L, cg, aV, ch, ci, cj, ck, cl, aW, cm, cn, N, co int32
	var aX, O, cp, z, cq, cr, P, cs, ct, aY, cu, cv, Q int32
	var aZ, a0, a1, a2, a3 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if a5&48 != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if a6 != 25437567 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+672))
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if a8 == ba {
		goto p
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if bb != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if bc != 0 {
		n = d
		goto a
	}
	T = A - -64
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(d)>>6)&16380-256)))))
	U = int32(uint32(d) >> 3)
	if int32(uint32(bd)>>(uint(U)%32))&1 != 0 {
		n = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+32))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if be != 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bf == 1 {
		n = d
		goto a
	}
	W = 1
	X = U&131071 + W
	bg = 0
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(X)>>3)&32764-256)))))
	if int32(uint32(bh)>>(uint(X)%32))&W == bg {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto r
	}
s:
	if i == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bk
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	aa = 1
	m.StepsLeft = b - 1
	bl = Fn10916(m, l0, r, l2, l3, h+-16, h+-17, aa, 8574681, 8578224, aa, 1)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto v
	}
	aY = B
w:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	Q = aY
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return Q
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	i = k
	goto b
q:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
r:
	if k != i {
		k = i
		goto m
	}
	goto s
t:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, Y, 1)
	a = m.M
	b = m.StepsLeft
	Q = Y
	goto e
u:
	Z = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Z, 1)
	a = m.M
	b = m.StepsLeft
	Q = Z
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bm
	if C != 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(bn+56)))
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+248))
	if bo != 0 {
		goto y
	}
	ae = ac + 72
	m.StepsLeft = b - 1
	bp = Fn6632(m, l0, ae, 31, 1)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+56)))
	af = br
A:
	D = *(*int32)(unsafe.Add(a, uint32(af)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = D
	ah = bs
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	s = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bA = Fn6436(m, bz, l0, u)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto D
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto E
	}
	aX = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	O = 0
	if N == O {
		z = O
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(N)+792))
	*(*int32)(unsafe.Add(a, uint32(N)+792)) = cp - 1
	z = O
c:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	P = z
f:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	aY = P
	goto w
x:
	ag = C
	ah = ab
	goto C
y:
	af = ad
	goto A
z:
	P = 0
	goto f
B:
	P = 0
	goto f
D:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	aj = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == aj)&base.B2i32(v != 25454056) == aj {
		goto G
	}
	if v != 25489056 {
		goto g
	}
H:
	as = base.I32_wrap_i64(l2)
	at = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bP = m.G0
	f = bP - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if au != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bU = Fn6100(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bU
J:
	E = 0
	if l == E {
		I = E
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(as)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(at)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bO) | -515396075520
	m.StepsLeft = b - 1
	bW = Fn5318(m, l, l0, bV, as, at, 2)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		I = E
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX-16))))
	if bY&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	a0 = *(*int64)(unsafe.Add(a, uint32(j)))
	if a0&-4294967296 == -515396075520 {
		goto K
	}
	aD = base.I32_wrap_i64(a0) + F
L:
	G = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	H = base.I32_wrap_i64(a1)
	if uint32(G) < uint32(H) {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bZ != 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if uint32(H+aE<<1) <= uint32(G) {
		aF = aE
		goto i
	}
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a3
d:
	I = l
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto O
	}
P:
	m.G0 = f + 16
	y = I
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto Q
	}
	aV = 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	if L != 0 {
		goto S
	}
T:
	if y == 0 {
		goto U
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.StepsLeft = b - 1
	ck = Fn6436(m, cj, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ck != 0 {
		goto V
	}
	aW = 0
W:
	z = aW
	goto c
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b2 = m.G0
	g = b2 - 16
	m.G0 = g
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b3 != 0 {
		w = 9
		goto k
	}
	J = 1
	aH = aG << (uint(J) % 32)
	if uint32(aH) <= uint32(J) {
		goto X
	}
	K = aH
Y:
	aI = (0-K)&7 + K
	if 103 < uint32(aI) {
		w = 25
		goto k
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>3))+uint32(_consts[60]))))
	w = b4
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aJ != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	b9 = Fn6084(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b9
aa:
	if x != 0 {
		goto ab
	}
	aU = 0
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+796))
	if cd != 0 {
		goto ad
	}
ae:
	m.G0 = g + 16
	y = aU
	goto j
G:
	aZ = *(*int64)(unsafe.Add(a, uint32(ai+40)))
	if base.B2i32(aZ&16 == 0) == 0 {
		goto H
	}
	if aZ&128 == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bE = m.G0
	e = bE - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if ak != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bJ = Fn6099(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bJ
l:
	if t != 0 {
		goto ag
	}
	ar = 0
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+796))
	if bN != 0 {
		goto ai
	}
aj:
	m.G0 = e + 16
	y = ar
	goto j
af:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = 4
	m.StepsLeft = b - 1
	am = Fn5881(m, l0, 25494152, bF, ak, al, 8192)
	a = m.M
	b = m.StepsLeft
	an = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + al
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	if am != 0 {
		ap = 0
		m.StepsLeft = b - 1
		bG = Fn1633(m, l0, 9, ap, e+12, ap)
		a = m.M
		b = m.StepsLeft
		bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bH))) = bI
		t = bG
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	t = 0
	goto l
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bL = Fn5318(m, t, l0, bK, base.I32_wrap_i64(l2), bD, 2)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto ak
	}
	aq = 0
al:
	ar = aq
	goto ah
ak:
	aq = t
	goto al
ai:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto aj
I:
	av = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	aw = Fn5881(m, l0, 25494440, bQ, au, 7, av)
	a = m.M
	b = m.StepsLeft
	ax = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	if aw != 0 {
		goto am
	}
	aA = av
	aB = ay
	aC = ax
an:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	l = aA
	goto J
am:
	az = 0
	m.StepsLeft = b - 1
	bR = Fn1633(m, l0, 17, az, f+12, az)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = bR
	aB = bT
	aC = bS
	goto an
K:
	aD = F
	goto L
M:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a1 & 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aF)
	goto d
N:
	aF = int32(uint32(G-H) >> 1)
	goto i
O:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto P
X:
	K = J
	goto Y
Z:
	aK = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aL = 4
	m.StepsLeft = b - 1
	aM = Fn5881(m, l0, 25493864, b5, aJ, aL, aK)
	a = m.M
	b = m.StepsLeft
	aN = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aM
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aL
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	if aM != 0 {
		goto ao
	}
	aQ = aK
	aR = aO
	aS = aN
ap:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	x = aQ
	goto aa
ao:
	aP = 0
	m.StepsLeft = b - 1
	b6 = Fn1633(m, l0, (w+2)&255, aP, g+12, aP)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = b6
	aR = b8
	aS = b7
	goto ap
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	cb = Fn5318(m, x, l0, ca, base.I32_wrap_i64(l2), aG, 2)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto aq
	}
	aT = 0
ar:
	aU = aT
	goto ac
aq:
	aT = x
	goto ar
ad:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = cg
	goto R
S:
	ch = *(*int32)(unsafe.Add(a, uint32(L)+792))
	*(*int32)(unsafe.Add(a, uint32(L)+792)) = ch - 1
	goto T
U:
	z = 0
	goto c
V:
	aW = cl
	goto W
E:
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aX = co
	goto F
}
func Fn6177(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a3, k, Q, a4, R, a5, a6, a7, a8, a9, ba, d, A, bb int32
	var S, bc, T, U, bd, be, V, W, bf, bg, n, i, X, bh, bi, q int32
	var Y, o, bj, B, r, bk, C, bl, Z, aa, bm, ab, bn, ac, bo, bp int32
	var bq, ad, D, br, ae, af, p, bs, bt, bu, s, bv, bw, bx, by, u int32
	var bz, ag, bA, bB, v, ah, bC, bD, e, ai, bE, aj, ak, al, am, an int32
	var bF, bG, bH, bI, t, bJ, bK, ao, ap, bL, bM, aq, ar, bN, bO, f int32
	var as, at, bP, au, av, aw, ax, bQ, bR, bS, ay, az, aA, bT, l, E int32
	var bU, bV, bW, bX, F, j, aB, G, H, bY, aC, aD, I, bZ, b0, aE int32
	var b1, g, b2, aF, aG, J, aH, b3, w, aI, aJ, b4, aK, aL, aM, aN int32
	var aO, b5, b6, b7, aP, aQ, aR, b8, x, b9, ca, aS, aT, cb, cc, y int32
	var cd, ce, K, cf, aU, cg, ch, ci, cj, ck, aV, cl, cm, L, cn, aW int32
	var N, co, z, cp, cq, O, cr, cs, aX, ct, cu, P int32
	var aY, aZ, a0, a1, a2 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if a4&48 != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a5 != 25437567 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+672))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a7 == a9 {
		goto p
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if ba != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if bb != 0 {
		n = d
		goto a
	}
	S = A - -64
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(d)>>6)&16380-256)))))
	T = int32(uint32(d) >> 3)
	if int32(uint32(bc)>>(uint(T)%32))&1 != 0 {
		n = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+32))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if bd != 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if be == 1 {
		n = d
		goto a
	}
	V = 1
	W = T&131071 + V
	bf = 0
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(bg)>>(uint(W)%32))&V == bf {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto r
	}
s:
	if i == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bj
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	m.StepsLeft = b - 1
	bk = Fn10916(m, l0, r, l2, l3, h+-16, h+-17, 2, 8577728, 8576576, 3, 2)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto v
	}
	aX = B
w:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	P = aX
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return P
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	i = k
	goto b
q:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
r:
	if k != i {
		k = i
		goto m
	}
	goto s
t:
	X = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, X, 1)
	a = m.M
	b = m.StepsLeft
	P = X
	goto e
u:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Y, 1)
	a = m.M
	b = m.StepsLeft
	P = Y
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bl
	if C != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+256))
	if bn != 0 {
		goto y
	}
	ac = aa + 72
	m.StepsLeft = b - 1
	bo = Fn6632(m, l0, ac, 32, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	ad = bq
A:
	D = *(*int32)(unsafe.Add(a, uint32(ad)+260))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto B
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = D
	af = br
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	s = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bz = Fn6436(m, by, l0, u)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto E
	}
	aW = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aW
	N = 0
	if L == N {
		z = N
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)+792))
	*(*int32)(unsafe.Add(a, uint32(L)+792)) = co - 1
	z = N
c:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	O = z
f:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	aX = O
	goto w
x:
	ae = C
	af = Z
	goto C
y:
	ad = ab
	goto A
z:
	O = 0
	goto f
B:
	O = 0
	goto f
D:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	ah = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == ah)&base.B2i32(v != 25454056) == ah {
		goto G
	}
	if v != 25489056 {
		goto g
	}
H:
	aq = base.I32_wrap_i64(l2)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bO = m.G0
	f = bO - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if as != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bT = Fn6102(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bT
J:
	E = 0
	if l == E {
		I = E
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(aq)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bN) | -515396075520
	m.StepsLeft = b - 1
	bV = Fn5318(m, l, l0, bU, aq, ar, 4)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		I = E
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW-16))))
	if bX&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	aZ = *(*int64)(unsafe.Add(a, uint32(j)))
	if aZ&-4294967296 == -515396075520 {
		goto K
	}
	aB = base.I32_wrap_i64(aZ) + F
L:
	G = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	H = base.I32_wrap_i64(a0)
	if uint32(G) < uint32(H) {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bY != 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if uint32(H+aC<<2) <= uint32(G) {
		aD = aC
		goto i
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
d:
	I = l
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto O
	}
P:
	m.G0 = f + 16
	y = I
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto Q
	}
	aU = 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aU
	if K != 0 {
		goto S
	}
T:
	if y == 0 {
		goto U
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.StepsLeft = b - 1
	cj = Fn6436(m, ci, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cj != 0 {
		goto V
	}
	aV = 0
W:
	z = aV
	goto c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b1 = m.G0
	g = b1 - 16
	m.G0 = g
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b2 != 0 {
		w = 9
		goto k
	}
	aF = 1
	aG = aE << 2
	if uint32(aG) <= uint32(aF) {
		goto X
	}
	J = aG
Y:
	aH = (0-J)&7 + J
	if 103 < uint32(aH) {
		w = 25
		goto k
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>3))+uint32(_consts[60]))))
	w = b3
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	b8 = Fn6085(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b8
aa:
	if x != 0 {
		goto ab
	}
	aT = 0
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+796))
	if cc != 0 {
		goto ad
	}
ae:
	m.G0 = g + 16
	y = aT
	goto j
G:
	aY = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if base.B2i32(aY&16 == 0) == 0 {
		goto H
	}
	if aY&128 == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bD = m.G0
	e = bD - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if ai != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bI = Fn6101(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bI
l:
	if t != 0 {
		goto ag
	}
	ap = 0
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+796))
	if bM != 0 {
		goto ai
	}
aj:
	m.G0 = e + 16
	y = ap
	goto j
af:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = 4
	m.StepsLeft = b - 1
	ak = Fn5881(m, l0, 25494176, bE, ai, aj, 8192)
	a = m.M
	b = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	if ak != 0 {
		an = 0
		m.StepsLeft = b - 1
		bF = Fn1633(m, l0, 9, an, e+12, an)
		a = m.M
		b = m.StepsLeft
		bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bG))) = bH
		t = bF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	t = 0
	goto l
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bK = Fn5318(m, t, l0, bJ, base.I32_wrap_i64(l2), bC, 4)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto ak
	}
	ao = 0
al:
	ap = ao
	goto ah
ak:
	ao = t
	goto al
ai:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto aj
I:
	at = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	au = Fn5881(m, l0, 25494464, bP, as, 7, at)
	a = m.M
	b = m.StepsLeft
	av = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	if au != 0 {
		goto am
	}
	ay = at
	az = aw
	aA = av
an:
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	l = ay
	goto J
am:
	ax = 0
	m.StepsLeft = b - 1
	bQ = Fn1633(m, l0, 17, ax, f+12, ax)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = bQ
	az = bS
	aA = bR
	goto an
K:
	aB = F
	goto L
M:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a0 & 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aD)
	goto d
N:
	aD = int32(uint32(G-H) >> 2)
	goto i
O:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto P
X:
	J = aF
	goto Y
Z:
	aJ = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aK = 4
	m.StepsLeft = b - 1
	aL = Fn5881(m, l0, 25493888, b4, aI, aK, aJ)
	a = m.M
	b = m.StepsLeft
	aM = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aK
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN
	if aL != 0 {
		goto ao
	}
	aP = aJ
	aQ = aN
	aR = aM
ap:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	x = aP
	goto aa
ao:
	aO = 0
	m.StepsLeft = b - 1
	b5 = Fn1633(m, l0, (w+2)&255, aO, g+12, aO)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = b5
	aQ = b7
	aR = b6
	goto ap
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	ca = Fn5318(m, x, l0, b9, base.I32_wrap_i64(l2), aE, 4)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto aq
	}
	aS = 0
ar:
	aT = aS
	goto ac
aq:
	aS = x
	goto ar
ad:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
Q:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = cf
	goto R
S:
	cg = *(*int32)(unsafe.Add(a, uint32(K)+792))
	*(*int32)(unsafe.Add(a, uint32(K)+792)) = cg - 1
	goto T
U:
	z = 0
	goto c
V:
	aV = ck
	goto W
E:
	cn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = cn
	goto F
}
func Fn6179(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a3, k, Q, a4, R, a5, a6, a7, a8, a9, ba, d, A, bb int32
	var S, bc, T, U, bd, be, V, W, bf, bg, n, i, X, bh, bi, q int32
	var Y, o, bj, B, r, bk, C, bl, Z, aa, bm, ab, bn, ac, bo, bp int32
	var bq, ad, D, br, ae, af, p, bs, bt, bu, s, bv, bw, bx, by, u int32
	var bz, ag, bA, bB, v, ah, bC, bD, e, ai, bE, aj, ak, al, am, an int32
	var bF, bG, bH, bI, t, bJ, bK, ao, ap, bL, bM, aq, ar, bN, bO, f int32
	var as, at, bP, au, av, aw, ax, bQ, bR, bS, ay, az, aA, bT, l, E int32
	var bU, bV, bW, bX, F, j, aB, G, H, bY, aC, aD, I, bZ, b0, aE int32
	var b1, g, b2, aF, aG, J, aH, b3, w, aI, aJ, b4, aK, aL, aM, aN int32
	var aO, b5, b6, b7, aP, aQ, aR, b8, x, b9, ca, aS, aT, cb, cc, y int32
	var cd, ce, K, cf, aU, cg, ch, ci, cj, ck, aV, cl, cm, L, cn, aW int32
	var N, co, z, cp, cq, O, cr, cs, aX, ct, cu, P int32
	var aY, aZ, a0, a1, a2 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if a4&48 != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a5 != 25437567 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+672))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a7 == a9 {
		goto p
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if ba != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if bb != 0 {
		n = d
		goto a
	}
	S = A - -64
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(d)>>6)&16380-256)))))
	T = int32(uint32(d) >> 3)
	if int32(uint32(bc)>>(uint(T)%32))&1 != 0 {
		n = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+32))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if bd != 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if be == 1 {
		n = d
		goto a
	}
	V = 1
	W = T&131071 + V
	bf = 0
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(bg)>>(uint(W)%32))&V == bf {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto r
	}
s:
	if i == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bj
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	m.StepsLeft = b - 1
	bk = Fn10916(m, l0, r, l2, l3, h+-16, h+-17, 2, 8577243, 8576576, 3, 2)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto v
	}
	aX = B
w:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	P = aX
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return P
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	i = k
	goto b
q:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
r:
	if k != i {
		k = i
		goto m
	}
	goto s
t:
	X = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, X, 1)
	a = m.M
	b = m.StepsLeft
	P = X
	goto e
u:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Y, 1)
	a = m.M
	b = m.StepsLeft
	P = Y
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bl
	if C != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+264))
	if bn != 0 {
		goto y
	}
	ac = aa + 72
	m.StepsLeft = b - 1
	bo = Fn6632(m, l0, ac, 33, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	ad = bq
A:
	D = *(*int32)(unsafe.Add(a, uint32(ad)+268))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto B
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = D
	af = br
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	s = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bz = Fn6436(m, by, l0, u)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto E
	}
	aW = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aW
	N = 0
	if L == N {
		z = N
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)+792))
	*(*int32)(unsafe.Add(a, uint32(L)+792)) = co - 1
	z = N
c:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	O = z
f:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	aX = O
	goto w
x:
	ae = C
	af = Z
	goto C
y:
	ad = ab
	goto A
z:
	O = 0
	goto f
B:
	O = 0
	goto f
D:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	ah = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == ah)&base.B2i32(v != 25454056) == ah {
		goto G
	}
	if v != 25489056 {
		goto g
	}
H:
	aq = base.I32_wrap_i64(l2)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bO = m.G0
	f = bO - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if as != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bT = Fn6104(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bT
J:
	E = 0
	if l == E {
		I = E
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(aq)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bN) | -515396075520
	m.StepsLeft = b - 1
	bV = Fn5318(m, l, l0, bU, aq, ar, 4)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		I = E
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW-16))))
	if bX&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	aZ = *(*int64)(unsafe.Add(a, uint32(j)))
	if aZ&-4294967296 == -515396075520 {
		goto K
	}
	aB = base.I32_wrap_i64(aZ) + F
L:
	G = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	H = base.I32_wrap_i64(a0)
	if uint32(G) < uint32(H) {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bY != 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if uint32(H+aC<<2) <= uint32(G) {
		aD = aC
		goto i
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
d:
	I = l
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto O
	}
P:
	m.G0 = f + 16
	y = I
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto Q
	}
	aU = 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aU
	if K != 0 {
		goto S
	}
T:
	if y == 0 {
		goto U
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.StepsLeft = b - 1
	cj = Fn6436(m, ci, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cj != 0 {
		goto V
	}
	aV = 0
W:
	z = aV
	goto c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b1 = m.G0
	g = b1 - 16
	m.G0 = g
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b2 != 0 {
		w = 9
		goto k
	}
	aF = 1
	aG = aE << 2
	if uint32(aG) <= uint32(aF) {
		goto X
	}
	J = aG
Y:
	aH = (0-J)&7 + J
	if 103 < uint32(aH) {
		w = 25
		goto k
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>3))+uint32(_consts[60]))))
	w = b3
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	b8 = Fn6086(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b8
aa:
	if x != 0 {
		goto ab
	}
	aT = 0
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+796))
	if cc != 0 {
		goto ad
	}
ae:
	m.G0 = g + 16
	y = aT
	goto j
G:
	aY = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if base.B2i32(aY&16 == 0) == 0 {
		goto H
	}
	if aY&128 == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bD = m.G0
	e = bD - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if ai != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bI = Fn6103(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bI
l:
	if t != 0 {
		goto ag
	}
	ap = 0
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+796))
	if bM != 0 {
		goto ai
	}
aj:
	m.G0 = e + 16
	y = ap
	goto j
af:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = 4
	m.StepsLeft = b - 1
	ak = Fn5881(m, l0, 25494200, bE, ai, aj, 8192)
	a = m.M
	b = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	if ak != 0 {
		an = 0
		m.StepsLeft = b - 1
		bF = Fn1633(m, l0, 9, an, e+12, an)
		a = m.M
		b = m.StepsLeft
		bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bG))) = bH
		t = bF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	t = 0
	goto l
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bK = Fn5318(m, t, l0, bJ, base.I32_wrap_i64(l2), bC, 4)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto ak
	}
	ao = 0
al:
	ap = ao
	goto ah
ak:
	ao = t
	goto al
ai:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto aj
I:
	at = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	au = Fn5881(m, l0, 25494488, bP, as, 7, at)
	a = m.M
	b = m.StepsLeft
	av = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	if au != 0 {
		goto am
	}
	ay = at
	az = aw
	aA = av
an:
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	l = ay
	goto J
am:
	ax = 0
	m.StepsLeft = b - 1
	bQ = Fn1633(m, l0, 17, ax, f+12, ax)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = bQ
	az = bS
	aA = bR
	goto an
K:
	aB = F
	goto L
M:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a0 & 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aD)
	goto d
N:
	aD = int32(uint32(G-H) >> 2)
	goto i
O:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto P
X:
	J = aF
	goto Y
Z:
	aJ = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aK = 4
	m.StepsLeft = b - 1
	aL = Fn5881(m, l0, 25493912, b4, aI, aK, aJ)
	a = m.M
	b = m.StepsLeft
	aM = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aK
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN
	if aL != 0 {
		goto ao
	}
	aP = aJ
	aQ = aN
	aR = aM
ap:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	x = aP
	goto aa
ao:
	aO = 0
	m.StepsLeft = b - 1
	b5 = Fn1633(m, l0, (w+2)&255, aO, g+12, aO)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = b5
	aQ = b7
	aR = b6
	goto ap
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	ca = Fn5318(m, x, l0, b9, base.I32_wrap_i64(l2), aE, 4)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto aq
	}
	aS = 0
ar:
	aT = aS
	goto ac
aq:
	aS = x
	goto ar
ad:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
Q:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = cf
	goto R
S:
	cg = *(*int32)(unsafe.Add(a, uint32(K)+792))
	*(*int32)(unsafe.Add(a, uint32(K)+792)) = cg - 1
	goto T
U:
	z = 0
	goto c
V:
	aV = ck
	goto W
E:
	cn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = cn
	goto F
}
func Fn6181(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a3, k, Q, a4, R, a5, a6, a7, a8, a9, ba, d, A, bb int32
	var S, bc, T, U, bd, be, V, W, bf, bg, n, i, X, bh, bi, q int32
	var Y, o, bj, B, r, bk, C, bl, Z, aa, bm, ab, bn, ac, bo, bp int32
	var bq, ad, D, br, ae, af, p, bs, bt, bu, s, bv, bw, bx, by, u int32
	var bz, ag, bA, bB, v, ah, bC, bD, e, ai, bE, aj, ak, al, am, an int32
	var bF, bG, bH, bI, t, bJ, bK, ao, ap, bL, bM, aq, ar, bN, bO, f int32
	var as, at, bP, au, av, aw, ax, bQ, bR, bS, ay, az, aA, bT, l, E int32
	var bU, bV, bW, bX, F, j, aB, G, H, bY, aC, aD, I, bZ, b0, aE int32
	var b1, g, b2, aF, aG, J, aH, b3, w, aI, aJ, b4, aK, aL, aM, aN int32
	var aO, b5, b6, b7, aP, aQ, aR, b8, x, b9, ca, aS, aT, cb, cc, y int32
	var cd, ce, K, cf, aU, cg, ch, ci, cj, ck, aV, cl, cm, L, cn, aW int32
	var N, co, z, cp, cq, O, cr, cs, aX, ct, cu, P int32
	var aY, aZ, a0, a1, a2 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if a4&48 != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a5 != 25437567 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+672))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a7 == a9 {
		goto p
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if ba != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if bb != 0 {
		n = d
		goto a
	}
	S = A - -64
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(d)>>6)&16380-256)))))
	T = int32(uint32(d) >> 3)
	if int32(uint32(bc)>>(uint(T)%32))&1 != 0 {
		n = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+32))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if bd != 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if be == 1 {
		n = d
		goto a
	}
	V = 1
	W = T&131071 + V
	bf = 0
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(bg)>>(uint(W)%32))&V == bf {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto r
	}
s:
	if i == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bj
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	m.StepsLeft = b - 1
	bk = Fn10916(m, l0, r, l2, l3, h+-16, h+-17, 2, 8577910, 8576576, 3, 2)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto v
	}
	aX = B
w:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	P = aX
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return P
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	i = k
	goto b
q:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
r:
	if k != i {
		k = i
		goto m
	}
	goto s
t:
	X = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, X, 1)
	a = m.M
	b = m.StepsLeft
	P = X
	goto e
u:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Y, 1)
	a = m.M
	b = m.StepsLeft
	P = Y
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bl
	if C != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+272))
	if bn != 0 {
		goto y
	}
	ac = aa + 72
	m.StepsLeft = b - 1
	bo = Fn6632(m, l0, ac, 34, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	ad = bq
A:
	D = *(*int32)(unsafe.Add(a, uint32(ad)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto B
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = D
	af = br
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	s = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bz = Fn6436(m, by, l0, u)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto E
	}
	aW = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aW
	N = 0
	if L == N {
		z = N
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)+792))
	*(*int32)(unsafe.Add(a, uint32(L)+792)) = co - 1
	z = N
c:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	O = z
f:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	aX = O
	goto w
x:
	ae = C
	af = Z
	goto C
y:
	ad = ab
	goto A
z:
	O = 0
	goto f
B:
	O = 0
	goto f
D:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	ah = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == ah)&base.B2i32(v != 25454056) == ah {
		goto G
	}
	if v != 25489056 {
		goto g
	}
H:
	aq = base.I32_wrap_i64(l2)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bO = m.G0
	f = bO - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if as != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bT = Fn6106(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bT
J:
	E = 0
	if l == E {
		I = E
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(aq)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bN) | -515396075520
	m.StepsLeft = b - 1
	bV = Fn5318(m, l, l0, bU, aq, ar, 4)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		I = E
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW-16))))
	if bX&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	aZ = *(*int64)(unsafe.Add(a, uint32(j)))
	if aZ&-4294967296 == -515396075520 {
		goto K
	}
	aB = base.I32_wrap_i64(aZ) + F
L:
	G = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	H = base.I32_wrap_i64(a0)
	if uint32(G) < uint32(H) {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bY != 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if uint32(H+aC<<2) <= uint32(G) {
		aD = aC
		goto i
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
d:
	I = l
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto O
	}
P:
	m.G0 = f + 16
	y = I
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto Q
	}
	aU = 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aU
	if K != 0 {
		goto S
	}
T:
	if y == 0 {
		goto U
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.StepsLeft = b - 1
	cj = Fn6436(m, ci, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cj != 0 {
		goto V
	}
	aV = 0
W:
	z = aV
	goto c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b1 = m.G0
	g = b1 - 16
	m.G0 = g
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b2 != 0 {
		w = 9
		goto k
	}
	aF = 1
	aG = aE << 2
	if uint32(aG) <= uint32(aF) {
		goto X
	}
	J = aG
Y:
	aH = (0-J)&7 + J
	if 103 < uint32(aH) {
		w = 25
		goto k
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>3))+uint32(_consts[60]))))
	w = b3
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	b8 = Fn6087(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b8
aa:
	if x != 0 {
		goto ab
	}
	aT = 0
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+796))
	if cc != 0 {
		goto ad
	}
ae:
	m.G0 = g + 16
	y = aT
	goto j
G:
	aY = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if base.B2i32(aY&16 == 0) == 0 {
		goto H
	}
	if aY&128 == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bD = m.G0
	e = bD - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if ai != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bI = Fn6105(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bI
l:
	if t != 0 {
		goto ag
	}
	ap = 0
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+796))
	if bM != 0 {
		goto ai
	}
aj:
	m.G0 = e + 16
	y = ap
	goto j
af:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = 4
	m.StepsLeft = b - 1
	ak = Fn5881(m, l0, 25494224, bE, ai, aj, 8192)
	a = m.M
	b = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	if ak != 0 {
		an = 0
		m.StepsLeft = b - 1
		bF = Fn1633(m, l0, 9, an, e+12, an)
		a = m.M
		b = m.StepsLeft
		bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bG))) = bH
		t = bF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	t = 0
	goto l
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bK = Fn5318(m, t, l0, bJ, base.I32_wrap_i64(l2), bC, 4)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto ak
	}
	ao = 0
al:
	ap = ao
	goto ah
ak:
	ao = t
	goto al
ai:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto aj
I:
	at = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	au = Fn5881(m, l0, 25494512, bP, as, 7, at)
	a = m.M
	b = m.StepsLeft
	av = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	if au != 0 {
		goto am
	}
	ay = at
	az = aw
	aA = av
an:
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	l = ay
	goto J
am:
	ax = 0
	m.StepsLeft = b - 1
	bQ = Fn1633(m, l0, 17, ax, f+12, ax)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = bQ
	az = bS
	aA = bR
	goto an
K:
	aB = F
	goto L
M:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a0 & 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aD)
	goto d
N:
	aD = int32(uint32(G-H) >> 2)
	goto i
O:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto P
X:
	J = aF
	goto Y
Z:
	aJ = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aK = 4
	m.StepsLeft = b - 1
	aL = Fn5881(m, l0, 25493936, b4, aI, aK, aJ)
	a = m.M
	b = m.StepsLeft
	aM = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aK
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN
	if aL != 0 {
		goto ao
	}
	aP = aJ
	aQ = aN
	aR = aM
ap:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	x = aP
	goto aa
ao:
	aO = 0
	m.StepsLeft = b - 1
	b5 = Fn1633(m, l0, (w+2)&255, aO, g+12, aO)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = b5
	aQ = b7
	aR = b6
	goto ap
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	ca = Fn5318(m, x, l0, b9, base.I32_wrap_i64(l2), aE, 4)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto aq
	}
	aS = 0
ar:
	aT = aS
	goto ac
aq:
	aS = x
	goto ar
ad:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
Q:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = cf
	goto R
S:
	cg = *(*int32)(unsafe.Add(a, uint32(K)+792))
	*(*int32)(unsafe.Add(a, uint32(K)+792)) = cg - 1
	goto T
U:
	z = 0
	goto c
V:
	aV = ck
	goto W
E:
	cn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = cn
	goto F
}
func Fn6183(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a3, k, Q, a4, R, a5, a6, a7, a8, a9, ba, d, A, bb int32
	var S, bc, T, U, bd, be, V, W, bf, bg, n, i, X, bh, bi, q int32
	var Y, o, bj, B, r, bk, C, bl, Z, aa, bm, ab, bn, ac, bo, bp int32
	var bq, ad, D, br, ae, af, p, bs, bt, bu, s, bv, bw, bx, by, u int32
	var bz, ag, bA, bB, v, ah, bC, bD, e, ai, bE, aj, ak, al, am, an int32
	var bF, bG, bH, bI, t, bJ, bK, ao, ap, bL, bM, aq, ar, bN, bO, f int32
	var as, at, bP, au, av, aw, ax, bQ, bR, bS, ay, az, aA, bT, l, E int32
	var bU, bV, bW, bX, F, j, aB, G, H, bY, aC, aD, I, bZ, b0, aE int32
	var b1, g, b2, aF, aG, J, aH, b3, w, aI, aJ, b4, aK, aL, aM, aN int32
	var aO, b5, b6, b7, aP, aQ, aR, b8, x, b9, ca, aS, aT, cb, cc, y int32
	var cd, ce, K, cf, aU, cg, ch, ci, cj, ck, aV, cl, cm, L, cn, aW int32
	var N, co, z, cp, cq, O, cr, cs, aX, ct, cu, P int32
	var aY, aZ, a0, a1, a2 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if a4&48 != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a5 != 25437567 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+672))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a7 == a9 {
		goto p
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if ba != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if bb != 0 {
		n = d
		goto a
	}
	S = A - -64
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(d)>>6)&16380-256)))))
	T = int32(uint32(d) >> 3)
	if int32(uint32(bc)>>(uint(T)%32))&1 != 0 {
		n = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+32))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if bd != 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if be == 1 {
		n = d
		goto a
	}
	V = 1
	W = T&131071 + V
	bf = 0
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(bg)>>(uint(W)%32))&V == bf {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto r
	}
s:
	if i == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bj
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	m.StepsLeft = b - 1
	bk = Fn10916(m, l0, r, l2, l3, h+-16, h+-17, 3, 8575704, 8574436, 7, 3)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto v
	}
	aX = B
w:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	P = aX
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return P
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	i = k
	goto b
q:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
r:
	if k != i {
		k = i
		goto m
	}
	goto s
t:
	X = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, X, 1)
	a = m.M
	b = m.StepsLeft
	P = X
	goto e
u:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Y, 1)
	a = m.M
	b = m.StepsLeft
	P = Y
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bl
	if C != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+280))
	if bn != 0 {
		goto y
	}
	ac = aa + 72
	m.StepsLeft = b - 1
	bo = Fn6632(m, l0, ac, 35, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	ad = bq
A:
	D = *(*int32)(unsafe.Add(a, uint32(ad)+284))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto B
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = D
	af = br
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	s = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bz = Fn6436(m, by, l0, u)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto E
	}
	aW = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aW
	N = 0
	if L == N {
		z = N
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)+792))
	*(*int32)(unsafe.Add(a, uint32(L)+792)) = co - 1
	z = N
c:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	O = z
f:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	aX = O
	goto w
x:
	ae = C
	af = Z
	goto C
y:
	ad = ab
	goto A
z:
	O = 0
	goto f
B:
	O = 0
	goto f
D:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	ah = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == ah)&base.B2i32(v != 25454056) == ah {
		goto G
	}
	if v != 25489056 {
		goto g
	}
H:
	aq = base.I32_wrap_i64(l2)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bO = m.G0
	f = bO - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if as != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bT = Fn6108(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bT
J:
	E = 0
	if l == E {
		I = E
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(aq)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bN) | -515396075520
	m.StepsLeft = b - 1
	bV = Fn5318(m, l, l0, bU, aq, ar, 8)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		I = E
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW-16))))
	if bX&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	aZ = *(*int64)(unsafe.Add(a, uint32(j)))
	if aZ&-4294967296 == -515396075520 {
		goto K
	}
	aB = base.I32_wrap_i64(aZ) + F
L:
	G = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	H = base.I32_wrap_i64(a0)
	if uint32(G) < uint32(H) {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bY != 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if uint32(H+aC<<3) <= uint32(G) {
		aD = aC
		goto i
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
d:
	I = l
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto O
	}
P:
	m.G0 = f + 16
	y = I
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto Q
	}
	aU = 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aU
	if K != 0 {
		goto S
	}
T:
	if y == 0 {
		goto U
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.StepsLeft = b - 1
	cj = Fn6436(m, ci, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cj != 0 {
		goto V
	}
	aV = 0
W:
	z = aV
	goto c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b1 = m.G0
	g = b1 - 16
	m.G0 = g
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b2 != 0 {
		w = 9
		goto k
	}
	aF = 1
	aG = aE << 3
	if uint32(aG) <= uint32(aF) {
		goto X
	}
	J = aG
Y:
	aH = (0-J)&7 + J
	if 103 < uint32(aH) {
		w = 25
		goto k
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>3))+uint32(_consts[60]))))
	w = b3
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	b8 = Fn6088(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b8
aa:
	if x != 0 {
		goto ab
	}
	aT = 0
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+796))
	if cc != 0 {
		goto ad
	}
ae:
	m.G0 = g + 16
	y = aT
	goto j
G:
	aY = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if base.B2i32(aY&16 == 0) == 0 {
		goto H
	}
	if aY&128 == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bD = m.G0
	e = bD - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if ai != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bI = Fn6107(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bI
l:
	if t != 0 {
		goto ag
	}
	ap = 0
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+796))
	if bM != 0 {
		goto ai
	}
aj:
	m.G0 = e + 16
	y = ap
	goto j
af:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = 4
	m.StepsLeft = b - 1
	ak = Fn5881(m, l0, 25494248, bE, ai, aj, 8192)
	a = m.M
	b = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	if ak != 0 {
		an = 0
		m.StepsLeft = b - 1
		bF = Fn1633(m, l0, 9, an, e+12, an)
		a = m.M
		b = m.StepsLeft
		bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bG))) = bH
		t = bF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	t = 0
	goto l
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bK = Fn5318(m, t, l0, bJ, base.I32_wrap_i64(l2), bC, 8)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto ak
	}
	ao = 0
al:
	ap = ao
	goto ah
ak:
	ao = t
	goto al
ai:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto aj
I:
	at = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	au = Fn5881(m, l0, 25494536, bP, as, 7, at)
	a = m.M
	b = m.StepsLeft
	av = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	if au != 0 {
		goto am
	}
	ay = at
	az = aw
	aA = av
an:
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	l = ay
	goto J
am:
	ax = 0
	m.StepsLeft = b - 1
	bQ = Fn1633(m, l0, 17, ax, f+12, ax)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = bQ
	az = bS
	aA = bR
	goto an
K:
	aB = F
	goto L
M:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a0 & 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aD)
	goto d
N:
	aD = int32(uint32(G-H) >> 3)
	goto i
O:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto P
X:
	J = aF
	goto Y
Z:
	aJ = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aK = 4
	m.StepsLeft = b - 1
	aL = Fn5881(m, l0, 25493960, b4, aI, aK, aJ)
	a = m.M
	b = m.StepsLeft
	aM = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aK
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN
	if aL != 0 {
		goto ao
	}
	aP = aJ
	aQ = aN
	aR = aM
ap:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	x = aP
	goto aa
ao:
	aO = 0
	m.StepsLeft = b - 1
	b5 = Fn1633(m, l0, (w+2)&255, aO, g+12, aO)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = b5
	aQ = b7
	aR = b6
	goto ap
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	ca = Fn5318(m, x, l0, b9, base.I32_wrap_i64(l2), aE, 8)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto aq
	}
	aS = 0
ar:
	aT = aS
	goto ac
aq:
	aS = x
	goto ar
ad:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
Q:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = cf
	goto R
S:
	cg = *(*int32)(unsafe.Add(a, uint32(K)+792))
	*(*int32)(unsafe.Add(a, uint32(K)+792)) = cg - 1
	goto T
U:
	z = 0
	goto c
V:
	aV = ck
	goto W
E:
	cn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = cn
	goto F
}
func Fn6185(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a4, k, Q, a5, R, a6, a7, a8, a9, ba, bb, d, A, bc int32
	var S, bd, T, U, be, bf, V, W, bg, bh, n, i, X, bi, bj, q int32
	var Y, o, bk, B, r, bl, C, bm, Z, aa, bn, ab, bo, ac, bp, bq int32
	var br, ad, D, bs, ae, af, p, bt, bu, bv, s, bw, bx, by, bz, u int32
	var bA, ag, bB, bC, v, ah, bD, bE, e, ai, bF, aj, ak, al, am, an int32
	var bG, bH, bI, bJ, t, bK, bL, ao, ap, bM, bN, aq, ar, bO, bP, f int32
	var as, at, bQ, au, av, aw, ax, bR, bS, bT, ay, az, aA, bU, l, E int32
	var bV, bW, bX, bY, F, j, aB, aC, aD, bZ, G, b0, b1, H, b2, g int32
	var b3, aE, I, aF, b4, w, aG, aH, b5, aI, aJ, aK, aL, aM, b6, b7 int32
	var b8, aN, aO, aP, b9, x, ca, cb, aQ, aR, cc, cd, y, ce, cf, J int32
	var cg, aS, ch, ci, cj, ck, cl, aT, cm, cn, K, co, aU, L, cp, z int32
	var cq, cr, N, cs, ct, aV, cu, cv, O int32
	var aW, P, aX, aY, aZ, a0, a1, a2, a3 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if a5&48 != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a6 != 25437567 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+672))
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if a8 == ba {
		goto o
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if bb != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if bc != 0 {
		n = d
		goto a
	}
	S = A - -64
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(d)>>6)&16380-256)))))
	T = int32(uint32(d) >> 3)
	if int32(uint32(bd)>>(uint(T)%32))&1 != 0 {
		n = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+32))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if be != 0 {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bf == 1 {
		n = d
		goto a
	}
	V = 1
	W = T&131071 + V
	bg = 0
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(bh)>>(uint(W)%32))&V == bg {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto q
	}
r:
	if i == 0 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bk
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	m.StepsLeft = b - 1
	bl = Fn10915(m, l0, r, l2, l3, h+-16, h+-17, 8529025)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto u
	}
	aV = B
v:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	O = aV
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return O
m:
	i = k
	goto b
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
q:
	if k != i {
		k = i
		goto l
	}
	goto r
s:
	X = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, X, 1)
	a = m.M
	b = m.StepsLeft
	O = X
	goto e
t:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Y, 1)
	a = m.M
	b = m.StepsLeft
	O = Y
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bm
	if C != 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(bn+56)))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+288))
	if bo != 0 {
		goto x
	}
	ac = aa + 72
	m.StepsLeft = b - 1
	bp = Fn6632(m, l0, ac, 36, 1)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+56)))
	ad = br
z:
	D = *(*int32)(unsafe.Add(a, uint32(ad)+292))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = D
	af = bs
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	s = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bA = Fn6436(m, bz, l0, u)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto D
	}
	aU = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aU
	L = 0
	if K == L {
		z = L
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)+792))
	*(*int32)(unsafe.Add(a, uint32(K)+792)) = cp - 1
	z = L
c:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	N = z
f:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	aV = N
	goto v
w:
	ae = C
	af = Z
	goto B
x:
	ad = ab
	goto z
y:
	N = 0
	goto f
A:
	N = 0
	goto f
C:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(ag)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	ah = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == ah)&base.B2i32(v != 25454056) == ah {
		goto F
	}
	if v != 25489056 {
		goto g
	}
G:
	aq = base.I32_wrap_i64(l2)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bP = m.G0
	f = bP - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if as != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	bU = Fn6110(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bU
I:
	E = 0
	if l == E {
		G = E
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(aq)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bO) | -515396075520
	m.StepsLeft = b - 1
	bW = Fn5318(m, l, l0, bV, aq, ar, 1)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		G = E
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX-16))))
	if bY&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	P = *(*int64)(unsafe.Add(a, uint32(j)+48))
	aB = base.I32_wrap_i64(P)
	aX = *(*int64)(unsafe.Add(a, uint32(j)))
	if aX&-4294967296 == -515396075520 {
		goto J
	}
	aC = base.I32_wrap_i64(aX) + F
K:
	aY = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	aD = base.I32_wrap_i64(aY)
	if uint32(aD) < uint32(aB) {
		goto L
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bZ != 0 {
		goto M
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(j)+40))
	if uint32(aD) < uint32(base.I32_wrap_i64(a0)+aB) {
		goto N
	}
	a1 = a0 & 4294967295
O:
	a2 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = P & a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1 & a2
d:
	G = l
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto P
	}
Q:
	m.G0 = f + 16
	y = G
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto R
	}
	aS = 0
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aS
	if J != 0 {
		goto T
	}
U:
	if y == 0 {
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.StepsLeft = b - 1
	ck = Fn6436(m, cj, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ck != 0 {
		goto W
	}
	aT = 0
X:
	z = aT
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b2 = m.G0
	g = b2 - 16
	m.G0 = g
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b3 != 0 {
		w = 9
		goto j
	}
	aE = 1
	if uint32(H) <= uint32(aE) {
		goto Y
	}
	I = H
Z:
	aF = (0-I)&7 + I
	if 103 < uint32(aF) {
		w = 25
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>3))+uint32(_consts[60]))))
	w = b4
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if aG != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	b9 = Fn6089(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b9
ab:
	if x != 0 {
		goto ac
	}
	aR = 0
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+796))
	if cd != 0 {
		goto ae
	}
af:
	m.G0 = g + 16
	y = aR
	goto i
F:
	aW = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if base.B2i32(aW&16 == 0) == 0 {
		goto G
	}
	if aW&128 == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bE = m.G0
	e = bE - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if ai != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	bJ = Fn6109(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bJ
k:
	if t != 0 {
		goto ah
	}
	ap = 0
ai:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+796))
	if bN != 0 {
		goto aj
	}
ak:
	m.G0 = e + 16
	y = ap
	goto i
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = 4
	m.StepsLeft = b - 1
	ak = Fn5881(m, l0, 25494272, bF, ai, aj, 8192)
	a = m.M
	b = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	if ak != 0 {
		an = 0
		m.StepsLeft = b - 1
		bG = Fn1633(m, l0, 9, an, e+12, an)
		a = m.M
		b = m.StepsLeft
		bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bH))) = bI
		t = bG
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	t = 0
	goto k
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bL = Fn5318(m, t, l0, bK, base.I32_wrap_i64(l2), bD, 1)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto al
	}
	ao = 0
am:
	ap = ao
	goto ai
al:
	ao = t
	goto am
aj:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto ak
H:
	at = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	au = Fn5881(m, l0, 25494560, bQ, as, 7, at)
	a = m.M
	b = m.StepsLeft
	av = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	if au != 0 {
		goto an
	}
	ay = at
	az = aw
	aA = av
ao:
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	l = ay
	goto I
an:
	ax = 0
	m.StepsLeft = b - 1
	bR = Fn1633(m, l0, 17, ax, f+12, ax)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = bR
	az = bT
	aA = bS
	goto ao
J:
	aC = F
	goto K
L:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aZ
	goto d
N:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a3
	goto d
M:
	a1 = aY - P
	goto O
P:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto Q
Y:
	I = aE
	goto Z
aa:
	aH = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aI = 4
	m.StepsLeft = b - 1
	aJ = Fn5881(m, l0, 25493984, b5, aG, aI, aH)
	a = m.M
	b = m.StepsLeft
	aK = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aJ
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aI
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	if aJ != 0 {
		goto ap
	}
	aN = aH
	aO = aL
	aP = aK
aq:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	x = aN
	goto ab
ap:
	aM = 0
	m.StepsLeft = b - 1
	b6 = Fn1633(m, l0, (w+2)&255, aM, g+12, aM)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = b6
	aO = b8
	aP = b7
	goto aq
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	cb = Fn5318(m, x, l0, ca, base.I32_wrap_i64(l2), H, 1)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto ar
	}
	aQ = 0
as:
	aR = aQ
	goto ad
ar:
	aQ = x
	goto as
ae:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto af
R:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aS = cg
	goto S
T:
	ch = *(*int32)(unsafe.Add(a, uint32(J)+792))
	*(*int32)(unsafe.Add(a, uint32(J)+792)) = ch - 1
	goto U
V:
	z = 0
	goto c
W:
	aT = cl
	goto X
D:
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = co
	goto E
}
func Fn6187(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a3, k, Q, a4, R, a5, a6, a7, a8, a9, ba, d, A, bb int32
	var S, bc, T, U, bd, be, V, W, bf, bg, n, i, X, bh, bi, q int32
	var Y, o, bj, B, r, bk, C, bl, Z, aa, bm, ab, bn, ac, bo, bp int32
	var bq, ad, D, br, ae, af, p, bs, bt, bu, s, bv, bw, bx, by, u int32
	var bz, ag, bA, bB, v, ah, bC, bD, e, ai, bE, aj, ak, al, am, an int32
	var bF, bG, bH, bI, t, bJ, bK, ao, ap, bL, bM, aq, ar, bN, bO, f int32
	var as, at, bP, au, av, aw, ax, bQ, bR, bS, ay, az, aA, bT, l, E int32
	var bU, bV, bW, bX, F, j, aB, G, H, bY, aC, aD, I, bZ, b0, aE int32
	var b1, g, b2, aF, aG, J, aH, b3, w, aI, aJ, b4, aK, aL, aM, aN int32
	var aO, b5, b6, b7, aP, aQ, aR, b8, x, b9, ca, aS, aT, cb, cc, y int32
	var cd, ce, K, cf, aU, cg, ch, ci, cj, ck, aV, cl, cm, L, cn, aW int32
	var N, co, z, cp, cq, O, cr, cs, aX, ct, cu, P int32
	var aY, aZ, a0, a1, a2 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if a4&48 != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a5 != 25437567 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+672))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a7 == a9 {
		goto p
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if ba != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if bb != 0 {
		n = d
		goto a
	}
	S = A - -64
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(d)>>6)&16380-256)))))
	T = int32(uint32(d) >> 3)
	if int32(uint32(bc)>>(uint(T)%32))&1 != 0 {
		n = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+32))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if bd != 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if be == 1 {
		n = d
		goto a
	}
	V = 1
	W = T&131071 + V
	bf = 0
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(bg)>>(uint(W)%32))&V == bf {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto r
	}
s:
	if i == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bj
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	m.StepsLeft = b - 1
	bk = Fn10916(m, l0, r, l2, l3, h+-16, h+-17, 3, 8575465, 8574436, 7, 3)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto v
	}
	aX = B
w:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	P = aX
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return P
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	i = k
	goto b
q:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
r:
	if k != i {
		k = i
		goto m
	}
	goto s
t:
	X = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, X, 1)
	a = m.M
	b = m.StepsLeft
	P = X
	goto e
u:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Y, 1)
	a = m.M
	b = m.StepsLeft
	P = Y
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bl
	if C != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+296))
	if bn != 0 {
		goto y
	}
	ac = aa + 72
	m.StepsLeft = b - 1
	bo = Fn6632(m, l0, ac, 37, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	ad = bq
A:
	D = *(*int32)(unsafe.Add(a, uint32(ad)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto B
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = D
	af = br
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	s = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bz = Fn6436(m, by, l0, u)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto E
	}
	aW = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aW
	N = 0
	if L == N {
		z = N
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)+792))
	*(*int32)(unsafe.Add(a, uint32(L)+792)) = co - 1
	z = N
c:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	O = z
f:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	aX = O
	goto w
x:
	ae = C
	af = Z
	goto C
y:
	ad = ab
	goto A
z:
	O = 0
	goto f
B:
	O = 0
	goto f
D:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	ah = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == ah)&base.B2i32(v != 25454056) == ah {
		goto G
	}
	if v != 25489056 {
		goto g
	}
H:
	aq = base.I32_wrap_i64(l2)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bO = m.G0
	f = bO - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if as != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bT = Fn6112(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bT
J:
	E = 0
	if l == E {
		I = E
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(aq)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bN) | -515396075520
	m.StepsLeft = b - 1
	bV = Fn5318(m, l, l0, bU, aq, ar, 8)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		I = E
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW-16))))
	if bX&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	aZ = *(*int64)(unsafe.Add(a, uint32(j)))
	if aZ&-4294967296 == -515396075520 {
		goto K
	}
	aB = base.I32_wrap_i64(aZ) + F
L:
	G = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	H = base.I32_wrap_i64(a0)
	if uint32(G) < uint32(H) {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bY != 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if uint32(H+aC<<3) <= uint32(G) {
		aD = aC
		goto i
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
d:
	I = l
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto O
	}
P:
	m.G0 = f + 16
	y = I
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto Q
	}
	aU = 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aU
	if K != 0 {
		goto S
	}
T:
	if y == 0 {
		goto U
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.StepsLeft = b - 1
	cj = Fn6436(m, ci, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cj != 0 {
		goto V
	}
	aV = 0
W:
	z = aV
	goto c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b1 = m.G0
	g = b1 - 16
	m.G0 = g
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b2 != 0 {
		w = 9
		goto k
	}
	aF = 1
	aG = aE << 3
	if uint32(aG) <= uint32(aF) {
		goto X
	}
	J = aG
Y:
	aH = (0-J)&7 + J
	if 103 < uint32(aH) {
		w = 25
		goto k
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>3))+uint32(_consts[60]))))
	w = b3
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	b8 = Fn6090(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b8
aa:
	if x != 0 {
		goto ab
	}
	aT = 0
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+796))
	if cc != 0 {
		goto ad
	}
ae:
	m.G0 = g + 16
	y = aT
	goto j
G:
	aY = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if base.B2i32(aY&16 == 0) == 0 {
		goto H
	}
	if aY&128 == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bD = m.G0
	e = bD - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if ai != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bI = Fn6111(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bI
l:
	if t != 0 {
		goto ag
	}
	ap = 0
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+796))
	if bM != 0 {
		goto ai
	}
aj:
	m.G0 = e + 16
	y = ap
	goto j
af:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = 4
	m.StepsLeft = b - 1
	ak = Fn5881(m, l0, 25494296, bE, ai, aj, 8192)
	a = m.M
	b = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	if ak != 0 {
		an = 0
		m.StepsLeft = b - 1
		bF = Fn1633(m, l0, 9, an, e+12, an)
		a = m.M
		b = m.StepsLeft
		bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bG))) = bH
		t = bF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	t = 0
	goto l
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bK = Fn5318(m, t, l0, bJ, base.I32_wrap_i64(l2), bC, 8)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto ak
	}
	ao = 0
al:
	ap = ao
	goto ah
ak:
	ao = t
	goto al
ai:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto aj
I:
	at = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	au = Fn5881(m, l0, 25494584, bP, as, 7, at)
	a = m.M
	b = m.StepsLeft
	av = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	if au != 0 {
		goto am
	}
	ay = at
	az = aw
	aA = av
an:
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	l = ay
	goto J
am:
	ax = 0
	m.StepsLeft = b - 1
	bQ = Fn1633(m, l0, 17, ax, f+12, ax)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = bQ
	az = bS
	aA = bR
	goto an
K:
	aB = F
	goto L
M:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a0 & 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aD)
	goto d
N:
	aD = int32(uint32(G-H) >> 3)
	goto i
O:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto P
X:
	J = aF
	goto Y
Z:
	aJ = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aK = 4
	m.StepsLeft = b - 1
	aL = Fn5881(m, l0, 25494008, b4, aI, aK, aJ)
	a = m.M
	b = m.StepsLeft
	aM = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aK
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN
	if aL != 0 {
		goto ao
	}
	aP = aJ
	aQ = aN
	aR = aM
ap:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	x = aP
	goto aa
ao:
	aO = 0
	m.StepsLeft = b - 1
	b5 = Fn1633(m, l0, (w+2)&255, aO, g+12, aO)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = b5
	aQ = b7
	aR = b6
	goto ap
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	ca = Fn5318(m, x, l0, b9, base.I32_wrap_i64(l2), aE, 8)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto aq
	}
	aS = 0
ar:
	aT = aS
	goto ac
aq:
	aS = x
	goto ar
ad:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
Q:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = cf
	goto R
S:
	cg = *(*int32)(unsafe.Add(a, uint32(K)+792))
	*(*int32)(unsafe.Add(a, uint32(K)+792)) = cg - 1
	goto T
U:
	z = 0
	goto c
V:
	aV = ck
	goto W
E:
	cn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = cn
	goto F
}
func Fn6189(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a3, k, Q, a4, R, a5, a6, a7, a8, a9, ba, d, A, bb int32
	var S, bc, T, U, bd, be, V, W, bf, bg, n, i, X, bh, bi, q int32
	var Y, o, bj, B, r, bk, C, bl, Z, aa, bm, ab, bn, ac, bo, bp int32
	var bq, ad, D, br, ae, af, p, bs, bt, bu, s, bv, bw, bx, by, u int32
	var bz, ag, bA, bB, v, ah, bC, bD, e, ai, bE, aj, ak, al, am, an int32
	var bF, bG, bH, bI, t, bJ, bK, ao, ap, bL, bM, aq, ar, bN, bO, f int32
	var as, at, bP, au, av, aw, ax, bQ, bR, bS, ay, az, aA, bT, l, E int32
	var bU, bV, bW, bX, F, j, aB, G, H, bY, aC, aD, I, bZ, b0, aE int32
	var b1, g, b2, aF, aG, J, aH, b3, w, aI, aJ, b4, aK, aL, aM, aN int32
	var aO, b5, b6, b7, aP, aQ, aR, b8, x, b9, ca, aS, aT, cb, cc, y int32
	var cd, ce, K, cf, aU, cg, ch, ci, cj, ck, aV, cl, cm, L, cn, aW int32
	var N, co, z, cp, cq, O, cr, cs, aX, ct, cu, P int32
	var aY, aZ, a0, a1, a2 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if a4&48 != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a5 != 25437567 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+672))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a7 == a9 {
		goto p
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if ba != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if bb != 0 {
		n = d
		goto a
	}
	S = A - -64
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(d)>>6)&16380-256)))))
	T = int32(uint32(d) >> 3)
	if int32(uint32(bc)>>(uint(T)%32))&1 != 0 {
		n = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+32))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	if bd != 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if be == 1 {
		n = d
		goto a
	}
	V = 1
	W = T&131071 + V
	bf = 0
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(W)>>3)&32764-256)))))
	if int32(uint32(bg)>>(uint(W)%32))&V == bf {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto r
	}
s:
	if i == 0 {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bj
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	m.StepsLeft = b - 1
	bk = Fn10916(m, l0, r, l2, l3, h+-16, h+-17, 3, 8575125, 8574436, 7, 3)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto v
	}
	aX = B
w:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	P = aX
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return P
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	i = k
	goto b
q:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
r:
	if k != i {
		k = i
		goto m
	}
	goto s
t:
	X = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, X, 1)
	a = m.M
	b = m.StepsLeft
	P = X
	goto e
u:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Y, 1)
	a = m.M
	b = m.StepsLeft
	P = Y
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bl
	if C != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+304))
	if bn != 0 {
		goto y
	}
	ac = aa + 72
	m.StepsLeft = b - 1
	bo = Fn6632(m, l0, ac, 38, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+56)))
	ad = bq
A:
	D = *(*int32)(unsafe.Add(a, uint32(ad)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto B
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = D
	af = br
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	s = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bz = Fn6436(m, by, l0, u)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto E
	}
	aW = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aW
	N = 0
	if L == N {
		z = N
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)+792))
	*(*int32)(unsafe.Add(a, uint32(L)+792)) = co - 1
	z = N
c:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	O = z
f:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	aX = O
	goto w
x:
	ae = C
	af = Z
	goto C
y:
	ad = ab
	goto A
z:
	O = 0
	goto f
B:
	O = 0
	goto f
D:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	v = *(*int32)(unsafe.Add(a, uint32(bB)))
	ah = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == ah)&base.B2i32(v != 25454056) == ah {
		goto G
	}
	if v != 25489056 {
		goto g
	}
H:
	aq = base.I32_wrap_i64(l2)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bO = m.G0
	f = bO - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if as != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bT = Fn6114(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bT
J:
	E = 0
	if l == E {
		I = E
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(aq)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(ar)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bN) | -515396075520
	m.StepsLeft = b - 1
	bV = Fn5318(m, l, l0, bU, aq, ar, 8)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		I = E
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW-16))))
	if bX&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	aZ = *(*int64)(unsafe.Add(a, uint32(j)))
	if aZ&-4294967296 == -515396075520 {
		goto K
	}
	aB = base.I32_wrap_i64(aZ) + F
L:
	G = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	a0 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	H = base.I32_wrap_i64(a0)
	if uint32(G) < uint32(H) {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bY != 0 {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if uint32(H+aC<<3) <= uint32(G) {
		aD = aC
		goto i
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
d:
	I = l
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+796))
	if b0 != 0 {
		goto O
	}
P:
	m.G0 = f + 16
	y = I
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	K = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto Q
	}
	aU = 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aU
	if K != 0 {
		goto S
	}
T:
	if y == 0 {
		goto U
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.StepsLeft = b - 1
	cj = Fn6436(m, ci, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cj != 0 {
		goto V
	}
	aV = 0
W:
	z = aV
	goto c
g:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b1 = m.G0
	g = b1 - 16
	m.G0 = g
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b2 != 0 {
		w = 9
		goto k
	}
	aF = 1
	aG = aE << 3
	if uint32(aG) <= uint32(aF) {
		goto X
	}
	J = aG
Y:
	aH = (0-J)&7 + J
	if 103 < uint32(aH) {
		w = 25
		goto k
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>3))+uint32(_consts[60]))))
	w = b3
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	b8 = Fn6091(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b8
aa:
	if x != 0 {
		goto ab
	}
	aT = 0
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+796))
	if cc != 0 {
		goto ad
	}
ae:
	m.G0 = g + 16
	y = aT
	goto j
G:
	aY = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if base.B2i32(aY&16 == 0) == 0 {
		goto H
	}
	if aY&128 == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bD = m.G0
	e = bD - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if ai != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bI = Fn6113(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bI
l:
	if t != 0 {
		goto ag
	}
	ap = 0
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+796))
	if bM != 0 {
		goto ai
	}
aj:
	m.G0 = e + 16
	y = ap
	goto j
af:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = 4
	m.StepsLeft = b - 1
	ak = Fn5881(m, l0, 25494320, bE, ai, aj, 8192)
	a = m.M
	b = m.StepsLeft
	al = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + aj
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	if ak != 0 {
		an = 0
		m.StepsLeft = b - 1
		bF = Fn1633(m, l0, 9, an, e+12, an)
		a = m.M
		b = m.StepsLeft
		bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bG))) = bH
		t = bF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	t = 0
	goto l
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bK = Fn5318(m, t, l0, bJ, base.I32_wrap_i64(l2), bC, 8)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto ak
	}
	ao = 0
al:
	ap = ao
	goto ah
ak:
	ao = t
	goto al
ai:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto aj
I:
	at = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	au = Fn5881(m, l0, 25494608, bP, as, 7, at)
	a = m.M
	b = m.StepsLeft
	av = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = au
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	if au != 0 {
		goto am
	}
	ay = at
	az = aw
	aA = av
an:
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	l = ay
	goto J
am:
	ax = 0
	m.StepsLeft = b - 1
	bQ = Fn1633(m, l0, 17, ax, f+12, ax)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = bQ
	az = bS
	aA = bR
	goto an
K:
	aB = F
	goto L
M:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a0 & 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aD)
	goto d
N:
	aD = int32(uint32(G-H) >> 3)
	goto i
O:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto P
X:
	J = aF
	goto Y
Z:
	aJ = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aK = 4
	m.StepsLeft = b - 1
	aL = Fn5881(m, l0, 25494032, b4, aI, aK, aJ)
	a = m.M
	b = m.StepsLeft
	aM = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aK
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aN
	if aL != 0 {
		goto ao
	}
	aP = aJ
	aQ = aN
	aR = aM
ap:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	x = aP
	goto aa
ao:
	aO = 0
	m.StepsLeft = b - 1
	b5 = Fn1633(m, l0, (w+2)&255, aO, g+12, aO)
	a = m.M
	b = m.StepsLeft
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = b5
	aQ = b7
	aR = b6
	goto ap
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	ca = Fn5318(m, x, l0, b9, base.I32_wrap_i64(l2), aE, 8)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		goto aq
	}
	aS = 0
ar:
	aT = aS
	goto ac
aq:
	aS = x
	goto ar
ad:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
Q:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aU = cf
	goto R
S:
	cg = *(*int32)(unsafe.Add(a, uint32(K)+792))
	*(*int32)(unsafe.Add(a, uint32(K)+792)) = cg - 1
	goto T
U:
	z = 0
	goto c
V:
	aV = ck
	goto W
E:
	cn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aW = cn
	goto F
}
func Fn6191(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, a4, k, R, a5, S, a6, a7, a8, a9, ba, bb, d, A, bc int32
	var T, bd, U, V, be, bf, W, X, bg, bh, n, i, Y, bi, bj, q int32
	var Z, o, bk, B, r, aa, bl, C, bm, ab, ac, bn, ad, bo, ae, bp int32
	var bq, br, af, D, bs, ag, ah, p, bt, bu, bv, s, bw, bx, by, bz int32
	var u, bA, ai, bB, bC, v, aj, bD, bE, e, ak, bF, al, am, an, ao int32
	var ap, bG, bH, bI, bJ, t, bK, bL, aq, ar, bM, bN, as, at, bO, bP int32
	var f, au, av, bQ, aw, ax, ay, az, bR, bS, bT, aA, aB, aC, bU, l int32
	var E, bV, bW, bX, bY, F, j, aD, G, H, bZ, aE, aF, I, b0, b1 int32
	var aG, b2, g, b3, J, aH, K, aI, b4, w, aJ, aK, b5, aL, aM, aN int32
	var aO, aP, b6, b7, b8, aQ, aR, aS, b9, x, ca, cb, aT, aU, cc, cd int32
	var y, ce, cf, L, cg, aV, ch, ci, cj, ck, cl, aW, cm, cn, N, co int32
	var aX, O, cp, z, cq, cr, P, cs, ct, aY, cu, cv, Q int32
	var aZ, a0, a1, a2, a3 int64
	h = m.G0
	c = h + -64
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = a4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if a5&48 != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if a6 != 25437567 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+672))
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if a8 == ba {
		goto p
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if bb != 0 {
		n = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if d == 0 {
		n = d
		goto a
	}
	A = d & -1048576
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if bc != 0 {
		n = d
		goto a
	}
	T = A - -64
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(d)>>6)&16380-256)))))
	U = int32(uint32(d) >> 3)
	if int32(uint32(bd)>>(uint(U)%32))&1 != 0 {
		n = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+32))
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if be != 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bf == 1 {
		n = d
		goto a
	}
	W = 1
	X = U&131071 + W
	bg = 0
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(X)>>3)&32764-256)))))
	if int32(uint32(bh)>>(uint(X)%32))&W == bg {
		n = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	n = d
a:
	i = n
b:
	if i != 0 {
		goto r
	}
s:
	if i == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(q == 25454080)|base.B2i32(q == 25454032)|(base.B2i32(q == 25454056)|base.B2i32(q == 25489032))|base.B2i32(q == 25489056) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bk
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	r = h + -4
	aa = 1
	m.StepsLeft = b - 1
	bl = Fn10916(m, l0, r, l2, l3, h+-16, h+-17, aa, 8574863, 8578224, aa, 1)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto v
	}
	aY = B
w:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	Q = aY
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return Q
n:
	i = k
	goto b
o:
	i = k
	goto b
p:
	i = k
	goto b
q:
	m.StepsLeft = b - 1
	Fn3537(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
	goto b
r:
	if k != i {
		k = i
		goto m
	}
	goto s
t:
	Y = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, Y, 1)
	a = m.M
	b = m.StepsLeft
	Q = Y
	goto e
u:
	Z = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 601, Z, 1)
	a = m.M
	b = m.StepsLeft
	Q = Z
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = h + -32
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bm
	if C != 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(bn+56)))
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+312))
	if bo != 0 {
		goto y
	}
	ae = ac + 72
	m.StepsLeft = b - 1
	bp = Fn6632(m, l0, ae, 39, 1)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+56)))
	af = br
A:
	D = *(*int32)(unsafe.Add(a, uint32(af)+316))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = D
	ah = bs
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -44
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	s = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+792))
	*(*int32)(unsafe.Add(a, uint32(s)+792)) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = s
	bx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	u = h + -48
	m.StepsLeft = b - 1
	bA = Fn6436(m, bz, l0, u)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto D
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto E
	}
	aX = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aX
	O = 0
	if N == O {
		z = O
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(N)+792))
	*(*int32)(unsafe.Add(a, uint32(N)+792)) = cp - 1
	z = O
c:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	P = z
f:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	aY = P
	goto w
x:
	ag = C
	ah = ab
	goto C
y:
	af = ad
	goto A
z:
	P = 0
	goto f
B:
	P = 0
	goto f
D:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	aj = 0
	if base.B2i32(base.B2i32(v == 25454080)|base.B2i32(v == 25454032) == aj)&base.B2i32(v != 25454056) == aj {
		goto G
	}
	if v != 25489056 {
		goto g
	}
H:
	as = base.I32_wrap_i64(l2)
	at = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	bP = m.G0
	f = bP - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if au != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bU = Fn6116(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	l = bU
J:
	E = 0
	if l == E {
		I = E
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l - -64))) = base.I64_extend_i32_u(as)
	*(*int64)(unsafe.Add(a, uint32(l+56))) = base.I64_extend_i32_u(at)
	*(*int64)(unsafe.Add(a, uint32(l+48))) = base.I64_extend_i32_u(bO) | -515396075520
	m.StepsLeft = b - 1
	bW = Fn5318(m, l, l0, bV, as, at, 2)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		I = E
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX-16))))
	if bY&8 != 0 {
		goto d
	}
	F = 16
	j = l + F
	a0 = *(*int64)(unsafe.Add(a, uint32(j)))
	if a0&-4294967296 == -515396075520 {
		goto K
	}
	aD = base.I32_wrap_i64(a0) + F
L:
	G = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	a1 = *(*int64)(unsafe.Add(a, uint32(j)+48))
	H = base.I32_wrap_i64(a1)
	if uint32(G) < uint32(H) {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bZ != 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if uint32(H+aE<<1) <= uint32(G) {
		aF = aE
		goto i
	}
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a3
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a3
d:
	I = l
h:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+796))
	if b1 != 0 {
		goto O
	}
P:
	m.G0 = f + 16
	y = I
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	L = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = p
	if p != 0 {
		goto Q
	}
	aV = 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aV
	if L != 0 {
		goto S
	}
T:
	if y == 0 {
		goto U
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	m.StepsLeft = b - 1
	ck = Fn6436(m, cj, l0, h+-36)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ck != 0 {
		goto V
	}
	aW = 0
W:
	z = aW
	goto c
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b2 = m.G0
	g = b2 - 16
	m.G0 = g
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b3 != 0 {
		w = 9
		goto k
	}
	J = 1
	aH = aG << (uint(J) % 32)
	if uint32(aH) <= uint32(J) {
		goto X
	}
	K = aH
Y:
	aI = (0-K)&7 + K
	if 103 < uint32(aI) {
		w = 25
		goto k
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aI)>>3))+uint32(_consts[60]))))
	w = b4
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if aJ != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	b9 = Fn6092(m, l0, w, 0)
	a = m.M
	b = m.StepsLeft
	x = b9
aa:
	if x != 0 {
		goto ab
	}
	aU = 0
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+796))
	if cd != 0 {
		goto ad
	}
ae:
	m.G0 = g + 16
	y = aU
	goto j
G:
	aZ = *(*int64)(unsafe.Add(a, uint32(ai+40)))
	if base.B2i32(aZ&16 == 0) == 0 {
		goto H
	}
	if aZ&128 == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bE = m.G0
	e = bE - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if ak != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bJ = Fn6115(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	t = bJ
l:
	if t != 0 {
		goto ag
	}
	ar = 0
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+796))
	if bN != 0 {
		goto ai
	}
aj:
	m.G0 = e + 16
	y = ar
	goto j
af:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = 4
	m.StepsLeft = b - 1
	am = Fn5881(m, l0, 25494344, bF, ak, al, 8192)
	a = m.M
	b = m.StepsLeft
	an = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + al
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	if am != 0 {
		ap = 0
		m.StepsLeft = b - 1
		bG = Fn1633(m, l0, 9, ap, e+12, ap)
		a = m.M
		b = m.StepsLeft
		bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
		bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(bH))) = bI
		t = bG
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	t = 0
	goto l
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bL = Fn5318(m, t, l0, bK, base.I32_wrap_i64(l2), bD, 2)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto ak
	}
	aq = 0
al:
	ar = aq
	goto ah
ak:
	aq = t
	goto al
ai:
	m.StepsLeft = b - 1
	Fn5496(m, e)
	a = m.M
	b = m.StepsLeft
	goto aj
I:
	av = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	aw = Fn5881(m, l0, 25494632, bQ, au, 7, av)
	a = m.M
	b = m.StepsLeft
	ax = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	if aw != 0 {
		goto am
	}
	aA = av
	aB = ay
	aC = ax
an:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	l = aA
	goto J
am:
	az = 0
	m.StepsLeft = b - 1
	bR = Fn1633(m, l0, 17, az, f+12, az)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = bR
	aB = bT
	aC = bS
	goto an
K:
	aD = F
	goto L
M:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a1 & 4294967295
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aF)
	goto d
N:
	aF = int32(uint32(G-H) >> 1)
	goto i
O:
	m.StepsLeft = b - 1
	Fn5496(m, f)
	a = m.M
	b = m.StepsLeft
	goto P
X:
	K = J
	goto Y
Z:
	aK = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aL = 4
	m.StepsLeft = b - 1
	aM = Fn5881(m, l0, 25494056, b5, aJ, aL, aK)
	a = m.M
	b = m.StepsLeft
	aN = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aM
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + aL
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aO
	if aM != 0 {
		goto ao
	}
	aQ = aK
	aR = aO
	aS = aN
ap:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	x = aQ
	goto aa
ao:
	aP = 0
	m.StepsLeft = b - 1
	b6 = Fn1633(m, l0, (w+2)&255, aP, g+12, aP)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = b6
	aR = b8
	aS = b7
	goto ap
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	cb = Fn5318(m, x, l0, ca, base.I32_wrap_i64(l2), aG, 2)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto aq
	}
	aT = 0
ar:
	aU = aT
	goto ac
aq:
	aT = x
	goto ar
ad:
	m.StepsLeft = b - 1
	Fn5496(m, g)
	a = m.M
	b = m.StepsLeft
	goto ae
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = cg
	goto R
S:
	ch = *(*int32)(unsafe.Add(a, uint32(L)+792))
	*(*int32)(unsafe.Add(a, uint32(L)+792)) = ch - 1
	goto T
U:
	z = 0
	goto c
V:
	aW = cl
	goto W
E:
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aX = co
	goto F
}
func Fn6308(m *base.Module, l0 int32, l1 float32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var av, aw, B, c, ax, ay, C, az, aA, aB, aC, h, D, aD, aE, E int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, o, F, G, H, r, aO, I int32
	var aP, k, J, s, t, K, L, u, d, N, O, P, v, Q, e, aQ int32
	var aR, R, aS, aT, aU, aV, i, S, aW, aX, T, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, p, U, V, W, w, a7, X, a8, l, Y, Z, aa int32
	var f, a9, ba, ab, bb, bc, bd, be, j, ac, bf, bg, ad, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, q, ae, af, ag, x, bq, ah, br, n, ai int32
	var y, z, aj, ak, A, g, al, am, an int32
	var ao, ap, aq, ar, as, at, au int64
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av-16))))
	if aw&8 != 0 {
		goto j
	}
	v = base.I32_reinterpret_f32(l1)
	if v&255*16843009 == v {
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
	x = base.I32_div_s(q-ag, int32(24))
	if base.B2i32(14 < uint32(x))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(x)%32))&1 == 0) != 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[7])))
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
	y = (l3 - l2) & 7
	if y != 0 {
		goto u
	}
	A = l2
v:
	if 4294967288 < uint32(l2-l3) {
		goto d
	}
	g = ai + A<<2
	al = l3 - A
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*float32)(unsafe.Add(a, uint32(g))) = l1
	*(*float32)(unsafe.Add(a, uint32(g+28))) = l1
	*(*float32)(unsafe.Add(a, uint32(g+24))) = l1
	*(*float32)(unsafe.Add(a, uint32(g+20))) = l1
	*(*float32)(unsafe.Add(a, uint32(g+16))) = l1
	*(*float32)(unsafe.Add(a, uint32(g+12))) = l1
	am = 8
	*(*float32)(unsafe.Add(a, uint32(g+am))) = l1
	*(*float32)(unsafe.Add(a, uint32(g+4))) = l1
	an = al - am
	if an != 0 {
		g = g + 32
		al = an
		goto w
	}
d:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613995
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8583909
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
	aO = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[7])))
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
	d = J + u<<2
	N = l3 - u
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*float32)(unsafe.Add(a, uint32(d))) = l1
	*(*float32)(unsafe.Add(a, uint32(d+28))) = l1
	*(*float32)(unsafe.Add(a, uint32(d+24))) = l1
	*(*float32)(unsafe.Add(a, uint32(d+20))) = l1
	*(*float32)(unsafe.Add(a, uint32(d+16))) = l1
	*(*float32)(unsafe.Add(a, uint32(d+12))) = l1
	O = 8
	*(*float32)(unsafe.Add(a, uint32(d+O))) = l1
	*(*float32)(unsafe.Add(a, uint32(d+4))) = l1
	P = N - O
	if P != 0 {
		d = d + 32
		N = P
		goto I
	}
	goto d
x:
	D = 1
	goto y
E:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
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
	t = J + l2<<2
	K = s
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*float32)(unsafe.Add(a, uint32(t))) = l1
	L = K - 1
	if L != 0 {
		t = t + 4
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
	w = base.I32_div_s(p-W, int32(24))
	if base.B2i32(14 < uint32(w))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(w)%32))&1 == 0) != 0 {
		goto R
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[7])))
	X = a7
S:
	a8 = base.I32_div_u_s(a3-a4, X)
	l = a8
g:
	if uint32(l) < uint32(l3) {
		goto i
	}
	Y = (l3 - l2) << 2
	if Y == 0 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if as&-4294967296 != -523986010112 {
		goto T
	}
	Z = 0
U:
	base.MemoryFill(m, l2<<2+Z, v, Y)
	m.StepsLeft = b
	return
K:
	S = 1
	goto L
R:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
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
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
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
	z = ai + l2<<2
	aj = y
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*float32)(unsafe.Add(a, uint32(z))) = l1
	ak = aj - 1
	if ak != 0 {
		z = z + 4
		aj = ak
		goto V
	}
	A = l2 + y
	goto v
}
func Fn6311(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var au, av, A, c, aw, ax, B, ay, az, aA, aB, h, C, aC, aD, D int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, o, E, F, G, r, aN, H int32
	var aO, k, I, s, t, J, K, u, d, L, N, O, P, e, aP, aQ int32
	var Q, aR, aS, aT, aU, i, R, aV, aW, S, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, p, T, U, V, v, a6, W, a7, l, X, Y, Z, f int32
	var a8, a9, aa, ba, bb, bc, bd, j, ab, be, bf, ac, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, q, ad, ae, af, w, bp, ag, bq, n, ah, x int32
	var y, ai, aj, z, g, ak, al, am int32
	var an, ao, ap, aq, ar, as, at int64
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au-16))))
	if av&8 != 0 {
		goto j
	}
	if l1&255*72340172838076673 == l1 {
		goto k
	}
	if uint32(l3) < uint32(l2) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if Z != 0 {
		n = Z
		goto e
	}
	f = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8-16))))
	if a9&8 != 0 {
		j = f
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if as&-4294967296 == -515396075520 {
		j = f
		goto a
	}
	aa = base.I32_wrap_i64(as)
	if aa == 0 {
		j = f
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(aa+40)))
	if base.B2i32(at&8 == 0) == 0 {
		goto l
	}
	if at&16 == 0 {
		j = f
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ba != 0 {
		j = f
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bb != 0 {
		j = f
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if bc != 0 {
		j = 1
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	j = base.B2i32(bd != 0)
a:
	ab = j
m:
	if ab != 0 {
		n = f
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be-16))))
	if bf&8 == 0 {
		n = f
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi != 25489056 {
		n = f
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bj == 0 {
		n = f
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)+8))))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	q = *(*int32)(unsafe.Add(a, uint32(bo)))
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) != 0 {
		goto n
	}
	ad = 25494368
	if uint32(q) < uint32(ad) {
		goto o
	}
	ae = ad
p:
	if uint32(q) < 25494080 {
		goto q
	}
	af = ae
r:
	w = base.I32_div_s(q-af, int32(24))
	if base.B2i32(14 < uint32(w))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(w)%32))&1 == 0) != 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[7])))
	ag = bp
t:
	bq = base.I32_div_u_s(bl-bm, ag)
	n = bq
e:
	if uint32(n) < uint32(l3) {
		goto i
	}
	if uint32(l3) <= uint32(l2) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	x = (l3 - l2) & 7
	if x != 0 {
		goto u
	}
	z = l2
v:
	if 4294967288 < uint32(l2-l3) {
		goto d
	}
	g = ah + z<<3
	ak = l3 - z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = l1
	*(*int64)(unsafe.Add(a, uint32(g+56))) = l1
	*(*int64)(unsafe.Add(a, uint32(g+48))) = l1
	*(*int64)(unsafe.Add(a, uint32(g+40))) = l1
	*(*int64)(unsafe.Add(a, uint32(g+32))) = l1
	*(*int64)(unsafe.Add(a, uint32(g+24))) = l1
	*(*int64)(unsafe.Add(a, uint32(g+16))) = l1
	al = 8
	*(*int64)(unsafe.Add(a, uint32(g+al))) = l1
	am = ak - al
	if am != 0 {
		g = g - -64
		ak = am
		goto w
	}
d:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613995
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8583909
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if uint32(l3) < uint32(l2) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if A != 0 {
		k = A
		goto f
	}
	c = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw-16))))
	if ax&8 != 0 {
		h = c
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if an&-4294967296 == -515396075520 {
		h = c
		goto b
	}
	B = base.I32_wrap_i64(an)
	if B == 0 {
		h = c
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(B+40)))
	if base.B2i32(ao&8 == 0) == 0 {
		goto x
	}
	if ao&16 == 0 {
		h = c
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ay != 0 {
		h = c
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if az != 0 {
		h = c
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aA != 0 {
		h = 1
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	h = base.B2i32(aB != 0)
b:
	C = h
y:
	if C != 0 {
		k = c
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC-16))))
	if aD&8 == 0 {
		k = c
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG != 25489056 {
		k = c
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aH == 0 {
		k = c
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D+16)))
	aJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI)+8))))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.B2i32(uint32(o) < 25493792)|base.B2i32(25494656 <= uint32(o)) != 0 {
		goto z
	}
	E = 25494368
	if uint32(o) < uint32(E) {
		goto A
	}
	F = E
B:
	if uint32(o) < 25494080 {
		goto C
	}
	G = F
D:
	r = base.I32_div_s(o-G, int32(24))
	if base.B2i32(14 < uint32(r))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(r)%32))&1 == 0) != 0 {
		goto E
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[7])))
	H = aN
F:
	aO = base.I32_div_u_s(aJ-aK, H)
	k = aO
f:
	if uint32(k) < uint32(l3) {
		goto i
	}
	if uint32(l3) <= uint32(l2) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	s = (l3 - l2) & 7
	if s != 0 {
		goto G
	}
	u = l2
H:
	if 4294967288 < uint32(l2-l3) {
		goto d
	}
	d = I + u<<3
	L = l3 - u
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = l1
	*(*int64)(unsafe.Add(a, uint32(d+56))) = l1
	*(*int64)(unsafe.Add(a, uint32(d+48))) = l1
	*(*int64)(unsafe.Add(a, uint32(d+40))) = l1
	*(*int64)(unsafe.Add(a, uint32(d+32))) = l1
	*(*int64)(unsafe.Add(a, uint32(d+24))) = l1
	*(*int64)(unsafe.Add(a, uint32(d+16))) = l1
	N = 8
	*(*int64)(unsafe.Add(a, uint32(d+N))) = l1
	O = L - N
	if O != 0 {
		d = d - -64
		L = O
		goto I
	}
	goto d
x:
	C = 1
	goto y
E:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
z:
	H = 1
	goto F
A:
	F = 25494080
	goto B
C:
	G = 25493792
	goto D
G:
	t = I + l2<<3
	J = s
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = l1
	K = J - 1
	if K != 0 {
		t = t + 8
		J = K
		goto J
	}
	u = l2 + s
	goto H
k:
	if uint32(l3) < uint32(l2) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if P != 0 {
		l = P
		goto g
	}
	e = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP-16))))
	if aQ&8 != 0 {
		i = e
		goto c
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if ap&-4294967296 == -515396075520 {
		i = e
		goto c
	}
	Q = base.I32_wrap_i64(ap)
	if Q == 0 {
		i = e
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(Q+40)))
	if base.B2i32(aq&8 == 0) == 0 {
		goto K
	}
	if aq&16 == 0 {
		i = e
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aR != 0 {
		i = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aS != 0 {
		i = e
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aT != 0 {
		i = 1
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	i = base.B2i32(aU != 0)
c:
	R = i
L:
	if R != 0 {
		l = e
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV-16))))
	if aW&8 == 0 {
		l = e
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ != 25489056 {
		l = e
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if a0 == 0 {
		l = e
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)+8))))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	p = *(*int32)(unsafe.Add(a, uint32(a5)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) != 0 {
		goto M
	}
	T = 25494368
	if uint32(p) < uint32(T) {
		goto N
	}
	U = T
O:
	if uint32(p) < 25494080 {
		goto P
	}
	V = U
Q:
	v = base.I32_div_s(p-V, int32(24))
	if base.B2i32(14 < uint32(v))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(v)%32))&1 == 0) != 0 {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[7])))
	W = a6
S:
	a7 = base.I32_div_u_s(a2-a3, W)
	l = a7
g:
	if uint32(l) < uint32(l3) {
		goto i
	}
	X = (l3 - l2) << 3
	if X == 0 {
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if ar&-4294967296 != -523986010112 {
		goto T
	}
	Y = 0
U:
	base.MemoryFill(m, l2<<3+Y, base.I32_wrap_i64(l1), X)
	m.StepsLeft = b
	return
K:
	R = 1
	goto L
R:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
M:
	W = 1
	goto S
N:
	U = 25494080
	goto O
P:
	V = 25493792
	goto Q
T:
	Y = base.I32_wrap_i64(ar)
	goto U
l:
	ab = 1
	goto m
s:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ag = 1
	goto t
o:
	ae = 25494080
	goto p
q:
	af = 25493792
	goto r
u:
	y = ah + l2<<3
	ai = x
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = l1
	aj = ai - 1
	if aj != 0 {
		y = y + 8
		ai = aj
		goto V
	}
	z = l2 + x
	goto v
}
func Fn6313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	a := m.M
	var b, av, aw, B, d, ax, ay, C, az, aA, aB, aC, i, D, aD, aE int32
	var E, aF, aG, aH, aI, aJ, aK, aL, aM, aN, p, F, G, H, s, aO int32
	var I, aP, l, J, t, u, K, L, v, e, N, O, P, Q, f, aQ int32
	var aR, R, aS, aT, aU, aV, j, S, aW, aX, T, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, q, U, V, W, w, a7, X, a8, n, Y, Z, aa int32
	var g, a9, ba, ab, bb, bc, bd, be, k, ac, bf, bg, ad, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, r, ae, af, ag, x, bq, ah, br, o, ai int32
	var y, z, aj, ak, A, h, al, am, an int32
	var ao, ap, aq, ar, as, at, au int64
	b = l1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av-16))))
	if aw&8 != 0 {
		goto j
	}
	if b&255*257 == b&65535 {
		goto k
	}
	if uint32(l3) < uint32(l2) {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aa != 0 {
		o = aa
		goto e
	}
	g = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9-16))))
	if ba&8 != 0 {
		k = g
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if at&-4294967296 == -515396075520 {
		k = g
		goto a
	}
	ab = base.I32_wrap_i64(at)
	if ab == 0 {
		k = g
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(ab+40)))
	if base.B2i32(au&8 == 0) == 0 {
		goto l
	}
	if au&16 == 0 {
		k = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bb != 0 {
		k = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bc != 0 {
		k = g
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if bd != 0 {
		k = 1
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	k = base.B2i32(be != 0)
a:
	ac = k
m:
	if ac != 0 {
		o = g
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf-16))))
	if bg&8 == 0 {
		o = g
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 25489056 {
		o = g
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bk == 0 {
		o = g
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	r = *(*int32)(unsafe.Add(a, uint32(bp)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto n
	}
	ae = 25494368
	if uint32(r) < uint32(ae) {
		goto o
	}
	af = ae
p:
	if uint32(r) < 25494080 {
		goto q
	}
	ag = af
r:
	x = base.I32_div_s(r-ag, int32(24))
	if base.B2i32(14 < uint32(x))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(x)%32))&1 == 0) != 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[7])))
	ah = bq
t:
	br = base.I32_div_u_s(bm-bn, ah)
	o = br
e:
	if uint32(o) < uint32(l3) {
		goto i
	}
	if uint32(l3) <= uint32(l2) {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	y = (l3 - l2) & 7
	if y != 0 {
		goto u
	}
	A = l2
v:
	if 4294967288 < uint32(l2-l3) {
		goto d
	}
	h = ai + A<<1
	al = l3 - A
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+14))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+12))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+10))) = uint16(b)
	am = 8
	*(*uint16)(unsafe.Add(a, uint32(h+am))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+6))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+4))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(h+2))) = uint16(b)
	an = al - am
	if an != 0 {
		h = h + 16
		al = an
		goto w
	}
d:
	m.StepsLeft = c
	return
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8613995
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8583909
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if uint32(l3) < uint32(l2) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if B != 0 {
		l = B
		goto f
	}
	d = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax-16))))
	if ay&8 != 0 {
		i = d
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if ao&-4294967296 == -515396075520 {
		i = d
		goto b
	}
	C = base.I32_wrap_i64(ao)
	if C == 0 {
		i = d
		goto b
	}
	ap = *(*int64)(unsafe.Add(a, uint32(C+40)))
	if base.B2i32(ap&8 == 0) == 0 {
		goto x
	}
	if ap&16 == 0 {
		i = d
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if az != 0 {
		i = d
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aA != 0 {
		i = d
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aB != 0 {
		i = 1
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	i = base.B2i32(aC != 0)
b:
	D = i
y:
	if D != 0 {
		l = d
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD-16))))
	if aE&8 == 0 {
		l = d
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 25489056 {
		l = d
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aI == 0 {
		l = d
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E+16)))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+8))))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	p = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) != 0 {
		goto z
	}
	F = 25494368
	if uint32(p) < uint32(F) {
		goto A
	}
	G = F
B:
	if uint32(p) < 25494080 {
		goto C
	}
	H = G
D:
	s = base.I32_div_s(p-H, int32(24))
	if base.B2i32(14 < uint32(s))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(s)%32))&1 == 0) != 0 {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[7])))
	I = aO
F:
	aP = base.I32_div_u_s(aK-aL, I)
	l = aP
f:
	if uint32(l) < uint32(l3) {
		goto i
	}
	if uint32(l3) <= uint32(l2) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	t = (l3 - l2) & 7
	if t != 0 {
		goto G
	}
	v = l2
H:
	if 4294967288 < uint32(l2-l3) {
		goto d
	}
	e = J + v<<1
	N = l3 - v
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(b)
	O = 8
	*(*uint16)(unsafe.Add(a, uint32(e+O))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+6))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+4))) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(e+2))) = uint16(b)
	P = N - O
	if P != 0 {
		e = e + 16
		N = P
		goto I
	}
	goto d
x:
	D = 1
	goto y
E:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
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
	u = J + l2<<1
	K = t
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(b)
	L = K - 1
	if L != 0 {
		u = u + 2
		K = L
		goto J
	}
	v = l2 + t
	goto H
k:
	if uint32(l3) < uint32(l2) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if Q != 0 {
		n = Q
		goto g
	}
	f = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ-16))))
	if aR&8 != 0 {
		j = f
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if aq&-4294967296 == -515396075520 {
		j = f
		goto c
	}
	R = base.I32_wrap_i64(aq)
	if R == 0 {
		j = f
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(R+40)))
	if base.B2i32(ar&8 == 0) == 0 {
		goto K
	}
	if ar&16 == 0 {
		j = f
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aS != 0 {
		j = f
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aT != 0 {
		j = f
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aU != 0 {
		j = 1
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	j = base.B2i32(aV != 0)
c:
	S = j
L:
	if S != 0 {
		n = f
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW-16))))
	if aX&8 == 0 {
		n = f
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != 25489056 {
		n = f
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if a1 == 0 {
		n = f
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	a3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a2)+8))))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	q = *(*int32)(unsafe.Add(a, uint32(a6)))
	if base.B2i32(uint32(q) < 25493792)|base.B2i32(25494656 <= uint32(q)) != 0 {
		goto M
	}
	U = 25494368
	if uint32(q) < uint32(U) {
		goto N
	}
	V = U
O:
	if uint32(q) < 25494080 {
		goto P
	}
	W = V
Q:
	w = base.I32_div_s(q-W, int32(24))
	if base.B2i32(14 < uint32(w))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(w)%32))&1 == 0) != 0 {
		goto R
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[7])))
	X = a7
S:
	a8 = base.I32_div_u_s(a3-a4, X)
	n = a8
g:
	if uint32(n) < uint32(l3) {
		goto i
	}
	Y = (l3 - l2) << 1
	if Y == 0 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if as&-4294967296 != -523986010112 {
		goto T
	}
	Z = 0
U:
	base.MemoryFill(m, l2<<1+Z, b, Y)
	m.StepsLeft = c
	return
K:
	S = 1
	goto L
R:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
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
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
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
	z = ai + l2<<1
	aj = y
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(b)
	ak = aj - 1
	if ak != 0 {
		z = z + 2
		aj = ak
		goto V
	}
	A = l2 + y
	goto v
}
func Fn6608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, l, i, A, B, c, d, C, f, p, D, E, F, G, H, I int32
	var J, K, q, r, L, N, O, am, P, j, e, Q, R, S, T, s int32
	var U, t, V, u, W, X, Y, Z, v, aa, ab, w, ac, x, y, ad int32
	var an, ae, z, ao, af, ap, aq, ag, h, k, ar, as, ah, at, au, av int32
	var ai, aw, ax, ay, az, aA, aB, aC, aj, n int32
	var ak, al, g int64
	o = 2
	if 1073741824 < uint32(l1) {
		n = o
		goto b
	}
	ak = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(ak)>>32)) != 0 {
		n = o
		goto b
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	i = Fn1061(m, base.I32_wrap_i64(ak))
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		n = o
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
	c = i
	d = B
	C = l1 & 2147483640
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	p = 8
	*(*int64)(unsafe.Add(a, uint32(d+p))) = g
	*(*int32)(unsafe.Add(a, uint32(c+p))) = f
	D = 16
	*(*int64)(unsafe.Add(a, uint32(d+D))) = g
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	E = 24
	*(*int64)(unsafe.Add(a, uint32(d+E))) = g
	*(*int32)(unsafe.Add(a, uint32(c+D))) = f
	F = 32
	*(*int64)(unsafe.Add(a, uint32(d+F))) = g
	*(*int32)(unsafe.Add(a, uint32(c+20))) = f
	*(*int64)(unsafe.Add(a, uint32(d+40))) = g
	*(*int32)(unsafe.Add(a, uint32(c+E))) = f
	*(*int64)(unsafe.Add(a, uint32(d+48))) = g
	*(*int32)(unsafe.Add(a, uint32(c+28))) = f
	*(*int64)(unsafe.Add(a, uint32(d+56))) = g
	G = c + F
	H = d - -64
	I = C - p
	if I != 0 {
		c = G
		d = H
		C = I
		goto f
	}
	if A == 0 {
		goto c
	}
	J = G
	K = H
g:
	q = J
	r = K
	L = A
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	N = L - 1
	if N != 0 {
		q = q + 4
		r = r + 8
		L = N
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto i
	}
	O = base.I32_clz(l1 - 1)
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(O) | al&-256 + 256
	if l != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	n = 1
b:
	m.StepsLeft = b
	return n
e:
	J = i
	K = B
	goto g
i:
	O = 32
	goto j
k:
	am = m.G1
	P = int32(1) << (uint(32-base.I32_wrap_i64(al)&255) % 32)
	j = l
	e = l + P<<2
	Q = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(R) < 2 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	T = 32 - S
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = R & -2
	t = int32(uint32(U) >> (uint(S) % 32))
	V = 2
	u = s + t<<(uint(V)%32)
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(W) < uint32(V) {
		goto n
	}
	Y = -1
	Z = u
	v = 1
	aa = t
	ab = W
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab | w
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = (v + aa) & int32(int64(Y<<(uint(T)%32))^int64(Y))
	y = ac + x<<2
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(w) < uint32(ad) {
		Z = y
		v = v + w
		aa = x
		ab = ad
		goto o
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ae = y
	z = ac + int32(1)<<(uint(32-an)%32)<<2 + x<<3
p:
	*(*int32)(unsafe.Add(a, uint32(ae))) = U
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aq) < 2 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	if ag != 0 {
		goto q
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto a
	}
	k = h & -1048576
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if ar == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(h-8)))
	ah = as & -4
t:
	at = *(*int32)(unsafe.Add(a, uint32(ah)))
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)+8))))
	if au == 0 {
		goto a
	}
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(av)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if aw == 1 {
		goto u
	}
d:
	aA = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, aA, h, aC)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	aj = Q + 1
	if aj != P {
		j = j + 4
		e = e + 8
		Q = aj
		goto m
	}
	goto l
n:
	if s != 0 {
		goto v
	}
	X = 0
w:
	ae = u
	z = s + X<<2 + t<<3
	goto p
v:
	X = int32(1) << (uint(T) % 32)
	goto w
q:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	ah = k + 32
	goto t
u:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+68))
	az = *(*int32)(unsafe.Add(a, uint32(am+172)))
	if ay != az {
		goto a
	}
	goto d
	goto d
}
func Fn6743(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, C, i, D, j, E, F, t, k, e, u, G, l, H, v int32
	var n, f, w, I, o, J, x, p, g, y, K, q, L, z, r, h int32
	var A, N, s, B, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+1384))
	m.StepsLeft = c - 1
	b = Fn1061(m, 92)
	a = m.M
	c = m.StepsLeft
	if b == 0 {
		m.StepsLeft = c - 1
		Fn6684(m, l1)
		a = m.M
		c = m.StepsLeft
		m.StepsLeft = c
		return b
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 25515372
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25515388
	i = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t == 56 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 56
		if j == 0 {
		} else {
			k = 56
			e = k
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				P = *(*int64)(unsafe.Add(a, uint32(e)+48))
				*(*int64)(unsafe.Add(a, uint32(e)+48)) = P
				Q = *(*int64)(unsafe.Add(a, uint32(e)+40))
				*(*int64)(unsafe.Add(a, uint32(e)+40)) = Q
				R = *(*int64)(unsafe.Add(a, uint32(e)+32))
				*(*int64)(unsafe.Add(a, uint32(e)+32)) = R
				S = *(*int64)(unsafe.Add(a, uint32(e)+24))
				*(*int64)(unsafe.Add(a, uint32(e)+24)) = S
				T = *(*int64)(unsafe.Add(a, uint32(e)+16))
				*(*int64)(unsafe.Add(a, uint32(e)+16)) = T
				U = *(*int64)(unsafe.Add(a, uint32(e)+8))
				*(*int64)(unsafe.Add(a, uint32(e)+8)) = U
				V = *(*int64)(unsafe.Add(a, uint32(e)))
				*(*int64)(unsafe.Add(a, uint32(e))) = V
				u = e + 56
				if uint32(u) < uint32(j*k+k) {
					e = u
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
		*(*int64)(unsafe.Add(a, uint32(d)+4)) = 56
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	H = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if v == 56 {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = 56
		if l == 0 {
		} else {
			n = 56
			f = n
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				W = *(*int64)(unsafe.Add(a, uint32(f)+48))
				*(*int64)(unsafe.Add(a, uint32(f)+48)) = W
				X = *(*int64)(unsafe.Add(a, uint32(f)+40))
				*(*int64)(unsafe.Add(a, uint32(f)+40)) = X
				Y = *(*int64)(unsafe.Add(a, uint32(f)+32))
				*(*int64)(unsafe.Add(a, uint32(f)+32)) = Y
				Z = *(*int64)(unsafe.Add(a, uint32(f)+24))
				*(*int64)(unsafe.Add(a, uint32(f)+24)) = Z
				aa = *(*int64)(unsafe.Add(a, uint32(f)+16))
				*(*int64)(unsafe.Add(a, uint32(f)+16)) = aa
				ab = *(*int64)(unsafe.Add(a, uint32(f)+8))
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = ab
				ac = *(*int64)(unsafe.Add(a, uint32(f)))
				*(*int64)(unsafe.Add(a, uint32(f))) = ac
				w = f + 56
				if uint32(w) < uint32(l*n+n) {
					f = w
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(d)+20)) = 56
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	o = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	J = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	x = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if x == 56 {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = 56
		if o == 0 {
		} else {
			p = 56
			g = p
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				ad = *(*int64)(unsafe.Add(a, uint32(g)+48))
				*(*int64)(unsafe.Add(a, uint32(g)+48)) = ad
				ae = *(*int64)(unsafe.Add(a, uint32(g)+40))
				*(*int64)(unsafe.Add(a, uint32(g)+40)) = ae
				af = *(*int64)(unsafe.Add(a, uint32(g)+32))
				*(*int64)(unsafe.Add(a, uint32(g)+32)) = af
				ag = *(*int64)(unsafe.Add(a, uint32(g)+24))
				*(*int64)(unsafe.Add(a, uint32(g)+24)) = ag
				ah = *(*int64)(unsafe.Add(a, uint32(g)+16))
				*(*int64)(unsafe.Add(a, uint32(g)+16)) = ah
				ai = *(*int64)(unsafe.Add(a, uint32(g)+8))
				*(*int64)(unsafe.Add(a, uint32(g)+8)) = ai
				aj = *(*int64)(unsafe.Add(a, uint32(g)))
				*(*int64)(unsafe.Add(a, uint32(g))) = aj
				y = g + 56
				if uint32(y) < uint32(o*p+p) {
					g = y
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
		*(*int64)(unsafe.Add(a, uint32(d)+36)) = 56
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	q = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	L = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	z = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if z == 56 {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = 56
		if q == 0 {
		} else {
			r = 56
			h = r
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				ak = *(*int64)(unsafe.Add(a, uint32(h)+48))
				*(*int64)(unsafe.Add(a, uint32(h)+48)) = ak
				al = *(*int64)(unsafe.Add(a, uint32(h)+40))
				*(*int64)(unsafe.Add(a, uint32(h)+40)) = al
				am = *(*int64)(unsafe.Add(a, uint32(h)+32))
				*(*int64)(unsafe.Add(a, uint32(h)+32)) = am
				an = *(*int64)(unsafe.Add(a, uint32(h)+24))
				*(*int64)(unsafe.Add(a, uint32(h)+24)) = an
				ao = *(*int64)(unsafe.Add(a, uint32(h)+16))
				*(*int64)(unsafe.Add(a, uint32(h)+16)) = ao
				ap = *(*int64)(unsafe.Add(a, uint32(h)+8))
				*(*int64)(unsafe.Add(a, uint32(h)+8)) = ap
				aq = *(*int64)(unsafe.Add(a, uint32(h)))
				*(*int64)(unsafe.Add(a, uint32(h))) = aq
				A = h + 56
				if uint32(A) < uint32(q*r+r) {
					h = A
					continue
				}
				break
				break
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
		*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
		*(*int64)(unsafe.Add(a, uint32(d)+52)) = 56
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if i == N {
		s = *(*int32)(unsafe.Add(a, uint32(l1)+112))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 3948
		B = *(*int32)(unsafe.Add(a, uint32(s)+3952))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
		*(*int32)(unsafe.Add(a, uint32(B))) = i
		*(*int32)(unsafe.Add(a, uint32(s)+3952)) = i
		O = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(O)
		*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(F)
		m.StepsLeft = c
		return b
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8615648
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, A, b, ai, B, aj, ak, al, am, C, D, l, an, ao, ap, aq int32
	var E, F, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, G, H int32
	var n, aD, aE, g, o, aF, d, p, aG, aH, aI, aJ, I, aK, aL, aM int32
	var aN, aO, J, aP, K, L, N, aQ, aR, O, aS, P, Q, q, r, aT int32
	var e, aU, R, s, S, T, U, t, aV, aW, V, aX, aY, W, aZ, a0 int32
	var a1, a2, X, u, a3, a4, a5, Y, a6, a7, a8, a9, h, ba, bb, Z int32
	var i, j, v, bc, aa, ab, bd, ac, be, bf, bg, ad, bh, w, x, bi int32
	var ae, bj, bk, af, y, bl, bm, bn, bo, k, bp, z, f, bq, br int32
	var bs, ag int64
	_ = a3
	ah = m.G0
	A = 48
	b = ah - A
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	B = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[9])))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+1480))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b
	am = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	C = b + 44
	D = b + 24
	l = b + 8
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	E = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if E != 0 {
		goto h
	}
i:
	m.StepsLeft = c - 1
	ar = Fn6978(m, l0, l1, D, C, l)
	a = m.M
	c = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if ar != 0 {
		goto d
	}
	f = 0
a:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	m.G0 = b + 48
	m.StepsLeft = c
	return f
d:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if ag&-4294967296 == -498216206336 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H != 25515568)&base.B2i32(H != 25515592) == 0 {
		goto k
	}
	if l2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
f:
	f = 1
	goto a
l:
	m.StepsLeft = c - 1
	aw = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, D, C, l)
	a = m.M
	c = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aw != 0 {
		goto d
	}
	f = 0
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if F != 0 {
		goto l
	}
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	goto f
j:
	z = base.I32_wrap_i64(ag)
	goto c
e:
	m.StepsLeft = c - 1
	g = Fn5505(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aF = base.B2i32(o == g)
	if o == g {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if d == 0 {
		goto b
	}
	p = d & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if aG != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+8))))
	if aI != 0 {
		goto o
	}
	J = p - -64
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(d)>>6)&16380-256)))))
	K = int32(uint32(d) >> 3)
	if int32(uint32(aP)>>(uint(K)%32))&1 != 0 {
		goto b
	}
	L = 1
	N = K&131071 + L
	aQ = 0
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(N)>>3)&32764-256)))))
	if int32(uint32(aR)>>(uint(N)%32))&L == aQ {
		goto b
	}
	O = 7
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[6])))
	if uint32(O) <= uint32(P) {
		goto p
	}
	Q = P
q:
	q = d | Q
	r = 0
	aT = m.G0
	e = aT - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(r)
	aU = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aU+172)))
	if R != 0 {
		goto r
	}
	U = r
s:
	t = q & -1048576
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if aV == 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q&-8-8)))
	V = aW & -4
u:
	aX = *(*int32)(unsafe.Add(a, uint32(V)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if aY != 1 {
		goto v
	}
	X = U
w:
	if X == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == 0 {
		goto g
	}
	a3 = 8
	a4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	a5 = a4 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+8)), uint32(a5))
g:
	m.G0 = e + 16
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	h = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+792))
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = ba + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bb
	Z = h
	i = a6
	j = l0
x:
	if uint32(l2) < 97 {
		goto y
	}
	bo = m.G0
	k = bo - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(k))) = l2
	m.StepsLeft = c - 1
	bp = Fn10873(m, 8584077, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = bp
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = 0
	if l2 == n {
		z = n
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aD == aE {
		z = n
		goto c
	}
	goto e
m:
	f = 0
	goto a
n:
	Z = o
	i = l
	j = 0
	goto x
o:
	aJ = 0
	I = d & -1048576
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I|int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(aK)>>(uint(int32(uint32(d)>>3))%32))&1 == aJ {
		goto z
	}
A:
	goto b
z:
	aL = *(*int32)(unsafe.Add(a, uint32(I)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[6])))
	m.StepsLeft = c - 1
	Fn3508(m, aM, d, aO)
	a = m.M
	c = m.StepsLeft
	goto A
p:
	Q = O
	goto q
r:
	s = *(*int32)(unsafe.Add(a, uint32(R)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	if s != 0 {
		goto B
	}
C:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(T)
	U = T
	goto s
B:
	S = 0
	m.StepsLeft = c - 1
	Fn1154(m, s, 8495374, S, e+8, 31, S)
	a = m.M
	c = m.StepsLeft
	goto C
D:
	Y = 0
	m.StepsLeft = c - 1
	Fn10874(m, Y, Y)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	V = t + 32
	goto u
v:
	W = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(W)+3444))
	if aZ == 0 {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)+3440))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.StepsLeft = c - 1
	Fn3524(m, a1, q)
	a = m.M
	c = m.StepsLeft
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	X = a2
	goto w
y:
	v = Z + 72
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = *(*int32)(unsafe.Add(a, uint32(bc+56)))
	ab = l2 << 3
	bd = *(*int32)(unsafe.Add(a, uint32(aa+ab)))
	if bd != 0 {
		goto E
	}
	ac = 0
	m.StepsLeft = c - 1
	be = Fn6632(m, l0, v, l2, 1)
	a = m.M
	c = m.StepsLeft
	if be == ac {
		w = ac
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+56)))
	ad = bg
G:
	bh = *(*int32)(unsafe.Add(a, uint32(ad+ab)+4))
	w = bh
F:
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	if aF == 0 {
		goto H
	}
	af = w
I:
	y = 0
	if af == y {
		f = y
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = c - 1
	bn = Fn6436(m, bm, l0, l3)
	a = m.M
	c = m.StepsLeft
	if bn == 0 {
		f = y
		goto a
	}
	goto f
E:
	ad = aa
	goto G
H:
	x = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = i
	if i != 0 {
		goto J
	}
	ae = 0
K:
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = ae
	if x != 0 {
		goto L
	}
M:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	af = bk
	goto I
J:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = bi
	goto K
L:
	bj = *(*int32)(unsafe.Add(a, uint32(x)+792))
	*(*int32)(unsafe.Add(a, uint32(x)+792)) = bj - 1
	goto M
}
func Fn6858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, Z, B, b, aa, ab, C, D, ac, E, F, r, G, g, s, ad int32
	var ae, H, t, u, af, ag, l, ah, I, ai, aj, j, ak, J, K, e int32
	var L, N, al, am, O, P, an, ao, ap, v, n, aq, Q, ar, as, k int32
	var R, at, au, av, S, aw, ax, ay, w, o, az, f, aA, x, aB, aC int32
	var T, aD, U, p, h, q, d, V, aE, aF, aG, y, W, X, aH, aI int32
	var aJ, aK, aL, z, aM, aN, i, aO, aP, aQ, aR, aS, aT int32
	var Y int64
	A = 0
	Z = m.G0
	B = 48
	b = Z - B
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0 + B
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	C = 12
	D = l0 + C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = b + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	r = b + C
	G = b + 44
	g = F
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ad&48 != 0 {
		l = s
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ae != 25500332 {
		l = s
		goto d
	}
	H = g + 8
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	t = *(*int32)(unsafe.Add(a, uint32(H+8)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if af&48 != 0 {
		l = u
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ag == 25500332 {
		H = t + 8
		goto k
	}
	l = u
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if I == 25511672 {
		n = g
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ai&131072 != 0 {
		n = g
		goto e
	}
	m.StepsLeft = c - 1
	aj = Fn6853(m, l0, r, G, b+32, b+16)
	a = m.M
	c = m.StepsLeft
	if aj == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ak != 0 {
		n = j
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	e = *(*int32)(unsafe.Add(a, uint32(K)))
	L = 0
	if base.B2i32(base.B2i32(e == 25511560)|base.B2i32(e == 25511672)|(base.B2i32(e == 25511648)|base.B2i32(e == 25511608))|(base.B2i32(e == 25511536)|base.B2i32(e == 25511512)|(base.B2i32(e == 25511488)|base.B2i32(e == 25511584))) == L)&base.B2i32(e != 25511464) == L {
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if al&48 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if am != 25500332 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	g = O
	goto c
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	m.G0 = b + 48
	m.StepsLeft = c
	return i
n:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aq != n {
		i = n
		goto a
	}
	Q = 0
	m.StepsLeft = c - 1
	ar = Fn6857(m, l0, r, G, b+16, b+3)
	a = m.M
	c = m.StepsLeft
	if ar == Q {
		i = Q
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if as != 0 {
		w = 100
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != 25511608 {
		i = k
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if av&4 != 0 {
		i = k
		goto a
	}
	S = 101
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aw&2 == 0 {
		w = S
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k+32)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if ay == 5 {
		i = k
		goto a
	}
	w = S
g:
	o = 0
	az = m.G0
	f = az - 16
	m.G0 = f
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = c - 1
	x = Fn5881(m, l0, 25511560, aA, o, 2, o)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	if x == o {
		z = o
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	T = int32(uint32(aC)>>6) & 31
	if uint32(T) <= 16 {
		goto o
	}
	U = 25
p:
	p = 0
	m.StepsLeft = c - 1
	h = Fn1633(m, l0, U, p, f+12, p)
	a = m.M
	c = m.StepsLeft
	if h == p {
		z = p
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(r)))
	if q != 0 {
		goto q
	}
	Y = -532575944704
r:
	*(*int64)(unsafe.Add(a, uint32(h+16))) = Y
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if d == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if V != h {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+192))
	switch aE {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aH != 1 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if aI != 0 {
		goto b
	}
	if V != 0 {
		goto v
	}
i:
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = h
	aK = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aK) < uint32(aL) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(h+24))) = base.I64_extend_i32_u(w) | -541165879296
	z = h
h:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	m.G0 = f + 16
	i = z
	goto a
e:
	goto n
l:
	i = 0
	goto a
m:
	N = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	g = N
	goto c
f:
	P = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if an&2 == P {
		goto w
	}
	v = P
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	g = v
	goto c
w:
	ao = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	v = ap
	goto x
o:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[57]))))
	U = aD
	goto p
q:
	Y = base.I64_extend_i32_u(q) | -498216206336
	goto r
y:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	W = 1
	if uint32(y) <= uint32(W) {
		goto z
	}
	X = y
A:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = X
	goto b
t:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+196))
	y = aG
	goto j
u:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+196))
	y = aF + 1
	goto j
z:
	X = W
	goto A
v:
	m.StepsLeft = c - 1
	aJ = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aJ == 0 {
		goto y
	}
	goto i
	goto i
}
func Fn7164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aM, c, Q, aN, aO, aP, R, z, A, aQ, S, T, q, B, C int32
	var aR, r, U, f, V, aS, W, aT, aU, aV, aW, X, aX, aY, Y, aZ int32
	var a0, s, Z, aa, a1, e, a2, D, a3, ab, ac, a4, a5, a6, d, a7 int32
	var a8, a9, ba, E, h, l, bb, ad, ae, bc, af, ag, bd, ah, ai, t int32
	var i, u, be, bf, n, aj, ak, al, o, F, am, an, ao, ap, aq, ar int32
	var bg, G, as, bh, bi, v, bj, at, bk, au, bl, bm, bn, H, bo, j int32
	var av, bp, aw, I, ax, bq, ay, J, az, w, K, aA, aB, br, x, bs int32
	var bt, aC, aD, bu, g, bv, aE, aF, p, bw, L, k, N, bx, by, aG int32
	var aH, bz, bA, bB, bC, bD, bE, O, y int32
	var bF, aI, aJ, aK, aL int64
	_, _, _, _, _ = bh, bi, bl, bm, bn
	P = 0
	aM = m.G0
	c = aM - 16
	m.G0 = c
	Q = 8
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+288))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+340))
	R = l0 + aP + l2*36
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(R)+192)))
	aI = bF * base.I64_extend_i32_u(l3)
	z = base.I32_wrap_i64(aI)
	A = z + Q
	aQ = base.B2i32(uint32(A) < uint32(z))
	if uint32(A) < uint32(z) {
		goto m
	}
	S = A
n:
	T = base.I32_wrap_i64(int64(uint64(aI) >> 32))
	if T != 0 {
		goto o
	}
	q = S
p:
	B = q - base.B2i32(q != 0)
	C = B&-8 + 8
	aR = base.B2i32(uint32(C) < uint32(B))
	if uint32(C) < uint32(B) {
		goto q
	}
	r = C
r:
	U = r - 8
	if uint32(U) <= uint32(r) {
		goto s
	}
	f = 0
t:
	if q != 0 {
		goto u
	}
	V = 1
v:
	if V != 0 {
		goto w
	}
	s = R + 176
	if uint32(f) <= 112 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	d = Fn3396(m, l1, 5)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto y
	}
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(d))) = aL
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a8 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(a7))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	E = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	h = (f + 15) & 2147483640
	if base.B2i32(E == a8)|base.B2i32(256 < uint32(h)) != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = ad + h
	if uint32(bb) < uint32(ae) {
		goto z
	}
	ah = ad
	ai = ae
A:
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	K = ah
B:
	*(*int64)(unsafe.Add(a, uint32(K))) = 3646427234304
	aA = K + 8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	if f != 0 {
		goto C
	}
D:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	br = *(*int32)(unsafe.Add(a, uint32(aB)+796))
	if br != 0 {
		goto E
	}
F:
	x = d
f:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+796))
	if bt == 0 {
		y = x
		goto b
	}
	aC = x
G:
	aD = 0
	bu = m.G0
	g = bu - 16
	m.G0 = g
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(bv)+88))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+248))
	*(*int32)(unsafe.Add(a, uint32(aE)+248)) = aD
	if aF == aD {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < bw {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = L + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(k)+84))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1304)))
	if bx != 0 {
		O = L
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+1100))
	if by == 4 {
		O = L
		goto h
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+1304)) = uint8(aG)
	aH = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k + aH
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	bz = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(k)+88))
	m.StepsLeft = b - 1
	Fn5501(m, bA, k, g+aH)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+1304)) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(p)+160))
	O = bE - aG
h:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = O
g:
	m.G0 = g + 16
	y = aC
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return y
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8621855
	base.Wasm_trap_unreachable()
	for {
	}
m:
	S = P
	goto n
o:
	q = Q
	goto p
q:
	r = P
	goto r
s:
	f = U
	goto t
u:
	V = base.B2i32(1987654321 < uint32(f)) | aR | (base.B2i32(uint32(r) < 8) | T) | aQ
	goto v
w:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = aS + W
	m.StepsLeft = b - 1
	Fn11038(m, l1, 375, 0, W)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = aT - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
	m.StepsLeft = b - 1
	aV = Fn6741(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if aW == 3 {
		goto j
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aJ&-4294967296 != -498216206336 {
		goto i
	}
	X = base.I32_wrap_i64(aJ)
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	Y = *(*int32)(unsafe.Add(a, uint32(aY)))
	if base.B2i32(uint32(Y) < 25511696)|base.B2i32(25512032 <= uint32(Y)) != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(X+80))) = -515396075519
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	y = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Z = f & 7
	if Z != 0 {
		goto H
	}
	aa = 0
I:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+aa+8)>>3))+uint32(_consts[57]))))
	m.StepsLeft = b - 1
	e = Fn3396(m, l1, a1)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto J
	}
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(e))) = aK
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	D = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(a2))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ab = e + 24
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a3
	if base.B2i32(l3 == D)|base.B2i32(f == D) == D {
		goto K
	}
L:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+796))
	if a4 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+248)) = e
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+796))
	if a6 != 0 {
		aC = e
		goto G
	}
	y = e
	goto b
H:
	aa = 8 - Z
	goto I
J:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto k
K:
	base.MemoryFill(m, ab, int32(0), f)
	goto L
y:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	x = 0
	goto f
a:
	t = 0
	i = ba + 996
	u = base.B2i32(E != t)
	if 1044481 <= uint32(h) {
		goto M
	}
	if uint32(h) <= 4080 {
		goto N
	}
	n = (h + 4095) & 2093056
	aj = 28 - base.I32_clz(n-1)
	m.StepsLeft = b - 1
	ak = Fn3409(m, i, n, aj, 16, u)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto O
	}
	o = ak
P:
	F = o & -1048576
	am = int32(uint32(o)>>15) & 28
	an = F | am
	ao = 1
	ap = 12
	aq = int32(uint32(o) >> (uint(ap) % 32))
	ar = ao << (uint(aq) % 32)
	bg = *(*int32)(unsafe.Add(a, uint32(an)+52))
	*(*int32)(unsafe.Add(a, uint32(an)+52)) = int32(int64(ar) | int64(bg))
	G = aq&255 + int32(uint32(n)>>(uint(ap)%32)) - ao
	as = int32(uint32(G) >> 5)
	if uint32(G) < 256 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn10874(m, as, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	bc = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if bc != 99 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = af + h
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(bd) < uint32(ag) {
		goto a
	}
	ah = af
	ai = ag
	goto A
c:
	if w != 0 {
		K = w
		goto B
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	x = t
	goto f
M:
	m.StepsLeft = b - 1
	be = Fn3407(m, i, h, u, 0)
	a = m.M
	b = m.StepsLeft
	w = be
	goto c
N:
	m.StepsLeft = b - 1
	bf = Fn3408(m, i, h, u, 0)
	a = m.M
	b = m.StepsLeft
	w = bf
	goto c
l:
	w = az
	goto c
O:
	m.StepsLeft = b - 1
	al = Fn3410(m, i, n, aj, u)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		az = t
		goto l
	}
	o = al
	goto P
d:
	az = o
	goto l
Q:
	bh = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(F+as<<2)+84)), base.Ui32(int32(1)<<(uint(G)%32))))
	if E != t {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = 48
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+48))))
	bn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(au)+48)), base.Ui32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+136))
	if bo != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+60))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if aw == -1 {
		goto S
	}
	I = aw
T:
	if uint32(I) <= uint32(av) {
		goto U
	}
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+72))))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+84))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if ay == -1 {
		goto V
	}
	J = ay
W:
	if uint32(ax) < uint32(J) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3485(m, H, j, 29, ax, J)
	a = m.M
	b = m.StepsLeft
e:
	goto d
R:
	bi = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(F+am)+116)), base.Ui32(ar)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	at = bj + n
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61]))) = at
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	if uint32(at) <= uint32(bk<<3) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3683(m, v+4992)
	a = m.M
	b = m.StepsLeft
	goto d
S:
	I = bp
	goto T
U:
	m.StepsLeft = b - 1
	Fn3485(m, H, j, 5, av, I)
	a = m.M
	b = m.StepsLeft
	goto d
V:
	J = bq
	goto W
C:
	base.MemoryFill(m, aA, int32(0), f)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(aB)+248)) = d
	goto F
}
func Fn7424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, k, i, x, y, c, f, z, g, A, B, C, D, E, F, G int32
	var H, I, l, p, J, K, L, N, j, e, O, P, Q, R, q, S int32
	var r, T, s, U, V, W, t, X, Y, Z, u, aa, v, w, ab, ak int32
	var ac, h, al, am, an, ad, ao, ae, ap, aq, af, ag, n int32
	var ah, ai, d, aj int64
	o = 2
	if 1073741824 < uint32(l1) {
		n = o
		goto a
	}
	ah = base.I64_extend_i32_u(l1) * 20
	if base.I32_wrap_i64(int64(uint64(ah)>>32)) != 0 {
		n = o
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	i = Fn1061(m, base.I32_wrap_i64(ah))
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		n = o
		goto a
	}
	if l1 == 0 {
		goto c
	}
	x = l1 & 7
	y = i + l1<<2
	if uint32(l1) < 8 {
		goto e
	}
	c = y
	f = i
	z = l1 & 2147483640
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(f+4))) = g
	A = 24
	*(*int64)(unsafe.Add(a, uint32(c+A))) = d
	B = 16
	*(*int64)(unsafe.Add(a, uint32(c+B))) = d
	C = 8
	*(*int32)(unsafe.Add(a, uint32(f+C))) = g
	*(*int64)(unsafe.Add(a, uint32(c+40))) = d
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c+D))) = d
	*(*int32)(unsafe.Add(a, uint32(f+12))) = g
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = d
	*(*int32)(unsafe.Add(a, uint32(f+B))) = g
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int32)(unsafe.Add(a, uint32(f+20))) = g
	*(*int64)(unsafe.Add(a, uint32(c+88))) = d
	*(*int64)(unsafe.Add(a, uint32(c+80))) = d
	*(*int32)(unsafe.Add(a, uint32(f+A))) = g
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+96))) = d
	*(*int32)(unsafe.Add(a, uint32(f+28))) = g
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	E = f + D
	F = c + 128
	G = z - C
	if G != 0 {
		c = F
		f = E
		z = G
		goto f
	}
	if x == 0 {
		goto c
	}
	H = F
	I = E
g:
	l = H
	p = I
	J = x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l))) = aj
	K = J - 1
	if K != 0 {
		l = l + 16
		p = p + 4
		J = K
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(l1) < 2 {
		goto i
	}
	L = base.I32_clz(l1 - 1)
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(L) | ai&-256 + 256
	if k != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	n = 1
a:
	m.StepsLeft = b
	return n
e:
	H = y
	I = i
	goto g
i:
	L = 32
	goto j
k:
	N = int32(1) << (uint(32-base.I32_wrap_i64(ai)&255) % 32)
	j = k
	e = k + N<<2
	O = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(P) < 2 {
		goto b
	}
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
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ac = w
	h = aa + int32(1)<<(uint(32-ak)%32)<<2 + v<<4
p:
	*(*int32)(unsafe.Add(a, uint32(ac))) = S
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad == 8 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 8
d:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aq) < 2 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af == 8 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	ag = O + 1
	if N != ag {
		j = j + 4
		e = e + 16
		O = ag
		goto m
	}
	goto l
n:
	if q != 0 {
		goto r
	}
	V = 0
s:
	ac = s
	h = q + V<<2 + r<<4
	goto p
r:
	V = int32(1) << (uint(R) % 32)
	goto s
q:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = ao << 3
	if ae == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, int32(8), ap, ae)
	goto d
}
func Fn7645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Z, t, b, h, aa, ab, u, k, n, f, i, ac, v, j, w, x int32
	var o, ad, ae, y, af, ag, z, g, A, l, ah, ai, p, B, q, C int32
	var D, r, s, E, aj, F, G, H, I, J, K, d, e, ak, L, al int32
	var N, am, O, an, P, ao, ap, aq, ar, Q, as, R, at int32
	var S, T, U, V, W, au, X, Y, av int64
	Z = m.G0
	t = 32
	b = Z - t
	m.G0 = b
	S = *(*int64)(unsafe.Add(a, uint32(l1+t)))
	if S&-4294967296 != -523986010112 {
		goto e
	}
f:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8595675
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8595675
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = c - 1
	Fn7638(m, b+4, h, l2)
	a = m.M
	c = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aa == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u&64 != 0 {
		goto k
	}
	k = ab
l:
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u&1024 != 0 {
		goto m
	}
	if uint32(n) < uint32(i) {
		goto b
	}
	ag = base.B2i32(f == -1)
	z = n - i
	if base.B2i32(ag == 0)&base.B2i32(uint32(z) < uint32(f)) != 0 {
		goto b
	}
	if f == -1 {
		goto n
	}
	g = f
o:
	if uint32(g-9) <= 4294967287 {
		goto p
	}
	if k != 0 {
		goto q
	}
	A = 2
r:
	l = i<<1 + A
	if 7 <= uint32(g) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if uint32(g) <= 2 {
		goto g
	}
	p = b + 20
t:
	B = g << 1
	q = B - 2
	C = 14
	if q&C == C {
		goto u
	}
	D = 1
	r = p
	s = l
	E = 0 - (int32(uint32(q)>>(uint(D)%32))+D)&7
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aj)
	F = 1
	G = r + F
	H = s + 2
	I = E + F
	if I != 0 {
		r = G
		s = H
		E = I
		goto v
	}
	J = G
	K = H
w:
	if 14 <= uint32(q) {
		goto x
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	av = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(R)
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(R)
	goto a
e:
	h = base.I32_wrap_i64(S)
	if h != 0 {
		goto i
	}
	goto f
j:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto a
k:
	k = h + 8
	goto l
m:
	if uint32(n) < uint32(i) {
		goto c
	}
	ac = base.B2i32(f == -1)
	v = n - i
	if base.B2i32(ac == 0)&base.B2i32(uint32(v) < uint32(f)) != 0 {
		goto c
	}
	if f == -1 {
		goto y
	}
	j = f
z:
	w = j - 9
	if uint32(w) <= 4294967287 {
		goto A
	}
	if k != 0 {
		goto B
	}
	x = 1
C:
	o = x + i
	if 7 <= uint32(j) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if uint32(w) <= 4294967289 {
		goto h
	}
E:
	if j != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(y)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(y)
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = au
	goto a
y:
	j = v
	goto z
A:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto a
B:
	x = k
	goto C
D:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	if ad == 45 {
		goto H
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ae != 45 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
		goto E
	}
H:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto a
F:
	base.MemoryCopy(m, b+16, o, j)
	goto G
n:
	g = z
	goto o
p:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto a
q:
	A = k
	goto r
s:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if ah == 45 {
		goto I
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	if ai != 45 {
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		p = b + 20
		goto t
	}
I:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto a
u:
	J = p
	K = l
	goto w
x:
	d = J
	e = K
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ak)
	L = 2
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+L))))
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(al)
	N = 4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+N))))
	*(*uint8)(unsafe.Add(a, uint32(d+L))) = uint8(am)
	O = 6
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+O))))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(an)
	P = 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+P))))
	*(*uint8)(unsafe.Add(a, uint32(d+N))) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	*(*uint8)(unsafe.Add(a, uint32(d+O))) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(ar)
	Q = e + 16
	if Q != l+B {
		d = d + P
		e = Q
		goto J
	}
	goto d
	goto d
}
func Fn7715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, bi, aj, ak, bj, I, al, C, bk, bl, bm, bn, bo, am int32
	var J, an, ao, bp, K, bq, l, L, br, bs, bt, bu, bv, ap, v, aq int32
	var bw, bx, ar, as, at, by, au, bz, bA, bB, av, aw, ax, N, bC, O int32
	var bD, bE, d, ay, bF, P, w, bG, az, bH, bI, bJ, bK, bL, bM, Q int32
	var bN, bO, bP, aA, bQ, bR, bS, bT, bU, bV, bW, aB, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, aC, b6, R, b7, b8, b9, ca, cb, cc, aD, aE int32
	var cd, ce, cf, x, cg, q, j, D, ch, S, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, T, U, cs, y, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, aF, aG, V, aH, cC, r, cD, n, W, aI, aJ, cE, k, aK, o int32
	var p, aL, aM, aN, cF, cG, aO, X, cH, cI, cJ, aP, aQ, aR, aS, cK int32
	var aT, cL, cM, cN, E, cO, cP, cQ, aU, aV, i, cR, Y, z, aW, A int32
	var F, cS, Z, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, e, aX, s int32
	var aY, c3, c4, aZ, aa, ab, ac, a0, c5, c6, c7, c8, c9, a1, a2, t int32
	var a3, B, G, da, ad, db, dc, dd, de, df, dg, dh, di, dj, dk, f int32
	var a4, u, a5, dl, dm, a6, ae, af, ag, a7, dn, do, dp, dq, dr, H int32
	var ds, dt, du, dv int32
	var dw, a8, a9, ba, ah, bb, bc, bd, be, bf, bg, bh, ai int64
	g = m.G0
	c = g + -64
	m.G0 = c
	if l1 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	m.G0 = c - -64
	m.StepsLeft = b
	return H
y:
	H = 0
	goto h
x:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(dw)
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = g + -52
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bi
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	I = *(*int32)(unsafe.Add(a, uint32(bj+56)))
	al = *(*int32)(unsafe.Add(a, uint32(I)+828))
	if al != 0 {
		goto z
	}
	C = ak + 72
	bk = *(*int32)(unsafe.Add(a, uint32(I)+656))
	if bk != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bl = Fn6632(m, l0, C, 82, 1)
	a = m.M
	b = m.StepsLeft
	if bl == 0 {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+56)))
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	am = bn
	J = bo
C:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	an = *(*int32)(unsafe.Add(a, uint32(am)+660))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(h))) = g + -28
	if an == 0 {
		aD = J
		goto D
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ao
	bp = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bp)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 1
	K = g + -16
	bq = m.G0
	l = bq - 16
	m.G0 = l
	L = *(*int32)(unsafe.Add(a, uint32(g+-20)))
	if L == ao {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+72))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+56)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if L != bu {
		goto l
	}
	m.StepsLeft = b - 1
	bv = Fn5435(m, l0, K)
	a = m.M
	b = m.StepsLeft
	N = bv
E:
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + -40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bC
	if N == 0 {
		goto m
	}
	O = g + -32
	bD = 25530944
	bE = m.G0
	d = bE - 48
	m.G0 = d
	ay = 1
	bF = *(*int32)(unsafe.Add(a, _consts[63]))
	if bF == 0 {
		R = ay
		goto n
	}
	P = d + 44
	w = bD
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bG
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = az
	m.StepsLeft = b - 1
	bH = Fn1091(m, l0, d+12, P)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto G
	}
H:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
I:
	R = 0
n:
	m.G0 = d + 48
	if R == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	b7 = Fn5494(m, l0, O, 25532416)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		goto J
	}
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
B:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = cc
D:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(h))) = g + -40
	H = aE
	goto h
o:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	aH = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	cC = 25532840
	r = g + -16
	cD = m.G0
	n = cD - 16
	m.G0 = n
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aI == aH {
		goto K
	}
	k = aI
L:
	switch k {
	case 0, 9, 10, 11:
		goto M
	case 1:
		goto N
	case 2, 3, 4:
		o = 0
		p = k
		goto a
	case 5, 6, 7:
		goto O
	default:
	case 13, 14, 15:
		goto P
	case 17, 18, 19:
		goto Q
	case 21, 22, 23:
		goto R
	case 25, 26, 27:
		aK = k
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(h))) = g + -40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	aG = g + -32
	goto o
J:
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(cd+56)))
	x = cf + 828
	cg = m.G0
	q = cg - 16
	m.G0 = q
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	if j == 0 {
		goto e
	}
	D = j & -1048576
	ch = *(*int32)(unsafe.Add(a, uint32(D)))
	if ch != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(D)+32))
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)+8))))
	if ci == 0 {
		goto e
	}
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(cj)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto e
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if ck == 1 {
		goto S
	}
T:
	cp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, cp, j, cr)
	a = m.M
	b = m.StepsLeft
e:
	T = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	if T == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(T&-1048576)))
	if U == 0 {
		goto q
	}
	if j != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = x
	m.StepsLeft = b - 1
	Fn1422(m, U, U+128, q+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = q + 16
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(C)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+56)))
	aF = *(*int32)(unsafe.Add(a, uint32(cB)+828))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(h))) = g + -40
	if aF == 0 {
		goto y
	}
	aG = g + -32
	goto o
A:
	am = I
	J = g + -52
	goto C
W:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ap == 45 {
		goto X
	}
	v = ap
Y:
	if base.B2i32(28 <= uint32(v))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(v)%32))&1 == 0) != 0 {
		goto W
	}
	aq = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bx = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[53])))
	m.StepsLeft = b - 1
	ar = Fn5881(m, l0, 25377512, bw, L, bx, aq)
	a = m.M
	b = m.StepsLeft
	as = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ar
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = at
	if ar != 0 {
		goto Z
	}
	av = aq
	aw = at
	ax = as
aa:
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	N = av
	goto E
X:
	v = 2
	goto Y
Z:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	au = 0
	m.StepsLeft = b - 1
	bz = Fn1633(m, l0, v, base.B2i32(by != au), l+12, au)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = bz
	aw = bB
	ax = bA
	goto aa
ab:
	R = ay
	goto n
r:
	aC = w + 20
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b6 != 0 {
		w = aC
		goto F
	}
	goto ab
ac:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bZ
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(aB) | -498216206336
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(w+14))))
	m.StepsLeft = b - 1
	b1 = Fn6838(m, l0, O, P, d+24, b0&64511)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	if b1 != 0 {
		goto r
	}
	goto I
G:
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+45)))
	if bO == 0 {
		goto ad
	}
ae:
	if bM&-33554432 != -1610612736 {
		goto s
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[9])))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+184))
	if Q != bU {
		goto s
	}
t:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	goto r
s:
	m.StepsLeft = b - 1
	aB = Fn1092(m, l0, w, P)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto ac
	}
	goto H
ad:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[9])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aA)+1832))
	if Q == bQ {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+1900))
	if Q == bR {
		goto t
	}
	goto ae
S:
	cl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+68))
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn+172)))
	if cm != co {
		goto e
	}
	goto T
q:
	if j == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = x
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if ct != 1 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)+156))
	if x == cu {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1413(m, y+128, q+12)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	cs = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if cs != 0 {
		goto b
	}
	goto V
af:
	*(*int32)(unsafe.Add(a, uint32(y)+156)) = 0
	goto b
ag:
	if i == 0 {
		H = V
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int64)(unsafe.Add(a, uint32(cR+16)))
	if a8&-4294967296 != -523986010112 {
		goto ah
	}
	Y = 0
ai:
	if Y != 0 {
		goto aj
	}
	a9 = -532575944704
ak:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a9
	z = 0
	aW = i + 16
	ba = *(*int64)(unsafe.Add(a, uint32(aW)))
	if uint64(ba) < 18446743571198377984 {
		goto f
	}
	A = base.I32_wrap_i64(ba)
	F = A & -1048576
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if cS != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(F)+32))
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)+8))))
	if cT == 0 {
		goto f
	}
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(cU)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto f
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if cV == 1 {
		goto al
	}
am:
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, c0, A, c2)
	a = m.M
	b = m.StepsLeft
f:
	ah = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(aW))) = ah
	if uint64(ah) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ah)&-1048576)))
	if e == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aX != i {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(z) < uint32(s) {
		goto an
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aZ = c4 + s
	if uint32(aZ) < uint32(z) {
		goto i
	}
	aa = 1
	ab = aZ
ao:
	if uint32(z) < uint32(s) {
		goto ap
	}
	ac = s
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ac
	if uint32(aa) < uint32(ab) {
		goto ar
	}
	a0 = aa
as:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = a0 - ac
at:
	a1 = 48
	bb = -541165879296
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int64)(unsafe.Add(a, uint32(a2+a1)))
	if bc&-4294967296 == -523986010112 {
		goto au
	}
	bd = base.I64_extend8_s(bc)&4294967295 | bb
av:
	*(*int64)(unsafe.Add(a, uint32(i+a1))) = bd
	be = -489626271744
	bf = *(*int64)(unsafe.Add(a, uint32(a2+24)))
	if bf&-4294967296 == -523986010112 {
		goto aw
	}
	bg = bf&4294967295 | be
ax:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bg
	t = 1
	a3 = i + 24
	bh = *(*int64)(unsafe.Add(a, uint32(a3)))
	if uint64(bh) < 18446743571198377984 {
		goto g
	}
	B = base.I32_wrap_i64(bh)
	G = B & -1048576
	da = *(*int32)(unsafe.Add(a, uint32(G)))
	if da != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)+32))
	db = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)+8))))
	if db == 0 {
		goto g
	}
	dc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(B)>>6)&16380-192)))))
	if int32(uint32(dc)>>(uint(int32(uint32(B)>>3))%32))&1 != 0 {
		goto g
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if dd == 1 {
		goto ay
	}
az:
	di = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(B&-4096)+4)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, di, B, dk)
	a = m.M
	b = m.StepsLeft
g:
	ai = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = ai
	if uint64(ai) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ai)&-1048576)))
	if f == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if a4 != i {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(t) < uint32(u) {
		goto aA
	}
	dm = *(*int32)(unsafe.Add(a, uint32(f)+196))
	a6 = dm + u
	if uint32(a6) < uint32(t) {
		goto j
	}
	ae = 2
	af = a6
aB:
	if uint32(t) < uint32(u) {
		goto aC
	}
	ag = u
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ag
	if uint32(ae) < uint32(af) {
		goto aE
	}
	a7 = ae
aF:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = a7 - ag
aG:
	*(*int64)(unsafe.Add(a, uint32(i+40))) = -541165879296
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(i) | -498216206336
	H = t
	goto h
a:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[64]))
	if aM == aL {
		X = aL
		goto u
	}
	aN = 0
	cF = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	if cF == aN {
		X = aN
		goto u
	}
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if cG&128 != 0 {
		goto aH
	}
	aO = 1
aI:
	X = aO
u:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	aP = Fn5881(m, l0, cC, cH, cI, o, cJ)
	a = m.M
	b = m.StepsLeft
	aQ = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aP
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aR
	if aP != 0 {
		goto aJ
	}
	aU = aR
	aV = aQ
	i = V
aK:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	m.G0 = n + 16
	goto ag
O:
	o = 2
	p = k
	goto a
p:
	o = 16
	p = aK
	goto a
K:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if 16 < uint32(aJ) {
		aK = 25
		goto p
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[57]))))
	k = cE
	goto L
R:
	o = 12
	p = k
	goto a
Q:
	o = 8
	p = k
	goto a
N:
	o = 7
	p = k
	goto a
P:
	o = 6
	p = k
	goto a
M:
	o = 4
	p = k
	goto a
aH:
	aO = 2
	goto aI
aJ:
	aS = 1
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if cK != 0 {
		E = aS
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, _consts[64]))
	if aT == 0 {
		goto v
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	if cL == 0 {
		goto v
	}
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if cM&16 == 0 {
		E = aS
		goto k
	}
v:
	if W == 0 {
		goto aL
	}
	cN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	E = cN & 1
k:
	m.StepsLeft = b - 1
	cO = Fn1633(m, l0, (p+X)&255, E, n+12, W)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aU = cQ
	aV = cP
	i = cO
	goto aK
aL:
	E = 0
	goto k
ah:
	Y = base.I32_wrap_i64(a8)
	goto ai
aj:
	a9 = base.I64_extend_i32_u(Y) | -498216206336
	goto ak
al:
	cW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+68))
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+172)))
	if cX != cZ {
		goto f
	}
	goto am
aM:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto at
i:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if c5 != 1 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if c6 != 0 {
		goto c
	}
	if aX != 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = i
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(c8) < uint32(c9) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
an:
	aY = 1
	if uint32(aY) < uint32(s) {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aa = aY
	ab = c3 + s
	goto ao
ap:
	ac = z
	goto aq
ar:
	a0 = ab
	goto as
aN:
	m.StepsLeft = b - 1
	c7 = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if c7 == 0 {
		goto aM
	}
	goto aO
au:
	bd = bb
	goto av
aw:
	bg = be
	goto ax
ay:
	de = *(*int32)(unsafe.Add(a, uint32(G)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+68))
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg+172)))
	if df != dh {
		goto g
	}
	goto az
aP:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aG
j:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if dn != 1 {
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if do != 0 {
		goto d
	}
	if a4 != 0 {
		goto aQ
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = i
	dq = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(dq) < uint32(dr) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto d
aA:
	a5 = 2
	if uint32(a5) < uint32(u) {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ae = a5
	af = dl + u
	goto aB
aC:
	ag = t
	goto aD
aE:
	a7 = af
	goto aF
aQ:
	m.StepsLeft = b - 1
	dp = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		goto aP
	}
	goto w
	goto w
}
func Fn7931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, au, b, C, D, E, av, F, aw, ax, G, ay, H, I, az, J int32
	var K, L, N, aA, aB, aC, O, aD, aE, aF, P, Q, R, S, l, q int32
	var aG, r, T, s, aH, d, U, V, aI, t, W, n, X, aJ, aK, Y int32
	var aL, Z, aa, g int32
	var aM, e, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW float64
	var ab, ac, ad, ae, i, u, af, ag, j, v, w, h, x, ah, ai, aj int64
	var o, p, y, ak, aX, aY, k, al, am, z, an, ao, ap, f, aq, ar int64
	var aZ, A, a0, as, at int64
	_ = aI
	B = 0
	au = m.G0
	b = au - 144
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(C-8)))
	E = *(*int32)(unsafe.Add(a, uint32(D+24)))
	aM = *(*float64)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if av != 0 {
		goto e
	}
	F = 8637704
f:
	m.StepsLeft = c - 1
	aw = Fn7920(m, l0, F, b+128)
	a = m.M
	c = m.StepsLeft
	if aw == 0 {
		g = B
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 4294967299
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(ax) < 2 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(G)+8))
	ac = ab & -4294967296
	if ac == -523986010112 {
		goto b
	}
	if ac != -498216206336 {
		goto g
	}
	J = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = base.I32_wrap_i64(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if K == 0 {
		Z = L
		aa = J
		goto c
	}
	N = 11
	m.StepsLeft = c - 1
	aA = Fn8059(m, l0, l1, b+24, 1, N, N, 8, b+112)
	a = m.M
	c = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	O = 0
	if aA == O {
		g = O
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	P = aD
	Q = aE
	R = aF
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+136))
	l = S - E
	if base.B2i32(l < S) == base.B2i32(0 < E) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return g
e:
	F = C
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	g = 0
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 34359738379
	P = 11
	Q = 1
	R = 3
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	m.StepsLeft = c - 1
	ay = Fn6542(m, l0, G+8, b+96)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	if l1 != 0 {
		goto j
	}
	H = 8520143
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = 8440396
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b, 2)
	a = m.M
	c = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if I != 0 {
		goto l
	}
m:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = az
	aa = l0 + 12
	goto c
j:
	H = 8481507
	goto k
l:
	m.StepsLeft = c - 1
	Fn1062(m, I)
	a = m.M
	c = m.StepsLeft
	goto m
d:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ad = base.I64_trunc_sat_f64_s(aM)
	ae = *(*int64)(unsafe.Add(a, uint32(b)+128))
	i = ae - ad
	q = base.B2i32(0 < ad) ^ base.B2i32(i < ae)
	if l < 0 {
		goto n
	}
	if q != 0 {
		goto d
	}
	r = l
	j = i
o:
	T = 96
	s = b + T
	aH = m.G0
	d = aH - T
	m.G0 = d
	U = P - 5
	if 7 <= uint32(U) {
		goto p
	}
	v = *(*int64)(unsafe.Add(a, uint32(U<<3)+uint32(_consts[67])))
	w = base.I64_extend_i32_u(Q)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = v * w
	h = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(int64(uint64(v)>>(uint(h)%64))*w+int64(uint64(v&4227857385*w)>>(uint(h)%64))) >> (uint(h) % 64))
	x = 1000000000
	ah = j * x
	ai = ah + base.I64_extend_i32_s(r)
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(ah))) + (base.I64_extend_i32_s(r>>31) + j>>63&-1000000000 + int64(uint64(int64(uint64(j)>>(uint(h)%64))*x+int64(uint64(j&4294967295*x)>>(uint(h)%64)))>>(uint(h)%64)))
	V = d - -64
	m.StepsLeft = c - 1
	Fn8051(m, V, d, d+16, R)
	a = m.M
	c = m.StepsLeft
	aj = 0
	o = *(*int64)(unsafe.Add(a, uint32(d)+16))
	p = *(*int64)(unsafe.Add(a, uint32(d)+64))
	y = o * p
	if y != aj {
		goto q
	}
	ak = aj
r:
	aX = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aY = *(*int64)(unsafe.Add(a, uint32(d)+72))
	k = 32
	al = int64(uint64(o) >> (uint(k) % 64))
	am = int64(uint64(p) >> (uint(k) % 64))
	z = 4294967295
	an = o & z
	ao = p & z
	ap = int64(uint64(an*ao)>>(uint(k)%64)) + an*am
	f = aX*p + o*aY + al*am + int64(uint64(ap)>>(uint(k)%64)) + int64(uint64(ao*al+ap&z)>>(uint(k)%64))
	aI = base.B2i32(f < 0)
	if f < 0 {
		goto s
	}
	aq = f
t:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aq
	if f < 0 {
		goto u
	}
	ar = y
v:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 1000000000
	m.StepsLeft = c - 1
	Fn4374(m, V, d+48, d+32)
	a = m.M
	c = m.StepsLeft
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+64))
	A = f >> 63
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+80))
	as = A ^ a0 - A
	t = base.I32_wrap_i64(as)
	if t < 0 {
		goto w
	}
	W = t
x:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = W
	at = 63
	*(*int64)(unsafe.Add(a, uint32(s))) = A ^ aZ + int64(uint64(f)>>(uint(at)%64)) + as<<32>>(uint(at)%64)
	m.G0 = d + 96
	n = 0
	X = b + 16
	base.MemoryFill(m, X, n, int32(80))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m.StepsLeft = c - 1
	aK = Fn7825(m, l0, s, aJ, X)
	a = m.M
	c = m.StepsLeft
	if aK == n {
		g = n
		goto a
	}
	if l1 == 0 {
		goto y
	}
z:
	m.StepsLeft = c - 1
	Y = Fn7832(m, l0, b+16)
	a = m.M
	c = m.StepsLeft
	if Y == 0 {
		g = n
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(aL-16))) = base.I64_extend_i32_u(Y) | -498216206336
	g = 1
	goto a
n:
	u = i - 1
	aG = base.B2i32(i <= u)
	if q|aG != 0 {
		goto d
	}
	if i <= u {
		goto A
	}
	af = u
B:
	if q != 0 {
		goto C
	}
	ag = af
D:
	r = l + 1000000000
	j = ag
	goto o
A:
	af = 0
	goto B
C:
	ag = -1
	goto D
p:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ak = -1
	goto r
s:
	aq = ak - f
	goto t
u:
	ar = 0 - y
	goto v
w:
	W = t + 1000000000
	goto x
y:
	e = float64(0)
	aN = *(*float64)(unsafe.Add(a, uint32(b)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+88)) = base.F64_sub(e, aN)
	aO = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_sub(e, aO)
	aP = *(*float64)(unsafe.Add(a, uint32(b)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = base.F64_sub(e, aP)
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_sub(e, aQ)
	aR = *(*float64)(unsafe.Add(a, uint32(b)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_sub(e, aR)
	aS = *(*float64)(unsafe.Add(a, uint32(b)+48))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_sub(e, aS)
	aT = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = base.F64_sub(e, aT)
	aU = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_sub(e, aU)
	aV = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_sub(e, aV)
	aW = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_sub(e, aW)
	goto z
}
func Fn8295(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, t, u, v, w, ay, az, x, d, aA, y, z, aB, aC, aD, A int32
	var e, aE, aF, B, C, aG, aH, D, f, aI, E, F, aJ, aK, G, g int32
	var H, I, aL, aM, J, K, c, L, N, O, P, aN, aO, aP, Q, h int32
	var aQ, R, S, aR, aS, aT, T, i, aU, aV, U, V, aW, aX, W, j int32
	var aY, aZ, X, Y, a0, a1, Z, k, a2, a3, aa, ab, a4, a5, ac, l int32
	var a6, ad, ae, a7, a8, a9, n, af, ba, bb, bc, bd, ag, o, ah, ai int32
	var aj, ak, be, bf, bg, al, p, am, an, bh, bi, bj, ao, q, ap, bk int32
	var bl, bm, bn, aq, r, ar, as, at, au, bo, bp, bq, av, s, aw, ax int32
	var br, bs, bt int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) <= 9999 {
		t = base.I32_div_u_s(b&65535, int32(1000))
		u = t + 48
		v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		ay = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if ay == 1 {
			*(*uint8)(unsafe.Add(a, uint32(v+w))) = uint8(u)
		} else {
			*(*uint16)(unsafe.Add(a, uint32(w+v<<1))) = uint16(u)
		}
		az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		x = 1
		d = az + x
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
		aA = base.I32_div_u_s((b-t*1000)&65535, int32(100))
		y = aA | 48
		z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		aB = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if aB == x {
			*(*uint8)(unsafe.Add(a, uint32(d+z))) = uint8(y)
		} else {
			aC = y & 255
			*(*uint16)(unsafe.Add(a, uint32(z+d<<1))) = uint16(aC)
		}
		aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		A = 1
		e = aD + A
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
		aE = base.I32_rem_u_s(b&65535, int32(100))
		aF = base.I32_div_u_s(aE, int32(10))
		B = aF | 48
		C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if aG == A {
			*(*uint8)(unsafe.Add(a, uint32(e+C))) = uint8(B)
		} else {
			*(*uint16)(unsafe.Add(a, uint32(C+e<<1))) = uint16(B)
		}
		aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		D = 1
		f = aH + D
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		aI = base.I32_rem_u_s(b&65535, int32(10))
		E = aI | 48
		F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		aJ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if aJ == D {
			*(*uint8)(unsafe.Add(a, uint32(f+F))) = uint8(E)
		} else {
			*(*uint16)(unsafe.Add(a, uint32(F+f<<1))) = uint16(E)
		}
		aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		G = aK + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
		n = G
	} else {
		if b < 0 {
			g = 45
		} else {
			g = 43
		}
		H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		aL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if aL == 1 {
			*(*uint8)(unsafe.Add(a, uint32(H+I))) = uint8(g)
		} else {
			*(*uint16)(unsafe.Add(a, uint32(I+H<<1))) = uint16(g)
		}
		aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		J = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aM + J
		K = b >> 31
		c = b ^ K - K
		L = base.I32_div_u_s(c, int32(100000))
		N = L + 48
		O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		aN = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if aN == J {
			*(*uint8)(unsafe.Add(a, uint32(O+P))) = uint8(N)
		} else {
			aO = N & 255
			*(*uint16)(unsafe.Add(a, uint32(P+O<<1))) = uint16(aO)
		}
		aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Q = 1
		h = aP + Q
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
		aQ = base.I32_div_u_s(c-L*100000, int32(10000))
		R = aQ | 48
		S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		aR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if aR == Q {
			*(*uint8)(unsafe.Add(a, uint32(h+S))) = uint8(R)
		} else {
			aS = R & 255
			*(*uint16)(unsafe.Add(a, uint32(S+h<<1))) = uint16(aS)
		}
		aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		T = 1
		i = aT + T
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
		aU = base.I32_rem_u_s(c, int32(10000))
		aV = base.I32_div_u_s(aU, int32(1000))
		U = aV + 48
		V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		aW = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if aW == T {
			*(*uint8)(unsafe.Add(a, uint32(i+V))) = uint8(U)
		} else {
			*(*uint16)(unsafe.Add(a, uint32(V+i<<1))) = uint16(U)
		}
		aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		W = 1
		j = aX + W
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
		aY = base.I32_rem_u_s(c, int32(1000))
		aZ = base.I32_div_u_s(aY, int32(100))
		X = aZ | 48
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		a0 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if a0 == W {
			*(*uint8)(unsafe.Add(a, uint32(j+Y))) = uint8(X)
		} else {
			*(*uint16)(unsafe.Add(a, uint32(Y+j<<1))) = uint16(X)
		}
		a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Z = 1
		k = a1 + Z
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
		a2 = base.I32_rem_u_s(c, int32(100))
		a3 = base.I32_div_u_s(a2, int32(10))
		aa = a3 | 48
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		a4 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if a4 == Z {
			*(*uint8)(unsafe.Add(a, uint32(k+ab))) = uint8(aa)
		} else {
			*(*uint16)(unsafe.Add(a, uint32(ab+k<<1))) = uint16(aa)
		}
		a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		ac = 1
		l = a5 + ac
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
		a6 = base.I32_rem_u_s(c, int32(10))
		ad = a6 | 48
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		a7 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		if a7 == ac {
			*(*uint8)(unsafe.Add(a, uint32(l+ae))) = uint8(ad)
		} else {
			*(*uint16)(unsafe.Add(a, uint32(ae+l<<1))) = uint16(ad)
		}
		a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a8 + 1
		a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = a9
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ba == 1 {
		bb = 45
		*(*uint8)(unsafe.Add(a, uint32(af+n))) = uint8(bb)
	} else {
		bc = 45
		*(*uint16)(unsafe.Add(a, uint32(af+n<<1))) = uint16(bc)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = 1
	o = bd + ag
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = base.I32_div_s(ah, int32(10))
	aj = ai + 48
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if be == ag {
		*(*uint8)(unsafe.Add(a, uint32(o+ak))) = uint8(aj)
	} else {
		bf = aj & 255
		*(*uint16)(unsafe.Add(a, uint32(ak+o<<1))) = uint16(bf)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = 1
	p = bg + al
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	am = ah - ai*10 + 48
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bh == al {
		*(*uint8)(unsafe.Add(a, uint32(p+an))) = uint8(am)
	} else {
		bi = am & 255
		*(*uint16)(unsafe.Add(a, uint32(an+p<<1))) = uint16(bi)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = 1
	q = bj + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bk == ao {
		bl = 45
		*(*uint8)(unsafe.Add(a, uint32(ap+q))) = uint8(bl)
	} else {
		bm = 45
		*(*uint16)(unsafe.Add(a, uint32(ap+q<<1))) = uint16(bm)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = 1
	r = bn + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = base.I32_div_s(ar, int32(10))
	at = as + 48
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bo == aq {
		*(*uint8)(unsafe.Add(a, uint32(au+r))) = uint8(at)
	} else {
		bp = at & 255
		*(*uint16)(unsafe.Add(a, uint32(au+r<<1))) = uint16(bp)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = 1
	s = bq + av
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	aw = ar - as*10 + 48
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if br == av {
		*(*uint8)(unsafe.Add(a, uint32(s+ax))) = uint8(aw)
	} else {
		bs = aw & 255
		*(*uint16)(unsafe.Add(a, uint32(ax+s<<1))) = uint16(bs)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bt + 1
	return
}
func Fn8299(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, l, E, as, h, i, at, au, av, aw, F, ax, G, ay, az, aA int32
	var aB, aC, aD, H, I, J, K, L, s, N, c, O, f, aE, aF, aG int32
	var aH, P, aI, aJ, aK, aL, aM, Q, t, n, R, S, T, u, v, aN int32
	var U, w, V, o, aO, aP, aQ, W, aR, aS, aT, aU, X, aV, aW, aX int32
	var Y, p, Z, aY, j, k, aZ, a0, a1, a2, aa, a3, ab, a4, a5, a6 int32
	var a7, a8, a9, ac, ad, ae, af, x, ba, y, ag, d, ah, g, bb, bc int32
	var bd, be, ai, bf, bg, bh, bi, bj, aj, z, q, ak, al, am, A, B int32
	var bk, an, C, ao, r, bl, bm, bn, ap, bo, bp, bq, br, aq, bs, bt int32
	var ar, bu, e int32
	D = 1
	switch l2 {
	case 0:
		goto g
	case 1:
		goto d
	case 2:
		e = D
		goto a
	case 3:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8592628
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return e
h:
	if base.B2i32(l1&240 == 0) == 0 {
		goto j
	}
	p = l0 + 4
	Z = base.I32_wrap_i64(l1) & 15 << 2
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
	j = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[69])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aZ == 1 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a7-k) <= 6 {
		goto n
	}
	ac = k
o:
	ad = ac + 7
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad
	if uint32(ad) < uint32(k) {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ae != 0 {
		goto p
	}
	af = 2
q:
	x = k<<1 + af
	ba = 61
	*(*uint16)(unsafe.Add(a, uint32(x)+12)) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 6357091
	*(*int64)(unsafe.Add(a, uint32(x))) = 12666876465315931
r:
	y = 0
	ag = j + aY
	d = ag - j
	ah = l0 + 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bb == 1 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bh-g) < uint32(d) {
		goto t
	}
	aj = g
u:
	z = aj + d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	if uint32(z) < uint32(g) {
		goto v
	}
	if j != 0 {
		goto w
	}
	q = 1
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak != 0 {
		goto y
	}
	al = 2
z:
	am = g<<1 + al
	if uint32(d) <= 15 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn315(m, q, d, am, z-g)
	a = m.M
	b = m.StepsLeft
b:
	C = 1
e:
	if C == 0 {
		e = y
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bl == 1 {
		goto B
	}
	if r == ao {
		goto C
	}
	aq = r
D:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bt = 93
	*(*uint16)(unsafe.Add(a, uint32(bs+aq<<1))) = uint16(bt)
E:
	ar = 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bu + ar
	e = ar
	goto a
d:
	if base.B2i32(l1&240 == 0) == 0 {
		goto l
	}
	l = l0 + 4
	E = base.I32_wrap_i64(l1) & 15 << 2
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[69])))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if at == 1 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aB-i) <= 5 {
		goto G
	}
	H = i
H:
	I = H + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	if uint32(I) < uint32(i) {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J != 0 {
		goto I
	}
	K = 2
J:
	L = i<<1 + K
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 3997793
	*(*int64)(unsafe.Add(a, uint32(L))) = 27866215975551067
K:
	s = 0
	N = h + as
	c = N - h
	O = l0 + 4
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aE == 1 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aK-f) < uint32(c) {
		goto M
	}
	Q = f
N:
	t = Q + c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	if uint32(t) < uint32(f) {
		goto O
	}
	if h != 0 {
		goto P
	}
	n = 1
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R != 0 {
		goto R
	}
	S = 2
S:
	T = f<<1 + S
	if uint32(c) <= 15 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn315(m, n, c, T, t-f)
	a = m.M
	b = m.StepsLeft
c:
	w = 1
f:
	if w == 0 {
		e = s
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aO == 1 {
		goto U
	}
	if o == V {
		goto V
	}
	X = o
W:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = 93
	*(*uint16)(unsafe.Add(a, uint32(aV+X<<1))) = uint16(aW)
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aX + Y
	m.StepsLeft = b
	return Y
g:
	if l1&255 == 0 {
		e = D
		goto a
	}
	goto d
F:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(au) < uint32(i+6) {
		goto Y
	}
	F = i
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = F + ax
	ay = int32(*(*uint16)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aA + 6
	goto K
Y:
	m.StepsLeft = b - 1
	av = Fn1105(m, l, 6)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		F = aw
		goto Z
	}
	m.StepsLeft = b
	return 0
G:
	m.StepsLeft = b - 1
	aC = Fn1106(m, l, 6)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		H = aD
		goto H
	}
	m.StepsLeft = b
	return 0
I:
	K = J
	goto J
O:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aF) < uint32(c+f) {
		goto aa
	}
	P = f
ab:
	if c != 0 {
		goto ac
	}
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aJ + c
	goto c
aa:
	m.StepsLeft = b - 1
	aG = Fn1105(m, O, c)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		P = aH
		goto ab
	}
	w = 0
	goto f
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, aI+P, h, c)
	goto ad
M:
	m.StepsLeft = b - 1
	aL = Fn1106(m, O, c)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Q = aM
		goto N
	}
	w = 0
	goto f
P:
	n = h
	goto Q
R:
	S = R
	goto S
T:
	if h == N {
		goto c
	}
	u = T
	v = n
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aN)
	U = v + 1
	if uint32(U) < uint32(c+n) {
		u = u + 2
		v = U
		goto ae
	}
	goto c
U:
	if o == V {
		goto af
	}
	W = o
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aS = 93
	*(*uint8)(unsafe.Add(a, uint32(W+aR))) = uint8(aS)
	goto X
af:
	m.StepsLeft = b - 1
	aP = Fn1105(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		e = s
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = aQ
	goto ag
V:
	m.StepsLeft = b - 1
	aT = Fn1106(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		e = s
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = aU
	goto W
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(a0) < uint32(k+7) {
		goto ah
	}
	aa = k
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = aa + a3
	a4 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(ab)+3)) = a4
	a5 = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a6 + 7
	goto r
ah:
	m.StepsLeft = b - 1
	a1 = Fn1105(m, p, 7)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aa = a2
		goto ai
	}
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	a8 = Fn1106(m, p, 7)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		ac = a9
		goto o
	}
	m.StepsLeft = b
	return 0
p:
	af = ae
	goto q
v:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bc) < uint32(d+g) {
		goto aj
	}
	ai = g
ak:
	if d != 0 {
		goto al
	}
am:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bg + d
	goto b
aj:
	m.StepsLeft = b - 1
	bd = Fn1105(m, ah, d)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		ai = be
		goto ak
	}
	C = 0
	goto e
al:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, bf+ai, j, d)
	goto am
t:
	m.StepsLeft = b - 1
	bi = Fn1106(m, ah, d)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aj = bj
		goto u
	}
	C = 0
	goto e
w:
	q = j
	goto x
y:
	al = ak
	goto z
A:
	if j == ag {
		goto b
	}
	A = am
	B = q
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bk)
	an = B + 1
	if uint32(an) < uint32(d+q) {
		A = A + 2
		B = an
		goto an
	}
	goto b
B:
	if r == ao {
		goto ao
	}
	ap = r
ap:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bp = 93
	*(*uint8)(unsafe.Add(a, uint32(ap+bo))) = uint8(bp)
	goto E
ao:
	m.StepsLeft = b - 1
	bm = Fn1105(m, p, 1)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		e = y
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = bn
	goto ap
C:
	m.StepsLeft = b - 1
	bq = Fn1106(m, p, 1)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		e = y
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = br
	goto D
}
func Fn8749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, e, x, f, q, r, ab, c, ac, g, h, k, y, ad, z int32
	var ae, af, l, ag, A, n, ah, B, ai, C, aj, ak, D, al, am, i int32
	var an, E, ao, F, ap, G, aq, H, ar, I, s, J, as, at, K, au int32
	var av, L, aw, N, ax, O, ay, az, P, aA, j, aB, aC, Q, aD, R int32
	var aE, S, T, U, V, t, aF, W, u, o, X, aG, Y, Z, aa, aH int32
	var p, aI, aJ, d int32
	_ = at
	v = 0
	w = m.G0
	e = w + -64
	m.G0 = e
	if base.B2i32(l1 == v)|base.B2i32(l3 == v) != 0 {
		d = l0
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if x&17 != 0 {
		d = l0
		goto a
	}
	f = l1 + l2<<1
	if l3 < 0 {
		goto i
	}
	c = l3
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = base.I32_extend16_s(x)
	if g < 0 {
		goto k
	}
	h = g >> 5
l:
	k = g & 2
	y = g & 8
	if y != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto m
	}
	z = ad
n:
	if z-h < c {
		goto b
	}
	if g&4 != 0 {
		goto o
	}
p:
	l = c + h
	if 4 < c {
		u = g
		o = l
		X = k
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto q
	}
	A = ag
r:
	n = h<<1 + A
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ah)
	if c < 2 {
		goto c
	}
	B = 2
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	*(*uint16)(unsafe.Add(a, uint32(n+B))) = uint16(ai)
	if c == B {
		goto c
	}
	C = 4
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	*(*uint16)(unsafe.Add(a, uint32(n+C))) = uint16(aj)
	if c != C {
		goto c
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	*(*uint16)(unsafe.Add(a, uint32(n+6))) = uint16(ak)
c:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if l <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	am = D | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(am)
	d = l0
a:
	m.G0 = e - -64
	m.StepsLeft = b
	return d
i:
	q = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + 2
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(q+f))))
	if ab != 0 {
		q = r
		goto t
	}
	if r == 2 {
		d = l0
		goto a
	}
	c = (r - 2) >> 1
	goto j
k:
	h = ac
	goto l
g:
	if c <= 0 {
		p = u
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 0 {
		goto u
	}
	Y = aG
v:
	Z = h<<1 + Y
	if f == Z {
		p = u
		goto h
	}
	aa = c << 1
	if aa != 0 {
		goto w
	}
x:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	p = aH
h:
	if o <= 1023 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	aJ = p | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aJ)
	d = l0
	goto a
b:
	i = c + h
	if base.B2i32(c < 0) != base.B2i32(i < h) {
		goto z
	}
	if y != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g&4 != 0 {
		goto A
	}
	I = 1
B:
	if I == 0 {
		goto d
	}
	if k != 0 {
		goto C
	}
	s = H
D:
	J = 1
	if base.B2i32(uint32(f+c<<(uint(J)%32)) <= uint32(s))|base.B2i32(uint32(s+h<<(uint(J)%32)) <= uint32(f)) != 0 {
		goto d
	}
	as = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	m.StepsLeft = b - 1
	at = Fn8749(m, e, f, 0, c)
	a = m.M
	b = m.StepsLeft
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if K&1 != 0 {
		goto E
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if K&2 != 0 {
		goto F
	}
	P = az
G:
	m.StepsLeft = b - 1
	aA = Fn8749(m, l0, P, 0, c)
	a = m.M
	b = m.StepsLeft
	j = aA
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aB&4 == 0 {
		d = j
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = aC - 4
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aD - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		d = j
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = aE - 4
	if S == 25542640 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	d = j
	goto a
m:
	z = 29
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae-4)))
	if af != 1 {
		goto b
	}
	goto p
q:
	A = l0 + 6
	goto r
s:
	al = D&31 | l<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(al)
	d = l0
	goto a
z:
	if g&4 == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = an - 4
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ao - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = ap - 4
	if G == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
e:
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aq)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	d = l0
	goto a
d:
	T = 2147483637
	U = i>>2 + 128
	if T-i < U {
		goto I
	}
	V = U + i
J:
	t = 0
	m.StepsLeft = b - 1
	aF = Fn8754(m, l0, i, V, 1, t, t)
	a = m.M
	b = m.StepsLeft
	if aF == t {
		d = l0
		goto a
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	u = W
	o = i
	X = W & 2
	goto g
A:
	ar = *(*int32)(unsafe.Add(a, uint32(H-4)))
	I = base.B2i32(ar == 1)
	goto B
C:
	s = l0 + 6
	goto D
E:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if au&4 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = av - 4
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aw - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = ax - 4
	if O == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
f:
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ay)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	j = l0
	goto H
F:
	P = w + -58
	goto G
I:
	V = T
	goto J
u:
	Y = l0 + 6
	goto v
w:
	base.MemoryCopy(m, Z, f, aa)
	goto x
y:
	aI = p&31 | o<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aI)
	d = l0
	goto a
}
func Fn8754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, f, p, y, q, o, c, d, z, Z, aa, ab, A, ac, B, ad int32
	var C, ae, r, af, D, ag, E, ah, F, ai, i, G, aj, j, H, ak int32
	var s, e, I, t, J, u, K, L, N, k, v, g, O, w, h, P int32
	var al, Q, am, x, R, an, ao, l, ap, S, T, U, V, aq, W, ar int32
	var X, as, n int32
	Y = m.G0
	f = Y + -64
	m.G0 = f
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if p&17 == 0 {
		goto m
	}
n:
	n = 0
b:
	m.G0 = f - -64
	m.StepsLeft = b
	return n
a:
	n = 1
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = p & 2
	if q != 0 {
		goto p
	}
	o = y
q:
	if l1 == -1 {
		goto r
	}
	c = l1
s:
	d = base.I32_extend16_s(p)
	if l5|d&8 != 0 {
		goto d
	}
	if d&4 != 0 {
		goto t
	}
	if c <= o {
		goto a
	}
d:
	if l2 < 0 {
		r = c
		goto h
	}
	if 30 <= uint32(l2) {
		goto u
	}
v:
	if c <= l2 {
		r = l2
		goto h
	}
	if d&4 == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = ab - 4
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ac - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = ad - 4
	if C == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
e:
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ae)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	n = 0
	goto b
p:
	o = 29
	goto q
r:
	c = o
	goto s
t:
	z = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	if z < aa {
		goto d
	}
	if c <= o {
		n = z
		goto b
	}
	goto d
i:
	G = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < G {
		goto w
	}
	j = d >> 5
x:
	if q != 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = ak
z:
	if 30 <= i {
		e = s
		goto c
	}
	k = s
	v = y
	g = 2
j:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	if l3 == 0 {
		goto k
	}
	O = g & 2
	if O != 0 {
		goto A
	}
	w = v
B:
	if w < j {
		goto C
	}
	h = j
D:
	if k != 0 {
		goto E
	}
	x = g
F:
	if 1023 < h {
		goto G
	}
	R = x
H:
	an = R&31 | h<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(an)
k:
	if d&4 == 0 {
		goto a
	}
	l = k - 4
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	S = ap - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto a
	}
	if l4 != 0 {
		goto o
	}
	if l == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	if r < 2147483638 {
		i = r
		goto i
	}
	if d&4 == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = af - 4
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ag - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = ah - 4
	if F == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
f:
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ai)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	n = 0
	goto b
u:
	if c < 30 {
		i = 29
		goto i
	}
	goto v
w:
	j = aj
	goto x
l:
	T = 0
	if q == T {
		goto I
	}
	U = T
J:
	if d&4 == 0 {
		goto g
	}
	V = U - 4
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aq - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = ar - 4
	if X == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
g:
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(as)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto n
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto l
c:
	I = (i<<1 + 21) & -16
	m.StepsLeft = b - 1
	t = Fn1061(m, I)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	if i <= c {
		goto l
	}
	if c < 30 {
		goto M
	}
	J = (c<<1 + 21) & -16
	m.StepsLeft = b - 1
	u = Fn1061(m, J)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u + 4
	K = J
N:
	L = 4
	N = int32(uint32(K-L) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	k = e
	v = N
	g = L
	goto j
y:
	if base.B2i32(l3 == 0)|base.B2i32(i < 30) != 0 {
		s = G
		goto z
	}
	if j <= 0 {
		e = f
		goto c
	}
	H = j << 1
	if H == 0 {
		e = f
		goto c
	}
	base.MemoryCopy(m, f, l0+6, H)
	e = f
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t + 4
	K = I
	goto N
M:
	k = e
	v = 0
	g = 2
	goto j
A:
	w = 29
	goto B
C:
	h = w
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	ao = x | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ao)
	goto k
E:
	if h <= 0 {
		R = g
		goto H
	}
	P = h << 1
	if P != 0 {
		goto O
	}
P:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	x = am
	goto F
O:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 0 {
		goto Q
	}
	Q = al
R:
	base.MemoryCopy(m, Q, k, P)
	goto P
Q:
	Q = l0 + 6
	goto R
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	U = e
	goto J
}
func Fn8898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, aI, o, T, C, U, t, D, E, l, f, j, g, V, ad, aJ int32
	var F, ae, G, af, u, H, ag, ah, h, ai, W, aj, v, I, X, J int32
	var K, L, N, O, d, w, p, k, P, ak, n, b, al, aK, Y, am int32
	var aL, an, aM, aN, aO, x, y, ao, q, ap, e, aq, ar, Z, as, at int32
	var aa, au, av, aP, aw, aQ, aR, ab, ax, ay, az, aS, aA, aT, aU, z int32
	var aB, i, ac, A, Q, aC, aD, r, aV, aE, B, R, aF, aG, s, aH int32
	S = 0
	aI = m.G0
	o = aI - 16
	m.G0 = o
	T = 25592336
	if l0 == 1 {
		C = T
		goto j
	}
	if 0 <= l0 {
		goto p
	}
	if l1&7 == 0 {
		C = T
		goto j
	}
q:
	C = 25592720
j:
	U = l1 & 16384
	t = S
	D = S
	E = S
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if l6 <= t {
		goto r
	}
	l = t
	f = D
	j = E
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l4+l<<1))))
	if uint32(g) <= 382 {
		goto t
	}
	if 55295 < uint32(g) {
		K = l
		L = f
		N = g
		O = j
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&4094)+uint32(_consts[74]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<3+g&31<<1)+uint32(_consts[74]))))
	if F&8 != 0 {
		K = l
		L = f
		N = g
		O = j
		goto b
	}
	ae = l + 1
	if base.B2i32(F&2 == 0)|base.B2i32(uint32(F) < 128) != 0 {
		v = ae
		I = f
		X = g
		J = j
		goto k
	}
	G = ae
	af = base.I32_extend16_s(F) >> 7
u:
	u = G + (j ^ -1)
	if u <= 0 {
		goto v
	}
	if l7 != 0 {
		goto w
	}
x:
	if U != 0 {
		goto y
	}
	if uint32(f^2147483647) < uint32(u) {
		goto c
	}
	H = f + u
	if l3 < H {
		h = H
		goto d
	}
	ag = u << 1
	if ag == 0 {
		h = H
		goto d
	}
	ah = 1
	base.MemoryCopy(m, l2+f<<(uint(ah)%32), l4+j<<(uint(ah)%32), ag)
	h = H
d:
	if h < 0 {
		goto c
	}
	ai = g + af
	if h < l3 {
		goto z
	}
	if h == 2147483647 {
		W = -1
		goto A
	}
B:
	W = h + 1
A:
	if l7 != 0 {
		goto C
	}
D:
	if 0 <= W {
		v = G
		I = W
		X = ai
		J = G
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
	aH = 0
E:
	m.G0 = o + 16
	m.StepsLeft = c
	return aH
p:
	if l0&2147483646 == 2 {
		goto q
	}
	C = T
	goto j
F:
	B = k - p
	if B <= 0 {
		goto G
	}
	if l7 != 0 {
		goto H
	}
I:
	if U != 0 {
		goto J
	}
	if uint32(d^2147483647) < uint32(B) {
		goto K
	}
	R = B + d
	if l3 < R {
		s = R
		goto e
	}
	aF = B << 1
	if aF == 0 {
		s = R
		goto e
	}
	aG = 1
	base.MemoryCopy(m, l2+d<<(uint(aG)%32), l4+p<<(uint(aG)%32), aF)
	s = R
e:
	if 0 <= s {
		aH = s
		goto E
	}
K:
	goto c
m:
	if l6 <= k {
		goto F
	}
	P = k + 1
	if base.B2i32(w&64512 != 55296)|base.B2i32(l6 <= P) != 0 {
		n = P
		b = w
		goto n
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l4+P<<1))))
	if ak&64512 != 56320 {
		n = P
		b = w
		goto n
	}
	n = k + 2
	b = w<<10 + ak - 56613888
n:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = al
	if al <= l0 {
		goto L
	}
	Y = o + 12
	am = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = am
	if uint32(b) <= 55295 {
		goto M
	}
	if uint32(b) <= 65535 {
		goto N
	}
	if 1114111 < uint32(b) {
		x = 3596
		goto f
	}
	if 919551 < uint32(b) {
		x = 13540
		goto f
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[75]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aN<<1)+uint32(_consts[74]))))
	x = b&31 + aO<<2
f:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[74]))))
	if y&8 == 0 {
		goto O
	}
	ao = int32(uint32(y)>>3) & 8190
	q = ao + 25593970
	ap = int32(*(*int16)(unsafe.Add(a, uint32(ao)+uint32(_consts[76]))))
	e = ap & 65535
	if ap < 0 {
		goto P
	}
	if e&128 == 0 {
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e&127)+uint32(_consts[77]))))
	ar = 2
	if e&256 != 0 {
		goto Q
	}
	Z = q + aq<<1
R:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	at = int32(uint32(as)>>4) & 15
	if at == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + as&15<<1 + 2
	i = at
a:
	ac = i
S:
	if ac < 0 {
		t = n
		D = d
		E = p
		goto l
	}
	A = k - p
	if A <= 0 {
		goto T
	}
	if l7 != 0 {
		goto U
	}
V:
	if U != 0 {
		goto W
	}
	if uint32(d^2147483647) < uint32(A) {
		goto o
	}
	Q = d + A
	if l3 < Q {
		r = Q
		goto h
	}
	aC = A << 1
	if aC == 0 {
		r = Q
		goto h
	}
	aD = 1
	base.MemoryCopy(m, l2+d<<(uint(aD)%32), l4+p<<(uint(aD)%32), aC)
	r = Q
h:
	if r < 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = c - 1
	aE = Fn8896(m, l2, r, l3, ac, aV, n-k, l1, l7)
	a = m.M
	c = m.StepsLeft
	if 0 <= aE {
		t = n
		D = aE
		E = n
		goto l
	}
o:
	goto c
r:
	d = D
	w = 0
	p = E
	k = t
	goto m
b:
	d = L
	w = N
	p = O
	k = K
	goto m
X:
	K = v
	L = I
	N = X & 65535
	O = J
	goto b
k:
	if v < l6 {
		l = v
		f = I
		j = J
		goto s
	}
	goto X
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g+C))))
	if V == 128 {
		K = l
		L = f
		N = g
		O = j
		goto b
	}
	ad = l + 1
	if V == 0 {
		v = ad
		I = f
		X = g
		J = j
		goto k
	}
	G = ad
	af = base.I32_extend8_s(V)
	goto u
v:
	h = f
	goto d
w:
	m.StepsLeft = c - 1
	Fn8469(m, l7, u)
	a = m.M
	c = m.StepsLeft
	goto x
y:
	h = f
	goto d
z:
	*(*uint16)(unsafe.Add(a, uint32(l2+h<<1))) = uint16(ai)
	goto B
C:
	aj = 1
	m.StepsLeft = c - 1
	Fn8470(m, l7, aj, aj)
	a = m.M
	c = m.StepsLeft
	goto D
L:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = k
	m.StepsLeft = c - 1
	aK = Fn8552(m, b, 4935, l5, o+12, l0)
	a = m.M
	c = m.StepsLeft
	ac = aK
	goto S
Y:
	i = b ^ -1
	goto a
i:
	if b == z {
		goto Z
	}
	aB = am
aa:
	i = aB ^ z
	goto a
M:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[74]))))
	x = b&31 + aL<<2
	goto f
N:
	if uint32(b) < 56320 {
		goto ab
	}
	an = 0
ac:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+an)+uint32(_consts[74]))))
	x = b&31 + aM<<2
	goto f
ab:
	an = 640
	goto ac
O:
	if y&2 == 0 {
		z = b
		goto i
	}
	z = b + base.I32_extend16_s(y)>>7
	goto i
g:
	if e&512 != 0 {
		goto ad
	}
	aa = 0
	if base.B2i32(y&2 == aa)|base.B2i32(e&16 == aa) == aa {
		goto ae
	}
	if e&2 != 0 {
		goto af
	}
	if e&1 == 0 {
		goto Y
	}
	ay = 0
ag:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ay)%32))^int64(int32(-1)))&e)+uint32(_consts[77]))))
	if e&256 == 0 {
		goto ah
	}
	aA = q + az<<2
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+2)))
	z = aT<<16 | aU
	goto i
P:
	if l1&7 == 0 {
		goto ai
	}
	if b == 73 {
		goto aj
	}
	if b != 304 {
		goto g
	}
	i = 105
	goto a
ai:
	if b == 73 {
		goto ak
	}
	if b != 304 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 25592320
	i = 2
	goto a
ak:
	i = 105
	goto a
aj:
	i = 305
	goto a
Q:
	Z = q + aq<<(uint(ar)%32) + ar
	goto R
ad:
	i = b ^ -1
	goto a
ae:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[77]))))
	av = 0
	if e&256 == av {
		goto al
	}
	aw = q + au<<2
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+2)))
	ab = aQ<<16 | aR
am:
	if e&1024 != 0 {
		goto an
	}
	ax = ab
ao:
	i = b + ax
	goto a
al:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(q+au<<1))))
	ab = aP
	goto am
an:
	ax = av - ab
	goto ao
af:
	ay = 1
	goto ag
ah:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(q+az<<1))))
	z = aS
	goto i
Z:
	aB = -1
	goto aa
T:
	r = d
	goto h
U:
	m.StepsLeft = c - 1
	Fn8469(m, l7, A)
	a = m.M
	c = m.StepsLeft
	goto V
W:
	r = d
	goto h
G:
	s = d
	goto e
H:
	m.StepsLeft = c - 1
	Fn8469(m, l7, B)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	s = d
	goto e
}
func Fn9564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, A, o, c, B, d, ay, v, w, C, D, E, S, e, F, p int32
	var az, T, aA, aB, h, aC, U, V, W, G, X, Y, q, Z, aD, f int32
	var aa, H, r, aE, ab, aF, aG, i, aH, ac, ad, ae, I, af, ag, s int32
	var ah, aI, aJ, ai, j, J, x, aj, aK, k, aL, ak, al, am, K, an int32
	var ao, y, ap, t, aM, aq, L, aN, N, l, ar, as, O, at, au, aO int32
	var aP, av, aQ, u, aR, aw, aS, aT, P, z, Q, ax, R, aU, aV, n int32
	var aW int64
	_, _, _, _, _, _ = ay, aC, aD, aH, aJ, aL
	g = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if base.B2i32(A == g)|base.B2i32(A == 25542640) == g {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == -1 {
		n = g
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = B + 59
	ay = base.B2i32(uint32(d) < 8)
	if uint32(d) < 8 {
		goto l
	}
	v = B - 30
m:
	w = *(*int32)(unsafe.Add(a, _consts[78]))
	C = w + o<<2
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < E {
		goto n
	}
	if E < 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	aJ = base.B2i32(uint32(d) < 8)
	ai = c
	j = g
	J = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(J)))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj != o {
		y = j
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w+aj<<2)))
	if aK != aI {
		y = j
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aL = base.B2i32(uint32(k+51) < 4294967288)
	if uint32(k+51) < 4294967288 {
		goto q
	}
	ak = j
r:
	if uint32(d) < 8 {
		goto s
	}
	al = ak
t:
	if uint32(k+51) < 4294967288 {
		goto u
	}
	am = k*3 + 180
v:
	if am != v {
		goto w
	}
	K = al
x:
	if uint32(k+51) < 4294967288 {
		goto y
	}
	an = K
z:
	if uint32(d) < 8 {
		goto A
	}
	ao = K
B:
	y = ao
e:
	ap = ai - 1
	if ap != 0 {
		ai = ap
		j = y
		J = J + 4
		goto p
	}
	t = y
f:
	if t == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aM + E
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto k
a:
	m.StepsLeft = b
	return n
d:
	aq = 0
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aq < L {
		n = aq
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aN == c {
		goto C
	}
D:
	m.StepsLeft = b - 1
	u = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto E
	}
F:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aS+aw<<2))) = u
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = base.B2i32(u == 0)
	z = aT
g:
	Q = 0
	if base.B2i32(P == Q)|base.B2i32(Q < z) == Q {
		goto G
	}
	ax = 0
	if ax < z {
		n = ax
		goto a
	}
	R = 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aU < 2 {
		n = R
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aV != 0 {
		n = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	n = R
	goto a
l:
	v = B*3 + 180
	goto m
n:
	S = c
	e = g
	F = D
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if az < 0 {
		q = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if T != o {
		q = e
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w+T<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if aA != aB {
		q = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = base.B2i32(uint32(h+51) < 4294967288)
	if uint32(h+51) < 4294967288 {
		goto I
	}
	U = e
J:
	if uint32(d) < 8 {
		goto K
	}
	V = U
L:
	if uint32(h+51) < 4294967288 {
		goto M
	}
	W = h*3 + 180
N:
	if W != v {
		goto O
	}
	G = V
P:
	if uint32(h+51) < 4294967288 {
		goto Q
	}
	X = G
R:
	if uint32(d) < 8 {
		goto S
	}
	Y = G
T:
	q = Y
b:
	Z = S - 1
	if Z != 0 {
		S = Z
		e = q
		F = F + 4
		goto H
	}
	t = q
	goto f
I:
	U = p
	goto J
K:
	V = p
	goto L
M:
	W = h - 30
	goto N
O:
	G = e
	goto P
Q:
	X = e
	goto R
S:
	Y = X
	goto T
o:
	aD = base.B2i32(uint32(d) < 8)
	f = g
	aa = c
	H = D
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < aE {
		s = f
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab != o {
		s = f
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w+ab<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF != aG {
		s = f
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aH = base.B2i32(uint32(i+51) < 4294967288)
	if uint32(i+51) < 4294967288 {
		goto V
	}
	ac = f
W:
	if uint32(d) < 8 {
		goto X
	}
	ad = ac
Y:
	if uint32(i+51) < 4294967288 {
		goto Z
	}
	ae = i*3 + 180
aa:
	if ae != v {
		goto ab
	}
	I = ad
ac:
	if uint32(i+51) < 4294967288 {
		goto ad
	}
	af = I
ae:
	if uint32(d) < 8 {
		goto af
	}
	ag = I
ag:
	s = ag
c:
	ah = aa - 1
	if ah != 0 {
		f = s
		aa = ah
		H = H + 4
		goto U
	}
	t = s
	goto f
V:
	ac = r
	goto W
X:
	ad = r
	goto Y
Z:
	ae = i - 30
	goto aa
ab:
	I = f
	goto ac
ad:
	af = f
	goto ae
af:
	ag = af
	goto ag
q:
	ak = x
	goto r
s:
	al = x
	goto t
u:
	am = k - 30
	goto v
w:
	K = j
	goto x
y:
	an = j
	goto z
A:
	ao = an
	goto B
C:
	N = 1
	if c == 8 {
		goto ah
	}
	l = c << (uint(N) % 32)
ai:
	if l <= 0 {
		P = N
		z = L
		goto g
	}
	ar = l << 2
	if ar == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	as = Fn1061(m, ar)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		P = N
		z = L
		goto g
	}
	O = as
ak:
	if c <= 0 {
		goto h
	}
	if uint32(c) < uint32(l) {
		goto al
	}
	at = l
am:
	au = at << 2
	if au == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, O, aO, au)
h:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aP == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
i:
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	goto D
ah:
	l = 32
	goto ai
aj:
	O = 25542640
	goto ak
al:
	at = c
	goto am
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aR
	aW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(u))) = aW
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b
	return 0
}
func Fn9835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var ap, aq, b1, b2, ar, as, at, g, h, b3, au, b4, b5, b6, b7, b8 int32
	var av, aw, ax, ay, az, aA, b9, s, ca, aB, aC, aD, aE, aF, aG, aH int32
	var cb, t, cc, aI, cd, u, c, ce, cf, aJ, aK, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, aL, v, i, aM, aN, cG, aO, cH, w, x, cI int32
	var y, aP, cJ, aQ, cK, aR, cL, z, aS, aT, A, j, aU, aV, cM, aW int32
	var cN, B, C, cO, D, aX, cP, aY, cQ, aZ, cR, E, a0, a1, a2, cS int32
	var cT, a3, F, k, a4, a5, cU, a6, cV, G, H, cW, I, a7, cX, a8 int32
	var cY, a9, cZ, J, ba, bb, K, l, bc, bd, c0, be, c1, L, N, c2 int32
	var O, bf, c3, bg, c4, bh, c5, P, bi, bj, Q, n, bk, bl, c6, bm int32
	var c7, R, S, c8, T, bn, c9, bo, da, bp, db, U, bq, br, bs, dc int32
	var dd, de, df, dg, dh, b, di, dj, f, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, bt, V, o, bu, bv, du, bw, dv, W, X, dw, Y, bx int32
	var dx, by, dy, bz, dz, Z, bA, bB, aa, p, bC, bD, dA, bE, dB, ab int32
	var ac, dC, ad, bF, dD, bG, dE, bH, dF, ae, bI, bJ, af, q, bK, bL int32
	var dG, bM, dH, ag, ah, dI, ai, bN, dJ, bO, dK, bP, dL, aj, bQ, bR int32
	var ak, r, bS, bT, dM, bU, dN, al, am, dO, an, bV, dP, bW, dQ, bX int32
	var dR, ao, bY, dS, dT, dU, dV, dW, dX, bZ, b0, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, e int32
	var d6, d7 float64
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if (ap|aq)&1 == 0 {
		goto q
	}
	if ap&aq != 0 {
		goto c
	}
	b = 0
a:
	if l2 != 0 {
		e = b
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	f = 0
	if b&base.B2i32(di == dj) == f {
		e = f
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if dk != dl {
		e = f
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dm != dn {
		e = f
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if do != dp {
		e = f
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if dq != dr {
		e = f
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if ds != dt {
		e = f
		goto b
	}
	bt = 172
	V = l0 + bt
	o = l1 + bt
	bu = 0
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if bv&1 != 0 {
		goto r
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bw&1 != 0 {
		Z = bu
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.I32_extend16_s(bv)
	if W < 0 {
		goto s
	}
	X = W >> 5
t:
	dw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Y = base.I32_extend16_s(bw)
	if Y < 0 {
		goto u
	}
	bx = Y >> 5
v:
	if X != bx {
		Z = bu
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if W&2 != 0 {
		goto w
	}
	by = dx
x:
	dy = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if Y&2 != 0 {
		goto y
	}
	bz = dy
z:
	m.StepsLeft = d - 1
	dz = Fn1011(m, by, bz, X<<1)
	a = m.M
	d = m.StepsLeft
	Z = base.B2i32(dz == 0)
d:
	bA = Z
A:
	if bA == 0 {
		e = f
		goto b
	}
	bB = 300
	aa = l0 + bB
	p = l1 + bB
	bC = 0
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	if bD&1 != 0 {
		goto B
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if bE&1 != 0 {
		ae = bC
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.I32_extend16_s(bD)
	if ab < 0 {
		goto C
	}
	ac = ab >> 5
D:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ad = base.I32_extend16_s(bE)
	if ad < 0 {
		goto E
	}
	bF = ad >> 5
F:
	if ac != bF {
		ae = bC
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if ab&2 != 0 {
		goto G
	}
	bG = dD
H:
	dE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ad&2 != 0 {
		goto I
	}
	bH = dE
J:
	m.StepsLeft = d - 1
	dF = Fn1011(m, bG, bH, ac<<1)
	a = m.M
	d = m.StepsLeft
	ae = base.B2i32(dF == 0)
e:
	bI = ae
K:
	if bI == 0 {
		e = f
		goto b
	}
	bJ = 520
	af = l0 + bJ
	q = l1 + bJ
	bK = 0
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	if bL&1 != 0 {
		goto L
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if bM&1 != 0 {
		aj = bK
		goto f
	}
	dH = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = base.I32_extend16_s(bL)
	if ag < 0 {
		goto M
	}
	ah = ag >> 5
N:
	dI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = base.I32_extend16_s(bM)
	if ai < 0 {
		goto O
	}
	bN = ai >> 5
P:
	if ah != bN {
		aj = bK
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if ag&2 != 0 {
		goto Q
	}
	bO = dJ
R:
	dK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ai&2 != 0 {
		goto S
	}
	bP = dK
T:
	m.StepsLeft = d - 1
	dL = Fn1011(m, bO, bP, ah<<1)
	a = m.M
	d = m.StepsLeft
	aj = base.B2i32(dL == 0)
f:
	bQ = aj
U:
	if bQ == 0 {
		e = f
		goto b
	}
	bR = 648
	ak = l0 + bR
	r = l1 + bR
	bS = 0
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+4)))
	if bT&1 != 0 {
		goto V
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if bU&1 != 0 {
		ao = bS
		goto g
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.I32_extend16_s(bT)
	if al < 0 {
		goto W
	}
	am = al >> 5
X:
	dO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = base.I32_extend16_s(bU)
	if an < 0 {
		goto Y
	}
	bV = an >> 5
Z:
	if am != bV {
		ao = bS
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if al&2 != 0 {
		goto aa
	}
	bW = dP
ab:
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if an&2 != 0 {
		goto ac
	}
	bX = dQ
ad:
	m.StepsLeft = d - 1
	dR = Fn1011(m, bW, bX, am<<1)
	a = m.M
	d = m.StepsLeft
	ao = base.B2i32(dR == 0)
g:
	bY = ao
ae:
	if bY == 0 {
		e = f
		goto b
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if dS != dT {
		e = f
		goto b
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+436)))
	if dU != dV {
		e = f
		goto b
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+437)))
	if dW != dX {
		e = f
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+440)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if (bZ|b0)&1 == 0 {
		goto af
	}
	if bZ&b0 == 0 {
		e = f
		goto b
	}
ag:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+448)))
	if d0 != d1 {
		e = f
		goto b
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+449)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+449)))
	if d2 != d3 {
		e = f
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	e = base.B2i32(d4 == d5)
b:
	m.StepsLeft = d
	return e
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if (ar|as)&1 == 0 {
		goto ah
	}
	if ar&as != 0 {
		goto h
	}
	b = 0
	goto a
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b1 == b2 {
		goto c
	}
	b = 0
	goto a
h:
	c = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ce != cf {
		b = c
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if (aJ|aK)&1 == 0 {
		goto ai
	}
	if aJ&aK == 0 {
		b = c
		goto a
	}
aj:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if ci != cj {
		b = c
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	if ck != cl {
		b = c
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+47)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	if cm != cn {
		b = c
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if co != cp {
		b = c
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cq != cr {
		b = c
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cs != ct {
		b = c
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if cu != cv {
		b = c
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if cw != cx {
		b = c
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cy != cz {
		b = c
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if cA != cB {
		b = c
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if cC != cD {
		b = c
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if cE != cF {
		b = c
		goto a
	}
	aL = 108
	v = l0 + aL
	i = l1 + aL
	aM = 0
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if aN&1 != 0 {
		goto ak
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if aO&1 != 0 {
		z = aM
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.I32_extend16_s(aN)
	if w < 0 {
		goto al
	}
	x = w >> 5
am:
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	y = base.I32_extend16_s(aO)
	if y < 0 {
		goto an
	}
	aP = y >> 5
ao:
	if x != aP {
		z = aM
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if w&2 != 0 {
		goto ap
	}
	aQ = cJ
aq:
	cK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if y&2 != 0 {
		goto ar
	}
	aR = cK
as:
	m.StepsLeft = d - 1
	cL = Fn1011(m, aQ, aR, x<<1)
	a = m.M
	d = m.StepsLeft
	z = base.B2i32(cL == 0)
i:
	aS = z
at:
	if aS == 0 {
		b = c
		goto a
	}
	aT = 236
	A = l0 + aT
	j = l1 + aT
	aU = 0
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if aV&1 != 0 {
		goto au
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if aW&1 != 0 {
		E = aU
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.I32_extend16_s(aV)
	if B < 0 {
		goto av
	}
	C = B >> 5
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = base.I32_extend16_s(aW)
	if D < 0 {
		goto ax
	}
	aX = D >> 5
ay:
	if C != aX {
		E = aU
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if B&2 != 0 {
		goto az
	}
	aY = cP
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if D&2 != 0 {
		goto aB
	}
	aZ = cQ
aC:
	m.StepsLeft = d - 1
	cR = Fn1011(m, aY, aZ, C<<1)
	a = m.M
	d = m.StepsLeft
	E = base.B2i32(cR == 0)
j:
	a0 = E
aD:
	if a0 == 0 {
		b = c
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+364)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+364)))
	if (a1|a2)&1 == 0 {
		goto aE
	}
	if a1&a2 == 0 {
		b = c
		goto a
	}
aF:
	a3 = 372
	F = l0 + a3
	k = l1 + a3
	a4 = 0
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(F)+4)))
	if a5&1 != 0 {
		goto aG
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if a6&1 != 0 {
		J = a4
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.I32_extend16_s(a5)
	if G < 0 {
		goto aH
	}
	H = G >> 5
aI:
	cW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	I = base.I32_extend16_s(a6)
	if I < 0 {
		goto aJ
	}
	a7 = I >> 5
aK:
	if H != a7 {
		J = a4
		goto k
	}
	cX = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if G&2 != 0 {
		goto aL
	}
	a8 = cX
aM:
	cY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if I&2 != 0 {
		goto aN
	}
	a9 = cY
aO:
	m.StepsLeft = d - 1
	cZ = Fn1011(m, a8, a9, H<<1)
	a = m.M
	d = m.StepsLeft
	J = base.B2i32(cZ == 0)
k:
	ba = J
aP:
	if ba == 0 {
		b = c
		goto a
	}
	bb = 456
	K = l0 + bb
	l = l1 + bb
	bc = 0
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if bd&1 != 0 {
		goto aQ
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if be&1 != 0 {
		P = bc
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.I32_extend16_s(bd)
	if L < 0 {
		goto aR
	}
	N = L >> 5
aS:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = base.I32_extend16_s(be)
	if O < 0 {
		goto aT
	}
	bf = O >> 5
aU:
	if N != bf {
		P = bc
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if L&2 != 0 {
		goto aV
	}
	bg = c3
aW:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if O&2 != 0 {
		goto aX
	}
	bh = c4
aY:
	m.StepsLeft = d - 1
	c5 = Fn1011(m, bg, bh, N<<1)
	a = m.M
	d = m.StepsLeft
	P = base.B2i32(c5 == 0)
l:
	bi = P
aZ:
	if bi == 0 {
		b = c
		goto a
	}
	bj = 584
	Q = l0 + bj
	n = l1 + bj
	bk = 0
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if bl&1 != 0 {
		goto a0
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if bm&1 != 0 {
		U = bk
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.I32_extend16_s(bl)
	if R < 0 {
		goto a1
	}
	S = R >> 5
a2:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	T = base.I32_extend16_s(bm)
	if T < 0 {
		goto a3
	}
	bn = T >> 5
a4:
	if S != bn {
		U = bk
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if R&2 != 0 {
		goto a5
	}
	bo = c9
a6:
	da = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if T&2 != 0 {
		goto a7
	}
	bp = da
a8:
	m.StepsLeft = d - 1
	db = Fn1011(m, bo, bp, S<<1)
	a = m.M
	d = m.StepsLeft
	U = base.B2i32(db == 0)
m:
	bq = U
a9:
	if bq == 0 {
		b = c
		goto a
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(l0)+712))
	d7 = *(*float64)(unsafe.Add(a, uint32(l1)+712))
	if base.F64_ne(d6, d7) != 0 {
		b = c
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+720)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+720)))
	if (br|bs)&1 == 0 {
		goto ba
	}
	if br&bs == 0 {
		b = c
		goto a
	}
bb:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+728))
	if de != df {
		b = c
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+732)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+732)))
	b = base.B2i32(dg == dh)
	goto a
ah:
	at = 12
	g = l0 + at
	h = l1 + at
	if g == h {
		goto bc
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	au = 4
	b4 = *(*int32)(unsafe.Add(a, uint32(b3-au)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6-au)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b5 != b8 {
		goto bd
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if av != 0 {
		goto be
	}
	ay = -1
	az = int32(*(*int8)(unsafe.Add(a, uint32(g)+10)))
	if az < 0 {
		s = ay
		goto n
	}
	aA = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	if aA < 0 {
		s = ay
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[79])))
	s = b9 + aA
n:
	ca = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[80])))
	aB = ca
bf:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aC != 0 {
		goto bg
	}
	aF = -1
	aG = int32(*(*int8)(unsafe.Add(a, uint32(h)+10)))
	if aG < 0 {
		t = aF
		goto o
	}
	aH = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	if aH < 0 {
		t = aF
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aG<<2)+uint32(_consts[79])))
	t = cb + aH
o:
	cc = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[80])))
	aI = cc
bh:
	m.StepsLeft = d - 1
	cd = Fn1015(m, aB, aI)
	a = m.M
	d = m.StepsLeft
	u = base.B2i32(cd == 0)
p:
	if u != 0 {
		goto h
	}
	b = 0
	goto a
bc:
	u = 1
	goto p
bd:
	u = 0
	goto p
be:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+52))
	if aw != 0 {
		goto bi
	}
	ax = 8637602
bj:
	aB = ax
	goto bf
bi:
	ax = aw
	goto bj
bg:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	if aD != 0 {
		goto bk
	}
	aE = 8637602
bl:
	aI = aE
	goto bh
bk:
	aE = aD
	goto bl
ai:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if cg == ch {
		goto aj
	}
	b = c
	goto a
ak:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	aS = cG & 1
	goto at
al:
	x = cH
	goto am
an:
	aP = cI
	goto ao
ap:
	aQ = l0 + 114
	goto aq
ar:
	aR = l1 + 114
	goto as
au:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	a0 = cM & 1
	goto aD
av:
	C = cN
	goto aw
ax:
	aX = cO
	goto ay
az:
	aY = l0 + 242
	goto aA
aB:
	aZ = l1 + 242
	goto aC
aE:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if cS == cT {
		goto aF
	}
	b = c
	goto a
aG:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	ba = cU & 1
	goto aP
aH:
	H = cV
	goto aI
aJ:
	a7 = cW
	goto aK
aL:
	a8 = l0 + 378
	goto aM
aN:
	a9 = l1 + 378
	goto aO
aQ:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	bi = c0 & 1
	goto aZ
aR:
	N = c1
	goto aS
aT:
	bf = c2
	goto aU
aV:
	bg = l0 + 462
	goto aW
aX:
	bh = l1 + 462
	goto aY
a0:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	bq = c6 & 1
	goto a9
a1:
	S = c7
	goto a2
a3:
	bn = c8
	goto a4
a5:
	bo = l0 + 590
	goto a6
a7:
	bp = l1 + 590
	goto a8
ba:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if dc == dd {
		goto bb
	}
	b = c
	goto a
r:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	bA = du & 1
	goto A
s:
	X = dv
	goto t
u:
	bx = dw
	goto v
w:
	by = l0 + 178
	goto x
y:
	bz = l1 + 178
	goto z
B:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	bI = dA & 1
	goto K
C:
	ac = dB
	goto D
E:
	bF = dC
	goto F
G:
	bG = l0 + 306
	goto H
I:
	bH = l1 + 306
	goto J
L:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	bQ = dG & 1
	goto U
M:
	ah = dH
	goto N
O:
	bN = dI
	goto P
Q:
	bO = l0 + 526
	goto R
S:
	bP = l1 + 526
	goto T
V:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	bY = dM & 1
	goto ae
W:
	am = dN
	goto X
Y:
	bV = dO
	goto Z
aa:
	bW = l0 + 654
	goto ab
ac:
	bX = l1 + 654
	goto ad
af:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if dY == dZ {
		goto ag
	}
	e = f
	goto b
}
func Fn10139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, I, l, J, w, K, p, q, L, au, x, N, av, O, y, P int64
	var aw, Q, z, R, S, T, U, V, W, X, A, Y, Z, aa, ab, ac int64
	var ad, j, B int64
	var ax, e, ay, ae, f, az, n, aA, c, C, aB, d, aC, af, aD, g int32
	var aE, r, ag, aF, aG, aH, D, aI, aJ, aK, aL, aM, aN, aO, ah, E int32
	var aP, aQ, aR, k, h, aS, aT, s, F, o, aU, G, i, ai, aj, ak int32
	var al, am, an, ao, H, ap, t, u, aq, aV, aW, aX, aY, aZ, a0, a1 int32
	var ar, a2, as, a3, at int32
	var a4 float64
	_ = aZ
	v = 0
	ax = m.G0
	e = ax - 112
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25872580
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	ay = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(ay)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = v
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = I
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	ae = 16
	f = e + ae
	az = m.G0
	n = az - ae
	m.G0 = n
	aA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aA {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9332(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25882208
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(C)
	J = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(n))) = J
	aB = m.G0
	d = aB - 112
	m.G0 = d
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aC == 1 {
		goto g
	}
h:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = -999999999
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 4294967291705032713
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 34
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 36
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 3
	K = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	m.StepsLeft = b - 1
	Fn9893(m, d+24, d+8, l4)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < aE {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(r)+8)))
	if ag < 0 {
		goto i
	}
	D = ag
j:
	if D&48 != 0 {
		goto k
	}
	if D&64 != 0 {
		goto l
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aM == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn9523(m, c, d+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
a:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if aO == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ah == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = d + 112
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if E != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	m.StepsLeft = b - 1
	aR = Fn9533(m, c)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	a4 = Fn9525(m, aW)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = a4
c:
	m.G0 = n + 16
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	m.StepsLeft = b - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25872580
	m.StepsLeft = b - 1
	Fn9332(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 25837860
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if a0&4 == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ar = a1 - 4
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	at = a3 - 4
	if at == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = e + 112
	m.StepsLeft = b
	return l2
g:
	af = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if af != 25542640 {
		goto r
	}
s:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aD)
	goto h
r:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto s
i:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aG = aF | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	D = aH
	goto j
k:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aJ = aI | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aJ)
	goto a
l:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aL = aK | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aL)
	goto a
m:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if aN == 1 {
		goto a
	}
	goto n
o:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	p = 0
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+44))
	s = aS + aT
	F = h + s
	o = F - 1
	if o < 0 {
		j = p
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(k)+48))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+56)))
	if aU == 1 {
		goto t
	}
	z = base.I64_extend_i32_u(o)
	if o != 0 {
		goto u
	}
	ab = p
	ac = z
v:
	aq = base.I32_wrap_i64(ac) - s
	if uint32(aq) <= 15 {
		goto w
	}
	ad = 0
x:
	j = ab*10 + ad
b:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if aV&1 != 0 {
		goto y
	}
	B = j
z:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = B
	if uint64(B+2147483648) <= 4294967295 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 5
	goto c
t:
	G = base.I32_wrap_i64(q)
	if o != 0 {
		goto B
	}
	P = p
	ao = o
C:
	H = ao - s
	if base.B2i32(H < 0)|base.B2i32(h <= H) != 0 {
		goto D
	}
	aw = int64(*(*int8)(unsafe.Add(a, uint32(H+G))))
	Q = aw
E:
	j = Q + P*10
	goto b
B:
	i = h - 2
	L = p
	ai = F & -2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = i + 1
	if aj < 0 {
		x = 0
		goto f
	}
	if h <= aj {
		x = 0
		goto f
	}
	au = int64(*(*int8)(unsafe.Add(a, uint32(i+G+1))))
	x = au
f:
	N = 10
	ak = 0
	if base.B2i32(i < ak)|base.B2i32(h <= i) == ak {
		goto G
	}
	O = 0
H:
	al = 2
	am = i - al
	y = O + (x+L*N)*N
	an = ai - al
	if an != 0 {
		i = am
		L = y
		ai = an
		goto F
	}
	if F&1 == 0 {
		j = y
		goto b
	}
	P = y
	ao = am + s + 1
	goto C
G:
	av = int64(*(*int8)(unsafe.Add(a, uint32(i+G))))
	O = av
	goto H
D:
	Q = 0
	goto E
u:
	R = 1
	S = z + R
	ap = 2
	t = h - ap
	T = 0
	U = z
	V = S & 4294967294
	u = h<<(uint(ap)%32) - 8
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t+1) <= 15 {
		goto J
	}
	W = 0
K:
	if uint32(t) <= 15 {
		goto L
	}
	X = 0
M:
	A = (T*10+W)*10 + X
	Y = 2
	Z = U - Y
	aa = V - Y
	if base.B2i32(aa == 0) == 0 {
		t = t - 2
		T = A
		U = Z
		V = aa
		u = u - 8
		goto I
	}
	if S&R == 0 {
		j = A
		goto b
	}
	ab = A
	ac = Z
	goto v
J:
	W = int64(uint64(q)>>(uint(base.I64_extend_i32_u(u+4))%64)) & 15
	goto K
L:
	X = int64(uint64(q)>>(uint(base.I64_extend_i32_u(u))%64)) & 15
	goto M
w:
	ad = int64(uint64(q)>>(uint(base.I64_extend_i32_u(aq<<2))%64)) & 15
	goto x
y:
	B = 0 - j
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 2
	goto c
}
func Fn10235(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, b, J, i, K, L, N, f, O, j, P, Q, k, R, S, T int32
	var U, V, W, l, X, n, Y, o, Z, aa, g, p, ab, d, q, r int32
	var ac, ad, ae, s, af, t, ag, u, ah, ai, aj, v, w, ak, al, am int32
	var an, ao, ap, aq, x, ar, y, as, z, at, au, h, A, av, e, B int32
	var C, aw, ax, ay, D, az, E, aA, F int32
	var aB, G, aC, H int64
	var aD float64
	_, _, _, _ = U, ac, ao, aw
	I = m.G0
	b = I - 176
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < J {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if i != 0 {
			K = *(*int32)(unsafe.Add(a, uint32(l0)))
			L = *(*int32)(unsafe.Add(a, uint32(K)+32))
			m.StepsLeft = c - 1
			aB = m.T0[L].(func(*base.Module, int32, int64) int64)(m, l0, l1)
			a = m.M
			c = m.StepsLeft
			N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			m.StepsLeft = c - 1
			Fn10211(m, i, aB, l2, N+l3, l4, l5)
			a = m.M
			c = m.StepsLeft
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if f == 0 {
			} else {
				if l1 <= 9007199254740991 {
					O = 2
					*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(O)
					j = 25837860
					*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
					P = *(*int32)(unsafe.Add(a, uint32(l0)))
					Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
					m.StepsLeft = c - 1
					aD = m.T0[Q].(func(*base.Module, int32, float64) float64)(m, l0, base.F64_convert_i64_s(l1))
					a = m.M
					c = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
					*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
					k = 1
					*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(k)
					G = 0
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
					*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
					*(*float64)(unsafe.Add(a, uint32(b)+8)) = aD
					R = *(*int32)(unsafe.Add(a, uint32(l5)))
					if R <= 0 {
						*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
						*(*int64)(unsafe.Add(a, uint32(b)+164)) = 4294967295
						*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25872676
						S = *(*int32)(unsafe.Add(a, uint32(f)))
						T = *(*int32)(unsafe.Add(a, uint32(S)+20))
						m.StepsLeft = c - 1
						U = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, b, b+96, b+160, l5)
						a = m.M
						c = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
					m.StepsLeft = c - 1
					Fn9332(m, b)
					a = m.M
					c = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
					V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
					if V&4 == 0 {
					} else {
						W = *(*int32)(unsafe.Add(a, uint32(b)+44))
						l = W - 4
						X = *(*int32)(unsafe.Add(a, uint32(l)))
						n = X - 1
						*(*int32)(unsafe.Add(a, uint32(l))) = n
						if n != 0 {
						} else {
							Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
							o = Y - 4
							if o == 25542640 {
							} else {
								m.StepsLeft = c - 1
								Fn1062(m, o)
								a = m.M
								c = m.StepsLeft
							}
						}
					}
					Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
					g = int32(*(*int16)(unsafe.Add(a, uint32(b)+100)))
					if g&2 != 0 {
						p = b + 102
					} else {
						p = aa
					}
					ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
					if g < 0 {
						d = ab
					} else {
						d = g >> 5
					}
					q = 0
					if q < d {
						r = d
					} else {
						r = q
					}
					m.StepsLeft = c - 1
					ac = Fn8759(m, l2, Z+l3, 0, p, d>>31&d, r)
					a = m.M
					c = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25837860
					ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
					if ad&4 == 0 {
					} else {
						ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
						s = ae - 4
						af = *(*int32)(unsafe.Add(a, uint32(s)))
						t = af - 1
						*(*int32)(unsafe.Add(a, uint32(s))) = t
						if t != 0 {
						} else {
							ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
							u = ag - 4
							if u == 25542640 {
							} else {
								m.StepsLeft = c - 1
								Fn1062(m, u)
								a = m.M
								c = m.StepsLeft
							}
						}
					}
				} else {
					ah = *(*int32)(unsafe.Add(a, uint32(l0)))
					ai = *(*int32)(unsafe.Add(a, uint32(ah)+32))
					m.StepsLeft = c - 1
					aC = m.T0[ai].(func(*base.Module, int32, int64) int64)(m, l0, l1)
					a = m.M
					c = m.StepsLeft
					aj = 2
					*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(aj)
					v = 25837860
					*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
					w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
					*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
					ak = 1
					*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(ak)
					H = 0
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
					*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
					*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
					al = *(*int32)(unsafe.Add(a, uint32(l5)))
					if al <= 0 {
						*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
						*(*int64)(unsafe.Add(a, uint32(b)+164)) = 4294967295
						*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25872676
						am = *(*int32)(unsafe.Add(a, uint32(w)))
						an = *(*int32)(unsafe.Add(a, uint32(am)+20))
						m.StepsLeft = c - 1
						ao = m.T0[an].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, b, b+96, b+160, l5)
						a = m.M
						c = m.StepsLeft
					} else {
					}
					*(*int32)(unsafe.Add(a, uint32(b))) = 25872580
					m.StepsLeft = c - 1
					Fn9332(m, b)
					a = m.M
					c = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25837860
					ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
					if ap&4 == 0 {
					} else {
						aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
						x = aq - 4
						ar = *(*int32)(unsafe.Add(a, uint32(x)))
						y = ar - 1
						*(*int32)(unsafe.Add(a, uint32(x))) = y
						if y != 0 {
						} else {
							as = *(*int32)(unsafe.Add(a, uint32(b)+44))
							z = as - 4
							if z == 25542640 {
							} else {
								m.StepsLeft = c - 1
								Fn1062(m, z)
								a = m.M
								c = m.StepsLeft
							}
						}
					}
					at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					au = *(*int32)(unsafe.Add(a, uint32(b)+112))
					h = int32(*(*int16)(unsafe.Add(a, uint32(b)+100)))
					if h&2 != 0 {
						A = b + 102
					} else {
						A = au
					}
					av = *(*int32)(unsafe.Add(a, uint32(b)+104))
					if h < 0 {
						e = av
					} else {
						e = h >> 5
					}
					B = 0
					if B < e {
						C = e
					} else {
						C = B
					}
					m.StepsLeft = c - 1
					aw = Fn8759(m, l2, at+l3, 0, A, e>>31&e, C)
					a = m.M
					c = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25837860
					ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
					if ax&4 == 0 {
					} else {
						ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
						D = ay - 4
						az = *(*int32)(unsafe.Add(a, uint32(D)))
						E = az - 1
						*(*int32)(unsafe.Add(a, uint32(D))) = E
						if E != 0 {
						} else {
							aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
							F = aA - 4
							if F == 25542640 {
							} else {
								m.StepsLeft = c - 1
								Fn1062(m, F)
								a = m.M
								c = m.StepsLeft
							}
						}
					}
				}
			}
		}
	}
	m.G0 = b + 176
	m.StepsLeft = c
	return
}
func Fn10303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bb, e, bc, bd, r, d, i, ab, be, s, ac, ad, ae, bf, l int32
	var t, D, af, ag, ah, ai, E, F, aj, ak, al, u, f, am, n, an int32
	var ao, G, H, ap, bg, aq, ar, bh, bi, I, as, bj, o, at, au, bk int32
	var av, aw, g, ax, ay, J, az, K, aA, v, bl, aB, L, N, aC, w int32
	var bm, aD, O, aE, bn, p, bo, aF, bp, c, aG, bq, br, bs, bt, bu int32
	var aH, aI, aJ, bv, aK, P, q, Q, aL, aM, bw, aN, bx, aO, R, h int32
	var x, S, T, y, aP, aQ, U, V, by, aR, aS, z, aT, aU, aV, W int32
	var aW, aX, bz, A, j, aY, bA, X, aZ, a0, bB, a1, Y, k, a2, a3 int32
	var Z, a4, a5, B, a6, a7, a8, aa, a9, bC int32
	var bD, ba float64
	C = 0
	bb = m.G0
	e = bb - 144
	m.G0 = e
	bc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if C < bc {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if r < 0 {
		goto j
	}
	d = r >> 5
k:
	if uint32(d) <= uint32(l1) {
		goto a
	}
	i = l1 + 1
	ab = 32767
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r&2 != 0 {
		goto l
	}
	s = be
m:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(s+l1<<1))))
	switch ac - 43 {
	case 0:
		goto n
	default:
		l = i
		t = ac
		D = C
		af = ab
	case 2:
		goto o
	}
p:
	if t == 8734 {
		goto q
	}
	if 9 < uint32((t-48)&65535) {
		goto a
	}
	ag = d - l
	if uint32(ag) <= uint32(d) {
		goto r
	}
	ah = 0
s:
	ai = 1
	E = l2 - l
	F = s + l<<(uint(ai)%32)
	aj = t
	ak = C
	al = ah + ai
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = ak*10 + aj - 48
	if af < u {
		goto a
	}
	if E == 0 {
		goto u
	}
	av = al - 1
	if av == 0 {
		goto a
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32((aw-48)&65535) < 10 {
		E = E - 1
		F = F + 2
		aj = aw
		ak = u
		al = av
		goto t
	}
a:
	g = l2 - l1
	if 127 < g {
		goto b
	}
	if l1 < d {
		goto v
	}
	ax = d
w:
	ay = 0
	if ay <= l1 {
		goto x
	}
	J = ay
y:
	az = d - J
	if g < az {
		goto z
	}
	K = az
A:
	aA = 0
	if aA <= g {
		goto B
	}
	v = aA
C:
	if 0 < v {
		goto D
	}
E:
	if uint32(v) <= 127 {
		goto F
	}
G:
	p = e + 16
	m.StepsLeft = b - 1
	bo = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	if bo < g {
		goto b
	}
	aF = e + 12
	bp = m.G0
	c = bp - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	m.StepsLeft = b - 1
	Fn1005(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aG = 1
	m.StepsLeft = b - 1
	bD = Fn1057(m, c, aG, aG)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		goto H
	}
I:
	m.G0 = c + 128
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bt != p+g {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10306(m, l0, bD, l1, g, l5)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = e + 144
	m.StepsLeft = b
	return
b:
	if l4 != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 65799
	goto c
q:
	if base.B2i32(l3 == 0)|base.B2i32(l2 != l) != 0 {
		goto b
	}
	if D != 0 {
		goto L
	}
	ba = math.Float64frombits(uint64(0x7ff0000000000000))
M:
	m.StepsLeft = b - 1
	Fn10306(m, l0, ba, l1, l2-l1, l5)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto c
j:
	d = bd
	goto k
g:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(s+i<<1))))
	l = l1 + 2
	t = bf
	D = ae
	af = ad
	goto p
n:
	if l2 == i {
		goto b
	}
	if uint32(d) <= uint32(i) {
		goto a
	}
	ad = ab
	ae = 0
	goto g
o:
	if l2 == i {
		goto b
	}
	if uint32(d) <= uint32(i) {
		goto a
	}
	ad = 32768
	ae = 1
	goto g
l:
	s = l0 + 14
	goto m
r:
	ah = ag
	goto s
u:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if am <= n {
		goto N
	}
	I = n
	as = f
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = I + 1
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	o = bj + I<<4
	at = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = at
	if D != 0 {
		goto P
	}
	au = u
Q:
	*(*uint16)(unsafe.Add(a, uint32(o)+10)) = uint16(au)
	bk = l2 - l1
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(o))) = 12
	goto c
N:
	if n <= 0 {
		goto f
	}
	an = n << 5
	if an == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	ao = Fn1061(m, an)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		goto f
	}
	G = ao
S:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = am << 4
	if ap != 0 {
		goto T
	}
U:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aq = 0
	if base.B2i32(bg == aq)|base.B2i32(H == 25542640) == aq {
		goto V
	}
W:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n << (uint(ar) % 32)
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	I = bi
	as = bh
	goto O
R:
	G = 25542640
	goto S
T:
	base.MemoryCopy(m, G, H, ap)
	goto U
V:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto W
P:
	au = at - u
	goto Q
v:
	ax = l1
	goto w
x:
	J = ax
	goto y
z:
	K = g
	goto A
B:
	v = K
	goto C
D:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r&2 != 0 {
		goto X
	}
	aB = bl
Y:
	L = J<<1 + aB
	N = e + 16
	aC = K + 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(w) <= 127 {
		goto aa
	}
ab:
	aD = 0
ac:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aD)
	O = 1
	aE = aC - O
	if O < aE {
		L = L + 2
		N = N + O
		aC = aE
		goto Z
	}
	goto E
X:
	aB = l0 + 14
	goto Y
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>3)&8188)+uint32(_consts[81])))
	if int32(uint32(bm)>>(uint(w)%32))&1 != 0 {
		aD = w
		goto ac
	}
	goto ab
F:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(e+16+v))) = uint8(bn)
	goto G
H:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bq + (p + (br - bs))
	goto I
L:
	ba = math.Float64frombits(uint64(0xfff0000000000000))
	goto M
J:
	bu = m.G0
	aH = bu - 16
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = l1
	aI = 15
	if l1 <= aI {
		goto ad
	}
	aK = l1 - 15
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	Q = q >> 5
	if q < 0 {
		goto ae
	}
	aL = Q
af:
	if uint32(aL) <= uint32(aK) {
		R = Q
		h = aI
		x = q
		S = P
		goto h
	}
	aM = 14
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q&2 != 0 {
		goto ag
	}
	aN = bw
ah:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1+aN))))
	if bx&64512 == 56320 {
		goto ai
	}
	aO = 15
aj:
	R = Q
	h = aO
	x = q
	S = P
h:
	T = l1 - h
	if x < 0 {
		goto ak
	}
	y = R
al:
	if T < y {
		goto am
	}
	aP = y
an:
	aQ = 0
	if aQ <= T {
		goto ao
	}
	U = aQ
ap:
	V = l0 + 14
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x&2 != 0 {
		goto aq
	}
	aR = by
ar:
	aS = U<<1 + aR
	z = l4 + 8
	if aS == z {
		goto d
	}
	aT = y - U
	if h < aT {
		goto as
	}
	aU = aT
at:
	aV = 0
	if aV <= h {
		goto au
	}
	W = aV
av:
	if W <= 0 {
		goto d
	}
	aW = W << 1
	if aW == 0 {
		goto d
	}
	base.MemoryCopy(m, z, aS, aW)
d:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = z
	aX = 0
	*(*uint16)(unsafe.Add(a, uint32(z+h<<1))) = uint16(aX)
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if A < aX {
		goto aw
	}
	j = A >> 5
ax:
	aY = j - l1
	if aY <= 15 {
		goto ay
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aZ = l1 + 14
	if uint32(j) <= uint32(aZ) {
		goto az
	}
	if A&2 != 0 {
		goto aA
	}
	a0 = X
aB:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1+a0))))
	if bB&64512 == 55296 {
		goto aC
	}
	a1 = 15
aD:
	Y = X
	k = a1
i:
	if l1 < j {
		goto aE
	}
	a2 = j
aF:
	a3 = 0
	if a3 <= l1 {
		goto aG
	}
	Z = a3
aH:
	if A&2 != 0 {
		goto aI
	}
	a4 = Y
aJ:
	a5 = Z<<1 + a4
	B = l4 + 40
	if a5 == B {
		goto e
	}
	a6 = j - Z
	if k < a6 {
		goto aK
	}
	a7 = a6
aL:
	a8 = 0
	if a8 <= k {
		goto aM
	}
	aa = a8
aN:
	if aa <= 0 {
		goto e
	}
	a9 = aa << 1
	if a9 == 0 {
		goto e
	}
	base.MemoryCopy(m, B, a5, a9)
e:
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = B
	bC = 0
	*(*uint16)(unsafe.Add(a, uint32(B+k<<1))) = uint16(bC)
	goto K
ad:
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = aJ >> 5
	h = l1
	x = aJ
	S = bv
	goto h
ae:
	aL = P
	goto af
ag:
	aN = l0 + aM
	goto ah
ai:
	aO = aM
	goto aj
ak:
	y = S
	goto al
am:
	aP = T
	goto an
ao:
	U = aP
	goto ap
aq:
	aR = V
	goto ar
as:
	aU = h
	goto at
au:
	W = aU
	goto av
aw:
	j = bz
	goto ax
ay:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = bA
	k = aY
	goto i
az:
	Y = X
	k = 15
	goto i
aA:
	a0 = V
	goto aB
aC:
	a1 = 14
	goto aD
aE:
	a2 = l1
	goto aF
aG:
	Z = a2
	goto aH
aI:
	a4 = V
	goto aJ
aK:
	a7 = k
	goto aL
aM:
	aa = a7
	goto aN
}
func Fn10367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ae, b, af, y, ag, i, ah, o, z, A, ai, p, B, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, C, D, E, F, G, H, I, J int32
	var K, at, au, av, L, aw, ax, ay, f, j, q, az, aA, aB, aC, aD int32
	var r, s, aE, aF, N, O, k, aG, aH, aI, t, aJ, e, aK, aL, aM int32
	var aN, P, aO, l, aP, d, Q, R, S, n, g, aQ, T, aR, U, aS int32
	var aT, u, aU, aV, aW, aX, aY, V, aZ, a0, v, a1, a2, W, a3, X int32
	var a4, Y, a5, a6, Z, a7, aa, a8, ab, a9, ac int32
	var w, ba, bb, bc, x, ad, bd, be, bf, bg int64
	var bh, bi float64
	_, _ = aZ, a0
	h = 0
	ae = m.G0
	b = ae - 208
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25882208
	if b != l2 {
		goto i
	}
j:
	C = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(C)
	D = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	E = 72
	F = l2 + E
	G = 0
	m.StepsLeft = c - 1
	H = Fn8750(m, b+E, F, G)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	I = 136
	J = l2 + I
	m.StepsLeft = c - 1
	K = Fn8750(m, b+I, J, G)
	a = m.M
	c = m.StepsLeft
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bc
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+28))
	m.StepsLeft = c - 1
	L = m.T0[av].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	m.StepsLeft = c - 1
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	if uint32(ay) <= uint32(L) {
		v = 1
		goto d
	}
	f = L
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == az {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	m.StepsLeft = c - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = aC
	s = base.B2i32(aD != q)
m:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	m.StepsLeft = c - 1
	N = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	c = m.StepsLeft
	if N != 0 {
		goto n
	}
	O = 0
o:
	if O != 0 {
		e = f
		goto a
	}
	if s != 0 {
		goto p
	}
	if N == 0 {
		goto q
	}
	e = f + 4
a:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	m.StepsLeft = c - 1
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	if uint32(e) < uint32(aM) {
		f = e
		goto k
	}
	v = r
d:
	*(*int32)(unsafe.Add(a, uint32(K))) = 25837860
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if a1&4 == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	W = a2 - 4
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	X = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Y = a4 - 4
	if Y == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, Y)
	a = m.M
	c = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(H))) = 25837860
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if a5&4 == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Z = a6 - 4
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ab = a8 - 4
	if ab == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25882208
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if a9 != 1 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ac == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, ac)
	a = m.M
	c = m.StepsLeft
e:
	m.G0 = b + 208
	m.StepsLeft = c
	return v
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if af == 1 {
		goto r
	}
s:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+56)))
	if ah == 1 {
		goto t
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
f:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ap)
	bh = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bh
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	goto j
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if y != 25542640 {
		goto u
	}
v:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(ag)
	goto s
u:
	m.StepsLeft = c - 1
	Fn1062(m, y)
	a = m.M
	c = m.StepsLeft
	goto v
t:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != 0 {
		goto w
	}
	p = i
	B = h
x:
	if p == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	base.MemoryCopy(m, B, aj, p)
	goto f
w:
	z = 1
	m.StepsLeft = c - 1
	A = Fn1063(m, z, o)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	p = ai
	B = A
	goto x
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = at
	if l2 != b {
		goto y
	}
z:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = bf
	V = 0
	m.StepsLeft = c - 1
	aZ = Fn8750(m, F, H, V)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	a0 = Fn8750(m, J, K, V)
	a = m.M
	c = m.StepsLeft
	bg = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l2)+200)) = bg
	v = r
	goto d
l:
	r = 1
	s = 0
	goto m
n:
	O = s
	goto o
p:
	k = f + 4
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	m.StepsLeft = c - 1
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = m.StepsLeft
	if uint32(aI) <= uint32(k) {
		e = k
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(t == aJ)|base.B2i32(t <= q) != 0 {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	e = k
	goto a
y:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+56)))
	if aN == 1 {
		goto A
	}
B:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = l
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = x
	*(*uint8)(unsafe.Add(a, uint32(l2)+17)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = x
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aP == 1 {
		goto C
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = bd
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = aT
g:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = aV
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = u
	be = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = be
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aW
	bi = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(l2)+24)) = bi
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = aX
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(aY)
	goto z
A:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if P != 25542640 {
		goto D
	}
E:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+56)) = uint8(aO)
	goto B
D:
	m.StepsLeft = c - 1
	Fn1062(m, P)
	a = m.M
	c = m.StepsLeft
	goto E
C:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto F
	}
	U = l
G:
	if d == 0 {
		u = d
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	base.MemoryCopy(m, U, aS, d)
	u = d
	goto g
F:
	Q = 1
	ad = base.I64_extend_i32_u(Q) * base.I64_extend_i32_u(d)
	R = base.I32_wrap_i64(ad)
	if uint32(Q|d) < 65536 {
		n = R
		goto H
	}
	if base.I32_wrap_i64(int64(uint64(ad)>>32)) != 0 {
		goto I
	}
	S = R
J:
	n = S
H:
	m.StepsLeft = c - 1
	g = Fn1061(m, n)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		goto h
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	T = 0
	if base.B2i32(aQ&3 == T)|base.B2i32(n == T) != 0 {
		goto h
	}
	base.MemoryFill(m, g, int32(0), n)
h:
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+56)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = g
	U = g
	goto G
I:
	S = -1
	goto J
}
func Fn10623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, c, al, am, an, v, ao, w, ap, x, aq, j, y, f, ar, z int32
	var as, at, A, B, C, au, av, aw, D, ax, E, ay, F, G, H, k int32
	var g, I, l, J, K, L, n, h, N, d, o, az, O, e, P, aA int32
	var aB, Q, R, S, aC, T, p, U, V, W, X, aD, Y, Z, q, aE int32
	var aF, aG, aa, aH, ab, aI, ac, r, ad, aJ, aK, aL, aM, ae, s, aN int32
	var t, u, i, aO, af, ag, ah, ai, aP, aQ, aR, aS, aj int32
	_, _, _, _, _, _, _, _, _ = au, aC, aE, aG, aJ, aM, aO, aQ, aS
	ak = m.G0
	c = ak - 16
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < al {
		am = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
		if am&4 == 0 {
		} else {
			an = *(*int32)(unsafe.Add(a, uint32(l5)+16))
			v = an - 4
			ao = *(*int32)(unsafe.Add(a, uint32(v)))
			w = ao - 1
			*(*int32)(unsafe.Add(a, uint32(v))) = w
			if w != 0 {
			} else {
				ap = *(*int32)(unsafe.Add(a, uint32(l5)+16))
				x = ap - 4
				if x == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, x)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		aq = 1
		*(*uint16)(unsafe.Add(a, uint32(l5)+4)) = uint16(aq)
		*(*int64)(unsafe.Add(a, uint32(l5)+12)) = 0
	} else {
		j = 0
		y = l0 >> 31
		f = l0 ^ y - y
		if base.B2i32(l2 == j)|base.B2i32(1000 <= uint32(f))&(base.B2i32(l4 == j)|base.B2i32(59999 < uint32(f))) == j {
			ar = 90
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ar)
			z = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+4)))
			if z&1 != 0 {
				as = 2
				*(*uint16)(unsafe.Add(a, uint32(l5)+4)) = uint16(as)
				C = 0
			} else {
				at = *(*int32)(unsafe.Add(a, uint32(l5)+8))
				A = base.I32_extend16_s(z)
				if A < 0 {
					B = at
				} else {
					B = A >> 5
				}
				C = B
			}
			m.StepsLeft = b - 1
			au = Fn8759(m, l5, 0, C, c, 0, 1)
			a = m.M
			b = m.StepsLeft
		} else {
			if 86400000 <= uint32(f) {
				av = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
				if av&4 == 0 {
				} else {
					aw = *(*int32)(unsafe.Add(a, uint32(l5)+16))
					D = aw - 4
					ax = *(*int32)(unsafe.Add(a, uint32(D)))
					E = ax - 1
					*(*int32)(unsafe.Add(a, uint32(D))) = E
					if E != 0 {
					} else {
						ay = *(*int32)(unsafe.Add(a, uint32(l5)+16))
						F = ay - 4
						if F == 25542640 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, F)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
				G = 1
				*(*uint16)(unsafe.Add(a, uint32(l5)+4)) = uint16(G)
				*(*int64)(unsafe.Add(a, uint32(l5)+12)) = 0
				*(*int32)(unsafe.Add(a, uint32(l6))) = G
			} else {
				H = 3600000
				k = base.I32_div_u_s(f, H)
				*(*int32)(unsafe.Add(a, uint32(c))) = k
				g = f - k*H
				I = 60000
				l = base.I32_div_u_s(g, I)
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
				J = g - l*I
				K = base.I32_div_u_s(J&65535, int32(1000))
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
				L = 1
				if l4 != 0 {
					n = L
				} else {
					n = 2
				}
				h = base.B2i32(l3 == 0)
				if uint32(n) <= uint32(h) {
					d = L
				} else {
					if l4 != 0 {
						N = l
					} else {
						N = K
					}
					if N != 0 {
						d = n
					} else {
						if l3 == 0 {
							d = h
						} else {
							if l4 != 0 {
								d = h
							} else {
								d = h | base.B2i32(60000 <= uint32(g))
							}
						}
					}
				}
				if 0 <= l0 {
					e = 43
				} else {
					o = 45
					if 3600000 <= uint32(f) {
						e = o
					} else {
						if d == 0 {
							e = 43
						} else {
							if 59999 < uint32(g) {
								e = o
							} else {
								if d == 1 {
									e = 43
								} else {
									if 999 < uint32(J) {
										e = o
									} else {
										if d == 2 {
											e = 43
										} else {
											az = *(*int32)(unsafe.Add(a, uint32(c)+12))
											if az != 0 {
												O = 45
											} else {
												O = 43
											}
											e = O
										}
									}
								}
							}
						}
					}
				}
				*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(e)
				P = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+4)))
				if P&1 != 0 {
					aA = 2
					*(*uint16)(unsafe.Add(a, uint32(l5)+4)) = uint16(aA)
					S = 0
				} else {
					aB = *(*int32)(unsafe.Add(a, uint32(l5)+8))
					Q = base.I32_extend16_s(P)
					if Q < 0 {
						R = aB
					} else {
						R = Q >> 5
					}
					S = R
				}
				m.StepsLeft = b - 1
				aC = Fn8759(m, l5, 0, S, c+14, 0, 1)
				a = m.M
				b = m.StepsLeft
				if l1 != 0 {
					T = d + 1
					p = c
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						U = *(*int32)(unsafe.Add(a, uint32(p)))
						V = 10
						W = base.I32_div_s(U, V)
						X = 48
						aD = W + X
						*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aD)
						Y = c + 14
						Z = 0
						q = 1
						m.StepsLeft = b - 1
						aE = Fn8749(m, l5, Y, Z, q)
						a = m.M
						b = m.StepsLeft
						aF = U - W*V + X
						*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aF)
						m.StepsLeft = b - 1
						aG = Fn8749(m, l5, Y, Z, q)
						a = m.M
						b = m.StepsLeft
						aa = T - q
						if aa != 0 {
							T = aa
							p = p + 4
							continue
						}
						break
						break
					}
				} else {
					aH = base.I32_div_u_s(f, int32(36000000))
					ab = 48
					aI = aH | ab
					*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aI)
					ac = c + 14
					r = 0
					ad = 1
					m.StepsLeft = b - 1
					aJ = Fn8749(m, l5, ac, r, ad)
					a = m.M
					b = m.StepsLeft
					aK = base.I32_rem_u_s(k, int32(10))
					aL = aK | ab
					*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aL)
					m.StepsLeft = b - 1
					aM = Fn8749(m, l5, ac, r, ad)
					a = m.M
					b = m.StepsLeft
					if d == r {
					} else {
						ae = d
						s = c + 4
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							aN = 58
							*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aN)
							t = c + 14
							u = 0
							i = 1
							m.StepsLeft = b - 1
							aO = Fn8749(m, l5, t, u, i)
							a = m.M
							b = m.StepsLeft
							af = *(*int32)(unsafe.Add(a, uint32(s)))
							ag = 10
							ah = base.I32_div_s(af, ag)
							ai = 48
							aP = ah + ai
							*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aP)
							m.StepsLeft = b - 1
							aQ = Fn8749(m, l5, t, u, i)
							a = m.M
							b = m.StepsLeft
							aR = af - ah*ag + ai
							*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aR)
							m.StepsLeft = b - 1
							aS = Fn8749(m, l5, t, u, i)
							a = m.M
							b = m.StepsLeft
							aj = ae - i
							if aj != 0 {
								ae = aj
								s = s + 4
								continue
							}
							break
							break
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
}
func Fn11027(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, af, d, ag, ah, ai, e, k, aj, t, ak, u, al, v, am, an int32
	var w, ao, x, ap, y, aq, ar, z, as, A, at, B, au, l, av, b int32
	var C, D, E, aw, F, G, ax, ay, H, az, aA, aB, aC, aD, I, J int32
	var aE, aF, aG, n, g, aH, K, L, N, aI, aJ, O, aK, P, aL, Q int32
	var aM, R, aN, S, aO, T, U, o, aP, V, p, f, W, X, aQ, q int32
	var Y, aR, r, Z, aa, aS, ab, s, i, aT, aU, ac, aV, ad, aW, ae int32
	var h int32
	var aX int64
	_, _ = aF, aI
	j = 0
	af = m.G0
	d = af - 96
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(l5)))
	if j < ag {
		h = j
		goto a
	}
	if l3 == 0 {
		goto m
	}
	if 0 <= l4 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	h = j
a:
	m.G0 = d + 96
	m.StepsLeft = c
	return h
g:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l6
	aX = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aX
	av = m.G0
	b = av - 352
	m.G0 = b
	C = d + 16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 220
	aw = 65
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(aw)
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 25894572
	F = 1
	G = l0 + E>>(uint(F)%32)
	if E&F != 0 {
		goto p
	}
	H = D
q:
	m.StepsLeft = c - 1
	m.T0[H].(func(*base.Module, int32, float64, int32, int32, int32))(m, G, l1, l2, b+68, l5)
	a = m.M
	c = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < az {
		goto b
	}
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
	aB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if aD != 0 {
		goto r
	}
	I = b + 76
s:
	J = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	m.StepsLeft = c - 1
	aF = Fn8749(m, b+4, aB<<1+I, J, aE)
	a = m.M
	c = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+8)))
	if n < J {
		goto t
	}
	g = n >> 5
u:
	if g != 0 {
		goto v
	}
	O = n
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25837860
	if O&4 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = aK - 4
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aL - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = aM - 4
	if R == 25542640 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 25879664
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	if aN == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if S == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, S)
	a = m.M
	c = m.StepsLeft
h:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if aO != 1 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T != 25542640 {
		goto x
	}
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if U == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, U)
	a = m.M
	c = m.StepsLeft
i:
	m.G0 = b + 352
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	if o <= 0 {
		goto z
	}
	i = j
A:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25837860
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aT&4 == 0 {
		h = i
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ac = aU - 4
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = aV - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		h = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ae = aW - 4
	if ae == 25542640 {
		h = i
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, ae)
	a = m.M
	c = m.StepsLeft
	h = i
	goto a
n:
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25837860
	e = d + 24
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if k&16 == 0 {
		goto B
	}
c:
	goto g
m:
	if l4 != 0 {
		goto o
	}
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25837860
	goto g
B:
	if l3 == 0 {
		goto C
	}
	if l4 < 0 {
		goto D
	}
	if k&4 == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = ar - 4
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	A = as - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = at - 4
	if B == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l3
	au = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l4
	goto c
C:
	if k&4 == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = aj - 4
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ak - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = al - 4
	if v == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, v)
	a = m.M
	c = m.StepsLeft
e:
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(am)
	goto c
D:
	if k&4 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = an - 4
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ao - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = ap - 4
	if y == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, y)
	a = m.M
	c = m.StepsLeft
f:
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aq)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto c
p:
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+D)))
	H = ay
	goto q
r:
	I = aC
	goto s
t:
	g = aG
	goto u
v:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n&2 != 0 {
		goto E
	}
	K = aH
F:
	L = 0
	if L < g {
		goto G
	}
	N = L
H:
	m.StepsLeft = c - 1
	aI = Fn8749(m, d+24, K, g>>31&g, N)
	a = m.M
	c = m.StepsLeft
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	O = aJ
	goto w
E:
	K = b + 10
	goto F
G:
	N = g
	goto H
x:
	m.StepsLeft = c - 1
	Fn1062(m, T)
	a = m.M
	c = m.StepsLeft
	goto y
z:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	p = base.I32_extend16_s(V)
	if p < 0 {
		goto I
	}
	f = p >> 5
J:
	W = 1
	X = 0
	if base.B2i32(l3 == X)&base.B2i32(l4 != X)|V&W != 0 {
		s = W
		goto j
	}
	if base.B2i32(l4 < f)|base.B2i32(f <= 0) != 0 {
		r = o
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if p&2 != 0 {
		goto K
	}
	q = aQ
L:
	if q == l3 {
		r = o
		goto k
	}
	Y = f << 1
	if Y != 0 {
		goto M
	}
N:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)))
	r = aR
k:
	Z = 0
	if base.B2i32(f < Z)|base.B2i32(Z < r) != 0 {
		goto l
	}
	if uint32(f) < uint32(l4) {
		goto O
	}
	if l4 == f {
		goto P
	}
	ab = 15
Q:
	s = ab
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = s
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	i = f
	goto A
I:
	f = aP
	goto J
K:
	q = d + 30
	goto L
M:
	base.MemoryCopy(m, l3, q, Y)
	goto N
O:
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+f<<1))) = uint16(aa)
	aS = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aS == -124 {
		s = aa
		goto j
	}
	goto l
P:
	ab = -124
	goto Q
}
