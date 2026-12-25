//go:build !arm64 && !amd64

package p64

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p63"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn263(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, cT, d, c, ai, aj, cU, g, cV, p, ak, al, h, q, n, a7 int32
	var a8, cW, a9, ba, bb, z, cX, bc, bd, be, am, bf, bg, bh, bi, bj int32
	var bk, bl, cY, A, cZ, bm, bn, bo, c0, B, c1, bp, Q, an, ao, c2 int32
	var c3, c4, bq, br, ap, bs, c5, bt, C, D, c6, aq, bu, bv, c7, bw int32
	var c8, E, c9, bx, R, ar, as, da, db, dc, at, by, bz, dd, de, F int32
	var df, bA, S, au, av, dg, dh, di, aw, bB, bC, dj, bD, T, U, r int32
	var V, bE, ax, bF, bG, dk, dl, dm, dn, do, dp, dq, bH, dr, ds, dt int32
	var du, dv, dw, i, f, bI, bJ, dx, ay, dy, bK, dz, az, dA, dB, dC int32
	var s, G, bL, aA, bM, t, dD, bN, bO, bP, bQ, dE, bR, dF, H, dG int32
	var bS, W, aB, aC, dH, dI, dJ, bT, aD, bU, dK, bV, u, dL, bW, bX int32
	var bY, bZ, dM, b0, dN, I, dO, b1, X, aE, aF, dP, dQ, dR, b2, aG int32
	var b3, dS, b4, v, dT, b5, b6, b7, b8, dU, b9, dV, J, dW, ca, Y int32
	var aH, aI, dX, dY, dZ, cb, aJ, cc, d0, cd, w, d1, ce, cf, cg, ch int32
	var d2, ci, d3, K, d4, cj, Z, aK, aL, d5, d6, d7, ck, aM, cl, d8 int32
	var j, cm, x, d9, cn, co, cp, cq, ea, cr, eb, L, ec, cs, aa, aN int32
	var aO, ed, ee, ef, aP, ct, cu, eg, eh, ab, ei, k, l, ej, aQ, cv int32
	var o, cw, aR, ek, el, ac, aS, ad, em, en, eo, aT, cx, cy, ep, aU int32
	var cz, aV, aW, ae, aX, aY, N, aZ, a0, cA, cB, cC, cD, af, cE, cF int32
	var cG, cH, cI, a1, cJ, O, eq, a2, cK, cL, er, cM, es, P, et, cN int32
	var ag, a3, a4, eu, ev, ew, a5, cO, cP, ex, a6, ey, e, y int32
	var cQ, cR, cS int64
	_, _, _, _, _, _, _, _, _, _, _ = cV, cX, cZ, c6, dD, dL, dT, d1, d9, ei, eq
	ah = 0
	cT = m.G0
	d = cT - 112
	m.G0 = d
	c = l0 + 52
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cV = base.B2i32(2 < uint32(g))
	if 2 < uint32(g) {
		goto o
	}
	p = g
p:
	if uint32(p) <= uint32(aj) {
		goto q
	}
	if 2 < uint32(g) {
		goto r
	}
	a8 = c
s:
	cW = *(*int32)(unsafe.Add(a, uint32(aj<<2+a8)))
	a9 = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a9
	ba = cW & 16777215
	if a9 != p {
		y = ba
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	if 2 < uint32(g) {
		goto t
	}
	bb = 60
u:
	*(*int32)(unsafe.Add(a, uint32(l0+bb))) = 0
	y = ba
c:
	m.G0 = d + 112
	m.StepsLeft = b
	return y
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0))) = bJ
	if bI != bJ {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ay == dy {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	dA = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(dA+int32(uint32(az)>>5)&6))))
	dC = *(*int32)(unsafe.Add(a, uint32(dz+(az&63+dB)<<2)))
	s = az
	G = dC
x:
	if G&1073741312 == 55296 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
w:
	eh = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ei = base.B2i32(2 < uint32(ab))
	if 2 < uint32(ab) {
		goto z
	}
	k = ab
A:
	if uint32(k) < uint32(f) {
		goto B
	}
	l = k - f
	if uint32(l) < 2 {
		y = i
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(ab) {
		goto C
	}
	aQ = c
D:
	cv = 2
	o = aQ + f<<(uint(cv)%32)
	cw = aQ + k<<(uint(cv)%32)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != cw {
		goto E
	}
F:
	if 21 <= uint32(l) {
		goto G
	}
	N = o
	aZ = 0
	a0 = o + 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a0)))
	cB = 24
	cC = int32(uint32(cA) >> (uint(cB) % 32))
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(cC) < uint32(int32(uint32(cD)>>(uint(cB)%32))) {
		goto I
	}
J:
	a1 = 4
	cJ = a0 + a1
	if o+l<<2 != cJ {
		N = N + a1
		aZ = aZ - a1
		a0 = cJ
		goto H
	}
	y = i
	goto c
K:
	if n&1073676288 != 0 {
		goto L
	}
	am = ak - 44032
	if 11172 <= uint32(am) {
		goto M
	}
	bg = 65535
	bh = am & bg
	bi = 28
	bj = base.I32_rem_u_s(bh, bi)
	bk = 588
	bl = base.I32_div_u_s(bh, bk)
	cY = base.I32_div_u_s((am-bl*bk)&bg, bi)
	A = 2
	cZ = base.B2i32(uint32(A) < uint32(g))
	if uint32(A) < uint32(g) {
		goto N
	}
	bm = A
O:
	if bm != p {
		goto P
	}
	c0 = m.G0
	B = c0 - 16
	m.G0 = B
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(bp) {
		goto Q
	}
	Q = bp
R:
	if Q == -1 {
		goto d
	}
	if Q != 0 {
		goto S
	}
	an = 0
T:
	if an == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn394(m, B+8, c, an+1)
	a = m.M
	b = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ao != -2147483647 {
		goto U
	}
	m.G0 = B + 16
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = c3
	br = c4
	ap = h
V:
	*(*int32)(unsafe.Add(a, uint32(br+bq<<2))) = cY + 4449
	bs = 1
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5 + bs
	bt = bl | 4352
	if bj == 0 {
		i = bt
		f = bs
		goto a
	}
	C = 2
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	c6 = base.B2i32(uint32(C) < uint32(D))
	if uint32(C) < uint32(D) {
		goto W
	}
	aq = q
X:
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(C) < uint32(D) {
		goto Y
	}
	bv = 2
Z:
	if bu != bv {
		goto aa
	}
	c8 = m.G0
	E = c8 - 16
	m.G0 = E
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(bx) {
		goto ab
	}
	R = bx
ac:
	if R == -1 {
		goto e
	}
	if R != 0 {
		goto ad
	}
	ar = 0
ae:
	if ar == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn394(m, E+8, c, ar+1)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if as != -2147483647 {
		goto af
	}
	m.G0 = E + 16
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	at = h
	by = db
	bz = dc
ag:
	*(*int32)(unsafe.Add(a, uint32(bz+by<<2))) = bj + 4519
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = dd + 1
	i = bt
	f = C
	goto a
o:
	p = cU
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	if ak == al {
		y = al
		goto c
	}
	h = l0 + 56
	q = l0 + 60
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = n & 1073741823
	if a7 != 0 {
		goto K
	}
	i = ak
	f = ah
	goto a
r:
	a8 = ai
	goto s
t:
	bb = 56
	goto u
ah:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn413(m, d+16, l0, r-V, U+1, base.B2i32(T != 0), du, bE)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = dw
	f = dv
	goto a
ai:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn414(m, d+8, l0, r, U+2, base.B2i32(T != 0), dr, V)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = dt
	f = ds
	goto a
aj:
	if uint32(n&63488^-1058816) < 4293855232 {
		goto ak
	}
	bH = bf
al:
	i = bH
	f = ah
	goto a
am:
	bD = 16
	T = n & bD
	U = n & 15
	r = int32(uint32(a7)>>(uint(bD)%32)) - 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(r) < uint32(V) {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ax = bE + V
	if uint32(r) < uint32(ax) {
		goto ah
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bG = bF + ax
	if uint32(bG) <= uint32(r) {
		goto an
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn414(m, d+24, l0, r-ax, U+2, base.B2i32(T != 0), do, bF)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	i = dq
	f = dp
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(bC+bB<<2))) = int32(uint32(n)>>15)&32767 | -16777216
	dj = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dj + 1
	i = n & 32767
	f = ah
	goto a
ao:
	de = m.G0
	F = de - 16
	m.G0 = F
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(bA) {
		goto ap
	}
	S = bA
aq:
	if S == -1 {
		goto g
	}
	if S != 0 {
		goto ar
	}
	au = 0
as:
	if au == -1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn394(m, F+8, c, au+1)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if av != -2147483647 {
		goto at
	}
	m.G0 = F + 16
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = h
	bB = dh
	bC = di
	goto f
L:
	if n&65504 == 0 {
		goto am
	}
	z = 2
	cX = base.B2i32(uint32(z) < uint32(g))
	if uint32(z) < uint32(g) {
		goto au
	}
	bc = z
av:
	if p == bc {
		goto ao
	}
	if uint32(z) < uint32(g) {
		goto aw
	}
	bd = q
ax:
	if uint32(z) < uint32(g) {
		goto ay
	}
	be = c
az:
	aw = bd
	bB = p
	bC = be
	goto f
au:
	bc = g
	goto av
aw:
	bd = h
	goto ax
ay:
	be = ai
	goto az
M:
	bf = n & 65535
	if bf != 1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 1605
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = 6889127544371
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = 6906307412000
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 6902012446282
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 6889127544377
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 137438955079
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 6889127544388
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = 6764573491232
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 6910602380868
	m.StepsLeft = b - 1
	Fn395(m, c, d+44)
	a = m.M
	b = m.StepsLeft
	i = 1589
	f = 17
	goto a
N:
	bm = g
	goto O
P:
	if uint32(A) < uint32(g) {
		goto aA
	}
	bn = c
aB:
	if uint32(A) < uint32(g) {
		goto aC
	}
	bo = q
aD:
	bq = p
	br = bn
	ap = bo
	goto V
aA:
	bn = ai
	goto aB
aC:
	bo = h
	goto aD
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	Fn193(m, ao, c2)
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
Q:
	Q = c1
	goto R
S:
	an = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(Q)) % 32))
	goto T
U:
	if ao != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aq = h
	goto X
Y:
	bv = D
	goto Z
aa:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(C) < uint32(D) {
		goto aF
	}
	bw = c
aG:
	at = aq
	by = bu
	bz = bw
	goto ag
aF:
	bw = c7
	goto aG
aH:
	da = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	Fn193(m, as, da)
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
ab:
	R = c9
	goto ac
ad:
	ar = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(R)) % 32))
	goto ae
af:
	if as != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	Fn193(m, av, dg)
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
ap:
	S = df
	goto aq
ar:
	au = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(S)) % 32))
	goto as
at:
	if av != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn413(m, d+32, l0, r-bG, U+1, base.B2i32(T != 0), dk, dl)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i = dn
	f = dm
	goto a
ak:
	bH = 65533
	goto al
aJ:
	a6 = 25204144
	ey = m.G0
	e = ey - 32
	m.G0 = e
	if uint32(f) <= uint32(k) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	cR = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | cR
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | cR
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, a6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto aJ
aL:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	eq = base.B2i32(2 < uint32(O))
	if 2 < uint32(O) {
		goto aM
	}
	a2 = q
aN:
	cK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 2 < uint32(O) {
		goto aO
	}
	cL = 2
aP:
	if cK != cL {
		goto aQ
	}
	es = m.G0
	P = es - 16
	m.G0 = P
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(cN) {
		goto aR
	}
	ag = cN
aS:
	if ag == -1 {
		goto h
	}
	if ag != 0 {
		goto aT
	}
	a3 = 0
aU:
	if a3 == -1 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn394(m, P+8, c, a3+1)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if a4 != -2147483647 {
		goto aV
	}
	m.G0 = P + 16
	ev = *(*int32)(unsafe.Add(a, uint32(h)))
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = h
	cO = ev
	cP = ew
aW:
	*(*int32)(unsafe.Add(a, uint32(cP+cO<<2))) = G<<24 | s
	ex = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ex + 1
	goto a
v:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = bI
	G = dx
	goto x
y:
	bL = 55552
	if G&bL != bL {
		goto aL
	}
	aA = -16711683
	switch s - 832 {
	case 0:
		goto aX
	case 1:
		goto aY
	case 2:
		j = aA
		goto b
	case 3:
		goto aZ
	case 4:
		goto a0
	default:
	}
	switch s - 3955 {
	case 0:
		goto a1
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		j = aA
		goto b
	case 2:
		goto a2
	case 14:
		goto a3
	default:
	}
	switch s - 65438 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
		j = aA
	}
b:
	cm = l0 + 56
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d9 = base.B2i32(2 < uint32(x))
	if 2 < uint32(x) {
		goto a6
	}
	cn = 8
a7:
	co = *(*int32)(unsafe.Add(a, uint32(c+cn)))
	if 2 < uint32(x) {
		goto a8
	}
	cp = 2
a9:
	if co != cp {
		goto ba
	}
	eb = m.G0
	L = eb - 16
	m.G0 = L
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(cs) {
		goto bb
	}
	aa = cs
bc:
	if aa == -1 {
		goto i
	}
	if aa != 0 {
		goto bd
	}
	aN = 0
be:
	if aN == -1 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn394(m, L+8, c, aN+1)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if aO != -2147483647 {
		goto bf
	}
	m.G0 = L + 16
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = cm
	ct = ee
	cu = ef
bg:
	*(*int32)(unsafe.Add(a, uint32(cu+ct<<2))) = j
	eg = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = eg + 1
	goto a
a5:
	j = 134230170
	goto b
a4:
	j = 134230169
	goto b
a3:
	cd = l0 + 56
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d1 = base.B2i32(2 < uint32(w))
	if 2 < uint32(w) {
		goto bh
	}
	ce = 8
bi:
	cf = *(*int32)(unsafe.Add(a, uint32(c+ce)))
	if 2 < uint32(w) {
		goto bj
	}
	cg = 2
bk:
	if cf != cg {
		goto bl
	}
	d3 = m.G0
	K = d3 - 16
	m.G0 = K
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(cj) {
		goto bm
	}
	Z = cj
bn:
	if Z == -1 {
		goto j
	}
	if Z != 0 {
		goto bo
	}
	aK = 0
bp:
	if aK == -1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn394(m, K+8, c, aK+1)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aL != -2147483647 {
		goto bq
	}
	m.G0 = K + 16
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = d6
	aM = cd
	cl = d7
br:
	*(*int32)(unsafe.Add(a, uint32(cl+ck<<2))) = -2130702479
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8 + 1
	j = -2113925248
	goto b
a2:
	b4 = l0 + 56
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dT = base.B2i32(2 < uint32(v))
	if 2 < uint32(v) {
		goto bs
	}
	b5 = 8
bt:
	b6 = *(*int32)(unsafe.Add(a, uint32(c+b5)))
	if 2 < uint32(v) {
		goto bu
	}
	b7 = 2
bv:
	if b6 != b7 {
		goto bw
	}
	dV = m.G0
	J = dV - 16
	m.G0 = J
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(ca) {
		goto bx
	}
	Y = ca
by:
	if Y == -1 {
		goto k
	}
	if Y != 0 {
		goto bz
	}
	aH = 0
bA:
	if aH == -1 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn394(m, J+8, c, aH+1)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aI != -2147483647 {
		goto bB
	}
	m.G0 = J + 16
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = dY
	aJ = b4
	cc = dZ
bC:
	*(*int32)(unsafe.Add(a, uint32(cc+cb<<2))) = -2130702479
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d0 + 1
	j = -2080370828
	goto b
a1:
	bV = l0 + 56
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dL = base.B2i32(2 < uint32(u))
	if 2 < uint32(u) {
		goto bD
	}
	bW = 8
bE:
	bX = *(*int32)(unsafe.Add(a, uint32(c+bW)))
	if 2 < uint32(u) {
		goto bF
	}
	bY = 2
bG:
	if bX != bY {
		goto bH
	}
	dN = m.G0
	I = dN - 16
	m.G0 = I
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(b1) {
		goto bI
	}
	X = b1
bJ:
	if X == -1 {
		goto l
	}
	if X != 0 {
		goto bK
	}
	aE = 0
bL:
	if aE == -1 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn394(m, I+8, c, aE+1)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aF != -2147483647 {
		goto bM
	}
	m.G0 = I + 16
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = dQ
	aG = bV
	b3 = dR
bN:
	*(*int32)(unsafe.Add(a, uint32(b3+b2<<2))) = -2130702479
	dS = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = dS + 1
	j = -2113925262
	goto b
a0:
	bM = l0 + 56
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = base.B2i32(2 < uint32(t))
	if 2 < uint32(t) {
		goto bO
	}
	bN = 8
bP:
	bO = *(*int32)(unsafe.Add(a, uint32(c+bN)))
	if 2 < uint32(t) {
		goto bQ
	}
	bP = 2
bR:
	if bO != bP {
		goto bS
	}
	dF = m.G0
	H = dF - 16
	m.G0 = H
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(bS) {
		goto bT
	}
	W = bS
bU:
	if W == -1 {
		goto m
	}
	if W != 0 {
		goto bV
	}
	aB = 0
bW:
	if aB == -1 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn394(m, H+8, c, aB+1)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aC != -2147483647 {
		goto bX
	}
	m.G0 = H + 16
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = dI
	aD = bM
	bU = dJ
bY:
	*(*int32)(unsafe.Add(a, uint32(bU+bT<<2))) = -436206840
	dK = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1
	j = -436206847
	goto b
aZ:
	j = -436206829
	goto b
aY:
	j = -436206847
	goto b
aX:
	j = -436206848
	goto b
bO:
	bN = 4
	goto bP
bQ:
	bP = t
	goto bR
bS:
	if 2 < uint32(t) {
		goto bZ
	}
	bQ = l0 + 60
b0:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(t) {
		goto b1
	}
	bR = c
b2:
	bT = bO
	aD = bQ
	bU = bR
	goto bY
bZ:
	bQ = bM
	goto b0
b1:
	bR = dE
	goto b2
b3:
	dH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.StepsLeft = b - 1
	Fn193(m, aC, dH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	W = dG
	goto bU
bV:
	aB = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(W)) % 32))
	goto bW
bX:
	if aC != 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	bW = 4
	goto bE
bF:
	bY = u
	goto bG
bH:
	if 2 < uint32(u) {
		goto b4
	}
	bZ = l0 + 60
b5:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(u) {
		goto b6
	}
	b0 = c
b7:
	b2 = bX
	aG = bZ
	b3 = b0
	goto bN
b4:
	bZ = bV
	goto b5
b6:
	b0 = dM
	goto b7
b8:
	dP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	Fn193(m, aF, dP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	X = dO
	goto bJ
bK:
	aE = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(X)) % 32))
	goto bL
bM:
	if aF != 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	b5 = 4
	goto bt
bu:
	b7 = v
	goto bv
bw:
	if 2 < uint32(v) {
		goto b9
	}
	b8 = l0 + 60
ca:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(v) {
		goto cb
	}
	b9 = c
cc:
	cb = b6
	aJ = b8
	cc = b9
	goto bC
b9:
	b8 = b4
	goto ca
cb:
	b9 = dU
	goto cc
cd:
	dX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.StepsLeft = b - 1
	Fn193(m, aI, dX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn306(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Y = dW
	goto by
bz:
	aH = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(Y)) % 32))
	goto bA
bB:
	if aI != 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	ce = 4
	goto bi
bj:
	cg = w
	goto bk
bl:
	if 2 < uint32(w) {
		goto ce
	}
	ch = l0 + 60
cf:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(w) {
		goto cg
	}
	ci = c
ch:
	ck = cf
	aM = ch
	cl = ci
	goto br
ce:
	ch = cd
	goto cf
cg:
	ci = d2
	goto ch
ci:
	d5 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m.StepsLeft = b - 1
	Fn193(m, aL, d5)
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
bm:
	Z = d4
	goto bn
bo:
	aK = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(Z)) % 32))
	goto bp
bq:
	if aL != 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	cn = 4
	goto a7
a8:
	cp = x
	goto a9
ba:
	if 2 < uint32(x) {
		goto cj
	}
	cq = l0 + 60
ck:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(x) {
		goto cl
	}
	cr = c
cm:
	aP = cq
	ct = co
	cu = cr
	goto bg
cj:
	cq = cm
	goto ck
cl:
	cr = ea
	goto cm
cn:
	ed = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	Fn193(m, aO, ed)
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
bb:
	aa = ec
	goto bc
bd:
	aN = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(aa)) % 32))
	goto be
bf:
	if aO != 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = eh
	goto A
C:
	aQ = ej
	goto D
E:
	ek = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	el = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ac = o
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 4278190080 <= uint32(aS) {
		goto cp
	}
cq:
	cy = ac + 4
	if cy != cw {
		ac = cy
		goto co
	}
	goto F
cp:
	ad = aS & 16777215
	if uint32(ad) <= 65535 {
		goto cr
	}
	m.StepsLeft = b - 1
	eo = Fn256(m, aR, ad)
	a = m.M
	b = m.StepsLeft
	aT = eo
cs:
	if aT&1073741312 == 55296 {
		goto ct
	}
	cx = 0
cu:
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx | ad
	goto cq
cr:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(el+int32(uint32(ad)>>5)&524286))))
	en = *(*int32)(unsafe.Add(a, uint32(ek+(em+aS&63)<<2)))
	aT = en
	goto cs
ct:
	cx = aT << 24
	goto cu
G:
	ep = m.G0
	aU = ep - 4096
	m.G0 = aU
	cz = 2000000
	if uint32(cz) <= uint32(l) {
		goto cv
	}
	aV = l
cw:
	aW = l - int32(uint32(l)>>1)
	if uint32(aW) < uint32(aV) {
		goto cx
	}
	ae = aW
cy:
	if 1025 <= uint32(ae) {
		goto cz
	}
	m.StepsLeft = b - 1
	Fn446(m, o, l, aU, 1024, base.B2i32(uint32(l) < 65))
	a = m.M
	b = m.StepsLeft
cA:
	m.G0 = aU + 4096
	y = i
	goto c
cB:
	m.StepsLeft = b - 1
	Fn193(m, 4, aX)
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
cv:
	aV = cz
	goto cw
cx:
	ae = aV
	goto cy
cz:
	if 1073741823 < uint32(aW) {
		goto n
	}
	aX = ae << 2
	if 2147483645 <= uint32(aX) {
		goto n
	}
	m.StepsLeft = b - 1
	aY = Fn1061(m, aX)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto cB
	}
	m.StepsLeft = b - 1
	Fn446(m, o, l, aY, ae, base.B2i32(uint32(l) < 65))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto cA
I:
	af = 0
	cE = cD
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af+N+4))) = cE
	if af == aZ {
		cI = o
		goto cD
	}
	cF = af - 4
	cG = cF + N
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if uint32(cC) < uint32(int32(uint32(cH)>>24)) {
		af = cF
		cE = cH
		goto cC
	}
	cI = cG + 4
cD:
	*(*int32)(unsafe.Add(a, uint32(cI))) = cA
	goto J
aM:
	a2 = h
	goto aN
aO:
	cL = O
	goto aP
aQ:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < uint32(O) {
		goto cE
	}
	cM = c
cF:
	a5 = a2
	cO = cK
	cP = cM
	goto aW
cE:
	cM = er
	goto cF
cG:
	eu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	Fn193(m, a4, eu)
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
aR:
	ag = et
	goto aS
aT:
	a3 = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(ag)) % 32))
	goto aU
aV:
	if a4 != 0 {
		goto cG
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	cS = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | cS
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | cS
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, a6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if base.B2i32(uint32(f) <= uint32(k))|base.B2i32(uint32(k) < uint32(k)) != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	cQ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | cQ
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | cQ
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, a6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, cL, v, W, E, a4, a5, a6, a7, a8, a9, l, ba, bb, bc, bd float64
	var be, bf float64
	var n, c, u, cM, cN, cO, bg, cP, cQ, cR, F, cS, cT, cU, cV, cW int32
	var bh, bi, cX, cY, G, bj, bk, ag, cZ, c0, c1, c2, c3, bl, c4, X int32
	var ah, bm, ai, c5, Y, aj, H, c6, c7, c8, bn, bo, c9, da, db, dc int32
	var dd, de, bp, df, q, I, bq, br, d, f, bs, ak, al, am, bt, bu int32
	var an, dg, bv, j, dh, ao, ap, Z, di, dj, bw, k, dk, dl, dm, dn int32
	var J, bx, by, y, aa, do, bz, dp, bA, dq, dr, bB, ds, bC, aq, ar int32
	var as, bD, bE, bF, bG, dt, at, du, bH, dv, dw, bI, au, av, aw, bJ int32
	var bK, bL, bM, ab, K, bN, ax, ay, bO, az, aA, bP, bQ, aB, bR, bS int32
	var bT, aC, bU, bV, ac, aD, dx, L, z, bW, dy, dz, bX, dA, bY, bZ int32
	var dB, b0, b1, dC, N, O, b2, A, dD, dE, dF, dG, dH, aE, b3, dI int32
	var aF, b4, aG, aH, aI, b5, b6, b7, b8, g, P, dJ, b9, dK, ca, dL int32
	var dM, dN, dO, Q, B, cb, dP, dQ, cc, dR, cd, ce, dS, cf, cg, dT int32
	var R, S, ch, C, dU, dV, dW, dX, dY, aJ, ci, dZ, aK, cj, aL, aM int32
	var aN, ck, cl, cm, cn, h, T, d0, U, d1, d2, e, d3, d4, aO, aP int32
	var aQ, aR, d5, d6, d7 int32
	var aS, co, cp, d8, i, aT, w, aU, cq, cr, cs, ct, cu, ad, V, r int64
	var x, d9, cv, cw, aV, cx, aW, aX, cy, cz, ae, cA, af, cB, aY, ea int64
	var aZ, cC, a0, eb, a1, a2, s, o, cD, cE, cF, D, t, p, cG, cH int64
	var cI, cJ, cK int64
	_, _, _, _, _ = cQ, cT, dH, dY, d5
	a3 = float64(0)
	n = m.G0
	c = n + -64
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	if u != 0 {
		goto E
	}
F:
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	co = aS & -4294967296
	if co == -498216206336 {
		goto G
	}
	if aS&-17179869184 == -532575944704 {
		goto H
	}
	m.StepsLeft = b - 1
	cY = Fn6871(m, l0, l2+8)
	a = m.M
	b = m.StepsLeft
	G = cY
I:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	bj = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + -16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bk
	if G == 0 {
		goto J
	}
	ag = n + -8
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if c1 == 25358736 {
		goto K
	}
	m.StepsLeft = b - 1
	c3 = Fn1138(m, l0, ag, n+-24)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		goto L
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	i = d8
M:
	aT = 0
	if i == aT {
		goto N
	}
	if uint32(l1) < 2 {
		V = aT
		goto g
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	aU = w & -4294967296
	if aU == -523986010112 {
		V = aT
		goto g
	}
	if aU == -541165879296 {
		goto O
	}
	if uint64(w) < 18446743528248705024 {
		goto P
	}
	if aU != -489626271744 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w))))
	if bl&2048 == 0 {
		goto n
	}
	E = base.F64_convert_i32_u(int32(uint32(bl) >> 16))
h:
	a4 = base.F64_convert_i64_u(i)
	if base.F64_lt(a4, E) != 0 {
		goto Q
	}
	a5 = E
R:
	a9 = a5
S:
	ad = base.I64_trunc_sat_f64_u(a9)
o:
	if uint64(ad) < uint64(i) {
		V = ad
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	e = 1
a:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aO = e
	aP = d4
	aQ = d3
p:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	aR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aR != 0 {
		goto T
	}
U:
	m.G0 = c - -64
	m.StepsLeft = b
	return aO
E:
	cM = 8506399
	cN = 8498150
	cO = n + -4
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	cP = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(cP) <= uint32(bg) {
		goto V
	}
W:
	cQ = 4
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+4))))
	F = cR + bg*40
	cS = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F))), uint32(cM))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F)+4)), uint32(cN))
	cT = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F)+8)), uint32(cO))
	cU = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F)+32)), uint32(cU))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(F)+24)), uint32(cS))
	cV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	cW = cV + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+8)), uint32(cW))
	goto F
V:
	m.StepsLeft = b - 1
	Fn5250(m, u)
	a = m.M
	b = m.StepsLeft
	goto W
G:
	G = base.I32_wrap_i64(aS)
	goto I
H:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if co == -532575944704 {
		goto X
	}
	bh = 8529440
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	bi = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + -16
	aO = 0
	aP = cX
	aQ = bi
	goto p
X:
	bh = 8480040
	goto Y
J:
	aO = 0
	aP = bk
	aQ = bj
	goto p
K:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(c2-4))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cp
	i = cp
	goto M
L:
	e = 0
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	e = 1
	goto a
g:
	if l1 != 0 {
		goto Z
	}
	X = 8637704
aa:
	if 4294967295 < uint64(i) {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(bm)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if c5 != 25358736 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = Y - 16
	H = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if H != c6 {
		goto r
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if c7&128 != 0 {
		goto r
	}
	if uint64(i) <= uint64(base.I64_extend_i32_u(H)) {
		q = Y
		I = H
		goto j
	}
r:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+8)))
	if c8&4 != 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if bn == 0 {
		q = Y
		I = H
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	da = *(*int32)(unsafe.Add(a, uint32(c9+56)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+36))
	if bn != db {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bo)+1152))
	if dc == 0 {
		q = Y
		I = H
		goto j
	}
i:
	m.StepsLeft = b - 1
	dd = Fn1136(m, ah)
	a = m.M
	b = m.StepsLeft
	if dd != 0 {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(de)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bp-12)))
	q = bp
	I = df
j:
	bq = base.I32_wrap_i64(i)
	r = *(*int64)(unsafe.Add(a, uint32(X)))
	x = r & -4294967296
	if base.B2i32(x == -498216206336)|base.B2i32(x == -485331304448) != 0 {
		goto ab
	}
	br = base.B2i32(r&-17179869184 == -532575944704) | base.B2i32(x == -515396075520)
ac:
	d = base.I32_wrap_i64(V)
	if uint32(I) < uint32(bq) {
		goto ad
	}
	f = bq
ae:
	if base.B2i32(br == 0)|base.B2i32(uint32(f) <= uint32(d)) == 0 {
		goto af
	}
	if x == -489626271744 {
		goto ag
	}
	if uint64(r) <= 18446743536838639615 {
		goto ah
	}
	bT = 0
	if base.B2i32(base.B2i32(x == -498216206336)|base.B2i32(x == -485331304448)|base.B2i32(r&-17179869184 == -532575944704) == bT)&base.B2i32(x != -515396075520) == bT {
		goto ai
	}
	if uint32(d) < uint32(f) {
		goto aj
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	e = 1
	goto a
O:
	if w&2147483648 == 0 {
		goto al
	}
	cs = 0
	ct = i - (cs-w)&4294967295
	if uint64(ct) <= uint64(i) {
		goto am
	}
	cu = cs
an:
	ad = cu
	goto o
al:
	cq = w & 2147483647
	if uint64(i) < uint64(cq) {
		goto ao
	}
	cr = cq
ap:
	ad = cr
	goto o
ao:
	cr = i
	goto ap
am:
	cu = ct
	goto an
aq:
	a6 = float64(0)
	a7 = base.F64_add(W, base.F64_convert_i64_u(i))
	if base.F64_lt(a7, a6) != 0 {
		goto ar
	}
	a8 = a7
as:
	a9 = a8
	goto S
at:
	e = 0
	goto a
P:
	v = base.F64_reinterpret_i64(w)
au:
	if base.F64_eq(v, float64(0)) != 0 {
		E = a3
		goto h
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(v)&9223372036854775807) {
		goto av
	}
	W = base.F64_add(base.F64_trunc(v), float64(0))
aw:
	if base.F64_ge(W, float64(0)) == 0 {
		goto aq
	}
	E = W
	goto h
n:
	m.StepsLeft = b - 1
	c4 = Fn1672(m, l0, l2+24, n+-40)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		goto at
	}
	cL = *(*float64)(unsafe.Add(a, uint32(c)+24))
	v = cL
	goto au
av:
	if base.F64_eq(v, v) != 0 {
		W = v
		goto aw
	}
	E = a3
	goto h
Q:
	a5 = a4
	goto R
ar:
	a8 = a6
	goto as
Z:
	X = l2 + 16
	goto aa
ax:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(am>>3) | -541165879296
	e = 1
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 52
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n + -40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dK
	if uint64(V) < uint64(i) {
		goto az
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	U = 1
e:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	e = U
	goto a
ab:
	br = 1
	goto ac
ad:
	f = I
	goto ae
af:
	bs = 3
	ak = q + d<<(uint(bs)%32)
	al = ak
	am = ak - q
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(al)))
	if d9 == r {
		goto ay
	}
	bt = 8
	bu = al + bt
	if uint32(bu) < uint32(ak+(f-d)<<(uint(bs)%32)) {
		al = bu
		am = am + bt
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	e = 1
	goto a
ag:
	an = base.I32_wrap_i64(r)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if dg&16 != 0 {
		j = an
		goto s
	}
	m.StepsLeft = b - 1
	bv = Fn5955(m, an, l0)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		j = bv
		goto s
	}
	e = 0
	goto a
s:
	cv = -536870912001
	if uint32(f) <= uint32(d) {
		aV = cv
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = q + d<<3
	ap = d
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int64)(unsafe.Add(a, uint32(ao)))
	if cw&-4294967296 != -489626271744 {
		goto d
	}
	Z = base.I32_wrap_i64(cw)
	di = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if di != dh {
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if dj&16 != 0 {
		k = Z
		goto t
	}
	m.StepsLeft = b - 1
	bw = Fn5955(m, Z, l0)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		k = bw
		goto t
	}
	e = 0
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aV
	e = 1
	goto a
aD:
	aV = cv
	goto k
d:
	bN = ap + 1
	if f != bN {
		ao = ao + 8
		ap = bN
		goto aC
	}
	goto aD
t:
	if k != j {
		goto aE
	}
aF:
	aV = base.I64_extend_i32_u(ap) | -541165879296
	goto k
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dk != dl {
		goto d
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dm&8 != 0 {
		goto aG
	}
aH:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	bx = 1024
	by = J & bx
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa&bx == 0 {
		goto aI
	}
	dt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aa&64 != 0 {
		goto aJ
	}
	at = dt
aK:
	if by != 0 {
		goto aL
	}
	if y == 0 {
		goto aM
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if J&64 != 0 {
		goto aN
	}
	bI = dw
aO:
	au = bI
	av = y - 1
	aw = at
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bL = base.B2i32(bJ == bK)
	if bJ != bK {
		ab = bL
		goto l
	}
	bM = 1
	if av != 0 {
		au = au + 2
		av = av - bM
		aw = aw + bM
		goto aP
	}
	ab = bL
l:
	K = ab
f:
	if K == 0 {
		goto d
	}
	goto aF
aG:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dn&8 != 0 {
		goto d
	}
	goto aH
aI:
	if by == 0 {
		goto aQ
	}
	if y == 0 {
		goto aR
	}
	dr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if J&64 != 0 {
		goto aS
	}
	bB = dr
aT:
	ds = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aa&64 != 0 {
		goto aU
	}
	bC = ds
aV:
	aq = bC
	ar = y - 1
	as = bB
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bF = base.B2i32(bD == bE)
	if bD != bE {
		ab = bF
		goto l
	}
	bG = 1
	if ar != 0 {
		aq = aq + 2
		ar = ar - bG
		as = as + bG
		goto aW
	}
	ab = bF
	goto l
aQ:
	do = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aa&64 != 0 {
		goto aX
	}
	bz = do
aY:
	dp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if J&64 != 0 {
		goto aZ
	}
	bA = dp
a0:
	m.StepsLeft = b - 1
	dq = Fn1011(m, bz, bA, y<<1)
	a = m.M
	b = m.StepsLeft
	K = base.B2i32(dq == 0)
	goto f
aX:
	bz = j + 8
	goto aY
aZ:
	bA = k + 8
	goto a0
aR:
	K = 1
	goto f
aS:
	bB = k + 8
	goto aT
aU:
	bC = j + 8
	goto aV
aJ:
	at = j + 8
	goto aK
aL:
	du = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if J&64 != 0 {
		goto a1
	}
	bH = du
a2:
	m.StepsLeft = b - 1
	dv = Fn1011(m, at, bH, y)
	a = m.M
	b = m.StepsLeft
	K = base.B2i32(dv == 0)
	goto f
a1:
	bH = k + 8
	goto a2
aM:
	K = 1
	goto f
aN:
	bI = k + 8
	goto aO
ah:
	if uint64(r) < 18446743528248705024 {
		goto a3
	}
	l = base.F64_convert_i32_s(base.I32_wrap_i64(r))
a4:
	if base.F64_ne(l, l) != 0 {
		goto a5
	}
	if base.F64_eq(l, float64(0)) != 0 {
		goto a6
	}
	az = 0
	if base.B2i32(base.F64_ge(l, float64(-2.147483648e+09)) == az)|base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000)))|(base.B2i32(base.F64_le(l, float64(2.147483647e+09)) == az)|base.F64_ne(l, base.F64_trunc(l))) == az {
		goto a7
	}
	cB = -536870912001
	if uint32(f) <= uint32(d) {
		aZ = cB
		goto u
	}
	aB = q + d<<3
	bR = f - d
	aY = base.I64_extend_i32_u(d) | -541165879296
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int64)(unsafe.Add(a, uint32(aB)))
	if base.I64_reinterpret_f64(l) == ea {
		goto a9
	}
	bS = bR - 1
	if bS != 0 {
		aB = aB + 8
		bR = bS
		aY = aY + 1
		goto a8
	}
	aZ = cB
u:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aZ
	e = 1
	goto a
a3:
	l = base.F64_reinterpret_i64(r)
	goto a4
a5:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -536870912001
	e = 1
	goto a
a6:
	cx = -536870912001
	if uint32(f) <= uint32(d) {
		aX = cx
		goto v
	}
	ax = q + d<<3
	ay = d
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int64)(unsafe.Add(a, uint32(ax)))
	if base.B2i32(aW == int64(-9223372036854775807-1))|base.B2i32(aW == -541165879296)|base.B2i32(aW == 0) == 0 {
		goto bb
	}
	aX = base.I64_extend_i32_u(ay) | -541165879296
v:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aX
	e = 1
	goto a
bb:
	bO = ay + 1
	if f != bO {
		ax = ax + 8
		ay = bO
		goto ba
	}
	aX = cx
	goto v
a7:
	cy = -536870912001
	if uint32(f) <= uint32(d) {
		af = cy
		goto m
	}
	cz = -541165879296
	aA = q + d<<3
	bP = f - d
	ae = base.I64_extend_i32_u(d) | cz
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int64)(unsafe.Add(a, uint32(aA)))
	if cA == base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(l))|cz {
		goto bd
	}
	if base.I64_reinterpret_f64(l) == cA {
		goto be
	}
	bQ = bP - 1
	if bQ != 0 {
		aA = aA + 8
		bP = bQ
		ae = ae + 1
		goto bc
	}
	af = cy
m:
	*(*int64)(unsafe.Add(a, uint32(l2))) = af
	e = 1
	goto a
bd:
	af = ae
	goto m
be:
	af = ae
	goto m
a9:
	aZ = aY
	goto u
ai:
	cC = -536870912001
	if uint32(f) <= uint32(d) {
		a1 = cC
		goto w
	}
	aC = q + d<<3
	bU = f - d
	a0 = base.I64_extend_i32_u(d) | -541165879296
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int64)(unsafe.Add(a, uint32(aC)))
	if eb == r {
		goto bg
	}
	bV = bU - 1
	if bV != 0 {
		aC = aC + 8
		bU = bV
		a0 = a0 + 1
		goto bf
	}
	a1 = cC
w:
	*(*int64)(unsafe.Add(a, uint32(l2))) = a1
	e = 1
	goto a
bg:
	a1 = a0
	goto w
aj:
	ac = q + d<<3
	aD = d
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(ac)))
	dx = base.B2i32(a2&-4294967296 == -506806140928)
	if dx&base.B2i32(base.I32_wrap_i64(a2) != 1) != 0 {
		goto ax
	}
	if a2&-4294967296 == -506806140928 {
		goto bi
	}
	s = *(*int64)(unsafe.Add(a, uint32(ac)))
	ba = base.F64_reinterpret_i64(s)
	o = *(*int64)(unsafe.Add(a, uint32(X)))
	cD = -549755813889
	if base.B2i32(4294967296 <= uint64(s^o))&(base.B2i32(uint64(cD) < uint64(o))|base.B2i32(uint64(cD) < uint64(s))) == 0 {
		goto bj
	}
	cF = -536870912001
	if base.B2i32(uint64(cF) < uint64(o))|base.B2i32(uint64(cF) < uint64(s)) != 0 {
		g = 0
		goto b
	}
	if uint64(o) < 18446743528248705024 {
		goto bk
	}
	bb = base.F64_convert_i32_s(base.I32_wrap_i64(o))
bl:
	if uint64(s) < 18446743528248705024 {
		goto bm
	}
	bc = base.F64_convert_i32_s(base.I32_wrap_i64(s))
bn:
	g = base.F64_eq(bb, bc)
b:
	*(*uint8)(unsafe.Add(a, uint32(n+-40))) = uint8(g)
	P = 1
x:
	if P == 0 {
		e = P
		goto a
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dJ == 1 {
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aD) | -541165879296
		e = P
		goto a
	}
bi:
	b9 = aD + 1
	if f != b9 {
		ac = ac + 8
		aD = b9
		goto bh
	}
	goto ak
bj:
	cE = o & -4294967296
	if cE == -489626271744 {
		goto bo
	}
	if uint64(o) <= 18446743528248705023 {
		goto bp
	}
	if cE == -493921239040 {
		goto bq
	}
	g = base.B2i32(o == s)
	goto b
bo:
	L = base.I32_wrap_i64(o)
	z = base.I32_wrap_i64(s)
	if L == z {
		g = 1
		goto b
	}
	bW = 0
	dy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dy != dz {
		g = bW
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if bX&8 != 0 {
		goto br
	}
bs:
	if bX&16 != 0 {
		bZ = L
		goto y
	}
	m.StepsLeft = b - 1
	bY = Fn5955(m, L, l0)
	a = m.M
	b = m.StepsLeft
	if bY != 0 {
		bZ = bY
		goto y
	}
	P = 0
	goto x
br:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dA&8 != 0 {
		g = bW
		goto b
	}
	goto bs
y:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dB&16 != 0 {
		b1 = z
		goto z
	}
	m.StepsLeft = b - 1
	b0 = Fn5955(m, z, l0)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		b1 = b0
		goto z
	}
	P = 0
	goto x
z:
	m.StepsLeft = b - 1
	dC = Fn5958(m, bZ, b1)
	a = m.M
	b = m.StepsLeft
	g = dC
	goto b
bp:
	g = base.F64_eq(ba, base.F64_reinterpret_i64(o))
	goto b
bq:
	N = base.I32_wrap_i64(o)
	O = base.I32_wrap_i64(s)
	if N == O {
		g = 1
		goto b
	}
	b2 = 0
	A = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if A != dD {
		g = b2
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(O)))
	dF = *(*int32)(unsafe.Add(a, uint32(N)))
	if (dE^dF)&8 != 0 {
		g = b2
		goto b
	}
	if A == 0 {
		g = 1
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dH = base.B2i32(uint32(A) < 3)
	if uint32(A) < 3 {
		goto bt
	}
	aE = dG
bu:
	if aE != 0 {
		goto bv
	}
	b3 = 4
bw:
	dI = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(A) < 3 {
		goto bx
	}
	aF = dI
by:
	if aF != 0 {
		goto bz
	}
	b4 = 4
bA:
	aG = b4
	aH = b3
	aI = A - 1
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	b7 = base.B2i32(b5 == b6)
	if b5 != b6 {
		g = b7
		goto b
	}
	b8 = 4
	if aI != 0 {
		aG = aG + b8
		aH = aH + b8
		aI = aI - 1
		goto bB
	}
	g = b7
	goto b
bt:
	aE = O + 8
	goto bu
bv:
	b3 = aE
	goto bw
bx:
	aF = N + 8
	goto by
bz:
	b4 = aF
	goto bA
bk:
	bb = base.F64_reinterpret_i64(o)
	goto bl
bm:
	bc = ba
	goto bn
az:
	ca = n + -32
	D = V
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if dL == 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	dM = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if dM == 0 {
		U = 0
		goto e
	}
bD:
	m.StepsLeft = b - 1
	dN = Fn1139(m, l0, ag, ag, D, n+-41, ca)
	a = m.M
	b = m.StepsLeft
	if dN == 0 {
		goto bE
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if dO != 0 {
		goto A
	}
	t = *(*int64)(unsafe.Add(a, uint32(X)))
	bd = base.F64_reinterpret_i64(t)
	p = *(*int64)(unsafe.Add(a, uint32(ca)))
	cG = -549755813889
	if base.B2i32(4294967296 <= uint64(t^p))&(base.B2i32(uint64(cG) < uint64(p))|base.B2i32(uint64(cG) < uint64(t))) == 0 {
		goto bF
	}
	cI = -536870912001
	if base.B2i32(uint64(cI) < uint64(p))|base.B2i32(uint64(cI) < uint64(t)) != 0 {
		h = 0
		goto c
	}
	if uint64(p) < 18446743528248705024 {
		goto bG
	}
	be = base.F64_convert_i32_s(base.I32_wrap_i64(p))
bH:
	if uint64(t) < 18446743528248705024 {
		goto bI
	}
	bf = base.F64_convert_i32_s(base.I32_wrap_i64(t))
bJ:
	h = base.F64_eq(be, bf)
c:
	*(*uint8)(unsafe.Add(a, uint32(n+-42))) = uint8(h)
	T = 1
B:
	if T == 0 {
		U = T
		goto e
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if d0 != 1 {
		goto A
	}
	if uint64(D) < 2147483648 {
		goto bK
	}
	cJ = base.I64_reinterpret_f64(base.F64_convert_i64_u(D))
bL:
	*(*int64)(unsafe.Add(a, uint32(l2))) = cJ
	U = T
	goto e
bE:
	U = 0
	goto e
A:
	cK = D + 1
	if uint64(cK) < uint64(i) {
		D = cK
		goto bC
	}
	goto aA
bF:
	cH = p & -4294967296
	if cH == -489626271744 {
		goto bM
	}
	if uint64(p) <= 18446743528248705023 {
		goto bN
	}
	if cH == -493921239040 {
		goto bO
	}
	h = base.B2i32(p == t)
	goto c
bM:
	Q = base.I32_wrap_i64(p)
	B = base.I32_wrap_i64(t)
	if Q == B {
		h = 1
		goto c
	}
	cb = 0
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dP != dQ {
		h = cb
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cc&8 != 0 {
		goto bP
	}
bQ:
	if cc&16 != 0 {
		ce = Q
		goto C
	}
	m.StepsLeft = b - 1
	cd = Fn5955(m, Q, l0)
	a = m.M
	b = m.StepsLeft
	if cd != 0 {
		ce = cd
		goto C
	}
	T = 0
	goto B
bP:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if dR&8 != 0 {
		h = cb
		goto c
	}
	goto bQ
C:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if dS&16 != 0 {
		cg = B
		goto D
	}
	m.StepsLeft = b - 1
	cf = Fn5955(m, B, l0)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		cg = cf
		goto D
	}
	T = 0
	goto B
D:
	m.StepsLeft = b - 1
	dT = Fn5958(m, ce, cg)
	a = m.M
	b = m.StepsLeft
	h = dT
	goto c
bN:
	h = base.F64_eq(bd, base.F64_reinterpret_i64(p))
	goto c
bO:
	R = base.I32_wrap_i64(p)
	S = base.I32_wrap_i64(t)
	if R == S {
		h = 1
		goto c
	}
	ch = 0
	C = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if C != dU {
		h = ch
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(S)))
	dW = *(*int32)(unsafe.Add(a, uint32(R)))
	if (dV^dW)&8 != 0 {
		h = ch
		goto c
	}
	if C == 0 {
		h = 1
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dY = base.B2i32(uint32(C) < 3)
	if uint32(C) < 3 {
		goto bR
	}
	aJ = dX
bS:
	if aJ != 0 {
		goto bT
	}
	ci = 4
bU:
	dZ = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(C) < 3 {
		goto bV
	}
	aK = dZ
bW:
	if aK != 0 {
		goto bX
	}
	cj = 4
bY:
	aL = cj
	aM = ci
	aN = C - 1
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aL)))
	cl = *(*int32)(unsafe.Add(a, uint32(aM)))
	cm = base.B2i32(ck == cl)
	if ck != cl {
		h = cm
		goto c
	}
	cn = 4
	if aN != 0 {
		aL = aL + cn
		aM = aM + cn
		aN = aN - 1
		goto bZ
	}
	h = cm
	goto c
bR:
	aJ = S + 8
	goto bS
bT:
	ci = aJ
	goto bU
bV:
	aK = R + 8
	goto bW
bX:
	cj = aK
	goto bY
bG:
	be = base.F64_reinterpret_i64(p)
	goto bH
bI:
	bf = bd
	goto bJ
bK:
	cJ = D - 541165879296
	goto bL
T:
	d5 = 8
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)+8))))
	d7 = d6 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aR)+8)), uint32(d7))
	goto U
}
func Fn1621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var jc, c, cv, jd, cw, cx, bd, je, cy, jf, cz, cA, z, cB, be, jg int32
	var jh, e, cC, ji, l, au, bf, cD, av, Q, cE, cF, bg, bh, cG, cH int32
	var cI, cJ, bi, bj, cK, cL, aw, jj, cM, jk, jl, cN, cO, R, h, cP int32
	var jm, cQ, ax, cR, jn, bk, cS, jo, cT, cU, cV, jp, bl, cW, jq, cX int32
	var cY, jr, js, jt, ju, jv, jw, cZ, bm, c0, jx, c1, c2, jy, jz, bn int32
	var jA, jB, S, jC, c3, bo, T, c4, A, c5, c6, c7, bp, c8, c9, da int32
	var jD, jE, db, dc, bq, dd, de, df, dg, dh, jF, di, ay, B, dj, dk int32
	var jG, br, bs, az, dl, dm, jH, jI, dn, do, dp, dq, dr, bt, jJ, U int32
	var jK, bu, ds, dt, du, aA, dv, n, dw, V, C, jL, jM, jN, jO, jP int32
	var bv, dx, jQ, bw, dy, bx, by, dz, jR, jS, dA, dB, dC, dD, jT, jU int32
	var jV, D, dE, jW, jX, dF, bz, aB, E, jY, dG, dH, jZ, dI, dJ, j0 int32
	var dK, dL, dM, bA, aC, aD, dN, j1, j2, j3, j4, j5, dO, dP, bB, dQ int32
	var j6, dR, dS, j7, j8, bC, j9, ka, W, kb, dT, bD, X, dU, F, dV int32
	var dW, dX, bE, dY, dZ, d0, kc, kd, d1, d2, bF, d3, d4, d5, d6, d7 int32
	var ke, d8, aE, G, d9, ea, kf, bG, bH, aF, eb, ec, kg, kh, ed, ee int32
	var ef, eg, eh, bI, ki, Y, bJ, ei, ej, kj, kk, ek, kl, el, km, Z int32
	var bK, em, f, kn, ko, kp, aa, en, bL, eo, aG, ep, eq, er, es, bM int32
	var et, eu, ev, kq, ew, ex, ey, ez, eA, bN, bO, bP, eB, kr, eC, eD int32
	var eE, bQ, bR, eF, ks, kt, eG, eH, ku, kv, aH, kw, i, eI, kx, eJ int32
	var aI, eK, ky, bS, eL, kz, eM, eN, eO, kA, bT, eP, kB, eQ, eR, kC int32
	var kD, kE, kF, kG, kH, eS, bU, eT, kI, eU, eV, kJ, kK, bV, kL, kM int32
	var ab, kN, eW, bW, ac, eX, H, eY, eZ, e0, bX, e1, e2, e3, kO, kP int32
	var e4, e5, bY, e6, e7, e8, e9, fa, kQ, fb, aJ, I, fc, fd, kR, bZ int32
	var b0, aK, fe, ff, kS, kT, fg, fh, fi, fj, fk, b1, kU, ad, kV, b2 int32
	var fl, fm, fn, aL, fo, o, fp, ae, J, kW, kX, kY, kZ, k0, b3, fq int32
	var k1, b4, fr, b5, b6, fs, k2, k3, ft, fu, fv, fw, k4, k5, k6, K int32
	var k7, k8, fx, L, k9, fy, fz, la, fA, fB, lb, fC, fD, fE, fF, p int32
	var aM, lc, ld, le, lf, lg, fG, j, af, aN, lh, b7, li, lj, lk, ll int32
	var lm, ln, lo, lp, lq, lr, fH, b8, fI, ls, fJ, fK, lt, lu, b9, lv int32
	var lw, ag, lx, fL, ca, ah, fM, N, fN, fO, fP, cb, fQ, fR, fS, ly int32
	var lz, fT, fU, cc, fV, fW, fX, fY, fZ, lA, f0, aO, O, f1, f2, lB int32
	var cd, ce, aP, f3, f4, lC, lD, f5, f6, f7, f8, f9, cf, lE, ai, cg int32
	var ga, gb, lF, lG, gc, lH, gd, lI, aj, q, ak, aQ, lJ, ch, lK, lL int32
	var lM, lN, lO, lP, lQ, lR, lS, lT, r, al, P, ge, ci, lU, lV, lW int32
	var lX, lY, lZ, l5, l6, l7, l8, cj, gf, g, l9, ma, mb, am, gg, ck int32
	var gh, aR, gi, gj, gk, gl, cl, gm, gn, gp, mc, gq, gr, gs, gt, gu int32
	var cm, cn, co, gv, md, gw, gx, gy, cp, cq, gz, me, mf, gA, gB, mg int32
	var mh, aS, mi, an, aT, mj, cr, mk, ml, mm, mn, mo, mp, mq, mr, ms int32
	var mt, cs, gC, aU int32
	var k, d, mu, mv, mw, ct, s, gD, gE, gF, gG, aV, gH, gI, gJ, gK int64
	var gL, gM, t, aW, gN, aX, gO, gP, gQ, gR, aY, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, aZ, ao, ap int64
	var ha, hb, hc, hd, he, aq, hf, hg, hh, u, hi, hj, hk, hl, a0, hm int64
	var hn, ho, hp, hq, hr, v, a1, hs, a2, ht, hu, hv, hw, a3, hx, hy int64
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, mx, my, a4, cu, hT, hU, hV, hW, a5, hX, hY, hZ int64
	var h0, h1, h2, w, a6, h3, a7, h4, h5, h6, h7, a8, h8, h9, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ar, as int64
	var ir, is, it, iu, iv, at, iw, ix, iy, iz, iA, iB, a9, iC, iD, iE int64
	var iF, iG, iH, x, ba, iI, bb, iJ, iK, iL, iM, bc, iN, iO, iP, iQ int64
	var iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6 int64
	var i7, i8, mz, i9, ja, jb, mA int64
	var y float64
	_, _, _, _ = jP, kw, k0, mi
	jc = m.G0
	c = jc - 32
	m.G0 = c
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	if k&-4294967296 == -489626271744 {
		goto V
	}
	if 18446743528248705023 < uint64(k) {
		d = k
		goto f
	}
	y = base.F64_reinterpret_i64(k)
	bd = 0
	if base.B2i32(base.F64_ge(y, float64(-2.147483648e+09)) == bd)|base.B2i32(9218868437227405311 < uint64(k&9223372036854775807))|(base.B2i32(base.F64_le(y, float64(2.147483647e+09)) == bd)|base.F64_ne(y, base.F64_trunc(y))) == bd {
		goto W
	}
	if base.F64_eq(y, y) != 0 {
		d = k
		goto f
	}
	d = 9221120237041090560
f:
	je = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if je == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	kH = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if kH != 0 {
		goto Y
	}
	K = c + 16
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	k8 = *(*int32)(unsafe.Add(a, uint32(K)))
	fx = *(*int32)(unsafe.Add(a, uint32(k8&-1048576)))
	if fx == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	k9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(L)))
	fz = fy + 144
	if uint32(k9) < uint32(fz) {
		goto Z
	}
	fC = fy
	fD = fz
aa:
	*(*int32)(unsafe.Add(a, uint32(L))) = fD
	p = fC
ab:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	as = *(*int64)(unsafe.Add(a, uint32(aM)+288))
	ir = 26
	is = *(*int64)(unsafe.Add(a, uint32(aM)+280))
	it = 23
	iu = is<<(uint(it)%64) ^ is
	iv = 17
	at = int64(uint64(as)>>(uint(ir)%64)) ^ int64(uint64(iu)>>(uint(iv)%64)) ^ as ^ iu
	*(*int64)(unsafe.Add(a, uint32(aM)+280)) = at
	iw = as ^ as<<(uint(it)%64)
	ix = int64(uint64(iw)>>(uint(iv)%64)) ^ int64(uint64(at)>>(uint(ir)%64)) ^ iw ^ at
	*(*int64)(unsafe.Add(a, uint32(aM)+288)) = ix
	*(*int64)(unsafe.Add(a, uint32(p)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+128)) = at + ix
	*(*int64)(unsafe.Add(a, uint32(p)+120)) = at + as
	lc = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(lc+16))) = base.I64_extend_i32_u(p + 136)
	ld = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(ld+24))) = base.I64_extend_i32_u(p)
	le = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(le+40))) = -541165879291
	lf = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(lf+56))) = -541165879265
	lg = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(lg+80))) = base.I64_extend_i32_u(p + 120)
	fG = 1
ac:
	if fG != 0 {
		goto ad
	}
ae:
	j = 0
i:
	if uint64(cu) < 18446743571198377984 {
		q = j
		goto d
	}
	af = base.I32_wrap_i64(cu)
	aN = af & -1048576
	lh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if lh != 0 {
		q = j
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	li = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b7)+8))))
	if li == 0 {
		q = j
		goto d
	}
	lj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN+int32(uint32(af)>>6)&16380-192)))))
	if int32(uint32(lj)>>(uint(int32(uint32(af)>>3))%32))&1 != 0 {
		q = j
		goto d
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+16)))
	if lk == 1 {
		goto af
	}
ag:
	lp = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(af&-4096)+4)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, lp, af, lr)
	a = m.M
	b = m.StepsLeft
	q = j
d:
	if uint64(d) < 18446743571198377984 {
		goto g
	}
	ak = base.I32_wrap_i64(d)
	aQ = ak & -1048576
	lJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if lJ != 0 {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	lK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ch)+8))))
	if lK == 0 {
		goto g
	}
	lL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ+int32(uint32(ak)>>6)&16380-192)))))
	if int32(uint32(lL)>>(uint(int32(uint32(ak)>>3))%32))&1 != 0 {
		goto g
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+16)))
	if lM == 1 {
		goto ah
	}
ai:
	lR = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(ak&-4096)+4)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, lR, ak, lT)
	a = m.M
	b = m.StepsLeft
g:
	cs = q
aj:
	gC = 0
	if cs == gC {
		aU = gC
		goto r
	}
	mA = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	*(*int64)(unsafe.Add(a, uint32(l4))) = mA
	aU = 1
r:
	m.G0 = c + 32
	m.StepsLeft = b
	return aU
V:
	cv = base.I32_wrap_i64(k)
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if jd&8 != 0 {
		d = k
		goto f
	}
	cw = 0
	m.StepsLeft = b - 1
	cx = Fn6706(m, l1, cv)
	a = m.M
	b = m.StepsLeft
	if cx == cw {
		aU = cw
		goto r
	}
	d = base.I64_extend_i32_u(cx) | -489626271744
	goto f
W:
	d = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(y)) | -541165879296
	goto f
c:
	i9 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if uint64(i9) < 18446743571198377984 {
		goto a
	}
	al = base.I32_wrap_i64(i9)
	P = al & -1048576
	ge = *(*int32)(unsafe.Add(a, uint32(P)))
	if ge == 0 {
		goto ak
	}
	g = ge
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if l9 != 1 {
		goto a
	}
	ma = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if R == ma {
		goto am
	}
	mb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if mb == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gg = -2
	ck = *(*int32)(unsafe.Add(a, uint32(c+8)))
	gh = ck * -480352335
	if uint32(gh) <= 1 {
		goto an
	}
	aR = gh & gg
ao:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	gj = int32(uint32(aR) >> (uint(gi) % 32))
	gk = gj << 2
	gl = am + gk
	cl = *(*int32)(unsafe.Add(a, uint32(gl)))
	if cl == 0 {
		goto a
	}
	gm = 32 - gi
	if am != 0 {
		goto ap
	}
	gn = 0
aq:
	gp = am + gn<<2
	if aR == cl&-2 {
		goto ar
	}
as:
	gq = -1
	gr = int32(int64(gq<<(uint(gm)%32)) ^ int64(gq))
	gs = gr & (gj + 1)
	gt = am + gs<<2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if gu == 0 {
		goto a
	}
	cm = 2
	cn = gu
	co = gs
	gv = gt
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR == cn&-2 {
		goto au
	}
av:
	gw = (cm + co) & gr
	gx = am + gw<<2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	if gy != 0 {
		cm = cm + 1
		cn = gy
		co = gw
		gv = gx
		goto at
	}
a:
	jb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(jb) < 18446743571198377984 {
		goto h
	}
	an = base.I32_wrap_i64(jb)
	aT = an & -1048576
	mj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if mj != 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	mk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cr)+8))))
	if mk == 0 {
		goto h
	}
	ml = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aT+int32(uint32(an)>>6)&16380-192)))))
	if int32(uint32(ml)>>(uint(int32(uint32(an)>>3))%32))&1 != 0 {
		goto h
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+16)))
	if mm == 1 {
		goto aw
	}
B:
	mr = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(an&-4096)+4)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, mr, an, mt)
	a = m.M
	b = m.StepsLeft
h:
	cs = r
	goto aj
s:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = kl
	r = Z
	goto c
ax:
	*(*int64)(unsafe.Add(a, uint32(bK))) = a4
	goto s
X:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	if d&-8589934592 != -498216206336 {
		goto t
	}
	cy = base.I32_wrap_i64(d) & -1048576
	jf = *(*int32)(unsafe.Add(a, uint32(cy)))
	if jf == 0 {
		goto t
	}
	cz = l0 + 88
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA == 0 {
		goto ay
	}
	e = cA
az:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cC == ji {
		goto aA
	}
	cM = cC
aB:
	jk = *(*int32)(unsafe.Add(a, uint32(e)))
	mw = *(*int64)(unsafe.Add(a, uint32(c+8)))
	*(*int64)(unsafe.Add(a, uint32(jk+cM<<3))) = mw
	jl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = jl + cN
	cO = cN
aC:
	if cO != 0 {
		goto t
	}
aD:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	aU = 0
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ct
	R = c + 24
	if uint64(ct) < 18446743571198377984 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ct)&-1048576)))
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	cP = c + 8
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if jm != 1 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+256))
	cR = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if cR != 0 {
		goto aE
	}
aF:
	cV = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if cV != 0 {
		goto aG
	}
aH:
	jr = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if jr != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	jt = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(ju) < uint32(jv) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 19)
	a = m.M
	b = m.StepsLeft
e:
	jw = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if jw != 0 {
		goto aK
	}
	D = c + 4
	dE = 31
	jW = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	jX = *(*int32)(unsafe.Add(a, uint32(D)))
	dF = *(*int32)(unsafe.Add(a, uint32(jX&-1048576)))
	bz = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(int32(2)), float64(2.6666666666666665)))
	aB = (bz*24 + dE) & -8
	if base.B2i32(dF == 0)|base.B2i32(1024 < uint32(aB)) != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	jY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(E)))
	dH = dG + aB
	if uint32(jY) < uint32(dH) {
		goto aL
	}
	dK = dG
	dL = dH
aM:
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	bA = dK
aN:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ap = *(*int64)(unsafe.Add(a, uint32(aC)+288))
	ha = 26
	hb = *(*int64)(unsafe.Add(a, uint32(aC)+280))
	hc = 23
	hd = hb<<(uint(hc)%64) ^ hb
	he = 17
	aq = int64(uint64(ap)>>(uint(ha)%64)) ^ int64(uint64(hd)>>(uint(he)%64)) ^ ap ^ hd
	*(*int64)(unsafe.Add(a, uint32(aC)+280)) = aq
	hf = ap ^ ap<<(uint(hc)%64)
	hg = int64(uint64(hf)>>(uint(he)%64)) ^ int64(uint64(aq)>>(uint(ha)%64)) ^ hf ^ aq
	*(*int64)(unsafe.Add(a, uint32(aC)+288)) = hg
	aD = bA + bz*24
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = aq + hg
	*(*int64)(unsafe.Add(a, uint32(aD))) = aq + ap
	dN = aD + 16
	base.MemoryFill(m, dN, int32(0), int32(8))
	j1 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(j1+16))) = base.I64_extend_i32_u(dN)
	j2 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(j2+24))) = base.I64_extend_i32_u(bA)
	j3 = *(*int32)(unsafe.Add(a, uint32(D)))
	hh = -541165879296
	*(*int64)(unsafe.Add(a, uint32(j3+40))) = base.I64_extend_i32_u(bz) | hh
	j4 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(j4+56))) = base.I64_extend_i32_u(dE) | hh
	j5 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(j5+80))) = base.I64_extend_i32_u(aD)
	dO = 1
aO:
	if dO == 0 {
		goto aP
	}
	u = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	hi = *(*int64)(unsafe.Add(a, uint32(dP)))
	hj = *(*int64)(unsafe.Add(a, uint32(dP)+8))
	bB = 0
	hk = int64(uint64(u+498216206336) >> 32)
	if uint64(hk) <= 3 {
		goto aQ
	}
	d5 = -1640531527
	Y = (base.I32_wrap_i64(int64(uint64(u)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(u)*d5, int32(5))) * d5
j:
	bJ = Y * -1640531527
C:
	ei = l0 + 32
	hP = *(*int64)(unsafe.Add(a, uint32(ei)))
	hQ = 1
	hR = 4294967295
	hS = -541165879296
	*(*int64)(unsafe.Add(a, uint32(ei))) = (hP+hQ)&hR | hS
	ej = l0 + 48
	mx = *(*int64)(unsafe.Add(a, uint32(ej)))
	*(*int64)(unsafe.Add(a, uint32(ej))) = (mx+hQ)&hR | hS
	kj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	kk = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ek = kj + int32(uint32(bJ)>>(uint(kk)%32))<<2
	kl = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = 24
	km = *(*int32)(unsafe.Add(a, uint32(l0+el)))
	Z = km + base.I32_wrap_i64(hP)*el
	*(*int32)(unsafe.Add(a, uint32(ek))) = Z
	my = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(Z))) = my
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -523986010112
	bK = Z + 8
	if uint64(a4) < 18446743571198377984 {
		goto ax
	}
	em = base.I32_wrap_i64(a4) & -1048576
	f = *(*int32)(unsafe.Add(a, uint32(em)))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if kn != 1 {
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if R == ko {
		goto aR
	}
	kp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if kp == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	en = -2
	bL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eo = bL * -480352335
	if uint32(eo) <= 1 {
		goto aS
	}
	aG = eo & en
aT:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	eq = int32(uint32(aG) >> (uint(ep) % 32))
	er = eq << 2
	es = aa + er
	bM = *(*int32)(unsafe.Add(a, uint32(es)))
	if bM == 0 {
		goto b
	}
	et = 32 - ep
	if aa != 0 {
		goto aU
	}
	eu = 0
aV:
	ev = aa + eu<<2
	if aG == bM&-2 {
		goto aW
	}
aX:
	ew = -1
	ex = int32(int64(ew<<(uint(et)%32)) ^ int64(ew))
	ey = ex & (eq + 1)
	ez = aa + ey<<2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if eA == 0 {
		goto b
	}
	bN = 2
	bO = eA
	bP = ey
	eB = ez
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == bO&-2 {
		goto aZ
	}
a0:
	eC = (bN + bP) & ex
	eD = aa + eC<<2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if eE != 0 {
		bN = bN + 1
		bO = eE
		bP = eC
		eB = eD
		goto aY
	}
b:
	*(*int64)(unsafe.Add(a, uint32(bK))) = a4
	i = *(*int32)(unsafe.Add(a, uint32(em)))
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bK
	eI = c + 8
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if kx != 1 {
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+256))
	eK = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if eK != 0 {
		goto a1
	}
a2:
	eO = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if eO != 0 {
		goto a3
	}
a4:
	kC = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if kC != 0 {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(kF) < uint32(kG) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 19)
	a = m.M
	b = m.StepsLeft
k:
	goto s
ay:
	m.StepsLeft = b - 1
	z = Fn1061(m, 48)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 17179869184
	cB = 16
	*(*int32)(unsafe.Add(a, uint32(z))) = z + cB
	*(*int64)(unsafe.Add(a, uint32(cz))) = base.I64_extend_i32_u(z)
	be = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25375560
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(be)+273)))
	if jg != 1 {
		goto D
	}
	m.StepsLeft = b - 1
	jh = Fn1916(m, be+244, c+cB)
	a = m.M
	b = m.StepsLeft
	if jh == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3388(m, be, 18)
	a = m.M
	b = m.StepsLeft
D:
	e = z
	goto az
aA:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == e+16 {
		av = 8
		goto E
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au == 0 {
		av = 1
		goto E
	}
	if 134217727 < uint32(au) {
		aw = 0
		goto v
	}
	bf = 1
	cD = au << 4
	av = au<<(uint(bf)%32) | base.B2i32(7 < uint32(bf<<(uint(0-base.I32_clz(cD-bf))%32)-cD))
E:
	m.StepsLeft = b - 1
	Q = Fn1061(m, av<<3)
	a = m.M
	b = m.StepsLeft
	if e+16 == l {
		goto a7
	}
	cI = 0
	if Q == cI {
		aw = cI
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cJ != 0 {
		goto a8
	}
a9:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	aw = 1
v:
	if aw == 0 {
		goto ba
	}
	jj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = jj
	goto aB
a7:
	cE = 0
	if Q == cE {
		aw = cE
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cF == 0 {
		goto F
	}
	bg = Q
	bh = l
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mu = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(bg))) = mu
	cG = 8
	cH = bh + cG
	if uint32(cH) < uint32(l+cF<<3) {
		bg = bg + cG
		bh = cH
		goto bb
	}
	goto F
a8:
	bi = l
	bj = Q
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(bj))) = mv
	cK = 8
	cL = bi + cK
	if uint32(cL) < uint32(l+cJ<<3) {
		bi = cL
		bj = bj + cK
		goto bc
	}
	goto a9
ba:
	cO = 0
	goto aC
bd:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	jn = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	bk = jn
	cS = cR << 2
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(cQ-jo) <= 1048575 {
		goto e
	}
	cT = 4
	cU = cS - cT
	if cU != 0 {
		bk = bk + cT
		cS = cU
		goto be
	}
	goto aF
aG:
	jp = *(*int32)(unsafe.Add(a, uint32(ax)+80))
	bl = jp
	cW = cV << 2
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(cQ-jq) <= 1048575 {
		goto e
	}
	cX = 4
	cY = cW - cX
	if cY != 0 {
		bl = bl + cX
		cW = cY
		goto bf
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	js = Fn1535(m, h, h+28)
	a = m.M
	b = m.StepsLeft
	if js == 0 {
		goto bd
	}
	goto aJ
aK:
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	gD = *(*int64)(unsafe.Add(a, uint32(cZ)))
	gE = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	bm = 0
	gF = int64(uint64(s+498216206336) >> 32)
	if uint64(gF) <= 3 {
		goto bg
	}
	df = -1640531527
	U = (base.I32_wrap_i64(int64(uint64(s)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(s)*df, int32(5))) * df
l:
	jK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bu = U * -1640531527
	ds = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	dt = *(*int32)(unsafe.Add(a, uint32(jK+int32(uint32(bu)>>(uint(ds)%32))<<2)))
	if dt != 0 {
		goto bh
	}
bi:
	dD = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	jT = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if dD != jT {
		bJ = bu
		goto C
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	m.StepsLeft = b - 1
	jV = Fn1629(m, c+4, l1, ds-base.F64_ge(base.F64_convert_i32_u(jU), base.F64_mul(base.F64_convert_i32_u(dD), float64(0.75))))
	a = m.M
	b = m.StepsLeft
	if jV != 0 {
		bJ = bu
		goto C
	}
	r = 0
	goto c
w:
	jJ = *(*int32)(unsafe.Add(a, uint32(S)))
	U = (int32(uint32(jJ)>>3)&1 ^ base.I32_rotl(bt, int32(5))) * -1640531527
	goto l
G:
	if uint32(A) <= uint32(B) {
		bt = ay
		goto w
	}
	dj = 1
	dk = B + dj
	if B&dj != 0 {
		goto bj
	}
	br = B
	bs = ay
bk:
	if dk == A {
		bt = bs
		goto w
	}
	az = br + T
	dl = bs
	dm = br - A
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(az+1))))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	dn = 5
	do = -1640531527
	dp = (jH ^ base.I32_rotl((jI^base.I32_rotl(dl, dn))*do, dn)) * do
	dq = 2
	dr = dm + dq
	if dr != 0 {
		az = az + dq
		dl = dp
		dm = dr
		goto bl
	}
	bt = dp
	goto w
H:
	ay = di
	B = (A-1)&-4 + 4
	goto G
I:
	jF = *(*int32)(unsafe.Add(a, uint32(dg+T)))
	di = (jF ^ base.I32_rotl(dh, int32(5))) * -1640531527
	goto H
bm:
	if c7&c6 == 0 {
		di = bq
		goto H
	}
	dg = dd
	dh = bq
	goto I
bg:
	switch base.I32_wrap_i64(gF) - 1 {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		goto bp
	default:
	}
	gG = gE ^ 7237128888997146477
	aV = 13
	gH = gG + (gD ^ 8317987319222330741)
	gI = base.I64_rotl(gG, aV) ^ gH
	gJ = s & 4294967295
	gK = gJ ^ gE ^ 8387220255154660723
	gL = gK + (gD ^ 7816392313619706465)
	gM = gI + gL
	t = 32
	aW = 16
	gN = gL ^ base.I64_rotl(gK, aW)
	aX = 21
	gO = gN + base.I64_rotl(gH, t)
	gP = base.I64_rotl(gN, aX) ^ gO
	gQ = base.I64_rotl(gM, t) ^ 255 + gP
	gR = gQ ^ base.I64_rotl(gP, aW)
	aY = 17
	gS = gM ^ base.I64_rotl(gI, aY)
	gT = gS + (gO ^ gJ)
	gU = gR + base.I64_rotl(gT, t)
	gV = base.I64_rotl(gR, aX) ^ gU
	gW = base.I64_rotl(gS, aV) ^ gT
	gX = gQ + gW
	gY = gV + base.I64_rotl(gX, t)
	gZ = gX ^ base.I64_rotl(gW, aY)
	g0 = gZ + gU
	g1 = base.I64_rotl(gZ, aV) ^ g0
	g2 = gY + g1
	g3 = g2 ^ base.I64_rotl(g1, aY)
	g4 = base.I64_rotl(gV, aW) ^ gY
	g5 = g4 + base.I64_rotl(g0, t)
	g6 = base.I64_rotl(g3, aV) ^ (g3 + g5)
	g7 = base.I64_rotl(g4, aX) ^ g5
	g8 = g7 + base.I64_rotl(g2, t)
	g9 = g8 + g6
	U = base.I32_wrap_i64(base.I64_rotl(g6, aY) ^ int64(uint64(g9)>>(uint(t)%64)) ^ base.I64_rotl(base.I64_rotl(g7, aW)^g8, aX) ^ g9)
	goto l
bn:
	bn = base.I32_wrap_i64(s)
	jA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)))))
	if jA&1 != 0 {
		goto bq
	}
	S = bn
br:
	jC = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(c3) < 3 {
		goto bs
	}
	bo = jC
bt:
	if bo != 0 {
		goto bu
	}
	T = 4
bv:
	c4 = 0
	A = c3 << 2
	if A == c4 {
		ay = bm
		B = c4
		goto G
	}
	c5 = int32(uint32(A-1) >> 2)
	if c5 == 0 {
		goto bw
	}
	c6 = 1
	c7 = c5 + c6
	bp = 0
	c8 = bm
	c9 = c7 & 2147483646
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = bp + T
	jD = *(*int32)(unsafe.Add(a, uint32(da+4)))
	jE = *(*int32)(unsafe.Add(a, uint32(da)))
	db = 5
	dc = -1640531527
	bq = (jD ^ base.I32_rotl((jE^base.I32_rotl(c8, db))*dc, db)) * dc
	dd = bp + 8
	de = c9 - 2
	if de != 0 {
		bp = dd
		c8 = bq
		c9 = de
		goto bx
	}
	goto bm
bp:
	jz = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))+8))
	U = jz
	goto l
bo:
	c0 = base.I32_wrap_i64(s)
	jx = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = 192
	if jx&c1 == c1 {
		goto by
	}
	c2 = 20
bz:
	jy = *(*int32)(unsafe.Add(a, uint32(c0+c2)))
	U = jy
	goto l
by:
	c2 = 28
	goto bz
bq:
	jB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bn)))))
	S = jB & -8
	goto br
bs:
	bo = S + 8
	goto bt
bu:
	T = bo
	goto bv
bw:
	dg = 0
	dh = bm
	goto I
bj:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(B+T))))
	br = dk
	bs = (jG ^ base.I32_rotl(ay, int32(5))) * -1640531527
	goto bk
bh:
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446743528248705024 <= uint64(aZ) {
		goto bA
	}
	du = 0
bB:
	aA = base.I32_wrap_i64(aZ)
	dv = aA + 8
	n = dt
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int64)(unsafe.Add(a, uint32(n)))
	if ao == aZ {
		r = n
		goto c
	}
	if 18446743528248705024 <= uint64(ao) {
		goto bD
	}
	dw = 0
bE:
	if base.B2i32(dw != du)|base.B2i32(ao&-4294967296 != -493921239040) != 0 {
		goto m
	}
	V = base.I32_wrap_i64(ao)
	if V == aA {
		r = n
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(V)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if C != jL {
		goto m
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aA)))
	jN = *(*int32)(unsafe.Add(a, uint32(V)))
	if (jM^jN)&8 != 0 {
		goto m
	}
	if C == 0 {
		r = n
		goto c
	}
	jO = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jP = base.B2i32(uint32(C) < 3)
	if uint32(C) < 3 {
		goto bF
	}
	bv = jO
bG:
	if bv != 0 {
		goto bH
	}
	dx = 4
bI:
	jQ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if uint32(C) < 3 {
		goto bJ
	}
	bw = jQ
bK:
	if bw != 0 {
		goto bL
	}
	dy = 4
bM:
	bx = dx
	by = dy
	dz = C
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bx)))
	jS = *(*int32)(unsafe.Add(a, uint32(by)))
	if jR != jS {
		goto m
	}
	dA = 4
	dB = dz - 1
	if dB != 0 {
		bx = bx + dA
		by = by + dA
		dz = dB
		goto bN
	}
	r = n
	goto c
bA:
	du = base.I32_wrap_i64(int64(uint64(aZ)>>32)) & 15
	goto bB
m:
	dC = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if dC != 0 {
		n = dC
		goto bC
	}
	goto bi
bD:
	dw = base.I32_wrap_i64(int64(uint64(ao)>>32)) & 15
	goto bE
bF:
	bv = V + 8
	goto bG
bH:
	dx = bv
	goto bI
bJ:
	bw = dv
	goto bK
bL:
	dy = bw
	goto bM
u:
	m.StepsLeft = b - 1
	dM = Fn3406(m, jW+996, aB, base.B2i32(dF != 0))
	a = m.M
	b = m.StepsLeft
	if dM != 0 {
		bA = dM
		goto aN
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	dO = 0
	goto aO
aL:
	m.StepsLeft = b - 1
	jZ = Fn3680(m, E)
	a = m.M
	b = m.StepsLeft
	if jZ != 99 {
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	dJ = dI + aB
	j0 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(j0) < uint32(dJ) {
		goto u
	}
	dK = dI
	dL = dJ
	goto aM
aP:
	r = 0
	goto c
x:
	ki = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = (int32(uint32(ki)>>3)&1 ^ base.I32_rotl(bI, int32(5))) * -1640531527
	goto j
J:
	if uint32(F) <= uint32(G) {
		bI = aE
		goto x
	}
	d9 = 1
	ea = G + d9
	if G&d9 != 0 {
		goto bO
	}
	bG = G
	bH = aE
bP:
	if ea == F {
		bI = bH
		goto x
	}
	aF = bG + X
	eb = bH
	ec = bG - F
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aF+1))))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	ed = 5
	ee = -1640531527
	ef = (kg ^ base.I32_rotl((kh^base.I32_rotl(eb, ed))*ee, ed)) * ee
	eg = 2
	eh = ec + eg
	if eh != 0 {
		aF = aF + eg
		eb = ef
		ec = eh
		goto bQ
	}
	bI = ef
	goto x
K:
	aE = d8
	G = (F-1)&-4 + 4
	goto J
L:
	ke = *(*int32)(unsafe.Add(a, uint32(d6+X)))
	d8 = (ke ^ base.I32_rotl(d7, int32(5))) * -1640531527
	goto K
bR:
	if dX&dW == 0 {
		d8 = bF
		goto K
	}
	d6 = d3
	d7 = bF
	goto L
aQ:
	switch base.I32_wrap_i64(hk) - 1 {
	case 0:
		goto bS
	case 1:
		goto bT
	case 2:
		goto bU
	default:
	}
	hl = hj ^ 7237128888997146477
	a0 = 13
	hm = hl + (hi ^ 8317987319222330741)
	hn = base.I64_rotl(hl, a0) ^ hm
	ho = u & 4294967295
	hp = ho ^ hj ^ 8387220255154660723
	hq = hp + (hi ^ 7816392313619706465)
	hr = hn + hq
	v = 32
	a1 = 16
	hs = hq ^ base.I64_rotl(hp, a1)
	a2 = 21
	ht = hs + base.I64_rotl(hm, v)
	hu = base.I64_rotl(hs, a2) ^ ht
	hv = base.I64_rotl(hr, v) ^ 255 + hu
	hw = hv ^ base.I64_rotl(hu, a1)
	a3 = 17
	hx = hr ^ base.I64_rotl(hn, a3)
	hy = hx + (ht ^ ho)
	hz = hw + base.I64_rotl(hy, v)
	hA = base.I64_rotl(hw, a2) ^ hz
	hB = base.I64_rotl(hx, a0) ^ hy
	hC = hv + hB
	hD = hA + base.I64_rotl(hC, v)
	hE = hC ^ base.I64_rotl(hB, a3)
	hF = hE + hz
	hG = base.I64_rotl(hE, a0) ^ hF
	hH = hD + hG
	hI = hH ^ base.I64_rotl(hG, a3)
	hJ = base.I64_rotl(hA, a1) ^ hD
	hK = hJ + base.I64_rotl(hF, v)
	hL = base.I64_rotl(hI, a0) ^ (hI + hK)
	hM = base.I64_rotl(hJ, a2) ^ hK
	hN = hM + base.I64_rotl(hH, v)
	hO = hN + hL
	Y = base.I32_wrap_i64(base.I64_rotl(hL, a3) ^ int64(uint64(hO)>>(uint(v)%64)) ^ base.I64_rotl(base.I64_rotl(hM, a1)^hN, a2) ^ hO)
	goto j
bS:
	bC = base.I32_wrap_i64(u)
	j9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bC)))))
	if j9&1 != 0 {
		goto bV
	}
	W = bC
bW:
	kb = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(dT) < 3 {
		goto bX
	}
	bD = kb
bY:
	if bD != 0 {
		goto bZ
	}
	X = 4
b0:
	dU = 0
	F = dT << 2
	if F == dU {
		aE = bB
		G = dU
		goto J
	}
	dV = int32(uint32(F-1) >> 2)
	if dV == 0 {
		goto b1
	}
	dW = 1
	dX = dV + dW
	bE = 0
	dY = bB
	dZ = dX & 2147483646
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = bE + X
	kc = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	kd = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = 5
	d2 = -1640531527
	bF = (kc ^ base.I32_rotl((kd^base.I32_rotl(dY, d1))*d2, d1)) * d2
	d3 = bE + 8
	d4 = dZ - 2
	if d4 != 0 {
		bE = d3
		dY = bF
		dZ = d4
		goto b2
	}
	goto bR
bU:
	j8 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(u))+8))
	Y = j8
	goto j
bT:
	dQ = base.I32_wrap_i64(u)
	j6 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = 192
	if j6&dR == dR {
		goto b3
	}
	dS = 20
b4:
	j7 = *(*int32)(unsafe.Add(a, uint32(dQ+dS)))
	Y = j7
	goto j
b3:
	dS = 28
	goto b4
bV:
	ka = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bC)))))
	W = ka & -8
	goto bW
bX:
	bD = W + 8
	goto bY
bZ:
	X = bD
	goto b0
b1:
	d6 = 0
	d7 = bB
	goto L
bO:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(G+X))))
	bG = ea
	bH = (kf ^ base.I32_rotl(aE, int32(5))) * -1640531527
	goto bP
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	goto b
aS:
	aG = en
	goto aT
aU:
	eu = int32(1) << (uint(et) % 32)
	goto aV
M:
	if uint32(bQ) < 2 {
		goto b
	}
	if bQ&1 != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
b6:
	kt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eG = 1
	eH = kt - eG
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eH
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	kv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if kv != 0 {
		goto b7
	}
	aH = 0
b8:
	if base.B2i32(uint32(aH) < 5)|base.B2i32(uint32(int32(uint32(aH)>>2)) < uint32(eH)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	kw = Fn1135(m, f, int32(uint32(aH)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
aW:
	kq = *(*int32)(unsafe.Add(a, uint32(er+ev)))
	if kq == bL {
		bQ = bM
		bR = es
		goto M
	}
	goto aX
aZ:
	kr = *(*int32)(unsafe.Add(a, uint32(ev+bP<<2)))
	if kr == bL {
		bQ = bO
		bR = eB
		goto M
	}
	goto a0
b5:
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eF
	ks = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ks + eF
	goto b6
b7:
	aH = eG << (uint(32-ku) % 32)
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	ky = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bS = ky
	eL = eK << 2
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(eJ-kz) <= 1048575 {
		goto k
	}
	eM = 4
	eN = eL - eM
	if eN != 0 {
		bS = bS + eM
		eL = eN
		goto ca
	}
	goto a2
a3:
	kA = *(*int32)(unsafe.Add(a, uint32(aI)+80))
	bT = kA
	eP = eO << 2
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(eJ-kB) <= 1048575 {
		goto k
	}
	eQ = 4
	eR = eP - eQ
	if eR != 0 {
		bT = bT + eQ
		eP = eR
		goto cb
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	kD = Fn1535(m, i, i+28)
	a = m.M
	b = m.StepsLeft
	if kD == 0 {
		goto b9
	}
	goto a6
y:
	ga = l0 + 32
	i5 = *(*int64)(unsafe.Add(a, uint32(ga)))
	i6 = 1
	i7 = 4294967295
	i8 = -541165879296
	*(*int64)(unsafe.Add(a, uint32(ga))) = (i5+i6)&i7 | i8
	gb = l0 + 48
	mz = *(*int64)(unsafe.Add(a, uint32(gb)))
	*(*int64)(unsafe.Add(a, uint32(gb))) = (mz+i6)&i7 | i8
	lF = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	lG = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	gc = lF + int32(uint32(cg)>>(uint(lG)%32))<<2
	lH = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = 24
	lI = *(*int32)(unsafe.Add(a, uint32(l0+gd)))
	aj = lI + base.I32_wrap_i64(i5)*gd
	*(*int32)(unsafe.Add(a, uint32(gc))) = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = lH
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = cu
	*(*int64)(unsafe.Add(a, uint32(aj))) = d
	q = aj
	goto d
ad:
	fH = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	iy = *(*int64)(unsafe.Add(a, uint32(fH)))
	iz = *(*int64)(unsafe.Add(a, uint32(fH)+8))
	b8 = 0
	iA = int64(uint64(d+498216206336) >> 32)
	if uint64(iA) <= 3 {
		goto cc
	}
	fX = -1640531527
	ai = (base.I32_wrap_i64(int64(uint64(d)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(d)*fX, int32(5))) * fX
n:
	cg = ai * -1640531527
	goto y
Y:
	eS = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	hT = *(*int64)(unsafe.Add(a, uint32(eS)))
	hU = *(*int64)(unsafe.Add(a, uint32(eS)+8))
	bU = 0
	hV = int64(uint64(d+498216206336) >> 32)
	if uint64(hV) <= 3 {
		goto cd
	}
	e8 = -1640531527
	ad = (base.I32_wrap_i64(int64(uint64(d)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(d)*e8, int32(5))) * e8
o:
	kV = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b2 = ad * -1640531527
	fl = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	fm = *(*int32)(unsafe.Add(a, uint32(kV+int32(uint32(b2)>>(uint(fl)%32))<<2)))
	if fm != 0 {
		goto ce
	}
cf:
	fw = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	k4 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if fw != k4 {
		cg = b2
		goto y
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	m.StepsLeft = b - 1
	k6 = Fn1627(m, c+16, l1, fl-base.F64_ge(base.F64_convert_i32_u(k5), base.F64_mul(base.F64_convert_i32_u(fw), float64(0.75))))
	a = m.M
	b = m.StepsLeft
	if k6 == 0 {
		goto ae
	}
	cg = b2
	goto y
z:
	kU = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = (int32(uint32(kU)>>3)&1 ^ base.I32_rotl(b1, int32(5))) * -1640531527
	goto o
N:
	if uint32(H) <= uint32(I) {
		b1 = aJ
		goto z
	}
	fc = 1
	fd = I + fc
	if I&fc != 0 {
		goto cg
	}
	bZ = I
	b0 = aJ
ch:
	if fd == H {
		b1 = b0
		goto z
	}
	aK = bZ + ac
	fe = b0
	ff = bZ - H
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(aK+1))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	fg = 5
	fh = -1640531527
	fi = (kS ^ base.I32_rotl((kT^base.I32_rotl(fe, fg))*fh, fg)) * fh
	fj = 2
	fk = ff + fj
	if fk != 0 {
		aK = aK + fj
		fe = fi
		ff = fk
		goto ci
	}
	b1 = fi
	goto z
O:
	aJ = fb
	I = (H-1)&-4 + 4
	goto N
P:
	kQ = *(*int32)(unsafe.Add(a, uint32(e9+ac)))
	fb = (kQ ^ base.I32_rotl(fa, int32(5))) * -1640531527
	goto O
cj:
	if e0&eZ == 0 {
		fb = bY
		goto O
	}
	e9 = e6
	fa = bY
	goto P
cd:
	switch base.I32_wrap_i64(hV) - 1 {
	case 0:
		goto ck
	case 1:
		goto cl
	case 2:
		goto cm
	default:
	}
	hW = hU ^ 7237128888997146477
	a5 = 13
	hX = hW + (hT ^ 8317987319222330741)
	hY = base.I64_rotl(hW, a5) ^ hX
	hZ = d & 4294967295
	h0 = hZ ^ hU ^ 8387220255154660723
	h1 = h0 + (hT ^ 7816392313619706465)
	h2 = hY + h1
	w = 32
	a6 = 16
	h3 = h1 ^ base.I64_rotl(h0, a6)
	a7 = 21
	h4 = h3 + base.I64_rotl(hX, w)
	h5 = base.I64_rotl(h3, a7) ^ h4
	h6 = base.I64_rotl(h2, w) ^ 255 + h5
	h7 = h6 ^ base.I64_rotl(h5, a6)
	a8 = 17
	h8 = h2 ^ base.I64_rotl(hY, a8)
	h9 = h8 + (h4 ^ hZ)
	ia = h7 + base.I64_rotl(h9, w)
	ib = base.I64_rotl(h7, a7) ^ ia
	ic = base.I64_rotl(h8, a5) ^ h9
	id = h6 + ic
	ie = ib + base.I64_rotl(id, w)
	ig = id ^ base.I64_rotl(ic, a8)
	ih = ig + ia
	ii = base.I64_rotl(ig, a5) ^ ih
	ij = ie + ii
	ik = ij ^ base.I64_rotl(ii, a8)
	il = base.I64_rotl(ib, a6) ^ ie
	im = il + base.I64_rotl(ih, w)
	in = base.I64_rotl(ik, a5) ^ (ik + im)
	io = base.I64_rotl(il, a7) ^ im
	ip = io + base.I64_rotl(ij, w)
	iq = ip + in
	ad = base.I32_wrap_i64(base.I64_rotl(in, a8) ^ int64(uint64(iq)>>(uint(w)%64)) ^ base.I64_rotl(base.I64_rotl(io, a6)^ip, a7) ^ iq)
	goto o
ck:
	bV = base.I32_wrap_i64(d)
	kL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bV)))))
	if kL&1 != 0 {
		goto cn
	}
	ab = bV
co:
	kN = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uint32(eW) < 3 {
		goto cp
	}
	bW = kN
cq:
	if bW != 0 {
		goto cr
	}
	ac = 4
cs:
	eX = 0
	H = eW << 2
	if H == eX {
		aJ = bU
		I = eX
		goto N
	}
	eY = int32(uint32(H-1) >> 2)
	if eY == 0 {
		goto ct
	}
	eZ = 1
	e0 = eY + eZ
	bX = 0
	e1 = bU
	e2 = e0 & 2147483646
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = bX + ac
	kO = *(*int32)(unsafe.Add(a, uint32(e3+4)))
	kP = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = 5
	e5 = -1640531527
	bY = (kO ^ base.I32_rotl((kP^base.I32_rotl(e1, e4))*e5, e4)) * e5
	e6 = bX + 8
	e7 = e2 - 2
	if e7 != 0 {
		bX = e6
		e1 = bY
		e2 = e7
		goto cu
	}
	goto cj
cm:
	kK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d))+8))
	ad = kK
	goto o
cl:
	eT = base.I32_wrap_i64(d)
	kI = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = 192
	if kI&eU == eU {
		goto cv
	}
	eV = 20
cw:
	kJ = *(*int32)(unsafe.Add(a, uint32(eT+eV)))
	ad = kJ
	goto o
cv:
	eV = 28
	goto cw
cn:
	kM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bV)))))
	ab = kM & -8
	goto co
cp:
	bW = ab + 8
	goto cq
cr:
	ac = bW
	goto cs
ct:
	e9 = 0
	fa = bU
	goto P
cg:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(I+ac))))
	bZ = fd
	b0 = (kR ^ base.I32_rotl(aJ, int32(5))) * -1640531527
	goto ch
ce:
	if 18446743528248705024 <= uint64(d) {
		goto cx
	}
	fn = 0
cy:
	aL = base.I32_wrap_i64(d)
	fo = aL + 8
	o = fm
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int64)(unsafe.Add(a, uint32(o)))
	if ar == d {
		j = o
		goto i
	}
	if 18446743528248705024 <= uint64(ar) {
		goto cA
	}
	fp = 0
cB:
	if base.B2i32(fp != fn)|base.B2i32(ar&-4294967296 != -493921239040) != 0 {
		goto p
	}
	ae = base.I32_wrap_i64(ar)
	if ae == aL {
		j = o
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if J != kW {
		goto p
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aL)))
	kY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if (kX^kY)&8 != 0 {
		goto p
	}
	if J == 0 {
		j = o
		goto i
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	k0 = base.B2i32(uint32(J) < 3)
	if uint32(J) < 3 {
		goto cC
	}
	b3 = kZ
cD:
	if b3 != 0 {
		goto cE
	}
	fq = 4
cF:
	k1 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if uint32(J) < 3 {
		goto cG
	}
	b4 = k1
cH:
	if b4 != 0 {
		goto cI
	}
	fr = 4
cJ:
	b5 = fq
	b6 = fr
	fs = J
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	k3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if k2 != k3 {
		goto p
	}
	ft = 4
	fu = fs - 1
	if fu != 0 {
		b5 = b5 + ft
		b6 = b6 + ft
		fs = fu
		goto cK
	}
	j = o
	goto i
cx:
	fn = base.I32_wrap_i64(int64(uint64(d)>>32)) & 15
	goto cy
p:
	fv = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if fv != 0 {
		o = fv
		goto cz
	}
	goto cf
cA:
	fp = base.I32_wrap_i64(int64(uint64(ar)>>32)) & 15
	goto cB
cC:
	b3 = ae + 8
	goto cD
cE:
	fq = b3
	goto cF
cG:
	b4 = fo
	goto cH
cI:
	fr = b4
	goto cJ
q:
	fE = 0
	m.StepsLeft = b - 1
	fF = Fn3408(m, k7+996, 144, base.B2i32(fx != fE), fE)
	a = m.M
	b = m.StepsLeft
	if fF != 0 {
		p = fF
		goto ab
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	fG = 0
	goto ac
Z:
	m.StepsLeft = b - 1
	la = Fn3680(m, L)
	a = m.M
	b = m.StepsLeft
	if la != 99 {
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(L)))
	fB = fA + 144
	lb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(lb) < uint32(fB) {
		goto q
	}
	fC = fA
	fD = fB
	goto aa
af:
	ll = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+68))
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln+172)))
	if lm != lo {
		q = j
		goto d
	}
	goto ag
A:
	lE = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = (int32(uint32(lE)>>3)&1 ^ base.I32_rotl(cf, int32(5))) * -1640531527
	goto n
Q:
	if uint32(N) <= uint32(O) {
		cf = aO
		goto A
	}
	f1 = 1
	f2 = O + f1
	if O&f1 != 0 {
		goto cL
	}
	cd = O
	ce = aO
cM:
	if f2 == N {
		cf = ce
		goto A
	}
	aP = cd + ah
	f3 = ce
	f4 = cd - N
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(aP+1))))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	f5 = 5
	f6 = -1640531527
	f7 = (lC ^ base.I32_rotl((lD^base.I32_rotl(f3, f5))*f6, f5)) * f6
	f8 = 2
	f9 = f4 + f8
	if f9 != 0 {
		aP = aP + f8
		f3 = f7
		f4 = f9
		goto cN
	}
	cf = f7
	goto A
R:
	aO = f0
	O = (N-1)&-4 + 4
	goto Q
S:
	lA = *(*int32)(unsafe.Add(a, uint32(fY+ah)))
	f0 = (lA ^ base.I32_rotl(fZ, int32(5))) * -1640531527
	goto R
cO:
	if fP&fO == 0 {
		f0 = cc
		goto R
	}
	fY = fV
	fZ = cc
	goto S
cc:
	switch base.I32_wrap_i64(iA) - 1 {
	case 0:
		goto cP
	case 1:
		goto cQ
	case 2:
		goto cR
	default:
	}
	iB = iz ^ 7237128888997146477
	a9 = 13
	iC = iB + (iy ^ 8317987319222330741)
	iD = base.I64_rotl(iB, a9) ^ iC
	iE = d & 4294967295
	iF = iE ^ iz ^ 8387220255154660723
	iG = iF + (iy ^ 7816392313619706465)
	iH = iD + iG
	x = 32
	ba = 16
	iI = iG ^ base.I64_rotl(iF, ba)
	bb = 21
	iJ = iI + base.I64_rotl(iC, x)
	iK = base.I64_rotl(iI, bb) ^ iJ
	iL = base.I64_rotl(iH, x) ^ 255 + iK
	iM = iL ^ base.I64_rotl(iK, ba)
	bc = 17
	iN = iH ^ base.I64_rotl(iD, bc)
	iO = iN + (iJ ^ iE)
	iP = iM + base.I64_rotl(iO, x)
	iQ = base.I64_rotl(iM, bb) ^ iP
	iR = base.I64_rotl(iN, a9) ^ iO
	iS = iL + iR
	iT = iQ + base.I64_rotl(iS, x)
	iU = iS ^ base.I64_rotl(iR, bc)
	iV = iU + iP
	iW = base.I64_rotl(iU, a9) ^ iV
	iX = iT + iW
	iY = iX ^ base.I64_rotl(iW, bc)
	iZ = base.I64_rotl(iQ, ba) ^ iT
	i0 = iZ + base.I64_rotl(iV, x)
	i1 = base.I64_rotl(iY, a9) ^ (iY + i0)
	i2 = base.I64_rotl(iZ, bb) ^ i0
	i3 = i2 + base.I64_rotl(iX, x)
	i4 = i3 + i1
	ai = base.I32_wrap_i64(base.I64_rotl(i1, bc) ^ int64(uint64(i4)>>(uint(x)%64)) ^ base.I64_rotl(base.I64_rotl(i2, ba)^i3, bb) ^ i4)
	goto n
cP:
	b9 = base.I32_wrap_i64(d)
	lv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b9)))))
	if lv&1 != 0 {
		goto cS
	}
	ag = b9
cT:
	lx = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if uint32(fL) < 3 {
		goto cU
	}
	ca = lx
cV:
	if ca != 0 {
		goto cW
	}
	ah = 4
cX:
	fM = 0
	N = fL << 2
	if N == fM {
		aO = b8
		O = fM
		goto Q
	}
	fN = int32(uint32(N-1) >> 2)
	if fN == 0 {
		goto cY
	}
	fO = 1
	fP = fN + fO
	cb = 0
	fQ = b8
	fR = fP & 2147483646
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = cb + ah
	ly = *(*int32)(unsafe.Add(a, uint32(fS+4)))
	lz = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = 5
	fU = -1640531527
	cc = (ly ^ base.I32_rotl((lz^base.I32_rotl(fQ, fT))*fU, fT)) * fU
	fV = cb + 8
	fW = fR - 2
	if fW != 0 {
		cb = fV
		fQ = cc
		fR = fW
		goto cZ
	}
	goto cO
cR:
	lu = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(d))+8))
	ai = lu
	goto n
cQ:
	fI = base.I32_wrap_i64(d)
	ls = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = 192
	if ls&fJ == fJ {
		goto c0
	}
	fK = 20
c1:
	lt = *(*int32)(unsafe.Add(a, uint32(fI+fK)))
	ai = lt
	goto n
c0:
	fK = 28
	goto c1
cS:
	lw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b9)))))
	ag = lw & -8
	goto cT
cU:
	ca = ag + 8
	goto cV
cW:
	ah = ca
	goto cX
cY:
	fY = 0
	fZ = b8
	goto S
cL:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(O+ah))))
	cd = f2
	ce = (lB ^ base.I32_rotl(aO, int32(5))) * -1640531527
	goto cM
ah:
	lN = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+68))
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP+172)))
	if lO != lQ {
		goto g
	}
	goto ai
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+32))
	lU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ci)+8))))
	if lU == 0 {
		goto a
	}
	lV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(al)>>6)&16380-192)))))
	if int32(uint32(lV)>>(uint(int32(uint32(al)>>3))%32))&1 != 0 {
		cj = P
		goto T
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+16)))
	if lW == 1 {
		goto c2
	}
c3:
	l6 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(al&-4096)+4)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, l6, al, l8)
	a = m.M
	b = m.StepsLeft
	ja = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if uint64(ja) < 18446743571198377984 {
		goto a
	}
	cj = base.I32_wrap_i64(ja) & -1048576
T:
	gf = *(*int32)(unsafe.Add(a, uint32(cj)))
	if gf == 0 {
		goto a
	}
	g = gf
	goto al
c2:
	lX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+68))
	lZ = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(lZ+172)))
	if lY != l5 {
		cj = P
		goto T
	}
	goto c3
am:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	goto a
an:
	aR = gg
	goto ao
ap:
	gn = int32(1) << (uint(gm) % 32)
	goto aq
U:
	if uint32(cp) < 2 {
		goto a
	}
	if cp&1 != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
c5:
	mf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gA = 1
	gB = mf - gA
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gB
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	mh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if mh != 0 {
		goto c6
	}
	aS = 0
c7:
	if base.B2i32(uint32(aS) < 5)|base.B2i32(uint32(int32(uint32(aS)>>2)) < uint32(gB)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mi = Fn1135(m, g, int32(uint32(aS)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ar:
	mc = *(*int32)(unsafe.Add(a, uint32(gk+gp)))
	if mc == ck {
		cp = cl
		cq = gl
		goto U
	}
	goto as
au:
	md = *(*int32)(unsafe.Add(a, uint32(gp+co<<2)))
	if md == ck {
		cp = cn
		cq = gv
		goto U
	}
	goto av
c4:
	gz = 1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gz
	me = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = me + gz
	goto c5
c6:
	aS = gA << (uint(32-mg) % 32)
	goto c7
aw:
	mn = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+68))
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp+172)))
	if mo != mq {
		goto h
	}
	goto B
	goto B
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var br, b, k, bs, bt, bu, al, bv, bw, bx, x, by, bz, bA, bB, bC int32
	var bD, am, bE, bF, bG, bH, an, r, bI, bJ, bK, ao, bL, bM, bN, C int32
	var L, bO, bP, N, bQ, O, bR, ap, bS, bT, bU, bV, bW, P, aq, y int32
	var bX, bY, ar, as, at, bZ, D, au, Q, R, b0, b1, b2, b3, s, E int32
	var b4, av, b5, b6, b7, b8, aw, b9, ca, cb, ax, cc, cd, S, T, U int32
	var ay, ce, V, cf, az, cg, ch, ci, aA, cj, ck, z, cl, cm, cn, A int32
	var co, aB, cp, aC, cq, cr, cs, aD, aE, t, W, ct, cu, X, cv, Y int32
	var cw, aF, cx, cy, cz, cA, cB, Z, aG, cC, cD, cE, aH, aI, aJ, cF int32
	var cG, cH, aK, aL, cI, cJ, aM, cK, cL, cM, cN, cO, cP, l, aN, aa int32
	var aO, cQ, e, cR, aP, cS, cT, cU, aQ, cV, f, cW, cX, aR, aS, cY int32
	var ab, aT, g, cZ, aU, u, c0, c1, c2, c3, aV, c4, c5, c6, c7, c8 int32
	var aW, aX, aY, aZ, n, c9, da, db, dc, dd, de, df, dg, F, ac, dh int32
	var di, a0, j, d, ad, dj, a1, dk, dl, a2, B, dm, dn, a3, do, a4 int32
	var dp, dq, dr, a5, G, q, h, ds, dt, du, a6, ae, H, a7, a8, a9 int32
	var af, ag, dv, ba, dw, dx, dy, bb, bc, dz, dA, o, bd, be, I, dB int32
	var dC, dD, bf, dE, dF, dG, dH, bg, dI, dJ, dK, p, bh, J, dL, dM int32
	var dN, dO, bi, bj, bk, dP, dQ, dR, bl, dS, ah, i, dT, bm, bn, bo int32
	var v, dU, dV, bp, dW, dX, w, dY, dZ, ai, d0, d1, d2 int32
	var K, aj, d3, d4, ak, bq, d5, d6, d7 int64
	_, _, _, _ = bw, bz, cZ, d0
	br = m.G0
	b = br - 208
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	if k != 0 {
		goto v
	}
w:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	am = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aj = K & -4294967296
	if aj != -532575944704 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[2])))
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(bH)+1340)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d4 | -489626271744
	w = 1
e:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ
	ai = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ai != 0 {
		goto y
	}
z:
	m.G0 = b + 208
	m.StepsLeft = c
	return w
v:
	bs = 8506469
	bt = 8493908
	bu = b + 180
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(bv) <= uint32(al) {
		goto A
	}
B:
	bw = 4
	bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+4))))
	x = bx + al*40
	by = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x))), uint32(bs))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x)+4)), uint32(bt))
	bz = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x)+8)), uint32(bu))
	bA = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x)+32)), uint32(bA))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x)+24)), uint32(by))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+8))))
	bC = bB + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k)+8)), uint32(bC))
	goto w
A:
	m.StepsLeft = c - 1
	Fn5250(m, k)
	a = m.M
	c = m.StepsLeft
	goto B
m:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l0 + 24
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+4)))
	if b2&48 == R {
		goto C
	}
	aB = Q
D:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 136
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = -523986010112
	aC = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[3])))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+36))
	aD = cs | 4
	aE = b + 144
	t = aB
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if ct&16 == 0 {
		goto i
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if cu&8 != 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	cv = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if Y == 0 {
		Z = X
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if cw == 0 {
		Z = X
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if aF == 0 {
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	cz = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, cy, aD, t)
	a = m.M
	c = m.StepsLeft
	if cz != 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	Z = cB
n:
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aG != 0 {
		t = aG
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = -523986010112
F:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aN == 0 {
		goto G
	}
	aS = aN
H:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aS) | -489626271744
	v = 1
f:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV
	bp = v
I:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	w = bp
	goto e
J:
	au = base.I32_wrap_i64(K)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	Q = au
	goto m
K:
	if 18446743528248705024 <= uint64(K) {
		goto L
	}
	an = 0
M:
	switch an {
	case 0, 2:
		goto N
	default:
	case 8:
		goto O
	case 13:
		goto P
	case 14:
		r = 10
		goto g
	case 15:
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if aj == -498216206336 {
		goto J
	}
	if aj != -523986010112 {
		goto K
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[2])))
	d3 = int64(*(*uint32)(unsafe.Add(a, uint32(bF)+1364)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d3 | -489626271744
	w = 1
	goto e
g:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+56)))
	ao = *(*int32)(unsafe.Add(a, uint32(bK+r<<3)+4))
	if ao == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[3])))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+36))
	C = ao
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if bO&16 == 0 {
		goto d
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bP&8 != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if O == 0 {
		P = N
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if bR == 0 {
		P = N
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ap == 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[2])))
	m.StepsLeft = c - 1
	bU = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, bT, bN|4, C)
	a = m.M
	c = m.StepsLeft
	if bU != 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	P = bW
o:
	aq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aq != 0 {
		C = aq
		goto R
	}
	switch r - 5 {
	case 0:
		goto S
	default:
	case 4:
		goto T
	case 5:
		y = 1356
		goto h
	case 35:
		goto U
	case 41:
		goto V
	}
d:
	as = l2 + 8
	ak = *(*int64)(unsafe.Add(a, uint32(as)))
	bq = ak & -4294967296
	if bq == -498216206336 {
		goto W
	}
	if ak&-17179869184 == -532575944704 {
		goto X
	}
	m.StepsLeft = c - 1
	bZ = Fn6871(m, l0, as)
	a = m.M
	c = m.StepsLeft
	D = bZ
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	if D != 0 {
		Q = D
		goto m
	}
	w = 0
	goto e
N:
	r = 9
	goto g
P:
	r = 40
	goto g
Q:
	r = 46
	goto g
O:
	r = 5
	goto g
L:
	an = base.I32_wrap_i64(int64(uint64(K)>>32)) & 15
	goto M
h:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[2])))
	ar = *(*int32)(unsafe.Add(a, uint32(bY+y)))
	if ar == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ar) | -489626271744
	w = 1
	goto e
U:
	y = 1320
	goto h
V:
	y = 1360
	goto h
S:
	y = 1324
	goto h
T:
	y = 1344
	goto h
W:
	D = base.I32_wrap_i64(ak)
	goto Y
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if bq == -532575944704 {
		goto Z
	}
	at = 8529440
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	w = 0
	goto e
Z:
	at = 8480040
	goto aa
C:
	b3 = m.G0
	s = b3 - 16
	m.G0 = s
	E = b + 176
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	av = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(av)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if b6 != 25358736 {
		goto ab
	}
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[2])))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+1316))
	A = cb
l:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = A
	if A == 0 {
		bp = R
		goto I
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aB = co
	goto D
p:
	ax = 0
	m.StepsLeft = c - 1
	cc = Fn1120(m, l0, E, s+8)
	a = m.M
	c = m.StepsLeft
	if cc == ax {
		A = ax
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	S = cd - 2
	if base.B2i32(uint32(S) <= 13)&(int32(base.Ui32(int32(12367))>>(uint(S)%32))&1) == 0 {
		goto ad
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[4])))
	z = ck
j:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[2])))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+z)))
	A = cn
	goto l
ab:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if b7&48 != 0 {
		goto p
	}
	m.StepsLeft = c - 1
	b8 = Fn5065(m, l0, E, s+12)
	a = m.M
	c = m.StepsLeft
	if b8 != 0 {
		goto ae
	}
af:
	A = 0
	goto l
ag:
	if aw != 0 {
		goto p
	}
	goto ac
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aw != 2 {
		goto ag
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 469, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto af
ad:
	T = 1336
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	V = *(*int32)(unsafe.Add(a, uint32(ce)))
	if base.B2i32(V == 25515568)|base.B2i32(V == 25515592) != 0 {
		z = T
		goto j
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if cf&48 == 0 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aA == 0 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if cj != 0 {
		z = T
		goto j
	}
q:
	z = 1348
	goto j
ah:
	az = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(az)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+132))
	m.StepsLeft = c - 1
	ci = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, az, U)
	a = m.M
	c = m.StepsLeft
	if ci == 0 {
		goto q
	}
	z = T
	goto j
ai:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(cY)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25954156
	ab = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 | aT
	g = b + 16
	cZ = 8628278
	aU = b + 20
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if c0 == aT {
		goto aj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(c6-u) <= 7 {
		goto ak
	}
	aW = u
al:
	aX = aW + 8
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aX
	if uint32(u) <= uint32(aX) {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = am
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cC
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+176)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d5 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aD
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cE
	aH = b + 192
	aI = b + 24
	aJ = b + 204
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aK = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	if aK == 0 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if aL == 0 {
		goto r
	}
	m.StepsLeft = c - 1
	cI = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aJ, aI, aH, aE)
	a = m.M
	c = m.StepsLeft
	aM = cI
an:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	l = 0
	if aM == l {
		v = l
		goto f
	}
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	if d6<<32 == -489626271744 {
		goto ai
	}
	goto F
r:
	m.StepsLeft = c - 1
	cJ = Fn6978(m, l0, aJ, aI, aH, aE)
	a = m.M
	c = m.StepsLeft
	aM = cJ
	goto an
G:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	e = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if e == 25377512 {
		f = 1348
		goto a
	}
	if e == 25358736 {
		goto ao
	}
	if base.B2i32(e == 25515568)|base.B2i32(e == 25515592) != 0 {
		f = 1336
		goto a
	}
	if e == 25380952 {
		goto ap
	}
	if e == 25377272 {
		goto aq
	}
	if e == 25358648 {
		goto ar
	}
	if e == 25361976 {
		goto as
	}
	if e == 25457472 {
		goto at
	}
	if base.B2i32(e == 25454128)|base.B2i32(e == 25454104) != 0 {
		f = 1312
		goto a
	}
	if base.B2i32(uint32(e) < 25511696)|base.B2i32(25512032 <= uint32(e)) == 0 {
		goto au
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if cR&48 == 0 {
		goto av
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aQ == 0 {
		goto s
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aQ)+28))
	if cV != 0 {
		f = 1336
		goto a
	}
s:
	f = 1348
a:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[2])))
	aR = *(*int32)(unsafe.Add(a, uint32(cX+f)))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aR
	aS = aR
	goto H
ao:
	f = 1316
	goto a
ap:
	f = 1356
	goto a
aq:
	f = 1344
	goto a
ar:
	f = 1324
	goto a
as:
	f = 1328
	goto a
at:
	f = 1352
	goto a
au:
	f = 1332
	goto a
av:
	aP = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(aP)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+132))
	m.StepsLeft = c - 1
	cU = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, aP, aa)
	a = m.M
	c = m.StepsLeft
	if cU == 0 {
		goto s
	}
	f = 1336
	goto a
b:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch dT - 1 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
		v = i
		goto f
	}
k:
	if F == 0 {
		i = l
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if dh&16 == 0 {
		goto ay
	}
	j = ac
az:
	d = b + 16
	ad = b + 20
	dj = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if dj != 1 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1&1024 != 0 {
		goto aA
	}
	m.StepsLeft = c - 1
	dq = Fn5134(m, d)
	a = m.M
	c = m.StepsLeft
	if dq != 0 {
		goto t
	}
	o = 0
c:
	if o == 0 {
		i = l
		goto b
	}
	bd = b + 20
	be = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dB == 1 {
		goto aB
	}
	if I == be {
		goto aC
	}
	bg = I
aD:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dJ = 93
	*(*uint16)(unsafe.Add(a, uint32(dI+bg<<1))) = uint16(dJ)
aE:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dK + 1
	p = b + 16
	bh = *(*int32)(unsafe.Add(a, uint32(p)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+112)))
	if bh == J {
		goto aF
	}
	bi = bh - J
	bj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if dP == 1 {
		goto aG
	}
	m.StepsLeft = c - 1
	dR = Fn6721(m, bk, bj+J<<1, bi)
	a = m.M
	c = m.StepsLeft
	bl = dR
aH:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+112)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dS
	ah = bl
aI:
	if ah == 0 {
		i = l
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(ah) | -489626271744
	i = 1
	goto b
aj:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(c1) < uint32(u+8) {
		goto aJ
	}
	aV = u
aK:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d7 = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(aV+c4))) = d7
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c5 + 8
	F = 1
	goto k
aJ:
	m.StepsLeft = c - 1
	c2 = Fn1105(m, aU, 8)
	a = m.M
	c = m.StepsLeft
	if c2 != 0 {
		c3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
		aV = c3
		goto aK
	}
	F = 0
	goto k
ak:
	m.StepsLeft = c - 1
	c7 = Fn1106(m, aU, 8)
	a = m.M
	c = m.StepsLeft
	if c7 != 0 {
		c8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
		aW = c8
		goto al
	}
	F = 0
	goto k
am:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aY != 0 {
		goto aL
	}
	aZ = 2
aM:
	n = u<<1 + aZ
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(c9)
	da = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(da)
	db = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(db)
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(dc)
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(dd)
	de = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(de)
	df = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(df)
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(n)+14)) = uint16(dg)
	F = 1
	goto k
aL:
	aZ = aY
	goto aM
ay:
	di = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	a0 = Fn5955(m, ac, di)
	a = m.M
	c = m.StepsLeft
	if a0 == 0 {
		i = l
		goto b
	}
	j = a0
	goto az
t:
	dr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a5&64 != 0 {
		goto aN
	}
	G = dr
aO:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a5&1024 != 0 {
		goto aP
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(dw) < uint32(h+q) {
		goto aQ
	}
	bb = q
aR:
	bc = h << 1
	if bc != 0 {
		goto aS
	}
aT:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dA + h
aU:
	o = 1
	goto c
aA:
	dk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(dl) < uint32(a2+B) {
		goto aV
	}
	a3 = a2
aW:
	if B != 0 {
		goto aX
	}
aY:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dp + B
	o = 1
	goto c
aV:
	m.StepsLeft = c - 1
	dm = Fn1105(m, ad, B)
	a = m.M
	c = m.StepsLeft
	if dm != 0 {
		dn = *(*int32)(unsafe.Add(a, uint32(d)+16))
		a3 = dn
		goto aW
	}
	o = 0
	goto c
aX:
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a1&64 != 0 {
		goto aZ
	}
	a4 = dk
a0:
	base.MemoryCopy(m, do+a3, a4, B)
	goto aY
aZ:
	a4 = j + 8
	goto a0
aN:
	G = j + 8
	goto aO
a1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ds-q) < uint32(h) {
		goto a2
	}
	a6 = q
a3:
	ae = a6 + h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	if uint32(ae) < uint32(q) {
		goto a1
	}
	if G != 0 {
		goto a4
	}
	H = 1
a5:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a7 != 0 {
		goto a6
	}
	a8 = 2
a7:
	a9 = q<<1 + a8
	if uint32(h) <= 15 {
		goto a8
	}
	m.StepsLeft = c - 1
	Fn315(m, H, h, a9, ae-q)
	a = m.M
	c = m.StepsLeft
	o = 1
	goto c
a2:
	m.StepsLeft = c - 1
	dt = Fn1106(m, ad, h)
	a = m.M
	c = m.StepsLeft
	if dt != 0 {
		du = *(*int32)(unsafe.Add(a, uint32(d)+16))
		a6 = du
		goto a3
	}
	o = 0
	goto c
a4:
	H = G
	goto a5
a6:
	a8 = a7
	goto a7
a8:
	if h == 0 {
		goto a9
	}
	af = a9
	ag = H
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(dv)
	ba = ag + 1
	if uint32(ba) < uint32(H+h) {
		af = af + 2
		ag = ba
		goto ba
	}
	goto aU
a9:
	o = 1
	goto c
aQ:
	m.StepsLeft = c - 1
	dx = Fn1106(m, ad, h)
	a = m.M
	c = m.StepsLeft
	if dx != 0 {
		dy = *(*int32)(unsafe.Add(a, uint32(d)+16))
		bb = dy
		goto aR
	}
	o = 0
	goto c
aS:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, dz+bb<<1, G, bc)
	goto aT
aB:
	if I == be {
		goto bb
	}
	bf = I
bc:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dF = 93
	*(*uint8)(unsafe.Add(a, uint32(bf+dE))) = uint8(dF)
	goto aE
bb:
	m.StepsLeft = c - 1
	dC = Fn1105(m, bd, 1)
	a = m.M
	c = m.StepsLeft
	if dC == 0 {
		i = l
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bf = dD
	goto bc
aC:
	m.StepsLeft = c - 1
	dG = Fn1106(m, bd, 1)
	a = m.M
	c = m.StepsLeft
	if dG == 0 {
		i = l
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bg = dH
	goto aD
aF:
	dL = *(*int32)(unsafe.Add(a, uint32(p)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+112))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[2])))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+448))
	ah = dO
	goto aI
aG:
	m.StepsLeft = c - 1
	dQ = Fn6720(m, bk, J+bj, bi)
	a = m.M
	c = m.StepsLeft
	bl = dQ
	goto aH
u:
	m.StepsLeft = c - 1
	Fn1062(m, bo)
	a = m.M
	c = m.StepsLeft
	v = i
	goto f
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bn == ab {
		v = i
		goto f
	}
	bo = bn
	goto u
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bm != ab {
		bo = bm
		goto u
	}
	v = i
	goto f
y:
	d0 = 8
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	d2 = d1 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ai)+8)), uint32(d2))
	goto z
}
func Fn1828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, bl, b, ap, bm, bn, v, J, aq, ar, w, f, k, bo, as, x int32
	var at, bp, bq, br, au, bs, bt, bu, bv, av, bw, bx, y, by, K, aw int32
	var ax, bz, z, e, L, A, ay, B, az, N, C, aA, bA, bB, bC, bD int32
	var bE, bF, aB, aC, bG, bH, bI, bJ, bK, aD, bL, bM, bN, aE, aF, bO int32
	var bP, bQ, bR, bS, bT, bU, aG, bV, aH, aI, aJ, aK, O, bW, o, P int32
	var aL, aM, Q, D, aN, R, bX, S, l, bY, aO, bZ, b0, T, U, b1 int32
	var V, b2, b3, b4, b5, b6, b7, b8, E, W, b9, X, Y, aP, p, q int32
	var aQ, aR, Z, aa, ca, cb, cc, cd, ce, cf, cg, ch, F, ab, ci, cj int32
	var aS, ac, ad, r, s, ae, aT, aU, ck, aV, aW, aX, af, t, cl, aY int32
	var cm, ag, cn, aZ, co, cp, cq, a0, cr, cs, ct, a1, ah, a2, a3, n int32
	var ai, G, a4, a5, cu, a6, cv, a7, cw, cx, cy, cz, a8, a9, cA, cB int32
	var ba, cC, bb, cD, cE, bc, bd, cF, H, cG, d, h, i, cH, cI, be int32
	var cJ, cK, bf, cL, cM, cN, cO, cP, cQ, cR, cS, g, bg, bh, cT, cU int32
	var bi, cV, cW, aj, ak, al, am, an, cX, I, cY int32
	var ao, bj, u, bk, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	j = 0
	bl = m.G0
	b = bl - 336
	m.G0 = b
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	bj = ao & -4294967296
	if bj == -498216206336 {
		goto u
	}
	if ao&-17179869184 == -532575944704 {
		goto v
	}
	m.StepsLeft = c - 1
	bn = Fn6871(m, l0, l2)
	a = m.M
	c = m.StepsLeft
	v = bn
w:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = v
	J = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = J
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = b + 220
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aq
	if v == 0 {
		aj = aq
		ak = b
		al = J
		am = j
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25358704
	w = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = w
	f = b + 188
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	k = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 276
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = v
	as = b + 248
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = w
	at = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 240518168576
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+323)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ar
	m.StepsLeft = c - 1
	bp = Fn6680(m, as, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = at
	bq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	br = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	au = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if au != 0 {
		goto x
	}
y:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	if bp != 0 {
		goto z
	}
	g = b
	bg = j
	bh = f
A:
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = 25358724
	cT = *(*int32)(unsafe.Add(a, uint32(g)+164))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+168))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	bi = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if bh != bi {
		goto B
	}
C:
	cV = *(*int32)(unsafe.Add(a, uint32(g)+220))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+224))
	aj = cW
	ak = g
	al = cV
	am = bg
k:
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	m.G0 = ak + 336
	m.StepsLeft = c
	return am
d:
	cX = m.G0
	I = cX - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(I))) = n
	m.StepsLeft = c - 1
	cY = Fn10873(m, 8584077, I)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cY
	base.Wasm_trap_unreachable()
	for {
	}
u:
	v = base.I32_wrap_i64(ao)
	goto w
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if bj == -532575944704 {
		goto D
	}
	ap = 8529440
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 220
	aj = bm
	ak = b
	al = l0 + 12
	am = j
	goto k
D:
	ap = 8480040
	goto E
x:
	m.StepsLeft = c - 1
	Fn1062(m, au)
	a = m.M
	c = m.StepsLeft
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0 + 48
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25377396
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358768
	bk = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = u
	av = 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 96 | av
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+72)))
	bx = bw & 64512
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(bx)
	y = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bk
	by = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25374772
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56 | av
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 252
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = w
	aw = b + 276
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 25358704
	ax = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ax == K {
		goto F
	}
	z = b + 228
	e = b + 24
	L = b + 48
	A = b + 72
	ay = b + 112
	B = b + 156
	az = b + 240
	N = K
	C = 0
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(aA) <= uint32(C) {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+N)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aB = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if aB != 0 {
		goto I
	}
J:
	m.StepsLeft = c - 1
	bG = Fn7007(m, l0, z, B, ay)
	a = m.M
	c = m.StepsLeft
	if bG != 0 {
		goto l
	}
a:
	d = b
	h = 0
	i = f
b:
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 25358724
	cH = *(*int32)(unsafe.Add(a, uint32(d)+252))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI
	be = *(*int32)(unsafe.Add(a, uint32(d)+264))
	if aw != be {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25374772
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bf != 24 {
		goto M
	}
N:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25358768
	cN = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 25377396
	cP = *(*int32)(unsafe.Add(a, uint32(d)+100))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+148))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+152))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	g = d
	bg = h
	bh = i
	goto A
F:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bz)
	d = b
	h = 1
	i = f
	goto b
H:
	cF = m.G0
	H = cF - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(H))) = C
	m.StepsLeft = c - 1
	cG = Fn10873(m, 8584077, H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = cG
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ah)
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a2 == ah {
		goto P
	}
	a3 = 0
	n = a3
	ai = ah
	G = a3
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = -1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(a4) <= uint32(n) {
		an = a4
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(a5) <= uint32(n) {
		an = a5
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = cu + ai
	cv = *(*int32)(unsafe.Add(a, uint32(b)+264))
	a7 = cv + G
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if a8 != 0 {
		goto R
	}
S:
	m.StepsLeft = c - 1
	cA = Fn7000(m, l0, l1, a7, a6, b+232)
	a = m.M
	c = m.StepsLeft
	if cA != 0 {
		goto m
	}
	goto a
l:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if bI == 0 {
		goto e
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if bJ&8 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = y
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bK
	aD = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = base.I64_extend_i32_u(aD) | -498216206336
	bL = *(*int32)(unsafe.Add(a, uint32(aD)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aE = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	if aE != 0 {
		goto T
	}
U:
	m.StepsLeft = c - 1
	bO = Fn6978(m, l0, z, az, B, L)
	a = m.M
	c = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bO != 0 {
		goto n
	}
	goto a
V:
	m.StepsLeft = c - 1
	bH = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, z, B, ay)
	a = m.M
	c = m.StepsLeft
	if bH == 0 {
		goto a
	}
	goto l
I:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if aC != 0 {
		goto V
	}
	goto J
e:
	a1 = C + 1
	if ax != a1 {
		N = N + 4
		C = a1
		goto G
	}
	goto O
n:
	m.StepsLeft = c - 1
	bU = Fn6841(m, l0, L, A)
	a = m.M
	c = m.StepsLeft
	if bU == 0 {
		d = b
		h = j
		i = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aG == bV {
		goto W
	}
	aY = aG
X:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = cm + aY*24
	c5 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = c7
	cn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cn + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	co = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aZ == co {
		goto Y
	}
	a0 = aZ
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+264))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(cr+a0<<2))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ct + 1
	goto e
aa:
	m.StepsLeft = c - 1
	bR = m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, z, az, B, L)
	a = m.M
	c = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bR == 0 {
		goto a
	}
	goto n
T:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF != 0 {
		goto aa
	}
	goto U
W:
	aH = 1
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aI == 24 {
		goto ab
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o == 0 {
		goto ac
	}
	if 44739242 < uint32(o) {
		goto ad
	}
	P = 1
	aL = o * 48
	aM = o
	Q = o<<(uint(P)%32) | base.B2i32(23 < uint32(P<<(uint(0-base.I32_clz(aL-P))%32)-aL))
ae:
	D = Q * 24
	m.StepsLeft = c - 1
	aN = Fn1061(m, D)
	a = m.M
	c = m.StepsLeft
	if aN != 0 {
		aS = aM
		ac = aI
		ad = aN
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R&1 != 0 {
		goto af
	}
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+73)) = uint8(bX)
	t = 0
c:
	if t == 0 {
		d = b
		h = j
		i = f
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aY = cl
	goto X
f:
	t = af
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aW
	af = 1
	goto f
o:
	if aS == 0 {
		goto ag
	}
	r = ad
	s = ac
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(r))) = c4
	ae = 24
	aT = s + ae
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aT) < uint32(aU+ck*ae) {
		r = r + ae
		s = aT
		goto ah
	}
	aV = aU
ai:
	m.StepsLeft = c - 1
	Fn1062(m, aV)
	a = m.M
	c = m.StepsLeft
	aW = ad
	aX = Q
	goto p
af:
	Z = 0
	aa = R & -2
	ca = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb+172)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+968))
	if ce != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3511(m, ca+832)
	a = m.M
	c = m.StepsLeft
	switch Z {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP != 0 {
		goto am
	}
an:
	aW = Y
	aX = aH
	goto p
ao:
	T = 0
	U = O & -2
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+112))
	V = 24
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+172)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+112))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+968))
	if b5 != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn3511(m, b1+832)
	a = m.M
	c = m.StepsLeft
	switch T {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aJ = 24
	m.StepsLeft = c - 1
	aK = Fn1061(m, aJ)
	a = m.M
	c = m.StepsLeft
	if aK != 0 {
		X = aJ
		Y = aK
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&1 != 0 {
		goto ao
	}
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(O)+73)) = uint8(bW)
	t = 0
	goto c
ad:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if S&1 != 0 {
		goto as
	}
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+74)) = uint8(b0)
	t = 0
	goto c
ac:
	aM = 0
	Q = aH
	goto ae
as:
	l = S & -2
	if l != 0 {
		goto at
	}
au:
	t = 0
	goto c
at:
	bY = *(*int32)(unsafe.Add(a, uint32(l)+160))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l)+160)) = bY + aO
	m.StepsLeft = c - 1
	Fn1069(m, l, 129, 0)
	a = m.M
	c = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+160))
	*(*int32)(unsafe.Add(a, uint32(l)+160)) = bZ - aO
	goto au
av:
	if W == 0 {
		af = T
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	X = b9
	Y = W
	goto q
r:
	goto av
h:
	W = 0
	goto r
i:
	if E != 0 {
		W = E
		goto r
	}
	if U == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn6684(m, U)
	a = m.M
	c = m.StepsLeft
	goto h
ap:
	m.StepsLeft = c - 1
	b8 = Fn1061(m, V)
	a = m.M
	c = m.StepsLeft
	E = b8
	goto i
ar:
	m.StepsLeft = c - 1
	b7 = Fn1064(m, T, V)
	a = m.M
	c = m.StepsLeft
	E = b7
	goto i
aq:
	m.StepsLeft = c - 1
	b6 = Fn1063(m, V, 1)
	a = m.M
	c = m.StepsLeft
	E = b6
	goto i
am:
	p = Y
	q = X
aw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(p))) = c1
	aQ = 24
	aR = q + aQ
	if uint32(aR) < uint32(X+aP*24) {
		p = p + aQ
		q = aR
		goto aw
	}
	goto an
ax:
	if ab == 0 {
		af = Z
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = ci
	ac = cj
	ad = ab
	goto o
s:
	goto ax
g:
	ab = 0
	goto s
j:
	if F != 0 {
		ab = F
		goto s
	}
	if aa == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn6684(m, aa)
	a = m.M
	c = m.StepsLeft
	goto g
aj:
	m.StepsLeft = c - 1
	ch = Fn1061(m, D)
	a = m.M
	c = m.StepsLeft
	F = ch
	goto j
al:
	m.StepsLeft = c - 1
	cg = Fn1064(m, Z, D)
	a = m.M
	c = m.StepsLeft
	F = cg
	goto j
ak:
	m.StepsLeft = c - 1
	cf = Fn1063(m, D, 1)
	a = m.M
	c = m.StepsLeft
	F = cf
	goto j
ag:
	aV = ac
	goto ai
Y:
	m.StepsLeft = c - 1
	cp = Fn1084(m, b+260, 1)
	a = m.M
	c = m.StepsLeft
	if cp == 0 {
		d = b
		h = j
		i = f
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	a0 = cq
	goto Z
P:
	d = b
	h = 1
	i = f
	goto b
ay:
	d = b
	h = bc
	i = f
	goto b
m:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ba == 0 {
		goto t
	}
	if ba == 645 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if uint32(bb) <= uint32(n) {
		an = bb
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+264))
	m.StepsLeft = c - 1
	cE = Fn1070(m, b+232, l0, l1, cD+G)
	a = m.M
	c = m.StepsLeft
	if cE == 0 {
		goto a
	}
t:
	bc = 1
	bd = n + bc
	if a2 != bd {
		n = bd
		ai = ai + 24
		G = G + 4
		goto Q
	}
	goto ay
aA:
	m.StepsLeft = c - 1
	cB = m.T0[a9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a7, a6, b+232)
	a = m.M
	c = m.StepsLeft
	if cB == 0 {
		goto a
	}
	goto m
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if a9 != 0 {
		goto aA
	}
	goto S
az:
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(cC)
	goto t
K:
	m.StepsLeft = c - 1
	Fn1062(m, be)
	a = m.M
	c = m.StepsLeft
	goto L
M:
	m.StepsLeft = c - 1
	Fn1062(m, bf)
	a = m.M
	c = m.StepsLeft
	goto N
B:
	m.StepsLeft = c - 1
	Fn1062(m, bi)
	a = m.M
	c = m.StepsLeft
	goto C
}
func Fn2387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, ac, dB, dC, dD, be, dE, dF, t, dG, dH, dI, dJ, ad, dK int32
	var dL, dM, dN, dO, dP, ae, bf, af, bg, bh, ag, bi, u, dQ, dR, dS int32
	var dT, bj, ah, dU, dV, dW, dX, dY, bk, dZ, d0, d1, d2, d3, d4, j int32
	var ai, d5, bl, e, o, aj, ak, bm, v, K, d6, al, d7, d8, d9, ea int32
	var eb, ec, ed, ee, ef, eg, bn, w, L, eh, am, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, bo, bp, bq, es, et, eu, br, bs, ev, h, ew int32
	var bt, bu, bv, ex, ey, ez, bw, eA, eB, eC, eD, bx, an, eE, x, by int32
	var bz, N, bA, O, ao, bB, bC, ap, eF, bD, bE, bF, bG, P, aq, ar int32
	var eG, bH, bI, bJ, bK, eH, as, at, bL, bM, bN, bO, Q, au, y, z int32
	var bP, bQ, bR, f, av, bS, A, bT, bU, eI, eJ, eK, bV, eL, eM, eN int32
	var eO, bW, aw, eP, B, bX, bY, R, bZ, S, ax, b0, b1, ay, eQ, b2 int32
	var b3, b4, b5, T, az, aA, eR, b6, b7, b8, b9, C, aB, eS, aC, eT int32
	var ca, cb, cc, cd, ce, aD, cf, aE, cg, D, ch, ci, U, aF, cj, ck int32
	var g, aG, cl, E, cm, cn, eU, eV, eW, co, eX, eY, eZ, e0, cp, aH int32
	var e1, F, cq, cr, V, cs, W, aI, ct, cu, aJ, e2, cv, cw, cx, cy int32
	var X, aK, aL, e3, cz, cA, cB, cC, G, aM, e4, aN, e5, cD, cE, aO int32
	var cF, aP, cG, i, k, cH, e6, e7, Y, e8, e9, fa, p, aQ, fb, fc int32
	var q, aR, fd, fe, ff, fg, fh, l, Z, fi, cI, fj, fk, fl, fm, fn int32
	var cJ, fo, cK, cL, cM, fp, fq, cN, fr, cO, cP, aS, aT, fs, n, ft int32
	var cQ, aU, cR, cS, cT, aV, fu, fv, cU, fw, fx, cV, fy, fz, fA, fB int32
	var cW, aW, fC, fD, fE, cX, fF, fG, fH, fI, H, aX, fJ, fK, fL, fM int32
	var aY, fN, aZ, fO, fP, fQ, cY, fR, fS, r, a0, cZ, c0, c1, c2, fT int32
	var c3, c4, c5, c6, fU, c7, c8, a1, fV, fW, c9, da, fX, fY, db, fZ int32
	var dc, dd, f0, f1, f2, f3, f4, s, de, df, f5, f6, f7, f8, dg, f9 int32
	var ga, gb, dh, di, dj, dk, a2, a3, a4, aa, gc, gd, ge, gf, dl int32
	var dm, a5, dn, a6, do, ab, a7, dp, dq, dr, ds, dt, gg, du, a8, I int64
	var dv, gh, dw, gi, gj, a9, J, dx, gk, dy, gl, gm, gn, gp, ba, bb int64
	var dz, dA, gq, bc, bd, gr int64
	_, _ = e9, fC
	d = m.G0
	c = d + -64
	m.G0 = c
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dm&-4294967296 == -498216206336 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8480827
	m.StepsLeft = b - 1
	Fn11038(m, l0, 704, c, 1)
	a = m.M
	b = m.StepsLeft
	dl = 0
G:
	m.G0 = c - -64
	m.StepsLeft = b
	return dl
H:
	be = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac
	a5 = *(*int64)(unsafe.Add(a, uint32(ac+32)))
	if a5&-4294967296 == -523986010112 {
		goto I
	}
	t = base.I32_wrap_i64(a5)
	dG = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if dG == 0 {
		goto J
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(t-8)))
	ad = dJ & 3
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + -32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dK
	if ad != 0 {
		goto L
	}
	dn = -498216206336
M:
	a6 = a5&4294967295 | dn
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a6
	if ad != 0 {
		ba = a6
		goto n
	}
	dL = *(*int32)(unsafe.Add(a, uint32(t)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+4)))
	if dO&16 == 0 {
		ba = a6
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -56
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -44
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	dP = *(*int32)(unsafe.Add(a, uint32(t)))
	ae = *(*int32)(unsafe.Add(a, uint32(dP&-1048576)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)+2328))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(ae)+2328)) = 0
	if bf != 0 {
		goto N
	}
O:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+580))
	m.StepsLeft = b - 1
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, d+-36)
	a = m.M
	b = m.StepsLeft
	if d1 != 0 {
		goto P
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	gp = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ba = gp
n:
	l = base.I32_wrap_i64(ba)
	Z = l & -1048576
	fi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fi != 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI)+8))))
	if fj != 0 {
		goto Q
	}
	cJ = Z - -64
	fo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ+int32(uint32(l)>>6)&16380-256)))))
	cK = int32(uint32(l) >> 3)
	if int32(uint32(fo)>>(uint(cK)%32))&1 != 0 {
		goto b
	}
	cL = 1
	cM = cK&131071 + cL
	fp = 0
	fq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ+int32(uint32(cM)>>3)&32764-256)))))
	if int32(uint32(fq)>>(uint(cM)%32))&cL == fp {
		goto b
	}
	cN = 7
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	cO = *(*int32)(unsafe.Add(a, uint32(fr<<2)+uint32(_consts[1])))
	if uint32(cN) <= uint32(cO) {
		goto R
	}
	cP = cO
S:
	aS = l | cP
	aT = 0
	fs = m.G0
	n = fs - 16
	m.G0 = n
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(aT)
	ft = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(ft+172)))
	if cQ != 0 {
		goto T
	}
	cT = aT
U:
	aV = aS & -1048576
	fu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fu == 0 {
		goto V
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aS&-8-8)))
	cU = fv & -4
W:
	fw = *(*int32)(unsafe.Add(a, uint32(cU)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	if fx != 1 {
		goto X
	}
	cW = cT
Y:
	if cW == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aW == 0 {
		goto o
	}
	fC = 8
	fD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)+8))))
	fE = fD - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aW)+8)), uint32(fE))
o:
	m.G0 = n + 16
b:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int64)(unsafe.Add(a, uint32(fH+32)))
	if bb&-4294967296 == -523986010112 {
		goto Z
	}
	H = base.I32_wrap_i64(bb)
	aX = H & -1048576
	fJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if fJ == 0 {
		goto aa
	}
	fM = *(*int32)(unsafe.Add(a, uint32(H-8)))
	aY = fM & 3
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + -32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fN
	if aY != 0 {
		goto ac
	}
	dz = -498216206336
ad:
	dA = bb&4294967295 | dz
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dA
	aZ = d + -24
	if aY != 0 {
		goto ae
	}
af:
	fP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if fP != 0 {
		goto ag
	}
	cY = aX + 32
ah:
	fR = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	m.StepsLeft = b - 1
	fS = Fn3849(m, fR+2344, d+-12)
	a = m.M
	b = m.StepsLeft
	if fS == 0 {
		goto ai
	}
	gq = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bc = gq
aj:
	if bc&-4294967296 == -498216206336 {
		goto ak
	}
	s = base.I32_wrap_i64(bc)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	de = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = de
	df = l0 + 28
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = df
	f5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if f5 != -1 {
		goto al
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s&-1048576)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if dg == f9 {
		a2 = s
		a3 = de
		a4 = df
		goto p
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+16)))
	if ga != 1 {
		goto am
	}
	dh = s
an:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dh
	m.StepsLeft = b - 1
	di = Fn6029(m, l0, d+-4)
	a = m.M
	b = m.StepsLeft
	dj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if di == 0 {
		goto ao
	}
	a2 = di
	a3 = dk
	a4 = dj
p:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(a2) | -485331304448
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3
ap:
	gr = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gr
	aa = 1
k:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(gc))) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gf
	dl = aa
	goto G
E:
	ac = base.I32_wrap_i64(dm)
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD == 25394760 {
		goto H
	}
	goto F
q:
	aa = 0
	goto k
ai:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto q
aq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8612960
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + -32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dF
	goto b
J:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH<<2)+uint32(_consts[13])))
	ad = dI
	goto K
L:
	dn = -485331304448
	goto M
N:
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+2324))
	if bg != 0 {
		goto ar
	}
	bh = 4
as:
	ag = bh
	bi = bf
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+4)))
	if dR&48 == 0 {
		goto au
	}
	bj = u + 16
av:
	do = *(*int64)(unsafe.Add(a, uint32(bj)))
	if base.B2i32(do&-4294967296 == -523986010112)|base.B2i32(do&4294967295 == 0) == 0 {
		goto aw
	}
ax:
	bk = bi - 1
	if bk != 0 {
		ag = ag + 4
		bi = bk
		goto at
	}
	goto O
ar:
	bh = bg
	goto as
au:
	dS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT == 25437567 {
		goto aq
	}
	bj = u + 24
	goto av
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(af)+68))
	dU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah + 12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(af)+68))
	dW = *(*int32)(unsafe.Add(a, uint32(af)+576))
	m.StepsLeft = b - 1
	m.T0[dW].(func(*base.Module, int32, int32))(m, dV, d+-4)
	a = m.M
	b = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	goto ax
P:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3&-1048576)+32))
	j = *(*int32)(unsafe.Add(a, uint32(d4)+2304))
	ai = d + -24
	d5 = m.G0
	bl = 16
	e = d5 - bl
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	ab = *(*int64)(unsafe.Add(a, uint32(o+bl)))
	if ab&-4294967296 != -523986010112 {
		goto ay
	}
az:
	dr = *(*int64)(unsafe.Add(a, uint32(o+32)))
	if dr&-4294967296 != -523986010112 {
		goto aA
	}
aB:
	ds = *(*int64)(unsafe.Add(a, uint32(ai)))
	h = base.I32_wrap_i64(ds)
	if ds&-4294967296 == -485331304448 {
		goto aC
	}
	bt = 0
	if h == bt {
		as = bt
		goto r
	}
	bu = h & -1048576
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 0 {
		goto aD
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h-8)))
	bw = ez & 3
aE:
	if bw != 0 {
		goto s
	}
	eA = *(*int32)(unsafe.Add(a, uint32(h)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+4)))
	if eB&16 == 0 {
		goto s
	}
	eC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(eC-8)))
	if 1 < uint64(dt) {
		du = dt
		goto t
	}
u:
	eH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = eH
r:
	at = *(*int32)(unsafe.Add(a, uint32(j)+80))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+72)))
	if at != 0 {
		goto aF
	}
	bM = 0
aG:
	bN = -2
	bO = as * -1640531527
	if uint32(bO) <= 1 {
		goto aH
	}
	Q = bO & bN
aI:
	au = int32(uint32(Q) >> (uint(bL) % 32))
	y = at + bM<<2 + au*24
	z = at + au<<2
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if bP == 0 {
		i = y
		k = z
		goto a
	}
	if bP&-2 != Q {
		goto d
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(y)))
	if 18446743528248705024 <= uint64(a8) {
		goto aJ
	}
	bQ = 0
aK:
	I = *(*int64)(unsafe.Add(a, uint32(ai)))
	if 18446743528248705024 <= uint64(I) {
		goto aL
	}
	bR = 0
aM:
	if bQ != bR {
		goto d
	}
	f = base.I32_wrap_i64(a8)
	if I&-4294967296 == -485331304448 {
		goto aN
	}
	av = base.I32_wrap_i64(I)
	if f == av {
		i = y
		k = z
		goto a
	}
	bS = 0
	if base.B2i32(f == bS)|base.B2i32(av == bS) != 0 {
		goto d
	}
	A = 0
	bT = f & -1048576
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if bU == A {
		goto aO
	}
	eK = *(*int32)(unsafe.Add(a, uint32(f-8)))
	bV = eK & 3
aP:
	if bV != 0 {
		goto v
	}
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+4)))
	if eM&16 == 0 {
		goto v
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(eN-8)))
	if 1 < uint64(dv) {
		dw = dv
		goto w
	}
	aB = 0
x:
	if aB == 0 {
		goto d
	}
	gi = *(*int64)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	eS = Fn1423(m, av, e+8)
	a = m.M
	b = m.StepsLeft
	if eS == 0 {
		goto aQ
	}
	gj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if gi == gj {
		i = y
		k = z
		goto a
	}
d:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+80))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+72)))
	ca = 32 - eT
	if aC != 0 {
		goto aR
	}
	cb = 0
aS:
	cc = 2
	cd = -1
	ce = int32(int64(cd<<(uint(ca)%32)) ^ int64(cd))
	aD = ce & (au + 1)
	cf = aC + cb<<(uint(cc)%32) + aD*24
	aE = aC + aD<<(uint(cc)%32)
	cg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cg == 0 {
		i = cf
		k = aE
		goto a
	}
	D = cf
	ch = aD
	ci = cg
	U = aE
	aF = 2
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci&-2 != Q {
		goto e
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(D)))
	if 18446743528248705024 <= uint64(a9) {
		goto aU
	}
	cj = 0
aV:
	J = *(*int64)(unsafe.Add(a, uint32(ai)))
	if 18446743528248705024 <= uint64(J) {
		goto aW
	}
	ck = 0
aX:
	if cj != ck {
		goto e
	}
	g = base.I32_wrap_i64(a9)
	if J&-4294967296 == -485331304448 {
		goto aY
	}
	aG = base.I32_wrap_i64(J)
	if g == aG {
		i = D
		k = U
		goto a
	}
	cl = 0
	if base.B2i32(g == cl)|base.B2i32(aG == cl) != 0 {
		goto e
	}
	E = 0
	cm = g & -1048576
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if cn == E {
		goto aZ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g-8)))
	co = eW & 3
a0:
	if co != 0 {
		goto y
	}
	eX = *(*int32)(unsafe.Add(a, uint32(g)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+4)))
	if eY&16 == 0 {
		goto y
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(eZ-8)))
	if 1 < uint64(dx) {
		dy = dx
		goto z
	}
	aM = 0
A:
	if aM == 0 {
		goto e
	}
	gl = *(*int64)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	e4 = Fn1423(m, aG, e+8)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		goto a1
	}
	gm = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if gl == gm {
		i = D
		k = U
		goto a
	}
e:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+80))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+72)))
	if aN != 0 {
		goto a2
	}
	cD = 0
a3:
	cE = 2
	aO = (ch + aF) & ce
	cF = aN + cD<<(uint(cE)%32) + aO*24
	aP = aN + aO<<(uint(cE)%32)
	cG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cG != 0 {
		D = cF
		ch = aO
		ci = cG
		U = aP
		aF = aF + 1
		goto aT
	}
	i = cF
	k = aP
a:
	gn = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if gn != base.I64_extend_i32_u(i+9) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(i) | base.I64_extend_i32_u(k)<<32
	cH = j - -64
	m.StepsLeft = b - 1
	Fn3456(m, cH, e+8)
	a = m.M
	b = m.StepsLeft
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+72)))
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if e7 != 0 {
		goto a4
	}
	Y = 0
a5:
	if uint32(Y) < 5 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if uint32(int32(uint32(Y)>>2)) < uint32(e8) {
		goto l
	}
	m.StepsLeft = b - 1
	e9 = Fn3458(m, cH, int32(uint32(Y)>>1), 0)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = e + 16
	fe = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	goto b
ay:
	a7 = *(*int64)(unsafe.Add(a, uint32(o+24)))
	aj = base.I32_wrap_i64(ab)
	if aj&1 == 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(aj&-2)+8)) = a7
a7:
	ak = base.I32_wrap_i64(a7)
	if ak&1 == 0 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(ak&-2))) = ab
a9:
	bm = o + 16
	dp = *(*int64)(unsafe.Add(a, uint32(bm)))
	if uint64(dp) < 18446743571198377984 {
		goto f
	}
	v = base.I32_wrap_i64(dp)
	K = v & -1048576
	d6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if d6 != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(K)+32))
	d7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+8))))
	if d7 == 0 {
		goto f
	}
	d8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(d8)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto f
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	if d9 == 1 {
		goto ba
	}
bb:
	ee = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, ee, v, eg)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(bm))) = -523986010112
	bn = o + 24
	dq = *(*int64)(unsafe.Add(a, uint32(bn)))
	if uint64(dq) < 18446743571198377984 {
		goto g
	}
	w = base.I32_wrap_i64(dq)
	L = w & -1048576
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	if eh != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(L)+32))
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)+8))))
	if ei == 0 {
		goto g
	}
	ej = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(ej)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto g
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if ek == 1 {
		goto bc
	}
bd:
	ep = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	er = *(*int32)(unsafe.Add(a, uint32(eq<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, ep, w, er)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(bn))) = -523986010112
	goto az
a6:
	m.StepsLeft = b - 1
	Fn3449(m, aj, a7)
	a = m.M
	b = m.StepsLeft
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn3448(m, ak, ab)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	ea = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+68))
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec+172)))
	if eb != ed {
		goto f
	}
	goto bb
bc:
	el = *(*int32)(unsafe.Add(a, uint32(L)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el)+68))
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en+172)))
	if em != eo {
		goto g
	}
	goto bd
aA:
	bo = 0
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	bq = *(*int32)(unsafe.Add(a, uint32(bp&-1048576)+32))
	es = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bq)+8))))
	if base.B2i32(base.I32_wrap_i64(dr) == bo)|base.B2i32(es == bo) != 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(bp)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	br = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	if br == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)+36))
	if bs == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32, int32))(m, ev, o)
	a = m.M
	b = m.StepsLeft
m:
	*(*int64)(unsafe.Add(a, uint32(o+32))) = -523986010112
	goto aB
aC:
	ew = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = ew
	goto r
h:
	goto u
t:
	*(*int64)(unsafe.Add(a, uint32(e+8))) = du
	goto h
s:
	if bv != 0 {
		goto be
	}
	bx = bu + 32
bf:
	an = *(*int32)(unsafe.Add(a, uint32(bx)))
	eE = *(*int32)(unsafe.Add(a, uint32(an)+1724))
	if eE == 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(an)+1720))
	by = -2
	bz = h * -480352335
	if uint32(bz) <= 1 {
		goto bg
	}
	N = bz & by
bh:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1712)))
	O = int32(uint32(N) >> (uint(bA) % 32))
	ao = *(*int32)(unsafe.Add(a, uint32(x+O<<2)))
	if ao == 0 {
		goto h
	}
	bB = 32 - bA
	if x != 0 {
		goto bi
	}
	bC = 0
bj:
	ap = x + bC<<2
	if N == ao&-2 {
		goto bk
	}
bl:
	bD = -1
	bE = int32(int64(bD<<(uint(bB)%32)) ^ int64(bD))
	bF = bE & (O + 1)
	bG = *(*int32)(unsafe.Add(a, uint32(x+bF<<2)))
	if bG == 0 {
		goto h
	}
	P = bF
	aq = bG
	ar = 2
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == aq&-2 {
		goto bn
	}
bo:
	bH = (P + ar) & bE
	bI = *(*int32)(unsafe.Add(a, uint32(x+bH<<2)))
	if bI != 0 {
		P = bH
		aq = bI
		ar = ar + 1
		goto bm
	}
	goto h
aD:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex<<2)+uint32(_consts[14])))
	bw = ey
	goto aE
be:
	eD = *(*int32)(unsafe.Add(a, uint32(h-8)))
	bx = eD & -4
	goto bf
bg:
	N = by
	goto bh
bi:
	bC = int32(1) << (uint(bB) % 32)
	goto bj
B:
	if uint32(bK) < 2 {
		goto h
	}
	gg = *(*int64)(unsafe.Add(a, uint32(ap+bJ<<4)+8))
	du = gg
	goto t
bk:
	eF = *(*int32)(unsafe.Add(a, uint32(ap+O<<4)))
	if eF == h {
		bJ = O
		bK = ao
		goto B
	}
	goto bl
bn:
	eG = *(*int32)(unsafe.Add(a, uint32(ap+P<<4)))
	if eG == h {
		bJ = P
		bK = aq
		goto B
	}
	goto bo
aF:
	bM = int32(1) << (uint(32-bL) % 32)
	goto aG
aH:
	Q = bN
	goto aI
a1:
	fc = m.G0
	q = fc - 1056
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 8524949
	aR = q + 32
	m.StepsLeft = b - 1
	Fn3720(m, aR, 8452071, q+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	fd = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, fd, 8631474, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = aR
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	fa = m.G0
	p = fa - 1056
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 8524949
	aQ = p + 32
	m.StepsLeft = b - 1
	Fn3720(m, aQ, 8452071, p+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	fb = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	Fn973(m, fb, 8631474, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = aQ
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	bQ = base.I32_wrap_i64(int64(uint64(a8)>>32)) & 15
	goto aK
aL:
	bR = base.I32_wrap_i64(int64(uint64(I)>>32)) & 15
	goto aM
aN:
	if f != base.I32_wrap_i64(I) {
		goto d
	}
	i = y
	k = z
	goto a
i:
	aB = C
	goto x
w:
	*(*int64)(unsafe.Add(a, uint32(e))) = dw
	C = 1
	goto i
v:
	if bU != 0 {
		goto bp
	}
	bW = bT + 32
bq:
	aw = *(*int32)(unsafe.Add(a, uint32(bW)))
	eP = *(*int32)(unsafe.Add(a, uint32(aw)+1724))
	if eP == 0 {
		goto br
	}
	B = *(*int32)(unsafe.Add(a, uint32(aw)+1720))
	bX = -2
	bY = f * -480352335
	if uint32(bY) <= 1 {
		goto bs
	}
	R = bY & bX
bt:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1712)))
	S = int32(uint32(R) >> (uint(bZ) % 32))
	ax = *(*int32)(unsafe.Add(a, uint32(B+S<<2)))
	if ax == 0 {
		C = A
		goto i
	}
	b0 = 32 - bZ
	if B != 0 {
		goto bu
	}
	b1 = 0
bv:
	ay = B + b1<<2
	if R == ax&-2 {
		goto bw
	}
bx:
	b2 = -1
	b3 = int32(int64(b2<<(uint(b0)%32)) ^ int64(b2))
	b4 = b3 & (S + 1)
	b5 = *(*int32)(unsafe.Add(a, uint32(B+b4<<2)))
	if b5 == 0 {
		C = A
		goto i
	}
	T = b4
	az = b5
	aA = 2
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == az&-2 {
		goto bz
	}
bA:
	b6 = (T + aA) & b3
	b7 = *(*int32)(unsafe.Add(a, uint32(B+b6<<2)))
	if b7 != 0 {
		T = b6
		az = b7
		aA = aA + 1
		goto by
	}
	C = A
	goto i
aO:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI<<2)+uint32(_consts[14])))
	bV = eJ
	goto aP
bp:
	eO = *(*int32)(unsafe.Add(a, uint32(f-8)))
	bW = eO & -4
	goto bq
br:
	aB = 0
	goto x
bs:
	R = bX
	goto bt
bu:
	b1 = int32(1) << (uint(b0) % 32)
	goto bv
C:
	if uint32(b9) < 2 {
		C = A
		goto i
	}
	gh = *(*int64)(unsafe.Add(a, uint32(ay+b8<<4)+8))
	dw = gh
	goto w
bw:
	eQ = *(*int32)(unsafe.Add(a, uint32(ay+S<<4)))
	if eQ == f {
		b8 = S
		b9 = ax
		goto C
	}
	goto bx
bz:
	eR = *(*int32)(unsafe.Add(a, uint32(ay+T<<4)))
	if eR == f {
		b8 = T
		b9 = az
		goto C
	}
	goto bA
aR:
	cb = int32(1) << (uint(ca) % 32)
	goto aS
aU:
	cj = base.I32_wrap_i64(int64(uint64(a9)>>32)) & 15
	goto aV
aW:
	ck = base.I32_wrap_i64(int64(uint64(J)>>32)) & 15
	goto aX
aY:
	if g != base.I32_wrap_i64(J) {
		goto e
	}
	i = D
	k = U
	goto a
j:
	aM = G
	goto A
z:
	*(*int64)(unsafe.Add(a, uint32(e))) = dy
	G = 1
	goto j
y:
	if cn != 0 {
		goto bB
	}
	cp = cm + 32
bC:
	aH = *(*int32)(unsafe.Add(a, uint32(cp)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aH)+1724))
	if e1 == 0 {
		goto bD
	}
	F = *(*int32)(unsafe.Add(a, uint32(aH)+1720))
	cq = -2
	cr = g * -480352335
	if uint32(cr) <= 1 {
		goto bE
	}
	V = cr & cq
bF:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1712)))
	W = int32(uint32(V) >> (uint(cs) % 32))
	aI = *(*int32)(unsafe.Add(a, uint32(F+W<<2)))
	if aI == 0 {
		G = E
		goto j
	}
	ct = 32 - cs
	if F != 0 {
		goto bG
	}
	cu = 0
bH:
	aJ = F + cu<<2
	if V == aI&-2 {
		goto bI
	}
bJ:
	cv = -1
	cw = int32(int64(cv<<(uint(ct)%32)) ^ int64(cv))
	cx = cw & (W + 1)
	cy = *(*int32)(unsafe.Add(a, uint32(F+cx<<2)))
	if cy == 0 {
		G = E
		goto j
	}
	X = cx
	aK = cy
	aL = 2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == aK&-2 {
		goto bL
	}
bM:
	cz = (X + aL) & cw
	cA = *(*int32)(unsafe.Add(a, uint32(F+cz<<2)))
	if cA != 0 {
		X = cz
		aK = cA
		aL = aL + 1
		goto bK
	}
	G = E
	goto j
aZ:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU<<2)+uint32(_consts[14])))
	co = eV
	goto a0
bB:
	e0 = *(*int32)(unsafe.Add(a, uint32(g-8)))
	cp = e0 & -4
	goto bC
bD:
	aM = 0
	goto A
bE:
	V = cq
	goto bF
bG:
	cu = int32(1) << (uint(ct) % 32)
	goto bH
D:
	if uint32(cC) < 2 {
		G = E
		goto j
	}
	gk = *(*int64)(unsafe.Add(a, uint32(aJ+cB<<4)+8))
	dy = gk
	goto z
bI:
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ+W<<4)))
	if e2 == g {
		cB = W
		cC = aI
		goto D
	}
	goto bJ
bL:
	e3 = *(*int32)(unsafe.Add(a, uint32(aJ+X<<4)))
	if e3 == g {
		cB = X
		cC = aK
		goto D
	}
	goto bM
a2:
	cD = int32(1) << (uint(32-e5) % 32)
	goto a3
a4:
	Y = int32(1) << (uint(32-e6) % 32)
	goto a5
Q:
	fk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(fk)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, fl, l, fn)
	a = m.M
	b = m.StepsLeft
	goto b
R:
	cP = cN
	goto S
T:
	aU = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aU
	if aU != 0 {
		goto bN
	}
bO:
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(cS)
	cT = cS
	goto U
bN:
	cR = 0
	m.StepsLeft = b - 1
	Fn1154(m, aU, 8495374, cR, n+8, 31, cR)
	a = m.M
	b = m.StepsLeft
	goto bO
bP:
	cX = 0
	m.StepsLeft = b - 1
	Fn10874(m, cX, cX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cU = aV + 32
	goto W
X:
	cV = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(cV)+3444))
	if fy == 0 {
		goto bP
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cV)+3440))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.StepsLeft = b - 1
	Fn3524(m, fA, aS)
	a = m.M
	b = m.StepsLeft
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	cW = fB
	goto Y
Z:
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + -32
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fI
	aa = 1
	goto k
aa:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK<<2)+uint32(_consts[13])))
	aY = fL
	goto ab
ac:
	dz = -485331304448
	goto ad
ae:
	fO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if uint32(fO) < 15 {
		bc = dA
		goto aj
	}
	goto af
ag:
	fQ = *(*int32)(unsafe.Add(a, uint32(H-8)))
	cY = fQ & -4
	goto ah
ao:
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	goto q
ak:
	bd = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if uint64(bd) < 18446743571198377984 {
		goto c
	}
	r = base.I32_wrap_i64(bd)
	a0 = r & -1048576
	cZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	c0 = 3
	c1 = base.I32_wrap_i64(int64(uint64(bd)>>32)) & c0
	if c1 == c0 {
		goto bQ
	}
	if cZ != 0 {
		goto c
	}
	c5 = c1
bR:
	c6 = a0 - -64
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6+int32(uint32(r)>>6)&16380-256)))))
	c7 = int32(uint32(r) >> 3)
	if int32(uint32(fU)>>(uint(c7)%32))&1 != 0 {
		goto c
	}
	c8 = r | c5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	fV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)+8))))
	if fV != 0 {
		goto bS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if fZ == 1 {
		goto c
	}
	dc = 1
	dd = c7&131071 + dc
	f0 = 0
	f1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c6+int32(uint32(dd)>>3)&32764-256)))))
	if int32(uint32(f1)>>(uint(dd)%32))&dc == f0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, c8)
	a = m.M
	b = m.StepsLeft
c:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	m.StepsLeft = b - 1
	f4 = Fn1079(m, f3, l0, aZ)
	a = m.M
	b = m.StepsLeft
	if f4 != 0 {
		goto ap
	}
	aa = 0
	goto k
bQ:
	if cZ != 0 {
		goto c
	}
	c2 = 7
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(fT<<2)+uint32(_consts[16])))
	if uint32(c2) <= uint32(c3) {
		goto bT
	}
	c4 = c3
bU:
	c5 = c4
	goto bR
bT:
	c4 = c2
	goto bU
bS:
	fW = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	c9 = 7
	da = c8 & c9
	if da == c9 {
		goto bV
	}
	db = da
bW:
	m.StepsLeft = b - 1
	Fn3508(m, fW, r&-8, db)
	a = m.M
	b = m.StepsLeft
	goto c
bV:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX<<2)+uint32(_consts[1])))
	db = fY
	goto bW
al:
	m.StepsLeft = b - 1
	Fn3403(m, l0, s)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a2 = f8
	a3 = f7
	a4 = f6
	goto p
am:
	gb = *(*int32)(unsafe.Add(a, uint32(s)))
	dh = gb
	goto an
}
func Fn2483(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b6, b, b7, b8, aC, b9, ca, q, aD, aE, I, cb, J, aF, K int32
	var cc, L, aG, cd, N, ce, O, aH, P, cf, Q, aI, aJ, cg, ch, ci int32
	var cj, ck, cl, cm, cn, R, co, cp, aK, k, w, cq, r, aL, aM, x int32
	var aN, S, T, aO, aP, aQ, aR, cr, aS, aT, aU, aV, U, V, W, aW int32
	var cs, aX, aY, aZ, X, ct, cu, cv, g, a0, y, cw, cx, Y, a1, cy int32
	var a2, cz, cA, l, a3, a4, Z, aa, a5, cB, a6, a7, ab, cC, ac, cD int32
	var s, ad, a8, a9, ae, cE, cF, cG, z, cH, ba, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, af, cU, cV, bb, n, A, cW, t, bc int32
	var bd, B, be, ag, ah, bf, bg, bh, bi, cX, bj, bk, bl, bm, ai, aj int32
	var ak, bn, cY, bo, bp, bq, al, cZ, c0, c1, h, br, u, bs, bt, bu int32
	var c2, d, am, c3, bv, an, c4, c5, bw, bx, c6, by, c7, c8, c9, da int32
	var db, ao, bz, dc, bA, dd, de, C, df, dg, dh, di, bB, D, ap, dj int32
	var bC, dk, dl, dm, dn, E, bD, do, dp, dq, dr, ds, dt, bE, du, dv int32
	var dw, bF, dx, dy, dz, dA, dB, dC, dD, aq, dE, dF, bG, o, F, dG int32
	var v, bH, bI, G, bJ, ar, as, bK, bL, bM, bN, dH, bO, bP, bQ, bR int32
	var at, au, av, bS, dI, bT, bU, bV, aw, dJ, dK, dL, i, bW, H, dM int32
	var dN, dO, dP, bX, bY, dQ, dR, bZ, dS, dT, b0, j, dU, ax, ay, dV int32
	var az, b1, b2, p, dW, aA, aB, b3, dX, dY, dZ, d0, d1, d2, d3 int32
	var e, d4, b4, b5, d5, d6, d7 int64
	_, _ = ds, dw
	f = 0
	e = 0
	b6 = m.G0
	b = b6 - 528
	m.G0 = b
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + 236
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b7
	aC = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+244)) = uint8(aC)
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+500)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1099511627776
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	m.StepsLeft = c - 1
	Fn6591(m, b+112)
	a = m.M
	c = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	q = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	aD = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ca
	if aC <= aE {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	N = l0 + 1104
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if N == ce {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	P = l0 + 1128
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if P == cf {
		goto y
	}
z:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = aJ
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25395872
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+124))
	switch ch - 1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
m:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
u:
	I = l0 + 1104
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if I == cb {
		goto C
	}
D:
	d4 = *(*int64)(unsafe.Add(a, uint32(l0)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d4
	K = l0 + 1128
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if K == cc {
		goto E
	}
F:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	goto v
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	J = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = J + 3936
	aF = *(*int32)(unsafe.Add(a, uint32(J)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aF
	*(*int32)(unsafe.Add(a, uint32(aF))) = I
	*(*int32)(unsafe.Add(a, uint32(J)+3940)) = I
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = L + 3816
	aG = *(*int32)(unsafe.Add(a, uint32(L)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aG
	*(*int32)(unsafe.Add(a, uint32(aG))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+3820)) = K
	goto F
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	O = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = O + 3936
	aH = *(*int32)(unsafe.Add(a, uint32(O)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = aH
	*(*int32)(unsafe.Add(a, uint32(aH))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+3940)) = N
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = Q + 3816
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+3820)) = P
	goto z
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25395872
	dS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b0 != 4 {
		goto G
	}
H:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dU = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if 1 < dU {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+1100)) = ax
	if ax < 2 {
		goto d
	}
	ay = j + 1104
	dV = *(*int32)(unsafe.Add(a, uint32(j)+1104))
	if ay == dV {
		goto I
	}
J:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(j)+1120)) = d7
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dW = *(*int32)(unsafe.Add(a, uint32(p)+1128))
	aA = p + 1128
	if dW == aA {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(p)+1140)) = b2
d:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 25432296
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+500)))
	if 3 <= uint32(d1) {
		goto M
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3
	m.G0 = b + 528
	m.StepsLeft = c
	return bZ
e:
	m.StepsLeft = c - 1
	cw = Fn2486(m, y, b+60)
	a = m.M
	c = m.StepsLeft
	if cw == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -523986010112
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cx
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	a1 = b + 40
	cy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cy != 0 {
		goto O
	}
	bF = Y
P:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	switch dx - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		goto m
	}
S:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	R = *(*int32)(unsafe.Add(a, uint32(b)+156))
	co = *(*int32)(unsafe.Add(a, uint32(b)+452))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+448))
	aK = co - cp
	k = 0
	w = *(*int32)(unsafe.Add(a, uint32(cn)+48))
	if w == k {
		g = k
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if cq == 0 {
		g = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aL = -2
	aM = R * -480352335
	if uint32(aM) <= 1 {
		goto T
	}
	x = aM & aL
U:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	S = int32(uint32(x) >> (uint(aN) % 32))
	T = *(*int32)(unsafe.Add(a, uint32(r+S<<2)))
	if T == 0 {
		g = k
		goto a
	}
	aO = 32 - aN
	if r != 0 {
		goto V
	}
	aP = 0
W:
	aQ = r + aP<<2
	if x == T&-2 {
		goto X
	}
Y:
	aS = -1
	aT = int32(int64(aS<<(uint(aO)%32)) ^ int64(aS))
	aU = aT & (S + 1)
	aV = *(*int32)(unsafe.Add(a, uint32(r+aU<<2)))
	if aV == 0 {
		g = k
		goto a
	}
	U = 2
	V = aV
	W = aU
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if x == V&-2 {
		goto aa
	}
ab:
	aX = (U + W) & aT
	aY = *(*int32)(unsafe.Add(a, uint32(r+aX<<2)))
	if aY != 0 {
		U = U + 1
		V = aY
		W = aX
		goto Z
	}
	g = k
a:
	if g != 0 {
		goto ac
	}
	a0 = 0
ad:
	y = a0
	goto e
A:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	y = cm
	goto e
B:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ci != 1 {
		cl = *(*int32)(unsafe.Add(a, uint32(b)+192))
		y = cl - 32 | 3
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cj != 1 {
		goto S
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+156))
	y = ck - 48 | 1
	goto e
T:
	x = aL
	goto U
V:
	aP = int32(1) << (uint(aO) % 32)
	goto W
o:
	if uint32(aZ) < 2 {
		g = k
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if uint32(ct) <= uint32(aK) {
		g = k
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+aK<<2)))
	g = cv
	goto a
X:
	aR = aQ + S*20
	cr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cr == R {
		aZ = T
		X = aR
		goto o
	}
	goto Y
aa:
	aW = aQ + W*20
	cs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cs == R {
		aZ = V
		X = aW
		goto o
	}
	goto ab
ac:
	a0 = g | 2
	goto ad
N:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	bZ = 0
	goto n
p:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	bZ = bY
	goto n
h:
	bY = 0
	goto p
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	cz = *(*int32)(unsafe.Add(a, uint32(a2)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+32))
	m.StepsLeft = c - 1
	l = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, a2, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	if l == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a3 != 0 {
		goto ae
	}
	bE = 0
af:
	du = *(*int32)(unsafe.Add(a, uint32(l)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	m.StepsLeft = c - 1
	dw = m.T0[dv].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	bF = bE
	goto P
ae:
	a4 = b + 512
	Z = Y
	aa = a3
	a5 = f
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = cB + Z
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	b4 = *(*int64)(unsafe.Add(a, uint32(a7+40)))
	if b4&-4294967296 == -523986010112 {
		E = aa
		goto i
	}
	ab = base.I32_wrap_i64(b4)
	if ab == 0 {
		E = aa
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	b5 = *(*int64)(unsafe.Add(a, uint32(cC+72)))
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 152
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	s = base.I32_wrap_i64(b5)
	if b5&-4294967296 != -523986010112 {
		goto ah
	}
	ad = ac
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
	a9 = 0
	if base.B2i32(a8 == a9)|base.B2i32(ad == a8) == a9 {
		goto aj
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	z = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(z)+792))
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(z)+792)) = cH + ba
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = z
	cI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = -523986010112
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 504
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+28))
	m.StepsLeft = c - 1
	cM = m.T0[cL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ab, l0, a6, b+524, a4)
	a = m.M
	c = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	switch cN - ba {
	case 0:
		goto ak
	case 1:
		goto al
	default:
		goto m
	}
am:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bE = dt
	goto af
an:
	do = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.StepsLeft = c - 1
	ds = m.T0[dr].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	goto h
q:
	goto an
i:
	bD = a5 + 1
	if uint32(bD) < uint32(E) {
		Z = Z + 4
		aa = E
		a5 = bD
		goto ag
	}
	goto am
ah:
	ad = s
	goto ai
j:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	E = dn
	goto i
aj:
	m.StepsLeft = c - 1
	Fn1990(m, b+20)
	a = m.M
	c = m.StepsLeft
	goto j
f:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+524))
	bu = b + 28
	c2 = m.G0
	d = c2 - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bt
	am = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	d5 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = d5
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bv = d + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bv
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c3
	an = d + 32
	if cM != 0 {
		goto ao
	}
	bw = bv
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	bx = d + 16
	m.StepsLeft = c - 1
	c6 = Fn2500(m, s, l0, bx)
	a = m.M
	c = m.StepsLeft
	if c6 == 0 {
		goto k
	}
	by = d + 44
	m.StepsLeft = c - 1
	c7 = Fn2478(m, l0, bx, by, an)
	a = m.M
	c = m.StepsLeft
	if c7 == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	c8 = Fn2499(m, s, l0, u, bs, by, an)
	a = m.M
	c = m.StepsLeft
	if c8 == 0 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	da = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	db = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ao = db
aq:
	bz = 1
	if ao == 0 {
		C = bz
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dc != 0 {
		goto ar
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(a1))) = d6
	*(*int32)(unsafe.Add(a, uint32(bu))) = ao
	C = bz
l:
	df = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	m.G0 = d + 48
	dh = *(*int32)(unsafe.Add(a, uint32(b)+504))
	di = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	if C != 0 {
		D = 1
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(bB < 2)|base.B2i32(bB == 3) != 0 {
		D = 0
		goto r
	}
	m.StepsLeft = c - 1
	Fn2480(m, l0)
	a = m.M
	c = m.StepsLeft
	D = 1
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ae
	if ae != 0 {
		goto as
	}
	bC = 0
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bC
	if ap != 0 {
		goto au
	}
	m.StepsLeft = c - 1
	Fn1990(m, b+20)
	a = m.M
	c = m.StepsLeft
	if D == 0 {
		goto q
	}
	goto j
av:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	af = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+452))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bb = cU - cV
	n = 0
	A = *(*int32)(unsafe.Add(a, uint32(cT)+48))
	if A == n {
		h = n
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if cW == 0 {
		h = n
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bc = -2
	bd = af * -480352335
	if uint32(bd) <= 1 {
		goto aw
	}
	B = bd & bc
ax:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	ag = int32(uint32(B) >> (uint(be) % 32))
	ah = *(*int32)(unsafe.Add(a, uint32(t+ag<<2)))
	if ah == 0 {
		h = n
		goto b
	}
	bf = 32 - be
	if t != 0 {
		goto ay
	}
	bg = 0
az:
	bh = t + bg<<2
	if B == ah&-2 {
		goto aA
	}
aB:
	bj = -1
	bk = int32(int64(bj<<(uint(bf)%32)) ^ int64(bj))
	bl = bk & (ag + 1)
	bm = *(*int32)(unsafe.Add(a, uint32(t+bl<<2)))
	if bm == 0 {
		h = n
		goto b
	}
	ai = 2
	aj = bm
	ak = bl
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == aj&-2 {
		goto aD
	}
aE:
	bo = (ai + ak) & bk
	bp = *(*int32)(unsafe.Add(a, uint32(t+bo<<2)))
	if bp != 0 {
		ai = ai + 1
		aj = bp
		ak = bo
		goto aC
	}
	h = n
b:
	if h != 0 {
		goto aF
	}
	br = 0
aG:
	u = br
	goto f
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	u = cS
	goto f
al:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cO != 1 {
		cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
		u = cR - 32 | 3
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cP != 1 {
		goto av
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	u = cQ - 48 | 1
	goto f
aw:
	B = bc
	goto ax
ay:
	bg = int32(1) << (uint(bf) % 32)
	goto az
s:
	if uint32(bq) < 2 {
		h = n
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if uint32(cZ) <= uint32(bb) {
		h = n
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+bb<<2)))
	h = c1
	goto b
aA:
	bi = bh + ag*20
	cX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cX == af {
		bq = ah
		al = bi
		goto s
	}
	goto aB
aD:
	bn = bh + ak*20
	cY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cY == af {
		bq = aj
		al = bn
		goto s
	}
	goto aE
aF:
	br = h | 2
	goto aG
k:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	C = 0
	goto l
ao:
	m.StepsLeft = c - 1
	c4 = Fn2499(m, s, l0, u, bs, d+44, an)
	a = m.M
	c = m.StepsLeft
	if c4 != 0 {
		ao = bt
		goto aq
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(am)))
	bw = c5
	goto ap
ar:
	bA = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 489, bA)
	a = m.M
	c = m.StepsLeft
	C = bA
	goto l
as:
	dj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bC = dj
	goto at
au:
	dk = *(*int32)(unsafe.Add(a, uint32(ap)+792))
	*(*int32)(unsafe.Add(a, uint32(ap)+792)) = dk - 1
	m.StepsLeft = c - 1
	Fn1990(m, b+20)
	a = m.M
	c = m.StepsLeft
	if D != 0 {
		goto j
	}
	goto q
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	m.StepsLeft = c - 1
	dN = Fn2481(m, l0, H, bF, a1, b+8)
	a = m.M
	c = m.StepsLeft
	dO = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	if dN != 0 {
		bY = 1
		goto p
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	goto h
aH:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+452))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bG = dE - dF
	o = 0
	F = *(*int32)(unsafe.Add(a, uint32(dD)+48))
	if F == o {
		i = o
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if dG == 0 {
		i = o
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bH = -2
	bI = aq * -480352335
	if uint32(bI) <= 1 {
		goto aI
	}
	G = bI & bH
aJ:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	ar = int32(uint32(G) >> (uint(bJ) % 32))
	as = *(*int32)(unsafe.Add(a, uint32(v+ar<<2)))
	if as == 0 {
		i = o
		goto c
	}
	bK = 32 - bJ
	if v != 0 {
		goto aK
	}
	bL = 0
aL:
	bM = v + bL<<2
	if G == as&-2 {
		goto aM
	}
aN:
	bO = -1
	bP = int32(int64(bO<<(uint(bK)%32)) ^ int64(bO))
	bQ = bP & (ar + 1)
	bR = *(*int32)(unsafe.Add(a, uint32(v+bQ<<2)))
	if bR == 0 {
		i = o
		goto c
	}
	at = 2
	au = bR
	av = bQ
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if G == au&-2 {
		goto aP
	}
aQ:
	bT = (at + av) & bP
	bU = *(*int32)(unsafe.Add(a, uint32(v+bT<<2)))
	if bU != 0 {
		at = at + 1
		au = bU
		av = bT
		goto aO
	}
	i = o
c:
	if i != 0 {
		goto aR
	}
	bW = 0
aS:
	H = bW
	goto g
Q:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	H = dC
	goto g
R:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dy != 1 {
		dB = *(*int32)(unsafe.Add(a, uint32(b)+192))
		H = dB - 32 | 3
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dz != 1 {
		goto aH
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	H = dA - 48 | 1
	goto g
aI:
	G = bH
	goto aJ
aK:
	bL = int32(1) << (uint(bK) % 32)
	goto aL
t:
	if uint32(bV) < 2 {
		i = o
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if uint32(dJ) <= uint32(bG) {
		i = o
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+bG<<2)))
	i = dL
	goto c
aM:
	bN = bM + ar*20
	dH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if dH == aq {
		bV = as
		aw = bN
		goto t
	}
	goto aN
aP:
	bS = bM + av*20
	dI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dI == aq {
		bV = au
		aw = bS
		goto t
	}
	goto aQ
aR:
	bW = i | 2
	goto aS
G:
	m.StepsLeft = c - 1
	Fn1062(m, b0)
	a = m.M
	c = m.StepsLeft
	goto H
I:
	*(*int64)(unsafe.Add(a, uint32(j)+1120)) = -523986010112
	az = *(*int32)(unsafe.Add(a, uint32(j)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+1104)) = az + 3936
	b1 = *(*int32)(unsafe.Add(a, uint32(az)+3940))
	*(*int32)(unsafe.Add(a, uint32(j)+1108)) = b1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ay
	*(*int32)(unsafe.Add(a, uint32(az)+3940)) = ay
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(p)+1140)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(p)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+1128)) = aB + 3816
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)+3820))
	*(*int32)(unsafe.Add(a, uint32(p)+1132)) = b3
	*(*int32)(unsafe.Add(a, uint32(b3))) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+3820)) = aA
	goto L
M:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bD, c, i, ae, af, bE, ag, ah, bF, bG, ai, aj, ak, bH, al, am int32
	var an, bI, ao, bJ, ap, bK, aq, ar, as, bL, at, au, j, av, z, aw int32
	var ax, ay, az, aA, bM, bN, k, aB, aC, aD, A, bO, aE, aF, bP, bQ int32
	var bR, aG, aH, bS, aI, g, aJ, aK, l, B, aL, aM, aN, p, aO, aP int32
	var C, bT, aQ, aR, aS, D, E, F, aT, aU, aV, bU, n, G, H, aW int32
	var q, aX, aY, I, bV, aZ, bW, bX, J, bY, bZ, b0, b1, b2, b3, a0 int32
	var b4, r, b5, b6, s, K, L, N, b7, b8, O, b9, ca, e, cb, a1 int32
	var cc, cd, a2, a3, ce, a4, a5, cf, cg, a6, a7, a8, ch, a9, ba, ci int32
	var cj, bb, ck, bc, cl, t, cm, cn, u, P, Q, R, co, cp, S, cq int32
	var cr, h, cs, bd, ct, cu, v, cv, cw, w, T, U, V, cx, cy, W int32
	var cz, cA, f, cB, cC, cD, cE, cF, be, bf, cG, bg, bh, bi, cH, bj int32
	var cI, cJ, bk, bl, cK, bm, bn, bo, bp, bq, cL, cM, br, bs, cN, bt int32
	var X, Y, bu, cO, Z, bv, bw, bx, by, cP, cQ, bz, bA, d, bB, aa int32
	var bC, cR, cS, cT, ab, ac, cU, cV, x, y, cW, o, cX, ad, cY, cZ int64
	bD = m.G0
	c = bD - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	i = l0 + 948
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ae != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	bF = Fn3324(m, i, c+40, 2)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto r
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ai = bG
s:
	if ai&255 == 13 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 324, 0, 1)
	a = m.M
	b = m.StepsLeft
r:
	aa = 0
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return aa
t:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 27
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aj != 0 {
		goto u
	}
	am = c + 16
	an = 0
	m.StepsLeft = b - 1
	bI = Fn3324(m, i, am, an)
	a = m.M
	b = m.StepsLeft
	if bI == an {
		goto v
	}
	ao = am
w:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bJ != 14 {
		goto x
	}
	d = 1
a:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bB == 0 {
		aa = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	aa = d
	goto d
q:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ae - af
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ag = (bE + af) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ag<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ah)
	ai = ah
	goto s
x:
	ap = l0 + 756
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = 1
	ar = bK + aq
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar
	as = l0 + 752
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	at = (bL - aq) & 3
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = l0 + 628
	j = l0 + 624
	av = l0 + 640
	z = ar
	aw = at
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto z
	}
	aA = 0
	m.StepsLeft = b - 1
	bM = Fn3324(m, i, c+39, aA)
	a = m.M
	b = m.StepsLeft
	if bM == aA {
		goto A
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	k = bN
B:
	aB = 28
	aC = 255
	if base.B2i32(uint32((k-aB)&aC) < uint32(aB))|base.B2i32(uint32((k-73)&aC) < 6) != 0 {
		goto b
	}
	aD = 255
	A = k & aD
	if base.B2i32(A == 17)|base.B2i32(uint32((k-56)&aD) < 16) != 0 {
		goto b
	}
	switch A - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto b
	default:
	}
	if 2 < uint32((k-25)&255) {
		goto C
	}
b:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aE = j + bO<<5
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if 1 < uint32((aF-17)&255) {
		goto D
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	g = bP
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	aJ = -2
	aK = g * -1640531527
	if uint32(aK) <= 1 {
		goto E
	}
	l = aK & aJ
F:
	B = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if B == 0 {
		goto G
	}
	bC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aL = base.I32_wrap_i64(bC) & 255
	aM = int32(uint32(l) >> (uint(aL) % 32))
	aN = 2
	p = B + aM<<(uint(aN)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = p
	aO = 32 - aL
	aP = p + int32(1)<<(uint(aO)%32)<<(uint(aN)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aP
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		goto H
	}
	if C&-2 != l {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if g != bT {
		goto f
	}
	cS = *(*int64)(unsafe.Add(a, uint32(c)+72))
	o = cS
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	if base.I32_wrap_i64(o) == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>32)))))
	if uint32(bW) < 2 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	J = Fn3183(m, bX+240, g)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	m.StepsLeft = b - 1
	Fn11114(m, l0, 325, c, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
v:
	d = 0
	goto a
u:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aj - ak
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	al = (bH + ak) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = al
	ao = l0 + al<<5 + 624
	goto w
h:
	d = 0
	goto a
J:
	if Z != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	cP = Fn3324(m, i, c+16, 2)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		goto L
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bz = cQ
M:
	if bz&255 == 14 {
		goto N
	}
	bA = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 329, bA, 1)
	a = m.M
	b = m.StepsLeft
	d = bA
	goto a
z:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = z - ax
	ay = (aw + ax) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j+ay<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(az)
	k = az
	goto B
A:
	d = 0
	goto a
D:
	aH = (aF - 25) & 255
	if uint32(aH) <= 81 {
		goto O
	}
	aI = 0
P:
	g = aI
	goto e
C:
	if A != 20 {
		aG = 0
		m.StepsLeft = b - 1
		Fn11114(m, l0, 328, aG, 1)
		a = m.M
		b = m.StepsLeft
		d = aG
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bR = *(*int32)(unsafe.Add(a, uint32(av+bQ<<5)))
	g = bR
	goto e
O:
	bS = *(*int32)(unsafe.Add(a, uint32(aH<<2)+uint32(_consts[17])))
	aI = bS
	goto P
E:
	l = aJ
	goto F
c:
	m.StepsLeft = b - 1
	b0 = Fn2746(m, c+40, c+16, c+32)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cX = *(*int64)(unsafe.Add(a, uint32(au+b3<<5)))
	if g == 536870925 {
		goto R
	}
S:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(b5) <= 23 {
		goto T
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+4))
	L = (0-K)&7 + K
	N = L + 24
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(b7) < uint32(N))|base.B2i32(uint32(N) < uint32(K)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	if L != 0 {
		e = L
		goto j
	}
i:
	m.StepsLeft = b - 1
	b8 = Fn2611(m, r, 24)
	a = m.M
	b = m.StepsLeft
	O = b8
U:
	if O != 0 {
		e = O
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(b9)+73)) = uint8(ca)
	d = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	goto c
H:
	cR = *(*int64)(unsafe.Add(a, uint32(c)+72))
	o = cR
	goto g
f:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aQ)
	aR = -1
	cT = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aS = p
	D = 1
	E = C
	F = B
	aT = aM
	aU = aQ
	ab = bC
	ac = cT
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = c - -64
	if aU != 0 {
		n = F
		G = aV
		x = ab
		y = ac
		H = 1
		goto k
	}
	if E == 1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = E | 1
	cV = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	n = bU
	G = c + 72
	x = cV
	y = ac
	H = 0
k:
	aW = (D + aT) & int32(int64(aR<<(uint(aO)%32))^int64(aR))
	q = n + aW<<2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	if n != 0 {
		goto X
	}
	aX = 0
Y:
	aY = q + aX<<2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aY
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if I != 0 {
		goto Z
	}
	aZ = G
aa:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = y
	cW = *(*int64)(unsafe.Add(a, uint32(aZ)))
	o = cW
	goto g
W:
	cU = *(*int64)(unsafe.Add(a, uint32(c)+72))
	n = F
	G = aV
	x = ab
	y = cU
	H = 1
	goto k
X:
	aX = int32(1) << (uint(32-base.I32_wrap_i64(x)&255) % 32)
	goto Y
l:
	aS = q
	D = D + 1
	E = I
	F = n
	aT = aW
	aU = H
	ab = x
	ac = y
	goto V
Z:
	if I&-2 != l {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if g != bV {
		goto l
	}
	aZ = c + 72
	goto aa
I:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+73)) = uint8(bZ)
	d = 0
	goto a
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b1)+73)) = uint8(b2)
	d = 0
	goto a
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(a0)+168))
	*(*int32)(unsafe.Add(a, uint32(a0)+168)) = b4 + 1
	goto S
j:
	cb = 1030
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cb)
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = cX
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cd = cc & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cd)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a2 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cf = Fn3324(m, i, c+72, 2)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		goto ac
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	a6 = cg
ad:
	if a6&255 == 5 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 326, 0, 1)
	a = m.M
	b = m.StepsLeft
ac:
	d = 0
	goto a
T:
	m.StepsLeft = b - 1
	b6 = Fn2612(m, r, 24)
	a = m.M
	b = m.StepsLeft
	O = b6
	goto U
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a7 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	ci = Fn3324(m, i, c+72, 2)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto ag
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	bb = cj
ah:
	if bb&255 == 20 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 327, 0, 1)
	a = m.M
	b = m.StepsLeft
ag:
	d = 0
	goto a
ab:
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a2 - a3
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a4 = (ce + a3) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+a4<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(a5)
	a6 = a5
	goto ad
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bc = ck << 5
	ad = *(*int64)(unsafe.Add(a, uint32(au+bc)))
	cl = *(*int32)(unsafe.Add(a, uint32(bc+av)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cm = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if uint32(cm) <= 23 {
		goto aj
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Q = (0-P)&7 + P
	R = Q + 24
	co = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if base.B2i32(uint32(co) < uint32(R))|base.B2i32(uint32(R) < uint32(P)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	if Q != 0 {
		h = Q
		goto n
	}
m:
	m.StepsLeft = b - 1
	cp = Fn2611(m, t, 24)
	a = m.M
	b = m.StepsLeft
	S = cp
ak:
	if S != 0 {
		h = S
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+73)) = uint8(cr)
	d = 0
	goto a
af:
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a7 - a8
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a9 = (ch + a8) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j+a9<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(ba)
	bb = ba
	goto ah
n:
	cs = 1036
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cs)
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bd
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = ad
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	cu = ct & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(cu)
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if uint32(cv) <= 23 {
		goto al
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)+4))
	U = (0-T)&7 + T
	V = U + 24
	cx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if base.B2i32(uint32(cx) < uint32(V))|base.B2i32(uint32(V) < uint32(T)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = V
	if U != 0 {
		f = U
		goto p
	}
o:
	m.StepsLeft = b - 1
	cy = Fn2611(m, v, 24)
	a = m.M
	b = m.StepsLeft
	W = cy
am:
	if W != 0 {
		f = W
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(cz)+73)) = uint8(cA)
	d = 0
	goto a
aj:
	m.StepsLeft = b - 1
	cn = Fn2612(m, t, 24)
	a = m.M
	b = m.StepsLeft
	S = cn
	goto ak
p:
	cB = 1084
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cD = cC & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cD)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = ad&-4294967296 | cY
	cZ = int64(uint64(ad) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(cZ)
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(cE))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 12
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = cF + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if be != 0 {
		goto an
	}
	bh = c + 72
	bi = 0
	m.StepsLeft = b - 1
	cH = Fn3324(m, i, bh, bi)
	a = m.M
	b = m.StepsLeft
	if cH == bi {
		goto h
	}
	bj = bh
ao:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cI != 3 {
		goto ap
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bn != 0 {
		goto aq
	}
	bp = c + 72
	bq = 0
	m.StepsLeft = b - 1
	cL = Fn3324(m, i, bp, bq)
	a = m.M
	b = m.StepsLeft
	if cL == bq {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	br = 1
	bs = cM + br
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bs
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bt = (cN - br) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bt
	X = bs
	Y = bt
	bu = bp
ar:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if cO != 14 {
		z = X
		aw = Y
		goto y
	}
	Z = X
	bv = Y
as:
	goto J
al:
	m.StepsLeft = b - 1
	cw = Fn2612(m, v, 24)
	a = m.M
	b = m.StepsLeft
	W = cw
	goto am
an:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = be - bf
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bg = (cG + bf) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bg
	bj = j + bg<<5
	goto ao
ap:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bk = 1
	bl = cJ + bk
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bl
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bm = (cK - bk) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bm
	Z = bl
	bv = bm
	goto as
aq:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	X = bn
	Y = bo
	bu = j + (bo+1)&3<<5
	goto ar
K:
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Z - bw
	bx = (bv + bw) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j+bx<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(by)
	bz = by
	goto M
L:
	d = 0
	goto a
N:
	d = 1
	goto a
}
func Fn2758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, bE, l, bF, bG, bH, bI, aR, aS, bJ, w, V, bK, bL, bM, aT int32
	var bN, W, aU, bO, bP, aV, bQ, aW, aX, X, s, Y, bR, aY, bS, Z int32
	var aa, ab, bT, bU, n, r, ac, ad, bV, x, bW, bX, y, ae, af, ag int32
	var bY, bZ, ah, b0, b1, h, aZ, b2, b3, a0, a1, a2, t, b4, z, b5 int32
	var b6, A, ai, aj, ak, b7, b8, al, b9, ca, d, cb, cc, cd, ce, B int32
	var cf, cg, C, am, an, ao, ch, ci, ap, c, cj, ck, cl, a3, D, cm int32
	var cn, E, aq, ar, as, co, cp, at, g, cq, cr, cs, ct, a4, cu, a5 int32
	var cv, cw, cx, cy, a6, cz, o, a7, cA, au, a8, cB, F, cC, cD, G int32
	var av, aw, ax, cE, cF, ay, az, cG, cH, H, cI, cJ, I, aA, aB, aC int32
	var cK, cL, aD, u, cM, cN, i, cO, cP, aE, cQ, aF, cR, aG, a9, ba int32
	var cS, J, cT, f, K, bb, aH, L, aI, cU, N, bc, cV, cW, cX, bd int32
	var cY, be, cZ, c0, c1, c2, bf, bg, bh, c3, c4, c5, c6, bi, bj, c7 int32
	var O, c8, c9, P, aJ, aK, aL, da, db, aM, e, dc, bk, dd, de, df int32
	var bl, bm, dg, dh, bn, di, dj, dk, p, dl, bo, bp, dm, dn, do, dp int32
	var dq, dr, bq, ds, q, dt, v, Q, du, dv, dw, br, bs, bt, dx, bu int32
	var bv, dy, dz, bw, dA, R, dB, dC, bx, S, dD, dE, T, aN, aO, aP int32
	var dF, dG, aQ, dH, dI, j, dJ, dK, dL, dM, k int32
	var dN, dO, dP, by, bz, bA, bB, bC, dQ, dR, bD, dS, dT, dU int64
	U = l1
	bE = m.G0
	l = bE - 16
	m.G0 = l
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+20)))
	if bI != 1 {
		goto y
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if uint32((aR-1014)&65535) < 4 {
		goto g
	}
	switch aR - 1018 {
	case 0, 2:
		goto g
	default:
	}
y:
	bJ = base.B2i32(U != 15)
	if bJ|l5 == 0 {
		goto z
	}
	if U != 15 {
		goto A
	}
	n = 117
	r = 0
b:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+14)) = uint8(ac)
	m.StepsLeft = b - 1
	ad = Fn2759(m, l0, l3, l+14, r)
	a = m.M
	b = m.StepsLeft
	if ad == ac {
		k = ac
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+14)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(bW) <= 27 {
		goto B
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	af = (0-ae)&7 + ae
	ag = af + 28
	bY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(bY) < uint32(ag))|base.B2i32(uint32(ag) < uint32(ae)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ag
	if af != 0 {
		h = af
		goto i
	}
h:
	m.StepsLeft = b - 1
	bZ = Fn2611(m, x, 28)
	a = m.M
	b = m.StepsLeft
	ah = bZ
C:
	if ah != 0 {
		h = ah
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b0)+73)) = uint8(b1)
	k = 0
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return k
g:
	aS = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 279, aS, 1)
	a = m.M
	b = m.StepsLeft
	k = aS
	goto a
A:
	t = l0 + 628
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dP = *(*int64)(unsafe.Add(a, uint32(t+b4<<5)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if uint32(b5) <= 31 {
		goto D
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aj = (0-ai)&7 + ai
	ak = aj + 32
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if base.B2i32(uint32(b7) < uint32(ak))|base.B2i32(uint32(ak) < uint32(ai)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ak
	if aj != 0 {
		d = aj
		goto k
	}
j:
	m.StepsLeft = b - 1
	b8 = Fn2611(m, z, 32)
	a = m.M
	b = m.StepsLeft
	al = b8
E:
	if al != 0 {
		d = al
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(b9)+73)) = uint8(ca)
	k = 0
	goto a
z:
	w = 0
	V = 117
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if bK != 1030 {
		n = V
		r = w
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if base.B2i32(bL != bM+5)|base.B2i32(aT != 536870934) == 0 {
		goto F
	}
	if aT != 536871040 {
		n = V
		r = w
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aU | 4096
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(W)+33)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bQ | 2048
	if int32(uint32(bO&64)>>6) != 0 {
		goto G
	}
	aW = 124
H:
	aX = 256
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if base.B2i32(Y&4 == 0)|Y&aX != 0 {
		Z = s
		aa = X
		goto l
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(s)+33)))
	if bR&64 != 0 {
		Z = s
		aa = X
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Y | 65536
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	Z = bS
	aa = aY
l:
	if int32(uint32(aU&aX)>>8) != 0 {
		goto I
	}
	ab = aW
J:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+33)))
	if bT&2 == 0 {
		n = ab
		r = w
		goto b
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+164)) = uint8(bU)
	n = ab
	r = w
	goto b
F:
	n = V
	r = l4
	goto b
G:
	aW = 126
	goto H
I:
	ab = 126
	goto J
i:
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	dO = int64(*(*uint32)(unsafe.Add(a, uint32(ad)+8)))
	if l5 != 0 {
		goto K
	}
	aZ = 1028
L:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	b3 = b2 & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(b3)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = dN | dO<<32
	if n == 126 {
		goto M
	}
	a0 = 122
N:
	if n == 124 {
		goto O
	}
	a1 = a0
P:
	if bV&1 != 0 {
		goto Q
	}
	a2 = n
R:
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(a2)
	k = h
	goto a
B:
	m.StepsLeft = b - 1
	bX = Fn2612(m, x, 28)
	a = m.M
	b = m.StepsLeft
	ah = bX
	goto C
K:
	aZ = 1022
	goto L
M:
	a0 = 127
	goto N
O:
	a1 = 125
	goto P
Q:
	a2 = a1
	goto R
k:
	cb = 1029
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cb)
	by = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = by
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = by
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 16
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cd = cc & 248
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cd)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(U)
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(t+ce<<5))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cf = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if uint32(cf) <= 31 {
		goto S
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)+4))
	an = (0-am)&7 + am
	ao = an + 32
	ch = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if base.B2i32(uint32(ch) < uint32(ao))|base.B2i32(uint32(ao) < uint32(am)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ao
	if an != 0 {
		c = an
		goto T
	}
m:
	m.StepsLeft = b - 1
	ci = Fn2611(m, B, 32)
	a = m.M
	b = m.StepsLeft
	ap = ci
U:
	if ap == 0 {
		goto c
	}
	c = ap
T:
	cj = 1040
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cj)
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bA
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cl = ck & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cl)
	a3 = base.I32_wrap_i64(bz) + 1
	bB = base.I64_extend_i32_u(a3)<<32 | bz
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bB
	D = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if uint32(cm) <= 31 {
		goto V
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ar = (0-aq)&7 + aq
	as = ar + 32
	co = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(co) < uint32(as))|base.B2i32(uint32(as) < uint32(aq)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = as
	if ar != 0 {
		g = ar
		goto W
	}
n:
	m.StepsLeft = b - 1
	cp = Fn2611(m, D, 32)
	a = m.M
	b = m.StepsLeft
	at = cp
X:
	if at == 0 {
		goto c
	}
	g = at
W:
	cq = 1023
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cq)
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bC
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bC
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cs = cr & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ct))) = g
	a4 = 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + a4
	cu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cu + a5
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(cw))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c + a4
	cx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cx + a5
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cz | 8192
	o = l0 + 956
	a7 = l0 + 624
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	au = cA << 5
	a8 = a7 + au
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+24)))
	if cB != 0 {
		goto Z
	}
	dR = *(*int64)(unsafe.Add(a, uint32(au+t)))
	cH = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cI = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if uint32(cI) <= 23 {
		goto aa
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aB = (0-aA)&7 + aA
	aC = aB + 24
	cK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if base.B2i32(uint32(cK) < uint32(aC))|base.B2i32(uint32(aC) < uint32(aA)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aC
	if aB != 0 {
		u = aB
		goto ab
	}
o:
	m.StepsLeft = b - 1
	cL = Fn2611(m, H, 24)
	a = m.M
	b = m.StepsLeft
	aD = cL
ac:
	if aD == 0 {
		goto c
	}
	u = aD
ab:
	cM = 1038
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(cM)
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(cN)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cH
	i = u
	bD = dR
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = bD
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	cP = cO & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(cP)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+752)))
	aF = a7 + cQ<<5
	cR = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	a9 = aE + (cR - aG) + 1
	ba = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cS == 22 {
		goto ae
	}
	J = aE + ba + (aG ^ -1)
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = 0
	cT = m.G0
	f = cT - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	if uint32(a9) < uint32(J) {
		goto ag
	}
ah:
	bh = 1
ai:
	m.G0 = f + 16
	if bh == 0 {
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+1036))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+960))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	m.StepsLeft = b - 1
	bi = Fn3179(m, c3, c4, c5, c6)
	a = m.M
	b = m.StepsLeft
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+964)) = bj
	if bi == bj {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dS = *(*int64)(unsafe.Add(a, uint32(t+c7<<5)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if uint32(c8) <= 23 {
		goto aj
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aK = (0-aJ)&7 + aJ
	aL = aK + 24
	da = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if base.B2i32(uint32(da) < uint32(aL))|base.B2i32(uint32(aL) < uint32(aJ)) != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aL
	if aK != 0 {
		e = aK
		goto ak
	}
p:
	m.StepsLeft = b - 1
	db = Fn2611(m, O, 24)
	a = m.M
	b = m.StepsLeft
	aM = db
al:
	if aM == 0 {
		goto c
	}
	e = aM
ak:
	dc = 1038
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(dc)
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bk
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = dS
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	de = dd & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(de)
	df = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	bl = df - 1023
	if 22 < uint32(bl) {
		goto q
	}
	bm = int32(1) << (uint(bl) % 32)
	if bm&7907328 != 0 {
		goto r
	}
	if bm&17 == 0 {
		goto q
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if dg&2 == 0 {
		goto r
	}
q:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dh | 2
r:
	bn = 12
	di = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(dj))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + bn
	dk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dk + 1
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	bo = dl - 1023
	if 22 < uint32(bo) {
		goto s
	}
	bp = int32(1) << (uint(bo) % 32)
	if bp&7907328 != 0 {
		goto t
	}
	if bp&17 == 0 {
		goto s
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if dm&2 == 0 {
		goto t
	}
s:
	dn = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = dn | 2
t:
	do = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(dp))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e + bn
	dq = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dq + 1
	dr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if ds != 22 {
		goto am
	}
	q = 0
	dt = m.G0
	v = dt - 16
	m.G0 = v
	m.StepsLeft = b - 1
	Q = Fn2649(m, l0, q, l3, 1, q, q)
	a = m.M
	b = m.StepsLeft
	if Q == q {
		R = q
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dv))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q + 12
	dw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dw + 1
	br = l0 + 948
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bs != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	dy = Fn3324(m, br, v+15, 1)
	a = m.M
	b = m.StepsLeft
	if dy == 0 {
		R = q
		goto e
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(v)+15)))
	bw = dz
ao:
	if bw&255 != 14 {
		goto ap
	}
	m.StepsLeft = b - 1
	dA = Fn3326(m, br, 96, l+15)
	a = m.M
	b = m.StepsLeft
	R = dA
e:
	m.G0 = v + 16
	if R != 0 {
		goto Y
	}
d:
	k = 0
	goto a
D:
	m.StepsLeft = b - 1
	b6 = Fn2612(m, z, 32)
	a = m.M
	b = m.StepsLeft
	al = b6
	goto E
am:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bq
	if l5 != 0 {
		goto aq
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dD = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if uint32(dD) <= 27 {
		goto ar
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aO = (0-aN)&7 + aN
	aP = aO + 28
	dF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if base.B2i32(uint32(dF) < uint32(aP))|base.B2i32(uint32(aP) < uint32(aN)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aP
	if aO != 0 {
		j = aO
		goto v
	}
u:
	m.StepsLeft = b - 1
	dG = Fn2611(m, S, 28)
	a = m.M
	b = m.StepsLeft
	aQ = dG
as:
	if aQ != 0 {
		j = aQ
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(dH)+73)) = uint8(dI)
	k = 0
	goto a
c:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(dB)+73)) = uint8(dC)
	goto d
S:
	m.StepsLeft = b - 1
	cg = Fn2612(m, B, 32)
	a = m.M
	b = m.StepsLeft
	ap = cg
	goto U
V:
	m.StepsLeft = b - 1
	cn = Fn2612(m, D, 32)
	a = m.M
	b = m.StepsLeft
	at = cn
	goto X
Z:
	dQ = *(*int64)(unsafe.Add(a, uint32(au+t)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if uint32(cC) <= 15 {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aw = (0-av)&7 + av
	ax = aw + 16
	cE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if base.B2i32(uint32(cE) < uint32(ax))|base.B2i32(uint32(ax) < uint32(av)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ax
	if aw != 0 {
		az = aw
		goto au
	}
w:
	m.StepsLeft = b - 1
	cF = Fn2611(m, F, 16)
	a = m.M
	b = m.StepsLeft
	ay = cF
av:
	if ay == 0 {
		goto c
	}
	az = ay
au:
	cG = 1045
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(cG)
	i = az
	bD = dQ
	goto ad
at:
	m.StepsLeft = b - 1
	cD = Fn2612(m, F, 16)
	a = m.M
	b = m.StepsLeft
	ay = cD
	goto av
aa:
	m.StepsLeft = b - 1
	cJ = Fn2612(m, H, 24)
	a = m.M
	b = m.StepsLeft
	aD = cJ
	goto ac
ae:
	J = aE + (ba - aG) - 2
	goto af
ag:
	K = a9
	bb = J
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = K + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	L = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if 0 <= L {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn3266(m, f, L, f+12, f+8)
	a = m.M
	b = m.StepsLeft
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if c0 == 0 {
		goto ay
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	c2 = Fn3267(m, o, c1)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		goto x
	}
az:
	bh = 0
	goto ai
x:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bf) < uint32(bg) {
		K = bf
		bb = bg
		goto aw
	}
	goto ah
ay:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if L != 13 {
		N = L
		goto f
	}
	aI = 10
	if uint32(bb) <= uint32(aH) {
		N = aI
		goto f
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cU != 10 {
		N = aI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K + 2
	N = aI
f:
	bc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bc == cV {
		goto aA
	}
	bd = bc
aB:
	cY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(cY+bd<<(uint(be)%32)))) = uint16(N)
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cZ + be
	goto x
aA:
	m.StepsLeft = b - 1
	cW = Fn2167(m, o, 1)
	a = m.M
	b = m.StepsLeft
	if cW == 0 {
		goto az
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bd = cX
	goto aB
aj:
	m.StepsLeft = b - 1
	c9 = Fn2612(m, O, 24)
	a = m.M
	b = m.StepsLeft
	aM = c9
	goto al
an:
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bs - bt
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bu = (dx + bt) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bu<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(bv)
	bw = bv
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 288, 0)
	a = m.M
	b = m.StepsLeft
	R = q
	goto e
aq:
	bx = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 316, bx, 1)
	a = m.M
	b = m.StepsLeft
	k = bx
	goto a
v:
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	dU = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	dJ = 1039
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(dJ)
	dK = 117
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	dM = dL & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(dM)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = dT | dU<<32
	k = j
	goto a
ar:
	m.StepsLeft = b - 1
	dE = Fn2612(m, S, 28)
	a = m.M
	b = m.StepsLeft
	aQ = dE
	goto as
}
func Fn2812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cs, c, k, aP, aQ, ct, aR, aS, cu, cv, ag, B, ah, aT, aU int32
	var cw, cx, N, aV, ai, aj, aW, cy, cz, cA, aX, cB, ak, cC, cD, cE int32
	var cF, aY, q, al, g, r, h, C, cG, D, cH, E, cI, O, cJ, P int32
	var aZ, Q, am, a0, a1, R, an, cK, ao, S, ap, aq, a2, a3, s, t int32
	var i, F, cL, G, cM, H, cN, T, cO, U, a4, V, ar, a5, a6, W int32
	var as, cP, at, X, au, av, a7, cQ, a8, I, Y, j, aw, a9, ba, Z int32
	var bb, cR, bc, l, bd, be, bf, cS, bg, bh, bi, cT, bj, cU, cV, bk int32
	var cW, bl, bm, bn, ax, cX, cY, bo, bp, cZ, bq, c0, ay, br, az, aa int32
	var n, aA, bs, bt, ab, bu, bv, bw, bx, by, c1, bz, c2, c3, bA, c4 int32
	var bB, aB, aC, c5, ac, c6, bC, aD, bD, bE, aE, c7, bF, c8, aF, c9 int32
	var bG, bH, J, K, x, y, u, L, da, o, p, ad, bI, db, bJ, dc int32
	var aG, dd, e, bK, aH, de, aI, ae, bL, bM, bN, bO, df, dg, bP, dh int32
	var di, dj, dk, bQ, dl, dm, dn, aJ, do, bR, dp, dq, dr, bS, ds, dt int32
	var du, dv, bT, dw, dx, aK, dy, bU, bV, dz, bW, bX, dA, dB, bY, dC int32
	var bZ, b0, dD, b1, dE, b2, aL, dF, b3, b4, dG, dH, b5, dI, dJ, dK int32
	var dL, dM, b6, aM, dN, b7, dO, b8, b9, dP, ca, dQ, cb, cc, f, cd int32
	var ce, dR, cf, cg, ch, dS, dT, z, ci, A, cj, aN, ck, cl, dU, aO int32
	var dV, cm, cn, dW, co, dX, cp, dY, cq, dZ, d int32
	var v float64
	var af, d0, cr int64
	_, _ = cK, cP
	w = 0
	cs = m.G0
	c = cs - 48
	m.G0 = c
	k = l0 + 936
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aP != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	cu = Fn3341(m, k, c+31, 2)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		d = w
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	ag = cv
u:
	if ag&255 == 57 {
		goto v
	}
	bc = ag
w:
	l = 0
	bd = bc & 255
	switch bd - 62 {
	case 0, 4:
		goto x
	case 1, 2, 3:
		J = l
		K = w
		x = l
		y = l
		u = w
		goto c
	default:
	}
	if bd == 101 {
		bD = 0
		goto i
	}
	J = l
	K = w
	x = l
	y = l
	u = w
c:
	L = l0 + 624
	da = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(L+da<<5))))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = p
	ad = 1
	switch o - 11 {
	case 0:
		goto y
	default:
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		f = ad
		goto b
	}
	b6 = 28
	aM = 255
	if base.B2i32(uint32((o-b6)&aM) < uint32(b6))|base.B2i32(uint32((o-73)&aM) < 6)|(base.B2i32(o == 17)|base.B2i32(uint32((o-56)&aM) < 16)) != 0 {
		goto f
	}
	switch o - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if uint32((o-25)&255) < 3 {
		goto f
	}
	if uint32(o) <= 125 {
		goto C
	}
	b7 = 8573029
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(c))) = 8511369
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c, 1)
	a = m.M
	b = m.StepsLeft
	d = p
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
t:
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aP - aQ
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aR = (ct + aQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aR<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aS)
	ag = aS
	goto u
i:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bE != 0 {
		goto E
	}
	aF = 0
	m.StepsLeft = b - 1
	c9 = Fn3341(m, k, c+31, aF)
	a = m.M
	b = m.StepsLeft
	if c9 == aF {
		goto F
	}
	bG = aF
	bH = 1
G:
	J = 0
	K = bG
	x = bD
	y = bH
	u = 1
	goto c
H:
	aD = 0
	J = aD
	K = aD
	x = 1
	y = aD
	u = 1
	goto c
I:
	bC = 0
	m.StepsLeft = b - 1
	Fn11114(m, k, 134, bC, 1)
	a = m.M
	b = m.StepsLeft
	d = bC
	goto a
J:
	c5 = m.G0
	ac = c5 - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ac))) = N
	m.StepsLeft = b - 1
	c6 = Fn10873(m, 8584077, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = c6
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bl != 0 {
		goto K
	}
	ax = 0
	m.StepsLeft = b - 1
	cX = Fn3341(m, k, c+30, ax)
	a = m.M
	b = m.StepsLeft
	if cX == ax {
		d = ax
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bo = 1
	bp = cY + bo
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bp
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bq = (cZ - bo) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bq
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	ay = c0
	br = bq
	az = bp
L:
	aa = 255
	n = ay & aa
	aA = 1
	bs = 28
	if base.B2i32(uint32((n-bs)&aa) < uint32(bs))|base.B2i32(uint32((n-73)&aa) < 6)|(base.B2i32(n == 17)|base.B2i32(uint32((n-56)&aa) < 16)) != 0 {
		ab = aA
		goto d
	}
	bt = n - 72
	if 35 <= uint32(bt&255) {
		goto M
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(bt))%64)))&1|base.B2i32(uint32((n-25)&255) < 3) != 0 {
		ab = aA
		goto d
	}
N:
	if 22 <= uint32(n) {
		ab = 0
		goto d
	}
	bu = int32(base.Ui32(int32(3934208))>>(uint(n)%32)) & 1
O:
	if bu != 0 {
		goto P
	}
	aB = l
	aC = w
Q:
	J = aB
	K = aC
	x = l
	y = l
	u = aB | aC
	goto c
R:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if be != 0 {
		goto S
	}
	bh = c + 32
	bi = 0
	m.StepsLeft = b - 1
	cT = Fn3341(m, k, bh, bi)
	a = m.M
	b = m.StepsLeft
	if cT == bi {
		goto j
	}
	bj = bh
T:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cU == I&255 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cV + bk
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cW - bk) & 3
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(I)
	if I&255 != 101 {
		goto H
	}
	bD = 1
	goto i
v:
	B = l0 + 624
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aT = B + ah<<5
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aU != 0 {
		goto U
	}
	ak = 0
	m.StepsLeft = b - 1
	cC = Fn3341(m, k, c+32, ak)
	a = m.M
	b = m.StepsLeft
	if cC == ak {
		d = ak
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cE = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aY = cD + 1
	q = cE
	al = cF
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (al - 1) & 3
	g = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(g)+532))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(r) < uint32(h) {
		goto W
	}
	m.StepsLeft = b - 1
	Fn10874(m, r, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = 255
	j = I & Y
	aw = 1
	a9 = 28
	if base.B2i32(uint32((j-a9)&Y) < uint32(a9))|base.B2i32(uint32((j-73)&Y) < 6)|(base.B2i32(j == 17)|base.B2i32(uint32((j-56)&Y) < 16)) != 0 {
		Z = aw
		goto e
	}
	ba = j - 72
	if 35 <= uint32(ba&255) {
		goto X
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(ba))%64)))&1|base.B2i32(uint32((j-25)&255) < 3) != 0 {
		Z = aw
		goto e
	}
Y:
	if 22 <= uint32(j) {
		Z = 0
		goto e
	}
	bb = int32(base.Ui32(int32(3934208))>>(uint(j)%32)) & 1
Z:
	if bb|base.B2i32(j == 101) != 0 {
		goto R
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	bc = cR
	goto w
U:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	N = cw - cx
	aV = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ai) <= uint32(aV) {
		goto I
	}
	if uint32(ai) <= uint32(N) {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(aW+N<<2)))
	if uint32(aj) < uint32(cy) {
		goto aa
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aW+aV<<2)))
	if !(uint32(cz) <= uint32(aj)) {
		cA = int32(*(*uint8)(unsafe.Add(a, uint32(B+(ah+1)&3<<5))))
		I = cA
		goto k
	}
aa:
	aX = (ah + 1) & 3
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(B+aX<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cB)
	aY = aU
	q = aj
	al = aX
	goto V
l:
	a3 = B + al<<5
	s = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(g)+532))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(t) < uint32(i) {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn10874(m, t, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn10874(m, R, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn10874(m, O, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn10874(m, E, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn10874(m, D, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(C+r<<2)))
	if uint32(cG) <= uint32(q) {
		goto ag
	}
	P = 0
ah:
	aZ = h - 2
	if uint32(aZ) <= uint32(P) {
		goto ai
	}
	Q = P
	am = aZ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 1
	a1 = int32(uint32(am-Q)>>(uint(a0)%32)) + Q
	R = a1 + a0
	if uint32(h) <= uint32(R) {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(C+R<<2)))
	cK = base.B2i32(uint32(q) < uint32(an))
	if uint32(q) < uint32(an) {
		goto ak
	}
	ao = am
al:
	if uint32(q) < uint32(an) {
		goto am
	}
	S = R
an:
	if uint32(S) < uint32(ao) {
		Q = S
		am = ao
		goto aj
	}
	ap = S
ao:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ap
	aq = ap
m:
	a2 = aq
	goto l
ag:
	D = r + 1
	if uint32(h) <= uint32(D) {
		goto af
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C+D<<2)))
	if uint32(q) < uint32(cH) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = D
	E = r + 2
	if uint32(h) <= uint32(E) {
		goto ae
	}
	cI = *(*int32)(unsafe.Add(a, uint32(C+E<<2)))
	if uint32(q) < uint32(cI) {
		aq = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = E
	O = r + 3
	if uint32(h) <= uint32(O) {
		goto ad
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(C+O<<2)))
	if uint32(q) < uint32(cJ) {
		aq = E
		goto m
	}
	P = O
	goto ah
ap:
	a2 = r
	goto l
ai:
	ap = P
	goto ao
ak:
	ao = a1
	goto al
am:
	S = Q
	goto an
n:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a2 != a7 {
		goto aq
	}
	a8 = cQ
ar:
	I = a8
	goto k
as:
	m.StepsLeft = b - 1
	Fn10874(m, W, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn10874(m, T, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn10874(m, H, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn10874(m, G, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(F+t<<2)))
	if uint32(cL) <= uint32(s) {
		goto aw
	}
	U = 0
ax:
	a4 = i - 2
	if uint32(a4) <= uint32(U) {
		goto ay
	}
	V = U
	ar = a4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 1
	a6 = int32(uint32(ar-V)>>(uint(a5)%32)) + V
	W = a6 + a5
	if uint32(i) <= uint32(W) {
		goto as
	}
	as = *(*int32)(unsafe.Add(a, uint32(F+W<<2)))
	cP = base.B2i32(uint32(s) < uint32(as))
	if uint32(s) < uint32(as) {
		goto aA
	}
	at = ar
aB:
	if uint32(s) < uint32(as) {
		goto aC
	}
	X = W
aD:
	if uint32(X) < uint32(at) {
		V = X
		ar = at
		goto az
	}
	au = X
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = au
	av = au
o:
	a7 = av
	goto n
aw:
	G = t + 1
	if uint32(i) <= uint32(G) {
		goto av
	}
	cM = *(*int32)(unsafe.Add(a, uint32(F+G<<2)))
	if uint32(s) < uint32(cM) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = G
	H = t + 2
	if uint32(i) <= uint32(H) {
		goto au
	}
	cN = *(*int32)(unsafe.Add(a, uint32(F+H<<2)))
	if uint32(s) < uint32(cN) {
		av = G
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = H
	T = t + 3
	if uint32(i) <= uint32(T) {
		goto at
	}
	cO = *(*int32)(unsafe.Add(a, uint32(F+T<<2)))
	if uint32(s) < uint32(cO) {
		av = H
		goto o
	}
	U = T
	goto ax
aF:
	a7 = t
	goto n
ay:
	au = U
	goto aE
aA:
	at = a6
	goto aB
aC:
	X = V
	goto aD
aq:
	a8 = 1
	goto ar
e:
	bb = Z
	goto Z
X:
	if uint32((j-25)&255) < 3 {
		Z = aw
		goto e
	}
	goto Y
S:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = be - bf
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bg = (cS + bf) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bg
	bj = B + bg<<5
	goto T
K:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(bm+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(bn)
	ay = bn
	br = bm
	az = bl
	goto L
d:
	bu = ab
	goto O
M:
	if uint32((n-25)&255) < 3 {
		ab = aA
		goto d
	}
	goto N
P:
	if az != 0 {
		goto aG
	}
	bx = c + 32
	by = 0
	m.StepsLeft = b - 1
	c1 = Fn3341(m, k, bx, by)
	a = m.M
	b = m.StepsLeft
	if c1 == by {
		goto p
	}
	bz = bx
aH:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if c2 == ay&255 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c3 + bA
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (c4 - bA) & 3
p:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	aB = base.B2i32(bB == 66)
	aC = base.B2i32(bB == 62)
	goto Q
aG:
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = az - bv
	bw = (br + bv) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bw
	bz = l0 + bw<<5 + 624
	goto aH
E:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bE - aE
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bF = (c7 + aE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bF
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bF<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(c8)
	bG = 0
	bH = aE
	goto G
F:
	d = 0
	goto a
b:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cd != 0 {
		goto aI
	}
	ch = 0
	m.StepsLeft = b - 1
	dS = Fn3341(m, k, c+32, ch)
	a = m.M
	b = m.StepsLeft
	if dS == ch {
		d = p
		goto a
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	z = dT
aJ:
	if z&255 == 5 {
		goto aK
	}
	if l2 != 2 {
		goto aL
	}
	if z&255 == 15 {
		goto g
	}
	if u&1 != 0 {
		goto aM
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	co = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dW + co
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dX - co) & 3
	*(*int32)(unsafe.Add(a, uint32(l4))) = 11
	d = f
	goto a
z:
	if l2 != 2 {
		goto aN
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bZ = L + dC<<5
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if uint32((b0-17)&255) <= 1 {
		goto aO
	}
	b1 = (b0 - 25) & 255
	if uint32(b1) <= 81 {
		goto aP
	}
	b2 = 0
aQ:
	aL = b2
aR:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aL
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cr = *(*int64)(unsafe.Add(a, uint32(l0+dF<<5+628)))
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(b3)
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(b3)
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cr
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(b5)+160))
	dJ = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dL
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cr
	m.StepsLeft = b - 1
	dM = Fn3150(m, dG, dH, aL, b4, dI, dK, c+16)
	a = m.M
	b = m.StepsLeft
	if dM != 0 {
		f = 20
		goto b
	}
	d = p
	goto a
y:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if dt == 0 {
		goto q
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if du != 1 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+88)))
	dx = dw | 8
	*(*uint16)(unsafe.Add(a, uint32(bT)+88)) = uint16(dx)
q:
	aK = 0
	m.StepsLeft = b - 1
	dy = Fn2781(m, l0, aK, l1, 1, aK)
	a = m.M
	b = m.StepsLeft
	if dy == aK {
		d = p
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bU != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	dA = Fn3341(m, k, c+32, 2)
	a = m.M
	b = m.StepsLeft
	if dA == 0 {
		d = p
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bY = dB
aT:
	if bY&255 == 12 {
		f = ad
		goto b
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 190, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = p
	goto a
B:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bR = *(*int32)(unsafe.Add(a, uint32(L+do<<5)+16))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bR
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dq = Fn3181(m, dp+240, bR, c+32)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		f = ad
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bS = l0 + dr<<5
	ds = *(*int32)(unsafe.Add(a, uint32(bS+640)))
	d0 = *(*int64)(unsafe.Add(a, uint32(bS+628)))
	*(*int64)(unsafe.Add(a, uint32(l0)+924)) = d0
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = ds
	f = 32
	goto b
A:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bJ = db + 240
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	v = *(*float64)(unsafe.Add(a, uint32(L+dc<<5)+16))
	aG = 0
	dd = m.G0
	e = dd - 48
	m.G0 = e
	if base.B2i32(base.F64_ge(v, float64(-2.147483648e+09)) == aG)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(v)&9223372036854775807))|(base.B2i32(base.F64_le(v, float64(2.147483647e+09)) == aG)|base.F64_ne(v, base.F64_trunc(v))) == aG {
		goto aU
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	di = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if di&1 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	dj = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if dj == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = 6
	*(*int64)(unsafe.Add(a, _consts[19])) = 94489280506
	dk = 101
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(dk)
	*(*int32)(unsafe.Add(a, _consts[21])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[22])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[23])) = 9
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
r:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e
	m.StepsLeft = b - 1
	Fn10886(m, v, e+36)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(bQ+dl))) = uint8(dm)
	m.StepsLeft = b - 1
	dn = Fn3173(m, bJ, bI, e, bQ)
	a = m.M
	b = m.StepsLeft
	aJ = dn
aV:
	m.G0 = e + 48
	if aJ == 0 {
		d = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aJ
	f = ad
	goto b
aU:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	aH = base.I32_trunc_sat_f64_s(v)
	if aH < bK {
		goto aW
	}
	aI = e
	ae = aH
aX:
	bL = e + 12
	bM = bL - aI
	if bM <= 9 {
		goto aY
	}
aZ:
	m.StepsLeft = b - 1
	dg = Fn622(m, aI, ae)
	a = m.M
	b = m.StepsLeft
	bP = dg
a0:
	m.StepsLeft = b - 1
	dh = Fn3173(m, bJ, bI, e, bP-e)
	a = m.M
	b = m.StepsLeft
	aJ = dh
	goto aV
aW:
	de = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(de)
	aI = e | 1
	ae = 0 - aH
	goto aX
aY:
	bN = 1
	bO = int32(uint32((32-base.I32_clz(ae|bN))*1233) >> 12)
	df = *(*int32)(unsafe.Add(a, uint32(bO<<2)+uint32(_consts[25])))
	if bM < bO-base.B2i32(uint32(ae) < uint32(df))+bN {
		bP = bL
		goto a0
	}
	goto aZ
aS:
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bU - bV
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bW = (dz + bV) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bW<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bX)
	bY = bX
	goto aT
aN:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 317, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = p
	goto a
aO:
	dD = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	aL = dD
	goto aR
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(b1<<2)+uint32(_consts[17])))
	b2 = dE
	goto aQ
f:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b8 = L + dO<<5
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if uint32((b9-17)&255) <= 1 {
		goto a1
	}
	ca = (b9 - 25) & 255
	if uint32(ca) <= 81 {
		goto a2
	}
	cb = 0
a3:
	cc = cb
a4:
	*(*int32)(unsafe.Add(a, uint32(l5))) = cc
	f = 15
	goto b
C:
	dN = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[26])))
	b7 = dN
	goto D
a1:
	dP = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	cc = dP
	goto a4
a2:
	dQ = *(*int32)(unsafe.Add(a, uint32(ca<<2)+uint32(_consts[17])))
	cb = dQ
	goto a3
aI:
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cd - ce
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cf = (dR + ce) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cf<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cg)
	z = cg
	goto aJ
aK:
	if u&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
		d = f
		goto a
	}
	ci = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, ci, 1)
	a = m.M
	b = m.StepsLeft
	d = ci
	goto a
g:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dY + cq
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dZ - cq) & 3
	if x&y != 0 {
		goto a5
	}
	if y != 0 {
		goto a6
	}
	if x != 0 {
		goto a7
	}
	if K != 0 {
		goto a8
	}
	if J != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	d = f
	goto a
h:
	cp = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 188, cp, 1)
	a = m.M
	b = m.StepsLeft
	d = cp
	goto a
aL:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	cj = 28
	aN = 255
	if base.B2i32(uint32((A-cj)&aN) < uint32(cj))|base.B2i32(uint32((A-73)&aN) < 6)|(base.B2i32(A == 17)|base.B2i32(uint32((A-56)&aN) < 16)) != 0 {
		goto s
	}
	switch A - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto s
	default:
	}
	if 2 < uint32((A-25)&255) {
		goto ba
	}
s:
	ck = z & 255
	switch ck - 3 {
	case 0, 11:
		goto bb
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto h
	case 12:
		goto g
	default:
	}
	if ck != 110 {
		goto h
	}
bb:
	if u&1 != 0 {
		goto bc
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dU + aO
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dV - aO) & 3
	if z&255 == 110 {
		goto bd
	}
	cm = aO
be:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cm
	d = f
	goto a
ba:
	if z&255 != 15 {
		goto h
	}
	goto g
bc:
	cl = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, cl, 1)
	a = m.M
	b = m.StepsLeft
	d = cl
	goto a
bd:
	cm = 2
	goto be
aM:
	cn = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, cn, 1)
	a = m.M
	b = m.StepsLeft
	d = cn
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	d = f
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 6
	d = f
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	d = f
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = f
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	d = f
	goto a
}
func Fn2879(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bD, c, i, ae, af, bE, ag, ah, bF, bG, ai, aj, ak, bH, al, am int32
	var an, bI, ao, bJ, ap, bK, aq, ar, as, bL, at, au, j, av, z, aw int32
	var ax, ay, az, aA, bM, bN, k, aB, aC, aD, A, bO, aE, aF, bP, bQ int32
	var bR, aG, aH, bS, aI, g, aJ, aK, l, B, aL, aM, aN, p, aO, aP int32
	var C, bT, aQ, aR, aS, D, E, F, aT, aU, aV, bU, n, G, H, aW int32
	var q, aX, aY, I, bV, aZ, bW, bX, J, bY, bZ, b0, b1, b2, b3, a0 int32
	var b4, r, b5, b6, s, K, L, N, b7, b8, O, b9, ca, e, cb, a1 int32
	var cc, cd, a2, a3, ce, a4, a5, cf, cg, a6, a7, a8, ch, a9, ba, ci int32
	var cj, bb, ck, bc, cl, t, cm, cn, u, P, Q, R, co, cp, S, cq int32
	var cr, h, cs, bd, ct, cu, v, cv, cw, w, T, U, V, cx, cy, W int32
	var cz, cA, f, cB, cC, cD, cE, cF, be, bf, cG, bg, bh, bi, cH, bj int32
	var cI, cJ, bk, bl, cK, bm, bn, bo, bp, bq, cL, cM, br, bs, cN, bt int32
	var X, Y, bu, cO, Z, bv, bw, bx, by, cP, cQ, bz, bA, d, bB, aa int32
	var bC, cR, cS, cT, ab, ac, cU, cV, x, y, cW, o, cX, ad, cY, cZ int64
	bD = m.G0
	c = bD - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = 0
	i = l0 + 948
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ae != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	bF = Fn3351(m, i, c+40, 2)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		goto r
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	ai = bG
s:
	if ai&255 == 13 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 324, 0, 1)
	a = m.M
	b = m.StepsLeft
r:
	aa = 0
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return aa
t:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 27
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aj != 0 {
		goto u
	}
	am = c + 16
	an = 0
	m.StepsLeft = b - 1
	bI = Fn3351(m, i, am, an)
	a = m.M
	b = m.StepsLeft
	if bI == an {
		goto v
	}
	ao = am
w:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bJ != 14 {
		goto x
	}
	d = 1
a:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bB == 0 {
		aa = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	aa = d
	goto d
q:
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ae - af
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ag = (bE + af) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ag<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ah)
	ai = ah
	goto s
x:
	ap = l0 + 756
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = 1
	ar = bK + aq
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar
	as = l0 + 752
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	at = (bL - aq) & 3
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = l0 + 628
	j = l0 + 624
	av = l0 + 640
	z = ar
	aw = at
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto z
	}
	aA = 0
	m.StepsLeft = b - 1
	bM = Fn3351(m, i, c+39, aA)
	a = m.M
	b = m.StepsLeft
	if bM == aA {
		goto A
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	k = bN
B:
	aB = 28
	aC = 255
	if base.B2i32(uint32((k-aB)&aC) < uint32(aB))|base.B2i32(uint32((k-73)&aC) < 6) != 0 {
		goto b
	}
	aD = 255
	A = k & aD
	if base.B2i32(A == 17)|base.B2i32(uint32((k-56)&aD) < 16) != 0 {
		goto b
	}
	switch A - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto b
	default:
	}
	if 2 < uint32((k-25)&255) {
		goto C
	}
b:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aE = j + bO<<5
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if 1 < uint32((aF-17)&255) {
		goto D
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	g = bP
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	aJ = -2
	aK = g * -1640531527
	if uint32(aK) <= 1 {
		goto E
	}
	l = aK & aJ
F:
	B = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if B == 0 {
		goto G
	}
	bC = *(*int64)(unsafe.Add(a, uint32(c)+40))
	aL = base.I32_wrap_i64(bC) & 255
	aM = int32(uint32(l) >> (uint(aL) % 32))
	aN = 2
	p = B + aM<<(uint(aN)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = p
	aO = 32 - aL
	aP = p + int32(1)<<(uint(aO)%32)<<(uint(aN)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aP
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		goto H
	}
	if C&-2 != l {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if g != bT {
		goto f
	}
	cS = *(*int64)(unsafe.Add(a, uint32(c)+72))
	o = cS
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	if base.I32_wrap_i64(o) == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(o)>>32)))))
	if uint32(bW) < 2 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	J = Fn3183(m, bX+240, g)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	m.StepsLeft = b - 1
	Fn11114(m, l0, 325, c, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
v:
	d = 0
	goto a
u:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aj - ak
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	al = (bH + ak) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = al
	ao = l0 + al<<5 + 624
	goto w
h:
	d = 0
	goto a
J:
	if Z != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	cP = Fn3351(m, i, c+16, 2)
	a = m.M
	b = m.StepsLeft
	if cP == 0 {
		goto L
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bz = cQ
M:
	if bz&255 == 14 {
		goto N
	}
	bA = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 329, bA, 1)
	a = m.M
	b = m.StepsLeft
	d = bA
	goto a
z:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = z - ax
	ay = (aw + ax) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j+ay<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(az)
	k = az
	goto B
A:
	d = 0
	goto a
D:
	aH = (aF - 25) & 255
	if uint32(aH) <= 81 {
		goto O
	}
	aI = 0
P:
	g = aI
	goto e
C:
	if A != 20 {
		aG = 0
		m.StepsLeft = b - 1
		Fn11114(m, l0, 328, aG, 1)
		a = m.M
		b = m.StepsLeft
		d = aG
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bR = *(*int32)(unsafe.Add(a, uint32(av+bQ<<5)))
	g = bR
	goto e
O:
	bS = *(*int32)(unsafe.Add(a, uint32(aH<<2)+uint32(_consts[17])))
	aI = bS
	goto P
E:
	l = aJ
	goto F
c:
	m.StepsLeft = b - 1
	b0 = Fn2746(m, c+40, c+16, c+32)
	a = m.M
	b = m.StepsLeft
	if b0 == 0 {
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cX = *(*int64)(unsafe.Add(a, uint32(au+b3<<5)))
	if g == 536870925 {
		goto R
	}
S:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(b5) <= 23 {
		goto T
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+4))
	L = (0-K)&7 + K
	N = L + 24
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(b7) < uint32(N))|base.B2i32(uint32(N) < uint32(K)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	if L != 0 {
		e = L
		goto j
	}
i:
	m.StepsLeft = b - 1
	b8 = Fn2611(m, r, 24)
	a = m.M
	b = m.StepsLeft
	O = b8
U:
	if O != 0 {
		e = O
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(b9)+73)) = uint8(ca)
	d = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	goto c
H:
	cR = *(*int64)(unsafe.Add(a, uint32(c)+72))
	o = cR
	goto g
f:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(aQ)
	aR = -1
	cT = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aS = p
	D = 1
	E = C
	F = B
	aT = aM
	aU = aQ
	ab = bC
	ac = cT
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = c - -64
	if aU != 0 {
		n = F
		G = aV
		x = ab
		y = ac
		H = 1
		goto k
	}
	if E == 1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = E | 1
	cV = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	n = bU
	G = c + 72
	x = cV
	y = ac
	H = 0
k:
	aW = (D + aT) & int32(int64(aR<<(uint(aO)%32))^int64(aR))
	q = n + aW<<2
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	if n != 0 {
		goto X
	}
	aX = 0
Y:
	aY = q + aX<<2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aY
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if I != 0 {
		goto Z
	}
	aZ = G
aa:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = y
	cW = *(*int64)(unsafe.Add(a, uint32(aZ)))
	o = cW
	goto g
W:
	cU = *(*int64)(unsafe.Add(a, uint32(c)+72))
	n = F
	G = aV
	x = ab
	y = cU
	H = 1
	goto k
X:
	aX = int32(1) << (uint(32-base.I32_wrap_i64(x)&255) % 32)
	goto Y
l:
	aS = q
	D = D + 1
	E = I
	F = n
	aT = aW
	aU = H
	ab = x
	ac = y
	goto V
Z:
	if I&-2 != l {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if g != bV {
		goto l
	}
	aZ = c + 72
	goto aa
I:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(bY)+73)) = uint8(bZ)
	d = 0
	goto a
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b1)+73)) = uint8(b2)
	d = 0
	goto a
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(a0)+168))
	*(*int32)(unsafe.Add(a, uint32(a0)+168)) = b4 + 1
	goto S
j:
	cb = 1030
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cb)
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a1
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = cX
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cd = cc & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cd)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a2 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cf = Fn3351(m, i, c+72, 2)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		goto ac
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	a6 = cg
ad:
	if a6&255 == 5 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 326, 0, 1)
	a = m.M
	b = m.StepsLeft
ac:
	d = 0
	goto a
T:
	m.StepsLeft = b - 1
	b6 = Fn2612(m, r, 24)
	a = m.M
	b = m.StepsLeft
	O = b6
	goto U
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if a7 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	ci = Fn3351(m, i, c+72, 2)
	a = m.M
	b = m.StepsLeft
	if ci == 0 {
		goto ag
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	bb = cj
ah:
	if bb&255 == 20 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 327, 0, 1)
	a = m.M
	b = m.StepsLeft
ag:
	d = 0
	goto a
ab:
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a2 - a3
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a4 = (ce + a3) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+a4<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(a5)
	a6 = a5
	goto ad
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bc = ck << 5
	ad = *(*int64)(unsafe.Add(a, uint32(au+bc)))
	cl = *(*int32)(unsafe.Add(a, uint32(bc+av)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cm = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if uint32(cm) <= 23 {
		goto aj
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Q = (0-P)&7 + P
	R = Q + 24
	co = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if base.B2i32(uint32(co) < uint32(R))|base.B2i32(uint32(R) < uint32(P)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = R
	if Q != 0 {
		h = Q
		goto n
	}
m:
	m.StepsLeft = b - 1
	cp = Fn2611(m, t, 24)
	a = m.M
	b = m.StepsLeft
	S = cp
ak:
	if S != 0 {
		h = S
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+73)) = uint8(cr)
	d = 0
	goto a
af:
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = a7 - a8
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	a9 = (ch + a8) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = a9
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j+a9<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(ba)
	bb = ba
	goto ah
n:
	cs = 1036
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cs)
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bd
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = ad
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	cu = ct & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(cu)
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if uint32(cv) <= 23 {
		goto al
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)+4))
	U = (0-T)&7 + T
	V = U + 24
	cx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if base.B2i32(uint32(cx) < uint32(V))|base.B2i32(uint32(V) < uint32(T)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = V
	if U != 0 {
		f = U
		goto p
	}
o:
	m.StepsLeft = b - 1
	cy = Fn2611(m, v, 24)
	a = m.M
	b = m.StepsLeft
	W = cy
am:
	if W != 0 {
		f = W
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(cz)+73)) = uint8(cA)
	d = 0
	goto a
aj:
	m.StepsLeft = b - 1
	cn = Fn2612(m, t, 24)
	a = m.M
	b = m.StepsLeft
	S = cn
	goto ak
p:
	cB = 1084
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cB)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	cD = cC & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cD)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = ad&-4294967296 | cY
	cZ = int64(uint64(ad) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(cZ)
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(cE))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 12
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = cF + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if be != 0 {
		goto an
	}
	bh = c + 72
	bi = 0
	m.StepsLeft = b - 1
	cH = Fn3351(m, i, bh, bi)
	a = m.M
	b = m.StepsLeft
	if cH == bi {
		goto h
	}
	bj = bh
ao:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cI != 3 {
		goto ap
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bn != 0 {
		goto aq
	}
	bp = c + 72
	bq = 0
	m.StepsLeft = b - 1
	cL = Fn3351(m, i, bp, bq)
	a = m.M
	b = m.StepsLeft
	if cL == bq {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	br = 1
	bs = cM + br
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bs
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bt = (cN - br) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bt
	X = bs
	Y = bt
	bu = bp
ar:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if cO != 14 {
		z = X
		aw = Y
		goto y
	}
	Z = X
	bv = Y
as:
	goto J
al:
	m.StepsLeft = b - 1
	cw = Fn2612(m, v, 24)
	a = m.M
	b = m.StepsLeft
	W = cw
	goto am
an:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = be - bf
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bg = (cG + bf) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bg
	bj = j + bg<<5
	goto ao
ap:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bk = 1
	bl = cJ + bk
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bl
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bm = (cK - bk) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bm
	Z = bl
	bv = bm
	goto as
aq:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	X = bn
	Y = bo
	bu = j + (bo+1)&3<<5
	goto ar
K:
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Z - bw
	bx = (bv + bw) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j+bx<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(by)
	bz = by
	goto M
L:
	d = 0
	goto a
N:
	d = 1
	goto a
}
func Fn2936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cs, c, k, aP, aQ, ct, aR, aS, cu, cv, ag, B, ah, aT, aU int32
	var cw, cx, N, aV, ai, aj, aW, cy, cz, cA, aX, cB, ak, cC, cD, cE int32
	var cF, aY, q, al, g, r, h, C, cG, D, cH, E, cI, O, cJ, P int32
	var aZ, Q, am, a0, a1, R, an, cK, ao, S, ap, aq, a2, a3, s, t int32
	var i, F, cL, G, cM, H, cN, T, cO, U, a4, V, ar, a5, a6, W int32
	var as, cP, at, X, au, av, a7, cQ, a8, I, Y, j, aw, a9, ba, Z int32
	var bb, cR, bc, l, bd, be, bf, cS, bg, bh, bi, cT, bj, cU, cV, bk int32
	var cW, bl, bm, bn, ax, cX, cY, bo, bp, cZ, bq, c0, ay, br, az, aa int32
	var n, aA, bs, bt, ab, bu, bv, bw, bx, by, c1, bz, c2, c3, bA, c4 int32
	var bB, aB, aC, c5, ac, c6, bC, aD, bD, bE, aE, c7, bF, c8, aF, c9 int32
	var bG, bH, J, K, x, y, u, L, da, o, p, ad, bI, db, bJ, dc int32
	var aG, dd, e, bK, aH, de, aI, ae, bL, bM, bN, bO, df, dg, bP, dh int32
	var di, dj, dk, bQ, dl, dm, dn, aJ, do, bR, dp, dq, dr, bS, ds, dt int32
	var du, dv, bT, dw, dx, aK, dy, bU, bV, dz, bW, bX, dA, dB, bY, dC int32
	var bZ, b0, dD, b1, dE, b2, aL, dF, b3, b4, dG, dH, b5, dI, dJ, dK int32
	var dL, dM, b6, aM, dN, b7, dO, b8, b9, dP, ca, dQ, cb, cc, f, cd int32
	var ce, dR, cf, cg, ch, dS, dT, z, ci, A, cj, aN, ck, cl, dU, aO int32
	var dV, cm, cn, dW, co, dX, cp, dY, cq, dZ, d int32
	var v float64
	var af, d0, cr int64
	_, _ = cK, cP
	w = 0
	cs = m.G0
	c = cs - 48
	m.G0 = c
	k = l0 + 936
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aP != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	cu = Fn3359(m, k, c+31, 2)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		d = w
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	ag = cv
u:
	if ag&255 == 57 {
		goto v
	}
	bc = ag
w:
	l = 0
	bd = bc & 255
	switch bd - 62 {
	case 0, 4:
		goto x
	case 1, 2, 3:
		J = l
		K = w
		x = l
		y = l
		u = w
		goto c
	default:
	}
	if bd == 101 {
		bD = 0
		goto i
	}
	J = l
	K = w
	x = l
	y = l
	u = w
c:
	L = l0 + 624
	da = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(L+da<<5))))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = p
	ad = 1
	switch o - 11 {
	case 0:
		goto y
	default:
	case 7:
		goto z
	case 8:
		goto A
	case 9:
		goto B
	case 10:
		f = ad
		goto b
	}
	b6 = 28
	aM = 255
	if base.B2i32(uint32((o-b6)&aM) < uint32(b6))|base.B2i32(uint32((o-73)&aM) < 6)|(base.B2i32(o == 17)|base.B2i32(uint32((o-56)&aM) < 16)) != 0 {
		goto f
	}
	switch o - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if uint32((o-25)&255) < 3 {
		goto f
	}
	if uint32(o) <= 125 {
		goto C
	}
	b7 = 8573029
D:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(c))) = 8511369
	m.StepsLeft = b - 1
	Fn11114(m, l0, 296, c, 1)
	a = m.M
	b = m.StepsLeft
	d = p
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
t:
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aP - aQ
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aR = (ct + aQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aR<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(aS)
	ag = aS
	goto u
i:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bE != 0 {
		goto E
	}
	aF = 0
	m.StepsLeft = b - 1
	c9 = Fn3359(m, k, c+31, aF)
	a = m.M
	b = m.StepsLeft
	if c9 == aF {
		goto F
	}
	bG = aF
	bH = 1
G:
	J = 0
	K = bG
	x = bD
	y = bH
	u = 1
	goto c
H:
	aD = 0
	J = aD
	K = aD
	x = 1
	y = aD
	u = 1
	goto c
I:
	bC = 0
	m.StepsLeft = b - 1
	Fn11114(m, k, 134, bC, 1)
	a = m.M
	b = m.StepsLeft
	d = bC
	goto a
J:
	c5 = m.G0
	ac = c5 - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ac))) = N
	m.StepsLeft = b - 1
	c6 = Fn10873(m, 8584077, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = c6
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bl != 0 {
		goto K
	}
	ax = 0
	m.StepsLeft = b - 1
	cX = Fn3359(m, k, c+30, ax)
	a = m.M
	b = m.StepsLeft
	if cX == ax {
		d = ax
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bo = 1
	bp = cY + bo
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bp
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bq = (cZ - bo) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bq
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	ay = c0
	br = bq
	az = bp
L:
	aa = 255
	n = ay & aa
	aA = 1
	bs = 28
	if base.B2i32(uint32((n-bs)&aa) < uint32(bs))|base.B2i32(uint32((n-73)&aa) < 6)|(base.B2i32(n == 17)|base.B2i32(uint32((n-56)&aa) < 16)) != 0 {
		ab = aA
		goto d
	}
	bt = n - 72
	if 35 <= uint32(bt&255) {
		goto M
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(bt))%64)))&1|base.B2i32(uint32((n-25)&255) < 3) != 0 {
		ab = aA
		goto d
	}
N:
	if 22 <= uint32(n) {
		ab = 0
		goto d
	}
	bu = int32(base.Ui32(int32(3934208))>>(uint(n)%32)) & 1
O:
	if bu != 0 {
		goto P
	}
	aB = l
	aC = w
Q:
	J = aB
	K = aC
	x = l
	y = l
	u = aB | aC
	goto c
R:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if be != 0 {
		goto S
	}
	bh = c + 32
	bi = 0
	m.StepsLeft = b - 1
	cT = Fn3359(m, k, bh, bi)
	a = m.M
	b = m.StepsLeft
	if cT == bi {
		goto j
	}
	bj = bh
T:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if cU == I&255 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cV + bk
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (cW - bk) & 3
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(I)
	if I&255 != 101 {
		goto H
	}
	bD = 1
	goto i
v:
	B = l0 + 624
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aT = B + ah<<5
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aU != 0 {
		goto U
	}
	ak = 0
	m.StepsLeft = b - 1
	cC = Fn3359(m, k, c+32, ak)
	a = m.M
	b = m.StepsLeft
	if cC == ak {
		d = ak
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cE = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aY = cD + 1
	q = cE
	al = cF
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (al - 1) & 3
	g = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(g)+532))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(r) < uint32(h) {
		goto W
	}
	m.StepsLeft = b - 1
	Fn10874(m, r, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = 255
	j = I & Y
	aw = 1
	a9 = 28
	if base.B2i32(uint32((j-a9)&Y) < uint32(a9))|base.B2i32(uint32((j-73)&Y) < 6)|(base.B2i32(j == 17)|base.B2i32(uint32((j-56)&Y) < 16)) != 0 {
		Z = aw
		goto e
	}
	ba = j - 72
	if 35 <= uint32(ba&255) {
		goto X
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(ba))%64)))&1|base.B2i32(uint32((j-25)&255) < 3) != 0 {
		Z = aw
		goto e
	}
Y:
	if 22 <= uint32(j) {
		Z = 0
		goto e
	}
	bb = int32(base.Ui32(int32(3934208))>>(uint(j)%32)) & 1
Z:
	if bb|base.B2i32(j == 101) != 0 {
		goto R
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	bc = cR
	goto w
U:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	N = cw - cx
	aV = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ai) <= uint32(aV) {
		goto I
	}
	if uint32(ai) <= uint32(N) {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(aW+N<<2)))
	if uint32(aj) < uint32(cy) {
		goto aa
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aW+aV<<2)))
	if !(uint32(cz) <= uint32(aj)) {
		cA = int32(*(*uint8)(unsafe.Add(a, uint32(B+(ah+1)&3<<5))))
		I = cA
		goto k
	}
aa:
	aX = (ah + 1) & 3
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(B+aX<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cB)
	aY = aU
	q = aj
	al = aX
	goto V
l:
	a3 = B + al<<5
	s = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	t = *(*int32)(unsafe.Add(a, uint32(g)+532))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(t) < uint32(i) {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn10874(m, t, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn10874(m, R, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn10874(m, O, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn10874(m, E, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn10874(m, D, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(C+r<<2)))
	if uint32(cG) <= uint32(q) {
		goto ag
	}
	P = 0
ah:
	aZ = h - 2
	if uint32(aZ) <= uint32(P) {
		goto ai
	}
	Q = P
	am = aZ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 1
	a1 = int32(uint32(am-Q)>>(uint(a0)%32)) + Q
	R = a1 + a0
	if uint32(h) <= uint32(R) {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(C+R<<2)))
	cK = base.B2i32(uint32(q) < uint32(an))
	if uint32(q) < uint32(an) {
		goto ak
	}
	ao = am
al:
	if uint32(q) < uint32(an) {
		goto am
	}
	S = R
an:
	if uint32(S) < uint32(ao) {
		Q = S
		am = ao
		goto aj
	}
	ap = S
ao:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ap
	aq = ap
m:
	a2 = aq
	goto l
ag:
	D = r + 1
	if uint32(h) <= uint32(D) {
		goto af
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C+D<<2)))
	if uint32(q) < uint32(cH) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = D
	E = r + 2
	if uint32(h) <= uint32(E) {
		goto ae
	}
	cI = *(*int32)(unsafe.Add(a, uint32(C+E<<2)))
	if uint32(q) < uint32(cI) {
		aq = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = E
	O = r + 3
	if uint32(h) <= uint32(O) {
		goto ad
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(C+O<<2)))
	if uint32(q) < uint32(cJ) {
		aq = E
		goto m
	}
	P = O
	goto ah
ap:
	a2 = r
	goto l
ai:
	ap = P
	goto ao
ak:
	ao = a1
	goto al
am:
	S = Q
	goto an
n:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a2 != a7 {
		goto aq
	}
	a8 = cQ
ar:
	I = a8
	goto k
as:
	m.StepsLeft = b - 1
	Fn10874(m, W, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn10874(m, T, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn10874(m, H, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn10874(m, G, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(F+t<<2)))
	if uint32(cL) <= uint32(s) {
		goto aw
	}
	U = 0
ax:
	a4 = i - 2
	if uint32(a4) <= uint32(U) {
		goto ay
	}
	V = U
	ar = a4
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 1
	a6 = int32(uint32(ar-V)>>(uint(a5)%32)) + V
	W = a6 + a5
	if uint32(i) <= uint32(W) {
		goto as
	}
	as = *(*int32)(unsafe.Add(a, uint32(F+W<<2)))
	cP = base.B2i32(uint32(s) < uint32(as))
	if uint32(s) < uint32(as) {
		goto aA
	}
	at = ar
aB:
	if uint32(s) < uint32(as) {
		goto aC
	}
	X = W
aD:
	if uint32(X) < uint32(at) {
		V = X
		ar = at
		goto az
	}
	au = X
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = au
	av = au
o:
	a7 = av
	goto n
aw:
	G = t + 1
	if uint32(i) <= uint32(G) {
		goto av
	}
	cM = *(*int32)(unsafe.Add(a, uint32(F+G<<2)))
	if uint32(s) < uint32(cM) {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = G
	H = t + 2
	if uint32(i) <= uint32(H) {
		goto au
	}
	cN = *(*int32)(unsafe.Add(a, uint32(F+H<<2)))
	if uint32(s) < uint32(cN) {
		av = G
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = H
	T = t + 3
	if uint32(i) <= uint32(T) {
		goto at
	}
	cO = *(*int32)(unsafe.Add(a, uint32(F+T<<2)))
	if uint32(s) < uint32(cO) {
		av = H
		goto o
	}
	U = T
	goto ax
aF:
	a7 = t
	goto n
ay:
	au = U
	goto aE
aA:
	at = a6
	goto aB
aC:
	X = V
	goto aD
aq:
	a8 = 1
	goto ar
e:
	bb = Z
	goto Z
X:
	if uint32((j-25)&255) < 3 {
		Z = aw
		goto e
	}
	goto Y
S:
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = be - bf
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bg = (cS + bf) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bg
	bj = B + bg<<5
	goto T
K:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(bm+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(bn)
	ay = bn
	br = bm
	az = bl
	goto L
d:
	bu = ab
	goto O
M:
	if uint32((n-25)&255) < 3 {
		ab = aA
		goto d
	}
	goto N
P:
	if az != 0 {
		goto aG
	}
	bx = c + 32
	by = 0
	m.StepsLeft = b - 1
	c1 = Fn3359(m, k, bx, by)
	a = m.M
	b = m.StepsLeft
	if c1 == by {
		goto p
	}
	bz = bx
aH:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if c2 == ay&255 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c3 + bA
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (c4 - bA) & 3
p:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	aB = base.B2i32(bB == 66)
	aC = base.B2i32(bB == 62)
	goto Q
aG:
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = az - bv
	bw = (br + bv) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bw
	bz = l0 + bw<<5 + 624
	goto aH
E:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bE - aE
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bF = (c7 + aE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bF
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bF<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(c8)
	bG = 0
	bH = aE
	goto G
F:
	d = 0
	goto a
b:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cd != 0 {
		goto aI
	}
	ch = 0
	m.StepsLeft = b - 1
	dS = Fn3359(m, k, c+32, ch)
	a = m.M
	b = m.StepsLeft
	if dS == ch {
		d = p
		goto a
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	z = dT
aJ:
	if z&255 == 5 {
		goto aK
	}
	if l2 != 2 {
		goto aL
	}
	if z&255 == 15 {
		goto g
	}
	if u&1 != 0 {
		goto aM
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	co = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dW + co
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dX - co) & 3
	*(*int32)(unsafe.Add(a, uint32(l4))) = 11
	d = f
	goto a
z:
	if l2 != 2 {
		goto aN
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bZ = L + dC<<5
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if uint32((b0-17)&255) <= 1 {
		goto aO
	}
	b1 = (b0 - 25) & 255
	if uint32(b1) <= 81 {
		goto aP
	}
	b2 = 0
aQ:
	aL = b2
aR:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aL
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cr = *(*int64)(unsafe.Add(a, uint32(l0+dF<<5+628)))
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(b3)
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(b3)
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cr
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(b5)+160))
	dJ = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dL
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cr
	m.StepsLeft = b - 1
	dM = Fn3150(m, dG, dH, aL, b4, dI, dK, c+16)
	a = m.M
	b = m.StepsLeft
	if dM != 0 {
		f = 20
		goto b
	}
	d = p
	goto a
y:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if dt == 0 {
		goto q
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if du != 1 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bT)+88)))
	dx = dw | 8
	*(*uint16)(unsafe.Add(a, uint32(bT)+88)) = uint16(dx)
q:
	aK = 0
	m.StepsLeft = b - 1
	dy = Fn2907(m, l0, aK, l1, 1, aK)
	a = m.M
	b = m.StepsLeft
	if dy == aK {
		d = p
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bU != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	dA = Fn3359(m, k, c+32, 2)
	a = m.M
	b = m.StepsLeft
	if dA == 0 {
		d = p
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bY = dB
aT:
	if bY&255 == 12 {
		f = ad
		goto b
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 190, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = p
	goto a
B:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bR = *(*int32)(unsafe.Add(a, uint32(L+do<<5)+16))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bR
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	dq = Fn3181(m, dp+240, bR, c+32)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		f = ad
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bS = l0 + dr<<5
	ds = *(*int32)(unsafe.Add(a, uint32(bS+640)))
	d0 = *(*int64)(unsafe.Add(a, uint32(bS+628)))
	*(*int64)(unsafe.Add(a, uint32(l0)+924)) = d0
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = ds
	f = 32
	goto b
A:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bJ = db + 240
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	v = *(*float64)(unsafe.Add(a, uint32(L+dc<<5)+16))
	aG = 0
	dd = m.G0
	e = dd - 48
	m.G0 = e
	if base.B2i32(base.F64_ge(v, float64(-2.147483648e+09)) == aG)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(v)&9223372036854775807))|(base.B2i32(base.F64_le(v, float64(2.147483647e+09)) == aG)|base.F64_ne(v, base.F64_trunc(v))) == aG {
		goto aU
	}
	af = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	di = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if di&1 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	dj = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if dj == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, _consts[18])) = 6
	*(*int64)(unsafe.Add(a, _consts[19])) = 94489280506
	dk = 101
	*(*uint8)(unsafe.Add(a, _consts[20])) = uint8(dk)
	*(*int32)(unsafe.Add(a, _consts[21])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[22])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[23])) = 9
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
r:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e
	m.StepsLeft = b - 1
	Fn10886(m, v, e+36)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(bQ+dl))) = uint8(dm)
	m.StepsLeft = b - 1
	dn = Fn3173(m, bJ, bI, e, bQ)
	a = m.M
	b = m.StepsLeft
	aJ = dn
aV:
	m.G0 = e + 48
	if aJ == 0 {
		d = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aJ
	f = ad
	goto b
aU:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	aH = base.I32_trunc_sat_f64_s(v)
	if aH < bK {
		goto aW
	}
	aI = e
	ae = aH
aX:
	bL = e + 12
	bM = bL - aI
	if bM <= 9 {
		goto aY
	}
aZ:
	m.StepsLeft = b - 1
	dg = Fn622(m, aI, ae)
	a = m.M
	b = m.StepsLeft
	bP = dg
a0:
	m.StepsLeft = b - 1
	dh = Fn3173(m, bJ, bI, e, bP-e)
	a = m.M
	b = m.StepsLeft
	aJ = dh
	goto aV
aW:
	de = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(de)
	aI = e | 1
	ae = 0 - aH
	goto aX
aY:
	bN = 1
	bO = int32(uint32((32-base.I32_clz(ae|bN))*1233) >> 12)
	df = *(*int32)(unsafe.Add(a, uint32(bO<<2)+uint32(_consts[25])))
	if bM < bO-base.B2i32(uint32(ae) < uint32(df))+bN {
		bP = bL
		goto a0
	}
	goto aZ
aS:
	bV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bU - bV
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bW = (dz + bV) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bW<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bX)
	bY = bX
	goto aT
aN:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 317, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = p
	goto a
aO:
	dD = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	aL = dD
	goto aR
aP:
	dE = *(*int32)(unsafe.Add(a, uint32(b1<<2)+uint32(_consts[17])))
	b2 = dE
	goto aQ
f:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b8 = L + dO<<5
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if uint32((b9-17)&255) <= 1 {
		goto a1
	}
	ca = (b9 - 25) & 255
	if uint32(ca) <= 81 {
		goto a2
	}
	cb = 0
a3:
	cc = cb
a4:
	*(*int32)(unsafe.Add(a, uint32(l5))) = cc
	f = 15
	goto b
C:
	dN = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[26])))
	b7 = dN
	goto D
a1:
	dP = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	cc = dP
	goto a4
a2:
	dQ = *(*int32)(unsafe.Add(a, uint32(ca<<2)+uint32(_consts[17])))
	cb = dQ
	goto a3
aI:
	ce = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cd - ce
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cf = (dR + ce) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cf<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(cg)
	z = cg
	goto aJ
aK:
	if u&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
		d = f
		goto a
	}
	ci = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, ci, 1)
	a = m.M
	b = m.StepsLeft
	d = ci
	goto a
g:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dY + cq
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dZ - cq) & 3
	if x&y != 0 {
		goto a5
	}
	if y != 0 {
		goto a6
	}
	if x != 0 {
		goto a7
	}
	if K != 0 {
		goto a8
	}
	if J != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	d = f
	goto a
h:
	cp = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 188, cp, 1)
	a = m.M
	b = m.StepsLeft
	d = cp
	goto a
aL:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	cj = 28
	aN = 255
	if base.B2i32(uint32((A-cj)&aN) < uint32(cj))|base.B2i32(uint32((A-73)&aN) < 6)|(base.B2i32(A == 17)|base.B2i32(uint32((A-56)&aN) < 16)) != 0 {
		goto s
	}
	switch A - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto s
	default:
	}
	if 2 < uint32((A-25)&255) {
		goto ba
	}
s:
	ck = z & 255
	switch ck - 3 {
	case 0, 11:
		goto bb
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto h
	case 12:
		goto g
	default:
	}
	if ck != 110 {
		goto h
	}
bb:
	if u&1 != 0 {
		goto bc
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dU + aO
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dV - aO) & 3
	if z&255 == 110 {
		goto bd
	}
	cm = aO
be:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cm
	d = f
	goto a
ba:
	if z&255 != 15 {
		goto h
	}
	goto g
bc:
	cl = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, cl, 1)
	a = m.M
	b = m.StepsLeft
	d = cl
	goto a
bd:
	cm = 2
	goto be
aM:
	cn = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 169, cn, 1)
	a = m.M
	b = m.StepsLeft
	d = cn
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	d = f
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 6
	d = f
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	d = f
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	d = f
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	d = f
	goto a
}
func Fn3706(m *base.Module, l0 int32, l1 int32) {
	var e uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d1, c, j, d2, bn, d3, Y, v, bo, bp, bq, br, bs, bt, d4, d5 int32
	var bu, bv, bw, d6, bx, Z, aa, by, bz, d7, d8, f, ab, w, bA, d9 int32
	var bB, bC, x, ea, bD, bE, bF, bG, ac, ad, ae, af, ag, eb, ah, y int32
	var ec, ai, aj, ed, bH, ak, bI, ee, ef, eg, eh, bJ, ei, bK, al, ej int32
	var z, ek, bL, el, am, em, en, bM, bN, eo, n, bO, ep, q, eq, o int32
	var er, es, bP, et, l, k, bQ, bR, g, A, eu, bS, an, bT, ev, ew int32
	var bU, bV, ex, bW, ey, bX, ez, bY, bZ, ao, b0, b1, ap, r, s, aq int32
	var eA, b2, b3, eB, eC, b4, eD, eE, b5, eF, eG, eH, eI, ar, eJ, eK int32
	var b6, eL, eM, b7, eN, eO, as, B, b8, eP, b9, ca, C, eQ, cb, cc int32
	var cd, ce, at, au, av, eR, aw, eS, ax, D, eT, ay, az, eU, cf, cg int32
	var ch, eV, ci, eW, eX, aA, E, cj, eY, ck, cl, F, eZ, cm, cn, co int32
	var cp, aB, aC, aD, e0, aE, e1, aF, G, e2, aG, aH, p, e3, cq, cr int32
	var e4, e5, e6, e7, cs, ct, e8, d, cu, cv, cw, e9, fa, fb, aI, cx int32
	var fc, h, aJ, H, cy, fd, cz, cA, I, fe, cB, cC, cD, cE, aK, aL int32
	var aM, aN, aO, ff, aP, J, fg, aQ, aR, fh, cF, aS, cG, fi, fj, fk int32
	var fl, cH, fm, cI, fn, fo, fp, K, fq, fr, fs, ft, L, fu, fv, fw int32
	var cJ, fx, cK, cL, aT, fy, N, fz, cM, fA, fB, cN, aU, cO, fC, cP int32
	var fD, aV, fE, fF, fG, cQ, cR, cS, O, i, P, cT, fH, cU, cV, Q int32
	var fI, cW, cX, cY, cZ, aW, aX, aY, aZ, a0, fJ, a1, R, fK, a2, a3 int32
	var fL, c0, a4, c1, fM, fN, fO, fP, c2, fQ, fR, fS, c3, fT, fU, a5 int32
	var c4, fV, fW, c5, fX, fY, fZ, f0, c6, a6, f1, S, f2, c7, f3, f4 int32
	var c8, a7, f5, T, f6, c9, f7, a8, f8, da, f9, ga, gb, gc, gd, db int32
	var ge, gf, gg, gh, dc, dd, de, a9, gi, U, gj, df, gk, ba, gl, bb int32
	var dg, dh, di, gm, gn, dj, gp, dk, gq, gr, bc, gs, gt, gu, dl, gv int32
	var bd, V, dm, dn, do, dp, dq, gw, gx, dr, gy, ds, be, bf, dt, gz int32
	var W, gA, du, gB, dv, gC, bg, gD, X, gE, dw, gF, gG, dx, gH, gI int32
	var dy, gJ, gK, gL, gM, bh, gN, gO, dz, gP, dA, gQ, gR, dB, gS, gT int32
	var dC, gU, gV, gW, gX, bi, gY, gZ, dD, g0 int32
	var dE, dF, dG, g1, g2, g3, bj, dH, dI, dJ, g4, g5, g6, g7, bk, dK int64
	var t, dL, dM, dN, g8, dO, dP, dQ, g9, ha, hb, hc, dR, dS, dT, hd int64
	var he, hf, bl, dU, dV, dW, hg, hh, hi, hj, bm, dX, u, dY, dZ, d0 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ec, er, eJ, eL, eO, eT, eV, eX, e2, e6, fg, fK, f9, gn, gN, gP
	_, _ = gY, g0
	d1 = m.G0
	c = d1 - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if uint32(d2) < 5 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dA = 8530192
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ+40)))
	m.StepsLeft = b - 1
	dB = Fn927(m, gR)
	a = m.M
	b = m.StepsLeft
	gS = *(*int32)(unsafe.Add(a, _consts[27]))
	if gS < 0 {
		goto O
	}
	m.StepsLeft = b - 1
	gT = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dC = gT
P:
	gU = *(*int32)(unsafe.Add(a, _consts[28]))
	gV = *(*int32)(unsafe.Add(a, _consts[29]))
	gW = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if gW == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	gX = Fn1018(m, dA)
	a = m.M
	b = m.StepsLeft
	bi = 25925896
	m.StepsLeft = b - 1
	gY = Fn985(m, dA, gX, 1, bi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bi)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bi)
	a = m.M
	b = m.StepsLeft
Q:
	m.StepsLeft = b - 1
	gZ = Fn1018(m, dB)
	a = m.M
	b = m.StepsLeft
	dD = 25925896
	m.StepsLeft = b - 1
	g0 = Fn985(m, dB, gZ, 1, dD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[29])) = gV
	*(*int32)(unsafe.Add(a, _consts[28])) = gU
	if base.B2i32(dC == 0) == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dw = 8530256
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF+40)))
	m.StepsLeft = b - 1
	dx = Fn927(m, gG)
	a = m.M
	b = m.StepsLeft
	gH = *(*int32)(unsafe.Add(a, _consts[27]))
	if gH < 0 {
		goto T
	}
	m.StepsLeft = b - 1
	gI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dy = gI
U:
	gJ = *(*int32)(unsafe.Add(a, _consts[28]))
	gK = *(*int32)(unsafe.Add(a, _consts[29]))
	gL = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if gL == 0 {
		goto V
	}
	m.StepsLeft = b - 1
	gM = Fn1018(m, dw)
	a = m.M
	b = m.StepsLeft
	bh = 25925896
	m.StepsLeft = b - 1
	gN = Fn985(m, dw, gM, 1, bh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bh)
	a = m.M
	b = m.StepsLeft
V:
	m.StepsLeft = b - 1
	gO = Fn1018(m, dx)
	a = m.M
	b = m.StepsLeft
	dz = 25925896
	m.StepsLeft = b - 1
	gP = Fn985(m, dx, gO, 1, dz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[29])) = gK
	*(*int32)(unsafe.Add(a, _consts[28])) = gJ
	if base.B2i32(dy == 0) == 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gD = m.G0
	X = gD - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(uint32(bg) >> 5)
	m.StepsLeft = b - 1
	gE = Fn10873(m, 8584077, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = gE
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gC = m.G1
	*(*int32)(unsafe.Add(a, uint32(gC+40))) = dv
	goto t
v:
	gB = m.G1
	*(*int32)(unsafe.Add(a, uint32(gB+40))) = du
	goto d
b:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	gl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)+2624))))
	if gl != 0 {
		goto Y
	}
Z:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if 5 <= uint32(gu) {
		goto aa
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if dl != 0 {
		goto ab
	}
ac:
	m.G0 = c + 48
	m.StepsLeft = b
	return
N:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if bn != 0 {
		goto ad
	}
ae:
	bz = l0 + 80
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+48))
	if d8 != 0 {
		goto af
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fD = *(*int32)(unsafe.Add(a, uint32(cP)+2628))
	if fD != 0 {
		goto ag
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+2632)))
	if fG == 2 {
		goto ah
	}
	cQ = 3544
ai:
	cR = fF + cQ
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cS == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cS
	O = 0
	*(*int32)(unsafe.Add(a, uint32(cR))) = O
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	cT = P & 128
	fH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cU = P & 15
	if cU == O {
		aX = O
		aY = O
		goto j
	}
	cV = m.G1
	Q = cV + 52
	fI = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fI != cW&1073741823 {
		a2 = 63
		goto k
	}
	if P&3 != 1 {
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if cX == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cX - 1
	a3 = 0
aj:
	if a3 != 0 {
		du = a3
		goto v
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if fL != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn3553(m, fR, c+16)
	a = m.M
	b = m.StepsLeft
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c3 = Fn1044(m, fS)
	a = m.M
	b = m.StepsLeft
	if c3 != 0 {
		dv = c3
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+48))
	if fU == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if 32 <= uint32(a5) {
		bg = a5
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fV = *(*int32)(unsafe.Add(a, uint32(c4)+2628))
	*(*int32)(unsafe.Add(a, uint32(c4)+2628)) = int32(int64(fV) | int64(int32(1)<<(uint(a5)%32)))
	goto e
ad:
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	Y = bn
	v = d3
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = Y << 2
	bp = v + bo
	bq = *(*int32)(unsafe.Add(a, uint32(bp-4)))
	if bq&7 != 0 {
		Z = v
		aa = -1
		goto x
	}
	br = bp - 8
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bs&3 != 1 {
		Z = v
		aa = -2
		goto x
	}
	bt = int32(uint32(bs) >> 2)
	d4 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4-16)))
	bu = bt - int32(uint32(d5)>>21)
	if uint32(bu) <= uint32(bt) {
		goto an
	}
	bv = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(br))) = bv<<2 | 1
	bw = *(*int32)(unsafe.Add(a, uint32(j)+36))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+bo-4))))
	if d6&7 != 0 {
		goto ap
	}
	bx = -2
aq:
	Z = bw
	aa = bx
x:
	by = aa + Y
	if by != 0 {
		Y = by
		v = Z
		goto am
	}
	goto ae
an:
	bv = bu
	goto ao
ap:
	bx = -1
	goto aq
ar:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
as:
	goto ar
f:
	c8 = 16
	a7 = c + c8
	f5 = m.G0
	T = f5 - c8
	m.G0 = T
	f6 = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	c9 = Fn918(m, f6, 1, T+8)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = 0
	dR = *(*int64)(unsafe.Add(a, uint32(T)+8))
	dS = 1000000000
	dT = base.I64_div_u_s(dR, dS)
	*(*int64)(unsafe.Add(a, uint32(a7))) = dT
	hd = dR - dT*dS
	*(*uint32)(unsafe.Add(a, uint32(a7)+8)) = uint32(hd)
au:
	m.G0 = T + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if 32 <= uint32(a8) {
		bg = a8
		goto i
	}
	he = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	hf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bl = he + hf*1000000000
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	da = 1
	f9 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(f8)+2624)), base.Ui32(da<<(uint(a8)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+180)) = uint8(da)
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	gb = Fn1039(m, l0+128, ga, 0)
	a = m.M
	b = m.StepsLeft
	if gb != 0 {
		goto h
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+180)))
	if gc != 0 {
		goto av
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	db = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(db)+548))
	if ge == 0 {
		goto y
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+2612))
	*(*int32)(unsafe.Add(a, uint32(c))) = gh
	dc = c + 16
	m.StepsLeft = b - 1
	Fn11121(m, dc, 8403434, c, 31, 32)
	a = m.M
	b = m.StepsLeft
	dd = *(*int32)(unsafe.Add(a, uint32(db)+556))
	if dd == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	m.T0[dd].(func(*base.Module, int32, int32, int64, int32))(m, 25, 8422845, bl, dc)
	a = m.M
	b = m.StepsLeft
y:
	de = 16
	a9 = c + de
	gi = m.G0
	U = gi - de
	m.G0 = U
	gj = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	df = Fn918(m, gj, 1, U+8)
	a = m.M
	b = m.StepsLeft
	if df != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = 0
	dU = *(*int64)(unsafe.Add(a, uint32(U)+8))
	dV = 1000000000
	dW = base.I64_div_u_s(dU, dV)
	*(*int64)(unsafe.Add(a, uint32(a9))) = dW
	hg = dU - dW*dV
	*(*uint32)(unsafe.Add(a, uint32(a9)+8)) = uint32(hg)
ax:
	m.G0 = U + 16
	hh = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	hi = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	hj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bm = hi + hj*1000000000
	dX = bm - bl
	if uint64(dX) <= uint64(bm) {
		goto ay
	}
	u = 0
az:
	if 9223372036854775807 <= uint64(u) {
		goto aA
	}
	dY = u
aB:
	if 0 < u {
		goto aC
	}
	dZ = u
aD:
	if uint64(bl) < uint64(bm) {
		goto aE
	}
	d0 = dZ
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = hh + d0
	goto e
z:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if c5 == 0 {
		goto A
	}
	fX = 0
	fY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c5)))))
	if fY == fX {
		goto A
	}
	fZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+120)) = uint8(fZ)
A:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if f0 != 0 {
		goto b
	}
	if aV == 0 {
		goto aG
	}
aH:
	*(*int64)(unsafe.Add(a, uint32(bz))) = 1000
	goto f
aI:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	if fW == 0 {
		goto z
	}
	goto f
aJ:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
af:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = w & 128
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bB = w & 15
	if bB == ab {
		ad = ab
		ae = ab
		goto l
	}
	bC = m.G1
	x = bC + 52
	ea = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ea != bD&1073741823 {
		ai = 63
		goto m
	}
	if w&3 != 1 {
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bE == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bE - 1
	aj = 0
aK:
	if aj != 0 {
		du = aj
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ed != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
	bK = 16
	al = c + bK
	ej = m.G0
	z = ej - bK
	m.G0 = z
	ek = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	bL = Fn918(m, ek, 1, z+8)
	a = m.M
	b = m.StepsLeft
	if bL != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 0
	dE = *(*int64)(unsafe.Add(a, uint32(z)+8))
	dF = 1000000000
	dG = base.I64_div_u_s(dE, dF)
	*(*int64)(unsafe.Add(a, uint32(al))) = dG
	g1 = dE - dG*dF
	*(*uint32)(unsafe.Add(a, uint32(al)+8)) = uint32(g1)
aO:
	m.G0 = z + 16
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(am)+28)))
	if em != 3 {
		goto aJ
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	g3 = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+60))
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bM = Fn3554(m, am, bz)
	a = m.M
	b = m.StepsLeft
	if bM == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if bN == 0 {
		goto D
	}
	eo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(en)+2624))))
	if base.B2i32(eo == 0)|base.B2i32(uint32(bN) < 13) != 0 {
		goto C
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ep = m.G0
	q = ep - 48
	m.G0 = q
	eq = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = 25954296
	es = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if es&15 == 0 {
		goto aP
	}
	l = *(*int32)(unsafe.Add(a, _consts[33]))
	k = *(*int32)(unsafe.Add(a, _consts[34]))
	bQ = k & 1073741823
	bR = m.G1
	g = bR + 52
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bQ != A {
		goto E
	}
	if l&8 == 0 {
		goto F
	}
	eu = *(*int32)(unsafe.Add(a, _consts[35]))
	if 0 <= eu {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	bX = k & 1073741824
aQ:
	ez = *(*int32)(unsafe.Add(a, _consts[36]))
	if ez == 0 {
		bZ = bX
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 0
	if l&4 != 0 {
		goto aR
	}
	bY = 10
aS:
	s = bY
g:
	aq = s
aT:
	switch aq {
	case 0:
		goto aU
	default:
	case 10:
		goto aV
	}
	eA = m.G1
	b2 = 40
	*(*int32)(unsafe.Add(a, uint32(eA+b2))) = aq
	b3 = 8530121
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB+b2)))
	m.StepsLeft = b - 1
	b4 = Fn927(m, eC)
	a = m.M
	b = m.StepsLeft
	eD = *(*int32)(unsafe.Add(a, _consts[27]))
	if eD < 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	eE = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	b5 = eE
aX:
	eF = *(*int32)(unsafe.Add(a, _consts[28]))
	eG = *(*int32)(unsafe.Add(a, _consts[29]))
	eH = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if eH == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	eI = Fn1018(m, b3)
	a = m.M
	b = m.StepsLeft
	ar = 25925896
	m.StepsLeft = b - 1
	eJ = Fn985(m, b3, eI, 1, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ar)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ar)
	a = m.M
	b = m.StepsLeft
aY:
	m.StepsLeft = b - 1
	eK = Fn1018(m, b4)
	a = m.M
	b = m.StepsLeft
	b6 = 25925896
	m.StepsLeft = b - 1
	eL = Fn985(m, b4, eK, 1, b6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, b6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[29])) = eG
	*(*int32)(unsafe.Add(a, _consts[28])) = eF
	if base.B2i32(b5 == 0) == 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8605995
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aj = ai
	goto aK
l:
	af = f + 4
a1:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	eb = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(af))), base.Ui32(ag), base.Ui32(ad)))
	if ag != eb {
		goto a1
	}
	ah = 0
	if base.B2i32(bB == ah)|base.B2i32(bA == ah) == ah {
		goto a2
	}
a3:
	y = 0
	if base.B2i32(d9 == y)&base.B2i32(y <= ag) != 0 {
		ai = y
		goto m
	}
	ec = base.AtomicNotify(m, af, int32(0), int32(1))
	ai = y
	goto m
B:
	if bA != 0 {
		goto a4
	}
a5:
	bF = bD << 1 & (w << 29) >> 31 & 2147483647
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ac
	if ac == bC+124 {
		ad = bF
		ae = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ac-4))) = bG
	ad = bF
	ae = x
	goto l
a4:
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = f + 16
	goto a5
a2:
	*(*int32)(unsafe.Add(a, uint32(ae)+80)) = 0
	goto a3
aL:
	bH = 0
	ak = bH
	bI = bH
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+ak)))
	eg = *(*int32)(unsafe.Add(a, _consts[38]))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+324))
	m.StepsLeft = b - 1
	m.T0[eh].(func(*base.Module, int32))(m, ef)
	a = m.M
	b = m.StepsLeft
	bJ = bI + 1
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bJ) < uint32(ei) {
		ak = ak + 4
		bI = bJ
		goto a6
	}
	goto aM
aN:
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(el+40))) = bL
	goto aO
a7:
	bj = g3 + g2*1000000000
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(cJ)+548))
	if fx == 0 {
		goto H
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+556))
	if cK == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	m.T0[cK].(func(*base.Module, int32, int32, int64, int32))(m, 25, 8477079, bj, 0)
	a = m.M
	b = m.StepsLeft
H:
	cL = 16
	aT = c + cL
	fy = m.G0
	N = fy - cL
	m.G0 = N
	fz = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	cM = Fn918(m, fz, 1, N+8)
	a = m.M
	b = m.StepsLeft
	if cM != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = 0
	dH = *(*int64)(unsafe.Add(a, uint32(N)+8))
	dI = 1000000000
	dJ = base.I64_div_u_s(dH, dI)
	*(*int64)(unsafe.Add(a, uint32(aT))) = dJ
	g4 = dH - dJ*dI
	*(*uint32)(unsafe.Add(a, uint32(aT)+8)) = uint32(g4)
a9:
	m.G0 = N + 16
	g5 = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	g6 = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	g7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bk = g6 + g7*1000000000
	dK = bk - bj
	if uint64(dK) <= uint64(bk) {
		goto ba
	}
	t = 0
bb:
	if 9223372036854775807 <= uint64(t) {
		goto bc
	}
	dL = t
bd:
	if 0 < t {
		goto be
	}
	dM = t
bf:
	if uint64(bj) < uint64(bk) {
		goto bg
	}
	dN = dM
bh:
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = g5 + dN
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	cN = Fn1044(m, fB)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		dv = cN
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if 32 <= uint32(aU) {
		bg = aU
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	fC = *(*int32)(unsafe.Add(a, uint32(cO)+2628))
	*(*int32)(unsafe.Add(a, uint32(cO)+2628)) = fC & base.I32_rotl(int32(-2), aU)
	if bM != 0 {
		goto e
	}
	goto b
D:
	goto a7
bi:
	fv = m.G1
	*(*int32)(unsafe.Add(a, uint32(fv+40))) = aH
	goto d
bj:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ft = m.G0
	L = ft - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = 134217727
	m.StepsLeft = b - 1
	fu = Fn10873(m, 8584077, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fu
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	fs = m.G1
	*(*int32)(unsafe.Add(a, uint32(fs+40))) = az
	goto d
a:
	m.G0 = q + 48
	goto C
aU:
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+2624))))
	if eN == 0 {
		goto bm
	}
	cg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+2624))))
	if cg == 0 {
		goto bk
	}
	ch = base.I32_ctz(cg)
	eV = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(n)+2624)), base.Ui32(base.I32_rotl(int32(-2), ch))))
	ci = n + ch*320
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+320)))
	if eW == 0 {
		goto bj
	}
	eX = 25954296
	aA = 0
	E = *(*int32)(unsafe.Add(a, _consts[33]))
	cj = E & 128
	eY = *(*int32)(unsafe.Add(a, _consts[36]))
	ck = E & 15
	if ck == aA {
		aC = aA
		aD = aA
		goto n
	}
	cl = m.G1
	F = cl + 52
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	cm = *(*int32)(unsafe.Add(a, _consts[34]))
	if eZ != cm&1073741823 {
		aG = 63
		goto o
	}
	if E&3 != 1 {
		goto I
	}
	cn = *(*int32)(unsafe.Add(a, _consts[35]))
	if cn == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = cn - 1
	aH = 0
bn:
	if aH != 0 {
		goto bi
	}
	p = ci - -64
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+64))
	cq = 36
	cr = 1
	m.StepsLeft = b - 1
	e4 = Fn3552(m, bO, e3+cq, bO+cq, cr)
	a = m.M
	b = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, uint32(n)))
	e6 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e5)+2296)), base.Ui32(cr)))
	e7 = *(*int32)(unsafe.Add(a, uint32(o)+548))
	if e7 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	cs = q + 16
	m.StepsLeft = b - 1
	Fn11121(m, cs, 8403446, q, 31, 32)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(o)+552))
	if ct == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	m.T0[ct].(func(*base.Module, int32, int32, int32))(m, 25, 8484058, cs)
	a = m.M
	b = m.StepsLeft
J:
	e8 = m.G0
	d = e8 - 32
	m.G0 = d
	cu = 25954296
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cu
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 4294967296
	cv = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cv
	m.StepsLeft = b - 1
	cw = Fn1044(m, cu)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		goto bo
	}
	fo = m.G1
	*(*int32)(unsafe.Add(a, uint32(fo+40))) = cw
	goto t
aV:
	eM = *(*int32)(unsafe.Add(a, uint32(o)+548))
	if eM == 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+552))
	if b7 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[b7].(func(*base.Module, int32, int32, int32))(m, 13, 8530339, 8524913)
	a = m.M
	b = m.StepsLeft
	goto a
aP:
	bP = 10
	et = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[34])), base.Ui32(int32(0)), base.Ui32(bP)))
	aq = et & bP
	goto aT
c:
	s = r
	goto g
G:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+72))
	*(*int32)(unsafe.Add(a, _consts[39])) = ao
	b0 = bR + 124
	*(*int32)(unsafe.Add(a, _consts[40])) = b0
	b1 = 25954312
	if ao != b0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = b1
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = ap
	if bZ == ap {
		r = ap
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	r = 62
	goto c
E:
	an = 10
	if l&4 != 0 {
		goto br
	}
	bT = k
bs:
	if bT|bQ != 0 {
		r = an
		goto c
	}
	if l&128 != 0 {
		goto bt
	}
	bV = A
bu:
	ex = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[34])), base.Ui32(k), base.Ui32(bV|k&1073741824)))
	if k != ex {
		goto bv
	}
	if l&8 == 0 {
		bZ = k
		goto G
	}
	bX = k
	goto aQ
F:
	if l&3 != 1 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, _consts[35]))
	if 2147483646 < uint32(bS) {
		s = 6
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = bS + 1
	s = 0
	goto g
br:
	bT = 0
	goto bs
bt:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+76))
	if ev == 0 {
		goto bw
	}
bx:
	ew = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 25954312
	if ew != 0 {
		goto by
	}
	bU = A
bz:
	bV = bU
	goto bu
bw:
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = -12
	goto bx
by:
	bU = A | -2147483648
	goto bz
bv:
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 0
	bW = 12
	if l&bW != bW {
		r = an
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, _consts[36]))
	if ey == 0 {
		r = an
		goto c
	}
	s = 56
	goto g
aR:
	bY = 56
	goto aS
bp:
	*(*int32)(unsafe.Add(a, uint32(ao-4))) = b1
	goto bq
aW:
	b5 = 0
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto a0
bm:
	eO = 25954296
	as = 0
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	b8 = B & 128
	eP = *(*int32)(unsafe.Add(a, _consts[36]))
	b9 = B & 15
	if b9 == as {
		au = as
		av = as
		goto p
	}
	ca = m.G1
	C = ca + 52
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	cb = *(*int32)(unsafe.Add(a, _consts[34]))
	if eQ != cb&1073741823 {
		ay = 63
		goto q
	}
	if B&3 != 1 {
		goto K
	}
	cc = *(*int32)(unsafe.Add(a, _consts[35]))
	if cc == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = cc - 1
	az = 0
bA:
	if az != 0 {
		goto bl
	}
	eU = *(*int32)(unsafe.Add(a, uint32(o)+548))
	if eU == 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)+552))
	if cf == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[cf].(func(*base.Module, int32, int32, int32))(m, 13, 8530339, 8492773)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	az = ay
	goto bA
p:
	eR = 25954300
bB:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, _consts[34]))
	eS = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[34])), base.Ui32(aw), base.Ui32(au)))
	if aw != eS {
		goto bB
	}
	ax = 0
	if base.B2i32(b9 == ax)|base.B2i32(b8 == ax) == ax {
		goto bC
	}
bD:
	D = 0
	if base.B2i32(eP == D)&base.B2i32(D <= aw) != 0 {
		ay = D
		goto q
	}
	eT = base.AtomicNotify(m, eR, int32(0), int32(1))
	ay = D
	goto q
K:
	if b8 != 0 {
		goto bE
	}
bF:
	cd = cb << 1 & (B << 29) >> 31 & 2147483647
	ce = *(*int32)(unsafe.Add(a, _consts[40]))
	at = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(ce))) = at
	if at == ca+124 {
		au = cd
		av = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(at-4))) = ce
	au = cd
	av = C
	goto p
bE:
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = 25954312
	goto bF
bC:
	*(*int32)(unsafe.Add(a, uint32(av)+80)) = 0
	goto bD
o:
	aH = aG
	goto bn
n:
	e0 = 25954300
bG:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, _consts[34]))
	e1 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[34])), base.Ui32(aE), base.Ui32(aC)))
	if aE != e1 {
		goto bG
	}
	aF = 0
	if base.B2i32(ck == aF)|base.B2i32(cj == aF) == aF {
		goto bH
	}
bI:
	G = 0
	if base.B2i32(eY == G)&base.B2i32(G <= aE) != 0 {
		aG = G
		goto o
	}
	e2 = base.AtomicNotify(m, e0, int32(0), int32(1))
	aG = G
	goto o
I:
	if cj != 0 {
		goto bJ
	}
bK:
	co = cm << 1 & (E << 29) >> 31 & 2147483647
	cp = *(*int32)(unsafe.Add(a, _consts[40]))
	aB = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aB
	if aB == cl+124 {
		aC = co
		aD = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aB-4))) = cp
	aC = co
	aD = F
	goto n
bJ:
	*(*int32)(unsafe.Add(a, uint32(F)+80)) = 25954312
	goto bK
bH:
	*(*int32)(unsafe.Add(a, uint32(aD)+80)) = 0
	goto bI
bL:
	fr = m.G1
	*(*int32)(unsafe.Add(a, uint32(fr+40))) = aR
	goto d
bM:
	fp = m.G0
	K = fp - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = int32(uint32(aI) >> 5)
	m.StepsLeft = b - 1
	fq = Fn10873(m, 8584077, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fq
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+180)) = uint8(e9)
	fa = *(*int32)(unsafe.Add(a, uint32(p)+64))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+48))
	if fb != 0 {
		goto bN
	}
bO:
	h = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aJ = 0
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = H & 128
	fd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cz = H & 15
	if cz == aJ {
		aL = aJ
		aM = aJ
		goto r
	}
	cA = m.G1
	I = cA + 52
	fe = *(*int32)(unsafe.Add(a, uint32(I)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fe != cB&1073741823 {
		aQ = 63
		goto s
	}
	if H&3 != 1 {
		goto L
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cC == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cC - 1
	aR = 0
bP:
	if aR != 0 {
		goto bL
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if fh != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cv != cI {
		goto bS
	}
bT:
	m.StepsLeft = b - 1
	fn = Fn11036(m, p+128, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	if fn != 0 {
		goto h
	}
	m.G0 = d + 32
	goto a
bN:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+176))
	if 32 <= uint32(aI) {
		goto bM
	}
	cx = *(*int32)(unsafe.Add(a, uint32(p)+60))
	fc = *(*int32)(unsafe.Add(a, uint32(cx)+2628))
	*(*int32)(unsafe.Add(a, uint32(cx)+2628)) = int32(int64(fc) | int64(int32(1)<<(uint(aI)%32)))
	goto bO
s:
	aR = aQ
	goto bP
r:
	aN = h + 4
bU:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	ff = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aN))), base.Ui32(aO), base.Ui32(aL)))
	if aO != ff {
		goto bU
	}
	aP = 0
	if base.B2i32(cz == aP)|base.B2i32(cy == aP) == aP {
		goto bV
	}
bW:
	J = 0
	if base.B2i32(fd == J)&base.B2i32(J <= aO) != 0 {
		aQ = J
		goto s
	}
	fg = base.AtomicNotify(m, aN, int32(0), int32(1))
	aQ = J
	goto s
L:
	if cy != 0 {
		goto bX
	}
bY:
	cD = cB << 1 & (H << 29) >> 31 & 2147483647
	cE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aK
	if aK == cA+124 {
		aL = cD
		aM = I
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aK-4))) = cE
	aL = cD
	aM = I
	goto r
bX:
	*(*int32)(unsafe.Add(a, uint32(I)+80)) = h + 16
	goto bY
bV:
	*(*int32)(unsafe.Add(a, uint32(aM)+80)) = 0
	goto bW
bQ:
	cF = 0
	aS = cF
	cG = cF
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(fi+aS)))
	fk = *(*int32)(unsafe.Add(a, _consts[38]))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+324))
	m.StepsLeft = b - 1
	m.T0[fl].(func(*base.Module, int32))(m, fj)
	a = m.M
	b = m.StepsLeft
	cH = cG + 1
	fm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(cH) < uint32(fm) {
		aS = aS + 4
		cG = cH
		goto bZ
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	goto bT
a8:
	fA = m.G1
	*(*int32)(unsafe.Add(a, uint32(fA+40))) = cM
	goto a9
ba:
	t = dK
	goto bb
bc:
	dL = 9223372036854775807
	goto bd
be:
	dM = int64(-9223372036854775807 - 1)
	goto bf
bg:
	dN = dL
	goto bh
ag:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if aV == 0 {
		goto aI
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 < g8 {
		goto f
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	if fE&1 != 0 {
		goto f
	}
	if aV == 1 {
		goto b
	}
	goto z
ah:
	cQ = 3540
	goto ai
k:
	a3 = a2
	goto aj
j:
	aZ = i + 4
b0:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aZ))), base.Ui32(a0), base.Ui32(aX)))
	if a0 != fJ {
		goto b0
	}
	a1 = 0
	if base.B2i32(cU == a1)|base.B2i32(cT == a1) == a1 {
		goto b1
	}
b2:
	R = 0
	if base.B2i32(fH == R)&base.B2i32(R <= a0) != 0 {
		a2 = R
		goto k
	}
	fK = base.AtomicNotify(m, aZ, int32(0), int32(1))
	a2 = R
	goto k
w:
	if cT != 0 {
		goto b3
	}
b4:
	cY = cW << 1 & (P << 29) >> 31 & 2147483647
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aW
	if aW == cV+124 {
		aX = cY
		aY = Q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aW-4))) = cZ
	aX = cY
	aY = Q
	goto j
b3:
	*(*int32)(unsafe.Add(a, uint32(Q)+80)) = i + 16
	goto b4
b1:
	*(*int32)(unsafe.Add(a, uint32(aY)+80)) = 0
	goto b2
ak:
	c0 = 0
	a4 = c0
	c1 = c0
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l1)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+a4)))
	fO = *(*int32)(unsafe.Add(a, _consts[38]))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+324))
	m.StepsLeft = b - 1
	m.T0[fP].(func(*base.Module, int32))(m, fN)
	a = m.M
	b = m.StepsLeft
	c2 = c1 + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(c2) < uint32(fQ) {
		a4 = a4 + 4
		c1 = c2
		goto b5
	}
	goto al
aG:
	c6 = 16
	a6 = c + c6
	f1 = m.G0
	S = f1 - c6
	m.G0 = S
	f2 = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	c7 = Fn918(m, f2, 1, S+8)
	a = m.M
	b = m.StepsLeft
	if c7 != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = 0
	dO = *(*int64)(unsafe.Add(a, uint32(S)+8))
	dP = 1000000000
	dQ = base.I64_div_u_s(dO, dP)
	*(*int64)(unsafe.Add(a, uint32(a6))) = dQ
	g9 = dO - dQ*dP
	*(*uint32)(unsafe.Add(a, uint32(a6)+8)) = uint32(g9)
b7:
	m.G0 = S + 16
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if f4 != 0 {
		goto as
	}
	ha = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	hb = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	hc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(ha) <= uint64(hb+hc*1000000000) {
		goto b
	}
	goto aH
b6:
	f3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f3+40))) = c7
	goto b7
at:
	f7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f7+40))) = c9
	goto au
aw:
	gk = m.G1
	*(*int32)(unsafe.Add(a, uint32(gk+40))) = df
	goto ax
ay:
	u = dX
	goto az
aA:
	dY = 9223372036854775807
	goto aB
aC:
	dZ = int64(-9223372036854775807 - 1)
	goto aD
aE:
	d0 = dY
	goto aF
aa:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	gz = m.G0
	W = gz - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = 134217727
	m.StepsLeft = b - 1
	gA = Fn10873(m, 8584077, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = gA
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bb = ba
	dg = ba + 2624
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)+2624))))
	if dh == 0 {
		goto b9
	}
	di = base.I32_ctz(dh)
	gm = 0
	gn = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(dg))), base.Ui32(base.I32_rotl(int32(-2), di))))
	dj = bb + di*320
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+320)))
	if gp == gm {
		goto b8
	}
	dk = dj - -64
	gq = 0
	*(*uint8)(unsafe.Add(a, uint32(dk)+180)) = uint8(gq)
	m.StepsLeft = b - 1
	gr = Fn11036(m, dk+128, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	if gr != 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	gs = 2624
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+2624))))
	if gt != 0 {
		bb = bc
		dg = bc + gs
		goto ca
	}
	goto Z
ab:
	gv = *(*int32)(unsafe.Add(a, uint32(j)+36))
	bd = dl
	V = gv
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = bd << 2
	dn = V + dm
	do = *(*int32)(unsafe.Add(a, uint32(dn-4)))
	if do&7 != 0 {
		be = V
		bf = -1
		goto M
	}
	dp = dn - 8
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if dq&3 != 1 {
		be = V
		bf = -2
		goto M
	}
	gw = *(*int32)(unsafe.Add(a, uint32(do)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(gw-16)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = int32(uint32(gx)>>19)&8188 + dq
	dr = *(*int32)(unsafe.Add(a, uint32(j)+36))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(dr+dm-4))))
	if gy&7 != 0 {
		goto cc
	}
	ds = -2
cd:
	be = dr
	bf = ds
M:
	dt = bf + bd
	if dt != 0 {
		bd = dt
		V = be
		goto cb
	}
	goto ac
cc:
	ds = -1
	goto cd
T:
	dy = 0
	goto U
W:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto X
O:
	dC = 0
	goto P
R:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto S
}
func Fn4259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var O, n, aO, am, aP, aQ, c, b, an, z, bP, aR, aS, ao, o, p int32
	var bQ, bR, aT, aU, q, r, P, aV, aW, ap, bS, bT, bU, bV, aX, aY int32
	var aZ, a0, bW, bX, a1, aq, Q, a2, R, a3, ar, as, a4, bY, bZ, h int32
	var d, g, S, i, a5, at, au, b0, a6, j, av, a7, a8, A, B, a9 int32
	var C, D, T, aw, ba, bb, bc, U, ax, bd, be, E, F, bf, G, H int32
	var V, ay, bg, bh, bi, bj, W, f, X, b1, az, bk, Y, Z, bl, aA int32
	var aB, aa, bm, k, bn, s, ab, b2, aC, aD, ac, aE, bo, bp, bq, aF int32
	var t, br, b3, I, bs, J, K, bt, u, v, bu, L, N, bv, l, w int32
	var bw, bx, by, ad, ae, x, bz, bA, af, ag, bB, aG, aH, b4, b5, ah int32
	var ai, bC, aI, aJ, b6, y, aj, bD, bE, bF, bG, bH, bI, b7, aK, b8 int32
	var aL, b9, bJ, bK, bL, bM, bN, ak, al, bO, aM, aN int32
	_ = b2
	O = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aO = -1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 65535 < uint32(am) {
		goto x
	}
	aP = aO
y:
	if am == 2097152 {
		goto z
	}
	aQ = aP
A:
	c = n + aQ
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n < b {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	ap = 2097152
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	bS = base.B2i32(c < b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bS)
	if c < b {
		goto E
	}
e:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
a:
	m.StepsLeft = e
	return 0
x:
	aP = -2
	goto y
z:
	aQ = aO
	goto A
l:
	bN = 1
	ak = c + bN
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d+c<<(uint(bN)%32)))))
	if base.B2i32(h&base.B2i32(ak < b) == 0)|base.B2i32(al&64512 != 55296) != 0 {
		aM = al
		aN = ak
		goto m
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(d+ak<<1))))
	if bO&64512 != 56320 {
		aM = al
		aN = ak
		goto m
	}
	aM = al<<10 + bO - 56613888
	aN = c + 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aN
	goto a
n:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bJ)
	bK = -1
	if 65535 < uint32(aL) {
		goto F
	}
	bL = bK
G:
	if aL == 2097152 {
		goto H
	}
	bM = bL
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bM + c
	goto a
J:
	a4 = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	h = bY | base.B2i32(bZ&144 != a4)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	S = P
	i = aV
	a5 = aW
	at = a4
	au = g
K:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	b0 = base.I32_div_u_s(-2147483601-S, int32(10))
	if b0 < at {
		goto L
	}
	if b <= i {
		ax = g
		goto o
	}
	if uint32(an) <= uint32(O) {
		goto M
	}
	bb = 1
	if au&bb != 0 {
		V = S
		ay = i
		bg = bb
		goto p
	}
	bc = i
N:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bc - U
	ax = U
o:
	bd = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bd
	bH = bd
	bI = ax
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	b7 = base.B2i32(c < b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b7)
	if c < b {
		goto P
	}
	goto e
q:
	aW = P - 48
	if uint32(aW) <= 9 {
		goto J
	}
	ap = P
	goto D
Q:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ao = 1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(aS+n<<(uint(ao)%32)))))
	p = n + ao
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	aT = 0
	if (bQ|base.B2i32(bR&144 != aT))&ao == aT {
		q = o
		r = p
		goto c
	}
	if b <= p {
		q = o
		r = p
		goto c
	}
	if o&64512 != 55296 {
		q = o
		r = p
		goto c
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aS+p<<1))))
	if aU&64512 != 56320 {
		q = o
		r = p
		goto c
	}
	q = o<<10 + aU - 56613888
	r = n + 2
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = r
	P = q
	aV = r
	goto q
B:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = base.B2i32(uint32(an) <= uint32(O))
	if uint32(an) <= uint32(O) {
		goto Q
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if bP != 0 {
		P = am
		aV = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aR)
	goto C
E:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(O) < uint32(bT) {
		goto R
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	a1 = 0
	aq = 1
	Q = c + aq
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(a2+c<<(uint(aq)%32)))))
	if base.B2i32((bW|base.B2i32(bX&144 != a1))&aq == a1)|base.B2i32(b <= Q)|base.B2i32(R&64512 != 55296) != 0 {
		ar = Q
		as = R
		goto r
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2+Q<<1))))
	if a3&64512 != 56320 {
		ar = Q
		as = R
		goto r
	}
	ar = c + 2
	as = R<<10 + a3 - 56613888
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ar
	goto a
R:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if bU != 0 {
		goto a
	}
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aX
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aX)
	aY = -1
	if 65535 < uint32(ap) {
		goto S
	}
	aZ = aY
T:
	if ap == 2097152 {
		goto U
	}
	a0 = aZ
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a0 + c
	goto a
S:
	aZ = -2
	goto T
U:
	a0 = aY
	goto V
f:
	m.StepsLeft = e
	return aK
W:
	if W != 44 {
		goto X
	}
	if b <= f {
		aj = g
		goto d
	}
	if z == 0 {
		goto Y
	}
	bm = 1
	k = f + bm
	bn = 0
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d+f<<(uint(bm)%32)))))
	if base.B2i32(h&base.B2i32(k < b) == bn)|base.B2i32(s&64512 != 55296) == bn {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	if s == 125 {
		goto aa
	}
	ac = s
	aE = k
ab:
	bo = 0
	bp = ac - 48
	if 9 < uint32(bp) {
		ad = ac
		ae = bo
		x = aE
		goto s
	}
	bq = ac
	aF = bo
	t = aE
	br = bp
ac:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	b3 = base.I32_div_u_s(-2147483601-bq, int32(10))
	if b3 < aF {
		goto ad
	}
	if b <= t {
		aj = g
		goto d
	}
	bu = 1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+t<<(uint(bu)%32)))))
	N = t + bu
	if base.B2i32(N < b)&h == 0 {
		goto ae
	}
	if L&64512 != 55296 {
		l = L
		w = N
		goto g
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(d+N<<1))))
	if bv&64512 != 56320 {
		l = L
		w = N
		goto g
	}
	l = L<<10 + bv - 56613888
	w = t + 2
g:
	bw = 10
	bx = aF*bw + br
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	by = l - 48
	if uint32(by) < uint32(bw) {
		bq = l
		aF = bx
		t = w
		br = by
		goto ac
	}
	ad = l
	ae = bx
	x = w
s:
	if ad == 125 {
		goto af
	}
	bE = ad
	bF = g
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	bG = base.B2i32(c < b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bG)
	if bG == 0 {
		goto e
	}
	if z == 0 {
		goto ah
	}
	goto l
t:
	goto W
p:
	bh = 10
	bi = at*bh + a5
	bj = V - 48
	if uint32(bj) < uint32(bh) {
		S = V
		i = ay
		a5 = bj
		at = bi
		au = bg
		goto K
	}
	W = V
	f = ay
	X = bi
	goto t
M:
	be = 1
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+i<<(uint(be)%32)))))
	F = i + be
	if base.B2i32(F < b)&h == 0 {
		goto ai
	}
	if E&64512 != 55296 {
		G = E
		H = F
		goto h
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d+F<<1))))
	if bf&64512 != 56320 {
		G = E
		H = F
		goto h
	}
	G = E<<10 + bf - 56613888
	H = i + 2
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = H
	V = G
	ay = H
	bg = au
	goto p
L:
	a6 = S
	j = i
	av = g
aj:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b <= j {
		ax = g
		goto o
	}
	if z == 0 {
		goto ak
	}
	a8 = 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+j<<(uint(a8)%32)))))
	B = j + a8
	if base.B2i32(B < b)&h == 0 {
		goto al
	}
	if A&64512 != 55296 {
		C = A
		D = B
		goto i
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d+B<<1))))
	if a9&64512 != 56320 {
		C = A
		D = B
		goto i
	}
	C = A<<10 + a9 - 56613888
	D = j + 2
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = D
	T = C
	aw = D
	ba = av
am:
	if uint32(T-48) < 10 {
		a6 = T
		j = aw
		av = ba
		goto aj
	}
	W = T
	f = aw
	X = 2147483647
	goto t
ak:
	a7 = 1
	if av&a7 != 0 {
		T = a6
		aw = j
		ba = a7
		goto am
	}
	bc = j
	goto N
al:
	C = A
	D = B
	goto i
ai:
	G = E
	H = F
	goto h
d:
	bD = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bD
	bE = bD
	bF = aj
	goto ag
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	aK = 1
	goto f
aa:
	if k < b {
		goto an
	}
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
	y = 2147483647
	goto b
j:
	y = X
	goto b
ao:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
	goto j
X:
	if W != 125 {
		bH = W
		bI = g
		goto O
	}
	if b <= f {
		goto ao
	}
	if z == 0 {
		goto ap
	}
	bk = 1
	Y = f + bk
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+f<<(uint(bk)%32)))))
	if base.B2i32(h&base.B2i32(Y < b) == 0)|base.B2i32(Z&64512 != 55296) != 0 {
		aA = Z
		aB = Y
		goto u
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(d+Y<<1))))
	if bl&64512 != 56320 {
		aA = Z
		aB = Y
		goto u
	}
	aA = Z<<10 + bl - 56613888
	aB = f + 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aB
	goto j
ap:
	if g&1 != 0 {
		y = X
		goto b
	}
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - az
	goto j
af:
	if x < b {
		goto aq
	}
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 1
	y = ae
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	bz = base.B2i32(c < b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bz)
	if bz == 0 {
		goto e
	}
	goto a
Y:
	if g&1 != 0 {
		goto ar
	}
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f - aa
	aj = aa
	goto d
Z:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d+k<<1))))
	b2 = base.B2i32(ab&64512 == 56320)
	if ab&64512 == 56320 {
		goto as
	}
	aC = s
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aC
	if ab&64512 == 56320 {
		goto au
	}
	aD = k
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aD
	ac = aC
	aE = aD
	goto ab
as:
	aC = ab + s<<10 - 56613888
	goto at
au:
	aD = f + 2
	goto av
ad:
	I = t
aw:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if b <= I {
		aj = g
		goto d
	}
	bs = 1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d+I<<(uint(bs)%32)))))
	K = I + bs
	if base.B2i32(K < b)&h == 0 {
		goto ax
	}
	if J&64512 != 55296 {
		u = J
		v = K
		goto k
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(d+K<<1))))
	if bt&64512 != 56320 {
		u = J
		v = K
		goto k
	}
	u = J<<10 + bt - 56613888
	v = I + 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = v
	if uint32(u-48) < 10 {
		I = v
		goto aw
	}
	ad = u
	ae = 2147483647
	x = v
	goto s
ax:
	u = J
	v = K
	goto k
ae:
	l = L
	w = N
	goto g
aq:
	bA = 1
	af = x + bA
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(d+x<<(uint(bA)%32)))))
	if base.B2i32(h&base.B2i32(af < b) == 0)|base.B2i32(ag&64512 != 55296) != 0 {
		aG = ag
		aH = af
		goto v
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d+af<<1))))
	if bB&64512 != 56320 {
		aG = ag
		aH = af
		goto v
	}
	aG = ag<<10 + bB - 56613888
	aH = x + 2
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aH
	y = ae
	goto b
an:
	ah = f + 2
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d+k<<1))))
	if base.B2i32(h&base.B2i32(ah < b) == 0)|base.B2i32(ai&64512 != 55296) != 0 {
		aI = ai
		aJ = ah
		goto w
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(d+ah<<1))))
	if bC&64512 != 56320 {
		aI = ai
		aJ = ah
		goto w
	}
	aI = ai<<10 + bC - 56613888
	aJ = f + 3
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aJ
	y = 2147483647
	goto b
ah:
	if bF&1 != 0 {
		aK = 0
		goto f
	}
	aL = bE
	goto n
P:
	if z != 0 {
		goto l
	}
	if bI&1 != 0 {
		aK = 0
		goto f
	}
	aL = bH
	goto n
F:
	bL = -2
	goto G
H:
	bM = bK
	goto I
}
func Fn4261(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var p, aJ, aY, G, aZ, bU, a0, w, a1, q, aK, bV, bW, a2, bX, ah int32
	var a3, ai, x, aj, bY, a4, aL, a5, a6, P, Q, a7, R, S, bZ, a8 int32
	var r, j, H, a9, T, U, ba, V, W, ak, aM, aN, bb, bc, bd, be int32
	var bf, aO, bg, bh, b, y, b0, I, b1, h, X, Y, z, al, d, b2 int32
	var bi, aP, bj, bk, am, an, bl, ao, ap, b3, bm, i, c, f, bn, A int32
	var aq, bo, ar, as, B, b4, aQ, bp, bq, at, au, br, Z, aa, b5, bs int32
	var bt, bu, bv, bw, bx, C, k, s, D, ab, E, by, bz, bA, bB, bC int32
	var av, aw, bD, ac, ad, J, ae, K, L, af, ag, aR, bE, F, N, ax int32
	var b6, aS, aT, ay, az, bF, t, O, b7, bG, bH, bI, b8, bJ, bK, bL int32
	var bM, bN, bO, bP, aA, aB, bQ, aC, aD, aE, aF, aG, l, u, v, n int32
	var b9, g, o, ca, cb, cc, cd, ce, aU, cf, cg, bR, aV, aH, bS, aI int32
	var bT, aW, aX, ch int32
	_, _ = bU, b6
	p = m.G0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aY = -1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 65535 < uint32(G) {
		goto u
	}
	aZ = aY
v:
	bU = base.B2i32(G == 2097152)
	if G == 2097152 {
		goto w
	}
	a0 = aZ
x:
	w = aJ + a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 != 0 {
		aO = G
		bg = aJ
		goto j
	}
	if G == 2097152 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aK = q + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	a2 = bV | base.B2i32(bW&144 != 0)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ai = G
	x = aJ
	aj = bX
y:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if x < q {
		goto z
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aK
	a8 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a8
	r = a8
	j = aK
	H = aj
e:
	switch ai - 92 {
	case 0:
		goto A
	case 1:
		aO = r
		bg = j
		goto j
	default:
		ak = r
		aM = j
		aN = H
	}
k:
	if ak != 2097152 {
		ai = ak
		x = aM
		aj = aN
		goto y
	}
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = b9
	o = a1
a:
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+67)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	cb = base.B2i32(w < g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cb)
	if w < g {
		goto B
	}
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g + 1
C:
	m.StepsLeft = e
	return
u:
	aZ = -2
	goto v
w:
	a0 = aY
	goto x
j:
	if aO == 2097152 {
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = b + 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	I = b0 | base.B2i32(bh&144 != 0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Y = aO
	z = bg
	al = b1
	d = a1
D:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if z < b {
		goto E
	}
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	bm = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bm
	i = bm
	c = y
	f = al
f:
	switch Y - 91 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if Y == 40 {
		goto H
	}
	aE = i
	aF = c
	aG = f
g:
	l = aE
	u = aF
	v = aG
	n = d
b:
	if l != 2097152 {
		Y = l
		z = u
		al = v
		d = n
		goto D
	}
	g = b
	o = n
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto d
I:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bb)
	bc = -1
	if 65535 < uint32(r) {
		goto J
	}
	bd = bc
K:
	if r == 2097152 {
		goto L
	}
	be = bd
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = be + j
	bf = q
	goto l
z:
	if uint32(p) < uint32(a3) {
		goto N
	}
	a6 = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(ah+x<<(uint(a6)%32)))))
	Q = x + a6
	if base.B2i32(Q < q)&a2 == 0 {
		goto O
	}
	if P&64512 != 55296 {
		R = P
		S = Q
		goto h
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(ah+Q<<1))))
	if a7&64512 != 56320 {
		R = P
		S = Q
		goto h
	}
	R = P<<10 + a7 - 56613888
	S = x + 2
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = S
	r = R
	j = S
	H = aj
	goto e
N:
	if aj&1 != 0 {
		goto P
	}
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
	a4 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a4
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aL)
	if 65535 < uint32(ai) {
		goto Q
	}
	a5 = -1
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a5 + x
	r = a4
	j = q
	H = aL
	goto e
P:
	r = ai
	j = x
	H = 1
	goto e
Q:
	a5 = -2
	goto R
O:
	R = P
	S = Q
	goto h
A:
	if q <= j {
		goto S
	}
	if uint32(p) < uint32(a3) {
		goto T
	}
	a9 = 1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(ah+j<<(uint(a9)%32)))))
	U = j + a9
	if base.B2i32(U < q)&a2 == 0 {
		goto U
	}
	if T&64512 != 55296 {
		V = T
		W = U
		goto i
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(ah+U<<1))))
	if ba&64512 != 56320 {
		V = T
		W = U
		goto i
	}
	V = T<<10 + ba - 56613888
	W = j + 2
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = W
	ak = V
	aM = W
	aN = H
	goto k
S:
	bf = aK
	goto l
T:
	if H&1 == 0 {
		goto I
	}
	ak = r
	aM = j
	aN = 1
	goto k
U:
	V = T
	W = U
	goto i
J:
	bd = -2
	goto K
L:
	be = bc
	goto M
E:
	if uint32(p) < uint32(X) {
		goto V
	}
	bk = 1
	am = z + bk
	an = int32(*(*uint16)(unsafe.Add(a, uint32(h+z<<(uint(bk)%32)))))
	if base.B2i32(I&base.B2i32(am < b) == 0)|base.B2i32(an&64512 != 55296) != 0 {
		ao = an
		ap = am
		goto m
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(h+am<<1))))
	if bl&64512 != 56320 {
		ao = an
		ap = am
		goto m
	}
	ao = an<<10 + bl - 56613888
	ap = z + 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ap
	i = ao
	c = ap
	f = al
	goto f
V:
	if al&1 != 0 {
		goto W
	}
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	bi = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bi
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aP)
	if 65535 < uint32(Y) {
		goto X
	}
	bj = -1
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bj + z
	i = bi
	c = b
	f = aP
	goto f
W:
	i = Y
	c = z
	f = 1
	goto f
X:
	bj = -2
	goto Y
G:
	if c < b {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	g = b
	o = d
	goto a
H:
	if i != 63 {
		goto aa
	}
	if c < b {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	g = b
	o = d
	goto a
F:
	if i == 2097152 {
		g = b
		o = d
		goto a
	}
	bn = i
	A = c
	aq = i
	bo = c
	ar = f
	as = f
	B = 0
ac:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if A < b {
		goto ad
	}
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	bs = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bs
	bt = y
	bu = y
	bv = ar
	bw = as
	bx = bs
ae:
	C = bx
	k = bt
	s = 2097152
	D = bu
	ab = bv
	E = bw
n:
	switch aq - 91 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
		J = C
		ae = k
		K = s
		L = D
		af = E
		ag = B
	}
c:
	if K != 2097152 {
		bn = J
		A = ae
		aq = K
		bo = L
		ar = ab
		as = af
		B = ag
		goto ac
	}
	aE = J
	aF = L
	aG = ab
	goto g
ad:
	if uint32(p) < uint32(X) {
		goto ai
	}
	bq = 1
	at = A + bq
	au = int32(*(*uint16)(unsafe.Add(a, uint32(h+A<<(uint(bq)%32)))))
	if base.B2i32(I&base.B2i32(at < b) == 0)|base.B2i32(au&64512 != 55296) != 0 {
		Z = au
		aa = at
		goto o
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(h+at<<1))))
	if br&64512 != 56320 {
		Z = au
		aa = at
		goto o
	}
	Z = au<<10 + br - 56613888
	aa = A + 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aa
	C = Z
	k = aa
	s = Z
	D = aa
	ab = ar
	E = as
	goto n
ai:
	if as&1 != 0 {
		goto aj
	}
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aQ)
	if 65535 < uint32(aq) {
		goto ak
	}
	bp = -1
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bp + A
	bt = b
	bu = b
	bv = aQ
	bw = 1
	bx = 2097152
	goto ae
aj:
	C = bn
	k = A
	s = aq
	D = bo
	ab = ar
	E = 1
	goto n
ak:
	bp = -2
	goto al
ah:
	if B == 0 {
		aE = C
		aF = D
		aG = ab
		goto g
	}
	J = C
	ae = k
	K = s
	L = D
	af = E
	ag = B - 1
	goto c
af:
	J = C
	ae = k
	K = s
	L = D
	af = E
	ag = B + int32(uint32(bh)>>7)
	goto c
ag:
	if !(k < b) {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		g = b
		o = d
		goto a
	}
	if uint32(p) < uint32(X) {
		goto am
	}
	bC = 1
	av = k + bC
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(h+k<<(uint(bC)%32)))))
	if base.B2i32(I&base.B2i32(av < b) == 0)|base.B2i32(aw&64512 != 55296) != 0 {
		ac = aw
		ad = av
		goto p
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(h+av<<1))))
	if bD&64512 != 56320 {
		ac = aw
		ad = av
		goto p
	}
	ac = aw<<10 + bD - 56613888
	ad = k + 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ad
	J = ac
	ae = ad
	K = ac
	L = ad
	af = E
	ag = B
	goto c
am:
	if E&1 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	by = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(by)
	bz = -1
	if 65535 < uint32(s) {
		goto ao
	}
	bA = bz
ap:
	if s == 2097152 {
		goto aq
	}
	bB = bA
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bB + k
	g = b
	o = d
	goto a
an:
	J = C
	ae = k
	K = s
	L = D
	af = 1
	ag = B
	goto c
ao:
	bA = -2
	goto ap
aq:
	bB = bz
	goto ar
q:
	l = bJ
	u = bK
	v = f
	n = d + 1
	goto b
aa:
	bJ = i
	bK = c
	goto q
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = F
	if N != 60 {
		l = N
		u = F
		v = f
		n = d
		goto b
	}
	if F < b {
		goto at
	}
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	bG = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bG
	bH = bG
	bI = y
au:
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(b8)
	bJ = bH
	bK = bI
	goto q
ab:
	if uint32(p) < uint32(X) {
		goto av
	}
	bE = 1
	F = c + bE
	N = int32(*(*uint16)(unsafe.Add(a, uint32(h+c<<(uint(bE)%32)))))
	if base.B2i32(I&base.B2i32(F < b) == 0)|base.B2i32(N&64512 != 55296) != 0 {
		goto as
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(h+F<<1))))
	b6 = base.B2i32(ax&64512 == 56320)
	if ax&64512 == 56320 {
		goto aw
	}
	aS = N
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aS
	if ax&64512 == 56320 {
		goto ay
	}
	aT = F
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aT
	l = aS
	u = aT
	v = f
	n = d
	goto b
av:
	if f&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		aR = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aR)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - aR
		g = b
		o = d
		goto a
	}
	l = 63
	u = c
	v = 1
	n = d
	goto b
aw:
	aS = ax + N<<10 - 56613888
	goto ax
ay:
	aT = c + 2
	goto az
at:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(h+F<<1))))
	az = c + 2
	if base.B2i32(I&base.B2i32(az < b) == 0)|base.B2i32(ay&64512 != 55296) != 0 {
		t = ay
		O = az
		goto r
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(h+az<<1))))
	if bF&64512 != 56320 {
		t = ay
		O = az
		goto r
	}
	t = ay<<10 + bF - 56613888
	O = c + 3
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = O
	if t == 33 {
		l = t
		u = O
		v = f
		n = d
		goto b
	}
	if t != 61 {
		bH = t
		bI = O
		goto au
	}
	l = t
	u = O
	v = f
	n = d
	goto b
Z:
	if uint32(p) < uint32(X) {
		goto aA
	}
	bP = 1
	aA = c + bP
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(h+c<<(uint(bP)%32)))))
	if base.B2i32(I&base.B2i32(aA < b) == 0)|base.B2i32(aB&64512 != 55296) != 0 {
		aC = aB
		aD = aA
		goto s
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(h+aA<<1))))
	if bQ&64512 != 56320 {
		aC = aB
		aD = aA
		goto s
	}
	aC = aB<<10 + bQ - 56613888
	aD = c + 2
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aD
	l = aC
	u = aD
	v = f
	n = d
	goto b
aA:
	if f&1 != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bL)
	bM = -1
	if 65535 < uint32(i) {
		goto aC
	}
	bN = bM
aD:
	if i == 2097152 {
		goto aE
	}
	bO = bN
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bO + c
	g = b
	o = d
	goto a
aB:
	aE = i
	aF = c
	aG = 1
	goto g
aC:
	bN = -2
	goto aD
aE:
	bO = bM
	goto aF
B:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(p) < uint32(cc) {
		goto aG
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	bR = 0
	aV = 1
	aH = w + aV
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(bS+w<<(uint(aV)%32)))))
	if base.B2i32((cf|base.B2i32(cg&144 != bR))&aV == bR)|base.B2i32(g <= aH)|base.B2i32(aI&64512 != 55296) != 0 {
		aW = aH
		aX = aI
		goto t
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS+aH<<1))))
	if bT&64512 != 56320 {
		aW = aH
		aX = aI
		goto t
	}
	aW = w + 2
	aX = aI<<10 + bT - 56613888
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aW
	m.StepsLeft = e
	return
aG:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if cd != 0 {
		goto C
	}
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w - aU
	m.StepsLeft = e
	return
}
func Fn4917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, cV, c, aM, cW, s, aN, t, G, cX, cY, aO, aP, z, cZ, c0 int32
	var c1, aQ, c2, aR, c3, aS, u, aT, aU, aV, H, c4, aW, l, n, I int32
	var d, aX, c5, c6, aY, aZ, c7, c8, c9, da, db, a0, a1, dc, dd, a2 int32
	var de, df, a3, dg, W, dh, a4, di, a5, dj, a6, dk, dl, i, a7, a8 int32
	var dm, dn, X, do, Y, dp, A, J, dq, Z, dr, ds, dt, aa, du, dv int32
	var K, dw, dx, a9, dy, ab, dz, dA, dB, ac, dC, dD, L, dE, dF, ba int32
	var dG, ad, o, bb, ae, dH, dI, bc, af, bd, dJ, be, dK, dL, bf, bg int32
	var ag, dM, dN, dO, dP, dQ, dR, dS, dT, bh, dU, ah, bi, ai, dV, dW int32
	var dX, aj, dY, dZ, N, d0, d1, bj, d2, O, d3, d4, d5, bk, bl, bm int32
	var bn, bo, bp, bq, d6, br, ak, d7, B, P, d8, al, d9, ea, eb, am int32
	var ec, ed, Q, ee, ef, bs, eg, an, eh, ei, ej, ao, ek, el, R, em int32
	var en, bt, eo, ap, v, bu, bv, ep, bw, bx, eq, h, er, by, bz, bA int32
	var aq, bB, es, et, p, eu, ev, ew, bC, ex, ey, ez, eA, eB, bD, eC int32
	var bE, eD, q, eE, eF, bF, ar, eG, eH, eI, eJ, eK, eL, eM, eN, bG int32
	var eO, as, eP, eQ, eR, eS, bH, S, bI, eT, eU, eV, eW, bJ, eX, at int32
	var eY, bK, eZ, bL, e0, e1, e2, bM, bN, e3, e4, bO, e5, au, e6, bP int32
	var T, e7, bQ, bR, C, w, av, e, e8, e9, bS, fa, fb, U, bT, bU int32
	var fc, bV, bW, bX, bY, bZ, fd, f, b0, b1, b2, aw, b3, ax, b4, ay int32
	var b5, az, b6, fe, b7, b8, b9, j, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, ca, fo, aA, cb, fp, fq, fr, x, fs, ft, cc, aB, cd, fu, ce int32
	var fv, fw, cf, cg, aC, aD, fx, ch, ci, r, D, fy, fz, cj, fA, fB int32
	var fC, ck, fD, fE, fF, fG, fH, fI, fJ, fK, cl, cm, fL, cn, co, cp int32
	var aE, cq, E, cr, aF, cs, fM, fN, fO, fP, ct, cu, F, y, aG, cv int32
	var fQ, fR, fS, fT, V, cw, cx, fU, cy, cz, cA, cB, cC, fV, g, cD int32
	var cE, cF, aH, cG, aI, cH, aJ, cI, cJ, aK, fW, cK, cL, cM, k, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, cN, cO int32
	var cP, cQ, f6, cR, cS, cT, cU int64
	_, _, _, _, _, _, _ = dj, e0, fb, fg, fP, fT, fY
	aL = 0
	cV = m.G0
	c = cV - 256
	m.G0 = c
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8581455, aL)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aM != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8581475, 0)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = c + 256
	m.StepsLeft = b
	return
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bQ == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = bR
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(C)))
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if av&3 != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(av)+28))
	if e == 0 {
		goto f
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cS = *(*int64)(unsafe.Add(a, uint32(e)+88))
	if e8 != base.I32_wrap_i64(cS) {
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if e9 != base.I32_wrap_i64(int64(uint64(cS)>>32)) {
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if bS == 1 {
		goto I
	}
	aA = bS
J:
	if aA == 0 {
		goto K
	}
	cb = aA - 1
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = cb
	if cb != 0 {
		goto f
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)+44))
	fq = *(*int32)(unsafe.Add(a, uint32(fp&-1048576)+32))
	fr = m.G0
	x = fr - 16
	m.G0 = x
	fs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cc = fs - ft
	if 4 <= uint32(cc) {
		goto L
	}
M:
	fv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	cf = fv - fw
	if uint32(cf) < 8 {
		goto N
	}
	cg = 0
	aC = cg
	aD = cg
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = -523986010112
	fx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(int32(uint32(fx-ch)>>3)) <= uint32(aC) {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1436(m, e+ch+aD, x)
	a = m.M
	b = m.StepsLeft
	ci = aC + 1
	if ci != int32(uint32(cf)>>3) {
		aC = ci
		aD = aD + 8
		goto O
	}
N:
	r = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if r == 0 {
		goto i
	}
	D = r & -1048576
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if fy == 0 {
		goto Q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(r-8)))
	cj = fz & -4
R:
	fA = *(*int32)(unsafe.Add(a, uint32(cj)))
	fB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fA)+8))))
	if fB == 0 {
		goto i
	}
	fC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(fC)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D)+32))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+16)))
	if fD == 1 {
		goto S
	}
T:
	fI = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, fI, r, fK)
	a = m.M
	b = m.StepsLeft
i:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cl
	cm = fq + 996
	if e&1048575 == cl {
		goto U
	}
	fL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e&-1048576|int32(uint32(e)>>17)&4)+192))))
	if int32(uint32(fL)>>(uint(int32(uint32(e)>>14))%32))&1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3417(m, cm, e)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = x + 16
f:
	cn = C + 12
	if bR+bQ*12 != cn {
		C = cn
		goto H
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if co == 0 {
		goto h
	}
	cp = co * 12
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == 0 {
		goto V
	}
	F = aE
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(F)))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aG&3 != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if cv == 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cU = *(*int64)(unsafe.Add(a, uint32(cv)+88))
	if fQ != base.I32_wrap_i64(cU) {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if fR != base.I32_wrap_i64(int64(uint64(cU)>>32)) {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	fT = Fn4982(m, aG, fS+840, y)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cw = 3
	cx = base.B2i32(V&cw != cw)
	if cx == 0 {
		goto X
	}
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V&-4)+124))))
	cy = fU
Y:
	cz = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(cy) <= uint32(cz) {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)+44))
	cB = 255
	cC = cA & cB
	if cC != cB {
		goto Z
	}
	g = cz
aa:
	if cx == 0 {
		goto ab
	}
	cF = V & -4
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cF)+124)), uint32(g))
	aH = *(*int32)(unsafe.Add(a, uint32(cF)+40))
	if aH == 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	if cG == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	cH = cG << 2
	aJ = cH - 4
	cI = 28
	if aJ&cI != cI {
		goto ac
	}
	cM = aI
ad:
	if uint32(aJ) < 28 {
		goto a
	}
	k = cM
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	fY = 76
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fX)+76)), uint32(g))
	fZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fZ)+76)), uint32(g))
	f0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f0)+76)), uint32(g))
	f1 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f1)+76)), uint32(g))
	f2 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f2)+76)), uint32(g))
	f3 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f3)+76)), uint32(g))
	f4 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f4)+76)), uint32(g))
	f5 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f5)+76)), uint32(g))
	cN = k + 32
	if cN != cH+aI {
		k = cN
		goto ae
	}
a:
	cO = F + 12
	if cO != cp+aE {
		F = cO
		goto W
	}
	goto h
af:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aV == 0 {
		goto n
	}
	H = aV
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+34)))
	if c4 == 0 {
		goto aj
	}
	l = c + 180
	n = H
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 0
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8472383, I)
	a = m.M
	b = m.StepsLeft
	d = c + 176
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = I
	aX = c + 180
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+36)))
	if c5&1 == I {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 2
	m.StepsLeft = b - 1
	c8 = Fn7120(m, aX, n, 0)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	switch c9 - 1 {
	case 0:
		goto o
	case 1:
		goto am
	default:
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if a6 != 2 {
		goto an
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if dk == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn6589(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
F:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = cW
	aN = aM * 12
	t = aL
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if l3 != 0 {
		goto ap
	}
	aO = G
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP&3 != 0 {
		u = t
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	if z == 0 {
		u = t
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	cP = *(*int64)(unsafe.Add(a, uint32(z)+88))
	if cZ != base.I32_wrap_i64(cP) {
		u = t
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if c0 != base.I32_wrap_i64(int64(uint64(cP)>>32)) {
		u = t
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cQ = *(*int64)(unsafe.Add(a, uint32(c1+24)))
	if cQ&-4294967296 == -523986010112 {
		goto ag
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cQ))+60))
	if aQ != 0 {
		goto ar
	}
	aR = 0
as:
	f6 = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = f6
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aR
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467666, c+160)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+84))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = c3 + aS
	u = t + aS
j:
	aT = 12
	aU = aN - aT
	if aU != 0 {
		s = s + aT
		aN = aU
		t = u
		goto ao
	}
	if u != 0 {
		goto ah
	}
	goto G
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = G
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+184)) = uint8(cX)
	m.StepsLeft = b - 1
	Fn6653(m, c+176)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = cY
	goto aq
ar:
	c2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = c2
	goto as
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aW != 0 {
		H = aW
		goto ai
	}
	goto n
at:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+244))
	i = 1
	a7 = dl
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch a7 {
	case 0:
		goto p
	case 1:
		goto av
	case 2:
		goto aw
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
o:
	df = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if df != 8 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if dh == 1 {
		goto ax
	}
	a5 = a3
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 2
	m.StepsLeft = b - 1
	dj = Fn7120(m, aX, a5, W)
	a = m.M
	b = m.StepsLeft
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c6
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+120))
	if aZ == aY {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c7
	goto o
am:
	da = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if da != 0 {
		goto c
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if db&1 == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if dc == 1 {
		goto az
	}
	a2 = a0
aA:
	*(*int32)(unsafe.Add(a, uint32(c8))) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = a2
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(de)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 6
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(a0)+36)) = a1
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = dd
	goto aA
ax:
	if W != 0 {
		goto aB
	}
	a4 = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(a3)+36)) = a4
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = di
	goto ay
aB:
	a4 = W | 1
	goto aC
u:
	goto at
an:
	if uint32(a6) < 2 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8472413, 0)
	a = m.M
	b = m.StepsLeft
	bP = n
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if T == 0 {
		goto n
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+34)))
	if e7 == 0 {
		bP = T
		goto aE
	}
	n = T
	goto ak
p:
	goto aD
v:
	switch X {
	case 0:
		Y = 8525645
		goto q
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	case 4:
		goto aI
	case 5:
		goto aJ
	case 6:
		goto aK
	case 7:
		goto aL
	case 8:
		goto aM
	case 9:
		goto aN
	default:
		bh = X
	}
aO:
	switch bh {
	case 0, 7:
		goto aP
	default:
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+68))
	switch eO - 1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if dm == 0 {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+184))
	X = dn
	goto v
av:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	switch a8 - 3 {
	case 0, 5:
		goto p
	default:
		X = a8
		goto v
	}
b:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+184))
	bh = dT
	goto aO
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	dS = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dS
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467773, c+16)
	a = m.M
	b = m.StepsLeft
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	dR = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dR
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467795, c+32)
	a = m.M
	b = m.StepsLeft
	goto b
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dQ
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467881, c+48)
	a = m.M
	b = m.StepsLeft
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = i
	dP = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = dP
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467909, c+96)
	a = m.M
	b = m.StepsLeft
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	dO = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dO
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467817, c+80)
	a = m.M
	b = m.StepsLeft
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i
	dN = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dN
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467942, c - -64)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	J = A & 3
	dq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dq == 1 {
		goto aS
	}
	if 2 <= uint32(J) {
		goto aT
	}
	ac = A & -4
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	if dC&1 != 0 {
		goto aU
	}
	L = ac
aV:
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if dE&1 != 0 {
		goto aW
	}
	ba = L
aX:
	dG = *(*int32)(unsafe.Add(a, uint32(ba+32)))
	ad = dG
w:
	o = ad
r:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+180))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	if dH&1 != 0 {
		goto aY
	}
	bc = ae
aZ:
	cR = *(*int64)(unsafe.Add(a, uint32(bc+24)))
	if cR&-4294967296 == -523986010112 {
		goto af
	}
	af = 0
	bd = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cR))+60))
	if bd != 0 {
		goto a0
	}
	be = af
a1:
	dK = *(*int32)(unsafe.Add(a, uint32(o)+36))
	dL = *(*int32)(unsafe.Add(a, uint32(o)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if base.B2i32(7 < uint32(bf))|base.B2i32(int32(1)<<(uint(bf)%32)&131 == 0) != 0 {
		ag = af
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if bg&2 != 0 {
		ag = af
		goto x
	}
	ag = bg & -4
x:
	*(*int32)(unsafe.Add(a, uint32(c+128))) = dL
	*(*int32)(unsafe.Add(a, uint32(c+132))) = dK
	*(*int32)(unsafe.Add(a, uint32(c+136))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+140))) = o
	dM = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(c+144))) = dM
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = be
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8592430, c+112)
	a = m.M
	b = m.StepsLeft
	goto b
aF:
	Y = 8509956
	goto q
aL:
	Y = 8495082
	goto q
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	do = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = do
	m.StepsLeft = b - 1
	Fn4977(m, 42, 8467860, c)
	a = m.M
	b = m.StepsLeft
	goto b
a2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if 2 <= uint32(J) {
		goto a3
	}
	aa = A & -4
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	if du&1 != 0 {
		goto a4
	}
	K = aa
a5:
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if dw&1 != 0 {
		goto a6
	}
	a9 = K
a7:
	dy = *(*int32)(unsafe.Add(a, uint32(a9+32)))
	o = dy
	goto r
a8:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if J == 3 {
		goto a8
	}
	Z = A & -4
	dr = 0
	ds = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	if ds&1 == dr {
		ad = Z
		goto w
	}
	dt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	o = dt & -8
	goto r
a4:
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	K = dv & -8
	goto a5
a6:
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	a9 = dx & -8
	goto a7
aT:
	if J == 3 {
		goto a2
	}
	ab = A & -4
	dz = 0
	dA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	if dA&1 == dz {
		ad = ab
		goto w
	}
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	o = dB & -8
	goto r
aU:
	dD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)))))
	L = dD & -8
	goto aV
aW:
	dF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	ba = dF & -8
	goto aX
aY:
	dI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	bc = dI & -8
	goto aZ
a0:
	dJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = dJ
	goto a1
aP:
	dU = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bi = ah & 3
	if 2 <= uint32(bi) {
		goto a9
	}
	aj = ah & -4
	dY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	if dY&1 != 0 {
		goto ba
	}
	N = aj
bb:
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	if d0&1 != 0 {
		goto bc
	}
	bj = N
bd:
	d2 = *(*int32)(unsafe.Add(a, uint32(bj+32)))
	O = d2
y:
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if d3 == 7 {
		goto be
	}
	bm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bm&3 != 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	if bn == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(bo) < uint32(bq) {
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if uint32(bq+d6) < uint32(bo) {
		goto k
	}
	ak = 0
z:
	if ak != 0 {
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	P = B & 3
	d8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if d8 == 1 {
		goto bf
	}
	if 2 <= uint32(P) {
		goto bg
	}
	ao = B & -4
	ek = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if ek&1 != 0 {
		goto bh
	}
	R = ao
bi:
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if em&1 != 0 {
		goto bj
	}
	bt = R
bk:
	eo = *(*int32)(unsafe.Add(a, uint32(bt+32)))
	ap = eo
A:
	v = ap
s:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bu&3 != 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+28))
	if bv == 0 {
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	if ep == 0 {
		goto d
	}
	bw = 0
	bx = v & -1048576
	eq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = *(*int32)(unsafe.Add(a, uint32(eq&-4)+28))
	er = *(*int32)(unsafe.Add(a, uint32(h)+24))
	by = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if 4 <= uint32(er-by) {
		goto bl
	}
bm:
	eD = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = eD + 1
	q = *(*int32)(unsafe.Add(a, uint32(h)+44))
	eE = *(*int32)(unsafe.Add(a, uint32(bx)+32))
	eF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eE)+8))))
	bF = 0
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(q)+28)))
	if base.B2i32(eF == bF)|ar&256 == bF {
		goto bn
	}
bo:
	eI = ar | 256
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(eI)
	eJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eJ != 7 {
		goto bp
	}
	goto d
bq:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if bi == 3 {
		goto bq
	}
	ai = ah & -4
	dV = 0
	dW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	if dW&1 == dV {
		O = ai
		goto y
	}
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)))))
	O = dX & -8
	goto y
ba:
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	N = dZ & -8
	goto bb
bc:
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N)))))
	bj = d1 & -8
	goto bd
br:
	br = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	ak = base.B2i32(br == 0) | base.B2i32(bk != br)
	goto z
be:
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(d5)+24))
	*(*int32)(unsafe.Add(a, uint32(c+252))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bl&3 == 0 {
		goto br
	}
	ak = 1
	goto z
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	if 2 <= uint32(P) {
		goto bt
	}
	am = B & -4
	ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)))))
	if ec&1 != 0 {
		goto bu
	}
	Q = am
bv:
	ee = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if ee&1 != 0 {
		goto bw
	}
	bs = Q
bx:
	eg = *(*int32)(unsafe.Add(a, uint32(bs+32)))
	v = eg
	goto s
by:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	if P == 3 {
		goto by
	}
	al = B & -4
	d9 = 0
	ea = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)))))
	if ea&1 == d9 {
		ap = al
		goto A
	}
	eb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)))))
	v = eb & -8
	goto s
bu:
	ed = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)))))
	Q = ed & -8
	goto bv
bw:
	ef = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	bs = ef & -8
	goto bx
bg:
	if P == 3 {
		goto bs
	}
	an = B & -4
	eh = 0
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)))))
	if ei&1 == eh {
		ap = an
		goto A
	}
	ej = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)))))
	v = ej & -8
	goto s
bh:
	el = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	R = el & -8
	goto bi
bj:
	en = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	bt = en & -8
	goto bk
bl:
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+32))
	bA = by
	aq = bw
	bB = bw
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(bA+h+aq)))
	et = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = es + (et + h)
	eu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if eu == 0 {
		goto B
	}
	ev = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)+8))))
	if ev == 0 {
		goto B
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	m.StepsLeft = b - 1
	Fn4921(m, h, ew)
	a = m.M
	b = m.StepsLeft
B:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bC
	ex = *(*int32)(unsafe.Add(a, uint32(h)+44))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(p)+25)))
	eA = ez & 128
	*(*uint8)(unsafe.Add(a, uint32(p)+25)) = uint8(eA)
	*(*uint16)(unsafe.Add(a, uint32(p)+26)) = uint16(bC)
	eB = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p))) = ey + eB
	bD = bB + 1
	eC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bD) < uint32(int32(uint32(eC-bE)>>2)) {
		bA = bE
		aq = aq + 4
		bB = bD
		goto bz
	}
	goto bm
bp:
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	eL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(q&-1048576)+4))
	eN = 1
	*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[42]))) = uint8(eN)
	bG = ar & 31
	m.StepsLeft = b - 1
	Fn4370(m, eK-bG, bG+eL)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	eG = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eG != 0 {
		goto bB
	}
	eH = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if eH != 0 {
		goto bA
	}
	goto bo
bC:
	i = i + 1
	a7 = au
	goto au
C:
	goto bC
D:
	au = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if au != 2 {
		goto bD
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if e6 != 0 {
		goto d
	}
	goto C
g:
	eV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	switch eV - 1 {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
	}
l:
	goto D
E:
	m.StepsLeft = b - 1
	Fn4934(m, as)
	a = m.M
	b = m.StepsLeft
	goto g
aR:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	Fn7121(m, c+180, eU)
	a = m.M
	b = m.StepsLeft
	goto g
aQ:
	as = c + 180
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if eP != 1 {
		goto E
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch eQ {
	case 0, 1:
		bH = as
	default:
		goto E
	case 7:
		goto bG
	}
bH:
	S = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.StepsLeft = b - 1
	Fn4934(m, as)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	eT = *(*int32)(unsafe.Add(a, uint32(bI)+36))
	if eT == S {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(S-4))) = 9
	goto g
bG:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+120))
	bH = eS + 20
	goto bH
bF:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if e1 != 0 {
		goto l
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if e2&1 == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if e3 == 1 {
		goto bI
	}
	bO = bM
bJ:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bO
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(e5)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 1
	goto l
bE:
	eW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eW != 8 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+72)))
	if eY == 1 {
		goto bK
	}
	bL = bJ
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 2
	m.StepsLeft = b - 1
	e0 = Fn7120(m, c+180, bL, at)
	a = m.M
	b = m.StepsLeft
	goto D
bK:
	if at != 0 {
		goto bM
	}
	bK = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(bJ)+36)) = bK
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = eZ
	goto bL
bM:
	bK = at | 1
	goto bN
bI:
	*(*int32)(unsafe.Add(a, uint32(bM)+36)) = bN
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = e4
	goto bJ
bD:
	if uint32(au) < 2 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8598715
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8606960
	base.Wasm_trap_unreachable()
	for {
	}
K:
	goto bO
I:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	fb = Fn4982(m, av, fa+840, w)
	a = m.M
	b = m.StepsLeft
	if l2 == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bT = 3
	bU = base.B2i32(U&bT != bT)
	if bU == 0 {
		goto bP
	}
	fc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U&-4)+124))))
	bV = fc
bQ:
	bW = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(bV) <= uint32(bW) {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(w)+44))
	bY = 255
	bZ = bX & bY
	if bZ != bY {
		goto bR
	}
	f = bW
bS:
	if bU == 0 {
		goto bT
	}
	b2 = U & -4
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b2)+124)), uint32(f))
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+40))
	if aw == 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if b3 == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	b4 = b3 << 2
	ay = b4 - 4
	b5 = 28
	if ay&b5 != b5 {
		goto bU
	}
	b9 = ax
bV:
	if uint32(ay) < 28 {
		goto e
	}
	j = b9
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(j)))
	fg = 76
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ff)+76)), uint32(f))
	fh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fh)+76)), uint32(f))
	fi = *(*int32)(unsafe.Add(a, uint32(j+8)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fi)+76)), uint32(f))
	fj = *(*int32)(unsafe.Add(a, uint32(j+12)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fj)+76)), uint32(f))
	fk = *(*int32)(unsafe.Add(a, uint32(j+16)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fk)+76)), uint32(f))
	fl = *(*int32)(unsafe.Add(a, uint32(j+20)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fl)+76)), uint32(f))
	fm = *(*int32)(unsafe.Add(a, uint32(j+24)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fm)+76)), uint32(f))
	fn = *(*int32)(unsafe.Add(a, uint32(j+28)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fn)+76)), uint32(f))
	ca = j + 32
	if ca != ax+b4 {
		j = ca
		goto bW
	}
e:
	fo = *(*int32)(unsafe.Add(a, uint32(e)+84))
	aA = fo
	goto J
bP:
	bV = int32(uint32(U) >> 2)
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = bZ + 1 | bX&-256
	fd = *(*int32)(unsafe.Add(a, _consts[41]))
	f = fd
	goto bS
bT:
	b0 = 1073741823
	if uint32(b0) <= uint32(f) {
		goto bX
	}
	b1 = f
bY:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b1<<2 | 3
	goto e
bX:
	b1 = b0
	goto bY
bU:
	az = ax
	b6 = 0 - (int32(uint32(ay)>>2)+1)&7
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int32)(unsafe.Add(a, uint32(az)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fe)+76)), uint32(f))
	b7 = az + 4
	b8 = b6 + 1
	if b8 != 0 {
		az = b7
		b6 = b8
		goto bZ
	}
	b9 = b7
	goto bV
L:
	aB = 0
	cd = int32(uint32(cc) >> 2)
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn1585(m, fu+e+aB, x+12)
	a = m.M
	b = m.StepsLeft
	ce = cd - 1
	if ce != 0 {
		aB = aB + 4
		cd = ce
		goto b0
	}
	goto M
b1:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
P:
	goto b1
Q:
	cj = D + 32
	goto R
S:
	fE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+68))
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG+172)))
	if fF != fH {
		goto i
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn3416(m, cm, e)
	a = m.M
	b = m.StepsLeft
	goto t
V:
	cq = cp
	E = aE
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(E)))
	aF = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if aF&3 != 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if cs == 0 {
		goto m
	}
	fM = *(*int32)(unsafe.Add(a, uint32(E+4)))
	cT = *(*int64)(unsafe.Add(a, uint32(cs)+88))
	if fM != base.I32_wrap_i64(cT) {
		goto m
	}
	fN = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if fN != base.I32_wrap_i64(int64(uint64(cT)>>32)) {
		goto m
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	fP = Fn4982(m, aF, fO+840, cr)
	a = m.M
	b = m.StepsLeft
m:
	ct = 12
	cu = cq - ct
	if cu != 0 {
		cq = cu
		E = E + ct
		goto b2
	}
	goto h
X:
	cy = int32(uint32(V) >> 2)
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = cC + 1 | cA&-256
	fV = *(*int32)(unsafe.Add(a, _consts[41]))
	g = fV
	goto aa
ab:
	cD = 1073741823
	if uint32(cD) <= uint32(g) {
		goto b3
	}
	cE = g
b4:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = cE<<2 | 3
	goto a
b3:
	cE = cD
	goto b4
ac:
	cJ = 0 - (int32(uint32(aJ)>>2)+1)&7
	aK = aI
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aK)))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(fW)+76)), uint32(g))
	cK = aK + 4
	cL = cJ + 1
	if cL != 0 {
		cJ = cL
		aK = cK
		goto b5
	}
	cM = cK
	goto ad
}
func Fn5898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cq, b, cr, cs, r, ct, i, cu, cv, cw, j, e, cx, aF, cy, aG int32
	var q, cz, cA, aH, cB, S, cC, z, aI, aJ, aK, T, aL, cD, cE, aM int32
	var aN, cF, U, aO, N, aP, aQ, V, W, aR, aS, cG, aT, aU, aV, aW int32
	var aX, X, aY, Y, Z, aZ, a0, a1, a2, cH, a3, a4, a5, aa, a6, A int32
	var B, ab, a7, cI, cJ, ac, cK, cL, ad, cM, ae, cN, af, a8, ag, cO int32
	var ah, a9, cP, ba, cQ, cR, bb, cS, cT, bc, cU, cV, bd, cW, be, o int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, g, k, c5, c6, c7, c8, ai, c9 int32
	var da, bf, db, dc, dd, de, s, C, df, dg, dh, bg, di, dj, bh, bi int32
	var bj, bk, aj, bl, bm, O, dk, bn, dl, dm, dn, bo, bp, D, E, bq int32
	var br, do, t, dp, dq, dr, bs, P, bt, bu, ak, ds, dt, bv, du, dv int32
	var dw, dx, bw, bx, by, u, F, dy, dz, bz, dA, dB, dC, bA, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, al, dL, dM, dN, dO, dP, d, f, dQ, bB int32
	var dR, bC, p, dS, dT, bD, bE, bF, dU, G, bG, bH, bI, am, bJ, dV int32
	var dW, bK, bL, dX, an, bM, Q, bN, bO, ao, ap, bP, bQ, dY, bR, bS int32
	var bT, bU, bV, aq, bW, ar, as, bX, bY, bZ, b0, dZ, b1, b2, b3, at int32
	var b4, H, I, au, b5, d0, d1, b6, d2, d3, av, b7, b8, b9, ca, aw int32
	var cb, d4, ax, d5, ay, cc, az, d6, aA, cd, d7, d8, d9, ea, eb, ec int32
	var ed, ee, aB, ef, ce, h, eg, eh, ei, ej, ek, el, em, en, aC, v int32
	var eo, R, ep, eq, er, es, cf, cg, w, J, et, eu, ch, ev, ew, ex int32
	var ci, ey, ez, eA, eB, eC, eD, eE, eF, eG, l, n, aD, K, cj, ck int32
	var eH, x, eI, eJ, eK, eL, cl, L, cm, cn, aE, eM, eN, eO, y, eP int32
	var eQ, eR, eS int32
	var eT, co, eU, cp int64
	cq = m.G0
	b = cq - 48
	m.G0 = b
	cr = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	r = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ct
	i = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 36
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	j = cw & 15
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cx&64 != 0 {
		goto v
	}
w:
	if j == 0 {
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e == cP {
		goto x
	}
	ba = 1
	if j == ba {
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cQ == e {
		g = ba
		k = i
		goto b
	}
	if uint32(j) < 3 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e == cR {
		goto y
	}
	bb = 3
	if j == bb {
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cS == e {
		g = bb
		k = i
		goto b
	}
	if uint32(j) < 5 {
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if e == cT {
		goto z
	}
	bc = 5
	if j == bc {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if cU == e {
		g = bc
		k = i
		goto b
	}
	if uint32(j) < 7 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if e == cV {
		goto A
	}
	bd = 7
	if j == bd {
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if cW == e {
		g = bd
		k = i
		goto b
	}
c:
	be = i
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = *(*int32)(unsafe.Add(a, uint32(be)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if e == cX {
		goto C
	}
	cY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if e == cY {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if e == cZ {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if e == c0 {
		goto F
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if e == c1 {
		goto G
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if e == c2 {
		goto H
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if e == c3 {
		goto I
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if c4 != e {
		be = o
		goto B
	}
	g = 7
	k = o
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c6&8 != 0 {
		goto J
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(k+g<<2)+44))
	ai = c8
K:
	if l3&255 == ai&255 {
		goto L
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bf = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if bf&6145 != 0 {
		goto M
	}
	s = bf
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if df&32 == 0 {
		goto O
	}
	m.StepsLeft = c - 1
	v = Fn3396(m, l0, 29)
	a = m.M
	c = m.StepsLeft
	if v == 0 {
		goto P
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	er = *(*int32)(unsafe.Add(a, uint32(R)+16))
	es = *(*int32)(unsafe.Add(a, uint32(R)))
	cf = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(v))), uint32(es))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = er
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = eq
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ep&1999 | 48
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(cg)))
	if w == cf {
		goto f
	}
	J = w & -1048576
	et = *(*int32)(unsafe.Add(a, uint32(J)))
	if et == 0 {
		goto Q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(w-8)))
	ch = eu & -4
R:
	ev = *(*int32)(unsafe.Add(a, uint32(ch)))
	ew = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ev)+8))))
	if ew == 0 {
		goto f
	}
	ex = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(ex)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(J)+32))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+16)))
	if ey == 1 {
		goto S
	}
T:
	eD = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE<<2)+uint32(_consts[1])))
	m.StepsLeft = c - 1
	Fn3508(m, eD, w, eF)
	a = m.M
	c = m.StepsLeft
f:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cg))), uint32(v))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = eG
	n = g
a:
	aD = l + n<<2
	K = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if K&1 == 0 {
		goto U
	}
V:
	x = s | 4
g:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)+44))
	if l3&28 != 4 {
		goto W
	}
	L = x
X:
	cm = 1
	if l3&cm != 0 {
		aE = L
		goto l
	}
	if l3&8 == 0 {
		goto Y
	}
	aE = L | 8192
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE | l3<<3&16
	*(*int32)(unsafe.Add(a, uint32(aD+44))) = eI&-256 | l3&255
	eM = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(eN)+8)) = eO
	y = cm
e:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	m.G0 = b + 48
	m.StepsLeft = c
	return y
v:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if aF == 0 {
		goto Z
	}
	q = aF
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if e != cz {
		goto ab
	}
	aH = q
ac:
	cB = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ad = cB
ad:
	g = ad & 7
	k = ad & -8
	goto b
m:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= cM {
		goto ae
	}
af:
	goto w
Z:
	m.StepsLeft = c - 1
	cy = Fn5470(m, i, l0)
	a = m.M
	c = m.StepsLeft
	if cy == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if aG == 0 {
		goto m
	}
	q = aG
	goto aa
ag:
	S = b + 16
	cC = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if cC == 0 {
		goto ah
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	aJ = 32 - aI
	if z != 0 {
		goto ai
	}
	aK = 0
aj:
	T = z + aK<<2
	aL = e & 7
	if aL != 0 {
		goto ak
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = 192
	if cE&aM == aM {
		goto al
	}
	aN = 20
am:
	cF = *(*int32)(unsafe.Add(a, uint32(e+aN)))
	U = cF
n:
	aO = U * -1640531527
	if uint32(aO) <= 1 {
		goto an
	}
	N = aO & -2
ao:
	aP = int32(uint32(N) >> (uint(aI) % 32))
	aQ = aP << 2
	V = T + aQ
	W = aQ + z
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if aR == 0 {
		A = V
		B = W
		goto h
	}
	if N == aR&-2 {
		goto ap
	}
aq:
	aT = -1
	aU = int32(int64(aT<<(uint(aJ)%32)) ^ int64(aT))
	aV = aU & (aP + 1)
	aW = aV << 2
	aX = T + aW
	X = aW + z
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	if aY == 0 {
		A = aX
		B = X
		goto h
	}
	Y = 2
	Z = aX
	aZ = aY
	a0 = X
	a1 = aV
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if N == aZ&-2 {
		goto as
	}
at:
	a3 = (Y + a1) & aU
	a4 = a3 << 2
	a5 = T + a4
	aa = a4 + z
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a6 != 0 {
		Y = Y + 1
		Z = a5
		aZ = a6
		a0 = aa
		a1 = a3
		goto ar
	}
	A = a5
	B = aa
h:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(S))) = A
au:
	eT = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eT
	co = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	ab = 0
	a7 = base.I32_wrap_i64(co)
	if a7 == ab {
		ac = ab
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(co)>>32)))))
	if uint32(cI) < 2 {
		ac = ab
		goto o
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	ac = cJ
o:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ac
	cK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ad = cL
	goto ad
ab:
	cA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cA != e {
		goto ag
	}
	aH = q + 8
	goto ac
ah:
	*(*int64)(unsafe.Add(a, uint32(S))) = 0
	goto au
ai:
	aK = int32(1) << (uint(aJ) % 32)
	goto aj
ak:
	if aL != 4 {
		U = e * -1640531527
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e^4)+8))
	U = cD
	goto n
al:
	aN = 28
	goto am
an:
	N = -2
	goto ao
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	cG = *(*int32)(unsafe.Add(a, uint32(aS&-8+aS&7<<2)+4))
	if cG == e {
		A = V
		B = W
		goto h
	}
	goto aq
as:
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	cH = *(*int32)(unsafe.Add(a, uint32(a2&-8+a2&7<<2)+4))
	if cH == e {
		A = Z
		B = a0
		goto h
	}
	goto at
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ae = l0 + 1104
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ae == cN {
		goto av
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ag = l0 + 1128
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if ag == cO {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto af
av:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = af + 3936
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = a8
	*(*int32)(unsafe.Add(a, uint32(a8))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+3940)) = ae
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ah + 3816
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+3820)) = ag
	goto ay
x:
	g = 0
	k = i
	goto b
y:
	g = 2
	k = i
	goto b
z:
	g = 4
	k = i
	goto b
A:
	g = 6
	k = i
	goto b
C:
	g = 0
	k = o
	goto b
D:
	g = 1
	k = o
	goto b
E:
	g = 2
	k = o
	goto b
F:
	g = 3
	k = o
	goto b
G:
	g = 4
	k = o
	goto b
H:
	g = 5
	k = o
	goto b
I:
	g = 6
	k = o
	goto b
J:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(k+g<<1)+36)))
	ai = c7
	goto K
L:
	y = 1
	goto e
M:
	m.StepsLeft = c - 1
	db = Fn6410(m, l0, l1, l2, ai, l3)
	a = m.M
	c = m.StepsLeft
	if db != 0 {
		dc = *(*int32)(unsafe.Add(a, uint32(l1)))
		dd = *(*int32)(unsafe.Add(a, uint32(dc)))
		de = *(*int32)(unsafe.Add(a, uint32(dd)+8))
		s = de
		goto N
	}
	y = 0
	goto e
O:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if base.B2i32(dg != C)|base.B2i32(g != j-1) == 0 {
		goto az
	}
	m.StepsLeft = c - 1
	dN = Fn5890(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if dN == 0 {
		goto aA
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	d = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dQ&64 != 0 {
		goto aB
	}
aC:
	if j == 0 {
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == d7 {
		goto aD
	}
	if j == 1 {
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f == d8 {
		goto aE
	}
	if uint32(j) < 3 {
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == d9 {
		goto aF
	}
	if j == 3 {
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if f == ea {
		goto aG
	}
	if uint32(j) < 5 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f == eb {
		goto aH
	}
	if j == 5 {
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if f == ec {
		goto aI
	}
	if uint32(j) < 7 {
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if f == ed {
		goto aJ
	}
	if j == 7 {
		goto d
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ee == f {
		aC = d
		goto aK
	}
d:
	aB = d
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if ef&16 == 0 {
		goto aM
	}
	h = *(*int32)(unsafe.Add(a, uint32(aB)+36))
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f == eg {
		goto aN
	}
	eh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if f == eh {
		goto aO
	}
	ei = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if f == ei {
		goto aP
	}
	ej = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if f == ej {
		goto aQ
	}
	ek = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if f == ek {
		goto aR
	}
	el = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if f == el {
		goto aS
	}
	em = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if f == em {
		goto aT
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if en != f {
		aB = h
		goto aL
	}
	aC = h
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	l = aC
	n = 7
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dh
	if uint32(j) <= 1 {
		goto aU
	}
	bj = g
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = 0
	aj = b + 8
	bl = b + 32
	bm = b + 12
	O = *(*int32)(unsafe.Add(a, uint32(aj)))
	if O != 0 {
		goto aW
	}
	bp = -256
aX:
	D = *(*int32)(unsafe.Add(a, uint32(bm)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E&1 == 0 {
		goto aY
	}
aZ:
	t = D | 4
i:
	if l3&28 != 4 {
		goto a0
	}
	P = t
a1:
	if l3&1 != 0 {
		ak = P
		goto p
	}
	bt = P | 8192
	if l3&4 != 0 {
		goto a2
	}
	bu = bt
a3:
	if l3&8 == 0 {
		ak = bu
		goto p
	}
	ak = bt
p:
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak | l3<<3&16
	m.StepsLeft = c - 1
	ds = Fn5461(m, l0, aj, bl, l2, bp|l3&255)
	a = m.M
	c = m.StepsLeft
	if ds == 0 {
		al = bk
		goto q
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bv)))
	dv = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = 0
	m.StepsLeft = c - 1
	bx = Fn5880(m, l0, du, int32(uint32(dv)>>6)&31, aj, dw, dx, bw)
	a = m.M
	c = m.StepsLeft
	if bx == bw {
		al = bk
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	if u == 0 {
		goto j
	}
	F = u & -1048576
	dy = *(*int32)(unsafe.Add(a, uint32(F)))
	if dy == 0 {
		goto a4
	}
	dz = *(*int32)(unsafe.Add(a, uint32(u-8)))
	bz = dz & -4
a5:
	dA = *(*int32)(unsafe.Add(a, uint32(bz)))
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dA)+8))))
	if dB == 0 {
		goto j
	}
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(u)>>6)&16380-192)))))
	if int32(uint32(dC)>>(uint(int32(uint32(u)>>3))%32))&1 != 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)+32))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+16)))
	if dD == 1 {
		goto a6
	}
a7:
	dI = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ<<2)+uint32(_consts[1])))
	m.StepsLeft = c - 1
	Fn3508(m, dI, u, dK)
	a = m.M
	c = m.StepsLeft
j:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(by))), uint32(bx))
	al = 1
q:
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	y = al
	goto e
aU:
	bg = 0
	di = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if di&16 != 0 {
		goto a8
	}
	bh = bg
	bi = bg
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	bj = bh
	goto aV
a8:
	dj = *(*int32)(unsafe.Add(a, uint32(C)+36))
	bh = 8
	bi = dj
	goto a9
aW:
	dk = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = dk - 1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dl&8 != 0 {
		goto ba
	}
	dn = *(*int32)(unsafe.Add(a, uint32(O+bn<<2)+44))
	bo = dn
bb:
	bp = bo & -256
	goto aX
ba:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(O+bn<<1)+36)))
	bo = dm
	goto bb
aY:
	bq = E & 6
	if bq != 0 {
		goto bc
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if do&2 == 0 {
		t = D
		goto i
	}
	goto aZ
bc:
	if bq != 4 {
		t = D
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(E&-8)+4))
	if base.B2i32(9 < uint32(br))|base.B2i32(int32(1)<<(uint(br)%32)&769 == 0) != 0 {
		t = D
		goto i
	}
	t = D | 8
	goto i
a0:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[2])))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+1476))
	if E == dr {
		goto bd
	}
	bs = t | 512
be:
	P = bs
	goto a1
bd:
	bs = t
	goto be
a2:
	bu = P
	goto a3
a4:
	bz = F + 32
	goto a5
a6:
	dE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+68))
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG+172)))
	if dF != dH {
		goto j
	}
	goto a7
aA:
	y = 0
	goto e
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bB == 0 {
		goto bf
	}
	p = bB
bg:
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if f != dS {
		goto bh
	}
	bD = p
bi:
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if bE != 0 {
		av = bE
		goto r
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bF
	l = bF
	n = g
	goto a
s:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= d4 {
		goto bj
	}
bk:
	goto aC
bf:
	m.StepsLeft = c - 1
	dR = Fn5470(m, d, l0)
	a = m.M
	c = m.StepsLeft
	if dR == 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bC == 0 {
		goto s
	}
	p = bC
	goto bg
t:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	l = cb
	n = g
	goto a
bl:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	goto t
r:
	b7 = av & 7
	b8 = av & -8
	b9 = base.B2i32(d != b8) | base.B2i32(uint32(b7) < uint32(j))
	if b9 != 0 {
		goto bm
	}
	ca = g
bn:
	if b9 != 0 {
		goto bo
	}
	aw = 0
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	l = aw
	n = ca
	goto a
bq:
	dU = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if dU == 0 {
		goto br
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	bH = 32 - bG
	if G != 0 {
		goto bs
	}
	bI = 0
bt:
	am = G + bI<<2
	bJ = f & 7
	if bJ != 0 {
		goto bu
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	bK = 192
	if dW&bK == bK {
		goto bv
	}
	bL = 20
bw:
	dX = *(*int32)(unsafe.Add(a, uint32(f+bL)))
	an = dX
u:
	bM = an * -1640531527
	if uint32(bM) <= 1 {
		goto bx
	}
	Q = bM & -2
by:
	bN = int32(uint32(Q) >> (uint(bG) % 32))
	bO = bN << 2
	ao = am + bO
	ap = bO + G
	bP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bP == 0 {
		H = ao
		I = ap
		goto k
	}
	if Q == bP&-2 {
		goto bz
	}
bA:
	bR = -1
	bS = int32(int64(bR<<(uint(bH)%32)) ^ int64(bR))
	bT = bS & (bN + 1)
	bU = bT << 2
	bV = am + bU
	aq = bU + G
	bW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bW == 0 {
		H = bV
		I = aq
		goto k
	}
	ar = 2
	as = bV
	bX = bW
	bY = aq
	bZ = bT
bB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Q == bX&-2 {
		goto bC
	}
bD:
	b1 = (ar + bZ) & bS
	b2 = b1 << 2
	b3 = am + b2
	at = b2 + G
	b4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if b4 != 0 {
		ar = ar + 1
		as = b3
		bX = b4
		bY = at
		bZ = b1
		goto bB
	}
	H = b3
	I = at
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = H
bE:
	eU = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eU
	cp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	au = base.I32_wrap_i64(cp)
	if au == 0 {
		goto bl
	}
	b5 = base.I32_wrap_i64(int64(uint64(cp) >> 32))
	d0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 2 <= uint32(d0) {
		goto bF
	}
	b6 = 0
bG:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b6
	d2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if uint32(d2) < 2 {
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(au)))
	av = d3
	goto r
bh:
	dT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dT != f {
		goto bq
	}
	bD = p + 8
	goto bi
br:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto bE
bs:
	bI = int32(1) << (uint(bH) % 32)
	goto bt
bu:
	if bJ != 4 {
		an = f * -1640531527
		goto u
	}
	dV = *(*int32)(unsafe.Add(a, uint32(f^4)+8))
	an = dV
	goto u
bv:
	bL = 28
	goto bw
bx:
	Q = -2
	goto by
bz:
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	dY = *(*int32)(unsafe.Add(a, uint32(bQ&-8+bQ&7<<2)+4))
	if dY == f {
		H = ao
		I = ap
		goto k
	}
	goto bA
bC:
	b0 = *(*int32)(unsafe.Add(a, uint32(as)))
	dZ = *(*int32)(unsafe.Add(a, uint32(b0&-8+b0&7<<2)+4))
	if dZ == f {
		H = as
		I = bY
		goto k
	}
	goto bD
bF:
	d1 = *(*int32)(unsafe.Add(a, uint32(au)))
	b6 = d1
	goto bG
bm:
	ca = b7
	goto bn
bo:
	aw = b8
	goto bp
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	ax = l0 + 1104
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if ax == d5 {
		goto bH
	}
bI:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	az = l0 + 1128
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if az == d6 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto bk
bH:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ay + 3936
	cc = *(*int32)(unsafe.Add(a, uint32(ay)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cc
	*(*int32)(unsafe.Add(a, uint32(cc))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+3940)) = ax
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aA + 3816
	cd = *(*int32)(unsafe.Add(a, uint32(aA)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cd
	*(*int32)(unsafe.Add(a, uint32(cd))) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+3820)) = az
	goto bK
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = d
	n = 0
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = d
	n = 1
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = d
	n = 2
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = d
	n = 3
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = d
	n = 4
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = d
	n = 5
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	l = d
	n = 6
	goto a
aM:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce
	l = ce
	n = g
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	l = h
	n = 0
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	l = h
	n = 1
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	l = h
	n = 2
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	l = h
	n = 3
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	l = h
	n = 4
	goto a
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	l = h
	n = 5
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	l = h
	n = 6
	goto a
P:
	y = 0
	goto e
Q:
	ch = J + 32
	goto R
S:
	ez = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+68))
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB+172)))
	if eA != eC {
		goto f
	}
	goto T
U:
	cj = K & 6
	if cj != 0 {
		goto bL
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if eH&2 == 0 {
		x = s
		goto g
	}
	goto V
bL:
	if cj != 4 {
		x = s
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(K&-8)+4))
	if base.B2i32(9 < uint32(ck))|base.B2i32(int32(1)<<(uint(ck)%32)&769 == 0) != 0 {
		x = s
		goto g
	}
	x = s | 8
	goto g
W:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[2])))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+1476))
	if K == eL {
		goto bM
	}
	cl = x | 512
bN:
	L = cl
	goto X
bM:
	cl = x
	goto bN
Y:
	if l3&4 != 0 {
		goto bO
	}
	cn = L | 8192
bP:
	aE = cn
	goto l
bO:
	cn = L
	goto bP
}
func Fn6046(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cp, c, cq, aF, cr, aG, cs, aH, aI, ct, aJ, cu, ab, cv, ac, cw int32
	var aK, aL, aM, ad, aN, cx, cy, cz, K, P, aO, aP, ae, aQ, aR, aS int32
	var aT, aU, cA, aV, aW, cB, aX, cC, af, aY, S, cD, cE, cF, aZ, a0 int32
	var a1, a2, ag, cG, ah, n, cH, a3, L, cI, cJ, cK, cL, a4, cM, a5 int32
	var cN, cO, cP, cQ, cR, a6, a7, a8, a9, o, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, T, p, c3, ba, N, c4, c5, c6, c7, bb, c8 int32
	var bc, c9, da, db, dc, dd, de, bd, be, bf, bg, D, df, dg, dh, di int32
	var dj, dk, dl, U, bh, ai, t, q, dm, bi, r, bj, E, dn, do, dp int32
	var dq, bk, dr, ds, dt, du, dv, bl, aj, V, bm, bn, bo, ak, al, dw int32
	var bp, am, bq, br, W, dx, dy, dz, bs, dA, dB, dC, dD, bt, dE, dF int32
	var dG, y, bu, bv, dH, dI, dJ, dK, Q, dL, bw, bx, dM, by, dN, dO int32
	var dP, X, F, dQ, bz, bA, bB, dR, dS, bC, bD, bE, dT, dU, dV, dW int32
	var dX, bF, dY, dZ, d0, e, d1, d2, d3, d4, d5, d6, d7, d8, bG, d9 int32
	var bH, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, u, em, f int32
	var en, eo, ep, eq, er, es, et, eu, bI, ev, bJ, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, v, an, ao, bK, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, bL, j, eR, eS, eT, ap, eU, eV, eW, eX, bM, bN int32
	var R, eY, eZ, e0, bO, bP, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, bQ, Y, d, fd, bR, fe, aq, bS, ff, fg, ar, fh, fi, fj int32
	var fk, as, fl, fm, bT, bU, fn, fo, fp, bV, bW, bX, fq, fr, fs, ft int32
	var fu, fv, g, fw, fx, fy, fz, fA, fB, fC, fD, bY, fE, bZ, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, w, at, fR, fS, au, fT int32
	var fU, fV, fW, av, fX, fY, fZ, O, f0, f1, f2, aw, b0, b1, f3, f4 int32
	var ax, f5, f6, f7, b2, b3, b4, f8, b5, f9, ga, b6, b7, b8, b9, gb int32
	var k, gc, ca, gd, ge, Z, gf, cb, gg, gh, ay, gi, gj, cc, gk, cd int32
	var ce, gl, gm, cf, gn, gp, gq, h, gr, gs, gt, gu, gv, gw, gx, gy int32
	var cg, gz, ch, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, x int32
	var az, gM, gN, gO, gP, gQ, gR, gS, gT, gU, s, gV, gW, i, gX int32
	var l, gY, aA, gZ, z, G, aB, g0, A, H, ci, cj, g1, aC, ck, cl int64
	var cm, g2, cn, aD, g3, B, I, aa, g4, co, aE, g5, C, J int64
	_, _ = cH, c3
	cp = m.G0
	c = cp - 160
	m.G0 = c
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aF = cq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aF
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aG = base.B2i32(uint32(cr) <= uint32(aF))
	if aG == 0 {
		goto F
	}
G:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aH != 0 {
		goto H
	}
I:
	ab = 1
q:
	if aG == 0 {
		goto J
	}
K:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1304)))
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+1304)) = uint8(aK)
	aL = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 135, aL, aK)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(aM < 2)|base.B2i32(aM == 3) == 0 {
		goto L
	}
M:
	*(*uint8)(unsafe.Add(a, uint32(ac)+1304)) = uint8(cw)
	i = aL
a:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = gX - 1
	m.G0 = c + 160
	m.StepsLeft = b
	return i
r:
	ad = 0
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 18446743528248705024 <= uint64(l) {
		goto N
	}
	aN = ad
O:
	switch aN {
	case 0:
		goto P
	default:
		i = ad
		goto a
	case 2:
		goto s
	case 4:
		goto Q
	case 6:
		goto R
	case 8:
		goto S
	case 12:
		goto T
	case 13:
		goto U
	case 14:
		goto V
	case 15:
		goto W
	}
F:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(cs) < uint32(c) {
		goto r
	}
	goto G
H:
	aI = 2
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aJ = *(*int32)(unsafe.Add(a, uint32(ct)+568))
	if aJ == 0 {
		ab = aI
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aH)+296))
	if cu != aJ {
		ab = aI
		goto q
	}
	goto I
J:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+92+ab<<2)))
	if uint32(cv) < uint32(c) {
		goto r
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto M
T:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	bL = base.I32_wrap_i64(l)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eQ
	j = c + 28
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+45)))
	if eS == 1 {
		goto X
	}
Y:
	av = 0
	m.StepsLeft = b - 1
	fX = Fn1120(m, l0, j, c+148)
	a = m.M
	b = m.StepsLeft
	if fX == av {
		s = av
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+148))
	switch fY - 1 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	default:
	case 7:
		goto ae
	case 14:
		goto af
	case 16:
		goto ag
	}
	m.StepsLeft = b - 1
	gU = Fn1815(m, l0, j)
	a = m.M
	b = m.StepsLeft
	s = gU
b:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gW
	i = s
	goto a
U:
	if l&-4294967296 == -489626271744 {
		goto ah
	}
	em = m.G0
	f = em - 16
	m.G0 = f
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	if aB&-4294967296 == -498216206336 {
		goto ai
	}
	A = aB
aj:
	H = A & -4294967296
	if H != -541165879296 {
		goto ak
	}
	m.StepsLeft = b - 1
	er = Fn1778(m, l0, base.I32_wrap_i64(A), 0)
	a = m.M
	b = m.StepsLeft
	v = er
c:
	m.G0 = f + 16
	an = v
al:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	ao = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bK
	if an == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[43])))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 32
	m.StepsLeft = b - 1
	eL = Fn5956(m, l0, c+40, c+8)
	a = m.M
	b = m.StepsLeft
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP
	i = eL
	goto a
s:
	if l&-4294967296 == -489626271744 {
		goto an
	}
	d0 = m.G0
	e = d0 - 16
	m.G0 = e
	aA = *(*int64)(unsafe.Add(a, uint32(l1)))
	if aA&-4294967296 == -498216206336 {
		goto ao
	}
	z = aA
ap:
	G = z & -4294967296
	if G != -541165879296 {
		goto aq
	}
	m.StepsLeft = b - 1
	d5 = Fn1778(m, l0, base.I32_wrap_i64(z), 0)
	a = m.M
	b = m.StepsLeft
	u = d5
d:
	m.G0 = e + 16
	i = u
	goto a
P:
	if l != int64(-9223372036854775807-1) {
		goto s
	}
	m.StepsLeft = b - 1
	dZ = Fn5977(m, l0, 25489540, 2, 0)
	a = m.M
	b = m.StepsLeft
	i = dZ
	goto a
S:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[2])))
	if base.I32_wrap_i64(l) != 0 {
		goto ar
	}
	bF = 544
as:
	dY = *(*int32)(unsafe.Add(a, uint32(dX+bF)))
	i = dY
	goto a
Q:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[2])))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+1300))
	i = dV
	goto a
W:
	S = base.I32_wrap_i64(l)
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	cE = *(*int32)(unsafe.Add(a, uint32(S&-1048576)+32))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+16)))
	if cF == 1 {
		goto at
	}
	aZ = cD
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	a2 = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	ag = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if base.B2i32(uint32(ag) < 15)|base.B2i32(ag == -3) == 0 {
		goto av
	}
	bC = a0
	bD = a1
	bE = a2
aw:
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD
	i = bC
	goto a
V:
	m.StepsLeft = b - 1
	K = Fn5450(m, l0, base.I32_wrap_i64(l), 34)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		i = ad
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn1018(m, K)
	a = m.M
	b = m.StepsLeft
	if uint32(P) <= 2 {
		goto ax
	}
	if uint32(P) < 1073741823 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cA + aV
	aW = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, aW)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cB - aV
	aY = aW
ay:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	i = aY
	goto a
R:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[2])))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+2000))
	i = cz
	goto a
N:
	aN = base.I32_wrap_i64(int64(uint64(l)>>32)) & 15
	goto O
l:
	aY = af
	goto ay
g:
	m.StepsLeft = b - 1
	cC = Fn5977(m, l0, K, P, 0)
	a = m.M
	b = m.StepsLeft
	af = cC
	goto l
az:
	aX = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[45])))
	if aX != 0 {
		af = aX
		goto l
	}
	goto g
ax:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if P == 0 {
		goto az
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[43])))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if P == 1 {
		goto aA
	}
	if base.I32_extend8_s(ae) < 0 {
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[46]))))
	if aQ == 255 {
		goto g
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(K)+1)))
	if aR < 0 {
		goto g
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[46]))))
	if aS == 255 {
		goto g
	}
	aT = aP + aQ<<8 + aS<<2
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 0 {
		goto g
	}
	af = aU
	goto l
aA:
	aT = aP + ae<<2 + 16384
	goto aB
at:
	aZ = S
	goto au
av:
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25954168
	cG = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(cG)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 343597383688
	ah = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0 | 1
	if ag == -2 {
		goto aC
	}
	p = c + 32
	c3 = 8623555
	ba = c + 36
	N = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if c4 == 1 {
		goto aD
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(dc-N) <= 6 {
		goto aE
	}
	bd = N
aF:
	be = bd + 7
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = be
	if uint32(N) <= uint32(be) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch dQ - 1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
m:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = F
	bD = dS
	bE = dR
	goto aw
t:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh != 0 {
		goto aJ
	}
aK:
	bq = c + 36
	br = *(*int32)(unsafe.Add(a, uint32(c)+52))
	W = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if dx == 1 {
		goto aL
	}
	if W == br {
		goto aM
	}
	bt = W
aN:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dF = 41
	*(*uint16)(unsafe.Add(a, uint32(dE+bt<<1))) = uint16(dF)
aO:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dG + 1
	y = c + 32
	bu = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+112)))
	if bu == bv {
		goto aP
	}
	if 1073741823 <= uint32(bu-bv) {
		goto aQ
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	dN = *(*int32)(unsafe.Add(a, uint32(y)+104))
	if dN == 1 {
		goto aR
	}
	m.StepsLeft = b - 1
	dP = Fn5138(m, y, by, 0)
	a = m.M
	b = m.StepsLeft
	X = dP
n:
	F = X
	goto h
aC:
	n = c + 32
	cH = 8623516
	a3 = c + 36
	L = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(n)+104))
	if cI == 1 {
		goto aS
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(cP-L) <= 10 {
		goto aT
	}
	a6 = L
aU:
	a7 = a6 + 11
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a7
	if uint32(L) <= uint32(a7) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if T != 0 {
		goto t
	}
	F = 0
	goto h
aS:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(cJ) < uint32(L+11) {
		goto aW
	}
	a4 = L
aX:
	cM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a5 = a4 + cM
	cN = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(a5)+7)) = cN
	gY = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(a5))) = gY
	cO = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cO + 11
	T = 1
	goto j
aW:
	m.StepsLeft = b - 1
	cK = Fn1105(m, a3, 11)
	a = m.M
	b = m.StepsLeft
	if cK != 0 {
		cL = *(*int32)(unsafe.Add(a, uint32(n)+16))
		a4 = cL
		goto aX
	}
	T = 0
	goto j
aT:
	m.StepsLeft = b - 1
	cQ = Fn1106(m, a3, 11)
	a = m.M
	b = m.StepsLeft
	if cQ != 0 {
		cR = *(*int32)(unsafe.Add(a, uint32(n)+16))
		a6 = cR
		goto aU
	}
	T = 0
	goto j
aV:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if a8 != 0 {
		goto aY
	}
	a9 = 2
aZ:
	o = L<<1 + a9
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(cV)
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(o)+10)) = uint16(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	*(*uint16)(unsafe.Add(a, uint32(o)+14)) = uint16(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	*(*uint16)(unsafe.Add(a, uint32(o)+18)) = uint16(c1)
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(o)+20)) = uint16(c2)
	T = 1
	goto j
aY:
	a9 = a8
	goto aZ
k:
	if U != 0 {
		goto t
	}
	F = 0
	goto h
aD:
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(c5) < uint32(N+7) {
		goto a0
	}
	bb = N
a1:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bc = bb + c8
	c9 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(bc)+3)) = c9
	da = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(bc))) = da
	db = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = db + 7
	U = 1
	goto k
a0:
	m.StepsLeft = b - 1
	c6 = Fn1105(m, ba, 7)
	a = m.M
	b = m.StepsLeft
	if c6 != 0 {
		c7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
		bb = c7
		goto a1
	}
	U = 0
	goto k
aE:
	m.StepsLeft = b - 1
	dd = Fn1106(m, ba, 7)
	a = m.M
	b = m.StepsLeft
	if dd != 0 {
		de = *(*int32)(unsafe.Add(a, uint32(p)+16))
		bd = de
		goto aF
	}
	U = 0
	goto k
aG:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bf != 0 {
		goto a2
	}
	bg = 2
a3:
	D = N<<1 + bg
	df = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(df)
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(dh)
	di = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(di)
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(dj)
	dk = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint16)(unsafe.Add(a, uint32(D)+10)) = uint16(dk)
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(dl)
	U = 1
	goto k
a2:
	bg = bf
	goto a3
aJ:
	ai = 0
	m.StepsLeft = b - 1
	t = Fn5450(m, l0, bh, 34)
	a = m.M
	b = m.StepsLeft
	if t == ai {
		F = ai
		goto h
	}
	q = c + 32
	m.StepsLeft = b - 1
	dm = Fn1018(m, t)
	a = m.M
	b = m.StepsLeft
	bi = dm + t
	r = bi - t
	bj = c + 36
	E = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if dn == 1 {
		goto a4
	}
	dt = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(dt-E) < uint32(r) {
		goto a5
	}
	bl = E
a6:
	aj = bl + r
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aj
	if uint32(aj) < uint32(E) {
		goto a7
	}
	if t != 0 {
		goto a8
	}
	V = 1
a9:
	bm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bm != 0 {
		goto ba
	}
	bn = 2
bb:
	bo = E<<1 + bn
	if uint32(r) <= 15 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn315(m, V, r, bo, aj-E)
	a = m.M
	b = m.StepsLeft
o:
	am = 1
u:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		F = ai
		goto h
	}
	goto aK
a7:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	do = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(do) < uint32(r+E) {
		goto bd
	}
	bk = E
be:
	if r != 0 {
		goto bf
	}
bg:
	ds = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ds + r
	goto o
bd:
	m.StepsLeft = b - 1
	dp = Fn1105(m, bj, r)
	a = m.M
	b = m.StepsLeft
	if dp != 0 {
		dq = *(*int32)(unsafe.Add(a, uint32(q)+16))
		bk = dq
		goto be
	}
	am = 0
	goto u
bf:
	dr = *(*int32)(unsafe.Add(a, uint32(q)+12))
	base.MemoryCopy(m, dr+bk, t, r)
	goto bg
a5:
	m.StepsLeft = b - 1
	du = Fn1106(m, bj, r)
	a = m.M
	b = m.StepsLeft
	if du != 0 {
		dv = *(*int32)(unsafe.Add(a, uint32(q)+16))
		bl = dv
		goto a6
	}
	am = 0
	goto u
a8:
	V = t
	goto a9
ba:
	bn = bm
	goto bb
bc:
	if t == bi {
		goto o
	}
	ak = bo
	al = V
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(dw)
	bp = al + 1
	if uint32(bp) < uint32(r+V) {
		ak = ak + 2
		al = bp
		goto bh
	}
	goto o
aL:
	if W == br {
		goto bi
	}
	bs = W
bj:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dB = 41
	*(*uint8)(unsafe.Add(a, uint32(bs+dA))) = uint8(dB)
	goto aO
bi:
	m.StepsLeft = b - 1
	dy = Fn1105(m, bq, 1)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		dz = *(*int32)(unsafe.Add(a, uint32(c)+48))
		bs = dz
		goto bj
	}
	F = 0
	goto h
aM:
	m.StepsLeft = b - 1
	dC = Fn1106(m, bq, 1)
	a = m.M
	b = m.StepsLeft
	if dC != 0 {
		dD = *(*int32)(unsafe.Add(a, uint32(c)+48))
		bt = dD
		goto aN
	}
	F = 0
	goto h
aP:
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+112))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[2])))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+448))
	X = dK
	goto n
aQ:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+160))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+160)) = dL + bw
	bx = 0
	m.StepsLeft = b - 1
	Fn1069(m, Q, 129, bx)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+160))
	*(*int32)(unsafe.Add(a, uint32(Q)+160)) = dM - bw
	X = bx
	goto n
aR:
	m.StepsLeft = b - 1
	dO = Fn5137(m, y, by, 0)
	a = m.M
	b = m.StepsLeft
	X = dO
	goto n
v:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	goto m
aI:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bA == ah {
		goto m
	}
	bB = bA
	goto v
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bz != ah {
		bB = bz
		goto v
	}
	goto m
ar:
	bF = 1876
	goto as
an:
	i = base.I32_wrap_i64(l)
	goto a
bk:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[2])))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+1300))
	u = el
	goto d
bl:
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	u = 0
	goto d
ao:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d1
	m.StepsLeft = b - 1
	d2 = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if d2 == 0 {
		goto bl
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	z = gZ
	goto ap
bm:
	if uint64(z) <= 18446743528248705023 {
		goto bn
	}
	if G <= -493921239041 {
		goto bo
	}
	if G != -493921239040 {
		goto bp
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(z)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ea
	m.StepsLeft = b - 1
	eb = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	u = eb
	goto d
aq:
	if G != -489626271744 {
		goto bm
	}
	u = base.I32_wrap_i64(z)
	goto d
bn:
	m.StepsLeft = b - 1
	d6 = Fn1790(m, l0, base.F64_reinterpret_i64(z), 10)
	a = m.M
	b = m.StepsLeft
	u = d6
	goto d
w:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[2])))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+2112))
	u = eg
	goto d
bo:
	if G == -532575944704 {
		goto bk
	}
	if G != -515396075520 {
		goto w
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[2])))
	if base.I32_wrap_i64(z) != 0 {
		goto bq
	}
	bG = 544
br:
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+bG)))
	u = d9
	goto d
bq:
	bG = 1876
	goto br
bp:
	if G != -485331304448 {
		goto w
	}
	bH = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, bH)
	a = m.M
	b = m.StepsLeft
	u = bH
	goto d
ah:
	an = base.I32_wrap_i64(l)
	goto al
bs:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[2])))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+1300))
	v = eH
	goto c
bt:
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	eE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	v = 0
	goto c
ai:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	en = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = en
	m.StepsLeft = b - 1
	eo = Fn6869(m, l0, 3, f+8)
	a = m.M
	b = m.StepsLeft
	if eo == 0 {
		goto bt
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq
	A = g0
	goto aj
bu:
	if uint64(A) <= 18446743528248705023 {
		goto bv
	}
	if H <= -493921239041 {
		goto bw
	}
	if H != -493921239040 {
		goto bx
	}
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(A)
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 32
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ew
	m.StepsLeft = b - 1
	ex = Fn5390(m, l0, f+8, 10)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	v = ex
	goto c
ak:
	if H != -489626271744 {
		goto bu
	}
	v = base.I32_wrap_i64(A)
	goto c
bv:
	m.StepsLeft = b - 1
	es = Fn1790(m, l0, base.F64_reinterpret_i64(A), 10)
	a = m.M
	b = m.StepsLeft
	v = es
	goto c
x:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[2])))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+2112))
	v = eC
	goto c
bw:
	if H == -532575944704 {
		goto bs
	}
	if H != -515396075520 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[2])))
	if base.I32_wrap_i64(A) != 0 {
		goto by
	}
	bI = 544
bz:
	ev = *(*int32)(unsafe.Add(a, uint32(eu+bI)))
	v = ev
	goto c
by:
	bI = 1876
	goto bz
bx:
	if H != -485331304448 {
		goto x
	}
	bJ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, bJ)
	a = m.M
	b = m.StepsLeft
	v = bJ
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bK
	i = 0
	goto a
X:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	ap = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[2])))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+1832))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l&4294967295 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 148
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = eX
	bM = c + 156
	bN = c + 40
	R = c + 8
	eY = *(*int32)(unsafe.Add(a, uint32(bL)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bO = *(*int32)(unsafe.Add(a, uint32(e0)+20))
	if bO != 0 {
		goto bA
	}
bB:
	m.StepsLeft = b - 1
	e1 = Fn6978(m, l0, j, bN, bM, R)
	a = m.M
	b = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	if e1 != 0 {
		goto y
	}
	au = 0
z:
	fT = *(*int32)(unsafe.Add(a, uint32(c)))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	s = au
	goto b
bC:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	goto Y
y:
	m.StepsLeft = b - 1
	fb = Fn1956(m, R)
	a = m.M
	b = m.StepsLeft
	if fb == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fc
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Y = m.G0
	d = Y + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l0 + 52
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bR = Y + -16
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fd
	if bQ != 0 {
		goto bD
	}
	ci = -532575944704
bE:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ci
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Y + -44
	cj = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cj
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 56
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fe
	bS = c + 40
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	g1 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(ff-16))) = g1
	fg = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int64)(unsafe.Add(a, uint32(Y+-8)))
	*(*int64)(unsafe.Add(a, uint32(fg-8))) = aC
	if aC&-4294967296 != -498216206336 {
		goto p
	}
	ar = base.I32_wrap_i64(aC)
	fh = *(*int32)(unsafe.Add(a, uint32(ar)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+6)))
	if fk&2 == 0 {
		goto p
	}
	ck = *(*int64)(unsafe.Add(a, uint32(R)))
	if ck&-4294967296 != -498216206336 {
		goto i
	}
	as = base.I32_wrap_i64(ck)
	fl = *(*int32)(unsafe.Add(a, uint32(as)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bT = *(*int32)(unsafe.Add(a, uint32(fm)))
	if base.B2i32(bT != 25515568)&base.B2i32(bT != 25515592) != 0 {
		goto i
	}
	cl = *(*int64)(unsafe.Add(a, uint32(as+16)))
	if cl&96 != 0 {
		goto i
	}
	bU = base.I32_wrap_i64(cl)
	if bU&128|base.B2i32(bU&7 == 6) != 0 {
		goto i
	}
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(as+32))))
	if cm == 0 {
		goto i
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cm))+8)))
	if fn&14 == 0 {
		goto p
	}
i:
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	fp = *(*int32)(unsafe.Add(a, uint32(ar+56)))
	bV = *(*int32)(unsafe.Add(a, uint32(fp)+840))
	if bV != 0 {
		goto bF
	}
	bW = ar
bG:
	*(*int64)(unsafe.Add(a, uint32(fo-8))) = base.I64_extend_i32_u(bW) | -498216206336
p:
	m.StepsLeft = b - 1
	bX = Fn5155(m, l0, d, 0, aq)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		goto bH
	}
bI:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fu = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	m.G0 = d - -64
	if bX == 0 {
		at = 0
		goto A
	}
	cn = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if cn&-4294967296 == -489626271744 {
		goto bJ
	}
	fv = m.G0
	g = fv - 16
	m.G0 = g
	aD = *(*int64)(unsafe.Add(a, uint32(bS)))
	if aD&-4294967296 == -498216206336 {
		goto bK
	}
	B = aD
bL:
	I = B & -4294967296
	if I != -541165879296 {
		goto bM
	}
	m.StepsLeft = b - 1
	fA = Fn1778(m, l0, base.I32_wrap_i64(B), 0)
	a = m.M
	b = m.StepsLeft
	w = fA
e:
	m.G0 = g + 16
	at = w
A:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	au = at
	goto z
bN:
	m.StepsLeft = b - 1
	e6 = m.T0[bP].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, j, bN, bM, R)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	if e6 != 0 {
		goto y
	}
	au = 0
	goto z
bA:
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if bP != 0 {
		goto bN
	}
	goto bB
bD:
	ci = base.I64_extend_i32_u(bQ) | -498216206336
	goto bE
bF:
	bW = bV
	goto bG
bH:
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	g2 = *(*int64)(unsafe.Add(a, uint32(fq-16)))
	*(*int64)(unsafe.Add(a, uint32(bS))) = g2
	goto bI
bJ:
	at = base.I32_wrap_i64(cn)
	goto A
bO:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[2])))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+1300))
	w = fQ
	goto e
bP:
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	fN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	w = 0
	goto e
bK:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fw
	m.StepsLeft = b - 1
	fx = Fn6869(m, l0, 3, g+8)
	a = m.M
	b = m.StepsLeft
	if fx == 0 {
		goto bP
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(g)))
	fz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	B = g3
	goto bL
bQ:
	if uint64(B) <= 18446743528248705023 {
		goto bR
	}
	if I <= -493921239041 {
		goto bS
	}
	if I != -493921239040 {
		goto bT
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(B)
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 32
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fF
	m.StepsLeft = b - 1
	fG = Fn5390(m, l0, g+8, 10)
	a = m.M
	b = m.StepsLeft
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	fI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI
	w = fG
	goto e
bM:
	if I != -489626271744 {
		goto bQ
	}
	w = base.I32_wrap_i64(B)
	goto e
bR:
	m.StepsLeft = b - 1
	fB = Fn1790(m, l0, base.F64_reinterpret_i64(B), 10)
	a = m.M
	b = m.StepsLeft
	w = fB
	goto e
B:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[2])))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+2112))
	w = fL
	goto e
bS:
	if I == -532575944704 {
		goto bO
	}
	if I != -515396075520 {
		goto B
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[2])))
	if base.I32_wrap_i64(B) != 0 {
		goto bU
	}
	bY = 544
bV:
	fE = *(*int32)(unsafe.Add(a, uint32(fD+bY)))
	w = fE
	goto e
bU:
	bY = 1876
	goto bV
bT:
	if I != -485331304448 {
		goto B
	}
	bZ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, bZ)
	a = m.M
	b = m.StepsLeft
	w = bZ
	goto e
ae:
	m.StepsLeft = b - 1
	gT = Fn6048(m, l0, j, 8503635)
	a = m.M
	b = m.StepsLeft
	s = gT
	goto b
ab:
	m.StepsLeft = b - 1
	gS = Fn6048(m, l0, j, 8494651)
	a = m.M
	b = m.StepsLeft
	s = gS
	goto b
aa:
	m.StepsLeft = b - 1
	gR = Fn6048(m, l0, j, 8464366)
	a = m.M
	b = m.StepsLeft
	s = gR
	goto b
ac:
	m.StepsLeft = b - 1
	gQ = Fn6048(m, l0, j, 8477426)
	a = m.M
	b = m.StepsLeft
	s = gQ
	goto b
ad:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b2 = 52
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + b2
	aa = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25362008
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b3
	b4 = 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + b4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f7
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 80
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	b5 = l0 + b2
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[2])))
	b6 = ga + 380
	b7 = 32
	b8 = 8
	b9 = c + b8
	gb = m.G0
	k = gb - b7
	m.G0 = k
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k + b8
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gc
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gd = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	ge = *(*int32)(unsafe.Add(a, uint32(gd+b4)))
	Z = *(*int32)(unsafe.Add(a, uint32(ge)+844))
	gf = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.StepsLeft = b - 1
	Fn6985(m, k+24, Z, l0, gf)
	a = m.M
	b = m.StepsLeft
	cb = k + 16
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if gg != 0 {
		goto bW
	}
	ce = 0
	m.StepsLeft = b - 1
	gl = Fn6640(m, l0, ca+72, b6, cb)
	a = m.M
	b = m.StepsLeft
	if gl == ce {
		cf = ce
		goto bX
	}
bY:
	m.StepsLeft = b - 1
	gm = Fn5157(m, l0, cb, l1, c+b7, b9, 0)
	a = m.M
	b = m.StepsLeft
	cf = gm
bX:
	gn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp
	m.G0 = k + 32
	if cf == 0 {
		az = av
		goto C
	}
	co = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if co&-4294967296 == -489626271744 {
		goto bZ
	}
	gq = m.G0
	h = gq - 16
	m.G0 = h
	aE = *(*int64)(unsafe.Add(a, uint32(b9)))
	if aE&-4294967296 == -498216206336 {
		goto b0
	}
	C = aE
b1:
	J = C & -4294967296
	if J != -541165879296 {
		goto b2
	}
	m.StepsLeft = b - 1
	gv = Fn1778(m, l0, base.I32_wrap_i64(C), 0)
	a = m.M
	b = m.StepsLeft
	x = gv
f:
	m.G0 = h + 16
	az = x
C:
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP
	s = az
	goto b
af:
	m.StepsLeft = b - 1
	f6 = Fn6536(m, l0, j)
	a = m.M
	b = m.StepsLeft
	s = f6
	goto b
Z:
	m.StepsLeft = b - 1
	f5 = Fn1156(m, l0, j)
	a = m.M
	b = m.StepsLeft
	s = f5
	goto b
ag:
	fZ = m.G0
	O = fZ - 16
	m.G0 = O
	f0 = *(*int32)(unsafe.Add(a, uint32(j)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	aw = *(*int32)(unsafe.Add(a, uint32(f2)))
	if base.B2i32(aw == 25515568)|base.B2i32(aw == 25515592) == 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	f4 = Fn6755(m, l0, j, 1)
	a = m.M
	b = m.StepsLeft
	ax = f4
D:
	m.G0 = O + 16
	s = ax
	goto b
b3:
	b0 = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if b0 == 0 {
		goto b4
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	if b1 != 0 {
		m.StepsLeft = b - 1
		f3 = m.T0[b1].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, 1)
		a = m.M
		b = m.StepsLeft
		ax = f3
		goto D
	}
b4:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 8428180
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 8493908
	*(*int32)(unsafe.Add(a, uint32(O))) = 8471581
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, O, 1)
	a = m.M
	b = m.StepsLeft
	ax = 0
	goto D
bW:
	gh = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ay = int32(uint32(gh) >> 8)
	gi = *(*int32)(unsafe.Add(a, uint32(Z)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	cc = int32(uint32(gj)>>6) & 31
	if uint32(ay) < uint32(cc) {
		goto b5
	}
	gk = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cd = gk + (ay-cc)<<3
b6:
	g4 = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = g4
	goto bY
b5:
	cd = Z + ay<<3 + 16
	goto b6
bZ:
	az = base.I32_wrap_i64(co)
	goto C
b7:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[2])))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+1300))
	x = gL
	goto f
b8:
	gH = *(*int32)(unsafe.Add(a, uint32(h)))
	gI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gI
	x = 0
	goto f
b0:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + 52
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gr
	m.StepsLeft = b - 1
	gs = Fn6869(m, l0, 3, h+8)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		goto b8
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(h)))
	gu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	C = g5
	goto b1
b9:
	if uint64(C) <= 18446743528248705023 {
		goto ca
	}
	if J <= -493921239041 {
		goto cb
	}
	if J != -493921239040 {
		goto cc
	}
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(C)
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + 32
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = gA
	m.StepsLeft = b - 1
	gB = Fn5390(m, l0, h+8, 10)
	a = m.M
	b = m.StepsLeft
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	gD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gD
	x = gB
	goto f
b2:
	if J != -489626271744 {
		goto b9
	}
	x = base.I32_wrap_i64(C)
	goto f
ca:
	m.StepsLeft = b - 1
	gw = Fn1790(m, l0, base.F64_reinterpret_i64(C), 10)
	a = m.M
	b = m.StepsLeft
	x = gw
	goto f
E:
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[2])))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+2112))
	x = gG
	goto f
cb:
	if J == -532575944704 {
		goto b7
	}
	if J != -515396075520 {
		goto E
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[2])))
	if base.I32_wrap_i64(C) != 0 {
		goto cd
	}
	cg = 544
ce:
	gz = *(*int32)(unsafe.Add(a, uint32(gy+cg)))
	x = gz
	goto f
cd:
	cg = 1876
	goto ce
cc:
	if J != -485331304448 {
		goto E
	}
	ch = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ch)
	a = m.M
	b = m.StepsLeft
	x = ch
	goto f
}
func Fn6962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, b, bN, al, bO, am, bP, an, ao, bQ, ap, bR, z, bS, A, bT int32
	var aq, ar, as, B, at, n, bU, au, bV, bW, av, bX, aw, bY, bZ, b0 int32
	var ax, ay, b1, az, b2, aA, b3, o, b4, C, b5, D, b6, b7, b8, E int32
	var g, b9, ca, p, cb, aB, cc, cd, aC, aD, aE, aF, aG, aH, aI, F int32
	var ce, cf, G, cg, h, H, I, ch, aJ, aK, ci, aL, J, K, aM, q int32
	var aN, L, N, aO, aP, O, aQ, aR, P, aS, cj, ck, aT, aU, aV, aW int32
	var aX, Q, R, S, aY, T, aZ, cl, cm, a0, a1, a2, a3, U, f, cn int32
	var co, V, cp, cq, a4, cr, W, a5, cs, ct, a6, a7, cu, cv, cw, a8 int32
	var cx, cy, a9, ba, bb, bc, bd, X, cz, cA, cB, Y, be, cC, cD, Z int32
	var bf, cE, aa, bg, cF, bh, bi, r, cG, cH, ab, cI, cJ, bj, bk, bl int32
	var cK, s, ac, bm, cL, cM, cN, cO, t, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, ad, cY, cZ, bn, c0, ae, bo, c1, u, bp, c2, af, bq, c3 int32
	var br, c4, c5, c6, c7, c8, bs, c9, da, ag, db, bt, bu, dc, bv, bw int32
	var bx, dd, k, de, i, e, v, df, ah, dg, dh, di, dj, dk, dl, dm int32
	var dn, do, dp, ai, aj, dq, l, dr, ds, dt, by, du, w, dv, bz, bA int32
	var bB, bC, dw, x, dx, dy, dz, bD, dA, dB, bE, d, dC, dD, dE, dF int32
	var dG, dH, bF, dI, dJ, bG, j, dK int32
	var bH, dL, dM, bI, bJ, bK, y, dN, ak, dO, dP, dQ, bL int64
	bM = m.G0
	b = bM - 160
	m.G0 = b
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	al = bN + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = al
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	am = base.B2i32(uint32(bO) <= uint32(al))
	if am == 0 {
		goto z
	}
A:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if an != 0 {
		goto B
	}
C:
	z = 1
n:
	if am == 0 {
		goto D
	}
E:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1304)))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+1304)) = uint8(aq)
	ar = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 135, ar, aq)
	a = m.M
	c = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if base.B2i32(as < 2)|base.B2i32(as == 3) == 0 {
		goto F
	}
G:
	*(*uint8)(unsafe.Add(a, uint32(A)+1304)) = uint8(bT)
	j = ar
d:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = dK - 1
	m.G0 = b + 160
	m.StepsLeft = c
	return j
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int64)(unsafe.Add(a, uint32(B+48)))
	if bH&-4294967296 == -523986010112 {
		goto e
	}
	dL = int64(*(*uint32)(unsafe.Add(a, uint32(B+60))))
	if dL<<32 != -523986010112 {
		goto e
	}
	at = base.I32_wrap_i64(bH)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if n == 5 {
		goto e
	}
	if n&254 == 6 {
		goto H
	}
	if n == 4 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av == bX {
		goto I
	}
	ax = av
	ay = B
J:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = 2
	*(*int32)(unsafe.Add(a, uint32(b1+ax<<(uint(az)%32)))) = ay
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = b2 + aA
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 48
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+o)))
	C = 4
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(C)
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(b5+o)))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l3
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	b7 = b6 | az
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(b8+o)))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	ca = b9 | C
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l3 + aA
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 25516972
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4
	p = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 88 | C
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25516932
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	aB = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	cd = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(cd+o)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 76
	if aE == g {
		goto h
	}
	if aD != 0 {
		goto K
	}
	aF = 4
L:
	aG = b + 104
	aH = b + 144
	aI = 4
	F = 0
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aF+F*12)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(cf+48)))
	cg = *(*int32)(unsafe.Add(a, uint32(G)+68))
	if cg == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(G)+64))
	H = *(*int32)(unsafe.Add(a, uint32(b+84)))
	bI = *(*int64)(unsafe.Add(a, uint32(H+16)))
	I = base.I32_wrap_i64(bI)
	ch = *(*int32)(unsafe.Add(a, uint32(I)))
	aJ = 192
	if ch&aJ == aJ {
		goto N
	}
	aK = 20
O:
	ci = *(*int32)(unsafe.Add(a, uint32(I+aK)))
	aL = 5
	J = *(*int32)(unsafe.Add(a, uint32(H+32)))
	K = *(*int32)(unsafe.Add(a, uint32(H+40)))
	aM = (base.I32_rotl((base.I32_rotl(ci, aL)^J)*-1640531527, aL) ^ K&255) * -480352335
	if uint32(aM) <= 1 {
		goto P
	}
	q = aM & -2
Q:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+56)))
	L = int32(uint32(q) >> (uint(aN) % 32))
	N = *(*int32)(unsafe.Add(a, uint32(h+L<<2)))
	if N == 0 {
		goto g
	}
	aO = 32 - aN
	aP = int32(1) << (uint(aO) % 32)
	if bI&-4294967296 != -532575944704 {
		goto R
	}
	O = 0
S:
	if N&-2 != q {
		goto i
	}
	if h != 0 {
		goto T
	}
	aQ = 0
U:
	aR = h + aQ<<2 + L<<3
	P = *(*int32)(unsafe.Add(a, uint32(aR)))
	bJ = *(*int64)(unsafe.Add(a, uint32(P+16)))
	if bJ&-4294967296 != -532575944704 {
		goto V
	}
	aS = 0
W:
	if aS != O {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(P+32)))
	if cj != J {
		goto i
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(P+40))))
	if ck == K&255 {
		a2 = N
		a3 = aR
		goto p
	}
i:
	aT = -1
	aU = int32(int64(aT<<(uint(aO)%32)) ^ int64(aT))
	aV = aU & (L + 1)
	aW = *(*int32)(unsafe.Add(a, uint32(h+aV<<2)))
	if aW == 0 {
		goto g
	}
	aX = 2
	Q = aX
	R = aV
	S = aW
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if S&-2 != q {
		goto j
	}
	aY = h + aP<<(uint(aX)%32) + R<<3
	T = *(*int32)(unsafe.Add(a, uint32(aY)))
	bK = *(*int64)(unsafe.Add(a, uint32(T+16)))
	if bK&-4294967296 != -532575944704 {
		goto Y
	}
	aZ = 0
Z:
	if aZ != O {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(T+32)))
	if cl != J {
		goto j
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(T+40))))
	if cm == K&255 {
		a2 = S
		a3 = aY
		goto p
	}
j:
	a0 = (R + Q) & aU
	a1 = *(*int32)(unsafe.Add(a, uint32(h+a0<<2)))
	if a1 != 0 {
		Q = Q + 1
		R = a0
		S = a1
		goto X
	}
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8603598
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(bP) < uint32(b) {
		goto o
	}
	goto A
B:
	ao = 2
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ap = *(*int32)(unsafe.Add(a, uint32(bQ)+568))
	if ap == 0 {
		z = ao
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(an)+296))
	if bR != ap {
		z = ao
		goto n
	}
	goto C
D:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+92+z<<2)))
	if uint32(bS) < uint32(b) {
		goto o
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 4
	goto G
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3
	j = 1
	goto d
H:
	if n != 7 {
		goto e
	}
	dM = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0 + 52
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	au = 0
	m.StepsLeft = c - 1
	Fn6748(m, l0, b+96, au)
	a = m.M
	c = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	j = au
	goto d
a:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25516932
	dG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bF != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 25516972
	dI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	bG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bG == 4 {
		j = d
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, bG)
	a = m.M
	c = m.StepsLeft
	j = d
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25516972
	dy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bD != 4 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25516932
	dA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB
	bE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bE == 0 {
		d = f
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, bE)
	a = m.M
	c = m.StepsLeft
	d = f
	goto a
r:
	if ak == -523986010112 {
		goto ae
	}
	bB = 6
af:
	bC = base.I32_extend8_s(bB)
	dw = m.G0
	x = dw - 16
	m.G0 = x
	if 7 <= uint32(bC) {
		goto ag
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bC<<2)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(x))) = dx
	m.StepsLeft = c - 1
	Fn11038(m, l0, 655, x, 3)
	a = m.M
	c = m.StepsLeft
	m.G0 = x + 16
	d = f
	goto a
ah:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	j = 0
	goto d
I:
	aw = 3
	m.StepsLeft = c - 1
	bY = Fn11080(m, l2, 1, 4, 2, aw, aw, 268435455)
	a = m.M
	c = m.StepsLeft
	if bY == 0 {
		goto ah
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ax = b0
	ay = bZ
	goto J
h:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(c0+48)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if bo&4 == 0 {
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if c1|bo&1 != 0 {
		goto ai
	}
	m.StepsLeft = c - 1
	c7 = Fn1735(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if c7 != 0 {
		goto k
	}
	d = 0
	goto a
K:
	aF = aD
	goto L
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bb == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bd = l0 + 52
	X = bc
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	m.StepsLeft = c - 1
	cB = Fn6962(m, l0, b+72, l2, cA, b+156)
	a = m.M
	c = m.StepsLeft
	if cB == 0 {
		d = f
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int64)(unsafe.Add(a, uint32(Y+48)))
	if y&-4294967296 == -523986010112 {
		goto l
	}
	be = 0
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(Y+60))))
	ak = dN << 32
	cC = base.B2i32(ak != -523986010112)
	if cC == be {
		goto al
	}
	Z = be
am:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bf == 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = cE
	bg = bf << 2
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if Y != cF {
		goto ao
	}
	if Z != 0 {
		goto t
	}
	goto r
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	f = 0
	if U == f {
		d = f
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+40))))
	switch co - 1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
m:
	ba = F + 1
	if ba != aE {
		F = ba
		goto M
	}
	goto aj
as:
	U = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	goto ap
N:
	aK = 28
	goto O
P:
	q = -2
	goto Q
R:
	O = I
	goto S
p:
	if 1 < uint32(a2) {
		goto as
	}
	goto g
T:
	aQ = aP
	goto U
V:
	aS = base.I32_wrap_i64(bJ)
	goto W
Y:
	aZ = base.I32_wrap_i64(bK)
	goto Z
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25516972
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a8 != 4 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25516932
	cx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a9 == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn1062(m, a9)
	a = m.M
	c = m.StepsLeft
	goto m
aq:
	m.StepsLeft = c - 1
	cu = Fn7032(m, l0, aH, aG, U)
	a = m.M
	c = m.StepsLeft
	if cu != 0 {
		goto m
	}
	d = f
	goto a
ar:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25516932
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + aI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = 25516972
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24 | aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	m.StepsLeft = c - 1
	cq = Fn7031(m, l0, b+72, b+40, b+12)
	a = m.M
	c = m.StepsLeft
	if cq == V {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a4 == 0 {
		goto u
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = cr
	a5 = a4 << 2
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = c - 1
	ct = Fn7032(m, l0, aH, aG, cs)
	a = m.M
	c = m.StepsLeft
	if ct == 0 {
		goto q
	}
	a6 = 4
	a7 = a5 - a6
	if a7 != 0 {
		W = W + a6
		a5 = a7
		goto av
	}
	goto u
at:
	m.StepsLeft = c - 1
	Fn1062(m, a8)
	a = m.M
	c = m.StepsLeft
	goto au
l:
	bn = X + 4
	if bn != bc+bb<<2 {
		X = bn
		goto ak
	}
	goto h
al:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(y)))))
	Z = base.B2i32(cD == 4)
	goto am
t:
	r = base.I32_wrap_i64(y)
	if ak != -523986010112 {
		goto v
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cG != 4 {
		goto v
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(cH+48)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if cI&2 == 0 {
		goto b
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if cJ&2 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uint32(bj) < uint32(bk) {
		goto aw
	}
	bl = bk
ax:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bl
	cK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = cK + 16
w:
	cP = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+148))
	if 4294967293 < uint32(cQ) {
		goto l
	}
	dQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	bL = dQ | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	cS = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+156))
	m.StepsLeft = c - 1
	cU = Fn1734(m, cT, l0, bL)
	a = m.M
	c = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	if cU == 0 {
		d = f
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(cX+48)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if cY&4 == 0 {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cZ + 1
	goto l
s:
	if Z != 0 {
		goto r
	}
	goto t
ao:
	bh = 4
	bi = bg - bh
	if bi != 0 {
		aa = aa + bh
		bg = bi
		goto an
	}
	goto s
v:
	s = *(*int32)(unsafe.Add(a, uint32(r)+160))
	if s != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8585197
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	bl = bj
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ac = s + 16
	dO = int64(*(*uint32)(unsafe.Add(a, uint32(s+60))))
	if dO<<32 != -523986010112 {
		t = ac
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if cL != 7 {
		t = ac
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	dP = *(*int64)(unsafe.Add(a, uint32(bm)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dP
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cM
	m.StepsLeft = c - 1
	Fn6748(m, l0, b+32, 0)
	a = m.M
	c = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	d = f
	goto a
k:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(c8+48)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+1)))
	if c9&2 == 0 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if l3 == da {
		goto x
	}
az:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l4))) = dt
	d = 1
	goto a
ai:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	if bp != 0 {
		goto aA
	}
	af = 0
aB:
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66]))) = bp + bq
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67]))) = af + bq
	*(*int32)(unsafe.Add(a, uint32(ae)+148)) = af
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(c3+48)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1)))
	if c4&4 == 0 {
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if c5 != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	c6 = Fn1735(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if c6 != 0 {
		goto k
	}
	d = 0
	goto a
aA:
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	af = c2
	goto aB
aC:
	by = 0
	du = m.G0
	w = du - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	m.StepsLeft = c - 1
	dv = Fn10873(m, 8584077, w)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dv
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ag == 0 {
		goto aC
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)))
	bt = *(*int32)(unsafe.Add(a, uint32(db+ag<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ag - 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	dc = *(*int32)(unsafe.Add(a, uint32(bu)+148))
	if dc == -1 {
		goto aD
	}
	bv = 5
aE:
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx
	dd = *(*int32)(unsafe.Add(a, uint32(bw+48)))
	k = dd + 160
	de = m.G0
	i = de - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		goto f
	}
	v = e & -1048576
	df = *(*int32)(unsafe.Add(a, uint32(v)))
	if df != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ah)+8))))
	if dg == 0 {
		goto f
	}
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(dh)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto f
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if di == 1 {
		goto aF
	}
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(do<<2)+uint32(_consts[1])))
	m.StepsLeft = c - 1
	Fn3508(m, dn, e, dp)
	a = m.M
	c = m.StepsLeft
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai == 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai&-1048576)))
	if aj == 0 {
		goto y
	}
	if e != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	m.StepsLeft = c - 1
	Fn1422(m, aj, aj+128, i+8, 20)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = i + 16
	if bw != bx {
		goto x
	}
	goto az
aD:
	bv = 6
	goto aE
aF:
	dj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+68))
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl+172)))
	if dk != dm {
		goto f
	}
	goto aG
y:
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if dr != 1 {
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if k == ds {
		goto aJ
	}
	m.StepsLeft = c - 1
	Fn1413(m, l+128, i+12)
	a = m.M
	c = m.StepsLeft
	goto c
aH:
	dq = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if dq != 0 {
		goto c
	}
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(l)+156)) = 0
	goto c
ae:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(y)))))
	if bz == 7 {
		goto aK
	}
	bA = bz
aL:
	bB = bA
	goto af
aK:
	bA = 6
	goto aL
ag:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8587333
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = c - 1
	Fn1062(m, bD)
	a = m.M
	c = m.StepsLeft
	goto ad
aa:
	m.StepsLeft = c - 1
	Fn1062(m, bF)
	a = m.M
	c = m.StepsLeft
	goto ab
}
func Fn7012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cA, b, X, cB, cC, cD, cE, u, Y, cF, cG, cH, cI, cJ, aW, cK int32
	var cL, v, n, w, i, Z, aX, cM, aY, cN, aZ, a0, cO, a1, aa, cP int32
	var a2, t, a3, cQ, cR, ab, a4, a5, cS, cT, A, B, cU, d, N, cV int32
	var o, e, cW, a6, cX, a7, k, cY, cZ, a8, a9, j, ba, x, c0, c1 int32
	var bb, c2, c3, c4, c5, s, bc, O, c6, c7, bd, c8, c9, da, db, dc int32
	var dd, de, df, dg, C, be, bf, bg, ac, dh, bh, di, D, dj, dk, ad int32
	var dl, E, bi, bj, bk, ae, bl, dm, dn, bm, bn, do, af, bo, P, bp int32
	var bq, ag, ah, br, bs, dp, bt, bu, bv, bw, bx, ai, by, aj, ak, bz int32
	var bA, bB, bC, dq, bD, bE, bF, al, bG, F, G, am, bH, dr, ds, an int32
	var bI, dt, du, dv, ao, ap, bJ, dw, aq, dx, ar, bK, as, dy, at, bL int32
	var bM, dz, dA, dB, dC, dD, dE, dF, dG, au, dH, g, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, bN, bO, bP, bQ, bR, bS, bT, p, q, Q, av, dQ int32
	var dR, dS, aw, R, dT, ax, dU, bU, dV, S, T, dW, dX, dY, dZ, d0 int32
	var bV, ay, d1, d2, U, d3, d4, bW, d5, d6, d7, d8, d9, bX, ea, bY int32
	var az, aA, bZ, eb, ec, b0, b1, H, V, aB, ed, b2, ee, ef, eg, eh int32
	var ei, r, aC, aD, ej, ek, b3, el, b4, b5, aE, aF, em, en, b6, eo int32
	var b7, ep, eq, W, f, aG, aH, er, es, b8, et, b9, eu, ev, ew, ca int32
	var ex, ey, ez, eA, eB, cb, eC, eD, aI, eE, aJ, eF, eG, aK, cc, cd int32
	var eH, eI, eJ, aL, aM, aN, I, eK, eL, eM, ce, eN, eO, eP, eQ, eR int32
	var aO, eS, h, J, cf, cg, eT, eU, K, aP, ch, aQ, eV, y, aR, ci int32
	var cj, eW, aS, eX, ck, eY, aT, eZ, cl, cm, e0, L, e1, e2, l, e3 int32
	var e4, cn, e5, e6, e7, e8 int32
	var aU, co, cp, e9, aV, cq, cr, fa, cs, ct, cu, fb, cv, fc, cw, cx int64
	var cy, cz, z int64
	cA = m.G0
	b = cA - 80
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cD == 25511648 {
		goto L
	}
	u = X
M:
	Y = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(u) | -498216206336
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aW = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if aW == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if cK == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	cL = Fn7010(m, l0, b+32, l2, b+16, 1, l3)
	a = m.M
	c = m.StepsLeft
	cn = cL
N:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	m.G0 = b + 80
	m.StepsLeft = c
	return cn
L:
	cE = *(*int32)(unsafe.Add(a, uint32(X+24)))
	u = cE
	goto M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 24
	v = b + 44
	n = u
	w = 0
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i&1 != 0 {
		goto P
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	cO = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if base.B2i32(uint32(a1) < 25493792)|base.B2i32(25494656 <= uint32(a1)) != 0 {
		d = i
		N = a0
		goto o
	}
	if i&6 != 0 {
		A = i
		B = n
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aa == 0 {
		A = i
		B = n
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a2&64 != 0 {
		goto Q
	}
	t = cP
R:
	a3 = a2 & 1024
	if a3 != 0 {
		goto S
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	ab = cR
T:
	if uint32((ab-48)&65535) < 10 {
		goto p
	}
	a4 = ab & 65535
	switch a4 - 73 {
	case 0, 5:
		goto p
	case 1, 2, 3, 4:
		A = i
		B = n
		goto f
	default:
	}
	if a4 != 45 {
		A = i
		B = n
		goto f
	}
p:
	if a3 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t + aa<<1
	m.StepsLeft = c - 1
	Fn6193(m, b+48, b - -64)
	a = m.M
	c = m.StepsLeft
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if cS != 0 {
		goto W
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = cT
	B = a5
f:
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	d = A
	N = cU
o:
	cV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	o = cV & 15
	if o == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cW&64 == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if a6 == 0 {
		goto X
	}
	k = a6
Y:
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != cY {
		goto Z
	}
	a8 = k
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if a9 != 0 {
		ao = a9
		goto r
	}
e:
	aw = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dT = *(*int32)(unsafe.Add(a, uint32(R)))
	ax = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(ax)))
	bU = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if bU == aw {
		aL = aw
		aM = ax
		aN = w
		goto i
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	if dV == 0 {
		aL = aw
		aM = ax
		aN = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+1152))
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	if S != 0 {
		goto ab
	}
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(R)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	U = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+792))
	*(*int32)(unsafe.Add(a, uint32(U)+792)) = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = U
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d4
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(bW)
	d5 = *(*int32)(unsafe.Add(a, uint32(R)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+16))
	m.StepsLeft = c - 1
	bX = m.T0[d9].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v, l2, b - -64)
	a = m.M
	c = m.StepsLeft
	if bX == bW {
		goto s
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if ea&1 == 0 {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az&1 == 0 {
		goto t
	}
	aA = int32(uint32(az) >> 1)
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bZ-12)))
	if uint32(eb) <= uint32(aA) {
		goto t
	}
	ct = *(*int64)(unsafe.Add(a, uint32(bZ+aA<<3)))
	cu = ct & -4294967296
	if base.B2i32(base.I32_wrap_i64(ct) != 1)&base.B2i32(cu == -506806140928) != 0 {
		goto ad
	}
	if cu != -506806140928 {
		H = aA
		V = 3
		goto u
	}
t:
	m.StepsLeft = c - 1
	Fn6985(m, b+72, bY, l0, az)
	a = m.M
	c = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if b0 != 0 {
		goto ae
	}
	b1 = w
af:
	H = b1
	V = base.B2i32(b0 != 0)
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ay
	if ay != 0 {
		goto ag
	}
	b2 = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b2
	if aB != 0 {
		goto ai
	}
aj:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ef)+1152)) = eg
	if bX == 0 {
		goto ak
	}
	if V == 0 {
		goto al
	}
	if V != 3 {
		r = H
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	fb = *(*int64)(unsafe.Add(a, uint32(ei+H<<3)))
	cv = fb
am:
	*(*int64)(unsafe.Add(a, uint32(l3))) = cv
	l = 1
a:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	cn = l
	goto N
v:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	n = I
	w = aN
	goto O
k:
	aO = 0
	eS = m.G0
	h = eS - 32
	m.G0 = h
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	cf = J & 7
	if cf == aO {
		goto an
	}
	cg = 1
	if J&cg != 0 {
		z = base.I64_extend_i32_u(int32(uint32(J)>>(uint(cg)%32))) | -541165879296
		goto l
	}
	if cf != 4 {
		z = -523986010112
		goto l
	}
	z = base.I64_extend_i32_u(J&-8) | -485331304448
l:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h))) = l0 + 52
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eT
	if z&-4294967296 == -489626271744 {
		K = base.I32_wrap_i64(z)
		goto ao
	}
	m.StepsLeft = c - 1
	eU = Fn5996(m, l0, h+8)
	a = m.M
	c = m.StepsLeft
	K = eU
ao:
	aP = 0
	if K == aP {
		L = aP
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	if ch&16 == 0 {
		goto ap
	}
	y = K
	aR = ch
aq:
	ci = y + 8
	cj = aR & 64
	if aR&1024 != 0 {
		goto ar
	}
	eY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cj != 0 {
		goto as
	}
	aT = eY
at:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aT
	eZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aT + eZ<<1
	cl = h + 28
	m.StepsLeft = c - 1
	Fn6418(m, cl, l0, h+20)
	a = m.M
	c = m.StepsLeft
	cm = cl
au:
	e0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	L = e0
w:
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e2
	m.G0 = h + 32
	if L == 0 {
		l = aO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	m.StepsLeft = c - 1
	Fn11038(m, l0, 1, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, L)
	a = m.M
	c = m.StepsLeft
	l = aO
	goto a
i:
	if aL != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if I == 0 {
		goto k
	}
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	ce = *(*int32)(unsafe.Add(a, uint32(eM)+20))
	if ce == 0 {
		goto v
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if eN == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eO
	m.StepsLeft = c - 1
	eP = Fn7010(m, l0, b+56, l2, b+16, 1, l3)
	a = m.M
	c = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR
	l = eP
	goto a
x:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aL = cc
	aM = eJ
	aN = cd
	goto i
j:
	if r&24 == 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = -523986010112
	if r&16 == 0 {
		goto aw
	}
ax:
	W = m.G0
	f = W + -64
	m.G0 = f
	if r&8 != 0 {
		goto ay
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	eC = *(*int32)(unsafe.Add(a, uint32(cb)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	aI = *(*int32)(unsafe.Add(a, uint32(eD)))
	if aI == 25358736 {
		goto az
	}
	if aI == 25454128 {
		goto aA
	}
	if aI != 25454104 {
		goto aB
	}
	m.StepsLeft = c - 1
	eG = Fn5265(m, v, l2, l3)
	a = m.M
	c = m.StepsLeft
	if eG != 0 {
		goto m
	}
aC:
	aK = 0
y:
	m.G0 = f - -64
	l = aK
	goto a
z:
	cc = 1
	cd = w
	goto x
A:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dQ&8 != 0 {
		goto aD
	}
	dS = *(*int32)(unsafe.Add(a, uint32(Q+av<<2)+44))
	r = dS
	goto j
b:
	Q = p
	av = q
	goto A
B:
	p = bT
	q = 1
	goto b
C:
	p = bS
	q = 2
	goto b
D:
	p = bR
	q = 3
	goto b
E:
	p = bQ
	q = 4
	goto b
F:
	p = bP
	q = 5
	goto b
G:
	p = bO
	q = 6
	goto b
aE:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bM = 0
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if dz == d {
		p = e
		q = bM
		goto b
	}
	if o == 1 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dA == d {
		bT = e
		goto B
	}
	if uint32(o) < 3 {
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dB == d {
		bS = e
		goto C
	}
	if o == 3 {
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dC == d {
		bR = e
		goto D
	}
	if uint32(o) < 5 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dD == d {
		bQ = e
		goto E
	}
	if o == 5 {
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dE == d {
		bP = e
		goto F
	}
	if uint32(o) < 7 {
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if dF == d {
		bO = e
		goto G
	}
	if o == 7 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if dG == d {
		bN = e
		goto aF
	}
c:
	au = e
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dH&16 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(au)+36))
	dI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dI == d {
		p = g
		q = bM
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dJ == d {
		bT = g
		goto B
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dK == d {
		bS = g
		goto C
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dL == d {
		bR = g
		goto D
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if dM == d {
		bQ = g
		goto E
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if dN == d {
		bP = g
		goto F
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if dO == d {
		bO = g
		goto G
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if dP != d {
		au = g
		goto aG
	}
	bN = g
aF:
	p = bN
	q = 7
	goto b
H:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= dw {
		goto aH
	}
aI:
	goto q
r:
	ap = ao & -8
	if ap == 0 {
		goto e
	}
	bJ = ao & 7
	if base.B2i32(ap == e)&base.B2i32(uint32(o) <= uint32(bJ)) != 0 {
		goto e
	}
	Q = ap
	av = bJ
	goto A
aJ:
	ad = b + 48
	dl = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if dl == 0 {
		goto aK
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	bj = 32 - bi
	if E != 0 {
		goto aL
	}
	bk = 0
aM:
	ae = E + bk<<2
	bl = d & 7
	if bl != 0 {
		goto aN
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = 192
	if dn&bm == bm {
		goto aO
	}
	bn = 20
aP:
	do = *(*int32)(unsafe.Add(a, uint32(d+bn)))
	af = do
I:
	bo = af * -1640531527
	if uint32(bo) <= 1 {
		goto aQ
	}
	P = bo & -2
aR:
	bp = int32(uint32(P) >> (uint(bi) % 32))
	bq = bp << 2
	ag = ae + bq
	ah = bq + E
	br = *(*int32)(unsafe.Add(a, uint32(ah)))
	if br == 0 {
		F = ag
		G = ah
		goto g
	}
	if P == br&-2 {
		goto aS
	}
aT:
	bt = -1
	bu = int32(int64(bt<<(uint(bj)%32)) ^ int64(bt))
	bv = bu & (bp + 1)
	bw = bv << 2
	bx = ae + bw
	ai = bw + E
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	if by == 0 {
		F = bx
		G = ai
		goto g
	}
	aj = 2
	ak = bx
	bz = by
	bA = ai
	bB = bv
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if P == bz&-2 {
		goto aV
	}
aW:
	bD = (aj + bB) & bu
	bE = bD << 2
	bF = ae + bE
	al = bE + E
	bG = *(*int32)(unsafe.Add(a, uint32(al)))
	if bG != 0 {
		aj = aj + 1
		ak = bF
		bz = bG
		bA = al
		bB = bD
		goto aU
	}
	F = bF
	G = al
g:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(ad))) = F
aX:
	fa = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fa
	cs = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	am = 0
	bH = base.I32_wrap_i64(cs)
	if bH == am {
		an = am
		goto J
	}
	dr = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(cs)>>32)))))
	if uint32(dr) < 2 {
		an = am
		goto J
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bH)))
	an = ds
J:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = an
	bI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bI == 0 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if uint32(du) < 2 {
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bI)))
	ao = dv
	goto r
K:
	ba = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if ba != 0 {
		D = ba
		goto h
	}
	x = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0-16))))
	if c1&8 != 0 {
		s = x
		goto d
	}
	cq = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if cq&-4294967296 == -515396075520 {
		s = x
		goto d
	}
	bb = base.I32_wrap_i64(cq)
	if bb == 0 {
		s = x
		goto d
	}
	cr = *(*int64)(unsafe.Add(a, uint32(bb+40)))
	if base.B2i32(cr&8 == 0) == 0 {
		goto aY
	}
	if cr&16 == 0 {
		s = x
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if c2 != 0 {
		s = x
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if c3 != 0 {
		s = x
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if c4 != 0 {
		s = 1
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	s = base.B2i32(c5 != 0)
d:
	bc = s
aZ:
	if bc != 0 {
		goto z
	}
	O = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6-16))))
	if c7&8 == O {
		D = O
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+16)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da != 25489056 {
		D = O
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if db == 0 {
		D = O
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bd+16)))
	dd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dc)+8))))
	de = *(*int32)(unsafe.Add(a, uint32(j+32)))
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	C = *(*int32)(unsafe.Add(a, uint32(dg)))
	if base.B2i32(uint32(C) < 25493792)|base.B2i32(25494656 <= uint32(C)) != 0 {
		goto a0
	}
	be = 25494368
	if uint32(C) < uint32(be) {
		goto a1
	}
	bf = be
a2:
	if uint32(C) < 25494080 {
		goto a3
	}
	bg = bf
a4:
	ac = base.I32_div_s(C-bg, int32(24))
	if base.B2i32(14 < uint32(ac))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ac)%32))&1 == 0) != 0 {
		goto a5
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[68])))
	bh = dh
a6:
	di = base.I32_div_u_s(dd-de, bh)
	D = di
h:
	if uint64(base.I64_extend_i32_u(D)) <= uint64(aV) {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	dk = Fn6154(m, dj, l0, base.I32_wrap_i64(aV), l3)
	a = m.M
	c = m.StepsLeft
	l = dk
	goto a
W:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	j = a5
	aV = e9
	goto K
P:
	Z = int32(uint32(i) >> 1)
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(aX-12)))
	if uint32(Z) < uint32(cM) {
		goto a7
	}
a8:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	cN = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if base.B2i32(uint32(aZ) < 25493792)|base.B2i32(25494656 <= uint32(aZ)) != 0 {
		d = i
		N = aY
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	cp = base.I64_extend_i32_u(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cp
	j = n
	aV = cp
	goto K
a7:
	aU = *(*int64)(unsafe.Add(a, uint32(aX+Z<<3)))
	co = aU & -4294967296
	if base.B2i32(base.I32_wrap_i64(aU) != 1)&base.B2i32(co == -506806140928) != 0 {
		goto aE
	}
	if co != -506806140928 {
		cv = aU
		goto am
	}
	goto a8
Q:
	t = i + 8
	goto R
S:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ab = cQ
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t + aa
	m.StepsLeft = c - 1
	Fn6195(m, b+48, b+72)
	a = m.M
	c = m.StepsLeft
	goto V
X:
	m.StepsLeft = c - 1
	cX = Fn5470(m, e, l0)
	a = m.M
	c = m.StepsLeft
	if cX == 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if a7 == 0 {
		goto H
	}
	k = a7
	goto Y
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cZ != d {
		goto aJ
	}
	a8 = k + 8
	goto aa
aY:
	bc = 1
	goto aZ
a5:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	bh = 1
	goto a6
a1:
	bf = 25494080
	goto a2
a3:
	bg = 25493792
	goto a4
aK:
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	goto aX
aL:
	bk = int32(1) << (uint(bj) % 32)
	goto aM
aN:
	if bl != 4 {
		af = d * -1640531527
		goto I
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d^4)+8))
	af = dm
	goto I
aO:
	bn = 28
	goto aP
aQ:
	P = -2
	goto aR
aS:
	bs = *(*int32)(unsafe.Add(a, uint32(ag)))
	dp = *(*int32)(unsafe.Add(a, uint32(bs&-8+bs&7<<2)+4))
	if dp == d {
		F = ag
		G = ah
		goto g
	}
	goto aT
aV:
	bC = *(*int32)(unsafe.Add(a, uint32(ak)))
	dq = *(*int32)(unsafe.Add(a, uint32(bC&-8+bC&7<<2)+4))
	if dq == d {
		F = ak
		G = bA
		goto g
	}
	goto aW
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aq = l0 + 1104
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aq == dx {
		goto a9
	}
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	as = l0 + 1128
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if as == dy {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto aI
a9:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = ar + 3936
	bK = *(*int32)(unsafe.Add(a, uint32(ar)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bK
	*(*int32)(unsafe.Add(a, uint32(bK))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+3940)) = aq
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = at + 3816
	bL = *(*int32)(unsafe.Add(a, uint32(at)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bL
	*(*int32)(unsafe.Add(a, uint32(bL))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+3820)) = as
	goto bc
aD:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(Q+av<<1)+36)))
	r = dR
	goto j
s:
	H = w
	V = 0
	goto u
ad:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = S
	goto k
ab:
	T = S
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if R == dX {
		goto bf
	}
bg:
	bV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bV != 0 {
		T = bV
		goto be
	}
	goto ac
bf:
	dY = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dZ == d0 {
		goto bd
	}
	goto bg
ae:
	b1 = ec
	goto af
ag:
	ed = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	b2 = ed
	goto ah
ai:
	ee = *(*int32)(unsafe.Add(a, uint32(aB)+792))
	*(*int32)(unsafe.Add(a, uint32(aB)+792)) = ee - 1
	goto aj
ak:
	l = 0
	goto a
al:
	cc = 0
	cd = H
	goto x
av:
	aC = int32(uint32(r) >> 8)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ej = *(*int32)(unsafe.Add(a, uint32(aD)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	b3 = int32(uint32(ek)>>6) & 31
	if uint32(aC) < uint32(b3) {
		goto bh
	}
	el = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	b4 = el + (aC-b3)<<3
bi:
	fc = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = fc
	l = 1
	goto a
bh:
	b4 = aD + aC<<3 + 16
	goto bi
aw:
	b5 = 1
	if r&8 == 0 {
		l = b5
		goto a
	}
	aE = int32(uint32(r) >> 8)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	en = *(*int32)(unsafe.Add(a, uint32(em)+4))
	b6 = int32(uint32(en)>>6) & 31
	if uint32(aE) < uint32(b6) {
		goto bj
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	b7 = eo + (aE-b6)<<3
bk:
	ep = *(*int32)(unsafe.Add(a, uint32(b7)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	if eq == 0 {
		l = b5
		goto a
	}
	goto ax
bj:
	b7 = aF + aE<<3 + 16
	goto bk
ay:
	aG = int32(uint32(r) >> 8)
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	er = *(*int32)(unsafe.Add(a, uint32(aH)))
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	b8 = int32(uint32(es)>>6) & 31
	if uint32(aG) < uint32(b8) {
		goto bl
	}
	et = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	b9 = et + (aG-b8)<<3
bm:
	eu = *(*int32)(unsafe.Add(a, uint32(b9)))
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(eu))))
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ev
	if cw == 0 {
		goto bn
	}
	cx = cw | -498216206336
bo:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cx
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = W + -28
	cy = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = cy
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cy
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 25362008
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l0 + 56
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ca
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = f - -64
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ew
	m.StepsLeft = c - 1
	ex = Fn5157(m, l0, W+-56, b+16, W+-48, l3, 3)
	a = m.M
	c = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	eB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eB
	aK = ex
	goto y
bl:
	b9 = aH + aG<<3 + 16
	goto bm
bn:
	cx = -523986010112
	goto bo
m:
	aK = 1
	goto y
az:
	eE = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(eE-4)))
	if aJ < 0 {
		goto bp
	}
	cz = base.I64_extend_i32_u(aJ) | -541165879296
bq:
	*(*int64)(unsafe.Add(a, uint32(l3))) = cz
	goto m
bp:
	cz = base.I64_reinterpret_f64(base.F64_convert_i32_u(aJ))
	goto bq
aB:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607029
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = c - 1
	eF = Fn5259(m, l0, v, l2, l3)
	a = m.M
	c = m.StepsLeft
	if eF != 0 {
		goto m
	}
	goto aC
an:
	z = base.I64_extend_i32_u(J) | -489626271744
	goto l
ap:
	m.StepsLeft = c - 1
	aQ = Fn5955(m, K, l0)
	a = m.M
	c = m.StepsLeft
	if aQ == 0 {
		L = aP
		goto w
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	y = aQ
	aR = eV
	goto aq
ar:
	eW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cj != 0 {
		goto br
	}
	aS = eW
bs:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aS
	eX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aS + eX
	ck = h + 28
	m.StepsLeft = c - 1
	Fn6424(m, ck, l0, h+20)
	a = m.M
	c = m.StepsLeft
	cm = ck
	goto au
br:
	aS = ci
	goto bs
as:
	aT = ci
	goto at
}
func Fn7636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, b0, c, b1, aI, b2, b3, aJ, b4, b5, b6, aK, aL, b7, b8, t int32
	var aM, b9, aN, ca, aO, aP, o, aQ, i, aR, cb, e, aS, aT, aU, cc int32
	var cd, ce, aV, aW, cf, cg, ch, aX, X, Y, aY, ci, cj, ck, aZ, Z int32
	var a0, cl, cm, cn, a1, aa, a2, co, cp, cq, a3, ab, a4, cr, cs, ct int32
	var a5, ac, ad, a6, cu, cv, cw, a7, k, a8, ae, af, ag, cx, a9, cy int32
	var cz, ba, cA, cB, cC, cD, cE, bb, cF, cG, cH, cI, cJ, cK, bc, cL int32
	var cM, cN, cO, cP, cQ, bd, cR, cS, cT, cU, cV, cW, cX, cY, u, cZ int32
	var c0, c1, c2, c3, f, g, c4, c5, be, d, c6, c7, c8, bf, c9, v int32
	var w, ah, bg, ai, da, x, aj, y, ak, db, z, bh, dc, bi, dd, al int32
	var A, bj, B, C, bk, bl, am, de, D, bm, df, bn, dg, an, ao, dh int32
	var E, F, bo, bp, bq, di, br, ap, aq, p, dj, bs, ar, dk, bt, G int32
	var q, n, dl, bu, bv, dm, as, bw, dn, r, H, do, at, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, bx, dy, by, bz, bA, dz, I, dA, j, au int32
	var av, dB, J, bB, dC, dD, dE, bC, dF, K, L, aw, bD, ax, dG, N int32
	var ay, O, az, dH, P, bE, dI, bF, dJ, aA, Q, bG, R, S, bH, bI int32
	var aB, dK, T, bJ, dL, bK, dM, aC, aD, dN, U, V, bL, bM, bN, dO int32
	var bO, aE, aF, s, dP, bP, aG, dQ, bQ, aH, dR, bR, dS, bS, dT, W int32
	var dU, dV, bT, dW, bU, h, dX, dY, bV, dZ, d0 int32
	var d1, bW, bX, bY, d2, d3, d4, d5, bZ, d6, d7, d8, d9 int64
	l = 0
	b0 = m.G0
	c = b0 - 272
	m.G0 = c
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = 8
	d1 = *(*int64)(unsafe.Add(a, uint32(b1-aI)))
	*(*uint32)(unsafe.Add(a, uint32(c)+204)) = uint32(d1)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = l0 + 12
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	aJ = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aI
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = l
	m.StepsLeft = b - 1
	b4 = Fn7639(m, l0, c+204, c+232)
	a = m.M
	b = m.StepsLeft
	if b4 == l {
		h = l
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+235)))
	*(*uint8)(unsafe.Add(a, uint32(c)+230)) = uint8(b5)
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+233)))
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(b6)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+236)))
	*(*uint8)(unsafe.Add(a, uint32(c)+231)) = uint8(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+232)))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 754974720
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(c)+242)) = uint8(b7)
	b8 = int32(*(*uint16)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(b8)
	if aL != 0 {
		goto t
	}
u:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = t
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	m.StepsLeft = b - 1
	Fn2448(m, c+248, c+8)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+260)))
	if aM == t {
		goto v
	}
	switch aM - 2 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	case 4:
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25362088
	dX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aJ != bV {
		goto x
	}
y:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0
	m.G0 = c + 272
	m.StepsLeft = b
	return h
t:
	base.MemoryCopy(m, c+240|4, c+228, aL)
	goto u
l:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
m:
	bU = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, bU, 1)
	a = m.M
	b = m.StepsLeft
	h = bU
	goto a
w:
	if l0 != 0 {
		goto z
	}
A:
	h = 0
	goto a
n:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[2])))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+2032))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bC == dF {
		goto B
	}
	bP = bC
C:
	aG = bP + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aG
	if aG != 0 {
		goto D
	}
	bS = 0
	dT = m.G0
	W = dT - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	m.StepsLeft = b - 1
	dU = Fn10873(m, 8584077, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dU
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = j
	av = bz
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int64)(unsafe.Add(a, uint32(dB+av<<3))) = base.I64_extend_i32_u(au) | -541165879296
	J = au
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 7 {
		goto n
	}
	bB = J + 1
	if g&(int32(2)<<(uint(J)%32))&254 == 0 {
		J = bB
		goto F
	}
	au = bB
	av = av + 1
	goto E
G:
	bA = 0
	dz = m.G0
	I = dz - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	m.StepsLeft = b - 1
	dA = Fn10873(m, 8584077, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = dA
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto a
I:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8597601
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	if b9 == 0 {
		goto J
	}
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(ca)
	bX = *(*int64)(unsafe.Add(a, uint32(c)+248))
	aO = base.I32_wrap_i64(int64(uint64(bX) >> 32))
	aP = base.I32_wrap_i64(bX)
K:
	m.StepsLeft = b - 1
	o = Fn10778(m, aO, aP, c+240, c+268)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if 0 < aQ {
		goto L
	}
	m.StepsLeft = b - 1
	i = Fn909(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	aR = c + 240
	cb = m.G0
	e = cb - 16
	m.G0 = e
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = e + 12
	cc = *(*int32)(unsafe.Add(a, uint32(aT)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+96))
	m.StepsLeft = b - 1
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, aT, 1, aU)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aS < aV {
		k = aV
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = *(*int32)(unsafe.Add(a, uint32(aW)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+96))
	m.StepsLeft = b - 1
	ch = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, aW, 2, aU)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < aX {
		k = aX
		goto d
	}
	if (ce-1)&-3 != 0 {
		goto M
	}
	X = -128
N:
	switch ch - 1 {
	case 0, 2:
		goto O
	default:
		Y = X
	}
P:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	ci = *(*int32)(unsafe.Add(a, uint32(aY)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+96))
	m.StepsLeft = b - 1
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, aY, 3, e+12)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < aZ {
		k = aZ
		goto d
	}
	switch ck - 1 {
	case 0, 2:
		goto Q
	default:
		Z = Y
	}
R:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	cl = *(*int32)(unsafe.Add(a, uint32(a0)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+96))
	m.StepsLeft = b - 1
	cn = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, a0, 4, e+12)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < a1 {
		k = a1
		goto d
	}
	switch cn - 1 {
	case 0, 2:
		goto S
	default:
		aa = Z
	}
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	co = *(*int32)(unsafe.Add(a, uint32(a2)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+96))
	m.StepsLeft = b - 1
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, a2, 5, e+12)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < a3 {
		k = a3
		goto d
	}
	switch cq - 1 {
	case 0, 2:
		goto U
	default:
		ab = aa
	}
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	cr = *(*int32)(unsafe.Add(a, uint32(a4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+96))
	m.StepsLeft = b - 1
	ct = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, a4, 6, e+12)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < a5 {
		k = a5
		goto d
	}
	switch ct - 1 {
	case 0, 2:
		goto W
	default:
		ac = ab
	}
X:
	ad = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	cu = *(*int32)(unsafe.Add(a, uint32(a6)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+96))
	m.StepsLeft = b - 1
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, a6, 7, e+12)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ad < a7 {
		k = a7
		goto d
	}
	switch cw - 1 {
	case 0, 2:
		goto Y
	default:
		ae = ac
		af = ad
	}
o:
	*(*uint8)(unsafe.Add(a, uint32(aR)+1)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(ae)
	m.G0 = e + 16
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+241)))
	if ag != 0 {
		goto Z
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(o)+141)))
	ba = int32(uint32(cz)>>3)&15 - 1
	if 7 <= uint32(ba) {
		goto I
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	Fn7645(m, c+248, cB, 8402388)
	a = m.M
	b = m.StepsLeft
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+260)))
	if cC == 0 {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if cD != 3 {
		goto h
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+252)))
	bb = c + 254
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cE^28525|(cF^110) == 0 {
		goto aa
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+252)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cH^30067|(cI^110) == 0 {
		goto ab
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+252)))
	bc = c + 254
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cK^24947|(cL^116) == 0 {
		goto ac
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+252)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cN^29286|(cO^105) == 0 {
		goto ad
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+252)))
	bd = c + 254
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cQ^30068|(cR^101) == 0 {
		goto ae
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+252)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cT^25975|(cU^100) == 0 {
		goto af
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+252)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c+254))))
	if cW^26740|(cX^117) != 0 {
		goto h
	}
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	f = cY
b:
	g = cA
	bY = base.I64_extend_i32_u(f)&255 | -541165879296
ag:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	m.StepsLeft = b - 1
	m.T0[c5].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	be = 0
	if ag != 0 {
		h = be
		goto a
	}
	d = c + 40
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[2])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+580))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bf == c9 {
		goto ah
	}
	bs = bf
ai:
	ar = bs + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar
	if ar == 0 {
		goto G
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bt = dk + ar<<4
	*(*int32)(unsafe.Add(a, uint32(bt-8))) = c8
	*(*int64)(unsafe.Add(a, uint32(bt-16))) = bY
	G = 0
	q = base.I32_popcnt(g)
	m.StepsLeft = b - 1
	n = Fn1181(m, l0, q, G, G)
	a = m.M
	b = m.StepsLeft
	if n == G {
		h = G
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bu = dl - 16
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if uint32(q) < uint32(bv) {
		goto aj
	}
	by = bu
ak:
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = q
	bz = 0
	if g&1 != 0 {
		j = bz
		goto c
	}
	if g&2 != 0 {
		j = 1
		goto c
	}
	if g&4 != 0 {
		j = 2
		goto c
	}
	if g&8 != 0 {
		goto al
	}
	if g&16 != 0 {
		goto am
	}
	if g&32 != 0 {
		goto an
	}
	if g&64 != 0 {
		goto ao
	}
	if g == 0 {
		goto n
	}
	j = 7
	goto c
J:
	aN = 0
	aO = aN
	aP = aN
	goto K
L:
	if aQ != 7 {
		goto m
	}
	goto l
d:
	if k == 7 {
		goto ap
	}
	a8 = 4
aq:
	ae = l
	af = a8
	goto o
M:
	X = 0
	goto N
O:
	Y = X | 2
	goto P
Q:
	Z = Y | 4
	goto R
S:
	aa = Z | 8
	goto T
U:
	ab = aa | 16
	goto V
W:
	ac = ab | 32
	goto X
Y:
	ae = ac | 64
	af = ad
	goto o
ap:
	a8 = 2
	goto aq
i:
	if o == 0 {
		goto H
	}
	g = 0
	bY = -541165879296
	goto ag
ar:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto i
Z:
	switch ag - 2 {
	case 0:
		goto ar
	default:
	case 2:
		goto as
	case 4:
		goto at
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if l0 != 0 {
		goto au
	}
av:
	goto i
as:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto i
au:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cx + a9
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cy - a9
	goto av
h:
	u = base.I32_wrap_i64(int64(base.Ui64(int64(1694364648734983)) >> (uint(base.I64_extend_i32_u(ba<<3)&65528) % 64)))
	if aK&1 != 0 {
		f = u
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	Fn7645(m, c+208, cZ, 8537536)
	a = m.M
	b = m.StepsLeft
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+220)))
	if c0 == 0 {
		f = u
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if c1 != 7 {
		f = u
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+212))
	c3 = *(*int32)(unsafe.Add(a, uint32(c+215)))
	if c2^946828137|(c3^825243192) != 0 {
		f = u
		goto b
	}
	f = 1
	goto b
aa:
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	f = cG
	goto b
ab:
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	f = cJ
	goto b
ac:
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	f = cM
	goto b
ad:
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	f = cP
	goto b
ae:
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	f = cS
	goto b
af:
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	f = cV
	goto b
ah:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v == c+64 {
		goto aw
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto ax
	}
	if uint32(w) <= 67108863 {
		goto ay
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&1 != 0 {
		goto az
	}
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+74)) = uint8(da)
	p = 0
f:
	if p == 0 {
		h = be
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bs = dj
	goto ai
j:
	aj = x << 4
	m.StepsLeft = b - 1
	y = Fn1061(m, aj)
	a = m.M
	b = m.StepsLeft
	if c+64 == v {
		goto aA
	}
	if y == 0 {
		goto aB
	}
	an = v
	ao = y
aC:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dh == 0 {
		goto aD
	}
	E = ao
	F = an
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(E))) = d5
	bo = 16
	bp = F + bo
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	di = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bp) < uint32(bq+di<<4) {
		E = E + bo
		F = bp
		goto aE
	}
	br = bq
aF:
	m.StepsLeft = b - 1
	Fn1062(m, br)
	a = m.M
	b = m.StepsLeft
	ap = ao
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap
	aq = 1
q:
	p = aq
	goto f
aw:
	x = 16
	goto j
ax:
	x = 1
	goto j
ay:
	ah = 1
	bg = w << 5
	x = w<<(uint(ah)%32) | base.B2i32(15 < uint32(ah<<(uint(0-base.I32_clz(bg-ah))%32)-bg))
	goto j
az:
	m.StepsLeft = b - 1
	Fn6732(m, ai&-2)
	a = m.M
	b = m.StepsLeft
	p = 0
	goto f
aA:
	if y == 0 {
		goto aG
	}
	al = v
	A = y
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj == 0 {
		ap = A
		goto p
	}
	B = A
	C = al
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(B))) = d3
	bk = 16
	bl = C + bk
	if uint32(bl) < uint32(al+bj<<4) {
		B = B + bk
		C = bl
		goto aI
	}
	ap = A
	goto p
aG:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak&1 == 0 {
		goto aJ
	}
	z = 0
	bh = ak & -2
	dc = *(*int32)(unsafe.Add(a, uint32(bh)+112))
	m.StepsLeft = b - 1
	bi = Fn5610(m, dc, z, aj, z, bh)
	a = m.M
	b = m.StepsLeft
	if bi == z {
		aq = z
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = dd
	A = bi
	goto aH
aJ:
	db = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+73)) = uint8(db)
	p = 0
	goto f
aB:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am&1 == 0 {
		goto aK
	}
	D = 0
	bm = am & -2
	df = *(*int32)(unsafe.Add(a, uint32(bm)+112))
	m.StepsLeft = b - 1
	bn = Fn5610(m, df, D, aj, D, bm)
	a = m.M
	b = m.StepsLeft
	if bn == D {
		aq = D
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = dg
	ao = bn
	goto aC
aK:
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(am)+73)) = uint8(de)
	p = 0
	goto f
aD:
	br = an
	goto aF
aj:
	dm = m.G1
	as = q << 3
	bw = bv - q
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int64)(unsafe.Add(a, uint32(dn+as)))
	if uint64(bZ) < 18446743571198377984 {
		goto e
	}
	r = base.I32_wrap_i64(bZ)
	H = r & -1048576
	do = *(*int32)(unsafe.Add(a, uint32(H)))
	if do != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(H)+32))
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)+8))))
	if dp == 0 {
		goto e
	}
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(dq)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto e
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	if dr == 1 {
		goto aM
	}
aN:
	dv = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, dv, r, dx)
	a = m.M
	b = m.StepsLeft
e:
	bx = bw - 1
	if bx != 0 {
		as = as + 8
		bw = bx
		goto aL
	}
	dy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = dy - 16
	goto ak
aM:
	ds = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+68))
	du = *(*int32)(unsafe.Add(a, uint32(dm+172)))
	if dt != du {
		goto e
	}
	goto aN
al:
	j = 3
	goto c
am:
	j = 4
	goto c
an:
	j = 5
	goto c
ao:
	j = 6
	goto c
B:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K == c+64 {
		goto aO
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == 0 {
		goto aP
	}
	if uint32(L) <= 67108863 {
		goto aQ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax&1 != 0 {
		goto aR
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+74)) = uint8(dG)
	s = 0
g:
	if s == 0 {
		goto aS
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bP = dP
	goto C
k:
	ay = N << 4
	m.StepsLeft = b - 1
	O = Fn1061(m, ay)
	a = m.M
	b = m.StepsLeft
	if c+64 == K {
		goto aT
	}
	if O == 0 {
		goto aU
	}
	aC = K
	aD = O
aV:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dN == 0 {
		goto aW
	}
	U = aD
	V = aC
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(U))) = d9
	bL = 16
	bM = V + bL
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bM) < uint32(bN+dO<<4) {
		U = U + bL
		V = bM
		goto aX
	}
	bO = bN
aY:
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
	aE = aD
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
	aF = 1
s:
	s = aF
	goto g
aO:
	N = 16
	goto k
aP:
	N = 1
	goto k
aQ:
	aw = 1
	bD = L << 5
	N = L<<(uint(aw)%32) | base.B2i32(15 < uint32(aw<<(uint(0-base.I32_clz(bD-aw))%32)-bD))
	goto k
aR:
	m.StepsLeft = b - 1
	Fn6732(m, ax&-2)
	a = m.M
	b = m.StepsLeft
	s = 0
	goto g
aT:
	if O == 0 {
		goto aZ
	}
	aA = K
	Q = O
a0:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bG == 0 {
		aE = Q
		goto r
	}
	R = Q
	S = aA
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(R))) = d7
	bH = 16
	bI = S + bH
	if uint32(bI) < uint32(aA+bG<<4) {
		R = R + bH
		S = bI
		goto a1
	}
	aE = Q
	goto r
aZ:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&1 == 0 {
		goto a2
	}
	P = 0
	bE = az & -2
	dI = *(*int32)(unsafe.Add(a, uint32(bE)+112))
	m.StepsLeft = b - 1
	bF = Fn5610(m, dI, P, ay, P, bE)
	a = m.M
	b = m.StepsLeft
	if bF == P {
		aF = P
		goto s
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = dJ
	Q = bF
	goto a0
a2:
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+73)) = uint8(dH)
	s = 0
	goto g
aU:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB&1 == 0 {
		goto a3
	}
	T = 0
	bJ = aB & -2
	dL = *(*int32)(unsafe.Add(a, uint32(bJ)+112))
	m.StepsLeft = b - 1
	bK = Fn5610(m, dL, T, ay, T, bJ)
	a = m.M
	b = m.StepsLeft
	if bK == T {
		aF = T
		goto s
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = dM
	aD = bK
	goto aV
a3:
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+73)) = uint8(dK)
	s = 0
	goto g
aW:
	bO = aC
	goto aY
aS:
	h = 0
	goto a
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bQ = dQ + aG<<4
	*(*int32)(unsafe.Add(a, uint32(bQ-8))) = dE
	*(*int64)(unsafe.Add(a, uint32(bQ-16))) = base.I64_extend_i32_u(n) | -498216206336
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = aH
	dR = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+256)) = uint8(dR)
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 0
	m.StepsLeft = b - 1
	bR = Fn5438(m, l0, d, c+248)
	a = m.M
	b = m.StepsLeft
	if bR == aH {
		h = aH
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(dS-16))) = base.I64_extend_i32_u(bR) | -498216206336
	h = 1
	goto a
z:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dV + bT
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dW - bT
	goto A
x:
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto y
}
func Fn8282(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, c, R, S, i, q, n, aP, aQ, aR, T, U, aS, aT, V, r int32
	var x, W, aU, X, aV, y, k, o, d, z, A, aW, Y, Z, s, t int32
	var aa, ab, ac, ad, ae, af, B, ag, ah, p, C, u, aX, ai, aY, aj int32
	var aZ, a0, D, E, ak, F, G, al, a1, am, an, ao, a2, ap, aq, ar int32
	var a3, a4, a5, a6, as, a7, H, a8, v, at, I, a9, ba, e, au, av int32
	var aw, bb, g, bc, bd, be, bf, ax, ay, bg, az, aA, J, h, bh, bi int32
	var K, bj, bk, bl, aB, aC, bm, L, bn, bo, bp, aD, w, bq, aE, N int32
	var aF, O, aG, P, aH, br, aI, aJ, aK, aL, f, bs, j, bt, bu, bv int32
	var bw, bx, by, bz, aM, bA, bB, bC, bD, bE, Q, bF, bG, l int32
	var aN, bH int64
	_, _, _, _, _, _ = bc, bd, be, bq, bA, bF
	aO = m.G0
	c = aO - 80
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int64)(unsafe.Add(a, uint32(R+40)))
	if aN&-4294967296 != -523986010112 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(R+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 137438953472
	q = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 | 1
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if n == 0 {
		goto k
	}
	if 33 <= uint32(n) {
		goto l
	}
	T = q
	U = 0
m:
	if n != 0 {
		goto n
	}
o:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	V = aS + n
	r = aT
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x&1024 != 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if x&64 != 0 {
		goto r
	}
	y = aV
s:
	if y != 0 {
		goto t
	}
	k = 2
u:
	if r != 0 {
		goto v
	}
	o = 1
w:
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(d) <= 15 {
		goto x
	}
	if uint32(d) <= uint32(d) {
		goto y
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return l
i:
	S = base.I32_wrap_i64(aN)
	if S != 0 {
		l = S
		goto a
	}
	goto j
b:
	au = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q != au {
		goto z
	}
A:
	if e == 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(av+40))) = base.I64_extend_i32_u(e)
	aw = av & -1048576
	bb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bb != 0 {
		l = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	bc = 48
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	be = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(g)+48)), base.Ui32(int32(6840))))
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if uint32(bf) < uint32(ax) {
		l = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(ay)+968))
	if bg != 0 {
		l = e
		goto a
	}
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)+48))))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if aA == -1 {
		goto C
	}
	J = aA
D:
	if uint32(az) < uint32(J) {
		l = e
		goto a
	}
	h = ay + 832
	bh = 5
	bi = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bi+172)))
	bj = *(*int32)(unsafe.Add(a, uint32(K)+112))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+968))
	if bk != 0 {
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aB = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+2349)) = uint16(aB)
	aC = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+2348)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(h)+2351)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(h)+2340)) = base.I64_extend_i32_u(az) | base.I64_extend_i32_u(J)<<32
	if bl == aC {
		goto E
	}
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2316)) = uint8(bC)
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if bD != 99 {
		goto d
	}
F:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+3196)), uint32(bh))
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(bE)+68))
	bF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(Q)+1260)), base.Ui32(int32(2))))
	bG = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(Q)+1276)), uint32(bG))
	m.StepsLeft = b - 1
	Fn7353(m, Q)
	a = m.M
	b = m.StepsLeft
d:
	l = e
	goto a
k:
	V = 0
	r = q
	goto p
l:
	m.StepsLeft = b - 1
	aP = Fn11124(m, c+32, n, 64)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
		aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
		T = aR
		U = aQ
		goto m
	}
	e = 0
	goto b
n:
	base.MemoryFill(m, T+U, int32(0), n)
	goto o
c:
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(ao)
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(ao)
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aq != 0 {
		goto G
	}
	ar = ap
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	bH = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = bH
	m.StepsLeft = b - 1
	Fn2449(m, c+24, c)
	a = m.M
	b = m.StepsLeft
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	switch a4 {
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
	*(*int32)(unsafe.Add(a, _consts[0])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if W == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if x&64 != 0 {
		goto M
	}
	X = aU
N:
	base.MemoryCopy(m, r, X, W)
	goto c
M:
	X = i + 8
	goto N
r:
	y = i + 8
	goto s
t:
	k = y
	goto u
v:
	o = r
	goto w
x:
	if d == 0 {
		goto c
	}
	z = k
	A = o
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aW)
	Y = z + 2
	if uint32(Y) < uint32(k+d<<1) {
		z = Y
		A = A + 1
		goto O
	}
	goto c
y:
	Z = int32(uint32(d) >> 5)
	if Z != 0 {
		goto P
	}
Q:
	if d&16 != 0 {
		goto R
	}
S:
	af = d & 15
	if af == 0 {
		goto f
	}
	B = d & 1073741808
	ag = d & 3
	ah = 0
	if 4 <= uint32(af) {
		goto T
	}
	E = ah
U:
	ak = 1
	F = k + (d<<(uint(ak)%32)&2147483616 + E<<(uint(ak)%32))
	G = o + (E + B)
	al = ag
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a1)
	am = 1
	an = al - am
	if an != 0 {
		F = F + 2
		G = G + am
		al = an
		goto V
	}
f:
	goto c
P:
	s = k
	t = o
	aa = Z
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, s, t)
	a = m.M
	b = m.StepsLeft
	ab = 32
	m.StepsLeft = b - 1
	Fn321(m, s+ab, t+16)
	a = m.M
	b = m.StepsLeft
	ac = aa - 1
	if ac != 0 {
		s = s - -64
		t = t + ab
		aa = ac
		goto W
	}
	goto Q
R:
	ad = 4
	ae = int32(uint32(d)>>(uint(ad)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, k+ae<<5, o+ae<<(uint(ad)%32))
	a = m.M
	b = m.StepsLeft
	goto S
T:
	p = k + B<<1
	C = ah
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = C + (o + B)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aX)
	ai = 2
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p+ai))))
	*(*uint8)(unsafe.Add(a, uint32(u+1))) = uint8(aY)
	aj = 4
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+aj))))
	*(*uint8)(unsafe.Add(a, uint32(u+ai))) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	*(*uint8)(unsafe.Add(a, uint32(u+3))) = uint8(a0)
	D = C + aj
	if d&12 != D {
		p = p + 8
		C = D
		goto X
	}
	if ag == 0 {
		goto f
	}
	E = D
	goto U
G:
	ar = aq
	goto H
e:
	H = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if a8 != 0 {
		e = H
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	if v == at {
		e = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	if I != 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	e = H
	goto b
J:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
L:
	if l0 != 0 {
		goto aa
	}
ab:
	goto e
K:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto e
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e = a5
	goto b
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a6 + as
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a7 - as
	goto ab
Y:
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	goto Z
z:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto A
B:
	l = 0
	goto a
C:
	J = ax
	goto D
E:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(bm)+68))
	if L != K {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)+112))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+968))
	if bo&-2 == 2 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)+112))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+3668)) = uint8(aD)
	w = *(*int32)(unsafe.Add(a, uint32(L)+112))
	bq = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(w)+4020)), base.Ui32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+944))
	if aE == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)+940))
	aF = aE << 2
	O = aF - 4
	aG = 28
	if O&aG != aG {
		goto ac
	}
	aL = N
ad:
	if uint32(O) < 28 {
		goto h
	}
	f = aL
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+2316)) = uint8(j)
	bt = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(bt)+2316)) = uint8(j)
	bu = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(bu)+2316)) = uint8(j)
	bv = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(bv)+2316)) = uint8(j)
	bw = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(bw)+2316)) = uint8(j)
	bx = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(bx)+2316)) = uint8(j)
	by = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(by)+2316)) = uint8(j)
	bz = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(bz)+2316)) = uint8(j)
	aM = f + 32
	if aM != N+aF {
		f = aM
		goto ae
	}
h:
	bA = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(w)+4020)), base.Ui32(int32(1))))
	bB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+3196))))
	if bB == 99 {
		goto F
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	P = N
	aH = 0 - (int32(uint32(O)>>2)+1)&7
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(br)+2316)) = uint8(aI)
	aJ = P + 4
	aK = aH + aI
	if aK != 0 {
		P = aJ
		aH = aK
		goto af
	}
	aL = aJ
	goto ad
}
func Fn8758(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var C, dz, D, bR, bS, bT, bU, c, bi, bj, dA, bk, bV, dB, bW, w int32
	var bl, dC, x, bX, b, dD, d, Y, dE, Z, G, aD, bm, l, bY, aa int32
	var bZ, bn, p, dF, b0, dG, b1, dH, dI, b2, dJ, b3, dK, dL, aE, E int32
	var f, b4, dM, b5, bo, dN, b6, bp, dO, b7, ab, b8, H, b9, ca, dP int32
	var cb, bq, dQ, cc, br, ac, cd, dR, ce, aF, dS, q, I, J, aG, ad int32
	var dT, cf, cg, dU, dV, z, aH, ch, aI, ci, bs, o, ae, af, aJ, k int32
	var cj, dW, ck, dX, cl, dY, dZ, d0, cm, d1, d2, cn, bt, aK, g, co int32
	var d3, cp, bu, d4, cq, bv, d5, cr, ag, cs, K, ct, cu, d6, cv, bw int32
	var d7, cw, bx, ah, cx, d8, cy, aL, d9, r, L, N, aM, ai, ea, eb int32
	var aN, aO, cz, ec, aP, by, cA, cB, bz, aQ, aR, n, aS, aT, s, aU int32
	var cC, ed, cD, ee, cE, ef, eg, cF, eh, cG, ei, ej, aV, h, cH, ek int32
	var cI, bA, el, cJ, bB, em, cK, aj, cL, O, cM, cN, en, cO, bC, eo int32
	var cP, bD, ak, cQ, ep, cR, aW, eq, t, P, Q, aX, al, er, cS, es int32
	var et, A, cT, aY, am, an, ao, R, aZ, ap, y, bE, cU, eu, ev, ew int32
	var ex, a0, i, cV, ey, cW, bF, ez, cX, bG, eA, cY, aq, cZ, S, c0 int32
	var c1, eB, c2, bH, eC, c3, bI, ar, c4, eD, c5, a1, eE, u, T, U int32
	var a2, c6, c7, eF, bJ, a3, a4, as, a5, at, au, av, aw, a6, a7, B int32
	var eG, eH, eI, eJ, a8, F, j, c8, eK, c9, bK, eL, da, bL, eM, db int32
	var ax, dc, V, dd, de, eN, df, bM, eO, dg, bN, ay, dh, eP, di, a9 int32
	var eQ, v, W, X, ba, dj, dk, eR, bO, bb, bc, dl, bd, be, az, eS int32
	var dm, eT, dn, do, dp, aA, dq, bf, eU, dr, aB, eV, aC, bg, eW, bP int32
	var bQ, ds, bh, dt, du, dv, eX, eY, dw, eZ, dx, e0, dy, e1 int32
	C = 0
	dz = m.G0
	D = dz - 16
	m.G0 = D
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if bR&1 != 0 {
		goto N
	}
	bT = bR
O:
	bU = 29
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c <= bU {
		goto P
	}
	bi = c + 1
Q:
	if bi < -1 {
		w = C
		bl = bT
		goto B
	}
	bj = 0
	m.StepsLeft = e - 1
	dA = Fn8754(m, l0, bi, -1, 1, bj, bj)
	a = m.M
	e = m.StepsLeft
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if dA == bj {
		goto R
	}
	bV = bk&15 | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bV)
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bk&2 != 0 {
		goto S
	}
	bW = dB
T:
	w = bW
	bl = bV
B:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bl&2 != 0 {
		goto U
	}
	x = dC
V:
	bX = D + 12
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	dD = m.G0
	d = dD - 16
	m.G0 = d
	Y = D + 8
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 0 < dE {
		goto k
	}
	Z = 0
	if base.B2i32(x < Z)|base.B2i32(c < -1)|(base.B2i32(b == Z)&base.B2i32(c != Z)|base.B2i32(w == Z)&base.B2i32(x != Z)) != 0 {
		goto W
	}
	G = w + x<<1
	if c < 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	ci = base.I32_div_u_s(c, int32(3))
	if uint32(x) < uint32(ci) {
		goto Y
	}
	bs = ci
Z:
	if 3 <= uint32(bs) {
		goto aa
	}
	aQ = w
	aR = C
ab:
	if base.B2i32(c <= aR)|base.B2i32(uint32(G) <= uint32(aQ)) != 0 {
		am = aQ
		an = aR
		ao = C
		goto t
	}
	n = aQ
	aS = aR
ac:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aS+b))))
	aU = base.I32_extend8_s(s)
	if 0 <= aU {
		goto ad
	}
	if aU&-16 == -32 {
		goto ae
	}
	if base.B2i32(aT == c)|base.B2i32(uint32((aU+32)&255) < 226) != 0 {
		goto l
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aT+b))))
	cG = (eh ^ -128) & 255
	if 63 < uint32(cG) {
		goto l
	}
	ei = s<<6&1984 | cG
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ei)
	ej = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ej + 1
	A = n + 2
o:
	cT = 0
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c <= aY {
		am = A
		an = aY
		ao = cT
		goto t
	}
	if uint32(A) < uint32(G) {
		n = A
		aS = aY
		goto ac
	}
	am = A
	an = aY
	ao = cT
t:
	if c <= an {
		bd = am
		be = ao
		goto u
	}
	R = an
	aZ = ao
af:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	ap = R + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	y = int32(*(*uint8)(unsafe.Add(a, uint32(R+b))))
	bE = base.I32_extend8_s(y)
	if 0 <= bE {
		goto ag
	}
	if bE&-16 == -32 {
		goto ah
	}
	if base.B2i32(ap == c)|base.B2i32(uint32((bE+32)&255) < 226) != 0 {
		goto m
	}
	ex = int32(*(*int8)(unsafe.Add(a, uint32(ap+b))))
	if -65 < ex {
		goto m
	}
	bJ = R + 2
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bJ
	a3 = bJ
	a4 = aZ + 1
C:
	if a3 < c {
		R = a3
		aZ = a4
		goto af
	}
	bd = am
	be = a4
u:
	az = (bd-w)>>1 + be
	if bX != 0 {
		goto aj
	}
ak:
	if az < 0 {
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 0 < eS {
		goto k
	}
	if az < x {
		goto al
	}
	if az == x {
		goto am
	}
	dn = 15
an:
	do = dn
ao:
	*(*int32)(unsafe.Add(a, uint32(Y))) = do
k:
	dp = 16
	m.G0 = d + dp
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	dq = 0
	bf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if base.B2i32(aA&dp == dq)|base.B2i32(bf < -1) == dq {
		goto ap
	}
	dv = aA
aq:
	eX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 0 < eX {
		goto ar
	}
as:
	m.G0 = D + 16
	m.StepsLeft = e
	return l0
N:
	bS = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bS)
	bT = bS
	goto O
P:
	bi = bU
	goto Q
R:
	w = C
	bl = bk
	goto B
S:
	bW = l0 + 6
	goto T
U:
	x = 29
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	goto k
p:
	if at&255 == 0 {
		bd = as
		be = au
		goto u
	}
	av = a5
	aw = at
	a6 = au
at:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a7 = av + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a7
	if 0 <= base.I32_extend8_s(aw) {
		goto au
	}
	B = aw & 255
	if aw&240 == 224 {
		goto av
	}
	if 29 < uint32((aw+62)&255) {
		goto q
	}
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(a7+b))))
	if -65 < eJ {
		goto q
	}
	bO = av + 2
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bO
	bb = bO
	bc = a6 + 1
D:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bb+b))))
	if dl != 0 {
		av = bb
		aw = dl
		a6 = bc
		goto at
	}
	bd = as
	be = bc
	goto u
ax:
	as = w
	a5 = aD
	at = bm
	au = C
	goto p
X:
	aD = 0
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(x == aD)|base.B2i32(bm == aD) != 0 {
		goto ax
	}
	l = w
	bY = aD
	aa = bm
	bZ = b
ay:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bn = bY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bn
	p = aa & 255
	if 0 <= base.I32_extend8_s(aa) {
		goto az
	}
	if aa&240 == 224 {
		goto aA
	}
	if 29 < uint32((aa+62)&255) {
		goto r
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+bn))))
	b3 = (dJ ^ -128) & 255
	if 63 < uint32(b3) {
		goto r
	}
	dK = p<<6&1984 | b3
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dL + 1
	z = l + 2
s:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = b + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if aI == 0 {
		as = z
		a5 = aH
		at = aI
		au = C
		goto p
	}
	if uint32(z) < uint32(G) {
		l = z
		bY = aH
		aa = aI
		bZ = ch
		goto ay
	}
	as = z
	a5 = aH
	at = aI
	au = C
	goto p
az:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(p)
	z = l + 2
	goto s
r:
	aE = d + 12
	E = -1
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	if base.B2i32(E == f)|base.B2i32(244 < p) != 0 {
		q = f
		goto a
	}
	if 240 <= p {
		goto aB
	}
	if 224 <= p {
		goto aC
	}
	if p < 194 {
		q = f
		goto a
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	ce = (dR ^ -128) & 255
	if 63 < uint32(ce) {
		q = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = f + 1
	aG = p<<6 + ce - 12288
E:
	if aG < 0 {
		goto aD
	}
	ad = aG
aE:
	if uint32(ad) <= 65535 {
		goto aF
	}
	dT = int32(uint32(ad)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(dT)
	cf = l + 2
	if uint32(G) <= uint32(cf) {
		goto aG
	}
	dV = ad&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(dV)
	z = l + 4
	goto s
aA:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[78]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+bn))))
	if int32(uint32(dF)>>(uint(int32(uint32(b0)>>5))%32))&1 == 0 {
		goto r
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+2))))
	b1 = (dG ^ -128) & 255
	if 63 < uint32(b1) {
		goto r
	}
	dH = b0&63<<6 | p<<12 | b1
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dI + b2
	z = l + b2
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(aE))) = J
	aG = I
	goto E
a:
	I = -1
	J = q
	goto f
v:
	dS = *(*int32)(unsafe.Add(a, uint32((aF-f)<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	aG = dS
	goto E
aB:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b4)>>4))+uint32(_consts[80]))))
	b5 = p & 7
	if int32(uint32(dM)>>(uint(b5)%32))&1 == 0 {
		q = f
		goto a
	}
	bo = f + 1
	if E == bo {
		goto aH
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b+bo))))
	b6 = dN ^ 128
	if 63 < uint32(b6) {
		q = bo
		goto a
	}
	bp = f + 2
	if E == bp {
		q = E
		goto a
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bp+b))))
	b7 = (dO ^ -128) & 255
	if 63 < uint32(b7) {
		q = bp
		goto a
	}
	ab = f + 3
	b8 = b4<<12&258048 | b5<<18
	H = b8 | (b6<<6 | b7)
	if base.B2i32(uint32(H) < 64976)|1 != 0 {
		I = H
		J = ab
		goto f
	}
	if uint32(H) < 65008 {
		aF = ab
		goto v
	}
	b9 = 65534
	if H&b9 != b9 {
		I = H
		J = ab
		goto f
	}
	if uint32(b8) < 1114112 {
		aF = ab
		goto v
	}
	I = H
	J = ab
	goto f
aH:
	q = E
	goto a
aC:
	ca = p & 15
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[78]))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	if int32(uint32(dP)>>(uint(int32(uint32(cb)>>5))%32))&1 == 0 {
		q = f
		goto a
	}
	bq = f + 1
	if E == bq {
		q = E
		goto a
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bq+b))))
	cc = (dQ ^ -128) & 255
	if 63 < uint32(cc) {
		q = bq
		goto a
	}
	br = f + 2
	ac = cb<<6&4032 | ca<<12 | cc
	if base.B2i32(uint32(ac) < 64976)|1 != 0 {
		I = ac
		J = br
		goto f
	}
	cd = 65534
	if base.B2i32(ac&cd == cd)|base.B2i32(uint32(ac) < 65008) != 0 {
		aF = br
		goto v
	}
	I = ac
	J = br
	goto f
aD:
	ad = 65533
	goto aE
aF:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ad)
	z = l + 2
	goto s
aG:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b+cg))))
	as = cf
	a5 = cg
	at = dU
	au = 1
	goto p
Y:
	bs = x
	goto Z
aa:
	o = w
	ae = bs
F:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = af + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	k = int32(*(*uint8)(unsafe.Add(a, uint32(af+b))))
	if 0 <= base.I32_extend8_s(k) {
		goto aI
	}
	if k&240 == 224 {
		goto aJ
	}
	if base.B2i32(aJ == c)|base.B2i32(uint32((k+32)&255) < 226) != 0 {
		goto n
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+b))))
	cm = (d0 ^ -128) & 255
	if 63 < uint32(cm) {
		goto n
	}
	d1 = k<<6&1984 | cm
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(d1)
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d2 + 1
G:
	aN = ae
	aO = o + 2
H:
	cz = 1
	if cz < aN {
		o = aO
		ae = aN - cz
		goto F
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = aO
	by = ec
aK:
	cA = (G - aP) >> 1
	cB = base.I32_div_s(c-by, int32(3))
	if cA < cB {
		goto aL
	}
	bz = cB
aM:
	if 2 < bz {
		o = aP
		ae = bz
		goto F
	}
	aQ = aP
	aR = by
	goto ab
aI:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(k)
	goto G
n:
	if uint32(k) < 240 {
		goto aN
	}
	cn = ae - 1
	if cn == 0 {
		goto aO
	}
	bt = cn
aP:
	aK = d + 8
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	if base.B2i32(c == g)|base.B2i32(244 < k) != 0 {
		r = g
		goto b
	}
	if 240 <= k {
		goto aQ
	}
	if 224 <= k {
		goto aR
	}
	if k < 194 {
		r = g
		goto b
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	cy = (d8 ^ -128) & 255
	if 63 < uint32(cy) {
		r = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = g + 1
	aM = k<<6 + cy - 12288
I:
	if aM < 0 {
		goto aS
	}
	ai = aM
aT:
	if uint32(ai) <= 65535 {
		goto aU
	}
	ea = ai&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(ea)
	eb = int32(uint32(ai)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(eb)
	aN = bt
	aO = o + 4
	goto H
aJ:
	cj = af + 2
	if c <= cj {
		goto n
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(k&15)+uint32(_consts[78]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+b))))
	if int32(uint32(dW)>>(uint(int32(uint32(ck)>>5))%32))&1 == 0 {
		goto n
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b+cj))))
	cl = (dX ^ -128) & 255
	if 63 < uint32(cl) {
		goto n
	}
	dY = ck&63<<6 | k<<12 | cl
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(dY)
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dZ + 2
	goto G
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = af
	aP = o
	by = af
	goto aK
aN:
	bt = ae
	goto aP
g:
	*(*int32)(unsafe.Add(a, uint32(aK))) = N
	aM = L
	goto I
b:
	L = -1
	N = r
	goto g
w:
	d9 = *(*int32)(unsafe.Add(a, uint32((aL-g)<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = d9
	goto I
aQ:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(co)>>4))+uint32(_consts[80]))))
	cp = k & 7
	if int32(uint32(d3)>>(uint(cp)%32))&1 == 0 {
		r = g
		goto b
	}
	bu = g + 1
	if c == bu {
		goto aV
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+bu))))
	cq = d4 ^ 128
	if 63 < uint32(cq) {
		r = bu
		goto b
	}
	bv = g + 2
	if c == bv {
		r = c
		goto b
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bv+b))))
	cr = (d5 ^ -128) & 255
	if 63 < uint32(cr) {
		r = bv
		goto b
	}
	ag = g + 3
	cs = co<<12&258048 | cp<<18
	K = cs | (cq<<6 | cr)
	if base.B2i32(uint32(K) < 64976)|1 != 0 {
		L = K
		N = ag
		goto g
	}
	if uint32(K) < 65008 {
		aL = ag
		goto w
	}
	ct = 65534
	if K&ct != ct {
		L = K
		N = ag
		goto g
	}
	if uint32(cs) < 1114112 {
		aL = ag
		goto w
	}
	L = K
	N = ag
	goto g
aV:
	r = c
	goto b
aR:
	cu = k & 15
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[78]))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	if int32(uint32(d6)>>(uint(int32(uint32(cv)>>5))%32))&1 == 0 {
		r = g
		goto b
	}
	bw = g + 1
	if c == bw {
		r = c
		goto b
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+b))))
	cw = (d7 ^ -128) & 255
	if 63 < uint32(cw) {
		r = bw
		goto b
	}
	bx = g + 2
	ah = cv<<6&4032 | cu<<12 | cw
	if base.B2i32(uint32(ah) < 64976)|1 != 0 {
		L = ah
		N = bx
		goto g
	}
	cx = 65534
	if base.B2i32(ah&cx == cx)|base.B2i32(uint32(ah) < 65008) != 0 {
		aL = bx
		goto w
	}
	L = ah
	N = bx
	goto g
aS:
	ai = 65533
	goto aT
aU:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ai)
	aN = bt
	aO = o + 2
	goto H
aL:
	bz = cA
	goto aM
ad:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aU)
	A = n + 2
	goto o
l:
	aV = d + 8
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	if base.B2i32(c == h)|base.B2i32(244 < s) != 0 {
		t = h
		goto c
	}
	if 240 <= s {
		goto aW
	}
	if 224 <= s {
		goto aX
	}
	if s < 194 {
		t = h
		goto c
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b+h))))
	cR = (ep ^ -128) & 255
	if 63 < uint32(cR) {
		t = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = h + 1
	aX = s<<6 + cR - 12288
J:
	if aX < 0 {
		goto aY
	}
	al = aX
aZ:
	if uint32(al) <= 65535 {
		goto a0
	}
	er = int32(uint32(al)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(er)
	cS = n + 2
	if uint32(G) <= uint32(cS) {
		goto a1
	}
	et = al&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(et)
	A = n + 4
	goto o
ae:
	cC = aS + 2
	if c <= cC {
		goto l
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[78]))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aT+b))))
	if int32(uint32(ed)>>(uint(int32(uint32(cD)>>5))%32))&1 == 0 {
		goto l
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(cC+b))))
	cE = (ee ^ -128) & 255
	if 63 < uint32(cE) {
		goto l
	}
	ef = cD&63<<6 | s<<12 | cE
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cF = 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eg + cF
	A = n + cF
	goto o
h:
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q
	aX = P
	goto J
c:
	P = -1
	Q = t
	goto h
x:
	eq = *(*int32)(unsafe.Add(a, uint32((aW-h)<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	aX = eq
	goto J
aW:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b+h))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cH)>>4))+uint32(_consts[80]))))
	cI = s & 7
	if int32(uint32(ek)>>(uint(cI)%32))&1 == 0 {
		t = h
		goto c
	}
	bA = h + 1
	if c == bA {
		goto a2
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b+bA))))
	cJ = el ^ 128
	if 63 < uint32(cJ) {
		t = bA
		goto c
	}
	bB = h + 2
	if c == bB {
		t = c
		goto c
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bB+b))))
	cK = (em ^ -128) & 255
	if 63 < uint32(cK) {
		t = bB
		goto c
	}
	aj = h + 3
	cL = cH<<12&258048 | cI<<18
	O = cL | (cJ<<6 | cK)
	if base.B2i32(uint32(O) < 64976)|1 != 0 {
		P = O
		Q = aj
		goto h
	}
	if uint32(O) < 65008 {
		aW = aj
		goto x
	}
	cM = 65534
	if O&cM != cM {
		P = O
		Q = aj
		goto h
	}
	if uint32(cL) < 1114112 {
		aW = aj
		goto x
	}
	P = O
	Q = aj
	goto h
a2:
	t = c
	goto c
aX:
	cN = s & 15
	en = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[78]))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b+h))))
	if int32(uint32(en)>>(uint(int32(uint32(cO)>>5))%32))&1 == 0 {
		t = h
		goto c
	}
	bC = h + 1
	if c == bC {
		t = c
		goto c
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bC+b))))
	cP = (eo ^ -128) & 255
	if 63 < uint32(cP) {
		t = bC
		goto c
	}
	bD = h + 2
	ak = cO<<6&4032 | cN<<12 | cP
	if base.B2i32(uint32(ak) < 64976)|1 != 0 {
		P = ak
		Q = bD
		goto h
	}
	cQ = 65534
	if base.B2i32(ak&cQ == cQ)|base.B2i32(uint32(ak) < 65008) != 0 {
		aW = bD
		goto x
	}
	P = ak
	Q = bD
	goto h
aY:
	al = 65533
	goto aZ
a0:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(al)
	A = n + 2
	goto o
a1:
	es = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = cS
	an = es
	ao = 1
	goto t
ag:
	a3 = ap
	a4 = aZ + 1
	goto C
m:
	a0 = d + 8
	i = *(*int32)(unsafe.Add(a, uint32(a0)))
	if base.B2i32(c == i)|base.B2i32(244 < y) != 0 {
		u = i
		goto d
	}
	if 240 <= y {
		goto a3
	}
	if 224 <= y {
		goto a4
	}
	if y < 194 {
		u = i
		goto d
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	c5 = (eD ^ -128) & 255
	if 63 < uint32(c5) {
		u = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = i + 1
	a2 = y<<6 + c5 - 12288
K:
	if a2 < 0 {
		goto a5
	}
	c6 = a2
a6:
	if uint32(c6) < 65536 {
		goto a7
	}
	c7 = 2
a8:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = eF
	a4 = c7 + aZ
	goto C
ah:
	cU = R + 2
	if c <= cU {
		goto m
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(y&15)+uint32(_consts[78]))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ap+b))))
	if int32(uint32(eu)>>(uint(int32(uint32(ev)>>5))%32))&1 == 0 {
		goto m
	}
	ew = int32(*(*int8)(unsafe.Add(a, uint32(b+cU))))
	if -65 < ew {
		goto m
	}
	bJ = R + 3
	goto ai
i:
	*(*int32)(unsafe.Add(a, uint32(a0))) = U
	a2 = T
	goto K
d:
	T = -1
	U = u
	goto i
y:
	eE = *(*int32)(unsafe.Add(a, uint32((a1-i)<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	a2 = eE
	goto K
a3:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cV)>>4))+uint32(_consts[80]))))
	cW = y & 7
	if int32(uint32(ey)>>(uint(cW)%32))&1 == 0 {
		u = i
		goto d
	}
	bF = i + 1
	if c == bF {
		goto a9
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b+bF))))
	cX = ez ^ 128
	if 63 < uint32(cX) {
		u = bF
		goto d
	}
	bG = i + 2
	if c == bG {
		u = c
		goto d
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bG+b))))
	cY = (eA ^ -128) & 255
	if 63 < uint32(cY) {
		u = bG
		goto d
	}
	aq = i + 3
	cZ = cV<<12&258048 | cW<<18
	S = cZ | (cX<<6 | cY)
	if base.B2i32(uint32(S) < 64976)|1 != 0 {
		T = S
		U = aq
		goto i
	}
	if uint32(S) < 65008 {
		a1 = aq
		goto y
	}
	c0 = 65534
	if S&c0 != c0 {
		T = S
		U = aq
		goto i
	}
	if uint32(cZ) < 1114112 {
		a1 = aq
		goto y
	}
	T = S
	U = aq
	goto i
a9:
	u = c
	goto d
a4:
	c1 = y & 15
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[78]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
	if int32(uint32(eB)>>(uint(int32(uint32(c2)>>5))%32))&1 == 0 {
		u = i
		goto d
	}
	bH = i + 1
	if c == bH {
		u = c
		goto d
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bH+b))))
	c3 = (eC ^ -128) & 255
	if 63 < uint32(c3) {
		u = bH
		goto d
	}
	bI = i + 2
	ar = c2<<6&4032 | c1<<12 | c3
	if base.B2i32(uint32(ar) < 64976)|1 != 0 {
		T = ar
		U = bI
		goto i
	}
	c4 = 65534
	if base.B2i32(ar&c4 == c4)|base.B2i32(uint32(ar) < 65008) != 0 {
		a1 = bI
		goto y
	}
	T = ar
	U = bI
	goto i
a5:
	c6 = 65533
	goto a6
a7:
	c7 = 1
	goto a8
au:
	bb = a7
	bc = a6 + 1
	goto D
q:
	a8 = d + 12
	F = -1
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	if base.B2i32(F == j)|base.B2i32(244 < B) != 0 {
		v = j
		goto e
	}
	if 240 <= B {
		goto ba
	}
	if 224 <= B {
		goto bb
	}
	if B < 194 {
		v = j
		goto e
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	di = (eP ^ -128) & 255
	if 63 < uint32(di) {
		v = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = j + 1
	ba = B<<6 + di - 12288
L:
	if ba < 0 {
		goto bc
	}
	dj = ba
bd:
	if uint32(dj) < 65536 {
		goto be
	}
	dk = 2
bf:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = eR
	bc = dk + a6
	goto D
av:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(B&15)+uint32(_consts[78]))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(a7+b))))
	if int32(uint32(eG)>>(uint(int32(uint32(eH)>>5))%32))&1 == 0 {
		goto q
	}
	eI = int32(*(*int8)(unsafe.Add(a, uint32(av+(b+2)))))
	if -65 < eI {
		goto q
	}
	bO = av + 3
	goto aw
j:
	*(*int32)(unsafe.Add(a, uint32(a8))) = X
	ba = W
	goto L
e:
	W = -1
	X = v
	goto j
z:
	eQ = *(*int32)(unsafe.Add(a, uint32((a9-j)<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	ba = eQ
	goto L
ba:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c8)>>4))+uint32(_consts[80]))))
	c9 = B & 7
	if int32(uint32(eK)>>(uint(c9)%32))&1 == 0 {
		v = j
		goto e
	}
	bK = j + 1
	if F == bK {
		goto bg
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b+bK))))
	da = eL ^ 128
	if 63 < uint32(da) {
		v = bK
		goto e
	}
	bL = j + 2
	if F == bL {
		v = F
		goto e
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+b))))
	db = (eM ^ -128) & 255
	if 63 < uint32(db) {
		v = bL
		goto e
	}
	ax = j + 3
	dc = c8<<12&258048 | c9<<18
	V = dc | (da<<6 | db)
	if base.B2i32(uint32(V) < 64976)|1 != 0 {
		W = V
		X = ax
		goto j
	}
	if uint32(V) < 65008 {
		a9 = ax
		goto z
	}
	dd = 65534
	if V&dd != dd {
		W = V
		X = ax
		goto j
	}
	if uint32(dc) < 1114112 {
		a9 = ax
		goto z
	}
	W = V
	X = ax
	goto j
bg:
	v = F
	goto e
bb:
	de = B & 15
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[78]))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	if int32(uint32(eN)>>(uint(int32(uint32(df)>>5))%32))&1 == 0 {
		v = j
		goto e
	}
	bM = j + 1
	if F == bM {
		v = F
		goto e
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bM+b))))
	dg = (eO ^ -128) & 255
	if 63 < uint32(dg) {
		v = bM
		goto e
	}
	bN = j + 2
	ay = df<<6&4032 | de<<12 | dg
	if base.B2i32(uint32(ay) < 64976)|1 != 0 {
		W = ay
		X = bN
		goto j
	}
	dh = 65534
	if base.B2i32(ay&dh == dh)|base.B2i32(uint32(ay) < 65008) != 0 {
		a9 = bN
		goto z
	}
	W = ay
	X = bN
	goto j
bc:
	dj = 65533
	goto bd
be:
	dk = 1
	goto bf
aj:
	*(*int32)(unsafe.Add(a, uint32(bX))) = az
	goto ak
al:
	dm = 0
	*(*uint16)(unsafe.Add(a, uint32(w+az<<1))) = uint16(dm)
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eT == -124 {
		do = dm
		goto ao
	}
	goto k
am:
	dn = -124
	goto an
ap:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dr = aA & 2
	if dr != 0 {
		goto bh
	}
	aB = eU
bi:
	if bf == -1 {
		goto bj
	}
	if bf < aB {
		goto bk
	}
	ds = aB
bl:
	bh = ds
bm:
	if bh <= 1023 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bh
	dt = aA | -32
bo:
	du = dt & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(du)
	dv = du
	goto aq
bh:
	aB = 29
	goto bi
bj:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dr != 0 {
		goto bp
	}
	aC = eV
bq:
	if aB <= 0 {
		bQ = aC
		goto M
	}
	bg = aC
br:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if eW == 0 {
		bQ = bg
		goto M
	}
	bP = bg + 2
	if uint32(bP) < uint32(aC+aB<<1) {
		bg = bP
		goto br
	}
	bQ = bP
M:
	bh = (bQ - aC) >> 1
	goto bm
bp:
	aC = l0 + 6
	goto bq
bk:
	ds = bf
	goto bl
bn:
	dt = aA&31 | bh<<5
	goto bo
ar:
	if dv&4 == 0 {
		goto A
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dw = eY - 4
	eZ = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = eZ - 1
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	if dx != 0 {
		goto A
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dy = e0 - 4
	if dy == 25542640 {
		goto A
	}
	m.StepsLeft = e - 1
	Fn1062(m, dy)
	a = m.M
	e = m.StepsLeft
A:
	e1 = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(e1)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto as
}
func Fn10454(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c9, c, da, db, W, dc, dd, X, de, df, Y, dg, dh, Z, di, dj int32
	var C, aP, dk, d, dl, aQ, aR, aS, K, dm, x, dn, do, s, dp, dq int32
	var dr, t, ds, dt, du, u, dv, dw, dx, E, dy, aa, S, j, dz, aT int32
	var aU, dA, aV, D, dB, f, aW, ab, aX, ac, aY, dC, ad, y, L, dD int32
	var dE, aZ, ae, a0, af, dF, dG, a1, a2, a3, dH, a4, dI, ag, ah, a5 int32
	var a6, F, dJ, a7, a8, a9, dK, ba, dL, bb, bc, dM, dN, dO, bd, dP int32
	var be, dQ, bf, dR, dS, dT, dU, dV, dW, dX, bg, dY, bh, bi, dZ, d0 int32
	var d1, bj, d2, bk, d3, bl, d4, d5, bm, d6, bn, d7, bo, ai, aj, d8 int32
	var d9, ak, ea, eb, al, ec, ed, am, ee, ef, eg, eh, ei, ej, bp, ek int32
	var el, em, bq, br, bs, N, en, v, eo, ep, eq, p, er, es, et, eu int32
	var q, ev, ew, ex, ey, r, ez, eA, eB, eC, O, k, l, eD, bt, eE int32
	var eF, bu, an, T, eG, eH, eI, eJ, g, bv, ao, bw, ap, bx, eK, aq int32
	var z, P, eL, eM, by, ar, bz, as, eN, eO, bA, bB, bC, eP, bD, eQ int32
	var at, au, bE, bF, G, eR, bG, bH, bI, eS, bJ, eT, bK, bL, eU, eV int32
	var eW, bM, eX, bN, eY, bO, eZ, e0, e1, e2, bP, e3, bQ, av, e4, e5 int32
	var e6, bR, e7, bS, e8, bT, e9, fa, bU, fb, bV, fc, bW, aw, fd, fe int32
	var ff, fg, fh, fi, fj, fk, e, n, fl, bX, fm, fn, bY, ax, U, fo int32
	var fp, fq, fr, h, bZ, ay, b0, az, b1, fs, aA, A, Q, ft, fu, b2 int32
	var aB, b3, aC, fv, fw, b4, b5, b6, fx, b7, fy, aD, aE, b8, b9, H int32
	var fz, ca, cb, cc, fA, cd, fB, ce, cf, fC, fD, fE, cg, fF, ch, fG int32
	var ci, fH, fI, fJ, fK, fL, fM, cj, ck, cl, fN, fO, fP, cm, fQ, cn int32
	var fR, co, fS, fT, cp, fU, cq, fV, cr, cs, ct, o, fW, cu, fX, fY int32
	var cv, aF, V, fZ, f0, f1, f2, i, cw, aG, cx, aH, cy, f3, aI, B int32
	var R, f4, f5, cz, aJ, cA, aK, f6, f7, cB, cC, cD, f8, cE, f9, aL int32
	var aM, cF, cG, I, ga, cH, cI, cJ, gb, cK, gc, cL, cM, gd, ge, gf int32
	var cN, gg, cO, gh, cP, gi, gj, gk, gl, cQ, cR, aN, gm, gn, gp, cS int32
	var gq, cT, gr, cU, gs, gt, cV, gu, cW, gv, cX, cY, cZ, J, aO, c0 int32
	var c1, c2, gw, gx, gy, gz, gA, gB, w, gC, gD, gE, gF, c3, gG, gH int32
	var gI, gJ, c4, gK, c5, gL, c6 int32
	var c7, c8 int64
	var gM, gN, gO float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dA, dM, dZ, em, eI, eU, e4, fk, fq, fC, fN, f1, gd, gm, gG
	c9 = m.G0
	c = c9 - 208
	m.G0 = c
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < da {
		goto b
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if db != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if W != 0 {
		goto F
	}
G:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if X != 0 {
		goto H
	}
I:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if Y != 0 {
		goto J
	}
K:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if Z != 0 {
		goto L
	}
M:
	C = l0 + 120
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = c7
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = c7
	dk = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(dk)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25837860
	m.StepsLeft = b - 1
	d = Fn8750(m, c+144, l0+4, aP)
	a = m.M
	b = m.StepsLeft
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if dl != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	w = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto O
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l0)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+32))
	m.StepsLeft = b - 1
	gE = m.T0[gD].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	gF = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(gF)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(w))) = 25908572
	c3 = 0
	m.StepsLeft = b - 1
	gG = Fn8750(m, w+4, d, c3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = c3
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = gE
	*(*int32)(unsafe.Add(a, uint32(w))) = 25908624
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = w
P:
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(gH)
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if gI&4 == 0 {
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c4 = gJ - 4
	gK = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = gK - 1
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	if c5 != 0 {
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c6 = gL - 4
	if c6 == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 208
	m.StepsLeft = b
	return
F:
	dc = *(*int32)(unsafe.Add(a, uint32(W)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	m.StepsLeft = b - 1
	m.T0[dd].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	goto G
H:
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	m.StepsLeft = b - 1
	m.T0[df].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	m.StepsLeft = b - 1
	m.T0[dh].(func(*base.Module, int32))(m, Y)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+4))
	m.StepsLeft = b - 1
	m.T0[dj].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn10440(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn10440(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn10440(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 27
	goto a
N:
	aQ = 2
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aR == aQ {
		goto R
	}
	aS = 0
S:
	if aR == 1 {
		goto T
	}
	K = aS
U:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch dm - 1 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	default:
		goto Q
	}
R:
	aS = aQ
	goto S
T:
	K = 1
	goto U
e:
	dy = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dy
	aa = l0 + 128
	S = l0 + 132
	m.StepsLeft = b - 1
	j = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto Z
	}
	dz = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dz)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	aT = 0
	aU = 5
	m.StepsLeft = b - 1
	dA = Fn8749(m, c, 25903100, aT, aU)
	a = m.M
	b = m.StepsLeft
	aV = -64
	D = c - aV
	dB = m.G0
	f = dB + aV
	m.G0 = f
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	aX = ab >> (uint(aU) % 32)
	if ab < aT {
		goto aa
	}
	ac = aX
ab:
	aY = 0
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if ad < aY {
		goto ac
	}
	y = ad >> 5
ad:
	L = ac + y
	if base.B2i32(ac < aY) != base.B2i32(L < y) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	if L == 2147483647 {
		goto k
	}
	if L <= 28 {
		goto af
	}
	if 2147483636 < uint32(L) {
		goto k
	}
	aZ = (L<<1 + 23) & -16
	m.StepsLeft = b - 1
	ae = Fn1061(m, aZ)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto k
	}
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0
	af = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ae + af
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32(aZ-af) >> (uint(a0) % 32))
A:
	if y == 0 {
		goto ag
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad&2 != 0 {
		goto ah
	}
	a1 = dG
ai:
	a2 = 0
	if a2 < y {
		goto aj
	}
	a3 = a2
ak:
	m.StepsLeft = b - 1
	dH = Fn8749(m, f, a1, y>>31&y, a3)
	a = m.M
	b = m.StepsLeft
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = dH
	ah = a4
	a5 = dI
	a6 = a4 >> 5
al:
	if ah < 0 {
		goto am
	}
	F = a6
an:
	if F != 0 {
		goto ao
	}
	ba = ag
ap:
	dL = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(dL)
	bb = 25837860
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	bc = 0
	m.StepsLeft = b - 1
	dM = Fn8750(m, D, ba, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dN&4 == bc {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = dO - 4
	dP = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = dP - 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if be != 0 {
		goto f
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = dQ - 4
	if bf == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = f - -64
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+32))
	m.StepsLeft = b - 1
	dT = m.T0[dS].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	dU = *(*int32)(unsafe.Add(a, uint32(l0)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+52))
	m.StepsLeft = b - 1
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	dX = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(dX)
	bg = 25837860
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(j))) = 25908572
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bh = 4
	bi = 0
	m.StepsLeft = b - 1
	dZ = Fn8750(m, j+bh, D, bi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = dW
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = dT
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = dY
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(j))) = 25908676
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bg
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if d0&bh == bi {
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bj = d1 - 4
	d2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = d2 - 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	if bk != 0 {
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bl = d3 - 4
	if bl == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, bl)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if d4&4 == 0 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = d5 - 4
	d6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = d6 - 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	if bn != 0 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bo = d7 - 4
	if bo == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, bo)
	a = m.M
	b = m.StepsLeft
m:
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if ai != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if aj != 0 {
		goto as
	}
at:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ak != 0 {
		goto au
	}
av:
	al = *(*int32)(unsafe.Add(a, uint32(aa)))
	if al != 0 {
		goto aw
	}
ax:
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if am != 0 {
		goto ay
	}
az:
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = c8
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(eg)
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = c8
	goto a
Y:
	m.StepsLeft = b - 1
	u = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = 25892036
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 3
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = dv
	dw = int32(*(*int8)(unsafe.Add(a, uint32(l0)+70)))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = dw
	dx = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = dx
	E = u
	goto e
X:
	m.StepsLeft = b - 1
	t = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = 25892036
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 2
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ds
	dt = int32(*(*int8)(unsafe.Add(a, uint32(l0)+70)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = dt
	du = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = du
	E = t
	goto e
W:
	m.StepsLeft = b - 1
	s = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 25892036
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = dp
	dq = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = dq
	dr = int32(*(*int8)(unsafe.Add(a, uint32(l0)+70)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dr
	E = s
	goto e
V:
	m.StepsLeft = b - 1
	x = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = 25892036
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = dn
	do = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = do
	E = x
	goto e
aq:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+32))
	m.StepsLeft = b - 1
	ej = m.T0[ei].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = 0
	ek = *(*int32)(unsafe.Add(a, uint32(ai)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+28))
	m.StepsLeft = b - 1
	em = m.T0[el].(func(*base.Module, int32, int32, int32, int32) int32)(m, ai, ej, bp, c+128)
	a = m.M
	b = m.StepsLeft
	bq = 2
	br = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if br == bq {
		goto aA
	}
	bs = bp
aB:
	if br == 1 {
		goto aC
	}
	N = bs
aD:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	switch en - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	default:
		O = E
	}
g:
	m.StepsLeft = b - 1
	k = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto aI
	}
	l = c - -64
	eD = 25903112
	bt = 0
	eE = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(eE)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	eF = int32(*(*uint16)(unsafe.Add(a, _consts[81])))
	if eF == bt {
		goto n
	}
	bu = bt
	an = 25903114
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = bu + 1
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if eG != 0 {
		bu = T
		an = an + 2
		goto aJ
	}
	if T == 0 {
		goto n
	}
	if T < 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	eI = Fn8749(m, c, eD, 0, T)
	a = m.M
	b = m.StepsLeft
n:
	eJ = m.G0
	g = eJ + -64
	m.G0 = g
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	bw = ao >> 5
	if ao < 0 {
		goto aL
	}
	ap = bw
aM:
	bx = 0
	eK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aq < bx {
		goto aN
	}
	z = aq >> 5
aO:
	P = ap + z
	if base.B2i32(ap < bx) != base.B2i32(P < z) {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	if P == 2147483647 {
		goto o
	}
	if P <= 28 {
		goto aQ
	}
	if 2147483636 < uint32(P) {
		goto o
	}
	by = (P<<1 + 23) & -16
	m.StepsLeft = b - 1
	ar = Fn1061(m, by)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto o
	}
	bz = 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bz
	as = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ar + as
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = int32(uint32(by-as) >> (uint(bz) % 32))
B:
	if z == 0 {
		goto aR
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aq&2 != 0 {
		goto aS
	}
	bA = eO
aT:
	bB = 0
	if bB < z {
		goto aU
	}
	bC = bB
aV:
	m.StepsLeft = b - 1
	eP = Fn8749(m, g, bA, z>>31&z, bC)
	a = m.M
	b = m.StepsLeft
	bD = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = eP
	au = bD
	bE = eQ
	bF = bD >> 5
aW:
	if au < 0 {
		goto aX
	}
	G = bF
aY:
	if G != 0 {
		goto aZ
	}
	bJ = at
a0:
	eT = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(eT)
	bK = 25837860
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	bL = 0
	m.StepsLeft = b - 1
	eU = Fn8750(m, l, bJ, bL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if eV&4 == bL {
		goto h
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bM = eW - 4
	eX = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = eX - 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto h
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = eY - 4
	if bO == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = g - -64
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+32))
	m.StepsLeft = b - 1
	e1 = m.T0[e0].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	e2 = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(e2)
	bP = 25837860
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(k))) = 25908572
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bQ = 4
	av = 0
	m.StepsLeft = b - 1
	e4 = Fn8750(m, k+bQ, l, av)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = e1
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = e3
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(k))) = 25908676
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if e5&bQ == av {
		goto p
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bR = e6 - 4
	e7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = e7 - 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	if bS != 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bT = e8 - 4
	if bT == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if e9&4 == 0 {
		goto q
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bU = fa - 4
	fb = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = fb - 1
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV
	if bV != 0 {
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bW = fc - 4
	if bW == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aw != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn10440(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	goto ar
aa:
	ac = aW
	goto ab
ac:
	y = dC
	goto ad
ae:
	dD = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(dD)
	*(*int32)(unsafe.Add(a, uint32(D))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	goto f
k:
	dF = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dF)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto A
af:
	dE = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dE)
	goto A
ag:
	ag = f
	ah = ab
	a5 = aW
	a6 = aX
	goto al
ah:
	a1 = d + 6
	goto ai
aj:
	a3 = y
	goto ak
am:
	F = a5
	goto an
ao:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ah&2 != 0 {
		goto a3
	}
	a7 = dJ
a4:
	a8 = 0
	if a8 < F {
		goto a5
	}
	a9 = a8
a6:
	m.StepsLeft = b - 1
	dK = Fn8749(m, ag, a7, F>>31&F, a9)
	a = m.M
	b = m.StepsLeft
	ba = dK
	goto ap
a3:
	a7 = c + 6
	goto a4
a5:
	a9 = F
	goto a6
as:
	d8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	m.StepsLeft = b - 1
	m.T0[d9].(func(*base.Module, int32))(m, aj)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	ea = *(*int32)(unsafe.Add(a, uint32(ak)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	m.StepsLeft = b - 1
	m.T0[eb].(func(*base.Module, int32))(m, ak)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	ec = *(*int32)(unsafe.Add(a, uint32(al)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	m.StepsLeft = b - 1
	m.T0[ed].(func(*base.Module, int32))(m, al)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	ee = *(*int32)(unsafe.Add(a, uint32(am)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	m.StepsLeft = b - 1
	m.T0[ef].(func(*base.Module, int32))(m, am)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	bs = bq
	goto aB
aC:
	N = 1
	goto aD
aH:
	m.StepsLeft = b - 1
	r = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = 25892036
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 3
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ez
	eA = int32(*(*int8)(unsafe.Add(a, uint32(l0)+86)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = eA
	eB = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eB
	eC = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = eC
	O = r
	goto g
aG:
	m.StepsLeft = b - 1
	q = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = 25892036
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 2
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ev
	ew = int32(*(*int8)(unsafe.Add(a, uint32(l0)+86)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ew
	ex = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ex
	ey = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ey
	O = q
	goto g
aF:
	m.StepsLeft = b - 1
	p = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = 25892036
	er = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = er
	es = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = es
	et = int32(*(*int8)(unsafe.Add(a, uint32(l0)+86)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = et
	eu = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = eu
	O = p
	goto g
aE:
	m.StepsLeft = b - 1
	v = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = 25892036
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = eo
	ep = int32(*(*int8)(unsafe.Add(a, uint32(l0)+85)))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ep
	eq = int32(*(*int8)(unsafe.Add(a, uint32(l0)+84)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = eq
	O = v
	goto g
a1:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+32))
	m.StepsLeft = b - 1
	ff = m.T0[fe].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	fi = *(*int32)(unsafe.Add(a, uint32(aw)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+28))
	m.StepsLeft = b - 1
	fk = m.T0[fj].(func(*base.Module, int32, int32, int32, int32) int32)(m, aw, ff, fh, c+136)
	a = m.M
	b = m.StepsLeft
	gM = *(*float64)(unsafe.Add(a, uint32(c)+128))
	gN = *(*float64)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	e = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if base.F64_gt(gM, gN) != 0 {
		goto a7
	}
	if e == 0 {
		goto a8
	}
	o = c - -64
	fW = 25903112
	cu = 0
	fX = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fX)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	fY = int32(*(*uint16)(unsafe.Add(a, _consts[81])))
	if fY == cu {
		goto r
	}
	cv = cu
	aF = 25903114
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = cv + 1
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if fZ != 0 {
		cv = V
		aF = aF + 2
		goto a9
	}
	if V == 0 {
		goto r
	}
	if V < 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	f1 = Fn8749(m, c, fW, 0, V)
	a = m.M
	b = m.StepsLeft
r:
	f2 = m.G0
	i = f2 + -64
	m.G0 = i
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	cx = aG >> 5
	if aG < 0 {
		goto bb
	}
	aH = cx
bc:
	cy = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aI < cy {
		goto bd
	}
	B = aI >> 5
be:
	R = aH + B
	if base.B2i32(aH < cy) != base.B2i32(R < B) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	if R == 2147483647 {
		goto s
	}
	if R <= 28 {
		goto bg
	}
	if 2147483636 < uint32(R) {
		goto s
	}
	cz = (R<<1 + 23) & -16
	m.StepsLeft = b - 1
	aJ = Fn1061(m, cz)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto s
	}
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cA
	aK = 4
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aJ + aK
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = int32(uint32(cz-aK) >> (uint(cA) % 32))
C:
	if B == 0 {
		goto bh
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aI&2 != 0 {
		goto bi
	}
	cB = f7
bj:
	cC = 0
	if cC < B {
		goto bk
	}
	cD = cC
bl:
	m.StepsLeft = b - 1
	f8 = Fn8749(m, i, cB, B>>31&B, cD)
	a = m.M
	b = m.StepsLeft
	cE = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = f8
	aM = cE
	cF = f9
	cG = cE >> 5
bm:
	if aM < 0 {
		goto bn
	}
	I = cG
bo:
	if I != 0 {
		goto bp
	}
	cK = aL
bq:
	gc = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(gc)
	cL = 25837860
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	cM = 0
	m.StepsLeft = b - 1
	gd = Fn8750(m, o, cK, cM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ge&4 == cM {
		goto i
	}
	gf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cN = gf - 4
	gg = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = gg - 1
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO
	if cO != 0 {
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cP = gh - 4
	if cP == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = i - -64
	gi = *(*int32)(unsafe.Add(a, uint32(l0)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+32))
	m.StepsLeft = b - 1
	gk = m.T0[gj].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	gl = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(gl)
	cQ = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cQ
	*(*int32)(unsafe.Add(a, uint32(e))) = 25908572
	cR = 4
	aN = 0
	m.StepsLeft = b - 1
	gm = Fn8750(m, e+cR, o, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = gk
	*(*int32)(unsafe.Add(a, uint32(e))) = 25908624
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(o))) = cQ
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if gn&cR == aN {
		goto t
	}
	gp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cS = gp - 4
	gq = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = gq - 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	if cT != 0 {
		goto t
	}
	gr = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cU = gr - 4
	if cU == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if gs&4 == 0 {
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cV = gt - 4
	gu = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = gu - 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	if cW != 0 {
		goto u
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cX = gv - 4
	if cX == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
u:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cY != 0 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn10440(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto a2
aK:
	eH = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(eH)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto n
aL:
	ap = bv
	goto aM
aN:
	z = eK
	goto aO
aP:
	eL = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(eL)
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto h
o:
	eN = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(eN)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto B
aQ:
	eM = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(eM)
	goto B
aR:
	at = g
	au = ao
	bE = bv
	bF = bw
	goto aW
aS:
	bA = d + 6
	goto aT
aU:
	bC = z
	goto aV
aX:
	G = bE
	goto aY
aZ:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if au&2 != 0 {
		goto bt
	}
	bG = eR
bu:
	bH = 0
	if bH < G {
		goto bv
	}
	bI = bH
bw:
	m.StepsLeft = b - 1
	eS = Fn8749(m, at, bG, G>>31&G, bI)
	a = m.M
	b = m.StepsLeft
	bJ = eS
	goto a0
bt:
	bG = c + 6
	goto bu
bv:
	bI = G
	goto bw
D:
	*(*int32)(unsafe.Add(a, uint32(J))) = 25908952
	gO = *(*float64)(unsafe.Add(a, uint32(c1)))
	*(*float64)(unsafe.Add(a, uint32(J)+8)) = gO
	c2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	gw = *(*int32)(unsafe.Add(a, uint32(aO)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	m.StepsLeft = b - 1
	gy = m.T0[gx].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(c2)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	m.StepsLeft = b - 1
	gB = m.T0[gA].(func(*base.Module, int32) int32)(m, c2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = gB
	goto P
a7:
	if e == 0 {
		goto bx
	}
	n = c - -64
	fl = 25903100
	bX = 0
	fm = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fm)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	fn = int32(*(*uint16)(unsafe.Add(a, _consts[82])))
	if fn == bX {
		goto v
	}
	bY = bX
	ax = 25903102
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = bY + 1
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if fo != 0 {
		bY = U
		ax = ax + 2
		goto by
	}
	if U == 0 {
		goto v
	}
	if U < 0 {
		goto bz
	}
	m.StepsLeft = b - 1
	fq = Fn8749(m, c, fl, 0, U)
	a = m.M
	b = m.StepsLeft
v:
	fr = m.G0
	h = fr + -64
	m.G0 = h
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	b0 = ay >> 5
	if ay < 0 {
		goto bA
	}
	az = b0
bB:
	b1 = 0
	fs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aA < b1 {
		goto bC
	}
	A = aA >> 5
bD:
	Q = az + A
	if base.B2i32(az < b1) != base.B2i32(Q < A) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	if Q == 2147483647 {
		goto w
	}
	if Q <= 28 {
		goto bF
	}
	if 2147483636 < uint32(Q) {
		goto w
	}
	b2 = (Q<<1 + 23) & -16
	m.StepsLeft = b - 1
	aB = Fn1061(m, b2)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto w
	}
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3
	aC = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aB + aC
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = int32(uint32(b2-aC) >> (uint(b3) % 32))
E:
	if A == 0 {
		goto bG
	}
	fw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aA&2 != 0 {
		goto bH
	}
	b4 = fw
bI:
	b5 = 0
	if b5 < A {
		goto bJ
	}
	b6 = b5
bK:
	m.StepsLeft = b - 1
	fx = Fn8749(m, h, b4, A>>31&A, b6)
	a = m.M
	b = m.StepsLeft
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = fx
	aE = b7
	b8 = fy
	b9 = b7 >> 5
bL:
	if aE < 0 {
		goto bM
	}
	H = b9
bN:
	if H != 0 {
		goto bO
	}
	cd = aD
bP:
	fB = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(fB)
	ce = 25837860
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	cf = 0
	m.StepsLeft = b - 1
	fC = Fn8750(m, n, cd, cf)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if fD&4 == cf {
		goto j
	}
	fE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cg = fE - 4
	fF = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = fF - 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	if ch != 0 {
		goto j
	}
	fG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ci = fG - 4
	if ci == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = h - -64
	fH = *(*int32)(unsafe.Add(a, uint32(l0)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+32))
	m.StepsLeft = b - 1
	fJ = m.T0[fI].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	fM = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(fM)
	cj = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(e))) = 25908572
	ck = 4
	cl = 0
	m.StepsLeft = b - 1
	fN = Fn8750(m, e+ck, n, cl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = fL
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = fJ
	*(*int32)(unsafe.Add(a, uint32(e))) = 25908624
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if fO&ck == cl {
		goto x
	}
	fP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cm = fP - 4
	fQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = fQ - 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	if cn != 0 {
		goto x
	}
	fR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	co = fR - 4
	if co == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if fS&4 == 0 {
		goto y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = fT - 4
	fU = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = fU - 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	if cq != 0 {
		goto y
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cr = fV - 4
	if cr == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, cr)
	a = m.M
	b = m.StepsLeft
y:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cs != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn10440(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
bQ:
	m.StepsLeft = b - 1
	ct = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		goto z
	}
	J = ct
	aO = cs
	c0 = aa
	c1 = c + 136
	goto D
bx:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto bR
bz:
	fp = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fp)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto v
bA:
	az = bZ
	goto bB
bC:
	A = fs
	goto bD
bE:
	ft = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(ft)
	*(*int32)(unsafe.Add(a, uint32(n))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	goto j
w:
	fv = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(fv)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto E
bF:
	fu = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(fu)
	goto E
bG:
	aD = h
	aE = ay
	b8 = bZ
	b9 = b0
	goto bL
bH:
	b4 = d + 6
	goto bI
bJ:
	b6 = A
	goto bK
bM:
	H = b8
	goto bN
bO:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aE&2 != 0 {
		goto bS
	}
	ca = fz
bT:
	cb = 0
	if cb < H {
		goto bU
	}
	cc = cb
bV:
	m.StepsLeft = b - 1
	fA = Fn8749(m, aD, ca, H>>31&H, cc)
	a = m.M
	b = m.StepsLeft
	cd = fA
	goto bP
bS:
	ca = c + 6
	goto bT
bU:
	cc = H
	goto bV
br:
	m.StepsLeft = b - 1
	cZ = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		goto z
	}
	J = cZ
	aO = cY
	c0 = S
	c1 = c + 128
	goto D
a8:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto bs
ba:
	f0 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(f0)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto r
bb:
	aH = cw
	goto bc
bd:
	B = f3
	goto be
bf:
	f4 = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(f4)
	*(*int32)(unsafe.Add(a, uint32(o))) = 25837860
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	goto i
s:
	f6 = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(f6)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto C
bg:
	f5 = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(f5)
	goto C
bh:
	aL = i
	aM = aG
	cF = cw
	cG = cx
	goto bm
bi:
	cB = d + 6
	goto bj
bk:
	cD = B
	goto bl
bn:
	I = cF
	goto bo
bp:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aM&2 != 0 {
		goto bW
	}
	cH = ga
bX:
	cI = 0
	if cI < I {
		goto bY
	}
	cJ = cI
bZ:
	m.StepsLeft = b - 1
	gb = Fn8749(m, aL, cH, I>>31&I, cJ)
	a = m.M
	b = m.StepsLeft
	cK = gb
	goto bq
bW:
	cH = c + 6
	goto bX
bY:
	cJ = I
	goto bZ
}
func Fn10494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bt, P, d, bu, A, aa, bv, ak, B, bw, al, e, am, f, c, C int32
	var an, g, ao, ap, aq, ar, as, at, bx, l, t, au, av, aw, ax, ay int32
	var Q, az, aA, u, aB, aC, aD, D, E, p, i, ab, j, aE, aF, aG int32
	var by, v, aH, aI, aJ, aK, aL, aM, w, aN, R, K, ac, x, aO, aP int32
	var F, aQ, aR, aS, n, aT, aU, bz, G, aV, aW, ad, h, k, o, ae int32
	var aX, aY, L, S, bA, aZ, a0, a1, T, q, a2, a3, r, a4, a5, a6 int32
	var af, I, bB, bC, bD, a7, N, ag, bE, U, V, a8, a9, bF, bG, ba int32
	var y, bb, bc, s, bd, be, bf, ah, J, bH, bI, bJ, bg, O, ai, bK int32
	var W, X, bh, bi, bL, bM, bj, bk, bl, bm, aj, bn, z, bo, bp, bq int32
	var H, Y, Z, br, bs int32
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if P < 0 {
		goto w
	}
	d = P >> 5
x:
	if 0 < d {
		goto y
	}
	br = l2
z:
	bs = br - l2
A:
	m.StepsLeft = b
	return bs
w:
	d = bt
	goto x
y:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P&2 != 0 {
		goto B
	}
	A = bu
C:
	if P&17 != 0 {
		goto D
	}
	aa = A
E:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ak&2 != 0 {
		goto F
	}
	B = bv
G:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = base.I32_extend16_s(ak)
	if al < 0 {
		goto H
	}
	e = al >> 5
I:
	am = 1
	f = 0
	c = l2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	if uint32(f) < uint32(d) {
		goto K
	}
	au = 65535
	av = C
L:
	if c < e {
		bm = au
		aj = av
		goto q
	}
	m.StepsLeft = b
	return -1
B:
	A = l0 + 6
	goto C
D:
	aa = 0
	goto E
F:
	B = l1 + 6
	goto G
H:
	e = bw
	goto I
M:
	br = Z
	goto z
j:
	if Y < d {
		f = Y
		c = Z
		goto J
	}
	goto M
q:
	if uint32(e) <= uint32(c) {
		H = 65535
		goto b
	}
	bn = B + c<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if z&63488 != 55296 {
		H = z
		goto b
	}
	if z&1024 == 0 {
		goto N
	}
	if c <= 0 {
		H = z
		goto b
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bn-2))))
	if bq&64512 != 55296 {
		H = z
		goto b
	}
	H = z + bq<<10 - 56613888
b:
	if bm != H {
		goto O
	}
	Y = f + aj
	Z = c + aj
	goto j
r:
	if bk != 0 {
		bm = bj
		aj = bl
		goto q
	}
	m.StepsLeft = b
	return -1
s:
	az = 0
	if ay == az {
		goto t
	}
	if uint32(e) <= uint32(c) {
		D = 65535
		goto c
	}
	aA = B + c<<1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if u&63488 != 55296 {
		D = u
		goto c
	}
	if u&1024 == 0 {
		goto P
	}
	if c <= 0 {
		D = u
		goto c
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aA-2))))
	if aD&64512 != 55296 {
		D = u
		goto c
	}
	D = u + aD<<10 - 56613888
c:
	if ax != D {
		goto t
	}
	E = c + Q
	p = 1
	i = f + Q
	if d == i {
		goto Q
	}
	if uint32(d) <= uint32(i) {
		goto R
	}
	ab = A + i<<1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if j&63488 == 55296 {
		goto S
	}
	if 255 < uint32(j) {
		v = j
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[83]))))
	if by&4 != 0 {
		aH = j
		goto u
	}
	h = i
	k = E
	o = p
a:
	ae = aa + h<<1
	aX = d - h
	if aX <= 0 {
		T = ae
		goto k
	}
	aY = d + am - h
	L = ae
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(S) <= 255 {
		goto U
	}
	aZ = 65535
	if base.B2i32(uint32((S-8234)&aZ) < 65508)|base.B2i32(uint32((S-8208)&aZ) < 24) != 0 {
		T = L
		goto k
	}
V:
	a0 = 1
	a1 = aY - a0
	if a0 < a1 {
		aY = a1
		L = L + 2
		goto T
	}
	T = ae + aX<<1
k:
	q = k
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q < e {
		goto X
	}
Y:
	ba = -1
	if (o^ba)&base.B2i32(q == k) != 0 {
		bs = ba
		goto A
	}
	y = (T - aa) >> 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d <= y {
		Y = y
		Z = q
		goto j
	}
	bb = 0
	if uint32(d) <= uint32(y) {
		O = 65535
		ai = bb
		goto l
	}
	bc = A + y<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if s&63488 == 55296 {
		goto aa
	}
	if 55295 < uint32(s) {
		goto h
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(s)>>4)&4094)+uint32(_consts[84]))))
	W = s
	X = s&31 + bJ<<2
m:
	if uint32(W) < 65536 {
		goto ab
	}
	bh = 2
ac:
	bi = 1
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(bi)%32))+uint32(_consts[84]))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL<<2)+uint32(_consts[85]))))
	if bM&bi != 0 {
		y = bh + y
		goto Z
	}
	Y = y
	Z = q
	goto j
ad:
	aw = base.B2i32(c < e)
	if uint32(l-8208) < 24 {
		bj = l
		bk = aw
		bl = t
		goto r
	}
	ax = l
	ay = aw
	Q = t
	goto s
K:
	an = A + f<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if g&63488 == 55296 {
		goto ae
	}
	if 255 < uint32(g) {
		l = g
		t = C
		goto e
	}
	at = base.B2i32(c < e)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[83]))))
	if bx&4 != 0 {
		ax = g
		ay = at
		Q = C
		goto s
	}
	bj = g
	bk = at
	bl = C
	goto r
e:
	if uint32(l-8206) < 28 {
		goto ad
	}
	au = l
	av = t
	goto L
ae:
	if g&1024 == 0 {
		goto af
	}
	if f <= 0 {
		l = g
		t = C
		goto e
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(an-2))))
	if aq&64512 != 55296 {
		l = g
		t = C
		goto e
	}
	ar = g + aq<<10 - 56613888
	if uint32(ar) < 65536 {
		goto ag
	}
	as = 2
ah:
	l = ar
	t = as
	goto e
af:
	ao = f + 1
	if ao == d {
		l = g
		t = C
		goto e
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(A+ao<<1))))
	if ap&64512 != 56320 {
		l = g
		t = C
		goto e
	}
	l = g<<10 + ap - 56613888
	t = 2
	goto e
ag:
	as = 1
	goto ah
t:
	h = f
	k = c
	o = az
	goto a
P:
	aB = c + 1
	if aB == e {
		D = u
		goto c
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(B+aB<<1))))
	if aC&64512 != 56320 {
		D = u
		goto c
	}
	D = u<<10 + aC - 56613888
	goto c
Q:
	h = d
	k = E
	o = p
	goto a
R:
	h = i
	k = E
	o = p
	goto a
u:
	if e <= E {
		goto ai
	}
	aI = i + 1
	if uint32(aI) < uint32(d) {
		goto aj
	}
	aJ = aI
ak:
	aK = 1
	aL = d - f
	aM = i
	w = Q
	aN = aH
	R = ab
	K = B + 2 + E<<(uint(aK)%32)
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = c + w
	if uint32(e) <= uint32(ac) {
		F = 65535
		goto f
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(K-2))))
	if x&63488 != 55296 {
		F = x
		goto f
	}
	if x&1024 == 0 {
		goto am
	}
	if ac <= 0 {
		F = x
		goto f
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(K-4))))
	if aP&64512 != 55296 {
		F = x
		goto f
	}
	F = x + aP<<10 - 56613888
f:
	if aN == F {
		goto an
	}
	h = f + w
	k = ac
	o = p
	goto a
d:
	if uint32(v-8234) < 4294967268 {
		goto ao
	}
	if 24 <= uint32(v-8208) {
		aH = v
		goto u
	}
	h = i
	k = E
	o = p
	goto a
S:
	if j&1024 == 0 {
		goto ap
	}
	if i <= 0 {
		v = j
		goto d
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ab-2))))
	if aG&64512 != 55296 {
		v = j
		goto d
	}
	v = j + aG<<10 - 56613888
	goto d
ap:
	aE = i + 1
	if aE == d {
		v = j
		goto d
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(A+aE<<1))))
	if aF&64512 != 56320 {
		v = j
		goto d
	}
	v = j<<10 + aF - 56613888
	goto d
ao:
	h = i
	k = E
	o = p
	goto a
ai:
	h = i
	k = E
	o = p
	goto a
aj:
	aJ = d
	goto ak
n:
	h = ad
	k = c + w + 1
	o = p
	goto a
aq:
	ad = aQ + 1
	goto n
ar:
	h = f + e - c
	k = e
	o = p
	goto a
am:
	if w == e-am-c {
		F = x
		goto f
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if aO&64512 != 56320 {
		F = x
		goto f
	}
	F = x<<10 + aO - 56613888
	goto f
v:
	aW = w + 1
	if c+aW < e {
		aM = aR
		w = aW
		aN = aV
		R = aS
		K = K + 2
		goto al
	}
	goto ar
g:
	if base.B2i32(uint32(G-8234) < 4294967268)|base.B2i32(uint32(G-8208) <= 23) != 0 {
		goto aq
	}
	aV = G
	goto v
an:
	if w == aL-aK {
		goto as
	}
	aQ = f + w
	if uint32(d) <= uint32(aQ+1) {
		ad = aJ
		goto n
	}
	aR = aM + 1
	aS = R + 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if n&63488 == 55296 {
		goto at
	}
	if 255 < uint32(n) {
		G = n
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[83]))))
	if bz&4 != 0 {
		aV = n
		goto v
	}
	ad = aR
	goto n
as:
	h = d
	k = c + d - f
	o = p
	goto a
at:
	if n&1024 == 0 {
		goto au
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if aU&64512 != 55296 {
		G = n
		goto g
	}
	G = n + aU<<10 - 56613888
	goto g
au:
	if w == aL-2 {
		G = n
		goto g
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(R+4))))
	if aT&64512 != 56320 {
		G = n
		goto g
	}
	G = n<<10 + aT - 56613888
	goto g
U:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[83]))))
	if bA&4 != 0 {
		goto V
	}
	T = L
	goto k
X:
	a2 = 0
	if uint32(e) <= uint32(q) {
		N = 65535
		ag = a2
		goto o
	}
	a3 = B + q<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if r&63488 == 55296 {
		goto av
	}
	if 55295 < uint32(r) {
		goto i
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(r)>>4)&4094)+uint32(_consts[84]))))
	U = r
	V = r&31 + bD<<2
p:
	if uint32(U) < 65536 {
		goto aw
	}
	a8 = 2
ax:
	a9 = 1
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(a9)%32))+uint32(_consts[84]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF<<2)+uint32(_consts[85]))))
	if bG&a9 != 0 {
		q = a8 + q
		goto W
	}
	goto Y
o:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(N)>>4)&268435454+ag<<1)+uint32(_consts[84]))))
	U = N
	V = N&31 + bE<<2
	goto p
i:
	if uint32(r) < 56320 {
		goto ay
	}
	a7 = 0
az:
	N = r
	ag = a7
	goto o
av:
	if r&1024 == 0 {
		goto aA
	}
	if q <= 0 {
		goto i
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a3-2))))
	if a6&64512 != 55296 {
		goto i
	}
	af = r + a6<<10 - 56613888
	if uint32(af) < 65536 {
		N = af
		ag = a2
		goto o
	}
	I = af
aB:
	if 1114111 < uint32(I) {
		U = I
		V = 6052
		goto p
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(I)>>10)&4194302)+uint32(_consts[86]))))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(I)>>4)&126+bB<<1)+uint32(_consts[84]))))
	U = I
	V = I&31 + bC<<2
	goto p
aA:
	a4 = q + 1
	if a4 == e {
		goto i
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(B+a4<<1))))
	if a5&64512 != 56320 {
		goto i
	}
	I = r<<10 + a5 - 56613888
	goto aB
ay:
	a7 = 320
	goto az
aw:
	a8 = 1
	goto ax
l:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(O)>>4)&268435454+ai<<1)+uint32(_consts[84]))))
	W = O
	X = O&31 + bK<<2
	goto m
h:
	if uint32(s) < 56320 {
		goto aC
	}
	bg = 0
aD:
	O = s
	ai = bg
	goto l
aa:
	if s&1024 == 0 {
		goto aE
	}
	if y <= 0 {
		goto h
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(bc-2))))
	if bf&64512 != 55296 {
		goto h
	}
	ah = s + bf<<10 - 56613888
	if uint32(ah) < 65536 {
		O = ah
		ai = bb
		goto l
	}
	J = ah
aF:
	if 1114111 < uint32(J) {
		W = J
		X = 6052
		goto m
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(J)>>10)&4194302)+uint32(_consts[86]))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(J)>>4)&126+bH<<1)+uint32(_consts[84]))))
	W = J
	X = J&31 + bI<<2
	goto m
aE:
	bd = y + 1
	if bd == d {
		goto h
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(A+bd<<1))))
	if be&64512 != 56320 {
		goto h
	}
	J = s<<10 + be - 56613888
	goto aF
aC:
	bg = 320
	goto aD
ab:
	bh = 1
	goto ac
N:
	bo = c + 1
	if bo == e {
		H = z
		goto b
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(B+bo<<1))))
	if bp&64512 != 56320 {
		H = z
		goto b
	}
	H = z<<10 + bp - 56613888
	goto b
O:
	m.StepsLeft = b
	return -1
}
func Fn10863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var C, d, r1, f7, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd int32
	var se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, cO int32
	var a8, st, su, sv, sw, f8, e, ag, cP, g, f9, ga, cQ, gb, aU, a9 int32
	var gc, sx, sy, gd, sz, sA, ba, ge, gf, gg, gh, gi, ah, gj, gk, bb int32
	var gl, sB, bc, gm, gn, sC, sD, sE, sF, cR, gp, bd, cS, be, ai, G int32
	var cT, gq, gr, H, bf, gs, gt, gu, bg, gv, gw, gx, gy, sG, sH, I int32
	var gz, cU, gA, sI, sJ, gB, gC, bh, gD, sK, gE, sL, j, t, n, bi int32
	var D, gF, gG, cV, bj, gH, bk, J, gI, gJ, gK, bl, gL, gM, gN, gO int32
	var sM, sN, K, gP, cW, gQ, sO, sP, gR, gS, bm, aj, sQ, gT, gU, cX int32
	var sR, gV, gW, gX, sS, gY, sT, sU, gZ, g0, g1, g2, g3, sV, g4, bn int32
	var L, g5, g6, g7, bo, g8, g9, ha, hb, sW, sX, N, hc, cY, hd, sY int32
	var sZ, he, hf, bp, hg, hh, s0, hi, cZ, s1, hj, bq, ak, hk, s2, hl int32
	var br, s3, s4, s5, c0, c1, c2, hm, hn, bs, ho, hp, c3, s6, c4, s7 int32
	var bt, hq, hr, s8, s9, ta, c5, tb, hs, tc, td, c6, ht, hu, hv, c7 int32
	var c8, bu, hw, bv, hx, te, tf, tg, th, ti, c9, al, hy, da, hz, db int32
	var hA, dc, hB, dd, hC, tj, tk, hD, hE, hF, tl, tm, o, hG, hH, tn int32
	var hI, to, hJ, tp, hK, tq, hL, tr, hM, ts, hN, tt, hO, tu, hP, tv int32
	var hQ, tw, hR, tx, hS, ty, hT, tz, tA, bw, hU, aV, hV, hW, de, tB int32
	var hX, hY, hZ, am, h0, aW, df, h1, h2, h3, h4, h5, h6, h7, dg, h8 int32
	var h9, bx, ia, ib, ic, an, dh, h, id, ie, di, ig, aX, by, ih, tC int32
	var tD, ii, tE, tF, bz, ij, ik, il, im, in, ao, io, ip, bA, iq, tG int32
	var bB, ir, is, tH, tI, tJ, tK, dj, it, bC, dk, bD, ap, O, dl, iu int32
	var iv, P, bE, iw, ix, iy, bF, iz, iA, iB, iC, tL, tM, Q, iD, dm int32
	var iE, tN, tO, iF, iG, bG, iH, tP, iI, tQ, k, u, p, bH, E, iJ int32
	var iK, dn, bI, iL, bJ, R, iM, iN, iO, bK, iP, iQ, iR, iS, tR, tS int32
	var S, iT, do, iU, tT, tU, iV, iW, bL, aq, tV, iX, iY, dp, tW, iZ int32
	var i0, i1, tX, i2, tY, tZ, i3, i4, i5, i6, i7, t0, i8, bM, T, i9 int32
	var ja, jb, bN, jc, jd, je, jf, t1, t2, U, jg, dq, jh, t3, t4, ji int32
	var jj, bO, jk, jl, t5, jm, dr, t6, jn, bP, ar, jo, t7, jp, bQ, t8 int32
	var t9, ua, ds, dt, du, jq, jr, bR, js, jt, dv, ub, dw, uc, bS, ju int32
	var jv, ud, ue, uf, dx, ug, jw, uh, ui, dy, jx, jy, jz, dz, dA, bT int32
	var jA, bU, jB, uj, uk, ul, um, un, dB, as, jC, dC, jD, dD, jE, dE int32
	var jF, dF, jG, uo, up, jH, jI, jJ, uq, ur, q, jK, jL, us, jM, ut int32
	var jN, uu, jO, uv, jP, uw, jQ, ux, jR, uy, jS, uz, jT, uA, jU, uB int32
	var jV, uC, jW, uD, jX, uE, uF, bV, jY, aY, jZ, j0, dG, uG, j1, j2 int32
	var j3, at, j4, aZ, dH, j5, j6, j7, j8, j9, ka, kb, dI, kc, kd, bW int32
	var ke, kf, kg, dJ, dK, uH, kh, ki, kj, kk, v, dL, dM, dN, dO, dP int32
	var kl, au, bX, km, uI, uJ, kn, uK, uL, uM, uN, uO, uP, uQ, uR, ko int32
	var uS, kp, kq, kr, ks, kt, ku, kv, kw, kx, dQ, dR, uT, ky, kz, kA int32
	var kB, w, dS, dT, dU, dV, dW, kC, av, bY, kD, uU, uV, kE, uW, uX int32
	var uY, uZ, u0, u1, u2, u3, kF, u4, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, aw, dX, i, kP, kQ, dY, kR, a0, bZ, kS, u5, u6, kT, u7, u8 int32
	var b0, kU, kV, kW, kX, kY, ax, kZ, k0, b1, k1, u9, b2, k2, k3, va int32
	var vb, vc, vd, dZ, k4, b3, d0, b4, ay, V, d1, k5, k6, W, b5, k7 int32
	var k8, k9, b6, la, lb, lc, ld, ve, vf, X, le, d2, lf, vg, vh, lg int32
	var lh, b7, li, vi, lj, vj, l, x, r, b8, F, lk, ll, d3, b9, lm int32
	var ca, Y, ln, lo, lp, cb, lq, lr, ls, lt, vk, vl, Z, lu, d4, lv int32
	var vm, vn, lw, lx, cc, az, vo, ly, lz, d5, vp, lA, lB, lC, vq, lD int32
	var vr, vs, lE, lF, lG, lH, lI, vt, lJ, cd, aa, lK, lL, lM, ce, lN int32
	var lO, lP, lQ, vu, vv, ab, lR, d6, lS, vw, vx, lT, lU, cf, lV, lW int32
	var vy, lX, d7, vz, lY, cg, aA, lZ, vA, l4, ch, vB, vC, vD, d8, d9 int32
	var ea, l5, l6, ci, l7, l8, eb, vE, ec, vF, cj, l9, ma, vG, vH, vI int32
	var ed, vJ, mb, vK, vL, ee, mc, md, me, ef, eg, ck, mf, cl, mg, vM int32
	var vN, vO, vP, vQ, eh, aB, mh, ei, mi, ej, mj, ek, mk, el, ml, vR int32
	var vS, mm, mn, mo, vT, vU, s, mp, mq, vV, mr, vW, ms, vX, mt, vY int32
	var mu, vZ, mv, v0, mw, v1, mx, v2, my, v3, mz, v4, mA, v5, mB, v6 int32
	var mC, v7, v8, cm, mD, a1, mE, mF, em, v9, mG, mH, mI, aC, mJ, a2 int32
	var en, mK, mL, mM, mN, mO, mP, mQ, eo, mR, mS, cn, mT, mU, mV, mW int32
	var wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, wp int32
	var wq, mX, f, ep, mY, wr, eq, mZ, ws, m0, er, co, wt, m1, m2, m3 int32
	var wu, m4, wv, ww, m5, es, cp, wx, m6, m7, m8, wy, m9, wz, wA, na int32
	var nb, wB, nc, et, cq, nd, ne, wC, nf, wD, wE, ng, wF, nh, wG, ni int32
	var aD, wH, nj, wI, nk, wJ, nl, wK, nm, nn, wL, wM, wN, wO, wP, eu int32
	var cr, wQ, no, np, nq, wR, nr, wS, wT, ns, wU, wV, wW, nt, wX, nu int32
	var wY, wZ, w0, ev, w1, nv, ew, ex, nw, ey, w2, nx, ez, eA, ny, nz int32
	var w3, nA, w4, w5, nB, nC, nD, nE, cs, eB, w6, nF, eC, eD, nG, nH int32
	var w7, nI, w8, w9, nJ, nK, nL, ct, ac, xa, eE, eF, nM, nN, nO, xb int32
	var nP, xc, xd, nQ, nR, eG, eH, nS, cu, eI, nT, nU, cv, eJ, nV, eK int32
	var nW, nX, xe, nY, xf, xg, nZ, n0, n1, cw, ad, xh, eL, eM, n2, n3 int32
	var n4, xi, n5, xj, xk, n6, n7, n8, n9, cx, a3, oa, ob, oc, xl, cy int32
	var od, eN, oe, of, og, oh, xm, oi, xn, xo, oj, ok, xp, xq, eO, aE int32
	var eP, eQ, a4, ol, om, on, xr, oo, xs, xt, op, eR, aF, oq, or, os int32
	var xu, ot, xv, xw, ou, eS, aG, eT, ov, ow, ox, xx, oy, xy, xz, oz int32
	var oA, eU, cz, oB, eV, xA, oC, eW, oD, oE, xB, oF, xC, xD, oG, oH int32
	var oI, eX, oJ, aH, eY, eZ, oK, oL, oM, e0, aI, e1, e2, y, e3, oN int32
	var oO, aJ, a5, oP, xE, xF, oQ, oR, cA, oS, e4, e5, oT, oU, xG, oV int32
	var xH, xI, oW, oX, oY, oZ, e6, o0, cB, z, o1, o2, e7, e8, o3, o4 int32
	var xJ, o5, xK, xL, o6, o7, e9, o8, cC, o9, pa, pb, fa, fb, pc, pd int32
	var xM, pe, xN, xO, pf, pg, fc, aK, fd, ph, pi, pj, xP, pk, xQ, xR int32
	var pl, xS, xT, pm, fe, ff, pn, po, xU, pp, xV, xW, pq, pr, fg, aL int32
	var fh, ps, pt, pu, xX, pv, xY, xZ, pw, x0, x1, px, fi, fj, py, pz int32
	var x2, pA, x3, x4, pB, pC, fk, aM, fl, pD, pE, pF, x5, pG, x6, x7 int32
	var pH, x8, x9, aN, pI, ya, pJ, pK, pL, pM, pN, pO, pP, pQ, fm, fn int32
	var fo, pR, pS, pT, fp, aO, fq, fr, A, fs, pU, pV, aP, a6, pW, yb int32
	var yc, pX, pY, cD, pZ, ft, fu, p0, p1, yd, p2, ye, yf, p3, p4, p5 int32
	var p6, fv, p7, cE, B, p8, p9, fw, fx, qa, qb, yg, qc, yh, yi, qd int32
	var qe, fy, qf, cF, qg, qh, qi, fz, fA, qj, qk, yj, ql, yk, yl, qm int32
	var qn, fB, aQ, fC, qo, qp, qq, ym, qr, yn, yo, qs, yp, yq, qt, fD int32
	var fE, qu, qv, yr, qw, ys, yt, qx, qy, fF, aR, fG, qz, qA, qB, yu int32
	var qC, yv, yw, qD, yx, yy, qE, fH, fI, qF, qG, yz, qH, yA, yB, qI int32
	var qJ, fJ, aS, fK, qK, qL, qM, yC, qN, yD, yE, qO, yF, yG, aT, qP int32
	var yH, qQ, qR, qS, qT, qU, qV, qW, qX, qY, yI, yJ, yK, fL, yL, qZ int32
	var fM, fN, q0, fO, yM, q1, fP, fQ, q2, q3, yN, q4, yO, yP, q5, q6 int32
	var q7, q8, fR, q9, fS, yQ, ra, fT, fU, rb, rc, yR, rd, yS, yT, re int32
	var rf, rg, cG, ae, yU, fV, fW, rh, ri, rj, yV, rk, yW, yX, rl, rm int32
	var fX, fY, rn, cH, fZ, ro, rp, f0, rq, f1, rr, f2, rs, rt, yY, ru int32
	var yZ, y0, rv, rw, rx, cI, af, y1, f3, f4, ry, rz, rA, y2, rB, y3 int32
	var y4, rC, rD, rE, rF, cJ, a7, rG, rH, rI, y5, cK, rJ, f5, rK, rL int32
	var rM, rN, y6, rO, y7, y8, rP, rQ, y9, f6, rR, rS, rT, c, za, rU int32
	var rV, rW, zb, zc, rX, zd, ze, rY, zf, zg, rZ, zh, r0 int32
	var cL, cM, cN int64
	_, _, _, _, _, _, _, _ = sB, tG, uS, u4, u9, wX, ya, yH
	C = l2
	d = 0
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if d < r1 {
		goto V
	}
	es = C + 5
E:
	if base.B2i32(l1 == 0)|base.B2i32(uint32(es) < uint32(C+4)) != 0 {
		goto W
	}
X:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if 14 <= cp {
		goto Y
	}
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	nc = int32(int64(wB) | int64(l3<<(uint(cp)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(nc)
	et = nc
	cq = cp + 3
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = cq
	if 9 <= cq {
		goto aa
	}
	if cq <= 0 {
		goto F
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ng + 1
	wF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ng+wF))) = uint8(et)
F:
	nh = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(nh)
	wG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ni + aD
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = (wG-aD)&7 + aD
	wH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ni+wH))) = uint8(C)
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nj + aD
	wI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	nk = 8
	wJ = int32(uint32(C) >> (uint(nk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(nj+wI))) = uint8(wJ)
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nl + aD
	wK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	nm = C ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(nl+wK))) = uint8(nm)
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nn + aD
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wM = int32(uint32(nm) >> (uint(nk) % 32))
	*(*uint8)(unsafe.Add(a, uint32(nn+wL))) = uint8(wM)
	if C != 0 {
		goto ab
	}
ac:
	wP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = wP + C
G:
	f6 = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = l0 + f6
	rS = 0
	*(*uint16)(unsafe.Add(a, uint32(rR+152))) = uint16(rS)
	*(*uint16)(unsafe.Add(a, uint32(rR+148))) = uint16(rS)
	rT = f6 + 8
	if rT != 1144 {
		f6 = rT
		goto ad
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = 0
	za = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(za)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = c
	if l3 != 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = aE
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	eQ = eP + 65280
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	if 12 <= aE {
		goto ag
	}
	eR = int32(int64(eO) | int64(eQ<<(uint(aE)%32)))
	aF = aE + 5
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = aF
	if 12 <= aF {
		goto ai
	}
	eS = int32(int64(eR) | int64(a4<<(uint(aF)%32)))
	aG = aF + 5
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = aG
	eT = f + 65533
	if 13 <= aG {
		goto ak
	}
	oA = int32(int64(eS) | int64(eT<<(uint(aG)%32)))
	eU = aG + 4
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = eU
	cz = eU
	oB = oA
	eV = -1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+uint32(_consts[93]))))
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(mW+xA<<2))))
	eW = int32(int64(oB) | int64(oC<<(uint(cz)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(eW)
	if 14 <= cz {
		goto an
	}
	oI = eW
	eX = cz + 3
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = eX
	oJ = eV + 1
	if f != oJ {
		cz = eX
		oB = oI
		eV = oJ
		goto am
	}
	aH = l0 + 148
	eY = 0
	if eY <= eP {
		goto ap
	}
aq:
	fm = l0 + 2440
	fn = 0
	if fn <= a4 {
		goto ar
	}
as:
	qY = 0
	yI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if yI == qY {
		goto at
	}
	fL = qY
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	qZ = yL + fL
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(qZ+2))))
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(qZ))))
	if fN == 0 {
		goto av
	}
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+uint32(_consts[95]))))
	fR = q8 << 2
	q9 = aH + fR
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(q9)+1030)))
	yQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	ra = int32(*(*uint16)(unsafe.Add(a, uint32(q9)+1028)))
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	fU = int32(int64(yQ) | int64(ra<<(uint(fT)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(fU)
	if 16-fS < fT {
		goto aw
	}
	cG = fU
	ae = fS + fT
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = ae
	if 236 <= uint32((q8-28)&255) {
		goto ay
	}
	rn = cG
	cH = ae
az:
	fZ = fN - 1
	if uint32(fN) < 257 {
		goto aA
	}
	ro = int32(uint32(fZ)>>7) + 256
aB:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ro)+uint32(_consts[96]))))
	f0 = rp << 2
	rq = fm + f0
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(rq)+2)))
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(rq))))
	f2 = int32(int64(rn) | int64(rr<<(uint(cH)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(f2)
	if 16-f1 < cH {
		goto aC
	}
	cI = f2
	af = cH + f1
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = af
	if uint32(rp) < 4 {
		rG = af
		rH = cI
		goto aE
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[97])))
	f3 = fZ - y1
	f4 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[98])))
	if 16-f4 < af {
		goto aF
	}
	rF = int32(int64(cI) | int64(f3<<(uint(af)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(rF)
	cJ = rF
	a7 = af + f4
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = a7
	rG = a7
	rH = cJ
aE:
	rI = fL + 3
	y5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if uint32(rI) < uint32(y5) {
		fL = rI
		goto au
	}
	cK = rG
	rJ = rH
aG:
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+1026)))
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+1024)))
	rL = int32(int64(rJ) | int64(rK<<(uint(cK)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(rL)
	if 16-f5 < cK {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = f5 + cK
aI:
	goto G
aJ:
	xq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	eO = int32(int64(xq) | int64(er<<(uint(co)%32)))
	aE = co + 3
	goto H
W:
	eu = l3 + 2
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if 14 <= cr {
		goto aK
	}
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	wW = int32(int64(wV) | int64(eu<<(uint(cr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(wW)
	nt = cr + 3
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = nt
	wX = 25921776
	nu = 0
	wY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if wY == nu {
		goto aM
	}
	ev = nu
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	nv = w1 + ev
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(nv+2))))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(nv))))
	if ex == 0 {
		goto aO
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+uint32(_consts[95]))))
	cs = nE << 2
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(cs)+uint32(_consts[99]))))
	w6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	nF = int32(*(*uint16)(unsafe.Add(a, uint32(cs)+uint32(_consts[100]))))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	eD = int32(int64(w6) | int64(nF<<(uint(eC)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(eD)
	if 16-eB < eC {
		goto aP
	}
	ct = eD
	ac = eB + eC
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = ac
	if 236 <= uint32((nE-28)&255) {
		goto aR
	}
	nS = ct
	cu = ac
aS:
	eI = ex - 1
	if uint32(ex) < 257 {
		goto aT
	}
	nT = int32(uint32(eI)>>7) + 256
aU:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(nT)+uint32(_consts[96]))))
	cv = nU << 2
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(cv)+uint32(_consts[101]))))
	nV = int32(*(*uint16)(unsafe.Add(a, uint32(cv)+uint32(_consts[102]))))
	eK = int32(int64(nS) | int64(nV<<(uint(cu)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(eK)
	if 16-eJ < cu {
		goto aV
	}
	cw = eK
	ad = cu + eJ
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = ad
	if uint32(nU) < 4 {
		oa = ad
		ob = cw
		goto aX
	}
	xh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[97])))
	eL = eI - xh
	eM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[98])))
	if 16-eM < ad {
		goto aY
	}
	n9 = int32(int64(cw) | int64(eL<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(n9)
	cx = n9
	a3 = ad + eM
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = a3
	oa = a3
	ob = cx
aX:
	oc = ev + 3
	xl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if uint32(oc) < uint32(xl) {
		ev = oc
		goto aN
	}
	cy = oa
	od = ob
aZ:
	eN = int32(*(*uint16)(unsafe.Add(a, _consts[103])))
	oe = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	of = int32(int64(od) | int64(oe<<(uint(cy)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(of)
	if 16-eN < cy {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = eN + cy
a1:
	goto G
V:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	r2 = *(*int32)(unsafe.Add(a, uint32(f7)+44))
	if r2 == 2 {
		goto a2
	}
a3:
	ag = l0 + 2840
	cP = 0
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	cQ = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = 2461016260608
	gb = -1
	if cP < cQ {
		goto a4
	}
	gg = cP
	gh = gb
a5:
	gi = gg
	ah = gh
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = 1
	gk = gi + gj
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = gk
	bb = 2
	gl = ah + gj
	sB = base.B2i32(ah < bb)
	if ah < bb {
		goto a7
	}
	bc = 0
a8:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+gk<<(uint(bb)%32)))) = bc
	gm = bc << 2
	gn = 1
	*(*uint16)(unsafe.Add(a, uint32(g+gm))) = uint16(gn)
	sC = 0
	*(*uint8)(unsafe.Add(a, uint32(bc+(l0+5208)))) = uint8(sC)
	sD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = sD - gn
	if ga != 0 {
		goto a9
	}
ba:
	if ah < bb {
		goto bb
	}
	cR = ah
bc:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if gp < 2 {
		gi = gp
		ah = cR
		goto a6
	}
	bd = cR
bd:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bd
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if 2 <= cS {
		goto be
	}
	gE = cS
bf:
	sL = m.G0
	j = sL - 32
	t = l0 + 5208
	n = l0 + 2908
	bi = gE
	D = cQ
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = 1
	gG = bi - gF
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = gG
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bj = *(*int32)(unsafe.Add(a, uint32(n+bi<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bj
	if bi < 3 {
		bm = gF
		goto h
	}
	gH = 2
	bk = 1
	J = gH
	gI = gG
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(g+bj<<(uint(gH)%32)))))
	if gI <= J {
		K = J
		goto i
	}
	gK = J | 1
	bl = 2
	gL = *(*int32)(unsafe.Add(a, uint32(n+gK<<(uint(bl)%32))))
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(g+gL<<(uint(bl)%32)))))
	gN = *(*int32)(unsafe.Add(a, uint32(n+J<<(uint(bl)%32))))
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(g+gN<<(uint(bl)%32)))))
	if uint32(gO) <= uint32(gM) {
		goto bi
	}
bj:
	K = gK
i:
	gP = 2
	cW = *(*int32)(unsafe.Add(a, uint32(n+K<<(uint(gP)%32))))
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(g+cW<<(uint(gP)%32)))))
	if uint32(gJ) < uint32(gQ) {
		goto bk
	}
	if gQ != gJ {
		goto I
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(t+bj))))
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(cW+t))))
	if uint32(sP) < uint32(sO) {
		goto I
	}
	bm = bk
h:
	aj = 2
	*(*int32)(unsafe.Add(a, uint32(n+bm<<(uint(aj)%32)))) = bj
	sQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	gT = 1
	gU = sQ - gT
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = gU
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(n+gU<<(uint(aj)%32)))) = cV
	sR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	gV = sR - gT
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = gV
	*(*int32)(unsafe.Add(a, uint32(n+gV<<(uint(aj)%32)))) = cX
	gW = g + D<<(uint(aj)%32)
	gX = g + cX<<(uint(aj)%32)
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(gX))))
	gY = g + cV<<(uint(aj)%32)
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(gY))))
	sU = sS + sT
	*(*uint16)(unsafe.Add(a, uint32(gW))) = uint16(sU)
	gZ = D + t
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+cV))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cX+t))))
	if uint32(g1) < uint32(g0) {
		goto bl
	}
	g2 = g1
bm:
	g3 = 1
	sV = g2 + g3
	*(*uint8)(unsafe.Add(a, uint32(gZ))) = uint8(sV)
	*(*uint16)(unsafe.Add(a, uint32(gX)+2)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(gY)+2)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = D
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if g4 < 2 {
		bp = g3
		goto j
	}
	bn = 1
	L = 2
	g5 = g4
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(gW))))
	if g5 <= L {
		N = L
		goto k
	}
	g7 = L | 1
	bo = 2
	g8 = *(*int32)(unsafe.Add(a, uint32(n+g7<<(uint(bo)%32))))
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(g+g8<<(uint(bo)%32)))))
	ha = *(*int32)(unsafe.Add(a, uint32(n+L<<(uint(bo)%32))))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(g+ha<<(uint(bo)%32)))))
	if uint32(hb) <= uint32(g9) {
		goto bo
	}
bp:
	N = g7
k:
	hc = 2
	cY = *(*int32)(unsafe.Add(a, uint32(n+N<<(uint(hc)%32))))
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(g+cY<<(uint(hc)%32)))))
	if uint32(g6) < uint32(hd) {
		goto bq
	}
	if hd != g6 {
		goto J
	}
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(gZ))))
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+t))))
	if uint32(sZ) < uint32(sY) {
		goto J
	}
	bp = bn
j:
	hg = 1
	*(*int32)(unsafe.Add(a, uint32(n+bp<<2))) = D
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if hg < hh {
		bi = hh
		D = D + hg
		goto bg
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	hi = s0 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = hi
	cZ = 2
	s1 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(n+hi<<(uint(cZ)%32)))) = s1
	hj = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	hk = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	s2 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(ag)))
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cL
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cL
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cL
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cL
	s3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	s4 = *(*int32)(unsafe.Add(a, uint32(n+s3<<(uint(cZ)%32))))
	s5 = 0
	*(*uint16)(unsafe.Add(a, uint32(br+s4<<(uint(cZ)%32))+2)) = uint16(s5)
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	if 571 < c0 {
		goto l
	}
	c1 = l0 + 2876
	c2 = c0<<2 + l0 + 2912
	hm = 0
	hn = c0 - 572
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c2)))
	ho = 2
	hp = bs << (uint(ho) % 32)
	c3 = br + hp
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(c3)+2)))
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(br+s6<<(uint(ho)%32))+2)))
	s7 = base.B2i32(ak <= c4)
	if ak <= c4 {
		goto bs
	}
	bt = c4 + 1
bt:
	*(*uint16)(unsafe.Add(a, uint32(c3)+2)) = uint16(bt)
	if hj < bs {
		goto K
	}
	hq = 1
	hr = c1 + bt<<(uint(hq)%32)
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(hr))))
	s9 = s8 + hq
	*(*uint16)(unsafe.Add(a, uint32(hr))) = uint16(s9)
	if hk <= bs {
		goto bu
	}
	c5 = 0
bv:
	tb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = tb + hs*(c5+bt)
	if hl == 0 {
		goto K
	}
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	td = int32(*(*uint16)(unsafe.Add(a, uint32(hl+hp)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = tc + (c5+td)*hs
K:
	c6 = hm + s7
	ht = hn + 1
	if ht != 0 {
		c2 = c2 + 4
		hm = c6
		hn = ht
		goto br
	}
	if c6 == 0 {
		goto l
	}
	hu = ak << 1
	hv = c1 + hu
	c7 = c6
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = l0 + hu + 2878
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = c8 - 2
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(c8-4))))
	if hw == 0 {
		c8 = bu
		goto bx
	}
	bv = 2
	hx = 1
	te = hw - hx
	*(*uint16)(unsafe.Add(a, uint32(bu-bv))) = uint16(te)
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	tg = tf + bv
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(tg)
	th = int32(*(*uint16)(unsafe.Add(a, uint32(hv))))
	ti = th - hx
	*(*uint16)(unsafe.Add(a, uint32(hv))) = uint16(ti)
	if bv < c7 {
		c7 = c7 - bv
		goto bw
	}
	if ak == 0 {
		goto l
	}
	c9 = 573
	al = ak
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(c1+al<<1))))
	if hy != 0 {
		goto bz
	}
	hE = c9
bA:
	hF = al - 1
	if hF != 0 {
		c9 = hE
		al = hF
		goto by
	}
l:
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	o = 1
	hG = tm << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(hG)
	hH = (tl + hG) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(hH)
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	hI = (hH + tn) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(hI)
	to = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	hJ = (hI + to) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(hJ)
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	hK = (hJ + tp) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(hK)
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	hL = (hK + tq) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(hL)
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	hM = (hL + tr) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(hM)
	ts = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	hN = (hM + ts) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(hN)
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	hO = (hN + tt) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(hO)
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	hP = (hO + tu) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+20)) = uint16(hP)
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	hQ = (tv + hP) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+22)) = uint16(hQ)
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	hR = (tw + hQ) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+24)) = uint16(hR)
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	hS = (hR + tx) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+26)) = uint16(hS)
	ty = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	hT = (hS + ty) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(hT)
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	tA = (hT + tz) << (uint(o) % 32)
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(tA)
	if 0 <= bd {
		goto bB
	}
bC:
	an = l0 + 2852
	dh = 0
	h = *(*int32)(unsafe.Add(a, uint32(an)))
	id = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	di = *(*int32)(unsafe.Add(a, uint32(id)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = 2461016260608
	ig = -1
	if dh < di {
		goto bD
	}
	il = dh
	im = ig
bE:
	in = il
	ao = im
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = 1
	ip = in + io
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = ip
	bA = 2
	iq = ao + io
	tG = base.B2i32(ao < bA)
	if ao < bA {
		goto bG
	}
	bB = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+ip<<(uint(bA)%32)))) = bB
	ir = bB << 2
	is = 1
	*(*uint16)(unsafe.Add(a, uint32(h+ir))) = uint16(is)
	tH = 0
	*(*uint8)(unsafe.Add(a, uint32(bB+(l0+5208)))) = uint8(tH)
	tI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = tI - is
	if ie != 0 {
		goto bI
	}
bJ:
	if ao < bA {
		goto bK
	}
	dj = ao
bL:
	it = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if it < 2 {
		in = it
		ao = dj
		goto bF
	}
	bC = dj
bM:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bC
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if 2 <= dk {
		goto bN
	}
	iI = dk
bO:
	tQ = m.G0
	k = tQ - 32
	u = l0 + 5208
	p = l0 + 2908
	bH = iI
	E = di
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = 1
	iK = bH - iJ
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = iK
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	bI = *(*int32)(unsafe.Add(a, uint32(p+bH<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = bI
	if bH < 3 {
		bL = iJ
		goto m
	}
	iL = 2
	bJ = 1
	R = iL
	iM = iK
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(h+bI<<(uint(iL)%32)))))
	if iM <= R {
		S = R
		goto n
	}
	iO = R | 1
	bK = 2
	iP = *(*int32)(unsafe.Add(a, uint32(p+iO<<(uint(bK)%32))))
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(h+iP<<(uint(bK)%32)))))
	iR = *(*int32)(unsafe.Add(a, uint32(p+R<<(uint(bK)%32))))
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(h+iR<<(uint(bK)%32)))))
	if uint32(iS) <= uint32(iQ) {
		goto bR
	}
bS:
	S = iO
n:
	iT = 2
	do = *(*int32)(unsafe.Add(a, uint32(p+S<<(uint(iT)%32))))
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(h+do<<(uint(iT)%32)))))
	if uint32(iN) < uint32(iU) {
		goto bT
	}
	if iU != iN {
		goto L
	}
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(u+bI))))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(do+u))))
	if uint32(tU) < uint32(tT) {
		goto L
	}
	bL = bJ
m:
	aq = 2
	*(*int32)(unsafe.Add(a, uint32(p+bL<<(uint(aq)%32)))) = bI
	tV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	iX = 1
	iY = tV - iX
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = iY
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(p+iY<<(uint(aq)%32)))) = dn
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	iZ = tW - iX
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = iZ
	*(*int32)(unsafe.Add(a, uint32(p+iZ<<(uint(aq)%32)))) = dp
	i0 = h + E<<(uint(aq)%32)
	i1 = h + dp<<(uint(aq)%32)
	tX = int32(*(*uint16)(unsafe.Add(a, uint32(i1))))
	i2 = h + dn<<(uint(aq)%32)
	tY = int32(*(*uint16)(unsafe.Add(a, uint32(i2))))
	tZ = tX + tY
	*(*uint16)(unsafe.Add(a, uint32(i0))) = uint16(tZ)
	i3 = E + u
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+dn))))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(dp+u))))
	if uint32(i5) < uint32(i4) {
		goto bU
	}
	i6 = i5
bV:
	i7 = 1
	t0 = i6 + i7
	*(*uint8)(unsafe.Add(a, uint32(i3))) = uint8(t0)
	*(*uint16)(unsafe.Add(a, uint32(i1)+2)) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(i2)+2)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = E
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if i8 < 2 {
		bO = i7
		goto o
	}
	bM = 1
	T = 2
	i9 = i8
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(i0))))
	if i9 <= T {
		U = T
		goto p
	}
	jb = T | 1
	bN = 2
	jc = *(*int32)(unsafe.Add(a, uint32(p+jb<<(uint(bN)%32))))
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(h+jc<<(uint(bN)%32)))))
	je = *(*int32)(unsafe.Add(a, uint32(p+T<<(uint(bN)%32))))
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(h+je<<(uint(bN)%32)))))
	if uint32(jf) <= uint32(jd) {
		goto bX
	}
bY:
	U = jb
p:
	jg = 2
	dq = *(*int32)(unsafe.Add(a, uint32(p+U<<(uint(jg)%32))))
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(h+dq<<(uint(jg)%32)))))
	if uint32(ja) < uint32(jh) {
		goto bZ
	}
	if jh != ja {
		goto M
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(dq+u))))
	if uint32(t4) < uint32(t3) {
		goto M
	}
	bO = bM
o:
	jk = 1
	*(*int32)(unsafe.Add(a, uint32(p+bO<<2))) = E
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if jk < jl {
		bH = jl
		E = E + jk
		goto bP
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	jm = t5 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = jm
	dr = 2
	t6 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(p+jm<<(uint(dr)%32)))) = t6
	jn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	jo = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	t7 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(an)))
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cM
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cM
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cM
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cM
	t8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	t9 = *(*int32)(unsafe.Add(a, uint32(p+t8<<(uint(dr)%32))))
	ua = 0
	*(*uint16)(unsafe.Add(a, uint32(bQ+t9<<(uint(dr)%32))+2)) = uint16(ua)
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	if 571 < ds {
		goto q
	}
	dt = l0 + 2876
	du = ds<<2 + l0 + 2912
	jq = 0
	jr = ds - 572
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(du)))
	js = 2
	jt = bR << (uint(js) % 32)
	dv = bQ + jt
	ub = int32(*(*uint16)(unsafe.Add(a, uint32(dv)+2)))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+ub<<(uint(js)%32))+2)))
	uc = base.B2i32(ar <= dw)
	if ar <= dw {
		goto b1
	}
	bS = dw + 1
b2:
	*(*uint16)(unsafe.Add(a, uint32(dv)+2)) = uint16(bS)
	if jn < bR {
		goto N
	}
	ju = 1
	jv = dt + bS<<(uint(ju)%32)
	ud = int32(*(*uint16)(unsafe.Add(a, uint32(jv))))
	ue = ud + ju
	*(*uint16)(unsafe.Add(a, uint32(jv))) = uint16(ue)
	if jo <= bR {
		goto b3
	}
	dx = 0
b4:
	ug = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = ug + jw*(dx+bS)
	if jp == 0 {
		goto N
	}
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(jp+jt)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = uh + (dx+ui)*jw
N:
	dy = jq + uc
	jx = jr + 1
	if jx != 0 {
		du = du + 4
		jq = dy
		jr = jx
		goto b0
	}
	if dy == 0 {
		goto q
	}
	jy = ar << 1
	jz = dt + jy
	dz = dy
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = l0 + jy + 2878
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = dA - 2
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(dA-4))))
	if jA == 0 {
		dA = bT
		goto b6
	}
	bU = 2
	jB = 1
	uj = jA - jB
	*(*uint16)(unsafe.Add(a, uint32(bT-bU))) = uint16(uj)
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	ul = uk + bU
	*(*uint16)(unsafe.Add(a, uint32(bT))) = uint16(ul)
	um = int32(*(*uint16)(unsafe.Add(a, uint32(jz))))
	un = um - jB
	*(*uint16)(unsafe.Add(a, uint32(jz))) = uint16(un)
	if bU < dz {
		dz = dz - bU
		goto b5
	}
	if ar == 0 {
		goto q
	}
	dB = 573
	as = ar
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(dt+as<<1))))
	if jC != 0 {
		goto b8
	}
	jI = dB
b9:
	jJ = as - 1
	if jJ != 0 {
		dB = jI
		as = jJ
		goto b7
	}
q:
	uq = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	ur = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	q = 1
	jK = ur << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(jK)
	jL = (uq + jK) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(jL)
	us = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	jM = (jL + us) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(jM)
	ut = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	jN = (jM + ut) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(jN)
	uu = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	jO = (jN + uu) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+10)) = uint16(jO)
	uv = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	jP = (jO + uv) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(jP)
	uw = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	jQ = (jP + uw) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(jQ)
	ux = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	jR = (jQ + ux) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(jR)
	uy = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	jS = (jR + uy) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+18)) = uint16(jS)
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	jT = (jS + uz) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+20)) = uint16(jT)
	uA = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	jU = (uA + jT) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+22)) = uint16(jU)
	uB = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	jV = (uB + jU) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+24)) = uint16(jV)
	uC = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	jW = (jV + uC) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+26)) = uint16(jW)
	uD = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	jX = (jW + uD) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(jX)
	uE = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	uF = (jX + uE) << (uint(q) % 32)
	*(*uint16)(unsafe.Add(a, uint32(k)+30)) = uint16(uF)
	if 0 <= bC {
		goto ca
	}
cb:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+150)))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+2844))
	uH = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0+dK<<2+154))) = uint16(uH)
	kh = 0
	if kh <= dK {
		goto cc
	}
cd:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2442)))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+2856))
	uT = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0+dR<<2+2446))) = uint16(uT)
	ky = 0
	if ky <= dR {
		goto ce
	}
cf:
	aw = l0 + 2864
	dX = 0
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	kP = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	dY = *(*int32)(unsafe.Add(a, uint32(kP)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = 2461016260608
	kR = -1
	if dX < dY {
		goto cg
	}
	kW = dX
	kX = kR
ch:
	kY = kW
	ax = kX
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kZ = 1
	k0 = kY + kZ
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = k0
	b1 = 2
	k1 = ax + kZ
	u9 = base.B2i32(ax < b1)
	if ax < b1 {
		goto cj
	}
	b2 = 0
ck:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+k0<<(uint(b1)%32)))) = b2
	k2 = b2 << 2
	k3 = 1
	*(*uint16)(unsafe.Add(a, uint32(i+k2))) = uint16(k3)
	va = 0
	*(*uint8)(unsafe.Add(a, uint32(b2+(l0+5208)))) = uint8(va)
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = vb - k3
	if kQ != 0 {
		goto cl
	}
cm:
	if ax < b1 {
		goto cn
	}
	dZ = ax
co:
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if k4 < 2 {
		kY = k4
		ax = dZ
		goto ci
	}
	b3 = dZ
cp:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = b3
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if 2 <= d0 {
		goto cq
	}
	lj = d0
cr:
	vj = m.G0
	l = vj - 32
	x = l0 + 5208
	r = l0 + 2908
	b8 = lj
	F = dY
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = 1
	ll = b8 - lk
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = ll
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	b9 = *(*int32)(unsafe.Add(a, uint32(r+b8<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = b9
	if b8 < 3 {
		cc = lk
		goto r
	}
	lm = 2
	ca = 1
	Y = lm
	ln = ll
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(i+b9<<(uint(lm)%32)))))
	if ln <= Y {
		Z = Y
		goto s
	}
	lp = Y | 1
	cb = 2
	lq = *(*int32)(unsafe.Add(a, uint32(r+lp<<(uint(cb)%32))))
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(i+lq<<(uint(cb)%32)))))
	ls = *(*int32)(unsafe.Add(a, uint32(r+Y<<(uint(cb)%32))))
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(i+ls<<(uint(cb)%32)))))
	if uint32(lt) <= uint32(lr) {
		goto cu
	}
cv:
	Z = lp
s:
	lu = 2
	d4 = *(*int32)(unsafe.Add(a, uint32(r+Z<<(uint(lu)%32))))
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(i+d4<<(uint(lu)%32)))))
	if uint32(lo) < uint32(lv) {
		goto cw
	}
	if lv != lo {
		goto O
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(x+b9))))
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(d4+x))))
	if uint32(vn) < uint32(vm) {
		goto O
	}
	cc = ca
r:
	az = 2
	*(*int32)(unsafe.Add(a, uint32(r+cc<<(uint(az)%32)))) = b9
	vo = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	ly = 1
	lz = vo - ly
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = lz
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(r+lz<<(uint(az)%32)))) = d3
	vp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	lA = vp - ly
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = lA
	*(*int32)(unsafe.Add(a, uint32(r+lA<<(uint(az)%32)))) = d5
	lB = i + F<<(uint(az)%32)
	lC = i + d5<<(uint(az)%32)
	vq = int32(*(*uint16)(unsafe.Add(a, uint32(lC))))
	lD = i + d3<<(uint(az)%32)
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(lD))))
	vs = vq + vr
	*(*uint16)(unsafe.Add(a, uint32(lB))) = uint16(vs)
	lE = F + x
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(x+d3))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(d5+x))))
	if uint32(lG) < uint32(lF) {
		goto cx
	}
	lH = lG
cy:
	lI = 1
	vt = lH + lI
	*(*uint8)(unsafe.Add(a, uint32(lE))) = uint8(vt)
	*(*uint16)(unsafe.Add(a, uint32(lC)+2)) = uint16(F)
	*(*uint16)(unsafe.Add(a, uint32(lD)+2)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = F
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if lJ < 2 {
		cf = lI
		goto t
	}
	cd = 1
	aa = 2
	lK = lJ
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(lB))))
	if lK <= aa {
		ab = aa
		goto u
	}
	lM = aa | 1
	ce = 2
	lN = *(*int32)(unsafe.Add(a, uint32(r+lM<<(uint(ce)%32))))
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(i+lN<<(uint(ce)%32)))))
	lP = *(*int32)(unsafe.Add(a, uint32(r+aa<<(uint(ce)%32))))
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(i+lP<<(uint(ce)%32)))))
	if uint32(lQ) <= uint32(lO) {
		goto cA
	}
cB:
	ab = lM
u:
	lR = 2
	d6 = *(*int32)(unsafe.Add(a, uint32(r+ab<<(uint(lR)%32))))
	lS = int32(*(*uint16)(unsafe.Add(a, uint32(i+d6<<(uint(lR)%32)))))
	if uint32(lL) < uint32(lS) {
		goto cC
	}
	if lS != lL {
		goto P
	}
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(d6+x))))
	if uint32(vx) < uint32(vw) {
		goto P
	}
	cf = cd
t:
	lV = 1
	*(*int32)(unsafe.Add(a, uint32(r+cf<<2))) = F
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if lV < lW {
		b8 = lW
		F = F + lV
		goto cs
	}
	vy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	lX = vy - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = lX
	d7 = 2
	vz = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(r+lX<<(uint(d7)%32)))) = vz
	lY = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	lZ = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	vA = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = cN
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = cN
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = cN
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = cN
	vB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	vC = *(*int32)(unsafe.Add(a, uint32(r+vB<<(uint(d7)%32))))
	vD = 0
	*(*uint16)(unsafe.Add(a, uint32(ch+vC<<(uint(d7)%32))+2)) = uint16(vD)
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	if 571 < d8 {
		goto v
	}
	d9 = l0 + 2876
	ea = d8<<2 + l0 + 2912
	l5 = 0
	l6 = d8 - 572
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ea)))
	l7 = 2
	l8 = ci << (uint(l7) % 32)
	eb = ch + l8
	vE = int32(*(*uint16)(unsafe.Add(a, uint32(eb)+2)))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(ch+vE<<(uint(l7)%32))+2)))
	vF = base.B2i32(aA <= ec)
	if aA <= ec {
		goto cE
	}
	cj = ec + 1
cF:
	*(*uint16)(unsafe.Add(a, uint32(eb)+2)) = uint16(cj)
	if lY < ci {
		goto Q
	}
	l9 = 1
	ma = d9 + cj<<(uint(l9)%32)
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(ma))))
	vH = vG + l9
	*(*uint16)(unsafe.Add(a, uint32(ma))) = uint16(vH)
	if lZ <= ci {
		goto cG
	}
	ed = 0
cH:
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = vJ + mb*(ed+cj)
	if l4 == 0 {
		goto Q
	}
	vK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	vL = int32(*(*uint16)(unsafe.Add(a, uint32(l4+l8)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = vK + (ed+vL)*mb
Q:
	ee = l5 + vF
	mc = l6 + 1
	if mc != 0 {
		ea = ea + 4
		l5 = ee
		l6 = mc
		goto cD
	}
	if ee == 0 {
		goto v
	}
	md = aA << 1
	me = d9 + md
	ef = ee
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = l0 + md + 2878
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = eg - 2
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(eg-4))))
	if mf == 0 {
		eg = ck
		goto cJ
	}
	cl = 2
	mg = 1
	vM = mf - mg
	*(*uint16)(unsafe.Add(a, uint32(ck-cl))) = uint16(vM)
	vN = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	vO = vN + cl
	*(*uint16)(unsafe.Add(a, uint32(ck))) = uint16(vO)
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(me))))
	vQ = vP - mg
	*(*uint16)(unsafe.Add(a, uint32(me))) = uint16(vQ)
	if cl < ef {
		ef = ef - cl
		goto cI
	}
	if aA == 0 {
		goto v
	}
	eh = 573
	aB = aA
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(d9+aB<<1))))
	if mh != 0 {
		goto cL
	}
	mn = eh
cM:
	mo = aB - 1
	if mo != 0 {
		eh = mn
		aB = mo
		goto cK
	}
v:
	vT = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	vU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	s = 1
	mp = vU << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(mp)
	mq = (vT + mp) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(mq)
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	mr = (mq + vV) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(mr)
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	ms = (mr + vW) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(ms)
	vX = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	mt = (ms + vX) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+10)) = uint16(mt)
	vY = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	mu = (mt + vY) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(mu)
	vZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	mv = (mu + vZ) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(mv)
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	mw = (mv + v0) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(mw)
	v1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	mx = (mw + v1) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+18)) = uint16(mx)
	v2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	my = (mx + v2) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+20)) = uint16(my)
	v3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	mz = (v3 + my) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+22)) = uint16(mz)
	v4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	mA = (v4 + mz) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+24)) = uint16(mA)
	v5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	mB = (mA + v5) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+26)) = uint16(mB)
	v6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	mC = (mB + v6) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(mC)
	v7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	v8 = (mC + v7) << (uint(s) % 32)
	*(*uint16)(unsafe.Add(a, uint32(l)+30)) = uint16(v8)
	if 0 <= b3 {
		goto cN
	}
cO:
	mW = l0 + 2686
	wa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	wb = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2746))))
	if wb != 0 {
		f = 18
		goto b
	}
	wc = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2690))))
	if wc != 0 {
		f = 17
		goto b
	}
	wd = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2742))))
	if wd != 0 {
		f = 16
		goto b
	}
	we = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2694))))
	if we != 0 {
		f = 15
		goto b
	}
	wf = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2738))))
	if wf != 0 {
		f = 14
		goto b
	}
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2698))))
	if wg != 0 {
		f = 13
		goto b
	}
	wh = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2734))))
	if wh != 0 {
		f = 12
		goto b
	}
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2702))))
	if wi != 0 {
		f = 11
		goto b
	}
	wj = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2730))))
	if wj != 0 {
		f = 10
		goto b
	}
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2706))))
	if wk != 0 {
		f = 9
		goto b
	}
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2726))))
	if wl != 0 {
		f = 8
		goto b
	}
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2710))))
	if wm != 0 {
		f = 7
		goto b
	}
	wn = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2722))))
	if wn != 0 {
		f = 6
		goto b
	}
	wo = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2714))))
	if wo != 0 {
		f = 5
		goto b
	}
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2718))))
	if wp != 0 {
		f = 4
		goto b
	}
	wq = int32(*(*uint16)(unsafe.Add(a, uint32(mW))))
	if wq != 0 {
		goto cP
	}
	mX = 2
cQ:
	f = mX
b:
	ep = 3
	mY = wa + f*ep
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = mY + 17
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	eq = int32(uint32(wr+10) >> (uint(ep) % 32))
	mZ = int32(uint32(mY+27) >> (uint(ep) % 32))
	if uint32(eq) <= uint32(mZ) {
		es = eq
		goto E
	}
	ws = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ws == 4 {
		es = eq
		goto E
	}
	if uint32(C+4) <= uint32(mZ) {
		goto cR
	}
	m0 = 0
cS:
	if m0 != 0 {
		goto X
	}
	er = l3 + 4
	co = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if co < 14 {
		goto aJ
	}
	wt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	m1 = int32(int64(wt) | int64(er<<(uint(co)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(m1)
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m2 + m3
	wu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m2+wu))) = uint8(m1)
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m4 + m3
	wv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(m4+wv))) = uint8(ww)
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	eO = int32(uint32(er&65535) >> (uint(16-m5) % 32))
	aE = m5 - 13
	goto H
a2:
	r3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+148)))
	if r3 != 0 {
		e = d
		goto a
	}
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	if r4 != 0 {
		e = d
		goto a
	}
	r5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+156)))
	if r5 != 0 {
		e = d
		goto a
	}
	r6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+160)))
	if r6 != 0 {
		e = d
		goto a
	}
	r7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+164)))
	if r7 != 0 {
		e = d
		goto a
	}
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+168)))
	if r8 != 0 {
		e = d
		goto a
	}
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+172)))
	if r9 != 0 {
		e = d
		goto a
	}
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+204)))
	if sa != 0 {
		e = d
		goto a
	}
	sb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+208)))
	if sb != 0 {
		e = d
		goto a
	}
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+212)))
	if sc != 0 {
		e = d
		goto a
	}
	sd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+216)))
	if sd != 0 {
		e = d
		goto a
	}
	se = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+220)))
	if se != 0 {
		e = d
		goto a
	}
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+224)))
	if sf != 0 {
		e = d
		goto a
	}
	sg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	if sg != 0 {
		e = d
		goto a
	}
	sh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	if sh != 0 {
		e = d
		goto a
	}
	si = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if si != 0 {
		e = d
		goto a
	}
	sj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	if sj != 0 {
		e = d
		goto a
	}
	sk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+244)))
	if sk != 0 {
		e = d
		goto a
	}
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+248)))
	if sl != 0 {
		e = d
		goto a
	}
	sm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+260)))
	if sm != 0 {
		e = d
		goto a
	}
	sn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+264)))
	if sn != 0 {
		e = d
		goto a
	}
	so = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+268)))
	if so != 0 {
		e = d
		goto a
	}
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+272)))
	if sp != 0 {
		e = d
		goto a
	}
	sq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+184)))
	if sq != 0 {
		goto c
	}
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+188)))
	if sr != 0 {
		goto c
	}
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+200)))
	if ss != 0 {
		goto c
	}
	cO = d
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = l0 + cO
	st = int32(*(*uint16)(unsafe.Add(a, uint32(a8+276))))
	if st != 0 {
		goto c
	}
	su = int32(*(*uint16)(unsafe.Add(a, uint32(a8+280))))
	if su != 0 {
		goto c
	}
	sv = int32(*(*uint16)(unsafe.Add(a, uint32(a8+284))))
	if sv != 0 {
		goto c
	}
	sw = int32(*(*uint16)(unsafe.Add(a, uint32(a8+288))))
	if sw != 0 {
		goto c
	}
	f8 = cO + 16
	if f8 != 896 {
		cO = f8
		goto cT
	}
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(f7)+44)) = e
	goto a3
c:
	e = 1
	goto a
a4:
	aU = cP
	a9 = g
	gc = gb
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if sx != 0 {
		goto cV
	}
	sA = 0
	*(*uint16)(unsafe.Add(a, uint32(a9+2))) = uint16(sA)
	ba = gc
cW:
	ge = aU + 1
	if cQ != ge {
		aU = ge
		a9 = a9 + 4
		gc = ba
		goto cU
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if 1 < gf {
		bd = ba
		goto bd
	}
	gg = gf
	gh = ba
	goto a5
cV:
	sy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	gd = sy + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = gd
	*(*int32)(unsafe.Add(a, uint32(l0+2908+gd<<2))) = aU
	sz = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+(l0+5208)))) = uint8(sz)
	ba = aU
	goto cW
a7:
	bc = gl
	goto a8
a9:
	sE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(ga+gm)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = sE - sF
	goto ba
bb:
	cR = gl
	goto bc
be:
	be = l0 + 5208
	ai = l0 + 2908
	G = int32(uint32(cS) >> 1)
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ai+G<<2)))
	gq = G << 1
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if gr < gq {
		bh = G
		goto w
	}
	H = gq
	bf = G
	gs = gr
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(g+cT<<2))))
	if gs <= H {
		I = H
		goto x
	}
	gu = H | 1
	bg = 2
	gv = *(*int32)(unsafe.Add(a, uint32(ai+gu<<(uint(bg)%32))))
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(g+gv<<(uint(bg)%32)))))
	gx = *(*int32)(unsafe.Add(a, uint32(ai+H<<(uint(bg)%32))))
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(g+gx<<(uint(bg)%32)))))
	if uint32(gy) <= uint32(gw) {
		goto cZ
	}
c0:
	I = gu
x:
	gz = 2
	cU = *(*int32)(unsafe.Add(a, uint32(ai+I<<(uint(gz)%32))))
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(g+cU<<(uint(gz)%32)))))
	if uint32(gt) < uint32(gA) {
		goto c1
	}
	if gA != gt {
		goto R
	}
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(be+cT))))
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(cU+be))))
	if uint32(sJ) < uint32(sI) {
		goto R
	}
	bh = bf
w:
	*(*int32)(unsafe.Add(a, uint32(ai+bh<<2))) = cT
	gD = 1
	if gD < G {
		G = G - gD
		goto cX
	}
	sK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	gE = sK
	goto bf
c2:
	bh = I
	goto w
cZ:
	if gw != gy {
		I = H
		goto x
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(gv+be))))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(be+gx))))
	if uint32(sH) < uint32(sG) {
		I = H
		goto x
	}
	goto c0
c1:
	bh = bf
	goto w
R:
	*(*int32)(unsafe.Add(a, uint32(ai+bf<<2))) = cU
	gB = I << 1
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if gB <= gC {
		H = gB
		bf = I
		gs = gC
		goto cY
	}
	goto c2
c3:
	bm = K
	goto h
bi:
	if gM != gO {
		K = J
		goto i
	}
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(gL+t))))
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(t+gN))))
	if uint32(sN) < uint32(sM) {
		K = J
		goto i
	}
	goto bj
bk:
	bm = bk
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(n+bk<<2))) = cW
	gR = K << 1
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if gR <= gS {
		bk = K
		J = gR
		gI = gS
		goto bh
	}
	goto c3
bl:
	g2 = g0
	goto bm
c4:
	bp = N
	goto j
bo:
	if g9 != hb {
		N = L
		goto k
	}
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(g8+t))))
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(t+ha))))
	if uint32(sX) < uint32(sW) {
		N = L
		goto k
	}
	goto bp
bq:
	bp = bn
	goto j
J:
	*(*int32)(unsafe.Add(a, uint32(n+bn<<2))) = cY
	he = N << 1
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if he <= hf {
		bn = N
		L = he
		g5 = hf
		goto bn
	}
	goto c4
bs:
	bt = ak
	goto bt
bu:
	ta = *(*int32)(unsafe.Add(a, uint32(s2+(bs-hk)<<2)))
	c5 = ta
	goto bv
bz:
	da = c9
	hz = hy
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = l0 + 2904 + da<<2
	hA = da
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = hA - 1
	hB = *(*int32)(unsafe.Add(a, uint32(db)))
	if hj < hB {
		db = db - 4
		hA = dc
		goto c6
	}
	dd = br + hB<<2
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(dd)+2)))
	if hC != al {
		goto c7
	}
c8:
	hD = hz - 1
	if hD != 0 {
		da = dc
		hz = hD
		goto c5
	}
	hE = dc
	goto bA
c7:
	tj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = tj + tk*(al-hC)
	*(*uint16)(unsafe.Add(a, uint32(dd)+2)) = uint16(al)
	goto c8
bB:
	bw = 0
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = g + bw<<2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(hU)+2)))
	if aV != 0 {
		goto da
	}
db:
	if bw != bd {
		bw = bw + 1
		goto c9
	}
	goto bC
da:
	hV = 1
	hW = j + aV<<(uint(hV)%32)
	de = int32(*(*uint16)(unsafe.Add(a, uint32(hW))))
	tB = de + hV
	*(*uint16)(unsafe.Add(a, uint32(hW))) = uint16(tB)
	hX = aV & 3
	hY = 0
	if 4 <= uint32(aV) {
		goto dc
	}
	h6 = de
	h7 = hY
dd:
	dg = h6
	h8 = h7
	h9 = hX
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	ia = h8 | dg&bx
	ib = h9 - bx
	if ib != 0 {
		dg = int32(uint32(dg) >> (uint(bx) % 32))
		h8 = ia << (uint(bx) % 32)
		h9 = ib
		goto de
	}
	ic = ia
df:
	*(*uint16)(unsafe.Add(a, uint32(hU))) = uint16(ic)
	goto db
dc:
	hZ = aV & 65532
	am = de
	h0 = hY
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 1
	df = 2
	h1 = int32(uint32(am)>>3)&aW | (int32(uint32(am)>>(uint(df)%32))&aW|(am&df|(h0|am&aW)<<(uint(df)%32)))<<(uint(aW)%32)
	h2 = h1 << (uint(aW) % 32)
	h3 = 4
	h4 = int32(uint32(am) >> (uint(h3) % 32))
	h5 = hZ - h3
	if h5 != 0 {
		hZ = h5
		am = h4
		h0 = h2
		goto dg
	}
	if hX == 0 {
		ic = h1
		goto df
	}
	h6 = h4
	h7 = h2
	goto dd
bD:
	aX = dh
	by = h
	ih = ig
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if tC != 0 {
		goto di
	}
	tF = 0
	*(*uint16)(unsafe.Add(a, uint32(by+2))) = uint16(tF)
	bz = ih
dj:
	ij = aX + 1
	if di != ij {
		aX = ij
		by = by + 4
		ih = bz
		goto dh
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if 1 < ik {
		bC = bz
		goto bM
	}
	il = ik
	im = bz
	goto bE
di:
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	ii = tD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = ii
	*(*int32)(unsafe.Add(a, uint32(l0+2908+ii<<2))) = aX
	tE = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+(l0+5208)))) = uint8(tE)
	bz = aX
	goto dj
bG:
	bB = iq
	goto bH
bI:
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	tK = int32(*(*uint16)(unsafe.Add(a, uint32(ie+ir)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = tJ - tK
	goto bJ
bK:
	dj = iq
	goto bL
bN:
	bD = l0 + 5208
	ap = l0 + 2908
	O = int32(uint32(dk) >> 1)
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ap+O<<2)))
	iu = O << 1
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if iv < iu {
		bG = O
		goto y
	}
	P = iu
	bE = O
	iw = iv
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint16)(unsafe.Add(a, uint32(h+dl<<2))))
	if iw <= P {
		Q = P
		goto z
	}
	iy = P | 1
	bF = 2
	iz = *(*int32)(unsafe.Add(a, uint32(ap+iy<<(uint(bF)%32))))
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(h+iz<<(uint(bF)%32)))))
	iB = *(*int32)(unsafe.Add(a, uint32(ap+P<<(uint(bF)%32))))
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(h+iB<<(uint(bF)%32)))))
	if uint32(iC) <= uint32(iA) {
		goto dm
	}
dn:
	Q = iy
z:
	iD = 2
	dm = *(*int32)(unsafe.Add(a, uint32(ap+Q<<(uint(iD)%32))))
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(h+dm<<(uint(iD)%32)))))
	if uint32(ix) < uint32(iE) {
		goto do
	}
	if iE != ix {
		goto S
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(bD+dl))))
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(dm+bD))))
	if uint32(tO) < uint32(tN) {
		goto S
	}
	bG = bE
y:
	*(*int32)(unsafe.Add(a, uint32(ap+bG<<2))) = dl
	iH = 1
	if iH < O {
		O = O - iH
		goto dk
	}
	tP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	iI = tP
	goto bO
dp:
	bG = Q
	goto y
dm:
	if iA != iC {
		Q = P
		goto z
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(iz+bD))))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(bD+iB))))
	if uint32(tM) < uint32(tL) {
		Q = P
		goto z
	}
	goto dn
do:
	bG = bE
	goto y
S:
	*(*int32)(unsafe.Add(a, uint32(ap+bE<<2))) = dm
	iF = Q << 1
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if iF <= iG {
		P = iF
		bE = Q
		iw = iG
		goto dl
	}
	goto dp
dq:
	bL = S
	goto m
bR:
	if iQ != iS {
		S = R
		goto n
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(iP+u))))
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(u+iR))))
	if uint32(tS) < uint32(tR) {
		S = R
		goto n
	}
	goto bS
bT:
	bL = bJ
	goto m
L:
	*(*int32)(unsafe.Add(a, uint32(p+bJ<<2))) = do
	iV = S << 1
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if iV <= iW {
		bJ = S
		R = iV
		iM = iW
		goto bQ
	}
	goto dq
bU:
	i6 = i4
	goto bV
dr:
	bO = U
	goto o
bX:
	if jd != jf {
		U = T
		goto p
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(jc+u))))
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+je))))
	if uint32(t2) < uint32(t1) {
		U = T
		goto p
	}
	goto bY
bZ:
	bO = bM
	goto o
M:
	*(*int32)(unsafe.Add(a, uint32(p+bM<<2))) = dq
	ji = U << 1
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if ji <= jj {
		bM = U
		T = ji
		i9 = jj
		goto bW
	}
	goto dr
b1:
	bS = ar
	goto b2
b3:
	uf = *(*int32)(unsafe.Add(a, uint32(t7+(bR-jo)<<2)))
	dx = uf
	goto b4
b8:
	dC = dB
	jD = jC
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = l0 + 2904 + dC<<2
	jE = dC
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = jE - 1
	jF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if jn < jF {
		dD = dD - 4
		jE = dE
		goto dt
	}
	dF = bQ + jF<<2
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(dF)+2)))
	if jG != as {
		goto du
	}
dv:
	jH = jD - 1
	if jH != 0 {
		dC = dE
		jD = jH
		goto ds
	}
	jI = dE
	goto b9
du:
	uo = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	up = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uo + up*(as-jG)
	*(*uint16)(unsafe.Add(a, uint32(dF)+2)) = uint16(as)
	goto dv
ca:
	bV = 0
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = h + bV<<2
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(jY)+2)))
	if aY != 0 {
		goto dx
	}
dy:
	if bV != bC {
		bV = bV + 1
		goto dw
	}
	goto cb
dx:
	jZ = 1
	j0 = k + aY<<(uint(jZ)%32)
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(j0))))
	uG = dG + jZ
	*(*uint16)(unsafe.Add(a, uint32(j0))) = uint16(uG)
	j1 = aY & 3
	j2 = 0
	if 4 <= uint32(aY) {
		goto dz
	}
	ka = dG
	kb = j2
dA:
	dI = ka
	kc = kb
	kd = j1
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 1
	ke = kc | dI&bW
	kf = kd - bW
	if kf != 0 {
		dI = int32(uint32(dI) >> (uint(bW) % 32))
		kc = ke << (uint(bW) % 32)
		kd = kf
		goto dB
	}
	kg = ke
dC:
	*(*uint16)(unsafe.Add(a, uint32(jY))) = uint16(kg)
	goto dy
dz:
	j3 = aY & 65532
	at = dG
	j4 = j2
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 1
	dH = 2
	j5 = int32(uint32(at)>>3)&aZ | (int32(uint32(at)>>(uint(dH)%32))&aZ|(at&dH|(j4|at&aZ)<<(uint(dH)%32)))<<(uint(aZ)%32)
	j6 = j5 << (uint(aZ) % 32)
	j7 = 4
	j8 = int32(uint32(at) >> (uint(j7) % 32))
	j9 = j3 - j7
	if j9 != 0 {
		j3 = j9
		at = j8
		j4 = j6
		goto dD
	}
	if j1 == 0 {
		kg = j5
		goto dC
	}
	ka = j8
	kb = j6
	goto dA
cc:
	if dJ != 0 {
		goto dE
	}
	ki = 138
dF:
	if dJ != 0 {
		goto dG
	}
	kj = 3
dH:
	kk = l0 + 2684
	v = dJ
	dL = kh
	dM = -1
	dN = l0 + 154
	dO = kj
	dP = ki
	kl = dK + 1
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(dN))))
	bX = dL + 1
	if base.B2i32(v != au)|base.B2i32(dP <= bX) == 0 {
		goto dJ
	}
	if bX < dO {
		goto dK
	}
	if v != 0 {
		goto dL
	}
	if dL <= 9 {
		goto dM
	}
	uQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	uR = uQ + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(uR)
A:
	ko = 0
	if au == ko {
		goto dN
	}
	uS = base.B2i32(au == v)
	if au == v {
		goto dO
	}
	kp = 4
dP:
	if au == v {
		goto dQ
	}
	kq = 7
dR:
	kr = kp
	ks = kq
dS:
	kt = ko
	ku = v
	kv = kr
	kw = ks
dT:
	kx = kl - 1
	if kx != 0 {
		v = au
		dL = kt
		dM = ku
		dN = dN + 4
		dO = kv
		dP = kw
		kl = kx
		goto dI
	}
	goto cd
dE:
	ki = 7
	goto dF
dG:
	kj = 4
	goto dH
dJ:
	kt = bX
	ku = dM
	kv = dO
	kw = dP
	goto dT
dK:
	km = kk + v<<2
	uI = int32(*(*uint16)(unsafe.Add(a, uint32(km))))
	uJ = uI + bX
	*(*uint16)(unsafe.Add(a, uint32(km))) = uint16(uJ)
	goto A
dL:
	if dM != v {
		goto dU
	}
dV:
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	uN = uM + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(uN)
	goto A
dU:
	kn = kk + v<<2
	uK = int32(*(*uint16)(unsafe.Add(a, uint32(kn))))
	uL = uK + 1
	*(*uint16)(unsafe.Add(a, uint32(kn))) = uint16(uL)
	goto dV
dM:
	uO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	uP = uO + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(uP)
	goto A
dN:
	kr = 3
	ks = 138
	goto dS
dO:
	kp = 3
	goto dP
dQ:
	kq = 6
	goto dR
ce:
	if dQ != 0 {
		goto dW
	}
	kz = 138
dX:
	if dQ != 0 {
		goto dY
	}
	kA = 3
dZ:
	kB = l0 + 2684
	w = dQ
	dS = ky
	dT = -1
	dU = l0 + 2446
	dV = kA
	dW = kz
	kC = dR + 1
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(dU))))
	bY = dS + 1
	if base.B2i32(w != av)|base.B2i32(dW <= bY) == 0 {
		goto d1
	}
	if bY < dV {
		goto d2
	}
	if w != 0 {
		goto d3
	}
	if dS <= 9 {
		goto d4
	}
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	u3 = u2 + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(u3)
B:
	kF = 0
	if av == kF {
		goto d5
	}
	u4 = base.B2i32(av == w)
	if av == w {
		goto d6
	}
	kG = 4
d7:
	if av == w {
		goto d8
	}
	kH = 7
d9:
	kI = kG
	kJ = kH
ea:
	kK = kF
	kL = w
	kM = kI
	kN = kJ
eb:
	kO = kC - 1
	if kO != 0 {
		w = av
		dS = kK
		dT = kL
		dU = dU + 4
		dV = kM
		dW = kN
		kC = kO
		goto d0
	}
	goto cf
dW:
	kz = 7
	goto dX
dY:
	kA = 4
	goto dZ
d1:
	kK = bY
	kL = dT
	kM = dV
	kN = dW
	goto eb
d2:
	kD = kB + w<<2
	uU = int32(*(*uint16)(unsafe.Add(a, uint32(kD))))
	uV = uU + bY
	*(*uint16)(unsafe.Add(a, uint32(kD))) = uint16(uV)
	goto B
d3:
	if dT != w {
		goto ec
	}
ed:
	uY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	uZ = uY + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(uZ)
	goto B
ec:
	kE = kB + w<<2
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(kE))))
	uX = uW + 1
	*(*uint16)(unsafe.Add(a, uint32(kE))) = uint16(uX)
	goto ed
d4:
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	u1 = u0 + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(u1)
	goto B
d5:
	kI = 3
	kJ = 138
	goto ea
d6:
	kG = 3
	goto d7
d8:
	kH = 6
	goto d9
cg:
	a0 = dX
	bZ = i
	kS = kR
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	if u5 != 0 {
		goto ef
	}
	u8 = 0
	*(*uint16)(unsafe.Add(a, uint32(bZ+2))) = uint16(u8)
	b0 = kS
eg:
	kU = a0 + 1
	if dY != kU {
		a0 = kU
		bZ = bZ + 4
		kS = b0
		goto ee
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if 1 < kV {
		b3 = b0
		goto cp
	}
	kW = kV
	kX = b0
	goto ch
ef:
	u6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	kT = u6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = kT
	*(*int32)(unsafe.Add(a, uint32(l0+2908+kT<<2))) = a0
	u7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+(l0+5208)))) = uint8(u7)
	b0 = a0
	goto eg
cj:
	b2 = k1
	goto ck
cl:
	vc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(kQ+k2)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = vc - vd
	goto cm
cn:
	dZ = k1
	goto co
cq:
	b4 = l0 + 5208
	ay = l0 + 2908
	V = int32(uint32(d0) >> 1)
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ay+V<<2)))
	k5 = V << 1
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if k6 < k5 {
		b7 = V
		goto C
	}
	W = k5
	b5 = V
	k7 = k6
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(i+d1<<2))))
	if k7 <= W {
		X = W
		goto D
	}
	k9 = W | 1
	b6 = 2
	la = *(*int32)(unsafe.Add(a, uint32(ay+k9<<(uint(b6)%32))))
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(i+la<<(uint(b6)%32)))))
	lc = *(*int32)(unsafe.Add(a, uint32(ay+W<<(uint(b6)%32))))
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(i+lc<<(uint(b6)%32)))))
	if uint32(ld) <= uint32(lb) {
		goto ej
	}
ek:
	X = k9
D:
	le = 2
	d2 = *(*int32)(unsafe.Add(a, uint32(ay+X<<(uint(le)%32))))
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(i+d2<<(uint(le)%32)))))
	if uint32(k8) < uint32(lf) {
		goto el
	}
	if lf != k8 {
		goto T
	}
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(b4+d1))))
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(d2+b4))))
	if uint32(vh) < uint32(vg) {
		goto T
	}
	b7 = b5
C:
	*(*int32)(unsafe.Add(a, uint32(ay+b7<<2))) = d1
	li = 1
	if li < V {
		V = V - li
		goto eh
	}
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	lj = vi
	goto cr
em:
	b7 = X
	goto C
ej:
	if lb != ld {
		X = W
		goto D
	}
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(la+b4))))
	vf = int32(*(*uint8)(unsafe.Add(a, uint32(b4+lc))))
	if uint32(vf) < uint32(ve) {
		X = W
		goto D
	}
	goto ek
el:
	b7 = b5
	goto C
T:
	*(*int32)(unsafe.Add(a, uint32(ay+b5<<2))) = d2
	lg = X << 1
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if lg <= lh {
		W = lg
		b5 = X
		k7 = lh
		goto ei
	}
	goto em
en:
	cc = Z
	goto r
cu:
	if lr != lt {
		Z = Y
		goto s
	}
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(lq+x))))
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(x+ls))))
	if uint32(vl) < uint32(vk) {
		Z = Y
		goto s
	}
	goto cv
cw:
	cc = ca
	goto r
O:
	*(*int32)(unsafe.Add(a, uint32(r+ca<<2))) = d4
	lw = Z << 1
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if lw <= lx {
		ca = Z
		Y = lw
		ln = lx
		goto ct
	}
	goto en
cx:
	lH = lF
	goto cy
eo:
	cf = ab
	goto t
cA:
	if lO != lQ {
		ab = aa
		goto u
	}
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(lN+x))))
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(x+lP))))
	if uint32(vv) < uint32(vu) {
		ab = aa
		goto u
	}
	goto cB
cC:
	cf = cd
	goto t
P:
	*(*int32)(unsafe.Add(a, uint32(r+cd<<2))) = d6
	lT = ab << 1
	lU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if lT <= lU {
		cd = ab
		aa = lT
		lK = lU
		goto cz
	}
	goto eo
cE:
	cj = aA
	goto cF
cG:
	vI = *(*int32)(unsafe.Add(a, uint32(vA+(ci-lZ)<<2)))
	ed = vI
	goto cH
cL:
	ei = eh
	mi = mh
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = l0 + 2904 + ei<<2
	mj = ei
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = mj - 1
	mk = *(*int32)(unsafe.Add(a, uint32(ej)))
	if lY < mk {
		ej = ej - 4
		mj = ek
		goto eq
	}
	el = ch + mk<<2
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(el)+2)))
	if ml != aB {
		goto er
	}
es:
	mm = mi - 1
	if mm != 0 {
		ei = ek
		mi = mm
		goto ep
	}
	mn = ek
	goto cM
er:
	vR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	vS = int32(*(*uint16)(unsafe.Add(a, uint32(el))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = vR + vS*(aB-ml)
	*(*uint16)(unsafe.Add(a, uint32(el)+2)) = uint16(aB)
	goto es
cN:
	cm = 0
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = i + cm<<2
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(mD)+2)))
	if a1 != 0 {
		goto eu
	}
ev:
	if cm != b3 {
		cm = cm + 1
		goto et
	}
	goto cO
eu:
	mE = 1
	mF = l + a1<<(uint(mE)%32)
	em = int32(*(*uint16)(unsafe.Add(a, uint32(mF))))
	v9 = em + mE
	*(*uint16)(unsafe.Add(a, uint32(mF))) = uint16(v9)
	mG = a1 & 3
	mH = 0
	if 4 <= uint32(a1) {
		goto ew
	}
	mP = em
	mQ = mH
ex:
	eo = mP
	mR = mQ
	mS = mG
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = 1
	mT = mR | eo&cn
	mU = mS - cn
	if mU != 0 {
		eo = int32(uint32(eo) >> (uint(cn) % 32))
		mR = mT << (uint(cn) % 32)
		mS = mU
		goto ey
	}
	mV = mT
ez:
	*(*uint16)(unsafe.Add(a, uint32(mD))) = uint16(mV)
	goto ev
ew:
	mI = a1 & 65532
	aC = em
	mJ = mH
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	en = 2
	mK = int32(uint32(aC)>>3)&a2 | (int32(uint32(aC)>>(uint(en)%32))&a2|(aC&en|(mJ|aC&a2)<<(uint(en)%32)))<<(uint(a2)%32)
	mL = mK << (uint(a2) % 32)
	mM = 4
	mN = int32(uint32(aC) >> (uint(mM) % 32))
	mO = mI - mM
	if mO != 0 {
		mI = mO
		aC = mN
		mJ = mL
		goto eA
	}
	if mG == 0 {
		mV = mK
		goto ez
	}
	mP = mN
	mQ = mL
	goto ex
cP:
	mX = 3
	goto cQ
cR:
	m0 = l1
	goto cS
Y:
	wx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	m6 = int32(int64(wx) | int64(l3<<(uint(cp)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(m6)
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m7 + m8
	wy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(m7+wy))) = uint8(m6)
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m9 + m8
	wz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(m9+wz))) = uint8(wA)
	na = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	nb = int32(uint32(l3&65535) >> (uint(16-na) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(nb)
	et = nb
	cq = na - 13
	goto Z
aa:
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ne = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nd + ne
	wC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nd+wC))) = uint8(et)
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nf + ne
	wD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(nf+wD))) = uint8(wE)
	goto F
ab:
	wN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, wN+wO, l1, C)
	goto ac
aK:
	wQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	no = int32(int64(wQ) | int64(eu<<(uint(cr)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(no)
	np = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = np + nq
	wR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(np+wR))) = uint8(no)
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nr + nq
	wS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(nr+wS))) = uint8(wT)
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	wU = int32(uint32(eu&65535) >> (uint(16-ns) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(wU)
	nt = ns - 13
	goto aL
aM:
	wZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	w0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	cy = w0
	od = wZ
	goto aZ
aO:
	nw = ew << 2
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(nw)+uint32(_consts[108]))))
	w2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(nw)+uint32(_consts[109]))))
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	eA = int32(int64(w2) | int64(nx<<(uint(ez)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(eA)
	if !(16-ey < ez) {
		cx = eA
		a3 = ey + ez
		goto g
	}
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ny + nz
	w3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ny+w3))) = uint8(eA)
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nA + nz
	w4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(nA+w4))) = uint8(w5)
	nB = 16
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	nD = int32(uint32(nx) >> (uint(nB-nC) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(nD)
	cx = nD
	a3 = ey + nC - nB
	goto g
aP:
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nG + nH
	w7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nG+w7))) = uint8(eD)
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nI + nH
	w8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(nI+w8))) = uint8(w9)
	nJ = 16
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	nL = int32(uint32(nF) >> (uint(nJ-nK) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(nL)
	ct = nL
	ac = eB + nK - nJ
	goto aQ
aR:
	xa = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[110])))
	eE = ew - xa
	eF = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[111])))
	if 16-eF < ac {
		goto eB
	}
	eG = int32(int64(ct) | int64(eE<<(uint(ac)%32)))
	eH = ac + eF
eC:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = eH
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(eG)
	nS = eG
	cu = eH
	goto aS
eB:
	nM = int32(int64(ct) | int64(eE<<(uint(ac)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(nM)
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nN + nO
	xb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nN+xb))) = uint8(nM)
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nP + nO
	xc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(nP+xc))) = uint8(xd)
	nQ = 16
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	eG = int32(uint32(eE&65535) >> (uint(nQ-nR) % 32))
	eH = nR + eF - nQ
	goto eC
aT:
	nT = eI
	goto aU
aV:
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nW + nX
	xe = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(nW+xe))) = uint8(eK)
	nY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nY + nX
	xf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(nY+xf))) = uint8(xg)
	nZ = 16
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	n1 = int32(uint32(nV) >> (uint(nZ-n0) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(n1)
	cw = n1
	ad = n0 + eJ - nZ
	goto aW
aY:
	n2 = int32(int64(cw) | int64(eL<<(uint(ad)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(n2)
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n3 + n4
	xi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(n3+xi))) = uint8(n2)
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n5 + n4
	xj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(n5+xj))) = uint8(xk)
	n6 = 16
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	n8 = int32(uint32(eL&65535) >> (uint(n6-n7) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(n8)
	cx = n8
	a3 = n7 + eM - n6
	goto g
a0:
	og = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = og + oh
	xm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(og+xm))) = uint8(of)
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oi + oh
	xn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(oi+xn))) = uint8(xo)
	oj = 16
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	xp = int32(uint32(oe) >> (uint(oj-ok) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(xp)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = ok + eN - oj
	goto a1
ag:
	ol = int32(int64(eO) | int64(eQ<<(uint(aE)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(ol)
	om = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	on = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = om + on
	xr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(om+xr))) = uint8(ol)
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oo + on
	xs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(oo+xs))) = uint8(xt)
	op = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	eR = int32(uint32(eQ&65535) >> (uint(16-op) % 32))
	aF = op - 11
	goto ah
ai:
	oq = int32(int64(eR) | int64(a4<<(uint(aF)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(oq)
	or = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	os = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = or + os
	xu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(or+xu))) = uint8(oq)
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ot + os
	xv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(ot+xv))) = uint8(xw)
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	eS = int32(uint32(a4&65535) >> (uint(16-ou) % 32))
	aG = ou - 11
	goto aj
ak:
	ov = int32(int64(eS) | int64(eT<<(uint(aG)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(ov)
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ox = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ow + ox
	xx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ow+xx))) = uint8(ov)
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oy + ox
	xy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(oy+xy))) = uint8(xz)
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	oA = int32(uint32(eT&65535) >> (uint(16-oz) % 32))
	eU = oz - 12
	goto al
an:
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oD + oE
	xB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oD+xB))) = uint8(eW)
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oF + oE
	xC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(oF+xC))) = uint8(xD)
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	oH = int32(uint32(oC) >> (uint(16-oG) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(oH)
	oI = oH
	eX = oG - 13
	goto ao
ap:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+2)))
	if eZ != 0 {
		goto eD
	}
	oK = 3
eE:
	if eZ != 0 {
		goto eF
	}
	oL = 138
eG:
	oM = l0 + 2684
	e0 = oL
	aI = eY
	e1 = -1
	e2 = oK
	y = eZ
	e3 = eY
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oN = 1
	oO = e3 + oN
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH+oO<<2)+2)))
	a5 = aI + oN
	if base.B2i32(y != aJ)|base.B2i32(e0 <= a5) == 0 {
		goto eI
	}
	if a5 < e2 {
		goto eJ
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if y != 0 {
		goto eK
	}
	if aI <= 9 {
		goto eL
	}
	px = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	fi = int32(int64(cB) | int64(px<<(uint(z)%32)))
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-fj < z {
		goto eM
	}
	fk = fi
	aM = z + fj
eN:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = aM
	fl = aI + 65526
	if 10 <= aM {
		goto eO
	}
	x9 = int32(int64(fk) | int64(fl<<(uint(aM)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(x9)
	aN = aM + 7
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = aN
eP:
	pI = 0
	if aJ == pI {
		goto eQ
	}
	ya = base.B2i32(y == aJ)
	if y == aJ {
		goto eR
	}
	pJ = 7
eS:
	if y == aJ {
		goto eT
	}
	pK = 4
eU:
	pL = pJ
	pM = pK
eV:
	pN = pL
	pO = pI
	pP = y
	pQ = pM
eW:
	if eP != e3 {
		e0 = pN
		aI = pO
		e1 = pP
		e2 = pQ
		y = aJ
		e3 = oO
		goto eH
	}
	goto aq
eD:
	oK = 4
	goto eE
eF:
	oL = 7
	goto eG
eI:
	pN = e0
	pO = a5
	pP = e1
	pQ = e2
	goto eW
eJ:
	oP = oM + y<<2
	xE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	xF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	oQ = a5
	oR = xE
	cA = xF
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(oP))))
	e4 = int32(int64(oR) | int64(oS<<(uint(cA)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(e4)
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(oP)+2)))
	if 16-e5 < cA {
		goto eY
	}
	oZ = e4
	e6 = cA + e5
eZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = e6
	o0 = oQ - 1
	if o0 != 0 {
		oQ = o0
		oR = oZ
		cA = e6
		goto eX
	}
	goto eP
eY:
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oT + oU
	xG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(oT+xG))) = uint8(e4)
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = oV + oU
	xH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(oV+xH))) = uint8(xI)
	oW = 16
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	oY = int32(uint32(oS) >> (uint(oW-oX) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(oY)
	oZ = oY
	e6 = oX + e5 - oW
	goto eZ
eK:
	if e1 == y {
		goto e0
	}
	o1 = oM + y<<2
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1))))
	e7 = int32(int64(cB) | int64(o2<<(uint(z)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(e7)
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(o1)+2)))
	if 16-e8 < z {
		goto e1
	}
	e9 = z + e8
	o8 = e7
e2:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = e9
	cC = e9
	o9 = aI
	pa = o8
e3:
	pb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	fa = int32(int64(pa) | int64(pb<<(uint(cC)%32)))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-fb < cC {
		goto e4
	}
	fc = fa
	aK = cC + fb
e5:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = aK
	fd = o9 + 65533
	if 15 <= aK {
		goto e6
	}
	xT = int32(int64(fc) | int64(fd<<(uint(aK)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(xT)
	aN = aK + 2
	goto d
e0:
	cC = z
	o9 = a5
	pa = cB
	goto e3
e1:
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o3 + o4
	xJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(o3+xJ))) = uint8(e7)
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o5 + o4
	xK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(o5+xK))) = uint8(xL)
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	o7 = 16
	e9 = e8 + o6 - o7
	o8 = int32(uint32(o2) >> (uint(o7-o6) % 32))
	goto e2
e4:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(fa)
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pc + pd
	xM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pc+xM))) = uint8(fa)
	pe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pe + pd
	xN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(pe+xN))) = uint8(xO)
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	pg = 16
	fc = int32(uint32(pb) >> (uint(pg-pf) % 32))
	aK = fb + pf - pg
	goto e5
e6:
	ph = int32(int64(fc) | int64(fd<<(uint(aK)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(ph)
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pi + pj
	xP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pi+xP))) = uint8(ph)
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pk + pj
	xQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(pk+xQ))) = uint8(xR)
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	xS = int32(uint32(fd&65535) >> (uint(16-pl) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(xS)
	aN = pl - 14
	goto d
eL:
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	fe = int32(int64(cB) | int64(pm<<(uint(z)%32)))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-ff < z {
		goto e7
	}
	fg = fe
	aL = z + ff
e8:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = aL
	fh = aI + 65534
	if 14 <= aL {
		goto e9
	}
	x1 = int32(int64(fg) | int64(fh<<(uint(aL)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(x1)
	aN = aL + 3
	goto d
e7:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(fe)
	pn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	po = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pn + po
	xU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pn+xU))) = uint8(fe)
	pp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pp + po
	xV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(pp+xV))) = uint8(xW)
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	pr = 16
	fg = int32(uint32(pm) >> (uint(pr-pq) % 32))
	aL = ff + pq - pr
	goto e8
e9:
	ps = int32(int64(fg) | int64(fh<<(uint(aL)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(ps)
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pu = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pt + pu
	xX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pt+xX))) = uint8(ps)
	pv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pv + pu
	xY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(pv+xY))) = uint8(xZ)
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	x0 = int32(uint32(fh&65535) >> (uint(16-pw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(x0)
	aN = pw - 13
	goto d
eM:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(fi)
	py = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = py + pz
	x2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(py+x2))) = uint8(fi)
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pA + pz
	x3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(pA+x3))) = uint8(x4)
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	pC = 16
	fk = int32(uint32(px) >> (uint(pC-pB) % 32))
	aM = fj + pB - pC
	goto eN
eO:
	pD = int32(int64(fk) | int64(fl<<(uint(aM)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(pD)
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pE + pF
	x5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(pE+x5))) = uint8(pD)
	pG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pG + pF
	x6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(pG+x6))) = uint8(x7)
	pH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	x8 = int32(uint32(fl&65535) >> (uint(16-pH) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(x8)
	aN = pH - 9
	goto d
eQ:
	pL = 138
	pM = 3
	goto eV
eR:
	pJ = 6
	goto eS
eT:
	pK = 3
	goto eU
ar:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(fm)+2)))
	if fo != 0 {
		goto fa
	}
	pR = 3
fb:
	if fo != 0 {
		goto fc
	}
	pS = 138
fd:
	pT = l0 + 2684
	fp = pS
	aO = fn
	fq = -1
	fr = pR
	A = fo
	fs = fn
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pU = 1
	pV = fs + pU
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(fm+pV<<2)+2)))
	a6 = aO + pU
	if base.B2i32(A != aP)|base.B2i32(fp <= a6) == 0 {
		goto ff
	}
	if a6 < fr {
		goto fg
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if A != 0 {
		goto fh
	}
	if aO <= 9 {
		goto fi
	}
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	fH = int32(int64(cE) | int64(qE<<(uint(B)%32)))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if 16-fI < B {
		goto fj
	}
	fJ = fH
	aS = B + fI
fk:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = aS
	fK = aO + 65526
	if 10 <= aS {
		goto fl
	}
	yG = int32(int64(fJ) | int64(fK<<(uint(aS)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(yG)
	aT = aS + 7
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = aT
fm:
	qP = 0
	if aP == qP {
		goto fn
	}
	yH = base.B2i32(A == aP)
	if A == aP {
		goto fo
	}
	qQ = 7
fp:
	if A == aP {
		goto fq
	}
	qR = 4
fr:
	qS = qQ
	qT = qR
fs:
	qU = qS
	qV = qP
	qW = A
	qX = qT
ft:
	if a4 != fs {
		fp = qU
		aO = qV
		fq = qW
		fr = qX
		A = aP
		fs = pV
		goto fe
	}
	goto as
fa:
	pR = 4
	goto fb
fc:
	pS = 7
	goto fd
ff:
	qU = fp
	qV = a6
	qW = fq
	qX = fr
	goto ft
fg:
	pW = pT + A<<2
	yb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	yc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	pX = a6
	pY = yb
	cD = yc
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(pW))))
	ft = int32(int64(pY) | int64(pZ<<(uint(cD)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(ft)
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(pW)+2)))
	if 16-fu < cD {
		goto fv
	}
	p6 = ft
	fv = cD + fu
fw:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = fv
	p7 = pX - 1
	if p7 != 0 {
		pX = p7
		pY = p6
		cD = fv
		goto fu
	}
	goto fm
fv:
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p0 + p1
	yd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(p0+yd))) = uint8(ft)
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p2 + p1
	ye = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(p2+ye))) = uint8(yf)
	p3 = 16
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	p5 = int32(uint32(pZ) >> (uint(p3-p4) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(p5)
	p6 = p5
	fv = p4 + fu - p3
	goto fw
fh:
	if fq == A {
		goto fx
	}
	p8 = pT + A<<2
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(p8))))
	fw = int32(int64(cE) | int64(p9<<(uint(B)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(fw)
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(p8)+2)))
	if 16-fx < B {
		goto fy
	}
	fy = B + fx
	qf = fw
fz:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = fy
	cF = fy
	qg = aO
	qh = qf
fA:
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	fz = int32(int64(qh) | int64(qi<<(uint(cF)%32)))
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-fA < cF {
		goto fB
	}
	fB = fz
	aQ = cF + fA
fC:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = aQ
	fC = qg + 65533
	if 15 <= aQ {
		goto fD
	}
	yq = int32(int64(fB) | int64(fC<<(uint(aQ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(yq)
	aT = aQ + 2
	goto e
fx:
	cF = B
	qg = a6
	qh = cE
	goto fA
fy:
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qa + qb
	yg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qa+yg))) = uint8(fw)
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qc + qb
	yh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(qc+yh))) = uint8(yi)
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	qe = 16
	fy = fx + qd - qe
	qf = int32(uint32(p9) >> (uint(qe-qd) % 32))
	goto fz
fB:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(fz)
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qj + qk
	yj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qj+yj))) = uint8(fz)
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ql + qk
	yk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(ql+yk))) = uint8(yl)
	qm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	qn = 16
	fB = int32(uint32(qi) >> (uint(qn-qm) % 32))
	aQ = fA + qm - qn
	goto fC
fD:
	qo = int32(int64(fB) | int64(fC<<(uint(aQ)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(qo)
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qp + qq
	ym = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qp+ym))) = uint8(qo)
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qr + qq
	yn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(qr+yn))) = uint8(yo)
	qs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	yp = int32(uint32(fC&65535) >> (uint(16-qs) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(yp)
	aT = qs - 14
	goto e
fi:
	qt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	fD = int32(int64(cE) | int64(qt<<(uint(B)%32)))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if 16-fE < B {
		goto fE
	}
	fF = fD
	aR = B + fE
fF:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = aR
	fG = aO + 65534
	if 14 <= aR {
		goto fG
	}
	yy = int32(int64(fF) | int64(fG<<(uint(aR)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(yy)
	aT = aR + 3
	goto e
fE:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(fD)
	qu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qu + qv
	yr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qu+yr))) = uint8(fD)
	qw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qw + qv
	ys = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(qw+ys))) = uint8(yt)
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	qy = 16
	fF = int32(uint32(qt) >> (uint(qy-qx) % 32))
	aR = fE + qx - qy
	goto fF
fG:
	qz = int32(int64(fF) | int64(fG<<(uint(aR)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(qz)
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qA + qB
	yu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qA+yu))) = uint8(qz)
	qC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qC + qB
	yv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(qC+yv))) = uint8(yw)
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	yx = int32(uint32(fG&65535) >> (uint(16-qD) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(yx)
	aT = qD - 13
	goto e
fj:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(fH)
	qF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qF + qG
	yz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qF+yz))) = uint8(fH)
	qH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qH + qG
	yA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(qH+yA))) = uint8(yB)
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	qJ = 16
	fJ = int32(uint32(qE) >> (uint(qJ-qI) % 32))
	aS = fI + qI - qJ
	goto fk
fl:
	qK = int32(int64(fJ) | int64(fK<<(uint(aS)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(qK)
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qL + qM
	yC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(qL+yC))) = uint8(qK)
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qN + qM
	yD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(qN+yD))) = uint8(yE)
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	yF = int32(uint32(fK&65535) >> (uint(16-qO) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(yF)
	aT = qO - 9
	goto e
fn:
	qS = 138
	qT = 3
	goto fs
fo:
	qQ = 6
	goto fp
fq:
	qR = 3
	goto fr
at:
	yJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	yK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	cK = yK
	rJ = yJ
	goto aG
av:
	q0 = aH + fM<<2
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(q0)+2)))
	yM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	q1 = int32(*(*uint16)(unsafe.Add(a, uint32(q0))))
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	fQ = int32(int64(yM) | int64(q1<<(uint(fP)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(fQ)
	if !(16-fO < fP) {
		cJ = fQ
		a7 = fO + fP
		goto f
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q2 + q3
	yN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(q2+yN))) = uint8(fQ)
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q4 + q3
	yO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(q4+yO))) = uint8(yP)
	q5 = 16
	q6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	q7 = int32(uint32(q1) >> (uint(q5-q6) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(q7)
	cJ = q7
	a7 = fO + q6 - q5
	goto f
aw:
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rb + rc
	yR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rb+yR))) = uint8(fU)
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rd + rc
	yS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(rd+yS))) = uint8(yT)
	re = 16
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	rg = int32(uint32(ra) >> (uint(re-rf) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(rg)
	cG = rg
	ae = fS + rf - re
	goto ax
ay:
	yU = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[110])))
	fV = fM - yU
	fW = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[111])))
	if 16-fW < ae {
		goto fH
	}
	fX = int32(int64(cG) | int64(fV<<(uint(ae)%32)))
	fY = ae + fW
fI:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = fY
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(fX)
	rn = fX
	cH = fY
	goto az
fH:
	rh = int32(int64(cG) | int64(fV<<(uint(ae)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(rh)
	ri = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ri + rj
	yV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ri+yV))) = uint8(rh)
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rk + rj
	yW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(rk+yW))) = uint8(yX)
	rl = 16
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	fX = int32(uint32(fV&65535) >> (uint(rl-rm) % 32))
	fY = rm + fW - rl
	goto fI
aA:
	ro = fZ
	goto aB
aC:
	rs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rs + rt
	yY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rs+yY))) = uint8(f2)
	ru = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ru + rt
	yZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(ru+yZ))) = uint8(y0)
	rv = 16
	rw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	rx = int32(uint32(rr) >> (uint(rv-rw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(rx)
	cI = rx
	af = rw + f1 - rv
	goto aD
aF:
	ry = int32(int64(cI) | int64(f3<<(uint(af)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(ry)
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rz + rA
	y2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rz+y2))) = uint8(ry)
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rB + rA
	y3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(rB+y3))) = uint8(y4)
	rC = 16
	rD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	rE = int32(uint32(f3&65535) >> (uint(rC-rD) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(rE)
	cJ = rE
	a7 = rD + f4 - rC
	goto f
aH:
	rM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rM + rN
	y6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(rM+y6))) = uint8(rL)
	rO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rO + rN
	y7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(rO+y7))) = uint8(y8)
	rP = 16
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	y9 = int32(uint32(rK) >> (uint(rP-rQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(y9)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = rQ + f5 - rP
	goto aI
ae:
	rU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if 9 <= rU {
		goto fJ
	}
	if rU <= 0 {
		goto U
	}
	rY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rY + 1
	zf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	*(*uint8)(unsafe.Add(a, uint32(rY+zf))) = uint8(zg)
U:
	rZ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = uint16(rZ)
	zh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = rZ
	r0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = (zh-r0)&7 + r0
	goto af
fJ:
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rV + rW
	zb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))))
	*(*uint8)(unsafe.Add(a, uint32(rV+zb))) = uint8(zc)
	rX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rX + rW
	zd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(rX+zd))) = uint8(ze)
	goto U
}
func Fn11101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c5, ad, c6, d, q, c7, c8, a9, c9, da, db, R, dc, dd, de, df int32
	var dg, dh, di, dj, ba, dk, e, dl, dm, dn, do, dp, dq, dr, ds, bb int32
	var dt, bc, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, n, C int32
	var dG, dH, bd, be, dI, ae, ar, as, bf, D, bg, dJ, dK, at, bh, dL int32
	var bi, r, f, c, s, E, S, au, F, af, dM, dN, dO, dP, av, dQ int32
	var G, dR, bj, dS, dT, T, bk, dU, dV, dW, dX, dY, U, j, bl, v int32
	var dZ, d0, d1, d2, bm, d3, d4, d5, d6, d7, bn, aw, ag, bo, bp, bq int32
	var ax, ay, d8, br, az, bs, bt, H, d9, ea, eb, ec, bu, ed, aA, ee int32
	var ef, eg, eh, ei, bv, bw, bx, by, aB, ej, bz, I, ek, el, em, en int32
	var bA, eo, bB, ep, eq, bC, er, es, et, bD, bE, bF, bG, bH, eu, w int32
	var bI, bJ, ev, ew, ex, ey, bK, ez, aC, eA, eB, eC, eD, eE, bL, bM int32
	var bN, bO, aD, eF, J, bP, V, bQ, k, bR, x, eG, eH, eI, eJ, bS int32
	var eK, eL, eM, eN, eO, bT, aE, ah, bU, bV, bW, aF, aG, eP, bX, aH int32
	var bY, eQ, l, i, bZ, K, t, L, eR, eS, ai, o, N, eT, aI, eU int32
	var eV, eW, W, b0, b1, eX, eY, eZ, e0, e1, g, b2, b3, aJ, b4, b5 int32
	var e2, X, b6, b7, e3, e4, e5, e6, b8, b9, e7, e8, ca, e9, aK, fa int32
	var cb, aL, cc, fb, fc, cd, ce, fd, fe, aM, cf, aN, aO, cg, y, aP int32
	var aQ, aR, ch, Y, aS, ci, aT, aU, cj, ff, ck, cl, cm, cn, co, aV int32
	var aW, O, aj, ak, al, fg, fh, fi, fj, cp, cq, cr, cs, ct, aX, cu int32
	var cv, cw, cx, P, fk, fl, fm, fn, cy, fo, aY, fp, fq, fr, fs, ft int32
	var cz, cA, cB, cC, aZ, fu, cD, cE, z, a0, cF, am, p, Q, fv, a1 int32
	var fw, fx, fy, Z, cG, cH, fz, fA, fB, fC, fD, h, cI, cJ, a2, cK int32
	var cL, fE, aa, cM, cN, fF, fG, fH, fI, cO, cP, fJ, fK, cQ, fL, a3 int32
	var fM, cR, a4, cS, fN, fO, cT, cU, fP, fQ, a5, A, cV, an, cW, cX int32
	var fR, ab, fS, cY, fT, cZ, fU, fV, fW, a6, c0, ac, fX, c1, c2, c3 int32
	var fY, fZ, ao, ap, aq, a7, f0, f1, f2 int32
	var c4, a8, f3, u, B, f4 int64
	_, _, _ = da, dd, f0
	c5 = l4
	ad = 0
	c6 = m.G0
	d = c6 - 144
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	if q != 0 {
		goto I
	}
J:
	if l1 == 0 {
		goto K
	}
	ba = l2 + 16
	c4 = *(*int64)(unsafe.Add(a, uint32(ba)))
	if c4&-4294967296 == -489626271744 {
		goto L
	}
	dk = m.G0
	e = dk - 16
	m.G0 = e
	a8 = *(*int64)(unsafe.Add(a, uint32(ba)))
	if a8&-4294967296 == -498216206336 {
		goto M
	}
	u = a8
N:
	B = u & -4294967296
	if B != -541165879296 {
		goto O
	}
	m.StepsLeft = b - 1
	dp = Fn1778(m, l0, base.I32_wrap_i64(u), 0)
	a = m.M
	b = m.StepsLeft
	n = dp
b:
	m.G0 = e + 16
	C = n
P:
	if C == 0 {
		goto Q
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if dH&16 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	dI = Fn5955(m, C, l0)
	a = m.M
	b = m.StepsLeft
	ae = dI
S:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ae
	ar = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	if ae != 0 {
		bf = as
		D = ae
		bg = ar
		goto s
	}
	ao = as
	ap = 0
	aq = ar
j:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ao
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a7 != 0 {
		goto T
	}
U:
	m.G0 = d + 144
	m.StepsLeft = b
	return ap
I:
	c7 = 0
	c8 = d + 24
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(c9) <= uint32(a9) {
		goto V
	}
W:
	da = 4
	db = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+4))))
	R = db + a9*40
	dc = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R))), uint32(c5))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R)+4)), uint32(c7))
	dd = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R)+8)), uint32(c8))
	de = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R)+32)), uint32(de))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(R)+24)), uint32(dc))
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	dg = df + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(q)+8)), uint32(dg))
	goto J
V:
	m.StepsLeft = b - 1
	Fn5250(m, q)
	a = m.M
	b = m.StepsLeft
	goto W
s:
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dJ == 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 25954168
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 343597383688
	at = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0 | 1
	bh = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(bh)
	dL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if bi&64 != 0 {
		goto Y
	}
	r = dL
Z:
	f = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bi&1024 != 0 {
		goto aa
	}
	eQ = m.G0
	l = eQ - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	i = d + 28
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	if f == 0 {
		goto k
	}
	bZ = d + 32
	K = ad
	t = ad
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(r+t<<1))))
	if 127 < uint32(L) {
		goto t
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[112]))))
	if eR != 0 {
		z = K
		a0 = t
		goto u
	}
	if l3 == 0 {
		goto t
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l3+L))))
	if eS != 0 {
		z = K
		a0 = t
		goto u
	}
t:
	ai = l + 4
	if uint32(t) <= uint32(K) {
		goto ac
	}
	if K != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(N) <= 1073741822 {
		goto ad
	}
ae:
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn6732(m, eV)
	a = m.M
	b = m.StepsLeft
e:
	aM = 0
v:
	if aM == 0 {
		A = 0
		goto c
	}
	cf = L & 64512
	if cf != 55296 {
		goto af
	}
	aN = 1
	aO = t + aN
	if aO == f {
		A = aN
		goto c
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(r+aO<<1))))
	if cg&64512 != 56320 {
		A = aN
		goto c
	}
	y = L<<10 + cg - 56613888
	aP = aO
ag:
	if 128 <= uint32(y) {
		goto ah
	}
	cs = 1
	ct = y
ai:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ct)
	aX = l
	cu = cs
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv&15)+uint32(_consts[113]))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cv)>>4))+uint32(_consts[113]))))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if fk == 1 {
		goto ak
	}
	fr = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(fr-P) <= 2 {
		goto al
	}
	cz = P
am:
	cA = cz + 3
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cA
	if uint32(cA) < uint32(P) {
		goto an
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cB != 0 {
		goto ao
	}
	cC = 2
ap:
	aZ = P<<1 + cC
	*(*uint16)(unsafe.Add(a, uint32(aZ)+4)) = uint16(cw)
	*(*uint16)(unsafe.Add(a, uint32(aZ)+2)) = uint16(cx)
	fu = 37
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(fu)
aq:
	cD = 1
	cE = cu - cD
	if cE != 0 {
		aX = aX + cD
		cu = cE
		goto aj
	}
	z = aP + 1
	a0 = aP
u:
	cF = a0 + 1
	if uint32(cF) < uint32(f) {
		K = z
		t = cF
		goto ab
	}
	if z == 0 {
		goto k
	}
	am = l + 4
	if uint32(f) <= uint32(z) {
		goto ar
	}
	if z != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	Q = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(Q) <= 1073741822 {
		goto as
	}
at:
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn6732(m, fx)
	a = m.M
	b = m.StepsLeft
g:
	a5 = 0
w:
	if a5 != 0 {
		goto k
	}
	A = 0
c:
	m.G0 = l + 16
	cV = A
au:
	an = 0
	switch cV {
	case 0:
		ac = an
		goto i
	case 1:
		goto av
	default:
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if cW == cX {
		goto aw
	}
	if 1073741823 <= uint32(cW-cX) {
		goto ax
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fU = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if fU == 1 {
		goto ay
	}
	m.StepsLeft = b - 1
	fW = Fn5138(m, d+28, cZ, 0)
	a = m.M
	b = m.StepsLeft
	a6 = fW
az:
	if a6 == 0 {
		ac = an
		goto i
	}
	c0 = a6
aA:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(c0) | -489626271744
	ac = 1
i:
	fX = *(*int32)(unsafe.Add(a, uint32(d)+132))
	switch fX - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
l:
	fY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = fZ
	ap = ac
	aq = fY
	goto j
K:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[2])))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+2112))
	ae = dj
	goto S
L:
	C = base.I32_wrap_i64(c4)
	goto P
aD:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[2])))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+1300))
	n = dF
	goto b
aE:
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	n = 0
	goto b
M:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dl
	m.StepsLeft = b - 1
	dm = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if dm == 0 {
		goto aE
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	do = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	u = f3
	goto N
aF:
	if uint64(u) <= 18446743528248705023 {
		goto aG
	}
	if B <= -493921239041 {
		goto aH
	}
	if B != -493921239040 {
		goto aI
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(u)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	du = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = du
	m.StepsLeft = b - 1
	dv = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	n = dv
	goto b
O:
	if B != -489626271744 {
		goto aF
	}
	n = base.I32_wrap_i64(u)
	goto b
aG:
	m.StepsLeft = b - 1
	dq = Fn1790(m, l0, base.F64_reinterpret_i64(u), 10)
	a = m.M
	b = m.StepsLeft
	n = dq
	goto b
x:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[2])))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+2112))
	n = dA
	goto b
aH:
	if B == -532575944704 {
		goto aD
	}
	if B != -515396075520 {
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[2])))
	if base.I32_wrap_i64(u) != 0 {
		goto aJ
	}
	bb = 544
aK:
	dt = *(*int32)(unsafe.Add(a, uint32(ds+bb)))
	n = dt
	goto b
aJ:
	bb = 1876
	goto aK
aI:
	if B != -485331304448 {
		goto x
	}
	bc = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, bc)
	a = m.M
	b = m.StepsLeft
	n = bc
	goto b
Q:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 12
	ao = dG
	ap = 0
	aq = l0 + 24
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	bd = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = be
	bf = be
	D = C
	bg = bd
	goto s
X:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f4 = int64(*(*uint32)(unsafe.Add(a, uint32(dK)+uint32(_consts[45]))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = f4 | -489626271744
	ao = bf
	ap = 1
	aq = bg
	goto j
Y:
	r = D + bh
	goto Z
aa:
	c = d + 28
	if f == 0 {
		goto m
	}
	s = d + 32
	E = ad
	S = ad
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = S + r
	F = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	af = base.I32_extend8_s(F)
	dM = base.B2i32(af < 0)
	if af < 0 {
		goto y
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[112]))))
	if dN != 0 {
		J = E
		goto n
	}
	if l3 == 0 {
		goto y
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l3+F))))
	if dO != 0 {
		J = E
		goto n
	}
y:
	if uint32(S) <= uint32(E) {
		goto z
	}
	if E != 0 {
		goto h
	}
	if base.B2i32(1073741822 < uint32(f)) == 0 {
		goto aM
	}
aN:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 0 {
		goto aO
	}
a:
	bY = 0
aP:
	cV = bY
	goto au
o:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bY = 2
	goto aP
aQ:
	if base.B2i32(J == 0)|base.B2i32(uint32(f) <= uint32(J)) != 0 {
		goto m
	}
	V = J + r
	bQ = f + r
	k = bQ - V
	bR = d + 32
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if eG == 1 {
		goto aR
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eM-x) < uint32(k) {
		goto aS
	}
	bT = x
aT:
	aE = bT + k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	if uint32(aE) < uint32(x) {
		goto aU
	}
	if V != 0 {
		goto aV
	}
	ah = 1
aW:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bU != 0 {
		goto aX
	}
	bV = 2
aY:
	bW = x<<1 + bV
	if uint32(k) <= 15 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn315(m, ah, k, bW, aE-x)
	a = m.M
	b = m.StepsLeft
p:
	aH = 1
A:
	if aH != 0 {
		goto m
	}
	goto a
n:
	bP = S + 1
	if f != bP {
		E = J
		S = bP
		goto aL
	}
	goto aQ
z:
	if dM == 0 {
		goto a0
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>6))+uint32(_consts[113]))))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ek == 1 {
		goto a1
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(er-I) <= 2 {
		goto a2
	}
	bD = I
a3:
	bE = bD + 3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bE
	if uint32(bE) < uint32(I) {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bF != 0 {
		goto a4
	}
	bG = 2
a5:
	bH = I<<1 + bG
	*(*uint16)(unsafe.Add(a, uint32(bH)+4)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(bH))) = 4390949
	eu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = eu
a6:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(af&15)+uint32(_consts[113]))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af&176)>>4))+uint32(_consts[113]))))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if ev == 1 {
		goto a7
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eC-w) <= 2 {
		goto a8
	}
	bL = w
a9:
	bM = bL + 3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bM
	if uint32(bM) < uint32(w) {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bN != 0 {
		goto ba
	}
	bO = 2
bb:
	aD = w<<1 + bO
	*(*uint16)(unsafe.Add(a, uint32(aD)+4)) = uint16(bI)
	*(*uint16)(unsafe.Add(a, uint32(aD)+2)) = uint16(bJ)
	eF = 37
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(eF)
q:
	J = S + 1
	goto n
h:
	U = E + r
	j = au - U
	bl = d + 32
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if dZ == 1 {
		goto bc
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d5-v) < uint32(j) {
		goto bd
	}
	bn = v
be:
	aw = bn + j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	if uint32(aw) < uint32(v) {
		goto bf
	}
	if U != 0 {
		goto bg
	}
	ag = 1
bh:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bo != 0 {
		goto bi
	}
	bp = 2
bj:
	bq = v<<1 + bp
	if uint32(j) <= 15 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn315(m, ag, j, bq, aw-v)
	a = m.M
	b = m.StepsLeft
r:
	az = 1
B:
	if az != 0 {
		goto z
	}
	goto a
bl:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(dT) < uint32(f) {
		goto bm
	}
bn:
	if uint32(av) < uint32(f) {
		goto bo
	}
	T = av
bp:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if dU == 1 {
		goto bq
	}
	if uint32(T) <= uint32(bk) {
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	dY = Fn1106(m, s, T-dX)
	a = m.M
	b = m.StepsLeft
	if dY != 0 {
		goto h
	}
	goto a
aM:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	av = f + dP
	dQ = base.B2i32(uint32(av) < uint32(f))
	if dQ == 0 {
		goto bl
	}
	goto aN
aO:
	dR = *(*int32)(unsafe.Add(a, uint32(G)+160))
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(G)+160)) = dR + bj
	m.StepsLeft = b - 1
	Fn1069(m, G, 129, 0)
	a = m.M
	b = m.StepsLeft
	dS = *(*int32)(unsafe.Add(a, uint32(G)+160))
	*(*int32)(unsafe.Add(a, uint32(G)+160)) = dS - bj
	goto a
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	goto bn
bo:
	T = 0
	goto bp
bq:
	if uint32(T) <= uint32(bk) {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	dW = Fn1105(m, s, T-dV)
	a = m.M
	b = m.StepsLeft
	if dW != 0 {
		goto h
	}
	goto a
bf:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d0) < uint32(j+v) {
		goto br
	}
	bm = v
bs:
	if j != 0 {
		goto bt
	}
bu:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d4 + j
	goto r
br:
	m.StepsLeft = b - 1
	d1 = Fn1105(m, bl, j)
	a = m.M
	b = m.StepsLeft
	if d1 != 0 {
		d2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
		bm = d2
		goto bs
	}
	az = 0
	goto B
bt:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, d3+bm, U, j)
	goto bu
bd:
	m.StepsLeft = b - 1
	d6 = Fn1106(m, bl, j)
	a = m.M
	b = m.StepsLeft
	if d6 != 0 {
		d7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
		bn = d7
		goto be
	}
	az = 0
	goto B
bg:
	ag = U
	goto bh
bi:
	bp = bo
	goto bj
bk:
	if U == au {
		goto r
	}
	ax = bq
	ay = ag
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(d8)
	br = ay + 1
	if uint32(br) < uint32(j+ag) {
		ax = ax + 2
		ay = br
		goto bv
	}
	goto r
a0:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(F&15)+uint32(_consts[113]))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>4))+uint32(_consts[113]))))
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if d9 == 1 {
		goto bw
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eg-H) <= 2 {
		goto bx
	}
	bv = H
by:
	bw = bv + 3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw
	if uint32(bw) < uint32(H) {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bx != 0 {
		goto bz
	}
	by = 2
bA:
	aB = H<<1 + by
	*(*uint16)(unsafe.Add(a, uint32(aB)+4)) = uint16(bs)
	*(*uint16)(unsafe.Add(a, uint32(aB)+2)) = uint16(bt)
	ej = 37
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(ej)
	goto q
bw:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ea) < uint32(H+3) {
		goto bB
	}
	bu = H
bC:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = bu + ed
	*(*uint8)(unsafe.Add(a, uint32(aA)+2)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(aA)+1)) = uint8(bt)
	ee = 37
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ee)
	ef = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ef + 3
	goto q
bB:
	m.StepsLeft = b - 1
	eb = Fn1105(m, s, 3)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = ec
	goto bC
bx:
	m.StepsLeft = b - 1
	eh = Fn1106(m, s, 3)
	a = m.M
	b = m.StepsLeft
	if eh == 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = ei
	goto by
bz:
	by = bx
	goto bA
a1:
	el = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(el) < uint32(I+3) {
		goto bD
	}
	bA = I
bE:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = bA + eo
	*(*uint8)(unsafe.Add(a, uint32(bB)+2)) = uint8(bz)
	ep = 17189
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bC = eq + 3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bC
	w = bC
	goto a6
bD:
	m.StepsLeft = b - 1
	em = Fn1105(m, s, 3)
	a = m.M
	b = m.StepsLeft
	if em == 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = en
	goto bE
a2:
	m.StepsLeft = b - 1
	es = Fn1106(m, s, 3)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bD = et
	goto a3
a4:
	bG = bF
	goto a5
a7:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ew) < uint32(w+3) {
		goto bF
	}
	bK = w
bG:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = bK + ez
	*(*uint8)(unsafe.Add(a, uint32(aC)+2)) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(aC)+1)) = uint8(bJ)
	eA = 37
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eB + 3
	goto q
bF:
	m.StepsLeft = b - 1
	ex = Fn1105(m, s, 3)
	a = m.M
	b = m.StepsLeft
	if ex == 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bK = ey
	goto bG
a8:
	m.StepsLeft = b - 1
	eD = Fn1106(m, s, 3)
	a = m.M
	b = m.StepsLeft
	if eD == 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bL = eE
	goto a9
ba:
	bO = bN
	goto bb
aU:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(eH) < uint32(k+x) {
		goto bH
	}
	bS = x
bI:
	if k != 0 {
		goto bJ
	}
bK:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eL + k
	goto p
bH:
	m.StepsLeft = b - 1
	eI = Fn1105(m, bR, k)
	a = m.M
	b = m.StepsLeft
	if eI != 0 {
		eJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
		bS = eJ
		goto bI
	}
	aH = 0
	goto A
bJ:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, eK+bS, V, k)
	goto bK
aS:
	m.StepsLeft = b - 1
	eN = Fn1106(m, bR, k)
	a = m.M
	b = m.StepsLeft
	if eN != 0 {
		eO = *(*int32)(unsafe.Add(a, uint32(c)+16))
		bT = eO
		goto aT
	}
	aH = 0
	goto A
aV:
	ah = V
	goto aW
aX:
	bV = bU
	goto aY
aZ:
	if V == bQ {
		goto p
	}
	aF = bW
	aG = ah
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(eP)
	bX = aG + 1
	if uint32(bX) < uint32(k+ah) {
		aF = aF + 2
		aG = bX
		goto bL
	}
	goto p
C:
	A = 0
	goto c
an:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
k:
	A = 2
	goto c
ac:
	aM = 1
	goto v
d:
	g = *(*int32)(unsafe.Add(a, uint32(ai)))
	b2 = g + 4
	b3 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aJ = 1
	b4 = b3 + t<<(uint(aJ)%32)
	b5 = b3 + K<<(uint(aJ)%32)
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if e2 != aJ {
		aK = b5
		goto D
	}
	X = b5
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if uint32(b6) <= 255 {
		goto bN
	}
	m.StepsLeft = b - 1
	e9 = Fn5134(m, g)
	a = m.M
	b = m.StepsLeft
	if e9 != 0 {
		aK = X
		goto D
	}
	goto e
bO:
	eW = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if uint32(eW) < uint32(N) {
		goto bP
	}
bQ:
	if uint32(aI) < uint32(N) {
		goto bR
	}
	W = aI
bS:
	b0 = o + 4
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if eX == 1 {
		goto bT
	}
	if uint32(W) <= uint32(b1) {
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	e1 = Fn1106(m, b0, W-e0)
	a = m.M
	b = m.StepsLeft
	if e1 != 0 {
		goto d
	}
	goto e
ad:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+112)))
	aI = N + eT
	eU = base.B2i32(uint32(aI) < uint32(N))
	if eU == 0 {
		goto bO
	}
	goto ae
bP:
	*(*int32)(unsafe.Add(a, uint32(o)+108)) = N
	goto bQ
bR:
	W = 0
	goto bS
bT:
	if uint32(W) <= uint32(b1) {
		goto d
	}
	eY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	eZ = Fn1105(m, b0, W-eY)
	a = m.M
	b = m.StepsLeft
	if eZ != 0 {
		goto d
	}
	goto e
E:
	aM = 1
	goto v
D:
	fa = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cb = b4 - aK
	aL = int32(uint32(cb) >> 1)
	cc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(fa) < uint32(aL+cc) {
		goto bU
	}
	cd = cc
bV:
	ce = cb & -2
	if ce != 0 {
		goto bW
	}
bX:
	fe = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fe + aL
	goto E
bN:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if b7 == e3 {
		goto bY
	}
	b8 = b6
	b9 = b7
bZ:
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(b9+e7))) = uint8(b8)
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e8 + 1
	ca = X + 2
	if uint32(ca) < uint32(b4) {
		X = ca
		goto bM
	}
	goto E
bY:
	m.StepsLeft = b - 1
	e4 = Fn1105(m, b2, 1)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		goto e
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b8 = e5
	b9 = e6
	goto bZ
bU:
	m.StepsLeft = b - 1
	fb = Fn1106(m, b2, aL)
	a = m.M
	b = m.StepsLeft
	if fb == 0 {
		goto e
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cd = fc
	goto bV
bW:
	fd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	base.MemoryCopy(m, fd+cd<<1, aK, ce)
	goto bX
af:
	if cf != 56320 {
		y = L
		aP = t
		goto ag
	}
	A = 1
	goto c
ah:
	if uint32(y) < 2048 {
		goto b0
	}
	aQ = int32(uint32(y) >> 11)
	aR = 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = aR + 1
	if base.B2i32(uint32(aQ) < 32) == 0 {
		aQ = int32(uint32(aQ) >> 5)
		aR = ch
		goto b1
	}
	Y = ch
	aS = aR + 2
b2:
	ci = Y & 3
	if ci == 0 {
		goto b3
	}
	aT = Y
	aU = y
	cj = ci
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = aU&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aT+l))) = uint8(ff)
	ck = 1
	cl = aT - ck
	cm = int32(uint32(aU) >> 6)
	cn = cj - ck
	if cn != 0 {
		aT = cl
		aU = cm
		cj = cn
		goto b4
	}
	co = cl
	aV = cm
b5:
	if 4 <= uint32(Y) {
		goto b6
	}
	cr = aV
b7:
	cs = aS
	ct = int32(int64(cr) + int64(int32(-1)<<(uint(8-aS)%32)))
	goto ai
b0:
	Y = 1
	aS = 2
	goto b2
b3:
	co = Y
	aV = y
	goto b5
b6:
	aW = co
	O = aV
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = aW + (l - 3)
	ak = 63
	al = 128
	fg = O&ak | al
	*(*uint8)(unsafe.Add(a, uint32(aj+3))) = uint8(fg)
	fh = int32(uint32(O)>>6)&ak | al
	*(*uint8)(unsafe.Add(a, uint32(aj+2))) = uint8(fh)
	fi = int32(uint32(O)>>12)&ak | al
	*(*uint8)(unsafe.Add(a, uint32(aj+1))) = uint8(fi)
	fj = int32(uint32(O)>>18)&ak | al
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(fj)
	cp = int32(uint32(O) >> 24)
	cq = aW - 4
	if cq != 0 {
		aW = cq
		O = cp
		goto b8
	}
	cr = cp
	goto b7
ak:
	fl = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(fl) < uint32(P+3) {
		goto b9
	}
	cy = P
ca:
	fo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aY = cy + fo
	*(*uint8)(unsafe.Add(a, uint32(aY)+2)) = uint8(cw)
	*(*uint8)(unsafe.Add(a, uint32(aY)+1)) = uint8(cx)
	fp = 37
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(fp)
	fq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = fq + 3
	goto aq
b9:
	m.StepsLeft = b - 1
	fm = Fn1105(m, bZ, 3)
	a = m.M
	b = m.StepsLeft
	if fm == 0 {
		goto C
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cy = fn
	goto ca
al:
	m.StepsLeft = b - 1
	fs = Fn1106(m, bZ, 3)
	a = m.M
	b = m.StepsLeft
	if fs == 0 {
		goto C
	}
	ft = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cz = ft
	goto am
ao:
	cC = cB
	goto ap
ar:
	a5 = 1
	goto w
f:
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	cI = h + 4
	cJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	a2 = 1
	cK = cJ + f<<(uint(a2)%32)
	cL = cJ + z<<(uint(a2)%32)
	fE = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if fE != a2 {
		a3 = cL
		goto F
	}
	aa = cL
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if uint32(cM) <= 255 {
		goto cc
	}
	m.StepsLeft = b - 1
	fL = Fn5134(m, h)
	a = m.M
	b = m.StepsLeft
	if fL != 0 {
		a3 = aa
		goto F
	}
	goto g
cd:
	fy = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if uint32(fy) < uint32(Q) {
		goto ce
	}
cf:
	if uint32(a1) < uint32(Q) {
		goto cg
	}
	Z = a1
ch:
	cG = p + 4
	cH = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if fz == 1 {
		goto ci
	}
	if uint32(Z) <= uint32(cH) {
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	fD = Fn1106(m, cG, Z-fC)
	a = m.M
	b = m.StepsLeft
	if fD != 0 {
		goto f
	}
	goto g
as:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+112)))
	a1 = Q + fv
	fw = base.B2i32(uint32(a1) < uint32(Q))
	if fw == 0 {
		goto cd
	}
	goto at
ce:
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = Q
	goto cf
cg:
	Z = 0
	goto ch
ci:
	if uint32(Z) <= uint32(cH) {
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	fB = Fn1105(m, cG, Z-fA)
	a = m.M
	b = m.StepsLeft
	if fB != 0 {
		goto f
	}
	goto g
G:
	a5 = 1
	goto w
F:
	fM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cR = cK - a3
	a4 = int32(uint32(cR) >> 1)
	cS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(fM) < uint32(a4+cS) {
		goto cj
	}
	cT = cS
ck:
	cU = cR & -2
	if cU != 0 {
		goto cl
	}
cm:
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fQ + a4
	goto G
cc:
	cN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cN == fF {
		goto cn
	}
	cO = cM
	cP = cN
co:
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(cP+fJ))) = uint8(cO)
	fK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fK + 1
	cQ = aa + 2
	if uint32(cQ) < uint32(cK) {
		aa = cQ
		goto cb
	}
	goto G
cn:
	m.StepsLeft = b - 1
	fG = Fn1105(m, cI, 1)
	a = m.M
	b = m.StepsLeft
	if fG == 0 {
		goto g
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cO = fH
	cP = fI
	goto co
cj:
	m.StepsLeft = b - 1
	fN = Fn1106(m, cI, a4)
	a = m.M
	b = m.StepsLeft
	if fN == 0 {
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cT = fO
	goto ck
cl:
	fP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, fP+cT<<1, a3, cU)
	goto cm
av:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 105, 0, 1)
	a = m.M
	b = m.StepsLeft
	ac = an
	goto i
aw:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c0 = fR
	goto aA
ax:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(ab)+160))
	cY = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+160)) = fS + cY
	m.StepsLeft = b - 1
	Fn11038(m, ab, 129, 0, cY)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(ab)+160))
	*(*int32)(unsafe.Add(a, uint32(ab)+160)) = fT - 1
	ac = an
	goto i
ay:
	m.StepsLeft = b - 1
	fV = Fn5137(m, d+28, cZ, 0)
	a = m.M
	b = m.StepsLeft
	a6 = fV
	goto az
H:
	m.StepsLeft = b - 1
	Fn1062(m, c3)
	a = m.M
	b = m.StepsLeft
	goto l
aC:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if c2 == at {
		goto l
	}
	c3 = c2
	goto H
aB:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if c1 != at {
		c3 = c1
		goto H
	}
	goto l
T:
	f0 = 8
	f1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)+8))))
	f2 = f1 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a7)+8)), uint32(f2))
	goto U
}
