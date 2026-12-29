//go:build !arm64 && !amd64

package p76

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p75"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn269(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bO, c, d, U, V, bP, g, bQ, o, W, X, h, p, l, aE int32
	var aF, bR, aG, aH, aI, s, bS, aJ, aK, aL, Y, aM, aN, aO, aP, aQ int32
	var aR, aS, bT, t, bU, aT, aU, aV, bV, u, bW, aW, F, Z, aa, bX int32
	var bY, bZ, aX, aY, ab, aZ, b0, a0, v, w, b1, ac, a1, a2, b2, a3 int32
	var b3, x, b4, a4, G, ad, ae, b5, b6, b7, af, a5, a6, b8, b9, y int32
	var ca, a7, H, ag, ah, cb, cc, cd, ai, a8, a9, ce, ba, I, J, q int32
	var K, bb, aj, bc, bd, cf, cg, ch, ci, cj, ck, cl, be, cm, cn, co int32
	var cp, cq, cr, i, f, z, bf, bg, cs, ak, ct, A, bh, cu, cv, cw int32
	var cx, bi, al, cy, bj, cz, bk, cA, bl, cB, cC, cD, cE, bm, bn, cF int32
	var cG, am, bo, L, B, bp, cH, N, cI, j, k, cJ, an, bq, n, br int32
	var ao, cK, cL, O, ap, P, cM, cN, cO, aq, bs, bt, cP, ar, bu, as int32
	var at, Q, au, av, C, aw, ax, bv, bw, bx, by, R, bz, bA, bB, bC int32
	var bD, ay, bE, D, cQ, az, bF, bG, cR, bH, cS, E, cT, bI, S, aA int32
	var aB, cU, cV, cW, aC, bJ, bK, cX, aD, cY, e, r int32
	var bL, bM, bN int64
	_, _, _, _, _, _ = bQ, bS, bU, b1, cI, cQ
	T = 0
	bO = m.G0
	c = bO - 112
	m.G0 = c
	d = l0 + 52
	U = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bQ = base.B2i32(2 < uint32(g))
	if 2 < uint32(g) {
		goto l
	}
	o = g
m:
	if uint32(o) <= uint32(V) {
		goto n
	}
	if 2 < uint32(g) {
		goto o
	}
	aF = d
p:
	bR = *(*int32)(unsafe.Add(a, uint32(V<<2+aF)))
	aG = V + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aG
	aH = bR & 16777215
	if aG != o {
		r = aH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	if 2 < uint32(g) {
		goto q
	}
	aI = 60
r:
	*(*int32)(unsafe.Add(a, uint32(l0+aI))) = 0
	r = aH
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return r
a:
	z = l0 + 8
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0))) = bg
	if bf != bg {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak == ct {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak + 2
	A = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if uint32((A - -8192)&65535) <= 63487 {
		goto t
	}
	bi = A & 65535
	if 56319 < uint32(bi) {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if al == cy {
		goto c
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if bj&64512 != 56320 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = al + 2
	cz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bk = bi<<10 + bj - 56613888
	m.StepsLeft = b - 1
	cA = Fn256(m, cz, bk)
	a = m.M
	b = m.StepsLeft
	bm = bk
	bn = cA
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = cF
	bo = cG
v:
	if am == 1114112 {
		goto e
	}
	L = am
	B = bo
w:
	if B&1073741312 == 55296 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
e:
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	cI = base.B2i32(2 < uint32(N))
	if 2 < uint32(N) {
		goto y
	}
	j = N
z:
	if uint32(j) < uint32(f) {
		goto A
	}
	k = j - f
	if uint32(k) < 2 {
		r = i
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < uint32(N) {
		goto B
	}
	an = d
C:
	bq = 2
	n = an + f<<(uint(bq)%32)
	br = an + j<<(uint(bq)%32)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != br {
		goto D
	}
E:
	if 21 <= uint32(k) {
		goto F
	}
	C = n
	aw = 0
	ax = n + 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ax)))
	bw = 24
	bx = int32(uint32(bv) >> (uint(bw) % 32))
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bx) < uint32(int32(uint32(by)>>(uint(bw)%32))) {
		goto H
	}
I:
	ay = 4
	bE = ax + ay
	if n+k<<2 != bE {
		C = C + ay
		aw = aw - ay
		ax = bE
		goto G
	}
	r = i
	goto b
J:
	if l&1073676288 != 0 {
		goto K
	}
	Y = W - 44032
	if 11172 <= uint32(Y) {
		goto L
	}
	aN = 65535
	aO = Y & aN
	aP = 28
	aQ = base.I32_rem_u_s(aO, aP)
	aR = 588
	aS = base.I32_div_u_s(aO, aR)
	bT = base.I32_div_u_s((Y-aS*aR)&aN, aP)
	t = 2
	bU = base.B2i32(uint32(t) < uint32(g))
	if uint32(t) < uint32(g) {
		goto M
	}
	aT = t
N:
	if aT != o {
		goto O
	}
	bV = m.G0
	u = bV - 16
	m.G0 = u
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(aW) {
		goto P
	}
	F = aW
Q:
	if F == -1 {
		goto f
	}
	if F != 0 {
		goto R
	}
	Z = 0
S:
	if Z == -1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn394(m, u+8, d, Z+1)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aa != -2147483647 {
		goto T
	}
	m.G0 = u + 16
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = bZ
	aY = bY
	ab = h
U:
	*(*int32)(unsafe.Add(a, uint32(aX+aY<<2))) = bT + 4449
	aZ = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = b0 + aZ
	a0 = aS | 4352
	if aQ == 0 {
		i = a0
		f = aZ
		goto a
	}
	v = 2
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	b1 = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto V
	}
	ac = p
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(v) < uint32(w) {
		goto X
	}
	a2 = 2
Y:
	if a1 != a2 {
		goto Z
	}
	b3 = m.G0
	x = b3 - 16
	m.G0 = x
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(a4) {
		goto aa
	}
	G = a4
ab:
	if G == -1 {
		goto g
	}
	if G != 0 {
		goto ac
	}
	ad = 0
ad:
	if ad == -1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn394(m, x+8, d, ad+1)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ae != -2147483647 {
		goto ae
	}
	m.G0 = x + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	af = h
	a5 = b6
	a6 = b7
af:
	*(*int32)(unsafe.Add(a, uint32(a6+a5<<2))) = aQ + 4519
	b8 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b8 + 1
	i = a0
	f = v
	goto a
l:
	o = bP
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	if W == X {
		r = X
		goto b
	}
	h = l0 + 56
	p = l0 + 60
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = l & 1073741823
	if aE != 0 {
		goto J
	}
	i = W
	f = T
	goto a
o:
	aF = U
	goto p
q:
	aI = 56
	goto r
ag:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn413(m, c+16, l0, q-K, J+1, base.B2i32(I != 0), cp, bb)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = cr
	f = cq
	goto a
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn414(m, c+8, l0, q, J+2, base.B2i32(I != 0), cm, K)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = co
	f = cn
	goto a
ai:
	if uint32(l&63488^-1058816) < 4293855232 {
		goto aj
	}
	be = aM
ak:
	i = be
	f = T
	goto a
al:
	ba = 16
	I = l & ba
	J = l & 15
	q = int32(uint32(aE)>>(uint(ba)%32)) - 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(q) < uint32(K) {
		goto ah
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aj = bb + K
	if uint32(q) < uint32(aj) {
		goto ag
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = bc + aj
	if uint32(bd) <= uint32(q) {
		goto am
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn414(m, c+24, l0, q-aj, J+2, base.B2i32(I != 0), cj, bc)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = cl
	f = ck
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(a9+a8<<2))) = int32(uint32(l)>>15)&32767 | -16777216
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce + 1
	i = l & 32767
	f = T
	goto a
an:
	b9 = m.G0
	y = b9 - 16
	m.G0 = y
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(a7) {
		goto ao
	}
	H = a7
ap:
	if H == -1 {
		goto i
	}
	if H != 0 {
		goto aq
	}
	ag = 0
ar:
	if ag == -1 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn394(m, y+8, d, ag+1)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ah != -2147483647 {
		goto as
	}
	m.G0 = y + 16
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = h
	a8 = cc
	a9 = cd
	goto h
K:
	if l&65504 == 0 {
		goto al
	}
	s = 2
	bS = base.B2i32(uint32(s) < uint32(g))
	if uint32(s) < uint32(g) {
		goto at
	}
	aJ = s
au:
	if o == aJ {
		goto an
	}
	if uint32(s) < uint32(g) {
		goto av
	}
	aK = p
aw:
	if uint32(s) < uint32(g) {
		goto ax
	}
	aL = d
ay:
	ai = aK
	a8 = o
	a9 = aL
	goto h
at:
	aJ = g
	goto au
av:
	aK = h
	goto aw
ax:
	aL = U
	goto ay
L:
	aM = l & 65535
	if aM != 1 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 1605
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 6889127544371
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 6906307412000
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 6902012446282
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 6889127544377
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 137438955079
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 6889127544388
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 6764573491232
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 6910602380868
	m.StepsLeft = b - 1
	Fn395(m, d, c+44)
	a = m.M
	b = m.StepsLeft
	i = 1589
	f = 17
	goto a
M:
	aT = g
	goto N
O:
	if uint32(t) < uint32(g) {
		goto az
	}
	aU = d
aA:
	if uint32(t) < uint32(g) {
		goto aB
	}
	aV = p
aC:
	aX = aU
	aY = o
	ab = aV
	goto U
az:
	aU = U
	goto aA
aB:
	aV = h
	goto aC
aD:
	bX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	Fn193(m, aa, bX)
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
P:
	F = bW
	goto Q
R:
	Z = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(F)) % 32))
	goto S
T:
	if aa != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ac = h
	goto W
X:
	a2 = w
	goto Y
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(v) < uint32(w) {
		goto aE
	}
	a3 = d
aF:
	af = ac
	a5 = a1
	a6 = a3
	goto af
aE:
	a3 = b2
	goto aF
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	Fn193(m, ae, b5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	G = b4
	goto ab
ac:
	ad = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(G)) % 32))
	goto ad
ae:
	if ae != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	Fn193(m, ah, cb)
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
ao:
	H = ca
	goto ap
aq:
	ag = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(H)) % 32))
	goto ar
as:
	if ah != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn413(m, c+32, l0, q-bd, J+1, base.B2i32(I != 0), cf, cg)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i = ci
	f = ch
	goto a
aj:
	be = 65533
	goto ak
aI:
	aD = 25204144
	cY = m.G0
	e = cY - 32
	m.G0 = e
	if uint32(f) <= uint32(j) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	bM = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bM
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bM
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, aD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto aI
aK:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	cQ = base.B2i32(2 < uint32(D))
	if 2 < uint32(D) {
		goto aL
	}
	az = p
aM:
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 2 < uint32(D) {
		goto aN
	}
	bG = 2
aO:
	if bF != bG {
		goto aP
	}
	cS = m.G0
	E = cS - 16
	m.G0 = E
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 2 < uint32(bI) {
		goto aQ
	}
	S = bI
aR:
	if S == -1 {
		goto j
	}
	if S != 0 {
		goto aS
	}
	aA = 0
aT:
	if aA == -1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn394(m, E+8, d, aA+1)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if aB != -2147483647 {
		goto aU
	}
	m.G0 = E + 16
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = h
	bJ = cV
	bK = cW
aV:
	*(*int32)(unsafe.Add(a, uint32(bK+bJ<<2))) = B<<24 | L
	cX = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cX + 1
	goto d
s:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = bf
	B = cs
	goto w
t:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv+int32(uint32(A)>>5)&2046))))
	cx = *(*int32)(unsafe.Add(a, uint32(cu+(cw+A&63)<<2)))
	am = A
	bo = cx
	goto v
c:
	bl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+2046)))
	cD = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(cC<<2+cD+244)))
	bm = 65533
	bn = cE
	goto u
x:
	bp = 55552
	if B&bp != bp {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn415(m, d, L)
	a = m.M
	b = m.StepsLeft
	goto d
y:
	j = cH
	goto z
B:
	an = cJ
	goto C
D:
	cK = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	O = n
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 4278190080 <= uint32(ap) {
		goto aX
	}
aY:
	bt = O + 4
	if bt != br {
		O = bt
		goto aW
	}
	goto E
aX:
	P = ap & 16777215
	if uint32(P) <= 65535 {
		goto aZ
	}
	m.StepsLeft = b - 1
	cO = Fn256(m, ao, P)
	a = m.M
	b = m.StepsLeft
	aq = cO
a0:
	if aq&1073741312 == 55296 {
		goto a1
	}
	bs = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(O))) = bs | P
	goto aY
aZ:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cL+int32(uint32(P)>>5)&524286))))
	cN = *(*int32)(unsafe.Add(a, uint32(cK+(cM+ap&63)<<2)))
	aq = cN
	goto a0
a1:
	bs = aq << 24
	goto a2
F:
	cP = m.G0
	ar = cP - 4096
	m.G0 = ar
	bu = 2000000
	if uint32(bu) <= uint32(k) {
		goto a3
	}
	as = k
a4:
	at = k - int32(uint32(k)>>1)
	if uint32(at) < uint32(as) {
		goto a5
	}
	Q = at
a6:
	if 1025 <= uint32(Q) {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn498(m, n, k, ar, 1024, base.B2i32(uint32(k) < 65))
	a = m.M
	b = m.StepsLeft
a8:
	m.G0 = ar + 4096
	r = i
	goto b
a9:
	m.StepsLeft = b - 1
	Fn191(m, 4, au)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn195(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	as = bu
	goto a4
a5:
	Q = as
	goto a6
a7:
	if 1073741823 < uint32(at) {
		goto k
	}
	au = Q << 2
	if 2147483645 <= uint32(au) {
		goto k
	}
	m.StepsLeft = b - 1
	av = Fn1061(m, au)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn498(m, n, k, av, Q, base.B2i32(uint32(k) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto a8
H:
	R = 0
	bz = by
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R+C+4))) = bz
	if R == aw {
		bD = n
		goto bb
	}
	bA = R - 4
	bB = bA + C
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(bx) < uint32(int32(uint32(bC)>>24)) {
		R = bA
		bz = bC
		goto ba
	}
	bD = bB + 4
bb:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bv
	goto I
aL:
	az = h
	goto aM
aN:
	bG = D
	goto aO
aP:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < uint32(D) {
		goto bc
	}
	bH = d
bd:
	aC = az
	bJ = bF
	bK = bH
	goto aV
bc:
	bH = cR
	goto bd
be:
	cU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	Fn193(m, aB, cU)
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
aQ:
	S = cT
	goto aR
aS:
	aA = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(S)) % 32))
	goto aT
aU:
	if aB != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	bN = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bN
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bN
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, aD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if base.B2i32(uint32(f) <= uint32(j))|base.B2i32(uint32(j) < uint32(j)) != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	bL = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | bL
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | bL
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, aD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var an, b, p, ao, ap, q, r, s, aq, ar, as, t, at, u, v, w int32
	var au, x, f, y, z, A, B, av, aw, ax, C, ay, az, D, aA, aB int32
	var aC, d, E, aD, F, h, G, aE, e, g, H, I, aF, aG, J, aH int32
	var aI, aJ, K, aK, aL, aM, aN, L, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, N, aY, aZ, a0, O, n, a1, i, P, j, Q, R, S, a2 int32
	var T, k, U, V, W, a3, X, l, Y, Z, aa, a4, ab, ac, o, ad int32
	var ae, af, ag, a5, ah, ai, aj, ak, al, am, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int64
	var bT, bU, bV, bW, bX, bY, bZ int64
	an = m.G0
	b = an - 32
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if p == ao {
		goto d
	}
e:
	aC = m.G0
	d = aC - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 21525133
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 21525460
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	aD = m.G0
	F = 16
	h = aD - F
	m.G0 = h
	G = d + 20
	bj = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = bj
	aE = m.G0
	e = aE - F
	m.G0 = e
	g = h + 4
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I&E != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	m.StepsLeft = c - 1
	Fn535(m, e, 25335264, aJ, aK, aL)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bZ
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(am)
	a6 = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(a6)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak
	goto a
c:
	bW = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bX
	ak = ai
	al = aj
	am = 0
	goto b
g:
	ah = n + 5776
	ai = ah
	aj = ah
	goto c
h:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = ac - 1911
	if o <= ab {
		goto i
	}
	bS = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	ad = 1
	ae = ad
	af = ad
	ag = o
j:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(ae)
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	goto a
k:
	X = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l <= X {
		goto l
	}
	bM = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Z = X
	aa = l
m:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(Z)
	a4 = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	goto a
n:
	T = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k <= T {
		goto o
	}
	bG = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	V = T
	W = k
p:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(V)
	a3 = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	goto a
q:
	P = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if j <= P {
		goto r
	}
	bA = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bB
	R = P
	S = j
s:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bD
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(R)
	a2 = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	goto a
t:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if a1 != 0 {
		goto g
	}
	i = n + 276
	if i <= 0 {
		goto u
	}
	bw = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	ak = i
	al = i
	am = 1
	goto b
v:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aY)
	aZ = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(aZ)
	bu = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = a0 + 543
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	goto a
w:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aW)
	aX = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(aX)
	bs = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N
	goto a
x:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	m.StepsLeft = c - 1
	Fn333(m, b, l1+4, aS, aT, aU)
	a = m.M
	c = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aV
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = br
	goto a
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	m.StepsLeft = c - 1
	Fn333(m, b, l1+4, aO, aP, aQ)
	a = m.M
	c = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aR
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto a
z:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aM)
	aN = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(aN)
	bk = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	goto a
d:
	switch p - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto t
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
	case 8:
		goto n
	case 9:
		goto k
	case 10:
		goto z
	case 11:
		goto y
	case 12:
		goto x
	case 13:
		goto w
	case 14:
		goto h
	default:
		goto v
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if aA == aB {
		goto q
	}
	goto e
F:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(ay)
	az = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(az)
	bh = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bi
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	goto a
E:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aw)
	ax = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(ax)
	bf = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	goto a
D:
	x = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f <= x {
		goto G
	}
	bb = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	if uint32(f) < 1000 {
		goto H
	}
	y = base.B2i32(uint32(f-2050) < 4294967196)
I:
	z = 1
	A = y
	B = f
J:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = be
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(z)
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	goto a
C:
	at = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(at)
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = 60
	w = base.I32_rem_s(u-4, v)
	au = w>>31&v + w + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(au)
	goto a
B:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(ar)
	as = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(as)
	a7 = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	goto a
A:
	ap = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(ap)
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	r = 60
	s = base.I32_rem_s(q-4, r)
	aq = s>>31&r + s + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aq)
	goto a
G:
	a9 = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	z = x
	A = 3
	B = 1 - f
	goto J
H:
	y = 3
	goto I
f:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(I) >> 1)
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	m.StepsLeft = c - 1
	Fn535(m, e, 25335236, aG, aH, aI)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ai = n + 5776
	aj = i
	goto c
r:
	by = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bz
	Q = 1
	R = Q
	S = Q - j
	goto s
o:
	bE = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bF
	U = 1
	V = U
	W = U - k
	goto p
l:
	bK = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	Y = 1
	Z = Y
	aa = Y - l
	goto m
i:
	bQ = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	ae = ab
	af = 3
	ag = 1912 - ac
	goto j
}
func Fn1492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var P uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bS, c, y, au, bT, bU, bV, bW, bX, j, av, bY, aw, bZ, b0, b1 int32
	var b2, b3, b4, e, Q, b5, ax, b6, ay, az, b7, b8, aA, aB, b9, ca int32
	var l, h, cb, cc, cd, aC, ce, cf, cg, ch, k, ci, z, cj, aD, R int32
	var aE, ck, cl, aF, cm, cn, n, d, A, o, i, aG, co, cp, aH, aI int32
	var cq, cr, aJ, aK, cs, ct, cu, B, cv, aL, cw, cx, aM, aN, cy, cz int32
	var aO, p, cA, q, cB, f, aP, aQ, cC, cD, S, C, aR, cE, aS, aT int32
	var D, cF, aU, aV, aW, aX, T, U, V, W, X, cG, Y, E, cH, Z int32
	var aa, aY, aZ, cI, a0, a1, a2, a3, a4, cJ, a5, cK, cL, a6, a7, cM int32
	var a8, a9, cN, cO, r, cP, g, ba, bb, cQ, cR, ab, F, bc, cS, bd int32
	var be, G, cT, bf, bg, bh, bi, ac, ad, ae, af, ag, cU, ah, H, cV int32
	var ai, aj, bj, s, I, cW, cX, bk, bl, bm, cY, cZ, c0, c1, bn, c2 int32
	var c3, bo, c4, c5, bp, c6, c7, c8, c9, ak, da, db, bq, dc, br, dd int32
	var de, bs, df, dg, bt, dh, di, dj, dk, al, dl, dm, bu, dn int32
	var v, do, t, J, bv, dp, w, bw, bx, am, by, bz, dq, dr, bA, bB int64
	var an, bC, bD, K, ds, L, dt, N, bE, x, bF, bG, ao, bH, bI, du int64
	var dv, bJ, bK, ap, bL, bM, O, u, bN int64
	var aq, bO, bP, bQ, dw, ar, dx, dy, bR, as, at float64
	_, _, _, _, _, _ = cH, cV, da, dc, dl, dn
	bS = m.G0
	c = bS - 80
	m.G0 = c
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if v&-4294967296 != -498216206336 {
		t = v
		goto d
	}
	y = base.I32_wrap_i64(v)
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	bT = *(*int32)(unsafe.Add(a, uint32(au)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU == 25361976 {
		goto t
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if bV&48 != 0 {
		t = v
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if bX != 25437567 {
		t = v
		goto d
	}
	j = y
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if bY&48 != 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bZ != 25437567 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+672))
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b1 == b3 {
		goto x
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+9)))
	if b4 != 0 {
		l = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if e == 0 {
		l = e
		goto b
	}
	Q = e & -1048576
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if b5 != 0 {
		l = e
		goto b
	}
	ax = Q - -64
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax+int32(uint32(e)>>6)&16380-256)))))
	ay = int32(uint32(e) >> 3)
	if int32(uint32(b6)>>(uint(ay)%32))&1 != 0 {
		l = e
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	b7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)+8))))
	if b7 != 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if b8 == 1 {
		l = e
		goto b
	}
	aA = 1
	aB = ay&131071 + aA
	b9 = 0
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax+int32(uint32(aB)>>3)&32764-256)))))
	if int32(uint32(ca)>>(uint(aB)%32))&aA == b9 {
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
		goto z
	}
A:
	if h == 0 {
		goto B
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == 25361976 {
		z = h
		goto k
	}
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = do
d:
	if 18446743528248705024 <= uint64(t) {
		goto C
	}
	aC = 0
D:
	switch aC {
	case 0, 2:
		k = 8463970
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
	*(*int32)(unsafe.Add(a, _consts[24])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
l:
	br = 8530192
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd+40)))
	m.StepsLeft = b - 1
	bs = Fn927(m, de)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, _consts[25]))
	if df < 0 {
		goto M
	}
	m.StepsLeft = b - 1
	dg = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bt = dg
N:
	dh = *(*int32)(unsafe.Add(a, _consts[26]))
	di = *(*int32)(unsafe.Add(a, _consts[27]))
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if dj == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	dk = Fn1018(m, br)
	a = m.M
	b = m.StepsLeft
	al = 25925896
	m.StepsLeft = b - 1
	dl = Fn985(m, br, dk, 1, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, al)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, al)
	a = m.M
	b = m.StepsLeft
O:
	m.StepsLeft = b - 1
	dm = Fn1018(m, bs)
	a = m.M
	b = m.StepsLeft
	bu = 25925896
	m.StepsLeft = b - 1
	dn = Fn985(m, bs, dm, 1, bu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[27])) = di
	*(*int32)(unsafe.Add(a, _consts[26])) = dh
	if base.B2i32(bt == 0) == 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = 8530256
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+40)))
	m.StepsLeft = b - 1
	bo = Fn927(m, c3)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, _consts[25]))
	if c4 < 0 {
		goto R
	}
	m.StepsLeft = b - 1
	c5 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	bp = c5
S:
	c6 = *(*int32)(unsafe.Add(a, _consts[26]))
	c7 = *(*int32)(unsafe.Add(a, _consts[27]))
	c8 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if c8 == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	c9 = Fn1018(m, bn)
	a = m.M
	b = m.StepsLeft
	ak = 25925896
	m.StepsLeft = b - 1
	da = Fn985(m, bn, c9, 1, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ak)
	a = m.M
	b = m.StepsLeft
T:
	m.StepsLeft = b - 1
	db = Fn1018(m, bo)
	a = m.M
	b = m.StepsLeft
	bq = 25925896
	m.StepsLeft = b - 1
	dc = Fn985(m, bo, db, 1, bq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, bq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[27])) = c7
	*(*int32)(unsafe.Add(a, _consts[26])) = c6
	if base.B2i32(bp == 0) == 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
W:
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c1+40))) = aj
	goto l
X:
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c0+40))) = ba
	goto m
Y:
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cZ+40))) = aa
	goto l
Z:
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(cY+40))) = aP
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl
	m.G0 = c + 80
	m.StepsLeft = b
	return bk
k:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0 + 12
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cj
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = z
	aD = 16
	aq = *(*float64)(unsafe.Add(a, uint32(z+aD)))
	if l1 != 0 {
		goto aa
	}
	R = 8637704
ab:
	J = *(*int64)(unsafe.Add(a, uint32(R)))
	if uint64(J) <= 18446743536838639615 {
		goto ac
	}
	aE = 0
	m.StepsLeft = b - 1
	ck = Fn1672(m, l0, R, c+48)
	a = m.M
	b = m.StepsLeft
	if ck == aE {
		I = aE
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aF = cl
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(aF)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	n = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	d = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if d == 0 {
		goto ae
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	o = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if o == 0 {
		goto af
	}
	aJ = A + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aK == 0 {
		goto ag
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	cu = Fn1015(m, cs, ct)
	a = m.M
	b = m.StepsLeft
	if cu != 0 {
		goto ah
	}
	aM = aJ
ai:
	aN = aM - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
f:
	cy = *(*int32)(unsafe.Add(a, uint32(n)+788))
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = cz - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO == 0 {
		goto aj
	}
ak:
	p = cy
al:
	if base.F64_ne(aq, aq) != 0 {
		goto am
	}
	w = base.I64_trunc_sat_f64_s(aq)
	if p != 0 {
		goto an
	}
	f = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	aP = Fn1044(m, f)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto Z
	}
	aQ = f + 24
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if cC != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 658
	dr = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dr
	bA = 1000
	bB = base.I64_div_s(w, bA)
	an = (w-bB*bA)>>63 + bB
	if an < -8640000000000 {
		goto aq
	}
	bC = an
ar:
	if 8640000000000 < an {
		goto as
	}
	bD = bC
at:
	m.StepsLeft = b - 1
	cD = Fn6465(m, aQ, f+112, bD, c+8)
	a = m.M
	b = m.StepsLeft
	S = 0
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = C & 128
	cE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = C & 15
	if aS == S {
		U = S
		V = S
		goto g
	}
	aT = m.G1
	D = aT + 52
	cF = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cF != aU&1073741823 {
		Z = 63
		goto h
	}
	if C&3 != 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aV == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aV - 1
	aa = 0
au:
	if aa != 0 {
		goto Y
	}
	aY = cD
av:
	K = base.I64_extend_i32_s(aY) + w
aw:
	if uint32(l1) <= 1 {
		goto ax
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(L) <= 18446743536838639615 {
		goto ay
	}
	a4 = 0
	m.StepsLeft = b - 1
	cJ = Fn1672(m, l0, l2+24, c+40)
	a = m.M
	b = m.StepsLeft
	if cJ == a4 {
		I = a4
		goto e
	}
az:
	if l1 != 2 {
		goto aA
	}
	dt = base.I64_div_u_s(K+46387767571200000, int64(86400000))
	a5 = 3
	cK = base.I32_rem_u_s(base.I32_wrap_i64(dt)<<2|a5, int32(146097))
	cL = base.I32_div_u_s((cK|a5)*2939745, int32(11758980))
	a6 = cL
aB:
	a7 = 2141
	cM = base.I32_div_u_s((a6*a7+1305)&65535, a7)
	ar = base.F64_convert_i32_u(cM + 1)
p:
	dx = *(*float64)(unsafe.Add(a, uint32(c)+48))
	dy = *(*float64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	bR = Fn1377(m, dx, dy, ar)
	a = m.M
	b = m.StepsLeft
	bE = base.I64_rem_s(K, int64(86400000))
	if uint64(base.I64_reinterpret_f64(bR)&9223372036854775807) < 9218868437227405312 {
		goto aC
	}
	as = math.Float64frombits(uint64(0x7ff8000000000000))
aD:
	if base.F64_lt(base.F64_abs(as), float64(8.6400000864e+15)) != 0 {
		goto aE
	}
	O = int64(-9223372036854775807 - 1)
aF:
	s = *(*int32)(unsafe.Add(a, uint32(c)+68))
	u = -523986010112
	*(*int64)(unsafe.Add(a, uint32(s+72))) = u
	*(*int64)(unsafe.Add(a, uint32(s - -64))) = u
	*(*int64)(unsafe.Add(a, uint32(s+56))) = u
	*(*int64)(unsafe.Add(a, uint32(s+48))) = u
	*(*int64)(unsafe.Add(a, uint32(s+40))) = u
	*(*int64)(unsafe.Add(a, uint32(s+32))) = u
	bN = O >> 63
	if 8640000000000000 < uint64(O^bN-bN) {
		goto aG
	}
	at = base.F64_convert_i64_s(O)
aH:
	*(*float64)(unsafe.Add(a, uint32(s+16))) = at
	*(*float64)(unsafe.Add(a, uint32(l2))) = at
	I = 1
e:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bk = I
	bl = cW
	bm = cX
	goto n
q:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 60
	bk = 0
	bl = ci
	bm = l0 + 12
	goto n
t:
	z = y
	goto k
v:
	h = j
	goto c
w:
	h = j
	goto c
x:
	h = j
	goto c
y:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	h = e
	goto c
z:
	if h != j {
		j = h
		goto u
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto q
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8464807
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c+16, 2)
	a = m.M
	b = m.StepsLeft
	goto q
G:
	k = 8477382
	goto a
H:
	k = 8534366
	goto a
I:
	ce = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(t))))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	k = ch
	goto a
J:
	k = 8411591
	goto a
L:
	k = 8479425
	goto a
K:
	k = 8493787
	goto a
E:
	k = 8480040
	goto a
F:
	k = 8529440
	goto a
C:
	aC = base.I32_wrap_i64(int64(uint64(t)>>32)) & 15
	goto D
aa:
	R = l2 + aD
	goto ab
ac:
	if uint64(J) < 18446743528248705024 {
		goto aI
	}
	bO = base.F64_convert_i32_s(base.I32_wrap_i64(J))
aJ:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = bO
	aF = z
	goto ad
aI:
	bO = base.F64_reinterpret_i64(J)
	goto aJ
ae:
	p = 0
	goto al
ag:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8603486
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	i = Fn1061(m, 160)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 86400
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 3
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = bv
	dp = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(i)+140)) = dp
	co = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(i)+148)) = uint16(co)
	*(*int64)(unsafe.Add(a, uint32(i)+152)) = bv
	m.StepsLeft = b - 1
	Fn6460(m, i)
	a = m.M
	b = m.StepsLeft
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = cp - aG
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH == 0 {
		goto aL
	}
aM:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+788))
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = i
	if aI == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	cq = Fn6462(m, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, cq)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(n)+788))
	if cr != 0 {
		goto f
	}
aN:
	m.StepsLeft = b - 1
	Fn6691(m, 8469150)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(n)+788)) = 0
	goto aN
aL:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto aM
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 3
	B = *(*int32)(unsafe.Add(a, uint32(o)+128))
	*(*int32)(unsafe.Add(a, uint32(o)+128)) = d
	if B == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	aL = cv - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
r:
	cw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = cw + 1
	m.StepsLeft = b - 1
	Fn6460(m, o)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = cx
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto ak
am:
	K = 0
	goto aw
an:
	cA = m.G0
	q = cA - 32
	m.G0 = q
	bw = 1000
	bx = base.I64_div_s(w, bw)
	am = (w-bx*bw)>>63 + bx
	if am < -8640000000000 {
		goto aO
	}
	by = am
aP:
	if 8640000000000 < am {
		goto aQ
	}
	bz = by
aR:
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 658
	dq = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dq
	m.StepsLeft = b - 1
	cB = Fn6465(m, p, p+88, bz, q+8)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 32
	aY = cB
	goto av
aO:
	by = -8639999913600
	goto aP
aQ:
	bz = 8640000000000
	goto aR
ao:
	m.StepsLeft = b - 1
	Fn6461(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	bC = -8639999913600
	goto ar
as:
	bD = 8640000000000
	goto at
h:
	aa = Z
	goto au
g:
	W = f + 4
aS:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	cG = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(W))), base.Ui32(X), base.Ui32(U)))
	if X != cG {
		goto aS
	}
	Y = 0
	if base.B2i32(aS == Y)|base.B2i32(aR == Y) == Y {
		goto aT
	}
aU:
	E = 0
	if base.B2i32(cE == E)&base.B2i32(E <= X) != 0 {
		Z = E
		goto h
	}
	cH = base.AtomicNotify(m, W, int32(0), int32(1))
	Z = E
	goto h
o:
	if aR != 0 {
		goto aV
	}
aW:
	aW = aU << 1 & (C << 29) >> 31 & 2147483647
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(aX))) = T
	if T == aT+124 {
		U = aW
		V = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(T-4))) = aX
	U = aW
	V = D
	goto g
aV:
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = f + 16
	goto aW
aT:
	*(*int32)(unsafe.Add(a, uint32(V)+80)) = 0
	goto aU
aA:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if uint64(N) <= 18446743536838639615 {
		goto aX
	}
	a8 = 0
	a9 = 32
	m.StepsLeft = b - 1
	cN = Fn1672(m, l0, l2+a9, c+a9)
	a = m.M
	b = m.StepsLeft
	if cN == a8 {
		I = a8
		goto e
	}
	dw = *(*float64)(unsafe.Add(a, uint32(c)+32))
	ar = dw
	goto p
ax:
	ds = base.I64_div_u_s(K+46387767571200000, int64(86400000))
	aZ = 3
	cI = base.I32_rem_u_s(base.I32_wrap_i64(ds)<<2|aZ, int32(146097))
	a0 = (cI | aZ) * 2939745
	a1 = base.I32_div_u_s(a0, int32(11758980))
	a2 = int32(uint32(a1*2141+132377) >> 16)
	if 3598247879 < uint32(a0) {
		goto aY
	}
	a3 = a2
aZ:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_s(a3)
	a6 = a1
	goto aB
aY:
	a3 = a2 - 12
	goto aZ
ay:
	if uint64(L) < 18446743528248705024 {
		goto a0
	}
	bP = base.F64_convert_i32_s(base.I32_wrap_i64(L))
a1:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = bP
	goto az
a0:
	bP = base.F64_reinterpret_i64(L)
	goto a1
aX:
	if uint64(N) < 18446743528248705024 {
		goto a2
	}
	bQ = base.F64_convert_i32_s(base.I32_wrap_i64(N))
a3:
	ar = bQ
	goto p
a2:
	bQ = base.F64_reinterpret_i64(N)
	goto a3
aC:
	as = base.F64_add(base.F64_mul(bR, float64(8.64e+07)), base.F64_convert_i32_s(base.I32_wrap_i64(bE>>63)&86400000+base.I32_wrap_i64(bE)))
	goto aD
aE:
	x = base.I64_trunc_sat_f64_s(as)
	if p != 0 {
		goto a4
	}
	g = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	ba = Fn1044(m, g)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto X
	}
	bb = g + 24
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if cQ != 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 657
	dv = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c))) = dv
	bJ = 1000
	bK = base.I64_div_s(x, bJ)
	ap = (x-bK*bJ)>>63 + bK
	if ap < -8640000000000 {
		goto a7
	}
	bL = ap
a8:
	if 8640000000000 < ap {
		goto a9
	}
	bM = bL
ba:
	m.StepsLeft = b - 1
	cR = Fn6465(m, bb, g+72, bM, c)
	a = m.M
	b = m.StepsLeft
	ab = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = F & 128
	cS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = F & 15
	if bd == ab {
		ad = ab
		ae = ab
		goto i
	}
	be = m.G1
	G = be + 52
	cT = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cT != bf&1073741823 {
		ai = 63
		goto j
	}
	if F&3 != 1 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bg == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bg - 1
	aj = 0
bb:
	if aj != 0 {
		goto W
	}
	bj = cR
bc:
	O = x - base.I64_extend_i32_s(bj)
	goto aF
a4:
	cO = m.G0
	r = cO - 32
	m.G0 = r
	bF = 1000
	bG = base.I64_div_s(x, bF)
	ao = (x-bG*bF)>>63 + bG
	if ao < -8640000000000 {
		goto bd
	}
	bH = ao
be:
	if 8640000000000 < ao {
		goto bf
	}
	bI = bH
bg:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 657
	du = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = du
	m.StepsLeft = b - 1
	cP = Fn6465(m, p, p+48, bI, r+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = r + 32
	bj = cP
	goto bc
bd:
	bH = -8639999913600
	goto be
bf:
	bI = 8640000000000
	goto bg
a5:
	m.StepsLeft = b - 1
	Fn6461(m, bb)
	a = m.M
	b = m.StepsLeft
	goto a6
a7:
	bL = -8639999913600
	goto a8
a9:
	bM = 8640000000000
	goto ba
j:
	aj = ai
	goto bb
i:
	af = g + 4
bh:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	cU = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(ag), base.Ui32(ad)))
	if ag != cU {
		goto bh
	}
	ah = 0
	if base.B2i32(bd == ah)|base.B2i32(bc == ah) == ah {
		goto bi
	}
bj:
	H = 0
	if base.B2i32(cS == H)&base.B2i32(H <= ag) != 0 {
		ai = H
		goto j
	}
	cV = base.AtomicNotify(m, af, int32(0), int32(1))
	ai = H
	goto j
s:
	if bc != 0 {
		goto bk
	}
bl:
	bh = bf << 1 & (F << 29) >> 31 & 2147483647
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ac
	if ac == be+124 {
		ad = bh
		ae = G
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ac-4))) = bi
	ad = bh
	ae = G
	goto i
bk:
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = g + 16
	goto bl
bi:
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = 0
	goto bj
aG:
	at = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aH
R:
	bp = 0
	goto S
U:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto V
M:
	bt = 0
	goto N
P:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto Q
}
func Fn1499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, t, O, aA, aB, aC, aD, aE, f, P, aF, Q, aG, aH, aI int32
	var aJ, aK, aL, d, B, aM, R, aN, S, T, aO, aP, U, V, aQ, aR int32
	var i, e, aS, aT, aU, W, aV, aW, aX, aY, g, aZ, C, a0, X, D int32
	var Y, a1, Z, a2, aa, a3, ab, a4, j, q, a5, a6, ac, ad, ae int32
	var r, a7, l, u, v, w, x, k, af, ag, ah, ai, aj, ak, al, am int64
	var y, an, E, ao, ap, n int64
	var o, aq, ar, as, at, a8, z, F, G, H, I, au, J, av, K, aw float64
	var L, ax, p, ay, A, az, s, N float64
	h = m.G0
	c = h + -64
	m.G0 = c
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if r&-4294967296 != -498216206336 {
		l = r
		goto f
	}
	t = base.I32_wrap_i64(r)
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 25361976 {
		goto n
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if aC&48 != 0 {
		l = r
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE != 25437567 {
		l = r
		goto f
	}
	f = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if aF&48 != 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aG != 25437567 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+672))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aI == aK {
		goto r
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if aL != 0 {
		i = 0
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if d == 0 {
		i = d
		goto b
	}
	B = d & -1048576
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if aM != 0 {
		i = d
		goto b
	}
	R = B - -64
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(d)>>6)&16380-256)))))
	S = int32(uint32(d) >> 3)
	if int32(uint32(aN)>>(uint(S)%32))&1 != 0 {
		i = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(B)+32))
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)+8))))
	if aO != 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if aP == 1 {
		i = d
		goto b
	}
	U = 1
	V = S&131071 + U
	aQ = 0
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(V)>>3)&32764-256)))))
	if int32(uint32(aR)>>(uint(V)%32))&U == aQ {
		i = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, d)
	a = m.M
	b = m.StepsLeft
	i = d
b:
	e = i
c:
	if e != 0 {
		goto t
	}
u:
	if e == 0 {
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 25361976 {
		C = e
		goto i
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	l = a7
f:
	if 18446743528248705024 <= uint64(l) {
		goto w
	}
	W = 0
x:
	switch W {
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
	*(*int32)(unsafe.Add(a, _consts[24])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	m.G0 = c - -64
	m.StepsLeft = b
	return ac
i:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = C
	X = 16
	o = *(*float64)(unsafe.Add(a, uint32(C+X)))
	if l1 != 0 {
		goto G
	}
	D = 8637704
H:
	u = *(*int64)(unsafe.Add(a, uint32(D)))
	if uint64(u) <= 18446743536838639615 {
		goto I
	}
	Y = 0
	m.StepsLeft = b - 1
	a1 = Fn1672(m, l0, D, h+-24)
	a = m.M
	b = m.StepsLeft
	if a1 == Y {
		q = Y
		goto d
	}
J:
	if uint32(l1) <= 1 {
		goto g
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(v) <= 18446743536838639615 {
		goto K
	}
	Z = 0
	m.StepsLeft = b - 1
	a2 = Fn1672(m, l0, l2+24, h+-32)
	a = m.M
	b = m.StepsLeft
	if a2 == Z {
		q = Z
		goto d
	}
L:
	if l1 == 2 {
		goto g
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if uint64(w) <= 18446743536838639615 {
		goto M
	}
	aa = 0
	m.StepsLeft = b - 1
	a3 = Fn1672(m, l0, l2+32, h+-40)
	a = m.M
	b = m.StepsLeft
	if a3 == aa {
		q = aa
		goto d
	}
N:
	if uint32(l1) < 4 {
		goto O
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if uint64(x) <= 18446743536838639615 {
		goto P
	}
	ab = 0
	m.StepsLeft = b - 1
	a4 = Fn1672(m, l0, l2+40, h+-48)
	a = m.M
	b = m.StepsLeft
	if a4 == ab {
		q = ab
		goto d
	}
g:
	if base.F64_eq(o, o) != 0 {
		goto Q
	}
R:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 9221120237041090560
S:
	q = 1
d:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ac = q
	ad = a5
	ae = a6
	goto j
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + -12
	ac = 0
	ad = aZ
	ae = l0 + 12
	goto j
n:
	C = t
	goto i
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
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8435109
	*(*int32)(unsafe.Add(a, uint32(c))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 2)
	a = m.M
	b = m.StepsLeft
	goto k
A:
	g = 8477382
	goto a
B:
	g = 8534366
	goto a
C:
	aV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l))))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	g = aY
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
	W = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto x
G:
	D = l2 + X
	goto H
I:
	if uint64(u) < 18446743528248705024 {
		goto T
	}
	aq = base.F64_convert_i32_s(base.I32_wrap_i64(u))
U:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aq
	goto J
T:
	aq = base.F64_reinterpret_i64(u)
	goto U
l:
	ao = 86400000
	ap = base.I64_div_s(E, ao)
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(z)&9223372036854775807) {
		p = math.Float64frombits(uint64(0x7ff8000000000000))
		goto e
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+40))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(F)&9223372036854775807) {
		p = math.Float64frombits(uint64(0x7ff8000000000000))
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)+32))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(G)&9223372036854775807) {
		p = math.Float64frombits(uint64(0x7ff8000000000000))
		goto e
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(H)&9223372036854775807) {
		p = math.Float64frombits(uint64(0x7ff8000000000000))
		goto e
	}
	I = float64(0)
	if base.F64_eq(z, I) != 0 {
		goto V
	}
	au = base.F64_add(base.F64_trunc(z), I)
W:
	J = float64(0)
	if base.F64_eq(F, J) != 0 {
		goto X
	}
	av = base.F64_mul(base.F64_add(base.F64_trunc(F), J), float64(3.6e+06))
Y:
	K = float64(0)
	if base.F64_eq(G, K) != 0 {
		goto Z
	}
	aw = base.F64_mul(base.F64_add(base.F64_trunc(G), K), float64(60000))
aa:
	L = float64(0)
	if base.F64_eq(H, L) != 0 {
		goto ab
	}
	ax = base.F64_mul(base.F64_add(base.F64_trunc(H), L), float64(1000))
ac:
	p = base.F64_add(au, base.F64_add(base.F64_add(av, aw), ax))
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+60))
	n = -523986010112
	*(*int64)(unsafe.Add(a, uint32(j+72))) = n
	*(*int64)(unsafe.Add(a, uint32(j - -64))) = n
	*(*int64)(unsafe.Add(a, uint32(j+56))) = n
	*(*int64)(unsafe.Add(a, uint32(j+48))) = n
	*(*int64)(unsafe.Add(a, uint32(j+40))) = n
	*(*int64)(unsafe.Add(a, uint32(j+32))) = n
	ay = math.Float64frombits(uint64(0x7ff8000000000000))
	if uint64(base.I64_reinterpret_f64(p)&9223372036854775807) < 9218868437227405312 {
		goto ad
	}
	A = ay
ae:
	if base.F64_le(base.F64_abs(A), float64(8.64e+15)) == 0 {
		s = math.Float64frombits(uint64(0xffffffffffffffff))
		goto m
	}
	az = float64(0)
	if base.F64_eq(A, az) != 0 {
		s = az
		goto m
	}
	s = base.F64_add(base.F64_trunc(A), float64(0))
m:
	if base.F64_ne(s, s) != 0 {
		goto af
	}
	N = s
ag:
	*(*float64)(unsafe.Add(a, uint32(j+16))) = N
	*(*float64)(unsafe.Add(a, uint32(l2))) = N
	goto S
h:
	an = base.I64_rem_s(y, int64(1000))
	E = y
	z = base.F64_convert_i32_s(base.I32_wrap_i64(an>>63)&1000 + base.I32_wrap_i64(an))
	goto l
Q:
	k = base.I64_trunc_sat_f64_s(o)
	if uint32(l1) <= 1 {
		goto ah
	}
	if l1 != 2 {
		goto ai
	}
aj:
	aj = 1000
	ak = base.I64_div_s(k, aj)
	al = 63
	am = base.I64_rem_s((k-ak*aj)>>(uint(al)%64)+ak, int64(60))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_s(base.I32_wrap_i64(am>>(uint(al)%64))&60 + base.I32_wrap_i64(am))
	y = k
	goto h
O:
	if base.F64_ne(o, o) != 0 {
		goto R
	}
	y = base.I64_trunc_sat_f64_s(o)
	goto h
K:
	if uint64(v) < 18446743528248705024 {
		goto ak
	}
	ar = base.F64_convert_i32_s(base.I32_wrap_i64(v))
al:
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ar
	goto L
ak:
	ar = base.F64_reinterpret_i64(v)
	goto al
M:
	if uint64(w) < 18446743528248705024 {
		goto am
	}
	as = base.F64_convert_i32_s(base.I32_wrap_i64(w))
an:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = as
	goto N
am:
	as = base.F64_reinterpret_i64(w)
	goto an
P:
	if uint64(x) < 18446743528248705024 {
		goto ao
	}
	at = base.F64_convert_i32_s(base.I32_wrap_i64(x))
ap:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = at
	goto g
ao:
	at = base.F64_reinterpret_i64(x)
	goto ap
ai:
	if uint32(l1) < 4 {
		y = k
		goto h
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(c)+16))
	E = k
	z = a8
	goto l
ah:
	af = 60000
	ag = base.I64_div_s(k, af)
	ah = 63
	ai = base.I64_rem_s((k-ag*af)>>(uint(ah)%64)+ag, int64(60))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_s(base.I32_wrap_i64(ai>>(uint(ah)%64))&60 + base.I32_wrap_i64(ai))
	goto aj
V:
	au = I
	goto W
X:
	av = J
	goto Y
Z:
	aw = K
	goto aa
ab:
	ax = L
	goto ac
ad:
	A = base.F64_add(base.F64_mul(base.F64_convert_i32_s(base.I32_wrap_i64((E-ap*ao)>>63+ap)), float64(8.64e+07)), p)
	goto ae
af:
	N = ay
	goto ag
}
func Fn1637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, bg, d, h, bh, bi, bj, Y, bk, bl, bm, p, bn, bo, bp, bq int32
	var br, bs, Z, aa, ab, ac, ad, ae, bt, bu, bv, bw, t, bx, b, B int32
	var by, C, k, bz, bA, q, af, bB, bC, bD, bE, bF, bG, bH, bI, ag int32
	var D, bJ, bK, ah, bL, ai, E, bM, bN, aj, bO, bP, f, F, u, ak int32
	var bQ, G, al, bR, bS, am, bT, bU, H, bV, bW, an, bX, bY, bZ, b0 int32
	var b1, b2, b3, I, J, ao, b4, ap, b5, aq, K, b6, ar, as, at, b7 int32
	var L, au, av, aw, b8, b9, ca, ax, cb, cc, cd, ce, cf, cg, l, ch int32
	var N, ay, az, aA, aB, aC, aD, O, ci, cj, aE, aF, aG, P, Q, v int32
	var n, ck, aH, aI, cl, aJ, aK, cm, aL, aM, aN, R, w, x, aO, cn int32
	var co, cp, cq, cr, aP, aQ, cs, y, aR, ct, aS, cu, aT, S, cv, aU int32
	var aV, cw, cx, aW, aX, aY, cy, e, cz, aZ, cA, cB, z, cC, a0, cD int32
	var cE, T, cF, cG, a1, cH, a2, a3, cI, cJ, a4, cK, cL, cM, cN, cO int32
	var cP, cQ, g, cR, cS, U, cT, cU, a5, V, cV, cW, cX int32
	var cY, a6, a7, cZ, W, i, o, r, a8, a9, ba, bb, bc, s, bd, be int64
	var bf, c0, X, c1, c2, c3 int64
	var j float64
	_, _, _ = bl, bo, cV
	A = 0
	bg = m.G0
	d = bg - 32
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	if h != 0 {
		goto i
	}
j:
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cY != -506806140923 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aa = 12
	ab = l0 + aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bs
	ac = d + aa
	ad = l2 + 16
	ae = *(*int32)(unsafe.Add(a, uint32(ad+l1<<3)))
	bt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae != bt {
		goto l
	}
m:
	if l1 != 0 {
		goto n
	}
	t = 8637704
o:
	bx = m.G0
	b = bx - 96
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0 + 12
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	if B != 0 {
		k = B
		goto f
	}
	m.StepsLeft = c - 1
	C = Fn1659(m, l0, ac)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if C != 0 {
		k = C
		goto f
	}
	g = 0
b:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	m.G0 = b + 96
	if g == 0 {
		U = A
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(g) | -498216206336
	U = 1
g:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	a5 = U
p:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V != 0 {
		goto q
	}
r:
	m.G0 = d + 32
	m.StepsLeft = c
	return a5
i:
	bh = 8424967
	bi = 8453647
	bj = d + 16
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(bk) <= uint32(Y) {
		goto s
	}
t:
	bl = 4
	bm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+4))))
	p = bm + Y*40
	bn = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(bh))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+4)), uint32(bi))
	bo = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+8)), uint32(bj))
	bp = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+32)), uint32(bp))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+24)), uint32(bn))
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+8))))
	br = bq + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+8)), uint32(br))
	goto j
s:
	m.StepsLeft = c - 1
	Fn5250(m, h)
	a = m.M
	c = m.StepsLeft
	goto t
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8424967
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, d, 1)
	a = m.M
	c = m.StepsLeft
	a5 = A
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	m.StepsLeft = c - 1
	bu = Fn6852(m, l0, d+28, 44, ac)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bu == 0 {
		U = A
		goto g
	}
	goto m
n:
	t = ad
	goto o
f:
	a6 = *(*int64)(unsafe.Add(a, uint32(t)))
	if a6&-17179869184 == -532575944704 {
		g = k
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	q = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bB = *(*int32)(unsafe.Add(a, uint32(af)+72))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+56)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+356))
	if q != bD {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(af)+1120))
	if bE != 0 {
		goto u
	}
	W = a6
v:
	if W&-4294967296 != -498216206336 {
		goto a
	}
	f = base.I32_wrap_i64(W)
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if ak == 25358736 {
		goto w
	}
	L = u
	au = F
	av = ak
x:
	if av != 25377320 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)+1104))
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+56)))
	ax = *(*int32)(unsafe.Add(a, uint32(ca)+356))
	if ax == 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if cb != ax {
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if cc&15 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	l = b + 24
	ch = *(*int32)(unsafe.Add(a, uint32(f+48)))
	N = (0 - base.I32_clz(base.I32_trunc_sat_f64_u(base.F64_div(base.F64_convert_i32_u(ch), float64(2.6666666666666665)))-1)) & 31
	if uint32(N) <= 23 {
		goto A
	}
	O = 8
B:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(cj&-1048576)))
	aF = 4
	aG = 32 - O
	P = aF << (uint(aG) % 32)
	Q = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(int32(1)<<(uint(aG)%32)), float64(2.6666666666666665)))
	v = (int32(int64(P)+int64(Q<<(uint(aF)%32))) + 23) & -8
	if base.B2i32(aE == 0)|base.B2i32(1024 < uint32(v)) != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	aI = aH + v
	if uint32(ck) < uint32(aI) {
		goto C
	}
	aL = aH
	aM = aI
D:
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	R = aL
E:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	r = *(*int64)(unsafe.Add(a, uint32(w)+288))
	a8 = 26
	a9 = *(*int64)(unsafe.Add(a, uint32(w)+280))
	ba = 23
	bb = a9<<(uint(ba)%64) ^ a9
	bc = 17
	s = int64(uint64(r)>>(uint(a8)%64)) ^ int64(uint64(bb)>>(uint(bc)%64)) ^ r ^ bb
	*(*int64)(unsafe.Add(a, uint32(w)+280)) = s
	bd = r ^ r<<(uint(ba)%64)
	be = int64(uint64(bd)>>(uint(bc)%64)) ^ int64(uint64(s)>>(uint(a8)%64)) ^ bd ^ s
	*(*int64)(unsafe.Add(a, uint32(w)+288)) = be
	x = R + Q<<4
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = s + be
	*(*int64)(unsafe.Add(a, uint32(x))) = s + r
	aO = x + 16
	if P != 0 {
		goto F
	}
G:
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(cn+16))) = base.I64_extend_i32_u(aO)
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(co+24))) = base.I64_extend_i32_u(R)
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	bf = -541165879296
	*(*int64)(unsafe.Add(a, uint32(cp+40))) = base.I64_extend_i32_u(Q) | bf
	cq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(cq+56))) = base.I64_extend_i32_u(O) | bf
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(cr+80))) = base.I64_extend_i32_u(x)
	aP = 1
H:
	if aP == 0 {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if aQ == 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f+24)))
	y = cs
	aR = aQ
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(y)))
	if c0 == -506806140922 {
		goto h
	}
	m.StepsLeft = c - 1
	ct = Fn1647(m, k, l0, y)
	a = m.M
	c = m.StepsLeft
	if ct != 0 {
		goto h
	}
	g = 0
	goto b
c:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = cQ
	goto b
a:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 44
	X = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25362028
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	S = 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + S
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	c1 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c1
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aU = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + aU
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+92)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2 | -498216206336
	aV = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[34])))
	aW = cx + 1644
	aX = 16
	aY = 24
	cy = m.G0
	e = cy - 32
	m.G0 = e
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + aU
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cz
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+S)))
	z = *(*int32)(unsafe.Add(a, uint32(cB)+844))
	cC = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.StepsLeft = c - 1
	Fn6985(m, e+aY, z, l0, cC)
	a = m.M
	c = m.StepsLeft
	a0 = e + aX
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if cD != 0 {
		goto K
	}
	a3 = 0
	m.StepsLeft = c - 1
	cI = Fn6640(m, l0, aZ+72, aW, a0)
	a = m.M
	c = m.StepsLeft
	if cI == a3 {
		a4 = a3
		goto L
	}
M:
	m.StepsLeft = c - 1
	cJ = Fn5157(m, l0, a0, b+aX, b+aY, b+S, 0)
	a = m.M
	c = m.StepsLeft
	a4 = cJ
L:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	m.G0 = e + 32
	cM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	if a4 == 0 {
		g = aT
		goto b
	}
	goto c
u:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[34])))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	m.StepsLeft = c - 1
	Fn6985(m, b+24, q, l0, bH)
	a = m.M
	c = m.StepsLeft
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if bI == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ag&24 != 0 {
		goto a
	}
	D = int32(uint32(ag) >> 8)
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ah = int32(uint32(bK)>>6) & 31
	if uint32(D) < uint32(ah) {
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ai = bL + (D-ah)<<3
O:
	a7 = *(*int64)(unsafe.Add(a, uint32(ai)))
	if a7&-4294967296 != -498216206336 {
		goto a
	}
	E = base.I32_wrap_i64(a7)
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if base.B2i32(aj != 25515568)&base.B2i32(aj != 25515592) != 0 {
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if bO&96 != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E+24)))
	if bP != 822 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(t)))
	W = cZ
	goto v
N:
	ai = q + D<<3 + 16
	goto O
w:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = bQ - 16
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if al != bR {
		goto a
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bS&128 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(am)+968))
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(am)+72))
	H = *(*int32)(unsafe.Add(a, uint32(bU+56)))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+872))
	if F != bV {
		goto P
	}
	I = al
Q:
	if I == 0 {
		goto c
	}
	J = 0
	ao = I
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = *(*int64)(unsafe.Add(a, uint32(b4+J)))
	if i&-4294967296 == -489626271744 {
		goto S
	}
	if 18446743528248705023 < uint64(i) {
		o = i
		goto d
	}
	j = base.F64_reinterpret_i64(i)
	K = 0
	if base.B2i32(base.F64_ge(j, float64(-2.147483648e+09)) == K)|base.B2i32(9218868437227405311 < uint64(i&9223372036854775807))|(base.B2i32(base.F64_le(j, float64(2.147483647e+09)) == K)|base.F64_ne(j, base.F64_trunc(j))) == K {
		goto T
	}
	if base.F64_eq(j, j) != 0 {
		o = i
		goto d
	}
	o = 9221120237041090560
d:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	m.StepsLeft = c - 1
	b6 = Fn1647(m, k, l0, b+24)
	a = m.M
	c = m.StepsLeft
	if b6 != 0 {
		goto U
	}
	g = 0
	goto b
V:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	b7 = *(*int32)(unsafe.Add(a, uint32(at)))
	L = at
	au = as
	av = b7
	goto x
P:
	bW = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if bW == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if an == 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bX != an {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[35])))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+24, f, b0|4)
	a = m.M
	c = m.StepsLeft
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if b1 != 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2-12)))
	I = b3
	goto Q
S:
	ap = base.I32_wrap_i64(i)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if b5&8 != 0 {
		o = i
		goto d
	}
	m.StepsLeft = c - 1
	aq = Fn6706(m, l0, ap)
	a = m.M
	c = m.StepsLeft
	if aq != 0 {
		o = base.I64_extend_i32_u(aq) | -489626271744
		goto d
	}
	g = 0
	goto b
T:
	o = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(j)) | -541165879296
	goto d
U:
	ar = ao - 1
	if ar == 0 {
		goto c
	}
	J = J + 8
	ao = ar
	goto R
y:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[35])))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+24, f, cf|4)
	a = m.M
	c = m.StepsLeft
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cg != 0 {
		goto a
	}
	goto z
A:
	ay = 32
	az = 1
	aA = -1
	aB = ay - base.I32_clz(int32(int64(aA<<(uint(N)%32))^int64(aA)))
	if uint32(aB) <= uint32(az) {
		goto W
	}
	aC = aB
X:
	if N != 0 {
		goto Y
	}
	aD = 31
Z:
	O = aD
	goto B
W:
	aC = az
	goto X
Y:
	aD = ay - aC
	goto Z
e:
	m.StepsLeft = c - 1
	aN = Fn3406(m, ci+996, v, base.B2i32(aE != 0))
	a = m.M
	c = m.StepsLeft
	if aN != 0 {
		R = aN
		goto E
	}
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	aP = 0
	goto H
C:
	m.StepsLeft = c - 1
	cl = Fn3680(m, n)
	a = m.M
	c = m.StepsLeft
	if cl != 99 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	aK = aJ + v
	cm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(cm) < uint32(aK) {
		goto e
	}
	aL = aJ
	aM = aK
	goto D
F:
	base.MemoryFill(m, aO, int32(0), P)
	goto G
I:
	g = 0
	goto b
h:
	aS = aR - 1
	if aS != 0 {
		y = y + 16
		aR = aS
		goto J
	}
	goto c
K:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	T = int32(uint32(cE) >> 8)
	cF = *(*int32)(unsafe.Add(a, uint32(z)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	a1 = int32(uint32(cG)>>6) & 31
	if uint32(T) < uint32(a1) {
		goto aa
	}
	cH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a2 = cH + (T-a1)<<3
ab:
	c3 = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = c3
	goto M
aa:
	a2 = z + T<<3 + 16
	goto ab
q:
	cV = 8
	cW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	cX = cW - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+8)), uint32(cX))
	goto r
}
func Fn1742(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eM, bv, e, bw, eN, eO, bx, by, eP, al, bz, bA, eQ, bB, am, bC int32
	var bD, s, bE, eR, P, bF, bG, eS, bH, eT, bI, eU, bJ, Q, bK, eV int32
	var bL, bM, bN, bO, bP, bQ, t, bR, R, bS, bT, an, ao, bU, bV, bW int32
	var d, ap, bX, bY, bZ, aq, b0, b1, ar, b2, b3, b4, b5, as, eW, p int32
	var f, eX, c, at, b6, A, eY, eZ, g, e0, B, b7, au, b8, S, b9 int32
	var ca, cb, cc, av, cd, ce, cf, e1, cg, ch, ci, cj, ck, aw, ax, ay int32
	var cl, e2, cm, cn, co, az, aA, cp, e3, e4, cq, cr, e5, e6, T, e7 int32
	var u, v, cs, e8, ct, U, cu, e9, aB, cv, fa, cw, cx, cy, fb, aC int32
	var cz, fc, cA, cB, fd, fe, ff, fg, fh, aD, cC, C, fi, fj, h, fk int32
	var D, cD, aE, cE, V, cF, cG, cH, cI, aF, cJ, cK, cL, fl, cM, cN int32
	var cO, cP, cQ, aG, aH, aI, cR, fm, cS, cT, cU, aJ, aK, cV, fn, fo int32
	var cW, cX, fp, fq, W, fr, fs, w, i, X, ft, aL, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, aM, aN, fE, E, fF, fG, aO, cY, F, fH int32
	var cZ, fI, j, fJ, G, c0, aP, c1, Y, c2, c3, c4, c5, aQ, c6, c7 int32
	var c8, fK, c9, da, db, dc, dd, aR, aS, aT, de, fL, df, dg, dh, aU int32
	var aV, di, fM, fN, dj, dk, fO, fP, Z, fQ, fR, x, k, aa, fS, aW int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, aX, aY, f3, H, f4, f5 int32
	var q, ab, dl, aZ, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, dm, a0 int32
	var dn, I, gg, do, gh, l, gi, J, dp, a1, dq, ac, dr, ds, dt, du int32
	var a2, dv, dw, dx, gj, dy, dz, dA, dB, dC, a3, a4, a5, dD, gk, dE int32
	var dF, dG, a6, a7, dH, gl, gm, dI, dJ, gn, gp, ad, gq, a8, dK, K int32
	var gr, gs, n, gt, L, dL, a9, dM, ae, dN, dO, dP, dQ, ba, dR, dS int32
	var dT, gu, dU, dV, dW, dX, dY, bb, bc, bd, dZ, gv, d0, d1, d2, be int32
	var bf, d3, gw, gx, d4, d5, gy, gz, af, gA, y, z, d6, gB, d7, ag int32
	var d8, gC, bg, d9, gD, ea, eb, ec, gE, bh, ed, gF, ee, ef, gG, gH int32
	var gI, gJ, gK, r, ah, eg, bi, gL, gM, gN, gO, gP, gQ, gR, gS, gT int32
	var gU, eh, bj, ei, N, gV, gW, o, gX, O, ej, bk, ek, ai, el, em int32
	var en, eo, bl, ep, eq, er, gY, es, et, eu, ev, ew, bm, bn, bo, ex int32
	var gZ, ey, ez, eA, bp, bq, eB, g0, g1, eC, eD, g2, g3, aj, g4, g5 int32
	var g6, g7, br, bs, eE, eF, eG, g8, ak, g9, eH, eI, ha, bt, hb, hc int32
	var hd int32
	var he, eJ, eK, eL, hf, bu int64
	_, _, _, _, _, _, _ = e7, fr, fQ, gq, gA, g4, hd
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if eM != 1 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	he = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = he + 256
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bx = 32 - eO
	by = int32(1) << (uint(bx) % 32)
	eP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eP != 0 {
		goto A
	}
	al = 0
B:
	if uint32(bw+eN) < uint32(int32(uint32(al*3)>>2)) {
		goto g
	}
	bz = 2
	if uint32(bw) < uint32(int32(uint32(al)>>(uint(bz)%32))) {
		goto C
	}
	bA = by
D:
	m.StepsLeft = b - 1
	eQ = Fn1934(m, e, bA)
	a = m.M
	b = m.StepsLeft
	if eQ != 2 {
		goto g
	}
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bB
	eJ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eJ + 256
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if am == bB {
		goto g
	}
	bC = 32 - base.I32_wrap_i64(eJ)&255
	bD = int32(1) << (uint(bC) % 32)
	if 2 <= uint32(bC) {
		goto E
	}
	Q = am
	bK = bD
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV & -2
	bL = bK - 1
	if bL != 0 {
		Q = Q + 4
		bK = bL
		goto F
	}
G:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bM == 0 {
		goto g
	}
	eK = *(*int64)(unsafe.Add(a, uint32(e)))
	bN = base.I32_wrap_i64(eK) & 255
	bO = 32 - bN
	bP = bO
	bQ = bN
	t = bM
	bR = int32(1) << (uint(bO) % 32)
	R = 0
	eL = eK
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = 2
	bT = R << (uint(bS) % 32)
	an = t + bT
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	bU = 0
	if base.B2i32(uint32(bS) <= uint32(ao))&base.B2i32(ao&1 == bU) == bU {
		goto I
	}
	bV = 2
	bW = t + bR<<(uint(bV)%32)
	d = bT + bW
	ap = int32(uint32(ao) >> (uint(bQ) % 32))
	bX = t + ap<<(uint(bV)%32)
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bY&1 != 0 {
		goto J
	}
	b4 = ap
	b5 = bY
	as = bX
K:
	eW = m.G0
	p = eW - 16
	m.G0 = p
	f = bW + b4<<2
	if f == d {
		goto a
	}
	if 1 < uint32(b5) {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if a8 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto a
	}
	ah = r & -1048576
	eg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eg == 0 {
		goto N
	}
	N = eg
O:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(N)+273)))
	if gV != 1 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(N)+156))
	if d == gW {
		goto P
	}
	o = N + 128
	gX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if gX == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ej = -2
	bk = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ek = bk * -480352335
	if uint32(ek) <= 1 {
		goto Q
	}
	ai = ek & ej
R:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	em = int32(uint32(ai) >> (uint(el) % 32))
	en = em << 2
	eo = O + en
	bl = *(*int32)(unsafe.Add(a, uint32(eo)))
	if bl == 0 {
		goto a
	}
	ep = 32 - el
	if O != 0 {
		goto S
	}
	eq = 0
T:
	er = O + eq<<2
	if ai == bl&-2 {
		goto U
	}
V:
	es = -1
	et = int32(int64(es<<(uint(ep)%32)) ^ int64(es))
	eu = et & (em + 1)
	ev = O + eu<<2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew == 0 {
		goto a
	}
	bm = 2
	bn = ew
	bo = eu
	ex = ev
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == bn&-2 {
		goto X
	}
Y:
	ey = (bm + bo) & et
	ez = O + ey<<2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if eA != 0 {
		bm = bm + 1
		bn = eA
		bo = ey
		ex = ez
		goto W
	}
a:
	m.G0 = p + 16
	g5 = *(*int32)(unsafe.Add(a, uint32(an)))
	g6 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(an))) = g6
	*(*int32)(unsafe.Add(a, uint32(as))) = g5 | 1
	hf = *(*int64)(unsafe.Add(a, uint32(e)))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	br = g7
	bs = R
	bu = hf
Z:
	if br == 0 {
		goto g
	}
	eE = base.I32_wrap_i64(bu) & 255
	eF = 32 - eE
	eG = int32(1) << (uint(eF) % 32)
	if uint32(bs) < uint32(eG) {
		bP = eF
		bQ = eE
		t = br
		bR = eG
		R = bs
		eL = bu
		goto H
	}
g:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if g8 != 1 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eH = g9 << 2
	if 12 <= uint32(eH) {
		goto aa
	}
	bt = 4
ab:
	hb = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if hb == 0 {
		goto n
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if int32(uint32(bt)>>(uint(32-hc)%32)) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	hd = Fn1934(m, ak, bt)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b
	return
A:
	al = by
	goto B
C:
	bA = bz << (uint(bx) % 32)
	goto D
E:
	s = am
	bE = bD & -4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = *(*int32)(unsafe.Add(a, uint32(s)))
	P = -2
	*(*int32)(unsafe.Add(a, uint32(s))) = eR & P
	bF = 4
	bG = s + bF
	eS = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = eS & P
	bH = s + 8
	eT = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = eT & P
	bI = s + 12
	eU = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = eU & P
	bJ = bE - bF
	if bJ != 0 {
		s = s + 16
		bE = bJ
		goto ac
	}
	goto G
I:
	br = t
	bs = R + 1
	bu = eL
	goto Z
J:
	bZ = -1
	aq = 1
	b0 = ap
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 1
	ar = (aq + b0) & int32(int64(bZ<<(uint(bP)%32))^int64(bZ))
	b2 = t + ar<<2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3&b1 != 0 {
		aq = aq + b1
		b0 = ar
		goto ad
	}
	b4 = ar
	b5 = b3
	as = b2
	goto K
L:
	eX = m.G0
	c = eX - 16
	m.G0 = c
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	if at != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
p:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if aD == cC {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(aD&-1048576)))
	if C == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if fi != 1 {
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(C)+156))
	if f == fj {
		goto af
	}
	h = C + 128
	fk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fk == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cD = -2
	aE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cE = aE * -480352335
	if uint32(cE) <= 1 {
		goto ag
	}
	V = cE & cD
ah:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cG = int32(uint32(V) >> (uint(cF) % 32))
	cH = cG << 2
	cI = D + cH
	aF = *(*int32)(unsafe.Add(a, uint32(cI)))
	if aF == 0 {
		goto c
	}
	cJ = 32 - cF
	if D != 0 {
		goto ai
	}
	cK = 0
aj:
	cL = D + cK<<2
	if V == aF&-2 {
		goto ak
	}
al:
	cM = -1
	cN = int32(int64(cM<<(uint(cJ)%32)) ^ int64(cM))
	cO = cN & (cG + 1)
	cP = D + cO<<2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ == 0 {
		goto c
	}
	aG = 2
	aH = cQ
	aI = cO
	cR = cP
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == aH&-2 {
		goto an
	}
ao:
	cS = (aG + aI) & cN
	cT = D + cS<<2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU != 0 {
		aG = aG + 1
		aH = cU
		aI = cS
		cR = cT
		goto am
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	fs = m.G0
	w = fs - 16
	m.G0 = w
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto j
	}
	X = i & -1048576
	ft = *(*int32)(unsafe.Add(a, uint32(X)))
	if ft != 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(X)+32))
	fu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL)+8))))
	if fu == 0 {
		goto j
	}
	fv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(fv)>>(uint(int32(uint32(i)>>3))%32))&1 != 0 {
		goto j
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	if fw == 1 {
		goto ap
	}
aq:
	fB = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, fB, i, fD)
	a = m.M
	b = m.StepsLeft
j:
	aM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM&-1048576)))
	if aN == 0 {
		goto q
	}
	if i != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	m.StepsLeft = b - 1
	Fn1422(m, aN, aN+128, w+8, 20)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = w + 16
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cY
	if aO == cY {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(aO&-1048576)))
	if F == 0 {
		goto d
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(F)+273)))
	cZ = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cZ
	if fH != 1 {
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(F)+156))
	if cZ == fI {
		goto at
	}
	j = F + 128
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fJ == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c0 = -2
	aP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c1 = aP * -480352335
	if uint32(c1) <= 1 {
		goto au
	}
	Y = c1 & c0
av:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	c3 = int32(uint32(Y) >> (uint(c2) % 32))
	c4 = c3 << 2
	c5 = G + c4
	aQ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if aQ == 0 {
		goto d
	}
	c6 = 32 - c2
	if G != 0 {
		goto aw
	}
	c7 = 0
ax:
	c8 = G + c7<<2
	if Y == aQ&-2 {
		goto ay
	}
az:
	c9 = -1
	da = int32(int64(c9<<(uint(c6)%32)) ^ int64(c9))
	db = da & (c3 + 1)
	dc = G + db<<2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if dd == 0 {
		goto d
	}
	aR = 2
	aS = dd
	aT = db
	de = dc
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == aS&-2 {
		goto aB
	}
aC:
	df = (aR + aT) & da
	dg = G + df<<2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh != 0 {
		aR = aR + 1
		aS = dh
		aT = df
		de = dg
		goto aA
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aO
	fR = m.G0
	x = fR - 16
	m.G0 = x
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto k
	}
	aa = k & -1048576
	fS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fS != 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	fT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)+8))))
	if fT == 0 {
		goto k
	}
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(fU)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto k
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+16)))
	if fV == 1 {
		goto aD
	}
aE:
	f0 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, f0, k, f2)
	a = m.M
	b = m.StepsLeft
k:
	aX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX&-1048576)))
	if aY == 0 {
		goto r
	}
	if k != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	m.StepsLeft = b - 1
	Fn1422(m, aY, aY+128, x+8, 20)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = x + 16
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto b
	}
	ab = q & -1048576
	dl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if dl == 0 {
		goto aH
	}
	I = dl
aI:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(I)+273)))
	do = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = do
	if gg != 1 {
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(I)+156))
	if do == gh {
		goto aJ
	}
	l = I + 128
	gi = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if gi == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dp = -2
	a1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dq = a1 * -480352335
	if uint32(dq) <= 1 {
		goto aK
	}
	ac = dq & dp
aL:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ds = int32(uint32(ac) >> (uint(dr) % 32))
	dt = ds << 2
	du = J + dt
	a2 = *(*int32)(unsafe.Add(a, uint32(du)))
	if a2 == 0 {
		goto b
	}
	dv = 32 - dr
	if J != 0 {
		goto aM
	}
	dw = 0
aN:
	dx = J + dw<<2
	if ac == a2&-2 {
		goto aO
	}
aP:
	dy = -1
	dz = int32(int64(dy<<(uint(dv)%32)) ^ int64(dy))
	dA = dz & (ds + 1)
	dB = J + dA<<2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if dC == 0 {
		goto b
	}
	a3 = 2
	a4 = dC
	a5 = dA
	dD = dB
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == a4&-2 {
		goto aR
	}
aS:
	dE = (a3 + a5) & dz
	dF = J + dE<<2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if dG != 0 {
		a3 = a3 + 1
		a4 = dG
		a5 = dE
		dD = dF
		goto aQ
	}
b:
	m.G0 = c + 16
	goto a
ae:
	b6 = at & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(b6)))
	if A == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+273)))
	if eY != 1 {
		goto e
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(A)+156))
	if d == eZ {
		goto aT
	}
	g = A + 128
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e0 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b7 = -2
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = au * -480352335
	if uint32(b8) <= 1 {
		goto aU
	}
	S = b8 & b7
aV:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ca = int32(uint32(S) >> (uint(b9) % 32))
	cb = ca << 2
	cc = B + cb
	av = *(*int32)(unsafe.Add(a, uint32(cc)))
	if av == 0 {
		goto e
	}
	cd = 32 - b9
	if B != 0 {
		goto aW
	}
	ce = 0
aX:
	cf = B + ce<<2
	if S == av&-2 {
		goto aY
	}
aZ:
	cg = -1
	ch = int32(int64(cg<<(uint(cd)%32)) ^ int64(cg))
	ci = ch & (ca + 1)
	cj = B + ci<<2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck == 0 {
		goto e
	}
	aw = 2
	ax = ck
	ay = ci
	cl = cj
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == ax&-2 {
		goto a1
	}
a2:
	cm = (aw + ay) & ch
	cn = B + cm<<2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if co != 0 {
		aw = aw + 1
		ax = co
		ay = cm
		cl = cn
		goto a0
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	u = *(*int32)(unsafe.Add(a, uint32(b6)))
	if u == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 8
	v = u + 128
	cs = c + 12
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if e8 != 1 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	U = *(*int32)(unsafe.Add(a, uint32(u)+256))
	cu = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if cu != 0 {
		goto a3
	}
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if cy != 0 {
		goto a5
	}
a6:
	fd = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if fd != 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if uint32(fg) < uint32(fh) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, u, 20)
	a = m.M
	b = m.StepsLeft
l:
	goto p
aT:
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = 0
	goto e
aU:
	S = b7
	goto aV
aW:
	ce = int32(1) << (uint(cd) % 32)
	goto aX
s:
	if uint32(az) < 2 {
		goto e
	}
	if az&1 != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
ba:
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cq = 1
	cr = e4 - cq
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cr
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e6 != 0 {
		goto bb
	}
	T = 0
bc:
	if base.B2i32(uint32(T) < 5)|base.B2i32(uint32(int32(uint32(T)>>2)) < uint32(cr)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	e7 = Fn1135(m, g, int32(uint32(T)>>1))
	a = m.M
	b = m.StepsLeft
	goto e
aY:
	e1 = *(*int32)(unsafe.Add(a, uint32(cb+cf)))
	if e1 == au {
		az = av
		aA = cc
		goto s
	}
	goto aZ
a1:
	e2 = *(*int32)(unsafe.Add(a, uint32(cf+ay<<2)))
	if e2 == au {
		az = ax
		aA = cl
		goto s
	}
	goto a2
a9:
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cp
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e3 + cp
	goto ba
bb:
	T = cq << (uint(32-e5) % 32)
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	e9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aB = e9
	cv = cu << 2
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(ct-fa) <= 1048575 {
		goto l
	}
	cw = 4
	cx = cv - cw
	if cx != 0 {
		aB = aB + cw
		cv = cx
		goto be
	}
	goto a4
a5:
	fb = *(*int32)(unsafe.Add(a, uint32(U)+80))
	aC = fb
	cz = cy << 2
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(ct-fc) <= 1048575 {
		goto l
	}
	cA = 4
	cB = cz - cA
	if cB != 0 {
		aC = aC + cA
		cz = cB
		goto bf
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	fe = Fn1535(m, v, u+156)
	a = m.M
	b = m.StepsLeft
	if fe == 0 {
		goto bd
	}
	goto a8
af:
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = 0
	goto c
ag:
	V = cD
	goto ah
ai:
	cK = int32(1) << (uint(cJ) % 32)
	goto aj
t:
	if uint32(aJ) < 2 {
		goto c
	}
	if aJ&1 != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
bh:
	fo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cW = 1
	cX = fo - cW
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cX
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	fq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fq != 0 {
		goto bi
	}
	W = 0
bj:
	if base.B2i32(uint32(W) < 5)|base.B2i32(uint32(int32(uint32(W)>>2)) < uint32(cX)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	fr = Fn1135(m, h, int32(uint32(W)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
ak:
	fl = *(*int32)(unsafe.Add(a, uint32(cH+cL)))
	if fl == aE {
		aJ = aF
		aK = cI
		goto t
	}
	goto al
an:
	fm = *(*int32)(unsafe.Add(a, uint32(cL+aI<<2)))
	if fm == aE {
		aJ = aH
		aK = cR
		goto t
	}
	goto ao
bg:
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cV
	fn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fn + cV
	goto bh
bi:
	W = cW << (uint(32-fp) % 32)
	goto bj
ap:
	fx = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+68))
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz+172)))
	if fy != fA {
		goto j
	}
	goto aq
q:
	if i == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if E == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if fF != 1 {
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(E)+156))
	if d == fG {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn1413(m, E+128, w+12)
	a = m.M
	b = m.StepsLeft
	goto h
ar:
	fE = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if fE != 0 {
		goto h
	}
	goto as
bk:
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = 0
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = 0
	goto d
au:
	Y = c0
	goto av
aw:
	c7 = int32(1) << (uint(c6) % 32)
	goto ax
u:
	if uint32(aU) < 2 {
		goto d
	}
	if aU&1 != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
bm:
	fN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dj = 1
	dk = fN - dj
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dk
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	fP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fP != 0 {
		goto bn
	}
	Z = 0
bo:
	if base.B2i32(uint32(Z) < 5)|base.B2i32(uint32(int32(uint32(Z)>>2)) < uint32(dk)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	fQ = Fn1135(m, j, int32(uint32(Z)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
ay:
	fK = *(*int32)(unsafe.Add(a, uint32(c4+c8)))
	if fK == aP {
		aU = aQ
		aV = c5
		goto u
	}
	goto az
aB:
	fL = *(*int32)(unsafe.Add(a, uint32(c8+aT<<2)))
	if fL == aP {
		aU = aS
		aV = de
		goto u
	}
	goto aC
bl:
	di = 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = di
	fM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = fM + di
	goto bm
bn:
	Z = dj << (uint(32-fO) % 32)
	goto bo
aD:
	fW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+68))
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY+172)))
	if fX != fZ {
		goto k
	}
	goto aE
r:
	if k == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if H == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = f
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+273)))
	if f4 != 1 {
		goto i
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(H)+156))
	if f == f5 {
		goto bp
	}
	m.StepsLeft = b - 1
	Fn1413(m, H+128, x+12)
	a = m.M
	b = m.StepsLeft
	goto i
aF:
	f3 = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if f3 != 0 {
		goto i
	}
	goto aG
bp:
	*(*int32)(unsafe.Add(a, uint32(H)+156)) = 0
	goto i
aH:
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	f6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aZ)+8))))
	if f6 == 0 {
		goto b
	}
	f7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(f7)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		a0 = q
		goto v
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+16)))
	if f8 == 1 {
		goto bq
	}
br:
	gd = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, gd, q, gf)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dm == 0 {
		goto b
	}
	a0 = dm
v:
	dn = *(*int32)(unsafe.Add(a, uint32(a0&-1048576)))
	if dn == 0 {
		goto b
	}
	I = dn
	goto aI
bq:
	f9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+68))
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb+172)))
	if ga != gc {
		a0 = q
		goto v
	}
	goto br
aJ:
	*(*int32)(unsafe.Add(a, uint32(I)+156)) = 0
	goto b
aK:
	ac = dp
	goto aL
aM:
	dw = int32(1) << (uint(dv) % 32)
	goto aN
w:
	if uint32(a6) < 2 {
		goto b
	}
	if a6&1 != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
bt:
	gm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dI = 1
	dJ = gm - dI
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dJ
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	gp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gp != 0 {
		goto bu
	}
	ad = 0
bv:
	if base.B2i32(uint32(ad) < 5)|base.B2i32(uint32(int32(uint32(ad)>>2)) < uint32(dJ)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	gq = Fn1135(m, l, int32(uint32(ad)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
aO:
	gj = *(*int32)(unsafe.Add(a, uint32(dt+dx)))
	if gj == a1 {
		a6 = a2
		a7 = du
		goto w
	}
	goto aP
aR:
	gk = *(*int32)(unsafe.Add(a, uint32(dx+a5<<2)))
	if gk == a1 {
		a6 = a4
		a7 = dD
		goto w
	}
	goto aS
bs:
	dH = 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dH
	gl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = gl + dH
	goto bt
bu:
	ad = dI << (uint(32-gn) % 32)
	goto bv
M:
	dK = a8 & -1048576
	K = *(*int32)(unsafe.Add(a, uint32(dK)))
	if K == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(K)+273)))
	if gr != 1 {
		goto f
	}
	gs = *(*int32)(unsafe.Add(a, uint32(K)+156))
	if d == gs {
		goto bw
	}
	n = K + 128
	gt = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if gt == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dL = -2
	a9 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	dM = a9 * -480352335
	if uint32(dM) <= 1 {
		goto bx
	}
	ae = dM & dL
by:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dO = int32(uint32(ae) >> (uint(dN) % 32))
	dP = dO << 2
	dQ = L + dP
	ba = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if ba == 0 {
		goto f
	}
	dR = 32 - dN
	if L != 0 {
		goto bz
	}
	dS = 0
bA:
	dT = L + dS<<2
	if ae == ba&-2 {
		goto bB
	}
bC:
	dU = -1
	dV = int32(int64(dU<<(uint(dR)%32)) ^ int64(dU))
	dW = dV & (dO + 1)
	dX = L + dW<<2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if dY == 0 {
		goto f
	}
	bb = 2
	bc = dY
	bd = dW
	dZ = dX
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == bc&-2 {
		goto bE
	}
bF:
	d0 = (bb + bd) & dV
	d1 = L + d0<<2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d2 != 0 {
		bb = bb + 1
		bc = d2
		bd = d0
		dZ = d1
		goto bD
	}
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	y = *(*int32)(unsafe.Add(a, uint32(dK)))
	if y == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f
	z = y + 128
	d6 = p + 8
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if gB != 1 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	ag = *(*int32)(unsafe.Add(a, uint32(y)+256))
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if d8 != 0 {
		goto bG
	}
bH:
	ec = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if ec != 0 {
		goto bI
	}
bJ:
	gG = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if gG != 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	gI = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if uint32(gJ) < uint32(gK) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, y, 20)
	a = m.M
	b = m.StepsLeft
m:
	goto o
bw:
	*(*int32)(unsafe.Add(a, uint32(K)+156)) = 0
	goto f
bx:
	ae = dL
	goto by
bz:
	dS = int32(1) << (uint(dR) % 32)
	goto bA
x:
	if uint32(be) < 2 {
		goto f
	}
	if be&1 != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
bN:
	gx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d4 = 1
	d5 = gx - d4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d5
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	gz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gz != 0 {
		goto bO
	}
	af = 0
bP:
	if base.B2i32(uint32(af) < 5)|base.B2i32(uint32(int32(uint32(af)>>2)) < uint32(d5)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	gA = Fn1135(m, n, int32(uint32(af)>>1))
	a = m.M
	b = m.StepsLeft
	goto f
bB:
	gu = *(*int32)(unsafe.Add(a, uint32(dP+dT)))
	if gu == a9 {
		be = ba
		bf = dQ
		goto x
	}
	goto bC
bE:
	gv = *(*int32)(unsafe.Add(a, uint32(dT+bd<<2)))
	if gv == a9 {
		be = bc
		bf = dZ
		goto x
	}
	goto bF
bM:
	d3 = 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d3
	gw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = gw + d3
	goto bN
bO:
	af = d4 << (uint(32-gy) % 32)
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	gC = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bg = gC
	d9 = d8 << 2
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(d7-gD) <= 1048575 {
		goto m
	}
	ea = 4
	eb = d9 - ea
	if eb != 0 {
		bg = bg + ea
		d9 = eb
		goto bR
	}
	goto bH
bI:
	gE = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	bh = gE
	ed = ec << 2
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(d7-gF) <= 1048575 {
		goto m
	}
	ee = 4
	ef = ed - ee
	if ef != 0 {
		bh = bh + ee
		ed = ef
		goto bS
	}
	goto bJ
bK:
	m.StepsLeft = b - 1
	gH = Fn1535(m, z, y+156)
	a = m.M
	b = m.StepsLeft
	if gH == 0 {
		goto bQ
	}
	goto bL
N:
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	gL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+8))))
	if gL == 0 {
		goto a
	}
	gM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(gM)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		bj = r
		goto y
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+16)))
	if gN == 1 {
		goto bT
	}
bU:
	gS = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, gS, r, gU)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if eh == 0 {
		goto a
	}
	bj = eh
y:
	ei = *(*int32)(unsafe.Add(a, uint32(bj&-1048576)))
	if ei == 0 {
		goto a
	}
	N = ei
	goto O
bT:
	gO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+68))
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ+172)))
	if gP != gR {
		bj = r
		goto y
	}
	goto bU
P:
	*(*int32)(unsafe.Add(a, uint32(N)+156)) = 0
	goto a
Q:
	ai = ej
	goto R
S:
	eq = int32(1) << (uint(ep) % 32)
	goto T
z:
	if uint32(bp) < 2 {
		goto a
	}
	if bp&1 != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
bW:
	g1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eC = 1
	eD = g1 - eC
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eD
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	g3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if g3 != 0 {
		goto bX
	}
	aj = 0
bY:
	if base.B2i32(uint32(aj) < 5)|base.B2i32(uint32(int32(uint32(aj)>>2)) < uint32(eD)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g4 = Fn1135(m, o, int32(uint32(aj)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
U:
	gY = *(*int32)(unsafe.Add(a, uint32(en+er)))
	if gY == bk {
		bp = bl
		bq = eo
		goto z
	}
	goto V
X:
	gZ = *(*int32)(unsafe.Add(a, uint32(er+bo<<2)))
	if gZ == bk {
		bp = bn
		bq = ex
		goto z
	}
	goto Y
bV:
	eB = 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eB
	g0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g0 + eB
	goto bW
bX:
	aj = eC << (uint(32-g2) % 32)
	goto bY
aa:
	eI = 1
	ha = base.I32_div_u_s(eH|2, int32(3))
	bt = eI << (uint(0-base.I32_clz(ha-eI)) % 32)
	goto ab
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bk, c, i, I, J, an, K, bl, j, k, bm, e, v, bn, ao, L int32
	var ap, bo, aq, ar, bp, as, N, at, bq, au, av, O, w, aw, ax, ay int32
	var r, br, P, bs, Q, az, R, bt, S, aA, bu, x, aB, bv, bw, bx int32
	var by, bz, aC, bA, bB, aD, bC, f, T, bD, d, bE, aE, bF, U, aF int32
	var V, bG, l, n, bH, g, y, bI, aG, aH, W, bJ, aI, aJ, bK, aK int32
	var aL, X, bL, aM, aN, Y, z, aO, Z, aP, aa, bM, o, bN, bO, ab int32
	var aQ, ac, bP, p, q, bQ, h, A, bR, aR, aS, ad, bS, aT, aU, bT int32
	var aV, aW, ae, bU, aX, aY, af, B, aZ, a0, a1, bV, s, a2, bW, bX int32
	var C, a3, a4, a5, bY, a6, bZ, b0, b1, a7, a8, b2, b3, b4, ag, b5 int32
	var b6, b7, b8, ah, ai, aj, D, b9, ca, a9 int32
	var cb, E, t, ba, bb, bc, bd, be, bf, ak, bg, bh, F, u, cc, G int64
	var al, am, bi, H, cd, bj int64
	bk = m.G0
	c = bk - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 2
	if l1 != 0 {
		goto r
	}
	i = 8637704
s:
	I = l2 + 8
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	if cb<<32 != -498216206336 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(i)))
	t = E & -4294967296
	if t <= -489626271745 {
		goto t
	}
	if t == -485331304448 {
		goto u
	}
	if t != -489626271744 {
		goto e
	}
	J = base.I32_wrap_i64(E)
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if an&8 == 0 {
		goto v
	}
	j = J
	k = an
w:
	if k&512 == 0 {
		r = j
		goto c
	}
	if k&2048 != 0 {
		goto x
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k&64 != 0 {
		goto y
	}
	e = bm
z:
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k&1024 != 0 {
		goto A
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	as = (bp + 208) & 255
	if uint32(v) < 2 {
		w = as
		goto f
	}
	N = e + 2
	at = as
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	au = at*10 + (bq+208)&255
	av = N + 2
	if uint32(av) < uint32(e+v<<1) {
		N = av
		at = au
		goto B
	}
	O = au
C:
	if O < 0 {
		r = j
		goto c
	}
	w = O
f:
	aw = 1
	r = w<<(uint(aw)%32) | aw
c:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = r
D:
	x = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(aB)
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if bw&16 == aB {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	m.StepsLeft = b - 1
	bx = Fn6998(m, l0, c+80, c+92, c+16)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if by != 0 {
		goto E
	}
	bh = -515396075520
F:
	*(*int64)(unsafe.Add(a, uint32(l2))) = bh
	a9 = 1
G:
	m.G0 = c + 96
	m.StepsLeft = b
	return a9
r:
	i = l2 + 16
	goto s
a:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bC
	f = c + 88
	F = *(*int64)(unsafe.Add(a, uint32(i)))
	u = F & -4294967296
	if u <= -489626271745 {
		goto H
	}
	if u == -485331304448 {
		goto I
	}
	if u != -489626271744 {
		goto g
	}
	ab = base.I32_wrap_i64(F)
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aQ&8 == 0 {
		goto J
	}
	p = aQ
	q = ab
K:
	if p&512 == 0 {
		s = q
		goto d
	}
	if p&2048 != 0 {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if p&64 != 0 {
		goto M
	}
	h = bQ
N:
	A = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if p&1024 != 0 {
		goto O
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aV = (bT + 208) & 255
	if uint32(A) < 2 {
		B = aV
		goto h
	}
	aW = aV
	ae = h + 2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	aX = aW*10 + (bU+208)&255
	aY = ae + 2
	if uint32(aY) < uint32(h+A<<1) {
		aW = aX
		ae = aY
		goto P
	}
	af = aX
Q:
	if af < 0 {
		s = q
		goto d
	}
	B = af
h:
	aZ = 1
	s = B<<(uint(aZ)%32) | aZ
d:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = s
k:
	am = *(*int64)(unsafe.Add(a, uint32(I)))
	bi = am & -4294967296
	if bi == -498216206336 {
		goto R
	}
	if am&-17179869184 == -532575944704 {
		goto S
	}
	m.StepsLeft = b - 1
	bX = Fn6871(m, l0, I)
	a = m.M
	b = m.StepsLeft
	C = bX
T:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	a3 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a4
	if C == 0 {
		goto U
	}
	a5 = c + 76
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 16 | 4
	H = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bY
	a6 = c + 32
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	if a7 != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	b2 = Fn7007(m, l0, a5, f, a6)
	a = m.M
	b = m.StepsLeft
	if b2 != 0 {
		goto l
	}
	ag = 0
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ah = b8
	ai = ag
	aj = b7
n:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ah
	D = ai
i:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	a9 = D
	goto G
e:
	m.StepsLeft = b - 1
	bu = Fn6728(m, l0, i, c+92)
	a = m.M
	b = m.StepsLeft
	if bu == 0 {
		goto a
	}
	goto D
X:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= br {
		goto Y
	}
Z:
	goto a
u:
	r = base.I32_wrap_i64(E) | 4
	goto c
aa:
	ax = base.I32_wrap_i64(E)
	if ax < 0 {
		goto e
	}
	ay = 1
	r = ax<<(uint(ay)%32) | ay
	goto c
t:
	if t == -541165879296 {
		goto aa
	}
	if t == -498216206336 {
		goto a
	}
	goto e
v:
	m.StepsLeft = b - 1
	K = Fn6706(m, l0, J)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	j = K
	k = bl
	goto w
x:
	w = int32(uint32(k) >> 16)
	goto f
y:
	e = j + 8
	goto z
A:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ao = (bn - 48) & 255
	if uint32(v) < 2 {
		w = ao
		goto f
	}
	L = e + 1
	ap = ao
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aq = ap*10 + (bo-48)&255
	ar = L + 1
	if uint32(ar) < uint32(e+v) {
		L = ar
		ap = aq
		goto ab
	}
	O = aq
	goto C
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	P = l0 + 1104
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if P == bs {
		goto ac
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	R = l0 + 1128
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if R == bt {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto Z
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = Q + 3936
	az = *(*int32)(unsafe.Add(a, uint32(Q)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = az
	*(*int32)(unsafe.Add(a, uint32(az))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+3940)) = P
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = S + 3816
	aA = *(*int32)(unsafe.Add(a, uint32(S)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+3820)) = R
	goto af
E:
	ba = *(*int64)(unsafe.Add(a, uint32(c)+16))
	switch base.I32_wrap_i64(int64(uint64(ba)>>32))&255 - 3 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
		ak = ba
	}
o:
	bg = 1
	bh = int64(uint64(ak)>>(uint(bg)%64))&bg | -515396075520
	goto F
ah:
	bd = 7
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(aD) < 25494368 {
		goto ai
	}
	be = bd
aj:
	if uint32(aD) < 25494080 {
		goto ak
	}
	bf = be
al:
	ak = bf
	goto o
ag:
	bz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(bz-16)))
	if aC&32 != 0 {
		goto am
	}
	bb = 7
an:
	if aC&64 != 0 {
		goto ao
	}
	bc = bb
ap:
	ak = bc
	goto o
am:
	bb = 6
	goto an
ao:
	bc = 2
	goto ap
ai:
	be = 2
	goto aj
ak:
	bf = bd
	goto al
I:
	s = base.I32_wrap_i64(F) | 4
	goto d
g:
	m.StepsLeft = b - 1
	bV = Fn6727(m, l0, i, f)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto k
	}
	D = 0
	goto i
aq:
	a0 = base.I32_wrap_i64(F)
	if a0 < 0 {
		goto g
	}
	a1 = 1
	s = a0<<(uint(a1)%32) | a1
	goto d
H:
	if u == -541165879296 {
		goto aq
	}
	if u != -498216206336 {
		goto g
	}
	T = 0
	bD = m.G0
	d = bD - 16
	m.G0 = d
	cc = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bE
	aE = d + 8
	m.StepsLeft = b - 1
	bF = Fn6869(m, l0, 3, aE)
	a = m.M
	b = m.StepsLeft
	if bF == T {
		o = T
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	al = G & -4294967296
	if al != -541165879296 {
		goto ar
	}
	aP = base.I32_wrap_i64(G)
	if aP < 0 {
		goto p
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP<<(uint(aa)%32) | aa
	o = aa
b:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	m.G0 = d + 16
	if o != 0 {
		goto k
	}
	D = 0
	goto i
p:
	m.StepsLeft = b - 1
	bM = Fn6727(m, l0, aE, f)
	a = m.M
	b = m.StepsLeft
	o = bM
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_wrap_i64(G) | 4
	o = 1
	goto b
ar:
	if al == -485331304448 {
		goto as
	}
	if al != -489626271744 {
		goto p
	}
	U = base.I32_wrap_i64(G)
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if aF&8 == 0 {
		goto at
	}
	l = aF
	n = U
au:
	if l&512 == 0 {
		Z = n
		goto q
	}
	if l&2048 != 0 {
		goto av
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if l&64 != 0 {
		goto aw
	}
	g = bH
ax:
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if l&1024 != 0 {
		goto ay
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aK = (bK + 208) & 255
	if uint32(y) < 2 {
		z = aK
		goto j
	}
	aL = aK
	X = g + 2
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	aM = aL*10 + (bL+208)&255
	aN = X + 2
	if uint32(aN) < uint32(g+y<<1) {
		aL = aM
		X = aN
		goto az
	}
	Y = aM
aA:
	if Y < 0 {
		Z = n
		goto q
	}
	z = Y
j:
	aO = 1
	Z = z<<(uint(aO)%32) | aO
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	o = 1
	goto b
at:
	m.StepsLeft = b - 1
	V = Fn6706(m, l0, U)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		o = T
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	l = bG
	n = V
	goto au
av:
	z = int32(uint32(l) >> 16)
	goto j
aw:
	g = n + 8
	goto ax
ay:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aG = (bI - 48) & 255
	if uint32(y) < 2 {
		z = aG
		goto j
	}
	aH = aG
	W = g + 1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aI = aH*10 + (bJ-48)&255
	aJ = W + 1
	if uint32(aJ) < uint32(g+y) {
		aH = aI
		W = aJ
		goto aB
	}
	Y = aI
	goto aA
J:
	m.StepsLeft = b - 1
	ac = Fn6706(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(ac)))
		p = bP
		q = ac
		goto K
	}
	D = 0
	goto i
L:
	B = int32(uint32(p) >> 16)
	goto h
M:
	h = q + 8
	goto N
O:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aR = (bR - 48) & 255
	if uint32(A) < 2 {
		B = aR
		goto h
	}
	aS = aR
	ad = h + 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aT = aS*10 + (bS-48)&255
	aU = ad + 1
	if uint32(aU) < uint32(h+A) {
		aS = aT
		ad = aU
		goto aC
	}
	af = aT
	goto Q
R:
	C = base.I32_wrap_i64(am)
	goto T
S:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if bi == -532575944704 {
		goto aD
	}
	a2 = 8529440
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 68
	ah = bW
	ai = 0
	aj = l0 + 12
	goto n
aD:
	a2 = 8480040
	goto aE
U:
	ah = a4
	ai = 0
	aj = a3
	goto n
l:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if b4 != 0 {
		goto aF
	}
	bj = -515396075520
aG:
	*(*int64)(unsafe.Add(a, uint32(l2))) = bj
	ag = 1
	goto m
aH:
	m.StepsLeft = b - 1
	b3 = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, a5, f, a6)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto l
	}
	ag = 0
	goto m
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if a8 != 0 {
		goto aH
	}
	goto W
aF:
	cd = int64(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	bj = int64(uint64(cd)>>3)&1 | -515396075520
	goto aG
}
func Fn1922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var dU uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, dV, aP, aQ, ag, F, aR, aS, aT, dW, dX, c, l, aU, dY, aV int32
	var ah, aW, dZ, aX, aY, d0, d1, ai, d2, d3, u, d4, aZ, aj, v, a0 int32
	var n, a1, a2, a3, ak, a4, a5, a6, d5, d6, a7, a8, al, a9, ba, bb int32
	var bc, bd, d7, be, G, o, bf, bg, d8, am, an, H, bh, bi, d9, ea int32
	var bj, bk, bl, bm, bn, ao, eb, w, x, I, ec, ap, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, bo, em, aq, bp, bq, ar, en, as, y, J, eo int32
	var at, ep, eq, er, es, et, eu, ev, ew, ex, br, bs, bt, bu, K, bv int32
	var ey, bw, ez, eA, au, bx, by, av, aw, d, p, eB, bz, bA, eC, bB int32
	var bC, eD, bD, bE, e, ax, L, eE, eF, q, bF, bG, bH, z, ay, bI int32
	var bJ, bK, bL, bM, bN, eG, az, bO, eH, eI, N, eJ, bP, eK, bQ, eL int32
	var eM, eN, aA, eO, f, bR, eP, bS, aB, bT, eQ, bU, aC, bV, O, P int32
	var Q, eR, bW, aD, bX, g, bY, bZ, A, r, b0, eS, b1, aE, b2, eT int32
	var b3, b4, eU, eV, aF, eW, eX, B, eY, b5, aG, C, b6, s, b7, b8 int32
	var b9, aH, ca, cb, cc, eZ, e0, cd, ce, aI, cf, cg, ch, ci, cj, e1 int32
	var ck, R, t, cl, cm, e2, aJ, aK, S, cn, co, e3, e4, cp, cq, cr int32
	var cs, ct, aL, e5, D, cu, e6, cv, cw, cx, e7, aM, cy, E, T, e8 int32
	var aN, e9, fa, fb, fc, fd, fe, ff, fg, fh, cz, cA, cB, cC, fi, fj int32
	var fk, fl, cD, fm, fn, fo, cE, cF, U, cG, fp, cH, cI, V, cJ, fq int32
	var cK, cL, W, cM int32
	var h, cN, cO, cP, cQ, X, cR, cS, cT, cU, cV, cW, j, Y, cX, Z int64
	var cY, cZ, c0, c1, aa, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, fr, dk, dl, fs, ft, fu, fv, i, dm int64
	var dn, do, dp, ab, dq, dr, ds, dt, du, dv, k, ac, dw, ad, dx, dy int64
	var dz, dA, ae, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, fw, dT, fx, aO, fy, fz, fA int64
	_, _, _, _, _ = eH, eI, eL, eM, eN
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	dV = *(*int32)(unsafe.Add(a, uint32(af+56)))
	if dV == l2 {
		goto v
	}
	if uint32(l2) <= 7 {
		goto w
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	au = *(*int32)(unsafe.Add(a, uint32(af&-1048576)))
	bx = 4
	by = 32 - l2
	av = bx << (uint(by) % 32)
	aw = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(int32(1)<<(uint(by)%32)), float64(2.6666666666666665)))
	d = (int32(int64(av)+int64(aw<<(uint(bx)%32))) + 23) & -8
	if base.B2i32(au == 0)|base.B2i32(1024 < uint32(d)) != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = bz + d
	if uint32(eB) < uint32(bA) {
		goto x
	}
	bD = bA
	bE = bz
y:
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	P = bE
z:
	Q = P + aw<<4
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bW = *(*int32)(unsafe.Add(a, uint32(eR+80)))
	fu = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = fv
	aD = Q + 16
	if av != 0 {
		goto A
	}
B:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(bX+24)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+32)))
	if bY != 0 {
		goto C
	}
D:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if g&1048575 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn3416(m, cB+996, g)
	a = m.M
	b = m.StepsLeft
g:
	fk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(fk+16))) = base.I64_extend_i32_u(aD)
	fl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(fl+24))) = base.I64_extend_i32_u(P)
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(cD+48))))
	aO = -541165879296
	*(*int64)(unsafe.Add(a, uint32(cD+32))) = fx | aO
	fm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(fm+40))) = base.I64_extend_i32_u(aw) | aO
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(fn+56))) = base.I64_extend_i32_u(l2) | aO
	fo = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(fo+80))) = base.I64_extend_i32_u(Q)
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE - -64)))
	if cF == 0 {
		goto F
	}
	U = cF
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(U+40))))
	*(*int64)(unsafe.Add(a, uint32(U+32))) = fy | -541165879296
	cG = *(*int32)(unsafe.Add(a, uint32(U+56)))
	if cG != 0 {
		U = cG
		goto G
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = fp + 16
H:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+56))
	if cI == 0 {
		goto h
	}
	V = cI
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(V+40))))
	*(*int64)(unsafe.Add(a, uint32(V+32))) = fz | -541165879296
	cJ = *(*int32)(unsafe.Add(a, uint32(V+56)))
	if cJ != 0 {
		V = cJ
		goto I
	}
h:
	m.StepsLeft = b
	return 1
n:
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+56))
	if cL == 0 {
		goto h
	}
	W = cL
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(W+40))))
	*(*int64)(unsafe.Add(a, uint32(W+32))) = fA | -541165879296
	cM = *(*int32)(unsafe.Add(a, uint32(W+56)))
	if cM != 0 {
		W = cM
		goto J
	}
	goto h
K:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = fq + 16
	goto n
v:
	aP = *(*int32)(unsafe.Add(a, uint32(af+16)))
	aQ = int32(4) << (uint(32-l2) % 32)
	if aQ != 0 {
		goto L
	}
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(ag+24)))
	aR = *(*int32)(unsafe.Add(a, uint32(ag+32)))
	aS = aR << 4
	aT = F + aS
	if aR != 0 {
		goto N
	}
	ar = F
O:
	if ar != aT {
		goto P
	}
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(bs+48))))
	*(*int64)(unsafe.Add(a, uint32(bs+32))) = fs | -541165879296
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt - -64)))
	if bu == 0 {
		goto R
	}
	K = bu
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(K+40))))
	*(*int64)(unsafe.Add(a, uint32(K+32))) = ft | -541165879296
	bv = *(*int32)(unsafe.Add(a, uint32(K+56)))
	if bv != 0 {
		K = bv
		goto S
	}
	goto K
L:
	base.MemoryFill(m, aP, int32(0), aQ)
	goto M
N:
	dW = *(*int32)(unsafe.Add(a, uint32(ag+56)))
	dX = m.G1
	c = F
	l = F
	aU = aS
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int64)(unsafe.Add(a, uint32(l)))
	if h != -506806140922 {
		goto U
	}
	aq = c
V:
	bp = 16
	bq = aU - bp
	if bq != 0 {
		c = aq
		l = l + bp
		aU = bq
		goto T
	}
	ar = aq
	goto O
U:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(dY+80)))
	cN = *(*int64)(unsafe.Add(a, uint32(aV)))
	cO = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	ah = 0
	cP = int64(uint64(h+498216206336) >> 32)
	if uint64(cP) <= 3 {
		goto W
	}
	bb = -1640531527
	w = (base.I32_wrap_i64(int64(uint64(h)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(h)*bb, int32(5))) * bb
d:
	if c != l {
		goto X
	}
Y:
	bo = aP + int32(uint32(w*-1640531527)>>(uint(dW)%32))<<2
	em = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(bo))) = c
	aq = c + 16
	goto V
i:
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	w = (int32(uint32(eb)>>3)&1 ^ base.I32_rotl(ao, int32(5))) * -1640531527
	goto d
o:
	if uint32(n) <= uint32(o) {
		ao = G
		goto i
	}
	bf = 1
	bg = o + bf
	if o&bf != 0 {
		goto Z
	}
	am = o
	an = G
aa:
	if bg == n {
		ao = an
		goto i
	}
	H = am + v
	bh = an
	bi = am - n
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bj = 5
	bk = -1640531527
	bl = (d9 ^ base.I32_rotl((ea^base.I32_rotl(bh, bj))*bk, bj)) * bk
	bm = 2
	bn = bi + bm
	if bn != 0 {
		H = H + bm
		bh = bl
		bi = bn
		goto ab
	}
	ao = bl
	goto i
p:
	G = be
	o = (n-1)&-4 + 4
	goto o
q:
	d7 = *(*int32)(unsafe.Add(a, uint32(bc+v)))
	be = (d7 ^ base.I32_rotl(bd, int32(5))) * -1640531527
	goto p
ac:
	if a3&a2 == 0 {
		be = al
		goto p
	}
	bc = a9
	bd = al
	goto q
W:
	switch base.I32_wrap_i64(cP) - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
	}
	cQ = cO ^ 7237128888997146477
	X = 13
	cR = cQ + (cN ^ 8317987319222330741)
	cS = base.I64_rotl(cQ, X) ^ cR
	cT = h & 4294967295
	cU = cT ^ cO ^ 8387220255154660723
	cV = cU + (cN ^ 7816392313619706465)
	cW = cS + cV
	j = 32
	Y = 16
	cX = cV ^ base.I64_rotl(cU, Y)
	Z = 21
	cY = cX + base.I64_rotl(cR, j)
	cZ = base.I64_rotl(cX, Z) ^ cY
	c0 = base.I64_rotl(cW, j) ^ 255 + cZ
	c1 = c0 ^ base.I64_rotl(cZ, Y)
	aa = 17
	c2 = cW ^ base.I64_rotl(cS, aa)
	c3 = c2 + (cY ^ cT)
	c4 = c1 + base.I64_rotl(c3, j)
	c5 = base.I64_rotl(c1, Z) ^ c4
	c6 = base.I64_rotl(c2, X) ^ c3
	c7 = c0 + c6
	c8 = c5 + base.I64_rotl(c7, j)
	c9 = c7 ^ base.I64_rotl(c6, aa)
	da = c9 + c4
	db = base.I64_rotl(c9, X) ^ da
	dc = c8 + db
	dd = dc ^ base.I64_rotl(db, aa)
	de = base.I64_rotl(c5, Y) ^ c8
	df = de + base.I64_rotl(da, j)
	dg = base.I64_rotl(dd, X) ^ (dd + df)
	dh = base.I64_rotl(de, Z) ^ df
	di = dh + base.I64_rotl(dc, j)
	dj = di + dg
	w = base.I32_wrap_i64(base.I64_rotl(dg, aa) ^ int64(uint64(dj)>>(uint(j)%64)) ^ base.I64_rotl(base.I64_rotl(dh, Y)^di, Z) ^ dj)
	goto d
ad:
	ai = base.I32_wrap_i64(h)
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if d2&1 != 0 {
		goto ag
	}
	u = ai
ah:
	d4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(aZ) < 3 {
		goto ai
	}
	aj = d4
aj:
	if aj != 0 {
		goto ak
	}
	v = 4
al:
	a0 = 0
	n = aZ << 2
	if n == a0 {
		G = ah
		o = a0
		goto o
	}
	a1 = int32(uint32(n-1) >> 2)
	if a1 == 0 {
		goto am
	}
	a2 = 1
	a3 = a1 + a2
	ak = 0
	a4 = ah
	a5 = a3 & 2147483646
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = ak + v
	d5 = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = 5
	a8 = -1640531527
	al = (d5 ^ base.I32_rotl((d6^base.I32_rotl(a4, a7))*a8, a7)) * a8
	a9 = ak + 8
	ba = a5 - 2
	if ba != 0 {
		ak = a9
		a4 = al
		a5 = ba
		goto an
	}
	goto ac
af:
	d1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(h))+8))
	w = d1
	goto d
ae:
	aW = base.I32_wrap_i64(h)
	dZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = 192
	if dZ&aX == aX {
		goto ao
	}
	aY = 20
ap:
	d0 = *(*int32)(unsafe.Add(a, uint32(aW+aY)))
	w = d0
	goto d
ao:
	aY = 28
	goto ap
ag:
	d3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	u = d3 & -8
	goto ah
ai:
	aj = u + 8
	goto aj
ak:
	v = aj
	goto al
am:
	bc = 0
	bd = ah
	goto q
Z:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(o+v))))
	am = bg
	an = (d8 ^ base.I32_rotl(G, int32(5))) * -1640531527
	goto aa
X:
	fr = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = -523986010112
	dk = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(dk) < 18446743571198377984 {
		goto a
	}
	x = base.I32_wrap_i64(dk)
	I = x & -1048576
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if ec != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)+8))))
	if ed == 0 {
		goto a
	}
	ee = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(x)>>6)&16380-192)))))
	if int32(uint32(ee)>>(uint(int32(uint32(x)>>3))%32))&1 != 0 {
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	if ef == 1 {
		goto aq
	}
ar:
	ej = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	el = *(*int32)(unsafe.Add(a, uint32(ek<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, ej, x, el)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = fr
	goto Y
aq:
	eg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+68))
	ei = *(*int32)(unsafe.Add(a, uint32(dX+172)))
	if eh != ei {
		goto a
	}
	goto ar
P:
	en = m.G1
	as = ar
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int64)(unsafe.Add(a, uint32(as)))
	if uint64(dl) < 18446743571198377984 {
		goto b
	}
	y = base.I32_wrap_i64(dl)
	J = y & -1048576
	eo = *(*int32)(unsafe.Add(a, uint32(J)))
	if eo != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(J)+32))
	ep = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)+8))))
	if ep == 0 {
		goto b
	}
	eq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(eq)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto b
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	if er == 1 {
		goto at
	}
au:
	ev = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, ev, y, ex)
	a = m.M
	b = m.StepsLeft
b:
	br = as + 16
	if br != aT {
		as = br
		goto as
	}
	goto Q
at:
	es = *(*int32)(unsafe.Add(a, uint32(J)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+68))
	eu = *(*int32)(unsafe.Add(a, uint32(en+172)))
	if et != eu {
		goto b
	}
	goto au
R:
	cK = bt + 16
	goto n
w:
	if l1 != 0 {
		goto av
	}
aw:
	m.StepsLeft = b
	return 0
av:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = ey + bw
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = ez - bw
	goto aw
f:
	e = eA + 996
	ax = 0
	L = base.B2i32(au != ax)
	if 1044481 <= uint32(d) {
		goto ax
	}
	if uint32(d) <= 4080 {
		goto ay
	}
	q = (d + 4095) & 2093056
	bF = 28 - base.I32_clz(q-1)
	m.StepsLeft = b - 1
	bG = Fn3409(m, e, q, bF, 16, L)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto az
	}
	z = bG
aA:
	ay = z & -1048576
	bI = int32(uint32(z)>>15) & 28
	bJ = ay | bI
	bK = 1
	bL = 12
	bM = int32(uint32(z) >> (uint(bL) % 32))
	bN = bK << (uint(bM) % 32)
	eG = *(*int32)(unsafe.Add(a, uint32(bJ)+52))
	*(*int32)(unsafe.Add(a, uint32(bJ)+52)) = int32(int64(bN) | int64(eG))
	az = bM&255 + int32(uint32(q)>>(uint(bL)%32)) - bK
	bO = int32(uint32(az) >> 5)
	if uint32(az) < 256 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn10874(m, bO, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	eC = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if eC != 99 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	bC = bB + d
	eD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(eD) < uint32(bC) {
		goto f
	}
	bD = bC
	bE = bB
	goto y
j:
	if O != 0 {
		P = O
		goto z
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
ax:
	m.StepsLeft = b - 1
	eE = Fn3407(m, e, d, L, 0)
	a = m.M
	b = m.StepsLeft
	O = eE
	goto j
ay:
	m.StepsLeft = b - 1
	eF = Fn3408(m, e, d, L, 0)
	a = m.M
	b = m.StepsLeft
	O = eF
	goto j
r:
	O = bV
	goto j
az:
	m.StepsLeft = b - 1
	bH = Fn3410(m, e, q, bF, L)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		bV = ax
		goto r
	}
	z = bH
	goto aA
k:
	bV = z
	goto r
aB:
	eH = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ay+bO<<2)+84)), base.Ui32(int32(1)<<(uint(az)%32))))
	if au != ax {
		goto aC
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eL = 48
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ)+48))))
	eN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bQ)+48)), base.Ui32(q)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(aA)+136))
	if eO != 0 {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+48))))
	eP = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if bS == -1 {
		goto aD
	}
	aB = bS
aE:
	if uint32(aB) <= uint32(bR) {
		goto aF
	}
	bT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+72))))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+84))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if bU == -1 {
		goto aG
	}
	aC = bU
aH:
	if uint32(bT) < uint32(aC) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3485(m, aA, f, 29, bT, aC)
	a = m.M
	b = m.StepsLeft
l:
	goto k
aC:
	eI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ay+bI)+116)), base.Ui32(bN)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[37])))
	bP = eJ + q
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[37]))) = bP
	eK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[38])))
	if uint32(bP) <= uint32(eK<<3) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3683(m, N+4992)
	a = m.M
	b = m.StepsLeft
	goto k
aD:
	aB = eP
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3485(m, aA, f, 5, bR, aB)
	a = m.M
	b = m.StepsLeft
	goto k
aG:
	aC = eQ
	goto aH
A:
	base.MemoryFill(m, aD, int32(0), av)
	goto B
C:
	bZ = bY << 4
	A = g
	r = P
	b0 = bZ
aI:
	dU++
	if dU&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int64)(unsafe.Add(a, uint32(A)))
	if i != -506806140922 {
		goto aJ
	}
	cv = r
aK:
	cw = 16
	cx = b0 - cw
	if cx != 0 {
		A = A + cw
		r = cv
		b0 = cx
		goto aI
	}
	e7 = m.G1
	aM = g
	cy = bZ
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int64)(unsafe.Add(a, uint32(aM)))
	if uint64(dT) < 18446743571198377984 {
		goto c
	}
	E = base.I32_wrap_i64(dT)
	T = E & -1048576
	e8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if e8 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T)+32))
	e9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)+8))))
	if e9 == 0 {
		goto c
	}
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(E)>>6)&16380-192)))))
	if int32(uint32(fa)>>(uint(int32(uint32(E)>>3))%32))&1 != 0 {
		goto c
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+16)))
	if fb == 1 {
		goto aM
	}
aN:
	ff = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(E&-4096)+4)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, ff, E, fh)
	a = m.M
	b = m.StepsLeft
c:
	cz = 16
	cA = cy - cz
	if cA != 0 {
		aM = aM + cz
		cy = cA
		goto aL
	}
	goto D
aJ:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(eS+80)))
	dm = *(*int64)(unsafe.Add(a, uint32(b1)))
	dn = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	aE = 0
	do = int64(uint64(i+498216206336) >> 32)
	if uint64(do) <= 3 {
		goto aO
	}
	ch = -1640531527
	D = (base.I32_wrap_i64(int64(uint64(i)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(i)*ch, int32(5))) * ch
e:
	cu = aD + int32(uint32(D*-1640531527)>>(uint(l2)%32))<<2
	e6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	fw = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(A))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e6
	*(*int64)(unsafe.Add(a, uint32(r))) = fw
	*(*int32)(unsafe.Add(a, uint32(cu))) = r
	cv = r + 16
	goto aK
m:
	e5 = *(*int32)(unsafe.Add(a, uint32(B)))
	D = (int32(uint32(e5)>>3)&1 ^ base.I32_rotl(aL, int32(5))) * -1640531527
	goto e
s:
	if uint32(s) <= uint32(t) {
		aL = R
		goto m
	}
	cl = 1
	cm = t + cl
	if t&cl != 0 {
		goto aP
	}
	aJ = t
	aK = R
aQ:
	if cm == s {
		aL = aK
		goto m
	}
	S = aJ + C
	cn = aK
	co = aJ - s
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(S+1))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cp = 5
	cq = -1640531527
	cr = (e3 ^ base.I32_rotl((e4^base.I32_rotl(cn, cp))*cq, cp)) * cq
	cs = 2
	ct = co + cs
	if ct != 0 {
		S = S + cs
		cn = cr
		co = ct
		goto aR
	}
	aL = cr
	goto m
t:
	R = ck
	t = (s-1)&-4 + 4
	goto s
u:
	e1 = *(*int32)(unsafe.Add(a, uint32(ci+C)))
	ck = (e1 ^ base.I32_rotl(cj, int32(5))) * -1640531527
	goto t
aS:
	if b9&b8 == 0 {
		ck = aI
		goto t
	}
	ci = cf
	cj = aI
	goto u
aO:
	switch base.I32_wrap_i64(do) - 1 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	default:
	}
	dp = dn ^ 7237128888997146477
	ab = 13
	dq = dp + (dm ^ 8317987319222330741)
	dr = base.I64_rotl(dp, ab) ^ dq
	ds = i & 4294967295
	dt = ds ^ dn ^ 8387220255154660723
	du = dt + (dm ^ 7816392313619706465)
	dv = dr + du
	k = 32
	ac = 16
	dw = du ^ base.I64_rotl(dt, ac)
	ad = 21
	dx = dw + base.I64_rotl(dq, k)
	dy = base.I64_rotl(dw, ad) ^ dx
	dz = base.I64_rotl(dv, k) ^ 255 + dy
	dA = dz ^ base.I64_rotl(dy, ac)
	ae = 17
	dB = dv ^ base.I64_rotl(dr, ae)
	dC = dB + (dx ^ ds)
	dD = dA + base.I64_rotl(dC, k)
	dE = base.I64_rotl(dA, ad) ^ dD
	dF = base.I64_rotl(dB, ab) ^ dC
	dG = dz + dF
	dH = dE + base.I64_rotl(dG, k)
	dI = dG ^ base.I64_rotl(dF, ae)
	dJ = dI + dD
	dK = base.I64_rotl(dI, ab) ^ dJ
	dL = dH + dK
	dM = dL ^ base.I64_rotl(dK, ae)
	dN = base.I64_rotl(dE, ac) ^ dH
	dO = dN + base.I64_rotl(dJ, k)
	dP = base.I64_rotl(dM, ab) ^ (dM + dO)
	dQ = base.I64_rotl(dN, ad) ^ dO
	dR = dQ + base.I64_rotl(dL, k)
	dS = dR + dP
	D = base.I32_wrap_i64(base.I64_rotl(dP, ae) ^ int64(uint64(dS)>>(uint(k)%64)) ^ base.I64_rotl(base.I64_rotl(dQ, ac)^dR, ad) ^ dS)
	goto e
aT:
	aF = base.I32_wrap_i64(i)
	eW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)))))
	if eW&1 != 0 {
		goto aW
	}
	B = aF
aX:
	eY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(b5) < 3 {
		goto aY
	}
	aG = eY
aZ:
	if aG != 0 {
		goto a0
	}
	C = 4
a1:
	b6 = 0
	s = b5 << 2
	if s == b6 {
		R = aE
		t = b6
		goto s
	}
	b7 = int32(uint32(s-1) >> 2)
	if b7 == 0 {
		goto a2
	}
	b8 = 1
	b9 = b7 + b8
	aH = 0
	ca = aE
	cb = b9 & 2147483646
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = aH + C
	eZ = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = 5
	ce = -1640531527
	aI = (eZ ^ base.I32_rotl((e0^base.I32_rotl(ca, cd))*ce, cd)) * ce
	cf = aH + 8
	cg = cb - 2
	if cg != 0 {
		aH = cf
		ca = aI
		cb = cg
		goto a3
	}
	goto aS
aV:
	eV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))+8))
	D = eV
	goto e
aU:
	b2 = base.I32_wrap_i64(i)
	eT = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = 192
	if eT&b3 == b3 {
		goto a4
	}
	b4 = 20
a5:
	eU = *(*int32)(unsafe.Add(a, uint32(b2+b4)))
	D = eU
	goto e
a4:
	b4 = 28
	goto a5
aW:
	eX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)))))
	B = eX & -8
	goto aX
aY:
	aG = B + 8
	goto aZ
a0:
	C = aG
	goto a1
a2:
	ci = 0
	cj = aE
	goto u
aP:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(t+C))))
	aJ = cm
	aK = (e2 ^ base.I32_rotl(R, int32(5))) * -1640531527
	goto aQ
aM:
	fc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+68))
	fe = *(*int32)(unsafe.Add(a, uint32(e7+172)))
	if fd != fe {
		goto c
	}
	goto aN
E:
	cC = g & -1048576
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+8)))
	if fi != 2 {
		goto g
	}
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cC+int32(uint32(g)>>17)&4)+192))))
	if int32(uint32(fj)>>(uint(int32(uint32(g)>>14))%32))&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3417(m, cB+996, g)
	a = m.M
	b = m.StepsLeft
	goto g
F:
	cH = cE + 16
	goto H
}
func Fn1967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b4, c, b5, x, aN, b6, K, b7, b8, aO, b9, ca, cb, aP, cc, cd int32
	var W, X, Y, ce, aQ, aR, cf, cg, ch, ci, Z, cj, ck, cl, cm, e int32
	var cn, aS, co, cp, cq, aT, cr, cs, ct, cu, aa, aU, p, aV, y, cv int32
	var cw, aW, aX, cx, aY, ab, cy, cz, ac, ad, ae, aZ, cA, af, L, cB int32
	var d, cC, N, cD, a0, a1, a2, cE, cF, cG, ag, cH, cI, cJ, cK, cL int32
	var a3, O, a4, ah, cM, cN, cO, cP, ai, aj, ak, al, cQ, P, cR, a5 int32
	var a6, cS, cT, cU, a7, cV, cW, cX, cY, cZ, a8, am, c0, Q, c1, c2 int32
	var c3, a9, c4, f, c5, ba, c6, c7, c8, bb, c9, da, db, dc, an, bc int32
	var q, bd, R, dd, de, be, df, dg, g, dh, bf, di, dj, dk, bg, dl int32
	var dm, dn, do, ao, bh, r, bi, n, dp, dq, o, z, A, h, bj, s int32
	var bk, dr, ds, bl, ap, aq, ar, bm, dt, du, dv, dw, dx, B, i, bn int32
	var t, bo, dy, dz, bp, as, at, au, bq, dA, dB, dC, dD, dE, C, j int32
	var br, u, bs, dF, dG, bt, av, aw, ax, bu, dH, dI, dJ, dK, dL, D int32
	var k, bv, v, bw, dM, dN, bx, ay, az, aA, by, dO, dP, dQ, dR, dS int32
	var S, E, bz, F, T, dT, aB, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, l, bA, w, bB, d4, d5, bC, aC, aD, aE, bD, d6, d7, d8, d9 int32
	var ea, eb, G, ec, ed, aF, ee, bE, ef, eg, eh, ei, bF, ej, bG, H int32
	var aG, bH, ek, aH, el, bI, em, en, eo, bJ, ep, bK, U, eq, er, es int32
	var et, bL, bM, bN, I, eu, ev int32
	var ew, V, ex, J, bO, bP, bQ, bR, bS, ey, bT, bU, bV, bW, bX, bY int64
	var bZ, b0, b1, ez, aI, aJ, eA, aK, aL, eB, b2, aM, b3, eC, eD int64
	_, _, _ = cj, c1, df
	b4 = m.G0
	c = b4 - 112
	m.G0 = c
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b5
	V = ew | -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = V
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	K = *(*int32)(unsafe.Add(a, uint32(b6)))
	if base.B2i32(K != 25515568)&base.B2i32(K != 25515592) == 0 {
		goto E
	}
	if K != 25455664 {
		goto F
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(x+24))))
	if cd&1 != 0 {
		J = V
		goto g
	}
h:
	W = 0
	m.StepsLeft = b - 1
	X = Fn6416(m, l0, 1, c+88, 25355324)
	a = m.M
	b = m.StepsLeft
	if X == W {
		I = W
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	m.StepsLeft = b - 1
	Fn11038(m, l0, 14, c, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	I = W
i:
	eu = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	m.G0 = c + 112
	m.StepsLeft = b
	return I
g:
	if J&-4294967296 != -498216206336 {
		goto j
	}
	Y = base.I32_wrap_i64(J)
	ce = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if base.B2i32(aR != 25515568)&base.B2i32(aR != 25515592) != 0 {
		goto j
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	if cf&96 != 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	if cg != 1015 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ch == ci {
		goto G
	}
j:
	Z = 0
	cj = 8637760
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[34])))
	cm = m.G0
	e = cm - 32
	m.G0 = e
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cn
	aS = *(*int32)(unsafe.Add(a, _consts[39]))
	if aS == Z {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ct = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	cu = Fn5881(m, l0, 25515592, cs, aS, ct, 0)
	a = m.M
	b = m.StepsLeft
	aa = cu
I:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aa
	if aa != 0 {
		goto x
	}
	y = 0
y:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	m.G0 = e + 32
	aW = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = y
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aX
	if y == 0 {
		bL = Z
		bM = aW
		bN = aX
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25358400
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = -506806140923
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aY
	bS = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bS
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c - -64
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = base.I64_extend_i32_u(y) | -498216206336
	ab = 0
	m.StepsLeft = b - 1
	cy = Fn5158(m, l0, c+16, ab)
	a = m.M
	b = m.StepsLeft
	if cy == ab {
		U = ab
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ey = *(*int64)(unsafe.Add(a, uint32(cz-16)))
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(ey)
	ac = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bT = *(*int64)(unsafe.Add(a, uint32(ac+48)))
	if bT&-4294967296 != -498216206336 {
		goto k
	}
	ad = ac + 16
	ae = base.I32_wrap_i64(bT)
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	af = *(*int32)(unsafe.Add(a, uint32(cA)))
	if af != 25515568 {
		goto K
	}
	H = ad
o:
	b3 = *(*int64)(unsafe.Add(a, uint32(H+40)))
	if b3&-4294967296 != -498216206336 {
		goto l
	}
	aG = base.I32_wrap_i64(b3)
	bH = *(*int32)(unsafe.Add(a, uint32(aG)))
	ek = *(*int32)(unsafe.Add(a, uint32(bH)))
	aH = *(*int32)(unsafe.Add(a, uint32(ek)))
	if base.B2i32(aH == 25515568)|base.B2i32(aH == 25515592) != 0 {
		goto p
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if el&48 == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if bJ == 0 {
		goto l
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bJ)+28))
	if ep != 0 {
		goto p
	}
l:
	bK = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 676, bK, 1)
	a = m.M
	b = m.StepsLeft
	U = bK
n:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	er = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eq))) = er
	es = *(*int32)(unsafe.Add(a, uint32(c)+100))
	et = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bL = U
	bM = es
	bN = et
J:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	I = bL
	goto i
E:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(x+17))))
	if b7&1 != 0 {
		J = V
		goto g
	}
	goto h
F:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if b8&48 == 0 {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aP == 0 {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	if cc == 0 {
		goto h
	}
	J = V
	goto g
M:
	aO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+136))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, aO, x)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto h
	}
	ex = *(*int64)(unsafe.Add(a, uint32(c)+88))
	J = ex
	goto g
k:
	bG = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 675, bG, 1)
	a = m.M
	b = m.StepsLeft
	U = bG
	goto n
K:
	if af == 25515592 {
		H = ad
		goto o
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+4)))
	if ee&48 == 0 {
		goto N
	}
	bF = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if bF == 0 {
		goto k
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	if ej != 0 {
		H = ad
		goto o
	}
	goto k
G:
	if l3 != 0 {
		goto O
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	cQ = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	P = Fn6851(m, l0, 25380976, 8637760, c+16)
	a = m.M
	b = m.StepsLeft
	if P == al {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(P+16))) = -541165879296
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if a5&512 != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l0 + 12
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cU
S:
	Q = 0
	c1 = 8637760
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[34])))
	a9 = c3 + 448
	c4 = m.G0
	f = c4 - 32
	m.G0 = f
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c5
	ba = *(*int32)(unsafe.Add(a, _consts[39]))
	if ba == Q {
		goto T
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	db = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	dc = Fn5881(m, l0, 25515592, da, ba, db, 0)
	a = m.M
	b = m.StepsLeft
	an = dc
U:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = an
	if an != 0 {
		goto z
	}
	R = 0
A:
	dd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	de = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = R
	if R == 0 {
		G = Q
		goto m
	}
	be = 0
	df = 8637760
	dg = m.G0
	g = dg - 32
	m.G0 = g
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dh
	bf = *(*int32)(unsafe.Add(a, _consts[39]))
	if bf == be {
		goto V
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dn = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	do = Fn5881(m, l0, 25515592, dm, bf, dn, 0)
	a = m.M
	b = m.StepsLeft
	ao = do
W:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ao
	if ao != 0 {
		goto B
	}
	n = 0
C:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	m.G0 = g + 32
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n
	if n == 0 {
		G = Q
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(c)+108)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ez | -498216206336
	z = 4
	A = c + 16
	aI = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(o+48))) = aI
	if uint64(aI) < 18446743571198377984 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aI)&-1048576)))
	if h == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if bj != o {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(z) < uint32(s) {
		goto X
	}
	ds = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bl = ds + s
	if uint32(bl) < uint32(z) {
		goto q
	}
	ap = 5
	aq = bl
Y:
	if uint32(z) < uint32(s) {
		goto Z
	}
	ar = s
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = ar
	if uint32(ap) < uint32(aq) {
		goto ab
	}
	bm = ap
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = bm - ar
ad:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(n) | -498216206336
	B = 5
	aJ = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(o+56))) = aJ
	if uint64(aJ) < 18446743571198377984 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aJ)&-1048576)))
	if i == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if bn != o {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(B) < uint32(t) {
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bp = dz + t
	if uint32(bp) < uint32(B) {
		goto r
	}
	as = 6
	at = bp
af:
	if uint32(B) < uint32(t) {
		goto ag
	}
	au = t
ah:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = au
	if uint32(as) < uint32(at) {
		goto ai
	}
	bq = as
aj:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = bq - au
ak:
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+108)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eA | -498216206336
	C = 4
	aK = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(n+48))) = aK
	if uint64(aK) < 18446743571198377984 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aK)&-1048576)))
	if j == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if br != n {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(C) < uint32(u) {
		goto al
	}
	dG = *(*int32)(unsafe.Add(a, uint32(j)+196))
	bt = dG + u
	if uint32(bt) < uint32(C) {
		goto s
	}
	av = 5
	aw = bt
am:
	if uint32(C) < uint32(u) {
		goto an
	}
	ax = u
ao:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ax
	if uint32(av) < uint32(aw) {
		goto ap
	}
	bu = av
aq:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = bu - ax
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(o) | -498216206336
	D = 5
	aL = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(n+56))) = aL
	if uint64(aL) < 18446743571198377984 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aL)&-1048576)))
	if k == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if bv != n {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if uint32(D) < uint32(v) {
		goto as
	}
	dN = *(*int32)(unsafe.Add(a, uint32(k)+196))
	bx = dN + v
	if uint32(bx) < uint32(D) {
		goto t
	}
	ay = 6
	az = bx
at:
	if uint32(D) < uint32(v) {
		goto au
	}
	aA = v
av:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = aA
	if uint32(ay) < uint32(az) {
		goto aw
	}
	by = ay
ax:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = by - aA
ay:
	S = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eB | -498216206336
	E = 2
	bz = S + 32
	b2 = *(*int64)(unsafe.Add(a, uint32(bz)))
	if uint64(b2) < 18446743571198377984 {
		goto f
	}
	F = base.I32_wrap_i64(b2)
	T = F & -1048576
	dT = *(*int32)(unsafe.Add(a, uint32(T)))
	if dT != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(T)+32))
	dU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB)+8))))
	if dU == 0 {
		goto f
	}
	dV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(F)>>6)&16380-192)))))
	if int32(uint32(dV)>>(uint(int32(uint32(F)>>3))%32))&1 != 0 {
		goto f
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if dW == 1 {
		goto az
	}
aA:
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(F&-4096)+4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, d1, F, d3)
	a = m.M
	b = m.StepsLeft
f:
	aM = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = aM
	if uint64(aM) < 18446743571198377984 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aM)&-1048576)))
	if l == 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if bA != S {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(E) < uint32(w) {
		goto aB
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+196))
	bC = d5 + w
	if uint32(bC) < uint32(E) {
		goto u
	}
	aC = 3
	aD = bC
aC:
	if uint32(E) < uint32(w) {
		goto aD
	}
	aE = w
aE:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = aE
	if uint32(aC) < uint32(aD) {
		goto aF
	}
	bD = aC
aG:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = bD - aE
aH:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	G = eb
m:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	aF = G
aI:
	if aF == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF
	I = 1
	goto i
x:
	aU = 0
	m.StepsLeft = b - 1
	p = Fn3237(m, l0, 1, 0, e+20)
	a = m.M
	b = m.StepsLeft
	if p == aU {
		y = aU
		goto y
	}
	bO = base.I64_extend_i32_u(int32(131080))
	*(*int64)(unsafe.Add(a, uint32(p+16))) = bO | -541165879296
	if base.B2i32(bO&96 == 0) == 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(1016))
	m.StepsLeft = b - 1
	Fn1206(m, p, 1, e+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(p+32))) = 0
aL:
	aV = *(*int32)(unsafe.Add(a, uint32(cl+448)))
	if aV != 0 {
		goto aM
	}
aN:
	y = p
	goto y
H:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+72))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+56)))
	aT = *(*int32)(unsafe.Add(a, uint32(cq+908)))
	if aT == 0 {
		m.StepsLeft = b - 1
		cr = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		aa = cr
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aT
	goto x
aK:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(p+32))) = bP
	bQ = int64(*(*uint32)(unsafe.Add(a, _consts[39])))
	if bQ == bP {
		goto aO
	}
	bR = bQ | -498216206336
aP:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bR
	m.StepsLeft = b - 1
	Fn1206(m, p, 1, e+24)
	a = m.M
	b = m.StepsLeft
	goto aL
aO:
	bR = -532575944704
	goto aP
aM:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(aV) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, p, 3, e+24)
	a = m.M
	b = m.StepsLeft
	goto aN
O:
	L = 0
	cB = m.G0
	d = cB - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	cC = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(cC)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b - 1
	N = Fn6851(m, l0, 25380976, 8637760, d+16)
	a = m.M
	b = m.StepsLeft
	if N == L {
		goto aQ
	}
	a0 = N + 16
	*(*int64)(unsafe.Add(a, uint32(a0))) = -541165879296
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if a1&512 != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cG
	ah = a0
aT:
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = base.I64_extend_i32_u(L|cM) | -541165879288
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = cO
	aj = cN
	ak = cP
D:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	m.G0 = d + 32
	aF = ak
	goto aI
aQ:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	ai = cD
	aj = l0 + 12
	ak = L
	goto D
v:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	ag = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cH
	m.StepsLeft = b - 1
	cI = Fn1962(m, l0, d+24)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	a3 = 0
	if cI != 0 {
		goto aU
	}
	O = a3
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a4
	if O == 0 {
		ai = a4
		aj = ag
		ak = a3
		goto D
	}
	ah = O + 16
	goto aT
aR:
	if a1&1024 == 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+832)))
	if cE&1 != 0 {
		goto v
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+961)))
	if cF != 0 {
		goto v
	}
	goto aS
aU:
	O = cJ
	goto aV
P:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l0 + 12
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cR
	G = al
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	a7 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a7
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cV
	m.StepsLeft = b - 1
	cW = Fn1962(m, l0, c+24)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	a8 = 0
	if cW != 0 {
		goto aW
	}
	am = a8
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = a7
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c0
	if am == 0 {
		G = a8
		goto m
	}
	goto S
Q:
	if a5&1024 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+832)))
	if cS&1 != 0 {
		goto w
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+961)))
	if cT != 0 {
		goto w
	}
	goto R
aW:
	am = cX
	goto aX
z:
	bc = 0
	m.StepsLeft = b - 1
	q = Fn3237(m, l0, 1, 0, f+20)
	a = m.M
	b = m.StepsLeft
	if q == bc {
		R = bc
		goto A
	}
	bU = base.I64_extend_i32_u(int32(65544))
	*(*int64)(unsafe.Add(a, uint32(q+16))) = bU | -541165879296
	if base.B2i32(bU&96 == 0) == 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(1014))
	m.StepsLeft = b - 1
	Fn1206(m, q, 1, f+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(q+32))) = 0
aZ:
	bd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if bd != 0 {
		goto a0
	}
a1:
	R = q
	goto A
T:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+56)))
	bb = *(*int32)(unsafe.Add(a, uint32(c8+908)))
	if bb == 0 {
		m.StepsLeft = b - 1
		c9 = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		an = c9
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bb
	goto z
aY:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(q+32))) = bV
	bW = int64(*(*uint32)(unsafe.Add(a, _consts[39])))
	if bW == bV {
		goto a2
	}
	bX = bW | -498216206336
a3:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bX
	m.StepsLeft = b - 1
	Fn1206(m, q, 1, f+24)
	a = m.M
	b = m.StepsLeft
	goto aZ
a2:
	bX = -532575944704
	goto a3
a0:
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(bd) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, q, 3, f+24)
	a = m.M
	b = m.StepsLeft
	goto a1
B:
	bh = 0
	m.StepsLeft = b - 1
	r = Fn3237(m, l0, 1, 0, g+20)
	a = m.M
	b = m.StepsLeft
	if r == bh {
		n = bh
		goto C
	}
	bY = base.I64_extend_i32_u(int32(65544))
	*(*int64)(unsafe.Add(a, uint32(r+16))) = bY | -541165879296
	if base.B2i32(bY&96 == 0) == 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(1013))
	m.StepsLeft = b - 1
	Fn1206(m, r, 1, g+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(r+32))) = 0
a5:
	bi = *(*int32)(unsafe.Add(a, uint32(a9)))
	if bi != 0 {
		goto a6
	}
a7:
	n = r
	goto C
V:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+56)))
	bg = *(*int32)(unsafe.Add(a, uint32(dk+908)))
	if bg == 0 {
		m.StepsLeft = b - 1
		dl = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		ao = dl
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bg
	goto B
a4:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(r+32))) = bZ
	b0 = int64(*(*uint32)(unsafe.Add(a, _consts[39])))
	if b0 == bZ {
		goto a8
	}
	b1 = b0 | -498216206336
a9:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b1
	m.StepsLeft = b - 1
	Fn1206(m, r, 1, g+24)
	a = m.M
	b = m.StepsLeft
	goto a5
a8:
	b1 = -532575944704
	goto a9
a6:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(bi) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, r, 3, g+24)
	a = m.M
	b = m.StepsLeft
	goto a7
ba:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto ad
q:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if dt != 1 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if du != 0 {
		goto a
	}
	if bj != 0 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = o
	dw = *(*int32)(unsafe.Add(a, uint32(h)+172))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(dw) < uint32(dx) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto a
X:
	bk = 5
	if uint32(bk) < uint32(s) {
		goto q
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)+196))
	ap = bk
	aq = dr + s
	goto Y
Z:
	ar = z
	goto aa
ab:
	bm = aq
	goto ac
bb:
	m.StepsLeft = b - 1
	dv = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		goto ba
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto ak
r:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if dA != 1 {
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if dB != 0 {
		goto b
	}
	if bn != 0 {
		goto be
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = o
	dD = *(*int32)(unsafe.Add(a, uint32(i)+172))
	dE = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(dD) < uint32(dE) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto b
ae:
	bo = 6
	if uint32(bo) < uint32(t) {
		goto r
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+196))
	as = bo
	at = dy + t
	goto af
ag:
	au = B
	goto ah
ai:
	bq = at
	goto aj
be:
	m.StepsLeft = b - 1
	dC = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		goto bd
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ar
s:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if dH != 1 {
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if dI != 0 {
		goto c
	}
	if br != 0 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = n
	dK = *(*int32)(unsafe.Add(a, uint32(j)+172))
	dL = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(dK) < uint32(dL) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto c
al:
	bs = 5
	if uint32(bs) < uint32(u) {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)+196))
	av = bs
	aw = dF + u
	goto am
an:
	ax = C
	goto ao
ap:
	bu = aw
	goto aq
bh:
	m.StepsLeft = b - 1
	dJ = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto bg
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto ay
t:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if dO != 1 {
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if dP != 0 {
		goto d
	}
	if bv != 0 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = n
	dR = *(*int32)(unsafe.Add(a, uint32(k)+172))
	dS = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(dR) < uint32(dS) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
	goto d
as:
	bw = 6
	if uint32(bw) < uint32(v) {
		goto t
	}
	dM = *(*int32)(unsafe.Add(a, uint32(k)+196))
	ay = bw
	az = dM + v
	goto at
au:
	aA = D
	goto av
aw:
	by = az
	goto ax
bk:
	m.StepsLeft = b - 1
	dQ = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if dQ == 0 {
		goto bj
	}
	goto bl
az:
	dX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+68))
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+172)))
	if dY != d0 {
		goto f
	}
	goto aA
bm:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto aH
u:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if d6 != 1 {
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S&-1048576)))
	if d7 != 0 {
		goto e
	}
	if bA != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = S
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	ea = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(d9) < uint32(ea) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
	goto e
aB:
	bB = 3
	if uint32(bB) < uint32(w) {
		goto u
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+196))
	aC = bB
	aD = d4 + w
	goto aC
aD:
	aE = E
	goto aE
aF:
	bD = aD
	goto aG
bn:
	m.StepsLeft = b - 1
	d8 = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if d8 == 0 {
		goto bm
	}
	goto bo
aJ:
	I = 0
	goto i
N:
	bE = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(bE)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+132))
	m.StepsLeft = b - 1
	eh = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, bE, ae)
	a = m.M
	b = m.StepsLeft
	if eh == 0 {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+108))
	H = ei + 16
	goto o
p:
	eC = *(*int64)(unsafe.Add(a, uint32(ac+48)))
	*(*uint32)(unsafe.Add(a, uint32(l2)+4)) = uint32(eC)
	eD = *(*int64)(unsafe.Add(a, uint32(H+40)))
	*(*uint32)(unsafe.Add(a, uint32(l2)+8)) = uint32(eD)
	U = 1
	goto n
L:
	bI = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	em = *(*int32)(unsafe.Add(a, uint32(bI)))
	en = *(*int32)(unsafe.Add(a, uint32(em)+132))
	m.StepsLeft = b - 1
	eo = m.T0[en].(func(*base.Module, int32, int32) int32)(m, bI, aG)
	a = m.M
	b = m.StepsLeft
	if eo != 0 {
		goto p
	}
	goto l
	goto l
}
func Fn2566(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ct, c, cu, E, aG, V, d, g, o, cv, w, aH, aI, F, aJ, W int32
	var aK, X, aL, aM, aN, aO, cw, aP, aQ, aR, aS, aT, Y, Z, aa, aU int32
	var aV, cx, aW, aX, aY, aZ, a0, a1, cy, cz, cA, cB, p, cC, x, G int32
	var a2, ab, a3, ac, a4, a5, a6, a7, cD, a8, a9, ba, bb, bc, ad, ae int32
	var af, bd, be, cE, bf, bg, bh, bi, bj, bk, y, bl, H, bm, cF, bn int32
	var bo, cG, cH, cI, bp, bq, cJ, cK, I, cL, cM, cN, br, ag, cO, f int32
	var ah, cP, bs, bt, bu, bv, bw, bx, k, cQ, J, z, ai, cR, A, K int32
	var cS, L, cT, cU, e, B, q, by, cV, aj, bz, cW, cX, bA, N, cY int32
	var cZ, c0, bB, r, O, c1, ak, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var bC, al, bD, db, P, h, bE, dc, dd, bF, bG, am, bH, de, bI, Q int32
	var an, bJ, ao, ap, bK, bL, bM, aq, bN, bO, ar, bP, as, at, au, df int32
	var bQ, bR, av, dg, bS, bT, dh, bU, di, bV, bW, dj, aw, dk, dl, ax int32
	var C, i, dm, dn, do, dp, bX, bY, dq, bZ, b0, ay, az, b1, R, aA int32
	var b2, b3, s, aB, b4, l, b5, b6, j, dr, ds, dt, du, b7, b8, dv int32
	var b9, ca, aC, dw, S, cb, n, t, dx, cc, dy, cd, aD, dz, ce, dA int32
	var dB, cf, dC, dD, cg, T, u, dE, D, dF, ch, v, ci, dG, dH, cj int32
	var ck, dI, aE, cl, cm, dJ, dK, U, dL, cn, co, dM, aF, dN, dO, dP int32
	var dQ, cp, dR, cq, cr int32
	var cs, dS int64
	_, _, _, _, _, _, _, _ = cM, dm, dn, do, dr, ds, dt, dP
	ct = m.G0
	c = ct - 32
	m.G0 = c
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if cu == 1 {
		goto u
	}
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bx)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if k != 0 {
		goto v
	}
	J = 0
w:
	z = k + J<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	ai = z + J<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	if k == 0 {
		L = z
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1 < uint32(cR) {
		L = z
		goto j
	}
	A = J<<2 + k + 8
	K = k + 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) <= uint32(A) {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cS) < 2 {
		A = A + 8
		K = K + 4
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	L = A
j:
	cT = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if L != ai {
		goto z
	}
A:
	D = c + 8
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(D)+20)))
	if dF != 1 {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dS = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = dS + 256
	v = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	cj = 32 - dH
	ck = int32(1) << (uint(cj) % 32)
	dI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if dI != 0 {
		goto B
	}
	aE = 0
C:
	if uint32(ci+dG) < uint32(int32(uint32(aE*3)>>2)) {
		goto g
	}
	cl = 2
	if uint32(ci) < uint32(int32(uint32(aE)>>(uint(cl)%32))) {
		goto D
	}
	cm = ck
E:
	m.StepsLeft = b - 1
	dJ = Fn2567(m, v, cm)
	a = m.M
	b = m.StepsLeft
	if dJ != 2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2534(m, v)
	a = m.M
	b = m.StepsLeft
g:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+21)))
	if dK != 1 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(U)+20))
	cn = dL << 2
	if 12 <= uint32(cn) {
		goto F
	}
	aF = 4
G:
	dN = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if dN == 0 {
		goto h
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if int32(uint32(aF)>>(uint(32-dO)%32)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	dP = Fn2567(m, U, aF)
	a = m.M
	b = m.StepsLeft
h:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cp = dQ
H:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	cq = 1
	cr = dR ^ cq | base.B2i32(cp != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(cr)
	m.G0 = c + 32
	m.StepsLeft = b
	return (cr ^ -1) & cq
u:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aG == 0 {
		goto I
	}
	V = l0 + 32
	d = E
	g = E
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cv == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = -2
	aI = o * -480352335
	if uint32(aI) <= 1 {
		goto K
	}
	F = aI & aH
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	W = int32(uint32(F) >> (uint(aJ) % 32))
	aK = w + W<<2
	X = *(*int32)(unsafe.Add(a, uint32(aK)))
	if X == 0 {
		goto f
	}
	aL = 32 - aJ
	if w != 0 {
		goto M
	}
	aM = 0
N:
	aN = w + aM<<2
	if F == X&-2 {
		goto O
	}
P:
	aP = -1
	aQ = int32(int64(aP<<(uint(aL)%32)) ^ int64(aP))
	aR = aQ & (W + 1)
	aS = w + aR<<2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		goto f
	}
	Y = aR
	Z = aT
	aa = 2
	aU = aS
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == Z&-2 {
		goto R
	}
S:
	aW = (Y + aa) & aQ
	aX = w + aW<<2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		Y = aW
		Z = aY
		aa = aa + 1
		aU = aX
		goto Q
	}
f:
	cy = 0
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if cz&1 == cy {
		f = d
		goto a
	}
	cA = 0
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	p = cB & -8
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cC == cA {
		f = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if p != 0 {
		goto T
	}
	G = -2
U:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ab = int32(uint32(G) >> (uint(a2) % 32))
	a3 = x + ab<<2
	ac = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ac == 0 {
		f = d
		goto a
	}
	a4 = 32 - a2
	if x != 0 {
		goto V
	}
	a5 = 0
W:
	a6 = x + a5<<2
	if G == ac&-2 {
		goto X
	}
Y:
	a8 = -1
	a9 = int32(int64(a8<<(uint(a4)%32)) ^ int64(a8))
	ba = a9 & (ab + 1)
	bb = x + ba<<2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == 0 {
		f = d
		goto a
	}
	ad = ba
	ae = bc
	af = 2
	bd = bb
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == ae&-2 {
		goto aa
	}
ab:
	bf = (ad + af) & a9
	bg = x + bf<<2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh != 0 {
		ad = bf
		ae = bh
		af = af + 1
		bd = bg
		goto Z
	}
	f = d
a:
	ah = g + 4
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ah != cP+bs<<2 {
		d = f
		g = ah
		goto J
	}
	bt = bs
	bu = f
	bv = ah
ac:
	bw = bt - (bv-bu)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bw
	cp = bw
	goto H
I:
	bt = 0
	bu = E
	bv = E + aG<<2
	goto ac
k:
	bm = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bm != 0 {
		goto ad
	}
	bn = 0
ae:
	bo = y & -1048576
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	if cG != 4 {
		goto af
	}
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if cI&1 != 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(H) | base.I64_extend_i32_u(bl)<<32
	m.StepsLeft = b - 1
	Fn2560(m, V, c+8)
	a = m.M
	b = m.StepsLeft
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cK != 0 {
		goto ah
	}
	I = 0
ai:
	if uint32(I) < 5 {
		f = d
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(I)>>2)) < uint32(cL) {
		f = d
		goto a
	}
	m.StepsLeft = b - 1
	cM = Fn2567(m, V, int32(uint32(I)>>1))
	a = m.M
	b = m.StepsLeft
	f = d
	goto a
K:
	F = aH
	goto L
M:
	aM = int32(1) << (uint(aL) % 32)
	goto N
l:
	if 1 < uint32(aZ) {
		y = o
		bl = a0
		H = a1
		goto k
	}
	goto f
O:
	aO = aN + W<<3
	cw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cw == o {
		aZ = X
		a0 = aK
		a1 = aO
		goto l
	}
	goto P
R:
	aV = aN + Y<<3
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cx == o {
		aZ = Z
		a0 = aU
		a1 = aV
		goto l
	}
	goto S
T:
	G = p * -480352335
	goto U
V:
	a5 = int32(1) << (uint(a4) % 32)
	goto W
m:
	if uint32(bi) < 2 {
		f = d
		goto a
	}
	y = p
	bl = bj
	H = bk
	goto k
X:
	a7 = a6 + ab<<3
	cD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cD == p {
		bi = ac
		bj = a3
		bk = a7
		goto m
	}
	goto Y
aa:
	be = a6 + ad<<3
	cE = *(*int32)(unsafe.Add(a, uint32(be)))
	if cE == p {
		bi = ae
		bj = bd
		bk = be
		goto m
	}
	goto ab
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(bm&-1048576)))
	bn = base.B2i32(cF != 0)
	goto ae
i:
	if ag|bn != 1 {
		f = d
		goto a
	}
	if d != g {
		goto aj
	}
ak:
	f = d + 4
	goto a
af:
	if y != 0 {
		cH = *(*int32)(unsafe.Add(a, uint32(bo)))
		ag = base.B2i32(cH != 0)
		goto i
	}
	ag = 0
	goto i
n:
	m.StepsLeft = b - 1
	Fn2565(m, V, H, g, g)
	a = m.M
	b = m.StepsLeft
	ag = br
	goto i
al:
	cN = *(*int32)(unsafe.Add(a, uint32(bp&-1048576)))
	br = base.B2i32(cN != 0)
	goto n
ag:
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	bq = bp & -8
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto al
	}
	br = 0
	goto n
ah:
	I = int32(1) << (uint(32-cJ) % 32)
	goto ai
aj:
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	goto ak
v:
	J = bx << (uint(32-cQ) % 32)
	goto w
z:
	cU = m.G1
	e = l0 - -64
	B = L
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if by != 0 {
		goto an
	}
	aj = 0
ao:
	bz = q & -1048576
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+8)))
	if cW != 4 {
		goto ap
	}
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if cX&1 != 0 {
		goto aq
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2560(m, cY, c+8)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(cZ)
c:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = dD + 4
	u = dC + 8
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cg) <= uint32(u) {
		goto as
	}
	dE = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(dE) < 2 {
		T = T + 4
		u = u + 8
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	if u != cg {
		B = u
		goto am
	}
	goto A
an:
	cV = *(*int32)(unsafe.Add(a, uint32(by&-1048576)))
	aj = base.B2i32(cV != 0)
	goto ao
o:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if dj != 1 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(dk)>>1)) <= uint32(aw) {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if dl == aw {
		goto at
	}
	ce = aw
au:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(dA+ce<<2))) = bW
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dB + 1
	goto c
q:
	if bV|aj != 1 {
		goto c
	}
	bW = q
	goto o
av:
	di = *(*int32)(unsafe.Add(a, uint32(bz)))
	bV = base.B2i32(di != 0)
	goto q
ap:
	if q != 0 {
		goto av
	}
	bV = 0
	goto q
r:
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	if r == 0 {
		goto d
	}
	O = r & -1048576
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c1 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(O)+32))
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	if c2 == 0 {
		goto d
	}
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(c3)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto d
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if c4 == 1 {
		goto aw
	}
ax:
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	da = *(*int32)(unsafe.Add(a, uint32(c9<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, c8, r, da)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = N
	bC = 8
	al = c + bC
	bD = c + 4
	db = m.G0
	P = db - 16
	m.G0 = P
	h = *(*int32)(unsafe.Add(a, uint32(al)+16))
	cs = *(*int64)(unsafe.Add(a, uint32(al)))
	bE = base.I32_wrap_i64(cs)
	dc = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int64)(unsafe.Add(a, uint32(bE))) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cs
	dd = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.StepsLeft = b - 1
	Fn2560(m, h, P+bC)
	a = m.M
	b = m.StepsLeft
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bG = 32 - bF
	am = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = -2
	de = *(*int32)(unsafe.Add(a, uint32(bD)))
	bI = de * -480352335
	if uint32(bI) <= 1 {
		goto ay
	}
	Q = bI & bH
az:
	an = int32(uint32(Q) >> (uint(bF) % 32))
	bJ = 2
	ao = am + an<<(uint(bJ)%32)
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(ap) < uint32(bJ) {
		goto aA
	}
	bL = -1
	bM = an
	aq = 1
	bN = ao
	bO = ap
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO | ar
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	as = (bM + aq) & int32(int64(bL<<(uint(bG)%32))^int64(bL))
	at = bP + as<<2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(ar) < uint32(au) {
		bM = as
		aq = aq + ar
		bN = at
		bO = au
		goto aB
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bQ = at
	bR = au
	av = bP + int32(1)<<(uint(32-df)%32)<<2 + as<<3
aC:
	if bR == 1 {
		goto aD
	}
	bT = Q
aE:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bT
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	dh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dh + bU
	*(*uint8)(unsafe.Add(a, uint32(al)+20)) = uint8(bU)
	m.G0 = P + 16
	if bB|aj != 0 {
		bW = N
		goto o
	}
	goto c
aF:
	c0 = *(*int32)(unsafe.Add(a, uint32(bA&-1048576)))
	bB = base.B2i32(c0 != 0)
	goto r
aq:
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	N = bA & -8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	if N != 0 {
		goto aF
	}
	bB = 0
	goto r
aw:
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+68))
	c7 = *(*int32)(unsafe.Add(a, uint32(cU+172)))
	if c6 != c7 {
		goto d
	}
	goto ax
ay:
	Q = bH
	goto az
aA:
	if am != 0 {
		goto aG
	}
	bK = 0
aH:
	bQ = ao
	bR = ap
	av = am + bK<<2 + an<<3
	goto aC
aG:
	bK = int32(1) << (uint(bG) % 32)
	goto aH
aD:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = dg - bS
	bT = Q | bS
	goto aE
p:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cf
	goto c
at:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ax == 4 {
		goto aI
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R != 0 {
		goto aJ
	}
	s = 1
aK:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b4 = s << 2
	m.StepsLeft = b - 1
	l = Fn1064(m, ax, b4)
	a = m.M
	b = m.StepsLeft
	b5 = base.B2i32(uint32(s) <= uint32(aB))
	b6 = 0
	if b5|base.B2i32(l == b6) == b6 {
		goto aL
	}
	if l != 0 {
		n = l
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	S = Fn3834(m, dw, 2, b4, ax)
	a = m.M
	b = m.StepsLeft
	cb = 0
	if b5|base.B2i32(S == cb) == cb {
		goto aM
	}
	if S != 0 {
		n = S
		goto b
	}
s:
	aD = 0
t:
	if aD == 0 {
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ce = dz
	goto au
e:
	dx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cc = dx << 2
	if cc != 0 {
		goto aN
	}
aO:
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	aD = cd
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	aD = 1
	goto t
aI:
	m.StepsLeft = b - 1
	C = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if C != 0 {
		goto aP
	}
	az = 0
	m.StepsLeft = b - 1
	b1 = Fn3834(m, i, az, 4, az)
	a = m.M
	b = m.StepsLeft
	if b1 == az {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1132(m, e, 4)
	a = m.M
	b = m.StepsLeft
	t = b1
	goto e
aP:
	dm = 48
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	do = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(int32(4))))
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(dp) < uint32(bX) {
		t = C
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	dq = *(*int32)(unsafe.Add(a, uint32(bY)+968))
	if dq != 0 {
		t = C
		goto e
	}
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if b0 == -1 {
		goto aQ
	}
	ay = b0
aR:
	if uint32(bZ) < uint32(ay) {
		t = C
		goto e
	}
	m.StepsLeft = b - 1
	Fn3485(m, bY+832, i, 5, bZ, ay)
	a = m.M
	b = m.StepsLeft
	t = C
	goto e
aQ:
	ay = bX
	goto aR
aJ:
	if 268435455 < uint32(R) {
		goto s
	}
	aA = 1
	b2 = 3
	b3 = R << (uint(b2) % 32)
	s = R<<(uint(aA)%32) | base.B2i32(uint32(b2) < uint32(aA<<(uint(0-base.I32_clz(b3-aA))%32)-b3))
	goto aK
aL:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	dr = 48
	ds = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	dt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32((s-aB)<<2)))
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(du) < uint32(b7) {
		n = l
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	dv = *(*int32)(unsafe.Add(a, uint32(b8)+968))
	if dv != 0 {
		n = l
		goto b
	}
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ca == -1 {
		goto aS
	}
	aC = ca
aT:
	if uint32(b9) < uint32(aC) {
		n = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, b8+832, j, 5, b9, aC)
	a = m.M
	b = m.StepsLeft
	n = l
	goto b
aS:
	aC = b7
	goto aT
aM:
	m.StepsLeft = b - 1
	Fn1132(m, e, (s-aB)<<2)
	a = m.M
	b = m.StepsLeft
	n = S
	goto b
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, t, dy, cc)
	goto aO
B:
	aE = ck
	goto C
D:
	cm = cl << (uint(cj) % 32)
	goto E
F:
	co = 1
	dM = base.I32_div_u_s(cn|2, int32(3))
	aF = co << (uint(0-base.I32_clz(dM-co)) % 32)
	goto G
}
func Fn2574(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ct, c, cu, E, aG, V, d, g, o, cv, w, aH, aI, F, aJ, W int32
	var aK, X, aL, aM, aN, aO, cw, aP, aQ, aR, aS, aT, Y, Z, aa, aU int32
	var aV, cx, aW, aX, aY, aZ, a0, a1, cy, cz, cA, cB, p, cC, x, G int32
	var a2, ab, a3, ac, a4, a5, a6, a7, cD, a8, a9, ba, bb, bc, ad, ae int32
	var af, bd, be, cE, bf, bg, bh, bi, bj, bk, y, bl, H, bm, cF, bn int32
	var bo, cG, cH, cI, bp, bq, cJ, cK, I, cL, cM, cN, br, ag, cO, f int32
	var ah, cP, bs, bt, bu, bv, bw, bx, k, cQ, J, z, ai, cR, A, K int32
	var cS, L, cT, cU, e, B, q, by, cV, aj, bz, cW, cX, bA, N, cY int32
	var cZ, c0, bB, r, O, c1, ak, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var bC, al, bD, db, P, h, bE, dc, dd, bF, bG, am, bH, de, bI, Q int32
	var an, bJ, ao, ap, bK, bL, bM, aq, bN, bO, ar, bP, as, at, au, df int32
	var bQ, bR, av, dg, bS, bT, dh, bU, di, bV, bW, dj, aw, dk, dl, ax int32
	var C, i, dm, dn, do, dp, bX, bY, dq, bZ, b0, ay, az, b1, R, aA int32
	var b2, b3, s, aB, b4, l, b5, b6, j, dr, ds, dt, du, b7, b8, dv int32
	var b9, ca, aC, dw, S, cb, n, t, dx, cc, dy, cd, aD, dz, ce, dA int32
	var dB, cf, dC, dD, cg, T, u, dE, D, dF, ch, v, ci, dG, dH, cj int32
	var ck, dI, aE, cl, cm, dJ, dK, U, dL, cn, co, dM, aF, dN, dO, dP int32
	var dQ, cp, dR, cq, cr int32
	var cs, dS int64
	_, _, _, _, _, _, _, _ = cM, dm, dn, do, dr, ds, dt, dP
	ct = m.G0
	c = ct - 32
	m.G0 = c
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if cu == 1 {
		goto u
	}
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bx)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if k != 0 {
		goto v
	}
	J = 0
w:
	z = k + J<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	ai = z + J<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	if k == 0 {
		L = z
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1 < uint32(cR) {
		L = z
		goto j
	}
	A = J<<2 + k + 8
	K = k + 4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) <= uint32(A) {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cS) < 2 {
		A = A + 8
		K = K + 4
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	L = A
j:
	cT = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if L != ai {
		goto z
	}
A:
	D = c + 8
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(D)+20)))
	if dF != 1 {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dS = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	*(*int64)(unsafe.Add(a, uint32(ch)+8)) = dS + 256
	v = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dG = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	cj = 32 - dH
	ck = int32(1) << (uint(cj) % 32)
	dI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if dI != 0 {
		goto B
	}
	aE = 0
C:
	if uint32(ci+dG) < uint32(int32(uint32(aE*3)>>2)) {
		goto g
	}
	cl = 2
	if uint32(ci) < uint32(int32(uint32(aE)>>(uint(cl)%32))) {
		goto D
	}
	cm = ck
E:
	m.StepsLeft = b - 1
	dJ = Fn2497(m, v, cm, 0)
	a = m.M
	b = m.StepsLeft
	if dJ != 2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2534(m, v)
	a = m.M
	b = m.StepsLeft
g:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+21)))
	if dK != 1 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(U)+20))
	cn = dL << 2
	if 12 <= uint32(cn) {
		goto F
	}
	aF = 4
G:
	dN = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if dN == 0 {
		goto h
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if int32(uint32(aF)>>(uint(32-dO)%32)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	dP = Fn2497(m, U, aF, 0)
	a = m.M
	b = m.StepsLeft
h:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cp = dQ
H:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	cq = 1
	cr = dR ^ cq | base.B2i32(cp != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(cr)
	m.G0 = c + 32
	m.StepsLeft = b
	return (cr ^ -1) & cq
u:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aG == 0 {
		goto I
	}
	V = l0 + 32
	d = E
	g = E
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cv == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = -2
	aI = o * -480352335
	if uint32(aI) <= 1 {
		goto K
	}
	F = aI & aH
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	W = int32(uint32(F) >> (uint(aJ) % 32))
	aK = w + W<<2
	X = *(*int32)(unsafe.Add(a, uint32(aK)))
	if X == 0 {
		goto f
	}
	aL = 32 - aJ
	if w != 0 {
		goto M
	}
	aM = 0
N:
	aN = w + aM<<2
	if F == X&-2 {
		goto O
	}
P:
	aP = -1
	aQ = int32(int64(aP<<(uint(aL)%32)) ^ int64(aP))
	aR = aQ & (W + 1)
	aS = w + aR<<2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		goto f
	}
	Y = aR
	Z = aT
	aa = 2
	aU = aS
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == Z&-2 {
		goto R
	}
S:
	aW = (Y + aa) & aQ
	aX = w + aW<<2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		Y = aW
		Z = aY
		aa = aa + 1
		aU = aX
		goto Q
	}
f:
	cy = 0
	cz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if cz&1 == cy {
		f = d
		goto a
	}
	cA = 0
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	p = cB & -8
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cC == cA {
		f = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if p != 0 {
		goto T
	}
	G = -2
U:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ab = int32(uint32(G) >> (uint(a2) % 32))
	a3 = x + ab<<2
	ac = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ac == 0 {
		f = d
		goto a
	}
	a4 = 32 - a2
	if x != 0 {
		goto V
	}
	a5 = 0
W:
	a6 = x + a5<<2
	if G == ac&-2 {
		goto X
	}
Y:
	a8 = -1
	a9 = int32(int64(a8<<(uint(a4)%32)) ^ int64(a8))
	ba = a9 & (ab + 1)
	bb = x + ba<<2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc == 0 {
		f = d
		goto a
	}
	ad = ba
	ae = bc
	af = 2
	bd = bb
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == ae&-2 {
		goto aa
	}
ab:
	bf = (ad + af) & a9
	bg = x + bf<<2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh != 0 {
		ad = bf
		ae = bh
		af = af + 1
		bd = bg
		goto Z
	}
	f = d
a:
	ah = g + 4
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ah != cP+bs<<2 {
		d = f
		g = ah
		goto J
	}
	bt = bs
	bu = f
	bv = ah
ac:
	bw = bt - (bv-bu)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bw
	cp = bw
	goto H
I:
	bt = 0
	bu = E
	bv = E + aG<<2
	goto ac
k:
	bm = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bm != 0 {
		goto ad
	}
	bn = 0
ae:
	bo = y & -1048576
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	if cG != 4 {
		goto af
	}
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if cI&1 != 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(H) | base.I64_extend_i32_u(bl)<<32
	m.StepsLeft = b - 1
	Fn2560(m, V, c+8)
	a = m.M
	b = m.StepsLeft
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cK != 0 {
		goto ah
	}
	I = 0
ai:
	if uint32(I) < 5 {
		f = d
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(I)>>2)) < uint32(cL) {
		f = d
		goto a
	}
	m.StepsLeft = b - 1
	cM = Fn2497(m, V, int32(uint32(I)>>1), 0)
	a = m.M
	b = m.StepsLeft
	f = d
	goto a
K:
	F = aH
	goto L
M:
	aM = int32(1) << (uint(aL) % 32)
	goto N
l:
	if 1 < uint32(aZ) {
		y = o
		bl = a0
		H = a1
		goto k
	}
	goto f
O:
	aO = aN + W<<3
	cw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cw == o {
		aZ = X
		a0 = aK
		a1 = aO
		goto l
	}
	goto P
R:
	aV = aN + Y<<3
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cx == o {
		aZ = Z
		a0 = aU
		a1 = aV
		goto l
	}
	goto S
T:
	G = p * -480352335
	goto U
V:
	a5 = int32(1) << (uint(a4) % 32)
	goto W
m:
	if uint32(bi) < 2 {
		f = d
		goto a
	}
	y = p
	bl = bj
	H = bk
	goto k
X:
	a7 = a6 + ab<<3
	cD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cD == p {
		bi = ac
		bj = a3
		bk = a7
		goto m
	}
	goto Y
aa:
	be = a6 + ad<<3
	cE = *(*int32)(unsafe.Add(a, uint32(be)))
	if cE == p {
		bi = ae
		bj = bd
		bk = be
		goto m
	}
	goto ab
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(bm&-1048576)))
	bn = base.B2i32(cF != 0)
	goto ae
i:
	if ag|bn != 1 {
		f = d
		goto a
	}
	if d != g {
		goto aj
	}
ak:
	f = d + 4
	goto a
af:
	if y != 0 {
		cH = *(*int32)(unsafe.Add(a, uint32(bo)))
		ag = base.B2i32(cH != 0)
		goto i
	}
	ag = 0
	goto i
n:
	m.StepsLeft = b - 1
	Fn2573(m, V, H, g, g)
	a = m.M
	b = m.StepsLeft
	ag = br
	goto i
al:
	cN = *(*int32)(unsafe.Add(a, uint32(bp&-1048576)))
	br = base.B2i32(cN != 0)
	goto n
ag:
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	bq = bp & -8
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto al
	}
	br = 0
	goto n
ah:
	I = int32(1) << (uint(32-cJ) % 32)
	goto ai
aj:
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	goto ak
v:
	J = bx << (uint(32-cQ) % 32)
	goto w
z:
	cU = m.G1
	e = l0 - -64
	B = L
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	by = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if by != 0 {
		goto an
	}
	aj = 0
ao:
	bz = q & -1048576
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+8)))
	if cW != 4 {
		goto ap
	}
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if cX&1 != 0 {
		goto aq
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2560(m, cY, c+8)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(cZ)
c:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = dD + 4
	u = dC + 8
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cg) <= uint32(u) {
		goto as
	}
	dE = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(dE) < 2 {
		T = T + 4
		u = u + 8
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	if u != cg {
		B = u
		goto am
	}
	goto A
an:
	cV = *(*int32)(unsafe.Add(a, uint32(by&-1048576)))
	aj = base.B2i32(cV != 0)
	goto ao
o:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if dj != 1 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(dk)>>1)) <= uint32(aw) {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if dl == aw {
		goto at
	}
	ce = aw
au:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(dA+ce<<2))) = bW
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dB + 1
	goto c
q:
	if bV|aj != 1 {
		goto c
	}
	bW = q
	goto o
av:
	di = *(*int32)(unsafe.Add(a, uint32(bz)))
	bV = base.B2i32(di != 0)
	goto q
ap:
	if q != 0 {
		goto av
	}
	bV = 0
	goto q
r:
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	if r == 0 {
		goto d
	}
	O = r & -1048576
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c1 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(O)+32))
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	if c2 == 0 {
		goto d
	}
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(c3)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto d
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if c4 == 1 {
		goto aw
	}
ax:
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	da = *(*int32)(unsafe.Add(a, uint32(c9<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, c8, r, da)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(B))) = N
	bC = 8
	al = c + bC
	bD = c + 4
	db = m.G0
	P = db - 16
	m.G0 = P
	h = *(*int32)(unsafe.Add(a, uint32(al)+16))
	cs = *(*int64)(unsafe.Add(a, uint32(al)))
	bE = base.I32_wrap_i64(cs)
	dc = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int64)(unsafe.Add(a, uint32(bE))) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cs
	dd = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.StepsLeft = b - 1
	Fn2560(m, h, P+bC)
	a = m.M
	b = m.StepsLeft
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bG = 32 - bF
	am = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = -2
	de = *(*int32)(unsafe.Add(a, uint32(bD)))
	bI = de * -480352335
	if uint32(bI) <= 1 {
		goto ay
	}
	Q = bI & bH
az:
	an = int32(uint32(Q) >> (uint(bF) % 32))
	bJ = 2
	ao = am + an<<(uint(bJ)%32)
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(ap) < uint32(bJ) {
		goto aA
	}
	bL = -1
	bM = an
	aq = 1
	bN = ao
	bO = ap
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO | ar
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	as = (bM + aq) & int32(int64(bL<<(uint(bG)%32))^int64(bL))
	at = bP + as<<2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(ar) < uint32(au) {
		bM = as
		aq = aq + ar
		bN = at
		bO = au
		goto aB
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bQ = at
	bR = au
	av = bP + int32(1)<<(uint(32-df)%32)<<2 + as<<3
aC:
	if bR == 1 {
		goto aD
	}
	bT = Q
aE:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bT
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	dh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dh + bU
	*(*uint8)(unsafe.Add(a, uint32(al)+20)) = uint8(bU)
	m.G0 = P + 16
	if bB|aj != 0 {
		bW = N
		goto o
	}
	goto c
aF:
	c0 = *(*int32)(unsafe.Add(a, uint32(bA&-1048576)))
	bB = base.B2i32(c0 != 0)
	goto r
aq:
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	N = bA & -8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	if N != 0 {
		goto aF
	}
	bB = 0
	goto r
aw:
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+68))
	c7 = *(*int32)(unsafe.Add(a, uint32(cU+172)))
	if c6 != c7 {
		goto d
	}
	goto ax
ay:
	Q = bH
	goto az
aA:
	if am != 0 {
		goto aG
	}
	bK = 0
aH:
	bQ = ao
	bR = ap
	av = am + bK<<2 + an<<3
	goto aC
aG:
	bK = int32(1) << (uint(bG) % 32)
	goto aH
aD:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = dg - bS
	bT = Q | bS
	goto aE
p:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cf
	goto c
at:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ax == 4 {
		goto aI
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R != 0 {
		goto aJ
	}
	s = 1
aK:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b4 = s << 2
	m.StepsLeft = b - 1
	l = Fn1064(m, ax, b4)
	a = m.M
	b = m.StepsLeft
	b5 = base.B2i32(uint32(s) <= uint32(aB))
	b6 = 0
	if b5|base.B2i32(l == b6) == b6 {
		goto aL
	}
	if l != 0 {
		n = l
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	S = Fn3834(m, dw, 2, b4, ax)
	a = m.M
	b = m.StepsLeft
	cb = 0
	if b5|base.B2i32(S == cb) == cb {
		goto aM
	}
	if S != 0 {
		n = S
		goto b
	}
s:
	aD = 0
t:
	if aD == 0 {
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ce = dz
	goto au
e:
	dx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cc = dx << 2
	if cc != 0 {
		goto aN
	}
aO:
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	aD = cd
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	aD = 1
	goto t
aI:
	m.StepsLeft = b - 1
	C = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if C != 0 {
		goto aP
	}
	az = 0
	m.StepsLeft = b - 1
	b1 = Fn3834(m, i, az, 4, az)
	a = m.M
	b = m.StepsLeft
	if b1 == az {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1132(m, e, 4)
	a = m.M
	b = m.StepsLeft
	t = b1
	goto e
aP:
	dm = 48
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	do = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(int32(4))))
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(dp) < uint32(bX) {
		t = C
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	dq = *(*int32)(unsafe.Add(a, uint32(bY)+968))
	if dq != 0 {
		t = C
		goto e
	}
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if b0 == -1 {
		goto aQ
	}
	ay = b0
aR:
	if uint32(bZ) < uint32(ay) {
		t = C
		goto e
	}
	m.StepsLeft = b - 1
	Fn3485(m, bY+832, i, 5, bZ, ay)
	a = m.M
	b = m.StepsLeft
	t = C
	goto e
aQ:
	ay = bX
	goto aR
aJ:
	if 268435455 < uint32(R) {
		goto s
	}
	aA = 1
	b2 = 3
	b3 = R << (uint(b2) % 32)
	s = R<<(uint(aA)%32) | base.B2i32(uint32(b2) < uint32(aA<<(uint(0-base.I32_clz(b3-aA))%32)-b3))
	goto aK
aL:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	dr = 48
	ds = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	dt = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32((s-aB)<<2)))
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(du) < uint32(b7) {
		n = l
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	dv = *(*int32)(unsafe.Add(a, uint32(b8)+968))
	if dv != 0 {
		n = l
		goto b
	}
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ca == -1 {
		goto aS
	}
	aC = ca
aT:
	if uint32(b9) < uint32(aC) {
		n = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, b8+832, j, 5, b9, aC)
	a = m.M
	b = m.StepsLeft
	n = l
	goto b
aS:
	aC = b7
	goto aT
aM:
	m.StepsLeft = b - 1
	Fn1132(m, e, (s-aB)<<2)
	a = m.M
	b = m.StepsLeft
	n = S
	goto b
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, t, dy, cc)
	goto aO
B:
	aE = ck
	goto C
D:
	cm = cl << (uint(cj) % 32)
	goto E
F:
	co = 1
	dM = base.I32_div_u_s(cn|2, int32(3))
	aF = co << (uint(0-base.I32_clz(dM-co)) % 32)
	goto G
}
func Fn2577(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bV, c, bW, w, ap, K, d, f, i, bX, p, aq, ar, x, as, L int32
	var at, N, au, av, aw, ax, bY, ay, az, aA, aB, aC, O, P, Q, aD int32
	var aE, bZ, aF, aG, aH, aI, aJ, aK, b0, b1, b2, b3, j, b4, q, y int32
	var aL, R, aM, S, aN, aO, aP, aQ, b5, aR, aS, aT, aU, aV, T, U int32
	var V, aW, aX, b6, aY, aZ, a0, a1, a2, a3, r, a4, z, a5, b7, a6 int32
	var a7, b8, b9, ca, a8, a9, cb, cc, A, cd, ce, cf, ba, W, cg, e int32
	var X, ch, bb, bc, bd, be, bf, bg, h, ci, B, s, Y, cj, t, C int32
	var ck, D, cl, cm, u, k, bh, cn, Z, bi, co, cp, bj, E, cq, cr int32
	var cs, bk, l, F, ct, aa, cu, cv, cw, cx, cy, cz, cA, cB, cC, bl int32
	var ab, bm, cD, G, g, bn, cE, cF, bo, bp, ac, bq, cG, br, H, ad int32
	var bs, ae, af, bt, bu, bv, ag, bw, bx, ah, by, ai, aj, ak, cH, bz int32
	var bA, al, cI, bB, bC, cJ, bD, cK, bE, bF, cL, am, cM, cN, cO, cP int32
	var bG, cQ, cR, bH, cS, cT, bI, I, n, cU, v, cV, bJ, o, bK, cW int32
	var cX, bL, bM, cY, an, bN, bO, cZ, c0, J, c1, bP, bQ, c2, ao, c3 int32
	var c4, c5, c6, bR, c7, bS, bT int32
	var bU, c8 int64
	_, _ = ce, c5
	bV = m.G0
	c = bV - 32
	m.G0 = c
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bW == 1 {
		goto q
	}
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bg)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if h != 0 {
		goto r
	}
	B = 0
s:
	s = h + B<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	Y = s + B<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	if h == 0 {
		D = s
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 < uint32(cj) {
		D = s
		goto h
	}
	t = B<<2 + h + 8
	C = h + 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Y) <= uint32(t) {
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(ck) < 2 {
		t = t + 8
		C = C + 4
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	D = t
h:
	cl = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if D != Y {
		goto v
	}
w:
	v = c + 8
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+20)))
	if cV != 1 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c8 = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = c8 + 256
	o = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	bL = 32 - cX
	bM = int32(1) << (uint(bL) % 32)
	cY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cY != 0 {
		goto x
	}
	an = 0
y:
	if uint32(bK+cW) < uint32(int32(uint32(an*3)>>2)) {
		goto e
	}
	bN = 2
	if uint32(bK) < uint32(int32(uint32(an)>>(uint(bN)%32))) {
		goto z
	}
	bO = bM
A:
	m.StepsLeft = b - 1
	cZ = Fn2567(m, o, bO)
	a = m.M
	b = m.StepsLeft
	if cZ != 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2534(m, o)
	a = m.M
	b = m.StepsLeft
e:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+21)))
	if c0 != 1 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	bP = c1 << 2
	if 12 <= uint32(bP) {
		goto B
	}
	ao = 4
C:
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if c3 == 0 {
		goto f
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if int32(uint32(ao)>>(uint(32-c4)%32)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c5 = Fn2567(m, J, ao)
	a = m.M
	b = m.StepsLeft
f:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bR = c6
D:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bS = 1
	bT = c7 ^ bS | base.B2i32(bR != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(bT)
	m.G0 = c + 32
	m.StepsLeft = b
	return (bT ^ -1) & bS
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ap == 0 {
		goto E
	}
	K = l0 + 32
	d = w
	f = w
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bX == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aq = -2
	ar = i * -480352335
	if uint32(ar) <= 1 {
		goto G
	}
	x = ar & aq
H:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	L = int32(uint32(x) >> (uint(as) % 32))
	at = p + L<<2
	N = *(*int32)(unsafe.Add(a, uint32(at)))
	if N == 0 {
		goto d
	}
	au = 32 - as
	if p != 0 {
		goto I
	}
	av = 0
J:
	aw = p + av<<2
	if x == N&-2 {
		goto K
	}
L:
	ay = -1
	az = int32(int64(ay<<(uint(au)%32)) ^ int64(ay))
	aA = az & (L + 1)
	aB = p + aA<<2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto d
	}
	O = aA
	P = aC
	Q = 2
	aD = aB
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == P&-2 {
		goto N
	}
O:
	aF = (O + Q) & az
	aG = p + aF<<2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		O = aF
		P = aH
		Q = Q + 1
		aD = aG
		goto M
	}
d:
	b0 = 0
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if b1&1 == b0 {
		e = d
		goto a
	}
	b2 = 0
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	j = b3 & -8
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b4 == b2 {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j != 0 {
		goto P
	}
	y = -2
Q:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	R = int32(uint32(y) >> (uint(aL) % 32))
	aM = q + R<<2
	S = *(*int32)(unsafe.Add(a, uint32(aM)))
	if S == 0 {
		e = d
		goto a
	}
	aN = 32 - aL
	if q != 0 {
		goto R
	}
	aO = 0
S:
	aP = q + aO<<2
	if y == S&-2 {
		goto T
	}
U:
	aR = -1
	aS = int32(int64(aR<<(uint(aN)%32)) ^ int64(aR))
	aT = aS & (R + 1)
	aU = q + aT<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		e = d
		goto a
	}
	T = aT
	U = aV
	V = 2
	aW = aU
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == U&-2 {
		goto W
	}
X:
	aY = (T + V) & aS
	aZ = q + aY<<2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != 0 {
		T = aY
		U = a0
		V = V + 1
		aW = aZ
		goto V
	}
	e = d
a:
	X = f + 4
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if X != ch+bb<<2 {
		d = e
		f = X
		goto F
	}
	bc = bb
	bd = e
	be = X
Y:
	bf = bc - (be-bd)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bf
	bR = bf
	goto D
E:
	bc = 0
	bd = w
	be = w + ap<<2
	goto Y
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a5 != 0 {
		goto Z
	}
	a6 = 0
aa:
	a7 = r & -1048576
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+8)))
	if b8 != 4 {
		goto ab
	}
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if ca&1 != 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(z) | base.I64_extend_i32_u(a4)<<32
	m.StepsLeft = b - 1
	Fn2560(m, K, c+8)
	a = m.M
	b = m.StepsLeft
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cc != 0 {
		goto ad
	}
	A = 0
ae:
	if uint32(A) < 5 {
		e = d
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(A)>>2)) < uint32(cd) {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn2567(m, K, int32(uint32(A)>>1))
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
G:
	x = aq
	goto H
I:
	av = int32(1) << (uint(au) % 32)
	goto J
j:
	if 1 < uint32(aI) {
		r = i
		a4 = aJ
		z = aK
		goto i
	}
	goto d
K:
	ax = aw + L<<3
	bY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bY == i {
		aI = N
		aJ = at
		aK = ax
		goto j
	}
	goto L
N:
	aE = aw + O<<3
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bZ == i {
		aI = P
		aJ = aD
		aK = aE
		goto j
	}
	goto O
P:
	y = j * -480352335
	goto Q
R:
	aO = int32(1) << (uint(aN) % 32)
	goto S
k:
	if uint32(a1) < 2 {
		e = d
		goto a
	}
	r = j
	a4 = a2
	z = a3
	goto i
T:
	aQ = aP + R<<3
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if b5 == j {
		a1 = S
		a2 = aM
		a3 = aQ
		goto k
	}
	goto U
W:
	aX = aP + T<<3
	b6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if b6 == j {
		a1 = U
		a2 = aW
		a3 = aX
		goto k
	}
	goto X
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(a5&-1048576)))
	a6 = base.B2i32(b7 != 0)
	goto aa
g:
	if W|a6 != 1 {
		e = d
		goto a
	}
	if d != f {
		goto af
	}
ag:
	e = d + 4
	goto a
ab:
	if r != 0 {
		b9 = *(*int32)(unsafe.Add(a, uint32(a7)))
		W = base.B2i32(b9 != 0)
		goto g
	}
	W = 0
	goto g
l:
	m.StepsLeft = b - 1
	Fn2565(m, K, z, f, f)
	a = m.M
	b = m.StepsLeft
	W = ba
	goto g
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(a8&-1048576)))
	ba = base.B2i32(cf != 0)
	goto l
ac:
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	a9 = a8 & -8
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto ah
	}
	ba = 0
	goto l
ad:
	A = int32(1) << (uint(32-cb) % 32)
	goto ae
af:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	goto ag
r:
	B = bg << (uint(32-ci) % 32)
	goto s
v:
	cm = m.G1
	u = D
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	bh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bh != 0 {
		goto aj
	}
	Z = 0
ak:
	bi = k & -1048576
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+8)))
	if co != 4 {
		goto al
	}
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if cp&1 != 0 {
		goto am
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2560(m, cq, c+8)
	a = m.M
	b = m.StepsLeft
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(cr)
b:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = cT + 4
	n = cS + 8
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bI) <= uint32(n) {
		goto ao
	}
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cU) < 2 {
		I = I + 4
		n = n + 8
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if n != bI {
		u = n
		goto ai
	}
	goto w
aj:
	cn = *(*int32)(unsafe.Add(a, uint32(bh&-1048576)))
	Z = base.B2i32(cn != 0)
	goto ak
m:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if cL != 1 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(cM)>>1)) <= uint32(am) {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cN == am {
		goto ap
	}
	bG = am
aq:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(cQ+bG<<2))) = bF
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cR + 1
	goto b
o:
	if bE|Z != 1 {
		goto b
	}
	bF = k
	goto m
ar:
	cK = *(*int32)(unsafe.Add(a, uint32(bi)))
	bE = base.B2i32(cK != 0)
	goto o
al:
	if k != 0 {
		goto ar
	}
	bE = 0
	goto o
p:
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	if l == 0 {
		goto c
	}
	F = l & -1048576
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if ct != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(F)+32))
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if cu == 0 {
		goto c
	}
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(cv)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if cw == 1 {
		goto as
	}
at:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, cA, l, cC)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	bl = 8
	ab = c + bl
	bm = c + 4
	cD = m.G0
	G = cD - 16
	m.G0 = G
	g = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	bU = *(*int64)(unsafe.Add(a, uint32(ab)))
	bn = base.I32_wrap_i64(bU)
	cE = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int64)(unsafe.Add(a, uint32(bn))) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bU
	cF = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = b - 1
	Fn2560(m, g, G+bl)
	a = m.M
	b = m.StepsLeft
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bp = 32 - bo
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = -2
	cG = *(*int32)(unsafe.Add(a, uint32(bm)))
	br = cG * -480352335
	if uint32(br) <= 1 {
		goto au
	}
	H = br & bq
av:
	ad = int32(uint32(H) >> (uint(bo) % 32))
	bs = 2
	ae = ac + ad<<(uint(bs)%32)
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(af) < uint32(bs) {
		goto aw
	}
	bu = -1
	bv = ad
	ag = 1
	bw = ae
	bx = af
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx | ah
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = (bv + ag) & int32(int64(bu<<(uint(bp)%32))^int64(bu))
	aj = by + ai<<2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(ah) < uint32(ak) {
		bv = ai
		ag = ag + ah
		bw = aj
		bx = ak
		goto ax
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bz = aj
	bA = ak
	al = by + int32(1)<<(uint(32-cH)%32)<<2 + ai<<3
ay:
	if bA == 1 {
		goto az
	}
	bC = H
aA:
	*(*int32)(unsafe.Add(a, uint32(bz))) = bC
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cJ + bD
	*(*uint8)(unsafe.Add(a, uint32(ab)+20)) = uint8(bD)
	m.G0 = G + 16
	if bk|Z != 0 {
		bF = E
		goto m
	}
	goto b
aB:
	cs = *(*int32)(unsafe.Add(a, uint32(bj&-1048576)))
	bk = base.B2i32(cs != 0)
	goto p
am:
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	E = bj & -8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	if E != 0 {
		goto aB
	}
	bk = 0
	goto p
as:
	cx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	cz = *(*int32)(unsafe.Add(a, uint32(cm+172)))
	if cy != cz {
		goto c
	}
	goto at
au:
	H = bq
	goto av
aw:
	if ac != 0 {
		goto aC
	}
	bt = 0
aD:
	bz = ae
	bA = af
	al = ac + bt<<2 + ad<<3
	goto ay
aC:
	bt = int32(1) << (uint(bp) % 32)
	goto aD
az:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cI - bB
	bC = H | bB
	goto aA
n:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bH
	goto b
ap:
	m.StepsLeft = b - 1
	cO = Fn2496(m, l0 - -64)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bG = cP
	goto aq
x:
	an = bM
	goto y
z:
	bO = bN << (uint(bL) % 32)
	goto A
B:
	bQ = 1
	c2 = base.I32_div_u_s(bP|2, int32(3))
	ao = bQ << (uint(0-base.I32_clz(c2-bQ)) % 32)
	goto C
}
func Fn2580(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bV, c, bW, w, ap, K, d, f, i, bX, p, aq, ar, x, as, L int32
	var at, N, au, av, aw, ax, bY, ay, az, aA, aB, aC, O, P, Q, aD int32
	var aE, bZ, aF, aG, aH, aI, aJ, aK, b0, b1, b2, b3, j, b4, q, y int32
	var aL, R, aM, S, aN, aO, aP, aQ, b5, aR, aS, aT, aU, aV, T, U int32
	var V, aW, aX, b6, aY, aZ, a0, a1, a2, a3, r, a4, z, a5, b7, a6 int32
	var a7, b8, b9, ca, a8, a9, cb, cc, A, cd, ce, cf, ba, W, cg, e int32
	var X, ch, bb, bc, bd, be, bf, bg, h, ci, B, s, Y, cj, t, C int32
	var ck, D, cl, cm, u, k, bh, cn, Z, bi, co, cp, bj, E, cq, cr int32
	var cs, bk, l, F, ct, aa, cu, cv, cw, cx, cy, cz, cA, cB, cC, bl int32
	var ab, bm, cD, G, g, bn, cE, cF, bo, bp, ac, bq, cG, br, H, ad int32
	var bs, ae, af, bt, bu, bv, ag, bw, bx, ah, by, ai, aj, ak, cH, bz int32
	var bA, al, cI, bB, bC, cJ, bD, cK, bE, bF, cL, am, cM, cN, cO, cP int32
	var bG, cQ, cR, bH, cS, cT, bI, I, n, cU, v, cV, bJ, o, bK, cW int32
	var cX, bL, bM, cY, an, bN, bO, cZ, c0, J, c1, bP, bQ, c2, ao, c3 int32
	var c4, c5, c6, bR, c7, bS, bT int32
	var bU, c8 int64
	_, _ = ce, c5
	bV = m.G0
	c = bV - 32
	m.G0 = c
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bW == 1 {
		goto q
	}
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bg)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if h != 0 {
		goto r
	}
	B = 0
s:
	s = h + B<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	Y = s + B<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Y
	if h == 0 {
		D = s
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1 < uint32(cj) {
		D = s
		goto h
	}
	t = B<<2 + h + 8
	C = h + 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Y) <= uint32(t) {
		goto u
	}
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(ck) < 2 {
		t = t + 8
		C = C + 4
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	D = t
h:
	cl = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if D != Y {
		goto v
	}
w:
	v = c + 8
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+20)))
	if cV != 1 {
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c8 = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = c8 + 256
	o = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	bL = 32 - cX
	bM = int32(1) << (uint(bL) % 32)
	cY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cY != 0 {
		goto x
	}
	an = 0
y:
	if uint32(bK+cW) < uint32(int32(uint32(an*3)>>2)) {
		goto e
	}
	bN = 2
	if uint32(bK) < uint32(int32(uint32(an)>>(uint(bN)%32))) {
		goto z
	}
	bO = bM
A:
	m.StepsLeft = b - 1
	cZ = Fn2497(m, o, bO, 0)
	a = m.M
	b = m.StepsLeft
	if cZ != 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2534(m, o)
	a = m.M
	b = m.StepsLeft
e:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+21)))
	if c0 != 1 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	bP = c1 << 2
	if 12 <= uint32(bP) {
		goto B
	}
	ao = 4
C:
	c3 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if c3 == 0 {
		goto f
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if int32(uint32(ao)>>(uint(32-c4)%32)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c5 = Fn2497(m, J, ao, 0)
	a = m.M
	b = m.StepsLeft
f:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bR = c6
D:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bS = 1
	bT = c7 ^ bS | base.B2i32(bR != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(bT)
	m.G0 = c + 32
	m.StepsLeft = b
	return (bT ^ -1) & bS
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ap == 0 {
		goto E
	}
	K = l0 + 32
	d = w
	f = w
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bX == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aq = -2
	ar = i * -480352335
	if uint32(ar) <= 1 {
		goto G
	}
	x = ar & aq
H:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	L = int32(uint32(x) >> (uint(as) % 32))
	at = p + L<<2
	N = *(*int32)(unsafe.Add(a, uint32(at)))
	if N == 0 {
		goto d
	}
	au = 32 - as
	if p != 0 {
		goto I
	}
	av = 0
J:
	aw = p + av<<2
	if x == N&-2 {
		goto K
	}
L:
	ay = -1
	az = int32(int64(ay<<(uint(au)%32)) ^ int64(ay))
	aA = az & (L + 1)
	aB = p + aA<<2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto d
	}
	O = aA
	P = aC
	Q = 2
	aD = aB
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == P&-2 {
		goto N
	}
O:
	aF = (O + Q) & az
	aG = p + aF<<2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 0 {
		O = aF
		P = aH
		Q = Q + 1
		aD = aG
		goto M
	}
d:
	b0 = 0
	b1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	if b1&1 == b0 {
		e = d
		goto a
	}
	b2 = 0
	b3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)))))
	j = b3 & -8
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b4 == b2 {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j != 0 {
		goto P
	}
	y = -2
Q:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	R = int32(uint32(y) >> (uint(aL) % 32))
	aM = q + R<<2
	S = *(*int32)(unsafe.Add(a, uint32(aM)))
	if S == 0 {
		e = d
		goto a
	}
	aN = 32 - aL
	if q != 0 {
		goto R
	}
	aO = 0
S:
	aP = q + aO<<2
	if y == S&-2 {
		goto T
	}
U:
	aR = -1
	aS = int32(int64(aR<<(uint(aN)%32)) ^ int64(aR))
	aT = aS & (R + 1)
	aU = q + aT<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == 0 {
		e = d
		goto a
	}
	T = aT
	U = aV
	V = 2
	aW = aU
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == U&-2 {
		goto W
	}
X:
	aY = (T + V) & aS
	aZ = q + aY<<2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != 0 {
		T = aY
		U = a0
		V = V + 1
		aW = aZ
		goto V
	}
	e = d
a:
	X = f + 4
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if X != ch+bb<<2 {
		d = e
		f = X
		goto F
	}
	bc = bb
	bd = e
	be = X
Y:
	bf = bc - (be-bd)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bf
	bR = bf
	goto D
E:
	bc = 0
	bd = w
	be = w + ap<<2
	goto Y
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a5 != 0 {
		goto Z
	}
	a6 = 0
aa:
	a7 = r & -1048576
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+8)))
	if b8 != 4 {
		goto ab
	}
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	if ca&1 != 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(z) | base.I64_extend_i32_u(a4)<<32
	m.StepsLeft = b - 1
	Fn2560(m, K, c+8)
	a = m.M
	b = m.StepsLeft
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cc != 0 {
		goto ad
	}
	A = 0
ae:
	if uint32(A) < 5 {
		e = d
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(A)>>2)) < uint32(cd) {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn2497(m, K, int32(uint32(A)>>1), 0)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
G:
	x = aq
	goto H
I:
	av = int32(1) << (uint(au) % 32)
	goto J
j:
	if 1 < uint32(aI) {
		r = i
		a4 = aJ
		z = aK
		goto i
	}
	goto d
K:
	ax = aw + L<<3
	bY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bY == i {
		aI = N
		aJ = at
		aK = ax
		goto j
	}
	goto L
N:
	aE = aw + O<<3
	bZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bZ == i {
		aI = P
		aJ = aD
		aK = aE
		goto j
	}
	goto O
P:
	y = j * -480352335
	goto Q
R:
	aO = int32(1) << (uint(aN) % 32)
	goto S
k:
	if uint32(a1) < 2 {
		e = d
		goto a
	}
	r = j
	a4 = a2
	z = a3
	goto i
T:
	aQ = aP + R<<3
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if b5 == j {
		a1 = S
		a2 = aM
		a3 = aQ
		goto k
	}
	goto U
W:
	aX = aP + T<<3
	b6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if b6 == j {
		a1 = U
		a2 = aW
		a3 = aX
		goto k
	}
	goto X
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(a5&-1048576)))
	a6 = base.B2i32(b7 != 0)
	goto aa
g:
	if W|a6 != 1 {
		e = d
		goto a
	}
	if d != f {
		goto af
	}
ag:
	e = d + 4
	goto a
ab:
	if r != 0 {
		b9 = *(*int32)(unsafe.Add(a, uint32(a7)))
		W = base.B2i32(b9 != 0)
		goto g
	}
	W = 0
	goto g
l:
	m.StepsLeft = b - 1
	Fn2573(m, K, z, f, f)
	a = m.M
	b = m.StepsLeft
	W = ba
	goto g
ah:
	cf = *(*int32)(unsafe.Add(a, uint32(a8&-1048576)))
	ba = base.B2i32(cf != 0)
	goto l
ac:
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	a9 = a8 & -8
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto ah
	}
	ba = 0
	goto l
ad:
	A = int32(1) << (uint(32-cb) % 32)
	goto ae
af:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	goto ag
r:
	B = bg << (uint(32-ci) % 32)
	goto s
v:
	cm = m.G1
	u = D
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	bh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bh != 0 {
		goto aj
	}
	Z = 0
ak:
	bi = k & -1048576
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+8)))
	if co != 4 {
		goto al
	}
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if cp&1 != 0 {
		goto am
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn2560(m, cq, c+8)
	a = m.M
	b = m.StepsLeft
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(cr)
b:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = cT + 4
	n = cS + 8
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bI) <= uint32(n) {
		goto ao
	}
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cU) < 2 {
		I = I + 4
		n = n + 8
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if n != bI {
		u = n
		goto ai
	}
	goto w
aj:
	cn = *(*int32)(unsafe.Add(a, uint32(bh&-1048576)))
	Z = base.B2i32(cn != 0)
	goto ak
m:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if cL != 1 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(cM)>>1)) <= uint32(am) {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cN == am {
		goto ap
	}
	bG = am
aq:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(cQ+bG<<2))) = bF
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cR + 1
	goto b
o:
	if bE|Z != 1 {
		goto b
	}
	bF = k
	goto m
ar:
	cK = *(*int32)(unsafe.Add(a, uint32(bi)))
	bE = base.B2i32(cK != 0)
	goto o
al:
	if k != 0 {
		goto ar
	}
	bE = 0
	goto o
p:
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	if l == 0 {
		goto c
	}
	F = l & -1048576
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if ct != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(F)+32))
	cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if cu == 0 {
		goto c
	}
	cv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(cv)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if cw == 1 {
		goto as
	}
at:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, cA, l, cC)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	bl = 8
	ab = c + bl
	bm = c + 4
	cD = m.G0
	G = cD - 16
	m.G0 = G
	g = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	bU = *(*int64)(unsafe.Add(a, uint32(ab)))
	bn = base.I32_wrap_i64(bU)
	cE = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int64)(unsafe.Add(a, uint32(bn))) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bU
	cF = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = b - 1
	Fn2560(m, g, G+bl)
	a = m.M
	b = m.StepsLeft
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bp = 32 - bo
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = -2
	cG = *(*int32)(unsafe.Add(a, uint32(bm)))
	br = cG * -480352335
	if uint32(br) <= 1 {
		goto au
	}
	H = br & bq
av:
	ad = int32(uint32(H) >> (uint(bo) % 32))
	bs = 2
	ae = ac + ad<<(uint(bs)%32)
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(af) < uint32(bs) {
		goto aw
	}
	bu = -1
	bv = ad
	ag = 1
	bw = ae
	bx = af
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx | ah
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = (bv + ag) & int32(int64(bu<<(uint(bp)%32))^int64(bu))
	aj = by + ai<<2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(ah) < uint32(ak) {
		bv = ai
		ag = ag + ah
		bw = aj
		bx = ak
		goto ax
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bz = aj
	bA = ak
	al = by + int32(1)<<(uint(32-cH)%32)<<2 + ai<<3
ay:
	if bA == 1 {
		goto az
	}
	bC = H
aA:
	*(*int32)(unsafe.Add(a, uint32(bz))) = bC
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cJ + bD
	*(*uint8)(unsafe.Add(a, uint32(ab)+20)) = uint8(bD)
	m.G0 = G + 16
	if bk|Z != 0 {
		bF = E
		goto m
	}
	goto b
aB:
	cs = *(*int32)(unsafe.Add(a, uint32(bj&-1048576)))
	bk = base.B2i32(cs != 0)
	goto p
am:
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	E = bj & -8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	if E != 0 {
		goto aB
	}
	bk = 0
	goto p
as:
	cx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	cz = *(*int32)(unsafe.Add(a, uint32(cm+172)))
	if cy != cz {
		goto c
	}
	goto at
au:
	H = bq
	goto av
aw:
	if ac != 0 {
		goto aC
	}
	bt = 0
aD:
	bz = ae
	bA = af
	al = ac + bt<<2 + ad<<3
	goto ay
aC:
	bt = int32(1) << (uint(bp) % 32)
	goto aD
az:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cI - bB
	bC = H | bB
	goto aA
n:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bH
	goto b
ap:
	m.StepsLeft = b - 1
	cO = Fn2496(m, l0 - -64)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bG = cP
	goto aq
x:
	an = bM
	goto y
z:
	bO = bN << (uint(bL) % 32)
	goto A
B:
	bQ = 1
	c2 = base.I32_div_u_s(bP|2, int32(3))
	ao = bQ << (uint(0-base.I32_clz(c2-bQ)) % 32)
	goto C
}
func Fn2795(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, I, J, aU, K, L, aV, aW, N, h, aX, O, P, aY int32
	var Q, R, aZ, a0, S, T, U, a1, V, W, a2, a3, X, a4, z, a5 int32
	var A, a6, a7, d, Y, Z, aa, k, ab, a8, a9, ba, B, bb, C, bc int32
	var bd, be, bf, bg, p, bh, bi, bj, bk, bl, q, bm, ac, r, s, bn int32
	var D, E, ad, bo, ae, af, bp, bq, ag, ah, ai, aj, t, br, ak, al int32
	var am, bs, an, ao, bt, bu, ap, aq, ar, as, n, u, v, at, au, av int32
	var bv, bw, aw, ax, bx, ay, by, az, F, aA, aB, aC, aD, bz, bA, aE int32
	var bB, aF, aG, bC, l, o, w, aH, bD, aI, bE, bF, aJ, aK, bG, bH int32
	var G, aL, aM, aN, bI, bJ, aO, bK, bL, aP, H, aQ, bM, i, bN, bO int32
	var bP, aR, e, aS, x, bQ, bR, bS, aT, y, bT, bU, bV, bW, bX, bY int32
	var bZ, j int32
	f = m.G0
	c = f + -64
	m.G0 = c
	g = l0 + 936
	I = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if I != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aV = Fn3341(m, g, f+-48, 2)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	N = aW
m:
	if N&255 == 15 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 270, 0, 1)
	a = m.M
	b = m.StepsLeft
l:
	j = 0
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return j
n:
	h = 0
	m.StepsLeft = b - 1
	aX = Fn2780(m, l0, h, l1, 1, h)
	a = m.M
	b = m.StepsLeft
	if aX == h {
		j = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if O != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aZ = Fn3341(m, g, f+-48, 2)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		j = h
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = a0
p:
	if S&255 != 16 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if T != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	a2 = Fn3341(m, g, f+-48, 2)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		j = h
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	X = a3
s:
	if X&255 != 13 {
		goto t
	}
	a4 = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(a4)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = f + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a5
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = f + -48
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(a7)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = aa
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A + 20
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == k {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if B == 0 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+140))
	q = *(*int32)(unsafe.Add(a, uint32(bl+B<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = B - 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+392)))
	if bm == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ac == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
d:
	base.MemoryFill(m, q, int32(0), int32(393))
	r = q
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	if r == 0 {
		e = k
		goto a
	}
	s = l0 + 624
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	D = 0
	E = bn
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bp = Fn3341(m, g, f+-49, 1)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto y
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	ag = bq
z:
	switch ag&255 - 14 {
	case 0:
		goto A
	default:
	case 19:
		goto B
	case 20:
		goto C
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 174, aj, 1)
	a = m.M
	b = m.StepsLeft
	e = aj
a:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aS != 0 {
		goto D
	}
E:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aT != 0 {
		goto F
	}
G:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	j = e
	goto b
k:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - J
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = (aU + J) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(L)
	N = L
	goto m
o:
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = O - P
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Q = (aY + P) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(R)
	S = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 265, 0, 1)
	a = m.M
	b = m.StepsLeft
	j = h
	goto b
r:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = T - U
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V = (a1 + U) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0+V<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(W)
	X = W
	goto s
t:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 201, 0, 1)
	a = m.M
	b = m.StepsLeft
	j = h
	goto b
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, a8, 133, c, 2)
	a = m.M
	b = m.StepsLeft
	e = k
	goto a
v:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bc) < uint32(C) {
		goto H
	}
I:
	be = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(be) < uint32(C) {
		goto J
	}
K:
	m.StepsLeft = b - 1
	p = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		base.MemoryFill(m, p, int32(0), int32(400))
		bh = *(*int32)(unsafe.Add(a, uint32(d)))
		bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(bh+bi<<2))) = p
		bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = bj + 1
		r = p
		goto e
	}
f:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+73)) = uint8(bk)
	r = 0
	goto e
H:
	m.StepsLeft = b - 1
	bd = Fn2953(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto f
	}
	goto I
J:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = b - 1
	bg = Fn2953(m, d+140, C-bf)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto f
	}
	goto K
x:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = E - ad
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ae = (bo + ad) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s+ae<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(af)
	ag = af
	goto z
y:
	e = 0
	goto a
g:
	D = ak
	E = aR
	goto w
h:
	e = 0
	goto a
A:
	m.StepsLeft = b - 1
	bP = Fn2633(m, l0, f+-48)
	a = m.M
	b = m.StepsLeft
	e = bP
	goto a
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if al != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	bt = Fn3341(m, g, f+-1, 2)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto M
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	ap = bu
N:
	if ap&255 == 5 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 187, 0, 1)
	a = m.M
	b = m.StepsLeft
M:
	e = 0
	goto a
B:
	t = 0
	m.StepsLeft = b - 1
	br = Fn2780(m, l0, t, l1, 1, t)
	a = m.M
	b = m.StepsLeft
	if br == t {
		e = t
		goto a
	}
	ak = D
	goto i
C:
	ah = 1
	if D&ah == 0 {
		ak = ah
		goto i
	}
	ai = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 291, ai, 1)
	a = m.M
	b = m.StepsLeft
	e = ai
	goto a
O:
	aq = 0
	ar = aq
	as = aq
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = ar
	u = 0
	v = as
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if at != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bv = Fn3341(m, g, f+-49, 1)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aw = 1
	ax = bw + aw
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ax
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ay = (bx - aw) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	az = by
	F = ax
	aA = ay
S:
	aB = az&255 - 14
	if int32(1)<<(uint(aB)%32)&1572865 != 0 {
		goto T
	}
	aC = 0
U:
	if aC != 0 {
		aR = F
		goto g
	}
	aD = n & 1
	if aD != 0 {
		goto V
	}
	l = v
W:
	o = 0
	m.StepsLeft = b - 1
	w = Fn2776(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if w == o {
		e = o
		goto a
	}
	if u&1 != 0 {
		goto j
	}
	if aD != 0 {
		goto X
	}
	ar = base.B2i32(w == 4)
	as = l
	goto P
L:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = al - am
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	an = (bs + am) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s+an<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(ao)
	ap = ao
	goto N
Q:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s+(au+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(av)
	az = av
	F = at
	aA = au
	goto S
R:
	e = 0
	goto a
T:
	aC = base.B2i32(uint32(aB) <= 20)
	goto U
V:
	if F == 0 {
		goto Y
	}
	aG = aA
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+628+(aG<<5+32)&96)))
	l = bC
	goto W
Y:
	m.StepsLeft = b - 1
	bz = Fn3341(m, g, f+-1, 1)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bA + aE
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aF = (bB - aE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aF
	aG = aF
	goto Z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aH != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	bE = Fn3341(m, g, f+-49, 1)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		e = o
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aJ = 1
	aK = bF + aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aK
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bG - aJ) & 3
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	G = aK
	aL = bH
ab:
	aM = aL - 14
	if int32(1)<<(uint(aM)%32)&1572865 != 0 {
		goto ac
	}
	aN = 0
ad:
	if aN != 0 {
		aR = G
		goto g
	}
	if base.B2i32(G == 0)&n != 0 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	bL = Fn2776(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto j
	}
	e = o
	goto a
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s+(bD+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aI)
	G = aH
	aL = aI
	goto ab
ac:
	aN = base.B2i32(uint32(aM) <= 20)
	goto ad
ae:
	m.StepsLeft = b - 1
	bI = Fn3341(m, g, f+-1, 1)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bJ + aO
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bK - aO) & 3
	goto af
X:
	aP = 0
	H = 1
	switch w - 10 {
	case 0, 2:
		n = H
		u = aP
		v = l
		goto c
	default:
	}
	if uint32(w-5) < 4 {
		n = H
		u = aP
		v = l
		goto c
	}
	aQ = 0
	bM = m.G0
	i = bM - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(aQ)
	m.StepsLeft = b - 1
	bN = Fn2743(m, l0, i+4, 285, i+12)
	a = m.M
	b = m.StepsLeft
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if 3 <= uint32(bO) {
		goto ag
	}
	m.G0 = i + 16
	if bN != 0 {
		n = H
		u = 1
		v = l
		goto c
	}
	e = o
	goto a
ag:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+700))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+704))
	*(*int32)(unsafe.Add(a, uint32(bQ+bR<<2))) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(x)+704))
	*(*int32)(unsafe.Add(a, uint32(x)+704)) = bS + 1
	goto E
F:
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+140))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+144))
	*(*int32)(unsafe.Add(a, uint32(bT+bU<<2))) = aT
	bV = *(*int32)(unsafe.Add(a, uint32(y)+144))
	*(*int32)(unsafe.Add(a, uint32(y)+144)) = bV + 1
	goto G
}
func Fn2921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, g, I, J, aU, K, L, aV, aW, N, h, aX, O, P, aY int32
	var Q, R, aZ, a0, S, T, U, a1, V, W, a2, a3, X, a4, z, a5 int32
	var A, a6, a7, d, Y, Z, aa, k, ab, a8, a9, ba, B, bb, C, bc int32
	var bd, be, bf, bg, p, bh, bi, bj, bk, bl, q, bm, ac, r, s, bn int32
	var D, E, ad, bo, ae, af, bp, bq, ag, ah, ai, aj, t, br, ak, al int32
	var am, bs, an, ao, bt, bu, ap, aq, ar, as, n, u, v, at, au, av int32
	var bv, bw, aw, ax, bx, ay, by, az, F, aA, aB, aC, aD, bz, bA, aE int32
	var bB, aF, aG, bC, l, o, w, aH, bD, aI, bE, bF, aJ, aK, bG, bH int32
	var G, aL, aM, aN, bI, bJ, aO, bK, bL, aP, H, aQ, bM, i, bN, bO int32
	var bP, aR, e, aS, x, bQ, bR, bS, aT, y, bT, bU, bV, bW, bX, bY int32
	var bZ, j int32
	f = m.G0
	c = f + -64
	m.G0 = c
	g = l0 + 936
	I = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if I != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	aV = Fn3359(m, g, f+-48, 2)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	N = aW
m:
	if N&255 == 15 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 270, 0, 1)
	a = m.M
	b = m.StepsLeft
l:
	j = 0
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return j
n:
	h = 0
	m.StepsLeft = b - 1
	aX = Fn2906(m, l0, h, l1, 1, h)
	a = m.M
	b = m.StepsLeft
	if aX == h {
		j = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if O != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aZ = Fn3359(m, g, f+-48, 2)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		j = h
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = a0
p:
	if S&255 != 16 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if T != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	a2 = Fn3359(m, g, f+-48, 2)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		j = h
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	X = a3
s:
	if X&255 != 13 {
		goto t
	}
	a4 = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(a4)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = f + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a5
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = f + -48
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(a7)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(Y)+36)) = aa
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A + 20
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == k {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if B == 0 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+140))
	q = *(*int32)(unsafe.Add(a, uint32(bl+B<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = B - 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+392)))
	if bm == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ac == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
d:
	base.MemoryFill(m, q, int32(0), int32(393))
	r = q
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	if r == 0 {
		e = k
		goto a
	}
	s = l0 + 624
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	D = 0
	E = bn
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bp = Fn3359(m, g, f+-49, 1)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto y
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	ag = bq
z:
	switch ag&255 - 14 {
	case 0:
		goto A
	default:
	case 19:
		goto B
	case 20:
		goto C
	}
	aj = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 174, aj, 1)
	a = m.M
	b = m.StepsLeft
	e = aj
a:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aS != 0 {
		goto D
	}
E:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aT != 0 {
		goto F
	}
G:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	j = e
	goto b
k:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - J
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	K = (aU + J) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(L)
	N = L
	goto m
o:
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = O - P
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	Q = (aY + P) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(R)
	S = R
	goto p
q:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 265, 0, 1)
	a = m.M
	b = m.StepsLeft
	j = h
	goto b
r:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = T - U
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	V = (a1 + U) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0+V<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(W)
	X = W
	goto s
t:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 201, 0, 1)
	a = m.M
	b = m.StepsLeft
	j = h
	goto b
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, a8, 133, c, 2)
	a = m.M
	b = m.StepsLeft
	e = k
	goto a
v:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bc) < uint32(C) {
		goto H
	}
I:
	be = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if uint32(be) < uint32(C) {
		goto J
	}
K:
	m.StepsLeft = b - 1
	p = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		base.MemoryFill(m, p, int32(0), int32(400))
		bh = *(*int32)(unsafe.Add(a, uint32(d)))
		bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(bh+bi<<2))) = p
		bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = bj + 1
		r = p
		goto e
	}
f:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+73)) = uint8(bk)
	r = 0
	goto e
H:
	m.StepsLeft = b - 1
	bd = Fn2953(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto f
	}
	goto I
J:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = b - 1
	bg = Fn2953(m, d+140, C-bf)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		goto f
	}
	goto K
x:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = E - ad
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ae = (bo + ad) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s+ae<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(af)
	ag = af
	goto z
y:
	e = 0
	goto a
g:
	D = ak
	E = aR
	goto w
h:
	e = 0
	goto a
A:
	m.StepsLeft = b - 1
	bP = Fn2633(m, l0, f+-48)
	a = m.M
	b = m.StepsLeft
	e = bP
	goto a
i:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if al != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	bt = Fn3359(m, g, f+-1, 2)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto M
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	ap = bu
N:
	if ap&255 == 5 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 187, 0, 1)
	a = m.M
	b = m.StepsLeft
M:
	e = 0
	goto a
B:
	t = 0
	m.StepsLeft = b - 1
	br = Fn2906(m, l0, t, l1, 1, t)
	a = m.M
	b = m.StepsLeft
	if br == t {
		e = t
		goto a
	}
	ak = D
	goto i
C:
	ah = 1
	if D&ah == 0 {
		ak = ah
		goto i
	}
	ai = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 291, ai, 1)
	a = m.M
	b = m.StepsLeft
	e = ai
	goto a
O:
	aq = 0
	ar = aq
	as = aq
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = ar
	u = 0
	v = as
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if at != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bv = Fn3359(m, g, f+-49, 1)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aw = 1
	ax = bw + aw
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ax
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ay = (bx - aw) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	az = by
	F = ax
	aA = ay
S:
	aB = az&255 - 14
	if int32(1)<<(uint(aB)%32)&1572865 != 0 {
		goto T
	}
	aC = 0
U:
	if aC != 0 {
		aR = F
		goto g
	}
	aD = n & 1
	if aD != 0 {
		goto V
	}
	l = v
W:
	o = 0
	m.StepsLeft = b - 1
	w = Fn2903(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if w == o {
		e = o
		goto a
	}
	if u&1 != 0 {
		goto j
	}
	if aD != 0 {
		goto X
	}
	ar = base.B2i32(w == 4)
	as = l
	goto P
L:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = al - am
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	an = (bs + am) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s+an<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(ao)
	ap = ao
	goto N
Q:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s+(au+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(av)
	az = av
	F = at
	aA = au
	goto S
R:
	e = 0
	goto a
T:
	aC = base.B2i32(uint32(aB) <= 20)
	goto U
V:
	if F == 0 {
		goto Y
	}
	aG = aA
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+628+(aG<<5+32)&96)))
	l = bC
	goto W
Y:
	m.StepsLeft = b - 1
	bz = Fn3359(m, g, f+-1, 1)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bA + aE
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aF = (bB - aE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aF
	aG = aF
	goto Z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aH != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	bE = Fn3359(m, g, f+-49, 1)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		e = o
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aJ = 1
	aK = bF + aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aK
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bG - aJ) & 3
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	G = aK
	aL = bH
ab:
	aM = aL - 14
	if int32(1)<<(uint(aM)%32)&1572865 != 0 {
		goto ac
	}
	aN = 0
ad:
	if aN != 0 {
		aR = G
		goto g
	}
	if base.B2i32(G == 0)&n != 0 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	bL = Fn2903(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto j
	}
	e = o
	goto a
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s+(bD+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aI)
	G = aH
	aL = aI
	goto ab
ac:
	aN = base.B2i32(uint32(aM) <= 20)
	goto ad
ae:
	m.StepsLeft = b - 1
	bI = Fn3359(m, g, f+-1, 1)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bJ + aO
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bK - aO) & 3
	goto af
X:
	aP = 0
	H = 1
	switch w - 10 {
	case 0, 2:
		n = H
		u = aP
		v = l
		goto c
	default:
	}
	if uint32(w-5) < 4 {
		n = H
		u = aP
		v = l
		goto c
	}
	aQ = 0
	bM = m.G0
	i = bM - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(aQ)
	m.StepsLeft = b - 1
	bN = Fn2743(m, l0, i+4, 285, i+12)
	a = m.M
	b = m.StepsLeft
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if 3 <= uint32(bO) {
		goto ag
	}
	m.G0 = i + 16
	if bN != 0 {
		n = H
		u = 1
		v = l
		goto c
	}
	e = o
	goto a
ag:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
D:
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+700))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+704))
	*(*int32)(unsafe.Add(a, uint32(bQ+bR<<2))) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(x)+704))
	*(*int32)(unsafe.Add(a, uint32(x)+704)) = bS + 1
	goto E
F:
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+140))
	bU = *(*int32)(unsafe.Add(a, uint32(y)+144))
	*(*int32)(unsafe.Add(a, uint32(bT+bU<<2))) = aT
	bV = *(*int32)(unsafe.Add(a, uint32(y)+144))
	*(*int32)(unsafe.Add(a, uint32(y)+144)) = bV + 1
	goto G
}
func Fn3820(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, o, n, p, aR, h, w, aS, aT, aU, x, aV, c, y, aW, z int32
	var A, B, C, D, E, F, G, aX, aY, q, H, I, r, J, aZ, i int32
	var K, a0, a1, a2, L, a3, d, N, a4, O, P, Q, R, S, T, U int32
	var V, a5, W, s, X, t, Y, a6, j, Z, a7, a8, a9, aa, ba, e int32
	var ab, bb, ac, ad, ae, af, ag, ah, ai, aj, bc, ak, al, bd, k, am int32
	var be, bf, bg, an, bh, f, ao, bi, ap, aq, ar, as, at, au, av, aw int32
	var bj, bk, u, ax, v, ay, bl, l, az, bm, bn, bo, aA, bp, g, aB int32
	var bq, aC, aD, aE, aF, aG, aH, aI, aJ, br, aK, aL, bs int32
	var aM, aN, aO, aP int64
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
q:
	o = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = l0 + 16 + o*312
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if p == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	h = p - aR
	if l0 == h {
		goto b
	}
	w = 1
	aS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(w)))
	if aS != w {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aT == 1 {
		goto t
	}
u:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x != 0 {
		goto v
	}
w:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aV != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
b:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
	switch aY {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
	}
a:
	aL = o + 1
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aL) < uint32(bs) {
		o = aL
		goto s
	}
	goto r
t:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(aU)
	m.StepsLeft = b - 1
	Fn3820(m, h)
	a = m.M
	b = m.StepsLeft
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto w
x:
	c = h
	y = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+31))))
	switch aW - 1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
c:
	G = y + 1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(G) < uint32(aX) {
		c = c + 312
		y = G
		goto D
	}
	goto y
k:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto c
F:
	B = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if B != 4 {
		goto G
	}
H:
	C = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if C != c+76 {
		goto I
	}
J:
	D = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if D != c+56 {
		goto K
	}
L:
	E = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if E == 16 {
		goto c
	}
	F = E
	goto k
E:
	z = *(*int32)(unsafe.Add(a, uint32(c+176)))
	if z != c+192 {
		goto M
	}
N:
	A = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if A != c+48 {
		F = A
		goto k
	}
	goto c
M:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto N
G:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto J
K:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto L
l:
	if u == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+160))
	v = ax
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int64)(unsafe.Add(a, uint32(v)))
	if aP&510 != 200 {
		goto d
	}
	ay = base.I32_wrap_i64(int64(uint64(aP) >> 9))
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	l = ay - bl
	if l0 == l {
		goto d
	}
	az = 1
	bm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(az)))
	if bm != az {
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bn == 1 {
		goto P
	}
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aA != 0 {
		goto R
	}
S:
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bp != 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
d:
	aK = v + 8
	if aK != ax+u<<3 {
		v = aK
		goto O
	}
	goto a
V:
	bk = *(*int32)(unsafe.Add(a, uint32(n)+164))
	u = bk
	goto l
z:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8590324
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8587581
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8589016
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aO = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if aO&510 != 200 {
		goto a
	}
	al = base.I32_wrap_i64(int64(uint64(aO) >> 9))
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	k = al - bd
	if l0 == k {
		goto a
	}
	am = 1
	be = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(am)))
	if be != am {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bf == 1 {
		goto Z
	}
aa:
	an = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if an != 0 {
		goto ab
	}
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bh != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	s = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if 10001 <= uint32(s) {
		goto W
	}
	if s == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+16))
	t = X
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int64)(unsafe.Add(a, uint32(t)))
	if aN&510 != 200 {
		goto e
	}
	Y = base.I32_wrap_i64(int64(uint64(aN) >> 9))
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	j = Y - a6
	if l0 == j {
		goto e
	}
	Z = 1
	a7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(Z)))
	if a7 != Z {
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if a8 == 1 {
		goto ag
	}
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aa != 0 {
		goto ai
	}
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ba != 0 {
		goto ak
	}
al:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
e:
	ak = t + 16
	if ak != X+s<<4 {
		t = ak
		goto af
	}
	goto a
A:
	q = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if 1001 <= uint32(q) {
		goto Y
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)+164))
	if 1001 <= uint32(H) {
		goto X
	}
	if q == 0 {
		u = H
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	r = I
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int64)(unsafe.Add(a, uint32(r)))
	if aM&510 != 200 {
		goto f
	}
	J = base.I32_wrap_i64(int64(uint64(aM) >> 9))
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	i = J - aZ
	if l0 == i {
		goto f
	}
	K = 1
	a0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(K)))
	if a0 != K {
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a1 == 1 {
		goto an
	}
ao:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L != 0 {
		goto ap
	}
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a3 != 0 {
		goto ar
	}
as:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
f:
	W = r + 8
	if I+q<<3 != W {
		r = W
		goto am
	}
	goto V
an:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(a2)
	m.StepsLeft = b - 1
	Fn3820(m, i)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	goto aq
ar:
	d = i
	N = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+31))))
	switch a4 - 1 {
	case 0:
		goto au
	case 1:
		goto av
	default:
	}
g:
	V = N + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(V) < uint32(a5) {
		d = d + 312
		N = V
		goto at
	}
	goto as
m:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto g
av:
	Q = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if Q != 4 {
		goto aw
	}
ax:
	R = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if R != d+76 {
		goto ay
	}
az:
	S = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if S != d+56 {
		goto aA
	}
aB:
	T = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if T == 16 {
		goto g
	}
	U = T
	goto m
au:
	O = *(*int32)(unsafe.Add(a, uint32(d+176)))
	if O != d+192 {
		goto aC
	}
aD:
	P = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if P != d+48 {
		U = P
		goto m
	}
	goto g
aC:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto aD
aw:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto aB
ag:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(a9)
	m.StepsLeft = b - 1
	Fn3820(m, j)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	goto aj
ak:
	e = j
	ab = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e+31))))
	switch bb - 1 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
h:
	aj = ab + 1
	bc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(aj) < uint32(bc) {
		e = e + 312
		ab = aj
		goto aE
	}
	goto al
n:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto h
aG:
	ae = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if ae != 4 {
		goto aH
	}
aI:
	af = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	if af != e+76 {
		goto aJ
	}
aK:
	ag = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if ag != e+56 {
		goto aL
	}
aM:
	ah = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if ah == 16 {
		goto h
	}
	ai = ah
	goto n
aF:
	ac = *(*int32)(unsafe.Add(a, uint32(e+176)))
	if ac != e+192 {
		goto aN
	}
aO:
	ad = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if ad != e+48 {
		ai = ad
		goto n
	}
	goto h
aN:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto aO
aH:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto aM
Z:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(bg)
	m.StepsLeft = b - 1
	Fn3820(m, k)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto ac
ad:
	f = k + 16
	ao = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	switch bi - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
i:
	aw = ao + 1
	bj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(aw) < uint32(bj) {
		f = f + 312
		ao = aw
		goto aP
	}
	goto ae
o:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto i
aR:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if ar != 4 {
		goto aS
	}
aT:
	as = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if as != f+60 {
		goto aU
	}
aV:
	at = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if at != f+40 {
		goto aW
	}
aX:
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if au == 16 {
		goto i
	}
	av = au
	goto o
aQ:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if ap != f+176 {
		goto aY
	}
aZ:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aq != f+32 {
		av = aq
		goto o
	}
	goto i
aY:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto aZ
aS:
	m.StepsLeft = b - 1
	Fn1062(m, ar)
	a = m.M
	b = m.StepsLeft
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto aX
P:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(bo)
	m.StepsLeft = b - 1
	Fn3820(m, l)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	goto S
T:
	g = l
	aB = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g+31))))
	switch bq - 1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
j:
	aJ = aB + 1
	br = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aJ) < uint32(br) {
		g = g + 312
		aB = aJ
		goto a0
	}
	goto U
p:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto j
a2:
	aE = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if aE != 4 {
		goto a3
	}
a4:
	aF = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	if aF != g+76 {
		goto a5
	}
a6:
	aG = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if aG != g+56 {
		goto a7
	}
a8:
	aH = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if aH == 16 {
		goto j
	}
	aI = aH
	goto p
a1:
	aC = *(*int32)(unsafe.Add(a, uint32(g+176)))
	if aC != g+192 {
		goto a9
	}
ba:
	aD = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if aD != g+48 {
		aI = aD
		goto p
	}
	goto j
a9:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	goto ba
a3:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1062(m, aG)
	a = m.M
	b = m.StepsLeft
	goto a8
}
func Fn4269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var Y, t, d, k, b, Z, c, u, e, v, bd, be, aa, ab, w, l int32
	var y, F, ac, O, ad, ae, bf, P, af, ag, ah, ai, z, A, aj, B int32
	var C, bg, ak, G, H, I, J, al, am, Q, an, ao, bh, ap, aq, ar int32
	var as, at, bi, au, av, aw, ax, ay, f, g, n, R, az, aA, bj, aB int32
	var aC, aD, aE, bk, aF, S, aG, aH, aI, h, o, i, aJ, T, aK, aL int32
	var bl, aM, aN, aO, aP, bm, aQ, U, aR, aS, aT, p, q, D, aU, V int32
	var aV, aW, K, bn, aX, bo, bp, aY, aZ, a0, a1, r, x, E, a2, a3 int32
	var a4, s, bq, br, a5, a6, a7, a8, a9, L, N, ba, W, X, bb, bc int32
	Y = 0
	t = m.G0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = 1
	c = b + Z
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aa = bd | base.B2i32(be&144 != Y)
	if aa&Z != 0 {
		goto i
	}
	Q = d - 48
	if 10 <= uint32(Q) {
		goto j
	}
	ao = Q
k:
	if b <= k {
		goto l
	}
	if uint32(v) <= uint32(t) {
		goto m
	}
	at = 1
	if u&at != 0 {
		f = d
		g = k
		n = at
		goto c
	}
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	au = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = au
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(av)
	aw = -1
	if 65535 < uint32(d) {
		goto n
	}
	ax = aw
o:
	if d == 2097152 {
		goto p
	}
	ay = ax
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay + k
	f = au
	g = b
	n = 1
c:
	R = f - 48
	if 10 <= uint32(R) {
		goto r
	}
	aA = R
s:
	if b <= g {
		goto t
	}
	if uint32(v) <= uint32(t) {
		goto u
	}
	if n&1 != 0 {
		goto v
	}
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	aF = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aF
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(S)
	aG = -1
	if 65535 < uint32(f) {
		goto w
	}
	aH = aG
x:
	if f == 2097152 {
		goto y
	}
	aI = aH
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI + g
	h = b
	o = S
	i = aF
d:
	aJ = ao<<4 + aA
	if l1 == 2 {
		r = aJ
		goto a
	}
	T = i - 48
	if 10 <= uint32(T) {
		goto A
	}
	aL = T
B:
	if b <= h {
		goto C
	}
	if uint32(v) <= uint32(t) {
		goto D
	}
	if o&1 != 0 {
		goto E
	}
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	aQ = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aQ
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(U)
	aR = -1
	if 65535 < uint32(i) {
		goto F
	}
	aS = aR
G:
	if i == 2097152 {
		goto H
	}
	aT = aS
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT + h
	p = aQ
	q = b
	D = U
e:
	aU = aL + aJ<<4
	if l1 == 3 {
		r = aU
		goto a
	}
	V = p - 48
	if 10 <= uint32(V) {
		goto J
	}
	aW = V
K:
	K = aW + aU<<4
	if b <= q {
		goto L
	}
	if uint32(v) <= uint32(t) {
		goto M
	}
	if D&1 != 0 {
		r = K
		goto a
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aY)
	aZ = -1
	if 65535 < uint32(p) {
		goto N
	}
	a0 = aZ
O:
	if p == 2097152 {
		goto P
	}
	a1 = a0
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1 + q
	r = K
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	bc = 1
R:
	m.StepsLeft = j
	return bc
b:
	a2 = -1
	if 65535 < uint32(d) {
		goto S
	}
	a3 = a2
T:
	if d == 2097152 {
		goto U
	}
	a4 = a3
V:
	s = a4 + k
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
	bq = base.B2i32(s < b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bq)
	if s < b {
		goto W
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	m.StepsLeft = j
	return bb
i:
	ab = l1
	w = d
	l = k
	y = u
	F = u
	ac = Y
X:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	O = w - 48
	if 10 <= uint32(O) {
		goto Y
	}
	ae = O
Z:
	if l < b {
		goto aa
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	ak = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ak
	G = ak
	H = c
	I = y
	J = F
f:
	al = ae + ac<<4
	am = ab - 1
	if am != 0 {
		ab = am
		w = G
		l = H
		y = I
		F = J
		ac = al
		goto X
	}
	r = al
	goto a
Y:
	ad = O | 32
	if 6 <= uint32(ad-49) {
		x = w
		E = y
		goto b
	}
	ae = ad - 39
	goto Z
aa:
	if uint32(t) < uint32(v) {
		goto ab
	}
	ai = 1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e+l<<(uint(ai)%32)))))
	A = l + ai
	if b <= A {
		goto ac
	}
	if z&64512 != 55296 {
		B = z
		C = A
		goto g
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e+A<<1))))
	if aj&64512 != 56320 {
		B = z
		C = A
		goto g
	}
	B = z<<10 + aj - 56613888
	C = l + 2
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = C
	G = B
	H = C
	I = y
	J = F
	goto f
ab:
	if F&1 != 0 {
		goto ad
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(P)
	af = -1
	if 65535 < uint32(w) {
		goto ae
	}
	ag = af
af:
	if w == 2097152 {
		goto ag
	}
	ah = ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah + l
	G = 2097152
	H = b
	I = P
	J = 1
	goto f
ad:
	G = w
	H = l
	I = y
	J = 1
	goto f
ae:
	ag = -2
	goto af
ag:
	ah = af
	goto ah
ac:
	B = z
	C = A
	goto g
j:
	an = Q | 32
	if 5 < uint32(an-49) {
		x = d
		E = u
		goto b
	}
	ao = an - 39
	goto k
l:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	ap = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	f = ap
	g = c
	n = u
	goto c
m:
	aq = 1
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e+k<<(uint(aq)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
	as = k + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = as
	f = ar
	g = as
	n = u
	goto c
n:
	ax = -2
	goto o
p:
	ay = aw
	goto q
r:
	az = R | 32
	if 5 < uint32(az-49) {
		x = f
		E = n
		goto b
	}
	aA = az - 39
	goto s
t:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	aB = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aB
	h = c
	o = n
	i = aB
	goto d
u:
	aC = 1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(e+g<<(uint(aC)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aD
	aE = g + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aE
	h = aE
	o = n
	i = aD
	goto d
v:
	h = g
	o = 1
	i = f
	goto d
w:
	aH = -2
	goto x
y:
	aI = aG
	goto z
A:
	aK = T | 32
	if !(5 < uint32(aK-49)) {
		aL = aK - 39
		goto B
	}
	x = i
	E = o
	goto b
C:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	aM = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aM
	p = aM
	q = c
	D = o
	goto e
D:
	aN = 1
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(e+h<<(uint(aN)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aO
	aP = h + aN
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aP
	p = aO
	q = aP
	D = o
	goto e
E:
	p = i
	q = h
	D = 1
	goto e
F:
	aS = -2
	goto G
H:
	aT = aR
	goto I
J:
	aV = V | 32
	if 5 < uint32(aV-49) {
		x = p
		E = D
		goto b
	}
	aW = aV - 39
	goto K
L:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	r = K
	goto a
M:
	aX = 1
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(e+q<<(uint(aX)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q + aX
	r = K
	goto a
N:
	a0 = -2
	goto O
P:
	a1 = aZ
	goto Q
S:
	a3 = -2
	goto T
U:
	a4 = a2
	goto V
W:
	if uint32(t) < uint32(v) {
		goto ai
	}
	a9 = 1
	L = s + a9
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e+s<<(uint(a9)%32)))))
	if base.B2i32(aa&base.B2i32(L < b) == 0)|base.B2i32(N&64512 != 55296) != 0 {
		W = N
		X = L
		goto h
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(e+L<<1))))
	if ba&64512 != 56320 {
		W = N
		X = L
		goto h
	}
	W = N<<10 + ba - 56613888
	X = s + 2
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = X
	m.StepsLeft = j
	return 0
ai:
	if E&1 != 0 {
		bc = 0
		goto R
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(a5)
	a6 = -1
	if 65535 < uint32(x) {
		goto aj
	}
	a7 = a6
ak:
	if x == 2097152 {
		goto al
	}
	a8 = a7
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a8 + s
	m.StepsLeft = j
	return 0
aj:
	a7 = -2
	goto ak
al:
	a8 = a6
	goto am
}
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cb, c, aA, aB, i, cc, S, T, d, cd, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, U, aK, w, ce, f, x, cf, V, aL, cg, aM, aN, ch, W int32
	var ci, y, aO, X, aP, aQ, cj, ck, aR, cl, cm, cn, co, k, cp, Y int32
	var aS, aT, cq, aU, cr, Z, aV, aW, cs, ct, aX, aY, cu, J, aa, aZ int32
	var cv, ab, cw, q, cx, z, cy, g, A, cz, ac, a0, cA, a1, a2, cB int32
	var ad, cC, B, a3, ae, a4, a5, cD, cE, a6, cF, cG, cH, cI, l, cJ int32
	var af, a7, a8, cK, a9, cL, ag, ba, bb, cM, cN, bc, bd, cO, K, ah int32
	var be, cP, ai, cQ, r, cR, C, bf, bg, aj, bh, bi, bj, bk, bl, cS int32
	var bm, bn, cT, bo, cU, ak, bp, cV, bq, cW, br, cX, cY, cZ, c0, bs int32
	var bt, bu, c1, o, bv, s, L, N, bw, t, bx, c2, al, am, c3, c4 int32
	var c5, c6, c7, c8, c9, da, O, an, db, dc, by, ao, ap, D, bz, bA int32
	var dd, aq, de, df, dg, dh, di, dj, dk, dl, P, ar, u, dm, bB, E int32
	var dn, do, as, dp, Q, bC, bD, bE, bF, dq, bG, bH, dr, bI, ds, bJ int32
	var bK, dt, F, du, at, G, dv, au, bL, dw, bM, bN, dx, dy, dz, e int32
	var p, H, dA, bO, dB, av, bP, bQ, dC, dD, aw, dE, I, dF, dG, dH int32
	var R, bR, bS, dI, bT, dJ, j, bU, bV, bW, dK, dL, dM, bX, ax, dN int32
	var bY, bZ, b0, dO, dP, dQ, b1, dR, b2, b3, dS, dT, dU, dV, n, dW int32
	var dX, dY, dZ, d0, b4, b5, d1, b6, d2, b7, ay, b8, v, d3, d4, d5 int32
	var d6, d7, az, b9, d8, d9, ca, h int32
	var ea int64
	_, _, _, _ = dW, dX, dY, d9
	cb = m.G0
	c = cb - 32
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	i = aA + aB
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	S = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[41])))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = T - aB
	switch d - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	if 24 < uint32(d) {
		goto G
	}
	if 8 < uint32(d) {
		goto H
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1312)))
	if ce != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	cw = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	q = cw
i:
	if q == 0 {
		goto J
	}
	cx = 1104
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q))), uint32(cx))
	C = q
K:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = d
	if d == 0 {
		h = C
		goto a
	}
	base.MemoryCopy(m, C+8, i, d)
	h = C
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
G:
	if uint32(d) <= 513 {
		goto L
	}
	if 4294967287 <= uint32(d) {
		goto M
	}
	br = l0 + 4
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cX == T {
		goto N
	}
	bs = T
	bt = aA
O:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(bs+bt))) = uint8(bu)
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = base.I32_wrap_i64(ea)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = l0 + 24
	if L == N {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	if L != 0 {
		D = L
		goto Q
	}
	bw = N
	t = bu
R:
	m.StepsLeft = b - 1
	bx = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto S
	}
	by = bw
	ao = t
	ap = bx
T:
	if ao != 0 {
		goto U
	}
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	D = ap
Q:
	bz = bv - o
	if base.B2i32(uint32(bz) < 80)|base.B2i32(uint32(bz) <= uint32(int32(uint32(bv)>>2))) == 0 {
		goto W
	}
	u = D
s:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if uint32(dm) < uint32(bB+E) {
		goto X
	}
	as = bB
Y:
	if E != 0 {
		goto Z
	}
	bG = as
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bG + E
ab:
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	bH = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u))), uint32(bH))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d + bH
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bI = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + bI
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u + bI
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25380888
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dr
	if 1073741823 <= uint32(d) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 16
	F = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1312)))
	if uint32(l2) < uint32(du) {
		goto ad
	}
	m.StepsLeft = b - 1
	dz = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	e = dz
j:
	if e != 0 {
		goto ae
	}
af:
	if e == 0 {
		goto ag
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if dD != 0 {
		goto ah
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	dW = 48
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	dY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+48)), base.Ui32(dV)))
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if uint32(dZ) < uint32(d0) {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	b5 = n + 60
	d1 = *(*int32)(unsafe.Add(a, uint32(b4)+968))
	if d1 != 0 {
		goto d
	}
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+48)))))
	d2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if b7 == -1 {
		goto ai
	}
	ay = b7
aj:
	if uint32(b6) < uint32(ay) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3485(m, b4+832, n, 5, b6, ay)
	a = m.M
	b = m.StepsLeft
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b8)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	v = e
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25380888
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch d5 - 2 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		h = v
		goto a
	}
H:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1312)))
	if cy != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	cQ = Fn3396(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	r = cQ
l:
	if r == 0 {
		goto an
	}
	cR = 1232
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(r))), uint32(cR))
	C = r
	goto K
m:
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if aK == 0 {
		goto b
	}
	h = aK
	goto a
F:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 1 < uint32((aG-49)&255) {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 9 < uint32((aH-48)&255) {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if 9 < uint32((aI-48)&255) {
		goto b
	}
	aJ = aG*100 + aH*10 + aI - 5328
	if 255 < uint32(aJ) {
		goto b
	}
	U = S + aJ<<2 + 17408
	goto m
E:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if aC < 0 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[42]))))
	if aD == 255 {
		goto b
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if aE < 0 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[42]))))
	if aF == 255 {
		goto b
	}
	U = S + aD<<8 + aF<<2
	goto m
D:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	U = S + cd<<2 + 16384
	goto m
I:
	f = w + 1448
	x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = V + 24
	if uint32(aL) <= uint32(cf) {
		goto ao
	}
	W = 2
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	aO = Fn3680(m, y)
	a = m.M
	b = m.StepsLeft
	if aO == 99 {
		goto ap
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if cl != 0 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cm+832, aO)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, _consts[43]))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ci+cn))))
	if co != 1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = Y + 8
	aT = Y + 24
	if uint32(aT) <= uint32(cp) {
		goto aq
	}
	m.StepsLeft = b - 1
	cr = Fn3680(m, k)
	a = m.M
	b = m.StepsLeft
	if cr != 99 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = Z + 8
	aW = Z + 24
	cs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cs) < uint32(aW) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	*(*int32)(unsafe.Add(a, uint32(Z))) = W | f
	ct = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = ct + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aX
	if aX != 200 {
		J = aV
		goto f
	}
	aY = aV
ar:
	aa = k
	aZ = aY
as:
	cv = *(*int32)(unsafe.Add(a, uint32(aa)+156))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(aa)+156)) = f
	ab = aZ
t:
	q = ab
	goto i
ao:
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	*(*int32)(unsafe.Add(a, uint32(V))) = f | 2
	cg = *(*int32)(unsafe.Add(a, uint32(w)+1464))
	aM = cg + 1
	*(*int32)(unsafe.Add(a, uint32(w)+1464)) = aM
	aN = V + 8
	if aM != 200 {
		q = aN
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(x)+156))
	*(*int32)(unsafe.Add(a, uint32(w)+1456)) = ch
	*(*int32)(unsafe.Add(a, uint32(x)+156)) = f
	q = aN
	goto i
f:
	ab = J
	goto t
ap:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	aP = X + 8
	aQ = X + 24
	cj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(cj) < uint32(aQ) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	*(*int32)(unsafe.Add(a, uint32(X))) = W | f
	ck = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aR = ck + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aR
	if aR != 200 {
		J = aP
		goto f
	}
	aa = y
	aZ = aP
	goto as
at:
	ab = 0
	goto t
e:
	m.StepsLeft = b - 1
	cu = Fn3396(m, l1, 44)
	a = m.M
	b = m.StepsLeft
	J = cu
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	*(*int32)(unsafe.Add(a, uint32(Y))) = W | f
	cq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = cq + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aU
	if aU == 200 {
		aY = aS
		goto ar
	}
	J = aS
	goto f
J:
	h = 0
	goto a
am:
	g = z + 1448
	A = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = ac + 40
	if uint32(a0) <= uint32(cz) {
		goto au
	}
	ad = 2
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m.StepsLeft = b - 1
	a3 = Fn3680(m, B)
	a = m.M
	b = m.StepsLeft
	if a3 == 99 {
		goto av
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if cF != 0 {
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn3483(m, cG+832, a3)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, _consts[43]))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cC+cH))))
	if cI != 1 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = af + 8
	a8 = af + 40
	if uint32(a8) <= uint32(cJ) {
		goto aw
	}
	m.StepsLeft = b - 1
	cL = Fn3680(m, l)
	a = m.M
	b = m.StepsLeft
	if cL != 99 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ba = ag + 8
	bb = ag + 40
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(cM) < uint32(bb) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad | g
	cN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = cN + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bc
	if bc != 200 {
		K = ba
		goto h
	}
	bd = ba
ax:
	ah = l
	be = bd
ay:
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+156))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(ah)+156)) = g
	ai = be
u:
	r = ai
	goto l
au:
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	*(*int32)(unsafe.Add(a, uint32(ac))) = g | 2
	cA = *(*int32)(unsafe.Add(a, uint32(z)+1464))
	a1 = cA + 1
	*(*int32)(unsafe.Add(a, uint32(z)+1464)) = a1
	a2 = ac + 8
	if a1 != 200 {
		r = a2
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A)+156))
	*(*int32)(unsafe.Add(a, uint32(z)+1456)) = cB
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = g
	r = a2
	goto l
h:
	ai = K
	goto u
av:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	a4 = ae + 8
	a5 = ae + 40
	cD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(cD) < uint32(a5) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | g
	cE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a6 = cE + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a6
	if a6 != 200 {
		K = a4
		goto h
	}
	ah = B
	be = a4
	goto ay
az:
	ai = 0
	goto u
g:
	m.StepsLeft = b - 1
	cO = Fn3396(m, l1, 43)
	a = m.M
	b = m.StepsLeft
	K = cO
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	*(*int32)(unsafe.Add(a, uint32(af))) = ad | g
	cK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a9 = cK + 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a9
	if a9 == 200 {
		bd = a7
		goto ax
	}
	K = a7
	goto h
an:
	h = 0
	goto a
L:
	if uint32(d) <= 2 {
		goto aA
	}
	if uint32(d) < 1073741823 {
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = cS + bm
	bn = 0
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, bn)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = cT - bm
	bp = bn
aB:
	h = bp
	goto a
n:
	bp = ak
	goto aB
c:
	m.StepsLeft = b - 1
	cU = Fn5977(m, l1, i, d, l2)
	a = m.M
	b = m.StepsLeft
	ak = cU
	goto n
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[44])))
	if bo != 0 {
		ak = bo
		goto n
	}
	goto c
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if d == 0 {
		goto aC
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[41])))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d == 1 {
		goto aD
	}
	if base.I32_extend8_s(aj) < 0 {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[42]))))
	if bh == 255 {
		goto c
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if bi < 0 {
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[42]))))
	if bj == 255 {
		goto c
	}
	bk = bg + bh<<8 + bj<<2
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 0 {
		goto c
	}
	ak = bl
	goto n
aD:
	bk = bg + aj<<2 + 16384
	goto aE
M:
	if l1 != 0 {
		goto aF
	}
aG:
	h = 0
	goto a
aF:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = cV + bq
	m.StepsLeft = b - 1
	Fn1069(m, l1, 129, 0)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = cW - bq
	goto aG
N:
	m.StepsLeft = b - 1
	cY = Fn1105(m, br, 1)
	a = m.M
	b = m.StepsLeft
	if cY != 0 {
		cZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		c0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		bs = c0
		bt = cZ
		goto O
	}
	h = 0
	goto a
P:
	bw = L
	t = o
	goto R
S:
	if s&1 == 0 {
		goto aH
	}
	al = 0
	am = s & -2
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+112))
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+172)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+112))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+968))
	if c7 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3511(m, c3+832)
	a = m.M
	b = m.StepsLeft
	switch al {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+73)) = uint8(c2)
	h = 0
	goto a
aL:
	if an == 0 {
		h = al
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	by = dc
	ao = db
	ap = an
	goto T
v:
	goto aL
o:
	an = 0
	goto v
p:
	if O != 0 {
		an = O
		goto v
	}
	if am == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn6684(m, am)
	a = m.M
	b = m.StepsLeft
	goto o
aI:
	m.StepsLeft = b - 1
	da = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	O = da
	goto p
aK:
	m.StepsLeft = b - 1
	c9 = Fn1064(m, al, t)
	a = m.M
	b = m.StepsLeft
	O = c9
	goto p
aJ:
	m.StepsLeft = b - 1
	c8 = Fn1063(m, t, 1)
	a = m.M
	b = m.StepsLeft
	O = c8
	goto p
U:
	base.MemoryCopy(m, ap, by, ao)
	goto V
W:
	m.StepsLeft = b - 1
	bA = Fn1064(m, D, o)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		u = bA
		goto s
	}
	if s&1 == 0 {
		goto aM
	}
	aq = s & -2
	de = *(*int32)(unsafe.Add(a, uint32(aq)+112))
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df+172)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+112))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+968))
	if di != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3511(m, de+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
aM:
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+73)) = uint8(dd)
	goto w
aQ:
	if ar != 0 {
		u = ar
		goto s
	}
	goto w
x:
	goto aQ
q:
	ar = 0
	goto x
r:
	if P != 0 {
		ar = P
		goto x
	}
	if aq == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn6684(m, aq)
	a = m.M
	b = m.StepsLeft
	goto q
aN:
	m.StepsLeft = b - 1
	dl = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	P = dl
	goto r
aP:
	m.StepsLeft = b - 1
	dk = Fn1064(m, D, o)
	a = m.M
	b = m.StepsLeft
	P = dk
	goto r
aO:
	m.StepsLeft = b - 1
	dj = Fn1063(m, o, 1)
	a = m.M
	b = m.StepsLeft
	P = dj
	goto r
X:
	m.StepsLeft = b - 1
	dn = Fn1105(m, br, E)
	a = m.M
	b = m.StepsLeft
	if dn == 0 {
		goto ab
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = do
	goto Y
Z:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = dp + as
	bC = Q + E
	bD = Q + 1
	if uint32(bD) < uint32(bC) {
		goto aR
	}
	bE = bD
aS:
	bF = bE - Q
	if bF != 0 {
		goto aT
	}
aU:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bG = dq
	goto aa
aR:
	bE = bC
	goto aS
aT:
	base.MemoryFill(m, Q, int32(0), bF)
	goto aU
ac:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = ds + bJ
	bK = 0
	m.StepsLeft = b - 1
	Fn11038(m, l1, 129, bK, bJ)
	a = m.M
	b = m.StepsLeft
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = dt - 1
	v = bK
	goto k
ad:
	at = F + 1448
	G = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	dv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	bL = au + 24
	if !(uint32(bL) <= uint32(dv)) {
		m.StepsLeft = b - 1
		dy = Fn3395(m, l1, 2, 44, 16, at)
		a = m.M
		b = m.StepsLeft
		e = dy
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	*(*int32)(unsafe.Add(a, uint32(au))) = at | 2
	dw = *(*int32)(unsafe.Add(a, uint32(F)+1464))
	bM = dw + 1
	*(*int32)(unsafe.Add(a, uint32(F)+1464)) = bM
	bN = au + 8
	if bM != 200 {
		e = bN
		goto j
	}
	dx = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(F)+1456)) = dx
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = at
	e = bN
	goto j
aV:
	m.StepsLeft = b - 1
	Fn6691(m, 8467171)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	p = *(*int32)(unsafe.Add(a, uint32(c+28)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	dA = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dA|base.B2i32(bO != 1) == 0 {
		goto aW
	}
	if bO == 3 {
		goto aX
	}
	bP = 1040
aY:
	bQ = bP
aZ:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(bQ))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dC
	goto af
aW:
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	av = Fn1061(m, H)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto aV
	}
	if H != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	bQ = 1040
	goto aZ
a0:
	base.MemoryCopy(m, av, dB, H)
	goto a1
aX:
	bP = 5136
	goto aY
ag:
	v = 0
	goto k
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	switch dE - 2 {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
		goto d
	}
y:
	dS = 1040
	dT = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(dS))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	v = dT
	goto k
a3:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bU = j + 868
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+872))
	dK = *(*int32)(unsafe.Add(a, uint32(j)+876))
	if bW == dK {
		goto a4
	}
	bX = bW
a5:
	ax = bX + 1
	*(*int32)(unsafe.Add(a, uint32(j)+872)) = ax
	if ax != 0 {
		goto a6
	}
	b2 = 0
	m.StepsLeft = b - 1
	Fn10874(m, b2, b2)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	dF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	dH = m.G0
	R = dH - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dF
	bR = R + 12
	m.StepsLeft = b - 1
	bS = Fn3682(m, I+40, bR, bR)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto z
	}
	dI = *(*int32)(unsafe.Add(a, uint32(I)+64))
	bT = dI + dG
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = bT
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+148))
	if uint32(bT) <= uint32(dJ<<3) {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3683(m, I)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = R + 16
	if bS == 0 {
		goto y
	}
	goto d
A:
	if b3 != 0 {
		goto d
	}
	goto y
a4:
	m.StepsLeft = b - 1
	dL = Fn2418(m, bU, 1)
	a = m.M
	b = m.StepsLeft
	if dL != 0 {
		dM = *(*int32)(unsafe.Add(a, uint32(j)+872))
		bX = dM
		goto a5
	}
	b3 = 0
	goto A
a6:
	dN = *(*int32)(unsafe.Add(a, uint32(bU)))
	bY = dN + ax<<3
	bZ = 8
	b0 = bV - bZ
	*(*int32)(unsafe.Add(a, uint32(bY-4))) = b0
	*(*int32)(unsafe.Add(a, uint32(bY-bZ))) = e
	dO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b0)))))
	if 1 < uint32(dO) {
		goto B
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bV-4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+64))
	b1 = dP + dQ + 8
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = b1
	dR = *(*int32)(unsafe.Add(a, uint32(j)+148))
	if uint32(b1) <= uint32(dR<<3) {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3683(m, j)
	a = m.M
	b = m.StepsLeft
B:
	b3 = 1
	goto A
ai:
	ay = d2
	goto aj
C:
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	h = v
	goto a
al:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = d7 - 8
	b9 = 1
	d8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(az))), base.Ui32(b9)))
	if d8 != b9 {
		h = v
		goto a
	}
	d9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)))))
	ca = az
	goto C
ak:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ca = d6
	goto C
}
func Fn5182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bn, b, bo, af, ag, ah, h, bp, g, ai, aj, bq, ak, D, al, E int32
	var am, br, F, bs, an, bt, bu, bv, ao, bw, ap, bx, aq, G, ar, as int32
	var n, at, by, r, bz, bA, bB, au, bC, bD, bE, av, bF, H, I, bG int32
	var J, s, i, d, aw, bH, t, ax, K, ay, az, L, aA, aB, N, j int32
	var O, bI, bJ, P, u, aC, bK, v, aD, w, aE, x, Q, aF, bL, bM int32
	var R, bN, bO, aG, aH, aI, aJ, S, aK, aL, bP, bQ, aM, bR, bS, bT int32
	var bU, bV, bW, bX, aN, bY, o, bZ, b0, T, b1, b2, b3, b4, U, b5 int32
	var b6, aO, aP, b7, b8, b9, aQ, aR, aS, ca, cb, cc, aT, cd, ce, aU int32
	var cf, V, p, k, e, aV, cg, y, aW, W, aX, aY, X, aZ, a0, Y int32
	var l, Z, ch, ci, aa, z, a1, cj, A, a2, B, a3, C, ab, a4, ck int32
	var cl, ac, cm, cn, a5, a6, a7, a8, ad, a9, co, cp, ba, bb, cq, bc int32
	var cr, q, cs, ct, cu, bd, cv, cw, cx, cy, cz, be, cA, cB, bf, cC int32
	var cD, cE, cF, bg, f, cG, cH int32
	var bh, bi, cI, cJ, bj, cK, ae, bk, bl, bm, cL, cM, cN, cO, cP, cQ int64
	var cR int64
	_, _ = bq, bx
	bn = m.G0
	b = bn - 192
	m.G0 = b
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = af
	ag = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bo
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = ah & -2
	bp = *(*int32)(unsafe.Add(a, uint32(af)+12))
	g = *(*int32)(unsafe.Add(a, uint32(bp-4)))
	if 500001 <= uint32(g) {
		goto s
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l3)))
	if bh&-4294967296 != -498216206336 {
		goto t
	}
	E = base.I32_wrap_i64(bh)
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	F = *(*int32)(unsafe.Add(a, uint32(br)))
	if base.B2i32(F == 25515568)|base.B2i32(F == 25515592) != 0 {
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if bs&48 == 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if ao == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	if bw != 0 {
		goto f
	}
j:
	ap = 0
	bx = base.B2i32(h == 134)
	if h == 134 {
		goto v
	}
	aq = -3
w:
	m.StepsLeft = c - 1
	G = Fn6416(m, l0, aq, l3, 25355324)
	a = m.M
	c = m.StepsLeft
	if G == 0 {
		f = ap
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	if h == 134 {
		goto x
	}
	ar = 12
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, ar, b+16, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, G)
	a = m.M
	c = m.StepsLeft
	f = ap
a:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	m.G0 = b + 192
	m.StepsLeft = c
	return f
s:
	if h == 134 {
		goto z
	}
	ai = 99
A:
	m.StepsLeft = c - 1
	Fn11038(m, l0, ai, 0, 1)
	a = m.M
	c = m.StepsLeft
	f = 0
	goto a
z:
	ai = 98
	goto A
t:
	aj = 0
	bq = base.B2i32(h == 134)
	if h == 134 {
		goto B
	}
	ak = -3
C:
	m.StepsLeft = c - 1
	D = Fn6416(m, l0, ak, l3, 25355324)
	a = m.M
	c = m.StepsLeft
	if D == 0 {
		f = aj
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	if h == 134 {
		goto D
	}
	al = 12
E:
	m.StepsLeft = c - 1
	Fn11038(m, l0, al, b+32, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, D)
	a = m.M
	c = m.StepsLeft
	f = aj
	goto a
B:
	ak = -4
	goto C
D:
	al = 14
	goto E
f:
	as = b + 188
	if h == 134 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 76
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 | 1
	s = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	i = g + 2
	if 7 <= uint32(g) {
		goto G
	}
	aG = s
	aH = J
H:
	aI = 3
	aJ = aG + aH<<(uint(aI)%32)
	S = aJ
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(S))) = -523986010112
	aK = S + 8
	if uint32(aK) < uint32(aJ+i<<(uint(aI)%32)) {
		S = aK
		goto I
	}
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	bP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP + i
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aM = bQ + 16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	m.StepsLeft = c - 1
	bR = Fn1145(m, l0, as, g, aM)
	a = m.M
	c = m.StepsLeft
	if bR == aL {
		goto g
	}
	if ah&253 != 125 {
		goto h
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	if bj&-4294967296 != -498216206336 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+56)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+864))
	if bV != base.I32_wrap_i64(bj) {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bX != 0 {
		goto J
	}
	aN = 8637704
K:
	m.StepsLeft = c - 1
	bY = Fn1410(m, l0, aN, l6)
	a = m.M
	c = m.StepsLeft
	if bY != 0 {
		goto k
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8637672
	cd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
	aU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aU == s {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, aU)
	a = m.M
	c = m.StepsLeft
b:
	f = 0
	goto a
u:
	an = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+132))
	m.StepsLeft = c - 1
	bv = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, an, E)
	a = m.M
	c = m.StepsLeft
	if bv == 0 {
		goto j
	}
	goto f
v:
	aq = -4
	goto w
x:
	ar = 14
	goto y
e:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 76
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 | 1
	p = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cf
	k = g + 3
	if 6 <= uint32(g) {
		goto L
	}
	a5 = p
	a6 = V
M:
	a7 = 3
	a8 = a5 + a6<<(uint(a7)%32)
	ad = a8
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(ad))) = -523986010112
	a9 = ad + 8
	if uint32(a9) < uint32(a8+k<<(uint(a7)%32)) {
		ad = a9
		goto N
	}
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(co)
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp + k
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = -506806140923
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	bb = ba + 16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bb
	m.StepsLeft = c - 1
	cq = Fn1145(m, l0, as, g, bb)
	a = m.M
	c = m.StepsLeft
	if cq == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr
	q = b + 56
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(cs-16))) = cO
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	cu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(ct+cu<<3))) = cP
	m.StepsLeft = c - 1
	bd = Fn5158(m, l0, q, bc)
	a = m.M
	c = m.StepsLeft
	if bd != 0 {
		goto O
	}
P:
	if bd == 0 {
		goto Q
	}
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = cR | -498216206336
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8637672
	cy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	be = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if p != be {
		goto R
	}
S:
	f = 1
	goto a
F:
	bi = *(*int64)(unsafe.Add(a, uint32(l3)))
	if bi&-4294967296 != -498216206336 {
		goto c
	}
	n = base.I32_wrap_i64(bi)
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	r = *(*int32)(unsafe.Add(a, uint32(by)))
	if base.B2i32(r != 25515568)&base.B2i32(r != 25515592) == 0 {
		goto T
	}
	if r == 25455664 {
		goto U
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if bB&48 == 0 {
		goto V
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if av == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(av)+32))
	if bF != 0 {
		goto e
	}
c:
	H = 0
	m.StepsLeft = c - 1
	I = Fn6416(m, l0, 1, l3, 25355324)
	a = m.M
	c = m.StepsLeft
	if I == H {
		f = H
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	m.StepsLeft = c - 1
	Fn11038(m, l0, 14, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, I)
	a = m.M
	c = m.StepsLeft
	f = H
	goto a
T:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(n+17))))
	if bz&1 != 0 {
		goto e
	}
	goto c
U:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if bA&1 != 0 {
		goto e
	}
	goto c
V:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+136))
	m.StepsLeft = c - 1
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, au, n)
	a = m.M
	c = m.StepsLeft
	if bE == 0 {
		goto c
	}
	goto e
G:
	d = b + 88
	aw = b + 112
	if i == 1 {
		goto W
	}
X:
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = 1
	if i == ax {
		goto Y
	}
	L = i + t
	if base.B2i32(uint32(L) < uint32(i))|base.B2i32(134217727 < uint32(L)) != 0 {
		N = 0
		goto m
	}
	aA = 1
	aB = 3
	N = int32(uint32(aA<<(uint(0-base.I32_clz(L<<(uint(aB)%32)-aA))%32)) >> (uint(aB) % 32))
m:
	j = N
n:
	if j == 0 {
		goto Z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bJ != aw {
		goto aa
	}
	P = j
ab:
	m.StepsLeft = c - 1
	u = Fn163(m, d, P)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto ac
	}
ad:
	R = base.B2i32(u != 0)
o:
	if R == 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aG = bO
	aH = bN
	goto H
aa:
	m.StepsLeft = c - 1
	w = Fn163(m, d, j)
	a = m.M
	c = m.StepsLeft
	if w != 0 {
		goto ae
	}
af:
	R = base.B2i32(w != 0)
	goto o
W:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bH == aw {
		P = 16
		goto ab
	}
	goto X
Y:
	if t == 0 {
		N = ax
		goto m
	}
	if 134217727 < uint32(t) {
		j = 0
		goto n
	}
	K = 1
	ay = t << (uint(K) % 32)
	az = ay << 3
	j = base.B2i32(7 < uint32(K<<(uint(0-base.I32_clz(az-K))%32)-az)) | ay
	goto n
Z:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O&1 != 0 {
		goto ag
	}
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+74)) = uint8(bI)
ah:
	R = 0
	goto o
ag:
	m.StepsLeft = c - 1
	Fn6732(m, O&-2)
	a = m.M
	c = m.StepsLeft
	goto ah
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = 0
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aD = v + aC
	if !(uint32(aD) < uint32(aC+bK<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		goto ad
	}
	cI = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(v+u))) = cI
	v = v + 8
	goto ai
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = 0
	Q = aE
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aF = x + aE
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(aF) < uint32(Q+bL<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, Q)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
		goto af
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(x+w))) = cJ
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = x + 8
	Q = bM
	goto aj
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8637672
	cb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s != aT {
		goto ak
	}
al:
	f = 1
	goto a
h:
	o = b + 56
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(bZ-16))) = cK
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b0-8))) = ae
	if ae&-4294967296 != -498216206336 {
		goto i
	}
	T = base.I32_wrap_i64(ae)
	b1 = *(*int32)(unsafe.Add(a, uint32(T)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+6)))
	if b4&2 == 0 {
		goto i
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	if bk&-4294967296 != -498216206336 {
		goto d
	}
	U = base.I32_wrap_i64(bk)
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aO = *(*int32)(unsafe.Add(a, uint32(b6)))
	if base.B2i32(aO != 25515568)&base.B2i32(aO != 25515592) != 0 {
		goto d
	}
	bl = *(*int64)(unsafe.Add(a, uint32(U+16)))
	if bl&96 != 0 {
		goto d
	}
	aP = base.I32_wrap_i64(bl)
	if aP&128|base.B2i32(aP&7 == 6) != 0 {
		goto d
	}
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(U+32))))
	if bm == 0 {
		goto d
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bm))+8)))
	if b7&14 == 0 {
		goto i
	}
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	b9 = *(*int32)(unsafe.Add(a, uint32(T+56)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)+840))
	if aQ != 0 {
		goto am
	}
	aR = T
an:
	*(*int64)(unsafe.Add(a, uint32(b8-8))) = base.I64_extend_i32_u(aR) | -498216206336
i:
	m.StepsLeft = c - 1
	aS = Fn5155(m, l0, o, 0, 0)
	a = m.M
	c = m.StepsLeft
	if aS != 0 {
		goto ao
	}
ap:
	if aS == 0 {
		goto g
	}
	goto k
J:
	aN = bW
	goto K
am:
	aR = aQ
	goto an
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	cL = *(*int64)(unsafe.Add(a, uint32(ca-16)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = cL
	goto ap
ak:
	m.StepsLeft = c - 1
	Fn1062(m, aT)
	a = m.M
	c = m.StepsLeft
	goto al
Q:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8637672
	cE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	bg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bg == p {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, bg)
	a = m.M
	c = m.StepsLeft
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8637672
	cA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	bf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bf == p {
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, bf)
	a = m.M
	c = m.StepsLeft
	goto b
L:
	e = b + 88
	aV = b + 112
	if k == 1 {
		goto aq
	}
ar:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = 1
	if k == aW {
		goto as
	}
	X = k + y
	if base.B2i32(uint32(X) < uint32(k))|base.B2i32(134217727 < uint32(X)) != 0 {
		Y = 0
		goto p
	}
	aZ = 1
	a0 = 3
	Y = int32(uint32(aZ<<(uint(0-base.I32_clz(X<<(uint(a0)%32)-aZ))%32)) >> (uint(a0) % 32))
p:
	l = Y
q:
	if l == 0 {
		goto at
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ci != aV {
		goto au
	}
	aa = l
av:
	m.StepsLeft = c - 1
	z = Fn163(m, e, aa)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto aw
	}
ax:
	ac = base.B2i32(z != 0)
r:
	if ac == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a5 = cn
	a6 = cm
	goto M
au:
	m.StepsLeft = c - 1
	B = Fn163(m, e, l)
	a = m.M
	c = m.StepsLeft
	if B != 0 {
		goto ay
	}
az:
	ac = base.B2i32(B != 0)
	goto r
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cg == aV {
		aa = 16
		goto av
	}
	goto ar
as:
	if y == 0 {
		Y = aW
		goto p
	}
	if 134217727 < uint32(y) {
		l = 0
		goto q
	}
	W = 1
	aX = y << (uint(W) % 32)
	aY = aX << 3
	l = base.B2i32(7 < uint32(W<<(uint(0-base.I32_clz(aY-W))%32)-aY)) | aX
	goto q
at:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z&1 != 0 {
		goto aA
	}
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+74)) = uint8(ch)
aB:
	ac = 0
	goto r
aA:
	m.StepsLeft = c - 1
	Fn6732(m, Z&-2)
	a = m.M
	c = m.StepsLeft
	goto aB
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = 0
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a2 = A + a1
	if !(uint32(a2) < uint32(a1+cj<<3)) {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
		goto ax
	}
	cM = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(A+z))) = cM
	A = A + 8
	goto aC
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = 0
	ab = a3
aD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a4 = C + a3
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(uint32(a4) < uint32(ab+ck<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, ab)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
		goto az
	}
	cN = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(C+B))) = cN
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = C + 8
	ab = cl
	goto aD
O:
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	cQ = *(*int64)(unsafe.Add(a, uint32(cv-16)))
	*(*uint32)(unsafe.Add(a, uint32(b+52))) = uint32(cQ)
	goto P
R:
	m.StepsLeft = c - 1
	Fn1062(m, be)
	a = m.M
	c = m.StepsLeft
	goto S
}
func Fn5376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, i, K, j, c0, a7, a8, c1, a9, g, c2, ba, bb, c3, z, c4 int32
	var ak, A, c5, al, bc, bd, c6, be, bf, c7, c8, c9, c, da, db, bg int32
	var L, t, dc, bh, bi, dd, bj, bk, de, bl, bm, bn, am, bo, k, an int32
	var bp, ao, bq, br, df, ap, aq, dg, ar, as, dh, at, au, bs, N, O int32
	var P, bt, di, dj, av, dk, dl, aw, ax, bu, ay, dm, dn, do, p, bv int32
	var bw, dp, bx, by, dq, B, dr, az, C, ds, aA, bz, bA, dt, bB, bC int32
	var du, dv, dw, d, dx, dy, bD, Q, u, dz, bE, bF, dA, bG, bH, dB int32
	var bI, bJ, bK, aB, bL, l, R, bM, aC, S, h, dC, aD, v, aE, dD int32
	var T, aF, U, bN, dE, aG, bO, aH, V, bP, bQ, W, bR, D, dF, dG int32
	var bS, bT, bU, dH, dI, bV, aI, bW, bX, bY, dJ, dK, bZ, b0, dL, dM int32
	var b1, b2, E, dN, b3, b4, dO, F, dP, aJ, G, dQ, aK, b5, b6, dR int32
	var b7, b8, dS, dT, dU, e, dV, dW, b9, X, w, dX, ca, cb, dY, cc int32
	var cd, dZ, ce, cf, cg, aL, ch, n, ci, cj, aM, q, ck, aN, Y, d0 int32
	var d1, aO, r, cl, d2, aP, cm, Z, aQ, cn, aR, aa, s, ab, aS, co int32
	var cp, cq, d3, aT, cr, aU, aV, cs, ac, ct, ad, aW, cu, ae, d4, d5 int32
	var cv, cw, d6, d7, cx, cy, d8, d9, aX, cz, ea, eb, aY, cA, cB, cC int32
	var af, aZ, cD, ec, ed, cE, cF, ag, cG, ee, cH, cI, cJ, ah, ai, ef int32
	var cK, cL, eg, H, eh, a0, I, ei, a1, cM, cN, ej, cO, cP, ek, el int32
	var em, f, en, eo, cQ, aj, x, ep, cR, cS, eq, cT, cU, er, cV, cW int32
	var cX, a2, cY, o, cZ, es, a3, a4, a5, a6, y int32
	_ = dM
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if i == 0 {
		y = J
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if j == 0 {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = 8
	a8 = c0 & a7
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	a9 = c1 & a7
	if a9 == 0 {
		goto t
	}
	if a8 != 0 {
		goto u
	}
	p = j
	bv = l2
v:
	bw = 0
	if 32769 <= uint32(p) {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1313)))
	if uint32(bw) < uint32(dr) {
		goto x
	}
	m.StepsLeft = b - 1
	dw = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = dw
c:
	if d != 0 {
		goto y
	}
z:
	bL = 0
A:
	l = bL
d:
	if l == 0 {
		y = bw
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a9 != 0 {
		goto B
	}
	bM = l2
C:
	aC = *(*int32)(unsafe.Add(a, uint32(bM)))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if uint32(S) < uint32(p) {
		goto D
	}
	h = p
E:
	if uint32(R) < uint32(h) {
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(R) < 3 {
		goto F
	}
	aD = dC
G:
	if aD != 0 {
		goto H
	}
	v = 4
I:
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	dD = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if uint32(T) < 3 {
		goto J
	}
	aF = dD
K:
	if aF != 0 {
		goto L
	}
	U = 4
M:
	if S == 0 {
		goto o
	}
	bN = h << 2
	if bN != 0 {
		goto N
	}
O:
	aH = h - 1
	V = v
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bP - 1
	if bP != 0 {
		goto Q
	}
	if aH != 0 {
		aH = aH - 1
		V = V + 4
		goto P
	}
Q:
	if uint32(T) < uint32(h) {
		goto b
	}
	bQ = 0
	if h != 1 {
		goto R
	}
	bW = bQ
S:
	bX = bW << 2
	bY = v + bX
	dJ = *(*int32)(unsafe.Add(a, uint32(bX+U)))
	dK = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = dJ & (dK ^ -1)
o:
	if T != R {
		goto T
	}
	if h == T {
		goto p
	}
	bZ = (R - h) << 2
	if bZ == 0 {
		goto p
	}
	b0 = h << 2
	base.MemoryCopy(m, v+b0, b0+U, bZ)
p:
	m.StepsLeft = b - 1
	dL = Fn5355(m, l0, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return dL
b:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8618879
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return y
s:
	m.StepsLeft = b
	return K
u:
	dM = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto X
	}
	b1 = J
Y:
	b2 = 0
	E = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if 32769 <= uint32(E) {
		goto Z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1313)))
	if uint32(b2) < uint32(dP) {
		goto aa
	}
	m.StepsLeft = b - 1
	dU = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = dU
e:
	if e != 0 {
		goto ab
	}
ac:
	ch = 0
ad:
	n = ch
f:
	if n == 0 {
		y = b2
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(i) < uint32(j) {
		goto ae
	}
	cj = l1
af:
	aM = *(*int32)(unsafe.Add(a, uint32(cj)))
	q = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if ci != q {
		goto V
	}
	if uint32(i) < uint32(j) {
		goto ag
	}
	ck = l2
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(ck)))
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(ci) < 3 {
		goto ai
	}
	aO = d1
aj:
	if aO != 0 {
		goto ak
	}
	r = 4
al:
	if q == 0 {
		goto q
	}
	cl = q << 2
	if cl != 0 {
		goto am
	}
an:
	Z = r
	aQ = q - 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = cn - 1
	if cn != 0 {
		goto q
	}
	if aQ != 0 {
		Z = Z + 4
		aQ = aQ - 1
		goto ao
	}
q:
	if uint32(q) < uint32(Y) {
		goto b
	}
	if Y != 0 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if a8 != 0 {
		goto ar
	}
	if uint32(j) < uint32(i) {
		goto as
	}
	g = i
at:
	if 32769 <= uint32(g) {
		goto au
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1313)))
	if 0 < uint32(c4) {
		goto av
	}
	m.StepsLeft = b - 1
	c9 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = c9
g:
	if c != 0 {
		goto aw
	}
ax:
	bo = 0
ay:
	k = bo
h:
	if k == 0 {
		y = 0
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if uint32(bp) < uint32(g) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if uint32(bq) < uint32(g) {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if g != br {
		goto W
	}
	df = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(bp) < 3 {
		goto az
	}
	ap = df
aA:
	if ap != 0 {
		goto aB
	}
	aq = 4
aC:
	dg = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(bq) < 3 {
		goto aD
	}
	ar = dg
aE:
	if ar != 0 {
		goto aF
	}
	as = 4
aG:
	dh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(br) < 3 {
		goto aH
	}
	at = dh
aI:
	if at != 0 {
		goto aJ
	}
	au = 4
aK:
	bs = 0
	if g != 1 {
		goto aL
	}
	bu = bs
aM:
	ay = bu << 2
	dm = *(*int32)(unsafe.Add(a, uint32(ay+aq)))
	dn = *(*int32)(unsafe.Add(a, uint32(ay+as)))
	*(*int32)(unsafe.Add(a, uint32(au+ay))) = dm & dn
aN:
	m.StepsLeft = b - 1
	do = Fn5355(m, l0, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return do
ar:
	p = i
	bv = l1
	goto v
as:
	g = j
	goto at
au:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c2 + ba
	bb = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bb)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c3 - ba
	k = bb
	goto h
av:
	ak = z + 1424
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = al + 24
	if !(uint32(bc) <= uint32(c5)) {
		m.StepsLeft = b - 1
		c8 = Fn3395(m, l0, 1, 42, 16, ak)
		a = m.M
		b = m.StepsLeft
		c = c8
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | bd
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+1440))
	be = c6 + bd
	*(*int32)(unsafe.Add(a, uint32(z)+1440)) = be
	bf = al + 8
	if be != 200 {
		c = bf
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+156))
	*(*int32)(unsafe.Add(a, uint32(z)+1432)) = c7
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = ak
	c = bf
	goto g
aw:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	da = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(da))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if uint32(g) < 3 {
		bo = c
		goto ay
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bg = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	L = (g<<2 + 7) & 524280
	if base.B2i32(bg == 0)|base.B2i32(1024 < uint32(L)) != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	bi = bh + L
	if uint32(dc) < uint32(bi) {
		goto aO
	}
	bl = bh
	bm = bi
aP:
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bl
	k = c
	goto h
i:
	m.StepsLeft = b - 1
	bn = Fn3406(m, db+996, L, base.B2i32(bg != 0))
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(am))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	goto ax
aO:
	m.StepsLeft = b - 1
	dd = Fn3680(m, t)
	a = m.M
	b = m.StepsLeft
	if dd != 99 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = bj + L
	de = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(de) < uint32(bk) {
		goto i
	}
	bl = bj
	bm = bk
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	k = c
	goto h
az:
	ap = an + 8
	goto aA
aB:
	aq = ap
	goto aC
aD:
	ar = ao + 8
	goto aE
aF:
	as = ar
	goto aG
aH:
	at = k + 8
	goto aI
aJ:
	au = at
	goto aK
aL:
	N = aq
	O = as
	P = au
	bt = bs
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(N)))
	dj = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = di & dj
	av = 4
	dk = *(*int32)(unsafe.Add(a, uint32(N+av)))
	dl = *(*int32)(unsafe.Add(a, uint32(O+av)))
	*(*int32)(unsafe.Add(a, uint32(P+av))) = dk & dl
	aw = 8
	ax = bt + 2
	if g&-2 != ax {
		N = N + aw
		O = O + aw
		P = P + aw
		bt = ax
		goto aR
	}
	if g&1 == 0 {
		goto aN
	}
	bu = ax
	goto aM
w:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dp + bx
	by = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, by)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dq - bx
	l = by
	goto d
x:
	az = B + 1424
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ds = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	bz = aA + 24
	if !(uint32(bz) <= uint32(ds)) {
		m.StepsLeft = b - 1
		dv = Fn3395(m, l0, 1, 42, 16, az)
		a = m.M
		b = m.StepsLeft
		d = dv
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = az | bA
	dt = *(*int32)(unsafe.Add(a, uint32(B)+1440))
	bB = dt + bA
	*(*int32)(unsafe.Add(a, uint32(B)+1440)) = bB
	bC = aA + 8
	if bB != 200 {
		d = bC
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(C)+156))
	*(*int32)(unsafe.Add(a, uint32(B)+1432)) = du
	*(*int32)(unsafe.Add(a, uint32(C)+156)) = az
	d = bC
	goto c
y:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	dx = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(dx))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	if uint32(p) < 3 {
		bL = d
		goto A
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	Q = (p<<2 + 7) & 524280
	if base.B2i32(bD == 0)|base.B2i32(1024 < uint32(Q)) != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = bE + Q
	if uint32(dz) < uint32(bF) {
		goto aS
	}
	bI = bE
	bJ = bF
aT:
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bI
	l = d
	goto d
j:
	m.StepsLeft = b - 1
	bK = Fn3406(m, dy+996, Q, base.B2i32(bD != 0))
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(aB))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aB
	goto z
aS:
	m.StepsLeft = b - 1
	dA = Fn3680(m, u)
	a = m.M
	b = m.StepsLeft
	if dA != 99 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	bH = bG + Q
	dB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(dB) < uint32(bH) {
		goto j
	}
	bI = bG
	bJ = bH
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK
	l = d
	goto d
B:
	bM = l1
	goto C
D:
	h = S
	goto E
F:
	aD = l + 8
	goto G
H:
	v = aD
	goto I
J:
	aF = aE + 8
	goto K
L:
	U = aF
	goto M
N:
	dE = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(S) < 3 {
		goto aV
	}
	aG = dE
aW:
	if aG != 0 {
		goto aX
	}
	bO = 4
aY:
	base.MemoryCopy(m, v, bO, bN)
	goto O
aV:
	aG = aC + 8
	goto aW
aX:
	bO = aG
	goto aY
R:
	W = U
	bR = bQ
	D = v
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(W)))
	dG = *(*int32)(unsafe.Add(a, uint32(D)))
	bS = -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dF & (dG ^ bS)
	bT = 4
	bU = D + bT
	dH = *(*int32)(unsafe.Add(a, uint32(W+bT)))
	dI = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = dH & (dI ^ bS)
	bV = 8
	aI = bR + 2
	if h&-2 != aI {
		W = W + bV
		bR = aI
		D = D + bV
		goto aZ
	}
	if h&1 == 0 {
		goto o
	}
	bW = aI
	goto S
X:
	b1 = K
	goto Y
Z:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dN + b3
	b4 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, b4)
	a = m.M
	b = m.StepsLeft
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dO - b3
	n = b4
	goto f
aa:
	aJ = F + 1424
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	b5 = aK + 24
	if !(uint32(b5) <= uint32(dQ)) {
		m.StepsLeft = b - 1
		dT = Fn3395(m, l0, 1, 42, 16, aJ)
		a = m.M
		b = m.StepsLeft
		e = dT
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	b6 = 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ | b6
	dR = *(*int32)(unsafe.Add(a, uint32(F)+1440))
	b7 = dR + b6
	*(*int32)(unsafe.Add(a, uint32(F)+1440)) = b7
	b8 = aK + 8
	if b7 != 200 {
		e = b8
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(F)+1432)) = dS
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = aJ
	e = b8
	goto e
ab:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	dV = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(dV))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	if uint32(E) < 3 {
		ch = e
		goto ad
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b9 = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	X = (E<<2 + 7) & 524280
	if base.B2i32(b9 == 0)|base.B2i32(1024 < uint32(X)) != 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	cb = ca + X
	if uint32(dX) < uint32(cb) {
		goto a0
	}
	ce = ca
	cf = cb
a1:
	*(*int32)(unsafe.Add(a, uint32(w))) = cf
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ce
	n = e
	goto f
k:
	m.StepsLeft = b - 1
	cg = Fn3406(m, dW+996, X, base.B2i32(b9 != 0))
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aL
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(aL))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aL
	goto ac
a0:
	m.StepsLeft = b - 1
	dY = Fn3680(m, w)
	a = m.M
	b = m.StepsLeft
	if dY != 99 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	cd = cc + X
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(dZ) < uint32(cd) {
		goto k
	}
	ce = cc
	cf = cd
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cg
	n = e
	goto f
ae:
	cj = l2
	goto af
ag:
	ck = l1
	goto ah
ai:
	aO = n + 8
	goto aj
ak:
	r = aO
	goto al
am:
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if uint32(q) < 3 {
		goto a3
	}
	aP = d2
a4:
	if aP != 0 {
		goto a5
	}
	cm = 4
a6:
	base.MemoryCopy(m, r, cm, cl)
	goto an
a3:
	aP = aM + 8
	goto a4
a5:
	cm = aP
	goto a6
a7:
	d3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = d3 | (co - 1)
	if ab == 0 {
		goto r
	}
	aT = 0
	cr = 1
	aU = aT - ab
	if uint32(aU) <= uint32(cr) {
		goto a8
	}
	aV = aU
a9:
	cs = aV & 3
	if 4 <= uint32(aU) {
		goto ba
	}
	cA = aT
bb:
	cB = cA << 2
	cC = 4
	af = r + cB + s + cC
	aZ = cB + aa + s + cC
	cD = cs
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ed = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ec | ed
	cE = 4
	cF = cD - 1
	if cF != 0 {
		af = af + cE
		aZ = aZ + cE
		cD = cF
		goto bc
	}
r:
	ag = r
	cG = q
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	cH = ee + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cH
	if cH != 0 {
		goto be
	}
	cI = cG - 1
	if cI != 0 {
		ag = ag + 4
		cG = cI
		goto bd
	}
	cJ = 0
	ah = E & 134217727
	ai = ah + 1
	if 32769 <= uint32(ai) {
		goto bf
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1313)))
	if uint32(cJ) < uint32(eh) {
		goto bg
	}
	m.StepsLeft = b - 1
	em = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	f = em
l:
	if f != 0 {
		goto bh
	}
bi:
	cY = 0
bj:
	o = cY
m:
	if o == 0 {
		y = cJ
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(cZ) <= uint32(ah) {
		goto U
	}
	es = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cZ) < 3 {
		goto bk
	}
	a3 = es
bl:
	if a3 != 0 {
		goto bm
	}
	a4 = 4
bn:
	a5 = ah << 2
	*(*int32)(unsafe.Add(a, uint32(a4+a5))) = 1
	a6 = 0
	if base.B2i32(ah == a6)|base.B2i32(a5 == a6) == a6 {
		goto bo
	}
bp:
	y = o
	goto a
ap:
	if uint32(Y) < 3 {
		goto bq
	}
	aR = d0
br:
	if aR != 0 {
		goto bs
	}
	aa = 4
bt:
	s = 0
	ab = 1 - Y
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = r + s
	co = *(*int32)(unsafe.Add(a, uint32(s+aa)))
	if co != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = -1
	cp = 1
	cq = ab + cp
	if cq != cp {
		s = s + 4
		ab = cq
		goto bu
	}
	goto aq
bq:
	aR = aN + 8
	goto br
bs:
	aa = aR
	goto bt
a8:
	aV = cr
	goto a9
ba:
	ac = s
	ct = aT
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = r + ac
	aW = 4
	cu = ad + aW
	ae = ac + aa
	d4 = *(*int32)(unsafe.Add(a, uint32(ae+aW)))
	d5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = d4 | d5
	cv = 8
	cw = ad + cv
	d6 = *(*int32)(unsafe.Add(a, uint32(ae+cv)))
	d7 = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = d6 | d7
	cx = 12
	cy = ad + cx
	d8 = *(*int32)(unsafe.Add(a, uint32(ae+cx)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = d8 | d9
	aX = 16
	cz = ad + aX
	ea = *(*int32)(unsafe.Add(a, uint32(ae+aX)))
	eb = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ea | eb
	aY = ct + aW
	if aV&-4 != aY {
		ac = ac + aX
		ct = aY
		goto bv
	}
	if cs == 0 {
		goto r
	}
	cA = aY
	goto bb
be:
	m.StepsLeft = b
	return n
bf:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ef + cK
	cL = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, cL)
	a = m.M
	b = m.StepsLeft
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eg - cK
	o = cL
	goto m
bg:
	a0 = H + 1424
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ei = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	cM = a1 + 24
	if !(uint32(cM) <= uint32(ei)) {
		m.StepsLeft = b - 1
		el = Fn3395(m, l0, 1, 42, 16, a0)
		a = m.M
		b = m.StepsLeft
		f = el
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 | cN
	ej = *(*int32)(unsafe.Add(a, uint32(H)+1440))
	cO = ej + cN
	*(*int32)(unsafe.Add(a, uint32(H)+1440)) = cO
	cP = a1 + 8
	if cO != 200 {
		f = cP
		goto l
	}
	ek = *(*int32)(unsafe.Add(a, uint32(I)+156))
	*(*int32)(unsafe.Add(a, uint32(H)+1432)) = ek
	*(*int32)(unsafe.Add(a, uint32(I)+156)) = a0
	f = cP
	goto l
bh:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	en = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(en))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	if uint32(ai) < 3 {
		cY = f
		goto bj
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cQ = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	aj = (ai<<2 + 7) & 524280
	if base.B2i32(cQ == 0)|base.B2i32(1024 < uint32(aj)) != 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ep = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(x)))
	cS = cR + aj
	if uint32(ep) < uint32(cS) {
		goto bw
	}
	cV = cR
	cW = cS
bx:
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cV
	o = f
	goto m
n:
	m.StepsLeft = b - 1
	cX = Fn3406(m, eo+996, aj, base.B2i32(cQ != 0))
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		goto by
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a2
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(a2))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a2
	goto bi
bw:
	m.StepsLeft = b - 1
	eq = Fn3680(m, x)
	a = m.M
	b = m.StepsLeft
	if eq != 99 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	cU = cT + aj
	er = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(er) < uint32(cU) {
		goto n
	}
	cV = cT
	cW = cU
	goto bx
by:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cX
	o = f
	goto m
bk:
	a3 = o + 8
	goto bl
bm:
	a4 = a3
	goto bn
bo:
	base.MemoryFill(m, a4, int32(0), a5)
	goto bp
}
func Fn5880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bH, b, d, bI, an, bJ, t, bK, bL, bM, f, i, bN, bO, ao, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, ap, bX, aq, ar, as, bY, bZ, at, b0 int32
	var au, av, F, G, b1, g, b2, aw, H, ax, ay, az, I, b3, b4, aA int32
	var b5, b6, aB, b7, b8, b9, ca, aC, J, cb, cc, cd, aD, ce, cf, aE int32
	var e, K, cg, ch, ci, j, cj, L, aF, aG, ck, u, aH, cl, cm, cn int32
	var aI, aJ, aK, N, aL, O, aM, h, P, Q, co, k, v, R, aN, aO int32
	var aP, w, aQ, aR, S, x, cp, aS, cq, cr, aT, aU, T, aV, U, V int32
	var aW, aX, aY, cs, W, l, X, aZ, y, a0, a1, Y, z, ct, a2, cu int32
	var cv, a3, Z, a4, n, cw, a5, a6, cx, aa, a7, a8, a9, cy, ba, bb int32
	var bc, bd, be, A, bf, bg, bh, bi, bj, ab, bk, ac, bl, ad, ae, bm int32
	var cz, bn, bo, bp, bq, B, cA, br, bs, bt, bu, bv, C, bw, bx, by int32
	var bz, bA, af, bB, ag, bC, ah, ai, bD, cB, bE, o, p, cC, cD, cE int32
	var aj, cF, cG, ak int32
	var bF, cH, q, cI, cJ, cK, al, am, cL, cM, D, r, cN, s, E, bG int64
	_ = cb
	bH = m.G0
	b = bH - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	bI = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
	an = d + 2144
	m.StepsLeft = c - 1
	Fn5885(m, b+32, an, b+12)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bF = *(*int64)(unsafe.Add(a, uint32(bJ)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if t == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(bL) < 2 {
		goto g
	}
	if l6 != 0 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	if f == 0 {
		goto d
	}
	i = f & -1048576
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if bN == 0 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f-8)))
	ao = bO & -4
q:
	bP = *(*int32)(unsafe.Add(a, uint32(ao)))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP)+8))))
	if bQ != 0 {
		goto r
	}
	ap = i - -64
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+int32(uint32(f)>>6)&16380-256)))))
	aq = int32(uint32(f) >> 3)
	if int32(uint32(bX)>>(uint(aq)%32))&1 != 0 {
		goto d
	}
	ar = 1
	as = aq&131071 + ar
	bY = 0
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+int32(uint32(as)>>3)&32764-256)))))
	if int32(uint32(bZ)>>(uint(as)%32))&ar == bY {
		goto d
	}
	at = 7
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	au = *(*int32)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[36])))
	if uint32(at) <= uint32(au) {
		goto s
	}
	av = au
t:
	F = f | av
	G = 0
	b1 = m.G0
	g = b1 - 16
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(G)
	b2 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b2+172)))
	if aw != 0 {
		goto u
	}
	az = G
v:
	I = F & -1048576
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if b3 == 0 {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(F&-8-8)))
	aA = b4 & -4
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	if b6 != 1 {
		goto y
	}
	aC = az
z:
	if aC == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if J == 0 {
		goto h
	}
	cb = 8
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+8))))
	cd = cc - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(J)+8)), uint32(cd))
h:
	m.G0 = g + 16
d:
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = ce
i:
	m.G0 = b + 80
	m.StepsLeft = c
	return ak
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	aE = b + 12
	m.StepsLeft = c - 1
	e = Fn3396(m, l0, 29)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cg = *(*int32)(unsafe.Add(a, uint32(b+60)))
	ch = *(*int32)(unsafe.Add(a, uint32(b+72)))
	ci = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	j = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aE)))
	L = *(*int32)(unsafe.Add(a, uint32(cj)))
	aF = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(L))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ch
	aG = K | cg<<6 | 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aG
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(ck+5))))
	if j == aF {
		O = u
		goto j
	}
	aH = K&15 - 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cl&8 != 0 {
		goto A
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j+aH<<2)+44))
	aI = cn
B:
	aJ = int32(uint32(aI) >> 8)
	if aJ == 16777215 {
		O = u
		goto j
	}
	aK = aJ + 1
	if uint32(u) < uint32(aK) {
		goto C
	}
	N = u
D:
	if 1023 <= uint32(N) {
		goto E
	}
	aL = N
F:
	O = aL
j:
	aM = O<<11 | aG
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aM
	if K != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	if base.B2i32(h == 25358736)|base.B2i32(h == 25498992)|(base.B2i32(h == 25455664)|base.B2i32(h == 25380952))|base.B2i32(h == 25457472)|base.B2i32(uint32(h) < 25512032)&base.B2i32(25511696 <= uint32(h)) == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aM | 2097152
f:
	if e != 0 {
		goto G
	}
H:
	aj = 0
k:
	cF = *(*int32)(unsafe.Add(a, uint32(b)))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	ak = aj
	goto i
n:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(bM)
	goto o
p:
	ao = i + 32
	goto q
r:
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bR)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU<<2)+uint32(_consts[36])))
	m.StepsLeft = c - 1
	Fn3508(m, bT, f, bV)
	a = m.M
	c = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = bW
	goto i
s:
	av = at
	goto t
u:
	H = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	if H != 0 {
		goto I
	}
J:
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ay)
	az = ay
	goto v
I:
	ax = 0
	m.StepsLeft = c - 1
	Fn1154(m, H, 8495374, ax, g+8, 31, ax)
	a = m.M
	c = m.StepsLeft
	goto J
K:
	aD = 0
	m.StepsLeft = c - 1
	Fn10874(m, aD, aD)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aA = I + 32
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)+3444))
	if b7 == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aB)+3440))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.StepsLeft = c - 1
	Fn3524(m, b9, F)
	a = m.M
	c = m.StepsLeft
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	aC = ca
	goto z
A:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(j+aH<<1)+36)))
	aI = cm
	goto B
C:
	N = aK
	goto D
E:
	aL = 1023
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	co = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cH = *(*int64)(unsafe.Add(a, uint32(co)+4048))
	if cH != bF {
		goto L
	}
M:
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(k) < 2 {
		goto a
	}
	v = d + 2160
	q = *(*int64)(unsafe.Add(a, uint32(d)+2160))
	R = *(*int32)(unsafe.Add(a, uint32(d)+2168))
	if R != 0 {
		goto N
	}
	B = k
	bG = q
O:
	m.StepsLeft = c - 1
	cA = Fn3768(m, v, int32(1)<<(uint(32-base.I32_wrap_i64(bG)&255)%32))
	a = m.M
	c = m.StepsLeft
	if cA == 2 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2160)))
	bs = 32 - br
	bt = *(*int32)(unsafe.Add(a, uint32(d)+2168))
	bu = int32(uint32(B) >> (uint(br) % 32))
	bv = 2
	C = bt + bu<<(uint(bv)%32)
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bw) < uint32(bv) {
		goto P
	}
	by = -1
	bz = bw
	bA = C
	af = 1
	bB = bu
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz | ag
	bC = *(*int32)(unsafe.Add(a, uint32(d)+2168))
	ah = (af + bB) & int32(int64(by<<(uint(bs)%32))^int64(by))
	ai = bC + ah<<2
	bD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(ag) < uint32(bD) {
		bz = bD
		bA = ai
		af = af + ag
		bB = ah
		goto Q
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bE = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC + int32(1)<<(uint(32-cB)%32)<<(uint(bE)%32) + ah<<(uint(bE)%32)
	o = ai
	p = B
e:
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	cC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cC))) = e
	cD = *(*int32)(unsafe.Add(a, uint32(d)+2172))
	*(*int32)(unsafe.Add(a, uint32(d)+2172)) = cD + 1
R:
	if l6 == 0 {
		aj = e
		goto k
	}
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(cE)
	aj = e
	goto k
L:
	m.StepsLeft = c - 1
	Fn5885(m, b+32, an, aE)
	a = m.M
	c = m.StepsLeft
	goto M
a:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto H
N:
	aN = base.I32_wrap_i64(q) & 255
	aO = int32(uint32(k) >> (uint(aN) % 32))
	aP = 2
	w = R + aO<<(uint(aP)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	aQ = 32 - aN
	aR = w + int32(1)<<(uint(aQ)%32)<<(uint(aP)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S == 0 {
		goto S
	}
	if S&-2 != k {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(aR)))
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if P != cp {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if base.B2i32(l2 != int32(uint32(aS)>>6)&31)|base.B2i32(l4 != aS&15) != 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if Q != cq {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if l5 != cr {
		goto b
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	s = cJ
	E = q
l:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	if base.I32_wrap_i64(s) != 0 {
		goto T
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(bq) <= 1 {
		goto a
	}
	B = bq
	bG = E
	goto O
S:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	s = cI
	E = q
	goto l
b:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aT)
	aU = -1
	cK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	T = 1
	aV = w
	U = S
	V = R
	aW = aT
	aX = aO
	al = cK
	am = q
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aY = b - -64
	if aW != 0 {
		W = aY
		l = V
		D = al
		r = am
		X = 1
		goto m
	}
	if U == 1 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = U | 1
	cM = *(*int64)(unsafe.Add(a, uint32(d)+2160))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+2168))
	W = b + 72
	l = cs
	D = al
	r = cM
	X = 0
m:
	aZ = (T + aX) & int32(int64(aU<<(uint(aQ)%32))^int64(aU))
	y = l + aZ<<2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	if l != 0 {
		goto W
	}
	a0 = 0
X:
	a1 = y + a0<<2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if Y != 0 {
		goto Y
	}
	a3 = W
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	cN = *(*int64)(unsafe.Add(a, uint32(a3)))
	s = cN
	E = r
	goto l
V:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	W = aY
	l = V
	D = cL
	r = am
	X = 1
	goto m
W:
	a0 = int32(1) << (uint(32-base.I32_wrap_i64(r)&255) % 32)
	goto X
c:
	T = T + 1
	aV = y
	U = Y
	V = l
	aW = X
	aX = aZ
	al = D
	am = r
	goto U
Y:
	if Y&-2 != k {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(a1)))
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	if P != ct {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if base.B2i32(l2 != int32(uint32(a2)>>6)&31)|base.B2i32(l4 != a2&15) != 0 {
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if Q != cu {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if l5 != cv {
		goto c
	}
	a3 = b + 72
	goto Z
T:
	Z = base.I32_wrap_i64(int64(uint64(s) >> 32))
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 2 <= uint32(a4) {
		goto R
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(n) <= 1 {
		goto a
	}
	if a4 == 1 {
		goto aa
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+2176))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+2172))
	aa = 32 - base.I32_wrap_i64(E)&255
	if uint32(a6+cx) < uint32(int32(uint32(int32(3)<<(uint(aa)%32))>>2)) {
		o = Z
		p = n
		goto e
	}
	a7 = 2
	a8 = int32(1) << (uint(aa) % 32)
	if uint32(a6) < uint32(int32(uint32(a8)>>(uint(a7)%32))) {
		goto ab
	}
	a9 = a8
ac:
	m.StepsLeft = c - 1
	cy = Fn3768(m, v, a9)
	a = m.M
	c = m.StepsLeft
	if cy == 2 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2160)))
	bb = 32 - ba
	bc = *(*int32)(unsafe.Add(a, uint32(d)+2168))
	bd = int32(uint32(n) >> (uint(ba) % 32))
	be = 2
	A = bc + bd<<(uint(be)%32)
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bf) < uint32(be) {
		goto ad
	}
	bh = -1
	bi = bf
	bj = A
	ab = 1
	bk = bd
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi | ac
	bl = *(*int32)(unsafe.Add(a, uint32(d)+2168))
	ad = (ab + bk) & int32(int64(bh<<(uint(bb)%32))^int64(bh))
	ae = bl + ad<<2
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(ac) < uint32(bm) {
		bi = bm
		bj = ae
		ab = ab + ac
		bk = ad
		goto ae
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bn = 2
	bo = ae
	bp = bl + int32(1)<<(uint(32-cz)%32)<<(uint(bn)%32) + ad<<(uint(bn)%32)
af:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp
	o = bo
	p = n
	goto e
aa:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+2176))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+2176)) = cw - a5
	o = Z
	p = n | a5
	goto e
ab:
	a9 = a7 << (uint(aa) % 32)
	goto ac
ad:
	if bc != 0 {
		goto ag
	}
	bg = 0
ah:
	bo = A
	bp = A + bg<<2
	goto af
ag:
	bg = int32(1) << (uint(bb) % 32)
	goto ah
P:
	if bt != 0 {
		goto ai
	}
	bx = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + bx<<2
	o = C
	p = B
	goto e
ai:
	bx = int32(1) << (uint(bs) % 32)
	goto aj
}
func Fn5890(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, aH, d, aI, G, H, r, W, X, aJ, aK, Y, Z, aL, aM, s int32
	var t, aN, aa, aO, aP, aQ, ab, ac, ad, ae, I, aR, u, v, aS, af int32
	var J, g, aT, aU, aV, aW, b, ag, k, aX, ah, ai, h, K, aY, aZ int32
	var L, a0, a1, e, aj, a2, ak, l, w, al, am, N, a3, x, an, a4 int32
	var ao, O, a5, a6, P, Q, ap, R, a7, a8, a9, f, aq, ba, ar, y int32
	var S, T, as, bb, at, bc, bd, be, au, av, aw, n, bf, bg, ax, bh int32
	var z, bi, bj, ay, bk, az, bl, U, bm, bn, bo, bp, bq, br, V, bs int32
	var bt, bu, i, bv, bw, bx, aA, by, aB, bz, bA, aC, j, A, aD, bB int32
	var bC, aE, bD, bE, bF, aF, bG, bH, bI, bJ, bK, bL, bM, bN, B, bO int32
	var bP int32
	var aG, o, C, p, D, q, E, bQ int64
	F = 0
	aH = m.G0
	d = aH - 32
	m.G0 = d
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 8
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25488432
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	X = 48
	if W&X == X {
		goto h
	}
	Y = 1023
	Z = int32(uint32(W)>>11) & Y
	if Z != Y {
		u = H
		v = Z
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aM+5))))
	t = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if t == 0 {
		I = s
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aa = aN&15 - 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aO&8 != 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t+aa<<2)+44))
	ab = aQ
j:
	ac = int32(uint32(ab) >> 8)
	if ac == 16777215 {
		I = s
		goto e
	}
	ad = ac + 1
	if uint32(s) < uint32(ad) {
		goto k
	}
	ae = s
l:
	I = ae
e:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = aR
	v = I
d:
	aS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	J = aS & 15
	if J == af {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aV
	aW = m.G0
	b = aW - 48
	m.G0 = b
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	k = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = b + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	ai = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	h = J
	K = ai
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	aZ = aY | 256
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K))), uint32(aZ))
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a0&8 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	m.StepsLeft = c - 1
	f = Fn3396(m, l0, 34)
	a = m.M
	c = m.StepsLeft
	if f == 0 {
		goto f
	}
	aq = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(aq))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = q
	E = 8589934594
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+60)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+68)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+76)) = 16777215
	ba = 96
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(ba))
	if h == aq {
		goto f
	}
	ar = h
	y = 0
	S = 36
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = T + y
	bb = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = f + y
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bc&8 != 0 {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(as+44)))
	au = be
r:
	*(*int32)(unsafe.Add(a, uint32(at+44))) = au
	av = 4
	*(*int32)(unsafe.Add(a, uint32(at+av))) = bb
	aw = ar - 1
	if aw != 0 {
		ar = aw
		y = y + av
		S = S + 2
		goto p
	}
f:
	n = f
s:
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	ax = 0
	if n == ax {
		U = ax
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bh == 0 {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bk&16 != 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	U = bl
t:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	m.G0 = b + 48
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	if U == 0 {
		B = F
		goto b
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(V)+8))
	m.StepsLeft = c - 1
	i = Fn3396(m, l0, 29)
	a = m.M
	c = m.StepsLeft
	if i == 0 {
		B = F
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bx = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(bw))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J | bt&1984 | 48
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = by - 16
	bQ = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if bQ == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = v
B:
	bA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(aC)))
	if j == 0 {
		goto a
	}
	A = j & -1048576
	aD = A | 32
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if bB != 0 {
		goto C
	}
	aE = aD
D:
	bD = *(*int32)(unsafe.Add(a, uint32(aE)))
	bE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bD)+8))))
	if bE == 0 {
		goto a
	}
	bF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(bF)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if bG == 1 {
		goto E
	}
g:
	bL = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM<<2)+uint32(_consts[36])))
	m.StepsLeft = c - 1
	Fn3508(m, bL, j, bN)
	a = m.M
	c = m.StepsLeft
a:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aC))), uint32(bA))
	B = 1
b:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	m.G0 = d + 32
	m.StepsLeft = c
	return B
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ-12)))
	u = H
	v = aK
	goto d
i:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(t+aa<<1)+36)))
	ab = aP
	goto j
k:
	ae = ad
	goto l
m:
	m.StepsLeft = c - 1
	g = Fn3396(m, l0, 34)
	a = m.M
	c = m.StepsLeft
	if g == 0 {
		B = F
		goto b
	}
	aT = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aT))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = o
	C = 8589934594
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+44)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+68)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+76)) = 16777215
	aU = 96
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(aU))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	goto z
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	m.StepsLeft = c - 1
	e = Fn3396(m, l0, 34)
	a = m.M
	c = m.StepsLeft
	if e == 0 {
		goto c
	}
	aj = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(aj))
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = p
	D = 8589934594
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+68)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+76)) = 16777215
	a2 = 96
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(a2))
	if h == aj {
		goto c
	}
	ak = 0
	if h != 1 {
		goto F
	}
	Q = ak
G:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = Q << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(ap+R)+4))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+Q<<1)+36)))
	*(*int32)(unsafe.Add(a, uint32(e+44+R))) = a8
	*(*int32)(unsafe.Add(a, uint32(e+4+R))) = a7
c:
	n = e
	goto s
F:
	l = 0
	w = 38
	al = ak
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = 4
	a3 = *(*int32)(unsafe.Add(a, uint32(am+l+N)))
	x = e + l
	an = 2
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(w+am-an))))
	*(*int32)(unsafe.Add(a, uint32(x+44))) = a4
	*(*int32)(unsafe.Add(a, uint32(x+N))) = a3
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = 8
	a5 = *(*int32)(unsafe.Add(a, uint32(ao+l+O)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(w+ao))))
	*(*int32)(unsafe.Add(a, uint32(x+48))) = a6
	*(*int32)(unsafe.Add(a, uint32(x+O))) = a5
	P = al + an
	if h&-2 != P {
		l = l + O
		w = w + N
		al = P
		goto H
	}
	if h&1 == 0 {
		goto c
	}
	Q = P
	goto G
q:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(S+T))))
	au = bd
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = n
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	bj = bi | 16
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(z))), uint32(bj))
	goto x
y:
	az = *(*int32)(unsafe.Add(a, uint32(ay)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	h = 8
	K = az
	goto n
A:
	bz = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bz
	goto B
C:
	bC = *(*int32)(unsafe.Add(a, uint32(j-8)))
	aE = bC & -4
	goto D
E:
	bH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+68))
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+172)))
	if bI != bK {
		goto a
	}
	goto g
	goto g
}
func Fn6406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bS, c, an, ao, bT, bU, ap, N, bV, bW, bX, aq, bY, ar, as, O int32
	var v, P, bZ, b0, b1, b2, at, b3, b4, b5, au, b6, b7, e, b8, D int32
	var av, b9, ca, cb, aw, cc, w, ax, Q, ay, E, az, R, aA, S, aB int32
	var aC, aD, aE, cd, aF, aG, aH, aI, aJ, T, aK, U, V, aL, ce, aM int32
	var aN, aO, F, W, aP, X, aQ, cf, aR, cg, aS, ch, aT, aU, ci, cj int32
	var G, ck, aV, cl, aW, cm, aX, cn, co, cp, cq, cr, aY, cs, n, ct int32
	var H, cu, cv, cw, cx, aZ, a0, o, x, cy, cz, a1, cA, cB, cC, a2 int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, Y, cL, cM, cN, a3, cO, cP, cQ int32
	var Z, a4, cR, cS, cT, cU, a5, a6, cV, cW, cX, cY, cZ, c0, aa, c1 int32
	var c2, a7, a8, c3, ab, c4, ac, ad, i, j, a9, c5, ae, c6, af, ag int32
	var k, l, ba, t, c7, c8, c9, da, db, dc, g, dd, ah, de, df, dg int32
	var ai, bb, dh, di, dj, bc, dk, y, bd, dl, p, be, dm, h, bf, dn int32
	var z, bg, aj, bh, ak, do, dp, dq, dr, ds, bi, dt, du, dv, bj, dw int32
	var bk, dx, bl, bm, bn, bo, bp, bq, br, dy, bs, dz, dA, dB, q, dC int32
	var dD, I, dE, dF, bt, bu, dG, f, A, dH, bv, dI, J, bw, dJ, bx int32
	var by, dK, B, dL, bz, dM, dN, dO, dP, dQ, C, bA, bB, dR, bC, r int32
	var dS, d, dT, bD, bE, bF, bG, dU, al, bH, dV, bI, dW, am, bJ, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, s, bK, d6, d7, d8, bL, d9, ea int32
	var bM, eb, u, ec, ed, ee, ef, bN, bO, bP, eg, eh, K int32
	var bQ, bR, L, ei, ej int64
	bS = m.G0
	c = bS - 48
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if bT&1 == 0 {
		q = an
		goto j
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bU&1 != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+2300)))
	if uint32(N) <= 5000 {
		goto u
	}
	aq = ao
v:
	bY = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	O = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	if O != 0 {
		goto w
	}
	a7 = as
	a8 = ar
x:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
e:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if c3&1 != 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[46]))))
	ac = c4 + 1
	*(*uint16)(unsafe.Add(a, uint32(ab)+uint32(_consts[46]))) = uint16(ac)
	if ac != ac&65535 {
		goto y
	}
z:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[47])))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+uint32(_consts[48]))))
	af = c6 + 1
	*(*uint16)(unsafe.Add(a, uint32(ae)+uint32(_consts[48]))) = uint16(af)
	if af&65535 == af {
		goto m
	}
	ag = -20480
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = ag + ae
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50]))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51]))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52]))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53]))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54]))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55]))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))) = l
	ba = ag + 160
	if ba != 0 {
		ag = ba
		goto A
	}
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[34])))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+1584))
	if c7 != da {
		q = t
		goto j
	}
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	g = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(g)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(dd+56)))
	de = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if de == t {
		ai = 1036
		goto n
	}
	df = *(*int32)(unsafe.Add(a, uint32(ah)+660))
	if df == t {
		ai = 1012
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ah)+776))
	if t != dg {
		q = t
		goto j
	}
	ai = 1004
n:
	bb = 2056
	*(*int32)(unsafe.Add(a, uint32(ai+g)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(g)+984)) = bb
	dh = *(*int32)(unsafe.Add(a, uint32(g)+964))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	m.StepsLeft = b - 1
	m.T0[di].(func(*base.Module, int32, int32))(m, g+964, l0)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(g)+976))
	if dj != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+976)) = 2056
	bc = *(*int32)(unsafe.Add(a, uint32(g)+1168))
	if bc == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+1164))
	y = dk
	bd = bc * 48
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if g+972 == dl {
		goto C
	}
D:
	bq = 48
	br = bd - bq
	if br != 0 {
		y = y + bq
		bd = br
		goto B
	}
o:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(dy)+84))
	if bs != 0 {
		goto E
	}
F:
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = dB
j:
	dC = *(*int32)(unsafe.Add(a, uint32(q)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+9)))
	if dD&64 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I&7 != 4 {
		B = I
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(I&-8)+4))
	if dE != 5 {
		B = I
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = *(*int32)(unsafe.Add(a, uint32(dF)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if base.B2i32(bu != 25515568)&base.B2i32(bu != 25515592) != 0 {
		goto c
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if dG&96 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if base.B2i32(base.B2i32(f == 2789)|base.B2i32(f == 2788)|(base.B2i32(f == 2787)|base.B2i32(f == 2786))|(base.B2i32(f == 2785)|base.B2i32(f == 2784)|(base.B2i32(f == 2783)|base.B2i32(f == 2782)))|(base.B2i32(f == 2781)|base.B2i32(f == 2780)|base.B2i32(f == 2778)) == 0)&base.B2i32(f != 2779) != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(A)+1072))
	if dH != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A)+1072)) = 2056
	bv = *(*int32)(unsafe.Add(a, uint32(A)+1168))
	if bv == 0 {
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(A)+1164))
	J = dI
	bw = bv * 48
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if A+1068 == dJ {
		goto H
	}
I:
	bx = 48
	by = bw - bx
	if by != 0 {
		J = J + bx
		bw = by
		goto G
	}
c:
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = dK
p:
	if B&1 == 0 {
		goto J
	}
K:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	dM = *(*int32)(unsafe.Add(a, uint32(bz)))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+8)))
	if dN&4 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, bz)
	a = m.M
	b = m.StepsLeft
f:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+9)))
	if dQ&8 == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	bA = C & 7
	if bA == 0 {
		goto L
	}
	bB = 1
	if C&bB != 0 {
		L = base.I64_extend_i32_u(int32(uint32(C)>>(uint(bB)%32))) | -541165879296
		goto k
	}
	if bA != 4 {
		L = -523986010112
		goto k
	}
	L = base.I64_extend_i32_u(C&-8) | -485331304448
k:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dR
	bC = 8466221
	r = 0
	dS = m.G0
	d = dS - 48
	m.G0 = d
	m.StepsLeft = b - 1
	dT = Fn1018(m, bC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bD = Fn5980(m, l0, bC, dT, r)
	a = m.M
	b = m.StepsLeft
	bE = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bD
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bF
	if bD != 0 {
		goto M
	}
	bN = bF
	bO = bE
	bP = r
N:
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	m.G0 = d + 48
	eg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eg))) = eh
	if bP != 0 {
		goto q
	}
	K = 0
l:
	m.G0 = c + 48
	m.StepsLeft = b
	return K
O:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bV = N + 1
	*(*uint16)(unsafe.Add(a, uint32(ap)+2300)) = uint16(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aq = bX
	goto v
w:
	v = c + 16
	P = O
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+4)))
	if b0&16 != 0 {
		goto Q
	}
R:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = c1
	a8 = c2
	goto x
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn6985(m, c+28, P, l0, b1)
	a = m.M
	b = m.StepsLeft
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if b2 != 0 {
		goto S
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aa = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	if aa != 0 {
		P = aa
		goto P
	}
	goto R
S:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+9)))
	if b4&128 == 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at
	m.StepsLeft = b - 1
	Fn7027(m, c+40, b5+2448, c+36)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if au == 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if uint32(b7) <= 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if e == 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if b8 == 0 {
		goto O
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if D&16 != 0 {
		goto a
	}
	av = int32(uint32(D) >> 12)
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(b9) <= uint32(av) {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+av<<2)))
	if int32(uint32(cb)>>(uint(int32(uint32(D)>>7)&30)%32))&3 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw != -1 {
		goto T
	}
U:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cc == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ax = -2
	Q = int32(uint32(D) >> 8)
	ay = Q * -1640531527
	if uint32(ay) <= 1 {
		goto V
	}
	E = ay & ax
W:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	R = int32(uint32(E) >> (uint(az) % 32))
	aA = w + R<<2
	S = *(*int32)(unsafe.Add(a, uint32(aA)))
	if S == 0 {
		goto a
	}
	aB = 32 - az
	if w != 0 {
		goto X
	}
	aC = 0
Y:
	aD = w + aC<<2
	if E == S&-2 {
		goto Z
	}
aa:
	aF = -1
	aG = int32(int64(aF<<(uint(aB)%32)) ^ int64(aF))
	aH = aG & (R + 1)
	aI = w + aH<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		goto a
	}
	T = 2
	aK = aI
	U = aJ
	V = aH
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == U&-2 {
		goto ac
	}
ad:
	aM = (T + V) & aG
	aN = w + aM<<2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != 0 {
		T = T + 1
		aK = aN
		U = aO
		V = aM
		goto ab
	}
a:
	ck = *(*int32)(unsafe.Add(a, _consts[56]))
	aV = 0
	cl = *(*int32)(unsafe.Add(a, _consts[57]))
	aW = base.B2i32(ck == aV) | base.B2i32(cl == aV)
	if uint32(N) <= 5000 {
		goto ae
	}
	if aW != 0 {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, _consts[58]))
	if cN == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[59]))
	if a3 == 0 {
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, _consts[60]))
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cO)))))
	if cP < 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25928808, a3, 3, 8492610, 0)
	a = m.M
	b = m.StepsLeft
g:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if a4&64 != 0 {
		goto af
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a6 = 31
	m.StepsLeft = b - 1
	cV = Fn5878(m, l0, v, a4|64, cU, int32(uint32(a5)>>6)&(a5<<27>>(uint(a6)%32))&a6)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	if cV != 0 {
		goto e
	}
	K = 0
	goto l
T:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw + 1
	goto U
V:
	E = ax
	goto W
X:
	aC = int32(1) << (uint(aB) % 32)
	goto Y
r:
	if uint32(aP) < 2 {
		goto a
	}
	X = W + 4
	m.StepsLeft = b - 1
	Fn6677(m, X, l0, 8394853)
	a = m.M
	b = m.StepsLeft
	aQ = W + 16
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cf&1 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ == aS {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
s:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aT = 1
	aU = ch - aT
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aU
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cj != 0 {
		goto ah
	}
	G = 0
ai:
	if base.B2i32(uint32(G) < 5)|base.B2i32(uint32(int32(uint32(G)>>2)) < uint32(aU)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7020(m, e+16, int32(uint32(G)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
Z:
	aE = aD + R<<5
	cd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cd == Q {
		F = aA
		W = aE
		aP = S
		goto r
	}
	goto aa
ac:
	aL = aD + V<<5
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ce == Q {
		F = aK
		W = aL
		aP = U
		goto r
	}
	goto ad
ag:
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ != aR {
		goto aj
	}
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = cg + 1
	goto s
aj:
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	goto ak
ah:
	G = aT << (uint(32-ci) % 32)
	goto ai
ae:
	if aW != 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, _consts[58]))
	if cm == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, _consts[59]))
	if aX == 0 {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, _consts[60]))
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cn)))))
	if co < 4 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2034(m, 25928808, aX, 4, 8492509, 0)
	a = m.M
	b = m.StepsLeft
h:
	cp = *(*int32)(unsafe.Add(a, uint32(v)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	aY = 48
	if cr&aY != aY {
		goto al
	}
	m.StepsLeft = b - 1
	n = Fn3396(m, l0, 29)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto am
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	H = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(H)))
	aZ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n))), uint32(cx))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = cu&1999 | 48
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	o = *(*int32)(unsafe.Add(a, uint32(a0)))
	if o == aZ {
		goto i
	}
	x = o & -1048576
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if cy == 0 {
		goto an
	}
	cz = *(*int32)(unsafe.Add(a, uint32(o-8)))
	a1 = cz & -4
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(a1)))
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cA)+8))))
	if cB == 0 {
		goto i
	}
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(cC)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	if cD == 1 {
		goto ap
	}
aq:
	cI = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, cI, o, cK)
	a = m.M
	b = m.StepsLeft
i:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a0))), uint32(n))
	Y = 1
t:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	if Y != 0 {
		goto e
	}
	K = 0
	goto l
al:
	m.StepsLeft = b - 1
	cs = Fn5890(m, l0, v)
	a = m.M
	b = m.StepsLeft
	Y = cs
	goto t
am:
	Y = 0
	goto t
an:
	a1 = x + 32
	goto ao
ap:
	cE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+68))
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG+172)))
	if cF != cH {
		goto i
	}
	goto aq
af:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	goto e
y:
	ad = -16384
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = ad + ab
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61]))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62]))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63]))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64]))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65]))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66]))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67]))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46]))) = j
	a9 = ad + 128
	if a9 != 0 {
		ad = a9
		goto ar
	}
	goto z
C:
	p = y + 20
	be = 8503668
	dm = m.G0
	h = dm - 32
	m.G0 = h
	bf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bf == 0 {
		goto as
	}
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	z = dn
	bg = bf * 12
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if bh&3 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	if ak == 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bQ = *(*int64)(unsafe.Add(a, uint32(ak)+88))
	if do != base.I32_wrap_i64(bQ) {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if dp != base.I32_wrap_i64(int64(uint64(bQ)>>32)) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ak
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8451701, h+16)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, _consts[68]))
	if dq == 0 {
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, _consts[69]))
	if dr == 0 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, _consts[70]))
	if ds == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[71]))
	if bi == 0 {
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, _consts[72]))
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dt)))))
	if du < 4 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	bR = *(*int64)(unsafe.Add(a, uint32(dv+24)))
	if bR&-4294967296 == -523986010112 {
		goto au
	}
	bj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bR))+60))
	if bj != 0 {
		goto av
	}
	bk = 0
aw:
	dx = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	m.StepsLeft = b - 1
	Fn2034(m, 25936624, bi, 4, 8451795, h)
	a = m.M
	b = m.StepsLeft
b:
	bl = 12
	bm = bg - bl
	if bm != 0 {
		z = z + bl
		bg = bm
		goto at
	}
as:
	bn = 1
	m.StepsLeft = b - 1
	Fn4917(m, l0, p, bn, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	bp = y + 32
	if bo != bp {
		goto ax
	}
ay:
	m.G0 = h + 32
	goto D
az:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
au:
	goto az
av:
	dw = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dw
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	goto ay
E:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32, int32))(m, dA, 3)
	a = m.M
	b = m.StepsLeft
	goto F
H:
	m.StepsLeft = b - 1
	Fn6677(m, J+20, l0, 8503668)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	if B&6 != 0 {
		goto f
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if dL&2 == 0 {
		goto f
	}
	goto K
q:
	K = 1
	goto l
L:
	L = base.I64_extend_i32_u(C) | -489626271744
	goto k
M:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bG
	dU = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(dU)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	al = d + 32
	m.StepsLeft = b - 1
	bH = Fn5436(m, l0, 8637760, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bH
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dV
	if bH == bG {
		u = r
		goto d
	}
	ei = int64(*(*uint32)(unsafe.Add(a, uint32(d)+28)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ei | -489626271744
	bI = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bI
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dW
	am = d + 16
	bJ = d + 40
	m.StepsLeft = b - 1
	dX = Fn5491(m, l0, am, 8523187, bJ)
	a = m.M
	b = m.StepsLeft
	dY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	if dX == 0 {
		u = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bI
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ej | -498216206336
	m.StepsLeft = b - 1
	d1 = Fn5491(m, l0, am, 8428180, bJ)
	a = m.M
	b = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	if d1 == 0 {
		u = r
		goto d
	}
	m.StepsLeft = b - 1
	d4 = Fn5491(m, l0, am, 8536946, c+16)
	a = m.M
	b = m.StepsLeft
	if d4 == 0 {
		u = r
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(a, uint32(d5)+748))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if bK == d6 {
		goto aA
	}
	bL = bK
aB:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d9+bL<<2))) = ea
	bM = 1
	eb = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = eb + bM
	u = bM
d:
	ec = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bN = ef
	bO = ee
	bP = u
	goto N
aC:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	u = r
	goto d
aA:
	m.StepsLeft = b - 1
	d7 = Fn1539(m, s+16)
	a = m.M
	b = m.StepsLeft
	if d7 == 0 {
		goto aC
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bL = d8
	goto aB
}
func Fn6542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dr, c, O, bd, be, ds, az, dt, du, dv, dw, dx, bf, bg, dy, dz int32
	var P, r, bh, dA, bi, dB, dC, dD, dE, dF, dG, e, aA, dH, bj, dI int32
	var bk, bl, dJ, dK, bm, bn, dL, dM, w, s, bo, dN, dO, Q, aB, bp int32
	var bq, t, f, dP, br, g, bs, x, dQ, dR, dS, dT, bt, dU, dV, dW int32
	var dX, dY, bu, aC, Z, bv, bw, bx, aD, aE, dZ, by, aF, d0, d1, h int32
	var d2, bz, C, d3, d4, d5, d6, bA, d7, bB, d8, d9, ea, eb, ec, bC int32
	var bD, bE, bF, i, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, aa int32
	var j, eo, bG, D, ep, eq, er, es, bH, et, bI, eu, ev, ew, ex, ey int32
	var bJ, bK, bL, bM, k, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var ab, l, eK, bN, E, eL, eM, eN, eO, bO, eP, bP, eQ, eR, eS, eT int32
	var eU, bQ, bR, bS, bT, n, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, ac, e6, bU, q, bV, bW, aG, e7, F, aH, bX, bY, e8, aI, e9 int32
	var bZ, ad, fa, G, b0, ae, aJ, aK, b1, fb, b2, b3, af, b4, b5, ag int32
	var fc, b6, fd, fe, ah, b7, b8, ff, b9, fg, aL, fh, ca, ai, fi, H int32
	var fj, R, aj, cb, y, I, S, cc, aM, cd, ce, cf, cg, aN, ch, ci int32
	var ak, T, cj, al, ck, cl, am, fk, cm, fl, fm, an, cn, co, fn, cp int32
	var cq, fo, aO, cr, fp, aP, cs, aQ, fq, fr, ct, u, aR, d, aS, fs int32
	var cu, ft, fu, cv, U, fv, fw, cw, fx, cx, fy, fz, fA, cy, ao, z int32
	var o, fB, fC, fD, cz, aT, ap, cA, cB, cC, aU, aV, fE, cD, fF, fG int32
	var fH, cE, cF, fI, fJ, v, cG, cH, fK, fL, fM, fN, V, fO, cI, fP int32
	var cJ, fQ, fR, fS, A, cK, cL, aW, fT, J, aX, cM, cN, fU, aY, fV int32
	var cO, fW, K, cP, aq, aZ, a0, cQ, fX, cR, cS, ar, cT, cU, as, fY int32
	var cV, fZ, f0, at, cW, cX, f1, cY, f2, a1, f3, cZ, f4, L, f5, W int32
	var au, c0, B, N, X, c1, a2, c2, c3, c4, c5, a3, c6, c7, av, Y int32
	var c8, aw, c9, da, ax, f6, db, f7, f8, ay, dc, dd, f9, de, df, ga int32
	var a4, dg, gb, a5, dh, p, gc, di, dj, dk, gd, ge, dl, dm, dn, a6 int32
	var gf, a7, do, a8, gg, a9, dp, ba int32
	var gh, dq, bb, bc, gi, gj, gk int64
	_, _, _ = d2, eo, eK
	dr = m.G0
	c = dr - 144
	m.G0 = c
	gh = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	dq = gh << 32
	if dq != -532575944704 {
		goto x
	}
	ba = 8480040
m:
	m.G0 = c + 144
	m.StepsLeft = b
	return ba
x:
	if dq == -523986010112 {
		ba = 8529440
		goto m
	}
	m.StepsLeft = b - 1
	O = Fn6046(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bd = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = O
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = be
	if O == 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25954168
	ds = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(ds)
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 343597383688
	az = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | 1
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	bc = bb & -4294967296
	if bc == -498216206336 {
		goto z
	}
	if uint64(bb) <= 18446743536838639615 {
		goto A
	}
	if bc != -493921239040 {
		goto B
	}
	l = c + 12
	eK = 8628256
	bN = c + 16
	E = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if eL == 1 {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(eS-E) <= 10 {
		goto D
	}
	bQ = E
E:
	bR = bQ + 11
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bR
	if uint32(E) <= uint32(bR) {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	a6 = l0 + 1104
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if a6 == gf {
		goto G
	}
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a8 = l0 + 1128
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if a8 == gg {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ba = dl
	goto m
y:
	dl = 25500128
	dm = be
	dn = bd
	goto n
a:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+116))
	switch gc - 1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
i:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dl = p
	dm = ge
	dn = gd
	goto n
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if fq&16 != 0 {
		u = aQ
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ct = Fn5955(m, aQ, fr)
	a = m.M
	b = m.StepsLeft
	if ct != 0 {
		u = ct
		goto o
	}
	p = 25500128
	goto a
z:
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(bb)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dt
	m.StepsLeft = b - 1
	du = Fn1120(m, l0, c+8, c+140)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		goto M
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+140))
	switch dx - 1 {
	case 0:
		t = 8628181
		goto p
	default:
	case 5:
		goto N
	}
	bf = 1
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(bg)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	P = *(*int32)(unsafe.Add(a, uint32(dz)))
	if base.B2i32(P == 25358440)|base.B2i32(P == 25358528)|base.B2i32(P == 25358416)|base.B2i32(uint32(P) < 25494656)&base.B2i32(25493792 <= uint32(P)) != 0 {
		aB = bf
		goto q
	}
	r = bg
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	if dA&48 != 0 {
		goto P
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if dB != 25437567 {
		goto Q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(r&-1048576)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+672))
	dE = *(*int32)(unsafe.Add(a, uint32(bh)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dD == dF {
		goto R
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+9)))
	if dG != 0 {
		w = 0
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if e == 0 {
		w = e
		goto c
	}
	aA = e & -1048576
	dH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dH != 0 {
		w = e
		goto c
	}
	bj = aA - -64
	dI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj+int32(uint32(e)>>6)&16380-256)))))
	bk = int32(uint32(e) >> 3)
	if int32(uint32(dI)>>(uint(bk)%32))&1 != 0 {
		w = e
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	dJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bl)+8))))
	if dJ != 0 {
		goto S
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if dK == 1 {
		w = e
		goto c
	}
	bm = 1
	bn = bk&131071 + bm
	dL = 0
	dM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bj+int32(uint32(bn)>>3)&32764-256)))))
	if int32(uint32(dM)>>(uint(bn)%32))&bm == dL {
		w = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
	w = e
c:
	s = w
e:
	if s != 0 {
		goto T
	}
U:
	bo = 0
	if s == bo {
		bp = bo
		goto V
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	Q = *(*int32)(unsafe.Add(a, uint32(dO)))
	if base.B2i32(Q == 25358440)|base.B2i32(Q == 25358528)|base.B2i32(Q == 25358416) != 0 {
		aB = bf
		goto q
	}
	aB = base.B2i32(uint32(Q) < 25494656) & base.B2i32(25493792 <= uint32(Q))
q:
	bp = aB
V:
	if bp != 0 {
		goto W
	}
	bq = 8628287
X:
	t = bq
p:
	f = c + 12
	m.StepsLeft = b - 1
	dP = Fn1018(m, t)
	a = m.M
	b = m.StepsLeft
	br = dP + t
	g = br - t
	bs = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if dQ == 1 {
		goto Y
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(dW-x) < uint32(g) {
		goto Z
	}
	bu = x
aa:
	aC = bu + g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aC
	if uint32(aC) < uint32(x) {
		goto ab
	}
	if t != 0 {
		goto ac
	}
	Z = 1
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bv != 0 {
		goto ae
	}
	bw = 2
af:
	bx = x<<1 + bw
	if uint32(g) <= 15 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn315(m, Z, g, bx, aC-x)
	a = m.M
	b = m.StepsLeft
j:
	aF = 1
r:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	if aF != 0 {
		goto d
	}
	p = 25500128
	goto a
M:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	p = 8573068
	goto a
N:
	t = 8628362
	goto p
P:
	s = r
	goto e
Q:
	s = r
	goto e
R:
	s = r
	goto e
S:
	m.StepsLeft = b - 1
	Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	s = e
	goto e
T:
	if r != s {
		r = s
		goto O
	}
	goto U
W:
	bq = 8628192
	goto X
ab:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(dR) < uint32(g+x) {
		goto ah
	}
	bt = x
ai:
	if g != 0 {
		goto aj
	}
ak:
	dV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dV + g
	goto j
ah:
	m.StepsLeft = b - 1
	dS = Fn1105(m, bs, g)
	a = m.M
	b = m.StepsLeft
	if dS != 0 {
		dT = *(*int32)(unsafe.Add(a, uint32(f)+16))
		bt = dT
		goto ai
	}
	aF = 0
	goto r
aj:
	dU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, dU+bt, t, g)
	goto ak
Z:
	m.StepsLeft = b - 1
	dX = Fn1106(m, bs, g)
	a = m.M
	b = m.StepsLeft
	if dX != 0 {
		dY = *(*int32)(unsafe.Add(a, uint32(f)+16))
		bu = dY
		goto aa
	}
	aF = 0
	goto r
ac:
	Z = t
	goto ad
ae:
	bw = bv
	goto af
ag:
	if t == br {
		goto j
	}
	aD = bx
	aE = Z
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(dZ)
	by = aE + 1
	if uint32(by) < uint32(g+Z) {
		aD = aD + 2
		aE = by
		goto al
	}
	goto j
A:
	h = c + 12
	d2 = 8628380
	bz = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if d3 == 1 {
		goto am
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(ea-C) <= 10 {
		goto an
	}
	bC = C
ao:
	bD = bC + 11
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bD
	if uint32(C) <= uint32(bD) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if aa != 0 {
		goto d
	}
	p = 25500128
	goto a
am:
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(d4) < uint32(C+11) {
		goto aq
	}
	bA = C
ar:
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bB = bA + d7
	d8 = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(bB)+7)) = d8
	gi = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(bB))) = gi
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d9 + 11
	aa = 1
	goto f
aq:
	m.StepsLeft = b - 1
	d5 = Fn1105(m, bz, 11)
	a = m.M
	b = m.StepsLeft
	if d5 != 0 {
		d6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
		bA = d6
		goto ar
	}
	aa = 0
	goto f
an:
	m.StepsLeft = b - 1
	eb = Fn1106(m, bz, 11)
	a = m.M
	b = m.StepsLeft
	if eb != 0 {
		ec = *(*int32)(unsafe.Add(a, uint32(h)+16))
		bC = ec
		goto ao
	}
	aa = 0
	goto f
ap:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bE != 0 {
		goto as
	}
	bF = 2
at:
	i = C<<1 + bF
	ed = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ed)
	ee = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ee)
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ef)
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(eg)
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(eh)
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(ei)
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(ej)
	ek = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(ek)
	el = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(el)
	em = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(em)
	en = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(en)
	aa = 1
	goto f
as:
	bF = bE
	goto at
au:
	e6 = m.G0
	bU = 16
	q = e6 - bU
	m.G0 = q
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if bV&bU == 0 {
		goto av
	}
	F = O
	aH = bV
aw:
	bX = F + 8
	bY = aH & 64
	if aH&1024 != 0 {
		goto ax
	}
	fg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bY != 0 {
		goto ay
	}
	aL = fg
az:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aL
	fh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aL + fh<<1
	ca = q + 12
	ai = q + 4
	fi = m.G0
	H = fi - 16
	m.G0 = H
	fj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	R = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = fj - R
	if 2 <= uint32(aj) {
		goto aA
	}
	al = 0
aB:
	ck = al + 1
	m.StepsLeft = b - 1
	cl = Fn1061(m, ck)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		goto aC
	}
	an = cl
	cn = aj
aD:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = int32(uint32(cn) >> 1)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = al
	if R != 0 {
		goto aE
	}
	co = 2
aF:
	m.StepsLeft = b - 1
	Fn324(m, co, H+12, an, H+8)
	a = m.M
	b = m.StepsLeft
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(an+al))) = uint8(fn)
	cp = an
aG:
	*(*int32)(unsafe.Add(a, uint32(ca))) = cp
	m.G0 = H + 16
	cq = ca
aH:
	fo = *(*int32)(unsafe.Add(a, uint32(cq)))
	aO = fo
aI:
	m.G0 = q + 16
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aO
	if cr != 0 {
		goto aJ
	}
	aP = aO
aK:
	if aP != 0 {
		goto aL
	}
	cs = 25500128
aM:
	p = cs
	goto a
B:
	if bc != -489626271744 {
		goto au
	}
	j = c + 12
	eo = 8628496
	bG = c + 16
	D = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if ep == 1 {
		goto aN
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(ew-D) <= 10 {
		goto aO
	}
	bJ = D
aP:
	bK = bJ + 11
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bK
	if uint32(D) <= uint32(bK) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if ab != 0 {
		goto d
	}
	p = 25500128
	goto a
aN:
	eq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(eq) < uint32(D+11) {
		goto aR
	}
	bH = D
aS:
	et = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bI = bH + et
	eu = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(bI)+7)) = eu
	gj = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(bI))) = gj
	ev = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ev + 11
	ab = 1
	goto g
aR:
	m.StepsLeft = b - 1
	er = Fn1105(m, bG, 11)
	a = m.M
	b = m.StepsLeft
	if er != 0 {
		es = *(*int32)(unsafe.Add(a, uint32(j)+16))
		bH = es
		goto aS
	}
	ab = 0
	goto g
aO:
	m.StepsLeft = b - 1
	ex = Fn1106(m, bG, 11)
	a = m.M
	b = m.StepsLeft
	if ex != 0 {
		ey = *(*int32)(unsafe.Add(a, uint32(j)+16))
		bJ = ey
		goto aP
	}
	ab = 0
	goto g
aQ:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bL != 0 {
		goto aT
	}
	bM = 2
aU:
	k = D<<1 + bM
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ez)
	eA = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(eA)
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(eB)
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(eC)
	eD = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(eD)
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	*(*uint16)(unsafe.Add(a, uint32(k)+10)) = uint16(eE)
	eF = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(eG)
	eH = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(eH)
	eI = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	*(*uint16)(unsafe.Add(a, uint32(k)+18)) = uint16(eI)
	eJ = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	*(*uint16)(unsafe.Add(a, uint32(k)+20)) = uint16(eJ)
	ab = 1
	goto g
aT:
	bM = bL
	goto aU
h:
	if ac != 0 {
		goto d
	}
	p = 25500128
	goto a
C:
	eM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(eM) < uint32(E+11) {
		goto aV
	}
	bO = E
aW:
	eP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bP = bO + eP
	eQ = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(bP)+7)) = eQ
	gk = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(bP))) = gk
	eR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = eR + 11
	ac = 1
	goto h
aV:
	m.StepsLeft = b - 1
	eN = Fn1105(m, bN, 11)
	a = m.M
	b = m.StepsLeft
	if eN != 0 {
		eO = *(*int32)(unsafe.Add(a, uint32(l)+16))
		bO = eO
		goto aW
	}
	ac = 0
	goto h
D:
	m.StepsLeft = b - 1
	eT = Fn1106(m, bN, 11)
	a = m.M
	b = m.StepsLeft
	if eT != 0 {
		eU = *(*int32)(unsafe.Add(a, uint32(l)+16))
		bQ = eU
		goto E
	}
	ac = 0
	goto h
F:
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bS != 0 {
		goto aX
	}
	bT = 2
aY:
	n = E<<1 + bT
	eV = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(eV)
	eW = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(eW)
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(eX)
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(eY)
	eZ = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(eZ)
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(e0)
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(e1)
	e2 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	*(*uint16)(unsafe.Add(a, uint32(n)+14)) = uint16(e2)
	e3 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(e3)
	e4 = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	*(*uint16)(unsafe.Add(a, uint32(n)+18)) = uint16(e4)
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	*(*uint16)(unsafe.Add(a, uint32(n)+20)) = uint16(e5)
	ac = 1
	goto h
aX:
	bT = bS
	goto aY
av:
	bW = 0
	m.StepsLeft = b - 1
	aG = Fn5955(m, O, l0)
	a = m.M
	b = m.StepsLeft
	if aG == bW {
		aO = bW
		goto aI
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = aG
	aH = e7
	goto aw
ax:
	e8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bY != 0 {
		goto aZ
	}
	aI = e8
a0:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aI
	e9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aI + e9
	bZ = q + 12
	ad = q + 4
	fa = m.G0
	G = fa - 16
	m.G0 = G
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	aJ = b0 - ae
	if aJ != 0 {
		goto a1
	}
	af = 0
a2:
	b4 = af + 1
	m.StepsLeft = b - 1
	b5 = Fn1061(m, b4)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		goto a3
	}
	ah = b5
	b7 = aJ
a4:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b7
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = af
	if ae != 0 {
		goto a5
	}
	b8 = 1
a6:
	m.StepsLeft = b - 1
	Fn317(m, b8, G+12, ah, G+8)
	a = m.M
	b = m.StepsLeft
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+af))) = uint8(ff)
	b9 = ah
a7:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b9
	m.G0 = G + 16
	cq = bZ
	goto aH
aZ:
	aI = bX
	goto a0
a1:
	aK = ae
	b1 = aJ
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	b2 = b1 + int32(uint32(fb)>>7)
	b3 = aK + 1
	if uint32(b3) < uint32(b0) {
		aK = b3
		b1 = b2
		goto a8
	}
	af = b2
	goto a2
a3:
	ag = 0
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	b6 = Fn5610(m, fc, ag, b4, ag, l0)
	a = m.M
	b = m.StepsLeft
	if b6 == ag {
		b9 = ag
		goto a7
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(ad)))
	ah = b6
	b7 = fd - fe
	goto a4
a5:
	b8 = ae
	goto a6
ay:
	aL = bX
	goto az
aA:
	cb = R + aj&-2
	y = R
	I = int32(uint32(aj) >> 1)
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32(S) < 128 {
		ak = y
		T = I
		goto k
	}
	if S&63488 != 55296 {
		goto ba
	}
	cc = 56320
	if S&cc != cc {
		goto bb
	}
bc:
	ak = y
	T = I + 2
k:
	cj = ak + 2
	if uint32(cj) < uint32(cb) {
		y = cj
		I = T
		goto a9
	}
	al = T
	goto aB
bd:
	ak = y
	T = I + 2
	goto k
s:
	aN = int32(uint32(cf) >> 11)
	ch = ce
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = ch + 1
	if aN != 0 {
		aN = int32(uint32(aN) >> 5)
		ch = ci
		goto be
	}
	ak = cg
	T = ci
	goto k
ba:
	ce = I
	cf = S
	cg = y
	goto s
bf:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if cd&64512 != 56320 {
		goto bd
	}
	ce = I - 1
	cf = S<<10 + cd - 56613888
	cg = aM
	goto s
bb:
	aM = y + 2
	if aM != cb {
		goto bf
	}
	goto bc
aC:
	am = 0
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	cm = Fn5610(m, fk, am, ck, am, l0)
	a = m.M
	b = m.StepsLeft
	if cm == am {
		cp = am
		goto aG
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(ai)))
	an = cm
	cn = fl - fm
	goto aD
aE:
	co = R
	goto aF
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, cr)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = fp
	goto aK
aL:
	cs = aP
	goto aM
o:
	aR = 25500128
	d = c + 12
	aS = c + 16
	fs = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if fs != 1 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	if cu&1024 != 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	fz = Fn5134(m, d)
	a = m.M
	b = m.StepsLeft
	if fz != 0 {
		goto t
	}
	v = 0
b:
	if v == 0 {
		p = aR
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if cG == cH {
		goto bh
	}
	if 1073741823 <= uint32(cG-cH) {
		goto bi
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if fQ == 1 {
		goto bj
	}
	m.StepsLeft = b - 1
	fS = Fn5138(m, c+12, cJ, 0)
	a = m.M
	b = m.StepsLeft
	A = fS
u:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = A
	if A == 0 {
		p = aR
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if cK&16 == 0 {
		goto bk
	}
	J = A
	aX = cK
bl:
	cM = J + 8
	cN = aX & 64
	if aX&1024 != 0 {
		goto bm
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cN != 0 {
		goto bn
	}
	a1 = f2
bo:
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	f3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1 + f3<<1
	cZ = c + 140
	f4 = m.G0
	L = f4 - 16
	m.G0 = L
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	au = f5 - W
	if 2 <= uint32(au) {
		goto bp
	}
	aw = 0
bq:
	c9 = aw + 1
	m.StepsLeft = b - 1
	da = Fn1061(m, c9)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto br
	}
	ay = da
	dc = au
bs:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = int32(uint32(dc) >> 1)
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aw
	if W != 0 {
		goto bt
	}
	dd = 2
bu:
	m.StepsLeft = b - 1
	Fn324(m, dd, L+12, ay, L+8)
	a = m.M
	b = m.StepsLeft
	f9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+aw))) = uint8(f9)
	de = ay
bv:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = de
	m.G0 = L + 16
	df = cZ
bw:
	ga = *(*int32)(unsafe.Add(a, uint32(df)))
	a4 = ga
bx:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4
	if dg != 0 {
		goto by
	}
	a5 = a4
bz:
	if a5 != 0 {
		goto bA
	}
	dh = 25500128
bB:
	p = dh
	goto a
t:
	fA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if cy&64 != 0 {
		goto bC
	}
	ao = fA
bD:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cy&1024 != 0 {
		goto bE
	}
	fF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(fF) < uint32(o+z) {
		goto bF
	}
	cE = z
bG:
	cF = o << 1
	if cF != 0 {
		goto bH
	}
bI:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fJ + o
bJ:
	v = 1
	goto b
bg:
	ft = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(fu) < uint32(cv+U) {
		goto bK
	}
	cw = cv
bL:
	if U != 0 {
		goto bM
	}
bN:
	fy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fy + U
	v = 1
	goto b
bK:
	m.StepsLeft = b - 1
	fv = Fn1105(m, aS, U)
	a = m.M
	b = m.StepsLeft
	if fv != 0 {
		fw = *(*int32)(unsafe.Add(a, uint32(d)+16))
		cw = fw
		goto bL
	}
	v = 0
	goto b
bM:
	fx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cu&64 != 0 {
		goto bO
	}
	cx = ft
bP:
	base.MemoryCopy(m, fx+cw, cx, U)
	goto bN
bO:
	cx = u + 8
	goto bP
bC:
	ao = u + 8
	goto bD
bQ:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	fB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(fB-z) < uint32(o) {
		goto bR
	}
	cz = z
bS:
	aT = cz + o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	if uint32(aT) < uint32(z) {
		goto bQ
	}
	if ao != 0 {
		goto bT
	}
	ap = 1
bU:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cA != 0 {
		goto bV
	}
	cB = 2
bW:
	cC = z<<1 + cB
	if uint32(o) <= 15 {
		goto bX
	}
	m.StepsLeft = b - 1
	Fn315(m, ap, o, cC, aT-z)
	a = m.M
	b = m.StepsLeft
	v = 1
	goto b
bR:
	m.StepsLeft = b - 1
	fC = Fn1106(m, aS, o)
	a = m.M
	b = m.StepsLeft
	if fC != 0 {
		fD = *(*int32)(unsafe.Add(a, uint32(d)+16))
		cz = fD
		goto bS
	}
	v = 0
	goto b
bT:
	ap = ao
	goto bU
bV:
	cB = cA
	goto bW
bX:
	if o == 0 {
		goto bY
	}
	aU = cC
	aV = ap
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(fE)
	cD = aV + 1
	if uint32(cD) < uint32(ap+o) {
		aU = aU + 2
		aV = cD
		goto bZ
	}
	goto bJ
bY:
	v = 1
	goto b
bF:
	m.StepsLeft = b - 1
	fG = Fn1106(m, aS, o)
	a = m.M
	b = m.StepsLeft
	if fG != 0 {
		fH = *(*int32)(unsafe.Add(a, uint32(d)+16))
		cE = fH
		goto bG
	}
	v = 0
	goto b
bH:
	fI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, fI+cE<<1, ao, cF)
	goto bI
bh:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+112))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[34])))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+448))
	A = fN
	goto u
bi:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(V)+160))
	cI = 1
	*(*int32)(unsafe.Add(a, uint32(V)+160)) = fO + cI
	m.StepsLeft = b - 1
	Fn11038(m, V, 129, 0, cI)
	a = m.M
	b = m.StepsLeft
	fP = *(*int32)(unsafe.Add(a, uint32(V)+160))
	*(*int32)(unsafe.Add(a, uint32(V)+160)) = fP - 1
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	p = aR
	goto a
bj:
	m.StepsLeft = b - 1
	fR = Fn5137(m, c+12, cJ, 0)
	a = m.M
	b = m.StepsLeft
	A = fR
	goto u
bk:
	cL = 0
	m.StepsLeft = b - 1
	aW = Fn5955(m, A, l0)
	a = m.M
	b = m.StepsLeft
	if aW == cL {
		a4 = cL
		goto bx
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aW)))
	J = aW
	aX = fT
	goto bl
bm:
	fU = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if cN != 0 {
		goto b0
	}
	aY = fU
b1:
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	fV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aY + fV
	cO = c + 140
	fW = m.G0
	K = fW - 16
	m.G0 = K
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = cP - aq
	if aZ != 0 {
		goto b2
	}
	ar = 0
b3:
	cT = ar + 1
	m.StepsLeft = b - 1
	cU = Fn1061(m, cT)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto b4
	}
	at = cU
	cW = aZ
b5:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ar
	if aq != 0 {
		goto b6
	}
	cX = 1
b7:
	m.StepsLeft = b - 1
	Fn317(m, cX, K+12, at, K+8)
	a = m.M
	b = m.StepsLeft
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(at+ar))) = uint8(f1)
	cY = at
b8:
	*(*int32)(unsafe.Add(a, uint32(cO))) = cY
	m.G0 = K + 16
	df = cO
	goto bw
b0:
	aY = cM
	goto b1
b2:
	a0 = aq
	cQ = aZ
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cR = cQ + int32(uint32(fX)>>7)
	cS = a0 + 1
	if uint32(cS) < uint32(cP) {
		a0 = cS
		cQ = cR
		goto b9
	}
	ar = cR
	goto b3
b4:
	as = 0
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	cV = Fn5610(m, fY, as, cT, as, l0)
	a = m.M
	b = m.StepsLeft
	if cV == as {
		cY = as
		goto b8
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	at = cV
	cW = fZ - f0
	goto b5
b6:
	cX = aq
	goto b7
bn:
	a1 = cM
	goto bo
bp:
	c0 = W + au&-2
	B = W
	N = int32(uint32(au) >> 1)
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if uint32(X) < 128 {
		av = B
		Y = N
		goto l
	}
	if X&63488 != 55296 {
		goto cb
	}
	c1 = 56320
	if X&c1 != c1 {
		goto cc
	}
cd:
	av = B
	Y = N + 2
l:
	c8 = av + 2
	if uint32(c8) < uint32(c0) {
		B = c8
		N = Y
		goto ca
	}
	aw = Y
	goto bq
ce:
	av = B
	Y = N + 2
	goto l
v:
	a3 = int32(uint32(c4) >> 11)
	c6 = c3
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = c6 + 1
	if a3 != 0 {
		a3 = int32(uint32(a3) >> 5)
		c6 = c7
		goto cf
	}
	av = c5
	Y = c7
	goto l
cb:
	c3 = N
	c4 = X
	c5 = B
	goto v
cg:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if c2&64512 != 56320 {
		goto ce
	}
	c3 = N - 1
	c4 = X<<10 + c2 - 56613888
	c5 = a2
	goto v
cc:
	a2 = B + 2
	if a2 != c0 {
		goto cg
	}
	goto cd
br:
	ax = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	db = Fn5610(m, f6, ax, c9, ax, l0)
	a = m.M
	b = m.StepsLeft
	if db == ax {
		de = ax
		goto bv
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = db
	dc = f7 - f8
	goto bs
bt:
	dd = W
	goto bu
by:
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(l2)))
	a5 = gb
	goto bz
bA:
	dh = a5
	goto bB
w:
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
	goto i
L:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dj == az {
		goto i
	}
	dk = dj
	goto w
K:
	di = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if di != az {
		dk = di
		goto w
	}
	goto i
G:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = a7 + 3936
	do = *(*int32)(unsafe.Add(a, uint32(a7)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = do
	*(*int32)(unsafe.Add(a, uint32(do))) = a6
	*(*int32)(unsafe.Add(a, uint32(a7)+3940)) = a6
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a9 + 3816
	dp = *(*int32)(unsafe.Add(a, uint32(a9)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dp
	*(*int32)(unsafe.Add(a, uint32(dp))) = a8
	*(*int32)(unsafe.Add(a, uint32(a9)+3820)) = a8
	goto J
}
func Fn6586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var bv, b, bw, U, bx, by, bz, V, bA, bB, W, bC, w, X, bD, bE int32
	var Y, Z, d, g, bF, aa, bG, ab, c, bH, bI, ac, x, bJ, bK, bL int32
	var ad, bM, bN, y, bO, ae, af, ag, ah, bP, bQ, z, bR, ai, aj, ak int32
	var al, bS, bT, A, bU, am, an, ao, B, bV, ap, aq, ar, as, bW, bX int32
	var q, bY, at, au, av, bZ, aw, ax, ay, az, b0, b1, C, b2, aA, aB int32
	var aC, r, b3, aD, aE, aF, b4, aG, aH, aI, aJ, b5, b6, l, b7, aK int32
	var aL, aM, b8, aN, aO, aP, b9, aQ, aR, aS, aT, ca, cb, f, aU, aV int32
	var aW, D, cc, cd, ce, cf, aX, aY, cg, ch, E, ci, aZ, j, cj, a0 int32
	var ck, n, a1, o, s, cl, cm, F, cn, co, cp, cq, G, cr, cs, a2 int32
	var a3, ct, cu, cv, a4, a5, a6, cw, cx, cy, cz, cA, cB, H, cC, h int32
	var a7, cD, cE, cF, cG, a8, cH, a9, ba, t, cI, cJ, cK, bb, bc, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, bd, cV, be, cW, I, J, cX int32
	var cY, cZ, c0, c1, K, c2, c3, c4, c5, L, bf, i, c6, c7, c8, bg int32
	var c9, bh, da, bi, bj, db, dc, dd, bk, bl, de, df, bm, dg, dh, di int32
	var dj, u, dk, dl, N, dm, dn, O, do, dp, dq, dr, p int32
	var v, ds, bn, bo, bp, dt, P, bq, br, bs, du, Q, k, R, S, T int64
	var bt, bu float64
	bv = m.G0
	b = bv - 112
	m.G0 = b
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if bw == 1 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	ci = *(*int32)(unsafe.Add(a, uint32(E)+52))
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	aZ = 52
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j + aZ
	if bn == 0 {
		goto p
	}
	bo = bn | -498216206336
q:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	cj = *(*int32)(unsafe.Add(a, uint32(j)+52))
	a0 = b + 96
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = b + 68
	bp = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j + 56
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	a1 = l0 + 24
	o = b + 48
	s = b + 40
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	dt = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(cl-16))) = dt
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	P = *(*int64)(unsafe.Add(a, uint32(b+104)))
	*(*int64)(unsafe.Add(a, uint32(cm-8))) = P
	if P&-4294967296 != -498216206336 {
		goto f
	}
	F = base.I32_wrap_i64(P)
	cn = *(*int32)(unsafe.Add(a, uint32(F)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+6)))
	if cq&2 == 0 {
		goto f
	}
	bq = *(*int64)(unsafe.Add(a, uint32(a1)))
	if bq&-4294967296 != -498216206336 {
		goto b
	}
	G = base.I32_wrap_i64(bq)
	cr = *(*int32)(unsafe.Add(a, uint32(G)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	a2 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if base.B2i32(a2 != 25515568)&base.B2i32(a2 != 25515592) != 0 {
		goto b
	}
	br = *(*int64)(unsafe.Add(a, uint32(G+16)))
	if br&96 != 0 {
		goto b
	}
	a3 = base.I32_wrap_i64(br)
	if a3&128|base.B2i32(a3&7 == 6) != 0 {
		goto b
	}
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(G+32))))
	if bs == 0 {
		goto b
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bs))+8)))
	if ct&14 == 0 {
		goto f
	}
b:
	cu = *(*int32)(unsafe.Add(a, uint32(o)))
	cv = *(*int32)(unsafe.Add(a, uint32(F+56)))
	a4 = *(*int32)(unsafe.Add(a, uint32(cv)+840))
	if a4 != 0 {
		goto r
	}
	a5 = F
s:
	*(*int64)(unsafe.Add(a, uint32(cu-8))) = base.I64_extend_i32_u(a5) | -498216206336
f:
	m.StepsLeft = e - 1
	a6 = Fn5155(m, j, o, 0, n)
	a = m.M
	e = m.StepsLeft
	if a6 != 0 {
		goto t
	}
u:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	if a6 == 0 {
		N = n
		goto i
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if Q&-4294967296 != -498216206336 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = base.I32_wrap_i64(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	cD = *(*int32)(unsafe.Add(a, uint32(h)+112))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[34])))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h + 52
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	cG = *(*int32)(unsafe.Add(a, uint32(h)+52))
	a8 = 48
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = b + a8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h + a8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cF
	cH = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	a9 = b + 104
	ba = b + 56
	t = b + 24
	cI = *(*int32)(unsafe.Add(a, uint32(a7)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bb = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	if bb != 0 {
		goto w
	}
x:
	m.StepsLeft = e - 1
	cL = Fn6978(m, h, t, ba, a9, s)
	a = m.M
	e = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	if cL != 0 {
		goto j
	}
	u = 0
g:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	N = u
i:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	p = N
d:
	m.G0 = b + 112
	m.StepsLeft = e
	return p
h:
	do = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	p = O
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(l1))) = -523986010112
	u = 1
	goto g
y:
	O = 0
	goto h
z:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
o:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+1260))))
	if bx != 0 {
		goto A
	}
B:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA-4)))
	if uint32(bB) <= uint32(bz) {
		goto C
	}
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bC)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(X-12)))
	if uint32(bD) <= uint32(w) {
		d = w
		goto k
	}
	v = *(*int64)(unsafe.Add(a, uint32(X+w<<3)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	bE = base.B2i32(v&-4294967296 == -506806140928)
	if bE&base.B2i32(base.I32_wrap_i64(v) != 1) != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v&-4294967296 == -506806140928 {
		d = Y
		goto k
	}
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y + Z
	p = Z
	goto d
A:
	m.StepsLeft = e - 1
	by = Fn5615(m, U)
	a = m.M
	e = m.StepsLeft
	if by == 0 {
		p = 0
		goto d
	}
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(l1))) = -523986010112
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(W)
	p = W
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g + 52
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aa = 48
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = b + aa
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g + aa
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	bG = *(*int32)(unsafe.Add(a, uint32(g)+48))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	if 0 <= d {
		goto D
	}
	c = b + 32
	if uint32(d) <= 999999 {
		goto E
	}
	if uint32(d) <= 99999999 {
		goto F
	}
	C = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto G
	}
	l = 1
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(l)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b7)
	aK = d - C*100000000
	aL = 1000000
	aM = base.I32_div_u_s(aK, aL)
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<(uint(l)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(b8)
	aN = aK - aM*aL
	aO = 10000
	aP = base.I32_div_u_s(aN, aO)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<(uint(l)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(b9)
	aQ = aN - aP*aO
	aR = 65535
	aS = 100
	aT = base.I32_div_u_s(aQ&aR, aS)
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<(uint(l)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(ca)
	cb = int32(*(*uint16)(unsafe.Add(a, uint32((aQ-aT*aS)&aR<<(uint(l)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cb)
	f = b + 42
a:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = e - 1
	aU = Fn6707(m, g, c, f-c, b+16)
	a = m.M
	e = m.StepsLeft
	if aU == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
H:
	aV = b + 104
	aW = b + 56
	D = l0 + 12
	cc = *(*int32)(unsafe.Add(a, uint32(D)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aX = *(*int32)(unsafe.Add(a, uint32(cf)+20))
	if aX == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if aY == 0 {
		goto l
	}
	m.StepsLeft = e - 1
	cg = m.T0[aY].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, D, aW, aV, l1)
	a = m.M
	e = m.StepsLeft
	O = cg
	goto h
D:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d<<(uint(ab)%32) | ab
	goto H
E:
	if uint32(d) <= 9999 {
		goto I
	}
	y = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto J
	}
	z = 1
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(z)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bR)
	ai = d - y*10000
	aj = 65535
	ak = 100
	al = base.I32_div_u_s(ai&aj, ak)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(al<<(uint(z)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bS)
	bT = int32(*(*uint16)(unsafe.Add(a, uint32((ai-al*ak)&aj<<(uint(z)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bT)
	f = b + 38
	goto a
I:
	if uint32(d) <= 99 {
		goto K
	}
	ac = d & 65535
	x = base.I32_div_u_s(ac, int32(100))
	if uint32(d) <= 999 {
		goto L
	}
	ad = 1
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(x<<(uint(ad)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32((d-x*100)&65535<<(uint(ad)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bN)
	f = b + 36
	goto a
K:
	if !(uint32(d) <= 9) {
		bI = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[106]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bI)
		f = b + 34
		goto a
	}
	bH = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
	f = b + 33
	goto a
L:
	bJ = x | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bJ)
	bK = base.I32_rem_u_s(ac, int32(100))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<1)+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bL)
	f = b + 35
	goto a
J:
	bO = y | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bO)
	ae = base.I32_rem_u_s(d, int32(10000))
	af = 100
	ag = base.I32_div_u_s(ae, af)
	ah = 1
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<(uint(ah)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bP)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32((ae-ag*af)&65535<<(uint(ah)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(bQ)
	f = b + 37
	goto a
F:
	A = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		q = 1
		bY = int32(*(*uint16)(unsafe.Add(a, uint32(A<<(uint(q)%32))+uint32(_consts[106]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bY)
		at = d - A*1000000
		au = 10000
		av = base.I32_div_u_s(at, au)
		bZ = int32(*(*uint16)(unsafe.Add(a, uint32(av<<(uint(q)%32))+uint32(_consts[106]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bZ)
		aw = at - av*au
		ax = 65535
		ay = 100
		az = base.I32_div_u_s(aw&ax, ay)
		b0 = int32(*(*uint16)(unsafe.Add(a, uint32(az<<(uint(q)%32))+uint32(_consts[106]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(b0)
		b1 = int32(*(*uint16)(unsafe.Add(a, uint32((aw-az*ay)&ax<<(uint(q)%32))+uint32(_consts[106]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b1)
		f = b + 40
		goto a
	}
	bU = A + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bU)
	am = base.I32_rem_u_s(d, int32(1000000))
	an = 10000
	ao = base.I32_div_u_s(am, an)
	B = 1
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<(uint(B)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(bV)
	ap = am - ao*an
	aq = 65535
	ar = 100
	as = base.I32_div_u_s(ap&aq, ar)
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(B)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(bW)
	bX = int32(*(*uint16)(unsafe.Add(a, uint32((ap-as*ar)&aq<<(uint(B)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(bX)
	f = b + 39
	goto a
G:
	b2 = C | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b2)
	aA = base.I32_rem_u_s(d, int32(100000000))
	aB = 1000000
	aC = base.I32_div_u_s(aA, aB)
	r = 1
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(r)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(b3)
	aD = aA - aC*aB
	aE = 10000
	aF = base.I32_div_u_s(aD, aE)
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aF<<(uint(r)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(b4)
	aG = aD - aF*aE
	aH = 65535
	aI = 100
	aJ = base.I32_div_u_s(aG&aH, aI)
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<(uint(r)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(b5)
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32((aG-aJ*aI)&aH<<(uint(r)%32))+uint32(_consts[106]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(b6)
	f = b + 41
	goto a
l:
	m.StepsLeft = e - 1
	ch = Fn6978(m, g, D, aW, aV, l1)
	a = m.M
	e = m.StepsLeft
	O = ch
	goto h
p:
	bo = -532575944704
	goto q
r:
	a5 = a4
	goto s
t:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	du = *(*int64)(unsafe.Add(a, uint32(cw-16)))
	*(*int64)(unsafe.Add(a, uint32(s))) = du
	goto u
v:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 8407075
	m.StepsLeft = e - 1
	Fn11038(m, cB, 73, b, 1)
	a = m.M
	e = m.StepsLeft
	N = n
	goto i
j:
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	R = k & -4294967296
	if R != -541165879296 {
		goto M
	}
	bf = base.I32_wrap_i64(k)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(bf != 0))
	if bf != 0 {
		goto c
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+112))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[34])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+1976))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(bg) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i + 52
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	bh = 48
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = b + bh
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i + bh
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	da = *(*int32)(unsafe.Add(a, uint32(i)+48))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da
	bi = b + 104
	bj = b + 56
	db = *(*int32)(unsafe.Add(a, uint32(bg)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bk = *(*int32)(unsafe.Add(a, uint32(dd)+20))
	if bk == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if bl == 0 {
		goto m
	}
	m.StepsLeft = e - 1
	de = m.T0[bl].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, t, bj, bi, l1)
	a = m.M
	e = m.StepsLeft
	bm = de
N:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	u = bm
	goto g
O:
	m.StepsLeft = e - 1
	cQ = m.T0[bc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, t, ba, a9, s)
	a = m.M
	e = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	if cQ != 0 {
		goto j
	}
	u = 0
	goto g
w:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if bc != 0 {
		goto O
	}
	goto x
M:
	if R == -515396075520 {
		goto P
	}
	if k&-17179869184 == -532575944704 {
		goto Q
	}
	if uint64(k) <= 18446743528248705023 {
		goto R
	}
	if R == -485331304448 {
		goto S
	}
	S = *(*int64)(unsafe.Add(a, uint32(s)))
	T = S & -4294967296
	if T != -493921239040 {
		goto T
	}
U:
	c5 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(S))+4))
	L = base.B2i32(c5 != 0)
V:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(L)
	if L == 0 {
		goto e
	}
	goto c
P:
	bd = base.I32_wrap_i64(k)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(bd != 0))
	if bd != 0 {
		goto c
	}
	goto e
Q:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cV)
	goto e
R:
	bt = base.F64_reinterpret_i64(k)
	bu = float64(0)
	be = base.F64_gt(bt, bu) | base.F64_lt(bt, bu)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(be)
	if be != 0 {
		goto c
	}
	goto e
S:
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cW)
	goto c
W:
	I = base.I32_wrap_i64(S)
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if cX&48 != 0 {
		K = J
		goto n
	}
	cY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ != 25437567 {
		K = J
		goto n
	}
	m.StepsLeft = e - 1
	c0 = Fn5119(m, I)
	a = m.M
	e = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	K = c1
n:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+4)))
	L = base.B2i32(c4&64 == 0)
	goto V
T:
	if T == -489626271744 {
		goto U
	}
	if T == -498216206336 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = e - 1
	df = Fn6978(m, i, t, bj, bi, l1)
	a = m.M
	e = m.StepsLeft
	bm = df
	goto N
}
func Fn6786(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, p, ac, g, e, q, ad, ae, af, h, r, ag, ah, ai, s int32
	var t, u, aj, ak, al, v, w, am, an, i, ao, ap, aq, ar, j, as int32
	var at, x, y, au, k, f, z, av, aw, ax, l, A, ay, az, aA, B int32
	var C, D, aB, aC, aD, E, F, aE, aF, n, aG, aH, aI, aJ, o, aK int32
	var aL, G int32
	var H, I, aM, J, K, aN, L, N, aO, O, P, aP, Q, R, aQ, S int64
	var T, aR, U, V, aS, W, X, aT, Y, Z, aU, aa, ab, aV int64
	c = m.G0
	b = c + -64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = 0
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
			e = ac + g
			q = e + 16
			H = *(*int64)(unsafe.Add(a, uint32(q)))
			if 18446743571198377984 <= uint64(H) {
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8395818
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
				ad = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ad)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
				m.StepsLeft = d - 1
				Fn3522(m, c+-40, c+-16, c+-52)
				a = m.M
				d = m.StepsLeft
				ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if ae == 0 {
				} else {
					I = *(*int64)(unsafe.Add(a, uint32(b)+24))
					aM = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if I == aM {
					} else {
						*(*int64)(unsafe.Add(a, uint32(q))) = I
					}
				}
				af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				h = af + 1
			} else {
				h = 1
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
			r = e + 24
			J = *(*int64)(unsafe.Add(a, uint32(r)))
			if 18446743571198377984 <= uint64(J) {
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8395818
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
				ag = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ag)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
				m.StepsLeft = d - 1
				Fn3522(m, c+-40, c+-16, c+-52)
				a = m.M
				d = m.StepsLeft
				ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if ah == 0 {
				} else {
					K = *(*int64)(unsafe.Add(a, uint32(b)+24))
					aN = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if K == aN {
					} else {
						*(*int64)(unsafe.Add(a, uint32(r))) = K
					}
				}
				ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				s = ai
			} else {
				s = h
			}
			t = s + 1
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
			u = e + 32
			L = *(*int64)(unsafe.Add(a, uint32(u)))
			if 18446743571198377984 <= uint64(L) {
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8395818
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
				aj = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aj)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
				m.StepsLeft = d - 1
				Fn3522(m, c+-40, c+-16, c+-52)
				a = m.M
				d = m.StepsLeft
				ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if ak == 0 {
				} else {
					N = *(*int64)(unsafe.Add(a, uint32(b)+24))
					aO = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if N == aO {
					} else {
						*(*int64)(unsafe.Add(a, uint32(u))) = N
					}
				}
				al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				v = al
			} else {
				v = t
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v + 1
			w = e + 40
			O = *(*int64)(unsafe.Add(a, uint32(w)))
			if uint64(O) < 18446743571198377984 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8395818
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
				am = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(am)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
				m.StepsLeft = d - 1
				Fn3522(m, c+-40, c+-16, c+-52)
				a = m.M
				d = m.StepsLeft
				an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if an == 0 {
				} else {
					P = *(*int64)(unsafe.Add(a, uint32(b)+24))
					aP = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if P == aP {
					} else {
						*(*int64)(unsafe.Add(a, uint32(w))) = P
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
			i = e + 8
			Q = *(*int64)(unsafe.Add(a, uint32(i)))
			if 18446743571198377984 <= uint64(Q) {
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8395818
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
				ao = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ao)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
				m.StepsLeft = d - 1
				Fn3522(m, c+-40, c+-16, c+-52)
				a = m.M
				d = m.StepsLeft
				ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if ap == 0 {
				} else {
					R = *(*int64)(unsafe.Add(a, uint32(b)+24))
					aQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if R == aQ {
					} else {
						*(*int64)(unsafe.Add(a, uint32(i))) = R
					}
				}
			} else {
				aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				ar = *(*int32)(unsafe.Add(a, uint32(aq)+68))
				j = *(*int32)(unsafe.Add(a, uint32(ar)+1284))
				if j == 0 {
				} else {
					as = *(*int32)(unsafe.Add(a, uint32(j)))
					at = *(*int32)(unsafe.Add(a, uint32(as)+28))
					m.StepsLeft = d - 1
					m.T0[at].(func(*base.Module, int32, int32, int32))(m, j, l1, i)
					a = m.M
					d = m.StepsLeft
				}
			}
			x = g + 56
			if p*56 != x {
				g = x
				continue
			}
			break
			break
		}
	} else {
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		k = 0
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
			f = k + au
			z = f + 16
			S = *(*int64)(unsafe.Add(a, uint32(z)))
			if 18446743571198377984 <= uint64(S) {
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8395818
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
				av = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(av)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
				m.StepsLeft = d - 1
				Fn3522(m, c+-40, c+-16, c+-52)
				a = m.M
				d = m.StepsLeft
				aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if aw == 0 {
				} else {
					T = *(*int64)(unsafe.Add(a, uint32(b)+24))
					aR = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if T == aR {
					} else {
						*(*int64)(unsafe.Add(a, uint32(z))) = T
					}
				}
				ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				l = ax + 1
			} else {
				l = 1
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
			A = f + 24
			U = *(*int64)(unsafe.Add(a, uint32(A)))
			if 18446743571198377984 <= uint64(U) {
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8395818
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
				ay = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ay)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
				m.StepsLeft = d - 1
				Fn3522(m, c+-40, c+-16, c+-52)
				a = m.M
				d = m.StepsLeft
				az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if az == 0 {
				} else {
					V = *(*int64)(unsafe.Add(a, uint32(b)+24))
					aS = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if V == aS {
					} else {
						*(*int64)(unsafe.Add(a, uint32(A))) = V
					}
				}
				aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				B = aA
			} else {
				B = l
			}
			C = B + 1
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
			D = f + 32
			W = *(*int64)(unsafe.Add(a, uint32(D)))
			if 18446743571198377984 <= uint64(W) {
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8395818
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
				aB = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aB)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
				m.StepsLeft = d - 1
				Fn3522(m, c+-40, c+-16, c+-52)
				a = m.M
				d = m.StepsLeft
				aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if aC == 0 {
				} else {
					X = *(*int64)(unsafe.Add(a, uint32(b)+24))
					aT = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if X == aT {
					} else {
						*(*int64)(unsafe.Add(a, uint32(D))) = X
					}
				}
				aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				E = aD
			} else {
				E = C
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E + 1
			F = f + 40
			Y = *(*int64)(unsafe.Add(a, uint32(F)))
			if uint64(Y) < 18446743571198377984 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8395818
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
				aE = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aE)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
				m.StepsLeft = d - 1
				Fn3522(m, c+-40, c+-16, c+-52)
				a = m.M
				d = m.StepsLeft
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if aF == 0 {
				} else {
					Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
					aU = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if Z == aU {
					} else {
						*(*int64)(unsafe.Add(a, uint32(F))) = Z
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
			n = f + 8
			aa = *(*int64)(unsafe.Add(a, uint32(n)))
			if 18446743571198377984 <= uint64(aa) {
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8395818
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
				aG = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aG)
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
				m.StepsLeft = d - 1
				Fn3522(m, c+-40, c+-16, c+-52)
				a = m.M
				d = m.StepsLeft
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
				if aH == 0 {
				} else {
					ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
					aV = *(*int64)(unsafe.Add(a, uint32(b)+48))
					if ab == aV {
					} else {
						*(*int64)(unsafe.Add(a, uint32(n))) = ab
					}
				}
			} else {
				aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				aJ = *(*int32)(unsafe.Add(a, uint32(aI)+68))
				o = *(*int32)(unsafe.Add(a, uint32(aJ)+1284))
				if o == 0 {
				} else {
					aK = *(*int32)(unsafe.Add(a, uint32(o)))
					aL = *(*int32)(unsafe.Add(a, uint32(aK)+28))
					m.StepsLeft = d - 1
					m.T0[aL].(func(*base.Module, int32, int32, int32))(m, o, l1, n)
					a = m.M
					d = m.StepsLeft
				}
			}
			G = k + 56
			if y*56 != G {
				k = G
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn7014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bd, c, x, be, bf, aj, bg, ak, q, al, bh, bi, bj, F, bk, am int32
	var bl, bm, bn, bo, bp, bq, br, bs, e, y, o, an, G, r, ao, bt int32
	var bu, ap, H, I, J, aq, bv, bw, bx, by, bz, bA, ar, bB, bC, as int32
	var bD, bE, bF, at, bG, bH, bI, f, bJ, au, bK, bL, bM, av, bN, bO int32
	var aw, z, ax, K, bP, ay, bQ, az, aA, bR, bS, bT, bU, aB, u, aC int32
	var aD, bV, bW, bX, bY, bZ, l, j, b0, b1, aE, b2, L, v, A, b3 int32
	var N, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, d, aF, s, aG, ce int32
	var cf, aH, O, P, Q, aI, cg, ch, ci, cj, ck, cl, aJ, cm, cn, k int32
	var aK, co, cp, cq, cr, cs, R, aL, ct, cu, cv, S, cw, cx, cy, cz int32
	var T, cA, g, t, p, cB, B, C, aM, cC, cD, cE, aN, U, aO, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aP, cR, n, V, cS int32
	var cT, h, W, X, Y, cU, cV, aQ, cW, cX, cY, cZ, c0, c1, aR, Z int32
	var c2, aa, ab, c3, c4, aS, c5, aT, c6, aU, aV, c7, aW, aX, c8, c9 int32
	var aY, aZ, w, da, db, ac, dc, dd, de, df, ad, dg, dh, a0, a1, di int32
	var dj, dk, a2, a3, ae, dl, dm, dn, do, dp, dq, dr, i int32
	var a4, a5, af, a6, a7, ds, dt, D, a8, ag, E, du, dv, a9, ah, dw int64
	var dx, ai, ba, bb, bc, dy int64
	_, _ = cn, cw
	bd = m.G0
	c = bd - 96
	m.G0 = c
	switch l6&255 - 3 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	if l5&8 == 0 {
		goto x
	}
	aa = int32(uint32(l5) >> 8)
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	aS = int32(uint32(c4)>>6) & 31
	if uint32(aa) < uint32(aS) {
		goto y
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	aT = c5 + (aa-aS)<<3
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if aU == 0 {
		goto A
	}
	aV = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aW = 8
	aX = c + aW
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c7
	a9 = -498216206336
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(aU) | a9
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 60
	ah = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0 + 56
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c8
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aX
	aY = 16
	aZ = c + aY
	w = c + 40
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	dx = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(da-aY))) = dx
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(db-aW))) = ai
	if ai&-4294967296 != a9 {
		goto i
	}
	ac = base.I32_wrap_i64(ai)
	dc = *(*int32)(unsafe.Add(a, uint32(ac)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de)+6)))
	if df&2 == 0 {
		goto i
	}
	ba = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if ba&-4294967296 != -498216206336 {
		goto d
	}
	ad = base.I32_wrap_i64(ba)
	dg = *(*int32)(unsafe.Add(a, uint32(ad)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a0 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if base.B2i32(a0 != 25515568)&base.B2i32(a0 != 25515592) != 0 {
		goto d
	}
	bb = *(*int64)(unsafe.Add(a, uint32(ad+16)))
	if bb&96 != 0 {
		goto d
	}
	a1 = base.I32_wrap_i64(bb)
	if a1&128|base.B2i32(a1&7 == 6) != 0 {
		goto d
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(ad+32))))
	if bc == 0 {
		goto d
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(bc))+8)))
	if di&14 == 0 {
		goto i
	}
d:
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	dk = *(*int32)(unsafe.Add(a, uint32(ac+56)))
	a2 = *(*int32)(unsafe.Add(a, uint32(dk)+840))
	if a2 != 0 {
		goto B
	}
	a3 = ac
C:
	*(*int64)(unsafe.Add(a, uint32(dj-8))) = base.I64_extend_i32_u(a3) | -498216206336
i:
	m.StepsLeft = b - 1
	ae = Fn5155(m, l0, w, 0, 4)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto D
	}
E:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	if ae != 0 {
		goto F
	}
G:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	i = ae
a:
	m.G0 = c + 96
	m.StepsLeft = b
	return i
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	as = *(*int32)(unsafe.Add(a, uint32(bC)))
	if base.B2i32(uint32(as) < 25494080)|base.B2i32(25494368 <= uint32(as)) == 0 {
		goto H
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(a6&-4294967296 != -498216206336)|base.B2i32(ar != base.I32_wrap_i64(a6)) == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	bE = Fn7015(m, l0, l1, l2, l3, l7)
	a = m.M
	b = m.StepsLeft
	i = bE
	goto a
v:
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+8)))
	if bf&32 != 0 {
		goto J
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(a4&-4294967296 != -498216206336)|base.B2i32(x != base.I32_wrap_i64(a4)) == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	bA = Fn7015(m, l0, l1, l2, l3, l7)
	a = m.M
	b = m.StepsLeft
	i = bA
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 9
	i = 1
	goto a
K:
	aj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aj-16)))
	ak = aj + l5<<3
	a5 = *(*int64)(unsafe.Add(a, uint32(ak)))
	if uint64(a5) < 18446743571198377984 {
		goto e
	}
	q = base.I32_wrap_i64(a5)
	al = q & -1048576
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if bh != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(al)+32))
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)+8))))
	if bj == 0 {
		goto e
	}
	F = q & -1048576
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F|int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(bk)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(F)+32))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if bl == 1 {
		goto L
	}
M:
	bq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, bq, q, bs)
	a = m.M
	b = m.StepsLeft
e:
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = af
	if uint64(af) < 18446743571198377984 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(af)&-1048576)))
	if e == 0 {
		goto j
	}
	y = 1
	o = int32(uint32(bg)>>21) + l5
	an = *(*int32)(unsafe.Add(a, uint32(e)+188))
	G = x | y
	if an != G {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(o) < uint32(r) {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ap = bu + r
	if uint32(ap) < uint32(o) {
		goto k
	}
	H = o + y
	I = ap
O:
	if uint32(o) < uint32(r) {
		goto P
	}
	J = r
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = J
	if uint32(H) < uint32(I) {
		goto R
	}
	aq = H
S:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aq - J
j:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	i = 1
	goto a
L:
	bm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+68))
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo+172)))
	if bn != bp {
		goto e
	}
	goto M
k:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bv != 1 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G&-1048576)))
	if bw != 0 {
		goto l
	}
	if an != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = G
	by = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(by) < uint32(bz) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
l:
	goto j
N:
	ao = o + y
	if uint32(ao) < uint32(r) {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+196))
	H = ao
	I = bt + r
	goto O
P:
	J = o
	goto Q
R:
	aq = I
	goto S
V:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	bx = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		goto V
	}
	goto U
H:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 603
	i = 1
	goto a
I:
	m.StepsLeft = b - 1
	bD = Fn6197(m, l0, l4, base.I64_extend_i32_u(l5), l2, l7)
	a = m.M
	b = m.StepsLeft
	i = bD
	goto a
x:
	if l5&4 == 0 {
		goto W
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	if a7&-4294967296 != -498216206336 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bF != base.I32_wrap_i64(a7) {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(l4)))
	bG = *(*int32)(unsafe.Add(a, uint32(at)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+9)))
	if bH&200 != 0 {
		goto X
	}
	l = at
Y:
	if l5&24 == 0 {
		goto Z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	T = *(*int32)(unsafe.Add(a, uint32(cz)))
	if T == 25358736 {
		goto aa
	}
	if T == 25454128 {
		goto ab
	}
	if T != 25454104 {
		goto ac
	}
ab:
	cT = m.G0
	h = cT - 48
	m.G0 = h
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W&1 == 0 {
		goto m
	}
	X = int32(uint32(W) >> 1)
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	cU = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	if uint32(int32(uint32(cU)>>5)) <= uint32(X) {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if aQ != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	Fn5260(m, Y, X, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	aR = 1
af:
	m.G0 = h + 48
	Z = aR
r:
	i = Z
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 9
	i = 1
	goto a
q:
	m.StepsLeft = b - 1
	c2 = Fn7015(m, l0, l1, l2, l3, l7)
	a = m.M
	b = m.StepsLeft
	i = c2
	goto a
X:
	bI = m.G0
	f = bI - 32
	m.G0 = f
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bJ&1 != 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(l4)))
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+9)))
	if bL&128 == 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = au
	m.StepsLeft = b - 1
	Fn7027(m, f+8, bM+2448, f+28)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if av == 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(bO) <= 1 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn7023(m, aw, l0, l5)
	a = m.M
	b = m.StepsLeft
g:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if l5&16 == 0 {
		goto ag
	}
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if aA&16384 != 0 {
		goto ai
	}
	aB = aA
aj:
	if aB&2048 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = u & 7
	if aC == 0 {
		goto ak
	}
	aD = 1
	if u&aD != 0 {
		D = base.I64_extend_i32_u(int32(uint32(u)>>(uint(aD)%32))) | -541165879296
		goto o
	}
	if aC != 4 {
		D = -523986010112
		goto o
	}
	D = base.I64_extend_i32_u(u&-8) | -485331304448
o:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0 + 52
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bV
	m.StepsLeft = b - 1
	bW = Fn6408(m, l0, 8500780, l4, f+16)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto al
	}
am:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
n:
	m.G0 = f + 32
	bZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = bZ
	goto Y
ag:
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	K = int32(uint32(l5) >> 8)
	bP = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = int32(uint32(bP)>>6) & 31
	if uint32(K) < uint32(ay) {
		goto an
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	az = bQ + (K-ay)<<3
ao:
	dt = *(*int64)(unsafe.Add(a, uint32(az)))
	if ds == dt {
		goto n
	}
	goto ah
an:
	az = z + K<<3 + 16
	goto ao
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6409(m, l0, z, bR)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(l4)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	aB = bU
	goto aj
ak:
	D = base.I64_extend_i32_u(u) | -489626271744
	goto o
al:
	m.StepsLeft = b - 1
	Fn1113(m, l0)
	a = m.M
	b = m.StepsLeft
	goto am
ac:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cR = m.G0
	n = cR - 1056
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 8579281
	V = n + 32
	m.StepsLeft = b - 1
	Fn3720(m, V, 8452071, n+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	cS = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	Fn973(m, cS, 8631474, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = V
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	j = int32(uint32(l5) >> 8)
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	aE = int32(uint32(b1)>>6) & 31
	if uint32(j) < uint32(aE) {
		goto aq
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	L = b2 + (j-aE)<<3
ar:
	a8 = *(*int64)(unsafe.Add(a, uint32(L)))
	if uint64(a8) < 18446743571198377984 {
		goto f
	}
	v = base.I32_wrap_i64(a8)
	A = v & -1048576
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b3 != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+32))
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)+8))))
	if b4 == 0 {
		goto f
	}
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(b5)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto f
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if b6 == 1 {
		goto as
	}
at:
	cb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc<<2)+uint32(_consts[36])))
	m.StepsLeft = b - 1
	Fn3508(m, cb, v, cd)
	a = m.M
	b = m.StepsLeft
f:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(L))) = ag
	if uint64(ag) < 18446743571198377984 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ag)&-1048576)))
	if d == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aF != l {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(j) < uint32(s) {
		goto au
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aH = cf + s
	if uint32(aH) < uint32(j) {
		goto p
	}
	O = j + 1
	P = aH
av:
	if uint32(j) < uint32(s) {
		goto aw
	}
	Q = s
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = Q
	if uint32(O) < uint32(P) {
		goto ay
	}
	aI = O
az:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aI - Q
b:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	Z = 1
	goto r
aq:
	L = l + j<<3 + 16
	goto ar
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+68))
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9+172)))
	if b8 != ca {
		goto f
	}
	goto at
p:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if cg != 1 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if ch != 0 {
		goto b
	}
	if aF != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = l
	cj = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(cj) < uint32(ck) {
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+272)))
	if cl == 0 {
		goto aC
	}
aD:
	k = *(*int32)(unsafe.Add(a, uint32(d)+256))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+144))
	co = *(*int32)(unsafe.Add(a, uint32(aK)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+968))
	if cp == 3 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)+204))
	if cq != 99 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+20))
	R = cs - 1
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(aL) <= uint32(R) {
		goto aE
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+R<<2)))
	*(*int32)(unsafe.Add(a, uint32(k)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(k))) = cu - -1048576
	cv = *(*int32)(unsafe.Add(a, uint32(aK)))
	S = *(*int32)(unsafe.Add(a, uint32(cv)+68))
	cw = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(S)+1260)), base.Ui32(int32(1))))
	cx = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(S)+1276)), uint32(cx))
	m.StepsLeft = b - 1
	Fn7353(m, S)
	a = m.M
	b = m.StepsLeft
s:
	goto b
au:
	aG = j + 1
	if uint32(aG) < uint32(s) {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+196))
	O = aG
	P = ce + s
	goto av
aw:
	Q = j
	goto ax
ay:
	aI = P
	goto az
aA:
	m.StepsLeft = b - 1
	ci = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto ap
	}
	goto aB
aC:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+272)) = uint8(aJ)
	cm = *(*int32)(unsafe.Add(a, uint32(d)+252))
	cn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cm)+2284)), base.Ui32(aJ)))
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn10874(m, R, aL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cA = m.G0
	g = cA - 48
	m.G0 = g
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	if E&-4294967296 != -541165879296 {
		goto c
	}
	t = base.I32_wrap_i64(E)
	if t < 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	B = cB - 16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C&2 != 0 {
		goto c
	}
	du = int64(*(*uint32)(unsafe.Add(a, uint32(B)+12)))
	if uint64(du) <= uint64(E&2147483647) {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if cC&4 != 0 {
		goto c
	}
	if C&256 == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aM)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cE)))
	U = *(*int32)(unsafe.Add(a, uint32(aN)+96))
	aO = aN + 92
	if U == aO {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if C&32|base.B2i32(cF != aO) != 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if cG != p {
		goto u
	}
c:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 0
	cN = 117
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cM
	m.StepsLeft = b - 1
	cO = Fn1148(m, l0, l4, g+24, l7)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	aP = cO
aF:
	m.G0 = g + 48
	Z = aP
	goto r
h:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(cL-4))) = t
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	aP = 1
	goto aF
u:
	cH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(t) < uint32(cI) {
		goto aG
	}
aH:
	if uint32(cH) <= uint32(t) {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+8)))
	if cK&2 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6983(m, p, l0, t)
	a = m.M
	b = m.StepsLeft
	goto h
t:
	if C&32 != 0 {
		goto c
	}
	goto u
aG:
	m.StepsLeft = b - 1
	Fn1147(m, p, l0, t)
	a = m.M
	b = m.StepsLeft
	goto aH
m:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h + 8 | 4
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25358768
	cY = 64
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(cY)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cX
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = dv
	m.StepsLeft = b - 1
	cZ = Fn7000(m, l0, l4, l1, h+24, l7)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	aR = cZ
	goto af
ad:
	cW = *(*int32)(unsafe.Add(a, uint32(aQ+int32(uint32(W)>>4)&268435452)))
	if int32(uint32(cW)>>(uint(X)%32))&1 != 0 {
		goto m
	}
	goto ae
y:
	aT = ab + aa<<3 + 16
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 41
	i = 1
	goto a
B:
	a3 = a2
	goto C
D:
	dl = *(*int32)(unsafe.Add(a, uint32(w)))
	dy = *(*int64)(unsafe.Add(a, uint32(dl-16)))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = dy
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	goto G
}
func Fn7279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bZ, c, b0, b1, aX, b2, aY, X, Y, b3, A, b4, b5, b6, b7 int32
	var b8, b9, ca, Z, cb, H, cc, h, cd, I, ce, aZ, a0, a1, cf, cg int32
	var ch, aa, ci, cj, ck, cl, cm, a2, J, a3, ab, cn, co, cp, cq, ac int32
	var ad, K, ae, a4, o, a5, a6, a7, a8, cr, af, a9, cs, ct, ba, cu int32
	var bb, cv, ag, cw, cx, ah, ai, cy, p, cz, cA, v, cB, aj, bc, cC int32
	var ak, cD, al, bd, cE, am, be, bf, cF, cG, an, cH, cI, cJ, cK, cL int32
	var e, ao, ap, cM, bg, bh, cN, cO, bi, cP, cQ, cR, cS, cT, cU, cV int32
	var L, cW, cX, cY, aq, cZ, c0, ar, as, c1, q, c2, c3, w, c4, at int32
	var bj, c5, au, c6, av, bk, c7, aw, bl, bm, c8, c9, ax, da, db, dc int32
	var dd, de, f, ay, az, df, bn, bo, dg, dh, bp, di, dj, dk, dl, dm int32
	var dn, do, N, dp, dq, bq, br, dr, bs, aA, ds, dt, du, dv, dw, dx int32
	var dy, O, aB, d, s, dz, P, dA, aC, bt, bu, dB, j, bv, bw, aD int32
	var dC, k, dD, dE, bx, dF, dG, dH, dI, dJ, dK, dL, Q, t, by, dM int32
	var dN, dO, aE, aF, dP, r, dQ, dR, x, dS, aG, bz, dT, aH, dU, aI int32
	var bA, dV, aJ, bB, bC, dW, dX, aK, dY, dZ, d0, d1, d2, bD, bE, y int32
	var i, d3, aL, B, d4, bF, bG, d5, aM, d6, d7, bH, bI, d8, d9, ea int32
	var eb, aN, ec, ed, ee, ef, eg, bJ, aO, eh, l, ei, ej, bK, ek, el int32
	var em, en, eo, ep, eq, R, er, es, aP, et, g, aQ, aR, eu, bL, bM int32
	var ev, ew, bN, ex, ey, ez, eA, eB, eC, eD, S, eE, eF, z, C, bO int32
	var eG, bP, D, E, eH, eI, F, bQ, eJ, bR, u, G, eK, eL, eM, n int32
	var eN, eO, bS, eP, eQ, bT, eR, eS, bU, bV, bW, bX int32
	var eT, T, eU, aS, eV, eW, U, eX, aT, eY, eZ, aU, aV, e0, bY, e1 int64
	var e2, V, e3, aW, e4, e5 int64
	_, _ = ee, eM
	W = 0
	bZ = m.G0
	c = bZ - 240
	m.G0 = c
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+88))
	if b1 == W {
		goto w
	}
	Y = 0
	b3 = m.G0
	A = b3 - 16
	m.G0 = A
	b4 = *(*int32)(unsafe.Add(a, _consts[108]))
	if b4 == Y {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[109]))
	if b5 == 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[110]))
	if b6 == 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[111]))
	if b7 == 0 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[112]))
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b8)))))
	if b9 < 3 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ca == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Y
	m.StepsLeft = b - 1
	Z = Fn5133(m, 8526908, Y)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Z
	cb = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, cb, 3, 8452465, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = A + 16
	H = 0
	cc = m.G0
	h = cc - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = H
	cd = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(cd)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	m.StepsLeft = b - 1
	I = Fn6851(m, l0, 25380976, 8637760, h+16)
	a = m.M
	b = m.StepsLeft
	if I == H {
		goto x
	}
	aZ = I + 16
	*(*int64)(unsafe.Add(a, uint32(aZ))) = -541165879296
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if a0&512 != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0 + 12
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ch
	ab = aZ
A:
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = base.I64_extend_i32_u(H|cn) | -541165879288
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = cp
	ad = co
	K = cq
n:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	m.G0 = h + 32
	ae = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = K
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 212
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = a4
	if K != 0 {
		goto B
	}
	bU = a4
	bV = W
	bW = ae
C:
	*(*int32)(unsafe.Add(a, uint32(bW))) = bU
	bX = bV
D:
	m.G0 = c + 240
	m.StepsLeft = b
	return bX
w:
	aX = 0
	b2 = m.G0
	aY = 16
	X = b2 - aY
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aX
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8581897, 1, aX)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + aY
	bX = W
	goto D
x:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	ac = ce
	ad = l0 + 12
	K = H
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = I
	aa = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ci
	m.StepsLeft = b - 1
	cj = Fn1962(m, l0, h+24)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	a2 = 0
	if cj != 0 {
		goto E
	}
	J = a2
F:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a3
	if J == 0 {
		ac = a3
		ad = aa
		K = a2
		goto n
	}
	ab = J + 16
	goto A
y:
	if a0&1024 == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+832)))
	if cf&1 != 0 {
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+961)))
	if cg != 0 {
		goto e
	}
	goto z
E:
	J = ck
	goto F
B:
	o = c + 220
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = l1
	a5 = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = a5
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(base.B2i32(eT == -506806140923))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 34359738368
	a6 = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = a6
	a7 = c + 168
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = a7
	a8 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25362108
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 32 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a6
	a9 = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 144
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8637788
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(af)
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+340))
	ba = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ba == af {
		goto G
	}
	bb = 25355324
	m.StepsLeft = b - 1
	cv = m.T0[ba].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 1, bb, 3, c+152, bb, c+48, 25355312, c+31)
	a = m.M
	b = m.StepsLeft
	if cv == 0 {
		goto H
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	if cY != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8513106
	aq = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 121, c, 1)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cZ < 2 {
		n = aq
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = l0 + 52
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = c0
	ar = c + 232
	as = 0
	c1 = m.G0
	q = c1 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l0 + 12
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + 4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c2
	m.StepsLeft = b - 1
	c3 = Fn6741(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	if c3 == as {
		ax = as
		goto p
	}
	w = l0 + 1128
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if w == c4 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c5
	au = l0 + 1104
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if au == c6 {
		goto K
	}
L:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if w == c7 {
		goto M
	}
N:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bm
	c8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if c8 == bm {
		ax = 1
		goto p
	}
	m.StepsLeft = b - 1
	c9 = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = c9
p:
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	db = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	m.G0 = q + 16
	if ax == 0 {
		goto O
	}
	de = m.G0
	f = de - 96
	m.G0 = f
	ay = 1
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int64)(unsafe.Add(a, uint32(az+16)))
	if base.I32_wrap_i64(U)&ay != 0 {
		N = ay
		goto f
	}
	if base.B2i32(U&8 == 0) == 0 {
		goto P
	}
	bn = 32
	eX = *(*int64)(unsafe.Add(a, uint32(az+bn)))
	bo = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = eX
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = dg
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bo
	aT = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 24
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + 60
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = aT
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = l0 + 56
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 88
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = dh
	eY = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = eY
	m.StepsLeft = b - 1
	di = Fn5157(m, l0, f+bn, 8637704, f+40, f+16, bp)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(f)+60))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	do = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	N = di
f:
	m.G0 = f + 96
	dp = *(*int32)(unsafe.Add(a, uint32(c)+224))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	if N == 0 {
		n = aq
		goto a
	}
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+220)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eZ | -498216206336
	n = 1
a:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8637672
	eN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO
	bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if a9 != bS {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 25362068
	eP = *(*int32)(unsafe.Add(a, uint32(c)+144))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eQ
	bT = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if a7 != bT {
		goto S
	}
T:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+212))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+216))
	bU = eS
	bV = n
	bW = eR
	goto C
o:
	bq = 0
	m.StepsLeft = b - 1
	br = Fn1061(m, 116)
	a = m.M
	b = m.StepsLeft
	if br == bq {
		goto U
	}
	d = br
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25455728
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(s)
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dz
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(s)
	P = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	dA = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dA
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC + 3816
	bt = *(*int32)(unsafe.Add(a, uint32(aC)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = P
	*(*int32)(unsafe.Add(a, uint32(aC)+3820)) = P
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25519924
	*(*int32)(unsafe.Add(a, uint32(d))) = 25519876
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = aV
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = aV
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = s
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(s)
	bu = d + 100
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bu
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bu
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 17179869184
	if l1 == s {
		goto W
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(t)
	if l1 == 1 {
		goto X
	}
	by = l2 + 24
Y:
	m.StepsLeft = b - 1
	dM = Fn7098(m, c+16, l0, by)
	a = m.M
	b = m.StepsLeft
	if dM != 0 {
		goto Z
	}
aa:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dN < 2 {
		z = t
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = l0 + 52
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = dO
	aE = c + 232
	aF = 0
	dP = m.G0
	r = dP - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l0 + 12
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dQ
	m.StepsLeft = b - 1
	dR = Fn6741(m, l0, aE)
	a = m.M
	b = m.StepsLeft
	if dR == aF {
		aK = aF
		goto q
	}
	x = l0 + 1128
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if x == dS {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dT
	aH = l0 + 1104
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aH == dU {
		goto ad
	}
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if x == dV {
		goto af
	}
ag:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bC
	dW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if dW == bC {
		aK = 1
		goto q
	}
	m.StepsLeft = b - 1
	dX = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	aK = dX
q:
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	m.G0 = r + 16
	if aK != 0 {
		goto ah
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1
	z = t
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C == 0 {
		u = d
		G = z
		goto c
	}
	bO = 1
	eG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(bO)))
	if eG != bO {
		u = d
		G = z
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 0
	if bP != 0 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	u = d
	G = z
c:
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	m.StepsLeft = b - 1
	eM = m.T0[eL].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	n = G
	goto a
G:
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(cu)
	goto o
H:
	ag = 0
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if cw < 2 {
		n = ag
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = l0 + 52
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = cx
	ah = c + 232
	ai = 0
	cy = m.G0
	p = cy - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l0 + 12
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cz
	m.StepsLeft = b - 1
	cA = Fn6741(m, l0, ah)
	a = m.M
	b = m.StepsLeft
	if cA == ai {
		an = ai
		goto r
	}
	v = l0 + 1128
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if v == cB {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cC
	ak = l0 + 1104
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ak == cD {
		goto am
	}
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if v == cE {
		goto ao
	}
ap:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bf
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if cF == bf {
		an = 1
		goto r
	}
	m.StepsLeft = b - 1
	cG = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	an = cG
r:
	cH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	m.G0 = p + 16
	if an == 0 {
		goto aq
	}
	cL = m.G0
	e = cL - 96
	m.G0 = e
	ao = 1
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	T = *(*int64)(unsafe.Add(a, uint32(ap+16)))
	if base.I32_wrap_i64(T)&ao != 0 {
		L = ao
		goto h
	}
	if base.B2i32(T&8 == 0) == 0 {
		goto ar
	}
	bg = 32
	eU = *(*int64)(unsafe.Add(a, uint32(ap+bg)))
	bh = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eU
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cN
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bh
	aS = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 24
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 60
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = aS
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = l0 + 56
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = e + 88
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cO
	eV = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = eV
	m.StepsLeft = b - 1
	cP = Fn5157(m, l0, e+bg, 8637704, e+40, e+16, bi)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	L = cP
h:
	m.G0 = e + 96
	cW = *(*int32)(unsafe.Add(a, uint32(c)+224))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	if L == 0 {
		n = ag
		goto a
	}
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+220)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eW | -498216206336
	n = 1
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aj + 3816
	bc = *(*int32)(unsafe.Add(a, uint32(aj)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bc
	*(*int32)(unsafe.Add(a, uint32(bc))) = v
	*(*int32)(unsafe.Add(a, uint32(aj)+3820)) = v
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	al = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = al + 3936
	bd = *(*int32)(unsafe.Add(a, uint32(al)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bd
	*(*int32)(unsafe.Add(a, uint32(bd))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+3940)) = ak
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = am + 3816
	be = *(*int32)(unsafe.Add(a, uint32(am)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = be
	*(*int32)(unsafe.Add(a, uint32(be))) = v
	*(*int32)(unsafe.Add(a, uint32(am)+3820)) = v
	goto ap
aq:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	n = ag
	goto a
ar:
	if T&16 != 0 {
		L = ao
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(ap+16))) = T&4294967278 | -541165879280
	m.StepsLeft = b - 1
	cM = Fn1950(m, l0, o, ah, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	L = cM
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = at + 3816
	bj = *(*int32)(unsafe.Add(a, uint32(at)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj))) = w
	*(*int32)(unsafe.Add(a, uint32(at)+3820)) = w
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	av = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = av + 3936
	bk = *(*int32)(unsafe.Add(a, uint32(av)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bk
	*(*int32)(unsafe.Add(a, uint32(bk))) = au
	*(*int32)(unsafe.Add(a, uint32(av)+3940)) = au
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aw + 3816
	bl = *(*int32)(unsafe.Add(a, uint32(aw)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bl
	*(*int32)(unsafe.Add(a, uint32(bl))) = w
	*(*int32)(unsafe.Add(a, uint32(aw)+3820)) = w
	goto N
O:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+224))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	n = aq
	goto a
P:
	if U&16 != 0 {
		N = ay
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(az+16))) = U&4294967278 | -541165879280
	m.StepsLeft = b - 1
	df = Fn1950(m, l0, o, ar, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	N = df
	goto f
U:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bs = 0
	aA = 116
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds+172)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+112))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+968))
	if dv != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, dr+832)
	a = m.M
	b = m.StepsLeft
	switch bs {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if aB == 0 {
		n = bq
		goto a
	}
	d = aB
	goto V
s:
	goto av
i:
	aB = 0
	goto s
j:
	if O != 0 {
		aB = O
		goto s
	}
	if l0 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto i
as:
	m.StepsLeft = b - 1
	dy = Fn1061(m, aA)
	a = m.M
	b = m.StepsLeft
	O = dy
	goto j
au:
	m.StepsLeft = b - 1
	dx = Fn1064(m, bs, aA)
	a = m.M
	b = m.StepsLeft
	O = dx
	goto j
at:
	m.StepsLeft = b - 1
	dw = Fn1063(m, aA, 1)
	a = m.M
	b = m.StepsLeft
	O = dw
	goto j
W:
	dB = m.G0
	j = dB - 144
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 1
	bv = j + 96
	m.StepsLeft = b - 1
	Fn1068(m, bv, j+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	bw = j + 48
	m.StepsLeft = b - 1
	Fn1068(m, bw, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(j))) = 8513106
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bv
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, j)
	a = m.M
	b = m.StepsLeft
	m.G0 = j + 144
	aD = 0
	dC = m.G0
	k = dC - 16
	m.G0 = k
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if dD < 2 {
		Q = aD
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(k))) = l0 + 52
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dE
	bx = k + 8
	m.StepsLeft = b - 1
	dF = Fn5187(m, l0, bx)
	a = m.M
	b = m.StepsLeft
	if dF == 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	dI = Fn1981(m, l0, o, bx)
	a = m.M
	b = m.StepsLeft
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	dK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	if dI == 0 {
		Q = aD
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c+200)))
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	*(*int64)(unsafe.Add(a, uint32(dL-16))) = e0 | -498216206336
	Q = 1
k:
	m.G0 = k + 16
	u = d
	G = Q
	goto c
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	Q = aD
	goto k
d:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+224))
	eI = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI
	F = *(*int32)(unsafe.Add(a, uint32(c+16)+8))
	if F == 0 {
		goto t
	}
	bQ = 1
	eJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(F))), base.Ui32(bQ)))
	if eJ != bQ {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	if bR != 0 {
		goto ax
	}
ay:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
t:
	if D == 0 {
		n = E
		goto a
	}
	u = D
	G = E
	goto c
ah:
	et = m.G0
	g = et - 96
	m.G0 = g
	aQ = 1
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	V = *(*int64)(unsafe.Add(a, uint32(aR+16)))
	if base.I32_wrap_i64(V)&aQ != 0 {
		S = aQ
		goto l
	}
	if base.B2i32(V&8 == 0) == 0 {
		goto az
	}
	bL = 32
	e3 = *(*int64)(unsafe.Add(a, uint32(aR+bL)))
	bM = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bM
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = e3
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ev
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bM
	aW = -523986010112
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 24
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + 60
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = l0 + 56
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = g + 88
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = ew
	e4 = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = e4
	m.StepsLeft = b - 1
	ex = Fn5157(m, l0, g+bL, 8637704, g+40, g+16, bN)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ez = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eD = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	S = ex
l:
	m.G0 = g + 96
	eE = *(*int32)(unsafe.Add(a, uint32(c)+224))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eF
	if S == 0 {
		z = t
		goto g
	}
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+220)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = e5 | -498216206336
	z = 1
	goto g
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = ae
	*(*uint32)(unsafe.Add(a, uint32(c)+232)) = uint32(bY)
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 224
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = d2
	bD = c + 232
	bE = d + 36
	y = m.G0
	i = y + -64
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	aL = d3
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	B = Fn5120(m, aL)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto aC
	}
aD:
	if B != 0 {
		goto aE
	}
aF:
	bF = 0
	m.StepsLeft = b - 1
	Fn1071(m, l0, 383, bF)
	a = m.M
	b = m.StepsLeft
	bJ = bF
aG:
	m.G0 = i - -64
	if bJ == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	er = Fn7282(m, d, l0, 8513106)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		D = d
		E = t
		goto d
	}
	m.StepsLeft = b - 1
	es = Fn6662(m, l0, d)
	a = m.M
	b = m.StepsLeft
	aP = 0
	if es == aP {
		D = aP
		E = t
		goto d
	}
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+220)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = e2 | -498216206336
	D = aP
	E = 1
	goto d
X:
	by = 8637704
	goto Y
Z:
	bY = *(*int64)(unsafe.Add(a, uint32(a5)))
	if bY&-4294967296 == -498216206336 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 383, 0, 3)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aG + 3816
	bz = *(*int32)(unsafe.Add(a, uint32(aG)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bz
	*(*int32)(unsafe.Add(a, uint32(bz))) = x
	*(*int32)(unsafe.Add(a, uint32(aG)+3820)) = x
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aI + 3936
	bA = *(*int32)(unsafe.Add(a, uint32(aI)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bA
	*(*int32)(unsafe.Add(a, uint32(bA))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+3940)) = aH
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aJ + 3816
	bB = *(*int32)(unsafe.Add(a, uint32(aJ)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB))) = x
	*(*int32)(unsafe.Add(a, uint32(aJ)+3820)) = x
	goto ag
aC:
	if B != aL {
		aL = B
		goto aB
	}
	goto aD
aI:
	bG = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = bG
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = l0 + 12
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + -28
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = d5
	aM = 1
	m.StepsLeft = b - 1
	d6 = Fn5321(m, bG, aM)
	a = m.M
	b = m.StepsLeft
	d7 = d6 ^ aM
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(d7)
	bH = *(*int32)(unsafe.Add(a, uint32(i)+56))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+60))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+55)))
	if d8 == aM {
		goto aJ
	}
	m.StepsLeft = b - 1
	ea = Fn7100(m, y+-52, bI, bH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eb = Fn7101(m, ea, bE)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		goto u
	}
	aN = 1
v:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i)+48)))
	if ec == 0 {
		goto aK
	}
aL:
	ef = *(*int32)(unsafe.Add(a, uint32(i)+36))
	eg = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	bJ = aN
	goto aG
aE:
	m.StepsLeft = b - 1
	d4 = Fn6192(m, l0, B, y+-4, y+-8, y+-9)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		goto aI
	}
	goto aF
u:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = 0
	goto v
aJ:
	m.StepsLeft = b - 1
	d9 = Fn7103(m, bI, bH, bE)
	a = m.M
	b = m.StepsLeft
	if d9 == 0 {
		goto u
	}
	aN = 1
	goto v
aK:
	ed = *(*int32)(unsafe.Add(a, uint32(i)+44))
	m.StepsLeft = b - 1
	ee = Fn5321(m, ed, 0)
	a = m.M
	b = m.StepsLeft
	goto aL
aH:
	aO = 0
	eh = m.G0
	l = eh - 16
	m.G0 = l
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ei < 2 {
		R = aO
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l))) = l0 + 52
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ej
	bK = l + 8
	m.StepsLeft = b - 1
	ek = Fn5187(m, l0, bK)
	a = m.M
	b = m.StepsLeft
	if ek == 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	en = Fn1981(m, l0, o, bK)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	ep = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	if en == 0 {
		R = aO
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c+200)))
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	*(*int64)(unsafe.Add(a, uint32(eq-16))) = e1 | -498216206336
	R = 1
m:
	m.G0 = l + 16
	D = d
	E = R
	goto d
aM:
	el = *(*int32)(unsafe.Add(a, uint32(l)))
	em = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	R = aO
	goto m
az:
	if V&16 != 0 {
		S = aQ
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(aR+16))) = V&4294967278 | -541165879280
	m.StepsLeft = b - 1
	eu = Fn1950(m, l0, o, aE, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	S = eu
	goto l
ai:
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto aj
ax:
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
	goto ay
Q:
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	goto T
}
func Fn7358(m *base.Module, l0 int32) int32 {
	var dQ uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, T, U, V, W, aS, X, dR, s, D, dS, dT, aT, aU, c, Y int32
	var dU, d, aV, r, dV, aW, aX, dW, aY, Z, dX, aZ, a0, E, a1, dY int32
	var a2, a3, aa, a4, a5, t, dZ, a6, d0, a7, ab, a8, a9, ba, bb, bc int32
	var bd, F, be, bf, u, d1, bg, d2, bh, ac, d3, ad, bi, bj, bk, bl int32
	var v, d4, bm, bn, d5, bo, ae, d6, af, bp, bq, ag, br, d7, bs, bt int32
	var ah, bu, w, d8, bv, d9, bw, ai, bx, by, bz, bA, aj, bB, bC, ea int32
	var bD, bE, bF, G, bG, H, bH, bI, y, ak, al, bJ, I, am, an, bK int32
	var bL, eb, bM, ao, bN, ap, ec, bO, bP, ed, bQ, ee, z, aq, ar, bR int32
	var bS, bT, bU, J, bV, bW, bX, as, at, au, K, bY, bZ, av, b0, b1 int32
	var ef, b2, aw, b3, ax, eg, b4, b5, eh, ei, A, b6, b7, b8, b9, L int32
	var ca, cb, cc, B, C, x, ay, az, ej, cd, ce, k, cf, cg, ek, el int32
	var em, ch, en, ci, e, eo, cj, ck, cl, cm, cn, co, cp, cq, ep, eq int32
	var er, cr, aA, es, n, cs, et, eu, ev, ct, ew, cu, f, ex, cv, cw int32
	var cx, cy, cz, cA, cB, cC, ey, ez, eA, cD, o, cE, eB, eC, eD, cF int32
	var eE, cG, g, eF, cH, cI, cJ, cK, cL, cM, cN, cO, eG, eH, eI, cP int32
	var cQ, eJ, eK, N, eL, l, cR, cS, eM, eN, eO, cT, eP, cU, h, eQ int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, eR, eS, aB, O, c3, eT, c4, c5 int32
	var P, eU, c6, c7, c8, c9, aC, aD, aE, eV, aF, eW, aG, Q, eX, aH int32
	var aI, da, db, aJ, eY, dc, aK, p, dd, eZ, e0, e1, de, e2, i, df int32
	var e3, dg, dh, di, dj, dk, dl, dm, dn, e4, do, dp, q, dq, e5, e6 int32
	var e7, dr, e8, ds, j, e9, dt, du, dv, dw, dx, dy, dz, dA, fa, fb int32
	var dB, dC, fc, fd, dD, fe, ff, dE, fg, fh, fi, fj, aL, fk, fl, dF int32
	var fm, fn, dG, dH, fo, fp, dI, fq, fr, dJ, fs, ft, fu, fv, aM, fw int32
	var fx, dK, fy, fz, R, fA int32
	var dL, dM, dN, dO, aN, dP, aO, aP, fB, S, aQ int64
	_, _, _, _, _, _, _, _, _ = ez, eH, eL, eS, eX, fk, fm, fw, fy
	m.StepsLeft = b - 1
	aR = Fn1044(m, 25954640)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		goto J
	}
	fb = m.G1
	dB = 40
	*(*int32)(unsafe.Add(a, uint32(fb+dB))) = aR
	dC = 8530256
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc+dB)))
	m.StepsLeft = b - 1
	dD = Fn927(m, fd)
	a = m.M
	b = m.StepsLeft
	fe = *(*int32)(unsafe.Add(a, _consts[25]))
	if fe < 0 {
		goto K
	}
	m.StepsLeft = b - 1
	ff = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dE = ff
L:
	fg = *(*int32)(unsafe.Add(a, _consts[26]))
	fh = *(*int32)(unsafe.Add(a, _consts[27]))
	fi = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if fi == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	fj = Fn1018(m, dC)
	a = m.M
	b = m.StepsLeft
	aL = 25925896
	m.StepsLeft = b - 1
	fk = Fn985(m, dC, fj, 1, aL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aL)
	a = m.M
	b = m.StepsLeft
M:
	m.StepsLeft = b - 1
	fl = Fn1018(m, dD)
	a = m.M
	b = m.StepsLeft
	dF = 25925896
	m.StepsLeft = b - 1
	fm = Fn985(m, dD, fl, 1, dF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[27])) = fh
	*(*int32)(unsafe.Add(a, _consts[26])) = fg
	if base.B2i32(dE == 0) == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fz = m.G0
	R = fz - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(R))) = U - 1
	m.StepsLeft = b - 1
	fA = Fn10873(m, 8584077, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = fA
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	fn = m.G1
	dG = 40
	*(*int32)(unsafe.Add(a, uint32(fn+dG))) = aI
	dH = 8530192
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo+dG)))
	m.StepsLeft = b - 1
	dI = Fn927(m, fp)
	a = m.M
	b = m.StepsLeft
	fq = *(*int32)(unsafe.Add(a, _consts[25]))
	if fq < 0 {
		goto R
	}
	m.StepsLeft = b - 1
	fr = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dJ = fr
S:
	fs = *(*int32)(unsafe.Add(a, _consts[26]))
	ft = *(*int32)(unsafe.Add(a, _consts[27]))
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if fu == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	fv = Fn1018(m, dH)
	a = m.M
	b = m.StepsLeft
	aM = 25925896
	m.StepsLeft = b - 1
	fw = Fn985(m, dH, fv, 1, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, aM)
	a = m.M
	b = m.StepsLeft
T:
	m.StepsLeft = b - 1
	fx = Fn1018(m, dI)
	a = m.M
	b = m.StepsLeft
	dK = 25925896
	m.StepsLeft = b - 1
	fy = Fn985(m, dI, fx, 1, dK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[27])) = ft
	*(*int32)(unsafe.Add(a, _consts[26])) = fs
	if base.B2i32(dJ == 0) == 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
J:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= T-1 {
		goto W
	}
X:
	eS = 25954640
	aB = 0
	O = *(*int32)(unsafe.Add(a, _consts[113]))
	c3 = O & 128
	eT = *(*int32)(unsafe.Add(a, _consts[114]))
	c4 = O & 15
	if c4 == aB {
		aD = aB
		aE = aB
		goto e
	}
	c5 = m.G1
	P = c5 + 52
	eU = *(*int32)(unsafe.Add(a, uint32(P)+20))
	c6 = *(*int32)(unsafe.Add(a, _consts[115]))
	if eU != c6&1073741823 {
		aH = 63
		goto f
	}
	if O&3 != 1 {
		goto n
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[116]))
	if c7 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = c7 - 1
	aI = 0
Y:
	if aI != 0 {
		goto Q
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if da != 0 {
		goto Z
	}
aa:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if db != 4 {
		goto ab
	}
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dc = aJ + eY<<2
	if uint32(aJ) < uint32(dc) {
		goto ad
	}
ae:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dp != 4 {
		goto af
	}
ag:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto o
	}
	dq = 1
	e5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(dq)))
	if e5 != dq {
		goto o
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if e6 == 1 {
		goto ah
	}
ai:
	dr = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dr != 0 {
		goto aj
	}
ak:
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e8 != 0 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b
	return l0
W:
	U = T
	V = T<<2 - 4
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = U - 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aS) <= uint32(W) {
		goto P
	}
	X = 0
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = dR + V
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	dS = *(*int32)(unsafe.Add(a, _consts[117]))
	if dS == X {
		l = D
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if dT != 0 {
		goto ao
	}
	G = -2
ap:
	bG = 0
	H = *(*int32)(unsafe.Add(a, _consts[118]))
	aN = *(*int64)(unsafe.Add(a, _consts[119]))
	bH = base.I32_wrap_i64(aN) & 255
	bI = int32(uint32(G) >> (uint(bH) % 32))
	y = H + bI<<2
	ak = 32 - bH
	al = int32(1) << (uint(ak) % 32)
	if H != 0 {
		goto aq
	}
	bJ = bG
ar:
	I = y + bJ<<2
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if am == 0 {
		B = bG
		C = y
		x = I
		goto d
	}
	if am&-2 != G {
		z = H
		aq = ak
		ar = al
		aO = aN
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	bK = *(*int32)(unsafe.Add(a, uint32(an)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	eb = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if bK != eb {
		z = H
		aq = ak
		ar = al
		aO = aN
		goto q
	}
	if bK == 0 {
		goto as
	}
	bM = 16
	ao = bL + bM
	bN = 0
	ap = an + bM
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ec = Fn7377(m, ap, ao)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		goto au
	}
	dP = *(*int64)(unsafe.Add(a, _consts[119]))
	bQ = 32 - base.I32_wrap_i64(dP)&255
	ee = *(*int32)(unsafe.Add(a, _consts[118]))
	z = ee
	aq = bQ
	ar = int32(1) << (uint(bQ) % 32)
	aO = dP
q:
	bR = 0
	bS = -1
	bT = int32(int64(bS<<(uint(aq)%32)) ^ int64(bS))
	bU = bT & (bI + 1)
	J = z + bU<<2
	if z != 0 {
		goto av
	}
	bV = bR
aw:
	bW = J + bV<<2
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if bX == 0 {
		B = bR
		C = J
		x = bW
		goto d
	}
	as = bX
	at = J
	au = z
	K = bW
	bY = bU
	bZ = 1
	aP = aO
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as&-2 != G {
		A = au
		S = aP
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	b0 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	ef = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if b0 != ef {
		A = au
		S = aP
		goto r
	}
	if b0 == 0 {
		goto ay
	}
	b2 = 16
	aw = b1 + b2
	b3 = 0
	ax = av + b2
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eg = Fn7377(m, ax, aw)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		goto aA
	}
	ei = *(*int32)(unsafe.Add(a, _consts[118]))
	fB = *(*int64)(unsafe.Add(a, _consts[119]))
	A = ei
	S = fB
r:
	b6 = 0
	b7 = 1
	b8 = bZ + b7
	b9 = (b8 + bY) & bT
	L = A + b9<<2
	if A != 0 {
		goto aB
	}
	ca = b6
aC:
	cb = L + ca<<2
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if cc != 0 {
		as = cc
		at = L
		au = A
		K = cb
		bY = b9
		bZ = b8
		aP = S
		goto ax
	}
	B = b6
	C = L
	x = cb
d:
	cd = B
	ce = x
	aQ = base.I64_extend_i32_u(x) | base.I64_extend_i32_u(C)<<32
aD:
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(cd) < 2 {
		l = k
		goto p
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if k == cf {
		goto s
	}
	cg = 1
	ek = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(cg)))
	if ek != cg {
		goto s
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if el == 1 {
		goto aE
	}
aF:
	ch = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ch != 0 {
		goto aG
	}
aH:
	en = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if en != 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
s:
	eq = *(*int32)(unsafe.Add(a, uint32(ce)))
	er = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eq)))))
	if er != 1 {
		goto a
	}
	cr = base.I32_wrap_i64(aQ)
	aA = base.I32_wrap_i64(int64(uint64(aQ) >> 32))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if es&1 != 0 {
		goto aK
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = cD
	o = *(*int32)(unsafe.Add(a, uint32(cr)))
	if o == cD {
		goto g
	}
	cE = 1
	eB = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(cE)))
	if eB != cE {
		goto g
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if eC == 1 {
		goto aL
	}
aM:
	cF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if cF != 0 {
		goto aN
	}
aO:
	eE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if eE != 0 {
		goto aP
	}
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
g:
	eH = 25954676
	eI = *(*int32)(unsafe.Add(a, _consts[117]))
	cP = 1
	cQ = eI - cP
	*(*int32)(unsafe.Add(a, _consts[117])) = cQ
	eJ = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	eK = *(*int32)(unsafe.Add(a, _consts[118]))
	if eK != 0 {
		goto aR
	}
	N = 0
aS:
	if base.B2i32(uint32(N) < 5)|base.B2i32(uint32(int32(uint32(N)>>2)) < uint32(cQ)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eL = Fn7378(m, int32(uint32(N)>>1))
	a = m.M
	b = m.StepsLeft
a:
	if 0 < W {
		U = W
		V = V - 4
		goto an
	}
	goto X
p:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = cR
	if l == cR {
		goto a
	}
	cS = 1
	eM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(cS)))
	if eM != cS {
		goto a
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if eN == 1 {
		goto aT
	}
aU:
	cT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cT != 0 {
		goto aV
	}
aW:
	eP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eP != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto a
ao:
	aT = X
	aU = X
	c = D + 16
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 0
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	d = c - dU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == Y {
		Z = r
		goto t
	}
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	if d != r-dV {
		Z = r
		goto t
	}
	aW = d + 16
	if uint32(r) < uint32(aW) {
		goto b
	}
	aX = base.I32_div_s(r-aW, int32(312))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dW) <= uint32(aX) {
		goto c
	}
	aY = 1
	Z = aX<<(uint(aY)%32) | aY
t:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	aZ = 5
	a0 = -1640531527
	E = (dX ^ base.I32_rotl((Z^aV<<(uint(aZ)%32))*a0, aZ)) * a0
	switch aV - 1 {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		goto a2
	default:
		bq = E
	}
a3:
	aj = bq
u:
	bB = aj ^ base.I32_rotl(aU, int32(5))
	bC = aT + 1
	ea = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bC) < uint32(ea) {
		aT = bC
		aU = bB * -1640531527
		c = c + 312
		goto aZ
	}
	bD = -2
	bE = bB * -480352335
	if uint32(bE) <= 1 {
		goto a4
	}
	bF = bE & bD
a5:
	G = bF
	goto ap
c:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8616688
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8607091
	base.Wasm_trap_unreachable()
	for {
	}
v:
	br = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if br != 0 {
		goto a6
	}
	bA = ag
a7:
	aj = (bA ^ base.I32_rotl(E, int32(5))) * -1640531527
	goto u
a2:
	dN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	v = base.I32_wrap_i64(int64(uint64(dN) >> 9))
	if v == 0 {
		goto a8
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if d != v-d4 {
		ae = v
		goto w
	}
	bm = d + 16
	if uint32(v) < uint32(bm) {
		goto b
	}
	bn = base.I32_div_s(v-bm, int32(312))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(d5) <= uint32(bn) {
		goto c
	}
	bo = 1
	ae = bn<<(uint(bo)%32) | bo
w:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	af = -1640531527
	bp = 5
	bq = ((d6^base.I32_rotl(base.I32_wrap_i64(base.I64_extend_i32_u(ae<<9)|dN&511)*af, bp))*af ^ base.I32_rotl(E, bp)) * af
	goto a3
a1:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bb == 0 {
		goto a9
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = d + 16
	F = bc
	be = 0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 0
	dM = *(*int64)(unsafe.Add(a, uint32(F)))
	u = base.I32_wrap_i64(int64(uint64(dM) >> 9))
	if u == bf {
		ac = bf
		goto x
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if u-d1 != d {
		ac = u
		goto x
	}
	if uint32(u) < uint32(bd) {
		goto b
	}
	bg = base.I32_div_s(u-bd, int32(312))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(d2) <= uint32(bg) {
		goto c
	}
	bh = 1
	ac = bg<<(uint(bh)%32) | bh
x:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	ad = -1640531527
	bi = 5
	bj = ((d3^base.I32_rotl(base.I32_wrap_i64(base.I64_extend_i32_u(ac<<9)|dM&511)*ad, bi))*ad ^ base.I32_rotl(be, bi)) * ad
	bk = F + 16
	if bk != bc+bb<<4 {
		F = bk
		be = bj
		goto ba
	}
	bl = bj
bb:
	aj = (bl ^ base.I32_rotl(E, int32(5))) * -1640531527
	goto u
a0:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a1 == 0 {
		ag = Y
		goto v
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = d + 16
	a3 = a1 << 3
	aa = dY
	a4 = Y
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 0
	dL = *(*int64)(unsafe.Add(a, uint32(aa)))
	t = base.I32_wrap_i64(int64(uint64(dL) >> 9))
	if t == a5 {
		ab = a5
		goto y
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if t-dZ != d {
		ab = t
		goto y
	}
	if uint32(t) < uint32(a2) {
		goto b
	}
	a6 = base.I32_div_s(t-a2, int32(312))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(d0) <= uint32(a6) {
		goto c
	}
	a7 = 1
	ab = a6<<(uint(a7)%32) | a7
y:
	a8 = (base.I32_wrap_i64(base.I64_extend_i32_u(ab<<9)|dL&511) ^ base.I32_rotl(a4, int32(5))) * -1640531527
	a9 = 8
	ba = a3 - a9
	if ba != 0 {
		a3 = ba
		aa = aa + a9
		a4 = a8
		goto bc
	}
	ag = a8
	goto v
a9:
	bl = 0
	goto bb
a8:
	ae = 0
	goto w
a6:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bs = d + 16
	bt = br << 3
	ah = d7
	bu = ag
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int64)(unsafe.Add(a, uint32(ah)))
	w = base.I32_wrap_i64(int64(uint64(dO) >> 9))
	if w == 0 {
		goto be
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if d != w-d8 {
		ai = w
		goto z
	}
	if uint32(w) < uint32(bs) {
		goto b
	}
	bv = base.I32_div_s(w-bs, int32(312))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(d9) <= uint32(bv) {
		goto c
	}
	bw = 1
	ai = bv<<(uint(bw)%32) | bw
z:
	bx = (base.I32_wrap_i64(base.I64_extend_i32_u(ai<<9)|dO&511) ^ base.I32_rotl(bu, int32(5))) * -1640531527
	by = 8
	bz = bt - by
	if bz != 0 {
		bt = bz
		ah = ah + by
		bu = bx
		goto bd
	}
	bA = bx
	goto a7
be:
	ai = 0
	goto z
a4:
	bF = bD
	goto a5
aq:
	bJ = al
	goto ar
A:
	ej = *(*int32)(unsafe.Add(a, uint32(ay)))
	cd = ej
	ce = az
	aQ = base.I64_extend_i32_u(az) | base.I64_extend_i32_u(ay)<<32
	goto aD
as:
	B = am
	C = y
	x = I
	goto d
au:
	bO = 312
	bP = bN + 1
	ed = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(bP) < uint32(ed) {
		ao = ao + bO
		bN = bP
		ap = ap + bO
		goto at
	}
	ay = y
	az = I
	goto A
av:
	bV = ar
	goto aw
ay:
	B = as
	C = at
	x = K
	goto d
aA:
	b4 = 312
	b5 = b3 + 1
	eh = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(b5) < uint32(eh) {
		aw = aw + b4
		b3 = b5
		ax = ax + b4
		goto az
	}
	ay = at
	az = K
	goto A
aB:
	ca = b7 << (uint(32-base.I32_wrap_i64(S)&255) % 32)
	goto aC
aE:
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(em)
	m.StepsLeft = b - 1
	Fn3820(m, k)
	a = m.M
	b = m.StepsLeft
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto aH
aI:
	ci = 0
	e = k + 16
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	switch eo - 1 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
h:
	cq = ci + 1
	ep = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(cq) < uint32(ep) {
		ci = cq
		e = e + 312
		goto bf
	}
	goto aJ
B:
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
	goto h
bh:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if cl != 4 {
		goto bi
	}
bj:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if cm != e+60 {
		goto bk
	}
bl:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cn != e+40 {
		goto bm
	}
bn:
	co = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if co == 16 {
		goto h
	}
	cp = co
	goto B
bg:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if cj != e+176 {
		goto bo
	}
bp:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ck != e+32 {
		cp = ck
		goto B
	}
	goto h
bo:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	goto bp
bi:
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn1062(m, cm)
	a = m.M
	b = m.StepsLeft
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1062(m, cn)
	a = m.M
	b = m.StepsLeft
	goto bn
aK:
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1
	n = *(*int32)(unsafe.Add(a, uint32(cr)))
	if n == 0 {
		goto C
	}
	cs = 1
	et = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(cs)))
	if et != cs {
		goto C
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if eu == 1 {
		goto bq
	}
br:
	ct = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ct != 0 {
		goto bs
	}
bt:
	ew = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ew != 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
C:
	ez = 25954680
	eA = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, _consts[120])) = eA + 1
	goto g
bq:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(ev)
	m.StepsLeft = b - 1
	Fn3820(m, n)
	a = m.M
	b = m.StepsLeft
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1062(m, ct)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	goto bt
bu:
	cu = 0
	f = n + 16
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	switch ex - 1 {
	case 0:
		goto bx
	case 1:
		goto by
	default:
	}
i:
	cC = cu + 1
	ey = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(cC) < uint32(ey) {
		cu = cC
		f = f + 312
		goto bw
	}
	goto bv
D:
	m.StepsLeft = b - 1
	Fn1062(m, cB)
	a = m.M
	b = m.StepsLeft
	goto i
by:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if cx != 4 {
		goto bz
	}
bA:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if cy != f+60 {
		goto bB
	}
bC:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cz != f+40 {
		goto bD
	}
bE:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cA == 16 {
		goto i
	}
	cB = cA
	goto D
bx:
	cv = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if cv != f+176 {
		goto bF
	}
bG:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cw != f+32 {
		cB = cw
		goto D
	}
	goto i
bF:
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
	goto bG
bz:
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	goto bE
aL:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(eD)
	m.StepsLeft = b - 1
	Fn3820(m, o)
	a = m.M
	b = m.StepsLeft
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn1062(m, cF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	goto aO
aP:
	cG = 0
	g = o + 16
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	switch eF - 1 {
	case 0:
		goto bI
	case 1:
		goto bJ
	default:
	}
j:
	cO = cG + 1
	eG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(cO) < uint32(eG) {
		cG = cO
		g = g + 312
		goto bH
	}
	goto aQ
E:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto j
bJ:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if cJ != 4 {
		goto bK
	}
bL:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if cK != g+60 {
		goto bM
	}
bN:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if cL != g+40 {
		goto bO
	}
bP:
	cM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cM == 16 {
		goto j
	}
	cN = cM
	goto E
bI:
	cH = *(*int32)(unsafe.Add(a, uint32(g)+160))
	if cH != g+176 {
		goto bQ
	}
bR:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cI != g+32 {
		cN = cI
		goto E
	}
	goto j
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, cH)
	a = m.M
	b = m.StepsLeft
	goto bR
bK:
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	goto bP
aR:
	N = cP << (uint(32-eJ) % 32)
	goto aS
aT:
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(eO)
	m.StepsLeft = b - 1
	Fn3820(m, l)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn1062(m, cT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	goto aW
aX:
	cU = 0
	h = l + 16
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	switch eQ - 1 {
	case 0:
		goto bT
	case 1:
		goto bU
	default:
	}
k:
	c2 = cU + 1
	eR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(c2) < uint32(eR) {
		cU = c2
		h = h + 312
		goto bS
	}
	goto aY
F:
	m.StepsLeft = b - 1
	Fn1062(m, c1)
	a = m.M
	b = m.StepsLeft
	goto k
bU:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if cX != 4 {
		goto bV
	}
bW:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if cY != h+60 {
		goto bX
	}
bY:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if cZ != h+40 {
		goto bZ
	}
b0:
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if c0 == 16 {
		goto k
	}
	c1 = c0
	goto F
bT:
	cV = *(*int32)(unsafe.Add(a, uint32(h)+160))
	if cV != h+176 {
		goto b1
	}
b2:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cW != h+32 {
		c1 = cW
		goto F
	}
	goto k
b1:
	m.StepsLeft = b - 1
	Fn1062(m, cV)
	a = m.M
	b = m.StepsLeft
	goto b2
bV:
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn1062(m, cY)
	a = m.M
	b = m.StepsLeft
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto b0
f:
	aI = aH
	goto Y
e:
	eV = 25954644
b3:
	dQ++
	if dQ&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, _consts[115]))
	eW = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[115])), base.Ui32(aF), base.Ui32(aD)))
	if aF != eW {
		goto b3
	}
	aG = 0
	if base.B2i32(c4 == aG)|base.B2i32(c3 == aG) == aG {
		goto b4
	}
b5:
	Q = 0
	if base.B2i32(eT == Q)&base.B2i32(Q <= aF) != 0 {
		aH = Q
		goto f
	}
	eX = base.AtomicNotify(m, eV, int32(0), int32(1))
	aH = Q
	goto f
n:
	if c3 != 0 {
		goto b6
	}
b7:
	c8 = c6 << 1 & (O << 29) >> 31 & 2147483647
	c9 = *(*int32)(unsafe.Add(a, _consts[121]))
	aC = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(c9))) = aC
	if aC == c5+124 {
		aD = c8
		aE = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aC-4))) = c9
	aD = c8
	aE = P
	goto e
b6:
	*(*int32)(unsafe.Add(a, uint32(P)+80)) = 25954656
	goto b7
b4:
	*(*int32)(unsafe.Add(a, uint32(aE)+80)) = 0
	goto b5
Z:
	m.StepsLeft = b - 1
	Fn1062(m, da)
	a = m.M
	b = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	aK = aJ
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aK)))
	if p == 0 {
		goto G
	}
	dd = 1
	eZ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(p))), base.Ui32(dd)))
	if eZ != dd {
		goto G
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if e0 == 1 {
		goto b9
	}
ca:
	de = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if de != 0 {
		goto cb
	}
cc:
	e2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if e2 != 0 {
		goto cd
	}
ce:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
G:
	do = aK + 4
	if uint32(do) < uint32(dc) {
		aK = do
		goto b8
	}
	goto ae
b9:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(e1)
	m.StepsLeft = b - 1
	Fn3820(m, p)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	goto cc
cd:
	i = p
	df = 0
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+31))))
	switch e3 - 1 {
	case 0:
		goto cg
	case 1:
		goto ch
	default:
	}
l:
	dn = df + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(dn) < uint32(e4) {
		i = i + 312
		df = dn
		goto cf
	}
	goto ce
H:
	m.StepsLeft = b - 1
	Fn1062(m, dm)
	a = m.M
	b = m.StepsLeft
	goto l
ch:
	di = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if di != 4 {
		goto ci
	}
cj:
	dj = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	if dj != i+76 {
		goto ck
	}
cl:
	dk = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if dk != i+56 {
		goto cm
	}
cn:
	dl = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if dl == 16 {
		goto l
	}
	dm = dl
	goto H
cg:
	dg = *(*int32)(unsafe.Add(a, uint32(i+176)))
	if dg != i+192 {
		goto co
	}
cp:
	dh = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if dh != i+48 {
		dm = dh
		goto H
	}
	goto l
co:
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
	goto cp
ci:
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
	goto cn
af:
	m.StepsLeft = b - 1
	Fn1062(m, dp)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(e7)
	m.StepsLeft = b - 1
	Fn3820(m, q)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	goto ak
al:
	ds = 0
	j = q + 16
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	switch e9 - 1 {
	case 0:
		goto cr
	case 1:
		goto cs
	default:
	}
m:
	dA = ds + 1
	fa = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(dA) < uint32(fa) {
		ds = dA
		j = j + 312
		goto cq
	}
	goto am
I:
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
	goto m
cs:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if dv != 4 {
		goto ct
	}
cu:
	dw = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if dw != j+60 {
		goto cv
	}
cw:
	dx = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if dx != j+40 {
		goto cx
	}
cy:
	dy = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if dy == 16 {
		goto m
	}
	dz = dy
	goto I
cr:
	dt = *(*int32)(unsafe.Add(a, uint32(j)+160))
	if dt != j+176 {
		goto cz
	}
cA:
	du = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if du != j+32 {
		dz = du
		goto I
	}
	goto m
cz:
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
	goto cA
ct:
	m.StepsLeft = b - 1
	Fn1062(m, dv)
	a = m.M
	b = m.StepsLeft
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn1062(m, dw)
	a = m.M
	b = m.StepsLeft
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn1062(m, dx)
	a = m.M
	b = m.StepsLeft
	goto cy
K:
	dE = 0
	goto L
N:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto O
R:
	dJ = 0
	goto S
U:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto V
}
func Fn7513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a3, c, a4, a5, z, Z, aa, ab, ac, a6, a7, ad, A, ae, af int32
	var f, ag, ah, a8, ai, a9, aj, ba, bb, ak, d, B, bc, g, al, C int32
	var u, bd, D, e, be, am, r, v, l, bf, an, bg, ao, bh, bi, bj int32
	var ap, aq, bk, w, t, E, ar, as, bl, bm, bn, at, F, bo, G, bp int32
	var au, av, bq, aw, ax, br, bs, bt, ay, H, bu, I, bv, az, bw, bx int32
	var by, aA, J, bz, K, aB, L, N, O, aC, aD, P, bA, aE, bB, Q int32
	var bC, n, aF, aG, aH, bD, aI, aJ, aK, R, aL, aM, bE, bF, bG, aN int32
	var S, bH, T, aO, i, bI, j, aP, bJ, x, bK, aQ, bL, aR, bM, U int32
	var bN, aS, bO, y, V, bP, o, aT, aU, aV, bQ, aW, aX, aY, W, bR int32
	var s, aZ, a0, h, p, bS, X, bT, bU, Y, k, bV, bW int32
	var bX, a1, bY int64
	var a2, bZ float64
	q = 0
	a3 = m.G0
	c = a3 - 336
	m.G0 = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int64)(unsafe.Add(a, uint32(a4-8)))
	*(*uint32)(unsafe.Add(a, uint32(c)+36)) = uint32(bX)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(c))) = a1
	z = c + 36
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aa != 0 {
		goto l
	}
	ab = 8637704
m:
	if uint32(aa) <= 1 {
		goto n
	}
	ac = Z + 8
o:
	m.StepsLeft = b - 1
	a6 = Fn7524(m, l0, 8432038, z, ab, ac, c)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		k = q
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	A = Fn7460(m, l0, z, ad)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		k = q
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn7525(m, l0, z, A, ad)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		k = q
		goto b
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = af
	m.StepsLeft = b - 1
	f = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if f == af {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 115964116992
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 25867420
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1178880342
	*(*int32)(unsafe.Add(a, uint32(f))) = 1430672896
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = f
	a2 = *(*float64)(unsafe.Add(a, uint32(c)))
	bZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ag = Fn7559(m, ae, a2, bZ, c+328, c+327)
	a = m.M
	b = m.StepsLeft
	if ag&1 != 0 {
		goto q
	}
	aj = a7 - 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+327)))
	if ba == 1 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 137438953472
	ak = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ak
	d = c + 56
	B = 0
	bc = m.G0
	g = bc - 16
	m.G0 = g
	al = 5
	C = c + 328
	u = *(*int32)(unsafe.Add(a, uint32(C)))
	if u == B {
		j = al
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bd != 1178880342 {
		j = al
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	D = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(40)))
	m.StepsLeft = b - 1
	e = Fn1061(m, D)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto h
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	am = 0
	if base.B2i32(be&3 == am)|base.B2i32(D == am) != 0 {
		goto h
	}
	base.MemoryFill(m, e, int32(0), D)
h:
	if e == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1430472192
	r = B
	v = B
	l = q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	if bf != 1430672896 {
		i = 5
		goto a
	}
	an = 5
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg != 1430472192 {
		j = an
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, ao, e+8, g+12)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 0 < ap {
		goto u
	}
	if bj == 0 {
		goto v
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk != 1430472192 {
		j = an
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+24))
	t = *(*int32)(unsafe.Add(a, uint32(e)+20))
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ar != 1 {
		goto w
	}
	if uint32(E) <= 36 {
		goto x
	}
	aw = 14
y:
	if uint32(r) < uint32(t) {
		goto z
	}
A:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if az == bw {
		goto B
	}
	aA = az
C:
	J = aA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	if J == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	K = bz + J<<3
	*(*uint16)(unsafe.Add(a, uint32(K-2))) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(K-4))) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(K-8))) = w
	if w != v {
		goto D
	}
	aB = 0
E:
	L = w
	N = v
	O = aB
i:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aC <= 0 {
		r = L
		v = N
		l = O
		goto t
	}
	if aC == 7 {
		goto F
	}
	aD = 5
G:
	i = aD
a:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if bI != 1430472192 {
		j = i
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	j = i
c:
	m.G0 = g + 16
	if j&1 != 0 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if U == 0 {
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if bO != 1178880342 {
		W = 4
		goto j
	}
	y = c + 40
	V = 0
	bP = m.G0
	o = bP - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	m.StepsLeft = b - 1
	aT = Fn9347(m, U, o+8, o+12)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V < aU {
		goto J
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	if aT != 0 {
		goto K
	}
	aW = 2
L:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aW
	aX = V
M:
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(aX)
	m.G0 = o + 16
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if aY == 0 {
		goto N
	}
	W = aY
j:
	switch W - 2 {
	case 0:
		goto O
	default:
	case 2:
		goto P
	case 4:
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	m.G0 = c + 336
	m.StepsLeft = b
	return k
l:
	ab = Z
	goto m
n:
	ac = 8637704
	goto o
p:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	k = q
	goto b
d:
	bS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bS != 1178880342 {
		k = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 25867420
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if X != 0 {
		goto R
	}
S:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if h == 25542640 {
		k = p
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	k = p
	goto b
q:
	switch ag&254 - 2 {
	case 0:
		goto T
	default:
	case 2:
		goto U
	case 4:
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if l0 != 0 {
		goto W
	}
X:
	h = f
	p = 0
	goto d
U:
	ah = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, ah, 1)
	a = m.M
	b = m.StepsLeft
	h = f
	p = ah
	goto d
T:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	h = f
	p = 0
	goto d
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a8 + ai
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a9 - ai
	goto X
r:
	m.StepsLeft = b - 1
	bb = Fn7508(m, l0, A, a2, 1, aj)
	a = m.M
	b = m.StepsLeft
	h = f
	p = bb
	goto d
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ak != aZ {
		goto Y
	}
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if a0 == 0 {
		k = s
		goto b
	}
	h = a0
	p = s
	goto d
f:
	aP = 0
	bJ = m.G0
	x = bJ - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	m.StepsLeft = b - 1
	bK = Fn10873(m, 8584077, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = bK
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j = 3
	goto c
v:
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if P == 0 {
		goto aa
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if bB != 1178880342 {
		R = 4
		goto k
	}
	Q = 0
	bC = m.G0
	n = bC - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	m.StepsLeft = b - 1
	aF = Fn9347(m, P, n+8, n+12)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Q < aG {
		goto ab
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if aF != 0 {
		goto ac
	}
	aI = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aI
	aJ = Q
ae:
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aJ)
	m.G0 = n + 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aK == 0 {
		goto af
	}
	R = aK
k:
	i = R | 1
	goto a
u:
	if ap == 7 {
		goto ag
	}
	aq = 5
ah:
	i = aq
	goto a
ag:
	aq = 3
	goto ah
w:
	if ar != 4101 {
		L = r
		N = v
		O = l
		goto i
	}
	if uint32(r) < uint32(t) {
		goto ai
	}
	au = r
aj:
	if E != 0 {
		goto ak
	}
	av = 1
al:
	L = au
	N = w
	O = av
	goto i
ai:
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as == bl {
		goto am
	}
	at = as
an:
	F = at + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	if F == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	G = bo + F<<3
	*(*uint16)(unsafe.Add(a, uint32(G-2))) = uint16(l)
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(G-4))) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(G-8))) = t
	au = t
	goto aj
am:
	m.StepsLeft = b - 1
	bm = Fn11146(m, d, 64)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		i = 5
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = bn
	goto an
ak:
	av = 2
	goto al
x:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[123]))))
	aw = bq
	goto y
z:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax == br {
		goto ao
	}
	ay = ax
ap:
	H = ay + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	if H == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	I = bu + H<<3
	*(*uint16)(unsafe.Add(a, uint32(I-2))) = uint16(l)
	bv = 0
	*(*uint16)(unsafe.Add(a, uint32(I-4))) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(I-8))) = t
	goto A
ao:
	m.StepsLeft = b - 1
	bs = Fn11146(m, d, 64)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		i = 5
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = bt
	goto ap
B:
	m.StepsLeft = b - 1
	bx = Fn11146(m, d, 64)
	a = m.M
	b = m.StepsLeft
	if bx == 0 {
		i = 5
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = by
	goto C
D:
	aB = l
	goto E
F:
	aD = 3
	goto G
af:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aL) <= uint32(r) {
		i = 0
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM == bE {
		goto aq
	}
	aN = aM
ar:
	S = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	if S == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	T = bH + S<<3
	*(*uint16)(unsafe.Add(a, uint32(T-2))) = uint16(l)
	aO = 0
	*(*uint16)(unsafe.Add(a, uint32(T-4))) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(T-8))) = aL
	i = aO
	goto a
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bA == 7 {
		goto as
	}
	aE = 4
at:
	R = aE
	goto k
as:
	aE = 2
	goto at
ab:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	if aG == 7 {
		goto au
	}
	aH = 4
av:
	aJ = aH
	goto ae
au:
	aH = 2
	goto av
ac:
	aI = aF
	goto ad
aq:
	m.StepsLeft = b - 1
	bF = Fn11146(m, d, 64)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		i = 5
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = bG
	goto ar
H:
	switch j&254 - 2 {
	case 0:
		goto aw
	default:
	case 2:
		goto ax
	case 4:
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	if l0 != 0 {
		goto az
	}
aA:
	s = 0
	goto e
ax:
	aQ = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, aQ, 1)
	a = m.M
	b = m.StepsLeft
	s = aQ
	goto e
aw:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto e
az:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bL + aR
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bM - aR
	goto aA
N:
	bY = *(*int64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	bR = Fn7523(m, l0, bY, 1, c+56, aj)
	a = m.M
	b = m.StepsLeft
	s = bR
	goto e
I:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+332))
	if bN == 7 {
		goto aB
	}
	aS = 4
aC:
	W = aS
	goto j
aB:
	aS = 2
	goto aC
J:
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	if aU == 7 {
		goto aD
	}
	aV = 4
aE:
	aX = aV
	goto M
aD:
	aV = 2
	goto aE
K:
	aW = aT
	goto L
g:
	s = 0
	goto e
O:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto g
Q:
	m.StepsLeft = b - 1
	Fn6732(m, l0)
	a = m.M
	b = m.StepsLeft
	goto g
P:
	m.StepsLeft = b - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	b = m.StepsLeft
	goto g
Y:
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
	goto Z
R:
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	m.StepsLeft = b - 1
	m.T0[bU].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	goto S
}
func Fn7979(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aD, b, aE, J, K, v, L, aF, aG, N, p, w, h, O, P int32
	var x, aH, Q, aI, aJ, aK, R, S, aL, T, U, y, q, aM, aN, aO int32
	var V, W, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, X, a6, a7, Y, Z, a8, a9, ba, aa, ab, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, ac, r, z, bq int32
	var d, br, bs, bt, bu, bv, k, bw, bx, ad, ae, af, by, ag, ah, ai int32
	var aj, bz, ak, al, A, bA, B, bB, bC, s, bD, bE, t, C, am, an int32
	var ao, bF, bG, bH, bI, bJ, bK, ap, bL, aq, n, ar, bM, as, bN, at int32
	var au, bO, av, f, o, e, aw, l, ax, bP, bQ, ay, D, E, F, az int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5 int32
	var b6, b7 int32
	var b8, b9, aA, ca, cb, i, cc, cd, aB, G, ce, H, aC, cf, cg, ch int64
	var u, ci, cj, ck, I int64
	j = 0
	aD = m.G0
	b = aD - 192
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = 8
	K = *(*int32)(unsafe.Add(a, uint32(aE-J)))
	v = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v & 255
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = int32(uint32(v)>>(uint(J)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25524824
	L = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	b8 = *(*int64)(unsafe.Add(a, uint32(K+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b8
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25536236
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 112 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	N = b + 80
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	p = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	w = b + 88
	h = b + 108
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P != 0 {
		goto k
	}
	x = 8637704
l:
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(x)+4)))
	if b9<<32 == -498216206336 {
		goto m
	}
	m.StepsLeft = c - 1
	bp = Fn8288(m, l0, x, h)
	a = m.M
	c = m.StepsLeft
	if bp == 0 {
		g = j
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+92)))
	if cb<<32 == -523986010112 {
		goto o
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	m.StepsLeft = c - 1
	bD = Fn8035(m, l0, w, 8637704, b+40)
	a = m.M
	c = m.StepsLeft
	if bD != 0 {
		goto p
	}
	g = j
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	m.G0 = b + 192
	m.StepsLeft = c
	return g
c:
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	g = j
	goto b
h:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	bO = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(bO)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	av = b + 152
	m.StepsLeft = c - 1
	f = Fn6851(m, l0, 25542440, 8637760, av)
	a = m.M
	c = m.StepsLeft
	if f == au {
		g = at
		goto b
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(f+16))) = base.F64_convert_i64_s(ci)
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+72)))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = cj | -541165879296
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(b)+108)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck | -498216206336
	o = 2
	I = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = I
	if uint64(I) < 18446743571198377984 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I)&-1048576)))
	if e == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aw != f {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(o) < uint32(l) {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ay = bQ + l
	if uint32(ay) < uint32(o) {
		goto f
	}
	D = 3
	E = ay
r:
	if uint32(o) < uint32(l) {
		goto s
	}
	F = l
t:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = F
	if uint32(D) < uint32(E) {
		goto u
	}
	az = D
v:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = az - F
w:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(b)+128)))
	*(*int64)(unsafe.Add(a, uint32(f+40))) = base.I64_extend_i32_u(bW) | -539018395648
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bX-16))) = base.I64_extend_i32_u(f) | -498216206336
	g = 1
	goto b
a:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	ar = b + 152
	m.StepsLeft = c - 1
	bM = Fn8284(m, l0, h, b, ar)
	a = m.M
	c = m.StepsLeft
	if bM == n {
		g = n
		goto b
	}
	as = 0
	m.StepsLeft = c - 1
	bN = Fn8292(m, l0, ar, h, b, as, b - -64)
	a = m.M
	c = m.StepsLeft
	if bN == as {
		g = n
		goto b
	}
	at = n
	goto h
x:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = O
	goto l
m:
	if P == 0 {
		goto y
	}
	aA = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 12
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	Q = base.I32_wrap_i64(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[34])))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+1800))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA&4294967295 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b
	R = 48
	S = l0 + R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	T = b + R
	U = b + 160
	y = b + 8
	q = b + 72
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	V = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if V != 0 {
		goto z
	}
A:
	m.StepsLeft = c - 1
	aP = Fn6978(m, l0, q, U, T, y)
	a = m.M
	c = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	if aP == 0 {
		goto c
	}
B:
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	if ca<<32 == -523986010112 {
		goto C
	}
	m.StepsLeft = c - 1
	a2 = Fn8288(m, l0, y, h)
	a = m.M
	c = m.StepsLeft
	if a2 == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[34])))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+1448))
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_extend_i32_u(X) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	Y = b + 48
	Z = b + 160
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aa = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if aa != 0 {
		goto D
	}
E:
	m.StepsLeft = c - 1
	bb = Fn6978(m, l0, q, Z, Y, w)
	a = m.M
	c = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bb == 0 {
		goto c
	}
i:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	goto n
F:
	m.StepsLeft = c - 1
	aU = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q, U, T, y)
	a = m.M
	c = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aU == 0 {
		goto c
	}
	goto B
z:
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if W != 0 {
		goto F
	}
	goto A
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aZ == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	a1 = Fn8288(m, l0, a0, h)
	a = m.M
	c = m.StepsLeft
	if a1 == 0 {
		goto c
	}
	goto i
G:
	m.StepsLeft = c - 1
	bg = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q, Z, Y, w)
	a = m.M
	c = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if bg == 0 {
		goto c
	}
	goto i
D:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab != 0 {
		goto G
	}
	goto E
o:
	ac = b + 140
	r = b - -64
	z = 0
	bq = m.G0
	d = bq - 128
	m.G0 = d
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = i
	br = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = br
	cc = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = cc
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = i
	m.StepsLeft = c - 1
	bs = Fn8284(m, l0, h, d+88, d+48)
	a = m.M
	c = m.StepsLeft
	if bs == z {
		s = z
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if bt != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(d)+96))
	k = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+92))
	bx = base.I32_rem_s(k, int32(100))
	if bx != 0 {
		goto I
	}
	ad = 15
J:
	if ad&k != 0 {
		goto K
	}
	ae = 25534708
L:
	af = 4
	by = *(*int32)(unsafe.Add(a, uint32(bw<<2+ae-af)))
	ag = k - 1601
	ah = 400
	ai = base.I32_div_s(ag, ah)
	aj = k - 1901
	bz = base.I32_div_s(aj, int32(-100))
	ak = k - 1969
	al = base.I32_div_s(ak, af)
	A = 31
	bA = base.I32_rem_s(aj, int32(100))
	aB = 86400
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_s(bv+(k*365+by+ai+bz+al)+(ag-ai*ah)>>(uint(A)%32)+int32(uint32(bA)>>(uint(A)%32))+(ak-al<<2)>>(uint(A)%32)-719051)*aB - aB
	G = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	m.StepsLeft = c - 1
	B = Fn8281(m, l0, h, d+32, d+8)
	a = m.M
	c = m.StepsLeft
	if B == 0 {
		s = B
		goto g
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if bB == 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bC
	ce = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = ce
	s = B
g:
	m.G0 = d + 128
	if s != 0 {
		at = j
		goto h
	}
	g = j
	goto b
M:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bu
	cd = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(r))) = cd
	s = 1
	goto g
I:
	ad = 3
	goto J
K:
	ae = 25534656
	goto L
p:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	aC = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	cf = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ch
	t = base.I32_wrap_i64(aC)
	if uint32(t+271820) < 547580 {
		goto a
	}
	if t < 0 {
		goto N
	}
	if t != 275760 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ap == 9 {
		goto O
	}
	if ap < 10 {
		goto a
	}
e:
	aq = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, aq, 1)
	a = m.M
	c = m.StepsLeft
	g = aq
	goto b
N:
	if t != -271821 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(C == 4)&base.B2i32(am == 19) == 0 {
		goto P
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bK != 0 {
		goto a
	}
	goto e
P:
	an = 4
	if C == an {
		goto Q
	}
	ao = base.B2i32(an < C)
R:
	if ao != 0 {
		goto a
	}
	goto e
Q:
	ao = base.B2i32(19 < am)
	goto R
O:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 14 <= bL {
		goto e
	}
	goto a
S:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto w
f:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bR != 1 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	if bS != 0 {
		goto d
	}
	if aw != 0 {
		goto T
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = f
	bU = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bU) < uint32(bV) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto d
q:
	ax = 3
	if uint32(ax) < uint32(l) {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+196))
	D = ax
	E = bP + l
	goto r
s:
	F = o
	goto t
u:
	az = E
	goto v
T:
	m.StepsLeft = c - 1
	bT = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if bT == 0 {
		goto S
	}
	goto j
	goto j
}
func Fn8088(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a2, b, a3, P, y, z, Q, h, R, A, B, S, a4, T, U, C int32
	var p, a5, a6, V, W, X, a7, Y, q, a8, a9, ba, Z, bb, aa, bc int32
	var D, bd, be, bf, bg, bh, bi, r, bj, bk, bl, ab, bm, bn, ac, ad int32
	var bo, bp, bq, g, br, i, ae, af, bs, E, bt, f, ag, bu, ah, ai int32
	var aj, bv, s, F, ak, al, am, bw, bx, an, ao, ap, by, bz, bA, bB int32
	var G, H, aq, d, bC, j, t, I, ar, as, at, bD, bE, bF, bG, bH int32
	var bI, au, bJ, av, J, bK, l, bL, bM, bN, u, bO, bP, bQ, aw, ax int32
	var ay, bR, bS, az, aA, aB, aC, aD, aE, bT, K, aF, bU, aG, aH, aI int32
	var aJ, aK, L, bV, bW, aL, aM, bX, e, bY, k, v, N, aN, aO, aP int32
	var bZ, b0, b1, b2, b3, b4, aQ, b5, aR, O, b6, n, b7, b8, b9, o int32
	var ca, cb, cc, cd, ce, w, cf, cg int32
	var x, ch, aS, aT, ci, cj, ck, cl, cm, cn, aU, aV, co, cp, cq, cr int64
	var aW, cs, aX, ct, cu, cv, cw, cx, cy, aY, aZ, cz int64
	var a0, a1 float64
	a2 = m.G0
	b = a2 - 208
	m.G0 = b
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = 8
	y = *(*int32)(unsafe.Add(a, uint32(a3-P)))
	z = *(*int32)(unsafe.Add(a, uint32(y+16)))
	Q = z & 255
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	h = z >> 12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	R = int32(uint32(z)>>(uint(P)%32)) & 15
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	x = *(*int64)(unsafe.Add(a, uint32(y+24)))
	A = base.I32_wrap_i64(x)
	B = 1023
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = A & B
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = int32(uint32(A)>>10) & B
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = int32(uint32(A)>>20) & B
	S = 63
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = base.I32_wrap_i64(int64(uint64(x)>>30)) & S
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = base.I32_wrap_i64(int64(uint64(x)>>36)) & S
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = base.I32_wrap_i64(int64(uint64(x)>>42)) & 31
	ch = *(*int64)(unsafe.Add(a, uint32(y+32)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 112 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25524824
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + 56
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U != 0 {
		goto o
	}
	C = 8637704
p:
	aS = *(*int64)(unsafe.Add(a, uint32(C)))
	aT = aS & -4294967296
	if aT == -489626271744 {
		goto q
	}
	if aT != -498216206336 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0 + 12
	aa = base.I32_wrap_i64(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc
	if aa == 0 {
		goto c
	}
	D = b + 184
	m.StepsLeft = c - 1
	bd = Fn8042(m, l0, D, b+100)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	be = Fn8050(m, l0, D, b+104)
	a = m.M
	c = m.StepsLeft
	if be == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[34])))
	m.StepsLeft = c - 1
	bi = Fn8046(m, l0, D, bh+1688, b+72)
	a = m.M
	c = m.StepsLeft
	if bi != 0 {
		goto s
	}
t:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
c:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce
g:
	w = 0
h:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg
	m.G0 = b + 208
	m.StepsLeft = c
	return w
u:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	goto g
j:
	aq = b + 128
	if base.B2i32(G != 11)|base.B2i32(H != 1) == 0 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	m.StepsLeft = c - 1
	Fn8026(m, b+176, b+152, H, G, bP)
	a = m.M
	c = m.StepsLeft
	cp = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cr
	bQ = base.I32_rem_s(h, int32(100))
	if bQ != 0 {
		goto x
	}
	aw = 15
y:
	if aw&h != 0 {
		goto z
	}
	ax = 25534708
A:
	ay = 4
	bR = *(*int32)(unsafe.Add(a, uint32(R<<2+ax-ay)))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	az = h - 1969
	aA = base.I32_div_s(az, ay)
	aB = h - 1601
	aC = 400
	aD = base.I32_div_s(aB, aC)
	aE = h - 1901
	bT = base.I32_div_s(aE, int32(-100))
	K = 31
	aF = 100
	bU = base.I32_rem_s(aE, aF)
	aG = 2
	aW = 86400000
	cs = base.I64_div_u_s(base.I64_extend_i32_s(bR+(bS+(aA+(aD+(Q+h*365)+bT)+(aB-aD*aC)>>(uint(K)%32)+int32(uint32(bU)>>(uint(K)%32))+(az-aA<<(uint(aG)%32))>>(uint(K)%32)))-719051)*aW+46387767571200000, aW)
	aH = 3
	aI = base.I32_wrap_i64(cs)<<(uint(aG)%32) | aH
	aJ = 146097
	aK = base.I32_div_u_s(aI, aJ)
	aX = base.I64_extend_i32_u(aI-aK*aJ|aH) * 2939745
	L = base.I32_wrap_i64(aX)
	bV = base.B2i32(3598247879 < uint32(L))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK*aF + base.I32_wrap_i64(int64(uint64(aX)>>32)) + bV - 1468000
	bW = base.I32_div_u_s(L, int32(11758980))
	aL = bW*2141 + 132377
	if 3598247879 < uint32(L) {
		goto B
	}
	aM = 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = int32(uint32(aL)>>16) + aM
	bX = base.I32_div_u_s(aL&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX + 1
	e = b - -64
	bY = m.G0
	k = bY - 16
	m.G0 = k
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(v+271820) < 547580 {
		goto a
	}
	if v < 0 {
		goto D
	}
	if v != 275760 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aQ == 9 {
		goto E
	}
	if aQ < 10 {
		goto a
	}
d:
	aR = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 755, aR)
	a = m.M
	c = m.StepsLeft
	o = aR
k:
	m.G0 = k + 16
	if o != 0 {
		goto F
	}
G:
	w = base.B2i32(o != 0)
	goto h
H:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	G = Y
	H = 1
	goto j
o:
	C = T
	goto p
q:
	if U == 0 {
		goto v
	}
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a6&16 == 0 {
		goto I
	}
	W = p
J:
	X = 0
	m.StepsLeft = c - 1
	a7 = Fn8047(m, l0, W, X, b+108)
	a = m.M
	c = m.StepsLeft
	if a7 == X {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	switch Y {
	case 0, 5, 6, 7, 8, 9, 10, 11:
		goto H
	case 1:
		q = 8468080
		goto f
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = c - 1
	V = Fn5955(m, p, l0)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		goto i
	}
	W = V
	goto J
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = 8422299
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b, 1)
	a = m.M
	c = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	w = 0
	goto h
K:
	q = 8464644
	goto f
M:
	q = 8484506
	goto f
L:
	q = 8488334
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	m.StepsLeft = c - 1
	ba = Fn6542(m, l0, C, b - -64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8522300
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8469305
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+48, 2)
	a = m.M
	c = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if Z != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0 + 12
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bb
	goto c
N:
	m.StepsLeft = c - 1
	Fn1062(m, Z)
	a = m.M
	c = m.StepsLeft
	goto O
P:
	if uint32(g-12) <= 4294967288 {
		goto Q
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(g) < 9 {
		goto R
	}
	ae = 1000
S:
	if g == 6 {
		goto T
	}
	af = ae
U:
	bs = base.B2i32(uint32(g) < 6)
	if uint32(g) < 6 {
		goto V
	}
	E = af
W:
	bt = m.G0
	f = bt - 32
	m.G0 = f
	ag = 1
	if uint64(base.I64_extend_i32_u(i)) <= uint64(base.I64_extend_i32_u(E)-base.I64_extend_i32_u(bs^ag)) {
		goto X
	}
Y:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	ai = f + 27
	aj = f + 16
	if i < ah {
		goto Z
	}
	s = i
	F = aj
aa:
	ak = ai - F
	if ak <= 9 {
		goto ab
	}
ac:
	m.StepsLeft = c - 1
	bx = Fn622(m, F, s)
	a = m.M
	c = m.StepsLeft
	an = bx
ad:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(f))) = 8413265
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 16
	m.StepsLeft = c - 1
	Fn1069(m, l0, 540, f)
	a = m.M
	c = m.StepsLeft
	ap = ao
ae:
	m.G0 = f + 32
	by = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	if ap != 0 {
		G = g
		H = i
		goto j
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8422299
	m.StepsLeft = c - 1
	Fn11038(m, l0, 726, b+16, 1)
	a = m.M
	c = m.StepsLeft
	goto c
m:
	ad = 0
	m.StepsLeft = c - 1
	bo = Fn8047(m, l0, ac, ad, b+108)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	if bo == ad {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g != 0 {
		goto P
	}
	goto l
s:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto af
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bl&16 != 0 {
		ac = r
		goto m
	}
	m.StepsLeft = c - 1
	ab = Fn5955(m, r, l0)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		ac = ab
		goto m
	}
	goto t
af:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	goto l
Q:
	if 5 <= uint32(g) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8422299
	br = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	m.StepsLeft = c - 1
	Fn11038(m, l0, 540, b+32, 1)
	a = m.M
	c = m.StepsLeft
	goto c
R:
	ae = 60
	goto S
T:
	af = 24
	goto U
V:
	E = 1
	goto W
X:
	bu = base.I32_rem_u_s(E, i)
	if bu == 0 {
		ap = ag
		goto ae
	}
	goto Y
Z:
	bv = 45
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bv)
	s = 0 - i
	F = aj | 1
	goto aa
ab:
	al = 1
	am = int32(uint32((32-base.I32_clz(s|al))*1233) >> 12)
	bw = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[125])))
	if ak < am-base.B2i32(uint32(s) < uint32(bw))+al {
		an = ai
		goto ad
	}
	goto ac
w:
	d = b + 140
	bC = m.G0
	j = bC - 16
	m.G0 = j
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(t+271820) < 547580 {
		goto b
	}
	if t < 0 {
		goto ag
	}
	if t != 275760 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au == 9 {
		goto ah
	}
	if au < 10 {
		goto b
	}
e:
	av = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 755, av)
	a = m.M
	c = m.StepsLeft
	u = av
n:
	m.G0 = j + 16
	if u == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bO-16))) = base.I64_extend_i32_u(u) | -498216206336
	w = 1
	goto h
b:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	bK = 45
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bK)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = c - 1
	l = Fn6851(m, l0, 25540488, 8637760, j)
	a = m.M
	c = m.StepsLeft
	if l == J {
		u = J
		goto n
	}
	ci = int64(*(*int32)(unsafe.Add(a, uint32(d)+32)))
	cj = int64(*(*int32)(unsafe.Add(a, uint32(d)+28)))
	ck = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	cl = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = base.I64_extend_i32_u(bL|(bM<<8|bN<<12)) | -541165879296
	aU = ci | (cm<<36 | cn<<42 | cl<<30 | ck<<20 | cj<<10)
	a0 = base.F64_reinterpret_i64(aU)
	if base.F64_ne(a0, a0) != 0 {
		goto ai
	}
	aV = aU
aj:
	*(*int64)(unsafe.Add(a, uint32(l+24))) = aV
	co = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(l+32))) = co
	u = l
	goto n
ag:
	if t != -271821 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.B2i32(I == 4)&base.B2i32(ar == 19) == 0 {
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bD != 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bE != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bF != 0 {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bG != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bH != 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bI != 0 {
		goto b
	}
	goto e
ak:
	as = 4
	if I == as {
		goto al
	}
	at = base.B2i32(as < I)
am:
	if at != 0 {
		goto b
	}
	goto e
al:
	at = base.B2i32(19 < ar)
	goto am
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 14 <= bJ {
		goto e
	}
	goto b
ai:
	aV = 9221120237041090560
	goto aj
x:
	aw = 3
	goto y
z:
	ax = 25534656
	goto A
B:
	aM = -11
	goto C
a:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	b6 = 45
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(b6)
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	m.StepsLeft = c - 1
	n = Fn6851(m, l0, 25540488, 8637760, k)
	a = m.M
	c = m.StepsLeft
	if n == O {
		o = O
		goto k
	}
	ct = int64(*(*int32)(unsafe.Add(a, uint32(e)+32)))
	cu = int64(*(*int32)(unsafe.Add(a, uint32(e)+28)))
	cv = int64(*(*int32)(unsafe.Add(a, uint32(e)+24)))
	cw = int64(*(*int32)(unsafe.Add(a, uint32(e)+20)))
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = base.I64_extend_i32_u(b7|(b8<<8|b9<<12)) | -541165879296
	aY = ct | (cx<<36 | cy<<42 | cw<<30 | cv<<20 | cu<<10)
	a1 = base.F64_reinterpret_i64(aY)
	if base.F64_ne(a1, a1) != 0 {
		goto an
	}
	aZ = aY
ao:
	*(*int64)(unsafe.Add(a, uint32(n+24))) = aZ
	cz = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(n+32))) = cz
	o = n
	goto k
D:
	if v != -271821 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(N == 4)&base.B2i32(aN == 19) == 0 {
		goto ap
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if b4 != 0 {
		goto a
	}
	goto d
ap:
	aO = 4
	if N == aO {
		goto aq
	}
	aP = base.B2i32(aO < N)
ar:
	if aP != 0 {
		goto a
	}
	goto d
aq:
	aP = base.B2i32(19 < aN)
	goto ar
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 14 <= b5 {
		goto d
	}
	goto a
an:
	aZ = 9221120237041090560
	goto ao
F:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(ca-16))) = base.I64_extend_i32_u(o) | -498216206336
	goto G
}
func Fn8363(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aU, b, aV, o, aW, U, V, y, aX, aY, W, p, z, aZ, X, h int32
	var a0, a1, Y, k, a2, a3, a4, a5, a6, a7, Z, f, a8, a9, ba, bb int32
	var bc, bd, be, bf, A, B, t, bg, bh, aa, bi, ab, bj, ac, ad, ae int32
	var bk, u, bl, bm, af, bn, bo, bp, bq, br, bs, bt, ag, q, C, bu int32
	var ah, i, bv, bw, ai, l, bx, by, bz, bA, bB, bC, aj, g, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, D, E, v, bL, bM, bN, bO, F, bP, bQ int32
	var ak, al, bR, bS, bT, am, r, an, ao, ap, aq, bU, bV, bW, G, bX int32
	var bY, H, bZ, b0, ar, as, at, b1, b2, b3, I, b4, b5, J, b6, b7 int32
	var K, au, av, aw, ax, b8, b9, ay, ca, cb, L, az, cc, cd, aA, ce int32
	var cf, aB, N, aC, O, cg, aD, j, s, d, aE, n, aF, ch, ci, aG int32
	var P, Q, R, aH, cj, ck, cl, cm, cn, co, cp, aI, aJ, cq, aK, aL int32
	var e, cr, cs int32
	var ct, cu, cv, aM, aN, cw, cx, cy, cz, cA, aO, w, aP, aQ, aR, aS int64
	var S, x, cB, cC, cD, T int64
	var cE, cF, aT, cG float64
	aU = m.G0
	b = aU - 160
	m.G0 = b
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(aV-8)))
	ct = int64(*(*int8)(unsafe.Add(a, uint32(o+40))))
	cE = *(*float64)(unsafe.Add(a, uint32(o+16)))
	cu = *(*int64)(unsafe.Add(a, uint32(o+24)))
	cv = *(*int64)(unsafe.Add(a, uint32(o+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 72 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*uint32)(unsafe.Add(a, uint32(b)+104)) = uint32(cv)
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(cu)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_trunc_sat_f64_s(cE)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ct&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V != 0 {
		goto q
	}
	y = 8637704
r:
	aM = *(*int64)(unsafe.Add(a, uint32(y)))
	aN = aM & -4294967296
	if aN == -489626271744 {
		goto s
	}
	if aN != -498216206336 {
		goto t
	}
	ac = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = base.I32_wrap_i64(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	if ad == 0 {
		aK = ae
		aL = ac
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 128
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[34])))
	af = b + 136
	m.StepsLeft = c - 1
	bn = Fn8046(m, l0, b+48, bm+340, af)
	a = m.M
	c = m.StepsLeft
	if bn != 0 {
		goto u
	}
v:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	e = u
c:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	m.G0 = b + 160
	m.StepsLeft = c
	return e
k:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK
	e = 0
	goto c
e:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(cq-16))) = -532575944704
	e = 1
	goto c
l:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	e = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(bP+36))))
	if cz<<32 == -541165879296 {
		goto x
	}
	ak = b + 104
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(al)
	bR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bR == al {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	r = Fn8282(m, l0, ak)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		e = F
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aO
	ao = 25908952
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aO
	ap = 1000000
	aq = base.I32_div_s(am, ap)
	bU = *(*int32)(unsafe.Add(a, uint32(an)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+60))
	m.StepsLeft = c - 1
	bW = m.T0[bV].(func(*base.Module, int32, float64, int32, int32) int32)(m, an, base.F64_convert_i64_s(base.I64_extend_i32_s(aq)+cA*1000+base.I64_extend_i32_u(base.B2i32(am != aq*ap))), 0, b+128)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	cF = *(*float64)(unsafe.Add(a, uint32(b)+136))
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if G != 0 {
		goto z
	}
A:
	H = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if H != 0 {
		goto B
	}
C:
	if bW == 0 {
		goto e
	}
	ar = b + 136
	w = base.I64_trunc_sat_f64_s(cF)
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = aP
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = aP
	at = 25908952
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	aT = base.F64_convert_i64_s(w)
	b1 = *(*int32)(unsafe.Add(a, uint32(as)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+60))
	m.StepsLeft = c - 1
	b3 = m.T0[b2].(func(*base.Module, int32, float64, int32, int32) int32)(m, as, aT, 0, b+128)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	cG = *(*float64)(unsafe.Add(a, uint32(b)+136))
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if I != 0 {
		goto E
	}
F:
	J = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if J != 0 {
		goto G
	}
H:
	if b3 != 0 {
		goto I
	}
J:
	aR = 1000
	aS = base.I64_div_s(w, aR)
	S = w - aS*aR
	x = S>>63 + aS
	if x < -8640000000000 {
		goto e
	}
	aB = base.I32_wrap_i64(S)
	if S < 0 {
		goto K
	}
	N = aB
L:
	if x == 8640000000000 {
		goto M
	}
	aC = base.B2i32(x < 8640000000001)
N:
	if aC == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N * 1000000
O:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	cg = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	aD = b + 128
	m.StepsLeft = c - 1
	j = Fn6851(m, l0, 25542440, 8637760, aD)
	a = m.M
	c = m.StepsLeft
	if j == O {
		e = O
		goto c
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(j+16))) = base.F64_convert_i64_s(cB)
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	*(*int64)(unsafe.Add(a, uint32(j+24))) = cC | -541165879296
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+104)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD | -498216206336
	s = 2
	T = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(j+32))) = T
	if uint64(T) < 18446743571198377984 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(T)&-1048576)))
	if d == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aE != j {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(s) < uint32(n) {
		goto P
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aG = ci + n
	if uint32(aG) < uint32(s) {
		goto f
	}
	P = 3
	Q = aG
Q:
	if uint32(s) < uint32(n) {
		goto R
	}
	R = n
S:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = R
	if uint32(P) < uint32(Q) {
		goto T
	}
	aH = P
U:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = aH - R
V:
	co = int32(*(*int8)(unsafe.Add(a, uint32(b)+112)))
	*(*int64)(unsafe.Add(a, uint32(j+40))) = base.I64_extend_i32_u(co) | -539018395648
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(cp-16))) = base.I64_extend_i32_u(j) | -498216206336
	e = 1
	goto c
q:
	y = U
	goto r
s:
	if V == 0 {
		goto w
	}
	cw = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0 + 24
	*(*uint32)(unsafe.Add(a, uint32(b)+136)) = uint32(cw)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = m.G0
	W = 16
	p = aY - W
	m.G0 = p
	z = *(*int32)(unsafe.Add(a, uint32(b+136)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aZ&W != 0 {
		h = z
		goto n
	}
	m.StepsLeft = c - 1
	X = Fn5955(m, z, l0)
	a = m.M
	c = m.StepsLeft
	if X != 0 {
		h = X
		goto n
	}
	t = 0
g:
	m.G0 = p + 16
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	aa = 0
	if t != 0 {
		F = aa
		goto m
	}
	e = aa
	goto c
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch a0 - 4 {
	case 0:
		goto W
	default:
	case 4:
		goto X
	}
a:
	m.StepsLeft = c - 1
	B = Fn5450(m, l0, h, 34)
	a = m.M
	c = m.StepsLeft
	if B == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p))) = 8472022
	m.StepsLeft = c - 1
	Fn1071(m, l0, 540, p)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, B)
	a = m.M
	c = m.StepsLeft
	t = 0
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = A
	t = 1
	goto g
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if Z&64 != 0 {
		goto Z
	}
	f = a7
aa:
	if Z&1024 == 0 {
		goto ab
	}
	cx = *(*int64)(unsafe.Add(a, uint32(f)))
	if cx != 8319678385385468528 {
		goto a
	}
	A = 1
	goto h
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y&64 != 0 {
		goto ac
	}
	k = a1
ad:
	if Y&1024 == 0 {
		goto ae
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a6 != 1954047342 {
		goto a
	}
af:
	A = 0
	goto h
ac:
	k = h + 8
	goto ad
ae:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if a2 != 110 {
		goto a
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if a3 != 101 {
		goto a
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if a4 != 120 {
		goto a
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if a5 == 116 {
		goto af
	}
	goto a
Z:
	f = h + 8
	goto aa
ab:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if a8 != 112 {
		goto a
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if a9 != 114 {
		goto a
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ba != 101 {
		goto a
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if bb != 118 {
		goto a
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if bc != 105 {
		goto a
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if bd != 111 {
		goto a
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if be != 117 {
		goto a
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(f)+14)))
	if bf != 115 {
		goto a
	}
	A = 1
	goto h
Y:
	t = 0
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	m.StepsLeft = c - 1
	bi = Fn6542(m, l0, y, b+128)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8472022
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8470633
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, b+16, 2)
	a = m.M
	c = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if ab != 0 {
		goto ag
	}
ah:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = bj
	aL = l0 + 12
	goto k
ag:
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
	goto ah
ai:
	bt = m.G0
	ag = 16
	q = bt - ag
	m.G0 = q
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bu&ag != 0 {
		i = C
		goto o
	}
	m.StepsLeft = c - 1
	ah = Fn5955(m, C, l0)
	a = m.M
	c = m.StepsLeft
	if ah != 0 {
		i = ah
		goto o
	}
	v = 0
i:
	m.G0 = q + 16
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	if v == 0 {
		e = u
		goto c
	}
	F = u
	goto m
u:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bo != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8472022
	m.StepsLeft = c - 1
	Fn11038(m, l0, 726, b, 1)
	a = m.M
	c = m.StepsLeft
	goto v
o:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch bv - 4 {
	case 0:
		goto aj
	default:
	case 4:
		goto ak
	}
b:
	m.StepsLeft = c - 1
	E = Fn5450(m, l0, i, 34)
	a = m.M
	c = m.StepsLeft
	if E == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q))) = 8472022
	m.StepsLeft = c - 1
	Fn1071(m, l0, 540, q)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, E)
	a = m.M
	c = m.StepsLeft
	v = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b+68))) = D
	v = 1
	goto i
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj&64 != 0 {
		goto am
	}
	g = bC
an:
	if aj&1024 == 0 {
		goto ao
	}
	cy = *(*int64)(unsafe.Add(a, uint32(g)))
	if cy != 8319678385385468528 {
		goto b
	}
	D = 1
	goto j
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai&64 != 0 {
		goto ap
	}
	l = bw
aq:
	if ai&1024 == 0 {
		goto ar
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if bB != 1954047342 {
		goto b
	}
as:
	D = 0
	goto j
ap:
	l = i + 8
	goto aq
ar:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bx != 110 {
		goto b
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if by != 101 {
		goto b
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if bz != 120 {
		goto b
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if bA == 116 {
		goto as
	}
	goto b
am:
	g = i + 8
	goto an
ao:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bD != 112 {
		goto b
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if bE != 114 {
		goto b
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bF != 101 {
		goto b
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if bG != 118 {
		goto b
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if bH != 105 {
		goto b
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if bI != 111 {
		goto b
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if bJ != 117 {
		goto b
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bK != 115 {
		goto b
	}
	D = 1
	goto j
al:
	v = 0
	goto i
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bQ-16))) = -532575944704
	e = 1
	goto c
at:
	if aA == 7 {
		goto l
	}
	aJ = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, aJ, 1)
	a = m.M
	c = m.StepsLeft
	e = aJ
	goto c
au:
	if ay == 7 {
		goto l
	}
	aI = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, aI, 1)
	a = m.M
	c = m.StepsLeft
	e = aI
	goto c
y:
	m.StepsLeft = c - 1
	bS = Fn8281(m, l0, ak, b+88, b+40)
	a = m.M
	c = m.StepsLeft
	if bS == 0 {
		e = F
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if bT != 0 {
		goto O
	}
	goto e
z:
	bX = *(*int32)(unsafe.Add(a, uint32(G)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	m.StepsLeft = c - 1
	m.T0[bY].(func(*base.Module, int32))(m, G)
	a = m.M
	c = m.StepsLeft
	goto A
B:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	m.StepsLeft = c - 1
	m.T0[b0].(func(*base.Module, int32))(m, H)
	a = m.M
	c = m.StepsLeft
	goto C
E:
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	m.StepsLeft = c - 1
	m.T0[b5].(func(*base.Module, int32))(m, I)
	a = m.M
	c = m.StepsLeft
	goto F
G:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	m.StepsLeft = c - 1
	m.T0[b7].(func(*base.Module, int32))(m, J)
	a = m.M
	c = m.StepsLeft
	goto H
I:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = b + 128
	aw = b + 156
	ax = b + 152
	b8 = *(*int32)(unsafe.Add(a, uint32(au)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+24))
	m.StepsLeft = c - 1
	m.T0[b9].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, au, aT, K, av, aw, ax)
	a = m.M
	c = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if K < ay {
		goto au
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	aQ = base.I64_trunc_sat_f64_s(cG)
	cc = *(*int32)(unsafe.Add(a, uint32(az)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+24))
	m.StepsLeft = c - 1
	m.T0[cd].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, az, base.F64_convert_i64_s(aQ), L, av, aw, ax)
	a = m.M
	c = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if L < aA {
		goto at
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ca+cb == ce+cf {
		w = aQ
		goto D
	}
	goto J
K:
	N = aB + 1000
	goto L
M:
	aC = base.B2i32(N == 0)
	goto N
av:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto V
f:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if cj != 1 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if ck != 0 {
		goto d
	}
	if aE != 0 {
		goto aw
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = j
	cm = *(*int32)(unsafe.Add(a, uint32(d)+172))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(cm) < uint32(cn) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto d
P:
	aF = 3
	if uint32(aF) < uint32(n) {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+196))
	P = aF
	Q = ch + n
	goto Q
R:
	R = s
	goto S
T:
	aH = Q
	goto U
aw:
	m.StepsLeft = c - 1
	cl = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if cl == 0 {
		goto av
	}
	goto p
	goto p
}
func Fn8411(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var O, cx, b, cy, s, cz, cA, g, av, aw, P, ax, z, Q, cB, R int32
	var ay, S, az, aA, aB, aC, aD, aE, aF, aG, T, cC, cD, aH, aI, cE int32
	var cF, l, cG, cH, aJ, aK, aL, cI, aM, aN, aO, aP, cJ, aQ, aR, U int32
	var aS, cK, aT, aU, aV, aW, aX, V, cL, aY, A, cM, B, aZ, t, cN int32
	var a0, u, C, a1, a2, D, cO, c, cP, cQ, cR, cS, cT, n, cU, cV int32
	var a3, a4, a5, cW, a6, a7, a8, a9, cX, ba, bb, W, cY, X, cZ, c0 int32
	var E, F, bc, c1, d, c2, c3, c4, c5, c6, o, c7, c8, bd, be, bf int32
	var c9, bg, bh, bi, bj, da, bk, bl, Y, db, Z, dc, dd, p, bm, bn int32
	var G, aa, de, bo, df, bp, ab, bq, ac, br, bs, ad, ae, H, bt, bu int32
	var af, ag, bv, bw, bx, ah, by, bz, ai, bA, bB, v, dg, dh int32
	var I, di, dj, dk, bC, dl, bD, bE, bF, aj, bG, bH, w, ak, bI, bJ int64
	var bK, al, j, bL, q, bM, bN, bO, bP, bQ, bR, bS, bT, dm, bU, bV int64
	var dn, bW, h, do, dp, bX, am, dq, i, dr, ds, bY, an, dt, bZ, b0 int64
	var x, ao, b1, b2, b3, k, b4, b5, b6, b7, J, b8, b9, K, ca, L int64
	var ap, cb, cc, cd, ce, cf, cg, ch, r, aq, ar, ci, cj, N, ck, cl int64
	var y, cm, as, cn, at, co, au, cp, cq, cr, cs int64
	var du, ct, cu, cv, f, cw float64
	O = 0
	I = 0
	cx = m.G0
	b = cx - 144
	m.G0 = b
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(cy-8)))
	di = int64(*(*int8)(unsafe.Add(a, uint32(s+40))))
	du = *(*float64)(unsafe.Add(a, uint32(s+16)))
	dj = *(*int64)(unsafe.Add(a, uint32(s+32)))
	dk = *(*int64)(unsafe.Add(a, uint32(s+24)))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 72 | 4
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(dk)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25536176
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	*(*uint32)(unsafe.Add(a, uint32(b)+104)) = uint32(dj)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cz
	bC = base.I64_trunc_sat_f64_s(du)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = di&4294967295 | -541165879296
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	dl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	m.StepsLeft = e - 1
	cA = Fn8290(m, l0, b+88, b)
	a = m.M
	e = m.StepsLeft
	if cA == O {
		v = O
		goto a
	}
	g = b + 32
	av = b + 128
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	bE = 1000000000
	bF = base.I64_div_s(bD, bE)
	aj = bD - bF*bE
	aw = base.I32_wrap_i64(aj)
	if aj < 0 {
		goto l
	}
	P = aw
m:
	ax = *(*int32)(unsafe.Add(a, uint32(av)+8))
	z = ax + P
	if base.B2i32(P < 0) == base.B2i32(z < ax) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	m.G0 = b + 144
	m.StepsLeft = e
	return v
o:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cH = base.I32_rem_s(l, int32(100))
	if cH != 0 {
		goto p
	}
	aJ = 15
q:
	if aJ&l != 0 {
		goto r
	}
	aK = 25534708
s:
	aL = 4
	cI = *(*int32)(unsafe.Add(a, uint32(cG<<2+aK-aL)))
	aM = l - 1601
	aN = 400
	aO = base.I32_div_s(aM, aN)
	aP = l - 1901
	cJ = base.I32_div_s(aP, int32(-100))
	aQ = l - 1969
	aR = base.I32_div_s(aQ, aL)
	U = 31
	aS = 100
	cK = base.I32_rem_s(aP, aS)
	aT = 2
	bV = 86400000
	dn = base.I64_div_u_s(base.I64_extend_i32_s(cF+(l*365+cI+aO+cJ+aR)+(aM-aO*aN)>>(uint(U)%32)+int32(uint32(cK)>>(uint(U)%32))+(aQ-aR<<(uint(aT)%32))>>(uint(U)%32)-719050)*bV+46387767571200000, bV)
	aU = 3
	aV = base.I32_wrap_i64(dn)<<(uint(aT)%32) | aU
	aW = 146097
	aX = base.I32_div_u_s(aV, aW)
	bW = base.I64_extend_i32_u(aV-aX*aW|aU) * 2939745
	V = base.I32_wrap_i64(bW)
	cL = base.B2i32(3598247879 < uint32(V))
	aY = aX*aS + base.I32_wrap_i64(int64(uint64(bW)>>32)) + cL
	A = aY - 1468000
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	cM = base.I32_div_u_s(V, int32(11758980))
	B = cM*2141 + 132377
	if 3598247879 < uint32(V) {
		goto t
	}
	aZ = 1
u:
	t = int32(uint32(B)>>16) + aZ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	cN = base.I32_div_u_s(B&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cN + 1
	if uint32(aY-1196180) < 547580 {
		goto b
	}
	if A < 0 {
		goto v
	}
	if A != 275760 {
		goto c
	}
	if t == 9 {
		goto w
	}
	a0 = base.B2i32(t < 10)
x:
	if a0 != 0 {
		goto b
	}
c:
	bB = 0
	m.StepsLeft = e - 1
	Fn11038(m, l0, 753, bB, 1)
	a = m.M
	e = m.StepsLeft
	v = bB
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
l:
	P = aw + 1000000000
	goto m
n:
	bG = aj>>63 + bF
	bH = *(*int64)(unsafe.Add(a, uint32(av)))
	w = bH + bG
	Q = base.B2i32(bG < 0) ^ base.B2i32(w < bH)
	if 1000000000 <= z {
		goto y
	}
	if Q != 0 {
		goto f
	}
	bK = w
	R = z
z:
	ay = 1000000
	S = base.I32_div_s(R, ay)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	az = R - S*ay
	aA = 1000
	aB = base.I32_div_s(az, aA)
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = az - aB*aA
	al = 1000
	j = base.I64_extend_i32_s(S) + bK*al
	bL = base.I64_div_s(j, al)
	q = 63
	bM = 60
	bN = base.I64_rem_s((j-bL*al)>>(uint(q)%64)+bL, bM)
	aC = 60
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = base.I32_wrap_i64(bN>>(uint(q)%64))&aC + base.I32_wrap_i64(bN)
	bO = 60000
	bP = base.I64_div_s(j, bO)
	bQ = base.I64_rem_s((j-bP*bO)>>(uint(q)%64)+bP, bM)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = base.I32_wrap_i64(bQ>>(uint(q)%64))&aC + base.I32_wrap_i64(bQ)
	bR = 3600000
	bS = base.I64_div_s(j, bR)
	bT = base.I64_rem_s((j-bS*bR)>>(uint(q)%64)+bS, int64(24))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = base.I32_wrap_i64(bT>>(uint(q)%64))&24 + base.I32_wrap_i64(bT)
	dm = base.I64_div_u_s(j+46387767571200000, int64(86400000))
	aD = 3
	aE = base.I32_wrap_i64(dm)<<2 | aD
	aF = 146097
	aG = base.I32_div_u_s(aE, aF)
	bU = base.I64_extend_i32_u(aE-aG*aF|aD) * 2939745
	T = base.I32_wrap_i64(bU)
	cC = base.B2i32(3598247879 < uint32(T))
	*(*int32)(unsafe.Add(a, uint32(g))) = aG*100 + base.I32_wrap_i64(int64(uint64(bU)>>32)) + cC - 1468000
	cD = base.I32_div_u_s(T, int32(11758980))
	aH = cD*2141 + 132377
	if 3598247879 < uint32(T) {
		goto A
	}
	aI = 1
B:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = int32(uint32(aH)>>16) + aI
	cE = base.I32_div_u_s(aH&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cE + 1
	goto o
y:
	ak = w + 1
	cB = base.B2i32(ak < w)
	if Q|cB != 0 {
		goto f
	}
	if ak < w {
		goto C
	}
	bI = ak
D:
	if Q != 0 {
		goto E
	}
	bJ = bI
F:
	bK = bJ
	R = z - 1000000000
	goto z
C:
	bI = 0
	goto D
E:
	bJ = 1
	goto F
A:
	aI = -11
	goto B
p:
	aJ = 3
	goto q
r:
	aK = 25534656
	goto s
t:
	aZ = -11
	goto u
b:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	C = b + 104
	a1 = b + 32
	a2 = 128
	D = b + a2
	cO = m.G0
	c = cO - a2
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = h
	cP = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cP
	do = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = do
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h
	m.StepsLeft = e - 1
	cQ = Fn8284(m, l0, C, c+88, c+48)
	a = m.M
	e = m.StepsLeft
	if cQ == u {
		E = u
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cR != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(c)+96))
	n = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cV = base.I32_rem_s(n, int32(100))
	if cV != 0 {
		goto H
	}
	a3 = 15
I:
	if a3&n != 0 {
		goto J
	}
	a4 = 25534708
K:
	a5 = 4
	cW = *(*int32)(unsafe.Add(a, uint32(cU<<2+a4-a5)))
	a6 = n - 1601
	a7 = 400
	a8 = base.I32_div_s(a6, a7)
	a9 = n - 1901
	cX = base.I32_div_s(a9, int32(-100))
	ba = n - 1969
	bb = base.I32_div_s(ba, a5)
	W = 31
	cY = base.I32_rem_s(a9, int32(100))
	bX = 86400
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(cT+(n*365+cW+a8+cX+bb)+(a6-a8*a7)>>(uint(W)%32)+int32(uint32(cY)>>(uint(W)%32))+(ba-bb<<2)>>(uint(W)%32)-719051)*bX - bX
	am = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	m.StepsLeft = e - 1
	X = Fn8281(m, l0, C, c+32, c+8)
	a = m.M
	e = m.StepsLeft
	if X == 0 {
		E = X
		goto d
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cZ == 0 {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c0
	dq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = dq
	E = X
d:
	m.G0 = c + 128
	if E == 0 {
		v = u
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	bc = b + 20
	c1 = m.G0
	d = c1 - 128
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = i
	c2 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = c2
	dr = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = dr
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = i
	m.StepsLeft = e - 1
	c3 = Fn8284(m, l0, C, d+88, d+48)
	a = m.M
	e = m.StepsLeft
	if c3 == F {
		p = F
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if c4 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+96))
	o = *(*int32)(unsafe.Add(a, uint32(d)+88))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	c8 = base.I32_rem_s(o, int32(100))
	if c8 != 0 {
		goto N
	}
	bd = 15
O:
	if bd&o != 0 {
		goto P
	}
	be = 25534708
Q:
	bf = 4
	c9 = *(*int32)(unsafe.Add(a, uint32(c7<<2+be-bf)))
	bg = o - 1601
	bh = 400
	bi = base.I32_div_s(bg, bh)
	bj = o - 1901
	da = base.I32_div_s(bj, int32(-100))
	bk = o - 1969
	bl = base.I32_div_s(bk, bf)
	Y = 31
	db = base.I32_rem_s(bj, int32(100))
	bY = 86400
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = base.I64_extend_i32_s(c6+(o*365+c9+bi+da+bl)+(bg-bi*bh)>>(uint(Y)%32)+int32(uint32(db)>>(uint(Y)%32))+(bk-bl<<2)>>(uint(Y)%32)-719051)*bY - bY
	an = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	m.StepsLeft = e - 1
	Z = Fn8281(m, l0, C, d+32, d+8)
	a = m.M
	e = m.StepsLeft
	if Z == 0 {
		p = Z
		goto e
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if dc == 0 {
		goto R
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd
	dt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = dt
	p = Z
e:
	m.G0 = d + 128
	if p == 0 {
		v = p
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = bn - bm
	if base.B2i32(0 < bm) == base.B2i32(G < bn) {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if 27833 <= uint32(B&65535) {
		goto c
	}
	goto b
T:
	if uint32(B&65535) <= 38537 {
		goto c
	}
	goto b
v:
	if A != -271821 {
		goto c
	}
	if t == 4 {
		goto T
	}
	a0 = base.B2i32(3 < t)
	goto x
L:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cS
	dp = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(D))) = dp
	E = 1
	goto d
H:
	a3 = 3
	goto I
J:
	a4 = 25534656
	goto K
R:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c5
	ds = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ds
	p = 1
	goto e
N:
	bd = 3
	goto O
P:
	be = 25534656
	goto Q
g:
	*(*int32)(unsafe.Add(a, _consts[24])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)))
	x = b0 - bZ
	aa = base.B2i32(0 < bZ) ^ base.B2i32(x < b0)
	if G < 0 {
		goto U
	}
	if aa != 0 {
		goto g
	}
	bo = G
	b3 = x
V:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = base.I64_extend_i32_s(bo) + b3*1000000000
	if k == 0 {
		f = float64(0)
		goto h
	}
	if uint64(k+9007199254740991) <= 18014398509481982 {
		f = base.F64_div(base.F64_convert_i64_s(k), float64(3.6e+12))
		goto h
	}
	b4 = 0
	b5 = k >> 63
	b6 = k ^ b5 - b5
	b7 = 3600000000000
	J = base.I64_div_u_s(b6, b7)
	b8 = b6 - J*b7
	if base.B2i32(b8 == b4) == 0 {
		goto W
	}
	ct = base.F64_convert_i64_u(J)
	if k < 0 {
		goto X
	}
	cu = ct
Y:
	cv = cu
Z:
	f = cv
h:
	if base.F64_ne(f, f) != 0 {
		goto aa
	}
	cw = f
ab:
	bA = 0
	cp = base.I64_reinterpret_f64(f)
	cq = cp & 9223372036854775807
	cr = 9218868437227405312
	if base.B2i32(base.F64_ge(f, float64(-2.147483648e+09)) == bA)|(base.B2i32(cp == int64(-9223372036854775807-1))|base.B2i32(cq == cr)|base.B2i32(uint64(cr) < uint64(cq)))|(base.B2i32(base.F64_le(f, float64(2.147483647e+09)) == bA)|base.F64_ne(f, base.F64_trunc(f))) != 0 {
		goto ac
	}
	cs = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(f)) | -541165879296
ad:
	*(*int64)(unsafe.Add(a, uint32(df-16))) = cs
	v = p
	goto a
U:
	ao = x - 1
	de = base.B2i32(x <= ao)
	if aa|de != 0 {
		goto g
	}
	if x <= ao {
		goto ae
	}
	b1 = ao
af:
	if aa != 0 {
		goto ag
	}
	b2 = b1
ah:
	bo = G + 1000000000
	b3 = b2
	goto V
ae:
	b1 = 0
	goto af
ag:
	b2 = -1
	goto ah
W:
	bp = 64
	b9 = b4
	K = 60
ai:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ca = 4
	L = b9 << (uint(ca) % 64)
	ap = L | int64(uint64(J)>>(uint(K)%64))&15
	cb = K - ca
	ab = bp - 4
	if K == 0 {
		goto aj
	}
	if uint64(L) < 9007199254740992 {
		bp = ab
		b9 = ap
		K = cb
		goto ai
	}
aj:
	if 9007199254740991 < uint64(L) {
		goto ak
	}
	bq = ab
	cc = ap
	cd = b8
al:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ce = 4
	cf = cd << (uint(ce) % 64)
	cg = 3600000000000
	ch = base.I64_div_u_s(cf, cg)
	r = ch + cc<<(uint(ce)%64)
	ac = bq - 4
	aq = cf - ch*cg
	if aq == 0 {
		goto am
	}
	if uint64(r) < 9007199254740992 {
		bq = ac
		cc = r
		cd = aq
		goto al
	}
am:
	if uint64(r) < 9007199254740992 {
		bx = ac
		as = r
		goto i
	}
	br = ac
	ar = r
	ci = r
	cj = aq
an:
	bs = base.I32_clz(base.I32_wrap_i64(int64(uint64(ci) >> 53)))
	ad = 32 - bs
	ae = ad + br
	H = -1
	bt = base.I32_wrap_i64(ar) & int32(int64(H<<(uint(ad)%32))^int64(H))
	bu = bs ^ 31
	af = 0
	N = int64(uint64(ar) >> (uint(base.I64_extend_i32_u(ad)) % 64))
	ck = -1
	if base.B2i32(int32(uint32(bt)>>(uint(bu)%32)) == af)|base.B2i32(base.I32_wrap_i64(N)&1|bt&int32(int64(H<<(uint(bu)%32))^int64(H)) == af)&base.B2i32(cj|J&(ck<<(uint(cb+4)%64)^ck) == 0) == af {
		goto ao
	}
	ag = ae
	y = N
ap:
	cm = base.I64_clz(y)
	bv = base.I32_wrap_i64(cm)
	if uint64(y) < 9007199254740992 {
		goto aq
	}
	bw = 11 - bv
	ai = bw + ag
	au = int64(uint64(y) >> (uint(base.I64_extend_i32_u(bw)) % 64))
j:
	cv = base.F64_reinterpret_i64(au&4503599627370495 | k&int64(-9223372036854775807-1) | base.I64_extend_i32_u(ai+1075)<<52)
	goto Z
k:
	if co == 11 {
		ai = ah
		au = at
		goto j
	}
	bz = by - 11
	ai = ah - bz
	au = at << (uint(base.I64_extend_i32_u(bz)) % 64)
	goto j
i:
	cn = base.I64_clz(as)
	ah = bx
	by = base.I32_wrap_i64(cn)
	at = as
	co = cn
	goto k
ak:
	br = ab
	ar = ap
	ci = L
	cj = 1
	goto an
ao:
	cl = N + 1
	if uint64(N) < 9007199254740991 {
		bx = ae
		as = cl
		goto i
	}
	ag = ae + 1
	y = int64(uint64(cl) >> 1)
	goto ap
aq:
	ah = ag
	by = bv
	at = y
	co = cm
	goto k
X:
	cu = base.F64_neg(ct)
	goto Y
aa:
	cw = math.Float64frombits(uint64(0x7ff8000000000000))
	goto ab
ac:
	cs = base.I64_reinterpret_f64(cw)
	goto ad
}
func Fn8666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, x, d, e, c, l, i, f, n, g, h, y, o, p, z, A int32
	var B, C, q, D, r, E, s, t, F, u, v, G, H, w, I, j int32
	var J int32
	_ = J
	k = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	if k < l1 {
		goto d
	}
	e = k
e:
	if 1114111 <= e {
		goto f
	}
	c = e
g:
	l = 0
	if l < l2 {
		goto h
	}
	i = l
i:
	if 1114111 <= i {
		goto j
	}
	f = i
k:
	if uint32(e) < uint32(f) {
		goto l
	}
	if c != f {
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn8669(m, l0, c)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return l0
d:
	e = l1
	goto e
f:
	c = 1114111
	goto g
h:
	i = l2
	goto i
j:
	f = 1114111
	goto k
l:
	n = 1
	g = f + n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h&n == 0 {
		goto c
	}
	if h != 1 {
		goto m
	}
	p = -2
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if z|A != 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if B&1 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = C + h<<2
	if c == p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q-4))) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 <= 1114110 {
		goto p
	}
	m.StepsLeft = b - 1
	H = Fn8667(m, l0, r+1)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(I+w<<2))) = 1114112
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j == 0 {
		goto b
	}
	if j != 25542640 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	m.StepsLeft = b - 1
	Fn8668(m, l0, d+4, 2)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(y+h<<2-8)))
	if c < o {
		goto c
	}
	p = o
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(q-8))) = g
	if g != 1114112 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D - 1
	goto a
p:
	m.StepsLeft = b - 1
	E = Fn8667(m, l0, r+2)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + t
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = 2
	*(*int32)(unsafe.Add(a, uint32(F+s<<(uint(u)%32)))) = g
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v + t
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(G+v<<(uint(u)%32)))) = 1114112
	goto a
q:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn8980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aJ, n, aK, o, K, L, aL, N, O, aM, aN, aO, aP, aQ, aR int32
	var j, u, P, aS, aT, aU, aV, Q, R, S, aW, T, aX, aY, aZ, a0 int32
	var a1, a2, U, V, a3, a4, a5, a6, W, a7, a8, a9, X, Y, Z, ba int32
	var v, bb, bc, bd, be, aa, bf, w, bg, bh, bi, bj, ab, ac, ad, bk int32
	var x, bl, bm, bn, bo, ae, bp, y, bq, br, bs, bt, af, ag, ah, bu int32
	var ai, bv, bw, bx, by, bz, bA, bB, e, g, h, aj, bC, bD, ak, bE int32
	var al, am, an, bF, p, bG, q, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var f, bQ, bR, ao, z, bS, ap, bT, i, bU, aq, ar, bV, A, bW, bX int32
	var bY, bZ, b0, as, at, b1, B, b2, b3, b4, au, av, b5, C, b6, b7 int32
	var b8, b9, ca, aw, ax, cb, D, cc, cd int32
	var k, E, l, ay, ce, r, az, F, c, s, aA, aB, G, aC, aD, H float64
	var aE, aF, I, cf, aG, t, aH, aI, J float64
	d = 0
	aJ = m.G0
	n = aJ - 16
	m.G0 = n
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < aK {
		goto a
	}
	if 24 <= uint32(l1) {
		goto p
	}
	if l2 == 0 {
		goto a
	}
	k = base.F64_convert_i32_s(l2)
	o = 1
	switch l1 {
	case 0:
		goto q
	case 1, 17:
		goto r
	case 2, 19, 23:
		j = l2
		goto d
	case 3, 4, 8:
		E = float64(6.048e+08)
		goto i
	case 5, 6, 7, 18, 20:
		goto s
	case 9:
		goto t
	case 10, 11:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14, 21:
		l = k
		e = o
		g = d
		h = d
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
a:
	m.G0 = n + 16
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aj&1 != 0 {
		p = aj
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+124))
	m.StepsLeft = b - 1
	m.T0[bD].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	ak = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bE <= ak {
		goto x
	}
y:
	if e == 0 {
		f = ak
		goto b
	}
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if W&1 == 0 {
		goto A
	}
	v = W
B:
	if v&2 == 0 {
		goto C
	}
	w = v
D:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if w&1 == 0 {
		goto E
	}
	x = w
F:
	if x&2 == 0 {
		goto G
	}
	y = x
H:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if y&1 == 0 {
		goto I
	}
	ai = y
J:
	if ai&2 == 0 {
		goto K
	}
L:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = base.F64_mul(E, k)
	e = 0
	g = bg + bq
	h = bB
	goto c
t:
	E = float64(4.32e+07)
	goto i
w:
	l = base.F64_mul(k, float64(1000))
	e = o
	g = d
	h = d
	goto c
v:
	l = base.F64_mul(k, float64(60000))
	e = o
	g = d
	h = d
	goto c
u:
	l = base.F64_mul(k, float64(3.6e+06))
	e = o
	g = d
	h = d
	goto c
s:
	E = float64(8.64e+07)
	goto i
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	P = u | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(P)
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aS {
		goto a
	}
	if u&1 == 0 {
		goto M
	}
	T = P
N:
	if T&2 == 0 {
		goto O
	}
P:
	U = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4))
	V = j + U
	if base.B2i32(j < 0) != base.B2i32(V < U) {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn8970(m, l0, l1, V)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+204))
	m.StepsLeft = b - 1
	m.T0[a4].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	b = m.StepsLeft
	if u&16 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8969(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	a6 = a5 & 239
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(a6)
	goto a
r:
	m.StepsLeft = b - 1
	aO = Fn8968(m, l0, 0, l3)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		j = l2
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+132))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		j = l2
		goto d
	}
	if l2 == -2147483648 {
		goto z
	}
	j = 0 - l2
	goto d
q:
	K = 0
	m.StepsLeft = b - 1
	L = Fn8968(m, l0, K, l3)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K < aL {
		goto a
	}
	N = L + l2
	if base.B2i32(l2 < 0) == base.B2i32(N < L) {
		O = 0
		m.StepsLeft = b - 1
		Fn8970(m, l0, O, N)
		a = m.M
		b = m.StepsLeft
		aM = *(*int32)(unsafe.Add(a, uint32(l0)))
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+204))
		m.StepsLeft = b - 1
		m.T0[aN].(func(*base.Module, int32, int32, int32))(m, l0, O, l3)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
M:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+124))
	m.StepsLeft = b - 1
	m.T0[aU].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aV {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if Q&20 == 4 {
		goto R
	}
	R = -12
S:
	S = R&Q | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(S)
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aW {
		goto a
	}
	T = S
	goto N
R:
	R = -10
	goto S
O:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aZ {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	a1 = a0 | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a2 {
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+124))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a9 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if X&20 == 4 {
		goto T
	}
	Y = -12
U:
	Z = Y&X | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(Z)
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ba {
		goto a
	}
	v = Z
	goto B
T:
	Y = -10
	goto U
C:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bd {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aa = be | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aa)
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bf {
		goto a
	}
	w = aa
	goto D
E:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+124))
	m.StepsLeft = b - 1
	m.T0[bi].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bj {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ab&20 == 4 {
		goto V
	}
	ac = -12
W:
	ad = ac&ab | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ad)
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bk {
		goto a
	}
	x = ad
	goto F
V:
	ac = -10
	goto W
G:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bn {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ae = bo | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ae)
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bp {
		goto a
	}
	y = ae
	goto H
I:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+124))
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bt {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if af&20 == 4 {
		goto X
	}
	ag = -12
Y:
	ah = ag&af | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ah)
	bu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bu {
		goto a
	}
	ai = ah
	goto J
X:
	ag = -10
	goto Y
K:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+128))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bx {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bz = by | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bA {
		goto a
	}
	goto L
b:
	if f == h {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	m.StepsLeft = b - 1
	bQ = Fn8968(m, l0, 16, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bR = Fn8968(m, l0, 15, l3)
	a = m.M
	b = m.StepsLeft
	ao = bQ + bR
	if g == ao {
		goto a
	}
	z = g - ao
	if 0 <= z {
		goto Z
	}
	ap = 0
	bT = base.I32_rem_u_s(ap-z, int32(86400000))
	i = ap - bT
aa:
	if i != 0 {
		goto ab
	}
ac:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	switch bZ & 7 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
		goto a
	}
k:
	ay = float64(1.838821689216e+17)
	ce = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	r = base.F64_add(l, ce)
	if base.F64_gt(r, ay) != 0 {
		goto ag
	}
	az = float64(-1.84303902528e+17)
	if base.F64_lt(r, az) != 0 {
		goto ah
	}
	if uint64(base.I64_reinterpret_f64(r)&9223372036854775807) < 9218868437227405313 {
		F = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	if e != 0 {
		goto a
	}
	f = 0
	goto b
x:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if al&20 == 4 {
		goto ai
	}
	am = -12
aj:
	an = am&al | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(an)
	bF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bF <= 0 {
		p = an
		goto k
	}
	goto y
ai:
	am = -10
	goto aj
j:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = F
	bG = p&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bG)
	q = 0
	base.MemoryFill(m, l0+4, q, int32(120))
	bH = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bH)
	if e != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bI {
		f = q
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bL {
		f = q
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bN = bM | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bO {
		f = q
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = bP
	goto b
ag:
	if p&16 != 0 {
		F = ay
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	if e != 0 {
		goto a
	}
	f = 0
	goto b
ah:
	if p&16 != 0 {
		F = az
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	if e != 0 {
		goto a
	}
	f = 0
	goto b
Z:
	bS = base.I32_rem_u_s(z, int32(86400000))
	i = bS
	goto aa
ab:
	s = base.F64_add(c, base.F64_convert_i32_s(i))
	bU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bU <= 0 {
		goto ak
	}
e:
	m.StepsLeft = b - 1
	bY = Fn8968(m, l0, 21, l3)
	a = m.M
	b = m.StepsLeft
	if bY == h {
		goto a
	}
	goto ac
al:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
ak:
	aA = float64(1.838821689216e+17)
	if base.F64_gt(s, aA) != 0 {
		goto am
	}
	aB = float64(-1.84303902528e+17)
	if base.F64_lt(s, aB) != 0 {
		goto an
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(s)&9223372036854775807) {
		goto al
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	G = s
	A = bV
l:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = G
	bW = A&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bW)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	bX = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bX)
	goto e
am:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aq&16 != 0 {
		G = aA
		A = aq
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
an:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ar&16 != 0 {
		G = aB
		A = ar
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
af:
	cf = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	if 0 < i {
		goto ao
	}
	aG = c
ap:
	m.StepsLeft = b - 1
	b8 = Fn8981(m, l0, aG, n+8, l3)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b9 {
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ca <= 0 {
		goto aq
	}
f:
	goto a
ad:
	if 0 <= i {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b4 <= 0 {
		goto ar
	}
g:
	goto a
ae:
	if i <= 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b0 <= 0 {
		goto as
	}
h:
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
as:
	aC = float64(1.838821689216e+17)
	if base.F64_gt(c, aC) != 0 {
		goto au
	}
	aD = float64(-1.84303902528e+17)
	if base.F64_lt(c, aD) != 0 {
		goto av
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto at
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	H = c
	B = b1
m:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = H
	b2 = B&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(b2)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b3)
	goto h
au:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if as&16 != 0 {
		H = aC
		B = as
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
av:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if at&16 != 0 {
		H = aD
		B = at
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
aw:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
ar:
	aE = float64(1.838821689216e+17)
	if base.F64_gt(c, aE) != 0 {
		goto ax
	}
	aF = float64(-1.84303902528e+17)
	if base.F64_lt(c, aF) != 0 {
		goto ay
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto aw
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	I = c
	C = b5
n:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = I
	b6 = C&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(b6)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	b7 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b7)
	goto g
ax:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if au&16 != 0 {
		I = aE
		C = au
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
ay:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if av&16 != 0 {
		I = aF
		C = av
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
ao:
	aG = cf
	goto ap
az:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
aq:
	aH = float64(1.838821689216e+17)
	if base.F64_gt(t, aH) != 0 {
		goto aA
	}
	aI = float64(-1.84303902528e+17)
	if base.F64_lt(t, aI) != 0 {
		goto aB
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(t)&9223372036854775807) {
		goto az
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	J = t
	D = cb
o:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = J
	cc = D&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cc)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	cd = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cd)
	goto f
aA:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aw&16 != 0 {
		J = aH
		D = aw
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
aB:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ax&16 != 0 {
		J = aI
		D = ax
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
}
func Fn9045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bl, c, bm, bn, bo, bp, bq, br, bs, bt, k, ah, bu, f, ai int32
	var bv, aj, bw, bx, P, D, o, by, ak, bz, E, bA, bB, bC, al, d int32
	var am, an, ao, ap, aq, bD, bE, bF, bG, bH, ar, as, Q, bI, bJ, at int32
	var bK, bL, u, bM, p, au, h, R, bN, av, F, bO, v, bP, l, w int32
	var S, bQ, bR, aw, T, bS, bT, bU, bV, x, bW, U, bX, bY, bZ, b0 int32
	var ax, b1, e, ay, b2, b3, n, b4, q, b5, b6, az, b7, V, y, W int32
	var aA, b8, b9, ca, X, cb, cc, r, cd, ce, aB, cf, cg, aC, s, aD int32
	var aE, ch, aF, aG, aH, Y, ci, aI, aJ, cj, aK, aL, ck, aM, aN, aO int32
	var g, aP, Z, cl, aQ, G, aR, cm, aa, cn, co, aS, ab, aT, H, ac int32
	var aU, aV, aW, ad, I, aX, cp, aY, aZ, J, a0, a1, a2, a3, cq, a4 int32
	var a5, K, cr, a6, a7, cs, a8, L, ae, a9, ba, bb, bc, ct, cu, cv int32
	var af, cw, cx, cy, cz, bd, cA, be, cB, bf, bg, cC, cD, cE, cF, cG int32
	var cH, i, j, ag, z, N, O, cI, cJ, A, B, cK, cL, bh, cM, bi int32
	var cN, bj, cO, cP, cQ, t int32
	var bk int64
	_, _, _, _, _, _ = bF, b1, b6, ce, ct, cu
	C = 0
	bl = m.G0
	c = bl - 96
	m.G0 = c
	bm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if C < bm {
		t = C
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+48))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bt == 0 {
		goto s
	}
t:
	bB = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	al = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	d = 0
	am = C
	an = C
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if ao&1 != 0 {
		goto v
	}
	ap = ao & 30
w:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ap)
	aq = c + 20
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	m.StepsLeft = b - 1
	bF = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l1, aq)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.StepsLeft = b - 1
	ar = Fn8593(m, bH, aq)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		e = ar
		ay = an
		goto l
	}
	if 0 < al {
		goto x
	}
y:
	if d != 0 {
		l = d
		goto f
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto z
	}
	v = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v < bP {
		A = v
		B = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	A = v
	B = v
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25837860
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cK&4 == 0 {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bh = cL - 4
	cM = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = cM - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if bi != 0 {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bj = cN - 4
	if bj == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
g:
	if B == 0 {
		t = A
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+68))
	m.StepsLeft = b - 1
	cQ = m.T0[cP].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	t = cQ
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return t
r:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+68))
	m.StepsLeft = b - 1
	bs = m.T0[br].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	t = bs
	goto b
h:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	t = 0
	goto b
d:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	m.StepsLeft = b - 1
	m.T0[cJ].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	A = N
	B = O
	goto c
a:
	ag = 0
	if i == ag {
		A = j
		B = ag
		goto c
	}
	z = i
	N = j
	O = ag
	goto d
m:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	m.StepsLeft = b - 1
	m.T0[cH].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	i = d
	j = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = k
	goto h
s:
	m.StepsLeft = b - 1
	k = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto B
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = ak
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	t = ak
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = k
	bA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bA {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 5020
	goto t
D:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	E = bz
	goto n
B:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	bu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ah < bu {
		goto A
	}
	f = k + 4
	ai = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ai < bv {
		goto i
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+49)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4770
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4776
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1056964608
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aj < bw {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 127
	bx = 4
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(bx)
	m.StepsLeft = b - 1
	P = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P == 0 {
		goto E
	}
	D = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = P + D
	bk = 2147483649
	*(*int64)(unsafe.Add(a, uint32(o))) = bk
	*(*int64)(unsafe.Add(a, uint32(o+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(o+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(o+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+24))) = bk
	if uint32(D) <= 1487 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 63
i:
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < by {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 4771
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	E = f
	goto n
E:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(o+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+36))) = 2147483649
	D = D + 48
	goto F
C:
	if E == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn8591(m, E)
	a = m.M
	b = m.StepsLeft
	goto h
l:
	if ay == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b3 = m.G0
	n = b3 - 32
	m.G0 = n
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	m.StepsLeft = b - 1
	q = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	m.StepsLeft = b - 1
	Fn8594(m, n+28, b4, n+16, n+12, 3, l3)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + 32
	az = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if az < b7 {
		i = d
		j = az
		goto a
	}
	if d == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V <= 0 {
		goto j
	}
	y = V
	W = V<<2 - 4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 0
	if y <= aA {
		X = aA
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b8 < y {
		X = 0
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+W)))
	X = ca
o:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	m.StepsLeft = b - 1
	r = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	m.StepsLeft = b - 1
	Fn8594(m, c+92, cc, c+16, c+12, 3, l3)
	a = m.M
	b = m.StepsLeft
	aB = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aB < cf {
		goto M
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg + aC
	s = y - aC
	if s < 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aD <= s {
		goto e
	}
	aE = s << 2
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+ch)))
	aG = aD - 1
	if uint32(s) < uint32(aG) {
		goto N
	}
	aN = aG
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	if aF == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aO == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, aF)
	a = m.M
	b = m.StepsLeft
e:
	if 1 < uint32(y) {
		y = s
		W = W - 4
		goto J
	}
j:
	if l2 == 0 {
		goto p
	}
	g = e + 4
	aP = 47
	Z = 0
	cl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	if aQ < Z {
		goto P
	}
	G = aQ >> 5
Q:
	aR = 0
	cm = m.G0
	aa = cm - 16
	m.G0 = aa
	cn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	co = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	*(*uint16)(unsafe.Add(a, uint32(aa)+14)) = uint16(aP)
	if aS&2 != 0 {
		goto R
	}
	ab = cn
S:
	aT = base.I32_extend16_s(aS)
	if aT < 0 {
		goto T
	}
	H = aT >> 5
U:
	if Z < H {
		goto V
	}
	ac = H
W:
	aU = H - ac
	if G < aU {
		goto X
	}
	aV = aU
Y:
	aW = 0
	if aW <= G {
		goto Z
	}
	ad = aW
aa:
	if ad <= 0 {
		J = aR
		goto q
	}
	I = ab + ac<<1
	aX = ad << 1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if aP == cp {
		goto ac
	}
	aY = 2
	aZ = aX - aY
	if aZ != 0 {
		I = I + aY
		aX = aZ
		goto ab
	}
	J = aR
q:
	m.G0 = aa + 16
	if J != 0 {
		goto ad
	}
	a0 = -1
ae:
	if a0 == 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cu = Fn8750(m, l2, g, 0)
	a = m.M
	b = m.StepsLeft
ag:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cv&1 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	af = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if af != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if cy&4 == 0 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bd = cz - 4
	cA = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = cA - 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if be != 0 {
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = cB - 4
	if bf == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
k:
	bg = 0
	if e != 25542640 {
		goto aj
	}
	i = d
	j = bg
	goto a
ak:
	b0 = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(b0)
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25837860
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	m.StepsLeft = b - 1
	b1 = Fn8750(m, p+4, c+20, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = u
	e = p
	ay = ax
	goto l
v:
	ap = 2
	goto w
x:
	as = am
	Q = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	at = *(*int32)(unsafe.Add(a, uint32(bJ+Q)))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	m.StepsLeft = b - 1
	u = m.T0[bL].(func(*base.Module, int32, int32, int32, int32) int32)(m, at, l1, l0, l3)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bM <= 0 {
		goto am
	}
	if u != 0 {
		goto m
	}
	i = d
	j = 0
	goto a
an:
	au = as + 1
	if al != au {
		as = au
		Q = Q + 4
		goto al
	}
	goto y
am:
	if u == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	p = Fn1061(m, 72)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto m
f:
	m.StepsLeft = b - 1
	w = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto ao
	}
	bR = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(w))) = 25837860
	aw = 0
	m.StepsLeft = b - 1
	T = Fn8750(m, w, c+20, aw)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bS <= aw {
		goto ap
	}
aq:
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	m.StepsLeft = b - 1
	m.T0[bV].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	i = l
	j = 0
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 5
	l = h
	goto f
z:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 4771
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 25857440
	bN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bN <= R {
		goto as
	}
at:
	m.StepsLeft = b - 1
	Fn8930(m, h)
	a = m.M
	b = m.StepsLeft
	F = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bO <= F {
		l = F
		goto f
	}
	A = F
	B = F
	goto c
as:
	m.StepsLeft = b - 1
	av = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = av
	if av != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto at
ao:
	S = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if S < bQ {
		i = l
		j = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	i = l
	j = S
	goto a
au:
	m.StepsLeft = b - 1
	Fn8933(m, l, T, l3)
	a = m.M
	b = m.StepsLeft
	x = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = base.B2i32(bW <= x)
	if U == x {
		goto av
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+28))
	m.StepsLeft = b - 1
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if bZ != 0 {
		d = l
		am = x
		an = 1
		goto u
	}
	z = l
	N = x
	O = U
	goto d
ap:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bT&1 == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto aq
av:
	z = l
	N = x
	O = U
	goto d
H:
	b5 = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	m.StepsLeft = b - 1
	b6 = Fn8750(m, q, e+4, 0)
	a = m.M
	b = m.StepsLeft
	goto I
K:
	cd = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(r))) = 25837860
	m.StepsLeft = b - 1
	ce = Fn8750(m, r, X, 0)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	z = d
	N = aB
	O = 0
	goto d
N:
	aH = s
	Y = aE
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = ci + Y
	aJ = 4
	cj = *(*int32)(unsafe.Add(a, uint32(aI+aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = cj
	aK = 1
	aL = aH + aK
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = ck - aK
	if aL < aM {
		aH = aL
		Y = Y + aJ
		goto aw
	}
	aN = aM
	goto O
aj:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	i = d
	j = bg
	goto a
p:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+56))
	m.StepsLeft = b - 1
	cF = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, l0, cC)
	a = m.M
	b = m.StepsLeft
	i = d
	j = cF
	goto a
P:
	G = cl
	goto Q
R:
	ab = e + 10
	goto S
T:
	H = co
	goto U
V:
	ac = Z
	goto W
X:
	aV = G
	goto Y
Z:
	ad = aV
	goto aa
ac:
	J = I
	goto q
ad:
	a0 = (J - ab) >> 1
	goto ae
af:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if a1&1 != 0 {
		goto ax
	}
	a2 = a1 & 30
ay:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(a2)
	a3 = 1
	cq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	if a4 < 0 {
		goto az
	}
	a5 = a4 >> 5
aA:
	K = a5 - 1
	if K != 0 {
		goto aB
	}
aC:
	goto ag
ax:
	a2 = 2
	goto ay
az:
	a5 = cq
	goto aA
aB:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if a6&2 != 0 {
		goto aD
	}
	a7 = cr
aE:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = base.I32_extend16_s(a6)
	if a8 < 0 {
		goto aF
	}
	L = a8 >> 5
aG:
	if a3 < L {
		goto aH
	}
	ae = L
aI:
	a9 = L - ae
	if K < a9 {
		goto aJ
	}
	ba = a9
aK:
	bb = 0
	if bb <= K {
		goto aL
	}
	bc = bb
aM:
	m.StepsLeft = b - 1
	ct = Fn8749(m, l2, a7, ae, bc)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	a7 = e + 10
	goto aE
aF:
	L = cs
	goto aG
aH:
	ae = a3
	goto aI
aJ:
	ba = K
	goto aK
aL:
	bc = ba
	goto aM
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	m.StepsLeft = b - 1
	m.T0[cx].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	goto ai
}
func Fn9067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, bi, s, bj, c, ag, bk, bl, f, ah, bm, R, z, q, ai, aj int32
	var ak, al, am, an, ao, ap, S, aq, A, bn, ar, as, d, at, au, bo int32
	var T, B, r, x, j, g, av, U, bp, t, bq, br, k, C, y, aw int32
	var bs, D, ax, bt, bu, ay, bv, az, aA, V, E, bw, aB, aC, aD, aE int32
	var aF, F, G, aG, H, bx, aH, I, by, aI, W, aJ, bz, bA, aK, aL int32
	var aM, bB, bC, bD, aN, aO, bE, h, l, aP, bF, X, e, aQ, bG, i int32
	var bH, Y, aR, aS, aT, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, aU, J, bV, aV, Z, aW, K, aX, bW, bX, aY, aZ, L, bY int32
	var a0, aa, a1, N, a2, a3, bZ, b0, a4, o, b1, a5, a6, O, b2, b3 int32
	var ab, a7, P, b4, b5, b6, b7, u, b8, b9, a8, ca, cb, a9, cc, ba int32
	var cd, bb, ce, cf, Q, bc, ac, cg, ad, bd, ch, n, ci, v, cj, ck int32
	var ae, w, cl, be, p, bf int32
	var bg, bh, cm, cn, co int64
	_, _, _, _, _ = bP, bT, b6, b9, ck
	af = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bi <= af {
		goto p
	}
	bf = 0
q:
	m.StepsLeft = b
	return bf
p:
	s = l0 + 72
	bj = m.G0
	c = bj - 144
	m.G0 = c
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ag
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if bk == ag {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, _consts[127]))
	if ap <= 0 {
		S = 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ap
	S = 0
j:
	aq = 0
	A = *(*int32)(unsafe.Add(a, _consts[128]))
	if A == aq {
		p = aq
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	ar = Fn8593(m, bn, s)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		p = ar
		goto a
	}
	as = 0
	m.StepsLeft = b - 1
	d = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if d == as {
		p = as
		goto a
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if S == at {
		goto s
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4770
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4776
	bo = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(bo)
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 127
	m.StepsLeft = b - 1
	T = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = T
	if T == au {
		goto t
	}
	B = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = B + T
	bh = 2147483649
	*(*int64)(unsafe.Add(a, uint32(r))) = bh
	*(*int64)(unsafe.Add(a, uint32(r+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(r+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(r+24))) = bh
	if uint32(B) <= 1487 {
		goto v
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 63
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4771
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 4
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 81
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(x)
	j = c + 72
	g = c + 128
	av = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	U = base.I32_extend16_s(av)
	if av&17 != 0 {
		t = x
		goto k
	}
	if U&2 != 0 {
		t = l0 + 78
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = bp
k:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < bq {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if U < 0 {
		goto w
	}
	k = U >> 5
x:
	C = t
	y = k
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y < 0 {
		goto z
	}
	if y == 0 {
		goto l
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	D = bs
	ax = y - 1
A:
	if uint32(D&65535) <= 127 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = 26
D:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if bD != 0 {
		goto E
	}
	aN = 0
F:
	aO = 0
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if bE <= aO {
		goto G
	}
	a4 = aO
H:
	o = a4
I:
	if o == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if 0 < b1 {
		Q = x
		goto d
	}
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a5 == 0 {
		goto K
	}
	a6 = 0
	m.StepsLeft = b - 1
	O = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, o, a6, c+128)
	a = m.M
	b = m.StepsLeft
	if O == a6 {
		goto m
	}
	b2 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if b3 == 0 {
		goto e
	}
	ab = O + 2
	a7 = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = a7 + 1
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if b4 != 0 {
		ab = ab + 2
		a7 = P
		goto L
	}
	if P == 0 {
		goto e
	}
	if P < 0 {
		goto M
	}
	m.StepsLeft = b - 1
	b6 = Fn8749(m, c+8, O, 0, P)
	a = m.M
	b = m.StepsLeft
e:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	u = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = d
	a8 = 4
	m.StepsLeft = b - 1
	Fn8594(m, c+140, b7, c+a8, c, 3, c+128)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ca&a8 == 0 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = cb - 4
	cc = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = cc - 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	if ba != 0 {
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bb = cd - 4
	if bb == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bb)
	a = m.M
	b = m.StepsLeft
f:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ce <= 0 {
		goto J
	}
	Q = 0
d:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	ac = 0
	if Q == ac {
		ae = ac
		goto g
	}
	w = ac
h:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if cl == 0 {
		p = w
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if be == 25542640 {
		p = w
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	p = w
a:
	m.G0 = c + 144
	bf = p
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[129])) = 5045
	bl = 1
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(bl)
	m.StepsLeft = b - 1
	f = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto R
	}
	aj = 7
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aj
	ak = aj
S:
	al = 0
	*(*int32)(unsafe.Add(a, _consts[128])) = al
	an = ak
	ao = al
T:
	*(*int32)(unsafe.Add(a, _consts[127])) = an
	S = ao
	goto j
U:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = am
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = 63
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 4771
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 4
	*(*int32)(unsafe.Add(a, _consts[128])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 5046
	an = am
	ao = 1
	goto T
R:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4770
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4776
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	bm = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+52)) = uint16(bm)
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 127
	m.StepsLeft = b - 1
	R = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	if R == 0 {
		ai = 7
		*(*int32)(unsafe.Add(a, uint32(c)+128)) = ai
		m.StepsLeft = b - 1
		Fn1062(m, f)
		a = m.M
		b = m.StepsLeft
		ak = ai
		goto S
	}
	z = af
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = z + R
	bg = 2147483649
	*(*int64)(unsafe.Add(a, uint32(q))) = bg
	*(*int64)(unsafe.Add(a, uint32(q+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(q+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(q+24))) = bg
	if 1487 < uint32(z) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(q+36))) = 2147483649
	z = z + 48
	goto V
s:
	p = d
	goto a
t:
	p = d
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(r+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(r+36))) = 2147483649
	B = B + 48
	goto u
g:
	m.StepsLeft = b - 1
	Fn8586(m, o)
	a = m.M
	b = m.StepsLeft
	w = ae
	goto h
W:
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	ad = Fn8593(m, cg, s)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto X
	}
	ch = m.G0
	n = ch - 32
	m.G0 = n
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	v = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d
	m.StepsLeft = b - 1
	Fn8594(m, n+28, ci, n+16, n+12, 3, c+128)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + 32
	if o == 0 {
		w = d
		goto h
	}
	ae = d
	goto g
m:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if cf <= 0 {
		goto W
	}
	Q = base.B2i32(o == 0)
	goto d
c:
	goto D
w:
	k = br
	goto x
l:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+52))
	ay = 0
	m.StepsLeft = b - 1
	bv = Fn8438(m, j, k+bu+1, ay, g)
	a = m.M
	b = m.StepsLeft
	if bv == ay {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+52))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < k {
		goto aa
	}
	aK = aA
	aL = az
ab:
	aM = aL + k
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = aM
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+aK))) = uint8(bB)
	goto c
z:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aw != 0 {
		D = aw
		ax = y
		goto A
	}
	goto l
B:
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>3)&8188)+uint32(_consts[130])))
	if int32(uint32(bt)>>(uint(D)%32))&1 != 0 {
		C = C + 2
		y = ax
		goto y
	}
	goto C
aa:
	V = az + aA
	if k&1 != 0 {
		goto ac
	}
	aD = V
	aE = t
	aF = k
ad:
	if k != 1 {
		goto ae
	}
af:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+52))
	aK = bz
	aL = bA
	goto ab
ac:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if uint32(E) <= 127 {
		goto ag
	}
ah:
	aB = 0
ai:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aB)
	aC = 1
	aD = V + aC
	aE = t + 2
	aF = k - aC
	goto ad
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8188)+uint32(_consts[130])))
	if int32(uint32(bw)>>(uint(E)%32))&1 != 0 {
		aB = E
		goto ai
	}
	goto ah
ae:
	F = aD
	G = aE
	aG = aF + 2
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if uint32(H) <= 127 {
		goto ak
	}
al:
	aH = 0
am:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aH)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G+2))))
	if uint32(I) <= 127 {
		goto an
	}
ao:
	aI = 0
ap:
	*(*uint8)(unsafe.Add(a, uint32(F+1))) = uint8(aI)
	W = 2
	aJ = aG - W
	if W < aJ {
		F = F + W
		G = G + 4
		aG = aJ
		goto aj
	}
	goto af
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>3)&8188)+uint32(_consts[130])))
	if int32(uint32(bx)>>(uint(H)%32))&1 != 0 {
		aH = H
		goto am
	}
	goto al
an:
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>3)&8188)+uint32(_consts[130])))
	if int32(uint32(by)>>(uint(I)%32))&1 != 0 {
		aI = I
		goto ap
	}
	goto ao
E:
	aN = bC
	goto F
G:
	m.StepsLeft = b - 1
	h = Fn1061(m, 224)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto aq
	}
	aP = 0
ar:
	if aP == 0 {
		goto as
	}
	bF = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bF
	cm = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(l))) = co
	X = 0
	base.MemoryFill(m, h, X, int32(224))
	m.StepsLeft = b - 1
	e = Fn8848(m, X, aN, 8399986, 2, g)
	a = m.M
	b = m.StepsLeft
	aQ = 8446390
	bG = m.G0
	i = bG - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aQ
	if g == X {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < bH {
		goto b
	}
	if e == 0 {
		goto at
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(Y&-268435456 != 536870912)&base.B2i32(Y&-536870912 != 1073741824) == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 17
b:
	m.G0 = i + 16
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if bU <= 0 {
		goto av
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aU != 0 {
		goto aw
	}
ax:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aW = 0
	if base.B2i32(Z == aW)|base.B2i32(Z == 25542640) == aW {
		goto ay
	}
az:
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = 0
	if base.B2i32(K == 25542640)|base.B2i32(K == aX)|base.B2i32(K == h+20) == aX {
		goto aA
	}
aB:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if bW != 19700503 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if bX != 19641227 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
n:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	aY = 0
aC:
	if e == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aZ != 0 {
		goto aD
	}
aE:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = 0
	if base.B2i32(aa == a1)|base.B2i32(aa == 25542640) == a1 {
		goto aF
	}
aG:
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = 0
	if base.B2i32(N == 25542640)|base.B2i32(N == a2)|base.B2i32(N == e+20) == a2 {
		goto aH
	}
aI:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a3
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if base.B2i32(e == 25542640)|base.B2i32(bZ != 19700503) != 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if b0 != 19641227 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
i:
	a4 = aY
	goto H
aq:
	aP = h
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	o = 0
	goto I
at:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto b
au:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = i + 8
	m.StepsLeft = b - 1
	aT = Fn8891(m, aR+20, Y, i+4, aS)
	a = m.M
	b = m.StepsLeft
	if aT == -1 {
		goto aJ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bS = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bT = Fn8846(m, aR, aT, bQ, -1, bR, bS, 0, h, g)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	goto b
aJ:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aQ
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if bI == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bJ = Fn8856(m, e, aS, i+12, g)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < bK {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	bP = Fn8846(m, bJ, bL, bM, -1, bN, bO, 0, h, g)
	a = m.M
	b = m.StepsLeft
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	aY = l
	goto aC
aw:
	J = aU
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(J)+64))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = bV - 1
	aV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aV != 0 {
		J = aV
		goto aK
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto aB
aD:
	L = aZ
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(L)+64))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = bY - 1
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if a0 != 0 {
		L = a0
		goto aL
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto aI
K:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 16
	Q = 0
	goto d
M:
	b5 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(b5)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	goto e
N:
	b8 = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(u))) = 25837860
	m.StepsLeft = b - 1
	b9 = Fn8750(m, u, c+8, 0)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	m.StepsLeft = b - 1
	Fn8591(m, bc)
	a = m.M
	b = m.StepsLeft
	goto Q
X:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd != 0 {
		goto aM
	}
aN:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		w = ad
		goto h
	}
	ae = ad
	goto g
aM:
	m.StepsLeft = b - 1
	Fn8591(m, bd)
	a = m.M
	b = m.StepsLeft
	goto aN
Y:
	cj = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(v))) = 25837860
	m.StepsLeft = b - 1
	ck = Fn8750(m, v, s, 0)
	a = m.M
	b = m.StepsLeft
	goto Z
}
func Fn9372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, y, k, f, ac, a7, ad, z, ae, p, af, A, q, ag, B float64
	var ah float64
	var ai, aj, a8, a9, ak, al, am, an, ao, ap, C, aq, ar, ba, bb, as int32
	var at, bc, bd, au, D, av, be, i, l, r, aw, bf, bg, bh, bi, bj int32
	var bk, bl, ax, s, bm, ay, t, E, g, e, h, j, n, az, bn, bo int32
	var aA, bp, aB, aC, aD, u, bq, F, G, br, bs, aE, bt, bu, aF, aG int32
	var bv, H, o, bw, bx, aH, by, aI, aJ, aK, aL, bz, aM, bA, bB, aN int32
	var bC, bD, bE, aO, bF, bG, c, d, v, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, w, bR, x, bS, bT, I, bU, J, bV, bW, bX, aP, K int32
	var L, N, aQ, O, P, Q, aR, bY, bZ, aS, b0, aT, aU, aV, b1, R int32
	var S, b2, b3, b4, T, U, aW, V, W, aX, X, aY, b5, aZ, a0, a1 int32
	var a2, Y, a3, a4, a5, b6, Z, a6, b7, b8 int32
	aa = float64(0)
	if l2 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ai {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aj&1 == 0 {
		goto j
	}
	aq = ai
	ar = aj
k:
	if ar&2 == 0 {
		goto l
	}
	av = aq
m:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i = av
	l = be
d:
	r = 1
	aw = 0
	if l1&-2 != 4 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if bf != l {
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+140))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+232))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, l0, bi, l3)
	a = m.M
	b = m.StepsLeft
	ax = 0
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ax < s {
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*float64)(unsafe.Add(a, uint32(l0)+232))
	if base.F64_ge(ab, y) != 0 {
		goto p
	}
	ay = 0
q:
	t = bm + ay
	k = base.F64_add(ab, base.F64_mul(base.F64_convert_i32_s(t-1), float64(-8.64e+07)))
	if base.F64_lt(k, y) == 0 {
		g = s
		e = ax
		h = t
		j = r
		f = k
		goto e
	}
	E = bl - 10
	if base.F64_ge(base.F64_add(base.F64_mul(base.F64_convert_i32_s(E), float64(8.64e+07)), k), y) == 0 {
		g = s
		e = E
		h = t
		j = r
		f = k
		goto e
	}
	g = s
	e = E
	h = t
	j = 0
	f = k
e:
	switch l1 - 3 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	m.StepsLeft = b - 1
	Fn8978(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b
	return
g:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = ah
	b7 = a6&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(b7)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	b8 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b8)
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b
	return
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+124))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ak < al {
		i = al
		l = ak
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if am&20 == 4 {
		goto v
	}
	an = -12
w:
	ao = an&am | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ao)
	ap = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ap < C {
		i = C
		l = ap
		goto d
	}
	aq = C
	ar = ao
	goto k
v:
	an = -10
	goto w
l:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+128))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	if as < at {
		i = at
		l = as
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bd = bc | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bd)
	au = 0
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if au < D {
		i = D
		l = au
		goto d
	}
	av = D
	goto m
n:
	g = i
	e = 0
	h = aw
	j = r
	f = aa
	goto e
o:
	g = i
	e = 0
	h = aw
	j = r
	f = aa
	goto e
p:
	ay = -10
	goto q
s:
	if j != 0 {
		goto x
	}
	S = 7
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	T = b3 - int32(uint32(b4)>>3)&15
	if T < 0 {
		goto y
	}
	U = T
z:
	aW = 7
	V = base.I32_rem_s(U-h+1, aW)
	if V < 0 {
		goto A
	}
	W = V
B:
	if uint32(S-W) < uint32(b2) {
		goto C
	}
	aX = 1
D:
	X = aX - W
	aY = 7
	b5 = base.I32_rem_s(e-h+U, aY)
	aZ = e - (b5 + X) + aY
	a0 = base.I32_rem_s(h+l2*S-X, aZ)
	if 0 < g {
		goto b
	}
	a1 = 1
	a2 = X + a0 + a0>>31&aZ
	if a2 <= a1 {
		goto E
	}
	Y = a2
F:
	if Y < e {
		goto G
	}
	a3 = e
H:
	q = base.F64_add(f, base.F64_mul(base.F64_convert_i32_s(a3-1), float64(8.64e+07)))
	if base.F64_gt(q, float64(1.838821689216e+17)) != 0 {
		goto I
	}
	ag = float64(-1.84303902528e+17)
	if base.F64_lt(q, ag) != 0 {
		goto J
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		goto u
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	Z = b6
	B = q
h:
	a6 = Z
	ah = B
	goto g
t:
	if j != 0 {
		goto K
	}
	ac = float64(8.64e+07)
	a7 = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	ad = base.F64_mul(base.F64_convert_i32_s(e), ac)
	m.StepsLeft = b - 1
	z = Fn578(m, base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), ac), base.F64_sub(a7, f)), ad)
	a = m.M
	b = m.StepsLeft
	if 0 < g {
		goto b
	}
	if base.F64_lt(z, float64(0)) != 0 {
		goto L
	}
	ae = z
M:
	p = base.F64_add(f, ae)
	if base.F64_gt(p, float64(1.838821689216e+17)) != 0 {
		goto N
	}
	af = float64(-1.84303902528e+17)
	if base.F64_lt(p, af) != 0 {
		goto O
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(p)&9223372036854775807) {
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	R = b1
	A = p
i:
	a6 = R
	ah = A
	goto g
r:
	n = 0
	if n < g {
		c = n
		d = n
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if az&1 == 0 {
		goto P
	}
	F = n
	G = az
Q:
	if G&2 == 0 {
		goto R
	}
	H = G
S:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H&1 == 0 {
		goto T
	}
	aM = H
U:
	if aM&2 == 0 {
		goto V
	}
W:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = o
	d = bG
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+140))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bK {
		goto b
	}
	if bJ == 0 {
		goto X
	}
	if c != 1 {
		w = v
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+168))
	m.StepsLeft = b - 1
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, l0, d-1, l3)
	a = m.M
	b = m.StepsLeft
	w = v - bQ
f:
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bR {
		goto b
	}
	x = c + l2
	if base.B2i32(l2 < 0) != base.B2i32(x < c) {
		goto c
	}
	if uint32(x-53) <= 4294967243 {
		goto Y
	}
	aT = x
Z:
	m.StepsLeft = b - 1
	Fn8970(m, l0, 3, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8970(m, l0, 17, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
P:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+124))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aA = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA < bp {
		c = n
		d = aA
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aB&20 == 4 {
		goto aa
	}
	aC = -12
ab:
	aD = aC&aB | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aD)
	u = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u < bq {
		c = u
		d = u
		goto a
	}
	F = u
	G = aD
	goto Q
aa:
	aC = -10
	goto ab
R:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+128))
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aE = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aE < bt {
		c = F
		d = aE
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aF = bu | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aF)
	aG = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aG < bv {
		c = F
		d = aG
		goto a
	}
	H = aF
	goto S
T:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+124))
	m.StepsLeft = b - 1
	m.T0[bx].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aH = 0
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aH < by {
		c = o
		d = aH
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aI&20 == 4 {
		goto ac
	}
	aJ = -12
ad:
	aK = aJ&aI | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aK)
	aL = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aL < bz {
		c = o
		d = aL
		goto a
	}
	aM = aK
	goto U
ac:
	aJ = -10
	goto ad
V:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aN = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aN < bC {
		c = o
		d = aN
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bE = bD | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bE)
	aO = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aO < bF {
		c = o
		d = aO
		goto a
	}
	goto W
X:
	if c < 52 {
		w = v
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+168))
	m.StepsLeft = b - 1
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, l3)
	a = m.M
	b = m.StepsLeft
	w = bN + v
	goto f
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+168))
	m.StepsLeft = b - 1
	I = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, l3)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bU {
		goto b
	}
	J = 7
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	aP = int32(uint32(bX)>>3) & 15
	K = base.I32_rem_s(I+bW-(w+aP), J)
	if K < 0 {
		goto ae
	}
	L = K
af:
	if uint32(6-L) < uint32(bV) {
		goto ag
	}
	N = I - J
ah:
	aQ = 7
	O = base.I32_rem_s(L-(N+aP)+2, aQ)
	if O < 0 {
		goto ai
	}
	P = O
aj:
	Q = 1
	aR = 7
	bY = base.I32_div_s(N+P-Q, aR)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	aS = bY + base.B2i32(bZ <= aR-P)
	b0 = base.I32_rem_s(x+aS-Q, aS)
	aT = b0 + Q
	goto Z
ae:
	L = K + J
	goto af
ag:
	N = I
	goto ah
ai:
	P = O + aQ
	goto aj
K:
	m.StepsLeft = b - 1
	Fn8978(m, l0, 5, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
L:
	ae = base.F64_add(ad, z)
	goto M
N:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aU&16 != 0 {
		R = aU
		A = float64(1.838821689216e+17)
		goto i
	}
	goto c
O:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aV&16 != 0 {
		R = aV
		A = af
		goto i
	}
	goto c
x:
	m.StepsLeft = b - 1
	Fn8978(m, l0, 4, l2, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
y:
	U = T + S
	goto z
A:
	W = V + aW
	goto B
C:
	aX = 8
	goto D
E:
	Y = a1
	goto F
G:
	a3 = Y
	goto H
I:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a4&16 != 0 {
		Z = a4
		B = float64(1.838821689216e+17)
		goto h
	}
	goto c
J:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a5&16 != 0 {
		Z = a5
		B = ag
		goto h
	}
	goto c
	goto c
}
func Fn10819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, b7, c, b8, aG, o, b9, q, T, B, ca, cb, cc, cd, aH, e int32
	var ce, cf, cg, ch, aI, ci, cj, aJ, aK, aL, aM, ck, U, cl, cm, f int32
	var aN, cn, co, aO, cp, aP, cq, aQ, cr, V, h, aR, cs, C, ct, cu int32
	var D, aS, cv, cw, j, W, cx, aT, aU, X, cy, aV, cz, cA, aW, cB int32
	var cC, Y, aX, cD, aY, r, Z, cE, aZ, a0, aa, cF, a1, cG, cH, a2 int32
	var cI, cJ, ab, a3, cK, a4, E, cL, a5, F, cM, a6, a7, G, cN, cO int32
	var cP, cQ, cR, cS, a8, cT, cU, k, ac, cV, H, ad, ae, cW, a9, s int32
	var ba, af, ag, cX, cY, ah, I, bb, bc, bd, be, cZ, c0, c1, l, ai int32
	var c2, J, aj, ak, c3, bf, t, bg, al, am, c4, c5, an, K, bh, bi int32
	var bj, bk, c6, L, c7, bl, N, c8, bm, ao, g, d, bn, c9, i, da int32
	var ap, bo, bp, bq, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var u, dn, aq, do, br, O, bs, bt, dp, ar, P, as, bu, bv, bw, v int32
	var at, bx, dq, x, dr, au, av, ds, by, bz, aw, ax, bA, bB, bC, bD int32
	var bE, bF, y, bG, dt, du, n, dv, bH, bI, dw, ay, p, bJ, bK, bL int32
	var bM, w, Q, az, bN, dx, z, dy, aA, aB, dz, bO, bP, bQ, aC, aD int32
	var bR, bS, bT, bU, bV, A, bW, dA, dB, dC, dD, bX, dE, bY, dF, bZ int32
	var b0, R, dG, b1, aE, b2, S, b3, b4, dH, dI int32
	var b5, b6 int64
	_, _, _, _ = cb, ck, di, dm
	aF = 0
	b7 = m.G0
	c = b7 - 112
	m.G0 = c
	if l2 != 0 {
		goto C
	}
D:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
	o = c + 32
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b9 <= aG {
		goto E
	}
	e = 0
F:
	if e == 0 {
		goto q
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ce != 48 {
		goto g
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if cf != 48 {
		goto g
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if cg != 49 {
		goto g
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if ch == 0 {
		goto q
	}
g:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aI&1 != 0 {
		goto G
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = base.I32_extend16_s(aI)
	if aJ < 0 {
		goto H
	}
	aK = aJ >> 5
I:
	aL = aK
J:
	aM = 0
	m.StepsLeft = b - 1
	ck = Fn8759(m, l1, 0, aL, e, aM, -1)
	a = m.M
	b = m.StepsLeft
	if l2 == aM {
		goto c
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+102)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = U
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if cl != 0 {
		goto K
	}
	cm = 1
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(cm)
	m.StepsLeft = b - 1
	f = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto L
	}
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(f))) = 25857440
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 4745
	m.StepsLeft = b - 1
	aN = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	if aN != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 7
	V = aF
r:
	*(*int32)(unsafe.Add(a, _consts[136])) = f
	m.StepsLeft = b - 1
	h = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto s
	}
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(h))) = 25857440
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 4745
	if V == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aR = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aR
	if aR == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8
	*(*int32)(unsafe.Add(a, _consts[138])) = 1363
	*(*int32)(unsafe.Add(a, _consts[139])) = 6563
	*(*int32)(unsafe.Add(a, _consts[140])) = 0
	j = f
u:
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cx != 0 {
		goto N
	}
	if W <= 0 {
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Y = cC
	aX = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if e == cD {
		goto a
	}
	aY = aX - 1
	if aY != 0 {
		Y = Y + 4
		aX = aY
		goto O
	}
h:
	r = *(*int32)(unsafe.Add(a, _consts[137]))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if cE != 0 {
		goto P
	}
	if Z <= 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ab = cJ
	a3 = Z
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if e == cK {
		goto v
	}
	a4 = a3 - 1
	if a4 != 0 {
		ab = ab + 4
		a3 = a4
		goto Q
	}
i:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(E) <= 127 {
		goto R
	}
S:
	a5 = 0
T:
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(a5)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(F) <= 127 {
		goto U
	}
V:
	a6 = 0
W:
	*(*uint8)(unsafe.Add(a, uint32(c)+101)) = uint8(a6)
	a7 = c + 96
	m.StepsLeft = b - 1
	G = Fn10594(m, 2, c+100, a7)
	a = m.M
	b = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, G, a7)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	m.StepsLeft = b - 1
	m.T0[cS].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a8
	if base.B2i32(cP != 1)|base.B2i32(a8 < cQ) != 0 {
		goto X
	}
	cT = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	cU = Fn8937(m, cT, e)
	a = m.M
	b = m.StepsLeft
	if 0 <= cU {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[136]))
	ac = c + 32
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cV <= 0 {
		goto Y
	}
a:
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(cZ)
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
C:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(b8)
	goto D
K:
	cv = *(*int32)(unsafe.Add(a, _consts[140]))
	if 0 < cv {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, _consts[136]))
	j = cw
	goto u
L:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 7
	V = aF
	goto r
M:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8
	V = 1
	goto r
q:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cn&4 == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = co - 4
	cp = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cp - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto j
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aQ = cq - 4
	if aQ == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
j:
	cr = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(cr)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto c
E:
	q = 0
	m.StepsLeft = b - 1
	T = Fn8848(m, q, q, 8575778, 2, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B = Fn8855(m, T, 8445920, q, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ca = Fn10597(m, B, l0, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cb = Fn8855(m, T, 8441290, B, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cc = Fn8847(m, B, ca, q, o)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn8838(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8838(m, T)
	a = m.M
	b = m.StepsLeft
	if cd <= q {
		goto Z
	}
	aH = q
aa:
	e = aH
	goto F
Z:
	aH = cc
	goto aa
G:
	ci = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(ci)
	aL = 0
	goto J
H:
	aK = cj
	goto I
t:
	*(*int32)(unsafe.Add(a, _consts[137])) = h
	if f != 0 {
		goto ab
	}
	C = h
ac:
	if C != 0 {
		goto ad
	}
ae:
	D = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = 1363
	*(*int32)(unsafe.Add(a, _consts[139])) = 6563
	aS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, _consts[140])) = aS
	*(*int32)(unsafe.Add(a, _consts[137])) = D
	*(*int32)(unsafe.Add(a, _consts[136])) = D
	if aS <= D {
		j = D
		goto u
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 7
	goto t
ab:
	m.StepsLeft = b - 1
	Fn8930(m, f)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, _consts[137]))
	C = cs
	goto ac
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	goto ae
w:
	ao = 0
	g = c + 96
	m.StepsLeft = b - 1
	d = Fn8848(m, ao, ao, 25910087, 2, g)
	a = m.M
	b = m.StepsLeft
	bn = 25910097
	c9 = m.G0
	i = c9 - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bn
	if g == ao {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < da {
		goto b
	}
	if d == 0 {
		goto af
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if base.B2i32(ap&-268435456 != 536870912)&base.B2i32(ap&-536870912 != 1073741824) == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 17
b:
	m.G0 = i + 16
	m.StepsLeft = b - 1
	u = Fn8857(m, d, c+100, c+104, g)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if 0 < dn {
		goto d
	}
	aq = 0
	do = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	br = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if br < aq {
		goto ah
	}
	O = br >> 5
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if bt&1 != 0 {
		y = 255
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = base.I32_extend16_s(bt)
	if ar < 0 {
		goto aj
	}
	P = ar >> 5
ak:
	if aq < P {
		goto al
	}
	as = P
am:
	bu = P - as
	if O < bu {
		goto an
	}
	bv = bu
ao:
	bw = 0
	if bw <= O {
		goto ap
	}
	v = bw
aq:
	if u == 0 {
		goto ar
	}
	if bs < 0 {
		goto as
	}
	x = bs
at:
	dr = base.B2i32(v < x)
	au = base.B2i32(x < v) - dr
	if v < x {
		goto au
	}
	av = x
av:
	if av <= 0 {
		y = au
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar&2 != 0 {
		goto aw
	}
	by = ds
ax:
	bz = as<<1 + by
	if bz == u {
		y = au
		goto e
	}
	aw = u
	ax = bz
	bA = av + 1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if bB == bC {
		goto az
	}
	y = int32(uint32(bB-bC)>>15) | 1
e:
	bG = base.I32_extend8_s(y)
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	if bG == 0 {
		goto aB
	}
	du = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(du)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25837860
	m.StepsLeft = b - 1
	n = Fn10601(m, l0, c+32, c+111, c+96)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if 0 < dv {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u
	bH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if bI&1 != 0 {
		A = 255
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = base.I32_extend16_s(bI)
	if ay < 0 {
		goto aC
	}
	p = ay >> 5
aD:
	bJ = p & (p >> 31)
	bK = p - bJ
	if p < bK {
		goto aE
	}
	bL = bK
aF:
	bM = 0
	if bM <= p {
		goto aG
	}
	w = bM
aH:
	Q = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if Q == 0 {
		goto aI
	}
	if bH < 0 {
		goto aJ
	}
	z = bH
aK:
	dy = base.B2i32(w < z)
	aA = base.B2i32(z < w) - dy
	if w < z {
		goto aL
	}
	aB = z
aM:
	if aB <= 0 {
		A = aA
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ay&2 != 0 {
		goto aN
	}
	bO = dz
aO:
	bP = bJ<<1 + bO
	if bP == Q {
		A = aA
		goto f
	}
	bQ = aB + 1
	aC = bP
	aD = Q
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if bR == bS {
		goto aQ
	}
	A = int32(uint32(bR-bS)>>15) | 1
f:
	bW = base.I32_extend8_s(A)
aR:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dA
	if bW != 0 {
		goto x
	}
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(dB)
x:
	*(*int32)(unsafe.Add(a, uint32(n))) = 25837860
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if dC&4 == 0 {
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bX = dD - 4
	dE = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = dE - 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	if bY != 0 {
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bZ = dF - 4
	if bZ == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
d:
	if d == 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b0 != 0 {
		goto aS
	}
aT:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b2 = 0
	if base.B2i32(aE == b2)|base.B2i32(aE == 25542640) == b2 {
		goto aU
	}
aV:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b3 = 0
	if base.B2i32(S == 25542640)|base.B2i32(S == b3)|base.B2i32(S == d+20) == b3 {
		goto aW
	}
aX:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = b4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b4
	dH = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(dH != 19700503) != 0 {
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if dI != 19641227 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
k:
	goto c
y:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(L) <= 127 {
		goto aY
	}
aZ:
	bl = 0
a0:
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(bl)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(N) <= 127 {
		goto a1
	}
a2:
	bm = 0
a3:
	*(*uint8)(unsafe.Add(a, uint32(c)+101)) = uint8(bm)
	goto w
v:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	goto y
X:
	c0 = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	c1 = Fn8937(m, c0, e)
	a = m.M
	b = m.StepsLeft
	if c1 < 0 {
		goto a4
	}
a5:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	if c6 != 0 {
		goto w
	}
	goto y
N:
	if W <= 0 {
		goto h
	}
	aT = 0
	aU = aT
	X = aT
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(cy+X)))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aV
	m.StepsLeft = b - 1
	cA = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	if cA != 0 {
		goto a
	}
	aW = aU + 1
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aW < cB {
		aU = aW
		X = X + 4
		goto a6
	}
	goto h
P:
	if Z <= 0 {
		goto i
	}
	aZ = 0
	a0 = aZ
	aa = aZ
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	cF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(cF+aa)))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = a1
	m.StepsLeft = b - 1
	cH = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, c+16, c+12)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		goto v
	}
	a2 = a0 + 1
	cI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a2 < cI {
		a0 = a2
		aa = aa + 4
		goto a7
	}
	goto i
R:
	cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>3)&8188)+uint32(_consts[130])))
	if int32(uint32(cL)>>(uint(E)%32))&1 != 0 {
		a5 = E
		goto T
	}
	goto S
U:
	cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(F)>>3)&8188)+uint32(_consts[130])))
	if int32(uint32(cM)>>(uint(F)%32))&1 != 0 {
		a6 = F
		goto W
	}
	goto V
l:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(be+bc<<2))) = e
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I
	bb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = bb
	bd = bb + 1
	be = I
	goto z
Y:
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if H <= -2 {
		goto l
	}
	ad = H + 1
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if H < ae {
		goto a8
	}
	if 1073741824 <= ae {
		goto l
	}
	a9 = ae << 1
	if ad < a9 {
		goto a9
	}
	s = ad
ba:
	if 536870912 <= uint32(s) {
		goto l
	}
	ba = s << 2
	af = 25542640
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ag == af {
		goto bb
	}
	if s == 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	cY = Fn1064(m, ag, ba)
	a = m.M
	b = m.StepsLeft
	ah = cY
bd:
	if ah != 0 {
		I = ah
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 7
	goto a
a8:
	cW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bc = H
	bd = ad
	be = cW
	goto z
a9:
	s = a9
	goto ba
bb:
	if s == 0 {
		I = af
		goto m
	}
	m.StepsLeft = b - 1
	cX = Fn1061(m, ba)
	a = m.M
	b = m.StepsLeft
	ah = cX
	goto bd
bc:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	I = af
	goto m
a4:
	l = *(*int32)(unsafe.Add(a, _consts[137]))
	ai = c + 32
	c2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if c2 <= 0 {
		goto be
	}
n:
	goto a5
o:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	goto n
A:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bk+bi<<2))) = e
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	bh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bi = bh
	bj = bh + 1
	bk = K
	goto A
be:
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if J <= -2 {
		goto o
	}
	aj = J + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if J < ak {
		goto bf
	}
	if 1073741824 <= ak {
		goto o
	}
	bf = ak << 1
	if aj < bf {
		goto bg
	}
	t = aj
bh:
	if 536870912 <= uint32(t) {
		goto o
	}
	bg = t << 2
	al = 25542640
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if am == al {
		goto bi
	}
	if t == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	c5 = Fn1064(m, am, bg)
	a = m.M
	b = m.StepsLeft
	an = c5
bk:
	if an != 0 {
		K = an
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 7
	goto n
bf:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bi = J
	bj = aj
	bk = c3
	goto A
bg:
	t = bf
	goto bh
bi:
	if t == 0 {
		K = al
		goto p
	}
	m.StepsLeft = b - 1
	c4 = Fn1061(m, bg)
	a = m.M
	b = m.StepsLeft
	an = c4
	goto bk
bj:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	K = al
	goto p
aY:
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(L)>>3)&8188)+uint32(_consts[130])))
	if int32(uint32(c7)>>(uint(L)%32))&1 != 0 {
		bl = L
		goto a0
	}
	goto aZ
a1:
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>3)&8188)+uint32(_consts[130])))
	if int32(uint32(c8)>>(uint(N)%32))&1 != 0 {
		bm = N
		goto a3
	}
	goto a2
af:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto b
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = i + 8
	m.StepsLeft = b - 1
	bq = Fn8891(m, bo+20, ap, i+4, bp)
	a = m.M
	b = m.StepsLeft
	if bq == -1 {
		goto bl
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dl = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	dm = Fn8846(m, bo, bq, dj, -1, dk, dl, 0, d, g)
	a = m.M
	b = m.StepsLeft
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bn
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if db == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	dc = Fn8856(m, d, bp, i+12, g)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < dd {
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)+12))
	df = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dh = *(*int32)(unsafe.Add(a, uint32(d+16)))
	m.StepsLeft = b - 1
	di = Fn8846(m, dc, de, df, -1, dg, dh, 0, d, g)
	a = m.M
	b = m.StepsLeft
	goto b
ah:
	O = do
	goto ai
aj:
	P = dp
	goto ak
al:
	as = aq
	goto am
an:
	bv = O
	goto ao
ap:
	v = bv
	goto aq
ar:
	bG = base.I32_extend8_s(base.B2i32(v != 0))
	goto aA
as:
	at = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = at + 2
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(u+at))))
	if dq != 0 {
		at = bx
		goto bm
	}
	x = (bx - 2) >> 1
	goto at
au:
	av = v
	goto av
aw:
	by = l0 + 6
	goto ax
az:
	bD = 2
	bE = 1
	bF = bA - bE
	if bE < bF {
		aw = aw + bD
		ax = ax + bD
		bA = bF
		goto ay
	}
	y = au
	goto e
aB:
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(dt)
	goto d
aC:
	p = dw
	goto aD
aE:
	bL = p
	goto aF
aG:
	w = bL
	goto aH
aI:
	bW = base.I32_extend8_s(base.B2i32(w != 0))
	goto aR
aJ:
	az = 0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = az + 2
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(az+Q))))
	if dx != 0 {
		az = bN
		goto bn
	}
	z = (bN - 2) >> 1
	goto aK
aL:
	aB = w
	goto aM
aN:
	bO = n + 6
	goto aO
aQ:
	bT = 2
	bU = 1
	bV = bQ - bU
	if bU < bV {
		bQ = bV
		aC = aC + bT
		aD = aD + bT
		goto aP
	}
	A = aA
	goto f
aS:
	R = b0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(R)+64))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = dG - 1
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if b1 != 0 {
		R = b1
		goto bo
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto aX
}
