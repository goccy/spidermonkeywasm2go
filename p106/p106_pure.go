//go:build !arm64 && !amd64

package p106

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p105"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn90(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, aq, ck, Z, cl, ar, cm, n, o, cn, aN, aO, co, cp, cq int32
	var aP, cr, aa, cs, as, ct, p, q, cu, aQ, aR, cv, cw, cx, at, cy int32
	var ab, cz, au, cA, r, s, cB, aS, aT, cC, cD, cE, av, cF, bx, aU int32
	var cG, aV, cH, ac, cI, aw, cJ, t, u, cK, aW, aX, cL, cM, cN, cO int32
	var ad, cP, ax, cQ, v, w, cR, aY, aZ, cS, cT, cU, a0, cV, ae, cW int32
	var ay, cX, x, y, cY, a1, a2, cZ, c0, c1, c2, f, c3, az, a3, c4 int32
	var a4, c5, af, c6, aA, c7, z, A, c8, a5, a6, c9, da, db, dc, ag int32
	var dd, aB, de, by, df, bz, a7, a8, V, dg, dh, di, dj, dk, dl, dm int32
	var bA, bB, dn, do, bC, a9, dp, ah, dq, aC, dr, B, C, ds, ba, bb int32
	var dt, du, dv, dw, dx, dy, dz, bc, dA, ai, dB, aD, dC, D, E, dD int32
	var bd, be, dE, dF, dG, bf, dH, dI, g, dJ, dK, dL, dM, dN, aE, dO int32
	var aj, dP, aF, dQ, F, G, dR, bg, bh, dS, dT, dU, d, dV, H, dW int32
	var dX, I, ak, dY, bD, bE, bF, dZ, bG, bH, bI, d0, bJ, bK, bL, bM int32
	var d1, d2, bN, j, bO, bP, bQ, bi, d3, d4, aG, d5, bR, d6, bS, d7 int32
	var d8, bj, d9, al, ea, aH, eb, J, K, ec, bk, bl, ed, ee, ef, eg int32
	var eh, aI, ei, am, ej, aJ, ek, L, N, el, bm, bn, em, en, eo, e int32
	var ep, eq, bT, W, k, er, es, et, O, eu, ev, P, an, ew, bU, bV int32
	var bW, ex, bX, bY, bZ, ey, b0, b1, b2, b3, ez, eA, b4, l, b5, b6 int32
	var b7, bo, eB, eC, aK, eD, b8, eE, b9, eF, eG, bp, eH, ao, eI, aL int32
	var eJ, Q, R, eK, bq, br, eL, eM, eN, bs, eO, ap, eP, aM, eQ, S int32
	var T, eR, bt, bu, eS, eT, eU int32
	var h, ca, cb, eV, U, cc, cd, bv, ce, cf, eW, X, cg, ch, bw, ci int64
	var cj int64
	var Y float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cl, cs, cz, cG, cI, cP, cW, c4, c6, de, dg, dh, di, dj, dk, dl
	_, _, _, _, _, _, _, _, _, _, _, _ = dm, dn, do, dq, dB, dP, d5, ea, ej, eD, eI, eP
	i = m.G0
	c = i + -64
	m.G0 = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	ca = h & -4294967296
	if ca == -515396075520 {
		goto r
	}
	if uint64(h) <= 18446743536838639615 {
		goto s
	}
	cb = int64(uint64(h+532575944704) >> 32)
	if 11 < uint64(cb) {
		goto c
	}
	switch base.I32_wrap_i64(cb) - 1 {
	case 0, 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto t
	case 8, 10:
		goto u
	case 9:
		goto v
	default:
	}
	bc = 8393535
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	dB = base.B2i32(ai < 0)
	if ai < 0 {
		goto w
	}
	aD = 10
x:
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ai < 0 {
		goto y
	}
	D = ai
z:
	m.StepsLeft = b - 1
	E = Fn1018(m, bc)
	a = m.M
	b = m.StepsLeft
	if uint32(aD-D) < uint32(E) {
		goto A
	}
	if E != 0 {
		goto B
	}
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
r:
	if base.I32_wrap_i64(h) != 0 {
		goto C
	}
	aq = 8389358
D:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	cl = base.B2i32(Z < 0)
	if Z < 0 {
		goto E
	}
	ar = 10
F:
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Z < 0 {
		goto G
	}
	n = Z
H:
	m.StepsLeft = b - 1
	o = Fn1018(m, aq)
	a = m.M
	b = m.StepsLeft
	if uint32(ar-n) < uint32(o) {
		goto I
	}
	if o != 0 {
		goto J
	}
d:
	goto a
C:
	aq = 8389336
	goto D
E:
	ar = ck&2147483647 - 1
	goto F
G:
	n = cm
	goto H
I:
	m.StepsLeft = b - 1
	Fn613(m, l2, ar, o+n-ar, n, n, o, aq)
	a = m.M
	b = m.StepsLeft
	goto d
J:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z < 0 {
		goto K
	}
	aN = l2
L:
	if o != 0 {
		goto M
	}
N:
	aO = o + n
	co = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if co < 0 {
		goto O
	}
	cp = aO & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(cp)
P:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+aN))) = uint8(cq)
	goto d
K:
	aN = cn
	goto L
M:
	base.MemoryCopy(m, aN+n, aq, o)
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aO
	goto P
s:
	if uint64(h) < 18446743528248705024 {
		goto Q
	}
	Y = base.F64_convert_i32_s(base.I32_wrap_i64(h))
R:
	if base.F64_ne(Y, Y) != 0 {
		goto S
	}
	if base.F64_eq(base.F64_abs(Y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = Y
	av = i + -32
	cF = m.G0
	bx = 16
	aU = cF - bx
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = c
	m.StepsLeft = b - 1
	cG = Fn996(m, av, 32, 8497240, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aU + bx
	aV = 8573366
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	cI = base.B2i32(ac < 0)
	if ac < 0 {
		goto U
	}
	aw = 10
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ac < 0 {
		goto W
	}
	t = ac
X:
	m.StepsLeft = b - 1
	u = Fn1018(m, aV)
	a = m.M
	b = m.StepsLeft
	if uint32(aw-t) < uint32(u) {
		goto Y
	}
	if u != 0 {
		goto Z
	}
e:
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	cP = base.B2i32(ad < 0)
	if ad < 0 {
		goto aa
	}
	ax = 10
ab:
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ad < 0 {
		goto ac
	}
	v = ad
ad:
	m.StepsLeft = b - 1
	w = Fn1018(m, av)
	a = m.M
	b = m.StepsLeft
	if uint32(ax-v) < uint32(w) {
		goto ae
	}
	if w != 0 {
		goto af
	}
f:
	a0 = 8393935
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	cW = base.B2i32(ae < 0)
	if ae < 0 {
		goto ag
	}
	ay = 10
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ae < 0 {
		goto ai
	}
	x = ae
aj:
	m.StepsLeft = b - 1
	y = Fn1018(m, a0)
	a = m.M
	b = m.StepsLeft
	if uint32(ay-x) < uint32(y) {
		goto ak
	}
	if y != 0 {
		goto al
	}
g:
	goto a
Q:
	Y = base.F64_reinterpret_i64(h)
	goto R
S:
	aP = 8393806
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	cs = base.B2i32(aa < 0)
	if aa < 0 {
		goto am
	}
	as = 10
an:
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aa < 0 {
		goto ao
	}
	p = aa
ap:
	m.StepsLeft = b - 1
	q = Fn1018(m, aP)
	a = m.M
	b = m.StepsLeft
	if uint32(as-p) < uint32(q) {
		goto aq
	}
	if q != 0 {
		goto ar
	}
h:
	goto a
am:
	as = cr&2147483647 - 1
	goto an
ao:
	p = ct
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn613(m, l2, as, q+p-as, p, p, q, aP)
	a = m.M
	b = m.StepsLeft
	goto h
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aa < 0 {
		goto as
	}
	aQ = l2
at:
	if q != 0 {
		goto au
	}
av:
	aR = q + p
	cv = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if cv < 0 {
		goto aw
	}
	cw = aR & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(cw)
ax:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+aQ))) = uint8(cx)
	goto h
as:
	aQ = cu
	goto at
au:
	base.MemoryCopy(m, aQ+p, aP, q)
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aR
	goto ax
T:
	if base.F64_gt(Y, float64(0)) != 0 {
		goto ay
	}
	at = 8393320
az:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	cz = base.B2i32(ab < 0)
	if ab < 0 {
		goto aA
	}
	au = 10
aB:
	cA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ab < 0 {
		goto aC
	}
	r = ab
aD:
	m.StepsLeft = b - 1
	s = Fn1018(m, at)
	a = m.M
	b = m.StepsLeft
	if uint32(au-r) < uint32(s) {
		goto aE
	}
	if s != 0 {
		goto aF
	}
i:
	goto a
ay:
	at = 8393351
	goto az
aA:
	au = cy&2147483647 - 1
	goto aB
aC:
	r = cA
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn613(m, l2, au, s+r-au, r, r, s, at)
	a = m.M
	b = m.StepsLeft
	goto i
aF:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab < 0 {
		goto aG
	}
	aS = l2
aH:
	if s != 0 {
		goto aI
	}
aJ:
	aT = s + r
	cC = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if cC < 0 {
		goto aK
	}
	cD = aT & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(cD)
aL:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(aT+aS))) = uint8(cE)
	goto i
aG:
	aS = cB
	goto aH
aI:
	base.MemoryCopy(m, aS+r, at, s)
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aT
	goto aL
U:
	aw = cH&2147483647 - 1
	goto V
W:
	t = cJ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn613(m, l2, aw, u+t-aw, t, t, u, aV)
	a = m.M
	b = m.StepsLeft
	goto e
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac < 0 {
		goto aM
	}
	aW = l2
aN:
	if u != 0 {
		goto aO
	}
aP:
	aX = u + t
	cL = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if cL < 0 {
		goto aQ
	}
	cM = aX & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(cM)
aR:
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+aW))) = uint8(cN)
	goto e
aM:
	aW = cK
	goto aN
aO:
	base.MemoryCopy(m, aW+t, aV, u)
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aX
	goto aR
aa:
	ax = cO&2147483647 - 1
	goto ab
ac:
	v = cQ
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn613(m, l2, ax, w+v-ax, v, v, w, av)
	a = m.M
	b = m.StepsLeft
	goto f
af:
	cR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad < 0 {
		goto aS
	}
	aY = l2
aT:
	if w != 0 {
		goto aU
	}
aV:
	aZ = w + v
	cS = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if cS < 0 {
		goto aW
	}
	cT = aZ & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(cT)
aX:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+aY))) = uint8(cU)
	goto f
aS:
	aY = cR
	goto aT
aU:
	base.MemoryCopy(m, aY+v, av, w)
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aZ
	goto aX
ag:
	ay = cV&2147483647 - 1
	goto ah
ai:
	x = cX
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn613(m, l2, ay, y+x-ay, x, x, y, a0)
	a = m.M
	b = m.StepsLeft
	goto g
al:
	cY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae < 0 {
		goto aY
	}
	a1 = l2
aZ:
	if y != 0 {
		goto a0
	}
a1:
	a2 = y + x
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if cZ < 0 {
		goto a2
	}
	c0 = a2 & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(c0)
a3:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a2+a1))) = uint8(c1)
	goto g
aY:
	a1 = cY
	goto aZ
a0:
	base.MemoryCopy(m, a1+x, a0, y)
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a2
	goto a3
c:
	bs = 8393788
	eO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	eP = base.B2i32(ap < 0)
	if ap < 0 {
		goto a4
	}
	aM = 10
a5:
	eQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ap < 0 {
		goto a6
	}
	S = ap
a7:
	m.StepsLeft = b - 1
	T = Fn1018(m, bs)
	a = m.M
	b = m.StepsLeft
	if uint32(aM-S) < uint32(T) {
		goto a8
	}
	if T != 0 {
		goto a9
	}
j:
	goto a
u:
	if ca == -485331304448 {
		goto ba
	}
	aI = 8573409
bb:
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	ej = base.B2i32(am < 0)
	if am < 0 {
		goto bc
	}
	aJ = 10
bd:
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if am < 0 {
		goto be
	}
	L = am
bf:
	m.StepsLeft = b - 1
	N = Fn1018(m, aI)
	a = m.M
	b = m.StepsLeft
	if uint32(aJ-L) < uint32(N) {
		goto bg
	}
	if N != 0 {
		goto bh
	}
k:
	e = i + -32
	ep = 0
	eq = m.G0
	bT = 16
	W = eq - bT
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l1
	m.StepsLeft = b - 1
	k = Fn10869(m, 24)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(ep)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k))) = k
	er = *(*int32)(unsafe.Add(a, uint32(W+12)))
	eW = *(*int64)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = eW
	es = *(*int32)(unsafe.Add(a, uint32(W+8)))
	m.StepsLeft = b - 1
	Fn3711(m, es, 13, k)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + bT
	X = base.I64_extend_i32_u(k)
	et = m.G0
	O = et - 32
	m.G0 = O
	if uint64(X) <= 4294967295 {
		goto bi
	}
	if 10000000000 <= uint64(X) {
		goto bj
	}
	bw = X
	P = O
bk:
	ci = 100000000
	cj = base.I64_div_u_s(bw, ci)
	an = 1
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cj)<<(uint(an)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(ew)
	bU = base.I32_wrap_i64(bw - cj*ci)
	bV = 1000000
	bW = base.I32_div_u_s(bU, bV)
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<(uint(an)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(ex)
	bX = bU - bW*bV
	bY = 10000
	bZ = base.I32_div_u_s(bX, bY)
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<(uint(an)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(ey)
	b0 = bX - bZ*bY
	b1 = 65535
	b2 = 100
	b3 = base.I32_div_u_s(b0&b1, b2)
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(b3<<(uint(an)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(P)+6)) = uint16(ez)
	eA = int32(*(*uint16)(unsafe.Add(a, uint32((b0-b3*b2)&b1<<(uint(an)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(P)+8)) = uint16(eA)
	b4 = P + 10
bl:
	l = b4 - O
	if uint32(l) < 2147483639 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 12
	bf = base.I32_wrap_i64(h)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bf
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + -32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dH
	dI = m.G0
	g = dI - 16
	m.G0 = g
	if bf != 0 {
		goto bn
	}
	U = 0
bo:
	m.G0 = g + 16
	dM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	dN = Fn6421(m, dM)
	a = m.M
	b = m.StepsLeft
	if dN != 0 {
		goto bp
	}
	aE = 8573428
bq:
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	dP = base.B2i32(aj < 0)
	if aj < 0 {
		goto br
	}
	aF = 10
bs:
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aj < 0 {
		goto bt
	}
	F = aj
bu:
	m.StepsLeft = b - 1
	G = Fn1018(m, aE)
	a = m.M
	b = m.StepsLeft
	if uint32(aF-F) < uint32(G) {
		goto bv
	}
	if G != 0 {
		goto bw
	}
l:
	d = i + -44
	dV = m.G0
	H = dV - 32
	m.G0 = H
	if uint64(U) <= 4294967295 {
		goto bx
	}
	if 10000000000 <= uint64(U) {
		goto by
	}
	bv = U
	I = H
bz:
	ce = 100000000
	cf = base.I64_div_u_s(bv, ce)
	ak = 1
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(cf)<<(uint(ak)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(dY)
	bD = base.I32_wrap_i64(bv - cf*ce)
	bE = 1000000
	bF = base.I32_div_u_s(bD, bE)
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<(uint(ak)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(dZ)
	bG = bD - bF*bE
	bH = 10000
	bI = base.I32_div_u_s(bG, bH)
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<(uint(ak)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(d0)
	bJ = bG - bI*bH
	bK = 65535
	bL = 100
	bM = base.I32_div_u_s(bJ&bK, bL)
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<(uint(ak)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(d1)
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32((bJ-bM*bL)&bK<<(uint(ak)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(I)+8)) = uint16(d2)
	bN = I + 10
bA:
	j = bN - H
	if uint32(j) < 2147483639 {
		goto bB
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(h)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 24
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i + -32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c2
	f = i + -44
	c3 = m.G0
	az = c3 - 16
	m.G0 = az
	m.StepsLeft = b - 1
	a3 = Fn1103(m, l0, i+-24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = a3
	if a3 == 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	c4 = Fn40(m, f, a3)
	a = m.M
	b = m.StepsLeft
bD:
	m.StepsLeft = b - 1
	Fn159(m, az+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + 16
	a4 = 8627954
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	c6 = base.B2i32(af < 0)
	if af < 0 {
		goto bE
	}
	aA = 10
bF:
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if af < 0 {
		goto bG
	}
	z = af
bH:
	m.StepsLeft = b - 1
	A = Fn1018(m, a4)
	a = m.M
	b = m.StepsLeft
	if uint32(aA-z) < uint32(A) {
		goto bI
	}
	if A != 0 {
		goto bJ
	}
m:
	dc = m.G0
	ag = dc - 16
	m.G0 = ag
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	de = base.B2i32(aB < 0)
	if aB < 0 {
		goto bK
	}
	by = aB
bL:
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	if aB < 0 {
		goto bM
	}
	bz = f
bN:
	a7 = bz
	a8 = by
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 != 0 {
		goto bP
	}
	m.G0 = ag + 16
	a9 = 8393828
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	dq = base.B2i32(ah < 0)
	if ah < 0 {
		goto bQ
	}
	aC = 10
bR:
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ah < 0 {
		goto bS
	}
	B = ah
bT:
	m.StepsLeft = b - 1
	C = Fn1018(m, a9)
	a = m.M
	b = m.StepsLeft
	if uint32(aC-B) < uint32(C) {
		goto bU
	}
	if C != 0 {
		goto bV
	}
n:
	dw = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if dw < 0 {
		goto bW
	}
bX:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz
	goto a
bC:
	m.StepsLeft = b - 1
	Fn1113(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto bD
bE:
	aA = c5&2147483647 - 1
	goto bF
bG:
	z = c7
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn613(m, l2, aA, A+z-aA, z, z, A, a4)
	a = m.M
	b = m.StepsLeft
	goto m
bJ:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af < 0 {
		goto bY
	}
	a5 = l2
bZ:
	if A != 0 {
		goto b0
	}
b1:
	a6 = A + z
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if c9 < 0 {
		goto b2
	}
	da = a6 & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(da)
b3:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+a5))) = uint8(db)
	goto m
bY:
	a5 = c8
	goto bZ
b0:
	base.MemoryCopy(m, a5+z, a4, A)
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a6
	goto b3
bK:
	by = dd
	goto bL
bM:
	bz = df
	goto bN
bP:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	switch V - 8 {
	case 0:
		goto b4
	case 1:
		goto b5
	case 2:
		goto b6
	case 3:
		goto o
	case 4:
		goto b7
	case 5:
		goto b8
	default:
	}
	if V != 92 {
		goto b9
	}
	m.StepsLeft = b - 1
	dh = Fn612(m, l2, 8539786)
	a = m.M
	b = m.StepsLeft
b:
	bC = 1
	a7 = a7 + bC
	a8 = a8 - bC
	goto bO
o:
	if uint32(V) <= 31 {
		goto ca
	}
	m.StepsLeft = b - 1
	Fn615(m, l2, base.I32_extend8_s(V))
	a = m.M
	b = m.StepsLeft
	goto b
b7:
	m.StepsLeft = b - 1
	dm = Fn612(m, l2, 8498136)
	a = m.M
	b = m.StepsLeft
	goto b
b4:
	m.StepsLeft = b - 1
	dl = Fn612(m, l2, 8535695)
	a = m.M
	b = m.StepsLeft
	goto b
b5:
	m.StepsLeft = b - 1
	dk = Fn612(m, l2, 8430647)
	a = m.M
	b = m.StepsLeft
	goto b
b8:
	m.StepsLeft = b - 1
	dj = Fn612(m, l2, 8465210)
	a = m.M
	b = m.StepsLeft
	goto b
b6:
	m.StepsLeft = b - 1
	di = Fn612(m, l2, 8477507)
	a = m.M
	b = m.StepsLeft
	goto b
b9:
	if V != 34 {
		goto o
	}
	m.StepsLeft = b - 1
	dg = Fn612(m, l2, 8627929)
	a = m.M
	b = m.StepsLeft
	goto b
ca:
	*(*int32)(unsafe.Add(a, uint32(ag))) = V
	bA = 8
	bB = ag + bA
	m.StepsLeft = b - 1
	dn = Fn991(m, bB, bA, 8401501, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	do = Fn612(m, l2, bB)
	a = m.M
	b = m.StepsLeft
	goto b
bQ:
	aC = dp&2147483647 - 1
	goto bR
bS:
	B = dr
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn613(m, l2, aC, C+B-aC, B, B, C, a9)
	a = m.M
	b = m.StepsLeft
	goto n
bV:
	ds = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah < 0 {
		goto cb
	}
	ba = l2
cc:
	if C != 0 {
		goto cd
	}
ce:
	bb = C + B
	dt = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if dt < 0 {
		goto cf
	}
	du = bb & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(du)
cg:
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(bb+ba))) = uint8(dv)
	goto n
cb:
	ba = ds
	goto cc
cd:
	base.MemoryCopy(m, ba+B, a9, C)
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bb
	goto cg
bW:
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn1062(m, dx)
	a = m.M
	b = m.StepsLeft
	goto bX
w:
	aD = dA&2147483647 - 1
	goto x
y:
	D = dC
	goto z
A:
	m.StepsLeft = b - 1
	Fn613(m, l2, aD, E+D-aD, D, D, E, bc)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	dD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai < 0 {
		goto ch
	}
	bd = l2
ci:
	if E != 0 {
		goto cj
	}
ck:
	be = E + D
	dE = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if dE < 0 {
		goto cl
	}
	dF = be & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(dF)
cm:
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(be+bd))) = uint8(dG)
	goto a
ch:
	bd = dD
	goto ci
cj:
	base.MemoryCopy(m, bd+D, bc, E)
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = be
	goto cm
bn:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dJ
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(bf) | -498216206336
	m.StepsLeft = b - 1
	eV = Fn81(m, l0, g+8)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	dL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	U = eV
	goto bo
bp:
	aE = 8573447
	goto bq
br:
	aF = dO&2147483647 - 1
	goto bs
bt:
	F = dQ
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn613(m, l2, aF, G+F-aF, F, F, G, aE)
	a = m.M
	b = m.StepsLeft
	goto l
bw:
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aj < 0 {
		goto cn
	}
	bg = l2
co:
	if G != 0 {
		goto cp
	}
cq:
	bh = G + F
	dS = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if dS < 0 {
		goto cr
	}
	dT = bh & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(dT)
cs:
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(bh+bg))) = uint8(dU)
	goto l
cn:
	bg = dR
	goto co
cp:
	base.MemoryCopy(m, bg+F, aE, G)
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bh
	goto cs
ct:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	d5 = base.B2i32(aG < 0)
	if aG < 0 {
		goto cu
	}
	bR = d
cv:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aG < 0 {
		goto cw
	}
	bS = aG
cx:
	m.StepsLeft = b - 1
	Fn614(m, l2, bR, bS)
	a = m.M
	b = m.StepsLeft
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+11)))
	if d7 < 0 {
		goto cy
	}
cz:
	bj = 8393935
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	al = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	ea = base.B2i32(al < 0)
	if al < 0 {
		goto cA
	}
	aH = 10
cB:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if al < 0 {
		goto cC
	}
	J = al
cD:
	m.StepsLeft = b - 1
	K = Fn1018(m, bj)
	a = m.M
	b = m.StepsLeft
	if uint32(aH-J) < uint32(K) {
		goto cE
	}
	if K != 0 {
		goto cF
	}
p:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(eg))) = eh
	goto a
bx:
	m.StepsLeft = b - 1
	dW = Fn622(m, H, base.I32_wrap_i64(U))
	a = m.M
	b = m.StepsLeft
	bN = dW
	goto bA
by:
	cc = 10000000000
	cd = base.I64_div_u_s(U, cc)
	m.StepsLeft = b - 1
	dX = Fn622(m, H, base.I32_wrap_i64(cd))
	a = m.M
	b = m.StepsLeft
	bv = U - cd*cc
	I = dX
	goto bz
bB:
	if uint32(j) <= 10 {
		goto cG
	}
	bO = 2147483640
	bP = j & bO
	m.StepsLeft = b - 1
	bQ = Fn909(m, bP+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bP - bO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	bi = bQ
cH:
	if j != 0 {
		goto cI
	}
cJ:
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+j))) = uint8(d3)
	m.G0 = H + 32
	goto ct
cG:
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(j)
	bi = d
	goto cH
cI:
	base.MemoryCopy(m, bi, H, j)
	goto cJ
cu:
	bR = d4
	goto cv
cw:
	bS = d6
	goto cx
cy:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn1062(m, d8)
	a = m.M
	b = m.StepsLeft
	goto cz
cA:
	aH = d9&2147483647 - 1
	goto cB
cC:
	J = eb
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn613(m, l2, aH, K+J-aH, J, J, K, bj)
	a = m.M
	b = m.StepsLeft
	goto p
cF:
	ec = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al < 0 {
		goto cK
	}
	bk = l2
cL:
	if K != 0 {
		goto cM
	}
cN:
	bl = K + J
	ed = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if ed < 0 {
		goto cO
	}
	ee = bl & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(ee)
cP:
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+bk))) = uint8(ef)
	goto p
cK:
	bk = ec
	goto cL
cM:
	base.MemoryCopy(m, bk+J, bj, K)
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bl
	goto cP
ba:
	aI = 8573468
	goto bb
bc:
	aJ = ei&2147483647 - 1
	goto bd
be:
	L = ek
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn613(m, l2, aJ, N+L-aJ, L, L, N, aI)
	a = m.M
	b = m.StepsLeft
	goto k
bh:
	el = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am < 0 {
		goto cQ
	}
	bm = l2
cR:
	if N != 0 {
		goto cS
	}
cT:
	bn = N + L
	em = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if em < 0 {
		goto cU
	}
	en = bn & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(en)
cV:
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(bn+bm))) = uint8(eo)
	goto k
cQ:
	bm = el
	goto cR
cS:
	base.MemoryCopy(m, bm+L, aI, N)
	goto cT
cU:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bn
	goto cV
cW:
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	eD = base.B2i32(aK < 0)
	if aK < 0 {
		goto cX
	}
	b8 = e
cY:
	eE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aK < 0 {
		goto cZ
	}
	b9 = aK
c0:
	m.StepsLeft = b - 1
	Fn614(m, l2, b8, b9)
	a = m.M
	b = m.StepsLeft
	eF = int32(*(*int8)(unsafe.Add(a, uint32(e)+11)))
	if eF < 0 {
		goto c1
	}
c2:
	bp = 8393935
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	eI = base.B2i32(ao < 0)
	if ao < 0 {
		goto c3
	}
	aL = 10
c4:
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ao < 0 {
		goto c5
	}
	Q = ao
c6:
	m.StepsLeft = b - 1
	R = Fn1018(m, bp)
	a = m.M
	b = m.StepsLeft
	if uint32(aL-Q) < uint32(R) {
		goto c7
	}
	if R != 0 {
		goto c8
	}
q:
	goto a
bi:
	m.StepsLeft = b - 1
	eu = Fn622(m, O, base.I32_wrap_i64(X))
	a = m.M
	b = m.StepsLeft
	b4 = eu
	goto bl
bj:
	cg = 10000000000
	ch = base.I64_div_u_s(X, cg)
	m.StepsLeft = b - 1
	ev = Fn622(m, O, base.I32_wrap_i64(ch))
	a = m.M
	b = m.StepsLeft
	bw = X - ch*cg
	P = ev
	goto bk
bm:
	if uint32(l) <= 10 {
		goto c9
	}
	b5 = 2147483640
	b6 = l & b5
	m.StepsLeft = b - 1
	b7 = Fn909(m, b6+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b6 - b5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	bo = b7
da:
	if l != 0 {
		goto db
	}
dc:
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(bo+l))) = uint8(eB)
	m.G0 = O + 32
	goto cW
c9:
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(l)
	bo = e
	goto da
db:
	base.MemoryCopy(m, bo, O, l)
	goto dc
cX:
	b8 = eC
	goto cY
cZ:
	b9 = eE
	goto c0
c1:
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1062(m, eG)
	a = m.M
	b = m.StepsLeft
	goto c2
c3:
	aL = eH&2147483647 - 1
	goto c4
c5:
	Q = eJ
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn613(m, l2, aL, R+Q-aL, Q, Q, R, bp)
	a = m.M
	b = m.StepsLeft
	goto q
c8:
	eK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao < 0 {
		goto dd
	}
	bq = l2
de:
	if R != 0 {
		goto df
	}
dg:
	br = R + Q
	eL = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if eL < 0 {
		goto dh
	}
	eM = br & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(eM)
di:
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(br+bq))) = uint8(eN)
	goto q
dd:
	bq = eK
	goto de
df:
	base.MemoryCopy(m, bq+Q, bp, R)
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = br
	goto di
a4:
	aM = eO&2147483647 - 1
	goto a5
a6:
	S = eQ
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn613(m, l2, aM, T+S-aM, S, S, T, bs)
	a = m.M
	b = m.StepsLeft
	goto j
a9:
	eR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap < 0 {
		goto dj
	}
	bt = l2
dk:
	if T != 0 {
		goto dl
	}
dm:
	bu = T + S
	eS = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	if eS < 0 {
		goto dn
	}
	eT = bu & 127
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(eT)
do:
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(bu+bt))) = uint8(eU)
	goto j
dj:
	bt = eR
	goto dk
dl:
	base.MemoryCopy(m, bt+S, bs, T)
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bu
	goto do
}
func Fn234(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	d := m.StepsLeft
	a := m.M
	var cT, iV, e, b, c, g, iW, aa, ab, ac, h, ad, P, cU, ae, cV int32
	var bt, bu, af, cW, i, ag, iX, j, cX, iY, ah, ai, aj, k, ak, Q int32
	var cY, al, cZ, bv, bw, am, c0, l, an, iZ, n, c1, i0, ao, ap, aq int32
	var o, ar, R, c2, as, c3, bx, by, at, c4, p, au, i1, q, c5, i2 int32
	var av, aw, ax, r, ay, S, c6, az, c7, bz, bA, aA, c8, s, aB, i3 int32
	var t, c9, i4, aC, aD, aE, u, aF, T, da, aG, db, bB, bC, aH, dc int32
	var v, aI, i5, w, dd, i6, aJ, aK, aL, x, aM, U, de, aN, df, bD int32
	var bE, aO, dg, y, aP, i7, z, dh, i8, aQ, aR, aS, A, aT, V, di int32
	var aU, dj, bF, bG, aV, dk, B, aW, i9, C, dl, ja, aX, aY, aZ, D int32
	var a0, W, dm, a1, dn, bH, bI, a2, do, E, a3, jb, F, dp, jc, a4 int32
	var a5, a6, G, a7, X, dq, a8, dr, bJ, bK, a9, ds, H, ba, jd, I int32
	var dt, je, bb, bc, bd, J, be, Y, du, bf, dv, bL, bM, bg, dw, K int32
	var bh, jf, L, dx, jg, bi, bj, bk, N, bl, Z, dy, bm, dz, bN, bO int32
	var bn, dA, O, bo int32
	var dB, jh, bP, ji, bQ, jj, jk, dC, bR, jl, dD, jm, dE, dF, jn, dG int64
	var dH, dI, dJ, dK, dL, jo, jp, jq, jr, bS, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, js, bT, jt, bU, ju, d2 int64
	var jv, bV, jw, bW, jx, jy, d3, bX, jz, d4, jA, d5, d6, jB, d7, d8 int64
	var d9, ea, eb, ec, jC, jD, jE, jF, bY, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, jG, bZ, jH, b0, jI, et, jJ int64
	var b1, jK, b2, jL, jM, eu, b3, jN, ev, jO, ew, ex, jP, ey, ez, eA int64
	var eB, eC, eD, jQ, jR, jS, jT, b4, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, jU, b5, jV, b6, jW, eU, jX, b7 int64
	var jY, b8, jZ, j0, eV, b9, j1, eW, j2, eX, eY, j3, eZ, e0, e1, e2 int64
	var e3, e4, j4, j5, j6, j7, ca, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, j8, cb, j9, cc, ka, fl, kb, cd, kc int64
	var ce, kd, ke, fm, cf, kf, fn, kg, fo, fp, kh, fq, fr, fs, ft, fu int64
	var fv, ki, kj, kk, kl, cg, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, km, ch, kn, ci, ko, fM, kp, cj, kq, ck int64
	var kr, ks, fN, cl, kt, fO, ku, fP, fQ, kv, fR, fS, fT, fU, fV, fW int64
	var kw, kx, ky, kz, cm, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int64
	var f8, f9, ga, gb, gc, kA, cn, kB, co, kC, gd, kD, cp, kE, cq, kF int64
	var kG, ge, cr, kH, gf, kI, gg, gh, kJ, gi, gj, gk, gl, gm, gn, kK int64
	var kL, kM, kN, cs, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA int64
	var gB, gC, gD, gE, kO, ct, kP, cu, kQ, gF, kR, cv, kS, cw, kT, kU int64
	var gG, cx, kV, gH, kW, gI, gJ, kX, gK, gL, gM, gN, gO, gP, kY, kZ int64
	var k0, k1, cy, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, k2, cz, k3, cA, k4, g6, k5, cB, k6, cC, k7, k8, g7 int64
	var cD, k9, g8, la, g9, ha, lb, hb, hc, hd, he, hf, hg, lc, ld, le int64
	var lf, cE, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int64
	var hv, hw, lg, cF, lh, cG, li, hx, lj, cH, lk, cI, ll, lm, hy, cJ int64
	var ln, hz, lo, hA, hB, lp, hC, hD, hE, hF, hG, hH, lq, lr, ls, lt int64
	var cK, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var hX, lu, cL, lv, cM, lw, hY, lx, cN, ly, cO, lz, lA, hZ, cP, lB int64
	var h0, lC, h1, h2, lD, h3, h4, h5, h6, h7, h8, lE, lF, lG, lH, cQ int64
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int64
	var lI, cR, lJ, cS, lK, iq, lL, ir, lM, lN, lO, lP, is, it, bp, iu int64
	var iv, bq, iw, f, ix, iy, br, iz, iA, iB, iC, bs, iD, iE, iF, iG int64
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int64
	cT = 0
	dB = 0
	iV = m.G0
	e = iV - 80
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = dB
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = dB
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l0 ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = 10
	b = e + 8
	c = e + 76
	g = 4
	iW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iW + g
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == cT {
		P = cT
		goto a
	}
	ab = 8 - aa
	if uint32(ab) < uint32(g) {
		goto l
	}
	ac = g
m:
	if uint32(ac) < 4 {
		goto n
	}
	jh = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	h = 4
	bP = jh
o:
	if uint32(h|1) < uint32(ac) {
		goto p
	}
	bQ = bP
	ad = h
q:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(ad) < uint32(ac) {
		goto r
	}
	dC = bQ
s:
	bR = jj | dC<<(uint(base.I64_extend_i32_u(aa<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	if uint32(ab) <= uint32(g) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g + aa
u:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(iX)
	j = 1
	cX = 0
	iY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iY + j
	ah = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ah == cX {
		Q = cX
		goto b
	}
	ai = 8 - ah
	if uint32(ai) < uint32(j) {
		goto v
	}
	aj = j
w:
	if uint32(aj) < 4 {
		goto x
	}
	jv = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	k = 4
	bV = jv
y:
	if uint32(k|1) < uint32(aj) {
		goto z
	}
	bW = bV
	ak = k
A:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(ak) < uint32(aj) {
		goto B
	}
	d3 = bW
C:
	bX = jx | d3<<(uint(base.I64_extend_i32_u(ah<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	if uint32(ai) <= uint32(j) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + ah
E:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(iZ)
	n = 1
	c1 = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i0 + n
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == c1 {
		R = c1
		goto c
	}
	ap = 8 - ao
	if uint32(ap) < uint32(n) {
		goto F
	}
	aq = n
G:
	if uint32(aq) < 4 {
		goto H
	}
	jJ = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	o = 4
	b1 = jJ
I:
	if uint32(o|1) < uint32(aq) {
		goto J
	}
	b2 = b1
	ar = o
K:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(ar) < uint32(aq) {
		goto L
	}
	eu = b2
M:
	b3 = jL | eu<<(uint(base.I64_extend_i32_u(ao<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b3
	if uint32(ap) <= uint32(n) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + ao
O:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(i1)
	q = 1
	c5 = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i2 + q
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av == c5 {
		S = c5
		goto d
	}
	aw = 8 - av
	if uint32(aw) < uint32(q) {
		goto P
	}
	ax = q
Q:
	if uint32(ax) < 4 {
		goto R
	}
	jX = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	r = 4
	b7 = jX
S:
	if uint32(r|1) < uint32(ax) {
		goto T
	}
	b8 = b7
	ay = r
U:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(ay) < uint32(ax) {
		goto V
	}
	eV = b8
W:
	b9 = jZ | eV<<(uint(base.I64_extend_i32_u(av<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	if uint32(aw) <= uint32(q) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + av
Y:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(i3)
	t = 1
	c9 = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i4 + t
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC == c9 {
		T = c9
		goto e
	}
	aD = 8 - aC
	if uint32(aD) < uint32(t) {
		goto Z
	}
	aE = t
aa:
	if uint32(aE) < 4 {
		goto ab
	}
	kb = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	u = 4
	cd = kb
ac:
	if uint32(u|1) < uint32(aE) {
		goto ad
	}
	ce = cd
	aF = u
ae:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aF) < uint32(aE) {
		goto af
	}
	fm = ce
ag:
	cf = kd | fm<<(uint(base.I64_extend_i32_u(aC<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	if uint32(aD) <= uint32(t) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + aC
ai:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(i5)
	w = 1
	dd = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i6 + w
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ == dd {
		U = dd
		goto f
	}
	aK = 8 - aJ
	if uint32(aK) < uint32(w) {
		goto aj
	}
	aL = w
ak:
	if uint32(aL) < 4 {
		goto al
	}
	kp = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	x = 4
	cj = kp
am:
	if uint32(x|1) < uint32(aL) {
		goto an
	}
	ck = cj
	aM = x
ao:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aM) < uint32(aL) {
		goto ap
	}
	fN = ck
aq:
	cl = kr | fN<<(uint(base.I64_extend_i32_u(aJ<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	if uint32(aK) <= uint32(w) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + aJ
as:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(i7)
	z = 1
	dh = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i8 + z
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == dh {
		V = dh
		goto g
	}
	aR = 8 - aQ
	if uint32(aR) < uint32(z) {
		goto at
	}
	aS = z
au:
	if uint32(aS) < 4 {
		goto av
	}
	kD = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	A = 4
	cp = kD
aw:
	if uint32(A|1) < uint32(aS) {
		goto ax
	}
	cq = cp
	aT = A
ay:
	kF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aT) < uint32(aS) {
		goto az
	}
	ge = cq
aA:
	cr = kF | ge<<(uint(base.I64_extend_i32_u(aQ<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	if uint32(aR) <= uint32(z) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + aQ
aC:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(i9)
	C = 1
	dl = 0
	ja = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ja + C
	aX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX == dl {
		W = dl
		goto h
	}
	aY = 8 - aX
	if uint32(aY) < uint32(C) {
		goto aD
	}
	aZ = C
aE:
	if uint32(aZ) < 4 {
		goto aF
	}
	kR = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	D = 4
	cv = kR
aG:
	if uint32(D|1) < uint32(aZ) {
		goto aH
	}
	cw = cv
	a0 = D
aI:
	kT = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(a0) < uint32(aZ) {
		goto aJ
	}
	gG = cw
aK:
	cx = kT | gG<<(uint(base.I64_extend_i32_u(aX<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cx
	if uint32(aY) <= uint32(C) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + aX
aM:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(jb)
	F = 1
	dp = 0
	jc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jc + F
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a4 == dp {
		X = dp
		goto i
	}
	a5 = 8 - a4
	if uint32(a5) < uint32(F) {
		goto aN
	}
	a6 = F
aO:
	if uint32(a6) < 4 {
		goto aP
	}
	k5 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	G = 4
	cB = k5
aQ:
	if uint32(G|1) < uint32(a6) {
		goto aR
	}
	cC = cB
	a7 = G
aS:
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(a7) < uint32(a6) {
		goto aT
	}
	g7 = cC
aU:
	cD = k7 | g7<<(uint(base.I64_extend_i32_u(a4<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cD
	if uint32(a5) <= uint32(F) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + a4
aW:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(jd)
	I = 1
	dt = 0
	je = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je + I
	bb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bb == dt {
		Y = dt
		goto j
	}
	bc = 8 - bb
	if uint32(bc) < uint32(I) {
		goto aX
	}
	bd = I
aY:
	if uint32(bd) < 4 {
		goto aZ
	}
	lj = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	J = 4
	cH = lj
a0:
	if uint32(J|1) < uint32(bd) {
		goto a1
	}
	cI = cH
	be = J
a2:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(be) < uint32(bd) {
		goto a3
	}
	hy = cI
a4:
	cJ = ll | hy<<(uint(base.I64_extend_i32_u(bb<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cJ
	if uint32(bc) <= uint32(I) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + bb
a6:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(jf)
	L = 1
	dx = 0
	jg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jg + L
	bi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi == dx {
		Z = dx
		goto k
	}
	bj = 8 - bi
	if uint32(bj) < uint32(L) {
		goto a7
	}
	bk = L
a8:
	if uint32(bk) < 4 {
		goto a9
	}
	lx = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	N = 4
	cN = lx
ba:
	if uint32(N|1) < uint32(bk) {
		goto bb
	}
	cO = cN
	bl = N
bc:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(bl) < uint32(bk) {
		goto bd
	}
	hZ = cO
be:
	cP = lz | hZ<<(uint(base.I64_extend_i32_u(bi<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cP
	if uint32(bj) <= uint32(L) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + bi
bg:
	lL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ir = *(*int64)(unsafe.Add(a, uint32(e)+24))
	lM = int64(*(*uint32)(unsafe.Add(a, uint32(e)+64)))
	lN = *(*int64)(unsafe.Add(a, uint32(e)+56))
	lO = *(*int64)(unsafe.Add(a, uint32(e)+32))
	lP = *(*int64)(unsafe.Add(a, uint32(e)+16))
	m.G0 = e + 80
	is = lN | lM<<56
	it = lO ^ is
	bp = 16
	iu = it + lP
	iv = base.I64_rotl(it, bp) ^ iu
	bq = 21
	iw = ir + lL
	f = 32
	ix = iv + base.I64_rotl(iw, f)
	iy = base.I64_rotl(iv, bq) ^ ix
	br = 13
	iz = base.I64_rotl(ir, br) ^ iw
	iA = iu + iz
	iB = iy + (base.I64_rotl(iA, f) ^ 255)
	iC = base.I64_rotl(iy, bp) ^ iB
	bs = 17
	iD = iA ^ base.I64_rotl(iz, bs)
	iE = iD + (ix ^ is)
	iF = iC + base.I64_rotl(iE, f)
	iG = base.I64_rotl(iC, bq) ^ iF
	iH = iE ^ base.I64_rotl(iD, br)
	iI = iH + iB
	iJ = iG + base.I64_rotl(iI, f)
	iK = base.I64_rotl(iG, bp) ^ iJ
	iL = iI ^ base.I64_rotl(iH, bs)
	iM = iL + iF
	iN = iK + base.I64_rotl(iM, f)
	iO = base.I64_rotl(iK, bq) ^ iN
	iP = base.I64_rotl(iL, br) ^ iM
	iQ = iP + iJ
	iR = iO + base.I64_rotl(iQ, f)
	iS = base.I64_rotl(iP, bs) ^ iQ
	iT = base.I64_rotl(iS, br) ^ (iS + iN)
	iU = iT + iR
	m.StepsLeft = d
	return base.I64_rotl(base.I64_rotl(iO, bp)^iR, bq) ^ base.I64_rotl(iT, bs) ^ base.I64_rotl(iU, f) ^ iU
a:
	cU = g - P
	ae = cU & 7
	cV = cU & -8
	if uint32(P) < uint32(cV) {
		goto bh
	}
	af = P
bi:
	cW = 4
	if uint32(ae) < uint32(cW) {
		goto bj
	}
	js = int64(*(*uint32)(unsafe.Add(a, uint32(c+af))))
	i = cW
	bT = js
bk:
	if uint32(i|1) < uint32(ae) {
		goto bl
	}
	ag = i
	bU = bT
bm:
	if uint32(ag) < uint32(ae) {
		goto bn
	}
	d2 = bU
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto u
l:
	ac = ab
	goto m
n:
	h = 0
	bP = 0
	goto o
p:
	ji = int64(*(*uint16)(unsafe.Add(a, uint32(c+h))))
	bQ = ji<<(uint(base.I64_extend_i32_u(h<<3))%64) | bP
	ad = h | 2
	goto q
r:
	jk = int64(*(*uint8)(unsafe.Add(a, uint32(c+ad))))
	dC = jk<<(uint(base.I64_extend_i32_u(ad<<3))%64) | bQ
	goto s
t:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dD = jl ^ bR
	jm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dE = dD + jm
	dF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	jn = *(*int64)(unsafe.Add(a, uint32(b)))
	dG = dF + jn
	dH = base.I64_rotl(dF, int64(13)) ^ dG
	dI = dE + dH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dI ^ base.I64_rotl(dH, int64(17))
	dJ = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(dI, dJ)
	dK = dE ^ base.I64_rotl(dD, int64(16))
	dL = dK + base.I64_rotl(dG, dJ)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(dK, int64(21)) ^ dL
	*(*int64)(unsafe.Add(a, uint32(b))) = bR ^ dL
	P = ab
	goto a
bh:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	jp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	jq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	jr = *(*int64)(unsafe.Add(a, uint32(b)))
	bS = jp
	dM = jo
	dN = jr
	dO = jq
	bt = P
bp:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dP = *(*int64)(unsafe.Add(a, uint32(c+bt)))
	dQ = dP ^ dO
	dR = dM + dQ
	dS = bS + dN
	dT = dS ^ base.I64_rotl(bS, int64(13))
	dU = dR + dT
	dV = dU ^ base.I64_rotl(dT, int64(17))
	dW = dR ^ base.I64_rotl(dQ, int64(16))
	dX = 32
	dY = dW + base.I64_rotl(dS, dX)
	dZ = base.I64_rotl(dW, int64(21)) ^ dY
	d0 = base.I64_rotl(dU, dX)
	d1 = dY ^ dP
	bu = bt + 8
	if uint32(bu) < uint32(cV) {
		bS = dV
		dM = d0
		dN = d1
		dO = dZ
		bt = bu
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	af = bu
	goto bi
bj:
	i = 0
	bT = 0
	goto bk
bl:
	jt = int64(*(*uint16)(unsafe.Add(a, uint32(c+af+i))))
	ag = i | 2
	bU = jt<<(uint(base.I64_extend_i32_u(i<<3))%64) | bT
	goto bm
bn:
	ju = int64(*(*uint8)(unsafe.Add(a, uint32(c+(ag+af)))))
	d2 = ju<<(uint(base.I64_extend_i32_u(ag<<3))%64) | bU
	goto bo
b:
	cY = j - Q
	al = cY & 7
	cZ = cY & -8
	if uint32(Q) < uint32(cZ) {
		goto bq
	}
	am = Q
br:
	c0 = 4
	if uint32(al) < uint32(c0) {
		goto bs
	}
	jG = int64(*(*uint32)(unsafe.Add(a, uint32(c+am))))
	l = c0
	bZ = jG
bt:
	if uint32(l|1) < uint32(al) {
		goto bu
	}
	an = l
	b0 = bZ
bv:
	if uint32(an) < uint32(al) {
		goto bw
	}
	et = b0
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto E
v:
	aj = ai
	goto w
x:
	k = 0
	bV = 0
	goto y
z:
	jw = int64(*(*uint16)(unsafe.Add(a, uint32(c+k))))
	bW = jw<<(uint(base.I64_extend_i32_u(k<<3))%64) | bV
	ak = k | 2
	goto A
B:
	jy = int64(*(*uint8)(unsafe.Add(a, uint32(c+ak))))
	d3 = jy<<(uint(base.I64_extend_i32_u(ak<<3))%64) | bW
	goto C
D:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	d4 = jz ^ bX
	jA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	d5 = d4 + jA
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	jB = *(*int64)(unsafe.Add(a, uint32(b)))
	d7 = d6 + jB
	d8 = base.I64_rotl(d6, int64(13)) ^ d7
	d9 = d5 + d8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d9 ^ base.I64_rotl(d8, int64(17))
	ea = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(d9, ea)
	eb = d5 ^ base.I64_rotl(d4, int64(16))
	ec = eb + base.I64_rotl(d7, ea)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(eb, int64(21)) ^ ec
	*(*int64)(unsafe.Add(a, uint32(b))) = bX ^ ec
	Q = ai
	goto b
bq:
	jC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	jD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	jE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	jF = *(*int64)(unsafe.Add(a, uint32(b)))
	bY = jD
	ed = jC
	ee = jF
	ef = jE
	bv = Q
by:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eg = *(*int64)(unsafe.Add(a, uint32(c+bv)))
	eh = eg ^ ef
	ei = ed + eh
	ej = bY + ee
	ek = ej ^ base.I64_rotl(bY, int64(13))
	el = ei + ek
	em = el ^ base.I64_rotl(ek, int64(17))
	en = ei ^ base.I64_rotl(eh, int64(16))
	eo = 32
	ep = en + base.I64_rotl(ej, eo)
	eq = base.I64_rotl(en, int64(21)) ^ ep
	er = base.I64_rotl(el, eo)
	es = ep ^ eg
	bw = bv + 8
	if uint32(bw) < uint32(cZ) {
		bY = em
		ed = er
		ee = es
		ef = eq
		bv = bw
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = er
	*(*int64)(unsafe.Add(a, uint32(b))) = es
	am = bw
	goto br
bs:
	l = 0
	bZ = 0
	goto bt
bu:
	jH = int64(*(*uint16)(unsafe.Add(a, uint32(c+am+l))))
	an = l | 2
	b0 = jH<<(uint(base.I64_extend_i32_u(l<<3))%64) | bZ
	goto bv
bw:
	jI = int64(*(*uint8)(unsafe.Add(a, uint32(c+(an+am)))))
	et = jI<<(uint(base.I64_extend_i32_u(an<<3))%64) | b0
	goto bx
c:
	c2 = n - R
	as = c2 & 7
	c3 = c2 & -8
	if uint32(R) < uint32(c3) {
		goto bz
	}
	at = R
bA:
	c4 = 4
	if uint32(as) < uint32(c4) {
		goto bB
	}
	jU = int64(*(*uint32)(unsafe.Add(a, uint32(c+at))))
	p = c4
	b5 = jU
bC:
	if uint32(p|1) < uint32(as) {
		goto bD
	}
	au = p
	b6 = b5
bE:
	if uint32(au) < uint32(as) {
		goto bF
	}
	eU = b6
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto O
F:
	aq = ap
	goto G
H:
	o = 0
	b1 = 0
	goto I
J:
	jK = int64(*(*uint16)(unsafe.Add(a, uint32(c+o))))
	b2 = jK<<(uint(base.I64_extend_i32_u(o<<3))%64) | b1
	ar = o | 2
	goto K
L:
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(c+ar))))
	eu = jM<<(uint(base.I64_extend_i32_u(ar<<3))%64) | b2
	goto M
N:
	jN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ev = jN ^ b3
	jO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ew = ev + jO
	ex = *(*int64)(unsafe.Add(a, uint32(b)+16))
	jP = *(*int64)(unsafe.Add(a, uint32(b)))
	ey = ex + jP
	ez = base.I64_rotl(ex, int64(13)) ^ ey
	eA = ew + ez
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eA ^ base.I64_rotl(ez, int64(17))
	eB = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(eA, eB)
	eC = ew ^ base.I64_rotl(ev, int64(16))
	eD = eC + base.I64_rotl(ey, eB)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(eC, int64(21)) ^ eD
	*(*int64)(unsafe.Add(a, uint32(b))) = b3 ^ eD
	R = ap
	goto c
bz:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	jR = *(*int64)(unsafe.Add(a, uint32(b)+16))
	jS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	jT = *(*int64)(unsafe.Add(a, uint32(b)))
	b4 = jR
	eE = jQ
	eF = jT
	eG = jS
	bx = R
bH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eH = *(*int64)(unsafe.Add(a, uint32(c+bx)))
	eI = eH ^ eG
	eJ = eE + eI
	eK = b4 + eF
	eL = eK ^ base.I64_rotl(b4, int64(13))
	eM = eJ + eL
	eN = eM ^ base.I64_rotl(eL, int64(17))
	eO = eJ ^ base.I64_rotl(eI, int64(16))
	eP = 32
	eQ = eO + base.I64_rotl(eK, eP)
	eR = base.I64_rotl(eO, int64(21)) ^ eQ
	eS = base.I64_rotl(eM, eP)
	eT = eQ ^ eH
	by = bx + 8
	if uint32(by) < uint32(c3) {
		b4 = eN
		eE = eS
		eF = eT
		eG = eR
		bx = by
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(b))) = eT
	at = by
	goto bA
bB:
	p = 0
	b5 = 0
	goto bC
bD:
	jV = int64(*(*uint16)(unsafe.Add(a, uint32(c+at+p))))
	au = p | 2
	b6 = jV<<(uint(base.I64_extend_i32_u(p<<3))%64) | b5
	goto bE
bF:
	jW = int64(*(*uint8)(unsafe.Add(a, uint32(c+(au+at)))))
	eU = jW<<(uint(base.I64_extend_i32_u(au<<3))%64) | b6
	goto bG
d:
	c6 = q - S
	az = c6 & 7
	c7 = c6 & -8
	if uint32(S) < uint32(c7) {
		goto bI
	}
	aA = S
bJ:
	c8 = 4
	if uint32(az) < uint32(c8) {
		goto bK
	}
	j8 = int64(*(*uint32)(unsafe.Add(a, uint32(c+aA))))
	s = c8
	cb = j8
bL:
	if uint32(s|1) < uint32(az) {
		goto bM
	}
	aB = s
	cc = cb
bN:
	if uint32(aB) < uint32(az) {
		goto bO
	}
	fl = cc
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	goto Y
P:
	ax = aw
	goto Q
R:
	r = 0
	b7 = 0
	goto S
T:
	jY = int64(*(*uint16)(unsafe.Add(a, uint32(c+r))))
	b8 = jY<<(uint(base.I64_extend_i32_u(r<<3))%64) | b7
	ay = r | 2
	goto U
V:
	j0 = int64(*(*uint8)(unsafe.Add(a, uint32(c+ay))))
	eV = j0<<(uint(base.I64_extend_i32_u(ay<<3))%64) | b8
	goto W
X:
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	eW = j1 ^ b9
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eX = eW + j2
	eY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	j3 = *(*int64)(unsafe.Add(a, uint32(b)))
	eZ = eY + j3
	e0 = base.I64_rotl(eY, int64(13)) ^ eZ
	e1 = eX + e0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e1 ^ base.I64_rotl(e0, int64(17))
	e2 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(e1, e2)
	e3 = eX ^ base.I64_rotl(eW, int64(16))
	e4 = e3 + base.I64_rotl(eZ, e2)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(e3, int64(21)) ^ e4
	*(*int64)(unsafe.Add(a, uint32(b))) = b9 ^ e4
	S = aw
	goto d
bI:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	j7 = *(*int64)(unsafe.Add(a, uint32(b)))
	ca = j5
	e5 = j4
	e6 = j7
	e7 = j6
	bz = S
bQ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(c+bz)))
	e9 = e8 ^ e7
	fa = e5 + e9
	fb = ca + e6
	fc = fb ^ base.I64_rotl(ca, int64(13))
	fd = fa + fc
	fe = fd ^ base.I64_rotl(fc, int64(17))
	ff = fa ^ base.I64_rotl(e9, int64(16))
	fg = 32
	fh = ff + base.I64_rotl(fb, fg)
	fi = base.I64_rotl(ff, int64(21)) ^ fh
	fj = base.I64_rotl(fd, fg)
	fk = fh ^ e8
	bA = bz + 8
	if uint32(bA) < uint32(c7) {
		ca = fe
		e5 = fj
		e6 = fk
		e7 = fi
		bz = bA
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fj
	*(*int64)(unsafe.Add(a, uint32(b))) = fk
	aA = bA
	goto bJ
bK:
	s = 0
	cb = 0
	goto bL
bM:
	j9 = int64(*(*uint16)(unsafe.Add(a, uint32(c+aA+s))))
	aB = s | 2
	cc = j9<<(uint(base.I64_extend_i32_u(s<<3))%64) | cb
	goto bN
bO:
	ka = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aB+aA)))))
	fl = ka<<(uint(base.I64_extend_i32_u(aB<<3))%64) | cc
	goto bP
e:
	da = t - T
	aG = da & 7
	db = da & -8
	if uint32(T) < uint32(db) {
		goto bR
	}
	aH = T
bS:
	dc = 4
	if uint32(aG) < uint32(dc) {
		goto bT
	}
	km = int64(*(*uint32)(unsafe.Add(a, uint32(c+aH))))
	v = dc
	ch = km
bU:
	if uint32(v|1) < uint32(aG) {
		goto bV
	}
	aI = v
	ci = ch
bW:
	if uint32(aI) < uint32(aG) {
		goto bX
	}
	fM = ci
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	goto ai
Z:
	aE = aD
	goto aa
ab:
	u = 0
	cd = 0
	goto ac
ad:
	kc = int64(*(*uint16)(unsafe.Add(a, uint32(c+u))))
	ce = kc<<(uint(base.I64_extend_i32_u(u<<3))%64) | cd
	aF = u | 2
	goto ae
af:
	ke = int64(*(*uint8)(unsafe.Add(a, uint32(c+aF))))
	fm = ke<<(uint(base.I64_extend_i32_u(aF<<3))%64) | ce
	goto ag
ah:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fn = kf ^ cf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fo = fn + kg
	fp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kh = *(*int64)(unsafe.Add(a, uint32(b)))
	fq = fp + kh
	fr = base.I64_rotl(fp, int64(13)) ^ fq
	fs = fo + fr
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fs ^ base.I64_rotl(fr, int64(17))
	ft = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(fs, ft)
	fu = fo ^ base.I64_rotl(fn, int64(16))
	fv = fu + base.I64_rotl(fq, ft)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(fu, int64(21)) ^ fv
	*(*int64)(unsafe.Add(a, uint32(b))) = cf ^ fv
	T = aD
	goto e
bR:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+8))
	kj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	kl = *(*int64)(unsafe.Add(a, uint32(b)))
	cg = kj
	fw = ki
	fx = kl
	fy = kk
	bB = T
bZ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fz = *(*int64)(unsafe.Add(a, uint32(c+bB)))
	fA = fz ^ fy
	fB = fw + fA
	fC = cg + fx
	fD = fC ^ base.I64_rotl(cg, int64(13))
	fE = fB + fD
	fF = fE ^ base.I64_rotl(fD, int64(17))
	fG = fB ^ base.I64_rotl(fA, int64(16))
	fH = 32
	fI = fG + base.I64_rotl(fC, fH)
	fJ = base.I64_rotl(fG, int64(21)) ^ fI
	fK = base.I64_rotl(fE, fH)
	fL = fI ^ fz
	bC = bB + 8
	if uint32(bC) < uint32(db) {
		cg = fF
		fw = fK
		fx = fL
		fy = fJ
		bB = bC
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fK
	*(*int64)(unsafe.Add(a, uint32(b))) = fL
	aH = bC
	goto bS
bT:
	v = 0
	ch = 0
	goto bU
bV:
	kn = int64(*(*uint16)(unsafe.Add(a, uint32(c+aH+v))))
	aI = v | 2
	ci = kn<<(uint(base.I64_extend_i32_u(v<<3))%64) | ch
	goto bW
bX:
	ko = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aI+aH)))))
	fM = ko<<(uint(base.I64_extend_i32_u(aI<<3))%64) | ci
	goto bY
f:
	de = w - U
	aN = de & 7
	df = de & -8
	if uint32(U) < uint32(df) {
		goto b0
	}
	aO = U
b1:
	dg = 4
	if uint32(aN) < uint32(dg) {
		goto b2
	}
	kA = int64(*(*uint32)(unsafe.Add(a, uint32(c+aO))))
	y = dg
	cn = kA
b3:
	if uint32(y|1) < uint32(aN) {
		goto b4
	}
	aP = y
	co = cn
b5:
	if uint32(aP) < uint32(aN) {
		goto b6
	}
	gd = co
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	goto as
aj:
	aL = aK
	goto ak
al:
	x = 0
	cj = 0
	goto am
an:
	kq = int64(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	ck = kq<<(uint(base.I64_extend_i32_u(x<<3))%64) | cj
	aM = x | 2
	goto ao
ap:
	ks = int64(*(*uint8)(unsafe.Add(a, uint32(c+aM))))
	fN = ks<<(uint(base.I64_extend_i32_u(aM<<3))%64) | ck
	goto aq
ar:
	kt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fO = kt ^ cl
	ku = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fP = fO + ku
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kv = *(*int64)(unsafe.Add(a, uint32(b)))
	fR = fQ + kv
	fS = base.I64_rotl(fQ, int64(13)) ^ fR
	fT = fP + fS
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fT ^ base.I64_rotl(fS, int64(17))
	fU = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(fT, fU)
	fV = fP ^ base.I64_rotl(fO, int64(16))
	fW = fV + base.I64_rotl(fR, fU)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(fV, int64(21)) ^ fW
	*(*int64)(unsafe.Add(a, uint32(b))) = cl ^ fW
	U = aK
	goto f
b0:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	kx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ky = *(*int64)(unsafe.Add(a, uint32(b)+24))
	kz = *(*int64)(unsafe.Add(a, uint32(b)))
	cm = kx
	fX = kw
	fY = kz
	fZ = ky
	bD = U
b8:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(c+bD)))
	f1 = f0 ^ fZ
	f2 = fX + f1
	f3 = cm + fY
	f4 = f3 ^ base.I64_rotl(cm, int64(13))
	f5 = f2 + f4
	f6 = f5 ^ base.I64_rotl(f4, int64(17))
	f7 = f2 ^ base.I64_rotl(f1, int64(16))
	f8 = 32
	f9 = f7 + base.I64_rotl(f3, f8)
	ga = base.I64_rotl(f7, int64(21)) ^ f9
	gb = base.I64_rotl(f5, f8)
	gc = f9 ^ f0
	bE = bD + 8
	if uint32(bE) < uint32(df) {
		cm = f6
		fX = gb
		fY = gc
		fZ = ga
		bD = bE
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gb
	*(*int64)(unsafe.Add(a, uint32(b))) = gc
	aO = bE
	goto b1
b2:
	y = 0
	cn = 0
	goto b3
b4:
	kB = int64(*(*uint16)(unsafe.Add(a, uint32(c+aO+y))))
	aP = y | 2
	co = kB<<(uint(base.I64_extend_i32_u(y<<3))%64) | cn
	goto b5
b6:
	kC = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aP+aO)))))
	gd = kC<<(uint(base.I64_extend_i32_u(aP<<3))%64) | co
	goto b7
g:
	di = z - V
	aU = di & 7
	dj = di & -8
	if uint32(V) < uint32(dj) {
		goto b9
	}
	aV = V
ca:
	dk = 4
	if uint32(aU) < uint32(dk) {
		goto cb
	}
	kO = int64(*(*uint32)(unsafe.Add(a, uint32(c+aV))))
	B = dk
	ct = kO
cc:
	if uint32(B|1) < uint32(aU) {
		goto cd
	}
	aW = B
	cu = ct
ce:
	if uint32(aW) < uint32(aU) {
		goto cf
	}
	gF = cu
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto aC
at:
	aS = aR
	goto au
av:
	A = 0
	cp = 0
	goto aw
ax:
	kE = int64(*(*uint16)(unsafe.Add(a, uint32(c+A))))
	cq = kE<<(uint(base.I64_extend_i32_u(A<<3))%64) | cp
	aT = A | 2
	goto ay
az:
	kG = int64(*(*uint8)(unsafe.Add(a, uint32(c+aT))))
	ge = kG<<(uint(base.I64_extend_i32_u(aT<<3))%64) | cq
	goto aA
aB:
	kH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	gf = kH ^ cr
	kI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gg = gf + kI
	gh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kJ = *(*int64)(unsafe.Add(a, uint32(b)))
	gi = gh + kJ
	gj = base.I64_rotl(gh, int64(13)) ^ gi
	gk = gg + gj
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gk ^ base.I64_rotl(gj, int64(17))
	gl = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(gk, gl)
	gm = gg ^ base.I64_rotl(gf, int64(16))
	gn = gm + base.I64_rotl(gi, gl)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(gm, int64(21)) ^ gn
	*(*int64)(unsafe.Add(a, uint32(b))) = cr ^ gn
	V = aR
	goto g
b9:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	kL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	kN = *(*int64)(unsafe.Add(a, uint32(b)))
	cs = kL
	gp = kK
	gq = kN
	gr = kM
	bF = V
ch:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gs = *(*int64)(unsafe.Add(a, uint32(c+bF)))
	gt = gs ^ gr
	gu = gp + gt
	gv = cs + gq
	gw = gv ^ base.I64_rotl(cs, int64(13))
	gx = gu + gw
	gy = gx ^ base.I64_rotl(gw, int64(17))
	gz = gu ^ base.I64_rotl(gt, int64(16))
	gA = 32
	gB = gz + base.I64_rotl(gv, gA)
	gC = base.I64_rotl(gz, int64(21)) ^ gB
	gD = base.I64_rotl(gx, gA)
	gE = gB ^ gs
	bG = bF + 8
	if uint32(bG) < uint32(dj) {
		cs = gy
		gp = gD
		gq = gE
		gr = gC
		bF = bG
		goto ch
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gD
	*(*int64)(unsafe.Add(a, uint32(b))) = gE
	aV = bG
	goto ca
cb:
	B = 0
	ct = 0
	goto cc
cd:
	kP = int64(*(*uint16)(unsafe.Add(a, uint32(c+aV+B))))
	aW = B | 2
	cu = kP<<(uint(base.I64_extend_i32_u(B<<3))%64) | ct
	goto ce
cf:
	kQ = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aW+aV)))))
	gF = kQ<<(uint(base.I64_extend_i32_u(aW<<3))%64) | cu
	goto cg
h:
	dm = C - W
	a1 = dm & 7
	dn = dm & -8
	if uint32(W) < uint32(dn) {
		goto ci
	}
	a2 = W
cj:
	do = 4
	if uint32(a1) < uint32(do) {
		goto ck
	}
	k2 = int64(*(*uint32)(unsafe.Add(a, uint32(c+a2))))
	E = do
	cz = k2
cl:
	if uint32(E|1) < uint32(a1) {
		goto cm
	}
	a3 = E
	cA = cz
cn:
	if uint32(a3) < uint32(a1) {
		goto co
	}
	g6 = cA
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	goto aM
aD:
	aZ = aY
	goto aE
aF:
	D = 0
	cv = 0
	goto aG
aH:
	kS = int64(*(*uint16)(unsafe.Add(a, uint32(c+D))))
	cw = kS<<(uint(base.I64_extend_i32_u(D<<3))%64) | cv
	a0 = D | 2
	goto aI
aJ:
	kU = int64(*(*uint8)(unsafe.Add(a, uint32(c+a0))))
	gG = kU<<(uint(base.I64_extend_i32_u(a0<<3))%64) | cw
	goto aK
aL:
	kV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	gH = kV ^ cx
	kW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gI = gH + kW
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kX = *(*int64)(unsafe.Add(a, uint32(b)))
	gK = gJ + kX
	gL = base.I64_rotl(gJ, int64(13)) ^ gK
	gM = gI + gL
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gM ^ base.I64_rotl(gL, int64(17))
	gN = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(gM, gN)
	gO = gI ^ base.I64_rotl(gH, int64(16))
	gP = gO + base.I64_rotl(gK, gN)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(gO, int64(21)) ^ gP
	*(*int64)(unsafe.Add(a, uint32(b))) = cx ^ gP
	W = aY
	goto h
ci:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	k1 = *(*int64)(unsafe.Add(a, uint32(b)))
	cy = kZ
	gQ = kY
	gR = k1
	gS = k0
	bH = W
cq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gT = *(*int64)(unsafe.Add(a, uint32(c+bH)))
	gU = gT ^ gS
	gV = gQ + gU
	gW = cy + gR
	gX = gW ^ base.I64_rotl(cy, int64(13))
	gY = gV + gX
	gZ = gY ^ base.I64_rotl(gX, int64(17))
	g0 = gV ^ base.I64_rotl(gU, int64(16))
	g1 = 32
	g2 = g0 + base.I64_rotl(gW, g1)
	g3 = base.I64_rotl(g0, int64(21)) ^ g2
	g4 = base.I64_rotl(gY, g1)
	g5 = g2 ^ gT
	bI = bH + 8
	if uint32(bI) < uint32(dn) {
		cy = gZ
		gQ = g4
		gR = g5
		gS = g3
		bH = bI
		goto cq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g4
	*(*int64)(unsafe.Add(a, uint32(b))) = g5
	a2 = bI
	goto cj
ck:
	E = 0
	cz = 0
	goto cl
cm:
	k3 = int64(*(*uint16)(unsafe.Add(a, uint32(c+a2+E))))
	a3 = E | 2
	cA = k3<<(uint(base.I64_extend_i32_u(E<<3))%64) | cz
	goto cn
co:
	k4 = int64(*(*uint8)(unsafe.Add(a, uint32(c+(a3+a2)))))
	g6 = k4<<(uint(base.I64_extend_i32_u(a3<<3))%64) | cA
	goto cp
i:
	dq = F - X
	a8 = dq & 7
	dr = dq & -8
	if uint32(X) < uint32(dr) {
		goto cr
	}
	a9 = X
cs:
	ds = 4
	if uint32(a8) < uint32(ds) {
		goto ct
	}
	lg = int64(*(*uint32)(unsafe.Add(a, uint32(c+a9))))
	H = ds
	cF = lg
cu:
	if uint32(H|1) < uint32(a8) {
		goto cv
	}
	ba = H
	cG = cF
cw:
	if uint32(ba) < uint32(a8) {
		goto cx
	}
	hx = cG
cy:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	goto aW
aN:
	a6 = a5
	goto aO
aP:
	G = 0
	cB = 0
	goto aQ
aR:
	k6 = int64(*(*uint16)(unsafe.Add(a, uint32(c+G))))
	cC = k6<<(uint(base.I64_extend_i32_u(G<<3))%64) | cB
	a7 = G | 2
	goto aS
aT:
	k8 = int64(*(*uint8)(unsafe.Add(a, uint32(c+a7))))
	g7 = k8<<(uint(base.I64_extend_i32_u(a7<<3))%64) | cC
	goto aU
aV:
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g8 = k9 ^ cD
	la = *(*int64)(unsafe.Add(a, uint32(b)+8))
	g9 = g8 + la
	ha = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lb = *(*int64)(unsafe.Add(a, uint32(b)))
	hb = ha + lb
	hc = base.I64_rotl(ha, int64(13)) ^ hb
	hd = g9 + hc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hd ^ base.I64_rotl(hc, int64(17))
	he = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(hd, he)
	hf = g9 ^ base.I64_rotl(g8, int64(16))
	hg = hf + base.I64_rotl(hb, he)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(hf, int64(21)) ^ hg
	*(*int64)(unsafe.Add(a, uint32(b))) = cD ^ hg
	X = a5
	goto i
cr:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ld = *(*int64)(unsafe.Add(a, uint32(b)+16))
	le = *(*int64)(unsafe.Add(a, uint32(b)+24))
	lf = *(*int64)(unsafe.Add(a, uint32(b)))
	cE = ld
	hh = lc
	hi = lf
	hj = le
	bJ = X
cz:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hk = *(*int64)(unsafe.Add(a, uint32(c+bJ)))
	hl = hk ^ hj
	hm = hh + hl
	hn = cE + hi
	ho = hn ^ base.I64_rotl(cE, int64(13))
	hp = hm + ho
	hq = hp ^ base.I64_rotl(ho, int64(17))
	hr = hm ^ base.I64_rotl(hl, int64(16))
	hs = 32
	ht = hr + base.I64_rotl(hn, hs)
	hu = base.I64_rotl(hr, int64(21)) ^ ht
	hv = base.I64_rotl(hp, hs)
	hw = ht ^ hk
	bK = bJ + 8
	if uint32(bK) < uint32(dr) {
		cE = hq
		hh = hv
		hi = hw
		hj = hu
		bJ = bK
		goto cz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hv
	*(*int64)(unsafe.Add(a, uint32(b))) = hw
	a9 = bK
	goto cs
ct:
	H = 0
	cF = 0
	goto cu
cv:
	lh = int64(*(*uint16)(unsafe.Add(a, uint32(c+a9+H))))
	ba = H | 2
	cG = lh<<(uint(base.I64_extend_i32_u(H<<3))%64) | cF
	goto cw
cx:
	li = int64(*(*uint8)(unsafe.Add(a, uint32(c+(ba+a9)))))
	hx = li<<(uint(base.I64_extend_i32_u(ba<<3))%64) | cG
	goto cy
j:
	du = I - Y
	bf = du & 7
	dv = du & -8
	if uint32(Y) < uint32(dv) {
		goto cA
	}
	bg = Y
cB:
	dw = 4
	if uint32(bf) < uint32(dw) {
		goto cC
	}
	lu = int64(*(*uint32)(unsafe.Add(a, uint32(c+bg))))
	K = dw
	cL = lu
cD:
	if uint32(K|1) < uint32(bf) {
		goto cE
	}
	bh = K
	cM = cL
cF:
	if uint32(bh) < uint32(bf) {
		goto cG
	}
	hY = cM
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	goto a6
aX:
	bd = bc
	goto aY
aZ:
	J = 0
	cH = 0
	goto a0
a1:
	lk = int64(*(*uint16)(unsafe.Add(a, uint32(c+J))))
	cI = lk<<(uint(base.I64_extend_i32_u(J<<3))%64) | cH
	be = J | 2
	goto a2
a3:
	lm = int64(*(*uint8)(unsafe.Add(a, uint32(c+be))))
	hy = lm<<(uint(base.I64_extend_i32_u(be<<3))%64) | cI
	goto a4
a5:
	ln = *(*int64)(unsafe.Add(a, uint32(b)+24))
	hz = ln ^ cJ
	lo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	hA = hz + lo
	hB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lp = *(*int64)(unsafe.Add(a, uint32(b)))
	hC = hB + lp
	hD = base.I64_rotl(hB, int64(13)) ^ hC
	hE = hA + hD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hE ^ base.I64_rotl(hD, int64(17))
	hF = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(hE, hF)
	hG = hA ^ base.I64_rotl(hz, int64(16))
	hH = hG + base.I64_rotl(hC, hF)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(hG, int64(21)) ^ hH
	*(*int64)(unsafe.Add(a, uint32(b))) = cJ ^ hH
	Y = bc
	goto j
cA:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	lr = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ls = *(*int64)(unsafe.Add(a, uint32(b)+24))
	lt = *(*int64)(unsafe.Add(a, uint32(b)))
	cK = lr
	hI = lq
	hJ = lt
	hK = ls
	bL = Y
cI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	hL = *(*int64)(unsafe.Add(a, uint32(c+bL)))
	hM = hL ^ hK
	hN = hI + hM
	hO = cK + hJ
	hP = hO ^ base.I64_rotl(cK, int64(13))
	hQ = hN + hP
	hR = hQ ^ base.I64_rotl(hP, int64(17))
	hS = hN ^ base.I64_rotl(hM, int64(16))
	hT = 32
	hU = hS + base.I64_rotl(hO, hT)
	hV = base.I64_rotl(hS, int64(21)) ^ hU
	hW = base.I64_rotl(hQ, hT)
	hX = hU ^ hL
	bM = bL + 8
	if uint32(bM) < uint32(dv) {
		cK = hR
		hI = hW
		hJ = hX
		hK = hV
		bL = bM
		goto cI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hW
	*(*int64)(unsafe.Add(a, uint32(b))) = hX
	bg = bM
	goto cB
cC:
	K = 0
	cL = 0
	goto cD
cE:
	lv = int64(*(*uint16)(unsafe.Add(a, uint32(c+bg+K))))
	bh = K | 2
	cM = lv<<(uint(base.I64_extend_i32_u(K<<3))%64) | cL
	goto cF
cG:
	lw = int64(*(*uint8)(unsafe.Add(a, uint32(c+(bh+bg)))))
	hY = lw<<(uint(base.I64_extend_i32_u(bh<<3))%64) | cM
	goto cH
k:
	dy = L - Z
	bm = dy & 7
	dz = dy & -8
	if uint32(Z) < uint32(dz) {
		goto cJ
	}
	bn = Z
cK:
	dA = 4
	if uint32(bm) < uint32(dA) {
		goto cL
	}
	lI = int64(*(*uint32)(unsafe.Add(a, uint32(c+bn))))
	O = dA
	cR = lI
cM:
	if uint32(O|1) < uint32(bm) {
		goto cN
	}
	bo = O
	cS = cR
cO:
	if uint32(bo) < uint32(bm) {
		goto cP
	}
	iq = cS
cQ:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	goto bg
a7:
	bk = bj
	goto a8
a9:
	N = 0
	cN = 0
	goto ba
bb:
	ly = int64(*(*uint16)(unsafe.Add(a, uint32(c+N))))
	cO = ly<<(uint(base.I64_extend_i32_u(N<<3))%64) | cN
	bl = N | 2
	goto bc
bd:
	lA = int64(*(*uint8)(unsafe.Add(a, uint32(c+bl))))
	hZ = lA<<(uint(base.I64_extend_i32_u(bl<<3))%64) | cO
	goto be
bf:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	h0 = lB ^ cP
	lC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	h1 = h0 + lC
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lD = *(*int64)(unsafe.Add(a, uint32(b)))
	h3 = h2 + lD
	h4 = base.I64_rotl(h2, int64(13)) ^ h3
	h5 = h1 + h4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h5 ^ base.I64_rotl(h4, int64(17))
	h6 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(h5, h6)
	h7 = h1 ^ base.I64_rotl(h0, int64(16))
	h8 = h7 + base.I64_rotl(h3, h6)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(h7, int64(21)) ^ h8
	*(*int64)(unsafe.Add(a, uint32(b))) = cP ^ h8
	Z = bj
	goto k
cJ:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	lF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	lH = *(*int64)(unsafe.Add(a, uint32(b)))
	cQ = lF
	h9 = lE
	ia = lH
	ib = lG
	bN = Z
cR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ic = *(*int64)(unsafe.Add(a, uint32(c+bN)))
	id = ic ^ ib
	ie = h9 + id
	ig = cQ + ia
	ih = ig ^ base.I64_rotl(cQ, int64(13))
	ii = ie + ih
	ij = ii ^ base.I64_rotl(ih, int64(17))
	ik = ie ^ base.I64_rotl(id, int64(16))
	il = 32
	im = ik + base.I64_rotl(ig, il)
	in = base.I64_rotl(ik, int64(21)) ^ im
	io = base.I64_rotl(ii, il)
	ip = im ^ ic
	bO = bN + 8
	if uint32(bO) < uint32(dz) {
		cQ = ij
		h9 = io
		ia = ip
		ib = in
		bN = bO
		goto cR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = io
	*(*int64)(unsafe.Add(a, uint32(b))) = ip
	bn = bO
	goto cK
cL:
	O = 0
	cR = 0
	goto cM
cN:
	lJ = int64(*(*uint16)(unsafe.Add(a, uint32(c+bn+O))))
	bo = O | 2
	cS = lJ<<(uint(base.I64_extend_i32_u(O<<3))%64) | cR
	goto cO
cP:
	lK = int64(*(*uint8)(unsafe.Add(a, uint32(c+(bo+bn)))))
	iq = lK<<(uint(base.I64_extend_i32_u(bo<<3))%64) | cS
	goto cQ
}
func Fn339(m *base.Module, l0 int32, l1 int64) {
	n := m.M
	var o, p, e, q, r, s, t, u, f, d, g, N, O int64
	var v, w, x, y, z, A, B, C, P, h, i, D, Q, E, F, G int32
	var j, k, H, R, I, l, a, S, J, K, b, c, L int32
	_ = S
	o = -2147483648
	p = l1 - 1
	e = 146097
	q = base.I64_div_s(p, e)
	r = p - q*e
	s = r >> 63
	t = s&e + r
	v = base.I32_wrap_i64(t)
	w = 36524
	x = base.I32_div_u_s(v, w)
	y = v - x*w
	z = 65535
	A = 1461
	B = base.I32_div_u_s(y&z, A)
	C = (y - B*A) & z
	P = base.I32_div_u_s(C, int32(365))
	u = (s+q)*400 + base.I64_extend_i32_u(x*100) + base.I64_extend_i32_u(B<<2) + base.I64_extend_i32_u(P) + base.I64_extend_i32_u(base.B2i32(uint32(C) < 1460)&base.B2i32(uint64(t) < 146096))
	if u <= o {
		f = o
	} else {
		f = u
	}
	if 2147483647 <= f {
		d = 2147483647
	} else {
		d = f
	}
	h = base.I32_wrap_i64(d)
	g = d + 2147483999
	N = base.I64_div_u_s(g, int64(100))
	O = base.I64_div_u_s(g, int64(400))
	i = base.I32_wrap_i64(l1+d*65171+N-(O+int64(uint64(g)>>2))) + 16179
	if 81 <= uint32(i&65535) {
		G = i
		j = h - 78
	} else {
		D = h - 1
		Q = base.I32_rem_s(D, int32(25))
		if Q != 0 {
			E = 3
		} else {
			E = 15
		}
		if E&D != 0 {
			F = 365
		} else {
			F = 366
		}
		G = i + F
		j = h - 79
	}
	k = (G - 80) & 65535
	H = j + 78
	R = base.I32_rem_s(H, int32(25))
	if R != 0 {
		I = 3
	} else {
		I = 15
	}
	if I&H != 0 {
		l = 30
	} else {
		l = 31
	}
	if uint32(k) <= uint32(l) {
		b = k
		c = 1
	} else {
		a = k - l
		if uint32(a) < 32 {
			b = a
			c = 2
		} else {
			if uint32(a) < 63 {
				b = a - 31
				c = 3
			} else {
				if uint32(a) < 94 {
					b = a - 62
					c = 4
				} else {
					if uint32(a) < 125 {
						b = a - 93
						c = 5
					} else {
						if uint32(a) < 156 {
							b = a - 124
							c = 6
						} else {
							if uint32(a) < 186 {
								b = a - 155
								c = 7
							} else {
								if uint32(a) < 216 {
									b = a - 185
									c = 8
								} else {
									if uint32(a) < 246 {
										b = a - 215
										c = 9
									} else {
										if uint32(a) < 276 {
											b = a - 245
											c = 10
										} else {
											if uint32(a) < 306 {
												b = a - 275
												c = 11
											} else {
												S = base.B2i32(335 < uint32(a))
												if 335 < uint32(a) {
													J = 13
												} else {
													J = 12
												}
												if 335 < uint32(a) {
													K = -335
												} else {
													K = -305
												}
												b = a + K
												c = J
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(n, uint32(l0)+4)) = uint8(c)
	*(*int32)(unsafe.Add(n, uint32(l0))) = j
	if 255 < uint32(b) {
		L = 1
	} else {
		L = b
	}
	*(*uint8)(unsafe.Add(n, uint32(l0)+5)) = uint8(L)
	return
}
func Fn347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ac, e, j, ad, ae, p, s, k, t, q, u, v, w, x, y int32
	var z, af, ag, c, A, ah, B, l, C, ai, d, f, D, E, aj, ak int32
	var F, al, am, an, G, ao, ap, H, g, I, J, K, L, N, h, aq int32
	var ar, O, n, P, o, Q, R, S, T, U, V, W, i, X, Y, Z int32
	var aa, ab int32
	var as int64
	r = l1 & 255
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if r == ac {
		goto c
	}
d:
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 75
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 21525133
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 21525268
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	ah = m.G0
	B = 16
	l = ah - B
	m.G0 = l
	C = c + 20
	as = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = as
	ai = m.G0
	d = ai - B
	m.G0 = d
	f = l + 4
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E&A != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	m.StepsLeft = b - 1
	Fn535(m, d, 25335264, an, ao, ap)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(aa)
	m.StepsLeft = b
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(i)
	X = 10
	Y = base.I32_div_u_s(i, X)
	Z = Y<<8 | (i-Y*X|48)&255<<16 + 12365
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	aa = i
	ab = Z
	goto a
f:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	i = W
	goto b
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(h)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+10)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	O = aq<<3&8 | int32(uint32(ar)>>5)
	if O != 0 {
		goto h
	}
	n = 14
i:
	P = base.B2i32(h == n)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(P)
	o = h - base.B2i32(uint32(n) <= uint32(h))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(o)
	Q = 255
	R = 10
	S = base.I32_div_u_s(o&Q, R)
	if h == n {
		goto j
	}
	T = 0
k:
	U = S<<8 | ((o-S*R|48)&Q<<16 | T) + 12365
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	aa = o
	ab = U
	goto a
l:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(N)
	i = N
	goto b
m:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(H)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(g)
	I = 10
	J = base.I32_div_u_s(g, I)
	K = J<<8 | (g-J*I|48)&255<<16 + 12365
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(g)
	m.StepsLeft = b
	return
c:
	switch r - 1 {
	case 0, 2:
		goto g
	default:
		goto l
	case 5:
		goto n
	case 7:
	case 8, 9:
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	if af == l2&255 {
		goto m
	}
	goto d
n:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(e)
	j = 6
	ad = base.B2i32(e == j)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	p = base.B2i32(uint32(j) < uint32(ae))
	s = ad & p
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	k = e - base.B2i32(5 < uint32(e))&p
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(k)
	t = k & 255
	if e == j {
		goto o
	}
	q = base.B2i32(e == 7) & base.B2i32(t == j)
p:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(q)
	u = 10
	v = base.I32_div_u_s(t, u)
	w = (k - v*u | 48) & 255 << 16
	if s != 0 {
		goto q
	}
	x = 0
r:
	y = v<<8 + 12288
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w | x | y | 77
	if q != 0 {
		goto s
	}
	z = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w | z | y | 77
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(k)
	m.StepsLeft = b
	return
o:
	q = p
	goto p
q:
	x = 1275068416
	goto r
s:
	z = 1275068416
	goto t
e:
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32(E) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	m.StepsLeft = b - 1
	Fn535(m, d, 25335236, ak, al, am)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = O
	goto i
j:
	T = 1275068416
	goto k
}
func Fn517(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, p, q, r, s, t, u, v, w, x, y, z, A, c, B, i int32
	var C, D, E, j, g, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, d, S, k, T, U, V, l, W, h, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, e, av, n, aw, ax, ay, o int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if f == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		if p != 0 {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+156))
			m.StepsLeft = b - 1
			Fn1062(m, q)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		r = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		if r != 0 {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+168))
			m.StepsLeft = b - 1
			Fn1062(m, s)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		t = *(*int32)(unsafe.Add(a, uint32(l0)+188))
		if t != 0 {
			u = *(*int32)(unsafe.Add(a, uint32(l0)+180))
			m.StepsLeft = b - 1
			Fn1062(m, u)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		v = *(*int32)(unsafe.Add(a, uint32(l0)+200))
		if v != 0 {
			w = *(*int32)(unsafe.Add(a, uint32(l0)+192))
			m.StepsLeft = b - 1
			Fn1062(m, w)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		x = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if x != 0 {
			y = *(*int32)(unsafe.Add(a, uint32(l0)+204))
			m.StepsLeft = b - 1
			Fn1062(m, y)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		z = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		if z != 0 {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+216))
			m.StepsLeft = b - 1
			Fn1062(m, A)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if f == 25338986 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 25338986
			c = f - 8
			B = *(*int32)(unsafe.Add(a, uint32(c)))
			i = B - 1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(c)+12))
				if C != 0 {
					D = *(*int32)(unsafe.Add(a, uint32(c)+8))
					m.StepsLeft = b - 1
					Fn1062(m, D)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if c == -1 {
				} else {
					E = *(*int32)(unsafe.Add(a, uint32(c)+4))
					j = E - 1
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
					if j != 0 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, c)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if g == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+252))
		if F != 0 {
			G = *(*int32)(unsafe.Add(a, uint32(l0)+244))
			m.StepsLeft = b - 1
			Fn1062(m, G)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		H = *(*int32)(unsafe.Add(a, uint32(l0)+264))
		if H != 0 {
			I = *(*int32)(unsafe.Add(a, uint32(l0)+256))
			m.StepsLeft = b - 1
			Fn1062(m, I)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		J = *(*int32)(unsafe.Add(a, uint32(l0)+276))
		if J != 0 {
			K = *(*int32)(unsafe.Add(a, uint32(l0)+268))
			m.StepsLeft = b - 1
			Fn1062(m, K)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		L = *(*int32)(unsafe.Add(a, uint32(l0)+288))
		if L != 0 {
			N = *(*int32)(unsafe.Add(a, uint32(l0)+280))
			m.StepsLeft = b - 1
			Fn1062(m, N)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		O = *(*int32)(unsafe.Add(a, uint32(l0)+300))
		if O != 0 {
			P = *(*int32)(unsafe.Add(a, uint32(l0)+292))
			m.StepsLeft = b - 1
			Fn1062(m, P)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+312))
		if Q != 0 {
			R = *(*int32)(unsafe.Add(a, uint32(l0)+304))
			m.StepsLeft = b - 1
			Fn1062(m, R)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		if g == 25338986 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 25338986
			d = g - 8
			S = *(*int32)(unsafe.Add(a, uint32(d)))
			k = S - 1
			*(*int32)(unsafe.Add(a, uint32(d))) = k
			if k != 0 {
			} else {
				T = *(*int32)(unsafe.Add(a, uint32(d)+12))
				if T != 0 {
					U = *(*int32)(unsafe.Add(a, uint32(d)+8))
					m.StepsLeft = b - 1
					Fn1062(m, U)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if d == -1 {
				} else {
					V = *(*int32)(unsafe.Add(a, uint32(d)+4))
					l = V - 1
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
					if l != 0 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, d)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
		}
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if h == 0 {
		} else {
			X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			if X != 0 {
				Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				m.StepsLeft = b - 1
				Fn1062(m, Y)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			if Z != 0 {
				aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				m.StepsLeft = b - 1
				Fn1062(m, aa)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			if ab != 0 {
				ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
				m.StepsLeft = b - 1
				Fn1062(m, ac)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			if ad != 0 {
				ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
				m.StepsLeft = b - 1
				Fn1062(m, ae)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
			if af != 0 {
				ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
				m.StepsLeft = b - 1
				Fn1062(m, ag)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			ah = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			if ah != 0 {
				ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
				m.StepsLeft = b - 1
				Fn1062(m, ai)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
			if aj != 0 {
				ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
				m.StepsLeft = b - 1
				Fn1062(m, ak)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			al = *(*int32)(unsafe.Add(a, uint32(l0)+100))
			if al != 0 {
				am = *(*int32)(unsafe.Add(a, uint32(l0)+92))
				m.StepsLeft = b - 1
				Fn1062(m, am)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			an = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			if an != 0 {
				ao = *(*int32)(unsafe.Add(a, uint32(l0)+104))
				m.StepsLeft = b - 1
				Fn1062(m, ao)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			ap = *(*int32)(unsafe.Add(a, uint32(l0)+124))
			if ap != 0 {
				aq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
				m.StepsLeft = b - 1
				Fn1062(m, aq)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			ar = *(*int32)(unsafe.Add(a, uint32(l0)+136))
			if ar != 0 {
				as = *(*int32)(unsafe.Add(a, uint32(l0)+128))
				m.StepsLeft = b - 1
				Fn1062(m, as)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			at = *(*int32)(unsafe.Add(a, uint32(l0)+148))
			if at != 0 {
				au = *(*int32)(unsafe.Add(a, uint32(l0)+140))
				m.StepsLeft = b - 1
				Fn1062(m, au)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			if h == 25338986 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25338986
				e = h - 8
				av = *(*int32)(unsafe.Add(a, uint32(e)))
				n = av - 1
				*(*int32)(unsafe.Add(a, uint32(e))) = n
				if n != 0 {
				} else {
					aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
					if aw != 0 {
						ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
						m.StepsLeft = b - 1
						Fn1062(m, ax)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if e == -1 {
					} else {
						ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
						o = ay - 1
						*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
						if o != 0 {
						} else {
							m.StepsLeft = b - 1
							Fn1062(m, e)
							a = m.M
							b = m.StepsLeft
						}
					}
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, s, i, h, t, S, u, v, w, T, U, x, e, f, y int32
	var z, j, A, l, B, C, D, E, F, g, n, G, H, o, I, J int32
	var p, K, L, q, N, O, V, P, Q, W, k, r, X, R, Y, Z int32
	var aa int32
	_, _ = S, X
	c = m.G0
	d = c + -64
	m.G0 = d
	s = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = i & 74
	if h == s {
		goto e
	}
	t = 10
f:
	S = base.B2i32(h == 64)
	if h == 64 {
		goto g
	}
	u = t
h:
	v = c + -13
	w = 0
	if base.B2i32(l3 == w)|base.B2i32(i&512 == w) != 0 {
		e = v
		goto a
	}
	if h == 64 {
		goto i
	}
	if h != 8 {
		e = v
		goto a
	}
	U = 48
	*(*uint8)(unsafe.Add(a, uint32(d)+51)) = uint8(U)
	if i&16384 != 0 {
		goto j
	}
	x = 120
k:
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(x)
	e = c + -11
a:
	m.StepsLeft = b - 1
	Fn732(m, c+-24, e, d - -64, l3, u)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(d)+40))
	y = 16392
	if base.B2i32(f == e)|base.B2i32(i&y != y) != 0 {
		goto d
	}
	z = (f - e) & 3
	if z != 0 {
		goto l
	}
	F = e
m:
	if 4294967292 < uint32(e-f) {
		goto d
	}
	g = F
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((n-97)&255) < 6 {
		goto o
	}
	G = n
p:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(G)
	H = g + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32((o-97)&255) < 6 {
		goto q
	}
	I = o
r:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(I)
	J = g + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32((p-97)&255) < 6 {
		goto s
	}
	K = p
t:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	L = g + 3
	q = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((q-97)&255) < 6 {
		goto u
	}
	N = q
v:
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
	O = g + 4
	if O != f {
		g = O
		goto n
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = V&176 - 16
	if P != 0 {
		goto w
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	switch Q - 43 {
	case 0, 2:
		goto x
	default:
	}
	if base.B2i32(Q != 48)|base.B2i32(f-(c+-13) < 2) != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if W|32 != 120 {
		goto b
	}
	k = c + -11
c:
	r = c + -60
	m.StepsLeft = b - 1
	X = Fn805(m, r, l1+28)
	a = m.M
	b = m.StepsLeft
	R = c + -48
	m.StepsLeft = b - 1
	Fn733(m, c+-13, k, f, R, c+-52, c+-56, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn806(m, r)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	aa = Fn734(m, l0, R, Y, Z, l1, l2)
	a = m.M
	b = m.StepsLeft
	m.G0 = d - -64
	m.StepsLeft = b
	return aa
e:
	t = 16
	goto f
g:
	u = s
	goto h
i:
	T = 48
	*(*uint8)(unsafe.Add(a, uint32(d)+51)) = uint8(T)
	e = c + -12
	goto a
j:
	x = 88
	goto k
l:
	j = e
	A = z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((l-97)&255) < 6 {
		goto z
	}
	B = l
A:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(B)
	C = 1
	D = j + C
	E = A - C
	if E != 0 {
		j = D
		A = E
		goto y
	}
	F = D
	goto m
z:
	B = l - 32
	goto A
o:
	G = n - 32
	goto p
q:
	I = o - 32
	goto r
s:
	K = p - 32
	goto t
u:
	N = q - 32
	goto v
b:
	k = c + -13
	goto c
w:
	if P != 16 {
		goto b
	}
	k = f
	goto c
x:
	k = c + -12
	goto c
}
func Fn739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, b, s, h, g, t, S, u, k, T, U, v, d, e, w, x int32
	var i, y, l, z, A, B, C, D, f, n, E, F, o, G, H, p int32
	var I, J, q, K, L, V, N, O, P, W, j, r, X, Q, Y, Z int32
	var aa int32
	_, _ = S, X
	R = m.G0
	b = R - 112
	m.G0 = b
	s = 8
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = h & 74
	if g == s {
		goto e
	}
	t = 10
f:
	S = base.B2i32(g == 64)
	if g == 64 {
		goto g
	}
	u = t
h:
	k = b + 80
	if base.B2i32(h&512 == 0)|base.B2i32(l4 == 0) != 0 {
		d = k
		goto a
	}
	if g == 64 {
		goto i
	}
	if g != 8 {
		d = k
		goto a
	}
	U = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(U)
	if h&16384 != 0 {
		goto j
	}
	v = 120
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+81)) = uint8(v)
	d = b + 80 | 2
a:
	m.StepsLeft = c - 1
	Fn736(m, b+72, d, b+104, l4, u)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = 16392
	if base.B2i32(e == d)|base.B2i32(h&w != w) != 0 {
		goto d
	}
	x = (e - d) & 3
	if x != 0 {
		goto l
	}
	D = d
m:
	if 4294967292 < uint32(d-e) {
		goto d
	}
	f = D
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((n-97)&255) < 6 {
		goto o
	}
	E = n
p:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	F = f + 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((o-97)&255) < 6 {
		goto q
	}
	G = o
r:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	H = f + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32((p-97)&255) < 6 {
		goto s
	}
	I = p
t:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(I)
	J = f + 3
	q = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32((q-97)&255) < 6 {
		goto u
	}
	K = q
v:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	L = f + 4
	if L != e {
		f = L
		goto n
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = V&176 - 16
	if N != 0 {
		goto w
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	switch O - 43 {
	case 0, 2:
		goto x
	default:
	}
	P = b + 80
	if base.B2i32(O != 48)|base.B2i32(e-P < 2) != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if W|32 != 120 {
		goto b
	}
	j = P | 2
c:
	r = b + 4
	m.StepsLeft = c - 1
	X = Fn805(m, r, l2+28)
	a = m.M
	c = m.StepsLeft
	Q = b + 16
	m.StepsLeft = c - 1
	Fn733(m, b+80, j, e, Q, b+12, b+8, r)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn806(m, r)
	a = m.M
	c = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	aa = Fn734(m, l1, Q, Y, Z, l2, l3)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 112
	m.StepsLeft = c
	return aa
e:
	t = 16
	goto f
g:
	u = s
	goto h
i:
	T = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(T)
	d = k | 1
	goto a
j:
	v = 88
	goto k
l:
	i = d
	y = x
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((l-97)&255) < 6 {
		goto z
	}
	z = l
A:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(z)
	A = 1
	B = i + A
	C = y - A
	if C != 0 {
		i = B
		y = C
		goto y
	}
	D = B
	goto m
z:
	z = l - 32
	goto A
o:
	E = n - 32
	goto p
q:
	G = o - 32
	goto r
s:
	I = p - 32
	goto t
u:
	K = q - 32
	goto v
b:
	j = b + 80
	goto c
w:
	if N != 16 {
		goto b
	}
	j = e
	goto c
x:
	j = b + 80 | 1
	goto c
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var R, b, r, h, g, s, S, t, u, v, T, U, w, d, e, x int32
	var y, i, z, k, A, B, C, D, E, f, l, F, G, n, H, I int32
	var o, J, K, p, L, N, V, O, P, W, j, q, X, Q, Y, Z int32
	var aa int32
	_, _ = S, X
	R = m.G0
	b = R - 144
	m.G0 = b
	r = 8
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = h & 74
	if g == r {
		goto e
	}
	s = 10
f:
	S = base.B2i32(g == 64)
	if g == 64 {
		goto g
	}
	t = s
h:
	u = b + 131
	v = 0
	if base.B2i32(l3 == v)|base.B2i32(h&512 == v) != 0 {
		d = u
		goto a
	}
	if g == 64 {
		goto i
	}
	if g != 8 {
		d = u
		goto a
	}
	U = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+131)) = uint8(U)
	if h&16384 != 0 {
		goto j
	}
	w = 120
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(w)
	d = b + 133
a:
	m.StepsLeft = c - 1
	Fn732(m, b+120, d, b+144, l3, t)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	x = 16392
	if base.B2i32(e == d)|base.B2i32(h&x != x) != 0 {
		goto d
	}
	y = (e - d) & 3
	if y != 0 {
		goto l
	}
	E = d
m:
	if 4294967292 < uint32(d-e) {
		goto d
	}
	f = E
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((l-97)&255) < 6 {
		goto o
	}
	F = l
p:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	G = f + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if uint32((n-97)&255) < 6 {
		goto q
	}
	H = n
r:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
	I = f + 2
	o = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if uint32((o-97)&255) < 6 {
		goto s
	}
	J = o
t:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(J)
	K = f + 3
	p = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((p-97)&255) < 6 {
		goto u
	}
	L = p
v:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
	N = f + 4
	if N != e {
		f = N
		goto n
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = V&176 - 16
	if O != 0 {
		goto w
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+131)))
	switch P - 43 {
	case 0, 2:
		goto x
	default:
	}
	if base.B2i32(P != 48)|base.B2i32(e-(b+131) < 2) != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if W|32 != 120 {
		goto b
	}
	j = b + 133
c:
	q = b + 4
	m.StepsLeft = c - 1
	X = Fn805(m, q, l1+28)
	a = m.M
	c = m.StepsLeft
	Q = b + 16
	m.StepsLeft = c - 1
	Fn748(m, b+131, j, e, Q, b+12, b+8, q)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn806(m, q)
	a = m.M
	c = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	aa = Fn749(m, l0, Q, Y, Z, l1, l2)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 144
	m.StepsLeft = c
	return aa
e:
	s = 16
	goto f
g:
	t = r
	goto h
i:
	T = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+131)) = uint8(T)
	d = b + 132
	goto a
j:
	w = 88
	goto k
l:
	i = d
	z = y
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((k-97)&255) < 6 {
		goto z
	}
	A = k
A:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(A)
	B = 1
	C = i + B
	D = z - B
	if D != 0 {
		i = C
		z = D
		goto y
	}
	E = C
	goto m
z:
	A = k - 32
	goto A
o:
	F = l - 32
	goto p
q:
	H = n - 32
	goto r
s:
	J = o - 32
	goto t
u:
	L = p - 32
	goto v
b:
	j = b + 131
	goto c
w:
	if O != 16 {
		goto b
	}
	j = e
	goto c
x:
	j = b + 132
	goto c
}
func Fn952(m *base.Module) int32 {
	var u uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, v, c, i, j, k, l, n, o, p, q, w, x, f, y, r int32
	var z, A, B, C, D, E, s, t, g, d, F, G, h, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	_, _ = x, I
	e = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	m.StepsLeft = b - 1
	Fn1029(m, 25950048)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn951(m, e, 8572277)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if i == -1 {
		d = e
	} else {
		m.StepsLeft = b - 1
		j = Fn951(m, 1, 8572277)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
		if j == -1 {
			d = e
		} else {
			m.StepsLeft = b - 1
			k = Fn951(m, 2, 8572277)
			a = m.M
			b = m.StepsLeft
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
			if k == -1 {
				d = e
			} else {
				m.StepsLeft = b - 1
				l = Fn951(m, 3, 8572277)
				a = m.M
				b = m.StepsLeft
				*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
				if l == -1 {
					d = e
				} else {
					m.StepsLeft = b - 1
					n = Fn951(m, 4, 8572277)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
					if n == -1 {
						d = e
					} else {
						m.StepsLeft = b - 1
						o = Fn951(m, 5, 8572277)
						a = m.M
						b = m.StepsLeft
						*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
						if o == -1 {
							d = e
						} else {
							J = *(*int64)(unsafe.Add(a, uint32(c)+8))
							K = *(*int64)(unsafe.Add(a, _consts[1]))
							p = c + 16
							L = *(*int64)(unsafe.Add(a, uint32(p)))
							N = *(*int64)(unsafe.Add(a, _consts[2]))
							q = c + 24
							O = *(*int64)(unsafe.Add(a, uint32(q)))
							P = *(*int64)(unsafe.Add(a, _consts[3]))
							if J^K|(L^N)|(O^P) == 0 {
								d = 25352632
							} else {
								Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
								R = *(*int64)(unsafe.Add(a, _consts[4]))
								S = *(*int64)(unsafe.Add(a, uint32(p)))
								T = *(*int64)(unsafe.Add(a, _consts[5]))
								U = *(*int64)(unsafe.Add(a, uint32(q)))
								V = *(*int64)(unsafe.Add(a, _consts[6]))
								if Q^R|(S^T)|(U^V) == 0 {
									d = 25352656
								} else {
									w = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
									if w == 0 {
										x = 25950056
										f = 8637602
										m.StepsLeft = b - 1
										y = Fn951(m, 0, f)
										a = m.M
										b = m.StepsLeft
										*(*int32)(unsafe.Add(a, _consts[8])) = y
										r = 1
										m.StepsLeft = b - 1
										z = Fn951(m, r, f)
										a = m.M
										b = m.StepsLeft
										*(*int32)(unsafe.Add(a, _consts[9])) = z
										m.StepsLeft = b - 1
										A = Fn951(m, 2, f)
										a = m.M
										b = m.StepsLeft
										*(*int32)(unsafe.Add(a, _consts[10])) = A
										m.StepsLeft = b - 1
										B = Fn951(m, 3, f)
										a = m.M
										b = m.StepsLeft
										*(*int32)(unsafe.Add(a, _consts[11])) = B
										m.StepsLeft = b - 1
										C = Fn951(m, 4, f)
										a = m.M
										b = m.StepsLeft
										*(*int32)(unsafe.Add(a, _consts[12])) = C
										m.StepsLeft = b - 1
										D = Fn951(m, 5, f)
										a = m.M
										b = m.StepsLeft
										*(*int32)(unsafe.Add(a, _consts[13])) = D
										*(*uint8)(unsafe.Add(a, _consts[7])) = uint8(r)
										E = *(*int32)(unsafe.Add(a, _consts[8]))
										*(*int32)(unsafe.Add(a, _consts[14])) = E
									} else {
									}
									W = *(*int64)(unsafe.Add(a, uint32(c)+8))
									X = *(*int64)(unsafe.Add(a, _consts[8]))
									s = c + 16
									Y = *(*int64)(unsafe.Add(a, uint32(s)))
									Z = *(*int64)(unsafe.Add(a, _consts[10]))
									t = c + 24
									aa = *(*int64)(unsafe.Add(a, uint32(t)))
									ab = *(*int64)(unsafe.Add(a, _consts[12]))
									if W^X|(Y^Z)|(aa^ab) == 0 {
										d = 25950056
									} else {
										ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
										ad = *(*int64)(unsafe.Add(a, _consts[14]))
										ae = *(*int64)(unsafe.Add(a, uint32(s)))
										af = *(*int64)(unsafe.Add(a, _consts[15]))
										ag = *(*int64)(unsafe.Add(a, uint32(t)))
										ah = *(*int64)(unsafe.Add(a, _consts[16]))
										if ac^ad|(ae^af)|(ag^ah) == 0 {
											d = 25950080
										} else {
											m.StepsLeft = b - 1
											g = Fn1061(m, 24)
											a = m.M
											b = m.StepsLeft
											if g == 0 {
												d = e
											} else {
												ai = *(*int64)(unsafe.Add(a, uint32(c)+24))
												*(*int64)(unsafe.Add(a, uint32(g)+16)) = ai
												aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
												*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
												ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
												*(*int64)(unsafe.Add(a, uint32(g))) = ak
												d = g
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	F = 25950048
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	if 0 <= G {
	} else {
		for {
			u++
			if u&16383 == 0 {
				base.SpinRelax()
			}
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = *(*int32)(unsafe.Add(a, _consts[17]))
			H = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[17])), base.Ui32(h), base.Ui32(h+2147483647)))
			if h != H {
				continue
			}
			break
			break
		}
		if h == -2147483647 {
		} else {
			I = base.AtomicNotify(m, F, int32(0), int32(1))
		}
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return d
}
func Fn1106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, Q, v, i, R, j, k, l, f, F, n, S, o, p, G int32
	var q, T, d, e, r, H, w, U, x, g, V, I, W, X, y, z int32
	var Y, Z, aa, ab, ac, ad, ae, af, s, A, ag, B, J, ah, K, L int32
	var t, N, C, ai, D, aj, ak, al, am, an, ao, ap, aq, u, E, O int32
	var P int32
	_, _, _ = Q, R, S
	if l1 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == l0+20 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f-1073741821) < 3221225474 {
		goto a
	}
	F = f + 1
	if F == 0 {
		goto a
	}
	n = 0 - base.I32_clz(F-1)
	S = base.B2i32(28 < uint32(n&31))
	if 28 < uint32(n&31) {
		goto h
	}
	if 28 < uint32(n&31) {
		goto q
	}
	o = int32(8) << (uint(n) % 32)
r:
	if o < 0 {
		goto h
	}
	if uint32(o) < 134217729 {
		q = o
		goto b
	}
h:
	if f == 0 {
		goto s
	}
	if 536870911 < uint32(f) {
		goto a
	}
	p = 1
	G = f << 2
	d = f<<(uint(p)%32) | base.B2i32(uint32(p) < uint32(p<<(uint(0-base.I32_clz(G-p))%32)-G))
	e = l
c:
	if e != l0+20 {
		goto t
	}
	r = d << 1
	m.StepsLeft = b - 1
	H = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		B = H
		J = e
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w&1 != 0 {
		goto u
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+73)) = uint8(U)
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b
	return P
t:
	L = 1
	t = d << (uint(L) % 32)
	m.StepsLeft = b - 1
	N = Fn1064(m, e, t)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		O = N
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C&1 == 0 {
		goto v
	}
	D = C & -2
	aj = *(*int32)(unsafe.Add(a, uint32(D)+112))
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak+172)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+112))
	an = *(*int32)(unsafe.Add(a, uint32(am)+968))
	if an != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, aj+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = ah << 1
	if K != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	m.StepsLeft = b
	return 1
u:
	y = 0
	z = w & -2
	Y = *(*int32)(unsafe.Add(a, uint32(z)+112))
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+968))
	if ac != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, Y+832)
	a = m.M
	b = m.StepsLeft
	switch y {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x&1 != 0 {
		goto E
	}
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+74)) = uint8(X)
	m.StepsLeft = b
	return 0
b:
	if q == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = q
	e = T
	goto c
o:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = l1 + h
	if 1073741821 < uint32(c) {
		goto a
	}
	Q = base.B2i32(uint32(c) < uint32(h))
	if uint32(c) < uint32(h) {
		goto a
	}
	if uint32(c) < uint32(h) {
		goto F
	}
	v = c
G:
	if v < 0 {
		goto a
	}
	i = 0 - base.I32_clz(v-1)
	R = base.B2i32(28 < uint32(i&31))
	if 28 < uint32(i&31) {
		goto l
	}
	if 28 < uint32(i&31) {
		goto H
	}
	j = int32(8) << (uint(i) % 32)
I:
	if j < 0 {
		goto l
	}
	if uint32(j) < 134217729 {
		q = j
		goto b
	}
l:
	if 536870911 < uint32(c) {
		goto a
	}
	k = 1
	q = int32(uint32(k<<(uint(0-base.I32_clz(c<<(uint(k)%32)-k))%32)) >> (uint(k) % 32))
	goto b
F:
	v = 0
	goto G
H:
	j = 0
	goto I
p:
	d = 64
	e = l
	goto c
q:
	o = 0
	goto r
s:
	d = 1
	e = l
	goto c
E:
	g = x & -2
	if g != 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return 0
J:
	V = *(*int32)(unsafe.Add(a, uint32(g)+160))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = V + I
	m.StepsLeft = b - 1
	Fn1069(m, g, 129, 0)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = W - I
	goto K
L:
	if A == 0 {
		P = y
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = A
	J = ag
	goto i
m:
	goto L
e:
	A = 0
	goto m
f:
	if s != 0 {
		A = s
		goto m
	}
	if z == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, z)
	a = m.M
	b = m.StepsLeft
	goto e
B:
	m.StepsLeft = b - 1
	af = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	s = af
	goto f
D:
	m.StepsLeft = b - 1
	ae = Fn1064(m, y, r)
	a = m.M
	b = m.StepsLeft
	s = ae
	goto f
C:
	m.StepsLeft = b - 1
	ad = Fn1063(m, r, 1)
	a = m.M
	b = m.StepsLeft
	s = ad
	goto f
z:
	base.MemoryCopy(m, B, J, K)
	goto A
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	P = L
	goto j
v:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+73)) = uint8(ai)
	m.StepsLeft = b
	return 0
M:
	if E != 0 {
		O = E
		goto k
	}
	m.StepsLeft = b
	return 0
n:
	goto M
d:
	E = 0
	goto n
g:
	if u != 0 {
		E = u
		goto n
	}
	if D == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6684(m, D)
	a = m.M
	b = m.StepsLeft
	goto d
w:
	m.StepsLeft = b - 1
	aq = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	u = aq
	goto g
y:
	m.StepsLeft = b - 1
	ap = Fn1064(m, e, t)
	a = m.M
	b = m.StepsLeft
	u = ap
	goto g
x:
	m.StepsLeft = b - 1
	ao = Fn1063(m, t, 1)
	a = m.M
	b = m.StepsLeft
	u = ao
	goto g
}
func Fn1232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, O, b, r, s, P, Q, h, k, R, S, T, t, U, g, u int32
	var V, W, X, Y, Z, aa, d, l, ab, v, ac, w, n, ad, ae, x int32
	var y, af, ag, z, ah, A, B, ai, aj, C, ak, i, al, o, am, an int32
	var ao, e, ap, D, E, F, G, H, aq, ar, as, at, I, au, p, av int32
	var aw, ax, ay, q int32
	var az, f, J, K int64
	var L, N float64
	j = 0
	O = m.G0
	b = O - 32
	m.G0 = b
	r = l2 + 16
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if l1 == j {
		e = j
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(r)))
	J = f & -4294967296
	if J != -541165879296 {
		goto h
	}
	e = base.B2i32(base.I32_wrap_i64(f) != 0)
a:
	if az == -506806140923 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(e) | -515396075520
	q = 1
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return q
j:
	if f&-17179869184 == -532575944704 {
		e = j
		goto a
	}
	if uint64(f) <= 18446743528248705023 {
		goto k
	}
	K = int64(uint64(f+498216206336) >> 32)
	if uint64(K) <= 3 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if J != -515396075520 {
		goto j
	}
	e = base.B2i32(base.I32_wrap_i64(f) != 0)
	goto a
k:
	L = base.F64_reinterpret_i64(f)
	N = float64(0)
	e = base.F64_gt(L, N) | base.F64_lt(L, N)
	goto a
m:
	h = base.I32_wrap_i64(f)
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if R&48 != 0 {
		o = k
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T != 25437567 {
		o = k
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if U&48 != 0 {
		i = h
		goto c
	}
	g = h
	u = t
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if W != 25437567 {
		i = g
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+672))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if Y == aa {
		i = g
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if d == 0 {
		goto b
	}
	l = d & -1048576
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if ab != 0 {
		goto b
	}
	v = l - -64
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(d)>>6)&16380-256)))))
	w = int32(uint32(d) >> 3)
	if int32(uint32(ac)>>(uint(w)%32))&1 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if ad != 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ah == 1 {
		goto b
	}
	A = 1
	B = w&131071 + A
	ai = 0
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(B)>>3)&32764-256)))))
	if int32(uint32(aj)>>(uint(B)%32))&A == ai {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, d)
	a = m.M
	c = m.StepsLeft
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ak&48 == 0 {
		g = d
		u = C
		goto n
	}
	i = d
c:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	o = al
e:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	e = base.B2i32(ao&64 == 0)
	goto a
l:
	s = 1
	switch base.I32_wrap_i64(K) - s {
	case 0:
	case 1:
		goto p
	case 2:
		e = s
		goto a
	default:
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))+4))
	e = base.B2i32(Q != 0)
	goto a
p:
	P = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))+4))
	e = base.B2i32(P != 0)
	goto a
o:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+4))
	x = 7
	y = d & x
	if y == x {
		goto q
	}
	z = y
r:
	m.StepsLeft = c - 1
	Fn3508(m, ae, d&-8, z)
	a = m.M
	c = m.StepsLeft
	goto b
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[19])))
	z = ag
	goto r
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	q = 0
	goto d
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	E = 12
	F = l0 + E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	G = b + E
	H = *(*int32)(unsafe.Add(a, uint32(r+l1<<3)))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H != aq {
		goto s
	}
g:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	au = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	m.StepsLeft = c - 1
	p = Fn6851(m, l0, 25358648, G, b+16)
	a = m.M
	c = m.StepsLeft
	if p == I {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p+16))) = base.I64_extend_i32_u(e) | -515396075520
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(p) | -498216206336
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	q = 1
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	m.StepsLeft = c - 1
	ar = Fn6852(m, l0, b+24, 5, G)
	a = m.M
	c = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if ar == 0 {
		goto f
	}
	goto g
	goto g
}
func Fn1359(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, b, ai, aj, u, x, g, d, y, h, ak, al, am, an, z, ao int32
	var A, ap, aq, ar, as, B, C, D, E, o, at, p, au, F, i, av int32
	var aw, ax, ay, G, az, aA, aB, aC, aD, aE, H, I, J, K, q, aF int32
	var aG, aH, aI, r, e, aJ, L, j, aK, aL, aM, aN, N, aO, O, aP int32
	var aQ, aR, aS, aT, aU, P, Q, R, S, l, aV, aW, aX, aY, aZ, s int32
	var T, k, a0, a1, a2, a3, U, a4, a5, a6, V, a7, a8, a9, W, X int32
	var Y, Z, ba, v, aa, bb, bc, bd, be, n, bf, ab, bg, ac, bh, bi int32
	var bj, t, bk, f, bl, ad, ae, af int32
	var w, bm, ag, bn, bo int64
	_, _ = au, aJ
	ah = m.G0
	b = ah - 128
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(ai-8)))
	if w&-4294967296 != -515396075520 {
		goto i
	}
	ag = w
j:
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 25954168
	aj = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 343597383688
	u = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	x = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 | x
	g = 0
	d = b + 12
	y = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ak == x {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aq-h) <= 12 {
		goto l
	}
	B = h
m:
	C = B + 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	if uint32(h) <= uint32(C) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(w)+16))))
	ag = bm
	goto j
o:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	switch bl - 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
b:
	m.G0 = b + 128
	m.StepsLeft = c
	return f
c:
	if p == 0 {
		f = g
		goto a
	}
	if base.I32_wrap_i64(ag) != 0 {
		goto r
	}
	e = b + 12
	aJ = 8505038
	L = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if aK == 1 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aS-j) <= 4 {
		goto t
	}
	P = j
u:
	Q = P + 5
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	if uint32(j) <= uint32(Q) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
k:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(al) < uint32(h+13) {
		goto w
	}
	z = h
x:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = z + ao
	bn = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(A)+5)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(A))) = bo
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap + 13
	p = 1
	goto c
w:
	m.StepsLeft = c - 1
	am = Fn1105(m, y, 13)
	a = m.M
	c = m.StepsLeft
	if am != 0 {
		an = *(*int32)(unsafe.Add(a, uint32(d)+16))
		z = an
		goto x
	}
	p = 0
	goto c
l:
	m.StepsLeft = c - 1
	ar = Fn1106(m, y, 13)
	a = m.M
	c = m.StepsLeft
	if ar != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(d)+16))
		B = as
		goto m
	}
	p = 0
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != 0 {
		goto y
	}
	E = 2
z:
	o = h<<1 + E
	at = 40
	*(*uint16)(unsafe.Add(a, uint32(o)+24)) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 30962664056619116
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 31244199160578080
	*(*int64)(unsafe.Add(a, uint32(o))) = 33495956027473960
	p = 1
	goto c
y:
	E = D
	goto z
f:
	T = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 1 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(a7-k) <= 1 {
		goto B
	}
	W = k
C:
	X = W + 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	if uint32(X) < uint32(k) {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y != 0 {
		goto D
	}
	Z = 2
E:
	*(*int32)(unsafe.Add(a, uint32(k<<1+Z))) = 2687017
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = ba
F:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if aa == v {
		goto G
	}
	if 1073741823 <= uint32(v-aa) {
		goto H
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bh == 1 {
		goto I
	}
	m.StepsLeft = c - 1
	bj = Fn5138(m, b+12, ac, 0)
	a = m.M
	c = m.StepsLeft
	t = bj
g:
	if t == 0 {
		f = g
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(bk-16))) = base.I64_extend_i32_u(t) | -489626271744
	f = 1
	goto a
r:
	au = 8500503
	F = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if av == 1 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aC-i) <= 3 {
		goto K
	}
	H = i
L:
	I = H + 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	if uint32(i) <= uint32(I) {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if r != 0 {
		goto f
	}
	f = g
	goto a
J:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aw) < uint32(i+4) {
		goto N
	}
	G = i
O:
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(G+az))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aB + 4
	r = 1
	goto d
N:
	m.StepsLeft = c - 1
	ax = Fn1105(m, F, 4)
	a = m.M
	c = m.StepsLeft
	if ax != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
		G = ay
		goto O
	}
	r = 0
	goto d
K:
	m.StepsLeft = c - 1
	aD = Fn1106(m, F, 4)
	a = m.M
	c = m.StepsLeft
	if aD != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
		H = aE
		goto L
	}
	r = 0
	goto d
M:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != 0 {
		goto P
	}
	K = 2
Q:
	q = i<<1 + K
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(aI)
	r = 1
	goto d
P:
	K = J
	goto Q
e:
	if s == 0 {
		f = g
		goto a
	}
	goto f
s:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aL) < uint32(j+5) {
		goto R
	}
	N = j
S:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = N + aO
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(O)+4)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aR + 5
	s = 1
	goto e
R:
	m.StepsLeft = c - 1
	aM = Fn1105(m, L, 5)
	a = m.M
	c = m.StepsLeft
	if aM != 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
		N = aN
		goto S
	}
	s = 0
	goto e
t:
	m.StepsLeft = c - 1
	aT = Fn1106(m, L, 5)
	a = m.M
	c = m.StepsLeft
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
		P = aU
		goto u
	}
	s = 0
	goto e
v:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R != 0 {
		goto T
	}
	S = 2
U:
	l = j<<1 + S
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(aZ)
	s = 1
	goto e
T:
	S = R
	goto U
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(a1) < uint32(k+2) {
		goto V
	}
	U = k
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a5 = 10537
	*(*uint16)(unsafe.Add(a, uint32(U+a4))) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = a6 + 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	v = V
	goto F
V:
	m.StepsLeft = c - 1
	a2 = Fn1105(m, T, 2)
	a = m.M
	c = m.StepsLeft
	if a2 == 0 {
		f = g
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = a3
	goto W
B:
	m.StepsLeft = c - 1
	a8 = Fn1106(m, T, 2)
	a = m.M
	c = m.StepsLeft
	if a8 == 0 {
		f = g
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = a9
	goto C
D:
	Z = Y
	goto E
G:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+112))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[31])))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+448))
	t = be
	goto g
H:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+160))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = bf + ab
	m.StepsLeft = c - 1
	Fn11038(m, n, 129, 0, ab)
	a = m.M
	c = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(n)+160))
	*(*int32)(unsafe.Add(a, uint32(n)+160)) = bg - 1
	f = g
	goto a
I:
	m.StepsLeft = c - 1
	bi = Fn5137(m, b+12, ac, 0)
	a = m.M
	c = m.StepsLeft
	t = bi
	goto g
h:
	m.StepsLeft = c - 1
	Fn1062(m, af)
	a = m.M
	c = m.StepsLeft
	goto b
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae == u {
		goto b
	}
	af = ae
	goto h
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ad != u {
		af = ad
		goto h
	}
	goto b
	goto b
}
func Fn1371(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, r, s, t, e, u, v, w, f, g, x, y, z, h, A int32
	var B int32
	var i, j, C, k, l, D, n, o, E, p, q, F int64
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	i = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if 18446743571198377984 <= uint64(i) {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
		r = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(r)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if s == 0 {
		} else {
			j = *(*int64)(unsafe.Add(a, uint32(b)+24))
			C = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if j == C {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
			}
		}
		t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		e = t + 1
	} else {
		e = 1
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if 18446743571198377984 <= uint64(k) {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
		u = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(u)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if v == 0 {
		} else {
			l = *(*int64)(unsafe.Add(a, uint32(b)+24))
			D = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if l == D {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
			}
		}
		w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		f = w
	} else {
		f = e
	}
	g = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	n = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if 18446743571198377984 <= uint64(n) {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
		x = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if y == 0 {
		} else {
			o = *(*int64)(unsafe.Add(a, uint32(b)+24))
			E = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if o == E {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o
			}
		}
		z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		h = z
	} else {
		h = g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h + 1
	p = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if uint64(p) < 18446743571198377984 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8398115
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
		A = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(A)
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
		m.StepsLeft = d - 1
		Fn3522(m, c+-40, c+-16, c+-52)
		a = m.M
		d = m.StepsLeft
		B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
		if B == 0 {
		} else {
			q = *(*int64)(unsafe.Add(a, uint32(b)+24))
			F = *(*int64)(unsafe.Add(a, uint32(b)+48))
			if q == F {
			} else {
				*(*int64)(unsafe.Add(a, uint32(l0)+40)) = q
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	m.G0 = b - -64
	m.StepsLeft = d
	return
}
func Fn1408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, bL, c, bM, h, u, bN, ay, i, v, az, K, L, N, O, aA int32
	var w, P, Q, aB, x, R, aC, aD, aE, aF, aG, S, aH, bO, bP, aI int32
	var aJ, T, aK, aL, aM, aN, bQ, aO, y, j, aP, aQ, bR, U, V, z int32
	var aR, aS, bS, bT, aT, aU, aV, aW, aX, aY, aZ, k, bU, bV, a0, a1 int32
	var a2, p, A, a3, W, a4, X, a5, B, Y, f, d, bW, bX, bY, bZ int32
	var q, a6, a7, l, C, b0, a8, b1, a9, b2, b3, ba, b4, bb, Z, aa int32
	var ab, bc, bd, be, bf, b5, ac, b6, bg, b7, b8, bh, ad, ae, af, bi int32
	var bj, bk, bl, D, r, b9, ca, cb, cc, cd, bm, ag, bn, ah, bo, ai int32
	var bp, ce, n, aj, ak, al, am, bq, E, an, g, e, cf, cg, ch, ci int32
	var s, br, bs, o, F, cj, bt, ck, bu, cl, cm, bv, cn, bw, ao, ap int32
	var aq, bx, by, bz, bA, co, ar, cp, bB, cq, cr, bC, as, at, au, bD int32
	var bE, bF, bG, G, t, cs, ct, cu, cv, bH, bI, bJ int32
	var cw, cx, bK, cy, cz, cA, av, aw, cB, cC, H, I, cD, J int64
	ax = 0
	bL = m.G0
	c = bL - 16
	m.G0 = c
	cw = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	cx = *(*int64)(unsafe.Add(a, uint32(bM)+4048))
	if cw != cx {
		goto j
	}
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return
j:
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if ay&64 != 0 {
		goto l
	}
	i = bN
m:
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ay&1024 != 0 {
		goto n
	}
	x = v << 1
	R = x & -4
	if R != 0 {
		goto o
	}
	y = h
	j = 0
p:
	if uint32(x) <= uint32(j) {
		k = y
		goto c
	}
	aP = 1
	aQ = j + aP
	if j&aP != 0 {
		goto q
	}
	U = j
	V = y
r:
	if aQ == x {
		k = V
		goto c
	}
	z = U + i
	aR = V
	aS = U - x
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aT = 5
	aU = -1640531527
	aV = (bS ^ base.I32_rotl((bT^base.I32_rotl(aR, aT))*aU, aT)) * aU
	aW = 2
	aX = aS + aW
	if aX != 0 {
		z = z + aW
		aR = aV
		aS = aX
		goto s
	}
	k = aV
c:
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a0 = 5
	a1 = -1640531527
	a2 = (bU ^ base.I32_rotl((bV^base.I32_rotl(k, a0))*a1, a0)) * a1 * -1640531527
	if uint32(a2) <= 1 {
		goto t
	}
	p = a2 & -2
u:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 0 {
		goto v
	}
	bI = ax
	bJ = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = bI
	goto k
l:
	i = u + 8
	goto m
x:
	if v&1 == 0 {
		k = w
		goto c
	}
	aY = 5
	aZ = -1640531527
	k = base.I32_rotl((P&65535^base.I32_rotl(w, aY))*aZ, aY) * aZ
	goto c
n:
	if v == 0 {
		k = h
		goto c
	}
	az = v
	K = i
	L = h
	N = 0
	O = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if O&1 == 0 {
		goto z
	}
	w = (N&65535 | aA<<16 ^ base.I32_rotl(L, int32(5))) * -1640531527
	P = N
A:
	Q = 1
	aB = az - Q
	if aB != 0 {
		az = aB
		K = K + Q
		L = w
		N = P
		O = O ^ Q
		goto y
	}
	goto x
z:
	w = L
	P = aA
	goto A
o:
	aC = int32(uint32(R-1) >> 2)
	if aC != 0 {
		goto B
	}
	aM = h
	aN = h
C:
	bQ = *(*int32)(unsafe.Add(a, uint32(i+aN)))
	aO = (bQ ^ base.I32_rotl(aM, int32(5))) * -1640531527
D:
	y = aO
	j = (R-1)&-4 + 4
	goto p
B:
	aD = 1
	aE = aC + aD
	aF = aE & 2147483646
	aG = h
	S = h
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = i + S
	bO = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = 5
	aJ = -1640531527
	T = (bO ^ base.I32_rotl((bP^base.I32_rotl(aG, aI))*aJ, aI)) * aJ
	aK = S + 8
	aL = aF - 2
	if aL != 0 {
		aF = aL
		aG = T
		S = aK
		goto E
	}
	if aE&aD == 0 {
		aO = T
		goto D
	}
	aM = T
	aN = aK
	goto C
q:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	U = aQ
	V = (bR ^ base.I32_rotl(y, int32(5))) * -1640531527
	goto r
t:
	p = -2
	goto u
v:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	a3 = base.I32_wrap_i64(bK) & 255
	W = int32(uint32(p) >> (uint(a3) % 32))
	a4 = 2
	X = A + W<<(uint(a4)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	a5 = 32 - a3
	B = A + int32(1)<<(uint(a5)%32)<<(uint(a4)%32) + W<<4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 0 {
		goto F
	}
	if Y&-2 != p {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f != d {
		goto G
	}
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if b9 != ca {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb != cc {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(c)+8))
	J = cz
h:
	bI = base.I32_wrap_i64(J)
	bJ = base.I32_wrap_i64(int64(uint64(J) >> 32))
	goto w
F:
	cy = *(*int64)(unsafe.Add(a, uint32(c)+8))
	J = cy
	goto h
a:
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cd)
	bm = -1
	cA = *(*int64)(unsafe.Add(a, uint32(c)))
	ag = A
	bn = W
	ah = Y
	bo = X
	ai = 1
	bp = ax
	av = bK
	aw = cA
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp != 0 {
		n = ag
		aj = c
		H = av
		I = aw
		ak = 1
		goto i
	}
	if ah == 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ah | 1
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = ce
	aj = c + 8
	H = cC
	I = aw
	ak = 0
i:
	al = (bn + ai) & int32(int64(bm<<(uint(a5)%32))^int64(bm))
	am = n + al<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	if n != 0 {
		goto K
	}
	bq = 0
L:
	E = n + bq<<2 + al<<4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		goto M
	}
	bH = aj
N:
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	cD = *(*int64)(unsafe.Add(a, uint32(bH)))
	J = cD
	goto h
G:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bW != bX {
		goto a
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bY&8 != 0 {
		goto O
	}
P:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = 1024
	a7 = q & a6
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if C&a6 == 0 {
		goto Q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C&64 != 0 {
		goto R
	}
	ac = b5
S:
	if a7 != 0 {
		goto T
	}
	if l == 0 {
		goto U
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q&64 != 0 {
		goto V
	}
	bh = b8
W:
	ad = bh
	ae = l - 1
	af = ac
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bk = base.B2i32(bi == bj)
	if bi != bj {
		D = bk
		goto f
	}
	bl = 1
	if ae != 0 {
		ad = ad + 2
		ae = ae - bl
		af = af + bl
		goto X
	}
	D = bk
f:
	r = D
d:
	if r == 0 {
		goto a
	}
	goto H
O:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bZ&8 != 0 {
		goto a
	}
	goto P
Q:
	if a7 == 0 {
		goto Y
	}
	if l == 0 {
		goto Z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q&64 != 0 {
		goto aa
	}
	ba = b3
ab:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C&64 != 0 {
		goto ac
	}
	bb = b4
ad:
	Z = bb
	aa = l - 1
	ab = ba
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	be = base.B2i32(bc == bd)
	if bc != bd {
		D = be
		goto f
	}
	bf = 1
	if aa != 0 {
		Z = Z + 2
		aa = aa - bf
		ab = ab + bf
		goto ae
	}
	D = be
	goto f
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C&64 != 0 {
		goto af
	}
	a8 = b0
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q&64 != 0 {
		goto ah
	}
	a9 = b1
ai:
	m.StepsLeft = b - 1
	b2 = Fn1011(m, a8, a9, l<<1)
	a = m.M
	b = m.StepsLeft
	r = base.B2i32(b2 == 0)
	goto d
af:
	a8 = f + 8
	goto ag
ah:
	a9 = d + 8
	goto ai
Z:
	r = 1
	goto d
aa:
	ba = d + 8
	goto ab
ac:
	bb = f + 8
	goto ad
R:
	ac = f + 8
	goto S
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q&64 != 0 {
		goto aj
	}
	bg = b6
ak:
	m.StepsLeft = b - 1
	b7 = Fn1011(m, ac, bg, l)
	a = m.M
	b = m.StepsLeft
	r = base.B2i32(b7 == 0)
	goto d
aj:
	bg = d + 8
	goto ak
U:
	r = 1
	goto d
V:
	bh = d + 8
	goto W
J:
	cB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	n = ag
	aj = c
	H = av
	I = cB
	ak = 1
	goto i
K:
	bq = int32(1) << (uint(32-base.I32_wrap_i64(H)&255) % 32)
	goto L
b:
	ag = n
	bn = al
	ah = an
	bo = am
	ai = ai + 1
	bp = ak
	av = H
	aw = I
	goto I
M:
	if an&-2 != p {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g != e {
		goto al
	}
am:
	cs = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if cs != ct {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cu != cv {
		goto b
	}
	bH = c + 8
	goto N
al:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cf != cg {
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ch&8 != 0 {
		goto an
	}
ao:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	br = 1024
	bs = s & br
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F&br == 0 {
		goto ap
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if F&64 != 0 {
		goto aq
	}
	ar = co
ar:
	if bs != 0 {
		goto as
	}
	if o == 0 {
		goto at
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s&64 != 0 {
		goto au
	}
	bC = cr
av:
	as = bC
	at = o - 1
	au = ar
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bF = base.B2i32(bD == bE)
	if bD != bE {
		G = bF
		goto g
	}
	bG = 1
	if at != 0 {
		as = as + 2
		at = at - bG
		au = au + bG
		goto aw
	}
	G = bF
g:
	t = G
e:
	if t == 0 {
		goto b
	}
	goto am
an:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ci&8 != 0 {
		goto b
	}
	goto ao
ap:
	if bs == 0 {
		goto ax
	}
	if o == 0 {
		goto ay
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s&64 != 0 {
		goto az
	}
	bv = cm
aA:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if F&64 != 0 {
		goto aB
	}
	bw = cn
aC:
	ao = bw
	ap = o - 1
	aq = bv
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bz = base.B2i32(bx == by)
	if bx != by {
		G = bz
		goto g
	}
	bA = 1
	if ap != 0 {
		ao = ao + 2
		ap = ap - bA
		aq = aq + bA
		goto aD
	}
	G = bz
	goto g
ax:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if F&64 != 0 {
		goto aE
	}
	bt = cj
aF:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s&64 != 0 {
		goto aG
	}
	bu = ck
aH:
	m.StepsLeft = b - 1
	cl = Fn1011(m, bt, bu, o<<1)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(cl == 0)
	goto e
aE:
	bt = g + 8
	goto aF
aG:
	bu = e + 8
	goto aH
ay:
	t = 1
	goto e
az:
	bv = e + 8
	goto aA
aB:
	bw = g + 8
	goto aC
aq:
	ar = g + 8
	goto ar
as:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s&64 != 0 {
		goto aI
	}
	bB = cp
aJ:
	m.StepsLeft = b - 1
	cq = Fn1011(m, ar, bB, o)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(cq == 0)
	goto e
aI:
	bB = e + 8
	goto aJ
at:
	t = 1
	goto e
au:
	bC = e + 8
	goto av
}
func Fn1591(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, d, c, I, af, cu, cv, ag, cw, ah, ai, J, aj, cx, u, cy int32
	var cz, cA, f, ak, K, al, cB, am, an, cC, cD, L, cE, cF, o, cG int32
	var ao, N, p, ap, j, aq, ar, as, O, at, au, av, cH, cI, aw, ax int32
	var P, ay, az, aA, aB, aC, cJ, aD, v, k, aE, aF, cK, Q, R, w int32
	var aG, aH, cL, cM, aI, aJ, aK, aL, aM, S, cN, q, aN, T, aO, cO int32
	var aP, aQ, cP, cQ, U, cR, cS, r, cT, aR, V, s, aS, l, aT, aU int32
	var aV, W, aW, aX, aY, cU, cV, aZ, a0, X, a1, a2, a3, a4, a5, cW int32
	var a6, x, n, a7, a8, cX, Y, Z, y, a9, ba, cY, cZ, bb, bc, bd int32
	var be, bf, aa, c0, t, bg, bh, bi, bj, bk, ab, bl, c1, ac, ad, c2 int32
	var c3, bm int32
	var z, bn, c4, bo, e, c5, g, bp, bq, br, bs, A, bt, bu, bv, bw int64
	var bx, by, h, B, bz, C, bA, bB, bC, bD, D, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int64
	var bZ, E, b0, b1, b2, b3, b4, b5, i, F, b6, G, b7, b8, b9, ca int64
	var H, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, c6, ct, c7 int64
	ae = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	I = l1 + 24
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	if af == ae {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+48))
	m.StepsLeft = b - 1
	m.T0[cv].(func(*base.Module, int32, int32, int32, int32))(m, d+-40, l0, d+-56, 8536540)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag == cw {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(ag)
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if ah != 0 {
		goto n
	}
o:
	m.G0 = c - -64
	m.StepsLeft = b
	return
n:
	ai = l1 + 80
	J = ae
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = J * 24
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = aj + cx
	z = *(*int64)(unsafe.Add(a, uint32(u)))
	if z == -506806140922 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8501812
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = z
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	b = m.StepsLeft
	bn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if bn == c4 {
		goto q
	}
	bo = bn
r:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if cz != 0 {
		goto s
	}
	e = z
t:
	c5 = *(*int64)(unsafe.Add(a, uint32(u)))
	if e == c5 {
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	f = cA + aj
	g = *(*int64)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	bp = *(*int64)(unsafe.Add(a, uint32(ak)))
	bq = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	K = 0
	br = int64(uint64(g+498216206336) >> 32)
	if uint64(br) <= 3 {
		goto u
	}
	aA = -1640531527
	q = (base.I32_wrap_i64(int64(uint64(g)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(g)*aA, int32(5))) * aA
a:
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	bW = *(*int64)(unsafe.Add(a, uint32(aN)))
	bX = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	T = 0
	bY = int64(uint64(e+498216206336) >> 32)
	if uint64(bY) <= 3 {
		goto v
	}
	a3 = -1640531527
	t = (base.I32_wrap_i64(int64(uint64(e)>>32)) ^ base.I32_rotl(base.I32_wrap_i64(e)*a3, int32(5))) * a3
b:
	*(*int64)(unsafe.Add(a, uint32(f))) = e
	bg = -1640531527
	bh = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	bi = int32(uint32(q*bg) >> (uint(bh) % 32))
	bj = int32(uint32(t*bg) >> (uint(bh) % 32))
	if bi == bj {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ab = bk + bi<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if f != bl {
		ab = bl + 16
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ab))) = c1
	ac = bk + bj<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(f) < uint32(ad) {
		ac = ad + 16
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(ac))) = f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8501106
	c6 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c6
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	b = m.StepsLeft
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if c3 == 0 {
		goto c
	}
	ct = *(*int64)(unsafe.Add(a, uint32(c)+24))
	c7 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if ct == c7 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = ct
c:
	bm = J + 1
	if bm != ah {
		J = bm
		goto p
	}
	goto o
q:
	bo = z
	goto r
s:
	e = bo
	goto t
d:
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	q = (int32(uint32(cN)>>3)&1 ^ base.I32_rotl(S, int32(5))) * -1640531527
	goto a
h:
	if uint32(j) <= uint32(k) {
		S = v
		goto d
	}
	aE = 1
	aF = k + aE
	if k&aE != 0 {
		goto y
	}
	Q = k
	R = v
z:
	if aF == j {
		S = R
		goto d
	}
	w = Q + p
	aG = R
	aH = Q - j
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aI = 5
	aJ = -1640531527
	aK = (cL ^ base.I32_rotl((cM^base.I32_rotl(aG, aI))*aJ, aI)) * aJ
	aL = 2
	aM = aH + aL
	if aM != 0 {
		w = w + aL
		aG = aK
		aH = aM
		goto A
	}
	S = aK
	goto d
i:
	v = aD
	k = (j-1)&-4 + 4
	goto h
j:
	cJ = *(*int32)(unsafe.Add(a, uint32(aB+p)))
	aD = (cJ ^ base.I32_rotl(aC, int32(5))) * -1640531527
	goto i
B:
	if as&ar == 0 {
		aD = P
		goto i
	}
	aB = ay
	aC = P
	goto j
u:
	switch base.I32_wrap_i64(br) - 1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	bs = bq ^ 7237128888997146477
	A = 13
	bt = bs + (bp ^ 8317987319222330741)
	bu = base.I64_rotl(bs, A) ^ bt
	bv = g & 4294967295
	bw = bv ^ bq ^ 8387220255154660723
	bx = bw + (bp ^ 7816392313619706465)
	by = bu + bx
	h = 32
	B = 16
	bz = bx ^ base.I64_rotl(bw, B)
	C = 21
	bA = bz + base.I64_rotl(bt, h)
	bB = base.I64_rotl(bz, C) ^ bA
	bC = base.I64_rotl(by, h) ^ 255 + bB
	bD = bC ^ base.I64_rotl(bB, B)
	D = 17
	bE = by ^ base.I64_rotl(bu, D)
	bF = bE + (bA ^ bv)
	bG = bD + base.I64_rotl(bF, h)
	bH = base.I64_rotl(bD, C) ^ bG
	bI = base.I64_rotl(bE, A) ^ bF
	bJ = bC + bI
	bK = bH + base.I64_rotl(bJ, h)
	bL = bJ ^ base.I64_rotl(bI, D)
	bM = bL + bG
	bN = base.I64_rotl(bL, A) ^ bM
	bO = bK + bN
	bP = bO ^ base.I64_rotl(bN, D)
	bQ = base.I64_rotl(bH, B) ^ bK
	bR = bQ + base.I64_rotl(bM, h)
	bS = base.I64_rotl(bP, A) ^ (bP + bR)
	bT = base.I64_rotl(bQ, C) ^ bR
	bU = bT + base.I64_rotl(bO, h)
	bV = bU + bS
	q = base.I32_wrap_i64(base.I64_rotl(bS, D) ^ int64(uint64(bV)>>(uint(h)%64)) ^ base.I64_rotl(base.I64_rotl(bT, B)^bU, C) ^ bV)
	goto a
C:
	L = base.I32_wrap_i64(g)
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	if cE&1 != 0 {
		goto F
	}
	o = L
G:
	cG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(ao) < 3 {
		goto H
	}
	N = cG
I:
	if N != 0 {
		goto J
	}
	p = 4
K:
	ap = 0
	j = ao << 2
	if j == ap {
		v = K
		k = ap
		goto h
	}
	aq = int32(uint32(j-1) >> 2)
	if aq == 0 {
		goto L
	}
	ar = 1
	as = aq + ar
	O = 0
	at = K
	au = as & 2147483646
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = O + p
	cH = *(*int32)(unsafe.Add(a, uint32(av+4)))
	cI = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = 5
	ax = -1640531527
	P = (cH ^ base.I32_rotl((cI^base.I32_rotl(at, aw))*ax, aw)) * ax
	ay = O + 8
	az = au - 2
	if az != 0 {
		O = ay
		at = P
		au = az
		goto M
	}
	goto B
E:
	cD = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g))+8))
	q = cD
	goto a
D:
	al = base.I32_wrap_i64(g)
	cB = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 192
	if cB&am == am {
		goto N
	}
	an = 20
O:
	cC = *(*int32)(unsafe.Add(a, uint32(al+an)))
	q = cC
	goto a
N:
	an = 28
	goto O
F:
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)))))
	o = cF & -8
	goto G
H:
	N = o + 8
	goto I
J:
	p = N
	goto K
L:
	aB = 0
	aC = K
	goto j
y:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(k+p))))
	Q = aF
	R = (cK ^ base.I32_rotl(v, int32(5))) * -1640531527
	goto z
e:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	t = (int32(uint32(c0)>>3)&1 ^ base.I32_rotl(aa, int32(5))) * -1640531527
	goto b
k:
	if uint32(l) <= uint32(n) {
		aa = x
		goto e
	}
	a7 = 1
	a8 = n + a7
	if n&a7 != 0 {
		goto P
	}
	Y = n
	Z = x
Q:
	if a8 == l {
		aa = Z
		goto e
	}
	y = Y + s
	a9 = Z
	ba = Y - l
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bb = 5
	bc = -1640531527
	bd = (cY ^ base.I32_rotl((cZ^base.I32_rotl(a9, bb))*bc, bb)) * bc
	be = 2
	bf = ba + be
	if bf != 0 {
		y = y + be
		a9 = bd
		ba = bf
		goto R
	}
	aa = bd
	goto e
l:
	x = a6
	n = (l-1)&-4 + 4
	goto k
m:
	cW = *(*int32)(unsafe.Add(a, uint32(a4+s)))
	a6 = (cW ^ base.I32_rotl(a5, int32(5))) * -1640531527
	goto l
S:
	if aV&aU == 0 {
		a6 = X
		goto l
	}
	a4 = a1
	a5 = X
	goto m
v:
	switch base.I32_wrap_i64(bY) - 1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
	bZ = bX ^ 7237128888997146477
	E = 13
	b0 = bZ + (bW ^ 8317987319222330741)
	b1 = base.I64_rotl(bZ, E) ^ b0
	b2 = e & 4294967295
	b3 = b2 ^ bX ^ 8387220255154660723
	b4 = b3 + (bW ^ 7816392313619706465)
	b5 = b1 + b4
	i = 32
	F = 16
	b6 = b4 ^ base.I64_rotl(b3, F)
	G = 21
	b7 = b6 + base.I64_rotl(b0, i)
	b8 = base.I64_rotl(b6, G) ^ b7
	b9 = base.I64_rotl(b5, i) ^ 255 + b8
	ca = b9 ^ base.I64_rotl(b8, F)
	H = 17
	cb = b5 ^ base.I64_rotl(b1, H)
	cc = cb + (b7 ^ b2)
	cd = ca + base.I64_rotl(cc, i)
	ce = base.I64_rotl(ca, G) ^ cd
	cf = base.I64_rotl(cb, E) ^ cc
	cg = b9 + cf
	ch = ce + base.I64_rotl(cg, i)
	ci = cg ^ base.I64_rotl(cf, H)
	cj = ci + cd
	ck = base.I64_rotl(ci, E) ^ cj
	cl = ch + ck
	cm = cl ^ base.I64_rotl(ck, H)
	cn = base.I64_rotl(ce, F) ^ ch
	co = cn + base.I64_rotl(cj, i)
	cp = base.I64_rotl(cm, E) ^ (cm + co)
	cq = base.I64_rotl(cn, G) ^ co
	cr = cq + base.I64_rotl(cl, i)
	cs = cr + cp
	t = base.I32_wrap_i64(base.I64_rotl(cp, H) ^ int64(uint64(cs)>>(uint(i)%64)) ^ base.I64_rotl(base.I64_rotl(cq, F)^cr, G) ^ cs)
	goto b
T:
	U = base.I32_wrap_i64(e)
	cR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	if cR&1 != 0 {
		goto W
	}
	r = U
X:
	cT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(aR) < 3 {
		goto Y
	}
	V = cT
Z:
	if V != 0 {
		goto aa
	}
	s = 4
ab:
	aS = 0
	l = aR << 2
	if l == aS {
		x = T
		n = aS
		goto k
	}
	aT = int32(uint32(l-1) >> 2)
	if aT == 0 {
		goto ac
	}
	aU = 1
	aV = aT + aU
	W = 0
	aW = T
	aX = aV & 2147483646
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = W + s
	cU = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 5
	a0 = -1640531527
	X = (cU ^ base.I32_rotl((cV^base.I32_rotl(aW, aZ))*a0, aZ)) * a0
	a1 = W + 8
	a2 = aX - 2
	if a2 != 0 {
		W = a1
		aW = X
		aX = a2
		goto ad
	}
	goto S
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e))+8))
	t = cQ
	goto b
U:
	aO = base.I32_wrap_i64(e)
	cO = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = 192
	if cO&aP == aP {
		goto ae
	}
	aQ = 20
af:
	cP = *(*int32)(unsafe.Add(a, uint32(aO+aQ)))
	t = cP
	goto b
ae:
	aQ = 28
	goto af
W:
	cS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)))))
	r = cS & -8
	goto X
Y:
	V = r + 8
	goto Z
aa:
	s = V
	goto ab
ac:
	a4 = 0
	a5 = T
	goto m
P:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(n+s))))
	Y = a8
	Z = (cX ^ base.I32_rotl(x, int32(5))) * -1640531527
	goto Q
}
func Fn1677(m *base.Module, l0 float64, l1 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var O, d, r, g, s, i, t int32
	var u, v, P, Q, w, a float64
	var x, e, f, y, z, A, B, C, h, D, E, F, k, G, R, H int64
	var l, n, I, j, o, p, q, J, K, S, L, N int64
	O = m.G0
	d = O - 32
	m.G0 = d
	if uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) <= 9218868437227405311 {
		goto e
	}
	if base.F64_eq(l0, float64(1))|base.F64_eq(l0, float64(-1)) != 0 {
		a = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
c:
	if base.F64_eq(l1, float64(0)) != 0 {
		goto f
	}
	N = base.I64_reinterpret_f64(l0) & 9223372036854775807
	if base.B2i32(4503599627370494 < uint64(N-1))&base.B2i32(9214364837600034815 < uint64(N-4503599627370496)) != 0 {
		goto d
	}
	if base.F64_eq(l1, float64(0.5)) != 0 {
		goto g
	}
	if base.F64_ne(l1, float64(-0.5)) != 0 {
		goto d
	}
	a = base.F64_div(float64(1), base.F64_sqrt(l0))
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return a
h:
	if g&1 != 0 {
		goto i
	}
	w = float64(0)
j:
	a = w
	goto a
e:
	r = 0
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == r)|base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == r) != 0 {
		goto c
	}
	g = base.I32_trunc_sat_f64_s(l1)
	u = base.F64_convert_i32_s(g)
	if base.F64_ne(l1, u) != 0 {
		goto c
	}
	if g < 0 {
		goto b
	}
	switch g {
	case 0:
		a = float64(1)
		goto a
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	s = 0
	if base.B2i32(base.F64_ge(l0, float64(-9.223372036854776e+18)) == s)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l0)&9223372036854775807))|(base.B2i32(base.F64_le(l0, float64(9.223372036854775e+18)) == s)|base.F64_ne(l0, base.F64_trunc(l0))) != 0 {
		goto b
	}
	x = base.I64_trunc_sat_f64_s(l0)
	if x == 0 {
		goto h
	}
	e = x
	f = 1
	i = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i&1 != 0 {
		goto p
	}
	l = f
q:
	if uint32(i) <= 1 {
		goto r
	}
	n = e & 4294967295
	I = n * n
	j = 32
	o = int64(uint64(e) >> (uint(j) % 64))
	p = n * o
	q = p + p
	J = I + q<<(uint(j)%64)
	*(*int64)(unsafe.Add(c, uint32(d))) = J
	K = e * (e >> 63)
	*(*int64)(unsafe.Add(c, uint32(d)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(I))) + (o*o + (base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(p)))<<(uint(j)%64) | int64(uint64(q)>>(uint(j)%64)))) + (K + K)
	S = *(*int64)(unsafe.Add(c, uint32(d)+8))
	L = *(*int64)(unsafe.Add(c, uint32(d)))
	if S == L>>63 {
		e = L
		f = l
		i = int32(uint32(i) >> 1)
		goto o
	}
b:
	m.StepsLeft = b - 1
	P = Fn1579(m, l0, u)
	c = m.M
	b = m.StepsLeft
	a = P
	goto a
n:
	v = base.F64_mul(l0, l0)
	a = base.F64_mul(v, v)
	goto a
m:
	a = base.F64_mul(l0, base.F64_mul(l0, l0))
	goto a
l:
	a = base.F64_mul(l0, l0)
	goto a
k:
	a = l0
	goto a
p:
	t = d + 16
	y = 63
	z = 4294967295
	A = e & z
	B = f & z
	C = A * B
	h = 32
	D = int64(uint64(e) >> (uint(h) % 64))
	E = B * D
	F = int64(uint64(f) >> (uint(h) % 64))
	k = E + A*F
	G = C + k<<(uint(h)%64)
	*(*int64)(unsafe.Add(c, uint32(t))) = G
	*(*int64)(unsafe.Add(c, uint32(t)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(C))) + (D*F + (base.I64_extend_i32_u(base.B2i32(uint64(k) < uint64(E)))<<(uint(h)%64) | int64(uint64(k)>>(uint(h)%64)))) + (f*(e>>(uint(y)%64)) + f>>(uint(y)%64)*e)
	R = *(*int64)(unsafe.Add(c, uint32(d)+24))
	H = *(*int64)(unsafe.Add(c, uint32(d)+16))
	if R != H>>63 {
		goto b
	}
	l = H
	goto q
r:
	a = base.F64_convert_i64_s(l)
	goto a
f:
	a = float64(1)
	goto a
d:
	m.StepsLeft = b - 1
	Q = Fn1579(m, l0, l1)
	c = m.M
	b = m.StepsLeft
	a = Q
	goto a
g:
	a = base.F64_sqrt(l0)
	goto a
i:
	w = l0
	goto j
}
func Fn1714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var as, b, at, i, J, o, au, av, aw, ax, ay, az, aA, aB, K, L int32
	var aC, aD, aE, N, aF, aG, O, f, e, P, p, aH, aI, j, Q, aJ int32
	var aK, R, S, aL, v, T, q, U, w, x, V, W, X, Y, aM, Z int32
	var aa, ab, ac, y, z, A, ad, aN, ae, af, ag, B, aO, g, aP, aQ int32
	var C, D, aR, aS, ah, aT, ai, aU, aV, aj, aW, d, k, ak, al, aX int32
	var r, E, am, F, aY, h, G, an, ao, aZ, H, a0, ap, a1, I, a2 int32
	var aq, ar, a3, l, a4, a5, a6, a7, n, a8, a9 int32
	var ba, bb, bc, s, t, u int64
	_ = aV
	as = m.G0
	b = as - 48
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	J = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o&7 != 4 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o&-8)+4))
	if ay != 9 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[31])))
	aB = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if aB != 0 {
		goto k
	}
	K = 1180
l:
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(aA+K))))
	*(*int64)(unsafe.Add(a, uint32(l5))) = ba | -489626271744
	n = 1
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	m.G0 = b + 48
	m.StepsLeft = c
	return n
d:
	*(*int64)(unsafe.Add(a, uint32(l5))) = -523986010112
	n = 1
	goto b
e:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(e)
	P = 32
	p = *(*int32)(unsafe.Add(a, uint32(O+P)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+32)))
	if aH == e {
		g = e
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aI == 0 {
		g = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Q = f & 7
	if Q != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	R = 192
	if aK&R == R {
		goto n
	}
	S = 20
o:
	aL = *(*int32)(unsafe.Add(a, uint32(f+S)))
	v = aL
f:
	T = v * -1640531527
	if uint32(T) <= 1 {
		goto p
	}
	q = T & -2
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	w = int32(uint32(q) >> (uint(U) % 32))
	x = *(*int32)(unsafe.Add(a, uint32(j+w<<2)))
	if x == 0 {
		g = e
		goto a
	}
	V = 32 - U
	if j != 0 {
		goto r
	}
	W = 0
s:
	X = j + W<<2
	if q == x&-2 {
		goto t
	}
u:
	Z = -1
	aa = int32(int64(Z<<(uint(V)%32)) ^ int64(Z))
	ab = aa & (w + 1)
	ac = *(*int32)(unsafe.Add(a, uint32(j+ab<<2)))
	if ac == 0 {
		g = e
		goto a
	}
	y = 2
	z = ac
	A = ab
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if q == z&-2 {
		goto w
	}
x:
	ae = (y + A) & aa
	af = *(*int32)(unsafe.Add(a, uint32(j+ae<<2)))
	if af != 0 {
		y = y + 1
		z = af
		A = ae
		goto v
	}
	g = e
a:
	if g == 0 {
		goto y
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if aP != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
A:
	L = 16
	bb = *(*int64)(unsafe.Add(a, uint32(i+L)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(bb)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	m.StepsLeft = c - 1
	aC = Fn6979(m, l1, b+L)
	a = m.M
	c = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	N = 0
	if aC == N {
		n = N
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = aG
	f = aF
	goto e
j:
	au = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if au == 0 {
		O = i
		f = o
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[31])))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+1772))
	if o != ax {
		goto A
	}
	goto d
k:
	K = 1184
	goto l
m:
	if Q != 4 {
		v = f * -1640531527
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f^4)+8))
	v = aJ
	goto f
n:
	S = 28
	goto o
p:
	q = -2
	goto q
r:
	W = int32(1) << (uint(V) % 32)
	goto s
g:
	if uint32(ag) < 2 {
		g = e
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b+P))) = aO
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(B)+8)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = bc | 4294967296
	g = 1
	goto a
t:
	Y = X + w*12
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aM == f {
		ag = x
		B = Y
		goto g
	}
	goto u
w:
	ad = X + A*12
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aN == f {
		ag = z
		B = ad
		goto g
	}
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(l5))) = -523986010112
	n = 1
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = int32(uint32(aQ) >> 8)
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ah = int32(uint32(aS)>>6) & 31
	if uint32(C) < uint32(ah) {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ai = aT + (C-ah)<<3
D:
	s = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	t = s & -4294967296
	aV = base.B2i32(t == -506806140928)
	if t == -506806140928 {
		goto E
	}
	aj = 0
F:
	if aj != 0 {
		goto B
	}
	if t == -506806140928 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(l5))) = s
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	n = base.B2i32(t != -506806140928)
	goto b
C:
	ai = D + C<<3 + 16
	goto D
E:
	aj = base.I32_wrap_i64(s)
	goto F
G:
	aW = m.G0
	d = aW - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	ak = k & 7
	if ak == 0 {
		goto H
	}
	al = 1
	if k&al != 0 {
		u = base.I64_extend_i32_u(int32(uint32(k)>>(uint(al)%32))) | -541165879296
		goto c
	}
	if ak != 4 {
		u = -523986010112
		goto c
	}
	u = base.I64_extend_i32_u(k&-8) | -485331304448
c:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = l1 + 52
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aX
	m.StepsLeft = c - 1
	r = Fn6046(m, l1, d+8)
	a = m.M
	c = m.StepsLeft
	E = 0
	if r == E {
		l = E
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if am&16 == 0 {
		goto I
	}
	h = r
	G = am
J:
	an = h + 8
	ao = G & 64
	if G&1024 != 0 {
		goto K
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ao != 0 {
		goto L
	}
	I = a1
M:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I + a2<<1
	aq = d + 28
	m.StepsLeft = c - 1
	Fn6418(m, aq, l1, d+20)
	a = m.M
	c = m.StepsLeft
	ar = aq
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	l = a3
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	m.G0 = d + 32
	if l == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn11038(m, l1, 100, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
	goto h
H:
	u = base.I64_extend_i32_u(k) | -489626271744
	goto c
I:
	m.StepsLeft = c - 1
	F = Fn5955(m, r, l1)
	a = m.M
	c = m.StepsLeft
	if F == 0 {
		l = E
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	h = F
	G = aY
	goto J
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ao != 0 {
		goto O
	}
	H = aZ
P:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H + a0
	ap = d + 28
	m.StepsLeft = c - 1
	Fn6424(m, ap, l1, d+20)
	a = m.M
	c = m.StepsLeft
	ar = ap
	goto N
O:
	H = an
	goto P
L:
	I = an
	goto M
}
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, P, g, r, s, Q, R, S, T, t, U, j, V, W, X int32
	var u, Y, v, Z, aa, w, x, y, z, k, e, f, ab, d, h, ac int32
	var A, B, l, ad, C, D, ae, E, F, n, af, G, H, o, i, I int32
	var p, ag, ah, ai, J, K, aj, L, ak, al, am, an, ao, N, q, ap int32
	var aq int32
	var ar int64
	O = m.G0
	c = O - 32
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = c + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	s = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g+40)))
	if Q != 0 {
		goto d
	}
	j = g
e:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	W = *(*int32)(unsafe.Add(a, uint32(j+24)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	u = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(V) < uint32(u+Y) {
		goto f
	}
	w = j
g:
	x = *(*int32)(unsafe.Add(a, uint32(w+24)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	L = aj
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[32])))
	an = *(*int32)(unsafe.Add(a, uint32(am)+36))
	*(*int32)(unsafe.Add(a, uint32(ak+L<<2))) = an | 4
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ao + N
	q = N
b:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	m.G0 = c + 32
	m.StepsLeft = b
	return q
d:
	ar = *(*int64)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(ar)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	m.StepsLeft = b - 1
	R = Fn6979(m, l1, c+28)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	t = 0
	if R == t {
		q = t
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = U
	goto e
f:
	v = 0
	m.StepsLeft = b - 1
	Z = Fn1084(m, l3, u)
	a = m.M
	b = m.StepsLeft
	if Z == v {
		q = v
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = aa
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	k = z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f&512 == 0 {
		p = e
		goto c
	}
	if f&2048 != 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f&64 != 0 {
		goto l
	}
	d = ab
m:
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f&1024 != 0 {
		goto n
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	E = (ae + 208) & 255
	if uint32(h) < 2 {
		i = E
		goto a
	}
	F = E
	n = d + 2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	G = F*10 + (af+208)&255
	H = n + 2
	if uint32(H) < uint32(d+h<<1) {
		F = G
		n = H
		goto o
	}
	o = G
p:
	if o < 0 {
		p = e
		goto c
	}
	i = o
a:
	I = 1
	p = i<<(uint(I)%32) | I
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(ag+ah<<2))) = p
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = J
	K = k + 4
	if K != z+y<<2 {
		k = K
		goto j
	}
	L = J
	goto i
k:
	i = int32(uint32(f) >> 16)
	goto a
l:
	d = e + 8
	goto m
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	A = (ac - 48) & 255
	if uint32(h) < 2 {
		i = A
		goto a
	}
	B = A
	l = d + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = B*10 + (ad-48)&255
	D = l + 1
	if uint32(D) < uint32(d+h) {
		B = C
		l = D
		goto q
	}
	o = C
	goto p
}
func Fn1810(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var u, R, i, e, l, v, w, x, y, n, z, S, T, o, A, f int32
	var p, B, C, D, E, q, F, G, j int32
	var b, H, I, r, s, J, K, L, N, k, g, t, h, O, P int64
	var a, Q float64
	u = 0
	R = m.G0
	i = R - 16
	m.G0 = i
	b = *(*int64)(unsafe.Add(d, uint32(l1)))
	if uint64(b) <= 18446743528248705023 {
		goto c
	}
	r = b & -4294967296
	if base.B2i32(r == -493921239040)|base.B2i32(uint64(b) < 18446743536838639616) != 0 {
		g = b
		t = r
		goto b
	}
	if r == -498216206336 {
		goto d
	}
e:
	m.StepsLeft = c - 1
	T = Fn1672(m, l0, l1, i+8)
	d = m.M
	c = m.StepsLeft
	if T == 0 {
		G = u
		goto f
	}
	a = *(*float64)(unsafe.Add(d, uint32(i)+8))
	K = base.I64_reinterpret_f64(a)
	L = K & 9223372036854775807
	N = 9218868437227405312
	o = 0
	if base.B2i32(K == int64(-9223372036854775807-1))|base.B2i32(L == N)|base.B2i32(uint64(N) < uint64(L))|base.B2i32(base.F64_ge(a, float64(-2.147483648e+09)) == o)|(base.B2i32(base.F64_le(a, float64(2.147483647e+09)) == o)|base.F64_ne(a, base.F64_trunc(a))) == o {
		goto g
	}
	if base.F64_ne(a, a) != 0 {
		goto h
	}
	Q = a
i:
	k = base.I64_reinterpret_f64(Q)
j:
	*(*int64)(unsafe.Add(d, uint32(l1))) = k
	g = k
	t = k & -4294967296
b:
	A = 1
	if t == -493921239040 {
		j = A
		goto a
	}
	if uint64(g) < 18446743528248705024 {
		goto k
	}
	h = base.I64_reinterpret_f64(base.F64_convert_i32_s(base.I32_wrap_i64(g)))
l:
	f = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	if base.B2i32(uint32(f) < 1023)|base.B2i32(1106 < uint32(f)) != 0 {
		goto m
	}
	p = (f - 1023) & 65535
	B = 52
	if 1076 <= uint32(f) {
		goto n
	}
	O = int64(uint64(h) >> (uint(base.I64_extend_i32_u(B-p)) % 64))
o:
	C = base.I32_wrap_i64(O)
	D = 1
	E = D << (uint(p) % 32)
	if uint32(f) < 1055 {
		goto p
	}
	q = C
q:
	if h < 0 {
		goto r
	}
	F = q
s:
	P = base.I64_extend_i32_u(F) | -541165879296
t:
	*(*int64)(unsafe.Add(d, uint32(l1))) = P
	G = A
f:
	j = G
a:
	m.G0 = i + 16
	m.StepsLeft = c
	return j
c:
	e = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if base.B2i32(uint32(e) < 1023)|base.B2i32(1106 < uint32(e)) != 0 {
		goto u
	}
	l = (e - 1023) & 65535
	v = 52
	if 1076 <= uint32(e) {
		goto v
	}
	H = int64(uint64(b) >> (uint(base.I64_extend_i32_u(v-l)) % 64))
w:
	w = base.I32_wrap_i64(H)
	x = 1
	y = x << (uint(l) % 32)
	if uint32(e) < 1055 {
		goto x
	}
	n = w
y:
	if b < 0 {
		goto z
	}
	z = n
A:
	I = base.I64_extend_i32_u(z) | -541165879296
B:
	*(*int64)(unsafe.Add(d, uint32(l1))) = I
	j = 1
	goto a
u:
	I = -541165879296
	goto B
v:
	H = b << (uint(base.I64_extend_i32_u(l-v)) % 64)
	goto w
x:
	n = int32(int64(w&(y-x)) + int64(y))
	goto y
z:
	z = 0 - n
	goto A
d:
	m.StepsLeft = c - 1
	S = Fn6869(m, l0, 4, l1)
	d = m.M
	c = m.StepsLeft
	if S == 0 {
		j = u
		goto a
	}
	s = *(*int64)(unsafe.Add(d, uint32(l1)))
	J = s & -4294967296
	if base.B2i32(J == -493921239040)|base.B2i32(uint64(s) < 18446743536838639616) != 0 {
		g = s
		t = J
		goto b
	}
	goto e
g:
	k = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(a)) | -541165879296
	goto j
h:
	Q = math.Float64frombits(uint64(0x7ff8000000000000))
	goto i
k:
	h = g
	goto l
m:
	P = -541165879296
	goto t
n:
	O = h << (uint(base.I64_extend_i32_u(p-B)) % 64)
	goto o
p:
	q = int32(int64(C&(E-D)) + int64(E))
	goto q
r:
	F = 0 - q
	goto s
}
func Fn1948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var X, b, x, Y, y, Z, z, A, k, e, aa, ab, l, ac, ad, ae int32
	var af, n, ag, ah, B, C, ai, aj, ak, D, E, F, al, am, an, ao int32
	var ap, G, g, aq, c, ar, h, as, H, I, J, at, au, av, o, aw int32
	var ax, ay, az, aA, K, i, L, p, aB, aC, aD, aE, q, r, j, aF int32
	var s, aG, t, N, u, aH, v, O, aI, P, aJ, aK, Q, aL, f int32
	var R, S, aM, aN, w, T, U, V, aO, W int64
	X = m.G0
	b = X - 80
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if G == 0 {
		goto g
	}
	Q = G + 16
	W = *(*int64)(unsafe.Add(a, uint32(Q)))
	if W&25 != 8 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(Q))) = W&4294967278 | -541165879280
	m.StepsLeft = d - 1
	aL = Fn1950(m, l0, l3, l2, 2, l4)
	a = m.M
	d = m.StepsLeft
	f = aL
b:
	m.G0 = b + 80
	m.StepsLeft = d
	return f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 52
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	y = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	R = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(x) | R
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 44
	S = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 56
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	A = 16
	k = b + A
	e = b + 24
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(aa-A))) = aN
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(ab-y))) = w
	if w&-4294967296 != R {
		goto c
	}
	l = base.I32_wrap_i64(w)
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+6)))
	if af&2 == 0 {
		goto c
	}
	T = *(*int64)(unsafe.Add(a, uint32(k)))
	if T&-4294967296 != -498216206336 {
		goto a
	}
	n = base.I32_wrap_i64(T)
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	B = *(*int32)(unsafe.Add(a, uint32(ah)))
	if base.B2i32(B != 25515568)&base.B2i32(B != 25515592) != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if U&96 != 0 {
		goto a
	}
	C = base.I32_wrap_i64(U)
	if C&128|base.B2i32(C&7 == 6) != 0 {
		goto a
	}
	V = int64(*(*uint32)(unsafe.Add(a, uint32(n+32))))
	if V == 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(V))+8)))
	if ai&14 == 0 {
		goto c
	}
a:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(l+56)))
	D = *(*int32)(unsafe.Add(a, uint32(ak)+840))
	if D != 0 {
		goto i
	}
	E = l
j:
	*(*int64)(unsafe.Add(a, uint32(aj-8))) = base.I64_extend_i32_u(E) | -498216206336
c:
	m.StepsLeft = d - 1
	F = Fn5155(m, l0, e, 0, z)
	a = m.M
	d = m.StepsLeft
	if F != 0 {
		goto k
	}
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+44))
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	f = F
	goto b
i:
	E = D
	goto j
k:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int64)(unsafe.Add(a, uint32(al-16)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aO
	goto l
g:
	if l5 == 0 {
		goto m
	}
	g = 0
	aq = m.G0
	c = aq - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	ar = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ar)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = d - 1
	h = Fn6851(m, l0, 25380976, 8637760, c+16)
	a = m.M
	d = m.StepsLeft
	if h == g {
		goto n
	}
	H = h + 16
	*(*int64)(unsafe.Add(a, uint32(H))) = -541165879296
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if I&512 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 12
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	p = H
q:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(g|aB) | -541165879288
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = aD
	r = aC
	j = aE
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	if j == 0 {
		goto r
	}
	m.StepsLeft = d - 1
	aI = Fn1950(m, l0, b+32, l2, 2, l4)
	a = m.M
	d = m.StepsLeft
	P = aI
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	f = P
	goto b
m:
	f = 1
	goto b
n:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	q = as
	r = l0 + 12
	j = g
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	m.StepsLeft = d - 1
	ax = Fn1962(m, l0, c+24)
	a = m.M
	d = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	K = 0
	if ax != 0 {
		goto t
	}
	i = K
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	if i == 0 {
		q = L
		r = o
		j = K
		goto e
	}
	p = i + 16
	goto q
o:
	if I&1024 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(J)+832)))
	if at&1 != 0 {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J)+961)))
	if au != 0 {
		goto d
	}
	goto p
t:
	i = ay
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	s = l0 + 1104
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if s == aG {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	u = l0 + 1128
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if u == aH {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	P = 1
	goto s
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = t + 3936
	N = *(*int32)(unsafe.Add(a, uint32(t)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = N
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+3940)) = s
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = v + 3816
	O = *(*int32)(unsafe.Add(a, uint32(v)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = O
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+3820)) = u
	goto y
h:
	f = 1
	goto b
}
func Fn1959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, K, l, f, L, n, N, o, O, p, P, Q, R, S, q int32
	var r, T, U, V, W, s, t, X, Y, Z, aa, ab, ac, u, ad, ae int32
	var af, v, w, ag, ah, ai, aj, x, y, ak, al, am, an, ao, ap, z int32
	var aq, ar, as, at, A int32
	var au, B, av, aw, j, k, g, ax, ay, C, D, d, E, F, h, az int64
	var aA, G, H, e, I, J int64
	_, _, _ = K, Y, al
	i = m.G0
	b = i + -64
	m.G0 = b
	au = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	K = base.B2i32(l3 == 1)
	if l3 == 1 {
		goto c
	}
	B = -541165879295
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = au&4294967294 | B
	if l3 == 1 {
		goto e
	}
	l = 32
f:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l1+l))) = av
	f = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+548))
	if L != 0 {
		goto g
	}
	k = 0
	o = f
h:
	O = *(*int32)(unsafe.Add(a, uint32(o)+64))
	if O != 0 {
		goto i
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	v = base.I32_wrap_i64(h)
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w != 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+56)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	x = aj
	y = v
k:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	ak = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ak)
	az = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(x) | -498216206336
	G = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	H = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	e = 3
	al = base.B2i32(h&e == e)
	if h&e == e {
		goto l
	}
	I = H
m:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	if h&e == e {
		goto n
	}
	J = G
o:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
p:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	an = *(*int32)(unsafe.Add(a, _consts[34]))
	if an == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[35]))
	if ao == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[36]))
	if ap == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[37]))
	if z == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[38]))
	ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)))))
	if ar < 5 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn2034(m, 25926304, z, 5, 8544548, 0)
	a = m.M
	c = m.StepsLeft
a:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1292)) = uint8(as)
	m.StepsLeft = c - 1
	at = Fn6744(m, am, i+-56)
	a = m.M
	c = m.StepsLeft
	A = at
q:
	m.G0 = b - -64
	m.StepsLeft = c
	return A
c:
	B = -541165879293
	goto d
e:
	l = 40
	goto f
g:
	aw = *(*int64)(unsafe.Add(a, uint32(f)+3984))
	j = aw + 1
	*(*int64)(unsafe.Add(a, uint32(f)+3984)) = j
	n = *(*int32)(unsafe.Add(a, uint32(f)+560))
	if n != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	k = j
	o = N
	goto h
r:
	m.StepsLeft = c - 1
	m.T0[n].(func(*base.Module, int32, int32, int64))(m, 1, 8535553, j)
	a = m.M
	c = m.StepsLeft
	goto s
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	m.StepsLeft = c - 1
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, p, P+72)
	a = m.M
	c = m.StepsLeft
	g = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	q = base.I32_wrap_i64(g)
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r != 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	V = *(*int32)(unsafe.Add(a, uint32(U+56)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	s = W
	t = q
u:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(X)
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(s) | -498216206336
	C = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	d = 3
	Y = base.B2i32(g&d == d)
	if g&d == d {
		goto v
	}
	E = D
w:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	if g&d == d {
		goto x
	}
	F = C
y:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	if S == 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1384))
	aa = *(*int32)(unsafe.Add(a, _consts[34]))
	if aa == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	if ab == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	if ac == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[37]))
	if u == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[38]))
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad)))))
	if ae < 5 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn2034(m, 25926304, u, 5, 8544571, 0)
	a = m.M
	c = m.StepsLeft
b:
	m.StepsLeft = c - 1
	af = Fn6744(m, Z+32, i+-56)
	a = m.M
	c = m.StepsLeft
	A = af
	goto q
t:
	s = r
	t = q | 256
	goto u
v:
	E = C
	goto w
x:
	F = D
	goto y
j:
	x = w
	y = v | 256
	goto k
l:
	I = G
	goto m
n:
	J = H
	goto o
}
func Fn2016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, T, U, a4, o, V, W, a5, a6, a7, a8, X, Y, a9, ba, Z int32
	var bb, B, bc, aa, C, ab, bd, be, ac, ad, bf, bg, p, l, c, ae int32
	var af, e, r, bh, ag, bi, bj, bk, ah, bl, bm, ai, bn, bo, bp, aj int32
	var bq, q, ak, al, s, br, bs, bt, am, bu, bv, bw, bx, an, by, bz int32
	var D, bA, ao, bB, bC, ap, bD, bE, aq, bF, ar, bG, bH, bI, as, t int32
	var i, bJ, bK, bL, at, E, u, au, av, aw, F, G, bM, ax, bN, bO int32
	var bP, ay, az, bQ, aA, bR, f, bS, d, H, bT, aB, bU, bV, aC, bW int32
	var bX, aD, bY, aE, bZ, b0, b1, aF, v, j, b2, b3, b4, aG, I, w int32
	var aH, aI, aJ, J, K, b5, aK, b6, b7, b8, aL, aM, b9, aN, ca, g int32
	var aO, x, cb, cc, cd, aP, ce, cf, cg, ch, aQ, ci, cj, n, ck, L int32
	var N, cl, aR, cm, cn, aS, co, cp, aT, cq, aU, cr, cs, ct, aV, y int32
	var k, cu, cv, cw, aW, O, z, aX, aY, aZ, P, Q, cx, a0, cy, cz int32
	var cA, a1, a2, cB, cC, h, A, a3, R int32
	S = l0 + 4
	T = 1
	U = l5 + l1<<(uint(T)%32)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if a4 != T {
		B = l5
		goto h
	}
	if l1 == 0 {
		goto n
	}
	o = l5
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if uint32(V) <= 255 {
		goto p
	}
	m.StepsLeft = b - 1
	bb = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		B = o
		goto h
	}
	p = 0
f:
	if p == 0 {
		goto a
	}
	if uint32(l6) <= uint32(l1) {
		R = 1
		goto i
	}
	l = l0 + 4
	c = l3 - l2
	ae = 1
	af = l5 + l6<<(uint(ae)%32)
	e = l5 + l1<<(uint(ae)%32)
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if base.B2i32(r == 36)&base.B2i32(e != af-2) == 0 {
		goto r
	}
	q = e + 2
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	switch ak - 36 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
	if ak == 96 {
		goto w
	}
t:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cb == 1 {
		goto x
	}
	if x == aO {
		goto y
	}
	aQ = x
z:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cj = 36
	*(*uint16)(unsafe.Add(a, uint32(ci+aQ<<1))) = uint16(cj)
	n = e
e:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ck + 1
	A = n
g:
	a3 = A + 2
	if uint32(a3) < uint32(af) {
		e = a3
		goto q
	}
	R = 1
i:
	m.StepsLeft = b
	return R
a:
	m.StepsLeft = b
	return 0
j:
	p = 1
	goto f
h:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = U - B
	C = int32(uint32(aa) >> 1)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bc) < uint32(C+ab) {
		goto A
	}
	ac = ab
B:
	ad = aa & -2
	if ad != 0 {
		goto C
	}
D:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bg + C
	goto j
n:
	p = 1
	goto f
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if W == a5 {
		goto E
	}
	X = V
	Y = W
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(a9+Y))) = uint8(X)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ba + 1
	Z = o + 2
	if uint32(Z) < uint32(U) {
		o = Z
		goto o
	}
	goto j
E:
	m.StepsLeft = b - 1
	a6 = Fn1105(m, S, 1)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		X = a8
		Y = a7
		goto F
	}
	p = 0
	goto f
A:
	m.StepsLeft = b - 1
	bd = Fn1106(m, S, C)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		ac = be
		goto B
	}
	p = 0
	goto f
C:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, bf+ac<<1, B, ad)
	goto D
w:
	L = 0
	N = l0 + 4
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cl != 1 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aR&1024 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	cs = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if cs != 0 {
		goto k
	}
	h = 0
b:
	if h == 0 {
		R = L
		goto i
	}
	A = q
	goto g
r:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bh != 1 {
		goto H
	}
	if uint32(r) <= 255 {
		goto I
	}
	m.StepsLeft = b - 1
	bm = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto a
	}
H:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai == bn {
		goto J
	}
	aj = ai
K:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint16)(unsafe.Add(a, uint32(bq+aj<<1))) = uint16(r)
	n = e
	goto e
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ag == bi {
		goto L
	}
	ah = ag
M:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(ah+bl))) = uint8(r)
	n = e
	goto e
L:
	m.StepsLeft = b - 1
	bj = Fn1105(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = bk
	goto M
J:
	m.StepsLeft = b - 1
	bo = Fn1106(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = bp
	goto K
v:
	bS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	d = bS - l3
	H = l0 + 4
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bT != 1 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aB&1024 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	b0 = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto l
	}
	g = 0
c:
	if g != 0 {
		A = q
		goto g
	}
	goto a
u:
	D = l0 + 4
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bA != 1 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ao&1024 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	bH = Fn5134(m, l0)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto m
	}
	f = 0
d:
	if f != 0 {
		A = q
		goto g
	}
	goto a
s:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if br == 1 {
		goto P
	}
	if s == al {
		goto Q
	}
	an = s
R:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bz = 36
	*(*uint16)(unsafe.Add(a, uint32(by+an<<1))) = uint16(bz)
	n = q
	goto e
P:
	if s == al {
		goto S
	}
	am = s
T:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = 36
	*(*uint8)(unsafe.Add(a, uint32(am+bu))) = uint8(bv)
	n = q
	goto e
S:
	m.StepsLeft = b - 1
	bs = Fn1105(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = bt
	goto T
Q:
	m.StepsLeft = b - 1
	bw = Fn1106(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = bx
	goto R
m:
	bI = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if as&64 != 0 {
		goto U
	}
	t = bI
V:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as&1024 != 0 {
		goto W
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bN) < uint32(c+i) {
		goto X
	}
	ay = i
Y:
	az = c << 1
	if az != 0 {
		goto Z
	}
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bR + c
ab:
	f = 1
	goto d
O:
	bB = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bC) < uint32(ap+c) {
		goto ac
	}
	aq = ap
ad:
	if c != 0 {
		goto ae
	}
af:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bG + c
	f = 1
	goto d
ac:
	m.StepsLeft = b - 1
	bD = Fn1105(m, D, c)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aq = bE
		goto ad
	}
	f = 0
	goto d
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao&64 != 0 {
		goto ag
	}
	ar = bB
ah:
	base.MemoryCopy(m, bF+aq, ar+l2, c)
	goto af
ag:
	ar = l4 + 8
	goto ah
U:
	t = l4 + 8
	goto V
ai:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bJ-i) < uint32(c) {
		goto aj
	}
	at = i
ak:
	E = at + c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	if uint32(E) < uint32(i) {
		goto ai
	}
	if t != 0 {
		goto al
	}
	u = 1
am:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if au != 0 {
		goto an
	}
	av = 2
ao:
	aw = i<<1 + av
	if uint32(c) <= 15 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn315(m, u, c, aw, E-i)
	a = m.M
	b = m.StepsLeft
	f = 1
	goto d
aj:
	m.StepsLeft = b - 1
	bK = Fn1106(m, D, c)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		at = bL
		goto ak
	}
	f = 0
	goto d
al:
	u = t + l2
	goto am
an:
	av = au
	goto ao
ap:
	if c == 0 {
		goto aq
	}
	F = aw
	G = u
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bM)
	ax = G + 1
	if uint32(ax) < uint32(u+c) {
		F = F + 2
		G = ax
		goto ar
	}
	goto ab
aq:
	f = 1
	goto d
X:
	m.StepsLeft = b - 1
	bO = Fn1106(m, D, c)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		ay = bP
		goto Y
	}
	f = 0
	goto d
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = 1
	base.MemoryCopy(m, bQ+ay<<(uint(aA)%32), t+l2<<(uint(aA)%32), az)
	goto aa
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aF&64 != 0 {
		goto as
	}
	v = b1
at:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF&1024 != 0 {
		goto au
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(b6) < uint32(d+j) {
		goto av
	}
	aL = j
aw:
	aM = d << 1
	if aM != 0 {
		goto ax
	}
ay:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ca + d
az:
	g = 1
	goto c
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bV) < uint32(aC+d) {
		goto aA
	}
	aD = aC
aB:
	if d != 0 {
		goto aC
	}
aD:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bZ + d
	g = 1
	goto c
aA:
	m.StepsLeft = b - 1
	bW = Fn1105(m, H, d)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aD = bX
		goto aB
	}
	g = 0
	goto c
aC:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aB&64 != 0 {
		goto aE
	}
	aE = bU
aF:
	base.MemoryCopy(m, bY+aD, aE+l3, d)
	goto aD
aE:
	aE = l4 + 8
	goto aF
as:
	v = l4 + 8
	goto at
aG:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
au:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(b2-j) < uint32(d) {
		goto aH
	}
	aG = j
aI:
	I = aG + d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	if uint32(I) < uint32(j) {
		goto aG
	}
	if v != 0 {
		goto aJ
	}
	w = 1
aK:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aH != 0 {
		goto aL
	}
	aI = 2
aM:
	aJ = j<<1 + aI
	if uint32(d) <= 15 {
		goto aN
	}
	m.StepsLeft = b - 1
	Fn315(m, w, d, aJ, I-j)
	a = m.M
	b = m.StepsLeft
	g = 1
	goto c
aH:
	m.StepsLeft = b - 1
	b3 = Fn1106(m, H, d)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aG = b4
		goto aI
	}
	g = 0
	goto c
aJ:
	w = v + l3
	goto aK
aL:
	aI = aH
	goto aM
aN:
	if d == 0 {
		goto aO
	}
	J = aJ
	K = w
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(b5)
	aK = K + 1
	if uint32(aK) < uint32(w+d) {
		J = J + 2
		K = aK
		goto aP
	}
	goto az
aO:
	g = 1
	goto c
av:
	m.StepsLeft = b - 1
	b7 = Fn1106(m, H, d)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aL = b8
		goto aw
	}
	g = 0
	goto c
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = 1
	base.MemoryCopy(m, b9+aL<<(uint(aN)%32), v+l3<<(uint(aN)%32), aM)
	goto ay
x:
	if x == aO {
		goto aQ
	}
	aP = x
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cf = 36
	*(*uint8)(unsafe.Add(a, uint32(aP+ce))) = uint8(cf)
	n = e
	goto e
aQ:
	m.StepsLeft = b - 1
	cc = Fn1105(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = cd
	goto aR
y:
	m.StepsLeft = b - 1
	cg = Fn1106(m, l, 1)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = ch
	goto z
k:
	ct = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aV&64 != 0 {
		goto aS
	}
	y = ct
aT:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV&1024 != 0 {
		goto aU
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cy) < uint32(l2+k) {
		goto aV
	}
	a1 = k
aW:
	a2 = l2 << 1
	if a2 != 0 {
		goto aX
	}
aY:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cC + l2
aZ:
	h = 1
	goto b
G:
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(cn) < uint32(aS+l2) {
		goto a0
	}
	aT = aS
a1:
	if l2 != 0 {
		goto a2
	}
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cr + l2
	h = 1
	goto b
a0:
	m.StepsLeft = b - 1
	co = Fn1105(m, N, l2)
	a = m.M
	b = m.StepsLeft
	if co != 0 {
		cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aT = cp
		goto a1
	}
	h = 0
	goto b
a2:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aR&64 != 0 {
		goto a4
	}
	aU = cm
a5:
	base.MemoryCopy(m, cq+aT, aU+L, l2)
	goto a3
a4:
	aU = l4 + 8
	goto a5
aS:
	y = l4 + 8
	goto aT
a6:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cu-k) < uint32(l2) {
		goto a7
	}
	aW = k
a8:
	O = aW + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	if uint32(O) < uint32(k) {
		goto a6
	}
	if y != 0 {
		goto a9
	}
	z = 1
ba:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aX != 0 {
		goto bb
	}
	aY = 2
bc:
	aZ = k<<1 + aY
	if uint32(l2) <= 15 {
		goto bd
	}
	m.StepsLeft = b - 1
	Fn315(m, z, l2, aZ, O-k)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto b
a7:
	m.StepsLeft = b - 1
	cv = Fn1106(m, N, l2)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		aW = cw
		goto a8
	}
	h = 0
	goto b
a9:
	z = y + L
	goto ba
bb:
	aY = aX
	goto bc
bd:
	if l2 == 0 {
		goto be
	}
	P = aZ
	Q = z
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(cx)
	a0 = Q + 1
	if uint32(a0) < uint32(z+l2) {
		P = P + 2
		Q = a0
		goto bf
	}
	goto aZ
be:
	h = 1
	goto b
aV:
	m.StepsLeft = b - 1
	cz = Fn1106(m, N, l2)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		cA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		a1 = cA
		goto aW
	}
	h = 0
	goto b
aX:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, cB+a1<<1, y+0, a2)
	goto aY
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, h, i, s, j, t, k, l, u, n, o, p, v, w, x int32
	var y, e, q, z, A, B, g, C, D int32
	var r, f int64
	d = m.G0
	b = d + -64
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	h = 8637704
d:
	r = *(*int64)(unsafe.Add(a, uint32(h)))
	if r&-4294967296 != -498216206336 {
		goto e
	}
	k = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	l = base.I32_wrap_i64(r)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	if l == 0 {
		goto f
	}
	if uint32(l1) <= 1 {
		goto g
	}
	n = l2 + 24
h:
	f = *(*int64)(unsafe.Add(a, uint32(n)))
	if f&-38654705664 != -532575944704 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = -1
	m.StepsLeft = c - 1
	q = Fn6863(m, l0, d+-4, d+-16, d+-28)
	a = m.M
	c = m.StepsLeft
	if q != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	g = q
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	m.G0 = b - -64
	m.StepsLeft = c
	return g
c:
	h = l2 + 16
	goto d
e:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	m.StepsLeft = c - 1
	s = Fn6542(m, l0, h, d+-24)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8498338
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8537657
	m.StepsLeft = c - 1
	Fn11038(m, l0, 56, d+-48, 2)
	a = m.M
	c = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if j != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0 + 12
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	g = i
	goto b
l:
	m.StepsLeft = c - 1
	Fn1062(m, j)
	a = m.M
	c = m.StepsLeft
	goto m
f:
	g = 0
	goto b
g:
	n = 8637704
	goto h
i:
	o = 0
	if 18446743528248705024 <= uint64(f) {
		goto n
	}
	p = o
o:
	switch p {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto p
	case 6:
		goto q
	case 8:
		goto r
	case 10:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8479874
	*(*int32)(unsafe.Add(a, uint32(b))) = 8498338
	m.StepsLeft = c - 1
	Fn11038(m, l0, 69, b, 1)
	a = m.M
	c = m.StepsLeft
	g = o
	goto b
r:
	e = 8477382
	goto a
s:
	e = 8534366
	goto a
t:
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f))))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = y
	goto a
u:
	e = 8411591
	goto a
w:
	e = 8479425
	goto a
v:
	e = 8493787
	goto a
p:
	e = 8480040
	goto a
q:
	e = 8529440
	goto a
n:
	p = base.I32_wrap_i64(int64(uint64(f)>>32)) & 15
	goto o
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(z == 0)) | -515396075520
	goto k
}
func Fn2149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, f, V, W, X, F, Y, Z, aa, j, ab, ac, ad, ae, af int32
	var n, ag, ah, ai, aj, ak, al, G, k, v, am, an, w, ao, x, ap int32
	var H, aq, ar, as, at, au, y, I, J, av, aw, ax, ay, az, o, p int32
	var aA, g, aB, aC, q, l, aD, aE, z, aF, aG, K, aH, L, r, A int32
	var aI, aJ, N, aK, aL, aM, O, aN, c, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, P, aW, Q, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var e, s, B, R, t, C, a9, ba, bb int32
	var u, D, S, bc, bd, T, E, be, h, i int64
	_, _, _ = Z, ac, a9
	U = m.G0
	d = U - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	if f != 0 {
		goto j
	}
k:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = u & -4294967296
	if D != -498216206336 {
		goto l
	}
	n = base.I32_wrap_i64(u)
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai != 25380952 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[32])))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	G = al | 4
	k = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if am&16 == 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if an&8 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if x == 0 {
		y = w
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ap == 0 {
		y = w
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if H == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[31])))
	m.StepsLeft = b - 1
	as = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, ar, G, k)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	y = au
f:
	I = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if I != 0 {
		k = I
		goto m
	}
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[31])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+1836))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -523986010112
	o = d + 24
	p = 0
	aA = m.G0
	g = aA - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(p)
	m.StepsLeft = b - 1
	aB = Fn6859(m, l0, n, az, g+12, g)
	a = m.M
	b = m.StepsLeft
	if aB == p {
		r = p
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aC == 0 {
		goto o
	}
	S = *(*int64)(unsafe.Add(a, uint32(g)))
	q = base.I32_wrap_i64(S)
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch base.I32_wrap_i64(int64(uint64(S)>>32))&255 - 3 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	if q&24 != 0 {
		r = p
		goto d
	}
	z = int32(uint32(q) >> 8)
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	K = int32(uint32(aG)>>6) & 31
	if uint32(z) < uint32(K) {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	L = aH + (z-K)<<3
s:
	bd = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bd
g:
	r = 1
d:
	m.G0 = g + 16
	if r == 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if T&-4294967296 != -498216206336 {
		goto a
	}
	A = base.I32_wrap_i64(T)
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(N != 25515568)&base.B2i32(N != 25515592) != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if aK&96 != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if aL != 1021 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n+16)))
	s = aM
h:
	B = 0
	if s == B {
		t = B
		goto e
	}
	m.StepsLeft = b - 1
	R = Fn1999(m, l0, s)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		t = B
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -489626271744
	t = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C != 0 {
		goto t
	}
u:
	m.G0 = d + 32
	m.StepsLeft = b
	return t
j:
	V = 8506935
	W = 8505368
	X = d + 16
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(Y) <= uint32(F) {
		goto v
	}
w:
	Z = 4
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	j = aa + F*40
	ab = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(V))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(W))
	ac = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(X))
	ad = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(ad))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(ab))
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	af = ae + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(af))
	goto k
v:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto w
a:
	aN = m.G0
	c = aN - 16
	m.G0 = c
	E = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if E&-4294967296 == -498216206336 {
		goto x
	}
	h = E
y:
	i = h & -4294967296
	if i != -541165879296 {
		goto z
	}
	m.StepsLeft = b - 1
	aS = Fn1778(m, l0, base.I32_wrap_i64(h), 0)
	a = m.M
	b = m.StepsLeft
	e = aS
b:
	m.G0 = c + 16
	s = e
	goto h
A:
	if u&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8505368
	*(*int32)(unsafe.Add(a, uint32(d))) = 8494651
	if D == -532575944704 {
		goto B
	}
	O = 8529440
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, d, 1)
	a = m.M
	b = m.StepsLeft
	t = 0
	goto e
l:
	if D != -489626271744 {
		goto A
	}
	s = base.I32_wrap_i64(u)
	goto h
D:
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(J)
	m.StepsLeft = b - 1
	av = Fn6859(m, l0, k, G, d+20, d+24)
	a = m.M
	b = m.StepsLeft
	if av == J {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aw != 0 {
		goto a
	}
	goto n
c:
	goto D
o:
	*(*int64)(unsafe.Add(a, uint32(o))) = -523986010112
	goto g
q:
	m.StepsLeft = b - 1
	aE = Fn6155(m, l, q, o)
	a = m.M
	b = m.StepsLeft
	r = aE
	goto d
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bc = *(*int64)(unsafe.Add(a, uint32(aD+q<<3)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bc
	goto g
r:
	L = l + z<<3 + 16
	goto s
B:
	O = 8480040
	goto C
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[31])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+1300))
	e = a8
	goto b
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	e = 0
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	m.StepsLeft = b - 1
	aP = Fn6869(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto F
	}
	be = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	h = be
	goto y
G:
	if uint64(h) <= 18446743528248705023 {
		goto H
	}
	if i <= -493921239041 {
		goto I
	}
	if i != -493921239040 {
		goto J
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	m.StepsLeft = b - 1
	aY = Fn5390(m, l0, c+8, 10)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	e = aY
	goto b
z:
	if i != -489626271744 {
		goto G
	}
	e = base.I32_wrap_i64(h)
	goto b
H:
	m.StepsLeft = b - 1
	aT = Fn1790(m, l0, base.F64_reinterpret_i64(h), 10)
	a = m.M
	b = m.StepsLeft
	e = aT
	goto b
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[31])))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+2112))
	e = a3
	goto b
I:
	if i == -532575944704 {
		goto E
	}
	if i != -515396075520 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
	if base.I32_wrap_i64(h) != 0 {
		goto K
	}
	P = 544
L:
	aW = *(*int32)(unsafe.Add(a, uint32(aV+P)))
	e = aW
	goto b
K:
	P = 1876
	goto L
J:
	if i != -485331304448 {
		goto i
	}
	Q = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, Q)
	a = m.M
	b = m.StepsLeft
	e = Q
	goto b
t:
	a9 = 8
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	bb = ba - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+8)), uint32(bb))
	goto u
}
func Fn2150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, d, f, V, W, X, F, Y, Z, aa, j, ab, ac, ad, ae, af int32
	var n, ag, ah, ai, aj, ak, al, G, k, v, am, an, w, ao, x, ap int32
	var H, aq, ar, as, at, au, y, I, J, av, aw, ax, ay, az, o, p int32
	var aA, g, aB, aC, q, l, aD, aE, z, aF, aG, K, aH, L, r, A int32
	var aI, aJ, N, aK, aL, aM, O, aN, c, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, P, aW, Q, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var e, s, B, R, t, C, a9, ba, bb int32
	var u, D, S, bc, bd, T, E, be, h, i int64
	_, _, _ = Z, ac, a9
	U = m.G0
	d = U - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	if f != 0 {
		goto j
	}
k:
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = u & -4294967296
	if D != -498216206336 {
		goto l
	}
	n = base.I32_wrap_i64(u)
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai != 25380952 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[32])))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	G = al | 4
	k = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if am&16 == 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if an&8 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if x == 0 {
		y = w
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ap == 0 {
		y = w
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if H == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[31])))
	m.StepsLeft = b - 1
	as = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, ar, G, k)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	y = au
f:
	I = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if I != 0 {
		k = I
		goto m
	}
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[31])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+1836))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -523986010112
	o = d + 24
	p = 0
	aA = m.G0
	g = aA - 16
	m.G0 = g
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(p)
	m.StepsLeft = b - 1
	aB = Fn6859(m, l0, n, az, g+12, g)
	a = m.M
	b = m.StepsLeft
	if aB == p {
		r = p
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aC == 0 {
		goto o
	}
	S = *(*int64)(unsafe.Add(a, uint32(g)))
	q = base.I32_wrap_i64(S)
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch base.I32_wrap_i64(int64(uint64(S)>>32))&255 - 3 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	if q&24 != 0 {
		r = p
		goto d
	}
	z = int32(uint32(q) >> 8)
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	K = int32(uint32(aG)>>6) & 31
	if uint32(z) < uint32(K) {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	L = aH + (z-K)<<3
s:
	bd = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bd
g:
	r = 1
d:
	m.G0 = g + 16
	if r == 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if T&-4294967296 != -498216206336 {
		goto a
	}
	A = base.I32_wrap_i64(T)
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(N != 25515568)&base.B2i32(N != 25515592) != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(A+16))))
	if aK&96 != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if aL != 1021 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n+16)))
	s = aM
h:
	B = 0
	if s == B {
		t = B
		goto e
	}
	m.StepsLeft = b - 1
	R = Fn2002(m, l0, s)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		t = B
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(R) | -489626271744
	t = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C != 0 {
		goto t
	}
u:
	m.G0 = d + 32
	m.StepsLeft = b
	return t
j:
	V = 8506935
	W = 8505460
	X = d + 16
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(Y) <= uint32(F) {
		goto v
	}
w:
	Z = 4
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	j = aa + F*40
	ab = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(V))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(W))
	ac = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(X))
	ad = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(ad))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(ab))
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	af = ae + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f)+8)), uint32(af))
	goto k
v:
	m.StepsLeft = b - 1
	Fn5250(m, f)
	a = m.M
	b = m.StepsLeft
	goto w
a:
	aN = m.G0
	c = aN - 16
	m.G0 = c
	E = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if E&-4294967296 == -498216206336 {
		goto x
	}
	h = E
y:
	i = h & -4294967296
	if i != -541165879296 {
		goto z
	}
	m.StepsLeft = b - 1
	aS = Fn1778(m, l0, base.I32_wrap_i64(h), 0)
	a = m.M
	b = m.StepsLeft
	e = aS
b:
	m.G0 = c + 16
	s = e
	goto h
A:
	if u&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8505460
	*(*int32)(unsafe.Add(a, uint32(d))) = 8494651
	if D == -532575944704 {
		goto B
	}
	O = 8529440
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, d, 1)
	a = m.M
	b = m.StepsLeft
	t = 0
	goto e
l:
	if D != -489626271744 {
		goto A
	}
	s = base.I32_wrap_i64(u)
	goto h
D:
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(J)
	m.StepsLeft = b - 1
	av = Fn6859(m, l0, k, G, d+20, d+24)
	a = m.M
	b = m.StepsLeft
	if av == J {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if aw != 0 {
		goto a
	}
	goto n
c:
	goto D
o:
	*(*int64)(unsafe.Add(a, uint32(o))) = -523986010112
	goto g
q:
	m.StepsLeft = b - 1
	aE = Fn6155(m, l, q, o)
	a = m.M
	b = m.StepsLeft
	r = aE
	goto d
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bc = *(*int64)(unsafe.Add(a, uint32(aD+q<<3)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bc
	goto g
r:
	L = l + z<<3 + 16
	goto s
B:
	O = 8480040
	goto C
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[31])))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+1300))
	e = a8
	goto b
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	e = 0
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	m.StepsLeft = b - 1
	aP = Fn6869(m, l0, 3, c+8)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto F
	}
	be = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	h = be
	goto y
G:
	if uint64(h) <= 18446743528248705023 {
		goto H
	}
	if i <= -493921239041 {
		goto I
	}
	if i != -493921239040 {
		goto J
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 32
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	m.StepsLeft = b - 1
	aY = Fn5390(m, l0, c+8, 10)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	e = aY
	goto b
z:
	if i != -489626271744 {
		goto G
	}
	e = base.I32_wrap_i64(h)
	goto b
H:
	m.StepsLeft = b - 1
	aT = Fn1790(m, l0, base.F64_reinterpret_i64(h), 10)
	a = m.M
	b = m.StepsLeft
	e = aT
	goto b
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[31])))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+2112))
	e = a3
	goto b
I:
	if i == -532575944704 {
		goto E
	}
	if i != -515396075520 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
	if base.I32_wrap_i64(h) != 0 {
		goto K
	}
	P = 544
L:
	aW = *(*int32)(unsafe.Add(a, uint32(aV+P)))
	e = aW
	goto b
K:
	P = 1876
	goto L
J:
	if i != -485331304448 {
		goto i
	}
	Q = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, Q)
	a = m.M
	b = m.StepsLeft
	e = Q
	goto b
t:
	a9 = 8
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	bb = ba - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+8)), uint32(bb))
	goto u
}
func Fn2327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, z, l, n, e, f, A, o, T, B, C, v, p, D, w, E int32
	var U, F, V, G, H, q, r, W, x, s, X, I, y, J, Y, K int32
	var Z, L, N, aa, O, P, ab, Q, g, h, i, j, k, d, ac, t int32
	var ad, ae, u, af int32
	var R, S int64
	_ = T
	c = 0
	z = l8 + 2
	if uint32(l9) <= uint32(z) {
		d = c
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32((l-48)&65535) <= 9 {
		goto e
	}
	q = 8
	r = 4
	switch l - 36 {
	case 0:
		goto f
	case 1, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		d = c
		goto a
	case 2:
		goto g
	case 3:
		goto h
	case 24:
		goto i
	default:
	}
	if l == 96 {
		g = l1
		h = l2
		i = q
		j = c
		k = r
		goto b
	}
	d = c
a:
	m.StepsLeft = b
	return d
j:
	ae = m.G0
	u = ae - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(u))) = y
	m.StepsLeft = b - 1
	af = Fn10873(m, 8584077, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = af
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ac = m.G0
	t = ac - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	m.StepsLeft = b - 1
	ad = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = ad
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 1
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	e = l & 15
	if uint32(n) < uint32(e) {
		d = c
		goto a
	}
	f = l8 + 4
	if uint32(l9) <= uint32(f) {
		v = f
		p = e
		goto d
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((A-48)&65535) {
		v = f
		p = e
		goto d
	}
	o = e*10 + A&15
	T = base.B2i32(uint32(n) < uint32(o))
	if uint32(n) < uint32(o) {
		goto l
	}
	B = o
m:
	if uint32(n) < uint32(o) {
		goto n
	}
	C = l8 + 6
o:
	v = C
	p = B
d:
	if p == 0 {
		d = c
		goto a
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l11))) = (v - l8) >> (uint(D) % 32)
	w = p - D
	E = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(E) <= uint32(w) {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	R = *(*int64)(unsafe.Add(a, uint32(U+w<<3)))
	if R&-4294967296 != -523986010112 {
		goto p
	}
	G = l0
	H = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l10)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l10))) = G
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = 0
	goto c
l:
	B = e
	goto m
n:
	C = f
	goto o
p:
	F = base.I32_wrap_i64(R)
	V = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = F
	H = V
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l10))) = g
	*(*int32)(unsafe.Add(a, uint32(l10+k))) = j
	*(*int32)(unsafe.Add(a, uint32(i+l10))) = h
	*(*int32)(unsafe.Add(a, uint32(l11))) = 2
	goto c
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(Q) <= uint32(l3) {
		goto r
	}
	g = l1
	h = Q - l3
	i = q
	j = l3
	k = r
	goto b
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = l0
	h = ab
	i = q
	j = c
	k = r
	goto b
f:
	P = 1
	g = l6
	h = P
	i = q
	j = (l8 - l7) >> (uint(P) % 32)
	k = r
	goto b
i:
	W = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if W == 0 {
		d = c
		goto a
	}
	x = l8 + 4
	if uint32(l9) <= uint32(x) {
		d = c
		goto a
	}
	s = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(x+s))))
	if X != 62 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l11))) = s>>1 + 3
	y = *(*int32)(unsafe.Add(a, uint32(l12)))
	J = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if uint32(J) <= uint32(y) {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	S = *(*int64)(unsafe.Add(a, uint32(Y+y<<3)))
	if S&-4294967296 != -523986010112 {
		goto u
	}
	L = l0
	N = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l10)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l10))) = L
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l12)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l12))) = aa + O
	m.StepsLeft = b
	return O
t:
	I = s + 2
	if uint32(x+I) < uint32(l9) {
		s = I
		goto s
	}
	d = c
	goto a
u:
	K = base.I32_wrap_i64(S)
	Z = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = K
	N = Z
	goto v
r:
	g = l0
	h = 0
	i = 4
	j = c
	k = 8
	goto b
}
func Fn2430(m *base.Module, l0 int32, l1 int32) int32 {
	var aA uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, q, D, aC, e, aD, r, E, s, aE, h, i, aF, j, t, F int32
	var X, u, G, d, Y, aG, aH, aI, aJ, aK, aL, aM, v, aN, aO, H int32
	var f, Z, aP, aQ, w, aa, aR, aS, ab, I, J, ac, aT, aU, ad, K int32
	var aV, aW, k, L, aX, c, ae, af, ag, g, N, ah, ai, aj, x, ak int32
	var al, O, aY, am, an, ao, P, Q, R, ap, aq, ar, aZ, S, l, T int32
	var as, y, at, au, U, a0, a1, av, aw, a2, a3, ax, n, z, a4, A int32
	var o, ay, az, a5, a6, a7, V, W, a8, a9, B, C, ba, p int64
	aB = m.G0
	q = aB - 16
	m.G0 = q
	D = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aC != D {
		A = D
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if e != 0 {
		goto j
	}
	r = 0
k:
	E = e + r<<2
	s = E + r<<4
	if e == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(aE) {
		j = E
		t = e
		goto d
	}
	h = e + 4
	i = r<<2 + e + 16
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(i) {
		j = i
		t = h
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aF) < 2 {
		h = h + 4
		i = i + 16
		goto m
	}
	j = i
	t = h
d:
	if j == s {
		A = D
		goto c
	}
	F = j
	X = t
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int64)(unsafe.Add(a, uint32(F)))
	ay = o & -4294967296
	if ay != -485331304448 {
		goto o
	}
	Z = base.I32_wrap_i64(o)
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aP != -1 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = aQ
p:
	if w == 0 {
		goto a
	}
	aa = w & -1048576
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aR == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w-8)))
	ab = aS & -4
r:
	I = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 18446743571198377983 < uint64(o) {
		goto s
	}
	J = 0
t:
	ac = J & -1048576
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aT == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(J-8)))
	ad = aU & -4
v:
	K = *(*int32)(unsafe.Add(a, uint32(ad)))
	if I == K {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if int32(1)<<(uint(aV)%32)&12 == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if int32(1)<<(uint(aW)%32)&12 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = K
	k = I + 168
	L = q + 12
	aX = m.G0
	c = aX - 32
	m.G0 = c
	ae = -2
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	ag = af * -480352335
	if uint32(ag) <= 1 {
		goto w
	}
	g = ag & ae
x:
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if N == 0 {
		goto y
	}
	az = *(*int64)(unsafe.Add(a, uint32(k)))
	ah = base.I32_wrap_i64(az) & 255
	ai = int32(uint32(g) >> (uint(ah) % 32))
	aj = 2
	x = N + ai<<(uint(aj)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	ak = 32 - ah
	al = x + int32(1)<<(uint(ak)%32)<<(uint(aj)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if O == 0 {
		goto z
	}
	if O&-2 != g {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if aY != af {
		goto e
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	p = a6
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	if base.I32_wrap_i64(p) == 0 {
		goto g
	}
	aw = 1
	a2 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(p)>>32)))))
	if uint32(aw) < uint32(a2) {
		ax = aw
		goto A
	}
g:
	m.StepsLeft = b - 1
	a3 = Fn1536(m, k, c+8, L)
	a = m.M
	b = m.StepsLeft
	ax = a3
A:
	m.G0 = c + 32
	if ax != 0 {
		goto a
	}
	A = 0
c:
	m.G0 = q + 16
	m.StepsLeft = b
	return A
j:
	r = int32(1) << (uint(32-aD) % 32)
	goto k
l:
	j = E
	t = 0
	goto d
B:
	A = 1
	goto c
a:
	n = F + 16
	z = X + 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(n) {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(a4) < 2 {
		n = n + 16
		z = z + 4
		goto C
	}
D:
	if n != s {
		F = n
		X = z
		goto n
	}
	goto B
o:
	if ay != -498216206336 {
		goto a
	}
	u = 0
	G = base.I32_wrap_i64(o)
	if G == u {
		f = u
		goto b
	}
	d = G
E:
	aA++
	if aA&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if aG&48 != 0 {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI != 25437567 {
		goto G
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+672))
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aK == aM {
		goto H
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if v == 0 {
		f = u
		goto b
	}
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	if aN&1 != 0 {
		goto I
	}
	H = v
J:
	if H != 0 {
		d = H
		goto E
	}
	f = u
b:
	if G != f {
		w = f
		goto p
	}
	goto a
F:
	f = d
	goto b
G:
	f = d
	goto b
H:
	f = d
	goto b
I:
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)))))
	H = aO & -8
	goto J
q:
	ab = aa + 32
	goto r
s:
	J = base.I32_wrap_i64(o)
	goto t
u:
	ad = ac + 32
	goto v
w:
	g = ae
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto g
z:
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	p = a5
	goto f
e:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(am)
	an = -1
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ao = x
	P = O
	Q = 1
	R = N
	ap = am
	aq = ai
	V = az
	W = a7
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = c + 8
	if ap != 0 {
		S = ar
		l = R
		B = V
		C = W
		T = 1
		goto h
	}
	if P == 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = P | 1
	a9 = *(*int64)(unsafe.Add(a, uint32(k)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	S = c + 24
	l = aZ
	B = a9
	C = W
	T = 0
h:
	as = (Q + aq) & int32(int64(an<<(uint(ak)%32))^int64(an))
	y = l + as<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	if l != 0 {
		goto M
	}
	at = 0
N:
	au = y + at<<2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if U != 0 {
		goto O
	}
	av = S
P:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	ba = *(*int64)(unsafe.Add(a, uint32(av)))
	p = ba
	goto f
L:
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	S = ar
	l = R
	B = V
	C = a8
	T = 1
	goto h
M:
	at = int32(1) << (uint(32-base.I32_wrap_i64(B)&255) % 32)
	goto N
i:
	ao = y
	P = U
	Q = Q + 1
	R = l
	ap = T
	aq = as
	V = B
	W = C
	goto K
O:
	if U&-2 != g {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(au)))
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a0 != a1 {
		goto i
	}
	av = c + 24
	goto P
}
func Fn2462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var am, b, F, G, H, f, h, I, l, J, n, K, L, o, an, ao int32
	var N, p, q, O, P, r, Q, ap, s, g, t, u, v, R, S, w int32
	var aq, ar, T, x, U, as, d, y, at, V, au, W, X, av, aw, ax int32
	var Y, Z, ay, az, aa, aA, ab, ac, aB, aC, z, aD, e, aE, ad, A int32
	var ae, af, ag, B, aF, aG, ah, aH, aI, ai, aJ, aK, aL, aM, aj, C int32
	var aN, aO, aP, ak int32
	var al, aQ, aR, aS, D, E, aT, aU, i, j, aV, k int64
	_ = aN
	am = m.G0
	b = am - 16
	m.G0 = b
	F = -2
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = G * -480352335
	if uint32(H) <= 1 {
		goto g
	}
	f = H & F
h:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if h == 0 {
		goto i
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	I = base.I32_wrap_i64(al) & 255
	l = int32(uint32(f) >> (uint(I) % 32))
	J = 2
	n = h + l<<(uint(J)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	K = 32 - I
	L = h + int32(1)<<(uint(K)%32)<<(uint(J)%32) + l<<3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto j
	}
	if o&-2 != f {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if an != G {
		goto b
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = aR
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	x = base.I32_wrap_i64(k)
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	U = base.I32_wrap_i64(int64(uint64(k) >> 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	if x == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(as) < 2 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = d & -1048576
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at != 0 {
		goto a
	}
	V = y - -64
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(d)>>6)&16380-256)))))
	W = int32(uint32(d) >> 3)
	if int32(uint32(au)>>(uint(W)%32))&1 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)+32))
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X)+8))))
	if av != 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aA == 1 {
		goto a
	}
	ab = 1
	ac = W&131071 + ab
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(ac)>>3)&32764-256)))))
	if int32(uint32(aC)>>(uint(ac)%32))&ab == aB {
		goto a
	}
	z = 0
	aD = m.G0
	e = aD - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(z)
	aE = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aE+172)))
	if ad != 0 {
		goto l
	}
	ag = z
m:
	B = d & -1048576
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d&-8-8)))
	ah = aG & -4
o:
	aH = *(*int32)(unsafe.Add(a, uint32(ah)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if aI != 1 {
		goto p
	}
	aj = ag
q:
	if aj == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C == 0 {
		goto d
	}
	aN = 8
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	aP = aO - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(C)+8)), uint32(aP))
d:
	m.G0 = e + 16
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return
g:
	f = F
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = aQ
	goto c
b:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ao)
	N = -1
	aS = *(*int64)(unsafe.Add(a, uint32(b)))
	p = h
	q = o
	O = l
	P = n
	r = 1
	Q = 0
	D = al
	E = aS
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Q != 0 {
		s = b
		g = p
		i = D
		j = E
		t = 1
		goto e
	}
	if q == 1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = q | 1
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	s = b + 8
	g = ap
	i = aU
	j = E
	t = 0
e:
	u = (O + r) & int32(int64(N<<(uint(K)%32))^int64(N))
	v = g + u<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if g != 0 {
		goto t
	}
	R = 0
u:
	S = g + R<<2 + u<<3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto v
	}
	T = s
w:
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	aV = *(*int64)(unsafe.Add(a, uint32(T)))
	k = aV
	goto c
s:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	s = b
	g = p
	i = D
	j = aT
	t = 1
	goto e
t:
	R = int32(1) << (uint(32-base.I32_wrap_i64(i)&255) % 32)
	goto u
f:
	p = g
	q = w
	O = u
	P = v
	r = r + 1
	Q = t
	D = i
	E = j
	goto r
v:
	if w&-2 != f {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aq != ar {
		goto f
	}
	T = b + 8
	goto w
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d&-1048576)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Y = 7
	Z = d & Y
	if Z == Y {
		goto x
	}
	aa = Z
y:
	m.StepsLeft = c - 1
	Fn3508(m, ax, d&-8, aa)
	a = m.M
	c = m.StepsLeft
	goto a
x:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[19])))
	aa = az
	goto y
l:
	A = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	if A != 0 {
		goto z
	}
A:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(af)
	ag = af
	goto m
z:
	ae = 0
	m.StepsLeft = c - 1
	Fn1154(m, A, 8495374, ae, e+8, 31, ae)
	a = m.M
	c = m.StepsLeft
	goto A
B:
	ak = 0
	m.StepsLeft = c - 1
	Fn10874(m, ak, ak)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ah = B + 32
	goto o
p:
	ai = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ai)+3444))
	if aJ == 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ai)+3440))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.StepsLeft = c - 1
	Fn3524(m, aL, d)
	a = m.M
	c = m.StepsLeft
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	aj = aM
	goto q
}
func Fn2514(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, Q, c, e, aF, o, h, p, aG, i, j, aH, v, q, aI, R int32
	var k, S, T, w, U, x, y, aJ, aK, V, z, aL, aM, aN, aO, W int32
	var X, aP, A, aQ, aR, B, Y, aS, aT, aU, aV, aW, C, Z, aX, r int32
	var d, aa, aY, aZ, ab, ac, D, ad, a0, ae, s, E, af, F, G, ag int32
	var ah, ai, H, aj, ak, I, al, J, K, L, a1, am, an, N, a2, ao int32
	var ap, a3, aq, a4, a5, a6, ar, as, t, f, l, a7, n, a8, at, g int32
	var au, a9, ba, av, aw, bb, O, ax, ay, bc, bd, u, be, az, aA, bf int32
	var P, bg, bh, bi int32
	var aB, aC, aD, bj int64
	_, _, _ = aO, aU, bi
	aE = m.G0
	Q = 32
	c = aE - Q
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if e != 0 {
		goto e
	}
	o = 0
f:
	h = e + o<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	p = h + o<<3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	if e == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(aG) {
		v = e
		q = h
		goto c
	}
	i = e + 4
	j = o<<2 + e + 8
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(j) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aH) < 2 {
		i = i + 4
		j = j + 8
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	v = i
	q = j
c:
	aI = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 32
	if q != p {
		goto j
	}
k:
	n = c + 4
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+20)))
	if a8 != 1 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = bj + 256
	g = *(*int32)(unsafe.Add(a, uint32(n)+16))
	au = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	av = 32 - ba
	aw = int32(1) << (uint(av) % 32)
	bb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bb != 0 {
		goto l
	}
	O = 0
m:
	if uint32(au+a9) < uint32(int32(uint32(O*3)>>2)) {
		goto a
	}
	ax = 2
	if uint32(au) < uint32(int32(uint32(O)>>(uint(ax)%32))) {
		goto n
	}
	ay = aw
o:
	m.StepsLeft = b - 1
	bc = Fn2497(m, g, ay, 0)
	a = m.M
	b = m.StepsLeft
	if bc != 2 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2534(m, g)
	a = m.M
	b = m.StepsLeft
a:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+21)))
	if bd != 1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+16))
	be = *(*int32)(unsafe.Add(a, uint32(u)+20))
	az = be << 2
	if 12 <= uint32(az) {
		goto p
	}
	P = 4
q:
	bg = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bg == 0 {
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if int32(uint32(P)>>(uint(32-bh)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bi = Fn2497(m, u, P, 0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	o = int32(1) << (uint(Q-aF) % 32)
	goto f
g:
	v = 0
	q = h
	goto c
j:
	R = v
	k = q
	S = p
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = T + 16
	aB = *(*int64)(unsafe.Add(a, uint32(w)))
	U = base.I32_wrap_i64(aB)
	if aB&-4294967296 != -523986010112 {
		goto s
	}
	x = 0
t:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	if x == 0 {
		goto d
	}
	y = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if aJ == y {
		goto u
	}
	V = y
	z = y
v:
	m.StepsLeft = b - 1
	aL = Fn3523(m, l1, T, U)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto w
	}
x:
	if z != 0 {
		goto y
	}
z:
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int64)(unsafe.Add(a, uint32(w)))
	if aC&-4294967296 != -523986010112 {
		goto A
	}
	X = 0
B:
	if W == X {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(W)
d:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aP
	A = 0
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if aQ == A {
		goto C
	}
	B = A
	Y = A
D:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8397195)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto E
	}
F:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aV != aW {
		goto G
	}
	ar = R
	as = k
	t = S
H:
	f = as + 8
	l = ar + 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t) <= uint32(f) {
		goto J
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(a7) < 2 {
		f = f + 8
		l = l + 4
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if f != t {
		R = l
		k = f
		S = t
		goto r
	}
	goto k
s:
	x = U
	goto t
u:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	V = aK
	z = l1
	goto v
w:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+28, 8412017)
	a = m.M
	b = m.StepsLeft
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(z)+104)) = V
	goto z
A:
	X = base.I32_wrap_i64(aC)
	goto B
C:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	B = l1
	Y = aR
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(B)+104)) = Y
	goto F
G:
	C = c + 4
	Z = c + 28
	aX = m.G0
	r = aX - 16
	m.G0 = r
	d = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(C)))
	aa = base.I32_wrap_i64(aD)
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aD
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.StepsLeft = b - 1
	Fn2560(m, d, r+8)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ac = 32 - ab
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = -2
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	ae = a0 * -480352335
	if uint32(ae) <= 1 {
		goto K
	}
	s = ae & ad
L:
	E = int32(uint32(s) >> (uint(ab) % 32))
	af = 2
	F = D + E<<(uint(af)%32)
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(G) < uint32(af) {
		goto M
	}
	ah = -1
	ai = E
	H = 1
	aj = F
	ak = G
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak | I
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = (ai + H) & int32(int64(ah<<(uint(ac)%32))^int64(ah))
	K = al + J<<2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(I) < uint32(L) {
		ai = J
		H = H + I
		aj = K
		ak = L
		goto N
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	am = K
	an = L
	N = al + int32(1)<<(uint(32-a1)%32)<<2 + J<<3
O:
	if an == 1 {
		goto P
	}
	ap = s
Q:
	*(*int32)(unsafe.Add(a, uint32(am))) = ap
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(N))) = aZ
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a3 + aq
	*(*uint8)(unsafe.Add(a, uint32(C)+20)) = uint8(aq)
	m.G0 = r + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = a6
	as = a5
	t = a4
	goto H
K:
	s = ad
	goto L
M:
	if D != 0 {
		goto R
	}
	ag = 0
S:
	am = F
	an = G
	N = D + ag<<2 + E<<3
	goto O
R:
	ag = int32(1) << (uint(ac) % 32)
	goto S
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a2 - ao
	ap = s | ao
	goto Q
l:
	O = aw
	goto m
n:
	ay = ax << (uint(av) % 32)
	goto o
p:
	aA = 1
	bf = base.I32_div_u_s(az|2, int32(3))
	P = aA << (uint(0-base.I32_clz(bf-aA)) % 32)
	goto q
}
func Fn2632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var s, z, c, t, u, v, A, B, C, k, D, g, E, F, h, l int32
	var n, o, G, H, p, I, J, b, K, L, N, e, i, f, O, q int32
	var P, Q, R, w, S, x, T, U, V, y, W, X, j int32
	var Y, Z, aa, ab, ac, ad, r, ae, af, ag int64
	s = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if 268435456 <= uint32(v) {
		goto d
	}
	m.StepsLeft = d - 1
	B = Fn3252(m, u, t)
	a = m.M
	d = m.StepsLeft
	if B == 0 {
		j = s
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(E) <= 91 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = (0-l)&7 + l
	o = n + 92
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if base.B2i32(uint32(G) < uint32(o))|base.B2i32(uint32(o) < uint32(l)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	if n != 0 {
		b = n
		goto c
	}
b:
	m.StepsLeft = d - 1
	H = Fn2611(m, g, 92)
	a = m.M
	d = m.StepsLeft
	p = H
f:
	if p != 0 {
		b = p
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+73)) = uint8(J)
	j = 0
a:
	m.G0 = c + 32
	m.StepsLeft = d
	return j
d:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+74)) = uint8(A)
	j = s
	goto a
c:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+16)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(e)
	i = 4
	f = l3 + i
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	O = *(*int32)(unsafe.Add(a, uint32(k)+460))
	q = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(e)
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b)+33)))
	Q = P&64512 | 520
	*(*uint16)(unsafe.Add(a, uint32(b)+33)) = uint16(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+20)))
	w = R<<3 | i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w & 12
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q)+13)))
	x = S<<(uint(i)%32) | w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x & 28
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(e)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C&49152 | (T<<5|x)&60
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+70)) = e
	U = L & 40959
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	if D != 0 {
		goto g
	}
	y = 640
h:
	W = V&63488 | y
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	j = b
	goto a
e:
	m.StepsLeft = d - 1
	F = Fn2612(m, g, 92)
	a = m.M
	d = m.StepsLeft
	p = F
	goto f
g:
	y = 128
	goto h
}
func Fn2789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ak, c, al, q, am, r, s, C, D, E, t, F, G, H, an int32
	var I, J, u, ao, ap, g, K, L, aq, N, O, v, ar, as, j, P int32
	var at, f, Q, R, S, k, l, au, av, n, w, T, U, aw, ax, ay int32
	var x, az, h, V, W, aA, aB, X, Y, i, y, aC, Z, aD, aE, aF int32
	var aG, aH, d, aa, ab, aI, z, o, ac, aJ, ad, aK, ae, af, ag, aL int32
	var aM, aN, ah, p, aO, A, aP, ai, aQ, e int32
	var aj int64
	B = 0
	ak = m.G0
	c = ak - 32
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if q != 0 {
		goto j
	}
k:
	t = 1
e:
	F = l0 + 936
	G = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if G != 0 {
		goto l
	}
	u = 0
	m.StepsLeft = b - 1
	ao = Fn3341(m, F, c+31, u)
	a = m.M
	b = m.StepsLeft
	if ao == u {
		e = u
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	g = ap
m:
	if g&255 != 101 {
		j = g
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if K != 0 {
		goto n
	}
	v = 0
	m.StepsLeft = b - 1
	ar = Fn3341(m, F, c+31, v)
	a = m.M
	b = m.StepsLeft
	if ar == v {
		e = v
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	j = as
f:
	if uint32((j-56)&255) < 16 {
		goto g
	}
	P = j & 255
	if uint32(P-73) < 6 {
		goto g
	}
	if P != 17 {
		goto o
	}
g:
	at = m.G0
	f = at - 32
	m.G0 = f
	Q = l0 + 624
	R = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	S = R << 5
	k = Q + S
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((l-17)&255) <= 1 {
		goto p
	}
	m.StepsLeft = b - 1
	aB = Fn3364(m, l&255)
	a = m.M
	b = m.StepsLeft
	X = l
	Y = S
	i = aB
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0+Y+628)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if aD&1 == 0 {
		goto r
	}
s:
	if i == 536871040 {
		goto t
	}
	if i != 536870925 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 8432773
	m.StepsLeft = b - 1
	aF = Fn2688(m, l0, y, 171, f)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto c
	}
	d = 536870925
d:
	m.G0 = f + 32
	if d != 0 {
		goto u
	}
	e = d
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
j:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if am != 0 {
		t = B
		goto e
	}
	r = q
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if E != 0 {
		r = E
		goto v
	}
	goto k
w:
	if int32(1)<<(uint(s)%32)&234 != 0 {
		goto x
	}
	C = 0
y:
	if C != 0 {
		t = B
		goto e
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 241, D, 1)
	a = m.M
	b = m.StepsLeft
	e = D
	goto a
x:
	C = base.B2i32(uint32(s) <= 7)
	goto y
l:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = G - H
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	I = (an + H) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+I<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(J)
	g = J
	goto m
n:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = K - L
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	N = (aq + L) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(O)
	j = O
	goto f
u:
	if d == 536870925 {
		goto z
	}
A:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aL != 0 {
		p = 10
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN&2 != 0 {
		goto C
	}
	ah = 10
D:
	p = ah
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aj = *(*int64)(unsafe.Add(a, uint32(l0+aO<<5+628)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	A = 0
	m.StepsLeft = b - 1
	aP = Fn2806(m, l0, d, p, c+8, A)
	a = m.M
	b = m.StepsLeft
	if aP == A {
		e = A
		goto a
	}
	ai = base.B2i32(g&255 == 101)
	m.StepsLeft = b - 1
	aQ = Fn2807(m, l0, 12, l1, 0, ai, d, 1, ai, l3, base.B2i32(p == 13))
	a = m.M
	b = m.StepsLeft
	e = aQ
	goto a
o:
	aa = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 300, aa, 1)
	a = m.M
	b = m.StepsLeft
	e = aa
	goto a
E:
	m.StepsLeft = b - 1
	Fn10874(m, w, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if n&-268435456 == 268435456 {
		goto F
	}
	x = n & -268238848
	if x != 537001984 {
		goto G
	}
	h = 2
b:
	if h != av-au {
		goto H
	}
	V = l
I:
	W = R << 5
	aA = *(*int32)(unsafe.Add(a, uint32(Q+W)+16))
	X = V
	Y = W
	i = aA
	goto q
F:
	w = n & 268435455
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)+276))
	if uint32(U) <= uint32(w) {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(T)+272))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+w<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	h = ay
	goto b
J:
	h = 3
	goto b
G:
	if x == 536936448 {
		h = 1
		goto b
	}
	if x != 536870912 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(n&65535*12)+uint32(_consts[39])))
	h = az
	goto b
H:
	V = 126
	goto I
c:
	d = 0
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8482065
	m.StepsLeft = b - 1
	aH = Fn2688(m, l0, y, 171, f+16)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		d = 536871040
		goto d
	}
	goto c
h:
	m.StepsLeft = b - 1
	aG = Fn2679(m, l0, i, y, l2, X&255)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto c
	}
	d = i
	goto d
r:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+33)))
	if aE&64 == 0 {
		goto h
	}
	goto s
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)+168))
	*(*int32)(unsafe.Add(a, uint32(ab)+168)) = aI + 1
	goto A
B:
	o = 12
	ac = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+33)))
	if int32(uint32(aJ&64)>>6) != 0 {
		goto K
	}
	ad = 13
L:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+5)))
	if aK&1 != 0 {
		goto M
	}
	ae = ad
N:
	if g&255 == 101 {
		goto O
	}
	af = ae
P:
	if l3 != 0 {
		goto Q
	}
	ag = af
R:
	p = ag
	goto i
K:
	ad = o
	goto L
M:
	ae = o
	goto N
O:
	af = o
	goto P
Q:
	ag = o
	goto R
C:
	ah = 11
	goto D
}
func Fn2915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ak, c, al, q, am, r, s, C, D, E, t, F, G, H, an int32
	var I, J, u, ao, ap, g, K, L, aq, N, O, v, ar, as, j, P int32
	var at, f, Q, R, S, k, l, au, av, n, w, T, U, aw, ax, ay int32
	var x, az, h, V, W, aA, aB, X, Y, i, y, aC, Z, aD, aE, aF int32
	var aG, aH, d, aa, ab, aI, z, o, ac, aJ, ad, aK, ae, af, ag, aL int32
	var aM, aN, ah, p, aO, A, aP, ai, aQ, e int32
	var aj int64
	B = 0
	ak = m.G0
	c = ak - 32
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if q != 0 {
		goto j
	}
k:
	t = 1
e:
	F = l0 + 936
	G = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if G != 0 {
		goto l
	}
	u = 0
	m.StepsLeft = b - 1
	ao = Fn3359(m, F, c+31, u)
	a = m.M
	b = m.StepsLeft
	if ao == u {
		e = u
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	g = ap
m:
	if g&255 != 101 {
		j = g
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if K != 0 {
		goto n
	}
	v = 0
	m.StepsLeft = b - 1
	ar = Fn3359(m, F, c+31, v)
	a = m.M
	b = m.StepsLeft
	if ar == v {
		e = v
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	j = as
f:
	if uint32((j-56)&255) < 16 {
		goto g
	}
	P = j & 255
	if uint32(P-73) < 6 {
		goto g
	}
	if P != 17 {
		goto o
	}
g:
	at = m.G0
	f = at - 32
	m.G0 = f
	Q = l0 + 624
	R = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	S = R << 5
	k = Q + S
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((l-17)&255) <= 1 {
		goto p
	}
	m.StepsLeft = b - 1
	aB = Fn3364(m, l&255)
	a = m.M
	b = m.StepsLeft
	X = l
	Y = S
	i = aB
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0+Y+628)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if aD&1 == 0 {
		goto r
	}
s:
	if i == 536871040 {
		goto t
	}
	if i != 536870925 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 8432773
	m.StepsLeft = b - 1
	aF = Fn2688(m, l0, y, 171, f)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto c
	}
	d = 536870925
d:
	m.G0 = f + 32
	if d != 0 {
		goto u
	}
	e = d
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
j:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if am != 0 {
		t = B
		goto e
	}
	r = q
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s != 0 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if E != 0 {
		r = E
		goto v
	}
	goto k
w:
	if int32(1)<<(uint(s)%32)&234 != 0 {
		goto x
	}
	C = 0
y:
	if C != 0 {
		t = B
		goto e
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 241, D, 1)
	a = m.M
	b = m.StepsLeft
	e = D
	goto a
x:
	C = base.B2i32(uint32(s) <= 7)
	goto y
l:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = G - H
	an = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	I = (an + H) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+I<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(J)
	g = J
	goto m
n:
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = K - L
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	N = (aq + L) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(O)
	j = O
	goto f
u:
	if d == 536870925 {
		goto z
	}
A:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aL != 0 {
		p = 10
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN&2 != 0 {
		goto C
	}
	ah = 10
D:
	p = ah
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aj = *(*int64)(unsafe.Add(a, uint32(l0+aO<<5+628)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	A = 0
	m.StepsLeft = b - 1
	aP = Fn2867(m, l0, d, p, c+8, A)
	a = m.M
	b = m.StepsLeft
	if aP == A {
		e = A
		goto a
	}
	ai = base.B2i32(g&255 == 101)
	m.StepsLeft = b - 1
	aQ = Fn2931(m, l0, 12, l1, 0, ai, d, 1, ai, l3, base.B2i32(p == 13))
	a = m.M
	b = m.StepsLeft
	e = aQ
	goto a
o:
	aa = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 300, aa, 1)
	a = m.M
	b = m.StepsLeft
	e = aa
	goto a
E:
	m.StepsLeft = b - 1
	Fn10874(m, w, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if n&-268435456 == 268435456 {
		goto F
	}
	x = n & -268238848
	if x != 537001984 {
		goto G
	}
	h = 2
b:
	if h != av-au {
		goto H
	}
	V = l
I:
	W = R << 5
	aA = *(*int32)(unsafe.Add(a, uint32(Q+W)+16))
	X = V
	Y = W
	i = aA
	goto q
F:
	w = n & 268435455
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)+276))
	if uint32(U) <= uint32(w) {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(T)+272))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+w<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	h = ay
	goto b
J:
	h = 3
	goto b
G:
	if x == 536936448 {
		h = 1
		goto b
	}
	if x != 536870912 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(n&65535*12)+uint32(_consts[39])))
	h = az
	goto b
H:
	V = 126
	goto I
c:
	d = 0
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8482065
	m.StepsLeft = b - 1
	aH = Fn2688(m, l0, y, 171, f+16)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		d = 536871040
		goto d
	}
	goto c
h:
	m.StepsLeft = b - 1
	aG = Fn2679(m, l0, i, y, l2, X&255)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto c
	}
	d = i
	goto d
r:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+33)))
	if aE&64 == 0 {
		goto h
	}
	goto s
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)+168))
	*(*int32)(unsafe.Add(a, uint32(ab)+168)) = aI + 1
	goto A
B:
	o = 12
	ac = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+33)))
	if int32(uint32(aJ&64)>>6) != 0 {
		goto K
	}
	ad = 13
L:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+5)))
	if aK&1 != 0 {
		goto M
	}
	ae = ad
N:
	if g&255 == 101 {
		goto O
	}
	af = ae
P:
	if l3 != 0 {
		goto Q
	}
	ag = af
R:
	p = ag
	goto i
K:
	ad = o
	goto L
M:
	ae = o
	goto N
O:
	af = o
	goto P
Q:
	ag = o
	goto R
C:
	ah = 11
	goto D
}
func Fn2961(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, c, k, y, z, A, l, B, C, D, h, E, n, F, G int32
	var H, o, i, I, J, K, p, L, N, j, O, P, d, Q, q, R int32
	var S, r, s, T, U, t, V, W, X, u, Y, f, v, Z, aa, ab int32
	var ac, w, ad, ae, x, af, ag, ah, ai int32
	e = l1
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 141 {
		goto d
	}
	n = c + 4
	if n < 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(F-c) <= 3 {
		goto e
	}
	o = n
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	i = e << 3
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[40]))))
	if I&1 != 0 {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(K+c))) = uint8(e)
	p = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[41]))))
	if p < 0 {
		goto c
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[42]))))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	j = L + (N - p)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = j
	O = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(j) <= uint32(O) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = j
c:
	switch e - 139 {
	case 0, 3:
		goto i
	default:
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 16777216 <= uint32(d+Q) {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if S == d {
		goto l
	}
	t = d
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(V+t<<2))) = R
	W = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = X + c
	Y = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(u+3))) = uint8(Y)
	*(*uint16)(unsafe.Add(a, uint32(u)+1)) = uint16(d)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = f + 5
	if v < 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aa-f) <= 4 {
		goto n
	}
	w = v
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = 140
	*(*uint8)(unsafe.Add(a, uint32(ad+f))) = uint8(ae)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(af) < uint32(x) {
		goto p
	}
q:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ag+f)+1)) = Z
r:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+74)) = uint8(ai)
	goto a
d:
	k = c + 1
	if k < 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == y {
		goto s
	}
	l = k
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = 141
	*(*uint8)(unsafe.Add(a, uint32(B+c))) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	h = D - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(h) <= uint32(E) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = h
	m.StepsLeft = b
	return 1
s:
	m.StepsLeft = b - 1
	z = Fn11124(m, g, 1, 128)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = A + 1
	goto t
e:
	m.StepsLeft = b - 1
	G = Fn11124(m, g, 4, 128)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = H + 4
	goto f
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = J + 1
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = P + 1
	goto j
k:
	q = 0
	m.StepsLeft = b - 1
	Fn2962(m, l0, q, 294, q)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	r = 1
	s = 3
	m.StepsLeft = b - 1
	T = Fn11042(m, l0+220, r, 2, s, s, 268435455, 4, r)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	t = U
	goto m
n:
	m.StepsLeft = b - 1
	ab = Fn11124(m, g, 5, 128)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = ac + 5
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = x
	goto q
}
func Fn3101(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var e, c, d, f, K, q, aj, r, L, g, N, s, t, h, u, v int32
	var O, P, ak, Q, R, S, T, w, U, x, y, V, W, X, z, Y int32
	var A, i, j, k, l, Z, n, aa, ab, ac, ad, ae, af, B, C, D int32
	var E, F, G, o, p, ag, ah, ai, H, I, J int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if e&16 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e&7 == 0 {
		goto e
	}
	L = e & 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+42)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&2 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if L != 0 {
		goto g
	}
	F = c
	G = f + c<<2
	o = g
	p = Y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if ag&1073741823 != 0 {
		goto a
	}
	if ag&1073741824 != 0 {
		goto i
	}
	if uint32(F) < uint32(s) {
		H = o
		I = p
		goto b
	}
	ai = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ai
	H = o
	I = ai
b:
	J = F + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = J
	if J != d {
		F = J
		G = G + 4
		o = H
		p = I
		goto h
	}
a:
	m.StepsLeft = b
	return
e:
	K = c
	q = f + c<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if aj&1073741823 != 0 {
		goto a
	}
	r = K + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	if r != d {
		K = r
		q = q + 4
		goto j
	}
	goto a
f:
	if L != 0 {
		goto k
	}
	U = c
	x = f + c<<2
	y = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V&1073741823 != 0 {
		goto a
	}
	if V&1073741824 != 0 {
		goto m
	}
	X = y
n:
	z = U + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	if z != d {
		U = z
		x = x + 4
		y = X
		goto l
	}
	goto a
k:
	t = c
	h = f + c<<2
	u = g
	v = N
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O&1073741823 != 0 {
		goto a
	}
	if uint32(t) < uint32(s) {
		goto p
	}
	Q = v
	R = O
q:
	if R&1073741824 != 0 {
		goto r
	}
	T = u
s:
	w = t + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	if w != d {
		t = w
		h = h + 4
		u = T
		v = Q
		goto o
	}
	goto a
p:
	P = v + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(P)
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = P
	R = ak
	goto q
r:
	S = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = S
	T = S
	goto s
m:
	W = y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = W
	X = W
	goto n
g:
	A = c
	i = f + c<<2
	j = g
	k = N
	l = Y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z&1073741823 != 0 {
		goto a
	}
	if uint32(A) < uint32(s) {
		goto u
	}
	if Z&1073741824 == 0 {
		ae = k
		goto c
	}
	ac = k
v:
	ad = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ad
	B = ad
	C = ac
	D = l
d:
	E = A + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	if E != d {
		A = E
		i = i + 4
		j = B
		k = C
		l = D
		goto t
	}
	goto a
c:
	af = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = af
	B = j
	C = ae
	D = af
	goto d
u:
	n = k + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+42)) = uint16(n)
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa&1073741824 != 0 {
		ac = n
		goto v
	}
	ab = 0
	if base.B2i32(e&8 == ab)|base.B2i32(aa&1073741823 == ab) != 0 {
		B = j
		C = n
		D = l
		goto d
	}
	ae = n
	goto c
i:
	ah = o + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ah
	H = ah
	I = p
	goto b
}
func Fn3117(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, I, j, s, J, K, t, L, au, n, u, av, v, N, O, P int32
	var o, c, w, Q, x, e, f, aw, y, R, ax, S, ay, az, T, U int32
	var V, W, X, z, d, aA, A, Y, aB, p, Z, k, g, aC, B, aa int32
	var aD, ab, aE, aF, ac, ad, ae, af, ag, C, h, l, ah, ai, aG, q int32
	var aj, D, E, ak, aH, F, al, am, aI, an, aJ, ao, r, aK, ap, i int32
	var aL, aM, aN, aq, aO, aP, aQ, aR, aS, ar, as int32
	var G, H float64
	var aT, aU int64
	at = m.G0
	I = 16
	j = at - I
	m.G0 = j
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = s + I
	K = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if K != 0 {
		goto j
	}
	P = J
k:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = P
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = c + 16
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if x != 1122 {
		goto l
	}
	k = w
	g = Q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch aC - 1034 {
	case 0:
		goto n
	case 1:
		goto o
	case 2, 4:
		goto p
	default:
	case 8, 13:
		C = 0
		goto d
	case 9, 10, 11:
		goto q
	case 84:
		goto r
	}
e:
	C = 2
d:
	h = C
a:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if h != 2 {
		goto s
	}
	q = l + 12
t:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if aj != 0 {
		k = q
		g = aj
		goto m
	}
	r = q
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aK == 1 {
		goto u
	}
v:
	ar = 1
w:
	as = ar
x:
	m.G0 = j + 16
	m.StepsLeft = b
	return as
y:
	as = 0
	goto x
j:
	t = J
	L = K
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	m.StepsLeft = b - 1
	au = Fn3105(m, l0, j+12)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if n == u {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	v = n
B:
	N = v + 12
	O = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if O != 0 {
		t = N
		L = O
		goto z
	}
	P = N
	goto k
A:
	v = u
	goto B
f:
	r = ao + 12
	goto c
g:
	ak = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ak != 0 {
		goto C
	}
	an = E
D:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	r = aJ + 12
	goto c
l:
	e = w
	f = Q
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch aw - 1034 {
	case 0:
		goto F
	case 1:
		goto G
	case 2, 4:
		goto H
	default:
	case 8, 13:
		z = 0
		goto h
	case 9, 10, 11:
		goto I
	case 84:
		goto J
	}
i:
	z = 2
h:
	d = z
b:
	if d == 2 {
		goto K
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(x == 1123)&base.B2i32(d == 0)|base.B2i32(x == 1124)&base.B2i32(d == 1) != 0 {
		D = e
		E = A
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if Y == 0 {
		ao = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB - 1
	p = e
L:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z != 0 {
		e = p
		f = Z
		goto E
	}
	r = p
	goto c
M:
	m.StepsLeft = b - 1
	Fn10874(m, y, R)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	T = f
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if V == 1118 {
		T = U
		goto N
	}
	W = V - 1034
	if 13 < uint32(W) {
		goto i
	}
	X = 1
	if X<<(uint(W)%32)&12055 != 0 {
		z = X
		goto h
	}
	goto i
I:
	d = 1
	goto b
H:
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = base.B2i32(az == 536871024)
	goto b
G:
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(R) <= uint32(y) {
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	S = ax + y<<4
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	aT = *(*int64)(unsafe.Add(a, uint32(S)))
	d = ay & base.B2i32(aT == 0)
	goto b
F:
	G = *(*float64)(unsafe.Add(a, uint32(f)+16))
	if base.F64_eq(G, float64(0)) == 0 {
		d = base.F64_ne(G, G)
		goto b
	}
	d = 1
	goto b
K:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aA + 12
	goto L
O:
	m.StepsLeft = b - 1
	Fn10874(m, B, aa)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ac = g
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if ae == 1118 {
		ac = ad
		goto P
	}
	af = ae - 1034
	if 13 < uint32(af) {
		goto e
	}
	ag = 1
	if ag<<(uint(af)%32)&12055 != 0 {
		C = ag
		goto d
	}
	goto e
q:
	h = 1
	goto a
p:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = base.B2i32(aF == 536871024)
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(aa) <= uint32(B) {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = aD + B<<4
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	aU = *(*int64)(unsafe.Add(a, uint32(ab)))
	h = aE & base.B2i32(aU == 0)
	goto a
n:
	H = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_eq(H, float64(0)) == 0 {
		h = base.F64_ne(H, H)
		goto a
	}
	h = 1
	goto a
s:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if base.B2i32(2 <= uint32(ah-1044))&base.B2i32(ah != 1118) != 0 {
		D = k
		E = l
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ai == 0 {
		ao = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG - 1
	q = k
	goto t
C:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = aH - 1
	al = ak
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if am != 0 {
		F = F - 1
		al = am
		goto Q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	an = aI
	goto D
u:
	ap = 0
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	if i == ap {
		ar = ap
		goto w
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+2)))
	aq = aL&-2 | aN&1
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aq)
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	aQ = aP&2 | aq&253
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto v
}
func Fn3216(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, B, aj, C, j, k, D, l, E, F, ak, G, H, al, g int32
	var I, J, K, n, L, o, p, N, O, q, P, Q, R, r, S, s int32
	var t, u, am, T, U, d, an, V, c, ao, W, f, X, h, v, Y int32
	var Z, w, ap, aa, ab, ac, ad, x, i, y, aq, ae, af, ag, ah, ai int32
	var e int32
	z = 0
	A = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	j = 32 - C
	k = int32(1) << (uint(j) % 32)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D != 0 {
		goto c
	}
	l = z
d:
	if uint32(int32(uint32(l*3)>>2)) <= uint32(B+aj) {
		goto e
	}
	g = D
	I = C
	J = j
	K = k
f:
	n = int32(base.Ui32(int32(1598609732)) >> (uint(I) % 32))
	L = 2
	o = g + n<<(uint(L)%32)
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(p) < uint32(L) {
		goto g
	}
	O = -1
	q = 1
	P = n
	Q = o
	R = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R | r
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = (q + P) & int32(int64(O<<(uint(J)%32))^int64(O))
	t = S + s<<2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(r) < uint32(u) {
		q = q + r
		P = s
		Q = t
		R = u
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	T = t
	U = u
	d = S + int32(1)<<(uint(32-am)%32)<<2 + s*48
i:
	if U == 1 {
		goto j
	}
	V = 1598609732
k:
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 27
	*(*int32)(unsafe.Add(a, uint32(d))) = 25952900
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W
	if W == c {
		e = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	h = int32(base.Ui32(int32(1598609732)) >> (uint(X) % 32))
	v = *(*int32)(unsafe.Add(a, uint32(f+h<<2)))
	if v == 0 {
		e = c
		goto a
	}
	Y = 32 - X
	if f != 0 {
		goto l
	}
	Z = 0
m:
	w = f + Z<<2
	if v&-2 == 1598609732 {
		goto n
	}
o:
	aa = -1
	ab = int32(int64(aa<<(uint(Y)%32)) ^ int64(aa))
	ac = ab & (h + 1)
	ad = *(*int32)(unsafe.Add(a, uint32(f+ac<<2)))
	if ad == 0 {
		e = c
		goto a
	}
	x = 2
	i = ac
	y = ad
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y&-2 == 1598609732 {
		goto q
	}
r:
	ae = (x + i) & ab
	af = *(*int32)(unsafe.Add(a, uint32(f+ae<<2)))
	if af != 0 {
		x = x + 1
		i = ae
		y = af
		goto p
	}
	e = c
a:
	m.StepsLeft = b
	return e
c:
	l = k
	goto d
e:
	E = 2
	if uint32(B) < uint32(int32(uint32(l)>>(uint(E)%32))) {
		goto s
	}
	F = k
t:
	m.StepsLeft = b - 1
	ak = Fn3214(m, A, F)
	a = m.M
	b = m.StepsLeft
	if ak == 2 {
		e = z
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	H = 32 - G
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = al
	I = G
	J = H
	K = int32(1) << (uint(H) % 32)
	goto f
s:
	F = E << (uint(j) % 32)
	goto t
g:
	if g != 0 {
		goto u
	}
	N = 0
v:
	T = o
	U = p
	d = g + N<<2 + n*48
	goto i
u:
	N = K
	goto v
j:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an - 1
	V = 1598609733
	goto k
l:
	Z = int32(1) << (uint(Y) % 32)
	goto m
b:
	if 1 < uint32(ah) {
		goto w
	}
	ai = 0
x:
	e = ai
	goto a
n:
	ap = *(*int32)(unsafe.Add(a, uint32(w+h*48)))
	if ap == 25952900 {
		ag = h
		ah = v
		goto b
	}
	goto o
q:
	aq = *(*int32)(unsafe.Add(a, uint32(w+i*48)))
	if aq == 25952900 {
		ag = i
		ah = y
		goto b
	}
	goto r
w:
	ai = w + ag*48 + 8
	goto x
}
func Fn3252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, am, c, d, q, w, K, r, j, L, k, l, an, N, O, P int32
	var n, o, ao, Q, R, s, ap, S, T, x, aq, U, y, ar, e, V int32
	var as, t, p, z, W, A, B, X, C, f, g, at, Y, Z, aa, D int32
	var ab, E, h, i, au, ac, ad, ae, u, av, af, F, aw, ag, G, H int32
	var ah, ai, ax, aj, ak, ay, v, az int32
	var aA, aB, aC, aD, al, aE, aF, aG, aH, aI, aJ, aK, aL, I int64
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == am {
		goto i
	}
	S = J
j:
	T = 1
	x = S + T
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x
	if x == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	U = 20
	y = aq + x*U - U
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	al = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(y))) = al
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ar != 0 {
		aj = T
		goto d
	}
	e = l0 + 96
	V = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if V == as {
		goto k
	}
	af = V
l:
	F = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = F
	if F != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(e)))
		ag = 36
		G = aw + F*ag
		H = G - ag
		I = 0
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = I
		*(*int64)(unsafe.Add(a, uint32(H))) = I
		*(*int64)(unsafe.Add(a, uint32(G-8))) = I
		ah = 1
		*(*int32)(unsafe.Add(a, uint32(G-12))) = ah
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = 4294967296
		m.StepsLeft = b
		return ah
	}
c:
	ak = 0
	ay = m.G0
	v = ay - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	m.StepsLeft = b - 1
	az = Fn10873(m, 8584077, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = az
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return aj
e:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+73)) = uint8(ax)
	aj = 0
	goto d
i:
	c = l0 - -64
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == c+12 {
		r = 3
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 0 {
		r = 1
		goto f
	}
	if 53687091 < uint32(q) {
		goto m
	}
	w = 1
	K = q * 40
	r = q<<(uint(w)%32) | base.B2i32(19 < uint32(w<<(uint(0-base.I32_clz(K-w))%32)-K))
f:
	m.StepsLeft = b - 1
	j = Fn1061(m, r*20)
	a = m.M
	b = m.StepsLeft
	if c+12 == d {
		goto n
	}
	if j == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	s = 1
a:
	if s == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	S = ap
	goto j
m:
	s = 0
	goto a
n:
	if j == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L == 0 {
		goto g
	}
	k = j
	l = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = an
	aA = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aB
	N = 20
	O = l + N
	if uint32(O) < uint32(d+L*20) {
		k = k + N
		l = O
		goto s
	}
	goto g
r:
	s = 0
	goto a
o:
	s = 0
	goto a
p:
	n = d
	o = j
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ao
	aC = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aD
	Q = 20
	R = n + Q
	if uint32(R) < uint32(d+P*20) {
		n = R
		o = o + Q
		goto t
	}
	goto q
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ai == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai - 1
	goto e
k:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != 36 {
		goto v
	}
	aa = 0
	m.StepsLeft = b - 1
	D = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if D == aa {
		u = aa
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab != 0 {
		goto w
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	ae = D
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	u = 1
b:
	if u == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	af = av
	goto l
v:
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p == 0 {
		goto y
	}
	if 29826161 < uint32(p) {
		u = 0
		goto b
	}
	z = 1
	W = p * 72
	A = p
	B = p<<(uint(z)%32) | base.B2i32(35 < uint32(z<<(uint(0-base.I32_clz(W-z))%32)-W))
z:
	X = 0
	m.StepsLeft = b - 1
	C = Fn1061(m, B*36)
	a = m.M
	b = m.StepsLeft
	if C == X {
		u = X
		goto b
	}
	if A != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	ae = C
	goto x
y:
	A = 0
	B = 1
	goto z
A:
	f = C
	g = t
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = at
	aE = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aH
	Y = 36
	Z = g + Y
	if uint32(Z) < uint32(t+A*36) {
		f = f + Y
		g = Z
		goto C
	}
	goto B
w:
	E = 36
	h = D
	i = E
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = au
	aI = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = aL
	ac = 36
	ad = i + ac
	if uint32(ad) < uint32(ab*E+E) {
		h = h + ac
		i = ad
		goto D
	}
	goto h
	goto h
}
func Fn3304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, o, D, f, p, q, r, s, ar, E, F, G, H, I, t, J int32
	var u, as, c, K, L, at, au, av, aw, N, ax, ay, O, P, v, Q int32
	var R, S, T, w, U, V, W, j, X, az, aA, aB, Y, d, aC, Z int32
	var aD, aE, aF, aa, k, i, x, ab, aG, ac, ad, aH, aI, g, l, y int32
	var ae, af, aJ, z, aK, ag, aL, ah, aM, aN, h, n, A, ai, aj, aO int32
	var B, aP, ak, aQ, al, aR, am, an, aS, aT, ao, e, aU, aV, aW int32
	var ap, aq int64
	C = 0
	o = l1 & 255
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	D = l1 & 224
	if D == 192 {
		goto e
	}
	if o&240 == 224 {
		goto f
	}
	if o&248 != 240 {
		goto g
	}
	f = 3
	p = 65536
	q = 1
	r = 7
d:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+8))
	E = *(*int32)(unsafe.Add(a, uint32(s)+12))
	F = ar - E
	if uint32(f) <= uint32(F) {
		goto h
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E - t
	J = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>32))))))
	u = (F + t) & 255
	as = m.G0
	c = as - 32
	m.G0 = c
	if u == 2 {
		goto i
	}
	K = 8506024
j:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = K
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(L)
	at = 30768
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J&240)>>4))+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(L)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(aw)
	if f+t == 2 {
		goto k
	}
	N = 8452466
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 25
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 23
	m.StepsLeft = b - 1
	Fn3296(m, base.I32_wrap_i64(ap), u, 335, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
g:
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = *(*int32)(unsafe.Add(a, uint32(al)+12))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aR - am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>32))))))
	aS = 0
	aT = m.G0
	ao = 16
	e = aT - ao
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aS)
	aU = 30768
	*(*uint16)(unsafe.Add(a, uint32(e)+11)) = uint16(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(an&15)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an&240)>>4))+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 11
	m.StepsLeft = b - 1
	Fn3296(m, base.I32_wrap_i64(aq), am, 334, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b
	return
e:
	f = 1
	p = 128
	q = C
	r = 31
	goto d
f:
	f = 2
	p = 2048
	q = C
	r = 15
	goto d
b:
	if base.B2i32(k&32736 != 864)&base.B2i32(uint32(x) <= 1114111) == 0 {
		goto m
	}
	if uint32(i) < uint32(p) {
		goto n
	}
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(ak)
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(ak)
	m.StepsLeft = b
	return
o:
	aa = w << 6
	k = w
	i = aa | W&63
	x = aa
	goto b
c:
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = az - j
	aA = 0
	aB = m.G0
	Y = 16
	d = aB - Y
	m.G0 = d
	aC = *(*int32)(unsafe.Add(a, uint32(l5)+100))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aC+j-1))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aA)
	aD = 30768
	*(*uint16)(unsafe.Add(a, uint32(d)+11)) = uint16(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Z&15)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z)>>4))+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 11
	m.StepsLeft = b - 1
	Fn3296(m, l5, j, 336, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + Y
	goto a
p:
	O = r & o
	P = O << 6
	v = P | I&63
	if D == 192 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = R + 1
	S = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if -65 < S {
		j = 3
		goto c
	}
	T = v << 6
	w = T | S&63
	if q == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = V + 1
	W = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if W <= -65 {
		goto o
	}
	j = 4
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = H + 1
	I = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if I < -64 {
		goto p
	}
	j = 2
	goto c
i:
	K = 8449531
	goto j
k:
	N = 8637602
	goto l
q:
	k = O
	i = v
	x = P
	goto b
r:
	k = v
	i = w
	x = T
	goto b
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	aG = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = f + 1
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aG - ac
	if k&131040 == 864 {
		goto s
	}
	ad = 8561246
t:
	aH = 0
	aI = m.G0
	g = aI - 32
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(aH)
	l = i
	y = g + 29
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = 15
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l&af)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(y+ae))) = uint8(aJ)
	z = y - ae
	if uint32(af) < uint32(l) {
		l = int32(uint32(l) >> 4)
		y = z
		goto u
	}
	aK = 30768
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	m.StepsLeft = b - 1
	Fn3296(m, l6, ac, 337, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + 32
	goto a
s:
	ad = 8502864
	goto t
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = f + 1
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aL - ah
	aM = 0
	aN = m.G0
	h = aN - 32
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(h)+31)) = uint8(aM)
	n = i
	A = h + 29
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = 15
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n&aj)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(A+ai))) = uint8(aO)
	B = A - ai
	if uint32(aj) < uint32(n) {
		n = int32(uint32(n) >> 4)
		A = B
		goto v
	}
	aP = 30768
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8477703
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	m.StepsLeft = b - 1
	Fn3296(m, l7, ah, 337, h)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 32
	goto a
	goto a
}
func Fn3419(m *base.Module, l0 int32, l1 int32) int32 {
	var s uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aX, j, Z, t, u, v, aY, aZ, aa, a0, k, ab, ac, ad, w int32
	var ae, af, n, x, y, ag, a1, ah, ai, z, aj, ak, al, A, B, am int32
	var a2, C, an, ao, l, a3, a4, a5, d, D, o, ap, a6, aq, ar, p int32
	var a7, as, at, au, av, E, F, G, H, I, a8, J, q, a9, K, L int32
	var ba, aw, bb, ax, ay, az, N, aA, bc, aB, O, P, aC, bd, aD, aE int32
	var aF, aG, e, aH, aI, c, be, aJ, i, Q, aK, R, aL, S, aM, T int32
	var aN, U, aO, V, aP, W, aQ, aR, bf, f, g, h, r, bg, aS, aT int32
	var bh, bi, aU, bj, bk, aV, bl, bm, bn, bo, X, bp, bq, aW, br int32
	_, _, _ = a9, bp, br
	Y = 0
	aX = m.G0
	j = aX - 16
	m.G0 = j
	if l1 == Y {
		r = Y
		goto d
	}
	if l1&1048575 == 0 {
		goto h
	}
	aw = l1 & -1048576
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw|int32(uint32(l1)>>17)&4)+192))))
	if int32(uint32(bb)>>(uint(int32(uint32(l1)>>14))%32))&1 != 0 {
		goto i
	}
	e = aw + 84
	aH = int32(uint32(l1) >> 12)
	aI = aH & 255
	c = int32(uint32(aI) >> 5)
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+c<<2)))))
	aJ = be & (int32(-1) << (uint(aH) % 32))
	if aJ != 0 {
		goto j
	}
	i = 256
	Q = c + 1
	if Q == 8 {
		h = i
		goto a
	}
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+Q<<2)))))
	if aK != 0 {
		f = Q
		g = aK
		goto b
	}
	R = c + 2
	if R == 8 {
		h = i
		goto a
	}
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+R<<2)))))
	if aL != 0 {
		f = R
		g = aL
		goto b
	}
	S = c + 3
	if S == 8 {
		h = i
		goto a
	}
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+S<<2)))))
	if aM != 0 {
		f = S
		g = aM
		goto b
	}
	T = c + 4
	if T == 8 {
		h = i
		goto a
	}
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+T<<2)))))
	if aN != 0 {
		f = T
		g = aN
		goto b
	}
	U = c + 5
	if U == 8 {
		h = i
		goto a
	}
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+U<<2)))))
	if aO != 0 {
		f = U
		g = aO
		goto b
	}
	V = c + 6
	if V == 8 {
		h = i
		goto a
	}
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+V<<2)))))
	if aP != 0 {
		f = V
		g = aP
		goto b
	}
	W = c + 7
	if W == 8 {
		h = i
		goto a
	}
	aQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+W<<2)))))
	if aQ != 0 {
		f = W
		g = aQ
		goto b
	}
	if c == 0 {
		h = i
		goto a
	}
	aR = c | 8
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e+aR<<2)))))
	f = aR
	g = bf
b:
	h = base.I32_ctz(g) | f<<5
a:
	r = (h-aI)<<12 + 4096
d:
	m.G0 = j + 16
	m.StepsLeft = b
	return r
k:
	bg = m.G1
	aS = 40
	*(*int32)(unsafe.Add(a, uint32(bg+aS))) = L
	aT = 8530192
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh+aS)))
	m.StepsLeft = b - 1
	aU = Fn927(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, _consts[45]))
	if bj < 0 {
		goto l
	}
	m.StepsLeft = b - 1
	bk = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aV = bk
m:
	bl = *(*int32)(unsafe.Add(a, _consts[46]))
	bm = *(*int32)(unsafe.Add(a, _consts[47]))
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bn == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bo = Fn1018(m, aT)
	a = m.M
	b = m.StepsLeft
	X = 25925896
	m.StepsLeft = b - 1
	bp = Fn985(m, aT, bo, 1, X)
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
n:
	m.StepsLeft = b - 1
	bq = Fn1018(m, aU)
	a = m.M
	b = m.StepsLeft
	aW = 25925896
	m.StepsLeft = b - 1
	br = Fn985(m, aU, bq, 1, aW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[47])) = bm
	*(*int32)(unsafe.Add(a, _consts[46])) = bl
	if base.B2i32(aV == 0) == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(Z)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = t + 6328
	v = j + 8
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+48))))
	if aY != 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[50]))))
	ac = 32 - ab
	if k != 0 {
		goto s
	}
	ad = 0
t:
	w = k + ad<<2
	ae = -2
	af = l1 * -480352335
	if uint32(af) <= 1 {
		goto u
	}
	n = af & ae
v:
	x = int32(uint32(n) >> (uint(ab) % 32))
	y = w + x<<3
	ag = *(*int32)(unsafe.Add(a, uint32(k+x<<2)))
	if ag == 0 {
		l = y
		goto c
	}
	if n == ag&-2 {
		goto w
	}
x:
	ah = -1
	ai = int32(int64(ah<<(uint(ac)%32)) ^ int64(ah))
	z = ai & (x + 1)
	aj = w + z<<3
	ak = *(*int32)(unsafe.Add(a, uint32(k+z<<2)))
	if ak == 0 {
		l = aj
		goto c
	}
	al = z
	A = 2
	B = aj
	am = ak
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == am&-2 {
		goto z
	}
A:
	C = (al + A) & ai
	an = w + C<<3
	ao = *(*int32)(unsafe.Add(a, uint32(k+C<<2)))
	if ao != 0 {
		al = C
		A = A + 1
		B = an
		am = ao
		goto y
	}
	l = an
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if a5 != 0 {
		goto B
	}
C:
	ba = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	r = ba
	goto d
D:
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4+40))) = aa
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aZ != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	m.StepsLeft = b - 1
	aa = Fn1044(m, u)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto D
	}
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(a0)
	goto r
s:
	ad = int32(1) << (uint(ac) % 32)
	goto t
u:
	n = ae
	goto v
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a1 == l1 {
		l = y
		goto c
	}
	goto x
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a2 == l1 {
		l = B
		goto c
	}
	goto A
B:
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = o & 128
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = o & 15
	if aq == D {
		F = D
		G = D
		goto e
	}
	ar = m.G1
	p = ar + 52
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a7 != as&1073741823 {
		K = 63
		goto f
	}
	if o&3 != 1 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if at == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = at - 1
	L = 0
F:
	if L != 0 {
		goto k
	}
	goto C
f:
	L = K
	goto F
e:
	H = d + 4
G:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	a8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(H))), base.Ui32(I), base.Ui32(F)))
	if I != a8 {
		goto G
	}
	J = 0
	if base.B2i32(aq == J)|base.B2i32(ap == J) == J {
		goto H
	}
I:
	q = 0
	if base.B2i32(a6 == q)&base.B2i32(q <= I) != 0 {
		K = q
		goto f
	}
	a9 = base.AtomicNotify(m, H, int32(0), int32(1))
	K = q
	goto f
g:
	if ap != 0 {
		goto J
	}
K:
	au = as << 1 & (o << 29) >> 31 & 2147483647
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(av))) = E
	if E == ar+124 {
		F = au
		G = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(E-4))) = av
	F = au
	G = p
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = d + 16
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = 0
	goto I
i:
	ax = l1 & -16384
	ay = int32(uint32(l1) >> 4)
	az = ay & 1023
	N = int32(uint32(az) >> 5)
	aA = N << 2
	bc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax|aA)+256))))
	aB = bc & (int32(-1) << (uint(ay) % 32))
	if aB == 0 {
		goto L
	}
	aE = N
	aF = aB
M:
	aG = base.I32_ctz(aF) | aE<<5
N:
	r = (aG-az)<<4 + 16
	goto d
L:
	O = ax + aA + 260
	P = N
O:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 31 {
		aG = 1024
		goto N
	}
	aC = P + 1
	bd = 0
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	if aD == bd {
		O = O + 4
		P = aC
		goto O
	}
	aE = aC
	aF = aD
	goto M
j:
	f = c
	g = aJ
	goto b
l:
	aV = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn3424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f, x, y, z, o, A, B, Y, Z, g, C, D, d, E, p int32
	var F, aa, G, h, H, I, e, J, K, ab, L, N, i, O, ac, q int32
	var j, ad, P, c, Q, R, r, s, ae, S, T, t, U, V, W, af int32
	var X, u, v, ag, ah, k, ai, aj, l, ak, al, n, am int32
	w = l2 - 16
	f = int32(uint32(w) >> 12)
	if l3 == 0 {
		goto b
	}
	x = -4096
	y = w & x
	z = l1 + 4095
	o = z & x
	if uint32(y) <= uint32(o) {
		goto b
	}
	A = l0 + o
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[51]))
	Y = base.I32_rem_u_s(A, B)
	if Y != 0 {
		goto d
	}
	Z = base.I32_rem_u_s(y-o, B)
	if Z != 0 {
		goto e
	}
	g = int32(uint32(z) >> 12)
	if f == g {
		goto f
	}
	C = 256
	if uint32(g) <= uint32(C) {
		goto g
	}
	D = g
h:
	d = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(uint32(d) >> 5)
	if d == D {
		goto j
	}
	p = 1
	F = l0 + 160 + E<<2
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = int32(int64(aa) | int64(p<<(uint(d)%32)))
	G = d + p
	if f != G {
		d = G
		goto i
	}
	i = p
a:
	O = l2 - l1
	if uint32(O) <= 31 {
		goto k
	}
	q = l0 + l1
	j = q + O - 16
	ad = i & 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	P = q
	c = j
l:
	Q = 16
	R = c - P + Q
	if uint32(R) <= 1044479 {
		goto m
	}
	t = Q
n:
	U = l4 + t<<2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(V)+4))
	X = -2
	u = af & X
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v&X)+4)) = v&1 | c
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+68))
	*(*int32)(unsafe.Add(a, uint32(l4)+68)) = int32(int64(ag) | int64(int32(1)<<(uint(t)%32)))
	m.StepsLeft = b
	return
q:
	al = m.G0
	n = al - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	m.StepsLeft = b - 1
	am = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = am
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aj = m.G0
	l = aj - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	m.StepsLeft = b - 1
	ak = Fn10873(m, 8584077, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = ak
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ah = m.G0
	k = ah - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	m.StepsLeft = b - 1
	ai = Fn10873(m, 8584077, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = ai
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8593420
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = int32(uint32(l1) >> 12)
	if f == h {
		goto s
	}
	H = 256
	if uint32(h) <= uint32(H) {
		goto t
	}
	I = h
u:
	e = h
	J = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(uint32(e) >> 5)
	if e == I {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+160+K<<2)))
	L = int32(uint32(ab)>>(uint(e)%32)) | J
	N = e + 1
	if f != N {
		e = N
		J = L
		goto v
	}
	i = L
	goto a
f:
	i = 1
	goto a
g:
	D = C
	goto h
s:
	i = 0
	goto a
t:
	I = H
	goto u
k:
	ac = *(*int32)(unsafe.Add(a, 8))
	P = ac
	c = 0
	goto l
m:
	r = 26 - base.I32_clz(R|1)
	s = 16
	ae = base.B2i32(uint32(r) < uint32(s))
	if uint32(r) < uint32(s) {
		goto w
	}
	S = s
x:
	T = S + 1
	if ae == 0 {
		goto q
	}
	t = T
	goto n
w:
	S = r
	goto x
o:
	W = c | 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	goto p
}
func Fn3523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var av uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, K, L, q, ax, N, O, P, Q, ay, az, aA, R, S, aB, aC int32
	var g, T, r, aD, aE, aF, aG, s, aH, U, V, aI, W, X, Y, t int32
	var aJ, k, Z, aK, aL, aa, ab, u, c, d, aM, aN, aO, aP, ac, aQ int32
	var aR, e, h, l, aS, v, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var w, a3, i, a4, a5, x, n, ad, a6, ae, af, o, a7, ag, ah, ai int32
	var aj, y, z, A, B, C, a8, D, p, a9, E, F, ba, ak, al, bb int32
	var bc, am, bd, be, an, bf, bg, bh, bi, G, bj, bk, ao, bl, bm, ap int32
	var aq, bn, bo, ar, bp, bq, as, br, bs, bt, bu, H, bv, bw, at, bx int32
	var j int32
	var by, I, au, f, J int64
	_, _, _, _, _ = a9, bj, bl, bv, bx
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aw != 0 {
		j = 1
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	L = 2
	q = l2 & -1048576
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if ax != 0 {
		g = L
		goto d
	}
	N = int32(uint32(l2) >> 3)
	O = int32(1) << (uint(N) % 32)
	P = q - -64
	Q = P + int32(uint32(l2)>>6)&16380 - 256
	ay = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if O&ay != 0 {
		g = L
		goto d
	}
	az = 0
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q)))))
	if aA&O != 0 {
		g = az
		goto d
	}
	R = 1
	S = N&131071 + R
	aB = 0
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(S)>>3)&32764-256)))))
	g = base.B2i32(aC&(R<<(uint(S)%32)) != aB)
d:
	T = 0
	if uint32(K) <= uint32(g) {
		j = T
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD&-1048576)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if int32(1)<<(uint(aF)%32)&12 == 0 {
		goto j
	}
k:
	if K == 2 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if Y == 2 {
		goto m
	}
	j = base.B2i32(Y == 3)
c:
	m.StepsLeft = b
	return j
j:
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if int32(1)<<(uint(aG)%32)&12 == 0 {
		j = T
		goto c
	}
	goto k
l:
	s = 1
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	U = s << (uint(aH) % 32) & 12
	if g != s {
		goto n
	}
	if U != 0 {
		j = s
		goto c
	}
	V = 7
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2&-4096)+4)))
	W = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[19])))
	if uint32(V) <= uint32(W) {
		goto o
	}
	X = W
p:
	m.StepsLeft = b - 1
	Fn3524(m, l0, X|l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return base.B2i32(U != 0)
o:
	X = V
	goto p
m:
	t = 0
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	if l0 == t {
		goto q
	}
	Z = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if uint32(Z) < uint32((aK-3)&255) {
		u = Z
		c = t
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = aL + 5304
	m.StepsLeft = b - 1
	ab = Fn1044(m, aa)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		goto r
	}
	u = 0
	c = aa
g:
	by = int64(*(*uint32)(unsafe.Add(a, uint32(l1+36))))
	if by<<32 == -523986010112 {
		goto s
	}
t:
	if u == 0 {
		goto u
	}
v:
	m.G0 = k + 16
	m.StepsLeft = b
	return 0
w:
	bm = m.G1
	ap = 40
	*(*int32)(unsafe.Add(a, uint32(bm+ap))) = F
	aq = 8530192
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ap)))
	m.StepsLeft = b - 1
	ar = Fn927(m, bo)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, _consts[45]))
	if bp < 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bq = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	as = bq
y:
	br = *(*int32)(unsafe.Add(a, _consts[46]))
	bs = *(*int32)(unsafe.Add(a, _consts[47]))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bt == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bu = Fn1018(m, aq)
	a = m.M
	b = m.StepsLeft
	H = 25925896
	m.StepsLeft = b - 1
	bv = Fn985(m, aq, bu, 1, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, H)
	a = m.M
	b = m.StepsLeft
z:
	m.StepsLeft = b - 1
	bw = Fn1018(m, ar)
	a = m.M
	b = m.StepsLeft
	at = 25925896
	m.StepsLeft = b - 1
	bx = Fn985(m, ar, bw, 1, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[47])) = bs
	*(*int32)(unsafe.Add(a, _consts[46])) = br
	if base.B2i32(as == 0) == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ba = m.G1
	ak = 40
	*(*int32)(unsafe.Add(a, uint32(ba+ak))) = ab
	al = 8530256
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb+ak)))
	m.StepsLeft = b - 1
	am = Fn927(m, bc)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, _consts[45]))
	if bd < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	be = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	an = be
D:
	bf = *(*int32)(unsafe.Add(a, _consts[46]))
	bg = *(*int32)(unsafe.Add(a, _consts[47]))
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if bh == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	bi = Fn1018(m, al)
	a = m.M
	b = m.StepsLeft
	G = 25925896
	m.StepsLeft = b - 1
	bj = Fn985(m, al, bi, 1, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, G)
	a = m.M
	b = m.StepsLeft
E:
	m.StepsLeft = b - 1
	bk = Fn1018(m, am)
	a = m.M
	b = m.StepsLeft
	ao = 25925896
	m.StepsLeft = b - 1
	bl = Fn985(m, am, bk, 1, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[47])) = bg
	*(*int32)(unsafe.Add(a, _consts[46])) = bf
	if base.B2i32(an == 0) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
q:
	u = 1
	c = t
	goto g
s:
	d = l1 + 32
	aM = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aP)))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(ac)+76)))
	aQ = base.B2i32(I == 0)
	if I == 0 {
		goto H
	}
	au = I | -498216206336
I:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = au
	if aQ == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = -532575944704
K:
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = l1
	goto t
H:
	au = -532575944704
	goto I
J:
	aR = m.G0
	e = aR - 16
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(f) < 18446743571198377984 {
		goto b
	}
	h = base.I32_wrap_i64(f)
	l = h & -1048576
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aS != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aT == 0 {
		goto b
	}
	aU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(aU)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aV == 1 {
		goto L
	}
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, a0, h, a2)
	a = m.M
	b = m.StepsLeft
b:
	J = *(*int64)(unsafe.Add(a, uint32(k+8)))
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	if uint64(J) < 18446743571198377984 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(J)&-1048576)))
	if w == 0 {
		goto h
	}
	if 18446743571198377984 <= uint64(f) {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	m.StepsLeft = b - 1
	Fn1422(m, w, w, e+8, 19)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = e + 16
	goto K
L:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+172)))
	if aX != aZ {
		goto b
	}
	goto M
h:
	if uint64(f) < 18446743571198377984 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if a4 != 1 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if d == a5 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1413(m, i, e+12)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(f)&-1048576)))
	if a3 != 0 {
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto a
u:
	x = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = n & 128
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = n & 15
	if ae == x {
		z = x
		A = x
		goto e
	}
	af = m.G1
	o = af + 52
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7 != ag&1073741823 {
		E = 63
		goto f
	}
	if n&3 != 1 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ah == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah - 1
	F = 0
Q:
	if F != 0 {
		goto w
	}
	goto v
f:
	F = E
	goto Q
e:
	B = c + 4
R:
	av++
	if av&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	a8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(C), base.Ui32(z)))
	if C != a8 {
		goto R
	}
	D = 0
	if base.B2i32(ae == D)|base.B2i32(ad == D) == D {
		goto S
	}
T:
	p = 0
	if base.B2i32(a6 == p)&base.B2i32(p <= C) != 0 {
		E = p
		goto f
	}
	a9 = base.AtomicNotify(m, B, int32(0), int32(1))
	E = p
	goto f
i:
	if ad != 0 {
		goto U
	}
V:
	ai = ag << 1 & (n << 29) >> 31 & 2147483647
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aj))) = y
	if y == af+124 {
		z = ai
		A = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y-4))) = aj
	z = ai
	A = o
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = c + 16
	goto V
S:
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = 0
	goto T
C:
	an = 0
	goto D
F:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto G
x:
	as = 0
	goto y
A:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto B
}
func Fn3602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, R, l, n, S, T, U, o, V, f, d, p, q, r, s, t int32
	var u, W, X, v, w, x, Y, y, g, h, z, A, Z, aa, ab, B int32
	var ac, ad, C, ae, e, i, D, E, F, G, H, af, ag, I, ah, J int32
	var j, k, K, ai, L, N, O, P, Q, aj int32
	var ak, al, am, an int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if c == 1 {
		goto c
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(R)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l|n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	al = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ak
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	T = S ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(T)
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if uint32(U) < 5 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o != 0 {
		goto h
	}
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ab == 2 {
		goto j
	}
	B = 3544
k:
	m.StepsLeft = b - 1
	Fn3553(m, l0, aa+B+832)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ac != 0 {
		goto a
	}
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if 5 <= uint32(ad) {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C != 0 {
		goto m
	}
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ai == c {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(c)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if N|O != 0 {
		goto o
	}
	if c != 2 {
		goto b
	}
	P = 0
	if L&1 == P {
		goto b
	}
	Q = P
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = O
	am = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	an = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = an
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = am
	aj = Q & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aj)
b:
	m.StepsLeft = b
	return base.B2i32(A == 0)
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = o
	d = V
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = f << 2
	q = d + p
	r = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if r&7 != 0 {
		g = d
		h = -1
		goto d
	}
	s = q - 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t&3 != 1 {
		g = d
		h = -2
		goto d
	}
	u = int32(uint32(t) >> 2)
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W-16)))
	v = u - int32(uint32(X)>>21)
	if uint32(v) <= uint32(u) {
		goto r
	}
	w = 0
s:
	*(*int32)(unsafe.Add(a, uint32(s))) = w<<2 | 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x+p-4))))
	if Y&7 != 0 {
		goto t
	}
	y = -2
u:
	g = x
	h = y
d:
	z = h + f
	if z != 0 {
		f = z
		d = g
		goto q
	}
	goto a
r:
	w = v
	goto s
t:
	y = -1
	goto u
i:
	m.StepsLeft = b - 1
	Z = Fn3562(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto a
	}
	goto l
j:
	B = 3540
	goto k
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = ae
	i = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = i << 2
	E = e + D
	F = *(*int32)(unsafe.Add(a, uint32(E-4)))
	if F&7 != 0 {
		j = e
		k = -1
		goto e
	}
	G = E - 8
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H&3 != 1 {
		j = e
		k = -2
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af-16)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(uint32(ag)>>19)&8188 + H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I+D-4))))
	if ah&7 != 0 {
		goto w
	}
	J = -2
x:
	j = I
	k = J
e:
	K = k + i
	if K != 0 {
		e = j
		i = K
		goto v
	}
	goto n
w:
	J = -1
	goto x
o:
	Q = L ^ 1
	goto p
}
func Fn3603(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, R, l, n, S, T, U, o, V, f, d, p, q, r, s, t int32
	var u, W, X, v, w, x, Y, y, g, h, z, A, Z, aa, ab, B int32
	var ac, ad, C, ae, e, i, D, E, F, G, H, af, ag, I, ah, J int32
	var j, k, K, ai, L, N, O, P, Q, aj int32
	var ak, al, am, an int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if c == 1 {
		goto c
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(R)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l|n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	al = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ak
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	T = S ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(T)
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if uint32(U) < 5 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o != 0 {
		goto h
	}
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ab == 2 {
		goto j
	}
	B = 3544
k:
	m.StepsLeft = b - 1
	Fn3553(m, l0, aa+B+832)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ac != 0 {
		goto a
	}
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if 5 <= uint32(ad) {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C != 0 {
		goto m
	}
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ai == c {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(c)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if N|O != 0 {
		goto o
	}
	if c != 2 {
		goto b
	}
	P = 0
	if L&1 == P {
		goto b
	}
	Q = P
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = O
	am = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	an = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = an
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = am
	aj = Q & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aj)
b:
	m.StepsLeft = b
	return base.B2i32(A == 0)
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = o
	d = V
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = f << 2
	q = d + p
	r = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if r&7 != 0 {
		g = d
		h = -1
		goto d
	}
	s = q - 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t&3 != 1 {
		g = d
		h = -2
		goto d
	}
	u = int32(uint32(t) >> 2)
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W-16)))
	v = u - int32(uint32(X)>>21)
	if uint32(v) <= uint32(u) {
		goto r
	}
	w = 0
s:
	*(*int32)(unsafe.Add(a, uint32(s))) = w<<2 | 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x+p-4))))
	if Y&7 != 0 {
		goto t
	}
	y = -2
u:
	g = x
	h = y
d:
	z = h + f
	if z != 0 {
		f = z
		d = g
		goto q
	}
	goto a
r:
	w = v
	goto s
t:
	y = -1
	goto u
i:
	m.StepsLeft = b - 1
	Z = Fn3563(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto a
	}
	goto l
j:
	B = 3540
	goto k
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = ae
	i = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = i << 2
	E = e + D
	F = *(*int32)(unsafe.Add(a, uint32(E-4)))
	if F&7 != 0 {
		j = e
		k = -1
		goto e
	}
	G = E - 8
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H&3 != 1 {
		j = e
		k = -2
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af-16)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(uint32(ag)>>19)&8188 + H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I+D-4))))
	if ah&7 != 0 {
		goto w
	}
	J = -2
x:
	j = I
	k = J
e:
	K = k + i
	if K != 0 {
		e = j
		i = K
		goto v
	}
	goto n
w:
	J = -1
	goto x
o:
	Q = L ^ 1
	goto p
}
func Fn3605(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, R, l, n, S, T, U, o, V, f, d, p, q, r, s, t int32
	var u, W, X, v, w, x, Y, y, g, h, z, A, Z, aa, ab, B int32
	var ac, ad, C, ae, e, i, D, E, F, G, H, af, ag, I, ah, J int32
	var j, k, K, ai, L, N, O, P, Q, aj int32
	var ak, al, am, an int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if c == 1 {
		goto c
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(R)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l|n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	al = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = al
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ak
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	T = S ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(T)
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if uint32(U) < 5 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o != 0 {
		goto h
	}
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ab == 2 {
		goto j
	}
	B = 3544
k:
	m.StepsLeft = b - 1
	Fn3553(m, l0, aa+B+832)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ac != 0 {
		goto a
	}
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if 5 <= uint32(ad) {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C != 0 {
		goto m
	}
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ai == c {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(c)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if N|O != 0 {
		goto o
	}
	if c != 2 {
		goto b
	}
	P = 0
	if L&1 == P {
		goto b
	}
	Q = P
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = O
	am = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	an = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = an
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = am
	aj = Q & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(aj)
b:
	m.StepsLeft = b
	return base.B2i32(A == 0)
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = o
	d = V
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = f << 2
	q = d + p
	r = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if r&7 != 0 {
		g = d
		h = -1
		goto d
	}
	s = q - 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t&3 != 1 {
		g = d
		h = -2
		goto d
	}
	u = int32(uint32(t) >> 2)
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W-16)))
	v = u - int32(uint32(X)>>21)
	if uint32(v) <= uint32(u) {
		goto r
	}
	w = 0
s:
	*(*int32)(unsafe.Add(a, uint32(s))) = w<<2 | 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x+p-4))))
	if Y&7 != 0 {
		goto t
	}
	y = -2
u:
	g = x
	h = y
d:
	z = h + f
	if z != 0 {
		f = z
		d = g
		goto q
	}
	goto a
r:
	w = v
	goto s
t:
	y = -1
	goto u
i:
	m.StepsLeft = b - 1
	Z = Fn3554(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto a
	}
	goto l
j:
	B = 3540
	goto k
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = ae
	i = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = i << 2
	E = e + D
	F = *(*int32)(unsafe.Add(a, uint32(E-4)))
	if F&7 != 0 {
		j = e
		k = -1
		goto e
	}
	G = E - 8
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H&3 != 1 {
		j = e
		k = -2
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af-16)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(uint32(ag)>>19)&8188 + H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I+D-4))))
	if ah&7 != 0 {
		goto w
	}
	J = -2
x:
	j = I
	k = J
e:
	K = k + i
	if K != 0 {
		e = j
		i = K
		goto v
	}
	goto n
w:
	J = -1
	goto x
o:
	Q = L ^ 1
	goto p
}
func Fn3697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var h, K, j, o, k, u, v, p, w, l, n, g, i, L, N, x int32
	var O, q, y, P, r, z, A, Q, R, c, d, S, s, B, C, T int32
	var D, E, F, G, H, t, U, I, J, V, W int32
	var b, e float64
	h = 0
	K = m.G0
	j = K - 16
	m.G0 = j
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(o) <= uint32(l2) {
		c = h
		d = h
		e = float64(0)
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = k & 3
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = base.F64_div(base.F64_convert_i32_u(v&16777215), base.F64_convert_i32_u(o))
	if v&251658240 != 83886080 {
		goto e
	}
	n = k
f:
	g = 0
	if u != 0 {
		c = g
		d = h
		e = b
		goto a
	}
	i = 1
	if n&3 != i {
		goto g
	}
	if uint32(n) < 8 {
		c = g
		d = i
		e = b
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 536870911 < uint32(L) {
		c = g
		d = i
		e = b
		goto a
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(N)
	x = -4
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n & x
	m.StepsLeft = f - 1
	Fn6653(m, j+4)
	a = m.M
	f = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = O & x
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if y&3 != 0 {
		c = g
		d = i
		e = b
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if P == 0 {
		c = g
		d = i
		e = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r&251658240 == 83886080 {
		c = g
		d = i
		e = b
		goto a
	}
	z = (r + 16777216) & 251658240
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z | r&-251658241
	if z == 83886080 {
		goto h
	}
i:
	A = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+68))
	m.StepsLeft = f - 1
	Fn4916(m, R, q, 0, A)
	a = m.M
	f = m.StepsLeft
	c = A
	d = 2
	e = b
a:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+7)))
	if S != 1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if B != 0 {
		goto j
	}
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if int32(1)<<(uint(int32(uint32(s)>>29))%32)&F != 0 {
		goto l
	}
	G = F
m:
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+5)))
	t = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = base.B2i32(H != t) & base.B2i32(int32(1)<<(uint(int32(uint32(U)>>28))%32)&H == t)
	if I|base.B2i32(s&-536870912 != 1610612736)&base.B2i32(536870911 < uint32(s)) == t {
		goto n
	}
	if I != 0 {
		goto b
	}
d:
	m.StepsLeft = f - 1
	Fn3698(m, l0, base.B2i32(uint32(l2) < uint32(o)), e, c)
	a = m.M
	f = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W << 24
	m.G0 = j + 16
	m.StepsLeft = f
	return d
e:
	p = 0
	switch u - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		c = p
		d = h
		e = b
		goto a
	default:
	}
	w = k & -4
	if base.F64_ge(b, float64(0.9)) != 0 {
		l = w | 1
		goto c
	}
	l = w | 2
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	n = l
	goto f
o:
	if base.F64_ge(b, float64(0.9)) != 0 {
		c = p
		d = h
		e = b
		goto a
	}
	l = k & -4
	goto c
p:
	if base.F64_ge(b, float64(0.9)) == 0 {
		c = p
		d = h
		e = b
		goto a
	}
	l = k & -4
	goto c
g:
	c = g
	d = 0
	e = b
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto i
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = T & 16777215
	if uint32(D) < uint32(C) {
		goto q
	}
	E = D
r:
	if uint32(E) < uint32(B) {
		goto b
	}
	goto k
q:
	E = C
	goto r
l:
	G = 0
	goto m
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+6)))
	if J == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if int32(1)<<(uint(V&3)%32)&J != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, y, o, z, p, A, B, Z, C, D, d, g, h, i, q, E int32
	var b, e, aa, r, F, G, j, f, ab, H, ac, ad, ae, af, s, I int32
	var ag, J, ah, ai, t, aj, K, ak, al, am, an, u, L, ao, N, ap int32
	var aq, k, l, n, O, P, Q, R, ar, v, S, as, at, w, T, U int32
	var V, W, X int32
	var Y int64
	_, _, _, _ = ad, ae, al, am
	x = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[53]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[54]))))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == p&65535 {
		goto d
	}
	C = z
	D = p
e:
	d = l0
	g = C
	h = D
	i = 32
	q = x
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = g & 65535
	b = l0 + E
	e = b & -1048576
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e|int32(uint32(b)>>6)&16380-192)))))
	if int32(uint32(aa)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f&1024 != 0 {
		goto h
	}
	t = j << 1
	if t == 0 {
		u = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj != 0 {
		u = f
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ak == 5 {
		goto i
	}
j:
	am = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K)+48)), base.Ui32(t)))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	u = an
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u&64 != 0 {
		goto k
	}
	N = ao
l:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	m.StepsLeft = c - 1
	m.T0[aq].(func(*base.Module, int32, int32))(m, L, N)
	a = m.M
	c = m.StepsLeft
m:
	Y = 5425512962855750475
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	k = d
	l = i
	n = q
n:
	O = g + o
	P = 65535
	Q = O & P
	if base.B2i32(4095 < uint32(Q))|base.B2i32(Q != h&P) == 0 {
		goto o
	}
	v = O
	S = h
p:
	if v&65535 != 4096 {
		d = k
		g = v
		h = S
		i = l
		q = n
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as & -2
	if l&65535 != 4096 {
		w = k
		T = l
		U = n
		goto b
	}
	W = k
	X = n
q:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	m.StepsLeft = c
	return X
b:
	V = 4080
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(T)
	W = l0 | V
	X = U
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at & -2
	w = l0
	T = 32
	U = x
	goto b
d:
	A = int32(uint32(p) >> 16)
	B = o + A
	if B&65535 == 4096 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	C = B
	D = Z
	goto e
g:
	r = E & 4095
	if r != i&65535 {
		goto s
	}
	G = d
t:
	k = G
	l = r + 16
	n = q + 1
	goto n
s:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
	F = r - 16
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(F)
	G = F&65535 + l0
	goto t
h:
	if j == 0 {
		s = f
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab != 0 {
		s = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ac == 5 {
		goto u
	}
v:
	ae = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(H)+48)), base.Ui32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	s = af
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s&64 != 0 {
		goto w
	}
	J = ag
x:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = c - 1
	m.T0[ai].(func(*base.Module, int32, int32))(m, I, J)
	a = m.M
	c = m.StepsLeft
	goto m
u:
	ad = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(H)+56)), base.Ui32(j)))
	goto v
w:
	J = b + 8
	goto x
i:
	al = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K)+56)), base.Ui32(t)))
	goto j
k:
	N = b + 8
	goto l
o:
	R = int32(uint32(h) >> 16)
	ar = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	v = o + R
	S = ar
	goto p
}
func Fn3938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, a2, a3, c, o, A, a4, T, f, U, g, a5, B, p, C, q int32
	var k, V, W, X, Y, Z, r, aa, a6, D, ab, ac, ad, a7, a8, ae int32
	var af, ag, E, F, a9, ba, bb, bc, bd, G, H, be, bf, bg, h, bh int32
	var ah, bi, ai, bj, aj, bk, ak, al, bl, am, bm, an, bn, ao, bo, ap int32
	var bp, aq, bq, br, bs, ar, s, as, at, l, au, av, aw, ax, d, ay int32
	var az, aA, I, t, bt, u, bu, bv, v, J, K, L, bw, bx, N, i int32
	var by, bz, bA, aB, bB, aC, bC, bD, aD, aE, aF, aG, aH, aI, bE, bF int32
	var bG, aJ, w, aK, aL, n, aM, aN, aO, aP, e, aQ, aR, aS, O, x int32
	var bH, y, bI, bJ, z, P, Q, R, bK, bL, S, j, bM, bN, bO, aT int32
	var bP, aU, bQ, bR, aV, aW, aX, aY, aZ, a0, bS, bT, bU int32
	var bV int64
	a1 = l1
	a2 = l4
	a3 = m.G0
	c = a3 - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = o + 36
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(a4-T) < uint32(A) {
		goto i
	}
	ae = o
	af = T
j:
	ag = l0 + 72
	if l7 != 0 {
		goto k
	}
	E = ag
l:
	if l6 != 0 {
		goto m
	}
	F = ag
n:
	a9 = 54
	*(*uint8)(unsafe.Add(a, uint32(ae+af))) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(ba+bb+2))) = uint16(a1)
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(bc+bd+4))) = uint16(a2)
	G = 8
	H = -8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = bg + H
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h+13))))
	if bh != 0 {
		goto p
	}
	ah = 0
q:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	ai = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h+14))))
	if bj != 0 {
		goto r
	}
	aj = ai
s:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h+15))))
	if bk != 0 {
		goto t
	}
	ak = 0
u:
	al = 16
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h+al))))
	if bl != 0 {
		goto v
	}
	am = 0
w:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h+17))))
	if bm != 0 {
		goto x
	}
	an = 0
y:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(h+18))))
	if bn != 0 {
		goto z
	}
	ao = 0
A:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h+19))))
	if bo != 0 {
		goto B
	}
	ap = 0
C:
	bp = ah | base.B2i32(bi != ai) | aj | ak | am | an | ao | ap
	*(*uint8)(unsafe.Add(a, uint32(be+bf+G))) = uint8(bp)
	aq = H + 8
	if uint32(aq) < 120 {
		G = G + 1
		H = aq
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bq+br+24))) = l5
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ar = bs + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	if s&1 != 0 {
		goto D
	}
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ar << (uint(aG) % 32)
	if uint32(s) < 4294967294 {
		goto E
	}
	aH = 0
F:
	aI = aH
G:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bE+bF+28))) = aI
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aJ = bG + 32
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	w = *(*int32)(unsafe.Add(a, uint32(E)))
	if w&1 != 0 {
		goto H
	}
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ << (uint(aY) % 32)
	if uint32(w) < 4294967294 {
		goto I
	}
	aZ = 0
J:
	a0 = aZ
K:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bS+bT+32))) = a0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bU + 36
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	f = l0 + 32
	U = 1024
	if uint32(A) < uint32(U) {
		g = U
		goto b
	}
	if uint32(A) <= 1048576 {
		g = int32(1) << (uint(0-base.I32_clz(o+35)) % 32)
		goto b
	}
	g = (o + 1048611) & -1048576
b:
	a5 = m.G0
	B = a5 - 32
	m.G0 = B
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = p - C
	if uint32(q) < uint32(g) {
		goto L
	}
	if uint32(q) <= uint32(g) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g + C
a:
	m.G0 = B + 32
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = a8
	af = a7
	goto j
M:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	k = g - q
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(k) <= uint32(V-p) {
		goto N
	}
	if g < 0 {
		goto M
	}
	W = V - C
	X = W << 1
	if uint32(g) < uint32(X) {
		goto O
	}
	Y = g
P:
	if 1073741823 <= uint32(W) {
		goto Q
	}
	Z = Y
R:
	m.StepsLeft = b - 1
	r = Fn3894(m, B+12, Z, q, l0+48)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if k != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aa + k
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = a6 + (D - ab)
	ad = ab - D
	if ad != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ac
	bV = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bV
	goto a
N:
	if k != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p + k
	goto a
W:
	base.MemoryFill(m, p, int32(0), k)
	goto X
O:
	Y = X
	goto P
Q:
	Z = 2147483647
	goto R
S:
	base.MemoryFill(m, aa, int32(0), k)
	goto T
U:
	base.MemoryCopy(m, ac, D, ad)
	goto V
k:
	E = l7
	goto l
m:
	F = l6
	goto n
p:
	ah = 2
	goto q
r:
	aj = 4
	goto s
t:
	ak = 8
	goto u
v:
	am = al
	goto w
x:
	an = 32
	goto y
z:
	ao = 64
	goto A
B:
	ap = -128
	goto C
D:
	as = int32(uint32(s) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	at = c + 8
	l = l0 + 56
	au = c + 4
	av = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if av == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(au)))
	d = av
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ax < ay {
		goto Z
	}
	if ax <= ay {
		goto aa
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		d = aA
		goto c
	}
	I = d
	t = d + 4
d:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if uint32(bu) <= 23 {
		goto ab
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = (0-J)&7 + J
	L = K + 24
	bw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(bw) < uint32(L))|base.B2i32(uint32(L) < uint32(J)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = L
	if K != 0 {
		i = K
		goto ac
	}
e:
	m.StepsLeft = b - 1
	bx = Fn2611(m, u, 24)
	a = m.M
	b = m.StepsLeft
	N = bx
ad:
	if N == 0 {
		goto ae
	}
	i = N
ac:
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if aB != 0 {
		goto af
	}
	aC = i
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bC, aC)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bD + aD
	aE = i
	aF = aD
ah:
	*(*uint8)(unsafe.Add(a, uint32(at)+4)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(at))) = aE
	aI = as
	goto G
ae:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aw = l0 + 60
	I = aw
	t = aw
	goto d
Z:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az != 0 {
		d = az
		goto c
	}
	I = d
	t = d
	goto d
aa:
	aE = d
	aF = 0
	goto ah
ab:
	m.StepsLeft = b - 1
	bv = Fn2612(m, u, 24)
	a = m.M
	b = m.StepsLeft
	N = bv
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	aC = bB
	goto ag
E:
	aH = int32(uint32(s) >> (uint(aG) % 32))
	goto F
H:
	aK = int32(uint32(w) >> 1)
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	aL = c + 8
	n = l0 + 56
	aM = c + 4
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aN == 0 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aP < aQ {
		goto aj
	}
	if aP <= aQ {
		goto ak
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aS != 0 {
		e = aS
		goto f
	}
	O = e
	x = e + 4
g:
	bH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if uint32(bI) <= 23 {
		goto al
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Q = (0-P)&7 + P
	R = Q + 24
	bK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if base.B2i32(uint32(bK) < uint32(R))|base.B2i32(uint32(R) < uint32(P)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = R
	if Q != 0 {
		j = Q
		goto am
	}
h:
	m.StepsLeft = b - 1
	bL = Fn2611(m, y, 24)
	a = m.M
	b = m.StepsLeft
	S = bL
an:
	if S == 0 {
		goto ao
	}
	j = S
am:
	bM = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if aT != 0 {
		goto ap
	}
	aU = j
aq:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bQ, aU)
	a = m.M
	b = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bR + aV
	aW = j
	aX = aV
ar:
	*(*uint8)(unsafe.Add(a, uint32(aL)+4)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(aL))) = aW
	a0 = aK
	goto K
ao:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aO = l0 + 60
	O = aO
	x = aO
	goto g
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR != 0 {
		e = aR
		goto f
	}
	O = e
	x = e
	goto g
ak:
	aW = e
	aX = 0
	goto ar
al:
	m.StepsLeft = b - 1
	bJ = Fn2612(m, y, 24)
	a = m.M
	b = m.StepsLeft
	S = bJ
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = bP
	goto aq
I:
	aZ = int32(uint32(w) >> (uint(aY) % 32))
	goto J
}
func Fn4023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bD, g, bE, al, am, an, F, bF, bG, ao, h, bH, G, ap, aq int32
	var H, bI, ar, as, I, J, bJ, bK, bL, at, au, av, u, bM, bN, v int32
	var K, L, N, bO, bP, O, j, bQ, P, Q, bR, aw, bS, bT, bU, bV int32
	var c, w, ax, bW, ay, R, o, az, e, S, p, q, r, d, s, i int32
	var T, aA, aB, aC, k, U, V, aD, W, bX, aE, aF, aG, X, aH, aI int32
	var l, bY, aJ, aK, aL, bZ, aM, aN, b0, aO, aP, b1, aQ, aR, aS, b2 int32
	var aT, aU, Y, Z, aV, aW, aX, aY, aZ, a0, a1, a2, t, a3, a4, a5 int32
	var a6, aa, a7, a8, a9, x, y, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, z, A, bl, bm, bn, bo, ab, bp, ac, bq, br, b3, B, bs int32
	var n, b4, ad, b5, b6, ae, af, bt, ag, bu, C, bv, b7, ah, bw, ai int32
	var bx, by, bz, f int32
	var bA, aj, bB, b8, b9, ca, cb, cc, bC, cd, ce, cf, cg, ch, ci, D int64
	var E int64
	ak = 0
	bD = m.G0
	g = bD - 32
	m.G0 = g
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	al = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if al <= ak {
		f = 1
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	an = am & 145
	F = ak
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ao = bG + F*12
	h = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bH == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if av == 0 {
		goto i
	}
	c = av
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w < 2 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ay = bW
	R = ax + 8
	o = 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int64)(unsafe.Add(a, uint32(R)))
	if uint32(ay+1) < uint32(base.I32_wrap_i64(bA)) {
		goto l
	}
	if o == w {
		goto d
	}
	e = o
	S = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int64)(unsafe.Add(a, uint32(p+S<<3)))
	q = base.I32_wrap_i64(int64(uint64(aj) >> 32))
	r = base.I32_wrap_i64(aj)
	d = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = d << 3
	i = d
	T = p - 8 + s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 0
	if i <= aA {
		k = aA
		goto p
	}
	bB = *(*int64)(unsafe.Add(a, uint32(T)))
	if uint32(q+1) < uint32(base.I32_wrap_i64(bB)) {
		goto q
	}
	aB = 1
	aC = i - aB
	if uint32(r) <= uint32(base.I32_wrap_i64(int64(uint64(bB)>>32))+aB) {
		i = aC
		T = T - 8
		goto o
	}
	k = aC + 1
p:
	if d == k {
		goto r
	}
	aU = k << 3
	Y = p + aU
	Z = k + 1
	if d == Z {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s+p-4)))
	if uint32(q) < uint32(aZ) {
		goto t
	}
	a0 = q
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(r) < uint32(a1) {
		goto v
	}
	a2 = a1
w:
	if e <= d {
		goto c
	}
	t = e - d
	if d <= k {
		goto x
	}
	bh = 0
	if d+1 != e {
		goto y
	}
	bp = bh
z:
	ac = 3
	bq = bp << (uint(ac) % 32)
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = *(*int64)(unsafe.Add(a, uint32(br+d<<(uint(ac)%32)+bq)))
	*(*int64)(unsafe.Add(a, uint32(bq+(br+Z<<(uint(ac)%32))))) = ci
c:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b3+aU))) = base.I64_extend_i32_u(a2) | base.I64_extend_i32_u(a0)<<32
	B = e - d + k + 1
e:
	bs = S + 1
	if bs < w {
		e = B
		S = bs
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if b4&1 != 0 {
		goto A
	}
	C = 0
	if n == C {
		f = C
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(b7) < 256 {
		goto b
	}
	if base.B2i32(an != 1)|base.B2i32(n <= 0) != 0 {
		f = C
		goto a
	}
	ah = bv
	bw = n
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int64)(unsafe.Add(a, uint32(ah)))
	ai = base.I32_wrap_i64(E)
	if base.B2i32(uint32(ai) <= 376)&base.B2i32(1614907703296 <= uint64(E))|(base.B2i32(uint32(ai) < 925)&base.B2i32(3968549781504 <= uint64(E))|base.B2i32(uint32(ai) < 957)&base.B2i32(4105988734976 <= uint64(E))) != 0 {
		goto b
	}
	bx = bw - 1
	if bx != 0 {
		ah = ah + 8
		bw = bx
		goto B
	}
	f = C
a:
	m.G0 = g + 32
	m.StepsLeft = b
	return f
C:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	f = by
	goto a
b:
	by = 1
	bz = F + by
	if bz != al {
		F = bz
		goto g
	}
	goto D
h:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if G <= 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if am&1 == 0 {
		goto E
	}
	as = G
	I = ap
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 0
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	m.StepsLeft = b - 1
	bK = Fn4015(m, l0, l1, bJ, g)
	a = m.M
	b = m.StepsLeft
	if bK == J {
		f = J
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 255 < uint32(bL) {
		f = J
		goto a
	}
	at = as - 1
	if at != 0 {
		as = at
		I = I + 2
		goto F
	}
	goto b
E:
	aq = G
	H = ap
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if 255 < uint32(bI) {
		goto H
	}
	ar = aq - 1
	if ar != 0 {
		aq = ar
		H = H + 2
		goto G
	}
	goto b
H:
	f = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 2
	u = *(*int32)(unsafe.Add(a, uint32(au)))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if uint32(bM) <= 11 {
		goto I
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)+4))
	L = (0-K)&7 + K
	N = L + 12
	bO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(bO) < uint32(N))|base.B2i32(uint32(N) < uint32(K)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = N
	if L != 0 {
		j = L
		goto J
	}
f:
	m.StepsLeft = b - 1
	bP = Fn2611(m, u, 12)
	a = m.M
	b = m.StepsLeft
	O = bP
K:
	if O == 0 {
		goto L
	}
	j = O
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(g+28)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q < P {
		goto M
	}
	aw = 0
N:
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bS == 0 {
		goto C
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4079(m, bT, j, 0, bU)
	a = m.M
	b = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bV
	goto j
L:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	bN = Fn2612(m, u, 12)
	a = m.M
	b = m.StepsLeft
	O = bN
	goto K
M:
	m.StepsLeft = b - 1
	bR = Fn4037(m, bQ, P)
	a = m.M
	b = m.StepsLeft
	aw = bR
	goto N
l:
	az = o + 1
	if w != az {
		ay = base.I32_wrap_i64(int64(uint64(bA) >> 32))
		R = R + 8
		o = az
		goto k
	}
	goto d
q:
	d = i - 1
	goto n
r:
	if d < e {
		goto O
	}
	aT = p
P:
	*(*int64)(unsafe.Add(a, uint32(aT+d<<3))) = aj
	B = e + 1
	goto e
O:
	U = e - d
	V = U & 3
	if V != 0 {
		goto Q
	}
	X = U
R:
	if uint32(d-e) <= 4294967292 {
		goto S
	}
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = b2
	goto P
Q:
	aD = V
	W = e << 3
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = bX + W
	aF = 8
	b8 = *(*int64)(unsafe.Add(a, uint32(aE-aF)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = b8
	aG = aD - 1
	if aG != 0 {
		aD = aG
		W = W - aF
		goto U
	}
	X = U - V
	goto R
S:
	aH = 3
	aI = X + 4
	l = X<<(uint(aH)%32) + d<<(uint(aH)%32) - 32
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = bY + l
	aK = 32
	aL = 24
	b9 = *(*int64)(unsafe.Add(a, uint32(aJ+aL)))
	*(*int64)(unsafe.Add(a, uint32(aJ+aK))) = b9
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = bZ + l
	aN = 16
	ca = *(*int64)(unsafe.Add(a, uint32(aM+aN)))
	*(*int64)(unsafe.Add(a, uint32(aM+aL))) = ca
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = b0 + l
	aP = 8
	cb = *(*int64)(unsafe.Add(a, uint32(aO+aP)))
	*(*int64)(unsafe.Add(a, uint32(aO+aN))) = cb
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = b1 + l
	cc = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aQ+aP))) = cc
	aR = 4
	aS = aI - aR
	if aR < aS {
		aI = aS
		l = l - aK
		goto V
	}
	goto T
s:
	bC = *(*int64)(unsafe.Add(a, uint32(Y)))
	aV = base.I32_wrap_i64(int64(uint64(bC) >> 32))
	if uint32(aV) < uint32(q) {
		goto W
	}
	aW = aV
X:
	aX = base.I32_wrap_i64(bC)
	if uint32(r) < uint32(aX) {
		goto Y
	}
	aY = aX
Z:
	*(*int64)(unsafe.Add(a, uint32(Y))) = base.I64_extend_i32_u(aW)<<32 | base.I64_extend_i32_u(aY)
	B = e
	goto e
W:
	aW = q
	goto X
Y:
	aY = r
	goto Z
t:
	a0 = aZ
	goto u
v:
	a2 = r
	goto w
x:
	if t&1 != 0 {
		goto aa
	}
	aa = t
ab:
	if e == d+1 {
		goto c
	}
	a7 = aa << 3
	a8 = 0
	if a8 < i {
		goto ac
	}
	a9 = a8
ad:
	x = a7 + a9<<3
	y = a7 + s - 8
	ba = aa + 2
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int64)(unsafe.Add(a, uint32(y+bb)))
	*(*int64)(unsafe.Add(a, uint32(bb+x))) = ce
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = 8
	cf = *(*int64)(unsafe.Add(a, uint32(y+bc-bd)))
	*(*int64)(unsafe.Add(a, uint32(bc+x-bd))) = cf
	be = 16
	bf = 2
	bg = ba - bf
	if bf < bg {
		x = x - be
		y = y - be
		ba = bg
		goto ae
	}
	goto c
aa:
	a3 = t - 1
	a4 = 3
	a5 = a3 << (uint(a4) % 32)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = *(*int64)(unsafe.Add(a, uint32(a6+s+a5)))
	*(*int64)(unsafe.Add(a, uint32(a5+(a6+Z<<(uint(a4)%32))))) = cd
	aa = a3
	goto ab
ac:
	a9 = i
	goto ad
y:
	bi = 0
	if bi < i {
		goto af
	}
	bj = bi
ag:
	bk = bh
	z = bj<<3 + 16
	A = s
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = 8
	cg = *(*int64)(unsafe.Add(a, uint32(bl+A)))
	*(*int64)(unsafe.Add(a, uint32(bl+z-bm))) = cg
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	ch = *(*int64)(unsafe.Add(a, uint32(bn+A+bm)))
	*(*int64)(unsafe.Add(a, uint32(bn+z))) = ch
	bo = 16
	ab = bk + 2
	if t&-2 != ab {
		bk = ab
		z = z + bo
		A = A + bo
		goto ah
	}
	if t&1 == 0 {
		goto c
	}
	bp = ab
	goto z
af:
	bj = i
	goto ag
A:
	if n == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b5 != 0 {
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if uint32(b6) < 255 {
		goto b
	}
	ae = 0
	if base.B2i32(an != 1)|base.B2i32(n <= ae) != 0 {
		f = ae
		goto a
	}
	af = ad
	bt = n
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int64)(unsafe.Add(a, uint32(af)))
	ag = base.I32_wrap_i64(D)
	if base.B2i32(uint32(ag) < 377)&base.B2i32(1614907703296 <= uint64(D))|(base.B2i32(uint32(ag) < 925)&base.B2i32(3968549781504 <= uint64(D))|base.B2i32(uint32(ag) < 957)&base.B2i32(4105988734976 <= uint64(D))) != 0 {
		goto b
	}
	bu = bt - 1
	if bu != 0 {
		af = af + 8
		bt = bu
		goto ai
	}
	f = ae
	goto a
}
func Fn4213(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, t, u, v, w, x, d, y, k, z, A, B, C, e, D int32
	var l, E, F, f, G, n, H, I, g, J, o, h, K, i, L, N int32
	var O, p, P, q, j, Q, r, R, S int32
	var T int64
	_, _ = L, Q
	s = m.G0
	b = s - 128
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint16)(unsafe.Add(a, uint32(b)+122)) = uint16(d)
	if uint32((d-32)&65535) <= 94 {
		y = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+126)) = uint16(y)
		*(*uint8)(unsafe.Add(a, uint32(b)+125)) = uint8(d)
		k = 40
	} else {
		k = 0
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(k)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(e)
	if uint32((e-32)&65535) <= 94 {
		D = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(D)
		*(*uint8)(unsafe.Add(a, uint32(b)+119)) = uint8(e)
		l = 40
	} else {
		l = 0
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+118)) = uint8(l)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*uint16)(unsafe.Add(a, uint32(b)+110)) = uint16(f)
	if uint32((f-32)&65535) <= 94 {
		G = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+114)) = uint16(G)
		*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(f)
		n = 40
	} else {
		n = 0
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(n)
	H = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(g)
	if uint32((g-32)&65535) <= 94 {
		J = 41
		*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(J)
		*(*uint8)(unsafe.Add(a, uint32(b)+107)) = uint8(g)
		o = 40
	} else {
		o = 0
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+76))
	h = 16
	*(*int32)(unsafe.Add(a, uint32(b+h))) = t
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b+28))) = z
	*(*int32)(unsafe.Add(a, uint32(b+32))) = A
	*(*int32)(unsafe.Add(a, uint32(b+36))) = B
	*(*int32)(unsafe.Add(a, uint32(b+40))) = C
	*(*int32)(unsafe.Add(a, uint32(b+44))) = e
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 118
	*(*int32)(unsafe.Add(a, uint32(b+52))) = E
	*(*int32)(unsafe.Add(a, uint32(b+56))) = F
	*(*int32)(unsafe.Add(a, uint32(b+60))) = f
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b+68))) = H
	*(*int32)(unsafe.Add(a, uint32(b+72))) = I
	*(*int32)(unsafe.Add(a, uint32(b+76))) = g
	*(*int32)(unsafe.Add(a, uint32(b+80))) = b + 106
	*(*int64)(unsafe.Add(a, uint32(b+84))) = T
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	K = m.G0
	i = K - h
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	m.StepsLeft = c - 1
	L = Fn1052(m, 25926168, 8629195, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = i + h
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = c - 1
	Fn4207(m, N, O)
	a = m.M
	c = m.StepsLeft
	p = 0
	P = m.G0
	q = 16
	j = P - q
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	m.StepsLeft = c - 1
	Q = Fn1052(m, 25926168, 8634364, p)
	a = m.M
	c = m.StepsLeft
	m.G0 = j + q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+156))
	m.StepsLeft = c - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, r, l1)
	a = m.M
	c = m.StepsLeft
	m.G0 = b + 128
	m.StepsLeft = c
	return
}
func Fn4274(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, a3, a4, a5, t, a6, a7, u, R, S, T, a8, a9, U, j, aC int32
	var ba, bb, bc, aD, V, aE, bd, aF, be, c, bf, aG, aH, v, w, bg int32
	var bh, x, W, X, Y, bi, bj, k, bk, aI, bl, Z, aJ, aK, l, aa int32
	var y, z, bm, bn, A, ab, ac, ad, bo, bp, n, aL, aM, o, bq, aN int32
	var ae, aO, br, B, bs, bt, e, af, bu, aP, C, bv, bw, D, ag, ah int32
	var ai, bx, by, aj, f, E, bz, bA, F, ak, al, am, bB, bC, an, aQ int32
	var ao, ap, G, aR, bD, aS, bE, bF, bG, aT, d, bH, aU, aV, H, I int32
	var bI, bJ, J, aq, ar, as, bK, bL, p, bM, aW, bN, at, aX, aY, q int32
	var au, K, L, bO, bP, N, av, aw, ax, bQ, bR, r, aZ, a0, s, bS int32
	var a1, ay, a2, bT, O, bU, bV, g, az, bW, bX, bY, bZ, b0, h, aA int32
	var b1, b2, i, aB, b3, b4, P, b5 int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q != 0 {
		goto t
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch aF {
	case 0:
		goto c
	case 1:
		goto v
	default:
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(aP)))
	bv = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if uint32(bv) <= 19 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = (0-ag)&7 + ag
	ai = ah + 20
	bx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if base.B2i32(uint32(bx) < uint32(ai))|base.B2i32(uint32(ai) < uint32(ag)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ai
	if ah != 0 {
		f = ah
		goto x
	}
d:
	m.StepsLeft = b - 1
	by = Fn2611(m, C, 20)
	a = m.M
	b = m.StepsLeft
	aj = by
y:
	if aj == 0 {
		goto z
	}
	f = aj
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(f))) = 25409512
	E = *(*int32)(unsafe.Add(a, uint32(aP)))
	bz = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if uint32(bz) <= 23 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(F)+4))
	al = (0-ak)&7 + ak
	am = al + 24
	bB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if base.B2i32(uint32(bB) < uint32(am))|base.B2i32(uint32(am) < uint32(ak)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = am
	if al != 0 {
		aQ = al
		goto B
	}
e:
	m.StepsLeft = b - 1
	bC = Fn2611(m, E, 24)
	a = m.M
	b = m.StepsLeft
	an = bC
C:
	if an == 0 {
		goto D
	}
	aQ = an
B:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aQ
	ap = ao
	G = ao
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(aR) <= uint32(G) {
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(bD+ap)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(aS)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+40))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32, int32, int32))(m, aS, f, bE)
	a = m.M
	b = m.StepsLeft
	aT = G + 1
	if aF != aT {
		ap = ap + 4
		G = aT
		goto E
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bH == aU {
		goto G
	}
	a1 = aU
H:
	ay = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	if ay != 0 {
		goto I
	}
	a2 = 0
	bT = m.G0
	O = bT - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(O))) = a2
	m.StepsLeft = b - 1
	bU = Fn10873(m, 8584077, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bU
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if uint32(a6) <= 11 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+4))
	S = (0-R)&7 + R
	T = S + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if base.B2i32(uint32(a8) < uint32(T))|base.B2i32(uint32(T) < uint32(R)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = T
	if S != 0 {
		j = S
		goto L
	}
f:
	m.StepsLeft = b - 1
	a9 = Fn2611(m, t, 12)
	a = m.M
	b = m.StepsLeft
	U = a9
M:
	if U == 0 {
		goto J
	}
	j = U
L:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(j))) = 25409348
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aC == ba {
		goto N
	}
	aD = aC
O:
	V = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V
	if V != 0 {
		goto P
	}
	aE = 0
	m.StepsLeft = b - 1
	Fn10874(m, aE, aE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	a7 = Fn2612(m, t, 12)
	a = m.M
	b = m.StepsLeft
	U = a7
	goto M
P:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(bd+V<<2-4))) = j
	goto u
Q:
	m.StepsLeft = b - 1
	Fn6691(m, 8487058)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	bb = Fn4275(m, l0+16)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		goto Q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aD = bc
	goto O
F:
	b4 = m.G0
	P = b4 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(P))) = G
	m.StepsLeft = b - 1
	b5 = Fn10873(m, 8584077, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = b5
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b2 = m.G0
	i = b2 - 1056
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8398187
	aB = i + 32
	m.StepsLeft = b - 1
	Fn3720(m, aB, 8452071, i+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	b3 = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn973(m, b3, 8631474, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = aB
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b0 = m.G0
	h = b0 - 1056
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 8402548
	aA = h + 32
	m.StepsLeft = b - 1
	Fn3720(m, aA, 8452071, h+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	b1 = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn973(m, b1, 8631474, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = aA
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto c
R:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bY+ae<<2-4))) = bZ
	goto g
v:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bf == aG {
		goto S
	}
	aN = aG
T:
	ae = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	if ae != 0 {
		goto R
	}
	aO = 0
	br = m.G0
	B = br - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	m.StepsLeft = b - 1
	bs = Fn10873(m, 8584077, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bs
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bt = m.G0
	e = bt - 1056
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8487058
	af = e + 32
	m.StepsLeft = b - 1
	Fn3720(m, af, 8452071, e+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	bu = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn973(m, bu, 8631474, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = af
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH != c+16 {
		goto V
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if uint32(bg) <= 63 {
		goto W
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+4))
	X = (0-W)&7 + W
	Y = X - -64
	bi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if base.B2i32(uint32(bi) < uint32(Y))|base.B2i32(uint32(Y) < uint32(W)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	if X != 0 {
		k = X
		goto i
	}
h:
	m.StepsLeft = b - 1
	bj = Fn2611(m, w, 64)
	a = m.M
	b = m.StepsLeft
	k = bj
i:
	if k == 0 {
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = bk << 2
	if aI != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	o = 1
a:
	if o == 0 {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = bq
	goto T
j:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = l << 2
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if uint32(bm) < uint32(y) {
		goto aa
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ac = (0-ab)&7 + ab
	ad = ac + y
	bo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if base.B2i32(uint32(bo) < uint32(ad))|base.B2i32(uint32(ad) < uint32(ab)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ad
	if ac != 0 {
		n = ac
		goto l
	}
k:
	m.StepsLeft = b - 1
	bp = Fn2611(m, z, y)
	a = m.M
	b = m.StepsLeft
	n = bp
l:
	if n == 0 {
		goto ab
	}
	if aa == 0 {
		goto m
	}
	if uint32(l) < uint32(aa) {
		goto ac
	}
	aL = aa
ad:
	aM = aL << 2
	if aM == 0 {
		goto m
	}
	base.MemoryCopy(m, n, aH, aM)
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	o = 1
	goto a
ae:
	Z = 1
	aJ = 3
	aK = v << (uint(aJ) % 32)
	l = v<<(uint(Z)%32) | base.B2i32(uint32(aJ) < uint32(Z<<(uint(0-base.I32_clz(aK-Z))%32)-aK))
	goto j
V:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		l = 1
		goto j
	}
	if uint32(v) <= 268435455 {
		goto ae
	}
	o = 0
	goto a
W:
	m.StepsLeft = b - 1
	bh = Fn2612(m, w, 64)
	a = m.M
	b = m.StepsLeft
	k = bh
	goto i
X:
	o = 0
	goto a
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	base.MemoryCopy(m, k, bl, aI)
	goto Z
aa:
	m.StepsLeft = b - 1
	bn = Fn2612(m, z, y)
	a = m.M
	b = m.StepsLeft
	n = bn
	goto l
ab:
	o = 0
	goto a
ac:
	aL = l
	goto ad
w:
	m.StepsLeft = b - 1
	bw = Fn2612(m, C, 20)
	a = m.M
	b = m.StepsLeft
	aj = bw
	goto y
A:
	m.StepsLeft = b - 1
	bA = Fn2612(m, E, 24)
	a = m.M
	b = m.StepsLeft
	an = bA
	goto C
I:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bX+ay<<2-4))) = f
	goto g
af:
	bV = m.G0
	g = bV - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8487058
	az = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, az, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	bW = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	Fn973(m, bW, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = az
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV != d+16 {
		goto ag
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(bI) <= 63 {
		goto ah
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ar = (0-aq)&7 + aq
	as = ar - -64
	bK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if base.B2i32(uint32(bK) < uint32(as))|base.B2i32(uint32(as) < uint32(aq)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = as
	if ar != 0 {
		p = ar
		goto o
	}
n:
	m.StepsLeft = b - 1
	bL = Fn2611(m, I, 64)
	a = m.M
	b = m.StepsLeft
	p = bL
o:
	if p == 0 {
		goto ai
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = bM << 2
	if aW != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	s = 1
b:
	if s == 0 {
		goto af
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = bS
	goto H
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = q << 2
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if uint32(bO) < uint32(K) {
		goto al
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aw = (0-av)&7 + av
	ax = aw + K
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if base.B2i32(uint32(bQ) < uint32(ax))|base.B2i32(uint32(ax) < uint32(av)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ax
	if aw != 0 {
		r = aw
		goto r
	}
q:
	m.StepsLeft = b - 1
	bR = Fn2611(m, L, K)
	a = m.M
	b = m.StepsLeft
	r = bR
r:
	if r == 0 {
		goto am
	}
	if au == 0 {
		goto s
	}
	if uint32(q) < uint32(au) {
		goto an
	}
	aZ = au
ao:
	a0 = aZ << 2
	if a0 == 0 {
		goto s
	}
	base.MemoryCopy(m, r, aV, a0)
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	s = 1
	goto b
ap:
	at = 1
	aX = 3
	aY = H << (uint(aX) % 32)
	q = H<<(uint(at)%32) | base.B2i32(uint32(aX) < uint32(at<<(uint(0-base.I32_clz(aY-at))%32)-aY))
	goto p
ag:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		q = 1
		goto p
	}
	if uint32(H) <= 268435455 {
		goto ap
	}
	s = 0
	goto b
ah:
	m.StepsLeft = b - 1
	bJ = Fn2612(m, I, 64)
	a = m.M
	b = m.StepsLeft
	p = bJ
	goto o
ai:
	s = 0
	goto b
aj:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, p, bN, aW)
	goto ak
al:
	m.StepsLeft = b - 1
	bP = Fn2612(m, L, K)
	a = m.M
	b = m.StepsLeft
	r = bP
	goto r
am:
	s = 0
	goto b
an:
	aZ = q
	goto ao
}
func Fn4318(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, n, o, p, l, j, y, c, g, z, A, q, B, C, D int32
	var r, E, F, G, H, I, J, K, L, d, h, N, O, s, P, Q int32
	var R, t, S, T, U, V, W, X, Y, Z, u, v, e, i, aa, ab int32
	var w, ac, ad, ae, x, af, ag, ah, ai, aj, ak, al, am int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto d
	}
	f = l0 + 4
	n = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 != o {
		goto g
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	j = l0 + k<<2
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == l {
		goto a
	}
	g = c & -1048576
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c-8)))
	q = A & -4
i:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)+8))))
	if C == 0 {
		goto a
	}
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g+int32(uint32(c)>>6)&16380-192)))))
	if int32(uint32(D)>>(uint(int32(uint32(c)>>3))%32))&1 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+32))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if E == 1 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c&-4096)+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, J, c, L)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto b
	}
	h = d & -1048576
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(d-8)))
	s = O & -4
m:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)+8))))
	if Q == 0 {
		goto b
	}
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(R)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+32))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if S == 1 {
		goto n
	}
o:
	X = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, X, d, Z)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u - 1
	v = l0 + u<<2
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if e == 0 {
		goto c
	}
	i = e & -1048576
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e-8)))
	w = ab & -4
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac)+8))))
	if ad == 0 {
		goto c
	}
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(ae)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+32))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if af == 1 {
		goto r
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, ak, e, am)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
d:
	m.StepsLeft = b
	return
g:
	p = n - 1
	if p != 0 {
		f = f + 4
		n = p
		goto f
	}
	goto d
h:
	q = g + 32
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+68))
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if G != I {
		goto a
	}
	goto k
l:
	s = h + 32
	goto m
n:
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+68))
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V+172)))
	if U != W {
		goto b
	}
	goto o
p:
	w = i + 32
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+68))
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai+172)))
	if ah != aj {
		goto c
	}
	goto e
	goto e
}
func Fn4724(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, n, o, p, q, r, e, f, i, s, j, t, u, v int32
	var w, x, y, k, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, g, Y, Z, aa int32
	var ab, ac, ad, ae, af, l int32
	var ag int64
	_, _, _, _, _, _, _, _, _ = q, x, B, G, L, R, W, aa, ad
	h = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8518890)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == h {
		goto b
	}
	e = h
	f = 8
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+s+f))))
	switch j - 3 {
	case 0, 1:
		goto d
	case 2, 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	default:
	case 11, 12:
		goto k
	case 14:
		goto b
	}
a:
	if uint32(j) < 13 {
		goto l
	}
	l = 8
m:
	e = l + e
	f = f + 1
	goto c
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = *(*int64)(unsafe.Add(a, uint32(ae+e)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8500761
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ag
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -17
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + -4
	m.StepsLeft = b - 1
	Fn3522(m, d+-40, d+-16, d+-52)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = *(*int32)(unsafe.Add(a, uint32(X+e)))
	switch g & 7 {
	case 0:
		goto n
	default:
		goto a
	case 4:
		goto o
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	T = *(*int32)(unsafe.Add(a, uint32(S+e)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8518647)
	a = m.M
	b = m.StepsLeft
	goto a
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, uint32(N+e)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8409374)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = *(*int32)(unsafe.Add(a, uint32(H+e)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8493415)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = *(*int32)(unsafe.Add(a, uint32(C+e)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8479162)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(y+e)))
	if k&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8425727)
	a = m.M
	b = m.StepsLeft
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, uint32(t+e)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8508661)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g ^ 4
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8524972)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+-40, 8524972)
	a = m.M
	b = m.StepsLeft
	goto a
l:
	l = 4
	goto m
}
func Fn4892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, aa, ab, ac, s, ad, ae, af, t, ag, ah, d, ai, aj, ak int32
	var u, al, am, an, ao, ap, v, aq, w, x, ar, as, at, y, au, av int32
	var aw, z, ax, ay, e, az, aA, aB, A, aC, aD, aE, aF, aG, B, f int32
	var g, aH, h, C, aI, D, aJ, i, E, aK, aL, aM, F, aN, aO, aP int32
	var G, aQ, aR, j, aS, aT, aU, H, aV, aW, aX, aY, aZ, I, k, J int32
	var a0, a1, a2, K, a3, a4, a5, a6, l, L, a7, N, a8, n, O, a9 int32
	var ba, bb, P, bc, bd, be, Q, bf, bg, o, bh, bi, bj, R, bk, bl int32
	var bm, bn, bo, S, p, T, bp, bq, br, U, bs, bt, bu, V, W, bv int32
	var bw, bx, X, by, bz, bA, Y, bB, bC, q, bD, bE, bF, Z, bG, bH int32
	var bI, bJ, bK int32
	c = l0 + 16
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == aa {
		goto a
	}
	s = r
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(s+ad))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = af + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	d = t
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai == d {
		goto d
	}
	u = d
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(u+al))) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = an + 1
f:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v == l1 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, l2, aq, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	w = l0 + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == ar {
		goto h
	}
	y = x
i:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = 101
	*(*uint8)(unsafe.Add(a, uint32(y+au))) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = aw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	e = z
j:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if az == e {
		goto k
	}
	A = e
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(A+aC))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE + 1
m:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG + B
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f + B
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(v), 5)
	a = m.M
	b = m.StepsLeft
	g = f
n:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	if aH != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = ah
	goto c
a:
	m.StepsLeft = b - 1
	ab = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = ac
	goto b
q:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ao)
	goto f
d:
	m.StepsLeft = b - 1
	aj = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = ak
	goto e
g:
	m.StepsLeft = b - 1
	Fn11169(m, l0, l2, l1, 6, 0, 56)
	a = m.M
	b = m.StepsLeft
	g = l2
	goto n
r:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = ay
	goto j
h:
	m.StepsLeft = b - 1
	as = Fn1773(m, w, 1)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = at
	goto i
s:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aF)
	goto m
k:
	m.StepsLeft = b - 1
	aA = Fn1773(m, w, 1)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = aB
	goto l
t:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8620486
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8620486
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C == -1 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = l0 + 16
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == aK {
		goto w
	}
	F = E
x:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = 28
	*(*uint8)(unsafe.Add(a, uint32(F+aN))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = aP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	j = G
y:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aS == j {
		goto z
	}
	H = j
A:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(H+aV))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aX + 1
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aZ + I
	m.StepsLeft = b - 1
	Fn4706(m, l0, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(aI), 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(h), I)
	a = m.M
	b = m.StepsLeft
	k = 0
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(C), k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(int32(uint32(D)>>12)), k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(int32(2)<<(uint(int32(uint32(D)>>7)&30)%32)), k)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == a0 {
		goto C
	}
	K = J
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(K+a3))) = uint8(base.B2i32(aJ == 0))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a4 + 1
E:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	if a6 == 0 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if L == -1 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	N = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = l0 + 16
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O == a9 {
		goto F
	}
	P = O
G:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = 28
	*(*uint8)(unsafe.Add(a, uint32(P+bc))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = be + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	o = Q
H:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bh == o {
		goto I
	}
	R = o
J:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(R+bk))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bm + 1
K:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bo + S
	m.StepsLeft = b - 1
	Fn4706(m, l0, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(a7), 6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l), S)
	a = m.M
	b = m.StepsLeft
	p = 0
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(L), p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(int32(uint32(N)>>12)), p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(int32(2)<<(uint(int32(uint32(N)>>7)&30)%32)), p)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T == bp {
		goto L
	}
	U = T
M:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(U+bs))) = uint8(base.B2i32(a8 == 0))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt + 1
N:
	m.StepsLeft = b - 1
	V = Fn11175(m, l0, l2, 16, 87)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W == bv {
		goto O
	}
	X = W
P:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bz = 10
	*(*uint8)(unsafe.Add(a, uint32(X+by))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = bA + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y
	q = Y
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bD == q {
		goto R
	}
	Z = q
S:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+bG))) = uint8(bH)
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bI + 1
T:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bK + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return V
U:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = aR
	goto y
w:
	m.StepsLeft = b - 1
	aL = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = aM
	goto x
V:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aY)
	goto B
z:
	m.StepsLeft = b - 1
	aT = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto V
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = aU
	goto A
W:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a5)
	goto E
C:
	m.StepsLeft = b - 1
	a1 = Fn1773(m, i, 1)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto W
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = a2
	goto D
X:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = bg
	goto H
F:
	m.StepsLeft = b - 1
	ba = Fn1773(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto X
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = bb
	goto G
Y:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	goto K
I:
	m.StepsLeft = b - 1
	bi = Fn1773(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		goto Y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = bj
	goto J
Z:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bu)
	goto N
L:
	m.StepsLeft = b - 1
	bq = Fn1773(m, n, 1)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		goto Z
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = br
	goto M
aa:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = bC
	goto Q
O:
	m.StepsLeft = b - 1
	bw = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto aa
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = bx
	goto P
ab:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bJ)
	goto T
R:
	m.StepsLeft = b - 1
	bE = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		goto ab
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = bF
	goto S
}
func Fn5038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, ad, ae, y, af, z, ag, g, n, ah, A, ai, B, o, aj int32
	var ak, C, D, al, am, E, an, F, G, ao, ap, p, aq, ar, i, as int32
	var q, at, H, j, au, d, k, I, h, av, aw, ax, J, ay, az, aA int32
	var K, L, r, N, aB, aC, s, aD, aE, t, aF, u, O, e, v, aG int32
	var P, aH, Q, w, aI, aJ, R, S, aK, aL, T, aM, U, V, aN, aO int32
	var aP, aQ, aR, aS, W, aT, aU, aV, aW, X, aX, Y, aY, aZ, a0, Z int32
	var aa, a1, a2, ab, a3, a4, l, x, a5, ac, a6, a7, a8, a9, ba, bb int32
	var bc int32
	var bd, be, bf int64
	f = m.G0
	c = f + -64
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1 + 48
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = f + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ae
	y = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	bd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bd
	af = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	z = f + -40
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	be = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = f + -56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	if g == 0 {
		goto a
	}
	n = g & -1048576
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah != 0 {
		goto a
	}
	A = n - -64
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(g)>>6)&16380-256)))))
	B = int32(uint32(g) >> 3)
	if int32(uint32(ai)>>(uint(B)%32))&1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if aj != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if an == 1 {
		goto a
	}
	F = 1
	G = B&131071 + F
	ao = 0
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(G)>>3)&32764-256)))))
	if int32(uint32(ap)>>(uint(G)%32))&F == ao {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, g)
	a = m.M
	b = m.StepsLeft
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	i = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = *(*int32)(unsafe.Add(a, uint32(i)+792))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(i)+792)) = as + q
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = at
	H = 0
	j = f + -16
	au = m.G0
	d = au - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	switch k & 7 {
	case 0:
		goto i
	default:
		s = q
	case 4:
		goto j
	}
e:
	m.G0 = d + 16
	if s == 0 {
		l = H
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	t = f + -32
	m.StepsLeft = b - 1
	aF = Fn1079(m, aE, l1, t)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		l = H
		goto c
	}
	u = f + -48
	bf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bf != base.I64_extend_i32_u(O)|-498216206336 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if e == 0 {
		goto b
	}
	v = e & -1048576
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if aG != 0 {
		goto b
	}
	P = v - -64
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(e)>>6)&16380-256)))))
	Q = int32(uint32(e) >> 3)
	if int32(uint32(aH)>>(uint(Q)%32))&1 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+32))
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if aI != 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aM == 1 {
		goto b
	}
	U = 1
	V = Q&131071 + U
	aN = 0
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(V)>>3)&32764-256)))))
	if int32(uint32(aO)>>(uint(V)%32))&U == aN {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
b:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if aQ&48 == 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e) | -498216206336
n:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(aW+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1 + 12
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aX
	Y = f + -4
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if Z == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if aa == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	a1 = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, Y, j, t, u, l6)
	a = m.M
	b = m.StepsLeft
	ab = a1
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	l = ab
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = p
	if p != 0 {
		goto p
	}
	ac = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ac
	if x != 0 {
		goto r
	}
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	m.G0 = c - -64
	m.StepsLeft = b
	return l
h:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	C = 7
	D = g & C
	if D == C {
		goto t
	}
	E = D
u:
	m.StepsLeft = b - 1
	Fn3508(m, ak, g&-8, E)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[19])))
	E = am
	goto u
j:
	I = 4
	h = k ^ I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	av = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d + I
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 28
	aw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aw != -1 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if J == ay {
		r = h
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if az != 1 {
		goto w
	}
	K = h
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	m.StepsLeft = b - 1
	L = Fn6029(m, l1, d+12)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		r = L
		goto d
	}
	N = 0
y:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	s = N
	goto e
i:
	m.StepsLeft = b - 1
	Fn3402(m, l1, k)
	a = m.M
	b = m.StepsLeft
	s = q
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(j))) = r | 4
	N = 1
	goto y
v:
	m.StepsLeft = b - 1
	Fn3403(m, l1, h)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = ax
	goto d
w:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	K = aA
	goto x
f:
	W = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.StepsLeft = b - 1
	aV = Fn1079(m, aU, l1, u)
	a = m.M
	b = m.StepsLeft
	if aV == W {
		l = W
		goto c
	}
	goto n
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	R = 7
	S = e & R
	if S == R {
		goto z
	}
	T = S
A:
	m.StepsLeft = b - 1
	Fn3508(m, aJ, e&-8, T)
	a = m.M
	b = m.StepsLeft
	goto b
z:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[19])))
	T = aL
	goto A
l:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if aS == 25437567 {
		goto f
	}
	goto m
g:
	m.StepsLeft = b - 1
	a2 = Fn7013(m, l1, Y, j, t, u, l6)
	a = m.M
	b = m.StepsLeft
	ab = a2
	goto o
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ac = a5
	goto q
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+792))
	*(*int32)(unsafe.Add(a, uint32(x)+792)) = a6 - 1
	goto s
}
func Fn5134(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, b, e, f, U, u, v, w, d, x, V, i, W, j, k, y int32
	var l, z, A, B, C, X, D, E, g, h, n, o, F, G, H, I int32
	var p, J, q, r, Y, K, Z, L, N, O, P, aa, s, Q, R, S int32
	var t int32
	var ab, ac int64
	T = m.G0
	b = T - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 171798691840
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	e = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	u = f + U
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(v) < uint32(u) {
		goto f
	}
	w = v
g:
	if f != 0 {
		goto h
	}
	d = 0
i:
	x = w - f + d
	if 41 <= uint32(x) {
		goto j
	}
	j = e
	k = 0
k:
	if f != 0 {
		goto l
	}
	D = k
m:
	E = D + d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	if uint32(g) < uint32(h) {
		goto n
	}
	n = g - h
	o = n + E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if uint32(o) < uint32(d) {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F != 0 {
		goto p
	}
	G = 2
q:
	H = d<<1 + G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 0 {
		goto r
	}
	p = 1
s:
	J = p + h
	if uint32(n) <= 15 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn316(m, J, n, H, o-d)
	a = m.M
	c = m.StepsLeft
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	switch Z - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 2
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ac
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aa
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == s {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+112)) = uint8(d)
	t = 1
d:
	m.G0 = b + 112
	m.StepsLeft = c
	return t
o:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
x:
	S = 0
	if i == e {
		t = S
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
	t = S
	goto d
f:
	w = u
	goto g
h:
	d = 4
	goto i
j:
	m.StepsLeft = c - 1
	V = Fn1106(m, b+8, x)
	a = m.M
	c = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = i
	k = W
	goto k
l:
	y = k << 1
	l = y + j
	z = l + 8
	A = l + 2
	if uint32(A) < uint32(z) {
		goto y
	}
	B = A
z:
	C = (j^-1-y+B)&-2 + 2
	if C != 0 {
		goto A
	}
B:
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = X
	goto m
y:
	B = z
	goto z
A:
	base.MemoryFill(m, l, int32(0), C)
	goto B
p:
	G = F
	goto q
r:
	p = I
	goto s
t:
	if g == h {
		goto b
	}
	q = H
	r = J
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(Y)
	K = r + 1
	if uint32(K) < uint32(g+p) {
		q = q + 2
		r = K
		goto C
	}
	goto b
e:
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N == l0+24 {
		goto a
	}
	O = N
	goto e
u:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if L != l0+24 {
		O = L
		goto e
	}
	goto a
w:
	Q = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	R = P << 1
	if R == 0 {
		goto c
	}
	base.MemoryCopy(m, Q, s, R)
	goto c
}
func Fn5185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, c, ao, e, w, ap, d, aq, L, ar, x, N, y, as, h, i int32
	var at, f, q, au, O, P, z, av, Q, R, aw, S, T, A, ax, U int32
	var V, B, r, W, C, X, D, ay, j, az, aA, E, Y, Z, F, aB int32
	var k, l, aC, g, s, aD, aa, ab, G, aE, ac, ad, aF, ae, af, H int32
	var aG, ag, ah, I, t, ai, aj, ak, aH, n, al, am, aI, J, aJ, aK int32
	var o, aL, aM int32
	var u, p, aN, v, K int64
	an = m.G0
	c = an - 16
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	e = c + 12
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	p = u & -4294967296
	if p <= -489626271745 {
		goto j
	}
	if p == -485331304448 {
		goto k
	}
	if p != -489626271744 {
		goto d
	}
	E = base.I32_wrap_i64(u)
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if Y&8 == 0 {
		goto l
	}
	k = Y
	l = E
m:
	if k&512 == 0 {
		n = l
		goto b
	}
	if k&2048 != 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if k&64 != 0 {
		goto o
	}
	g = aC
p:
	s = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if k&1024 != 0 {
		goto q
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ae = (aF + 208) & 255
	if uint32(s) < 2 {
		t = ae
		goto e
	}
	af = ae
	H = g + 2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	ag = af*10 + (aG+208)&255
	ah = H + 2
	if uint32(ah) < uint32(g+s<<1) {
		af = ag
		H = ah
		goto r
	}
	I = ag
s:
	if I < 0 {
		n = l
		goto b
	}
	t = I
e:
	ai = 1
	n = t<<(uint(ai)%32) | ai
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
g:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	am = (al - 63) & 255
	if uint32(am) <= 12 {
		goto t
	}
	J = 1
u:
	if al&252 == 68 {
		goto v
	}
	m.StepsLeft = b - 1
	aK = Fn6865(m, l0, l2, e, 8637760, l4, J)
	a = m.M
	b = m.StepsLeft
	o = aK
c:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	m.G0 = c + 16
	m.StepsLeft = b
	return o
k:
	n = base.I32_wrap_i64(u) | 4
	goto b
d:
	m.StepsLeft = b - 1
	aH = Fn6727(m, l0, l3, e)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto g
	}
	o = 0
	goto c
w:
	aj = base.I32_wrap_i64(u)
	if aj < 0 {
		goto d
	}
	ak = 1
	n = aj<<(uint(ak)%32) | ak
	goto b
j:
	if p == -541165879296 {
		goto w
	}
	if p != -498216206336 {
		goto d
	}
	w = 0
	ap = m.G0
	d = ap - 16
	m.G0 = d
	aN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	L = d + 8
	m.StepsLeft = b - 1
	ar = Fn6869(m, l0, 3, L)
	a = m.M
	b = m.StepsLeft
	if ar == w {
		j = w
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	K = v & -4294967296
	if K != -541165879296 {
		goto x
	}
	X = base.I32_wrap_i64(v)
	if X < 0 {
		goto h
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = X<<(uint(D)%32) | D
	j = D
a:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	m.G0 = d + 16
	if j != 0 {
		goto g
	}
	o = 0
	goto c
h:
	m.StepsLeft = b - 1
	ay = Fn6727(m, l0, L, e)
	a = m.M
	b = m.StepsLeft
	j = ay
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(e))) = base.I32_wrap_i64(v) | 4
	j = 1
	goto a
x:
	if K == -485331304448 {
		goto y
	}
	if K != -489626271744 {
		goto h
	}
	x = base.I32_wrap_i64(v)
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N&8 == 0 {
		goto z
	}
	h = N
	i = x
A:
	if h&512 == 0 {
		C = i
		goto i
	}
	if h&2048 != 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h&64 != 0 {
		goto C
	}
	f = at
D:
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h&1024 != 0 {
		goto E
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	S = (aw + 208) & 255
	if uint32(q) < 2 {
		r = S
		goto f
	}
	T = S
	A = f + 2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	U = T*10 + (ax+208)&255
	V = A + 2
	if uint32(V) < uint32(f+q<<1) {
		T = U
		A = V
		goto F
	}
	B = U
G:
	if B < 0 {
		C = i
		goto i
	}
	r = B
f:
	W = 1
	C = r<<(uint(W)%32) | W
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	j = 1
	goto a
z:
	m.StepsLeft = b - 1
	y = Fn6706(m, l0, x)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		j = w
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	h = as
	i = y
	goto A
B:
	r = int32(uint32(h) >> 16)
	goto f
C:
	f = i + 8
	goto D
E:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	O = (au - 48) & 255
	if uint32(q) < 2 {
		r = O
		goto f
	}
	P = O
	z = f + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	Q = P*10 + (av-48)&255
	R = z + 1
	if uint32(R) < uint32(f+q) {
		P = Q
		z = R
		goto H
	}
	B = Q
	goto G
l:
	Z = 0
	m.StepsLeft = b - 1
	F = Fn6706(m, l0, E)
	a = m.M
	b = m.StepsLeft
	if F == Z {
		o = Z
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	k = aB
	l = F
	goto m
n:
	t = int32(uint32(k) >> 16)
	goto e
o:
	g = l + 8
	goto p
q:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aa = (aD - 48) & 255
	if uint32(s) < 2 {
		t = aa
		goto e
	}
	ab = aa
	G = g + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ac = ab*10 + (aE-48)&255
	ad = G + 1
	if uint32(ad) < uint32(g+s) {
		ab = ac
		G = ad
		goto I
	}
	I = ac
	goto s
t:
	aI = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[56])))
	J = aI
	goto u
v:
	m.StepsLeft = b - 1
	aJ = Fn6865(m, l0, l2, e, l4, 8637760, J)
	a = m.M
	b = m.StepsLeft
	o = aJ
	goto c
}
func Fn5325(m *base.Module, l0 int32, l1 int32) {
	var av uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, ax, ay, az, aA, aB, F, aC, G, H, c, aD, aE, I, J, K int32
	var L, N, e, k, l, aF, d, O, f, n, P, Q, o, aG, R, S int32
	var T, U, g, p, q, aH, V, W, X, Y, Z, r, aa, s, aI, aJ int32
	var aK, t, ab, ac, aL, aM, aN, aO, ad, aP, ae, af, aQ, aR, ag, aS int32
	var aT, ah, aU, aV, aW, aX, u, aY, aZ, ai, a0, v, h, aj, a1, ak int32
	var al, i, a2, am, an, ao, ap, w, x, y, z, A, a3, B, j, a4 int32
	var C, D, a5, aq, ar, a6, a7, as, a8, a9, at, ba, bb, bc, bd, E int32
	var be, bf, au, bg int32
	var bh, bi int64
	_, _, _, _, _, _ = aO, aY, a0, a4, be, bg
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+832)))
	if az&1 != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
g:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aA != 0 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	F = aB - 5
	if 254 <= uint32(F&255) {
		goto i
	}
	c = 0
j:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	I = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+824))
	if J == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(I)+820))
	L = -2
	N = l1 * -480352335
	if uint32(N) <= 1 {
		goto l
	}
	e = N & L
m:
	k = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+284))
	if aF == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+280))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+272)))
	f = int32(uint32(e) >> (uint(O) % 32))
	n = *(*int32)(unsafe.Add(a, uint32(d+f<<2)))
	if n == 0 {
		goto a
	}
	P = 32 - O
	if d != 0 {
		goto o
	}
	Q = 0
p:
	o = d + Q<<2
	if e == n&-2 {
		goto q
	}
r:
	R = -1
	S = int32(int64(R<<(uint(P)%32)) ^ int64(R))
	T = S & (f + 1)
	U = *(*int32)(unsafe.Add(a, uint32(d+T<<2)))
	if U == 0 {
		goto a
	}
	g = T
	p = 2
	q = U
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == q&-2 {
		goto t
	}
u:
	V = (g + p) & S
	W = *(*int32)(unsafe.Add(a, uint32(d+V<<2)))
	if W != 0 {
		g = V
		p = p + 1
		q = W
		goto s
	}
a:
	ad = k + 8
	if ad != K+J<<3 {
		k = ad
		goto n
	}
k:
	if uint32(F&255) < 254 {
		goto b
	}
	v = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = h & 128
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = h & 15
	if ak == v {
		x = v
		y = v
		goto c
	}
	al = m.G1
	i = al + 52
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a2 != am&1073741823 {
		C = 63
		goto d
	}
	if h&3 != 1 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if an == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an - 1
	D = 0
v:
	if D == 0 {
		goto b
	}
	a5 = m.G1
	aq = 40
	*(*int32)(unsafe.Add(a, uint32(a5+aq))) = D
	ar = 8530192
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+aq)))
	m.StepsLeft = b - 1
	as = Fn927(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a8 < 0 {
		goto w
	}
	m.StepsLeft = b - 1
	a9 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	at = a9
x:
	ba = *(*int32)(unsafe.Add(a, _consts[46]))
	bb = *(*int32)(unsafe.Add(a, _consts[47]))
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bc == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	bd = Fn1018(m, ar)
	a = m.M
	b = m.StepsLeft
	E = 25925896
	m.StepsLeft = b - 1
	be = Fn985(m, ar, bd, 1, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, E)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	bf = Fn1018(m, as)
	a = m.M
	b = m.StepsLeft
	au = 25925896
	m.StepsLeft = b - 1
	bg = Fn985(m, as, bf, 1, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, au)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[47])) = bb
	*(*int32)(unsafe.Add(a, _consts[46])) = ba
	if base.B2i32(at == 0) == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto h
B:
	aP = m.G1
	ae = 40
	*(*int32)(unsafe.Add(a, uint32(aP+ae))) = H
	af = 8530256
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+ae)))
	m.StepsLeft = b - 1
	ag = Fn927(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, _consts[45]))
	if aS < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aT = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ah = aT
D:
	aU = *(*int32)(unsafe.Add(a, _consts[46]))
	aV = *(*int32)(unsafe.Add(a, _consts[47]))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if aW == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aX = Fn1018(m, af)
	a = m.M
	b = m.StepsLeft
	u = 25925896
	m.StepsLeft = b - 1
	aY = Fn985(m, af, aX, 1, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, u)
	a = m.M
	b = m.StepsLeft
E:
	m.StepsLeft = b - 1
	aZ = Fn1018(m, ag)
	a = m.M
	b = m.StepsLeft
	ai = 25925896
	m.StepsLeft = b - 1
	a0 = Fn985(m, ag, aZ, 1, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[47])) = aV
	*(*int32)(unsafe.Add(a, _consts[46])) = aU
	if base.B2i32(ah == 0) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = aC + 5304
	m.StepsLeft = b - 1
	H = Fn1044(m, G)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto B
	}
	c = G
	goto j
l:
	e = L
	goto m
o:
	Q = int32(1) << (uint(P) % 32)
	goto p
f:
	if uint32(Y) < 2 {
		goto a
	}
	Z = o + X<<3
	r = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(r+44))))
	if bh<<32 == -523986010112 {
		goto H
	}
I:
	aa = Z + 4
	s = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aI == s {
		goto J
	}
	t = s
	ab = r
	ac = s
K:
	m.StepsLeft = b - 1
	aL = Fn3523(m, l0, l1, ab)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto L
	}
M:
	if t == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+104)) = ac
	goto a
q:
	aG = *(*int32)(unsafe.Add(a, uint32(o+f<<3)))
	if aG == l1 {
		X = f
		Y = n
		goto f
	}
	goto r
t:
	aH = *(*int32)(unsafe.Add(a, uint32(o+g<<3)))
	if aH == l1 {
		X = g
		Y = q
		goto f
	}
	goto u
H:
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(r+52))))
	if bi<<32 == -523986010112 {
		goto a
	}
	goto I
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	t = l0
	ab = aK
	ac = aJ
	goto K
L:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, l0, aa, 8455248)
	a = m.M
	b = m.StepsLeft
	goto M
C:
	ah = 0
	goto D
F:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto G
d:
	D = C
	goto v
c:
	z = c + 4
N:
	av++
	if av&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	a3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(z))), base.Ui32(A), base.Ui32(x)))
	if A != a3 {
		goto N
	}
	B = 0
	if base.B2i32(ak == B)|base.B2i32(aj == B) == B {
		goto O
	}
P:
	j = 0
	if base.B2i32(a1 == j)&base.B2i32(j <= A) != 0 {
		C = j
		goto d
	}
	a4 = base.AtomicNotify(m, z, int32(0), int32(1))
	C = j
	goto d
e:
	if aj != 0 {
		goto Q
	}
R:
	ao = am << 1 & (h << 29) >> 31 & 2147483647
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ap))) = w
	if w == al+124 {
		x = ao
		y = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w-4))) = ap
	x = ao
	y = i
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = c + 16
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(y)+80)) = 0
	goto P
w:
	at = 0
	goto x
z:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto A
}
func Fn5363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, l, Y, n, a3, d, o, a4, A, Z, aa, a5, ab, ac, a6, B int32
	var a7, p, ad, C, ae, af, a8, a9, ag, ba, bb, bc, bd, g, be, D int32
	var ah, ai, bf, aj, bg, E, ak, al, bh, bi, am, an, bj, w, F, ao int32
	var bk, G, bl, h, ap, q, bm, e, r, bn, H, aq, ar, bo, as, at int32
	var bp, I, bq, s, au, J, av, aw, br, bs, ax, bt, bu, bv, bw, i int32
	var bx, K, ay, az, by, aA, bz, L, aB, aC, bA, bB, aD, aE, bC, x int32
	var N, aF, bD, O, bE, f, aG, aH, bF, aI, aJ, bG, t, bH, P, u int32
	var bI, Q, aK, aL, bJ, aM, aN, bK, bL, bM, c, aO, bN, aP, y, k int32
	var bO, aQ, aR, bP, aS, aT, bQ, aU, aV, aW, R, aX, j, v, S, aY int32
	var bR, T, U, aZ, bS, V, a0, z, W, a1, bT, a2 int32
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if l == 1 {
		goto m
	}
	if 32769 <= uint32(l) {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1313)))
	if 0 < uint32(bH) {
		goto o
	}
	m.StepsLeft = b - 1
	bM = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = bM
e:
	if c != 0 {
		goto p
	}
q:
	aX = 0
r:
	j = aX
f:
	if j != 0 {
		goto s
	}
	a2 = 0
t:
	m.StepsLeft = b
	return a2
m:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y == 1 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1313)))
	if bm != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bE = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	f = bE
g:
	if f == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	if l2 != 0 {
		goto x
	}
	aG = 0
y:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(aG))
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y - aH
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aH
	m.StepsLeft = b
	return f
u:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1313)))
	if a3 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bl = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	h = bl
h:
	if h == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	ap = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(ap))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	m.StepsLeft = b
	return h
z:
	d = n + 1424
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = A + 24
	if uint32(Z) <= uint32(a4) {
		goto B
	}
	B = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	ad = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if ad == 99 {
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, bb+832, ad)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, _consts[57]))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(a7+bc))))
	if bd != 1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = D + 8
	ai = D + 24
	if uint32(ai) <= uint32(be) {
		goto D
	}
	m.StepsLeft = b - 1
	bg = Fn3680(m, g)
	a = m.M
	b = m.StepsLeft
	if bg != 99 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = E + 8
	al = E + 24
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bh) < uint32(al) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	*(*int32)(unsafe.Add(a, uint32(E))) = B | d
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = bi + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am
	if am != 200 {
		w = ak
		goto b
	}
	an = ak
E:
	F = g
	ao = an
F:
	bk = *(*int32)(unsafe.Add(a, uint32(F)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(F)+156)) = d
	G = ao
j:
	h = G
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = d | aa
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+1440))
	ab = a5 + aa
	*(*int32)(unsafe.Add(a, uint32(n)+1440)) = ab
	ac = A + 8
	if ab != 200 {
		h = ac
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(n)+1432)) = a6
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = d
	h = ac
	goto h
b:
	G = w
	goto j
C:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = C + 8
	af = C + 24
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(a8) < uint32(af) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	*(*int32)(unsafe.Add(a, uint32(C))) = B | d
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	if ag != 200 {
		w = ae
		goto b
	}
	F = p
	ao = ae
	goto F
G:
	G = 0
	goto j
a:
	m.StepsLeft = b - 1
	bj = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	w = bj
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	*(*int32)(unsafe.Add(a, uint32(D))) = B | d
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = bf + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	if aj == 200 {
		an = ah
		goto E
	}
	w = ah
	goto b
A:
	m.StepsLeft = b
	return 0
v:
	e = q + 1424
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = H + 24
	if uint32(aq) <= uint32(bn) {
		goto H
	}
	I = 1
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	au = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if au == 99 {
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bt != 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, bu+832, au)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, _consts[57]))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bq+bv))))
	if bw != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = K + 8
	az = K + 24
	if uint32(az) <= uint32(bx) {
		goto J
	}
	m.StepsLeft = b - 1
	bz = Fn3680(m, i)
	a = m.M
	b = m.StepsLeft
	if bz != 99 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = L + 8
	aC = L + 24
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(bA) < uint32(aC) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	*(*int32)(unsafe.Add(a, uint32(L))) = I | e
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = bB + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aD
	if aD != 200 {
		x = aB
		goto d
	}
	aE = aB
K:
	N = i
	aF = aE
L:
	bD = *(*int32)(unsafe.Add(a, uint32(N)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(N)+156)) = e
	O = aF
k:
	f = O
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = e | ar
	bo = *(*int32)(unsafe.Add(a, uint32(q)+1440))
	as = bo + ar
	*(*int32)(unsafe.Add(a, uint32(q)+1440)) = as
	at = H + 8
	if as != 200 {
		f = at
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(r)+156))
	*(*int32)(unsafe.Add(a, uint32(q)+1432)) = bp
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = e
	f = at
	goto g
d:
	O = x
	goto k
I:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	av = J + 8
	aw = J + 24
	br = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(br) < uint32(aw) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	*(*int32)(unsafe.Add(a, uint32(J))) = I | e
	bs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = bs + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ax
	if ax != 200 {
		x = av
		goto d
	}
	N = s
	aF = av
	goto L
M:
	O = 0
	goto k
c:
	m.StepsLeft = b - 1
	bC = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	x = bC
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	*(*int32)(unsafe.Add(a, uint32(K))) = I | e
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = by + 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aA
	if aA == 200 {
		aE = ay
		goto K
	}
	x = ay
	goto d
w:
	m.StepsLeft = b
	return 0
x:
	aG = 8
	goto y
N:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bF + aI
	aJ = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, aJ)
	a = m.M
	b = m.StepsLeft
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bG - aI
	j = aJ
	goto f
o:
	P = t + 1424
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = Q + 24
	if !(uint32(aK) <= uint32(bI)) {
		m.StepsLeft = b - 1
		bL = Fn3395(m, l0, 1, 42, 16, P)
		a = m.M
		b = m.StepsLeft
		c = bL
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aL
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+1440))
	aM = bJ + aL
	*(*int32)(unsafe.Add(a, uint32(t)+1440)) = aM
	aN = Q + 8
	if aM != 200 {
		c = aN
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)+156))
	*(*int32)(unsafe.Add(a, uint32(t)+1432)) = bK
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = P
	c = aN
	goto e
p:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l2 != 0 {
		goto O
	}
	aO = 0
P:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(aO))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if uint32(l) < 3 {
		aX = c
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aP = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	y = (l<<2 + 7) & 524280
	if base.B2i32(aP == 0)|base.B2i32(1024 < uint32(y)) != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	aR = aQ + y
	if uint32(bO) < uint32(aR) {
		goto Q
	}
	aU = aQ
	aV = aR
R:
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	j = c
	goto f
O:
	aO = 8
	goto P
i:
	m.StepsLeft = b - 1
	aW = Fn3406(m, bN+996, y, base.B2i32(aP != 0))
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(R))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	goto q
Q:
	m.StepsLeft = b - 1
	bP = Fn3680(m, k)
	a = m.M
	b = m.StepsLeft
	if bP != 99 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = aS + y
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(bQ) < uint32(aT) {
		goto i
	}
	aU = aS
	aV = aT
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	j = c
	goto f
s:
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if v != aY {
		goto N
	}
	if v == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(v) < 3 {
		goto T
	}
	T = bR
U:
	if T != 0 {
		goto V
	}
	U = 4
W:
	aZ = v << 2
	if aZ != 0 {
		goto X
	}
Y:
	z = U
	W = v - 1
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a1 - 1
	if a1 != 0 {
		goto l
	}
	if W != 0 {
		z = z + 4
		W = W - 1
		goto Z
	}
l:
	m.StepsLeft = b - 1
	bT = Fn5355(m, l0, j)
	a = m.M
	b = m.StepsLeft
	a2 = bT
	goto t
T:
	T = j + 8
	goto U
V:
	U = T
	goto W
X:
	bS = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(aY) < 3 {
		goto aa
	}
	V = bS
ab:
	if V != 0 {
		goto ac
	}
	a0 = 4
ad:
	base.MemoryCopy(m, U, a0, aZ)
	goto Y
aa:
	V = S + 8
	goto ab
ac:
	a0 = V
	goto ad
}
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, f, d, k, p, aH, c, q, aI, B, P, Q, aJ, R, S, aK int32
	var C, aL, r, T, D, U, V, aM, aN, W, aO, aP, aQ, aR, g, aS int32
	var E, X, Y, aT, Z, aU, F, aa, ab, aV, aW, ac, ad, aX, v, G int32
	var ae, aY, H, aZ, h, af, a0, I, a1, ag, ah, J, s, a2, K, t int32
	var a3, L, ai, aj, a4, ak, al, a5, a6, a7, i, am, a8, an, ao, j int32
	var ap, a9, ba, aq, bb, bc, ar, as, at, au, av, l, bd, be, bf, N int32
	var aw, ax, ay, az, n, w, x, O, bg, aA, bh, bi, bj, bk, y, z int32
	var A, e int32
	var aB, bl, u, aC, aD, o, aE, aF int64
	_ = a8
	aG = m.G0
	f = aG - 16
	m.G0 = f
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		e = d
		goto a
	}
	if l2 != 64 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(k) < 3 {
		goto j
	}
	I = a0
k:
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	if k != 1 {
		goto l
	}
	u = aB
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a1 & 8
	if ag != 0 {
		goto n
	}
	aC = u
o:
	ah = base.B2i32(0 <= aC)
	if (ah^int32(uint32(ag)>>3))&base.B2i32(uint32(k) <= 2) != 0 {
		e = d
		goto a
	}
	aD = u >> 63
	o = u ^ aD - aD
	J = 0
	if o == 0 {
		goto p
	}
	a8 = base.B2i32(uint64(o) < 4294967296)
	if uint64(o) < 4294967296 {
		goto q
	}
	an = 2
r:
	ao = 0
	m.StepsLeft = b - 1
	j = Fn5350(m, l0, an, ao, J)
	a = m.M
	b = m.StepsLeft
	if j == ao {
		av = J
		goto s
	}
	ap = j + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ba) < 3 {
		goto t
	}
	aq = a9
u:
	*(*uint32)(unsafe.Add(a, uint32(aq))) = uint32(o)
	if uint64(o) < 4294967296 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(bc) < 3 {
		goto w
	}
	ar = bb
x:
	as = ar
	at = base.I32_wrap_i64(int64(uint64(o) >> 32))
	au = j
y:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = at
	av = au
s:
	l = av
g:
	if ah|base.B2i32(l == 0) != 0 {
		e = l
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = bd | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(be))
	e = l
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
z:
	if 1048576 < uint64(l2) {
		e = d
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(k) < 3 {
		goto A
	}
	N = bf
B:
	if N != 0 {
		goto C
	}
	aw = 4
D:
	ax = *(*int32)(unsafe.Add(a, uint32(k<<2+aw-4)))
	aE = base.I64_extend_i32_u(k<<5 - base.I32_clz(ax))
	if uint64(aE) < uint64(l2) {
		e = d
		goto a
	}
	ay = 1
	az = ay << (uint(base.I32_wrap_i64(l2)-ay) % 32)
	if base.B2i32(uint32(ax) < uint32(az))&base.B2i32(l2 == aE) != 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn5381(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	w = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	if n == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aF = 1
	if base.I64_extend_i32_u(O) != int64(uint64(l2-aF)>>5)+aF {
		y = x
		z = n
		A = w
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(O) < 3 {
		goto F
	}
	aA = bg
G:
	bh = *(*int32)(unsafe.Add(a, uint32(O<<2+aA-4)))
	if bh&az == 0 {
		y = x
		z = n
		A = w
		goto d
	}
	m.StepsLeft = b - 1
	bi = Fn5380(m, l0, f+12, l2, 1)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = bk
	z = bi
	A = bj
d:
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	e = z
	goto a
i:
	if l2 != 0 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1313)))
	if aH != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	aZ = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	h = aZ
e:
	if h == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	af = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(af))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = af
	e = h
	goto a
H:
	c = p + 1424
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	P = B + 24
	if uint32(P) <= uint32(aI) {
		goto J
	}
	C = 1
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	T = Fn3680(m, r)
	a = m.M
	b = m.StepsLeft
	if T == 99 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aP+832, T)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, _consts[57]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aL+aQ))))
	if aR != 1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	X = E + 8
	Y = E + 24
	if uint32(Y) <= uint32(aS) {
		goto L
	}
	m.StepsLeft = b - 1
	aU = Fn3680(m, g)
	a = m.M
	b = m.StepsLeft
	if aU != 99 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = F + 8
	ab = F + 24
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(aV) < uint32(ab) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	*(*int32)(unsafe.Add(a, uint32(F))) = C | c
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = aW + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac
	if ac != 200 {
		v = aa
		goto c
	}
	ad = aa
M:
	G = g
	ae = ad
N:
	aY = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = c
	H = ae
h:
	h = H
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = c | Q
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+1440))
	R = aJ + Q
	*(*int32)(unsafe.Add(a, uint32(p)+1440)) = R
	S = B + 8
	if R != 200 {
		h = S
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+156))
	*(*int32)(unsafe.Add(a, uint32(p)+1432)) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = c
	h = S
	goto e
c:
	H = v
	goto h
K:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	U = D + 8
	V = D + 24
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(aM) < uint32(V) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(D))) = C | c
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = aN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	if W != 200 {
		v = U
		goto c
	}
	G = r
	ae = U
	goto N
O:
	H = 0
	goto h
b:
	m.StepsLeft = b - 1
	aX = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	v = aX
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	*(*int32)(unsafe.Add(a, uint32(E))) = C | c
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = aT + 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	if Z == 200 {
		ad = X
		goto M
	}
	v = X
	goto c
I:
	e = 0
	goto a
j:
	I = d + 8
	goto k
l:
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(I)+4)))
	u = bl<<32 | aB
	goto m
n:
	aC = 0 - u
	goto o
p:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1313)))
	if uint32(J) < uint32(a2) {
		goto P
	}
	m.StepsLeft = b - 1
	a7 = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	i = a7
f:
	if i == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	am = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(am))
	as = i
	at = am
	au = i
	goto y
P:
	K = s + 1424
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = L + 24
	if !(uint32(ai) <= uint32(a3)) {
		m.StepsLeft = b - 1
		a6 = Fn3395(m, l0, 1, 42, 16, K)
		a = m.M
		b = m.StepsLeft
		i = a6
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = K | aj
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+1440))
	ak = a4 + aj
	*(*int32)(unsafe.Add(a, uint32(s)+1440)) = ak
	al = L + 8
	if ak != 200 {
		i = al
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+156))
	*(*int32)(unsafe.Add(a, uint32(s)+1432)) = a5
	*(*int32)(unsafe.Add(a, uint32(t)+156)) = K
	i = al
	goto f
Q:
	l = 0
	goto g
q:
	an = 1
	goto r
t:
	aq = ap
	goto u
v:
	l = j
	goto g
w:
	ar = ap
	goto x
A:
	N = d + 8
	goto B
C:
	aw = N
	goto D
E:
	y = x
	z = 0
	A = w
	goto d
F:
	aA = n + 8
	goto G
}
func Fn6155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, c, g, h, i, B, C, D, j, E, k, F, G, d, H int32
	var I, J, K, l, n, b, o, p, q, r, s, L, t int32
	var N, O, P, Q, u, R, v, w, S int64
	var e float32
	var f, x, y float64
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	g = 25494368
	if uint32(c) < uint32(g) {
		goto c
	}
	h = g
d:
	if uint32(c) < 25494080 {
		goto e
	}
	i = h
f:
	B = base.I32_div_s(c-i, int32(24))
	switch B {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9, 10:
		t = 0
		goto b
	case 11:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599220
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return t
a:
	t = 1
	goto b
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	S = int64(*(*int8)(unsafe.Add(a, uint32(L+l1))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = S&4294967295 | -541165879296
	goto a
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(K+l1<<1))))
	n = l << 16 & -2147483648
	b = l & 32767
	if b != 0 {
		goto q
	}
	s = n
r:
	v = base.I64_extend_i32_u(s) << 32
	y = base.F64_reinterpret_i64(v)
	if base.F64_ne(y, y) != 0 {
		goto s
	}
	w = v
t:
	*(*int64)(unsafe.Add(a, uint32(l2))) = w
	goto a
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(J+l1))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = R | -541165879296
	goto a
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	f = *(*float64)(unsafe.Add(a, uint32(I+l1<<3)))
	if base.F64_ne(f, f) != 0 {
		goto u
	}
	x = f
v:
	*(*float64)(unsafe.Add(a, uint32(l2))) = x
	goto a
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	e = *(*float32)(unsafe.Add(a, uint32(H+l1<<2)))
	if base.F32_eq(e, e) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(l2))) = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	d = *(*int32)(unsafe.Add(a, uint32(G+l1<<2)))
	if d < 0 {
		goto x
	}
	u = base.I64_extend_i32_u(d) | -541165879296
y:
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
	goto a
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(F+l1<<2))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Q | -541165879296
	goto a
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	k = 1
	P = int64(*(*uint16)(unsafe.Add(a, uint32(E+l1<<(uint(k)%32)))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = P | -541165879296
	return k
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	j = 1
	O = int64(*(*int16)(unsafe.Add(a, uint32(D+l1<<(uint(j)%32)))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = O&4294967295 | -541165879296
	return j
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(C+l1))))
	*(*int64)(unsafe.Add(a, uint32(l2))) = N | -541165879296
	goto a
c:
	h = 25494080
	goto d
e:
	i = 25493792
	goto f
x:
	u = base.I64_reinterpret_f64(base.F64_convert_i32_u(d))
	goto y
w:
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_promote_f32(e)
	goto a
u:
	x = math.Float64frombits(uint64(0x7ff8000000000000))
	goto v
q:
	o = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(b)))%32)) | int64(n))
	if uint32(b) <= 1023 {
		goto z
	}
	q = o
	r = b
A:
	s = q + r<<10
	goto r
z:
	p = base.I32_clz(b) - 21
	q = o - p<<20
	r = b << (uint(p) % 32)
	goto A
s:
	w = 9221120237041090560
	goto t
}
func Fn6317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var l, g, o, v, w, x, y, z, A, h int64
	var i float64
	var B, C, aa, ab, D, e, ac, ad, E, ae, af, ag, ah, c, F, ai int32
	var aj, G, ak, al, am, an, ao, ap, aq, ar, as, j, H, I, J, p int32
	var at, K, au, L, av, q, r, aw, N, O, f, ax, ay, P, az, aA int32
	var aB, aC, d, Q, aD, aE, R, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var k, S, T, U, s, aO, V, aP, W, t, X, Y, n, aQ, Z, u int32
	l = -1
	g = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 18446743536838639615 < uint64(g) {
		h = l
		goto e
	}
	if 18446743532543672320 <= uint64(g) {
		goto f
	}
	i = base.F64_reinterpret_i64(g)
	B = 0
	if base.B2i32(base.F64_ge(i, float64(-9.223372036854776e+18)) == B)|base.B2i32(9218868437227405311 < uint64(g&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(9.223372036854775e+18)) == B)|base.F64_ne(i, base.F64_trunc(i))) != 0 {
		h = l
		goto e
	}
	o = base.I64_trunc_sat_f64_s(i)
g:
	if 4294967295 < uint64(o+2147483648) {
		h = l
		goto e
	}
	C = base.I32_wrap_i64(o)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa-16))))
	if ab&8 != 0 {
		goto h
	}
	if uint32(l2) <= uint32(l1) {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if O != 0 {
		goto j
	}
	f = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax-16))))
	if ay&8 != 0 {
		d = f
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if x&-4294967296 == -515396075520 {
		d = f
		goto a
	}
	P = base.I32_wrap_i64(x)
	if P == 0 {
		d = f
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(P+40)))
	if base.B2i32(y&8 == 0) == 0 {
		goto k
	}
	if y&16 == 0 {
		d = f
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if az != 0 {
		d = f
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aA != 0 {
		d = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aB != 0 {
		d = 1
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(aC != 0)
a:
	Q = d
l:
	if Q != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD-16))))
	if aE&8 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 25489056 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aI == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(R+16)))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+8))))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(uint32(k) < 25493792)|base.B2i32(25494656 <= uint32(k)) != 0 {
		goto m
	}
	S = 25494368
	if uint32(k) < uint32(S) {
		goto n
	}
	T = S
o:
	if uint32(k) < 25494080 {
		goto p
	}
	U = T
q:
	s = base.I32_div_s(k-U, int32(24))
	if base.B2i32(14 < uint32(s))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(s)%32))&1 == 0) != 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[58])))
	V = aO
s:
	aP = base.I32_div_u_s(aK-aL, V)
	W = aP
t:
	if uint32(W) < uint32(l2) {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if z&-4294967296 != -523986010112 {
		goto u
	}
	t = 0
v:
	X = 2
	Y = t + l1<<(uint(X)%32)
	n = Y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aQ == C {
		u = n
		goto x
	}
	Z = n + 4
	if uint32(Z) < uint32(Y+(l2-l1)<<(uint(X)%32)) {
		n = Z
		goto w
	}
	u = 0
x:
	if u != 0 {
		goto y
	}
	A = -1
z:
	h = A
e:
	m.StepsLeft = b
	return h
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = base.I64_extend32_s(g)
	goto g
h:
	if uint32(l2) <= uint32(l1) {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if D != 0 {
		goto B
	}
	e = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac-16))))
	if ad&8 != 0 {
		c = e
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if v&-4294967296 == -515396075520 {
		c = e
		goto b
	}
	E = base.I32_wrap_i64(v)
	if E == 0 {
		c = e
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(E+40)))
	if base.B2i32(w&8 == 0) == 0 {
		goto C
	}
	if w&16 == 0 {
		c = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ae != 0 {
		c = e
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if af != 0 {
		c = e
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ag != 0 {
		c = 1
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(ah != 0)
b:
	F = c
D:
	if F != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai-16))))
	if aj&8 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 25489056 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if an == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G+16)))
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	if base.B2i32(uint32(j) < 25493792)|base.B2i32(25494656 <= uint32(j)) != 0 {
		goto E
	}
	H = 25494368
	if uint32(j) < uint32(H) {
		goto F
	}
	I = H
G:
	if uint32(j) < 25494080 {
		goto H
	}
	J = I
I:
	p = base.I32_div_s(j-J, int32(24))
	if base.B2i32(14 < uint32(p))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(p)%32))&1 == 0) != 0 {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[58])))
	K = at
K:
	au = base.I32_div_u_s(ap-aq, K)
	L = au
L:
	if uint32(L) < uint32(l2) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	q = l1
	r = av + l1<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if C != aw {
		goto N
	}
	m.StepsLeft = b
	return base.I64_extend_i32_u(q)
B:
	L = D
	goto L
C:
	F = 1
	goto D
J:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
E:
	K = 1
	goto K
F:
	I = 25494080
	goto G
H:
	J = 25493792
	goto I
N:
	N = q + 1
	if l2 != N {
		q = N
		r = r + 4
		goto M
	}
	h = l
	goto e
j:
	W = O
	goto t
k:
	Q = 1
	goto l
r:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = 1
	goto s
n:
	T = 25494080
	goto o
p:
	U = 25493792
	goto q
u:
	t = base.I32_wrap_i64(z)
	goto v
y:
	A = base.I64_extend_i32_s((u - t) >> 2)
	goto z
}
func Fn6318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	a := m.M
	var l, g, o, v, w, x, y, z, A, h int64
	var i float64
	var B, C, aa, ab, D, e, ac, ad, E, ae, af, ag, ah, c, F, ai int32
	var aj, G, ak, al, am, an, ao, ap, aq, ar, as, j, H, I, J, p int32
	var at, K, au, L, av, q, r, aw, N, O, f, ax, ay, P, az, aA int32
	var aB, aC, d, Q, aD, aE, R, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var k, S, T, U, s, aO, V, aP, W, t, X, Y, n, aQ, Z, u int32
	l = -1
	g = *(*int64)(unsafe.Add(a, uint32(l3)))
	if 18446743536838639615 < uint64(g) {
		h = l
		goto e
	}
	if 18446743532543672320 <= uint64(g) {
		goto f
	}
	i = base.F64_reinterpret_i64(g)
	B = 0
	if base.B2i32(base.F64_ge(i, float64(-9.223372036854776e+18)) == B)|base.B2i32(9218868437227405311 < uint64(g&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(9.223372036854775e+18)) == B)|base.F64_ne(i, base.F64_trunc(i))) != 0 {
		h = l
		goto e
	}
	o = base.I64_trunc_sat_f64_s(i)
g:
	if 4294967295 < uint64(o) {
		h = l
		goto e
	}
	C = base.I32_wrap_i64(o)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa-16))))
	if ab&8 != 0 {
		goto h
	}
	if uint32(l2) <= uint32(l1) {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if O != 0 {
		goto j
	}
	f = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax-16))))
	if ay&8 != 0 {
		d = f
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if x&-4294967296 == -515396075520 {
		d = f
		goto a
	}
	P = base.I32_wrap_i64(x)
	if P == 0 {
		d = f
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(P+40)))
	if base.B2i32(y&8 == 0) == 0 {
		goto k
	}
	if y&16 == 0 {
		d = f
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if az != 0 {
		d = f
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aA != 0 {
		d = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aB != 0 {
		d = 1
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(aC != 0)
a:
	Q = d
l:
	if Q != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD-16))))
	if aE&8 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != 25489056 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aI == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(R+16)))
	aK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)+8))))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.B2i32(uint32(k) < 25493792)|base.B2i32(25494656 <= uint32(k)) != 0 {
		goto m
	}
	S = 25494368
	if uint32(k) < uint32(S) {
		goto n
	}
	T = S
o:
	if uint32(k) < 25494080 {
		goto p
	}
	U = T
q:
	s = base.I32_div_s(k-U, int32(24))
	if base.B2i32(14 < uint32(s))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(s)%32))&1 == 0) != 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[58])))
	V = aO
s:
	aP = base.I32_div_u_s(aK-aL, V)
	W = aP
t:
	if uint32(W) < uint32(l2) {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if z&-4294967296 != -523986010112 {
		goto u
	}
	t = 0
v:
	X = 2
	Y = t + l1<<(uint(X)%32)
	n = Y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aQ == C {
		u = n
		goto x
	}
	Z = n + 4
	if uint32(Z) < uint32(Y+(l2-l1)<<(uint(X)%32)) {
		n = Z
		goto w
	}
	u = 0
x:
	if u != 0 {
		goto y
	}
	A = -1
z:
	h = A
e:
	m.StepsLeft = b
	return h
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = base.I64_extend32_s(g)
	goto g
h:
	if uint32(l2) <= uint32(l1) {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if D != 0 {
		goto B
	}
	e = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac-16))))
	if ad&8 != 0 {
		c = e
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if v&-4294967296 == -515396075520 {
		c = e
		goto b
	}
	E = base.I32_wrap_i64(v)
	if E == 0 {
		c = e
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(E+40)))
	if base.B2i32(w&8 == 0) == 0 {
		goto C
	}
	if w&16 == 0 {
		c = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ae != 0 {
		c = e
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if af != 0 {
		c = e
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ag != 0 {
		c = 1
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(ah != 0)
b:
	F = c
D:
	if F != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai-16))))
	if aj&8 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am != 25489056 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if an == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G+16)))
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	j = *(*int32)(unsafe.Add(a, uint32(as)))
	if base.B2i32(uint32(j) < 25493792)|base.B2i32(25494656 <= uint32(j)) != 0 {
		goto E
	}
	H = 25494368
	if uint32(j) < uint32(H) {
		goto F
	}
	I = H
G:
	if uint32(j) < 25494080 {
		goto H
	}
	J = I
I:
	p = base.I32_div_s(j-J, int32(24))
	if base.B2i32(14 < uint32(p))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(p)%32))&1 == 0) != 0 {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[58])))
	K = at
K:
	au = base.I32_div_u_s(ap-aq, K)
	L = au
L:
	if uint32(L) < uint32(l2) {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	q = l1
	r = av + l1<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if C != aw {
		goto N
	}
	m.StepsLeft = b
	return base.I64_extend_i32_u(q)
B:
	L = D
	goto L
C:
	F = 1
	goto D
J:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
E:
	K = 1
	goto K
F:
	I = 25494080
	goto G
H:
	J = 25493792
	goto I
N:
	N = q + 1
	if l2 != N {
		q = N
		r = r + 4
		goto M
	}
	h = l
	goto e
j:
	W = O
	goto t
k:
	Q = 1
	goto l
r:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = 1
	goto s
n:
	T = 25494080
	goto o
p:
	U = 25493792
	goto q
u:
	t = base.I32_wrap_i64(z)
	goto v
y:
	A = base.I64_extend_i32_s((u - t) >> 2)
	goto z
}
func Fn6321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	b := m.StepsLeft
	a := m.M
	var h, w, ab, i, l, x, y, p, ac, z, A, B, ad, C, e int64
	var n, q, ae, af, ag, D, f, ah, ai, E, aj, ak, al, am, c, F int32
	var an, ao, G, ap, aq, ar, as, at, au, av, aw, ax, j, H, I, J int32
	var r, ay, K, az, L, aA, s, N, O, P, g, aB, aC, Q, aD, aE int32
	var aF, aG, d, R, aH, aI, S, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var k, T, U, V, t, aS, W, aT, X, u, Y, Z, o, aa, v int32
	h = -1
	if l3&-4294967296 != -493921239040 {
		e = h
		goto c
	}
	n = base.I32_wrap_i64(l3)
	q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 2 < uint32(q) {
		e = h
		goto c
	}
	if q == 0 {
		l = 0
		goto f
	}
	w = int64(*(*uint32)(unsafe.Add(a, uint32(n)+8)))
	if q == 2 {
		goto g
	}
	i = w
h:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ae&8 != 0 {
		goto i
	}
	if i < 0 {
		e = h
		goto c
	}
	l = i
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af-16))))
	if ag&8 != 0 {
		goto j
	}
	if uint32(l2) <= uint32(l1) {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if P != 0 {
		goto l
	}
	g = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB-16))))
	if aC&8 != 0 {
		d = g
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if z&-4294967296 == -515396075520 {
		d = g
		goto a
	}
	Q = base.I32_wrap_i64(z)
	if Q == 0 {
		d = g
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(Q+40)))
	if base.B2i32(A&8 == 0) == 0 {
		goto m
	}
	if A&16 == 0 {
		d = g
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aD != 0 {
		d = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aE != 0 {
		d = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aF != 0 {
		d = 1
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(aG != 0)
a:
	R = d
n:
	if R != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH-16))))
	if aI&8 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != 25489056 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aM == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S+16)))
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN)+8))))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	if base.B2i32(uint32(k) < 25493792)|base.B2i32(25494656 <= uint32(k)) != 0 {
		goto o
	}
	T = 25494368
	if uint32(k) < uint32(T) {
		goto p
	}
	U = T
q:
	if uint32(k) < 25494080 {
		goto r
	}
	V = U
s:
	t = base.I32_div_s(k-V, int32(24))
	if base.B2i32(14 < uint32(t))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(t)%32))&1 == 0) != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[58])))
	W = aS
u:
	aT = base.I32_div_u_s(aO-aP, W)
	X = aT
v:
	if uint32(X) < uint32(l2) {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if B&-4294967296 != -523986010112 {
		goto w
	}
	u = 0
x:
	Y = 3
	Z = u + l1<<(uint(Y)%32)
	o = Z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int64)(unsafe.Add(a, uint32(o)))
	if ad == l {
		v = o
		goto z
	}
	aa = o + 8
	if uint32(aa) < uint32(Z+(l2-l1)<<(uint(Y)%32)) {
		o = aa
		goto y
	}
	v = 0
z:
	if v != 0 {
		goto A
	}
	C = -1
B:
	e = C
c:
	m.StepsLeft = b
	return e
d:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	i = ab<<32 | w
	goto h
i:
	if 9223372036854775808 < uint64(i) {
		e = h
		goto c
	}
	l = 0 - i
	goto f
j:
	if uint32(l2) <= uint32(l1) {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if D != 0 {
		goto D
	}
	f = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah-16))))
	if ai&8 != 0 {
		c = f
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if x&-4294967296 == -515396075520 {
		c = f
		goto b
	}
	E = base.I32_wrap_i64(x)
	if E == 0 {
		c = f
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(E+40)))
	if base.B2i32(y&8 == 0) == 0 {
		goto E
	}
	if y&16 == 0 {
		c = f
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aj != 0 {
		c = f
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ak != 0 {
		c = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if al != 0 {
		c = 1
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(am != 0)
b:
	F = c
F:
	if F != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an-16))))
	if ao&8 == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 25489056 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if as == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(G+16)))
	au = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)+8))))
	av = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	j = *(*int32)(unsafe.Add(a, uint32(ax)))
	if base.B2i32(uint32(j) < 25493792)|base.B2i32(25494656 <= uint32(j)) != 0 {
		goto G
	}
	H = 25494368
	if uint32(j) < uint32(H) {
		goto H
	}
	I = H
I:
	if uint32(j) < 25494080 {
		goto J
	}
	J = I
K:
	r = base.I32_div_s(j-J, int32(24))
	if base.B2i32(14 < uint32(r))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(r)%32))&1 == 0) != 0 {
		goto L
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[58])))
	K = ay
M:
	az = base.I32_div_u_s(au-av, K)
	L = az
N:
	if uint32(L) < uint32(l2) {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	s = aA + l1<<3
	N = l2 - l1
	p = base.I64_extend_i32_u(l1)
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int64)(unsafe.Add(a, uint32(s)))
	if l == ac {
		goto P
	}
	O = N - 1
	if O != 0 {
		s = s + 8
		N = O
		p = p + 1
		goto O
	}
	e = h
	goto c
D:
	L = D
	goto N
E:
	F = 1
	goto F
L:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
G:
	K = 1
	goto M
H:
	I = 25494080
	goto I
J:
	J = 25493792
	goto K
P:
	m.StepsLeft = b
	return p
l:
	X = P
	goto v
m:
	R = 1
	goto n
t:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
o:
	W = 1
	goto u
p:
	U = 25494080
	goto q
r:
	V = 25493792
	goto s
w:
	u = base.I32_wrap_i64(B)
	goto x
A:
	C = base.I64_extend_i32_s((v - u) >> 3)
	goto B
}
func Fn6516(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if uint32(l1-1) < 821 {
		a = l1*12 + 25501600
	} else {
		a = 0
	}
	return a
}
func Fn6637(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, e, u, n, Q, v, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, R, w, S, i, aY, aZ, c, a0, j, T, x, U, o, V, W int32
	var X, Y, y, Z, aa, ab, a1, ac, ad, ae, af, ag, z, A, B, ah int32
	var a2, ai, aj, ak, C, D, al, a3, a4, am, an, a5, a6, p, a7, h int32
	var q, a8, E, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, f, F, r int32
	var ao, G, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ap, H, aq, k int32
	var bt, bu, d, bv, l, ar, I, as, s, at, au, av, aw, J, ax, ay int32
	var az, bw, aA, aB, aC, aD, aE, K, L, N, aF, bx, aG, aH, aI, O int32
	var P, aJ, by, bz, aK, aL, bA, bB, t, bC, aM int32
	_, _ = a7, bC
	aN = m.G0
	g = aN - 16
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if e == 0 {
		goto a
	}
	u = l0 + 116
	n = e & -1048576
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if Q == 0 {
		goto h
	}
	i = Q
i:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if aY != 1 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if u == aZ {
		goto j
	}
	c = i + 32
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a0 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = -2
	x = *(*int32)(unsafe.Add(a, uint32(g+8)))
	U = x * -480352335
	if uint32(U) <= 1 {
		goto k
	}
	o = U & T
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	W = int32(uint32(o) >> (uint(V) % 32))
	X = W << 2
	Y = j + X
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	if y == 0 {
		goto a
	}
	Z = 32 - V
	if j != 0 {
		goto m
	}
	aa = 0
n:
	ab = j + aa<<2
	if o == y&-2 {
		goto o
	}
p:
	ac = -1
	ad = int32(int64(ac<<(uint(Z)%32)) ^ int64(ac))
	ae = ad & (W + 1)
	af = j + ae<<2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		goto a
	}
	z = 2
	A = ag
	B = ae
	ah = af
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == A&-2 {
		goto r
	}
s:
	ai = (z + B) & ad
	aj = j + ai<<2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		z = z + 1
		A = ak
		B = ai
		ah = aj
		goto q
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if h == 0 {
		goto c
	}
	q = h & -1048576
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a8 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+32))
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if a9 == 0 {
		goto c
	}
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(h)>>6)&16380-192)))))
	if int32(uint32(ba)>>(uint(int32(uint32(h)>>3))%32))&1 != 0 {
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if bb == 1 {
		goto t
	}
u:
	bg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h&-4096)+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, bg, h, bi)
	a = m.M
	b = m.StepsLeft
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if f == 0 {
		goto b
	}
	F = l0 + 100
	r = f & -1048576
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if ao == 0 {
		goto v
	}
	k = ao
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if bt != 1 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if F == bu {
		goto x
	}
	d = k + 32
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bv == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = -2
	I = *(*int32)(unsafe.Add(a, uint32(g+12)))
	as = I * -480352335
	if uint32(as) <= 1 {
		goto y
	}
	s = as & ar
z:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	au = int32(uint32(s) >> (uint(at) % 32))
	av = au << 2
	aw = l + av
	J = *(*int32)(unsafe.Add(a, uint32(aw)))
	if J == 0 {
		goto b
	}
	ax = 32 - at
	if l != 0 {
		goto A
	}
	ay = 0
B:
	az = l + ay<<2
	if s == J&-2 {
		goto C
	}
D:
	aA = -1
	aB = int32(int64(aA<<(uint(ax)%32)) ^ int64(aA))
	aC = aB & (au + 1)
	aD = l + aC<<2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 0 {
		goto b
	}
	K = 2
	L = aE
	N = aC
	aF = aD
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == L&-2 {
		goto F
	}
G:
	aG = (K + N) & aB
	aH = l + aG<<2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 0 {
		K = K + 1
		L = aI
		N = aG
		aF = aH
		goto E
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM != l0+20 {
		goto H
	}
I:
	m.G0 = g + 16
	m.StepsLeft = b
	return l0
h:
	v = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aO == 0 {
		goto a
	}
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(aP)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		w = e
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aQ == 1 {
		goto J
	}
K:
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, aV, e, aX)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if R == 0 {
		goto a
	}
	w = R
d:
	S = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if S == 0 {
		goto a
	}
	i = S
	goto i
J:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+68))
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT+172)))
	if aS != aU {
		w = e
		goto d
	}
	goto K
j:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 0
	goto a
k:
	o = T
	goto l
m:
	aa = int32(1) << (uint(Z) % 32)
	goto n
e:
	if uint32(C) < 2 {
		goto a
	}
	if C&1 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = 1
	an = a4 - am
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 != 0 {
		goto N
	}
	p = 0
O:
	if base.B2i32(uint32(p) < 5)|base.B2i32(uint32(int32(uint32(p)>>2)) < uint32(an)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a7 = Fn1135(m, c, int32(uint32(p)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(X+ab)))
	if a1 == x {
		C = y
		D = Y
		goto e
	}
	goto p
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(ab+B<<2)))
	if a2 == x {
		C = A
		D = ah
		goto e
	}
	goto s
L:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3 + al
	goto M
N:
	p = am << (uint(32-a5) % 32)
	goto O
t:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+68))
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be+172)))
	if bd != bf {
		goto c
	}
	goto u
v:
	G = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+8))))
	if bj == 0 {
		goto b
	}
	bk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bk)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		H = f
		goto f
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if bl == 1 {
		goto P
	}
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(br<<2)+uint32(_consts[19])))
	m.StepsLeft = b - 1
	Fn3508(m, bq, f, bs)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if ap == 0 {
		goto b
	}
	H = ap
f:
	aq = *(*int32)(unsafe.Add(a, uint32(H&-1048576)))
	if aq == 0 {
		goto b
	}
	k = aq
	goto w
P:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+68))
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo+172)))
	if bn != bp {
		H = f
		goto f
	}
	goto Q
x:
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = 0
	goto b
y:
	s = ar
	goto z
A:
	ay = int32(1) << (uint(ax) % 32)
	goto B
g:
	if uint32(O) < 2 {
		goto b
	}
	if O&1 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
S:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = 1
	aL = bz - aK
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bB != 0 {
		goto T
	}
	t = 0
U:
	if base.B2i32(uint32(t) < 5)|base.B2i32(uint32(int32(uint32(t)>>2)) < uint32(aL)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bC = Fn1135(m, d, int32(uint32(t)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
C:
	bw = *(*int32)(unsafe.Add(a, uint32(av+az)))
	if bw == I {
		O = J
		P = aw
		goto g
	}
	goto D
F:
	bx = *(*int32)(unsafe.Add(a, uint32(az+N<<2)))
	if bx == I {
		O = L
		P = aF
		goto g
	}
	goto G
R:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = by + aJ
	goto S
T:
	t = aK << (uint(32-bA) % 32)
	goto U
H:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto I
}
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, c, j, Z, aa, ab, aO, k, aP, ac, E, aQ, f, F, ad, ae int32
	var aR, G, aS, af, q, aT, g, ag, r, H, I, ah, aU, ai, aj, s int32
	var ak, al, t, aV, am, aW, aX, u, an, ao, aY, ap, aZ, J, a0, aq int32
	var v, a1, h, a2, l, w, ar, e, i, n, as, K, at, au, av, aw int32
	var L, ax, ay, x, o, az, y, aA, aB, z, a3, aC, a4, a5, A, aD int32
	var aE, a6, aF, aG, p, aH, d, N, aI, O, P, Q, B, aJ, R, S int32
	var T, aK, U, V, W, C, aL, X, Y, aM, a7, a8, a9, ba int32
	var D, bb, bc int64
	aN = m.G0
	c = aN - 96
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = j & 7
	if Z == 0 {
		goto h
	}
	aa = 1
	if j&aa != 0 {
		D = base.I64_extend_i32_u(int32(uint32(j)>>(uint(aa)%32))) | -541165879296
		goto a
	}
	if Z != 4 {
		D = -523986010112
		goto a
	}
	D = base.I64_extend_i32_u(j&-8) | -485331304448
a:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = D
	ab = 52
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + ab
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aO
	m.StepsLeft = b - 1
	k = Fn6046(m, l0, c+72)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + ab
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aP
	if k == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if ac&16 == 0 {
		goto i
	}
	f = k
	F = ac
j:
	ad = f + 8
	ae = F & 64
	if F&1024 != 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ae != 0 {
		goto l
	}
	J = aZ
m:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = J
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = J + a0<<1
	aq = c + 92
	v = c + 84
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	w = a2 - l
	if 2 <= uint32(w) {
		goto n
	}
	y = 0
o:
	aA = y + 1
	m.StepsLeft = b - 1
	aB = Fn1061(m, aA)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto p
	}
	A = aB
	aD = w
q:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = int32(uint32(aD) >> 1)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	if l != 0 {
		goto r
	}
	aE = 2
s:
	m.StepsLeft = b - 1
	Fn324(m, aE, h+12, A, h+8)
	a = m.M
	b = m.StepsLeft
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(A+y))) = uint8(a6)
	aF = A
t:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aF
	m.G0 = h + 16
	aG = aq
u:
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	if p == 0 {
		goto b
	}
	if l2 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	d = Fn6416(m, l0, l2, l1, 25355324)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if base.B2i32(N == 0)|base.B2i32(N != aI) != 0 {
		R = N
		S = aI
		goto e
	}
	O = d + 1
	P = 8529441
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if B == 0 {
		R = B
		S = Q
		goto e
	}
	aJ = 1
	if B == Q {
		O = O + aJ
		P = P + aJ
		goto w
	}
	R = B
	S = Q
e:
	if R-S != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	m.StepsLeft = b - 1
	Fn11038(m, l0, 20, c+16, 3)
	a = m.M
	b = m.StepsLeft
z:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	m.G0 = c + 96
	m.StepsLeft = b
	return
h:
	D = base.I64_extend_i32_u(j) | -489626271744
	goto a
i:
	m.StepsLeft = b - 1
	E = Fn5955(m, k, l0)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	f = E
	F = aQ
	goto j
k:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ae != 0 {
		goto A
	}
	G = aR
B:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = G
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = G + aS
	af = c + 92
	q = c + 84
	aT = m.G0
	g = aT - 16
	m.G0 = g
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	H = ag - r
	if H != 0 {
		goto C
	}
	s = 0
D:
	ak = s + 1
	m.StepsLeft = b - 1
	al = Fn1061(m, ak)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto E
	}
	u = al
	an = H
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	if r != 0 {
		goto G
	}
	ao = 1
H:
	m.StepsLeft = b - 1
	Fn317(m, ao, g+12, u, g+8)
	a = m.M
	b = m.StepsLeft
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(u+s))) = uint8(aY)
	ap = u
I:
	*(*int32)(unsafe.Add(a, uint32(af))) = ap
	m.G0 = g + 16
	aG = af
	goto u
A:
	G = ad
	goto B
C:
	I = r
	ah = H
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ai = ah + int32(uint32(aU)>>7)
	aj = I + 1
	if uint32(aj) < uint32(ag) {
		I = aj
		ah = ai
		goto J
	}
	s = ai
	goto D
E:
	t = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	am = Fn5610(m, aV, t, ak, t, l0)
	a = m.M
	b = m.StepsLeft
	if am == t {
		ap = t
		goto I
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	u = am
	an = aW - aX
	goto F
G:
	ao = r
	goto H
l:
	J = ad
	goto m
n:
	ar = l + w&-2
	e = l
	i = int32(uint32(w) >> 1)
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(n) < 128 {
		x = e
		o = i
		goto c
	}
	if n&63488 != 55296 {
		goto L
	}
	as = 56320
	if n&as != as {
		goto M
	}
N:
	x = e
	o = i + 2
c:
	az = x + 2
	if uint32(az) < uint32(ar) {
		e = az
		i = o
		goto K
	}
	y = o
	goto o
O:
	x = e
	o = i + 2
	goto c
f:
	L = int32(uint32(av) >> 11)
	ax = au
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = ax + 1
	if L != 0 {
		L = int32(uint32(L) >> 5)
		ax = ay
		goto P
	}
	x = aw
	o = ay
	goto c
L:
	au = i
	av = n
	aw = e
	goto f
Q:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if at&64512 != 56320 {
		goto O
	}
	au = i - 1
	av = n<<10 + at - 56613888
	aw = K
	goto f
M:
	K = e + 2
	if K != ar {
		goto Q
	}
	goto N
p:
	z = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	aC = Fn5610(m, a3, z, aA, z, l0)
	a = m.M
	b = m.StepsLeft
	if aC == z {
		aF = z
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	A = aC
	aD = a4 - a5
	goto q
r:
	aE = l
	goto s
v:
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if bb<<32 == -532575944704 {
		goto R
	}
	aH = 8529440
S:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	m.StepsLeft = b - 1
	Fn11038(m, l0, 20, c, 3)
	a = m.M
	b = m.StepsLeft
	goto d
R:
	aH = 8480040
	goto S
T:
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	if bc<<32 == -532575944704 {
		goto U
	}
	aM = 8529440
V:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aM
	m.StepsLeft = b - 1
	Fn11038(m, l0, 21, c+32, 3)
	a = m.M
	b = m.StepsLeft
	goto z
x:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if base.B2i32(T == 0)|base.B2i32(T != aK) != 0 {
		X = T
		Y = aK
		goto g
	}
	U = d + 1
	V = 8480041
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if C == 0 {
		X = C
		Y = W
		goto g
	}
	aL = 1
	if C == W {
		U = U + aL
		V = V + aL
		goto W
	}
	X = C
	Y = W
g:
	if X-Y != 0 {
		goto T
	}
	goto y
U:
	aM = 8480040
	goto V
}
func Fn6748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var y, b, g, z, e, c, A, B, q, C, D, r, E, F, f, s int32
	var G, h, H, i, t, j, I, k, u, v, J, K, l, L, n, w int32
	var N, o, O, p, x, P, Q int32
	var R int64
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = b + 20
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	if l2 == 1 {
		f = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+832)))
	if A&1 != 0 {
		f = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+962)))
	if B&1 != 0 {
		f = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if q != 0 {
		goto b
	}
c:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+956)))
	if 50 < uint32(r) {
		goto d
	}
	E = r + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+956)) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	f = F
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	m.StepsLeft = d - 1
	G = Fn6538(m, l0, b+16)
	a = m.M
	d = m.StepsLeft
	if G == s {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v != 0 {
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(J))) = K
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 2
	l = l0 + 1104
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if l == L {
		goto i
	}
j:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = R
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = l0 + 1128
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if o == O {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = N
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	m.G0 = b + 32
	m.StepsLeft = d
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)+568))
	if q == D {
		f = e
		goto a
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	h = l0 + 1104
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if h == H {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	j = l0 + 1128
	I = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if j == I {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto f
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = i + 3936
	t = *(*int32)(unsafe.Add(a, uint32(i)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = t
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+3940)) = h
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = k + 3816
	u = *(*int32)(unsafe.Add(a, uint32(k)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = u
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+3820)) = j
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = n + 3936
	w = *(*int32)(unsafe.Add(a, uint32(n)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = w
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+3940)) = l
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = p + 3816
	x = *(*int32)(unsafe.Add(a, uint32(p)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = x
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+3820)) = o
	goto l
}
func Fn6856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, e, b, P, x, Q, y, R, z, p, S, T, U, V, A, B int32
	var C, W, i, X, D, E, f, F, Y, Z, aa, ab, ac, ad, j, ae int32
	var af, ag, ah, q, ai, aj, ak, al, am, an, d, k, G, H, ao, ap int32
	var l, r, I, s, aq, g, t, J, K, ar, u, as, L, at, v, au int32
	var N, O, av, n, aw, ax, ay, az, aA, o, aB, aC, aD, aE, aF, aG int32
	var h int64
	w = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	x = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + -24
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	y = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = e + -36
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+6)))
	if V&2 != 0 {
		o = p
		goto a
	}
	A = e + -48
	B = e + -16
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = 0
	m.StepsLeft = c - 1
	W = Fn6853(m, l0, A, B, e+-28, e+-44)
	a = m.M
	c = m.StepsLeft
	if W == C {
		o = C
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if X == 0 {
		goto g
	}
	q = i
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ai != q {
		o = q
		goto a
	}
	m.StepsLeft = c - 1
	aj = Fn6857(m, l0, A, B, e+-44, e+-57)
	a = m.M
	c = m.StepsLeft
	if aj != 0 {
		goto i
	}
j:
	o = 0
a:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	m.G0 = b - -64
	m.StepsLeft = c
	return o
g:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	F = 0
	if base.B2i32(base.B2i32(f == 25511560)|base.B2i32(f == 25511672)|(base.B2i32(f == 25511648)|base.B2i32(f == 25511608))|(base.B2i32(f == 25511536)|base.B2i32(f == 25511512)|(base.B2i32(f == 25511488)|base.B2i32(f == 25511584))) == F)&base.B2i32(f != 25511464) == F {
		goto k
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if Z&48 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aa != 25500332 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i+24)))
	j = ab
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+6)))
	if ah&2 == 0 {
		goto f
	}
	q = j
	goto h
k:
	Y = *(*int32)(unsafe.Add(a, uint32(i+16)))
	j = Y
	goto d
c:
	ac = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	j = ad
	goto d
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = aA
	goto a
i:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ak != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = m.G0
	d = an - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	G = k & 7
	if G == 0 {
		goto m
	}
	H = 1
	if k&H != 0 {
		h = base.I64_extend_i32_u(int32(uint32(k)>>(uint(H)%32))) | -541165879296
		goto b
	}
	if G != 4 {
		h = -523986010112
		goto b
	}
	h = base.I64_extend_i32_u(k&-8) | -485331304448
b:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	if h&-4294967296 == -489626271744 {
		l = base.I32_wrap_i64(h)
		goto n
	}
	m.StepsLeft = c - 1
	ap = Fn5996(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	l = ap
n:
	r = 0
	if l == r {
		n = r
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if I&16 == 0 {
		goto o
	}
	g = l
	t = I
p:
	J = g + 8
	K = t & 64
	if t&1024 != 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if K != 0 {
		goto r
	}
	v = at
s:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v + au<<1
	N = d + 28
	m.StepsLeft = c - 1
	Fn6418(m, N, l0, d+20)
	a = m.M
	c = m.StepsLeft
	O = N
t:
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	n = av
e:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	m.G0 = d + 32
	if n != 0 {
		goto u
	}
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	goto j
m:
	h = base.I64_extend_i32_u(k) | -489626271744
	goto b
o:
	m.StepsLeft = c - 1
	s = Fn5955(m, l, l0)
	a = m.M
	c = m.StepsLeft
	if s == 0 {
		n = r
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	g = s
	t = aq
	goto p
q:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if K != 0 {
		goto w
	}
	u = ar
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u + as
	L = d + 28
	m.StepsLeft = c - 1
	Fn6424(m, L, l0, d+20)
	a = m.M
	c = m.StepsLeft
	O = L
	goto t
w:
	u = J
	goto x
r:
	v = J
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	m.StepsLeft = c - 1
	Fn11038(m, l0, 100, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, n)
	a = m.M
	c = m.StepsLeft
	goto v
}
func Fn6969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, c, a6, a7, o, p, q, e, Z, a8, a9, ba, z, bb, aa, ab int32
	var ac, bc, A, bd, ad, be, bf, ae, bg, B, af, bh, ag, bi, C, bj int32
	var bk, D, bl, ah, ai, bm, bn, aj, bo, E, ak, bp, al, bq, br, bs int32
	var F, am, an, r, s, t, f, ao, bt, bu, bv, G, bw, ap, aq, ar int32
	var bx, H, by, as, bz, bA, at, bB, I, au, bC, av, bD, J, bE, bF int32
	var K, bG, aw, ax, bH, bI, ay, bJ, L, az, bK, u, v, w, g, aA int32
	var bL, bM, bN, N, bO, aB, aC, aD, bP, O, bQ, aE, bR, bS, aF, bT int32
	var P, aG, bU, aH, bV, Q, bW, bX, R, bY, aI, aJ, bZ, b0, aK, b1 int32
	var S, aL, b2, b3, b4, b5, aM, b6, aN, T, b7, aO, U, aP, b8, b9 int32
	var ca, i, cb, cc, cd, aQ, aR, aS, ce, cf, cg, ch, ci, cj, ck, cl int32
	var aT, cm, cn, d, V, W, co, aU, aV, cp, cq, aW, cr, cs, ct, cu int32
	var cv, cw, cx, x, cy, cz, j, aX, aY, aZ, cA, h, cB, cC, a0, X int32
	var a1, cD int32
	var k, a2, l, a3, n, a4, cE, y, cF, Y, cG int64
	_ = cC
	a5 = m.G0
	c = a5 - 48
	m.G0 = c
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+968))
	if a7&-2 != 2 {
		goto h
	}
i:
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aM = *(*int32)(unsafe.Add(a, uint32(b5)))
	if base.B2i32(aM != 25377408)&base.B2i32(aM != 25380976) != 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[61])))
	if aN == 0 {
		goto k
	}
	aP = 1
	m.StepsLeft = b - 1
	b8 = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		j = aP
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= b9 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == 25377408 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 12
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cl
	aT = c + 40
	cm = 8637704
	cn = m.G0
	d = cn - 96
	m.G0 = d
	V = 1
	W = *(*int32)(unsafe.Add(a, uint32(aT)))
	y = *(*int64)(unsafe.Add(a, uint32(W+16)))
	if base.I32_wrap_i64(y)&V != 0 {
		x = V
		goto e
	}
	if base.B2i32(y&8 == 0) == 0 {
		goto n
	}
	aU = 32
	cF = *(*int64)(unsafe.Add(a, uint32(W+aU)))
	aV = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cF
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cp
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	Y = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 60
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0 + 56
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cq
	cG = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = cG
	m.StepsLeft = b - 1
	cr = Fn5157(m, l0, d+aU, 8637704, d+40, d+16, aW)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	x = cr
e:
	m.G0 = d + 96
	cy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	j = x
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return j
j:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8622049
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	aZ = 0
	cA = m.G0
	h = cA - 32
	m.G0 = h
	cB = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[62])), base.Ui32(aZ), base.Ui32(aY)))
	if cB == aZ {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	o = c + 32
	p = 0
	q = m.G0
	e = q + -64
	m.G0 = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	a2 = int64(uint64(k+498216206336) >> 32)
	if 3 < uint64(a2) {
		goto a
	}
	switch base.I32_wrap_i64(a2) - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	Z = base.I32_wrap_i64(k)
	if Z == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ba)))
	if z == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(bb)+88))
	if aa != 0 {
		goto s
	}
	ac = 0
t:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	m.StepsLeft = b - 1
	bc = Fn10873(m, 8532912, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bc
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	F = *(*int32)(unsafe.Add(a, uint32(bs)))
	if F == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if am == 0 {
		aX = 0
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if F != an {
		aX = an
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	r = c + 20
	s = 2
	t = m.G0
	f = t + -64
	m.G0 = f
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	a3 = int64(uint64(l+498216206336) >> 32)
	if 3 < uint64(a3) {
		goto b
	}
	switch base.I32_wrap_i64(a3) - 1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	ao = base.I32_wrap_i64(l)
	if ao == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	G = *(*int32)(unsafe.Add(a, uint32(bv)))
	if G == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+88))
	if ap != 0 {
		goto y
	}
	ar = 0
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	m.StepsLeft = b - 1
	bx = Fn10873(m, 8532912, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bx
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = E
	m.StepsLeft = b - 1
	bp = Fn10873(m, 8532962, q+-16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bp
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8617676
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e - -64
	goto u
p:
	ah = base.I32_wrap_i64(k)
	ai = ah & -1048576
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bm == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ah-8)))
	aj = bn & -4
D:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	if E == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != E {
		goto A
	}
	goto a
r:
	ag = base.I32_wrap_i64(k)
	bi = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bi != -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(ag&-1048576)+32))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if bj == 1 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(bk)+84))
	if base.B2i32(D == 0)|base.B2i32(D == C) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	m.StepsLeft = b - 1
	bl = Fn10873(m, 8532962, q+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bl
	base.Wasm_trap_unreachable()
	for {
	}
q:
	A = base.I32_wrap_i64(k)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bd&8 != 0 {
		goto a
	}
	ad = A & -1048576
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A-8)))
	ae = bf & -4
F:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	if B == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == B {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	m.StepsLeft = b - 1
	bh = Fn10873(m, 8532962, q+-48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bh
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if z == ab {
		goto a
	}
	ac = ab
	goto t
E:
	ae = ad + 32
	goto F
C:
	aj = ai + 32
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	u = c + 16
	v = 3
	w = m.G0
	g = w + -64
	m.G0 = g
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	a4 = int64(uint64(n+498216206336) >> 32)
	if 3 < uint64(a4) {
		goto c
	}
	switch base.I32_wrap_i64(a4) - 1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	aA = base.I32_wrap_i64(n)
	if aA == 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aA)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	N = *(*int32)(unsafe.Add(a, uint32(bN)))
	if N == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(bO)+88))
	if aB != 0 {
		goto K
	}
	aD = 0
L:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	m.StepsLeft = b - 1
	bP = Fn10873(m, 8532912, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bP
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = L
	m.StepsLeft = b - 1
	bK = Fn10873(m, 8532962, t+-16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bK
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8617676
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f - -64
	goto G
v:
	aw = base.I32_wrap_i64(l)
	ax = aw & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bH == 0 {
		goto O
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aw-8)))
	ay = bI & -4
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	if L == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != L {
		goto M
	}
	goto b
x:
	av = base.I32_wrap_i64(l)
	bD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bD != -1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(av&-1048576)+32))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if bE == 1 {
		goto N
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	if base.B2i32(K == 0)|base.B2i32(K == J) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = K
	m.StepsLeft = b - 1
	bG = Fn10873(m, 8532962, t+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bG
	base.Wasm_trap_unreachable()
	for {
	}
w:
	H = base.I32_wrap_i64(l)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if by&8 != 0 {
		goto b
	}
	as = H & -1048576
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	if bz == 0 {
		goto Q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H-8)))
	at = bA & -4
R:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	I = *(*int32)(unsafe.Add(a, uint32(bB)+84))
	if I == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == I {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	m.StepsLeft = b - 1
	bC = Fn10873(m, 8532962, t+-48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bC
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if G == aq {
		goto b
	}
	ar = aq
	goto z
Q:
	at = as + 32
	goto R
O:
	ay = ax + 32
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = S
	m.StepsLeft = b - 1
	b2 = Fn10873(m, 8532962, w+-16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = b2
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8617676
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g - -64
	goto i
H:
	aI = base.I32_wrap_i64(n)
	aJ = aI & -1048576
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bZ == 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aI-8)))
	aK = b0 & -4
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(b1)+84))
	if S == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL != S {
		goto S
	}
	goto c
J:
	aH = base.I32_wrap_i64(n)
	bV = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if bV != -1 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aH&-1048576)+32))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if bW == 1 {
		goto T
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	R = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if base.B2i32(R == 0)|base.B2i32(R == Q) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = R
	m.StepsLeft = b - 1
	bY = Fn10873(m, 8532962, w+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bY
	base.Wasm_trap_unreachable()
	for {
	}
I:
	O = base.I32_wrap_i64(n)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bQ&8 != 0 {
		goto c
	}
	aE = O & -1048576
	bR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bR == 0 {
		goto W
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O-8)))
	aF = bS & -4
X:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(bT)+84))
	if P == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == P {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	m.StepsLeft = b - 1
	bU = Fn10873(m, 8532962, w+-48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = bU
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if N == aC {
		goto c
	}
	aD = aC
	goto L
W:
	aF = aE + 32
	goto X
U:
	aK = aJ + 32
	goto V
k:
	T = 0
	b7 = m.G0
	aO = 16
	U = b7 - aO
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = T
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8424209, 1, T)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + aO
	j = T
	goto d
l:
	m.StepsLeft = b - 1
	ca = Fn6953(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	j = ca
	goto d
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	aR = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	aS = i + 32
	ce = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ce != 0 {
		*(*int64)(unsafe.Add(a, uint32(aS))) = -541165879296
		cE = *(*int64)(unsafe.Add(a, uint32(i+48)))
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = cE
		cf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 32
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = cf
		m.StepsLeft = b - 1
		cg = Fn1743(m, i, l0, c+40, 8637704)
		a = m.M
		b = m.StepsLeft
		ch = *(*int32)(unsafe.Add(a, uint32(c)+32))
		ci = *(*int32)(unsafe.Add(a, uint32(c)+36))
		*(*int32)(unsafe.Add(a, uint32(ch))) = ci
		cj = *(*int32)(unsafe.Add(a, uint32(c)+20))
		ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
		*(*int32)(unsafe.Add(a, uint32(cj))) = ck
		j = cg
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	j = aP
	goto d
n:
	if y&16 != 0 {
		x = V
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(W+16))) = y&4294967278 | -541165879280
	m.StepsLeft = b - 1
	co = Fn1950(m, l0, aT, cm, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	x = co
	goto e
Y:
	*(*int32)(unsafe.Add(a, _consts[18])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 1024
	m.StepsLeft = b - 1
	cC = Fn10906(m, h+16, 8532912, c)
	a = m.M
	b = m.StepsLeft
	a0 = 1023
	X = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(a0) <= uint32(X) {
		goto aa
	}
	a1 = X
ab:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[63]))) = uint8(cD)
	if 1024 <= uint32(X) {
		goto Z
	}
	m.G0 = h + 32
	goto Y
aa:
	a1 = a0
	goto ab
}
func Fn7067(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, o, v, w, P, Q, j, k, p, x, c, h, i, y, l int32
	var f, d, z, q, A, R, S, B, C, T, D, U, n, g, e, E int32
	var r, F, V, W, G, H, X, I, J, K, Y, L, s int32
	var Z, aa, ab, ac, ad, N, ae, af, ag, ah, ai, O int64
	t = 0
	if l1 != 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == l0+16 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto f
	}
	if 22369621 < uint32(k) {
		goto g
	}
	p = 1
	x = k * 96
	c = j
	h = k<<(uint(p)%32) | base.B2i32(47 < uint32(p<<(uint(0-base.I32_clz(x-p))%32)-x))
a:
	m.StepsLeft = b - 1
	i = Fn1061(m, h*48)
	a = m.M
	b = m.StepsLeft
	if l0+16 == c {
		goto h
	}
	if i == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U == 0 {
		goto j
	}
	n = t
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = n + i
	e = c + n
	ae = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g))) = af
	E = 24
	r = e + E
	ag = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g+E))) = ag
	F = 16
	ah = *(*int64)(unsafe.Add(a, uint32(e+F)))
	*(*int64)(unsafe.Add(a, uint32(g+F))) = ah
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if V != 0 {
		goto l
	}
m:
	G = 32
	ai = *(*int64)(unsafe.Add(a, uint32(e+G)))
	*(*int64)(unsafe.Add(a, uint32(g+G))) = ai
	H = 40
	O = *(*int64)(unsafe.Add(a, uint32(e+H)))
	*(*int64)(unsafe.Add(a, uint32(g+H))) = O
	if base.B2i32(O&1095216660480 == 0) == 0 {
		goto n
	}
o:
	I = 48
	J = n + I
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c+J) < uint32(K+Y*I) {
		n = J
		goto k
	}
	L = K
p:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	s = 1
c:
	m.StepsLeft = b
	return s
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = u + l1
	if base.B2i32(uint32(o) < uint32(u))|base.B2i32(22369621 < uint32(o)) != 0 {
		s = 0
		goto c
	}
	v = 0
	w = (v - base.I32_clz(o*48-1)) & 31
	if uint32(w) < 6 {
		s = v
		goto c
	}
	P = base.I32_div_u_s(int32(1)<<(uint(w)%32), int32(48))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Q
	h = P
	goto a
e:
	c = j
	h = 2
	goto a
f:
	c = j
	h = 1
	goto a
g:
	m.StepsLeft = b
	return 0
h:
	if i == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		goto b
	}
	l = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = l + i
	d = c + l
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aa
	z = 24
	q = d + z
	ab = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f+z))) = ab
	A = 16
	ac = *(*int64)(unsafe.Add(a, uint32(d+A)))
	*(*int64)(unsafe.Add(a, uint32(f+A))) = ac
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R != 0 {
		goto s
	}
t:
	B = 32
	ad = *(*int64)(unsafe.Add(a, uint32(d+B)))
	*(*int64)(unsafe.Add(a, uint32(f+B))) = ad
	C = 40
	N = *(*int64)(unsafe.Add(a, uint32(d+C)))
	*(*int64)(unsafe.Add(a, uint32(f+C))) = N
	if base.B2i32(N&1095216660480 == 0) == 0 {
		goto u
	}
v:
	D = l + 48
	if uint32(c+D) < uint32(c+y*48) {
		l = D
		goto r
	}
	goto b
q:
	m.StepsLeft = b
	return 0
s:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(S)
	goto t
u:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d+44))) = uint8(T)
	goto v
i:
	m.StepsLeft = b
	return 0
j:
	L = c
	goto p
l:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(W)
	goto m
n:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(e+44))) = uint8(X)
	goto o
}
func Fn7071(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, X, w, f, Y, x, h, i, y, Z, z, A, B, C, j, D int32
	var k, E, F, aa, l, n, G, o, d, ab, H, ac, I, p, ad, c int32
	var J, ae, af, ag, K, ah, q, L, N, ai, O, aj, r, P, s, Q int32
	var g, ak, R, S, al, t, T, u, U, am, an, V, e, W, ao, ap int32
	var aq, ar int32
	_ = ar
	v = *(*int32)(unsafe.Add(b, uint32(l0)+304))
	if v != 16 {
		m.StepsLeft = a - 1
		Fn1062(m, v)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+296)))
	if X == 0 {
	} else {
		w = *(*int32)(unsafe.Add(b, uint32(l0)+272))
		if w == 0 {
		} else {
			m.StepsLeft = a - 1
			Fn1062(m, w)
			b = m.M
			a = m.StepsLeft
		}
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+232))
	if f != 0 {
		Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+224)))
		x = int32(1) << (uint(32-Y) % 32)
		h = f
		i = x<<2 + f + 4
		y = x
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			Z = *(*int32)(unsafe.Add(b, uint32(h)))
			if uint32(Z) < 2 {
			} else {
				z = *(*int32)(unsafe.Add(b, uint32(i)))
				if z == 8 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, z)
					b = m.M
					a = m.StepsLeft
				}
			}
			A = y - 1
			if A != 0 {
				h = h + 4
				i = i + 16
				y = A
				continue
			}
			break
			break
		}
		m.StepsLeft = a - 1
		Fn1062(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	if B != l0+192 {
		m.StepsLeft = a - 1
		Fn1062(m, B)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+160))
	if C != 8 {
		m.StepsLeft = a - 1
		Fn1062(m, C)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	if D != 0 {
		k = j
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			E = *(*int32)(unsafe.Add(b, uint32(k+12)))
			if E != 1 {
				m.StepsLeft = a - 1
				Fn1062(m, E)
				b = m.M
				a = m.StepsLeft
			} else {
			}
			F = k + 72
			if uint32(F) < uint32(j+D*72) {
				k = F
				continue
			}
			break
			break
		}
		aa = *(*int32)(unsafe.Add(b, uint32(l0)+140))
		l = aa
	} else {
		l = j
	}
	if l != 72 {
		m.StepsLeft = a - 1
		Fn1062(m, l)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	G = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if G != 0 {
		o = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			d = *(*int32)(unsafe.Add(b, uint32(o+4)))
			if d != 0 {
				ab = 0
				H = 1
				ac = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(d))), base.Ui32(H)))
				if ac == H {
					I = *(*int32)(unsafe.Add(b, uint32(d)+8))
					if I != d+20 {
						m.StepsLeft = a - 1
						Fn1062(m, I)
						b = m.M
						a = m.StepsLeft
					} else {
					}
					p = *(*int32)(unsafe.Add(b, uint32(d)+4))
					if p == 0 {
					} else {
						ad = *(*int32)(unsafe.Add(b, uint32(p)))
						c = p - ad
						J = 1
						ae = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(c))), base.Ui32(J)))
						if ae != J {
						} else {
							af = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
							if af == 1 {
								ag = 0
								*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(ag)
								m.StepsLeft = a - 1
								Fn3820(m, c)
								b = m.M
								a = m.StepsLeft
							} else {
							}
							K = *(*int32)(unsafe.Add(b, uint32(c)+12))
							if K != 0 {
								m.StepsLeft = a - 1
								Fn1062(m, K)
								b = m.M
								a = m.StepsLeft
								*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
							} else {
							}
							ah = *(*int32)(unsafe.Add(b, uint32(c)+8))
							if ah != 0 {
								q = c + 16
								L = ab
								for {
									a--
									if a < 0 {
										a = base.StepsOut(m, a)
									}
									m.StepsLeft = a - 1
									Fn3821(m, q)
									b = m.M
									a = m.StepsLeft
									N = L + 1
									ai = *(*int32)(unsafe.Add(b, uint32(c)+8))
									if uint32(N) < uint32(ai) {
										q = q + 312
										L = N
										continue
									}
									break
									break
								}
							} else {
							}
							m.StepsLeft = a - 1
							Fn1062(m, c)
							b = m.M
							a = m.StepsLeft
						}
					}
					m.StepsLeft = a - 1
					Fn1062(m, d)
					b = m.M
					a = m.StepsLeft
				} else {
				}
			} else {
			}
			O = o + 12
			if uint32(O) < uint32(n+G*12) {
				o = O
				continue
			}
			break
			break
		}
		aj = *(*int32)(unsafe.Add(b, uint32(l0)+128))
		r = aj
	} else {
		r = n
	}
	if r != 12 {
		m.StepsLeft = a - 1
		Fn1062(m, r)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if P != l0+80 {
		m.StepsLeft = a - 1
		Fn1062(m, P)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if Q != 0 {
		g = s
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			ak = int32(*(*uint8)(unsafe.Add(b, uint32(g+104))))
			if ak == 0 {
			} else {
				R = *(*int32)(unsafe.Add(b, uint32(g+60)))
				if R == 1 {
				} else {
					m.StepsLeft = a - 1
					Fn1062(m, R)
					b = m.M
					a = m.StepsLeft
				}
			}
			S = g + 112
			if uint32(S) < uint32(s+Q*112) {
				g = S
				continue
			}
			break
			break
		}
		al = *(*int32)(unsafe.Add(b, uint32(l0)+48))
		t = al
	} else {
		t = s
	}
	if t != 112 {
		m.StepsLeft = a - 1
		Fn1062(m, t)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if T != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, T)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if u == 0 {
	} else {
		U = 1
		am = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(u))), base.Ui32(U)))
		if am != U {
		} else {
			m.StepsLeft = a - 1
			an = Fn7358(m, u)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn1062(m, an)
			b = m.M
			a = m.StepsLeft
		}
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if V != 4 {
		m.StepsLeft = a - 1
		Fn1062(m, V)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
	} else {
		W = 1
		ao = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(b, uint32(e)+4)), base.Ui32(W)))
		if ao != W {
		} else {
			ap = *(*int32)(unsafe.Add(b, uint32(e)))
			aq = *(*int32)(unsafe.Add(b, uint32(ap)))
			m.StepsLeft = a - 1
			ar = m.T0[aq].(func(*base.Module, int32) int32)(m, e)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn1062(m, e)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return l0
}
func Fn7157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, g, c, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, I, J, K, i, j, k, h, Z, r, L, aa, N, ab, ac, d int32
	var l, O, ad, ae, af, P, ag, ah, ai, Q, aj, n, s, R, ak, S int32
	var t, al, am, o, T, an, ao, ap, U, aq, V, W, ar, as, at, X int32
	var u, au, av, p, aw, Y, ax, q, ay int32
	f = 8400648
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g == c {
		d = f
		goto a
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	w = c + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	x = v & 255
	if 0 <= v {
		goto c
	}
	if g == w {
		d = f
		goto a
	}
	y = x & 127
	z = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	A = c + 2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	B = z & 255
	if 0 <= z {
		goto d
	}
	if g == A {
		d = f
		goto a
	}
	C = B<<7&16256 | y
	D = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	E = c + 3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	F = D & 255
	if 0 <= D {
		goto e
	}
	if g == E {
		d = f
		goto a
	}
	G = F<<14&2080768 | C
	H = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	I = c + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	J = H & 255
	if 0 <= H {
		goto f
	}
	if g == I {
		d = f
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + 5
	if 15 < uint32(K) {
		d = f
		goto a
	}
	h = J<<21&266338304 | K<<28 | G
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	L = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(L) <= uint32(h) {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+20))
	N = 2
	ab = *(*int32)(unsafe.Add(a, uint32(aa+h<<(uint(N)%32))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+15)))
	if ac == N {
		n = h
		s = L
		R = r
		goto i
	}
	d = 8507591
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if O != 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	P = ad + ae - af
k:
	m.StepsLeft = b - 1
	ag = Fn7050(m, l, P, d)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	n = ah
	s = aj
	R = Q
i:
	if uint32(n) < uint32(s) {
		goto m
	}
	av = m.G0
	p = av - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	m.StepsLeft = b - 1
	aw = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = aw
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = int32(int64(j<<(uint(i)%32)) | int64(k))
	goto g
c:
	i = 0
	j = x
	k = 0
	goto b
d:
	i = 7
	j = B
	k = y
	goto b
e:
	i = 14
	j = F
	k = C
	goto b
f:
	i = 21
	j = J
	k = G
	goto b
h:
	d = 8517077
	goto a
j:
	P = O
	goto k
l:
	m.StepsLeft = b
	return 0
n:
	Y = 0
	ax = m.G0
	q = ax - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	m.StepsLeft = b - 1
	ay = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = ay
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619493
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(R)+20))
	S = 2
	t = *(*int32)(unsafe.Add(a, uint32(ak+n<<(uint(S)%32))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	if al != S {
		goto o
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+94)))
	if am == 0 {
		goto p
	}
	V = l0 + 16
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W == ar {
		goto q
	}
	X = W
r:
	u = X + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	if u == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(au+u<<3-8))) = base.I64_extend_i32_u(t)<<9 | 200
	m.StepsLeft = b
	return 1
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+1064))
	if T != 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	U = an + ao - ap
t:
	m.StepsLeft = b - 1
	aq = Fn7050(m, o, U, 8514526)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aq
s:
	U = T
	goto t
q:
	m.StepsLeft = b - 1
	as = Fn11044(m, V, 1, 64)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		X = at
		goto r
	}
	m.StepsLeft = b
	return 0
}
func Fn7638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var a9, at, g, au, n, h, w, d, B, ba, C, aa, D, bb, E, ab int32
	var F, bc, av, G, ac, H, bd, aw, i, j, x, be, I, ad, bf, ax int32
	var ay, az, aA, ae, aB, af, o, p, J, aC, bg, aD, aE, e, ag, bh int32
	var ah, bi, bj, q, y, f, K, bk, L, ai, N, bl, O, aj, P, bm int32
	var aF, Q, ak, R, bn, aG, k, l, z, bo, S, al, bp, aH, aI, aJ int32
	var aK, am, aL, an, r, s, T, aM, bq, aN, aO, t, aP, br, U, aQ int32
	var bs, ao, u, bt, bu, V, aR, W, aS, aT, X, aU, bv, aV, aW, c int32
	var ap, bw, aq, bx, by, aX, aY, Y, aZ, a0, a1, Z, bz, a2, a3, v int32
	var a4, bA, A, a5, bB, ar, as, a6, a7, a8 int32
	a9 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(b, uint32(l1)))
	if at&64 != 0 {
		goto m
	}
	g = a9
n:
	au = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if at&1024 != 0 {
		goto o
	}
	u = g + au<<1
	bt = int32(*(*int8)(unsafe.Add(b, uint32(l2)+1)))
	bu = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	V = g
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = 2
	W = V + aR
	aS = u - W
	aT = aS & -2
	if uint32(aS) < uint32(aR) {
		c = W
		goto g
	}
	X = W
	aU = aT
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint16)(unsafe.Add(b, uint32(X))))
	if bv == 45 {
		c = X
		goto g
	}
	aV = 2
	aW = aU - aV
	if aW != 0 {
		X = X + aV
		aU = aW
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
m:
	g = l1 + 8
	goto n
r:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
o:
	n = au + g
	h = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = h + 1
	d = n - w
	B = 0
	if base.B2i32(w&3 == B)|base.B2i32(d == B) == B {
		goto s
	}
	i = w
	j = d
	x = base.B2i32(d != B)
c:
	if x == 0 {
		goto i
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(45 == be)|base.B2i32(uint32(j) < 4) == 0 {
		goto t
	}
	aB = i
	af = j
u:
	if af == 0 {
		goto i
	}
	o = aB
	p = af
a:
	J = o
	aC = p
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if 45 == bg {
		goto w
	}
	aD = 1
	aE = aC - aD
	if aE != 0 {
		J = J + aD
		aC = aE
		goto v
	}
i:
	e = 0
x:
	if e == 0 {
		goto r
	}
	ag = e + 3
	if n != ag {
		goto y
	}
	ah = n
z:
	bi = int32(*(*uint16)(unsafe.Add(b, uint32(e)+1)))
	bj = int32(*(*uint16)(unsafe.Add(b, uint32(l2))))
	if bi != bj {
		h = e
		goto h
	}
	q = e
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = q + 1
	f = n - y
	K = 0
	if base.B2i32(y&3 == K)|base.B2i32(f == K) == K {
		goto B
	}
	k = y
	l = f
	z = base.B2i32(f != K)
d:
	if z == 0 {
		goto j
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(45 == bo)|base.B2i32(uint32(l) < 4) == 0 {
		goto C
	}
	aL = k
	an = l
D:
	if an == 0 {
		goto j
	}
	r = aL
	s = an
b:
	T = r
	aM = s
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if 45 == bq {
		goto F
	}
	aN = 1
	aO = aM - aN
	if aO != 0 {
		T = T + aN
		aM = aO
		goto E
	}
j:
	t = 0
G:
	if t == 0 {
		goto H
	}
	aP = t + 3
	if aP == n {
		U = t
		goto k
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if br != 45 {
		q = t
		goto A
	}
	U = t
k:
	aQ = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+9)) = uint16(aQ)
	bs = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(bs)
	*(*uint8)(unsafe.Add(b, uint32(l0)+11)) = uint8(aQ)
	if U == ah {
		goto I
	}
	ao = e + 4
J:
	*(*int64)(unsafe.Add(b, uint32(l0))) = base.I64_extend_i32_u(U-ao)<<32 | base.I64_extend_i32_u(ao-g)
	m.StepsLeft = a
	return
s:
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if ba == 45 {
		goto K
	}
	C = d - 1
	aa = 0
	D = h + 2
	if base.B2i32(D&3 == aa)|base.B2i32(C == aa) != 0 {
		i = D
		j = C
		x = base.B2i32(C != aa)
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bb == 45 {
		o = D
		p = C
		goto a
	}
	E = d - 2
	ab = 0
	a7 = 3
	F = h + a7
	if base.B2i32(F&a7 == ab)|base.B2i32(E == ab) != 0 {
		i = F
		j = E
		x = base.B2i32(E != ab)
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bc == 45 {
		o = F
		p = E
		goto a
	}
	av = 3
	G = d - av
	ac = 0
	H = h + 4
	if base.B2i32(H&av == ac)|base.B2i32(G == ac) != 0 {
		i = H
		j = G
		x = base.B2i32(G != ac)
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bd == 45 {
		o = H
		p = G
		goto a
	}
	aw = d - 4
	i = h + 5
	j = aw
	x = base.B2i32(aw != 0)
	goto c
K:
	o = w
	p = d
	goto a
t:
	I = i
	ad = j
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = *(*int32)(unsafe.Add(b, uint32(I)))
	ax = bf ^ 757935405
	ay = -2139062144
	if (16843008-ax|ax)&ay != ay {
		o = I
		p = ad
		goto a
	}
	az = 4
	aA = I + az
	ae = ad - az
	if 3 < uint32(ae) {
		I = aA
		ad = ae
		goto L
	}
	aB = aA
	af = ae
	goto u
w:
	e = J
	goto x
y:
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if bh != 45 {
		h = e
		goto h
	}
	ah = ag
	goto z
B:
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bk == 45 {
		goto M
	}
	L = f - 1
	ai = 0
	N = q + 2
	if base.B2i32(N&3 == ai)|base.B2i32(L == ai) != 0 {
		k = N
		l = L
		z = base.B2i32(L != ai)
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bl == 45 {
		r = N
		s = L
		goto b
	}
	O = f - 2
	aj = 0
	a8 = 3
	P = q + a8
	if base.B2i32(P&a8 == aj)|base.B2i32(O == aj) != 0 {
		k = P
		l = O
		z = base.B2i32(O != aj)
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bm == 45 {
		r = P
		s = O
		goto b
	}
	aF = 3
	Q = f - aF
	ak = 0
	R = q + 4
	if base.B2i32(R&aF == ak)|base.B2i32(Q == ak) != 0 {
		k = R
		l = Q
		z = base.B2i32(Q != ak)
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if bn == 45 {
		r = R
		s = Q
		goto b
	}
	aG = f - 4
	k = q + 5
	l = aG
	z = base.B2i32(aG != 0)
	goto d
M:
	r = y
	s = f
	goto b
C:
	S = k
	al = l
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = *(*int32)(unsafe.Add(b, uint32(S)))
	aH = bp ^ 757935405
	aI = -2139062144
	if (16843008-aH|aH)&aI != aI {
		r = S
		s = al
		goto b
	}
	aJ = 4
	aK = S + aJ
	am = al - aJ
	if 3 < uint32(am) {
		S = aK
		al = am
		goto N
	}
	aL = aK
	an = am
	goto D
F:
	t = T
	goto G
H:
	U = n
	goto k
I:
	ao = ah
	goto J
O:
	aX = c
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = 2
	Y = aX + aY
	aZ = u - Y
	a0 = aZ & -2
	if uint32(aZ) < uint32(aY) {
		v = Y
		goto l
	}
	a1 = a0
	Z = Y
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = int32(*(*uint16)(unsafe.Add(b, uint32(Z))))
	if bz == 45 {
		v = Z
		goto l
	}
	a2 = 2
	a3 = a1 - a2
	if a3 != 0 {
		a1 = a3
		Z = Z + a2
		goto Q
	}
	A = 0
f:
	a5 = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+9)) = uint16(a5)
	bB = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(bB)
	*(*uint8)(unsafe.Add(b, uint32(l0)+11)) = uint8(a5)
	if A != 0 {
		goto R
	}
	ar = u
S:
	if ar == aq {
		goto T
	}
	as = c + 8
U:
	a6 = 1
	*(*int64)(unsafe.Add(b, uint32(l0))) = base.I64_extend_i32_u((ar-as)>>(uint(a6)%32))<<32 | base.I64_extend_i32_u((as-g)>>(uint(a6)%32))
	m.StepsLeft = a
	return
g:
	if c == W+aT {
		goto q
	}
	ap = c + 6
	if ap != u {
		goto V
	}
	aq = u
W:
	bx = int32(*(*uint16)(unsafe.Add(b, uint32(c)+2)))
	if bx != bu {
		V = c
		goto e
	}
	by = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	if by != bt {
		V = c
		goto e
	}
	goto O
V:
	bw = int32(*(*uint16)(unsafe.Add(b, uint32(ap))))
	if bw != 45 {
		V = c
		goto e
	}
	aq = ap
	goto W
l:
	if Y+a0 == v {
		goto X
	}
	a4 = v + 6
	if a4 == u {
		A = v
		goto f
	}
	bA = int32(*(*uint16)(unsafe.Add(b, uint32(a4))))
	if bA != 45 {
		aX = v
		goto P
	}
	A = v
	goto f
X:
	A = 0
	goto f
R:
	ar = A
	goto S
T:
	as = aq
	goto U
}
func Fn7644(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bB, d, z, bC, aq, u, b, l, e, o, bD, bE, ar, g, as int32
	var r, F, bF, G, bG, at, au, p, v, H, I, bH, av, J, K, bI int32
	var aw, ax, L, A, N, ay, O, P, Q, R, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bJ, S, B int32
	var bK, aS, s, bL, T, U, aT, n, h, i, bM, bN, aU, w, bO, aV int32
	var j, t, V, bP, W, bQ, aW, aX, q, x, X, Y, bR, aY, Z, aa int32
	var bS, aZ, a0, ab, C, ac, a1, ad, ae, af, ag, ah, ai, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bT, aj, D, bU int32
	var bh, y, bi, bj, ak, bk, al, bl, bm, am, bn, bo, bp, an, bV, bq int32
	var br, bs, bt, f, k, bW, bu, bX, bv, bY, bw, bZ, bx, b0, b1, b2 int32
	var by, b3, bz, b4, ao, ap, bA int32
	_, _, _, _ = bG, bI, bQ, bS
	E = 0
	bB = m.G0
	d = bB - 48
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if aq&64 != 0 {
		goto w
	}
	u = bC
x:
	b = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aq&1024 != 0 {
		goto y
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aT
	n = d + 8
	if u != 0 {
		goto z
	}
	h = 2
A:
	i = 0
	if uint32(b) < 4 {
		goto b
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if bM == 45 {
		j = 2
		goto a
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if bN == 45 {
		j = 3
		goto a
	}
	aU = b << 1
	w = i
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(h+w))))
	if bO == 45 {
		goto C
	}
	aV = w + 2
	if aU != aV {
		w = aV
		goto B
	}
	ah = b
	ai = 0
c:
	a2 = ah
	a3 = ai
	a4 = i
	a5 = i
	a6 = i
	a7 = 0
D:
	a8 = 0
	a9 = a2
	ba = a3
	bb = a7
	bc = a4
	bd = a8
	be = a5
	bf = a6
	bg = a8
E:
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bd
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bf&255 | be<<8
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if bT == 0 {
		ao = E
		ap = E
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(b) < uint32(aj) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bU = base.B2i32(D == -1)
	bh = b - aj
	if base.B2i32(bU == 0)&base.B2i32(uint32(bh) < uint32(D)) != 0 {
		goto e
	}
	if D == -1 {
		goto F
	}
	y = D
G:
	if y == 0 {
		goto H
	}
	bi = d + 40
	bj = 1
	ak = h + aj<<(uint(bj)%32)
	bk = y << (uint(bj) % 32)
	al = bk - 2
	bl = 14
	if al&bl != bl {
		goto I
	}
	bs = ak
	bt = bi
J:
	if 14 <= uint32(al) {
		goto K
	}
f:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+41))
	ao = b4
	ap = y
d:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ap)
	bA = ao
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+1)) = bA
	m.G0 = d + 48
	m.StepsLeft = c
	return
w:
	u = z + 8
	goto x
e:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	l = d + 8
	if u != 0 {
		goto M
	}
	e = 1
N:
	o = 0
	if uint32(b) < 4 {
		goto h
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bD == 45 {
		g = 2
		goto i
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if bE == 45 {
		g = 3
		goto i
	}
	m.StepsLeft = c - 1
	ar = Fn1010(m, e, 45, b)
	a = m.M
	c = m.StepsLeft
	if ar == 0 {
		goto h
	}
	g = ar - e
i:
	if uint32(b) <= uint32(g) {
		goto O
	}
	r = g + 1
	F = g + 5
	if F == b {
		goto j
	}
	if uint32(b) <= uint32(F) {
		goto P
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e+F))))
	if bF == 45 {
		goto j
	}
	p = r
	v = o
k:
	if uint32(b) <= uint32(p) {
		A = 0
		N = o
		goto l
	}
	H = 2
	I = p + H
	if I == b {
		L = H
		goto m
	}
	if uint32(b) <= uint32(I) {
		goto n
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e+I))))
	if bH != 45 {
		goto Q
	}
	L = H
m:
	A = p
	N = L
l:
	if v == 0 {
		goto R
	}
	O = 4
	P = int32(uint32(v) >> 8)
	Q = v
	R = 1
S:
	if A == 0 {
		goto T
	}
	aK = g
	aL = R
	aM = A
	aN = O
	aO = N
	aP = P
	aQ = Q
	aR = 1
U:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aQ&255 | aP<<8
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if bJ == 0 {
		goto V
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(b) < uint32(S) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bK = base.B2i32(B == -1)
	aS = b - S
	if base.B2i32(bK == 0)&base.B2i32(uint32(aS) < uint32(B)) != 0 {
		goto g
	}
	if B == -1 {
		goto W
	}
	s = B
X:
	if s == 0 {
		goto Y
	}
	if s != 0 {
		goto Z
	}
aa:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	T = s
	U = bL
o:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	bA = U
	goto L
M:
	e = u
	goto N
p:
	aJ = 0
	aK = aD
	aL = aE
	aM = aI
	aN = aF
	aO = aJ
	aP = aG
	aQ = aH
	aR = aJ
	goto U
q:
	aD = aA
	aE = aC
	aF = aB
	aG = o
	aH = o
	aI = 0
	goto p
h:
	az = 0
	aA = b
	aB = az
	aC = az
	goto q
O:
	as = 0
	aA = g
	aB = as
	aC = as
	goto q
n:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	av = 3
	J = p + av
	if J == b {
		L = av
		goto m
	}
	if uint32(b) <= uint32(J) {
		goto n
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e+J))))
	bI = base.B2i32(K == 45)
	if K == 45 {
		goto ab
	}
	aw = 0
ac:
	if K == 45 {
		goto ad
	}
	ax = 0
ae:
	A = aw
	N = ax
	goto l
af:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if uint32(b) <= uint32(r) {
		goto af
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e+r))))
	bG = base.B2i32(uint32((G&223-65)&255) < 26)
	if uint32((G&223-65)&255) < 26 {
		goto ag
	}
	at = r
ah:
	if uint32((G&223-65)&255) < 26 {
		goto ai
	}
	au = 0
aj:
	p = at
	v = au
	goto k
P:
	p = r
	v = o
	goto k
ag:
	at = g + 6
	goto ah
ai:
	au = r
	goto aj
ab:
	aw = p
	goto ac
ad:
	ax = 3
	goto ae
R:
	ay = 0
	O = ay
	P = o
	Q = o
	R = ay
	goto S
T:
	aD = g
	aE = R
	aF = O
	aG = P
	aH = Q
	aI = 0
	goto p
V:
	T = 0
	U = E
	goto o
W:
	s = aS
	goto X
Y:
	T = s
	U = 0
	goto o
Z:
	base.MemoryCopy(m, d+40, S+e, s)
	goto aa
z:
	h = u
	goto A
b:
	ah = b
	ai = 0
	goto c
a:
	if uint32(b) <= uint32(j) {
		goto ak
	}
	t = j + 1
	V = j + 5
	if V == b {
		goto r
	}
	if uint32(b) <= uint32(V) {
		goto al
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(h+V<<1))))
	if bP == 45 {
		goto r
	}
	q = t
	x = i
s:
	if uint32(b) <= uint32(q) {
		C = 0
		ac = i
		goto t
	}
	X = 2
	Y = q + X
	if Y == b {
		ab = X
		goto u
	}
	if uint32(b) <= uint32(Y) {
		goto v
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(h+Y<<1))))
	if bR != 45 {
		goto am
	}
	ab = X
u:
	C = q
	ac = ab
t:
	if x == 0 {
		goto an
	}
	ad = 4
	ae = int32(uint32(x) >> 8)
	af = x
	ag = 1
ao:
	if C == 0 {
		goto ap
	}
	a9 = j
	ba = ag
	bb = C
	bc = ad
	bd = ac
	be = ae
	bf = af
	bg = 1
	goto E
C:
	if w == aU {
		goto b
	}
	j = w >> 1
	goto a
ak:
	ah = j
	ai = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aY = 3
	Z = q + aY
	if Z == b {
		ab = aY
		goto u
	}
	if uint32(b) <= uint32(Z) {
		goto v
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(h+Z<<1))))
	bS = base.B2i32(aa == 45)
	if aa == 45 {
		goto aq
	}
	aZ = 0
ar:
	if aa == 45 {
		goto as
	}
	a0 = 0
at:
	C = aZ
	ac = a0
	goto t
au:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if uint32(b) <= uint32(t) {
		goto au
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(h+t<<1))))
	bQ = base.B2i32(uint32((W&65503-65)&65535) < 26)
	if uint32((W&65503-65)&65535) < 26 {
		goto av
	}
	aW = t
aw:
	if uint32((W&65503-65)&65535) < 26 {
		goto ax
	}
	aX = 0
ay:
	q = aW
	x = aX
	goto s
al:
	q = t
	x = i
	goto s
av:
	aW = j + 6
	goto aw
ax:
	aX = t
	goto ay
aq:
	aZ = q
	goto ar
as:
	a0 = 3
	goto at
an:
	a1 = 0
	ad = a1
	ae = i
	af = i
	ag = a1
	goto ao
ap:
	a2 = j
	a3 = ag
	a4 = ad
	a5 = ae
	a6 = af
	a7 = 0
	goto D
F:
	y = bh
	goto G
H:
	ao = 0
	ap = y
	goto d
I:
	bm = 1
	am = ak
	bn = bi
	bo = 0 - (int32(uint32(al)>>(uint(bm)%32))+bm)&7
az:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bp = 1
	an = bn + bp
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bV)
	bq = am + 2
	br = bo + bp
	if br != 0 {
		am = bq
		bn = an
		bo = br
		goto az
	}
	bs = bq
	bt = an
	goto J
K:
	f = bs
	k = bt
aA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(bW)
	bu = 2
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f+bu))))
	*(*uint8)(unsafe.Add(a, uint32(k+bu))) = uint8(bX)
	bv = 4
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f+bv))))
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(bY)
	bw = 6
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+bw))))
	*(*uint8)(unsafe.Add(a, uint32(k+bv))) = uint8(bZ)
	bx = 8
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bx))))
	*(*uint8)(unsafe.Add(a, uint32(k+5))) = uint8(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+10))))
	*(*uint8)(unsafe.Add(a, uint32(k+bw))) = uint8(b1)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	*(*uint8)(unsafe.Add(a, uint32(k+7))) = uint8(b2)
	by = k + bx
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+14))))
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(b3)
	bz = f + 16
	if bz != ak+bk {
		f = bz
		k = by
		goto aA
	}
	goto f
	goto f
}
func Fn7699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cw, cx, cy, cz, cA, bg, cB, cC, cD, cE, cF, cG, cH, cI, cJ, bh int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS int64
	var cT, cU, cV, bi, cW, h, i, an, bj, ao, cX, j, ap, k, aq, cY int32
	var l, bk, cZ, bl, c0, ar, n, bm, o, p, bn, bo, as, c1, q, bp int32
	var c2, bq, c3, at, au, c4, r, s, br, bs, bt, c5, bu, av, aw, c int32
	var c6, bv, ax, c7, bw, c8, c9, da, bx, db, t, u, ay, by, az, dc int32
	var v, aA, w, aB, dd, x, bz, de, bA, df, aC, y, bB, z, A, bC int32
	var bD, aD, dg, B, bE, dh, bF, di, aE, aF, dj, C, D, bG, bH, bI int32
	var dk, bJ, aG, aH, d, dl, bK, aI, dm, bL, dn, do, dp, bM, dq, E int32
	var F, aJ, bN, aK, dr, G, aL, H, aM, ds, I, bO, dt, bP, du, aN int32
	var J, bQ, K, L, bR, bS, aO, dv, N, bT, dw, bU, dx, aP, aQ, dy int32
	var O, P, bV, bW, bX, dz, bY, aR, aS, e, dA, bZ, aT, dB, b0, dC int32
	var dD, dE, b1, dF, Q, R, aU, b2, aV, dG, S, aW, T, aX, dH, U int32
	var b3, dI, b4, dJ, aY, V, b5, W, X, b6, b7, aZ, dK, Y, b8, dL int32
	var b9, dM, a0, a1, dN, Z, aa, ca, cb, cc, dO, cd, a2, a3, f, dP int32
	var ce, a4, dQ, cf, dR, dS, dT, cg, dU, ab, ac, a5, ch, a6, dV, ad int32
	var a7, ae, a8, dW, af, ci, dX, cj, dY, a9, ag, ck, ah, ai, cl, cm int32
	var ba, dZ, aj, cn, d0, co, d1, bb, bc, d2, ak, al, cp, cq, cr, d3 int32
	var cs, bd, be, g, d4, ct, bf, d5, cu, cv, d6, am, d7 int32
	cw = int64(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[31])))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+1140))
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bi == cW {
		goto v
	}
	bv = bi
w:
	ax = bv + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ax
	if ax != 0 {
		goto x
	}
y:
	cv = 0
	d6 = m.G0
	am = d6 - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(am))) = cv
	m.StepsLeft = b - 1
	d7 = Fn10873(m, 8584077, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = d7
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if h == l2+24 {
		goto z
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto A
	}
	if uint32(i) <= 67108863 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ao&1 != 0 {
		goto C
	}
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+74)) = uint8(cX)
	c = 0
a:
	if c == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bv = c6
	goto w
f:
	ap = j << 4
	m.StepsLeft = b - 1
	k = Fn1061(m, ap)
	a = m.M
	b = m.StepsLeft
	if l2+24 == h {
		goto E
	}
	if k == 0 {
		goto F
	}
	at = h
	au = k
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c4 == 0 {
		goto H
	}
	r = au
	s = at
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(r))) = cA
	br = 16
	bs = s + br
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(bs) < uint32(bt+c5<<4) {
		r = r + br
		s = bs
		goto I
	}
	bu = bt
J:
	m.StepsLeft = b - 1
	Fn1062(m, bu)
	a = m.M
	b = m.StepsLeft
	av = au
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = av
	aw = 1
m:
	c = aw
	goto a
z:
	j = 16
	goto f
A:
	j = 1
	goto f
B:
	an = 1
	bj = i << 5
	j = i<<(uint(an)%32) | base.B2i32(15 < uint32(an<<(uint(0-base.I32_clz(bj-an))%32)-bj))
	goto f
C:
	m.StepsLeft = b - 1
	Fn6732(m, ao&-2)
	a = m.M
	b = m.StepsLeft
	c = 0
	goto a
E:
	if k == 0 {
		goto K
	}
	ar = h
	n = k
L:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bm == 0 {
		av = n
		goto l
	}
	o = n
	p = ar
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = cy
	bn = 16
	bo = p + bn
	if uint32(bo) < uint32(ar+bm<<4) {
		o = o + bn
		p = bo
		goto M
	}
	av = n
	goto l
K:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aq&1 == 0 {
		goto N
	}
	l = 0
	bk = aq & -2
	cZ = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	m.StepsLeft = b - 1
	bl = Fn5610(m, cZ, l, ap, l, bk)
	a = m.M
	b = m.StepsLeft
	if bl == l {
		aw = l
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = c0
	n = bl
	goto L
N:
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(aq)+73)) = uint8(cY)
	c = 0
	goto a
F:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as&1 == 0 {
		goto O
	}
	q = 0
	bp = as & -2
	c2 = *(*int32)(unsafe.Add(a, uint32(bp)+112))
	m.StepsLeft = b - 1
	bq = Fn5610(m, c2, q, ap, q, bp)
	a = m.M
	b = m.StepsLeft
	if bq == q {
		aw = q
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	at = c3
	au = bq
	goto G
O:
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(as)+73)) = uint8(c1)
	c = 0
	goto a
H:
	bu = at
	goto J
D:
	m.StepsLeft = b
	return 0
x:
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bw = c7 + ax<<4
	*(*int32)(unsafe.Add(a, uint32(bw-8))) = cV
	*(*int64)(unsafe.Add(a, uint32(bw-16))) = cw&4294967295 | -541165879296
	bg = int64(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	if 0 <= bg {
		goto P
	}
Q:
	bh = int64(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
	if bh <= 0 {
		goto R
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[31])))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+1144))
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if b1 == dF {
		goto S
	}
	ce = b1
T:
	a4 = ce + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a4
	if a4 == 0 {
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cf = dQ + a4<<4
	*(*int32)(unsafe.Add(a, uint32(cf-8))) = dE
	*(*int64)(unsafe.Add(a, uint32(cf-16))) = bh | -541165879296
	cO = int64(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[31])))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+1076))
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cg == dU {
		goto U
	}
	ct = cg
V:
	bf = ct + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bf
	if bf != 0 {
		d5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		cu = d5 + bf<<4
		*(*int32)(unsafe.Add(a, uint32(cu-8))) = dT
		*(*int64)(unsafe.Add(a, uint32(cu-16))) = cO&4294967295 | -541165879296
		m.StepsLeft = b
		return 1
	}
g:
	goto y
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[31])))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+1136))
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	db = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bx == db {
		goto W
	}
	bK = bx
X:
	aI = bK + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aI
	if aI == 0 {
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bL = dm + aI<<4
	*(*int32)(unsafe.Add(a, uint32(bL-8))) = da
	*(*int64)(unsafe.Add(a, uint32(bL-16))) = bg | -541165879296
	cF = int64(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[31])))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+1072))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bM == dq {
		goto Y
	}
	bZ = bM
Z:
	aT = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aT
	if aT == 0 {
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b0 = dB + aT<<4
	*(*int32)(unsafe.Add(a, uint32(b0-8))) = dp
	*(*int64)(unsafe.Add(a, uint32(b0-16))) = cF&4294967295 | -541165879296
	goto Q
W:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if t == l2+24 {
		goto aa
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto ab
	}
	if uint32(u) <= 67108863 {
		goto ac
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az&1 != 0 {
		goto ad
	}
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(az)+74)) = uint8(dc)
	d = 0
b:
	if d == 0 {
		goto ae
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bK = dl
	goto X
h:
	aA = v << 4
	m.StepsLeft = b - 1
	w = Fn1061(m, aA)
	a = m.M
	b = m.StepsLeft
	if l2+24 == t {
		goto af
	}
	if w == 0 {
		goto ag
	}
	aE = t
	aF = w
ah:
	dj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dj == 0 {
		goto ai
	}
	C = aF
	D = aE
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(C))) = cE
	bG = 16
	bH = D + bG
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(bH) < uint32(bI+dk<<4) {
		C = C + bG
		D = bH
		goto aj
	}
	bJ = bI
ak:
	m.StepsLeft = b - 1
	Fn1062(m, bJ)
	a = m.M
	b = m.StepsLeft
	aG = aF
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aG
	aH = 1
o:
	d = aH
	goto b
aa:
	v = 16
	goto h
ab:
	v = 1
	goto h
ac:
	ay = 1
	by = u << 5
	v = u<<(uint(ay)%32) | base.B2i32(15 < uint32(ay<<(uint(0-base.I32_clz(by-ay))%32)-by))
	goto h
ad:
	m.StepsLeft = b - 1
	Fn6732(m, az&-2)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto b
af:
	if w == 0 {
		goto al
	}
	aC = t
	y = w
am:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bB == 0 {
		aG = y
		goto n
	}
	z = y
	A = aC
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(z))) = cC
	bC = 16
	bD = A + bC
	if uint32(bD) < uint32(aC+bB<<4) {
		z = z + bC
		A = bD
		goto an
	}
	aG = y
	goto n
al:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aB&1 == 0 {
		goto ao
	}
	x = 0
	bz = aB & -2
	de = *(*int32)(unsafe.Add(a, uint32(bz)+112))
	m.StepsLeft = b - 1
	bA = Fn5610(m, de, x, aA, x, bz)
	a = m.M
	b = m.StepsLeft
	if bA == x {
		aH = x
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = df
	y = bA
	goto am
ao:
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+73)) = uint8(dd)
	d = 0
	goto b
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aD&1 == 0 {
		goto ap
	}
	B = 0
	bE = aD & -2
	dh = *(*int32)(unsafe.Add(a, uint32(bE)+112))
	m.StepsLeft = b - 1
	bF = Fn5610(m, dh, B, aA, B, bE)
	a = m.M
	b = m.StepsLeft
	if bF == B {
		aH = B
		goto o
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aE = di
	aF = bF
	goto ah
ap:
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+73)) = uint8(dg)
	d = 0
	goto b
ai:
	bJ = aE
	goto ak
ae:
	m.StepsLeft = b
	return 0
Y:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if E == l2+24 {
		goto aq
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto ar
	}
	if uint32(F) <= 67108863 {
		goto as
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK&1 != 0 {
		goto at
	}
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(aK)+74)) = uint8(dr)
	e = 0
c:
	if e == 0 {
		goto au
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bZ = dA
	goto Z
i:
	aL = G << 4
	m.StepsLeft = b - 1
	H = Fn1061(m, aL)
	a = m.M
	b = m.StepsLeft
	if l2+24 == E {
		goto av
	}
	if H == 0 {
		goto aw
	}
	aP = E
	aQ = H
ax:
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dy == 0 {
		goto ay
	}
	O = aQ
	P = aP
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(O))) = cJ
	bV = 16
	bW = P + bV
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(bW) < uint32(bX+dz<<4) {
		O = O + bV
		P = bW
		goto az
	}
	bY = bX
aA:
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
	aR = aQ
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aR
	aS = 1
q:
	e = aS
	goto c
aq:
	G = 16
	goto i
ar:
	G = 1
	goto i
as:
	aJ = 1
	bN = F << 5
	G = F<<(uint(aJ)%32) | base.B2i32(15 < uint32(aJ<<(uint(0-base.I32_clz(bN-aJ))%32)-bN))
	goto i
at:
	m.StepsLeft = b - 1
	Fn6732(m, aK&-2)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto c
av:
	if H == 0 {
		goto aB
	}
	aN = E
	J = H
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bQ == 0 {
		aR = J
		goto p
	}
	K = J
	L = aN
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(K))) = cH
	bR = 16
	bS = L + bR
	if uint32(bS) < uint32(aN+bQ<<4) {
		K = K + bR
		L = bS
		goto aD
	}
	aR = J
	goto p
aB:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aM&1 == 0 {
		goto aE
	}
	I = 0
	bO = aM & -2
	dt = *(*int32)(unsafe.Add(a, uint32(bO)+112))
	m.StepsLeft = b - 1
	bP = Fn5610(m, dt, I, aL, I, bO)
	a = m.M
	b = m.StepsLeft
	if bP == I {
		aS = I
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aN = du
	J = bP
	goto aC
aE:
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+73)) = uint8(ds)
	e = 0
	goto c
aw:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO&1 == 0 {
		goto aF
	}
	N = 0
	bT = aO & -2
	dw = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	m.StepsLeft = b - 1
	bU = Fn5610(m, dw, N, aL, N, bT)
	a = m.M
	b = m.StepsLeft
	if bU == N {
		aS = N
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = dx
	aQ = bU
	goto ax
aF:
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+73)) = uint8(dv)
	e = 0
	goto c
ay:
	bY = aP
	goto aA
au:
	m.StepsLeft = b
	return 0
R:
	m.StepsLeft = b
	return 1
S:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Q == l2+24 {
		goto aG
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto aH
	}
	if uint32(R) <= 67108863 {
		goto aI
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aV&1 != 0 {
		goto aJ
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(aV)+74)) = uint8(dG)
	f = 0
d:
	if f == 0 {
		goto aK
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ce = dP
	goto T
j:
	aW = S << 4
	m.StepsLeft = b - 1
	T = Fn1061(m, aW)
	a = m.M
	b = m.StepsLeft
	if l2+24 == Q {
		goto aL
	}
	if T == 0 {
		goto aM
	}
	a0 = Q
	a1 = T
aN:
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dN == 0 {
		goto aO
	}
	Z = a1
	aa = a0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = cN
	ca = 16
	cb = aa + ca
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(cb) < uint32(cc+dO<<4) {
		Z = Z + ca
		aa = cb
		goto aP
	}
	cd = cc
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
	a2 = a1
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a2
	a3 = 1
s:
	f = a3
	goto d
aG:
	S = 16
	goto j
aH:
	S = 1
	goto j
aI:
	aU = 1
	b2 = R << 5
	S = R<<(uint(aU)%32) | base.B2i32(15 < uint32(aU<<(uint(0-base.I32_clz(b2-aU))%32)-b2))
	goto j
aJ:
	m.StepsLeft = b - 1
	Fn6732(m, aV&-2)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto d
aL:
	if T == 0 {
		goto aR
	}
	aY = Q
	V = T
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 0 {
		a2 = V
		goto r
	}
	W = V
	X = aY
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(W))) = cL
	b6 = 16
	b7 = X + b6
	if uint32(b7) < uint32(aY+b5<<4) {
		W = W + b6
		X = b7
		goto aT
	}
	a2 = V
	goto r
aR:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aX&1 == 0 {
		goto aU
	}
	U = 0
	b3 = aX & -2
	dI = *(*int32)(unsafe.Add(a, uint32(b3)+112))
	m.StepsLeft = b - 1
	b4 = Fn5610(m, dI, U, aW, U, b3)
	a = m.M
	b = m.StepsLeft
	if b4 == U {
		a3 = U
		goto s
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aY = dJ
	V = b4
	goto aS
aU:
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(aX)+73)) = uint8(dH)
	f = 0
	goto d
aM:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aZ&1 == 0 {
		goto aV
	}
	Y = 0
	b8 = aZ & -2
	dL = *(*int32)(unsafe.Add(a, uint32(b8)+112))
	m.StepsLeft = b - 1
	b9 = Fn5610(m, dL, Y, aW, Y, b8)
	a = m.M
	b = m.StepsLeft
	if b9 == Y {
		a3 = Y
		goto s
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = dM
	a1 = b9
	goto aN
aV:
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ)+73)) = uint8(dK)
	f = 0
	goto d
aO:
	cd = a0
	goto aQ
aK:
	m.StepsLeft = b
	return 0
U:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ab == l2+24 {
		goto aW
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ac == 0 {
		goto aX
	}
	if uint32(ac) <= 67108863 {
		goto aY
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a6&1 != 0 {
		goto aZ
	}
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(a6)+74)) = uint8(dV)
	g = 0
e:
	if g == 0 {
		goto a0
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ct = d4
	goto V
k:
	a7 = ad << 4
	m.StepsLeft = b - 1
	ae = Fn1061(m, a7)
	a = m.M
	b = m.StepsLeft
	if l2+24 == ab {
		goto a1
	}
	if ae == 0 {
		goto a2
	}
	bb = ab
	bc = ae
a3:
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d2 == 0 {
		goto a4
	}
	ak = bc
	al = bb
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = cS
	cp = 16
	cq = al + cp
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(cq) < uint32(cr+d3<<4) {
		ak = ak + cp
		al = cq
		goto a5
	}
	cs = cr
a6:
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	bd = bc
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bd
	be = 1
u:
	g = be
	goto e
aW:
	ad = 16
	goto k
aX:
	ad = 1
	goto k
aY:
	a5 = 1
	ch = ac << 5
	ad = ac<<(uint(a5)%32) | base.B2i32(15 < uint32(a5<<(uint(0-base.I32_clz(ch-a5))%32)-ch))
	goto k
aZ:
	m.StepsLeft = b - 1
	Fn6732(m, a6&-2)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto e
a1:
	if ae == 0 {
		goto a7
	}
	a9 = ab
	ag = ae
a8:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ck == 0 {
		bd = ag
		goto t
	}
	ah = ag
	ai = a9
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = cQ
	cl = 16
	cm = ai + cl
	if uint32(cm) < uint32(a9+ck<<4) {
		ah = ah + cl
		ai = cm
		goto a9
	}
	bd = ag
	goto t
a7:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a8&1 == 0 {
		goto ba
	}
	af = 0
	ci = a8 & -2
	dX = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	m.StepsLeft = b - 1
	cj = Fn5610(m, dX, af, a7, af, ci)
	a = m.M
	b = m.StepsLeft
	if cj == af {
		be = af
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a9 = dY
	ag = cj
	goto a8
ba:
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(a8)+73)) = uint8(dW)
	g = 0
	goto e
a2:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ba&1 == 0 {
		goto bb
	}
	aj = 0
	cn = ba & -2
	d0 = *(*int32)(unsafe.Add(a, uint32(cn)+112))
	m.StepsLeft = b - 1
	co = Fn5610(m, d0, aj, a7, aj, cn)
	a = m.M
	b = m.StepsLeft
	if co == aj {
		be = aj
		goto u
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bb = d1
	bc = co
	goto a3
bb:
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+73)) = uint8(dZ)
	g = 0
	goto e
a4:
	cs = bb
	goto a6
a0:
	m.StepsLeft = b
	return 0
}
func Fn7772(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, aB, b, aC, aD, aE, aF, P, Q, R, u, aG, aH, aI, v, S int32
	var T, w, e, U, V, x, W, X, Y, Z, aa, aJ, ab, ac, aK, ad int32
	var aL, y, z, d, aM, aN, aO, ae, aP, h, i, A, af, B, aQ, j int32
	var C, k, D, aR, l, ag, aS, ah, aT, E, n, ai, o, p, aj, ak int32
	var F, aU, q, al, aV, am, aW, G, H, aX, r, s, an, ao, ap, aY int32
	var aq, I, J, f, aZ, ar, K, a0, as, at, L, a1, au, a2, g, a3 int32
	var a4, av, N, a5, a6, aw, a7, t, a8 int32
	var a9, ax, ay, az, aA, ba, bb, bc, bd int64
	O = 0
	aB = m.G0
	b = aB - 208
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(aC-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+204)) = uint32(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0 + 12
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 196
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aD
	m.StepsLeft = c - 1
	aE = Fn7717(m, l0, b+204)
	a = m.M
	c = m.StepsLeft
	if aE == O {
		N = O
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25362088
	P = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0 | P
	Q = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	R = *(*int32)(unsafe.Add(a, uint32(b)+204))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	ax = *(*int64)(unsafe.Add(a, uint32(R+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[31])))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+1028))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	ay = -489626271744
	if ax&-4294967296 == -523986010112 {
		goto i
	}
	az = ax&4294967295 | ay
j:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(R+24)))
	if aA&-4294967296 != -523986010112 {
		goto k
	}
	v = 0
l:
	if 3 <= uint32(v&255) {
		goto m
	}
	S = 2
	T = v << (uint(S) % 32) & 1020
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[64])))
	e = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[65])))
	if uint32(e) <= uint32(S) {
		goto n
	}
	if uint32(e) < 1073741823 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aJ + ab
	ac = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 129, ac)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aK - ab
	z = ac
o:
	if z == 0 {
		g = u
		goto c
	}
	d = b + 40
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[31])))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+740))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == aP {
		goto p
	}
	ar = ae
q:
	K = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	if K == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	as = a0 + K<<4
	at = 8
	*(*int32)(unsafe.Add(a, uint32(as-at))) = aO
	*(*int64)(unsafe.Add(a, uint32(as-16))) = base.I64_extend_i32_u(z) | -489626271744
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	a1 = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(a1)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	m.StepsLeft = c - 1
	au = Fn5438(m, l0, d, b+at)
	a = m.M
	c = m.StepsLeft
	if au == L {
		g = L
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(a2-16))) = base.I64_extend_i32_u(au) | -498216206336
	g = 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25362088
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if av == Q {
		N = g
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, av)
	a = m.M
	c = m.StepsLeft
	N = g
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	m.G0 = b + 208
	m.StepsLeft = c
	return N
r:
	aw = 0
	a7 = m.G0
	t = a7 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	m.StepsLeft = c - 1
	a8 = Fn10873(m, 8584077, t)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = a8
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8583035
	base.Wasm_trap_unreachable()
	for {
	}
i:
	az = ay
	goto j
k:
	v = base.I32_wrap_i64(aA)
	goto l
d:
	z = y
	goto o
a:
	m.StepsLeft = c - 1
	aL = Fn5977(m, l0, w, e, 0)
	a = m.M
	c = m.StepsLeft
	y = aL
	goto d
s:
	ad = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	if ad != 0 {
		y = ad
		goto d
	}
	goto a
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if e == 1 {
		goto t
	}
	if base.I32_extend8_s(x) < 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[68]))))
	if W == 255 {
		goto a
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	if X < 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[68]))))
	if Y == 255 {
		goto a
	}
	Z = V + W<<8 + Y<<2
u:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		goto a
	}
	y = aa
	goto d
t:
	Z = V + x<<2 + 16384
	goto u
p:
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h == b+64 {
		goto v
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto w
	}
	if uint32(i) <= 67108863 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B&1 != 0 {
		goto y
	}
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+74)) = uint8(aQ)
	f = 0
b:
	if f == 0 {
		g = u
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ar = aZ
	goto q
e:
	C = j << 4
	m.StepsLeft = c - 1
	k = Fn1061(m, C)
	a = m.M
	c = m.StepsLeft
	if b+64 == h {
		goto z
	}
	if k == 0 {
		goto A
	}
	G = h
	H = k
B:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX == 0 {
		goto C
	}
	r = H
	s = G
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bc = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bd
	an = 16
	ao = s + an
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ao) < uint32(ap+aY<<4) {
		r = r + an
		s = ao
		goto D
	}
	aq = ap
E:
	m.StepsLeft = c - 1
	Fn1062(m, aq)
	a = m.M
	c = m.StepsLeft
	I = H
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	J = 1
h:
	f = J
	goto b
v:
	j = 16
	goto e
w:
	j = 1
	goto e
x:
	A = 1
	af = i << 5
	j = i<<(uint(A)%32) | base.B2i32(15 < uint32(A<<(uint(0-base.I32_clz(af-A))%32)-af))
	goto e
y:
	m.StepsLeft = c - 1
	Fn6732(m, B&-2)
	a = m.M
	c = m.StepsLeft
	f = 0
	goto b
z:
	if k == 0 {
		goto F
	}
	E = h
	n = k
G:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai == 0 {
		I = n
		goto g
	}
	o = n
	p = E
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ba = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bb
	aj = 16
	ak = p + aj
	if uint32(ak) < uint32(E+ai<<4) {
		o = o + aj
		p = ak
		goto H
	}
	I = n
	goto g
F:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&1 == 0 {
		goto I
	}
	l = 0
	ag = D & -2
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	m.StepsLeft = c - 1
	ah = Fn5610(m, aS, l, C, l, ag)
	a = m.M
	c = m.StepsLeft
	if ah == l {
		J = l
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = aT
	n = ah
	goto G
I:
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+73)) = uint8(aR)
	f = 0
	goto b
A:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&1 == 0 {
		goto J
	}
	q = 0
	al = F & -2
	aV = *(*int32)(unsafe.Add(a, uint32(al)+112))
	m.StepsLeft = c - 1
	am = Fn5610(m, aV, q, C, q, al)
	a = m.M
	c = m.StepsLeft
	if am == q {
		J = q
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = aW
	H = am
	goto B
J:
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+73)) = uint8(aU)
	f = 0
	goto b
C:
	aq = G
	goto E
}
func Fn7785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, c, as, p, H, at, q, j, I, J, A, K, L, N, O, P int32
	var au, Q, R, av, S, aw, B, C, d, ax, ay, az, f, T, g, U int32
	var r, V, s, t, aA, h, W, D, aB, u, E, X, Y, Z, aC, aD int32
	var aa, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, ab, l, n, e, ac int32
	var aO, aP, ad, aQ, v, ae, aR, w, k, af, ag, F, ah, ai, aj, ak int32
	var al, aS, am, an, aT, ao, aU, G, x, aV, aW, ap, aX, aY, o, aZ int32
	var aq, a0, a1, y int32
	var z int64
	var i float64
	_, _ = at, aR
	ar = m.G0
	c = ar - 48
	m.G0 = c
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch as {
	case 0:
		goto i
	case 1:
		d = 2
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return y
a:
	ax = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[70])))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))))
	m.StepsLeft = b - 1
	f = Fn1061(m, 28)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn193(m, 4, 28)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d = 10
	goto a
w:
	d = 17
	goto a
v:
	d = 16
	goto a
u:
	d = 3
	goto a
t:
	d = 15
	goto a
s:
	d = 14
	goto a
r:
	d = 12
	goto a
q:
	d = 7
	goto a
p:
	d = 11
	goto a
o:
	d = 1
	goto a
n:
	d = 6
	goto a
m:
	d = 5
	goto a
l:
	d = 9
	goto a
k:
	d = 8
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	H = p << 2
	at = base.B2i32(13 < p)
	if 13 < p {
		goto y
	}
	q = H
z:
	if 13 < p {
		goto A
	}
	j = 3
B:
	if uint32(j) <= 2 {
		goto C
	}
	if uint32(j) < 1073741823 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = au + Q
	R = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, R)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = av - Q
	C = R
D:
	if C == 0 {
		y = 0
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(C) | -489626271744
	y = 1
	goto d
y:
	q = H - 52
	goto z
A:
	j = 4
	goto B
e:
	C = B
	goto D
b:
	m.StepsLeft = b - 1
	aw = Fn5977(m, l0, q+8576803, j, 0)
	a = m.M
	b = m.StepsLeft
	B = aw
	goto e
E:
	S = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	if S != 0 {
		B = S
		goto e
	}
	goto b
C:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if j == 0 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[69]))))
	if j == 1 {
		goto F
	}
	if base.I32_extend8_s(A) < 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[68]))))
	if K == 255 {
		goto b
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[73]))))
	if L < 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[68]))))
	if N == 255 {
		goto b
	}
	O = J + K<<8 + N<<2
G:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto b
	}
	B = P
	goto e
F:
	O = J + A<<2 + 16384
	goto G
H:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = r >> 31
	if 300001 <= uint32(r^V-V) {
		goto I
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	m.StepsLeft = b - 1
	Fn362(m, c+8, r, aL, aM, g)
	a = m.M
	b = m.StepsLeft
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aN == 0 {
		goto J
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto K
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	e = c + 8
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 53
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 54
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	m.StepsLeft = b - 1
	Fn363(m, l, e)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 3 < uint32(aP) {
		goto L
	}
	ad = 0
M:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	v = (aO-48)&255 + ad + (aQ-48)&255*10
	ae = v << 2
	aR = base.B2i32(13 < uint32(v))
	if 13 < uint32(v) {
		goto N
	}
	w = ae
O:
	if 13 < uint32(v) {
		goto P
	}
	k = 3
Q:
	if uint32(k) <= 2 {
		goto R
	}
	if uint32(k) < 1073741823 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aS + am
	an = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, an)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aT - am
	x = an
S:
	if x != 0 {
		goto T
	}
U:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ap = 1
	aX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aW))), base.Ui32(ap)))
	if aX == ap {
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	o = base.B2i32(x != aV)
f:
	if g == 0 {
		y = o
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = 1
	a0 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aZ))), base.Ui32(aq)))
	if a0 == aq {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	y = o
	goto d
Z:
	U = 4
	m.StepsLeft = b - 1
	Fn193(m, U, U)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ax
	T = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	m.StepsLeft = b - 1
	g = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if g == T {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	goto H
I:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	s = 0
	t = c + 8
	i = base.F64_convert_i32_s(r)
	aA = m.G0
	h = aA - 16
	m.G0 = h
	if base.B2i32(base.F64_ge(i, float64(-2.147483648e+09)) == s)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(i)&9223372036854775807))|(base.B2i32(base.F64_le(i, float64(2.147483647e+09)) == s)|base.F64_ne(i, base.F64_trunc(i))) == s {
		goto aa
	}
	aF = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if aF&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aG = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 6
	*(*int64)(unsafe.Add(a, _consts[75])) = 94489280506
	aH = 101
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(aH)
	*(*int32)(unsafe.Add(a, _consts[77])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[78])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[79])) = 9
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	m.StepsLeft = b - 1
	Fn10886(m, i, h+4)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ))) = uint8(aK)
ab:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = 8464644
	m.StepsLeft = b - 1
	Fn11038(m, l0, 746, c, 1)
	a = m.M
	b = m.StepsLeft
	o = s
	goto f
aa:
	W = c + 39
	D = base.I32_trunc_sat_f64_s(i)
	if 0 <= D {
		goto ac
	}
	aB = 45
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aB)
	u = 0 - D
	E = c + 9
ad:
	X = W - E
	if X <= 9 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	aD = Fn622(m, E, u)
	a = m.M
	b = m.StepsLeft
	aa = aD
ag:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aE)
	goto ab
ac:
	u = D
	E = t
	goto ad
ae:
	Y = 1
	Z = int32(uint32((32-base.I32_clz(u|Y))*1233) >> 12)
	aC = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[81])))
	if X < Z-base.B2i32(uint32(u) < uint32(aC))+Y {
		aa = W
		goto ag
	}
	goto af
J:
	ab = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 752, ab, 1)
	a = m.M
	b = m.StepsLeft
	o = ab
	goto f
K:
	o = 0
	goto f
L:
	ad = 13
	goto M
N:
	w = ae - 52
	goto O
P:
	k = 4
	goto Q
g:
	x = G
	goto S
c:
	m.StepsLeft = b - 1
	aU = Fn5977(m, l0, w+8576803, k, 0)
	a = m.M
	b = m.StepsLeft
	G = aU
	goto g
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[66])))
	if ao != 0 {
		G = ao
		goto g
	}
	goto c
R:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k == 0 {
		goto ah
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[67])))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[69]))))
	if k == 1 {
		goto ai
	}
	if base.I32_extend8_s(F) < 0 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[68]))))
	if ah == 255 {
		goto c
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[73]))))
	if ai < 0 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[68]))))
	if aj == 255 {
		goto c
	}
	ak = ag + ah<<8 + aj<<2
aj:
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 0 {
		goto c
	}
	G = al
	goto g
ai:
	ak = ag + F<<2 + 16384
	goto aj
T:
	*(*int64)(unsafe.Add(a, uint32(l3))) = base.I64_extend_i32_u(x) | -489626271744
	goto U
V:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	Fn349(m, aY)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn349(m, a1)
	a = m.M
	b = m.StepsLeft
	goto Y
}
func Fn7798(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, bx, b, by, k, S, T, l, bz, U, V, W, bA, X, Y, Z int32
	var bB, aa, ab, ac, ad, bC, bD, ae, j, af, ag, n, bE, ah, ai, aj int32
	var bF, ak, al, am, bG, an, ao, ap, aq, bH, bI, p, q, bJ, g, ar int32
	var F, bK, r, G, as, at, au, bL, bM, av, bN, bO, bP, bQ, bR, bS int32
	var bT, aw, bU, ax, ay, bV, s, t, bW, h, az, H, bX, u, I, aA int32
	var aB, aC, bY, bZ, aD, b0, b1, b2, b3, b4, b5, b6, aE, b7, aF, aG int32
	var e, aH, aI, b8, aJ, d, b9, ca, aK, J, cb, cc, cd, aL, ce, cf int32
	var K, cg, aM, aN, aO, aP, ch, ci, L, cj, aQ, aR, aS, aT, ck, cl int32
	var N, cm, aU, aV, aW, O, cn, aX, aY, aZ, a0, co, cp, v, cq, a1 int32
	var a2, a3, cr, a4, a5, a6, a7, cs, ct, P, cu, a8, a9, ba, w, cv int32
	var bb, bc, bd, cw, be, bf, bg, bh, cx, cy, o, cz, bi, bj, bk, cA int32
	var bl, bm, bn, cB, bo, bp, bq, br, cC, cD, f, x, y, cE, i, bs int32
	var Q, cF, z, R, bt, bu, bv, cG, cH, bw, cI, cJ, cK, cL, cM, cN int32
	var cO, A int32
	var B, C, D int64
	E = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	if base.F64_le(l1, float64(2.147483647e+09))&base.F64_ge(l1, float64(-2.147483648e+09)) == E {
		goto g
	}
	if base.F64_le(l2, float64(12))&base.F64_ge(l2, float64(1)) == 0 {
		goto h
	}
	aE = base.I32_trunc_sat_f64_s(l1)
	b7 = base.I32_rem_s(aE, int32(100))
	if b7 != 0 {
		goto i
	}
	aF = 15
j:
	if aF&aE != 0 {
		goto k
	}
	aG = 25534637
l:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_trunc_sat_f64_s(l2)+aG))))
	if base.F64_ge(l3, float64(1)) != 0 {
		goto m
	}
n:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	aI = b + 96
	b8 = 49
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(b8)
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b+97))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	d = b + 80
	if uint32(e) <= 999999 {
		goto o
	}
	if uint32(e) <= 99999999 {
		goto p
	}
	P = base.I32_div_u_s(e, int32(100000000))
	if uint32(e) <= 999999999 {
		goto q
	}
	o = 1
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(o)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cz)
	bi = e - P*100000000
	bj = 1000000
	bk = base.I32_div_u_s(bi, bj)
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<(uint(o)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cA)
	bl = bi - bk*bj
	bm = 10000
	bn = base.I32_div_u_s(bl, bm)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(bn<<(uint(o)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cB)
	bo = bl - bn*bm
	bp = 65535
	bq = 100
	br = base.I32_div_u_s(bo&bp, bq)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(br<<(uint(o)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cC)
	cD = int32(*(*uint16)(unsafe.Add(a, uint32((bo-br*bq)&bp<<(uint(o)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(cD)
	f = b + 90
a:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	y = b + 48
	cE = m.G0
	i = cE - 16
	m.G0 = i
	if base.B2i32(base.F64_ge(l3, float64(-2.147483648e+09)) == x)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l3)&9223372036854775807))|(base.B2i32(base.F64_le(l3, float64(2.147483647e+09)) == x)|base.F64_ne(l3, base.F64_trunc(l3))) == x {
		goto r
	}
	cJ = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if cJ&1 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	cK = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if cK == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 6
	*(*int64)(unsafe.Add(a, _consts[75])) = 94489280506
	cL = 101
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(cL)
	*(*int32)(unsafe.Add(a, _consts[77])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[78])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[79])) = 9
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	m.StepsLeft = c - 1
	Fn10886(m, l3, i+4)
	a = m.M
	c = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(cM+cN))) = uint8(cO)
s:
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = 8399302
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	m.StepsLeft = c - 1
	Fn11038(m, l0, 754, b, 1)
	a = m.M
	c = m.StepsLeft
	A = aH
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return A
g:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+97)) = 0
	by = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(by)
	k = b + 97
	S = -2147483648
	T = base.I32_div_u_s(S, int32(100000000))
	l = 1
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(l)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bz)
	U = S - T*100000000
	V = 1000000
	W = base.I32_div_u_s(U, V)
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(l)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(bA)
	X = U - W*V
	Y = 10000
	Z = base.I32_div_u_s(X, Y)
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<(uint(l)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(bB)
	aa = X - Z*Y
	ab = 65535
	ac = 100
	ad = base.I32_div_u_s(aa&ab, ac)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<(uint(l)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bC)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32((aa-ad*ac)&ab<<(uint(l)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(bD)
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b+107))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	j = b + 80
	af = 2147483647
	ag = base.I32_div_u_s(af, int32(100000000))
	n = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<(uint(n)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bE)
	ah = af - ag*100000000
	ai = 1000000
	aj = base.I32_div_u_s(ah, ai)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<(uint(n)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(bF)
	ak = ah - aj*ai
	al = 10000
	am = base.I32_div_u_s(ak, al)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(am<<(uint(n)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(bG)
	an = ak - am*al
	ao = 65535
	ap = 100
	aq = base.I32_div_u_s(an&ao, ap)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<(uint(n)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bH)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32((an-aq*ap)&ao<<(uint(n)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(bI)
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b+90))) = uint8(p)
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	q = b + 48
	bJ = m.G0
	g = bJ - 16
	m.G0 = g
	if base.B2i32(base.F64_ge(l1, float64(-2.147483648e+09)) == p)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807))|(base.B2i32(base.F64_le(l1, float64(2.147483647e+09)) == p)|base.F64_ne(l1, base.F64_trunc(l1))) == p {
		goto t
	}
	bO = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if bO&1 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	bP = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if bP == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 6
	*(*int64)(unsafe.Add(a, _consts[75])) = 94489280506
	bQ = 101
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(bQ)
	*(*int32)(unsafe.Add(a, _consts[77])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[78])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[79])) = 9
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	m.StepsLeft = c - 1
	Fn10886(m, l1, g+4)
	a = m.M
	c = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(bR+bS))) = uint8(bT)
u:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8464644
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 96
	m.StepsLeft = c - 1
	Fn11038(m, l0, 754, b+32, 1)
	a = m.M
	c = m.StepsLeft
	A = E
	goto b
t:
	ar = b + 79
	F = base.I32_trunc_sat_f64_s(l1)
	if 0 <= F {
		goto v
	}
	bK = 45
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bK)
	r = 0 - F
	G = b + 49
w:
	as = ar - G
	if as <= 9 {
		goto x
	}
y:
	m.StepsLeft = c - 1
	bM = Fn622(m, G, r)
	a = m.M
	c = m.StepsLeft
	av = bM
z:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bN)
	goto u
v:
	r = F
	G = q
	goto w
x:
	at = 1
	au = int32(uint32((32-base.I32_clz(r|at))*1233) >> 12)
	bL = *(*int32)(unsafe.Add(a, uint32(au<<2)+uint32(_consts[81])))
	if as < au-base.B2i32(uint32(r) < uint32(bL))+at {
		av = ar
		goto z
	}
	goto y
h:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	aw = b + 96
	bU = 49
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bU)
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(b+97))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ay = b + 80
	bV = int32(*(*uint16)(unsafe.Add(a, _consts[82])))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(bV)
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b+82))) = uint8(s)
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	t = b + 48
	bW = m.G0
	h = bW - 16
	m.G0 = h
	if base.B2i32(base.F64_ge(l2, float64(-2.147483648e+09)) == s)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(l2)&9223372036854775807))|(base.B2i32(base.F64_le(l2, float64(2.147483647e+09)) == s)|base.F64_ne(l2, base.F64_trunc(l2))) == s {
		goto A
	}
	b1 = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if b1&1 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	b2 = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if b2 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 6
	*(*int64)(unsafe.Add(a, _consts[75])) = 94489280506
	b3 = 101
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(b3)
	*(*int32)(unsafe.Add(a, _consts[77])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[78])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[79])) = 9
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	m.StepsLeft = c - 1
	Fn10886(m, l2, h+4)
	a = m.M
	c = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b4+b5))) = uint8(b6)
B:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8488334
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	m.StepsLeft = c - 1
	Fn11038(m, l0, 754, b+16, 1)
	a = m.M
	c = m.StepsLeft
	A = E
	goto b
A:
	az = b + 79
	H = base.I32_trunc_sat_f64_s(l2)
	if 0 <= H {
		goto C
	}
	bX = 45
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bX)
	u = 0 - H
	I = b + 49
D:
	aA = az - I
	if aA <= 9 {
		goto E
	}
F:
	m.StepsLeft = c - 1
	bZ = Fn622(m, I, u)
	a = m.M
	c = m.StepsLeft
	aD = bZ
G:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(b0)
	goto B
C:
	u = H
	I = t
	goto D
E:
	aB = 1
	aC = int32(uint32((32-base.I32_clz(u|aB))*1233) >> 12)
	bY = *(*int32)(unsafe.Add(a, uint32(aC<<2)+uint32(_consts[81])))
	if aA < aC-base.B2i32(uint32(u) < uint32(bY))+aB {
		aD = az
		goto G
	}
	goto F
i:
	aF = 3
	goto j
k:
	aG = 25534624
	goto l
m:
	if base.F64_le(l3, base.F64_convert_i32_u(e)) != 0 {
		A = 1
		goto b
	}
	goto n
o:
	if uint32(e) <= 9999 {
		goto H
	}
	K = base.I32_div_u_s(e, int32(10000))
	if uint32(e) <= 99999 {
		goto I
	}
	L = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(K<<(uint(L)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cj)
	aQ = e - K*10000
	aR = 65535
	aS = 100
	aT = base.I32_div_u_s(aQ&aR, aS)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<(uint(L)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ck)
	cl = int32(*(*uint16)(unsafe.Add(a, uint32((aQ-aT*aS)&aR<<(uint(L)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cl)
	f = b + 86
	goto a
H:
	if uint32(e) <= 99 {
		goto J
	}
	aK = e & 65535
	J = base.I32_div_u_s(aK, int32(100))
	if uint32(e) <= 999 {
		goto K
	}
	aL = 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(J<<(uint(aL)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ce)
	cf = int32(*(*uint16)(unsafe.Add(a, uint32((e-J*100)&65535<<(uint(aL)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cf)
	f = b + 84
	goto a
J:
	if !(uint32(e) <= 9) {
		ca = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ca)
		f = b + 82
		goto a
	}
	b9 = e | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b9)
	f = b + 81
	goto a
K:
	cb = J | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cb)
	cc = base.I32_rem_u_s(aK, int32(100))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(cc<<1)+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(cd)
	f = b + 83
	goto a
I:
	cg = K | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cg)
	aM = base.I32_rem_u_s(e, int32(10000))
	aN = 100
	aO = base.I32_div_u_s(aM, aN)
	aP = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(aP)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(ch)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32((aM-aO*aN)&65535<<(uint(aP)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(ci)
	f = b + 85
	goto a
p:
	N = base.I32_div_u_s(e, int32(1000000))
	if !(uint32(e) <= 9999999) {
		v = 1
		cq = int32(*(*uint16)(unsafe.Add(a, uint32(N<<(uint(v)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cq)
		a1 = e - N*1000000
		a2 = 10000
		a3 = base.I32_div_u_s(a1, a2)
		cr = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<(uint(v)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cr)
		a4 = a1 - a3*a2
		a5 = 65535
		a6 = 100
		a7 = base.I32_div_u_s(a4&a5, a6)
		cs = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<(uint(v)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cs)
		ct = int32(*(*uint16)(unsafe.Add(a, uint32((a4-a7*a6)&a5<<(uint(v)%32))+uint32(_consts[0]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ct)
		f = b + 88
		goto a
	}
	cm = N + 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cm)
	aU = base.I32_rem_u_s(e, int32(1000000))
	aV = 10000
	aW = base.I32_div_u_s(aU, aV)
	O = 1
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<(uint(O)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(cn)
	aX = aU - aW*aV
	aY = 65535
	aZ = 100
	a0 = base.I32_div_u_s(aX&aY, aZ)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<(uint(O)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(co)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32((aX-a0*aZ)&aY<<(uint(O)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(cp)
	f = b + 87
	goto a
q:
	cu = P | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cu)
	a8 = base.I32_rem_u_s(e, int32(100000000))
	a9 = 1000000
	ba = base.I32_div_u_s(a8, a9)
	w = 1
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<(uint(w)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(cv)
	bb = a8 - ba*a9
	bc = 10000
	bd = base.I32_div_u_s(bb, bc)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<(uint(w)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(cw)
	be = bb - bd*bc
	bf = 65535
	bg = 100
	bh = base.I32_div_u_s(be&bf, bg)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<(uint(w)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(cx)
	cy = int32(*(*uint16)(unsafe.Add(a, uint32((be-bh*bg)&bf<<(uint(w)%32))+uint32(_consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+7)) = uint16(cy)
	f = b + 89
	goto a
r:
	bs = b + 79
	Q = base.I32_trunc_sat_f64_s(l3)
	if 0 <= Q {
		goto L
	}
	cF = 45
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cF)
	z = 0 - Q
	R = b + 49
M:
	bt = bs - R
	if bt <= 9 {
		goto N
	}
f:
	m.StepsLeft = c - 1
	cH = Fn622(m, R, z)
	a = m.M
	c = m.StepsLeft
	bw = cH
O:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(cI)
	goto s
L:
	z = Q
	R = y
	goto M
N:
	bu = 1
	bv = int32(uint32((32-base.I32_clz(z|bu))*1233) >> 12)
	cG = *(*int32)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[81])))
	if bt < bv-base.B2i32(uint32(z) < uint32(cG))+bu {
		bw = bs
		goto O
	}
	goto f
	goto f
}
func Fn7800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ab, b, E, F, G, ac, ad, h, r, H, s, I, t, J, ae int32
	var K, af, u, ag, ah, ai, L, v, i, N, j, w, aj, e, O, x int32
	var ak, k, y, P, Q, R, al, am, S, an, ao, ap, aq, ar, as, at int32
	var l, z, au, f, T, A, av, n, B, U, V, W, aw, ax, X, ay int32
	var az, aA, aB, aC, aD, aE, Y, aF, C, aG, Z, aH, aa, aI, aJ, aK int32
	var D, o int32
	var d float64
	var p, q int64
	g = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = E & 256
	if F == g {
		L = g
		goto c
	}
	if 16 <= uint32(l1) {
		goto g
	}
	G = 1
	ac = *(*int32)(unsafe.Add(a, uint32((l1-G)&255<<2)+uint32(_consts[84])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	r = h & G
	if r != 0 {
		goto h
	}
	H = 0
i:
	s = int32(uint32(h) >> 1)
	if uint32(s) <= uint32(r^13) {
		goto j
	}
	I = 0
k:
	if 2 <= uint32(h) {
		goto l
	}
	t = 0
m:
	if int32(uint32(ad)>>(uint(t)%32))&1 != 0 {
		L = t
		goto c
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(J)
	ae = 77
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ae)
	if r != 0 {
		goto n
	}
	K = J
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(K)
	af = base.I32_rem_u_s(s, int32(10))
	u = 48
	ag = af | u
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(ag)
	ah = base.I32_div_u_s(h, int32(20))
	ai = ah + u
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + u
	m.StepsLeft = c - 1
	Fn11038(m, l0, 747, b+32, 3)
	a = m.M
	c = m.StepsLeft
	o = g
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return o
p:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if E&128 == 0 {
		D = g
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)+24))
	v = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == v)|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == v)|base.F64_ne(d, base.F64_trunc(d))) == v {
		goto q
	}
	i = 0
r:
	if 16 <= uint32(l1) {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32((l1-1)&255<<2)+uint32(_consts[83])))
	if base.B2i32(0 < i)&base.B2i32(i <= N) != 0 {
		D = i
		goto b
	}
	if l3 == 1 {
		goto s
	}
	if F == 0 {
		D = N
		goto b
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	l = b + 48
	z = 0
	au = m.G0
	f = au - 16
	m.G0 = f
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == z)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == z)|base.F64_ne(d, base.F64_trunc(d))) == z {
		goto t
	}
	az = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if az&1 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	aA = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if aA == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 6
	*(*int64)(unsafe.Add(a, _consts[75])) = 94489280506
	aB = 101
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(aB)
	*(*int32)(unsafe.Add(a, _consts[77])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[78])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[79])) = 9
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	m.StepsLeft = c - 1
	Fn10886(m, d, f+4)
	a = m.M
	c = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+aD))) = uint8(aE)
u:
	m.G0 = f + 16
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(Y)
	aF = 77
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(aF)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	aG = base.I32_div_u_s(C, int32(20))
	Z = 48
	aH = aG + Z
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aH)
	aa = 1
	aI = (Y - C&aa) & 76
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(aI)
	aJ = base.I32_rem_u_s(int32(uint32(C)>>(uint(aa)%32)), int32(10))
	aK = aJ | Z
	*(*uint8)(unsafe.Add(a, uint32(b)+45)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 43
	m.StepsLeft = c - 1
	Fn11038(m, l0, 751, b+16, 3)
	a = m.M
	c = m.StepsLeft
	o = g
	goto a
h:
	H = 13
	goto i
j:
	I = H + s
	goto k
l:
	t = I
	goto m
n:
	K = 76
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l4))) = L
	o = 1
	goto a
q:
	i = base.I32_trunc_sat_f64_s(d)
	goto r
s:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	j = b + 48
	w = 0
	aj = m.G0
	e = aj - 16
	m.G0 = e
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == w)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == w)|base.F64_ne(d, base.F64_trunc(d))) == w {
		goto v
	}
	ao = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ao&1 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ap = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if ap == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = 6
	*(*int64)(unsafe.Add(a, _consts[75])) = 94489280506
	aq = 101
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(aq)
	*(*int32)(unsafe.Add(a, _consts[77])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[78])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[79])) = 9
	*(*int32)(unsafe.Add(a, _consts[80])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	m.StepsLeft = c - 1
	Fn10886(m, d, e+4)
	a = m.M
	c = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+as))) = uint8(at)
w:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = 8488334
	m.StepsLeft = c - 1
	Fn11038(m, l0, 746, b, 1)
	a = m.M
	c = m.StepsLeft
	o = g
	goto a
v:
	O = b + 79
	x = base.I32_trunc_sat_f64_s(d)
	if 0 <= x {
		goto x
	}
	ak = 45
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ak)
	k = 0 - x
	y = b + 49
y:
	P = O - y
	if P <= 9 {
		goto z
	}
A:
	m.StepsLeft = c - 1
	am = Fn622(m, y, k)
	a = m.M
	c = m.StepsLeft
	S = am
B:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(an)
	goto w
x:
	k = x
	y = j
	goto y
z:
	Q = 1
	R = int32(uint32((32-base.I32_clz(k|Q))*1233) >> 12)
	al = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[81])))
	if P < R-base.B2i32(uint32(k) < uint32(al))+Q {
		S = O
		goto B
	}
	goto A
t:
	T = b + 79
	A = base.I32_trunc_sat_f64_s(d)
	if 0 <= A {
		goto C
	}
	av = 45
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(av)
	n = 0 - A
	B = b + 49
D:
	U = T - B
	if U <= 9 {
		goto E
	}
f:
	m.StepsLeft = c - 1
	ax = Fn622(m, B, n)
	a = m.M
	c = m.StepsLeft
	X = ax
F:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ay)
	goto u
C:
	n = A
	B = l
	goto D
E:
	V = 1
	W = int32(uint32((32-base.I32_clz(n|V))*1233) >> 12)
	aw = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[81])))
	if U < W-base.B2i32(uint32(n) < uint32(aw))+V {
		X = T
		goto F
	}
	goto f
	goto f
}
func Fn7811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, al, c, C, D, E, F, G, am, H, j, I, n, d, v, an int32
	var J, o, K, ao, ap, aq, L, N, ar, as, O, at, au, av, aw, P int32
	var p, Q, k, R, S, ax, ay, az, aA, f, w, aB, T, q, U, aC int32
	var aD, aE, V, r, W, X, aF, aG, aH, g, x, aI, Y, s, Z, aJ int32
	var aK, aL, aa, y, z, aM, aN, aO, l, e, ab, aP, aQ, ac, aR, t int32
	var ad, ae, aS, af, aT, aU, h int32
	var ag, aV, u, A, ah, ai, aW, B, aj, aX, ak, aY int64
	i = 0
	al = m.G0
	c = al - 80
	m.G0 = c
	ag = *(*int64)(unsafe.Add(a, uint32(l4)))
	if 18446744069414584320 <= uint64(ag-2147483648) {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 753, 0, 1)
	a = m.M
	b = m.StepsLeft
	h = i
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return h
h:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if G != 0 {
		goto j
	}
	j = F
k:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	aV = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aV
	m.StepsLeft = b - 1
	n = Fn7812(m, l0, l1, l2, c+32, H, 1, l5)
	a = m.M
	b = m.StepsLeft
	if n == I {
		h = i
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if u == 0 {
		goto l
	}
	if 0 < u {
		goto m
	}
	if 16 <= uint32(l1) {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[85])))
	f = n
	w = j
	B = u
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G0
	T = 16
	q = aB - T
	m.G0 = q
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U+9))))
	m.StepsLeft = b - 1
	Fn347(m, q+3, aC, aD, f)
	a = m.M
	b = m.StepsLeft
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	m.G0 = q + T
	aj = B + base.I64_extend_i32_u(aE)
	if 0 < aj {
		g = f
		x = w
		ak = B
		goto c
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	r = 1
	W = w - r
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = W
	aX = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aX
	m.StepsLeft = b - 1
	X = Fn7817(m, l0, l1, l2, c+24, aA, r, V)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aF))), base.Ui32(r)))
	if aG == r {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		f = X
		w = W
		B = aj
		goto n
	}
	h = i
	goto a
f:
	C = base.I32_wrap_i64(ag)
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = C + E
	G = base.B2i32(C < D) ^ base.B2i32(F < E)
	if G == D {
		goto i
	}
	goto g
j:
	j = 0
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l6))) = ad
	aS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	af = 1
	aT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aS))), base.Ui32(af)))
	if aT == af {
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	h = 1
	goto a
l:
	t = n
	ad = j
	ae = H
	goto d
c:
	aI = m.G0
	Y = 16
	s = aI - Y
	m.G0 = s
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Z+9))))
	m.StepsLeft = b - 1
	Fn347(m, s+3, aJ, aK, g)
	a = m.M
	b = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+15)))
	m.G0 = s + Y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aa
	aY = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aY
	y = 1
	m.StepsLeft = b - 1
	z = Fn7817(m, l0, l1, l2, c+16, aL+base.I32_wrap_i64(ak), y, aa)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aM))), base.Ui32(y)))
	if aN == y {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		h = i
		goto a
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l
	e = c + 44
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 53
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 54
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	m.StepsLeft = b - 1
	Fn363(m, z, e)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if 3 < uint32(aQ) {
		goto u
	}
	ac = 0
v:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	t = z
	ad = x
	ae = (aP-48)&255 + ac + (aR-48)&255*10
	goto d
m:
	d = n
	v = j
	A = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = m.G0
	J = 16
	o = an - J
	m.G0 = o
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(K+9))))
	m.StepsLeft = b - 1
	Fn347(m, o+3, ao, ap, d)
	a = m.M
	b = m.StepsLeft
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	m.G0 = o + J
	ah = A + base.I64_extend_i32_u(aq)
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if N != ar {
		goto e
	}
	switch N - 1 {
	case 0, 2:
		goto x
	case 1, 3:
		goto y
	default:
	case 5:
		goto z
	case 7:
		goto A
	}
B:
	p = 12
b:
	ai = base.I64_extend_i32_u(p)
	if ah <= ai {
		g = d
		x = v
		ak = A
		goto c
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	k = 1
	R = v + k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = R
	aW = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aW
	m.StepsLeft = b - 1
	S = Fn7817(m, l0, l1, l2, c+8, k, k, Q)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ax))), base.Ui32(k)))
	if ay == k {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		d = S
		v = R
		A = ah + (ai ^ -1)
		goto w
	}
	h = i
	goto a
x:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if av<<3&8|int32(uint32(aw)>>5) != 0 {
		goto E
	}
	P = 12
F:
	p = P
	goto b
e:
	m.StepsLeft = b - 1
	Fn197(m, 21525133, 75, 21525252)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L+9))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if at != au {
		goto e
	}
	goto B
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if 6 < uint32(as) {
		goto G
	}
	O = 12
H:
	p = O
	goto b
y:
	p = 13
	goto b
G:
	O = 13
	goto H
E:
	P = 13
	goto F
C:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn349(m, az)
	a = m.M
	b = m.StepsLeft
	goto D
o:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn349(m, aH)
	a = m.M
	b = m.StepsLeft
	goto p
s:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn349(m, aO)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	ac = 13
	goto v
q:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	Fn349(m, aU)
	a = m.M
	b = m.StepsLeft
	goto r
}
func Fn7916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, f, g, h, i, j, k, l, n, o, a int64
	var z, d int32
	var p, q, r, s, t, u, v, w, x, y float64
	c = -536870912001
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = *(*int32)(unsafe.Add(b, uint32(z-8)))
	e = *(*int64)(unsafe.Add(b, uint32(d+16)))
	if uint64(e) < 18446743528248705024 {
		goto c
	}
	p = base.F64_convert_i32_s(base.I32_wrap_i64(e))
d:
	if base.F64_lt(p, float64(0)) != 0 {
		a = c
		goto a
	}
	if base.F64_gt(p, float64(0)) != 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(b, uint32(d+24)))
	if uint64(f) < 18446743528248705024 {
		goto e
	}
	q = base.F64_convert_i32_s(base.I32_wrap_i64(f))
f:
	if base.F64_lt(q, float64(0)) != 0 {
		a = c
		goto a
	}
	if base.F64_gt(q, float64(0)) != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(b, uint32(d+32)))
	if uint64(g) < 18446743528248705024 {
		goto g
	}
	r = base.F64_convert_i32_s(base.I32_wrap_i64(g))
h:
	if base.F64_lt(r, float64(0)) != 0 {
		a = c
		goto a
	}
	if base.F64_gt(r, float64(0)) != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(b, uint32(d+40)))
	if uint64(h) < 18446743528248705024 {
		goto i
	}
	s = base.F64_convert_i32_s(base.I32_wrap_i64(h))
j:
	if base.F64_lt(s, float64(0)) != 0 {
		a = c
		goto a
	}
	if base.F64_gt(s, float64(0)) != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(b, uint32(d+48)))
	if uint64(i) < 18446743528248705024 {
		goto k
	}
	t = base.F64_convert_i32_s(base.I32_wrap_i64(i))
l:
	if base.F64_lt(t, float64(0)) != 0 {
		a = c
		goto a
	}
	if base.F64_gt(t, float64(0)) != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(b, uint32(d+56)))
	if uint64(j) < 18446743528248705024 {
		goto m
	}
	u = base.F64_convert_i32_s(base.I32_wrap_i64(j))
n:
	if base.F64_lt(u, float64(0)) != 0 {
		a = c
		goto a
	}
	if base.F64_gt(u, float64(0)) != 0 {
		goto b
	}
	k = *(*int64)(unsafe.Add(b, uint32(d - -64)))
	if uint64(k) < 18446743528248705024 {
		goto o
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(k))
p:
	if base.F64_lt(v, float64(0)) != 0 {
		a = c
		goto a
	}
	if base.F64_gt(v, float64(0)) != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(b, uint32(d+72)))
	if uint64(l) < 18446743528248705024 {
		goto q
	}
	w = base.F64_convert_i32_s(base.I32_wrap_i64(l))
r:
	if base.F64_lt(w, float64(0)) != 0 {
		a = c
		goto a
	}
	if base.F64_gt(w, float64(0)) != 0 {
		goto b
	}
	n = *(*int64)(unsafe.Add(b, uint32(d+80)))
	if uint64(n) < 18446743528248705024 {
		goto s
	}
	x = base.F64_convert_i32_s(base.I32_wrap_i64(n))
t:
	if base.F64_lt(x, float64(0)) != 0 {
		a = c
		goto a
	}
	if base.F64_gt(x, float64(0)) != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(b, uint32(d+88)))
	if uint64(o) < 18446743528248705024 {
		goto u
	}
	y = base.F64_convert_i32_s(base.I32_wrap_i64(o))
v:
	if base.F64_lt(y, float64(0)) != 0 {
		a = c
		goto a
	}
	if base.F64_gt(y, float64(0)) != 0 {
		a = -541165879295
		goto a
	}
	a = -541165879296
a:
	*(*int64)(unsafe.Add(b, uint32(z-16))) = a
	return 1
c:
	p = base.F64_reinterpret_i64(e)
	goto d
b:
	a = -541165879295
	goto a
e:
	q = base.F64_reinterpret_i64(f)
	goto f
g:
	r = base.F64_reinterpret_i64(g)
	goto h
i:
	s = base.F64_reinterpret_i64(h)
	goto j
k:
	t = base.F64_reinterpret_i64(i)
	goto l
m:
	u = base.F64_reinterpret_i64(j)
	goto n
o:
	v = base.F64_reinterpret_i64(k)
	goto p
q:
	w = base.F64_reinterpret_i64(l)
	goto r
s:
	x = base.F64_reinterpret_i64(n)
	goto t
u:
	y = base.F64_reinterpret_i64(o)
	goto v
}
func Fn8315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var v, b, w, i, o, p, x, q, r, j, s, y, z, k, t, l int32
	var c, g, A, B, d, C, u, n, h, D, E, F, G, H, e int64
	v = m.G0
	b = v - 80
	m.G0 = b
	w = 31322
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(w)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = i + 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(p) < uint32(o) {
		goto b
	}
	if uint32(p) <= uint32(i) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = x + i
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r == 90 {
		j = b + 8
		goto c
	}
	if r != 122 {
		j = b + 10
		goto c
	}
	j = b + 9
c:
	if j-(b+8) != 2 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch z - 43 {
	case 0:
		k = b + 8
		goto d
	default:
	case 2:
		goto g
	}
	k = b + 10
d:
	t = b + 8
	if k-t == 2 {
		goto b
	}
	m.StepsLeft = f - 1
	Fn8264(m, t, l1)
	a = m.M
	f = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l != 0 {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+45)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+69))
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
a:
	m.G0 = b + 80
	m.StepsLeft = f
	return
e:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 781
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	if l2 != 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
		s = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
		y = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(y)
		*(*int64)(unsafe.Add(a, uint32(b)+21)) = g
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
		A = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 799
	goto a
g:
	k = b + 9
	goto d
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	goto a
}
func Fn8317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, ar, I, j, e, as, q, d, J, c, at, r, K, L, s, N int32
	var O, P, t, y, k, Q, z, A, R, g, S, T, h, U, V, W int32
	var X, Y, i, l, Z, B, aa, au, n, C, b, av, aw, f, u, D int32
	var o, E, ab, ac, ad, ae, af, ag, v, ax, w, F, ay, p, G, ah int32
	var ai, aj, ak, al, am, an, ao, x, ap, aq int32
	_ = ax
	H = 0
	ar = m.G0
	I = 16
	j = ar - I
	m.G0 = j
	e = j + 8
	as = m.G0
	q = as - I
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = d + 4
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(c) < uint32(J) {
		goto d
	}
	if uint32(c) <= uint32(d) {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = at + d<<1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if 9 < uint32((K-48)&65535) {
		goto d
	}
	L = c - d
	if uint32(L) <= uint32(c) {
		goto m
	}
	s = 0
n:
	if s == 1 {
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	if 9 < uint32((N-48)&65535) {
		goto d
	}
	if s == 2 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(r+4))))
	if 9 < uint32((O-48)&65535) {
		goto d
	}
	if s == 3 {
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(r+6))))
	if 9 < uint32((P-48)&65535) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	t = 15
	y = 10
	*(*int32)(unsafe.Add(a, uint32(e))) = ((K&t*y+N&t)*y+O&t)*y + P&t
e:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aa != 0 {
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = n + 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < uint32(C) {
		f = n
		u = H
		goto i
	}
	if uint32(b) <= uint32(n) {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av+n<<1))))
	if aw != 45 {
		f = n
		u = H
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	f = C
	u = 1
i:
	D = 767
	o = f + 2
	if uint32(b) < uint32(o) {
		w = D
		goto g
	}
	if uint32(b) <= uint32(f) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = E + f<<1
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if 9 < uint32((ac-48)&65535) {
		w = D
		goto g
	}
	ad = b - f
	if uint32(ad) <= uint32(b) {
		goto p
	}
	ae = 0
q:
	if ae == 1 {
		goto c
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ab+2))))
	if 9 < uint32((af-48)&65535) {
		w = D
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	ag = 15
	v = ac&ag*10 + af&ag
	ax = base.B2i32(uint32(v-1) < 12)
	if uint32(v-1) < 12 {
		goto r
	}
	w = 773
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
f:
	m.G0 = j + 16
	return
a:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = d + 1
	if uint32(c) < uint32(k) {
		goto j
	}
	if uint32(c) <= uint32(d) {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(Q+d<<1))))
	switch z - 43 {
	case 0:
		A = q + 14
		goto k
	default:
	case 2:
		goto s
	}
	A = q + 16
k:
	if A-(q+14) == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	R = d + 7
	if uint32(c) < uint32(R) {
		goto b
	}
	if uint32(c) <= uint32(k) {
		goto a
	}
	g = Q + k<<1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if 9 < uint32((S-48)&65535) {
		goto b
	}
	T = c - k
	if uint32(T) <= uint32(c) {
		goto t
	}
	h = 0
u:
	if h == 1 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if 9 < uint32((U-48)&65535) {
		goto b
	}
	if h == 2 {
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if 9 < uint32((V-48)&65535) {
		goto b
	}
	if h == 3 {
		goto a
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	if 9 < uint32((W-48)&65535) {
		goto b
	}
	if h == 4 {
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(g+8))))
	if 9 < uint32((X-48)&65535) {
		goto b
	}
	if h == 5 {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g+10))))
	if 9 < uint32((Y-48)&65535) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	i = 15
	l = 10
	Z = ((((S&i*l+U&i)*l+V&i)*l+W&i)*l+X&i)*l + Y&i
	if z != 43 {
		goto v
	}
	B = Z
w:
	if B|base.B2i32(z == 43) == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	goto e
m:
	s = L
	goto n
j:
	*(*int64)(unsafe.Add(a, uint32(e))) = 3289944948736
	goto e
s:
	A = q + 15
	goto k
b:
	*(*int64)(unsafe.Add(a, uint32(e))) = 3285649981440
	goto e
t:
	h = T
	goto u
v:
	B = 0 - Z
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = 3281355014144
	goto e
c:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	goto f
r:
	F = f + 3
	if uint32(F) <= uint32(b) {
		goto y
	}
z:
	if u != 0 {
		goto l
	}
	p = o
A:
	G = 768
	ah = p + 2
	if uint32(b) < uint32(ah) {
		x = G
		goto h
	}
	if uint32(b) <= uint32(p) {
		goto c
	}
	ai = E + p<<1
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if 9 < uint32((aj-48)&65535) {
		x = G
		goto h
	}
	ak = b - p
	if uint32(ak) <= uint32(b) {
		goto B
	}
	al = 0
C:
	if al == 1 {
		goto c
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(ai+2))))
	if 9 < uint32((am-48)&65535) {
		x = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	an = 15
	ao = aj&an*10 + am&an
	if uint32(ao-1) < 31 {
		goto D
	}
	x = 774
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	goto f
p:
	ae = ad
	goto q
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 3453153705984
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	if u != 0 {
		p = F
		goto A
	}
	goto l
y:
	if uint32(b) <= uint32(o) {
		goto c
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(E+o<<1))))
	if ay == 45 {
		goto E
	}
	goto z
D:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	if uint32(v-1) < 12 {
		goto F
	}
	aq = ap
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	goto f
B:
	al = ak
	goto C
F:
	aq = v
	goto G
}
func Fn8319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var v, b, w, i, o, p, x, q, r, j, s, y, z, k, t, l int32
	var c, g, A, B, d, C, u, n, h, D, E, F, G, H, e int64
	v = m.G0
	b = v - 80
	m.G0 = b
	w = 31322
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(w)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = i + 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(p) < uint32(o) {
		goto b
	}
	if uint32(p) <= uint32(i) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = x + i<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if r == 90 {
		j = b + 8
		goto c
	}
	if r != 122 {
		j = b + 10
		goto c
	}
	j = b + 9
c:
	if j-(b+8) != 2 {
		goto f
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	switch z - 43 {
	case 0:
		k = b + 8
		goto d
	default:
	case 2:
		goto g
	}
	k = b + 10
d:
	t = b + 8
	if k-t == 2 {
		goto b
	}
	m.StepsLeft = f - 1
	Fn8265(m, t, l1)
	a = m.M
	f = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l != 0 {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+45)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	D = *(*int64)(unsafe.Add(a, uint32(b)+69))
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
a:
	m.G0 = b + 80
	m.StepsLeft = f
	return
e:
	*(*int32)(unsafe.Add(a, _consts[18])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 781
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	if l2 != 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
		s = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s
		y = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(y)
		*(*int64)(unsafe.Add(a, uint32(b)+21)) = g
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
		A = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
		B = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 799
	goto a
g:
	k = b + 9
	goto d
h:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	goto a
}
func Fn8519(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, an, c, R, ao, ap, aq, S, T, ar, as, at, au, r, av, g int32
	var aw, ax, s, U, ay, az, t, u, aA, aB, V, aC, W, aD, d, aE int32
	var aF, aG, aH, aI, aJ, X, n, o, Y, v, w, aK, aL, e, Z, aM int32
	var h, x, p, i, y, z, A, aN, aO, aa, ab, B, C, D, aP, aQ int32
	var ac, ad, E, F, ae, aR, aS, aT, aU, aV, G, aW, f, af, aX, j int32
	var H, q, k, I, J, K, aY, aZ, ag, ah, L, N, O, a0, a1, ai int32
	var aj, P, Q, ak, a2, al, a3, a4, a5, a6, am int32
	_ = az
	l = 0
	an = m.G0
	c = an - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l
	R = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 17
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(l)
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l < ao {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25543276
	*(*int64)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = l2
	m.StepsLeft = b - 1
	Fn8629(m, l1, c, c - -64, l3)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ap {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	S = 3
	if uint32(S) < uint32(aq-S) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32((ar&223-91)&255) < 230 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if uint32((as&223-91)&255) < 230 {
		goto a
	}
	at = base.AtomicLoad32_8u(m, int32(25954852), int32(0))
	if at&1 != 0 {
		goto c
	}
	au = 25954852
	r = 0
	av = m.G0
	g = av - 32
	m.G0 = g
	aw = base.AtomicLoad32_8u(m, au, r)
	if aw == r {
		goto t
	}
	V = r
u:
	m.G0 = g + 32
	if V == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = 25544384
	base.MemoryCopy(m, int32(25954764), int32(25544400), int32(88))
	aC = 25954852
	W = 0
	aD = m.G0
	d = aD - 48
	m.G0 = d
	aE = 1
	base.AtomicStore32_8(m, aC, W, aE)
	m.StepsLeft = b - 1
	aF = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aF == W {
		goto v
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
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if a6 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if uint32((n&223-91)&255) < 230 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if uint32((o&223-91)&255) < 230 {
		goto a
	}
	if uint32((o-97)&255) < 26 {
		goto w
	}
	Y = o
x:
	if uint32((n-97)&255) < 26 {
		goto y
	}
	v = n
z:
	w = base.I32_extend8_s(Y) + base.I32_extend8_s(v)*26 - 1755
	if w < 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>3)&536870908)+uint32(_consts[87])))
	if int32(uint32(aK)>>(uint(w)%32))&1 == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = aL + 2
	Z = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Z < aM {
		E = Z
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e <= h {
		E = 1
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = x + 1
	i = e + h
	if base.B2i32(i <= e)|base.B2i32(i <= 0) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	y = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto f
	}
	if x < 0 {
		goto g
	}
	if p < h {
		goto A
	}
	z = h
B:
	if z < i {
		goto C
	}
	A = i
D:
	if A == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, y, aN, A)
g:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aO == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
h:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	F = ab
i:
	if F != 0 {
		goto E
	}
F:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = aW + 2
	af = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if af < aX {
		P = af
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= j {
		P = 1
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = H + 1
	k = f + j
	if base.B2i32(k <= f)|base.B2i32(k <= 0) != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	I = Fn1061(m, k)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto j
	}
	if H < 0 {
		goto k
	}
	if q < j {
		goto G
	}
	J = j
H:
	if J < k {
		goto I
	}
	K = k
J:
	if K == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, I, aY, K)
k:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aZ == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
l:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	Q = ah
m:
	if Q == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ak + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32((G-97)&255) < 26 {
		goto K
	}
	al = G
L:
	*(*uint8)(unsafe.Add(a, uint32(ak+a2))) = uint8(al)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(a3+a4))) = uint8(a5)
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, g)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, g+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	ax = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto N
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if s&2 != 0 {
		goto O
	}
	u = s
P:
	if u != 1 {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	aB = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto M
	}
	V = base.B2i32(u != 1)
	goto u
O:
	U = s
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = U | 4
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(ay)
	m.StepsLeft = b - 1
	az = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if t&2 != 0 {
		U = t
		goto S
	}
	u = t
	goto P
Q:
	aA = 2
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(aA)
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, d+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	aH = 1
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(aH)
	m.StepsLeft = b - 1
	aI = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto U
	}
	if aG&4 != 0 {
		goto V
	}
W:
	m.G0 = d + 48
	goto c
V:
	m.StepsLeft = b - 1
	aJ = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto T
	}
	goto W
w:
	Y = o - 32
	goto x
y:
	v = n - 32
	goto z
d:
	F = E
	goto i
f:
	if e <= 0 {
		goto n
	}
	m.StepsLeft = b - 1
	B = Fn1061(m, e)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		goto n
	}
	if x < 0 {
		goto o
	}
	if p < h {
		goto X
	}
	C = h
Y:
	if C < e {
		goto Z
	}
	D = e
aa:
	if D == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, B, aP, D)
o:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aQ == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
p:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	F = ad
	goto i
A:
	z = p
	goto B
C:
	A = z
	goto D
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	E = 0
	goto d
X:
	C = p
	goto Y
Z:
	D = C
	goto aa
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ae + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(ae+aR))) = uint8(v)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+aT))) = uint8(aU)
	goto F
e:
	Q = P
	goto m
j:
	if f <= 0 {
		goto q
	}
	m.StepsLeft = b - 1
	L = Fn1061(m, f)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto q
	}
	if H < 0 {
		goto r
	}
	if q < j {
		goto ab
	}
	N = j
ac:
	if N < f {
		goto ad
	}
	O = f
ae:
	if O == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, L, a0, O)
r:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a1 == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
s:
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	Q = aj
	goto m
G:
	J = q
	goto H
I:
	K = J
	goto J
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	P = 0
	goto e
ab:
	N = q
	goto ac
ad:
	O = N
	goto ae
K:
	al = G - 32
	goto L
}
func Fn8521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bb, d, bc, ah, ai, aj, q, ak, C, D, al, E, bd, be, am int32
	var F, an, G, H, ao, bf, I, J, K, r, L, bg, bh, ap, aq, N int32
	var O, P, Q, ar, R, as, bi, at, bj, bk, au, n, bl, bm, bn, s int32
	var av, aw, t, ax, ay, az, j, aA, bo, aB, S, aC, aD, bp, aE, bq int32
	var br, aF, aG, bs, bt, f, bu, bv, aH, c, bw, g, aI, bx, k, T int32
	var u, l, U, V, W, by, bz, aJ, aK, X, Y, Z, bA, bB, aL, aM int32
	var aa, ab, aN, bC, aO, bD, bE, h, ac, ad, aP, bF, i, bG, v, o int32
	var aQ, bH, w, aR, bI, bJ, aS, bK, aT, aU, ae, x, bL, aV, aW, aX int32
	var aY, aZ, y, z, a0, A, bM, a1, B, bN, a2, af, a3, bO, bP, a4 int32
	var a5, a6, bQ, a7, bR, a8, bS, ag, a9, ba, e int32
	p = 0
	bb = m.G0
	d = bb - 48
	m.G0 = d
	bc = *(*int32)(unsafe.Add(a, uint32(l6)))
	if p < bc {
		e = p
		goto a
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ai != 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ao <= 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	J = ao
	K = ah
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(uint32(J+K) >> 1)
	L = *(*int32)(unsafe.Add(a, uint32(bf+r<<2)))
	if 0 <= L {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ap = bh + L&2147483647
t:
	m.StepsLeft = b - 1
	aq = Fn1015(m, l2, ap)
	a = m.M
	b = m.StepsLeft
	if aq < 0 {
		goto u
	}
	if aq == 0 {
		P = r
		Q = I
		goto e
	}
	N = J
	O = r + 1
v:
	if O < N {
		J = N
		K = O
		goto r
	}
	n = 0
b:
	if n == 0 {
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32, int32, int32))(m, d+20, l3, l6)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bn {
		e = p
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(l5))) = s
	if s == 0 {
		goto x
	}
	if s <= 0 {
		goto f
	}
	av = s << 2
	if av != 0 {
		goto y
	}
	t = 25542640
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ax != 25542640 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	ay = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ay <= 0 {
		e = 1
		goto a
	}
	az = l0 + 4
	j = 0
	aA = ay
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if j < bo {
		goto D
	}
	ag = aA
E:
	a9 = 1
	ba = j + a9
	if ba < ag {
		j = ba
		aA = ag
		goto C
	}
	e = a9
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return e
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ar != 0 {
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+P<<2)))
	au = bk
G:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = au
	n = 1
	goto b
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aj <= 0 {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+20))
	C = aj
	D = ah
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = C + D
	E = int32(*(*uint16)(unsafe.Add(a, uint32(ai+al&-2))))
	if E < ak {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)+12))
	am = be + E + (0 - ak)
K:
	F = int32(uint32(al) >> 1)
	m.StepsLeft = b - 1
	an = Fn1015(m, l2, am)
	a = m.M
	b = m.StepsLeft
	if an < 0 {
		goto L
	}
	if an == 0 {
		P = F
		Q = q
		goto e
	}
	G = C
	H = F + 1
M:
	if H < G {
		C = G
		D = H
		goto I
	}
	n = 0
	goto b
H:
	n = 0
	goto b
J:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = bd + E
	goto K
L:
	G = F
	H = D
	goto M
q:
	n = 0
	goto b
s:
	bg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ap = bg + L
	goto t
u:
	N = r
	O = K
	goto v
F:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(ar+P<<1))))
	as = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if as <= R {
		goto N
	}
	at = R
O:
	au = at | 1610612736
	goto G
N:
	bi = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	at = bi + (R - as)
	goto O
w:
	e = 1
	goto a
x:
	e = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	e = p
	goto a
y:
	m.StepsLeft = b - 1
	aw = Fn1061(m, av)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		goto f
	}
	t = aw
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto B
D:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aB != 0 {
		goto P
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	br = *(*int32)(unsafe.Add(a, uint32(bq+j<<2)))
	aF = br
Q:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aF
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG
	bs = *(*int32)(unsafe.Add(a, uint32(l3)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	m.StepsLeft = b - 1
	f = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, l3, d+16, l6)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bu <= aG {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(t+j<<2))) = -1
	e = 0
	goto a
P:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aB+j<<1))))
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	if aD <= S {
		goto T
	}
	aE = S
U:
	aF = aE | 1610612736
	goto Q
T:
	bp = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	aE = bp + (S - aD)
	goto U
V:
	m.StepsLeft = b - 1
	aH = Fn8593(m, az, f)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto W
	}
	a7 = aH
X:
	bR = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(t+j<<2))) = a7
	a8 = 0
	if a8 < bR {
		e = a8
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l5)))
	ag = bS
	goto E
R:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if bv != 1 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 30
	goto S
W:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g = bw + 2
	aI = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l6)))
	if aI < bx {
		aa = aI
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g <= k {
		aa = 1
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	u = T + 1
	l = g + k
	if base.B2i32(l <= g)|base.B2i32(l <= 0) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	U = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto g
	}
	if T < 0 {
		goto h
	}
	if u < k {
		goto Y
	}
	V = k
Z:
	if V < l {
		goto aa
	}
	W = l
ab:
	if W == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, U, by, W)
h:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bz == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
i:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	ab = aK
j:
	if ab != 0 {
		goto ac
	}
ad:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+52))
	ad = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = ad + 2
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(f+ad))))
	if bF != 0 {
		ad = aP
		goto ae
	}
	i = (aP - 2) >> 1
	bG = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bG {
		goto d
	}
	v = f
	o = i
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o < 0 {
		goto ag
	}
	if o == 0 {
		goto k
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = bH
	aR = o - 1
ah:
	if uint32(w&65535) <= 127 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 26
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ac
	m.StepsLeft = b - 1
	Fn8594(m, d+44, az, d+12, d+8, 1, l6)
	a = m.M
	b = m.StepsLeft
	a7 = ac
	goto X
c:
	ab = aa
	goto j
g:
	if g <= 0 {
		goto l
	}
	m.StepsLeft = b - 1
	X = Fn1061(m, g)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto l
	}
	if T < 0 {
		goto m
	}
	if u < k {
		goto al
	}
	Y = k
am:
	if Y < g {
		goto an
	}
	Z = g
ao:
	if Z == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, X, bA, Z)
m:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bB == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
n:
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	ab = aM
	goto j
Y:
	V = u
	goto Z
aa:
	W = V
	goto ab
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	aa = 0
	goto c
al:
	Y = u
	goto am
an:
	Z = Y
	goto ao
ac:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aN + 1
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+bC))) = uint8(aO)
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*uint8)(unsafe.Add(a, uint32(bD+bE))) = uint8(aO)
	goto ad
d:
	goto ak
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aS = 0
	m.StepsLeft = b - 1
	bK = Fn8438(m, h, i+bJ+1, aS, l6)
	a = m.M
	b = m.StepsLeft
	if bK == aS {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < i {
		goto ap
	}
	a4 = aU
	a5 = aT
aq:
	a6 = i + a5
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = a6
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+a4))) = uint8(bQ)
	goto d
ag:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if aQ != 0 {
		w = aQ
		aR = o
		goto ah
	}
	goto k
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>3)&8188)+uint32(_consts[89])))
	if int32(uint32(bI)>>(uint(w)%32))&1 != 0 {
		v = v + 2
		o = aR
		goto af
	}
	goto aj
ap:
	ae = aU + aT
	if i&1 != 0 {
		goto ar
	}
	aX = f
	aY = ae
	aZ = i
as:
	if i != 1 {
		goto at
	}
au:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+52))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = bP
	a5 = bO
	goto aq
ar:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(x) <= 127 {
		goto av
	}
aw:
	aV = 0
ax:
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aV)
	aW = 1
	aX = f + 2
	aY = ae + aW
	aZ = i - aW
	goto as
av:
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>3)&8188)+uint32(_consts[89])))
	if int32(uint32(bL)>>(uint(x)%32))&1 != 0 {
		aV = x
		goto ax
	}
	goto aw
at:
	y = aX
	z = aY
	a0 = aZ + 2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32(A) <= 127 {
		goto az
	}
aA:
	a1 = 0
aB:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(a1)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(y+2))))
	if uint32(B) <= 127 {
		goto aC
	}
o:
	a2 = 0
aD:
	*(*uint8)(unsafe.Add(a, uint32(z+1))) = uint8(a2)
	af = 2
	a3 = a0 - af
	if af < a3 {
		y = y + 4
		z = z + af
		a0 = a3
		goto ay
	}
	goto au
az:
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>3)&8188)+uint32(_consts[89])))
	if int32(uint32(bM)>>(uint(A)%32))&1 != 0 {
		a1 = A
		goto aB
	}
	goto aA
aC:
	bN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>3)&8188)+uint32(_consts[89])))
	if int32(uint32(bN)>>(uint(B)%32))&1 != 0 {
		a2 = B
		goto aD
	}
	goto o
	goto o
}
func Fn8535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, C, g, x, O, at, au, bf, av, aw, bg, ax, bh, p, ay, bi int32
	var P, e, s, G, Q, i, bj, az, aA, bk, j, R, D, aB, bl, aC int32
	var bm, bn, S, bo, bp, bq, T, br, aD, aE, bs, bt, bu, bv, aF, bw int32
	var bx, c, by, q, aG, bz, y, U, H, z, V, W, X, bA, bB, aH int32
	var aI, Y, Z, aa, bC, bD, aJ, aK, ab, ac, aL, bE, aM, bF, bG, bH int32
	var aN, f, t, I, ad, k, bI, aO, aP, bJ, l, ae, E, aQ, bK, aR int32
	var bL, bM, af, bN, bO, bP, ag, bQ, aS, aT, bR, bS, bT, bU, aU, bV int32
	var bW, d, bX, r, aV, bY, A, ah, J, B, ai, aj, ak, bZ, b0, aW int32
	var aX, al, am, an, b1, b2, aY, aZ, ao, ap, a0, b3, a1, b4, b5, b6 int32
	var h, u, K, aq, n, b7, a2, a3, b8, o, ar, F, a4, b9, a5, ca int32
	var cb, as, cc, cd, ce, cf, cg, a6, a7, ch, ci, cj, ck, a8, cl, cm int32
	var cn, co, L, a9, N, cp, v, cq, cr, ba int32
	var bb, bc, bd, be int64
	_, _, _, _ = bo, bN, cc, cf
	w = 0
	bb = 0
	C = m.G0
	g = C + -64
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0))) = bb
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	O = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if uint32((O-48)&255) <= 9 {
		goto A
	}
	aw = O - 65
	if 25 < uint32(aw) {
		p = w
		goto d
	}
	bg = int32(*(*int8)(unsafe.Add(a, uint32(x)+1)))
	ax = bg - 65
	if 25 < uint32(ax) {
		p = w
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if bh != 0 {
		p = w
		goto d
	}
	p = aw*26 + ax + 1001
d:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	bi = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ay < bi {
		goto e
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C + -47
	e = C + -56
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_wrap_i64(bc)
	G = base.I32_wrap_i64(int64(uint64(bc) >> 32))
	Q = m.G0
	i = Q + -64
	m.G0 = i
	bj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if P < bj {
		c = e
		goto a
	}
	az = 0
	if s|base.B2i32(G == az) != 0 {
		goto B
	}
	aA = az
C:
	if aA == 0 {
		goto D
	}
	if G < 0 {
		goto E
	}
	j = G
F:
	if j <= 0 {
		c = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aB = R + D
	if aB == s {
		goto G
	}
	if base.B2i32(uint32(s) < uint32(R))|base.B2i32(uint32(aB) <= uint32(s)) != 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j < bn-D {
		goto i
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q + -47
	m.StepsLeft = b - 1
	bo = Fn8440(m, Q+-56, s, j, l5)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	T = Fn8440(m, e, bp, bq, l5)
	a = m.M
	b = m.StepsLeft
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if br == S {
		c = T
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aD == 25542640 {
		c = T
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	c = T
a:
	m.G0 = i - -64
	by = *(*int32)(unsafe.Add(a, uint32(c)+52))
	q = by + 2
	aG = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aG < bz {
		ab = aG
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q <= y {
		ab = 1
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+52))
	H = U + 1
	z = q + y
	if base.B2i32(z <= q)|base.B2i32(z <= 0) != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	V = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		goto j
	}
	if U < 0 {
		goto k
	}
	if H < y {
		goto H
	}
	W = y
I:
	if W < z {
		goto J
	}
	X = z
K:
	if X == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, V, bA, X)
k:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bB == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
l:
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	ac = aI
m:
	if ac != 0 {
		goto L
	}
M:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+60))
	aN = 0
	f = C + -56
	bd = *(*int64)(unsafe.Add(a, uint32(l2)))
	t = base.I32_wrap_i64(bd)
	I = base.I32_wrap_i64(int64(uint64(bd) >> 32))
	ad = m.G0
	k = ad + -64
	m.G0 = k
	bI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aN < bI {
		d = f
		goto b
	}
	aO = 0
	if t|base.B2i32(I == aO) != 0 {
		goto N
	}
	aP = aO
O:
	if aP == 0 {
		goto P
	}
	if I < 0 {
		goto Q
	}
	l = I
R:
	if l <= 0 {
		d = f
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aQ = ae + E
	if aQ == t {
		goto S
	}
	if base.B2i32(uint32(t) < uint32(ae))|base.B2i32(uint32(aQ) <= uint32(t)) != 0 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l < bM-E {
		goto n
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad + -47
	m.StepsLeft = b - 1
	bN = Fn8440(m, ad+-56, t, l, l5)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+60))
	m.StepsLeft = b - 1
	ag = Fn8440(m, f, bO, bP, l5)
	a = m.M
	b = m.StepsLeft
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bQ == af {
		d = ag
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aS == 25542640 {
		d = ag
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	d = ag
b:
	m.G0 = k - -64
	bX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	r = bX + 2
	aV = 0
	bY = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aV < bY {
		ao = aV
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r <= A {
		ao = 1
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+52))
	J = ah + 1
	B = r + A
	if base.B2i32(B <= r)|base.B2i32(B <= 0) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	ai = Fn1061(m, B)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto o
	}
	if ah < 0 {
		goto p
	}
	if J < A {
		goto T
	}
	aj = A
U:
	if aj < B {
		goto V
	}
	ak = B
W:
	if ak == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, ai, bZ, ak)
p:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b0 == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
q:
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	ap = aX
r:
	if ap != 0 {
		goto X
	}
Y:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	h = C + -56
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	u = base.I32_wrap_i64(be)
	K = base.I32_wrap_i64(int64(uint64(be) >> 32))
	aq = m.G0
	n = aq + -64
	m.G0 = n
	b7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < b7 {
		goto c
	}
	a2 = 0
	if u|base.B2i32(K == a2) != 0 {
		goto Z
	}
	a3 = a2
aa:
	if a3 == 0 {
		goto ab
	}
	if K < 0 {
		goto ac
	}
	o = K
ad:
	if o <= 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(h)+52))
	a4 = ar + F
	if a4 == u {
		goto ae
	}
	if base.B2i32(uint32(u) < uint32(ar))|base.B2i32(uint32(a4) <= uint32(u)) != 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if o < cb-F {
		goto s
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aq + -47
	m.StepsLeft = b - 1
	cc = Fn8440(m, aq+-56, u, o, l5)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(n)+60))
	m.StepsLeft = b - 1
	cf = Fn8440(m, h, cd, ce, l5)
	a = m.M
	b = m.StepsLeft
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cg == as {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a6 == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = n - -64
	cn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cn {
		v = aN
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)+60))
	L = co + 1
	if L == 0 {
		N = 25542640
		goto t
	}
	m.StepsLeft = b - 1
	a9 = Fn1061(m, L)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		N = a9
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	v = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	cq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cq <= 0 {
		goto af
	}
ag:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if cr == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ba == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = g - -64
	m.StepsLeft = b
	return
A:
	at = int32(*(*int8)(unsafe.Add(a, uint32(x)+1)))
	if uint32((at-58)&255) < 246 {
		p = w
		goto d
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	if uint32((au-58)&255) < 246 {
		p = w
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if bf != 0 {
		p = w
		goto d
	}
	av = 10
	p = (O*av+at)*av + au - 5327
	goto d
B:
	aA = base.B2i32(-1 <= G)
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	c = e
	goto a
E:
	m.StepsLeft = b - 1
	bk = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	j = bk
	goto F
G:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(bl-D <= j) {
		aC = j + D
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = aC
		bm = 0
		*(*uint8)(unsafe.Add(a, uint32(aC+R))) = uint8(bm)
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	c = e
	goto a
i:
	aE = 0
	m.StepsLeft = b - 1
	bs = Fn8438(m, e, j+D+1, aE, l5)
	a = m.M
	b = m.StepsLeft
	if bs == aE {
		c = e
		goto a
	}
	if j != 0 {
		goto ah
	}
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aF = bv + j
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aF
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(bw+aF))) = uint8(bx)
	c = e
	goto a
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, bt+bu, s, j)
	goto ai
f:
	ac = ab
	goto m
j:
	if q <= 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Y = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto u
	}
	if U < 0 {
		goto v
	}
	if H < y {
		goto aj
	}
	Z = y
ak:
	if Z < q {
		goto al
	}
	aa = q
am:
	if aa == 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, Y, bC, aa)
v:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bD == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
w:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	ac = aK
	goto m
H:
	W = H
	goto I
J:
	X = W
	goto K
u:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	ab = 0
	goto f
aj:
	Z = H
	goto ak
al:
	aa = Z
	goto am
L:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL + 1
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+bE))) = uint8(aM)
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*uint8)(unsafe.Add(a, uint32(bF+bG))) = uint8(aM)
	goto M
N:
	aP = base.B2i32(-1 <= I)
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	d = f
	goto b
Q:
	m.StepsLeft = b - 1
	bJ = Fn1018(m, t)
	a = m.M
	b = m.StepsLeft
	l = bJ
	goto R
S:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(bK-E <= l) {
		aR = l + E
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = aR
		bL = 0
		*(*uint8)(unsafe.Add(a, uint32(aR+ae))) = uint8(bL)
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	d = f
	goto b
n:
	aT = 0
	m.StepsLeft = b - 1
	bR = Fn8438(m, f, l+E+1, aT, l5)
	a = m.M
	b = m.StepsLeft
	if bR == aT {
		d = f
		goto b
	}
	if l != 0 {
		goto an
	}
ao:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+52))
	aU = bU + l
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aU
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(bV+aU))) = uint8(bW)
	d = f
	goto b
an:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, bS+bT, t, l)
	goto ao
g:
	ap = ao
	goto r
o:
	if r <= 0 {
		goto x
	}
	m.StepsLeft = b - 1
	al = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto x
	}
	if ah < 0 {
		goto y
	}
	if J < A {
		goto ap
	}
	am = A
aq:
	if am < r {
		goto ar
	}
	an = r
as:
	if an == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, al, b1, an)
y:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b2 == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if aY == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
z:
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	ap = aZ
	goto r
T:
	aj = J
	goto U
V:
	ak = aj
	goto W
x:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	ao = 0
	goto g
ap:
	am = J
	goto aq
ar:
	an = am
	goto as
X:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a0 + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+b3))) = uint8(a1)
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*uint8)(unsafe.Add(a, uint32(b4+b5))) = uint8(a1)
	goto Y
Z:
	a3 = base.B2i32(-1 <= K)
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto c
ac:
	m.StepsLeft = b - 1
	b8 = Fn1018(m, u)
	a = m.M
	b = m.StepsLeft
	o = b8
	goto ad
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(b9-F <= o) {
		a5 = o + F
		*(*int32)(unsafe.Add(a, uint32(h)+52)) = a5
		ca = 0
		*(*uint8)(unsafe.Add(a, uint32(a5+ar))) = uint8(ca)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 5
	goto c
s:
	a7 = 0
	m.StepsLeft = b - 1
	ch = Fn8438(m, h, o+F+1, a7, l5)
	a = m.M
	b = m.StepsLeft
	if ch == a7 {
		goto c
	}
	if o != 0 {
		goto at
	}
au:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+52))
	a8 = ck + o
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = a8
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(cl+a8))) = uint8(cm)
	goto c
at:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+52))
	base.MemoryCopy(m, ci+cj, u, o)
	goto au
t:
	if L == 0 {
		v = N
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	base.MemoryCopy(m, N, cp, L)
	v = N
	goto h
af:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b6 + v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bH + v
	goto ag
}
func Fn8610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, c, d, b3, b4, b5, aK, aL, b6, v, b7, e, J, b8, K, f int32
	var b9, aM, aN, ca, g, L, w, aO, cb, aP, cc, cd, N, ce, cf, cg int32
	var ch, ci, aQ, aR, cj, ck, cl, cm, aS, cn, co, q, cp, O, aT, aU int32
	var aV, cq, P, cr, cs, aW, aX, aY, Q, z, R, S, aZ, a0, T, a1 int32
	var a2, a3, a4, a5, a6, ct, A, a7, U, a8, a9, V, B, W, X, ba int32
	var bb, Y, bc, bd, be, bf, bg, bh, cu, bi, cv, Z, cw, bj, bk, bl int32
	var aa, C, ab, ac, bm, bn, ad, bo, bp, bq, br, bs, bt, cx, D, bu int32
	var bv, ae, bw, bx, af, ag, ah, E, by, ai, aj, ak, cy, cz, cA, l int32
	var bz, cB, r, al, F, s, am, an, ao, cC, cD, bA, bB, ap, aq, ar int32
	var cE, cF, bC, bD, as, at, bE, cG, cH, cI, cJ, cK, cL, bF, o, cM int32
	var G, au, h, cN, bG, bH, cO, i, av, x, bI, cP, bJ, cQ, cR, aw int32
	var cS, cT, cU, cV, cW, bK, bL, cX, cY, cZ, c0, bM, c1, c2, bN, c3 int32
	var ax, c4, c5, n, bO, c6, t, ay, H, u, az, aA, aB, c7, c8, bP int32
	var bQ, aC, aD, aE, c9, da, bR, bS, aF, aG, bT, db, dc, dd, de, df int32
	var p, I, aH, j, dg, bU, bV, dh, k, aI, y, bW, di, bX, dj, dk int32
	var aJ, dl, dm, dn, do, dp, bY, bZ, dq, dr, ds, dt, b0, du, dv, dw int32
	var dx int32
	var b1 int64
	_, _, _, _, _, _ = ce, ch, cS, cV, dl, do
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b2 {
		goto f
	}
	c = l0 + 80
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b3 == d {
		goto G
	}
	aK = 58
	m.StepsLeft = b - 1
	aL = Fn1014(m, d, aK)
	a = m.M
	b = m.StepsLeft
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if b6 == aK {
		goto H
	}
	v = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	if v == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v + 1
	e = v - d
j:
	if e == 0 {
		goto k
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = J
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(J)
	K = m.G0
	f = K + -64
	m.G0 = f
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J < b9 {
		goto a
	}
	aM = 0
	if d|base.B2i32(e == aM) != 0 {
		goto K
	}
	aN = aM
L:
	if aN == 0 {
		goto M
	}
	if e < 0 {
		goto N
	}
	g = e
O:
	if g <= 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aO = L + w
	if aO == d {
		goto P
	}
	if base.B2i32(uint32(d) < uint32(L))|base.B2i32(uint32(aO) <= uint32(d)) != 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g < cd-w {
		goto l
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K + -47
	m.StepsLeft = b - 1
	ce = Fn8440(m, K+-56, d, g, l1)
	a = m.M
	b = m.StepsLeft
	cf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	ch = Fn8440(m, c, cf, cg, l1)
	a = m.M
	b = m.StepsLeft
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ci == N {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aQ == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = f - -64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	cp = Fn1018(m, q)
	a = m.M
	b = m.StepsLeft
	O = cp + 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = 0
	if O == aT {
		P = aT
		goto R
	}
	aU = O - 1
	aV = aU + q
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cq != 47 {
		O = aU
		goto Q
	}
	P = aV
R:
	cr = base.B2i32(e < 4)
	if e < 4 {
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	if cs == 0 {
		goto e
	}
	aW = q + e - 4
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if aY == 0 {
		goto S
	}
	Q = aW + 1
	z = aX
	R = 3
	S = aY
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(R == aZ)|(base.B2i32(S != a0)|base.B2i32(a0 == aZ)) != 0 {
		a3 = z
		a4 = S
		goto U
	}
	T = 1
	a1 = z + T
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a2 != 0 {
		Q = Q + T
		z = a1
		R = R - T
		S = a2
		goto T
	}
	a3 = a1
	a4 = 0
U:
	a5 = a3
	a6 = a4
V:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if a6-ct != 0 {
		goto e
	}
	if P != 0 {
		goto W
	}
	A = q
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if U == 0 {
		goto Y
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a8 == 0 {
		goto Z
	}
	a9 = 1
	V = A + a9
	B = a7
	W = U - a9
	X = a8
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(W == ba)|(base.B2i32(X != bb)|base.B2i32(bb == ba)) != 0 {
		be = B
		bf = X
		goto ab
	}
	Y = 1
	bc = B + Y
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bd != 0 {
		V = V + Y
		B = bc
		W = W - Y
		X = bd
		goto aa
	}
	be = bc
	bf = 0
ab:
	bg = be
	bh = bf
ac:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bi = bh - cu
ad:
	if bi != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	cv = Fn1018(m, A)
	a = m.M
	b = m.StepsLeft
	if cv == U+4 {
		goto m
	}
e:
	Z = q + e
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(Z-1))))
	if cw == 47 {
		goto n
	}
	if cr == 0 {
		goto ae
	}
af:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if base.B2i32(D == 0)|base.B2i32(e <= D) != 0 {
		goto g
	}
	bu = Z - D
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if base.B2i32(ae == 0)|base.B2i32(ae != bw) != 0 {
		ai = ae
		aj = bw
		goto o
	}
	bx = 1
	af = bu + bx
	ag = bv + bx
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if E == 0 {
		ai = E
		aj = ah
		goto o
	}
	by = 1
	if E == ah {
		af = af + by
		ag = ag + by
		goto ag
	}
	ai = E
	aj = ah
o:
	if ai-aj != 0 {
		goto g
	}
	ak = e - D
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cy <= ak {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = ak
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(q+ak))) = uint8(cz)
g:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	l = cA + 2
	bz = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bz < cB {
		as = bz
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l <= r {
		as = 1
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+52))
	F = al + 1
	s = l + r
	if base.B2i32(s <= l)|base.B2i32(s <= 0) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	am = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto p
	}
	if al < 0 {
		goto q
	}
	if F < r {
		goto ah
	}
	an = r
ai:
	if an < s {
		goto aj
	}
	ao = s
ak:
	if ao == 0 {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, am, cC, ao)
q:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cD == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, bA)
	a = m.M
	b = m.StepsLeft
r:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	at = bB
s:
	if at == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bE + 1
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cH = 47
	*(*uint8)(unsafe.Add(a, uint32(bE+cG))) = uint8(cH)
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(cI+cJ))) = uint8(cK)
n:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bF = 1
	o = cL + bF
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	G = cM - bF
	au = m.G0
	h = au + -64
	m.G0 = h
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cN {
		goto b
	}
	bG = 0
	if o|base.B2i32(G == bG) != 0 {
		goto al
	}
	bH = bG
am:
	if bH == 0 {
		goto an
	}
	if G < 0 {
		goto ao
	}
	i = G
ap:
	if i <= 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bI = av + x
	if bI == o {
		goto aq
	}
	if base.B2i32(uint32(o) < uint32(av))|base.B2i32(uint32(bI) <= uint32(o)) != 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i < cR-x {
		goto t
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = au + -47
	m.StepsLeft = b - 1
	cS = Fn8440(m, au+-56, o, i, l1)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	cV = Fn8440(m, c, cT, cU, l1)
	a = m.M
	b = m.StepsLeft
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if cW == aw {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bK == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = h - -64
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bN == 0 {
		goto m
	}
	if bN < 5 {
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < c3 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ax <= 0 {
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4+ax-1))))
	if c5 == 47 {
		goto d
	}
	n = ax + 2
	bO = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bO < c6 {
		aF = bO
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n <= t {
		aF = 1
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+52))
	H = ay + 1
	u = n + t
	if base.B2i32(u <= n)|base.B2i32(u <= 0) != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	az = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto u
	}
	if ay < 0 {
		goto v
	}
	if H < t {
		goto ar
	}
	aA = t
as:
	if aA < u {
		goto at
	}
	aB = u
au:
	if aB == 0 {
		goto v
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, az, c7, aB)
v:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if c8 == 0 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
w:
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aG = bQ
x:
	if aG == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bT + 1
	db = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dc = 47
	*(*uint8)(unsafe.Add(a, uint32(bT+db))) = uint8(dc)
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(dd+de))) = uint8(df)
d:
	b1 = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	p = base.I32_wrap_i64(b1)
	I = base.I32_wrap_i64(int64(uint64(b1) >> 32))
	aH = m.G0
	j = aH + -64
	m.G0 = j
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dg {
		goto c
	}
	bU = 0
	if p|base.B2i32(I == bU) != 0 {
		goto av
	}
	bV = bU
aw:
	if bV == 0 {
		goto ax
	}
	if I < 0 {
		goto ay
	}
	k = I
az:
	if k <= 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bW = aI + y
	if bW == p {
		goto aA
	}
	if base.B2i32(uint32(p) < uint32(aI))|base.B2i32(uint32(bW) <= uint32(p)) != 0 {
		goto y
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k < dk-y {
		goto y
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = aJ
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aH + -47
	m.StepsLeft = b - 1
	dl = Fn8440(m, aH+-56, p, k, l1)
	a = m.M
	b = m.StepsLeft
	dm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(j)+60))
	m.StepsLeft = b - 1
	do = Fn8440(m, c, dm, dn, l1)
	a = m.M
	b = m.StepsLeft
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if dp == aJ {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bY == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = j - -64
m:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return dw
f:
	m.StepsLeft = b
	return 0
k:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dx != 0 {
		goto F
	}
	goto f
G:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b4
	m.StepsLeft = b - 1
	b5 = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	e = b5
	goto j
H:
	v = aL
	goto I
J:
	m.StepsLeft = b - 1
	b7 = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	e = b7
	goto j
K:
	aN = base.B2i32(-1 <= e)
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
N:
	m.StepsLeft = b - 1
	ca = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	g = ca
	goto O
P:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(cb-w <= g) {
		aP = g + w
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = aP
		cc = 0
		*(*uint8)(unsafe.Add(a, uint32(aP+L))) = uint8(cc)
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto a
l:
	aR = 0
	m.StepsLeft = b - 1
	cj = Fn8438(m, c, g+w+1, aR, l1)
	a = m.M
	b = m.StepsLeft
	if cj == aR {
		goto a
	}
	if g != 0 {
		goto aB
	}
aC:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aS = cm + g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(cn+aS))) = uint8(co)
	goto a
aB:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, ck+cl, d, g)
	goto aC
S:
	a5 = aX
	a6 = 0
	goto V
W:
	A = P + 1
	goto X
Y:
	bi = 0
	goto ad
Z:
	bg = a7
	bh = 0
	goto ac
ae:
	bj = Z - 4
	bk = 8430553
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if bl == 0 {
		goto aD
	}
	aa = bj + 1
	C = bk
	ab = 3
	ac = bl
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = 0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(ab == bm)|(base.B2i32(ac != bn)|base.B2i32(bn == bm)) != 0 {
		bq = C
		br = ac
		goto aF
	}
	ad = 1
	bo = C + ad
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bp != 0 {
		aa = aa + ad
		C = bo
		ab = ab - ad
		ac = bp
		goto aE
	}
	bq = bo
	br = 0
aF:
	bs = bq
	bt = br
aG:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if bt-cx == 0 {
		goto k
	}
	goto af
aD:
	bs = bk
	bt = 0
	goto aG
h:
	at = as
	goto s
p:
	if l <= 0 {
		goto z
	}
	m.StepsLeft = b - 1
	ap = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto z
	}
	if al < 0 {
		goto A
	}
	if F < r {
		goto aH
	}
	aq = r
aI:
	if aq < l {
		goto aJ
	}
	ar = l
aK:
	if ar == 0 {
		goto A
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, ap, cE, ar)
A:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cF == 0 {
		goto B
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, bC)
	a = m.M
	b = m.StepsLeft
B:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	at = bD
	goto s
ah:
	an = F
	goto ai
aj:
	ao = an
	goto ak
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	as = 0
	goto h
aH:
	aq = F
	goto aI
aJ:
	ar = aq
	goto aK
al:
	bH = base.B2i32(-1 <= G)
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
ao:
	m.StepsLeft = b - 1
	cO = Fn1018(m, o)
	a = m.M
	b = m.StepsLeft
	i = cO
	goto ap
aq:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(cP-x <= i) {
		bJ = i + x
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = bJ
		cQ = 0
		*(*uint8)(unsafe.Add(a, uint32(bJ+av))) = uint8(cQ)
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto b
t:
	bL = 0
	m.StepsLeft = b - 1
	cX = Fn8438(m, c, i+x+1, bL, l1)
	a = m.M
	b = m.StepsLeft
	if cX == bL {
		goto b
	}
	if i != 0 {
		goto aL
	}
aM:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bM = c0 + i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bM
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c1+bM))) = uint8(c2)
	goto b
aL:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, cY+cZ, o, i)
	goto aM
i:
	aG = aF
	goto x
u:
	if n <= 0 {
		goto C
	}
	m.StepsLeft = b - 1
	aC = Fn1061(m, n)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto C
	}
	if ay < 0 {
		goto D
	}
	if H < t {
		goto aN
	}
	aD = t
aO:
	if aD < n {
		goto aP
	}
	aE = n
aQ:
	if aE == 0 {
		goto D
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, aC, c9, aE)
D:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if da == 0 {
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR == 25542640 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
E:
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	aG = bS
	goto x
ar:
	aA = H
	goto as
at:
	aB = aA
	goto au
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	aF = 0
	goto i
aN:
	aD = H
	goto aO
aP:
	aE = aD
	goto aQ
av:
	bV = base.B2i32(-1 <= I)
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
ay:
	m.StepsLeft = b - 1
	dh = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	k = dh
	goto az
aA:
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(di-y <= k) {
		bX = k + y
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = bX
		dj = 0
		*(*uint8)(unsafe.Add(a, uint32(bX+aI))) = uint8(dj)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 5
	goto c
y:
	bZ = 0
	m.StepsLeft = b - 1
	dq = Fn8438(m, c, k+y+1, bZ, l1)
	a = m.M
	b = m.StepsLeft
	if dq == bZ {
		goto c
	}
	if k != 0 {
		goto aR
	}
aS:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b0 = dt + k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b0
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(du+b0))) = uint8(dv)
	goto c
aR:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+52))
	base.MemoryCopy(m, dr+ds, p, k)
	goto aS
}
func Fn8849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, F, v, c, G, H, l, i, q, w, I, J, e, g, x, r int32
	var K, y, L, N, O, P, s, Q, f, d, z, n, R, A, t, B int32
	var o, C, u, S, T, U, p, V, W, X, D, j, k, E int32
	_ = G
	h = 0
	F = m.G0
	v = 112
	c = F - v
	m.G0 = c
	base.MemoryFill(m, c, h, v)
	m.StepsLeft = b - 1
	G = Fn8850(m, l0, l1, c, l3)
	a = m.M
	b = m.StepsLeft
	if l3 == h {
		f = l0
		d = h
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 0 < H {
			f = l0
			d = h
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(c)+4))
			i = *(*int32)(unsafe.Add(a, uint32(c)+88))
			if i&-268435456 == 1610612736 {
				q = i & 268435455
				w = *(*int32)(unsafe.Add(a, uint32(l)+48))
				if q < w {
					I = *(*int32)(unsafe.Add(a, uint32(l)+44))
					e = I + q<<1
				} else {
					J = *(*int32)(unsafe.Add(a, uint32(l)+28))
					e = J + (q-w)<<1
				}
				g = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
				if g&64512 != 56320 {
					if g != 0 {
						x = e
						for {
							b--
							if b < 0 {
								b = base.StepsOut(m, b)
							}
							r = x + 2
							K = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
							if K != 0 {
								x = r
								continue
							}
							break
							break
						}
						y = r
					} else {
						y = e
					}
					f = (y - e) >> 1
					d = e
				} else {
					if uint32(g) <= 57326 {
						f = g & 1023
						d = e + 2
					} else {
						if uint32(g) <= 57342 {
							L = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
							f = L | g<<16 + 537985024
							d = e + 4
						} else {
							N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
							O = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
							f = N | O<<16
							d = e + 6
						}
					}
				}
			} else {
				if uint32(i) <= 268435455 {
					if i != 0 {
						P = *(*int32)(unsafe.Add(a, uint32(l)+24))
						s = P + i<<2
					} else {
						s = 25856192
					}
					Q = *(*int32)(unsafe.Add(a, uint32(s)))
					f = Q
					d = s + 4
				} else {
					*(*int32)(unsafe.Add(a, uint32(l3))) = 17
					f = 0
					d = h
				}
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z != 0 {
		n = z
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			R = *(*int32)(unsafe.Add(a, uint32(n)+64))
			*(*int32)(unsafe.Add(a, uint32(n)+64)) = R - 1
			A = *(*int32)(unsafe.Add(a, uint32(n)+8))
			if A != 0 {
				n = A
				continue
			}
			break
			break
		}
	} else {
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = 0
	if base.B2i32(t == B)|base.B2i32(t == 25542640) == B {
		m.StepsLeft = b - 1
		Fn1062(m, t)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = 0
	if base.B2i32(o == 25542640)|base.B2i32(o == C)|base.B2i32(o == c+20) == C {
		m.StepsLeft = b - 1
		Fn1062(m, o)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	S = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if S != 19700503 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(c)+100))
		if T != 19641227 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		}
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	if U <= 0 {
		p = 3
		if f != p {
			j = f
			k = d
		} else {
			V = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
			if V != 8709 {
				j = p
				k = d
			} else {
				W = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
				if W != 8709 {
					j = p
					k = d
				} else {
					X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
					if X != 8709 {
						j = p
						k = d
					} else {
						*(*int32)(unsafe.Add(a, uint32(l3))) = 2
						D = 0
						j = D
						k = D
					}
				}
			}
		}
		if l2 != 0 {
			*(*int32)(unsafe.Add(a, uint32(l2))) = j
		} else {
		}
		E = k
	} else {
		E = u
	}
	m.G0 = c + 112
	m.StepsLeft = b
	return E
}
func Fn8857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bf, n, bg, Z, I, aa, r, ax, bh, ab, x, bi, s, t, ay int32
	var O, bj, bk, ac, bl, bm, az, aA, ad, aB, i, bn, bo, aC, bp, aD int32
	var bq, P, br, bs, aE, aF, ae, bt, bu, bv, aG, aH, J, K, Q, bw int32
	var y, o, bx, j, by, af, aI, aJ, aK, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, c, aL, bL, R, L, ag, aM, bM, bN, e, z int32
	var aN, ah, bO, aO, bP, bQ, bR, bS, ai, bT, A, u, aP, aj, aQ, S int32
	var bU, aR, ak, aS, T, aT, aU, bV, bW, al, aV, bX, bY, f, B, aW int32
	var am, bZ, aX, b0, b1, b2, b3, an, b4, C, v, p, b5, k, b6, ao int32
	var aY, aZ, a0, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, d int32
	var a1, cj, U, N, ap, a2, ck, cl, g, D, a3, aq, cm, a4, cn, co int32
	var cp, cq, ar, cr, E, w, a5, as, a6, V, cs, a7, at, a8, W, a9 int32
	var ba, ct, cu, X, Y, bb, au, bc, cv, cw, h, F, bd, av, cx, be int32
	var cy, cz, cA, cB, aw, cC, G, H, l int32
	q = 0
	bf = m.G0
	n = bf - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	if l3 == q {
		l = q
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bg {
		l = q
		goto a
	}
	if l0 == 0 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if base.B2i32(Z&-268435456 != 536870912)&base.B2i32(Z&-536870912 != 1073741824) == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	l = q
a:
	m.G0 = n + 16
	m.StepsLeft = b
	return l
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	l = q
	goto a
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = n + 8
	m.StepsLeft = b - 1
	r = Fn8891(m, I+20, Z, n+4, aa)
	a = m.M
	b = m.StepsLeft
	if r == -1 {
		goto u
	}
	switch int32(uint32(r) >> 28) {
	case 0, 6:
		goto v
	default:
		X = 17
	case 3:
		goto w
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	l = q
	goto a
x:
	Y = Q + 20
	bb = 0
	if y&-268435456 == 1610612736 {
		goto y
	}
	if 268435455 < uint32(y) {
		G = bb
		H = bb
		goto d
	}
	if y != 0 {
		goto z
	}
	aw = 25856192
A:
	cC = *(*int32)(unsafe.Add(a, uint32(aw)))
	G = aw + 4
	H = cC
d:
	if l2 != 0 {
		goto B
	}
C:
	l = G
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	ax = 2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if bh == 0 {
		X = ax
		goto i
	}
	ab = n + 12
	x = 0
	bi = m.G0
	s = bi - 16
	m.G0 = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ay
	O = 2
	if t == x {
		J = O
		K = x
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if bj == 0 {
		goto D
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if bm != 0 {
		az = x
		goto n
	}
	J = O
	K = x
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	Q = K
j:
	m.G0 = s + 16
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bw {
		X = ax
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	switch int32(uint32(y) >> 28) {
	case 0, 6:
		goto x
	default:
		X = 17
		goto i
	case 3:
		goto E
	}
n:
	aA = t
	ad = az
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = aA
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if i == 0 {
		J = O
		K = x
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if bn != 0 {
		aB = i
		goto G
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	aC = Fn8891(m, i+20, bo, s+8, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC
	if aC == -1 {
		aA = i
		ad = ad + 1
		goto F
	}
	if ad == 0 {
		Q = i
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, _consts[90]))
	if aD == 0 {
		goto H
	}
	P = aD
I:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	switch br {
	case 0:
		ae = 8637602
		goto k
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if ac == -1 {
		J = O
		K = x
		goto h
	}
	Q = t
	goto j
D:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+36))
	m.StepsLeft = b - 1
	ac = Fn8891(m, t+20, bk, s+8, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if bl == 0 {
		goto L
	}
	if ac != -1 {
		Q = t
		goto j
	}
	az = 1
	goto n
H:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	m.StepsLeft = b - 1
	bq = Fn8475(m, s+12)
	a = m.M
	b = m.StepsLeft
	P = bq
	goto I
k:
	m.StepsLeft = b - 1
	bt = Fn1015(m, bp, ae)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto M
	}
	aH = -127
N:
	J = aH
	K = i
	goto h
J:
	ae = P + 19
	goto k
K:
	bs = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if aE != 0 {
		goto O
	}
	aF = 8637602
P:
	ae = aF
	goto k
O:
	aF = aE
	goto P
M:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	bv = Fn1015(m, bu, 8409831)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto Q
	}
	aG = -127
R:
	aH = aG
	goto N
Q:
	aG = -128
	goto R
E:
	o = 0
	bx = m.G0
	j = bx - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1
	if l3 == o {
		c = o
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < by {
		c = o
		goto b
	}
	if l0 == 0 {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if base.B2i32(af&-268435456 != 536870912)&base.B2i32(af&-536870912 != 1073741824) == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	c = o
b:
	m.G0 = j + 16
	aL = 0
	if l3 != 0 {
		goto U
	}
V:
	aj = 0
o:
	if c == 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aQ != 0 {
		goto W
	}
X:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = 0
	if base.B2i32(ak == aS)|base.B2i32(ak == 25542640) == aS {
		goto Y
	}
Z:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = 0
	if base.B2i32(T == 25542640)|base.B2i32(T == aT)|base.B2i32(T == c+20) == aT {
		goto aa
	}
ab:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(c == 25542640)|base.B2i32(bV != 19700503) != 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bW != 19641227 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
l:
	l = aj
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = o
	goto b
T:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = j + 8
	m.StepsLeft = b - 1
	aK = Fn8891(m, aI+20, af, j+4, aJ)
	a = m.M
	b = m.StepsLeft
	if aK == -1 {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	bK = Fn8846(m, aI, aK, bH, -1, bI, bJ, 0, o, l3)
	a = m.M
	b = m.StepsLeft
	c = bK
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	c = o
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if bz == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bA = Fn8856(m, l0, aJ, j+12, l3)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bB {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	bG = Fn8846(m, bA, bC, bD, -1, bE, bF, 0, o, l3)
	a = m.M
	b = m.StepsLeft
	c = bG
	goto b
U:
	bL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bL {
		aj = aL
		goto o
	}
	if c != 0 {
		goto ad
	}
	aP = 1
ae:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aP
	goto V
ad:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if L&-268435456 == 1610612736 {
		goto af
	}
	if 268435455 < uint32(L) {
		A = 0
		u = aL
		goto e
	}
	if L != 0 {
		goto ag
	}
	ai = 25856192
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(ai)))
	A = bT
	u = ai + 4
e:
	if l2 != 0 {
		goto ai
	}
aj:
	if u != 0 {
		aj = u
		goto o
	}
	aP = 17
	goto ae
af:
	ag = L & 268435455
	aM = *(*int32)(unsafe.Add(a, uint32(R)+48))
	if ag < aM {
		goto ak
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)+28))
	e = bN + (ag-aM)<<1
al:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if z&64512 != 56320 {
		goto am
	}
	if uint32(z) <= 57326 {
		goto an
	}
	if uint32(z) <= 57342 {
		goto ao
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	A = bQ | bR<<16
	u = e + 6
	goto e
ak:
	bM = *(*int32)(unsafe.Add(a, uint32(R)+44))
	e = bM + ag<<1
	goto al
am:
	if z != 0 {
		goto ap
	}
	aO = e
aq:
	A = (aO - e) >> 1
	u = e
	goto e
ap:
	aN = e
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = aN + 2
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if bO != 0 {
		aN = ah
		goto ar
	}
	aO = ah
	goto aq
an:
	A = z & 1023
	u = e + 2
	goto e
ao:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	A = bP | z<<16 + 537985024
	u = e + 4
	goto e
ag:
	bS = *(*int32)(unsafe.Add(a, uint32(R)+24))
	ai = bS + L<<2
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	goto aj
W:
	S = aQ
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)+64))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = bU - 1
	aR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if aR != 0 {
		S = aR
		goto as
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto ab
w:
	p = 0
	b5 = m.G0
	k = b5 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	if l3 == p {
		d = p
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b6 {
		d = p
		goto c
	}
	if l0 == 0 {
		goto at
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if base.B2i32(ao&-268435456 != 536870912)&base.B2i32(ao&-536870912 != 1073741824) == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	d = p
c:
	m.G0 = k + 16
	a1 = 0
	if l3 != 0 {
		goto av
	}
aw:
	as = 0
q:
	if d == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a6 != 0 {
		goto ax
	}
ay:
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a8 = 0
	if base.B2i32(at == a8)|base.B2i32(at == 25542640) == a8 {
		goto az
	}
aA:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = 0
	if base.B2i32(W == 25542640)|base.B2i32(W == a9)|base.B2i32(W == d+20) == a9 {
		goto aB
	}
aC:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ba
	ct = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if base.B2i32(d == 25542640)|base.B2i32(ct != 19700503) != 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if cu != 19641227 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
m:
	l = as
	goto a
v:
	if r&-268435456 == 1610612736 {
		goto aD
	}
	if 268435455 < uint32(r) {
		C = 0
		v = q
		goto f
	}
	if r != 0 {
		goto aE
	}
	an = 25856192
aF:
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	C = b4
	v = an + 4
f:
	if l2 == 0 {
		l = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	l = v
	goto a
aD:
	al = r & 268435455
	aV = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if al < aV {
		goto aG
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)+28))
	f = bY + (al-aV)<<1
aH:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if B&64512 != 56320 {
		goto aI
	}
	if uint32(B) <= 57326 {
		goto aJ
	}
	if uint32(B) <= 57342 {
		goto aK
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	C = b1 | b2<<16
	v = f + 6
	goto f
aG:
	bX = *(*int32)(unsafe.Add(a, uint32(I)+44))
	f = bX + al<<1
	goto aH
aI:
	if B != 0 {
		goto aL
	}
	aX = f
aM:
	C = (aX - f) >> 1
	v = f
	goto f
aL:
	aW = f
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = aW + 2
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if bZ != 0 {
		aW = am
		goto aN
	}
	aX = am
	goto aM
aJ:
	C = B & 1023
	v = f + 2
	goto f
aK:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	C = b0 | B<<16 + 537985024
	v = f + 4
	goto f
aE:
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	an = b3 + r<<2
	goto aF
at:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = p
	goto c
au:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = k + 8
	m.StepsLeft = b - 1
	a0 = Fn8891(m, aY+20, ao, k+4, aZ)
	a = m.M
	b = m.StepsLeft
	if a0 == -1 {
		goto aO
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	ci = Fn8846(m, aY, a0, cf, -1, cg, ch, 0, p, l3)
	a = m.M
	b = m.StepsLeft
	d = ci
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	d = p
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if b7 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	b8 = Fn8856(m, l0, aZ, k+12, l3)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b9 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	m.StepsLeft = b - 1
	ce = Fn8846(m, b8, ca, cb, -1, cc, cd, 0, p, l3)
	a = m.M
	b = m.StepsLeft
	d = ce
	goto c
av:
	cj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cj {
		as = a1
		goto q
	}
	if d != 0 {
		goto aP
	}
	a5 = 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(l3))) = a5
	goto aw
aP:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if N&-268435456 == 1610612736 {
		goto aR
	}
	if 268435455 < uint32(N) {
		E = 0
		w = a1
		goto g
	}
	if N != 0 {
		goto aS
	}
	ar = 25856192
aT:
	cr = *(*int32)(unsafe.Add(a, uint32(ar)))
	E = cr
	w = ar + 4
g:
	if l2 != 0 {
		goto aU
	}
aV:
	if w != 0 {
		as = w
		goto q
	}
	a5 = 17
	goto aQ
aR:
	ap = N & 268435455
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+48))
	if ap < a2 {
		goto aW
	}
	cl = *(*int32)(unsafe.Add(a, uint32(U)+28))
	g = cl + (ap-a2)<<1
aX:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if D&64512 != 56320 {
		goto aY
	}
	if uint32(D) <= 57326 {
		goto aZ
	}
	if uint32(D) <= 57342 {
		goto a0
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	E = co | cp<<16
	w = g + 6
	goto g
aW:
	ck = *(*int32)(unsafe.Add(a, uint32(U)+44))
	g = ck + ap<<1
	goto aX
aY:
	if D != 0 {
		goto a1
	}
	a4 = g
a2:
	E = (a4 - g) >> 1
	w = g
	goto g
a1:
	a3 = g
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = a3 + 2
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if cm != 0 {
		a3 = aq
		goto a3
	}
	a4 = aq
	goto a2
aZ:
	E = D & 1023
	w = g + 2
	goto g
a0:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	E = cn | D<<16 + 537985024
	w = g + 4
	goto g
aS:
	cq = *(*int32)(unsafe.Add(a, uint32(U)+24))
	ar = cq + N<<2
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	goto aV
ax:
	V = a6
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(V)+64))
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = cs - 1
	a7 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if a7 != 0 {
		V = a7
		goto a4
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto aC
y:
	au = y & 268435455
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	if au < bc {
		goto a5
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	h = cw + (au-bc)<<1
a6:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if F&64512 != 56320 {
		goto a7
	}
	if uint32(F) <= 57326 {
		goto a8
	}
	if uint32(F) <= 57342 {
		goto a9
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	G = h + 6
	H = cz | cA<<16
	goto d
a5:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	h = cv + au<<1
	goto a6
a7:
	if F != 0 {
		goto ba
	}
	be = h
bb:
	G = h
	H = (be - h) >> 1
	goto d
ba:
	bd = h
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = bd + 2
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if cx != 0 {
		bd = av
		goto bc
	}
	be = av
	goto bb
a8:
	G = h + 2
	H = F & 1023
	goto d
a9:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	G = h + 4
	H = cy | F<<16 + 537985024
	goto d
z:
	cB = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aw = cB + y<<2
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	goto C
}
func Fn8907(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, V, i, W, X, j, Y, x, y, c, k, z, s, Z, A, aa int32
	var B, C, l, D, t, u, E, ab, F, G, H, I, J, K, L, d int32
	var e, N, ac, O, ad, P, ae, Q, af, n, ag, ah, ai, aj, R, ak int32
	var o, al, S, g, am, h, p, an, v, w, T, q, U, ao, f int32
	r = 0
	V = m.G0
	i = V - 16
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	m.StepsLeft = b - 1
	j = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, l0, i+12, l1)
	a = m.M
	b = m.StepsLeft
	if j == r {
		f = r
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Y {
		f = r
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if x < 0 {
		goto f
	}
	c = x
g:
	k = l0 + 4
	z = 1
	s = 0
	m.StepsLeft = b - 1
	Z = Fn8754(m, k, c+z, -1, z, s, s)
	a = m.M
	b = m.StepsLeft
	if Z == s {
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	aa = A&15 | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aa)
	B = l0 + 10
	if A&2 != 0 {
		l = B
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C != 0 {
		l = C
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	f = 0
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return f
c:
	if c <= 0 {
		goto d
	}
	D = c & 7
	if D == 0 {
		goto h
	}
	t = l
	u = j
	E = D
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ab)
	F = t + 2
	G = 1
	H = u + G
	I = E - G
	if I != 0 {
		t = F
		u = H
		E = I
		goto i
	}
	J = F
	K = H
	L = c & -8
j:
	if uint32(c) < 8 {
		goto d
	}
	d = J
	e = K
	N = L + 8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ac)
	O = 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+O))) = uint16(ad)
	P = 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e+O))))
	*(*uint16)(unsafe.Add(a, uint32(d+P))) = uint16(ae)
	Q = 6
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+Q))) = uint16(af)
	n = 8
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e+P))))
	*(*uint16)(unsafe.Add(a, uint32(d+n))) = uint16(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e+Q))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(aj)
	R = N - n
	if n < R {
		d = d + 16
		e = e + n
		N = R
		goto k
	}
d:
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(l+c<<1))) = uint16(ak)
	if c == -2 {
		f = k
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if o&16 == 0 {
		f = k
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = o & 2
	if S != 0 {
		goto l
	}
	g = al
m:
	if c == -1 {
		goto n
	}
	if c < g {
		goto o
	}
	T = g
p:
	q = T
q:
	if q <= 1023 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	U = o | -32
s:
	ao = U & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ao)
	f = k
	goto a
f:
	m.StepsLeft = b - 1
	y = Fn1018(m, j)
	a = m.M
	b = m.StepsLeft
	if y < -2 {
		goto b
	}
	c = y
	goto g
h:
	J = l
	K = j
	L = c
	goto j
l:
	g = 29
	goto m
n:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S != 0 {
		goto t
	}
	h = am
u:
	if g <= 0 {
		w = h
		goto e
	}
	p = h
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if an == 0 {
		w = p
		goto e
	}
	v = p + 2
	if uint32(v) < uint32(h+g<<1) {
		p = v
		goto v
	}
	w = v
e:
	q = (w - h) >> 1
	goto q
t:
	h = B
	goto u
o:
	T = c
	goto p
r:
	U = o&31 | q<<5
	goto s
}
func Fn9153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hb, g, hc, hd, he, hf, x, b6, y, z, A, h, b7, B, C, hg int32
	var hh, hi, b8, hj, b9, hk, c, i, hl, ca, cb, cc, D, cd, ce, cf int32
	var cg, E, ch, ci, cj, ck, F, cl, cm, cn, co, G, cp, cq, cr, cs int32
	var H, ct, cu, cv, cw, I, cx, cy, cz, cA, J, cB, cC, cD, cE, K int32
	var cF, cG, cH, cI, L, cJ, cK, cL, cM, N, cN, cO, cP, cQ, O, cR int32
	var cS, cT, cU, P, cV, cW, cX, cY, Q, cZ, c0, c1, c2, R, c3, c4 int32
	var c5, c6, S, c7, c8, c9, da, T, db, dc, dd, de, U, df, dg, dh int32
	var di, V, dj, dk, dl, dm, W, dn, do, dp, dq, X, dr, ds, dt, du int32
	var Y, dv, dw, dx, dy, Z, dz, aa, hm, dA, dB, dC, ab, dD, dE, dF int32
	var hn, ho, hp, ac, hq, hr, hs, ad, dG, ae, af, ag, j, dH, ah, ai int32
	var aj, dI, ak, al, am, k, dJ, an, ao, ap, dK, aq, ar, as, l, dL int32
	var at, au, av, dM, aw, ax, ay, n, dN, az, aA, aB, dO, aC, aD, aE int32
	var o, dP, aF, aG, aH, dQ, aI, aJ, aK, p, dR, aL, aM, aN, dS, aO int32
	var aP, aQ, q, dT, aR, aS, aT, dU, aU, aV, aW, r, dV, aX, aY, aZ int32
	var dW, a0, a1, a2, s, dX, a3, a4, a5, dY, a6, a7, a8, t, dZ, a9 int32
	var ba, bb, d0, bc, bd, be, u, d1, bf, bg, f, ht, hu, hv, d2, hw int32
	var d3, hx, d, v, hy, d4, d5, d6, bh, d7, d8, d9, ea, bi, eb, ec int32
	var ed, ee, bj, ef, eg, eh, ei, bk, ej, ek, el, em, bl, en, eo, ep int32
	var eq, bm, er, es, et, eu, bn, ev, ew, ex, ey, bo, ez, eA, eB, eC int32
	var bp, eD, eE, eF, eG, bq, eH, eI, eJ, eK, br, eL, eM, eN, eO, bs int32
	var eP, eQ, eR, eS, bt, eT, eU, eV, eW, bu, eX, eY, eZ, e0, bv, e1 int32
	var e2, e3, e4, bw, e5, e6, e7, e8, bx, e9, fa, fb, fc, by, fd, fe int32
	var ff, fg, bz, fh, fi, fj, fk, bA, fl, fm, fn, fo, bB, fp, fq, fr int32
	var fs, bC, ft, bD, hz, fu, fv, fw, bE, fx, fy, fz, hA, hB, hC, bF int32
	var fA, bG, hD, fB, hE, fC, hF, e, w, hG, fD, fE, fF, bH, fG, fH int32
	var fI, fJ, bI, fK, fL, fM, fN, bJ, fO, fP, fQ, fR, bK, fS, fT, fU int32
	var fV, bL, fW, fX, fY, fZ, bM, f0, f1, f2, f3, bN, f4, f5, f6, f7 int32
	var bO, f8, f9, ga, gb, bP, gc, gd, ge, gf, bQ, gg, gh, gi, gj, bR int32
	var gk, gl, gm, gn, bS, gp, gq, gr, gs, bT, gt, gu, gv, gw, bU, gx int32
	var gy, gz, gA, bV, gB, gC, gD, gE, bW, gF, gG, gH, gI, bX, gJ, gK int32
	var gL, gM, bY, gN, gO, gP, gQ, bZ, gR, gS, gT, gU, b0, gV, gW, gX int32
	var gY, b1, gZ, g0, g1, g2, b2, g3, b3, hH, g4, g5, g6, b4, g7, g8 int32
	var g9, hI, hJ, hK, hL, b5, ha, hM int32
	hb = m.G0
	g = hb - 16
	m.G0 = g
	hc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hc {
		goto b
	}
	m.StepsLeft = b - 1
	hd = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	if hd != 4 {
		goto c
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if he != 77 {
		goto c
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if hf != 76 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if base.B2i32(x == 0)|base.B2i32(x != b6) != 0 {
		B = x
		C = b6
		goto d
	}
	y = l1 + 1
	z = 8557784
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if h == 0 {
		B = h
		C = A
		goto d
	}
	b7 = 1
	if h == A {
		y = y + b7
		z = z + b7
		goto q
	}
	B = h
	C = A
d:
	if B-C != 0 {
		goto r
	}
	f = 0
a:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ht&8 != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if d2 == 127 {
		goto u
	}
	bF = d2
v:
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(bF)
	fA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = fA
	bG = bF + fA
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bG)
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	fB = hD & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(fB)
	if bG&255 == 127 {
		goto w
	}
	b5 = bG
	ha = fB
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ha)
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(b5)
	hM = b5 + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(hM)
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if base.B2i32(ad == 0)|base.B2i32(ad != dG) != 0 {
		ah = ad
		ai = dG
		goto e
	}
	ae = l1 + 1
	af = 8557774
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if j == 0 {
		ah = j
		ai = ag
		goto e
	}
	dH = 1
	if j == ag {
		ae = ae + dH
		af = af + dH
		goto y
	}
	ah = j
	ai = ag
e:
	if ah-ai == 0 {
		goto z
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if base.B2i32(aj == 0)|base.B2i32(aj != dI) != 0 {
		an = aj
		ao = dI
		goto f
	}
	ak = l1 + 1
	al = 8557764
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if k == 0 {
		an = k
		ao = am
		goto f
	}
	dJ = 1
	if k == am {
		ak = ak + dJ
		al = al + dJ
		goto A
	}
	an = k
	ao = am
f:
	if an-ao == 0 {
		goto B
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if base.B2i32(ap == 0)|base.B2i32(ap != dK) != 0 {
		at = ap
		au = dK
		goto g
	}
	aq = l1 + 1
	ar = 8557759
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if l == 0 {
		at = l
		au = as
		goto g
	}
	dL = 1
	if l == as {
		aq = aq + dL
		ar = ar + dL
		goto C
	}
	at = l
	au = as
g:
	if at-au == 0 {
		goto D
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if base.B2i32(av == 0)|base.B2i32(av != dM) != 0 {
		az = av
		aA = dM
		goto h
	}
	aw = l1 + 1
	ax = 8557754
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if n == 0 {
		az = n
		aA = ay
		goto h
	}
	dN = 1
	if n == ay {
		aw = aw + dN
		ax = ax + dN
		goto E
	}
	az = n
	aA = ay
h:
	if az-aA == 0 {
		goto F
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dO = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if base.B2i32(aB == 0)|base.B2i32(aB != dO) != 0 {
		aF = aB
		aG = dO
		goto i
	}
	aC = l1 + 1
	aD = 8557749
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if o == 0 {
		aF = o
		aG = aE
		goto i
	}
	dP = 1
	if o == aE {
		aC = aC + dP
		aD = aD + dP
		goto G
	}
	aF = o
	aG = aE
i:
	if aF-aG == 0 {
		goto H
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if base.B2i32(aH == 0)|base.B2i32(aH != dQ) != 0 {
		aL = aH
		aM = dQ
		goto j
	}
	aI = l1 + 1
	aJ = 8557744
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if p == 0 {
		aL = p
		aM = aK
		goto j
	}
	dR = 1
	if p == aK {
		aI = aI + dR
		aJ = aJ + dR
		goto I
	}
	aL = p
	aM = aK
j:
	if aL-aM == 0 {
		goto J
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dS = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if base.B2i32(aN == 0)|base.B2i32(aN != dS) != 0 {
		aR = aN
		aS = dS
		goto k
	}
	aO = l1 + 1
	aP = 8557739
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if q == 0 {
		aR = q
		aS = aQ
		goto k
	}
	dT = 1
	if q == aQ {
		aO = aO + dT
		aP = aP + dT
		goto K
	}
	aR = q
	aS = aQ
k:
	if aR-aS == 0 {
		goto L
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if base.B2i32(aT == 0)|base.B2i32(aT != dU) != 0 {
		aX = aT
		aY = dU
		goto l
	}
	aU = l1 + 1
	aV = 8557734
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if r == 0 {
		aX = r
		aY = aW
		goto l
	}
	dV = 1
	if r == aW {
		aU = aU + dV
		aV = aV + dV
		goto M
	}
	aX = r
	aY = aW
l:
	if aX-aY == 0 {
		goto N
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if base.B2i32(aZ == 0)|base.B2i32(aZ != dW) != 0 {
		a3 = aZ
		a4 = dW
		goto m
	}
	a0 = l1 + 1
	a1 = 8557789
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if s == 0 {
		a3 = s
		a4 = a2
		goto m
	}
	dX = 1
	if s == a2 {
		a0 = a0 + dX
		a1 = a1 + dX
		goto O
	}
	a3 = s
	a4 = a2
m:
	if a3-a4 == 0 {
		goto P
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dY = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if base.B2i32(a5 == 0)|base.B2i32(a5 != dY) != 0 {
		a9 = a5
		ba = dY
		goto n
	}
	a6 = l1 + 1
	a7 = 8557779
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if t == 0 {
		a9 = t
		ba = a8
		goto n
	}
	dZ = 1
	if t == a8 {
		a6 = a6 + dZ
		a7 = a7 + dZ
		goto Q
	}
	a9 = t
	ba = a8
n:
	if a9-ba == 0 {
		goto R
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d0 = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if base.B2i32(bb == 0)|base.B2i32(bb != d0) != 0 {
		bf = bb
		bg = d0
		goto o
	}
	bc = l1 + 1
	bd = 8557769
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if u == 0 {
		bf = u
		bg = be
		goto o
	}
	d1 = 1
	if u == be {
		bc = bc + d1
		bd = bd + d1
		goto S
	}
	bf = u
	bg = be
o:
	if bf-bg == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
c:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if hg&8 != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if b8 == 127 {
		goto W
	}
	ac = b8
X:
	*(*uint8)(unsafe.Add(a, uint32(l0)+122)) = uint8(ac)
	hq = ac + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(hq)
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	hs = hr & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(hs)
	m.StepsLeft = b - 1
	Fn8997(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	hh = *(*int32)(unsafe.Add(a, uint32(l0)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+128))
	m.StepsLeft = b - 1
	m.T0[hi].(func(*base.Module, int32, int32))(m, l0, g+8)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	hj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(hj)
	b9 = 24
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	c = base.I32_extend8_s(hk)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	hl = base.B2i32(base.I32_extend8_s(i) <= c)
	ca = 127
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	cc = base.I32_extend8_s(cb)
	if base.I32_extend8_s(i) <= c {
		goto Z
	}
	D = i
aa:
	cd = base.B2i32(c < cc) & base.B2i32(cc < base.I32_extend8_s(D))
	if cd != 0 {
		goto ab
	}
	ce = 0 - (hl | base.B2i32(i == ca))
ac:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	cg = base.I32_extend8_s(cf)
	if cd != 0 {
		goto ad
	}
	E = D
ae:
	ch = base.B2i32(c < cg) & base.B2i32(cg < base.I32_extend8_s(E))
	if ch != 0 {
		goto af
	}
	ci = ce
ag:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	ck = base.I32_extend8_s(cj)
	if ch != 0 {
		goto ah
	}
	F = E
ai:
	cl = base.B2i32(c < ck) & base.B2i32(ck < base.I32_extend8_s(F))
	if cl != 0 {
		goto aj
	}
	cm = ci
ak:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	co = base.I32_extend8_s(cn)
	if cl != 0 {
		goto al
	}
	G = F
am:
	cp = base.B2i32(c < co) & base.B2i32(co < base.I32_extend8_s(G))
	if cp != 0 {
		goto an
	}
	cq = cm
ao:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	cs = base.I32_extend8_s(cr)
	if cp != 0 {
		goto ap
	}
	H = G
aq:
	ct = base.B2i32(c < cs) & base.B2i32(cs < base.I32_extend8_s(H))
	if ct != 0 {
		goto ar
	}
	cu = cq
as:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	cw = base.I32_extend8_s(cv)
	if ct != 0 {
		goto at
	}
	I = H
au:
	cx = base.B2i32(c < cw) & base.B2i32(cw < base.I32_extend8_s(I))
	if cx != 0 {
		goto av
	}
	cy = cu
aw:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	cA = base.I32_extend8_s(cz)
	if cx != 0 {
		goto ax
	}
	J = I
ay:
	cB = base.B2i32(c < cA) & base.B2i32(cA < base.I32_extend8_s(J))
	if cB != 0 {
		goto az
	}
	cC = cy
aA:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	cE = base.I32_extend8_s(cD)
	if cB != 0 {
		goto aB
	}
	K = J
aC:
	cF = base.B2i32(c < cE) & base.B2i32(cE < base.I32_extend8_s(K))
	if cF != 0 {
		goto aD
	}
	cG = cC
aE:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	cI = base.I32_extend8_s(cH)
	if cF != 0 {
		goto aF
	}
	L = K
aG:
	cJ = base.B2i32(c < cI) & base.B2i32(cI < base.I32_extend8_s(L))
	if cJ != 0 {
		goto aH
	}
	cK = cG
aI:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	cM = base.I32_extend8_s(cL)
	if cJ != 0 {
		goto aJ
	}
	N = L
aK:
	cN = base.B2i32(c < cM) & base.B2i32(cM < base.I32_extend8_s(N))
	if cN != 0 {
		goto aL
	}
	cO = cK
aM:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	cQ = base.I32_extend8_s(cP)
	if cN != 0 {
		goto aN
	}
	O = N
aO:
	cR = base.B2i32(c < cQ) & base.B2i32(cQ < base.I32_extend8_s(O))
	if cR != 0 {
		goto aP
	}
	cS = cO
aQ:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	cU = base.I32_extend8_s(cT)
	if cR != 0 {
		goto aR
	}
	P = O
aS:
	cV = base.B2i32(c < cU) & base.B2i32(cU < base.I32_extend8_s(P))
	if cV != 0 {
		goto aT
	}
	cW = cS
aU:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	cY = base.I32_extend8_s(cX)
	if cV != 0 {
		goto aV
	}
	Q = P
aW:
	cZ = base.B2i32(c < cY) & base.B2i32(cY < base.I32_extend8_s(Q))
	if cZ != 0 {
		goto aX
	}
	c0 = cW
aY:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	c2 = base.I32_extend8_s(c1)
	if cZ != 0 {
		goto aZ
	}
	R = Q
a0:
	c3 = base.B2i32(c < c2) & base.B2i32(c2 < base.I32_extend8_s(R))
	if c3 != 0 {
		goto a1
	}
	c4 = c0
a2:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	c6 = base.I32_extend8_s(c5)
	if c3 != 0 {
		goto a3
	}
	S = R
a4:
	c7 = base.B2i32(c < c6) & base.B2i32(c6 < base.I32_extend8_s(S))
	if c7 != 0 {
		goto a5
	}
	c8 = c4
a6:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	da = base.I32_extend8_s(c9)
	if c7 != 0 {
		goto a7
	}
	T = S
a8:
	db = base.B2i32(c < da) & base.B2i32(da < base.I32_extend8_s(T))
	if db != 0 {
		goto a9
	}
	dc = c8
ba:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	de = base.I32_extend8_s(dd)
	if db != 0 {
		goto bb
	}
	U = T
bc:
	df = base.B2i32(c < de) & base.B2i32(de < base.I32_extend8_s(U))
	if df != 0 {
		goto bd
	}
	dg = dc
be:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	di = base.I32_extend8_s(dh)
	if df != 0 {
		goto bf
	}
	V = U
bg:
	dj = base.B2i32(c < di) & base.B2i32(di < base.I32_extend8_s(V))
	if dj != 0 {
		goto bh
	}
	dk = dg
bi:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	dm = base.I32_extend8_s(dl)
	if dj != 0 {
		goto bj
	}
	W = V
bk:
	dn = base.B2i32(c < dm) & base.B2i32(dm < base.I32_extend8_s(W))
	if dn != 0 {
		goto bl
	}
	do = dk
bm:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	dq = base.I32_extend8_s(dp)
	if dn != 0 {
		goto bn
	}
	X = W
bo:
	dr = base.B2i32(c < dq) & base.B2i32(dq < base.I32_extend8_s(X))
	if dr != 0 {
		goto bp
	}
	ds = do
bq:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	du = base.I32_extend8_s(dt)
	if dr != 0 {
		goto br
	}
	Y = X
bs:
	dv = base.B2i32(c < du) & base.B2i32(du < base.I32_extend8_s(Y))
	if dv != 0 {
		goto bt
	}
	dw = ds
bu:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	dy = base.I32_extend8_s(dx)
	if dv != 0 {
		goto bv
	}
	Z = Y
bw:
	dz = base.B2i32(c < dy) & base.B2i32(dy < base.I32_extend8_s(Z))
	if dz != 0 {
		goto bx
	}
	aa = dw
by:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	dA = base.I32_extend8_s(hm)
	if dz != 0 {
		goto bz
	}
	dB = Z
bA:
	if dA < base.I32_extend8_s(dB) {
		goto bB
	}
	dC = aa
bC:
	if c < dA {
		goto bD
	}
	ab = aa
bE:
	if 0 <= ab {
		goto bF
	}
bG:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ho = hn + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ho)
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ac = hp
	goto X
Z:
	D = ca
	goto aa
ab:
	ce = 1
	goto ac
ad:
	E = cb
	goto ae
af:
	ci = 2
	goto ag
ah:
	F = cf
	goto ai
aj:
	cm = 3
	goto ak
al:
	G = cj
	goto am
an:
	cq = 4
	goto ao
ap:
	H = cn
	goto aq
ar:
	cu = 5
	goto as
at:
	I = cr
	goto au
av:
	cy = 6
	goto aw
ax:
	J = cv
	goto ay
az:
	cC = 7
	goto aA
aB:
	K = cz
	goto aC
aD:
	cG = 8
	goto aE
aF:
	L = cD
	goto aG
aH:
	cK = 9
	goto aI
aJ:
	N = cH
	goto aK
aL:
	cO = 10
	goto aM
aN:
	O = cL
	goto aO
aP:
	cS = 11
	goto aQ
aR:
	P = cP
	goto aS
aT:
	cW = 12
	goto aU
aV:
	Q = cT
	goto aW
aX:
	c0 = 13
	goto aY
aZ:
	R = cX
	goto a0
a1:
	c4 = 14
	goto a2
a3:
	S = c1
	goto a4
a5:
	c8 = 15
	goto a6
a7:
	T = c5
	goto a8
a9:
	dc = 16
	goto ba
bb:
	U = c9
	goto bc
bd:
	dg = 17
	goto be
bf:
	V = dd
	goto bg
bh:
	dk = 18
	goto bi
bj:
	W = dh
	goto bk
bl:
	do = 19
	goto bm
bn:
	X = dl
	goto bo
bp:
	ds = 20
	goto bq
br:
	Y = dp
	goto bs
bt:
	dw = 21
	goto bu
bv:
	Z = dt
	goto bw
bx:
	aa = 22
	goto by
bz:
	dB = dx
	goto bA
bB:
	dC = 23
	goto bC
bD:
	ab = dC
	goto bE
bF:
	dD = 1
	dE = c + dD
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dE)
	*(*uint8)(unsafe.Add(a, uint32(ab+(l0+100)))) = uint8(dE)
	dF = b9 - dD
	if dF != 0 {
		b9 = dF
		goto Y
	}
	goto bG
z:
	f = 1
	goto a
B:
	f = 2
	goto a
D:
	f = 3
	goto a
F:
	f = 4
	goto a
H:
	f = 5
	goto a
J:
	f = 6
	goto a
L:
	f = 7
	goto a
N:
	f = 8
	goto a
P:
	f = 9
	goto a
R:
	f = 10
	goto a
T:
	f = 11
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(l0)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+128))
	m.StepsLeft = b - 1
	m.T0[hv].(func(*base.Module, int32, int32))(m, l0, g+12)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	hw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(hw)
	d3 = 24
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	d = base.I32_extend8_s(hx)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	hy = base.B2i32(base.I32_extend8_s(v) <= d)
	d4 = 127
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	d6 = base.I32_extend8_s(d5)
	if base.I32_extend8_s(v) <= d {
		goto bI
	}
	bh = v
bJ:
	d7 = base.B2i32(d < d6) & base.B2i32(d6 < base.I32_extend8_s(bh))
	if d7 != 0 {
		goto bK
	}
	d8 = 0 - (hy | base.B2i32(v == d4))
bL:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	ea = base.I32_extend8_s(d9)
	if d7 != 0 {
		goto bM
	}
	bi = bh
bN:
	eb = base.B2i32(d < ea) & base.B2i32(ea < base.I32_extend8_s(bi))
	if eb != 0 {
		goto bO
	}
	ec = d8
bP:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	ee = base.I32_extend8_s(ed)
	if eb != 0 {
		goto bQ
	}
	bj = bi
bR:
	ef = base.B2i32(d < ee) & base.B2i32(ee < base.I32_extend8_s(bj))
	if ef != 0 {
		goto bS
	}
	eg = ec
bT:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	ei = base.I32_extend8_s(eh)
	if ef != 0 {
		goto bU
	}
	bk = bj
bV:
	ej = base.B2i32(d < ei) & base.B2i32(ei < base.I32_extend8_s(bk))
	if ej != 0 {
		goto bW
	}
	ek = eg
bX:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	em = base.I32_extend8_s(el)
	if ej != 0 {
		goto bY
	}
	bl = bk
bZ:
	en = base.B2i32(d < em) & base.B2i32(em < base.I32_extend8_s(bl))
	if en != 0 {
		goto b0
	}
	eo = ek
b1:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	eq = base.I32_extend8_s(ep)
	if en != 0 {
		goto b2
	}
	bm = bl
b3:
	er = base.B2i32(d < eq) & base.B2i32(eq < base.I32_extend8_s(bm))
	if er != 0 {
		goto b4
	}
	es = eo
b5:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	eu = base.I32_extend8_s(et)
	if er != 0 {
		goto b6
	}
	bn = bm
b7:
	ev = base.B2i32(d < eu) & base.B2i32(eu < base.I32_extend8_s(bn))
	if ev != 0 {
		goto b8
	}
	ew = es
b9:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	ey = base.I32_extend8_s(ex)
	if ev != 0 {
		goto ca
	}
	bo = bn
cb:
	ez = base.B2i32(d < ey) & base.B2i32(ey < base.I32_extend8_s(bo))
	if ez != 0 {
		goto cc
	}
	eA = ew
cd:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	eC = base.I32_extend8_s(eB)
	if ez != 0 {
		goto ce
	}
	bp = bo
cf:
	eD = base.B2i32(d < eC) & base.B2i32(eC < base.I32_extend8_s(bp))
	if eD != 0 {
		goto cg
	}
	eE = eA
ch:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	eG = base.I32_extend8_s(eF)
	if eD != 0 {
		goto ci
	}
	bq = bp
cj:
	eH = base.B2i32(d < eG) & base.B2i32(eG < base.I32_extend8_s(bq))
	if eH != 0 {
		goto ck
	}
	eI = eE
cl:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	eK = base.I32_extend8_s(eJ)
	if eH != 0 {
		goto cm
	}
	br = bq
cn:
	eL = base.B2i32(d < eK) & base.B2i32(eK < base.I32_extend8_s(br))
	if eL != 0 {
		goto co
	}
	eM = eI
cp:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	eO = base.I32_extend8_s(eN)
	if eL != 0 {
		goto cq
	}
	bs = br
cr:
	eP = base.B2i32(d < eO) & base.B2i32(eO < base.I32_extend8_s(bs))
	if eP != 0 {
		goto cs
	}
	eQ = eM
ct:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	eS = base.I32_extend8_s(eR)
	if eP != 0 {
		goto cu
	}
	bt = bs
cv:
	eT = base.B2i32(d < eS) & base.B2i32(eS < base.I32_extend8_s(bt))
	if eT != 0 {
		goto cw
	}
	eU = eQ
cx:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	eW = base.I32_extend8_s(eV)
	if eT != 0 {
		goto cy
	}
	bu = bt
cz:
	eX = base.B2i32(d < eW) & base.B2i32(eW < base.I32_extend8_s(bu))
	if eX != 0 {
		goto cA
	}
	eY = eU
cB:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	e0 = base.I32_extend8_s(eZ)
	if eX != 0 {
		goto cC
	}
	bv = bu
cD:
	e1 = base.B2i32(d < e0) & base.B2i32(e0 < base.I32_extend8_s(bv))
	if e1 != 0 {
		goto cE
	}
	e2 = eY
cF:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	e4 = base.I32_extend8_s(e3)
	if e1 != 0 {
		goto cG
	}
	bw = bv
cH:
	e5 = base.B2i32(d < e4) & base.B2i32(e4 < base.I32_extend8_s(bw))
	if e5 != 0 {
		goto cI
	}
	e6 = e2
cJ:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	e8 = base.I32_extend8_s(e7)
	if e5 != 0 {
		goto cK
	}
	bx = bw
cL:
	e9 = base.B2i32(d < e8) & base.B2i32(e8 < base.I32_extend8_s(bx))
	if e9 != 0 {
		goto cM
	}
	fa = e6
cN:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	fc = base.I32_extend8_s(fb)
	if e9 != 0 {
		goto cO
	}
	by = bx
cP:
	fd = base.B2i32(d < fc) & base.B2i32(fc < base.I32_extend8_s(by))
	if fd != 0 {
		goto cQ
	}
	fe = fa
cR:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	fg = base.I32_extend8_s(ff)
	if fd != 0 {
		goto cS
	}
	bz = by
cT:
	fh = base.B2i32(d < fg) & base.B2i32(fg < base.I32_extend8_s(bz))
	if fh != 0 {
		goto cU
	}
	fi = fe
cV:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	fk = base.I32_extend8_s(fj)
	if fh != 0 {
		goto cW
	}
	bA = bz
cX:
	fl = base.B2i32(d < fk) & base.B2i32(fk < base.I32_extend8_s(bA))
	if fl != 0 {
		goto cY
	}
	fm = fi
cZ:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	fo = base.I32_extend8_s(fn)
	if fl != 0 {
		goto c0
	}
	bB = bA
c1:
	fp = base.B2i32(d < fo) & base.B2i32(fo < base.I32_extend8_s(bB))
	if fp != 0 {
		goto c2
	}
	fq = fm
c3:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	fs = base.I32_extend8_s(fr)
	if fp != 0 {
		goto c4
	}
	bC = bB
c5:
	ft = base.B2i32(d < fs) & base.B2i32(fs < base.I32_extend8_s(bC))
	if ft != 0 {
		goto c6
	}
	bD = fq
c7:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	fu = base.I32_extend8_s(hz)
	if ft != 0 {
		goto c8
	}
	fv = bC
c9:
	if fu < base.I32_extend8_s(fv) {
		goto da
	}
	fw = bD
db:
	if d < fu {
		goto dc
	}
	bE = bD
dd:
	if 0 <= bE {
		goto de
	}
df:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	hB = hA + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(hB)
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	bF = hC
	goto v
bI:
	bh = d4
	goto bJ
bK:
	d8 = 1
	goto bL
bM:
	bi = d5
	goto bN
bO:
	ec = 2
	goto bP
bQ:
	bj = d9
	goto bR
bS:
	eg = 3
	goto bT
bU:
	bk = ed
	goto bV
bW:
	ek = 4
	goto bX
bY:
	bl = eh
	goto bZ
b0:
	eo = 5
	goto b1
b2:
	bm = el
	goto b3
b4:
	es = 6
	goto b5
b6:
	bn = ep
	goto b7
b8:
	ew = 7
	goto b9
ca:
	bo = et
	goto cb
cc:
	eA = 8
	goto cd
ce:
	bp = ex
	goto cf
cg:
	eE = 9
	goto ch
ci:
	bq = eB
	goto cj
ck:
	eI = 10
	goto cl
cm:
	br = eF
	goto cn
co:
	eM = 11
	goto cp
cq:
	bs = eJ
	goto cr
cs:
	eQ = 12
	goto ct
cu:
	bt = eN
	goto cv
cw:
	eU = 13
	goto cx
cy:
	bu = eR
	goto cz
cA:
	eY = 14
	goto cB
cC:
	bv = eV
	goto cD
cE:
	e2 = 15
	goto cF
cG:
	bw = eZ
	goto cH
cI:
	e6 = 16
	goto cJ
cK:
	bx = e3
	goto cL
cM:
	fa = 17
	goto cN
cO:
	by = e7
	goto cP
cQ:
	fe = 18
	goto cR
cS:
	bz = fb
	goto cT
cU:
	fi = 19
	goto cV
cW:
	bA = ff
	goto cX
cY:
	fm = 20
	goto cZ
c0:
	bB = fj
	goto c1
c2:
	fq = 21
	goto c3
c4:
	bC = fn
	goto c5
c6:
	bD = 22
	goto c7
c8:
	fv = fr
	goto c9
da:
	fw = 23
	goto db
dc:
	bE = fw
	goto dd
de:
	fx = 1
	fy = d + fx
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(fy)
	*(*uint8)(unsafe.Add(a, uint32(bE+(l0+100)))) = uint8(fy)
	fz = d3 - fx
	if fz != 0 {
		d3 = fz
		goto bH
	}
	goto df
w:
	hE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(hE)
	fC = 24
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	e = base.I32_extend8_s(hF)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	hG = base.B2i32(base.I32_extend8_s(w) <= e)
	fD = 127
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	fF = base.I32_extend8_s(fE)
	if base.I32_extend8_s(w) <= e {
		goto dh
	}
	bH = w
di:
	fG = base.B2i32(e < fF) & base.B2i32(fF < base.I32_extend8_s(bH))
	if fG != 0 {
		goto dj
	}
	fH = 0 - (hG | base.B2i32(w == fD))
dk:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	fJ = base.I32_extend8_s(fI)
	if fG != 0 {
		goto dl
	}
	bI = bH
dm:
	fK = base.B2i32(e < fJ) & base.B2i32(fJ < base.I32_extend8_s(bI))
	if fK != 0 {
		goto dn
	}
	fL = fH
do:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	fN = base.I32_extend8_s(fM)
	if fK != 0 {
		goto dp
	}
	bJ = bI
dq:
	fO = base.B2i32(e < fN) & base.B2i32(fN < base.I32_extend8_s(bJ))
	if fO != 0 {
		goto dr
	}
	fP = fL
ds:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	fR = base.I32_extend8_s(fQ)
	if fO != 0 {
		goto dt
	}
	bK = bJ
du:
	fS = base.B2i32(e < fR) & base.B2i32(fR < base.I32_extend8_s(bK))
	if fS != 0 {
		goto dv
	}
	fT = fP
dw:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	fV = base.I32_extend8_s(fU)
	if fS != 0 {
		goto dx
	}
	bL = bK
dy:
	fW = base.B2i32(e < fV) & base.B2i32(fV < base.I32_extend8_s(bL))
	if fW != 0 {
		goto dz
	}
	fX = fT
dA:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	fZ = base.I32_extend8_s(fY)
	if fW != 0 {
		goto dB
	}
	bM = bL
dC:
	f0 = base.B2i32(e < fZ) & base.B2i32(fZ < base.I32_extend8_s(bM))
	if f0 != 0 {
		goto dD
	}
	f1 = fX
dE:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	f3 = base.I32_extend8_s(f2)
	if f0 != 0 {
		goto dF
	}
	bN = bM
dG:
	f4 = base.B2i32(e < f3) & base.B2i32(f3 < base.I32_extend8_s(bN))
	if f4 != 0 {
		goto dH
	}
	f5 = f1
dI:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	f7 = base.I32_extend8_s(f6)
	if f4 != 0 {
		goto dJ
	}
	bO = bN
dK:
	f8 = base.B2i32(e < f7) & base.B2i32(f7 < base.I32_extend8_s(bO))
	if f8 != 0 {
		goto dL
	}
	f9 = f5
dM:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	gb = base.I32_extend8_s(ga)
	if f8 != 0 {
		goto dN
	}
	bP = bO
dO:
	gc = base.B2i32(e < gb) & base.B2i32(gb < base.I32_extend8_s(bP))
	if gc != 0 {
		goto dP
	}
	gd = f9
dQ:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	gf = base.I32_extend8_s(ge)
	if gc != 0 {
		goto dR
	}
	bQ = bP
dS:
	gg = base.B2i32(e < gf) & base.B2i32(gf < base.I32_extend8_s(bQ))
	if gg != 0 {
		goto dT
	}
	gh = gd
dU:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	gj = base.I32_extend8_s(gi)
	if gg != 0 {
		goto dV
	}
	bR = bQ
dW:
	gk = base.B2i32(e < gj) & base.B2i32(gj < base.I32_extend8_s(bR))
	if gk != 0 {
		goto dX
	}
	gl = gh
dY:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	gn = base.I32_extend8_s(gm)
	if gk != 0 {
		goto dZ
	}
	bS = bR
d0:
	gp = base.B2i32(e < gn) & base.B2i32(gn < base.I32_extend8_s(bS))
	if gp != 0 {
		goto d1
	}
	gq = gl
d2:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	gs = base.I32_extend8_s(gr)
	if gp != 0 {
		goto d3
	}
	bT = bS
d4:
	gt = base.B2i32(e < gs) & base.B2i32(gs < base.I32_extend8_s(bT))
	if gt != 0 {
		goto d5
	}
	gu = gq
d6:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	gw = base.I32_extend8_s(gv)
	if gt != 0 {
		goto d7
	}
	bU = bT
d8:
	gx = base.B2i32(e < gw) & base.B2i32(gw < base.I32_extend8_s(bU))
	if gx != 0 {
		goto d9
	}
	gy = gu
ea:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	gA = base.I32_extend8_s(gz)
	if gx != 0 {
		goto eb
	}
	bV = bU
ec:
	gB = base.B2i32(e < gA) & base.B2i32(gA < base.I32_extend8_s(bV))
	if gB != 0 {
		goto ed
	}
	gC = gy
ee:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	gE = base.I32_extend8_s(gD)
	if gB != 0 {
		goto ef
	}
	bW = bV
eg:
	gF = base.B2i32(e < gE) & base.B2i32(gE < base.I32_extend8_s(bW))
	if gF != 0 {
		goto eh
	}
	gG = gC
ei:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	gI = base.I32_extend8_s(gH)
	if gF != 0 {
		goto ej
	}
	bX = bW
ek:
	gJ = base.B2i32(e < gI) & base.B2i32(gI < base.I32_extend8_s(bX))
	if gJ != 0 {
		goto el
	}
	gK = gG
em:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	gM = base.I32_extend8_s(gL)
	if gJ != 0 {
		goto en
	}
	bY = bX
eo:
	gN = base.B2i32(e < gM) & base.B2i32(gM < base.I32_extend8_s(bY))
	if gN != 0 {
		goto ep
	}
	gO = gK
eq:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	gQ = base.I32_extend8_s(gP)
	if gN != 0 {
		goto er
	}
	bZ = bY
es:
	gR = base.B2i32(e < gQ) & base.B2i32(gQ < base.I32_extend8_s(bZ))
	if gR != 0 {
		goto et
	}
	gS = gO
eu:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	gU = base.I32_extend8_s(gT)
	if gR != 0 {
		goto ev
	}
	b0 = bZ
ew:
	gV = base.B2i32(e < gU) & base.B2i32(gU < base.I32_extend8_s(b0))
	if gV != 0 {
		goto ex
	}
	gW = gS
ey:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	gY = base.I32_extend8_s(gX)
	if gV != 0 {
		goto ez
	}
	b1 = b0
eA:
	gZ = base.B2i32(e < gY) & base.B2i32(gY < base.I32_extend8_s(b1))
	if gZ != 0 {
		goto eB
	}
	g0 = gW
eC:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	g2 = base.I32_extend8_s(g1)
	if gZ != 0 {
		goto eD
	}
	b2 = b1
eE:
	g3 = base.B2i32(e < g2) & base.B2i32(g2 < base.I32_extend8_s(b2))
	if g3 != 0 {
		goto eF
	}
	b3 = g0
eG:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	g4 = base.I32_extend8_s(hH)
	if g3 != 0 {
		goto eH
	}
	g5 = b2
eI:
	if g4 < base.I32_extend8_s(g5) {
		goto eJ
	}
	g6 = b3
eK:
	if e < g4 {
		goto eL
	}
	b4 = b3
eM:
	if 0 <= b4 {
		goto eN
	}
p:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	hJ = hI + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(hJ)
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	b5 = hK
	ha = hL & -12
	goto x
dh:
	bH = fD
	goto di
dj:
	fH = 1
	goto dk
dl:
	bI = fE
	goto dm
dn:
	fL = 2
	goto do
dp:
	bJ = fI
	goto dq
dr:
	fP = 3
	goto ds
dt:
	bK = fM
	goto du
dv:
	fT = 4
	goto dw
dx:
	bL = fQ
	goto dy
dz:
	fX = 5
	goto dA
dB:
	bM = fU
	goto dC
dD:
	f1 = 6
	goto dE
dF:
	bN = fY
	goto dG
dH:
	f5 = 7
	goto dI
dJ:
	bO = f2
	goto dK
dL:
	f9 = 8
	goto dM
dN:
	bP = f6
	goto dO
dP:
	gd = 9
	goto dQ
dR:
	bQ = ga
	goto dS
dT:
	gh = 10
	goto dU
dV:
	bR = ge
	goto dW
dX:
	gl = 11
	goto dY
dZ:
	bS = gi
	goto d0
d1:
	gq = 12
	goto d2
d3:
	bT = gm
	goto d4
d5:
	gu = 13
	goto d6
d7:
	bU = gr
	goto d8
d9:
	gy = 14
	goto ea
eb:
	bV = gv
	goto ec
ed:
	gC = 15
	goto ee
ef:
	bW = gz
	goto eg
eh:
	gG = 16
	goto ei
ej:
	bX = gD
	goto ek
el:
	gK = 17
	goto em
en:
	bY = gH
	goto eo
ep:
	gO = 18
	goto eq
er:
	bZ = gL
	goto es
et:
	gS = 19
	goto eu
ev:
	b0 = gP
	goto ew
ex:
	gW = 20
	goto ey
ez:
	b1 = gT
	goto eA
eB:
	g0 = 21
	goto eC
eD:
	b2 = gX
	goto eE
eF:
	b3 = 22
	goto eG
eH:
	g5 = g1
	goto eI
eJ:
	g6 = 23
	goto eK
eL:
	b4 = g6
	goto eM
eN:
	g7 = 1
	g8 = e + g7
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(g8)
	*(*uint8)(unsafe.Add(a, uint32(b4+(l0+100)))) = uint8(g8)
	g9 = fC - g7
	if g9 != 0 {
		fC = g9
		goto dg
	}
	goto p
	goto p
}
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, g, bN, P, bO, bP, Q, bQ, R, S, T, U, bR, j, bS, bT int32
	var k, bU, bV, V, bW, l, e, bX, bY, bZ, W, X, Y, b0, Z, b1 int32
	var b2, b3, b4, b5, b6, d, b7, aa, b8, f, ab, h, b9, ca, cb, ac int32
	var cc, ad, cd, ae, ce, b, i, cf, af, ag, ah, n, ai, aj, ak, al int32
	var o, am, an, ao, ap, p, aq, ar, as, at, q, au, av, aw, ax, r int32
	var ay, az, aA, aB, s, aC, aD, aE, aF, t, aG, aH, aI, aJ, u, aK int32
	var aL, aM, aN, v, aO, aP, aQ, aR, w, aS, aT, aU, aV, x, aW, aX int32
	var aY, aZ, y, a0, a1, a2, a3, z, a4, a5, a6, a7, A, a8, a9, ba int32
	var bb, B, bc, bd, be, bf, C, bg, bh, bi, bj, D, bk, bl, bm, bn int32
	var E, bo, bp, bq, br, F, bs, bt, bu, bv, G, bw, bx, by, bz, H int32
	var bA, bB, bC, bD, I, bE, J, cg, bF, bG, bH, K, bI, bJ, bK, ch int32
	var ci, cj, L, ck, cl, cm, cn, co int32
	var cp, bL, N, O int64
	bM = m.G0
	g = bM - 16
	m.G0 = g
	bN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bN {
		goto c
	}
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn8978(m, l0, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
c:
	m.G0 = g + 16
	m.StepsLeft = c
	return
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if P&1 == 0 {
		goto g
	}
	j = P
h:
	if j&2 == 0 {
		goto i
	}
	l = j
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l&1 == 0 {
		goto k
	}
	Z = l
l:
	if Z&2 != 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+128))
	m.StepsLeft = c - 1
	m.T0[b2].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	c = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b3 {
		d = e
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	b5 = b4 | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(b5)
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b6 <= 0 {
		goto d
	}
	d = e
a:
	b7 = base.I32_rem_s(l2, int32(13))
	h = b7 + d
b:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if b9&8 != 0 {
		goto m
	}
n:
	ac = 13
	cc = base.I32_rem_s(h+ac, ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cc
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if ad == 127 {
		goto o
	}
	L = ad
p:
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(L)
	ck = L + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ck)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	cm = cl & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+204))
	m.StepsLeft = c - 1
	m.T0[co].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	c = m.StepsLeft
	goto c
d:
	cp = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	bL = 12
	N = base.I64_rem_s(cp*bL+17, int64(19))
	if N < 0 {
		goto q
	}
	O = bL
r:
	if N < O {
		goto s
	}
	aa = 13
t:
	b8 = base.I32_rem_s(l2, aa)
	f = b8 + e
	if O <= N {
		h = f
		goto b
	}
	ab = 0
	if base.B2i32(l2 <= ab)|base.B2i32(4 < e)|base.B2i32(f < 5) == ab {
		goto u
	}
	h = f - base.B2i32(l2 < 0)&base.B2i32(f < 6)&base.B2i32(5 < e)
	goto b
g:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+124))
	m.StepsLeft = c - 1
	m.T0[bP].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	c = m.StepsLeft
	Q = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Q < bQ {
		d = Q
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if R&20 == 4 {
		goto v
	}
	S = -12
w:
	T = S&R | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(T)
	U = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if U < bR {
		d = U
		goto a
	}
	j = T
	goto h
v:
	S = -10
	goto w
i:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+128))
	m.StepsLeft = c - 1
	m.T0[bT].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	c = m.StepsLeft
	k = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k < bU {
		d = k
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	V = bV | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(V)
	bW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bW {
		d = k
		goto a
	}
	l = V
	goto j
k:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+124))
	m.StepsLeft = c - 1
	m.T0[bY].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	c = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bZ {
		d = e
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if W&20 == 4 {
		goto x
	}
	X = -12
y:
	Y = X&W | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(Y)
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b0 {
		d = e
		goto a
	}
	Z = Y
	goto l
x:
	X = -10
	goto y
q:
	O = -7
	goto r
s:
	aa = 12
	goto t
u:
	h = f + 1
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+128))
	m.StepsLeft = c - 1
	m.T0[cb].(func(*base.Module, int32, int32))(m, l0, g+12)
	a = m.M
	c = m.StepsLeft
	goto n
o:
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cd)
	ae = 24
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	b = base.I32_extend8_s(ce)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	cf = base.B2i32(base.I32_extend8_s(i) <= b)
	af = 127
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	ah = base.I32_extend8_s(ag)
	if base.I32_extend8_s(i) <= b {
		goto A
	}
	n = i
B:
	ai = base.B2i32(b < ah) & base.B2i32(ah < base.I32_extend8_s(n))
	if ai != 0 {
		goto C
	}
	aj = 0 - (cf | base.B2i32(i == af))
D:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+102)))
	al = base.I32_extend8_s(ak)
	if ai != 0 {
		goto E
	}
	o = n
F:
	am = base.B2i32(b < al) & base.B2i32(al < base.I32_extend8_s(o))
	if am != 0 {
		goto G
	}
	an = aj
H:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+103)))
	ap = base.I32_extend8_s(ao)
	if am != 0 {
		goto I
	}
	p = o
J:
	aq = base.B2i32(b < ap) & base.B2i32(ap < base.I32_extend8_s(p))
	if aq != 0 {
		goto K
	}
	ar = an
L:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	at = base.I32_extend8_s(as)
	if aq != 0 {
		goto M
	}
	q = p
N:
	au = base.B2i32(b < at) & base.B2i32(at < base.I32_extend8_s(q))
	if au != 0 {
		goto O
	}
	av = ar
P:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+105)))
	ax = base.I32_extend8_s(aw)
	if au != 0 {
		goto Q
	}
	r = q
R:
	ay = base.B2i32(b < ax) & base.B2i32(ax < base.I32_extend8_s(r))
	if ay != 0 {
		goto S
	}
	az = av
T:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	aB = base.I32_extend8_s(aA)
	if ay != 0 {
		goto U
	}
	s = r
V:
	aC = base.B2i32(b < aB) & base.B2i32(aB < base.I32_extend8_s(s))
	if aC != 0 {
		goto W
	}
	aD = az
X:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+107)))
	aF = base.I32_extend8_s(aE)
	if aC != 0 {
		goto Y
	}
	t = s
Z:
	aG = base.B2i32(b < aF) & base.B2i32(aF < base.I32_extend8_s(t))
	if aG != 0 {
		goto aa
	}
	aH = aD
ab:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	aJ = base.I32_extend8_s(aI)
	if aG != 0 {
		goto ac
	}
	u = t
ad:
	aK = base.B2i32(b < aJ) & base.B2i32(aJ < base.I32_extend8_s(u))
	if aK != 0 {
		goto ae
	}
	aL = aH
af:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+109)))
	aN = base.I32_extend8_s(aM)
	if aK != 0 {
		goto ag
	}
	v = u
ah:
	aO = base.B2i32(b < aN) & base.B2i32(aN < base.I32_extend8_s(v))
	if aO != 0 {
		goto ai
	}
	aP = aL
aj:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+110)))
	aR = base.I32_extend8_s(aQ)
	if aO != 0 {
		goto ak
	}
	w = v
al:
	aS = base.B2i32(b < aR) & base.B2i32(aR < base.I32_extend8_s(w))
	if aS != 0 {
		goto am
	}
	aT = aP
an:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+111)))
	aV = base.I32_extend8_s(aU)
	if aS != 0 {
		goto ao
	}
	x = w
ap:
	aW = base.B2i32(b < aV) & base.B2i32(aV < base.I32_extend8_s(x))
	if aW != 0 {
		goto aq
	}
	aX = aT
ar:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+112)))
	aZ = base.I32_extend8_s(aY)
	if aW != 0 {
		goto as
	}
	y = x
at:
	a0 = base.B2i32(b < aZ) & base.B2i32(aZ < base.I32_extend8_s(y))
	if a0 != 0 {
		goto au
	}
	a1 = aX
av:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+113)))
	a3 = base.I32_extend8_s(a2)
	if a0 != 0 {
		goto aw
	}
	z = y
ax:
	a4 = base.B2i32(b < a3) & base.B2i32(a3 < base.I32_extend8_s(z))
	if a4 != 0 {
		goto ay
	}
	a5 = a1
az:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+114)))
	a7 = base.I32_extend8_s(a6)
	if a4 != 0 {
		goto aA
	}
	A = z
aB:
	a8 = base.B2i32(b < a7) & base.B2i32(a7 < base.I32_extend8_s(A))
	if a8 != 0 {
		goto aC
	}
	a9 = a5
aD:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+115)))
	bb = base.I32_extend8_s(ba)
	if a8 != 0 {
		goto aE
	}
	B = A
aF:
	bc = base.B2i32(b < bb) & base.B2i32(bb < base.I32_extend8_s(B))
	if bc != 0 {
		goto aG
	}
	bd = a9
aH:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	bf = base.I32_extend8_s(be)
	if bc != 0 {
		goto aI
	}
	C = B
aJ:
	bg = base.B2i32(b < bf) & base.B2i32(bf < base.I32_extend8_s(C))
	if bg != 0 {
		goto aK
	}
	bh = bd
aL:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	bj = base.I32_extend8_s(bi)
	if bg != 0 {
		goto aM
	}
	D = C
aN:
	bk = base.B2i32(b < bj) & base.B2i32(bj < base.I32_extend8_s(D))
	if bk != 0 {
		goto aO
	}
	bl = bh
aP:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	bn = base.I32_extend8_s(bm)
	if bk != 0 {
		goto aQ
	}
	E = D
aR:
	bo = base.B2i32(b < bn) & base.B2i32(bn < base.I32_extend8_s(E))
	if bo != 0 {
		goto aS
	}
	bp = bl
aT:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+119)))
	br = base.I32_extend8_s(bq)
	if bo != 0 {
		goto aU
	}
	F = E
aV:
	bs = base.B2i32(b < br) & base.B2i32(br < base.I32_extend8_s(F))
	if bs != 0 {
		goto aW
	}
	bt = bp
aX:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	bv = base.I32_extend8_s(bu)
	if bs != 0 {
		goto aY
	}
	G = F
aZ:
	bw = base.B2i32(b < bv) & base.B2i32(bv < base.I32_extend8_s(G))
	if bw != 0 {
		goto a0
	}
	bx = bt
a1:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	bz = base.I32_extend8_s(by)
	if bw != 0 {
		goto a2
	}
	H = G
a3:
	bA = base.B2i32(b < bz) & base.B2i32(bz < base.I32_extend8_s(H))
	if bA != 0 {
		goto a4
	}
	bB = bx
a5:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+122)))
	bD = base.I32_extend8_s(bC)
	if bA != 0 {
		goto a6
	}
	I = H
a7:
	bE = base.B2i32(b < bD) & base.B2i32(bD < base.I32_extend8_s(I))
	if bE != 0 {
		goto a8
	}
	J = bB
a9:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	bF = base.I32_extend8_s(cg)
	if bE != 0 {
		goto ba
	}
	bG = I
bb:
	if bF < base.I32_extend8_s(bG) {
		goto bc
	}
	bH = J
bd:
	if b < bF {
		goto be
	}
	K = J
bf:
	if 0 <= K {
		goto bg
	}
e:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ci = ch + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(ci)
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	L = cj
	goto p
A:
	n = af
	goto B
C:
	aj = 1
	goto D
E:
	o = ag
	goto F
G:
	an = 2
	goto H
I:
	p = ak
	goto J
K:
	ar = 3
	goto L
M:
	q = ao
	goto N
O:
	av = 4
	goto P
Q:
	r = as
	goto R
S:
	az = 5
	goto T
U:
	s = aw
	goto V
W:
	aD = 6
	goto X
Y:
	t = aA
	goto Z
aa:
	aH = 7
	goto ab
ac:
	u = aE
	goto ad
ae:
	aL = 8
	goto af
ag:
	v = aI
	goto ah
ai:
	aP = 9
	goto aj
ak:
	w = aM
	goto al
am:
	aT = 10
	goto an
ao:
	x = aQ
	goto ap
aq:
	aX = 11
	goto ar
as:
	y = aU
	goto at
au:
	a1 = 12
	goto av
aw:
	z = aY
	goto ax
ay:
	a5 = 13
	goto az
aA:
	A = a2
	goto aB
aC:
	a9 = 14
	goto aD
aE:
	B = a6
	goto aF
aG:
	bd = 15
	goto aH
aI:
	C = ba
	goto aJ
aK:
	bh = 16
	goto aL
aM:
	D = be
	goto aN
aO:
	bl = 17
	goto aP
aQ:
	E = bi
	goto aR
aS:
	bp = 18
	goto aT
aU:
	F = bm
	goto aV
aW:
	bt = 19
	goto aX
aY:
	G = bq
	goto aZ
a0:
	bx = 20
	goto a1
a2:
	H = bu
	goto a3
a4:
	bB = 21
	goto a5
a6:
	I = by
	goto a7
a8:
	J = 22
	goto a9
ba:
	bG = bC
	goto bb
bc:
	bH = 23
	goto bd
be:
	K = bH
	goto bf
bg:
	bI = 1
	bJ = b + bI
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(K+(l0+100)))) = uint8(bJ)
	bK = ae - bI
	if bK != 0 {
		ae = bK
		goto z
	}
	goto e
	goto e
}
func Fn9431(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, F, G, H, I, J, d, o, j, K, p, L, k, N, e int32
	var O, q, P, r, Q, f, s, l, h, R, S, T, t, U, V, W int32
	var g, u int32
	var X, v, Y, Z, w, x, y, n, z float64
	var A, i, aa, B, C, ab, D int64
	E = m.G0
	c = E + -64
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+236))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	X = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*float64)(unsafe.Add(a, uint32(c))) = X
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = A
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(J)
	i = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	m.StepsLeft = b - 1
	Fn9162(m, c)
	a = m.M
	b = m.StepsLeft
	d = l1 - I
	v = float64(29.530588853)
	o = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_convert_i32_s(d), v)))
	Y = *(*float64)(unsafe.Add(a, uint32(c)+32))
	Z = *(*float64)(unsafe.Add(a, uint32(c)+16))
	w = base.F64_sub(Y, Z)
	x = float64(6.283185307179586)
	y = float64(180)
	n = base.F64_div(base.F64_mul(base.F64_sub(w, base.F64_mul(base.F64_floor(base.F64_div(w, x)), x)), y), float64(3.141592653589793))
	if base.F64_gt(n, y) != 0 {
		goto b
	}
	z = n
c:
	j = base.B2i32(24 < d-base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(o), v))))&base.F64_gt(z, float64(0)) + o
	m.StepsLeft = b - 1
	K = Fn9424(m, j, l2)
	a = m.M
	b = m.StepsLeft
	if d < K {
		goto d
	}
	e = j
e:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < O {
		goto a
	}
	q = 12
	P = base.I32_div_u_s(e, q)
	r = 0
	Q = base.I32_div_u_s(e^-1, q)
	if r <= e {
		goto f
	}
	f = r - Q
g:
	s = 12
	l = base.I32_rem_s(e, s)
	if l < 0 {
		goto h
	}
	h = l
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+232))
	m.StepsLeft = b - 1
	aa = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, f, h, l2)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < T {
		goto a
	}
	B = base.I64_extend_i32_s(d)
	C = B - aa
	if uint64(C-2147483647) <= 18446744069414584319 {
		goto j
	}
	t = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+232))
	m.StepsLeft = b - 1
	ab = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, f, t, l2)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < W {
		goto a
	}
	D = B - ab
	if uint64(D-2147483647) <= 18446744069414584319 {
		goto k
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
	u = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = h
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = base.I32_wrap_i64(C) + g
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = base.I32_wrap_i64(D) + g
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
b:
	z = base.F64_add(n, float64(-360))
	goto c
d:
	p = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < L {
		goto a
	}
	k = p - 1
	m.StepsLeft = b - 1
	N = Fn9424(m, k, l2)
	a = m.M
	b = m.StepsLeft
	if d < N {
		p = k
		goto l
	}
	e = k
	goto e
f:
	f = P + 1
	goto g
h:
	h = l + s
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
}
func Fn9518(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, E, F, f, G, H, au, av, I, aw, ax, s, J, K, L int64
	var t, u, N, O, ay, P, Q, R, S, az, T, U, l, V, W, X int64
	var Y, Z, n, aa, ab, aA int64
	var aB, c, o, ac, aC, aD, aE, e, d, g, v, aF, aG, h, ad, w int32
	var x, ae, af, aH, aI, p, aJ, aK, ag, aL, aM, aN, aO, ah, ai, aj int32
	var ak, q, al, aP, y, am, an, ao, z, aQ, ap, A, r, aR, aq, i int32
	var B, C, ar, as, aS, D, aT, at int32
	j = 0
	aB = m.G0
	c = aB - 96
	m.G0 = c
	if l1 == int64(-9223372036854775807-1) {
		goto d
	}
	if l1 <= 2147483647 {
		goto e
	}
	if l1 <= 9999999999999999 {
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aQ == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 39 < i {
		goto h
	}
	m.StepsLeft = b - 1
	B = Fn1061(m, 80)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if i != 0 {
		goto i
	}
j:
	ar = 40 - i
	if ar != 0 {
		goto k
	}
l:
	if C != 25542640 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	as = 80
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = as
h:
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(aS)
	n = l1
	D = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aa = 10
	ab = base.I64_div_s(n, aa)
	aA = n - ab*aa
	*(*uint8)(unsafe.Add(a, uint32(aT+D))) = uint8(aA)
	at = D + 1
	if 18 < uint64(n+9) {
		n = ab
		D = at
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
a:
	m.G0 = c + 96
	m.StepsLeft = b
	return
d:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = -999999999
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 34
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 3
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 4294967291705032738
	ac = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	m.StepsLeft = b - 1
	Fn9895(m, ac, 8574330, c+68)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if aC == o {
		goto q
	}
r:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aO == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	aE = aD | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aE)
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d <= 16 {
		goto s
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aF == 0 {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d <= h {
		goto u
	}
	ad = d << 1
	m.StepsLeft = b - 1
	w = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h != 0 {
		goto v
	}
w:
	ae = d - h
	if ae != 0 {
		goto x
	}
y:
	if x != 25542640 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = w
	af = ad
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = af
u:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI <= 0 {
		goto b
	}
	p = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p+e+9))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+p))) = uint8(aK)
	ag = p + 1
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag < aL {
		p = ag
		goto C
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aN
	goto r
s:
	if d <= 0 {
		goto D
	}
	E = base.I64_extend_i32_u(d)
	F = E & 3
	if 4 <= uint32(d) {
		goto E
	}
	L = k
	t = k
F:
	v = base.I32_wrap_i64(t) + e + 9
	u = t << 2
	N = L
	O = F
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
	P = ay<<(uint(u)%64) | N
	Q = O - 1
	if Q != 0 {
		v = v + 1
		u = u + 4
		N = P
		O = Q
		goto G
	}
	R = P
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = R
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto b
E:
	g = e + 12
	f = 0
	G = k
	H = k
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int64(*(*uint8)(unsafe.Add(a, uint32(g-3))))
	av = int64(*(*uint8)(unsafe.Add(a, uint32(g-2))))
	I = 4
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = au<<(uint(f)%64) | G | av<<(uint(f+I)%64) | aw<<(uint(f+8)%64) | ax<<(uint(f+12)%64)
	J = H + I
	K = f + 16
	if E<<2&8589934576 != K {
		g = g + 4
		f = K
		G = s
		H = J
		goto I
	}
	if F == 0 {
		R = s
		goto H
	}
	L = s
	t = J
	goto F
t:
	m.StepsLeft = b - 1
	aG = Fn1063(m, 1, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aG
	af = d
	goto B
v:
	base.MemoryCopy(m, w, x, h)
	goto w
x:
	base.MemoryFill(m, h+w, int32(0), ae)
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto A
e:
	ai = 16
	aj = base.I32_wrap_i64(l1)
	if aj != 0 {
		goto J
	}
	y = ai
	U = j
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 16 - y
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = int64(uint64(U) >> (uint(base.I64_extend_i32_u(y<<2)) % 64))
	goto a
J:
	ak = ai
	q = aj
	S = j
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = base.I64_rem_u_s(base.I64_extend_i32_s(q), int64(10))
	T = az<<60 | int64(uint64(S)>>4)
	al = ak - 1
	aP = base.I32_div_s(q, int32(10))
	if 18 < uint32(q+9) {
		ak = al
		q = aP
		S = T
		goto L
	}
	y = al
	U = T
	goto K
f:
	am = 16
	if base.B2i32(l1 == 0) == 0 {
		goto M
	}
	z = am
	Z = j
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = int64(uint64(Z) >> (uint(base.I64_extend_i32_u(z<<2)) % 64))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 16 - z
	goto a
M:
	l = l1
	an = am
	V = j
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 10
	X = base.I64_div_s(l, W)
	Y = (l-X*W)<<60 | int64(uint64(V)>>4)
	ao = an - 1
	if 18 < uint64(l+9) {
		l = X
		an = ao
		V = Y
		goto O
	}
	z = ao
	Z = Y
	goto N
g:
	ap = 40
	A = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(ap))
	m.StepsLeft = b - 1
	r = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r-4))))
	aq = 0
	if base.B2i32(aR&3 == aq)|base.B2i32(A == aq) != 0 {
		goto c
	}
	base.MemoryFill(m, r, int32(0), A)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	as = ap
	goto o
i:
	base.MemoryCopy(m, B, C, i)
	goto j
k:
	base.MemoryFill(m, i+B, int32(0), ar)
	goto l
m:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto n
}
func Fn9663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ai, d, s, S, t, u, v, n, T, w, x, aj, y, U, z int32
	var A, B, o, V, C, D, E, W, F, G, H, p, X, I, J, ak int32
	var al, am, an, e, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, c, K, aG, L, aH, aI, k, aJ, aK, l int32
	var g, N, Y, aL, Z, aM, h, aa, O, q, P, r, i, Q, ab, ac int32
	var aN, f, aO, aP, ad, aQ, ae, aR, af, ag, R, aS, ah int32
	j = 0
	ai = m.G0
	d = ai - 80
	m.G0 = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if base.B2i32(s == j)|base.B2i32(s != S) != 0 {
		w = s
		x = S
		goto g
	}
	t = l1 + 1
	u = 8505359
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if n == 0 {
		w = n
		x = v
		goto g
	}
	T = 1
	if n == v {
		t = t + T
		u = u + T
		goto m
	}
	w = n
	x = v
g:
	if w-x == 0 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aj - 100 {
	case 0:
		goto n
	default:
	case 3:
		goto o
	case 12:
		goto p
	}
d:
	an = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < an {
		goto c
	}
	e = l1 + 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch ao - 48 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 13:
		goto s
	case 54:
		goto t
	case 61:
		goto u
	case 63:
		goto v
	case 68:
		goto w
	case 74:
		goto x
	}
a:
	c = -1
b:
	if 0 <= c {
		L = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
c:
	m.G0 = d + 80
	m.StepsLeft = b
	return
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+L<<6)+4)))
	if aI&1 == 0 {
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = k
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	m.StepsLeft = b - 1
	l = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+76, l4)
	a = m.M
	b = m.StepsLeft
	if l == k {
		goto y
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if g < -1 {
		goto z
	}
	if g == -1 {
		goto A
	}
	Z = 1
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l+g<<(uint(Z)%32)))))
	if aM == 0 {
		h = g
		goto i
	}
	O = Z
	q = k
	P = g
	r = j
j:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	i = O
	Q = q
	ab = P
	ac = r
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = aN + L<<6
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aO&4 == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = aP - 4
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = aR - 4
	if af == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
e:
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(i)
	if i&2 == 0 {
		goto C
	}
	ag = base.I32_extend16_s(i) >> 5 << 1
	if ag != 0 {
		goto D
	}
E:
	if i&4 == 0 {
		goto c
	}
	R = Q - 4
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	ah = aS - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = ah
	if ah != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aG {
		goto c
	}
	L = K
	goto h
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if ak != 101 {
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if al != 114 {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if am != 0 {
		goto d
	}
	K = 9
	goto f
o:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	W = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if base.B2i32(E == 0)|base.B2i32(E != W) != 0 {
		I = E
		J = W
		goto k
	}
	F = l1 + 2
	G = 8463375
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if p == 0 {
		I = p
		J = H
		goto k
	}
	X = 1
	if p == H {
		F = F + X
		G = G + X
		goto F
	}
	I = p
	J = H
k:
	if I-J != 0 {
		goto d
	}
	K = 10
	goto f
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if base.B2i32(y == 0)|base.B2i32(y != U) != 0 {
		C = y
		D = U
		goto l
	}
	z = l1 + 2
	A = 8478609
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if o == 0 {
		C = o
		D = B
		goto l
	}
	V = 1
	if o == B {
		z = z + V
		A = A + V
		goto G
	}
	C = o
	D = B
l:
	if C-D != 0 {
		goto d
	}
	K = 8
	goto f
r:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aF != 0 {
		goto a
	}
	c = 7
	goto b
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aE != 0 {
		goto a
	}
	c = 6
	goto b
s:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aB - 48 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		goto a
	}
x:
	m.StepsLeft = b - 1
	aA = Fn1015(m, e, 8468815)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto a
	}
	c = 0
	goto b
w:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ax != 119 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if ay != 111 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if az != 0 {
		goto a
	}
	c = 2
	goto b
v:
	m.StepsLeft = b - 1
	at = Fn1015(m, e, 8461303)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto J
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if au != 110 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if av != 101 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if aw != 0 {
		goto a
	}
	c = 1
	goto b
u:
	m.StepsLeft = b - 1
	as = Fn1015(m, e, 8396718)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto a
	}
	c = 4
	goto b
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ap != 101 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aq != 119 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if ar != 0 {
		goto a
	}
	c = 3
	goto b
J:
	c = 5
	goto b
I:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aD != 0 {
		goto a
	}
	c = 7
	goto b
H:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if aC != 0 {
		goto a
	}
	c = 6
	goto b
y:
	i = 2
	Q = k
	ab = j
	ac = j
	goto B
z:
	O = 1
	q = k
	P = g
	r = j
	goto j
i:
	if h <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	aa = 65512
L:
	O = aa
	q = l
	P = h
	r = h + 1
	goto j
A:
	N = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = N + 2
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(N+l))))
	if aL != 0 {
		N = Y
		goto M
	}
	h = (Y - 2) >> 1
	goto i
K:
	aa = h<<5 | 8
	goto L
C:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	if 0 <= base.I32_extend16_s(i) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	goto c
D:
	base.MemoryCopy(m, f+6, d+18, ag)
	goto E
}
func Fn9872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, b, d, T, i, U, f, g, V, v, W, n, w, x, j, y int32
	var z, o, p, h, A, B, C, q, D, E, k, l, r, F, s, t int32
	var X, G, e, H, I, J, Y, u, K, Z, L, N, O, P, aa, Q int32
	var ab, R int32
	S = m.G0
	b = S - 80
	m.G0 = b
	m.StepsLeft = c - 1
	d = Fn1061(m, 32)
	a = m.M
	c = m.StepsLeft
	if d == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(T+l1<<3)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if f < 0 {
		goto d
	}
	g = f >> 5
e:
	if uint32(i) < uint32(g) {
		goto f
	}
	n = 65535
g:
	w = i + 1
	if w < g {
		goto h
	}
	x = g
i:
	if -1 <= i {
		goto j
	}
	j = 0
k:
	if f&17 == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	A = l0 + j<<1 + 14
n:
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(B)
	C = 0
	D = A
	E = C
	k = B
	l = C
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	r = 0
	if k&2 != 0 {
		goto p
	}
	F = l
q:
	if k&17 != 0 {
		goto r
	}
	s = F
s:
	t = s + l2<<1
	if l4 != 0 {
		goto t
	}
	G = 0
u:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l3
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = 25891088
	H = l3*37 + G + 298634171
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	if base.B2i32(s == e)|base.B2i32(l3 <= e) == e {
		goto v
	}
	O = r
w:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H*37 + O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	if k&4 == 0 {
		goto a
	}
	P = l - 4
	aa = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aa - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = ab - 4
	if R == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return d
d:
	g = U
	goto e
f:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f&2 != 0 {
		goto x
	}
	v = V
y:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1+v))))
	n = W
	goto g
x:
	v = l0 + 14
	goto y
h:
	x = w
	goto i
j:
	j = x
	goto k
b:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(q)
	D = o
	E = h
	k = q
	l = o
	goto o
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	q = 65512
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	o = z + j<<1
	p = g - j
	if p < 0 {
		A = o
		goto n
	}
	if n < p {
		goto A
	}
	h = p
B:
	if 1023 < uint32(h) {
		goto z
	}
	q = h<<5 | 8
	goto b
l:
	if f&2 != 0 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y != 0 {
		z = y
		goto c
	}
	goto m
C:
	z = l0 + 14
	goto c
A:
	h = n
	goto B
p:
	F = b + 22
	goto q
r:
	s = r
	goto s
t:
	X = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	G = X
	goto u
v:
	I = 1
	J = 32
	Y = base.I32_div_s(l3-J, J)
	u = t
	K = r
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	L = Z + K*37
	N = u + (Y<<(uint(I)%32) + 2)
	if uint32(N) < uint32(t+l3<<(uint(I)%32)) {
		u = N
		K = L
		goto D
	}
	O = L
	goto w
}
func Fn9979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, C, i, D, E, p, F, q, c, r, g, G, s, k, H, I int32
	var J, l, K, n, L, t, N, o, d, u, v, w, x, e, O, y int32
	var f, P, Q, R, S, T, z, A, h, U, V, W int32
	var B int64
	_ = V
	j = 0
	C = m.G0
	i = C - 16
	m.G0 = i
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25837860
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 25857440
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25893320
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l0 + 68
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < E {
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = p
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 8
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		goto b
	}
	q = l0 + 112
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 4771
	if l1 == 0 {
		goto h
	}
	c = l1
	r = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto i
	}
j:
	l = 0
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < K {
		n = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	n = l
e:
	m.StepsLeft = b - 1
	Fn8933(m, q, n, l2)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < L {
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if t&1 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = base.I32_extend16_s(t)
	if o < 0 {
		goto k
	}
	d = o >> 5
l:
	u = d & (d >> 31)
	v = d - u
	if d < v {
		goto m
	}
	w = v
n:
	x = 0
	if x <= d {
		goto o
	}
	e = x
p:
	if e <= 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if o&2 != 0 {
		goto q
	}
	y = O
r:
	f = u<<1 + y
	if f == 25893106 {
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if P != 111 {
		goto c
	}
	if uint32(e) < 2 {
		goto a
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if Q != 116 {
		goto c
	}
	if e == 2 {
		goto a
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if R != 104 {
		goto c
	}
	if uint32(e) < 4 {
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if S != 101 {
		goto c
	}
	if e == 4 {
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if T == 114 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25893106
s:
	z = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if z != 0 {
		c = z
		goto d
	}
	if r != 0 {
		goto b
	}
h:
	m.StepsLeft = b - 1
	h = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if h != 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < W {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
f:
	m.StepsLeft = b - 1
	Fn8933(m, q, h, l2)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return l0
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
i:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	s = 0
	m.StepsLeft = b - 1
	k = Fn8750(m, g, c+4, s)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if H&1 == s {
		n = k
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	goto j
u:
	A = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if A != 0 {
		c = A
		r = 1
		goto d
	}
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25893106
	if e == 5 {
		goto u
	}
	goto s
k:
	d = N
	goto l
m:
	w = d
	goto n
o:
	e = w
	goto p
q:
	y = c + 10
	goto r
t:
	U = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	m.StepsLeft = b - 1
	V = Fn8749(m, h, 25893106, 0, 5)
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn10189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, W, c, X, l, Y, n, Z, aa, ab, D, ac, ad, e, o, E int32
	var ae, F, f, p, af, ag, i, G, ah, q, H, r, ai, g, s, I int32
	var t, J, aj, K, L, j, N, d, O, u, ak, v, al, P, w, Q int32
	var R, x, y, S, k, am, T, z, U, h, an, A, ao, B, ap, V int32
	_, _, _, _ = Y, ak, al, ao
	C = 0
	W = m.G0
	c = W - 144
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if C < X {
		goto e
	}
	if l2 < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if n == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	if ab <= l2 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	e = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 25837860
	if e == 0 {
		goto f
	}
	o = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = o + 2
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(o+e))))
	if ae != 0 {
		o = E
		goto g
	}
	F = 1
	f = (E - 2) >> (uint(F) % 32)
	if f <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	p = 65512
i:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f + F
	L = f
	j = p
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	N = base.I32_extend16_s(j)
	if N < 0 {
		goto k
	}
	d = N >> 5
l:
	if 64 <= d {
		goto m
	}
	if d <= -2 {
		goto n
	}
	P = c + 16
	if d <= 0 {
		h = P
		goto o
	}
	w = P
	Q = d >> 31 & d
p:
	if j&2 != 0 {
		goto q
	}
	R = e
r:
	x = Q<<1 + R
	y = w
	S = d + 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32(k) <= 127 {
		goto t
	}
u:
	T = 0
v:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(T)
	z = 1
	U = S - z
	if z < U {
		x = x + 2
		y = y + z
		S = U
		goto s
	}
	h = w
o:
	if 0 <= d {
		goto w
	}
x:
	A = 0
	m.StepsLeft = b - 1
	ao = Fn8485(m, l0, h, A, A, A)
	a = m.M
	b = m.StepsLeft
	if h == c+16 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
c:
	if j&4 == 0 {
		goto a
	}
	B = e - 4
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	V = ap - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = V
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return
e:
	l = 0
	m.StepsLeft = b - 1
	Y = Fn8485(m, l0, 8637602, l, l, l)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(K)
	L = l2
	j = K
	goto j
b:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	ag = m.G0
	i = ag - 32
	m.G0 = i
	G = *(*int32)(unsafe.Add(a, _consts[90]))
	if G == 0 {
		goto y
	}
	q = G
z:
	if l0 == q {
		goto A
	}
	H = 4
	r = l0 + H
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ai != 2 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = 0
	if base.B2i32(s == I)|base.B2i32(s == 25542640) == I {
		goto B
	}
C:
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = 0
	if base.B2i32(t == J)|base.B2i32(t == 25542640) == J {
		goto D
	}
E:
	if g == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
d:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aj)
	m.StepsLeft = b - 1
	Fn8478(m, r, q+H)
	a = m.M
	b = m.StepsLeft
A:
	m.G0 = i + 32
	goto a
h:
	p = f<<5 | 8
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	m.StepsLeft = b - 1
	ah = Fn8475(m, i+28)
	a = m.M
	b = m.StepsLeft
	q = ah
	goto z
B:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto C
D:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto E
k:
	d = L
	goto l
m:
	m.StepsLeft = b - 1
	O = Fn1061(m, d+1)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		w = O
		Q = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	u = 0
	m.StepsLeft = b - 1
	ak = Fn8485(m, l0, 8637602, u, u, u)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	v = 0
	m.StepsLeft = b - 1
	al = Fn8485(m, l0, c+16, v, v, v)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	R = c + 86
	goto r
t:
	am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[89])))
	if int32(uint32(am)>>(uint(k)%32))&1 != 0 {
		T = k
		goto v
	}
	goto u
w:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(an)
	goto x
}
func Fn10228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, ak, B, p, q, C, e, r, D, E, F, al, am, G, H int32
	var I, an, J, K, l, L, N, s, t, O, P, Q, R, ao, ap, n int32
	var d, S, T, U, g, aq, o, V, W, X, Y, j, ar, u, Z, aa int32
	var as, ab, v, ac, w, x, at, au, ad, ae, af, ag, y, z, av, f int32
	var h, i, aw, ah, ax, ai, ay, aj, k int32
	_ = ao
	A = m.G0
	c = A + -64
	m.G0 = c
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < 0 {
		goto d
	}
	q = p >> 5
e:
	if q <= l2 {
		goto f
	}
	C = 6
	e = l2
	r = p
	D = B
	E = q
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if F&1 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = base.I32_extend16_s(F)
	if G < 0 {
		goto i
	}
	H = G >> 5
j:
	I = H
k:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r&2 != 0 {
		goto l
	}
	J = an
m:
	K = base.I32_extend16_s(r)
	if K < 0 {
		goto n
	}
	l = K >> 5
o:
	if e < l {
		goto p
	}
	L = l
q:
	N = 0
	if N <= e {
		goto r
	}
	s = N
s:
	t = E - e
	O = l - s
	if t < O {
		goto t
	}
	P = O
u:
	Q = 0
	if Q <= t {
		goto v
	}
	R = Q
w:
	m.StepsLeft = b - 1
	ao = Fn8759(m, c, 0, I, J, s, R)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if n < 0 {
		goto x
	}
	d = n >> 5
y:
	if d == 0 {
		goto a
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	T = 1
	U = S & T
	g = base.I32_extend16_s(S)
	if n&T != 0 {
		goto z
	}
	if U != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 0 {
		goto A
	}
	o = g >> 5
B:
	V = o & (o >> 31)
	W = o - V
	if d < W {
		goto C
	}
	X = W
D:
	Y = 0
	if Y <= d {
		goto E
	}
	j = Y
F:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto G
	}
	u = ar
H:
	if u != 0 {
		goto I
	}
	if j == 0 {
		f = e
		h = d
		i = g
		goto b
	}
a:
	af = e + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if y < 0 {
		goto J
	}
	z = y >> 5
K:
	if af < z {
		e = af
		r = y
		D = ag
		E = z
		goto g
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	f = -1
	h = 0
	i = av
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if i&4 == 0 {
		k = f
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = aw - 4
	ax = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = ax - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		k = f
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = ay - 4
	if aj == 25542640 {
		k = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	k = f
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return k
d:
	q = B
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	k = -1
	goto c
h:
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(al)
	I = 0
	goto k
i:
	H = am
	goto j
l:
	J = l0 + C
	goto m
n:
	l = D
	goto o
p:
	L = e
	goto q
r:
	s = L
	goto s
t:
	P = t
	goto u
v:
	R = P
	goto w
x:
	d = ap
	goto y
z:
	if U == 0 {
		goto a
	}
	f = e
	h = d
	i = g
	goto b
A:
	o = aq
	goto B
C:
	X = d
	goto D
E:
	j = X
	goto F
G:
	u = l1 + C
	goto H
I:
	Z = 0
	if Z < d {
		goto L
	}
	aa = Z
M:
	if j != aa {
		goto a
	}
	if j == 0 {
		f = e
		h = d
		i = g
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&2 != 0 {
		goto N
	}
	ab = as
O:
	v = V<<1 + ab
	ac = u + d>>31&d<<1
	if v == ac {
		f = e
		h = d
		i = g
		goto b
	}
	w = v
	x = ac
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if at != au {
		goto a
	}
	ad = 2
	ae = w + ad
	if uint32(ae) < uint32(v+j<<1) {
		w = ae
		x = x + ad
		goto P
	}
	f = e
	h = d
	i = g
	goto b
L:
	aa = d
	goto M
N:
	ab = A + -58
	goto O
J:
	z = ag
	goto K
}
func Fn10409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, ah, ai, e, q, aj, r, ak, s, y, t, u, z, al, A int32
	var B, C, D, E, F, G, f, g, H, am, I, an, J, ao, K, ap int32
	var n, aq, ar, as, at, L, N, O, au, av, aw, P, ax, Q, ay, R int32
	var az, aA, S, aB, j, k, T, o, l, U, V, p, aC, W, X, Y int32
	var d, h, i, Z, aa, v, w, aD, ab, ac, ad, aE, aF, ae, aG, af int32
	var aH, ag int32
	_ = aD
	x = m.G0
	c = x + -64
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ah {
		goto a
	}
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if l3 != 0 {
		goto f
	}
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	S = Fn8593(m, aA, c)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE&4 == 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = aF - 4
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aG - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = aH - 4
	if ag == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	e = Fn1018(m, l3)
	a = m.M
	b = m.StepsLeft
	q = 0
	m.StepsLeft = b - 1
	aj = Fn8754(m, c, e, e, q, q, q)
	a = m.M
	b = m.StepsLeft
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aj != 0 {
		goto h
	}
	if r&4 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = aw - 4
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ax - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = ay - 4
	if R == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
d:
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto c
h:
	if 0 < e {
		goto i
	}
	O = r
j:
	au = O&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(au)
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	av = N | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(av)
	goto c
i:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r&2 != 0 {
		goto l
	}
	s = ak
m:
	y = e & 7
	if y == 0 {
		goto n
	}
	t = l3
	u = s
	z = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(al)
	A = u + 2
	B = 1
	C = t + B
	D = z - B
	if D != 0 {
		t = C
		u = A
		z = D
		goto o
	}
	E = C
	F = A
	G = e & -8
p:
	if 8 <= uint32(e) {
		goto q
	}
r:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(e) {
		goto k
	}
	O = N
	goto j
l:
	s = x + -58
	goto m
n:
	E = l3
	F = s
	G = e
	goto p
q:
	f = E
	g = F
	H = G + 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(am)
	I = 2
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+I))) = uint16(an)
	J = 4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+I))))
	*(*uint16)(unsafe.Add(a, uint32(g+J))) = uint16(ao)
	K = 6
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+K))) = uint16(ap)
	n = 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	*(*uint16)(unsafe.Add(a, uint32(g+n))) = uint16(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+K))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(at)
	L = H - n
	if n < L {
		f = f + n
		g = g + 16
		H = L
		goto s
	}
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	m.StepsLeft = b - 1
	j = Fn8593(m, aB, c)
	a = m.M
	b = m.StepsLeft
	k = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if 67108863 < uint32(k) {
		goto u
	}
	T = k<<6 | 4
v:
	m.StepsLeft = b - 1
	o = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	l = o + 4
	if k == 0 {
		goto w
	}
	U = 7
	if j&U != U {
		goto x
	}
	Y = l
y:
	if 7 <= uint32(j&67108863) {
		goto z
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if j <= 0 {
		goto b
	}
	aa = j + 1
	v = S
	w = o + 68
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aD = Fn8750(m, w, v, 0)
	a = m.M
	b = m.StepsLeft
	ab = -64
	ac = 1
	ad = aa - ac
	if uint32(ac) < uint32(ad) {
		aa = ad
		v = v - ab
		w = w - ab
		goto A
	}
	goto b
u:
	T = -1
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto b
x:
	V = (j + 1) & 7
	p = l
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 25837860
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(p+4))) = uint16(aC)
	W = p - -64
	X = V - 1
	if X != 0 {
		V = X
		p = W
		goto B
	}
	Y = W
	goto y
z:
	d = Y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 25837860
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(d+452))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d+448))) = h
	*(*uint16)(unsafe.Add(a, uint32(d+388))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d+384))) = h
	*(*uint16)(unsafe.Add(a, uint32(d+324))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d+320))) = h
	*(*uint16)(unsafe.Add(a, uint32(d+260))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d+256))) = h
	*(*uint16)(unsafe.Add(a, uint32(d+196))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d+192))) = h
	*(*uint16)(unsafe.Add(a, uint32(d+132))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d+128))) = h
	*(*uint16)(unsafe.Add(a, uint32(d+68))) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = h
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(i)
	Z = d + 512
	if Z != l+k<<6 {
		d = Z
		goto C
	}
	goto e
	goto e
}
func Fn10451(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, B, l, C, d, n, D, o, b, E, F, e, G, H, I, p int32
	var q, J, g, K, L, N, r, s, O, h, P, Q, R, S, T, U int32
	var V, t int32
	var u, v, w, W, X, Y int64
	var x, f, y, i, z, A, j float64
	_ = G
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B <= k {
		goto e
	}
	t = k
f:
	m.StepsLeft = c
	return t
e:
	m.StepsLeft = c - 1
	l = Fn1061(m, 256)
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		goto g
	}
	C = m.G0
	d = C - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[90]))
	if n != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = c - 1
	D = Fn8475(m, d)
	a = m.M
	c = m.StepsLeft
	o = D
i:
	m.StepsLeft = c - 1
	b = Fn8958(m, l, l0, o, l2)
	a = m.M
	c = m.StepsLeft
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+248)) = uint16(E)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(b))) = 25873188
	F = m.G0
	e = F - 16
	m.G0 = e
	if d != 0 {
		goto j
	}
k:
	m.G0 = e + 16
	W = *(*int64)(unsafe.Add(a, uint32(d)+8))
	X = base.I64_div_s(W, int64(1000))
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < I {
		goto a
	}
	x = float64(1.838821689216e+17)
	Y = *(*int64)(unsafe.Add(a, uint32(d)))
	f = base.F64_convert_i64_s(X + Y*1000)
	if base.F64_gt(f, x) != 0 {
		goto l
	}
	y = float64(-1.84303902528e+17)
	if base.F64_lt(f, y) != 0 {
		goto m
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	g = J
	i = f
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = i
	K = g&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(K)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(L)
a:
	m.G0 = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < N {
		goto b
	}
	z = float64(1.838821689216e+17)
	if base.F64_gt(l1, z) != 0 {
		goto o
	}
	A = float64(-1.84303902528e+17)
	if base.F64_lt(l1, A) != 0 {
		goto p
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	h = O
	j = l1
d:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	P = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(P)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(Q)
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+48))
	m.StepsLeft = c - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, b, l2)
	a = m.M
	c = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.StepsLeft = c - 1
	m.T0[V].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	t = T
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = c
	return 0
h:
	o = n
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = c - 1
	G = Fn918(m, 0, 1000, e+8)
	a = m.M
	c = m.StepsLeft
	u = *(*int64)(unsafe.Add(a, uint32(e)+8))
	v = 1000000000
	w = base.I64_div_u_s(u, v)
	*(*int64)(unsafe.Add(a, uint32(d))) = w
	H = base.I32_div_u_s(base.I32_wrap_i64(u-w*v), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(H)
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
l:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if p&16 != 0 {
		g = p
		i = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if q&16 != 0 {
		g = q
		i = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
o:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if r&16 != 0 {
		h = r
		j = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
p:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if s&16 != 0 {
		h = s
		j = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
}
func Fn10585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aQ, e, aR, B, ad, aS, F, ae, af, aT, C, aU, G, ag, H int32
	var aV, ah, aW, ai, aj, l, aX, ak, al, q, I, aY, am, r, s, J int32
	var K, f, an, ao, i, ap, L, t, n, aZ, N, D, O, P, a0, a1 int32
	var a2, a3, a4, a5, a6, aq, a7, Q, E, ar, o, a8, as, at, u, R int32
	var a9, au, v, w, S, T, g, av, aw, j, ax, U, V, x, ba, W int32
	var X, bb, ay, bc, az, aA, p, bd, aB, aC, y, Y, be, aD, z, A int32
	var Z, aa, h, aE, aF, k, aG, ab, ac, aH, bf, aI, aJ, aK, bg, bh int32
	var bi, aL, bj, bk, aM, bl, d int32
	var aN, aO, aP int64
	c = 0
	aQ = m.G0
	e = aQ - 16
	m.G0 = e
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if B < c {
		goto o
	}
	ad = B >> 5
p:
	if ad < 3 {
		d = c
		goto a
	}
	if B&17 != 0 {
		F = 0
		goto f
	}
	if B&2 != 0 {
		F = l0 + 6
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = aS
f:
	ae = 3
	af = 0
	m.StepsLeft = b - 1
	aT = Fn8901(m, F, ae, 25906428, ae, 69632, af, af)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l4))) = C
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if G < C {
		goto q
	}
	ag = G >> 5
r:
	if uint32(ag) < 4 {
		d = c
		goto a
	}
	H = l0 + 6
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G&2 != 0 {
		goto s
	}
	ah = aV
t:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+6)))
	switch aW - 43 {
	case 0:
		goto g
	default:
		d = c
	case 2:
		goto u
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
o:
	ad = aR
	goto p
q:
	ag = aU
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	ai = e + 12
	aj = 0
	l = *(*int32)(unsafe.Add(a, uint32(ai)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	al = base.I32_extend16_s(ak)
	if al < aj {
		goto v
	}
	q = al >> 5
w:
	if l < q {
		goto x
	}
	I = l
y:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak&2 != 0 {
		goto z
	}
	am = aY
A:
	r = 0
	s = l<<1 + am + 2
	J = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r+(l-I) == 0 {
		goto C
	}
	K = r + l
	if uint32(q) <= uint32(K) {
		i = 65535
		goto b
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(s-2))))
	if f&63488 != 55296 {
		i = f
		goto b
	}
	if f&1024 == 0 {
		goto D
	}
	if K <= 0 {
		i = f
		goto b
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(s-4))))
	if ao&64512 != 55296 {
		i = f
		goto b
	}
	i = f + ao<<10 - 56613888
b:
	m.StepsLeft = b - 1
	ap = Fn8559(m, i)
	a = m.M
	b = m.StepsLeft
	if ap < 0 {
		L = K
		goto h
	}
	aN = base.I64_extend_i32_u(ap) + base.I64_extend_i32_s(J)*10
	if aN <= 2147483647 {
		r = r + 1
		s = s + 2
		J = base.I32_wrap_i64(aN)
		goto B
	}
	t = -1
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if N < 0 {
		goto E
	}
	D = N >> 5
F:
	if n == D {
		goto G
	}
	if base.B2i32(1 < uint32(n-5))|base.B2i32(uint32(D) <= uint32(n)) != 0 {
		d = c
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N&2 != 0 {
		goto H
	}
	aq = a6
I:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+aq))))
	if a7 != 58 {
		d = c
		goto a
	}
	Q = n + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	if Q == D {
		d = c
		goto a
	}
	E = e + 12
	ar = 0
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	at = base.I32_extend16_s(as)
	if at < ar {
		goto J
	}
	u = at >> 5
K:
	if o < u {
		goto L
	}
	R = o
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as&2 != 0 {
		goto N
	}
	au = a9
O:
	v = 0
	w = o<<1 + au + 2
	S = ar
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v+(o-R) == 0 {
		goto Q
	}
	T = v + o
	if uint32(u) <= uint32(T) {
		j = 65535
		goto c
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(w-2))))
	if g&63488 != 55296 {
		j = g
		goto c
	}
	if g&1024 == 0 {
		goto R
	}
	if T <= 0 {
		j = g
		goto c
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(w-4))))
	if aw&64512 != 55296 {
		j = g
		goto c
	}
	j = g + aw<<10 - 56613888
c:
	m.StepsLeft = b - 1
	ax = Fn8559(m, j)
	a = m.M
	b = m.StepsLeft
	if ax < 0 {
		U = T
		goto j
	}
	aO = base.I64_extend_i32_u(ax) + base.I64_extend_i32_s(S)*10
	if aO <= 2147483647 {
		v = v + 1
		w = w + 2
		S = base.I32_wrap_i64(aO)
		goto P
	}
	V = -1
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = V
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x-Q != 2 {
		d = c
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if W < 0 {
		goto S
	}
	X = W >> 5
T:
	if X <= x {
		goto e
	}
	if uint32(X) <= uint32(x) {
		d = c
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W&2 != 0 {
		goto U
	}
	ay = bb
V:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1+ay))))
	if bc != 58 {
		d = c
		goto a
	}
	az = x + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = az
	aA = 0
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	aC = base.I32_extend16_s(aB)
	if aC < aA {
		goto W
	}
	y = aC >> 5
X:
	if p < y {
		goto Y
	}
	Y = p
Z:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB&2 != 0 {
		goto aa
	}
	aD = be
ab:
	z = 0
	A = p<<1 + aD + 2
	Z = aA
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z+(p-Y) == 0 {
		goto ad
	}
	aa = z + p
	if uint32(y) <= uint32(aa) {
		k = 65535
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(A-2))))
	if h&63488 != 55296 {
		k = h
		goto d
	}
	if h&1024 == 0 {
		goto ae
	}
	if aa <= 0 {
		k = h
		goto d
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(A-4))))
	if aF&64512 != 55296 {
		k = h
		goto d
	}
	k = h + aF<<10 - 56613888
d:
	m.StepsLeft = b - 1
	aG = Fn8559(m, k)
	a = m.M
	b = m.StepsLeft
	if aG < 0 {
		ab = aa
		goto l
	}
	aP = base.I64_extend_i32_u(aG) + base.I64_extend_i32_s(Z)*10
	if aP <= 2147483647 {
		z = z + 1
		A = A + 2
		Z = base.I32_wrap_i64(aP)
		goto ac
	}
	ac = -1
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ac
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aH-az != 2 {
		d = c
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aI < 0 {
		goto af
	}
	aJ = aI >> 5
ag:
	if aJ <= aH {
		goto e
	}
	d = c
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto g
s:
	ah = H
	goto t
v:
	q = aX
	goto w
x:
	I = q
	goto y
z:
	am = l0 + 6
	goto A
h:
	if l == L {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = L
	t = J
	goto i
C:
	L = I
	goto h
D:
	if r+(l-q+1) == 0 {
		i = f
		goto b
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if an&64512 != 56320 {
		i = f
		goto b
	}
	i = f<<10 + an - 56613888
	goto b
ah:
	t = -1
	goto i
e:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	aM = 60
	bl = *(*int32)(unsafe.Add(a, uint32(l4)))
	d = base.B2i32(bj < 24) & base.B2i32(bk < aM) & base.B2i32(bl < aM)
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	goto e
ai:
	aK = 100
	bg = base.I32_rem_s(t, aK)
	*(*int32)(unsafe.Add(a, uint32(l3))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = base.I32_div_s(bh, aK)
	aL = bi
	goto n
E:
	D = aZ
	goto F
G:
	if 10 < uint32(n) {
		d = c
		goto a
	}
	O = int32(1) << (uint(n) % 32)
	if O&96 != 0 {
		goto e
	}
	if O&384 != 0 {
		goto ai
	}
	if O&1536 == 0 {
		d = c
		goto a
	}
	P = 100
	a0 = base.I32_rem_s(t, P)
	*(*int32)(unsafe.Add(a, uint32(l4))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a2 = base.I32_div_s(a1, P)
	a3 = base.I32_rem_s(a2, P)
	*(*int32)(unsafe.Add(a, uint32(l3))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a5 = base.I32_div_s(a4, int32(10000))
	aL = a5
	goto n
H:
	aq = H
	goto I
J:
	u = a8
	goto K
L:
	R = u
	goto M
N:
	au = l0 + 6
	goto O
j:
	if o == U {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U
	V = S
	goto k
Q:
	U = R
	goto j
R:
	if v+(o-u+1) == 0 {
		j = g
		goto c
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if av&64512 != 56320 {
		j = g
		goto c
	}
	j = g<<10 + av - 56613888
	goto c
aj:
	V = -1
	goto k
S:
	X = ba
	goto T
U:
	ay = H
	goto V
W:
	y = bd
	goto X
Y:
	Y = y
	goto Z
aa:
	aD = l0 + 6
	goto ab
l:
	if p == ab {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	ac = Z
	goto m
ad:
	ab = Y
	goto l
ae:
	if z+(p-y+1) == 0 {
		k = h
		goto d
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aE&64512 != 56320 {
		k = h
		goto d
	}
	k = h<<10 + aE - 56613888
	goto d
ak:
	ac = -1
	goto m
af:
	aJ = bf
	goto ag
}
func Fn10637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var w, x, U, r, l, V, s, y, d, z, A, B, b, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, C, ah, ai, aj, n, D, E, t int32
	var c, ak, F, G, f, H, I, u, al, i, g, J, K, j, am, an int32
	var L, o, N, O, h, P, Q, k, ao, R, p, S, T, q, v int32
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	x = -1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if r < w {
		goto h
	}
	l = r >> 5
i:
	if l <= l2 {
		v = x
		goto e
	}
	if uint32(l) <= uint32(l2) {
		b = 65535
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r&2 != 0 {
		goto j
	}
	s = V
k:
	y = s + l2<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if d&63488 != 55296 {
		b = d
		goto b
	}
	if d&1024 == 0 {
		goto l
	}
	if l2 <= 0 {
		b = d
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(y-2))))
	if B&64512 != 55296 {
		b = d
		goto b
	}
	b = d + B<<10 - 56613888
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if W == b {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if X == b {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if Y == b {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if Z == b {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if aa == b {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if ab == b {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if ac == b {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if ad == b {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if ae == b {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if af == b {
		goto v
	}
	if uint32(b) <= 55295 {
		goto w
	}
	if uint32(b) <= 65535 {
		goto x
	}
	if 1114111 < uint32(b) {
		n = 4756
		goto c
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[106]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+ai<<1)+uint32(_consts[107]))))
	n = b&31 + aj<<2
c:
	D = 1
	E = int32(*(*uint16)(unsafe.Add(a, uint32(n<<(uint(D)%32))+uint32(_consts[107]))))
	if 704 <= uint32(E) {
		goto y
	}
	t = int32(uint32(E)>>6) - D
z:
	if 9 < uint32(t) {
		v = x
		goto e
	}
	c = t
a:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	G = base.I32_extend16_s(F)
	if G < 0 {
		goto A
	}
	f = G >> 5
B:
	if l2 < f {
		goto C
	}
	H = f
D:
	I = 0
	if I <= l2 {
		goto E
	}
	u = I
F:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if F&2 != 0 {
		goto G
	}
	i = al
H:
	if f < 0 {
		goto I
	}
	g = u
	J = 2
J:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if f <= g {
		q = g
		goto d
	}
	K = 1
	j = g + K
	am = int32(*(*uint16)(unsafe.Add(a, uint32(i+g<<(uint(K)%32)))))
	if am&64512 != 55296 {
		o = j
		goto f
	}
	if j == f {
		o = j
		goto f
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(i+j<<1))))
	if an&64512 == 56320 {
		goto K
	}
	L = j
L:
	o = L
f:
	N = 1
	O = J - N
	if N < O {
		g = o
		J = O
		goto J
	}
	q = o
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q - l2
	v = c
e:
	m.StepsLeft = e
	return v
h:
	l = U
	goto i
j:
	s = l1 + 6
	goto k
l:
	z = l2 + 1
	if l == z {
		b = d
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(s+z<<1))))
	if A&64512 != 56320 {
		b = d
		goto b
	}
	b = d<<10 + A - 56613888
	goto b
m:
	c = 0
	goto a
n:
	c = 1
	goto a
o:
	c = 2
	goto a
p:
	c = 3
	goto a
q:
	c = 4
	goto a
r:
	c = 5
	goto a
s:
	c = 6
	goto a
t:
	c = 7
	goto a
u:
	c = 8
	goto a
v:
	c = 9
	goto a
w:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[107]))))
	n = b&31 + ag<<2
	goto c
x:
	if uint32(b) < 56320 {
		goto M
	}
	C = 0
N:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+C)+uint32(_consts[107]))))
	n = b&31 + ah<<2
	goto c
M:
	C = 640
	goto N
y:
	t = -1
	goto z
A:
	f = ak
	goto B
C:
	H = l2
	goto D
E:
	u = H
	goto F
G:
	i = l1 + 6
	goto H
I:
	h = u
	P = 2
O:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(i+h<<1))))
	if base.B2i32(Q == 0)&base.B2i32(f <= h) != 0 {
		q = h
		goto d
	}
	k = h + 1
	if Q&64512 != 55296 {
		p = k
		goto g
	}
	if k == f {
		p = k
		goto g
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(i+k<<1))))
	if ao&64512 == 56320 {
		goto P
	}
	R = k
Q:
	p = R
g:
	S = 1
	T = P - S
	if S < T {
		h = p
		P = T
		goto O
	}
	q = p
	goto d
K:
	L = g + 2
	goto L
P:
	R = h + 2
	goto Q
}
func Fn10645(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, T, c, U, p, q, r, s, V, W, d, X, Y, t, Z, e int32
	var u, v, w, aa, ab, ac, x, ad, y, ae, f, g, af, h, z, ag int32
	var A, ah, B, C, i, j, k, D, E, F, l, G, n, H, I, ai int32
	var aj, ak, al, am, J, K, an, ao, ap, aq, ar, as, at, L, au, av int32
	var aw, ax, ay, N, az, O, aA, P, aB, aC, Q, aD, R, aE, S int32
	_, _, _, _, _, _ = U, ac, ak, am, ap, ar
	o = 0
	T = m.G0
	c = T - 144
	m.G0 = c
	m.StepsLeft = b - 1
	U = Fn10648(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = o
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(p)
	q = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = c + 140
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	m.StepsLeft = b - 1
	d = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, r, l1, s)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+28))
	m.StepsLeft = b - 1
	t = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, s)
	a = m.M
	b = m.StepsLeft
	if t == o {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if 0 < Z {
		goto a
	}
	e = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if v != 0 {
		goto h
	}
	w = 8637602
i:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, e, w, c+76)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if x&1 != 0 {
		goto j
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+80)))
	if y&1 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = base.I32_extend16_s(x)
	if f < 0 {
		goto k
	}
	g = f >> 5
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+84))
	h = base.I32_extend16_s(y)
	if h < 0 {
		goto m
	}
	z = h >> 5
n:
	if g != z {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&2 != 0 {
		goto o
	}
	A = ag
p:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if h&2 != 0 {
		goto q
	}
	B = ah
r:
	C = g << 1
	i = 0
	if C == i {
		n = i
		goto f
	}
	j = A
	k = B
	D = C
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if E == F {
		goto t
	}
	n = E - F
f:
	if n == 0 {
		goto c
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = c + 12
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, e, 1, I)
	a = m.M
	b = m.StepsLeft
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if 32 <= uint32(al) {
		goto u
	}
v:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = c + 12
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+36))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, e, 8, K)
	a = m.M
	b = m.StepsLeft
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if uint32(aq) < 32 {
		goto c
	}
	m.StepsLeft = b - 1
	ar = Fn10649(m, l0, l1, e, 0, K)
	a = m.M
	b = m.StepsLeft
c:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+28))
	m.StepsLeft = b - 1
	L = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, c+140)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if au <= 0 {
		e = L
		goto g
	}
a:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ax&4 == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = ay - 4
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	O = az - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = aA - 4
	if P == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25837860
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if aB&4 == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Q = aC - 4
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aD - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	S = aE - 4
	if S == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = c + 144
	m.StepsLeft = b
	return
h:
	w = v
	goto i
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if ad&1 == 0 {
		goto b
	}
	goto c
k:
	g = ae
	goto l
m:
	z = af
	goto n
o:
	A = l1 + 6
	goto p
q:
	B = c + 82
	goto r
t:
	l = 1
	G = D - l
	if G != 0 {
		j = j + l
		k = k + l
		D = G
		goto s
	}
	n = i
	goto f
u:
	m.StepsLeft = b - 1
	am = Fn10649(m, l0, l1, e, 1, I)
	a = m.M
	b = m.StepsLeft
	goto v
}
func Fn10827(m *base.Module, l0 float64) float64 {
	var g int64
	var h, d int32
	var i, b, j, a, k, l, c, n, o, e, p, f, q, r float64
	g = base.I64_reinterpret_f64(l0)
	h = base.I32_wrap_i64(int64(uint64(g) >> 32))
	d = h & 2147483647
	if 1072693248 <= uint32(d) {
		goto a
	}
	if uint32(d) <= 1071644671 {
		goto b
	}
	j = float64(1)
	a = base.F64_mul(base.F64_sub(j, base.F64_abs(l0)), float64(0.5))
	k = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), j)
	l = base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666)))
	c = base.F64_sqrt(a)
	if 1072640819 <= uint32(d) {
		goto c
	}
	o = float64(0.7853981633974483)
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	p = base.F64_div(base.F64_sub(a, base.F64_mul(e, e)), base.F64_add(c, e))
	f = base.F64_add(base.F64_add(base.F64_sub(o, base.F64_add(e, e)), base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_add(p, p)), base.F64_mul(base.F64_add(c, c), base.F64_div(l, k)))), o)
d:
	if 0 < h {
		goto e
	}
	q = base.F64_neg(f)
f:
	r = q
g:
	return r
a:
	if base.I32_wrap_i64(g)|(d-1072693248) != 0 {
		i = base.F64_sub(l0, l0)
		return base.F64_div(i, i)
	}
	return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), base.F64_mul(l0, float64(6.123233995736766e-17)))
b:
	if base.B2i32(uint32(d) < 1045430272)&base.F64_gt(base.F64_add(l0, float64(1e+300)), float64(1)) != 0 {
		r = l0
		goto g
	}
	b = base.F64_mul(l0, l0)
	return base.F64_add(l0, base.F64_mul(l0, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))))
c:
	n = base.F64_add(c, base.F64_mul(c, base.F64_div(l, k)))
	f = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(n, n), float64(-6.123233995736766e-17)))
	goto d
e:
	q = f
	goto f
}
func Fn10832(m *base.Module, l0 float64) float64 {
	a := m.M
	var k, l, n, B, C, D, E, F, G, H, o, i, p, q, I, b float64
	var r, s, d, j, t, u, f, J, v float64
	var g int64
	var h, w, e, K, L, x, y, z, c, A int32
	_, _ = K, L
	k = float64(0)
	g = base.I64_reinterpret_f64(l0)
	h = base.I32_wrap_i64(int64(uint64(g) >> 63))
	w = base.I32_wrap_i64(int64(uint64(g) >> 32))
	e = w & 2147483647
	if 1082535490 <= uint32(e) {
		goto b
	}
	if uint32(e) < 1071001155 {
		goto c
	}
	if 1072734897 < uint32(e) {
		goto a
	}
	if base.F64_eq(l0, float64(1)) != 0 {
		v = float64(2.718281828459045)
		goto d
	}
	x = h << 3
	F = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
	G = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[112])))
	z = base.B2i32(h == 0) - h
	i = F
	p = G
e:
	q = base.F64_sub(l0, p)
	b = base.F64_sub(q, i)
	c = z
	r = i
	s = q
f:
	d = base.F64_mul(b, b)
	j = base.F64_sub(b, base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	t = base.F64_mul(b, j)
	if c == 0 {
		goto g
	}
	if -1022 < c {
		goto h
	}
	A = 2121269248
i:
	u = base.F64_reinterpret_i64(base.I64_extend_i32_u(c<<20+A) << 32)
	f = base.F64_add(base.F64_sub(s, base.F64_sub(r, base.F64_div(t, base.F64_sub(float64(2), j)))), float64(1))
	if -1021 <= c {
		goto j
	}
	J = *(*float64)(unsafe.Add(a, _consts[110]))
	v = base.F64_mul(base.F64_mul(f, u), J)
d:
	return v
k:
	return base.F64_add(l0, float64(1))
c:
	if uint32(e) <= 1043333119 {
		goto l
	}
m:
	b = l0
	c = 0
	r = k
	s = k
	goto f
a:
	H = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[109])))
	y = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), H))
	o = base.F64_convert_i32_s(y)
	z = y
	i = base.F64_mul(o, float64(1.9082149292705877e-10))
	p = base.F64_mul(o, float64(0.6931471803691238))
	goto e
b:
	if 2146435072 <= uint32(e) {
		goto n
	}
	if base.F64_gt(l0, float64(709.782712893384)) != 0 {
		goto o
	}
	if base.F64_lt(l0, float64(-745.1332191019411)) == 0 {
		goto a
	}
	L = 25936968
	D = *(*float64)(unsafe.Add(a, _consts[110]))
	E = *(*float64)(unsafe.Add(a, _consts[110]))
	return base.F64_mul(D, E)
n:
	if 0 <= g {
		goto p
	}
	l = float64(0)
q:
	if base.I32_wrap_i64(g)|w&1048575 != 0 {
		goto r
	}
	n = l
s:
	return n
p:
	l = l0
	goto q
r:
	n = base.F64_add(l0, l0)
	goto s
o:
	K = 25936960
	B = *(*float64)(unsafe.Add(a, _consts[108]))
	C = *(*float64)(unsafe.Add(a, _consts[108]))
	return base.F64_mul(B, C)
l:
	I = *(*float64)(unsafe.Add(a, _consts[108]))
	if base.F64_gt(base.F64_add(l0, I), float64(1)) != 0 {
		goto k
	}
	goto m
g:
	return base.F64_add(base.F64_sub(b, base.F64_div(t, base.F64_add(j, float64(-2)))), float64(1))
h:
	A = 1072693248
	goto i
j:
	if c != 1024 {
		return base.F64_mul(f, u)
	}
	return base.F64_mul(base.F64_add(f, f), float64(8.98846567431158e+307))
}
func Fn11140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, p, q, w, K, L, N, O, P, r, x, s, Q, R, S int32
	var T, y, U, V, W, z, A, B, X, Y, Z, aa, ab, ac, ad, f int32
	var ae, g, h, C, D, d, t, E, F, G, i, j, H, k, u, v int32
	var I, J, l, n, af, o, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	c = l0 - l4
	e = *(*int32)(unsafe.Add(a, uint32(c)+96))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(p) <= uint32(e) {
		goto a
	}
	q = e - 1
	if uint32(p) <= uint32(q) {
		goto c
	}
	w = q << 2
	K = *(*int32)(unsafe.Add(a, uint32(c)+92))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	N = *(*int32)(unsafe.Add(a, uint32(L+w)))
	*(*int32)(unsafe.Add(a, uint32(w+K))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(O) <= uint32(e) {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+96))
	r = P
	x = e
	s = e << 2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	R = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if R == r {
		goto e
	}
	y = r
f:
	U = *(*int32)(unsafe.Add(a, uint32(c)+92))
	V = *(*int32)(unsafe.Add(a, uint32(s+Q)))
	*(*int32)(unsafe.Add(a, uint32(U+y<<2))) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+96))
	z = 1
	A = W + z
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = A
	B = x + z
	X = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if uint32(B) < uint32(X) {
		r = A
		x = B
		s = s + 4
		goto d
	}
a:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+764)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+768)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+772)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+756)) = ad
	f = c + 624
	ae = *(*int32)(unsafe.Add(a, uint32(c)+752))
	g = f + ae<<5
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(g))) = ak
	h = *(*int32)(unsafe.Add(a, uint32(c)+756))
	if h == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+752))
	D = 0
	if h == 1 {
		v = D
		goto b
	}
	d = l1 + 96
	t = D
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = t + C
	F = 3
	G = 5
	i = f + (E+1)&F<<(uint(G)%32)
	j = d - 32
	al = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ao
	H = 2
	k = f + (E+H)&F<<(uint(G)%32)
	ap = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(k))) = as
	u = t + H
	if h&-2 != u {
		d = d - -64
		t = u
		goto h
	}
	if h&1 != 0 {
		v = u
		goto b
	}
	m.StepsLeft = b
	return 1
c:
	af = m.G0
	o = af - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	m.StepsLeft = b - 1
	ag = Fn10873(m, 8584077, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[18])) = ag
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	S = Fn11093(m, l0-l3, 256)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, uint32(c)+96))
		y = T
		goto f
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b
	return 1
b:
	I = 1
	J = 5
	l = f + (v+C+I)&3<<(uint(J)%32)
	n = l1 - -64 + v<<(uint(J)%32)
	at = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aw
	m.StepsLeft = b
	return I
}
