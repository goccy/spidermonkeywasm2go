//go:build !arm64 && !amd64

package p73

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p72"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a4, c, a5, a6, a7, a8, a9, ba, y, Z, aa, j, bb, z, ab int32
	var bc, A, ac, ad, bd, B, ae, be, C, af, bf, D, ag, bg, ah, E int32
	var F, bh, G, bi, ai, aj, bj, H, ak, r, al, bk, am, I, J, an int32
	var bl, k, bm, bn, ao, bo, bp, ap, aq, ar, as, at, bq, br, au, bs int32
	var bt, bu, bv, bw, av, aw, l, f, s, K, h, ax, t, L, bx, d int32
	var N, ay, by, az, aA, aB, n, g, u, O, i, aC, v, P, bz, e int32
	var Q, aD, bA, aE, aF, o, R, aG, aH, S, bB, T, aI, aJ, aK, p int32
	var U, aL, aM, V, bC, W, aN, aO, aP, w, aQ, bD, q, bE, bF, bG int32
	var bH, aR, aS, aT, aU, aV, bI, bJ, aW, bK, bL, bM, bN, aX, X, Y int32
	var bO, aY, aZ, a0, a1, a2, a3, bP int64
	x = 0
	a4 = m.G0
	c = a4 - 32
	m.G0 = c
	switch l1 {
	case 0:
		goto p
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 13:
		goto t
	case 34:
		goto u
	case 39:
		goto v
	default:
	}
	if l1 == 92 {
		goto w
	}
q:
	if l2&1&base.B2i32(767 < uint32(l1)) != 0 {
		goto x
	}
	if uint32(l1) < 32 {
		goto b
	}
	if uint32(l1) < 127 {
		goto c
	}
y:
	if 65536 <= uint32(l1) {
		goto z
	}
	aw = int32(uint32(l1)>>8) & 255
	l = 0
	f = x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = l + 2
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[0]))))
	h = f + K
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))))
	if aw != ax {
		goto A
	}
	if base.B2i32(uint32(h) < uint32(f))|base.B2i32(284 < uint32(h)) == 0 {
		goto B
	}
	t = 284
	L = 21521640
	bx = m.G0
	d = bx - 32
	m.G0 = d
	if uint32(f) <= uint32(t) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	aZ = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | aZ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | aZ
	m.StepsLeft = b - 1
	Fn197(m, 8389200, d+16, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(X)
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	X = aX
	Y = 10
	goto e
b:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aQ)
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(aQ)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>20))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(bD)
	q = 15
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&q)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>8)&q)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(bF)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>12)&q)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>16)&q)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(bH)
	aR = 1
	aS = 2
	aT = int32(uint32(base.I32_clz(l1|aR)) >> (uint(aS) % 32))
	aU = c + 22
	aV = aT + aU
	bI = 123
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(bI)
	bJ = 117
	*(*uint8)(unsafe.Add(a, uint32(aV-aR))) = uint8(bJ)
	aW = aT - aS
	bK = 92
	*(*uint8)(unsafe.Add(a, uint32(aU+aW))) = uint8(bK)
	bP = *(*int64)(unsafe.Add(a, uint32(c)+22))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bP
	bL = 125
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(bL)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1&q)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+30)) = uint8(bM)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bN)
	aX = aW
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = 128
	Y = 129
	goto e
a:
	X = 0
	Y = 2
	goto e
u:
	if uint32(l2&16777215) < 65536 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	bw = 8796
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bw)
	goto a
x:
	if 69291 <= uint32(l1) {
		goto D
	}
	y = 0
E:
	Z = y | 8
	aa = 11
	j = l1 << (uint(aa) % 32)
	bb = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[3])))
	if uint32(j) < uint32(bb<<(uint(aa)%32)) {
		goto F
	}
	z = Z
G:
	ab = z | 4
	bc = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[3])))
	if uint32(j) < uint32(bc<<11) {
		goto H
	}
	A = ab
I:
	ac = 2
	ad = A | ac
	bd = *(*int32)(unsafe.Add(a, uint32(ad<<(uint(ac)%32))+uint32(_consts[3])))
	if uint32(j) < uint32(bd<<11) {
		goto J
	}
	B = ad
K:
	ae = B + 1
	be = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[3])))
	if uint32(j) < uint32(be<<11) {
		goto L
	}
	C = ae
M:
	af = C + 1
	bf = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[3])))
	if uint32(j) < uint32(bf<<11) {
		goto N
	}
	D = af
O:
	ag = 2
	bg = *(*int32)(unsafe.Add(a, uint32(D<<(uint(ag)%32))+uint32(_consts[3])))
	ah = bg << 11
	E = base.B2i32(ah == j) + base.B2i32(uint32(ah) < uint32(j)) + D
	F = E << (uint(ag) % 32)
	bh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	G = int32(uint32(bh) >> 21)
	if uint32(E) <= 31 {
		goto P
	}
	aj = 767
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(F+21521672-4)))
	H = aj
	ak = bj & 2097151
R:
	if H+(G^-1) == 0 {
		J = G
		goto j
	}
	r = G
	al = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))))
	am = al + bk
	if uint32(l1-ak) < uint32(am) {
		J = r
		goto j
	}
	I = r + 1
	if H-1 != I {
		r = I
		al = am
		goto S
	}
	J = I
j:
	if J&1 == 0 {
		goto y
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(an)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(an)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>20))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bl)
	k = 15
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&k)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>8)&k)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(bn)
	ao = 12
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>(uint(ao)%32))&k)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>16)&k)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bp)
	ap = 1
	aq = 2
	ar = int32(uint32(base.I32_clz(l1|ap)) >> (uint(aq) % 32))
	as = c + ao
	at = ar + as
	bq = 123
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bq)
	br = 117
	*(*uint8)(unsafe.Add(a, uint32(at-ap))) = uint8(br)
	au = ar - aq
	bs = 92
	*(*uint8)(unsafe.Add(a, uint32(as+au))) = uint8(bs)
	bO = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	bt = 125
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1&k)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bu)
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(bv)
	aX = au
	goto i
v:
	if l2&256 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	ba = 10076
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ba)
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a9 = 23644
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a9)
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a8 = 28252
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a8)
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a7 = 29276
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a7)
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a6 = 29788
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a6)
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+2)) = 0
	a5 = 12380
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a5)
	goto a
D:
	y = 16
	goto E
F:
	z = y
	goto G
H:
	A = z
	goto I
J:
	B = A
	goto K
L:
	C = B
	goto M
N:
	D = C
	goto O
P:
	bi = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	ai = int32(uint32(bi) >> 21)
	if E == 0 {
		H = ai
		ak = x
		goto R
	}
	aj = ai
	goto Q
d:
	if w&1 == 0 {
		goto b
	}
	goto c
f:
	p = 0
	U = 1
	aL = l1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = p + 1
	V = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[6]))))
	if 0 <= V {
		goto U
	}
	if aM != 292 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 21521656)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aB = int32(uint32(l1)>>8) & 255
	n = 0
	g = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = n + 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[7]))))
	i = g + O
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[8]))))
	if aB != aC {
		goto X
	}
	if base.B2i32(uint32(i) < uint32(g))|base.B2i32(212 < uint32(i)) == 0 {
		goto Y
	}
	v = 212
	P = 21521640
	bz = m.G0
	e = bz - 32
	m.G0 = e
	if uint32(g) <= uint32(v) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	a2 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | a2
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | a2
	m.StepsLeft = b - 1
	Fn197(m, 8389200, e+16, P)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if uint32(l1) < 131072 {
		goto W
	}
	av = l1 & 2097150
	if base.B2i32(av == 183982)|base.B2i32(l1&2097120 == 173792)|(base.B2i32(av == 178206)|base.B2i32(4294967280 < uint32(l1-191472)))|(base.B2i32(4294964829 < uint32(l1-194560))|base.B2i32(4294965789 < uint32(l1-196608))|(base.B2i32(4294967290 < uint32(l1-201552))|base.B2i32(4294259577 < uint32(l1-917760)))) != 0 {
		goto b
	}
	if uint32(l1) < 918000 {
		goto c
	}
	goto b
A:
	if uint32(aw) < uint32(ax) {
		goto f
	}
	if s != 76 {
		l = s
		f = h
		goto h
	}
	goto f
l:
	if s != 76 {
		l = s
		f = h
		goto h
	}
	goto f
aa:
	N = f + 21521061
	ay = K
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if by == l1&255 {
		goto b
	}
	az = 1
	aA = ay - az
	if aA != 0 {
		N = N + az
		ay = aA
		goto ab
	}
	goto l
B:
	if K == 0 {
		goto l
	}
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	a0 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | a0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | a0
	m.StepsLeft = b - 1
	Fn197(m, 8389257, d+16, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if base.B2i32(uint32(f) <= uint32(h))|base.B2i32(uint32(t) < uint32(h)) != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	aY = 154618822656
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(d+12) | aY
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(d+8) | aY
	m.StepsLeft = b - 1
	Fn197(m, 8389105, d+16, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	o = 0
	R = 1
	aG = l1 & 65535
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = o + 1
	S = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))))
	if 0 <= S {
		goto af
	}
	if aH != 504 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn301(m, 21519933, 43, 21521656)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto ad
X:
	if uint32(aB) < uint32(aC) {
		goto g
	}
	if u != 92 {
		n = u
		g = i
		goto k
	}
	goto g
m:
	if u != 92 {
		n = u
		g = i
		goto k
	}
	goto g
ah:
	Q = g + 21520269
	aD = O
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bA == l1&255 {
		goto b
	}
	aE = 1
	aF = aD - aE
	if aF != 0 {
		Q = Q + aE
		aD = aF
		goto ai
	}
	goto m
Y:
	if O == 0 {
		goto m
	}
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	a3 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | a3
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | a3
	m.StepsLeft = b - 1
	Fn197(m, 8389257, e+16, P)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if base.B2i32(uint32(g) <= uint32(i))|base.B2i32(uint32(v) < uint32(i)) != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	a1 = 154618822656
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(e+12) | a1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(e+8) | a1
	m.StepsLeft = b - 1
	Fn197(m, 8389105, e+16, P)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	w = aK
	goto d
n:
	aJ = aG - aI
	if aJ < 0 {
		w = R
		goto d
	}
	aK = R ^ 1
	if T != 504 {
		o = T
		R = aK
		aG = aJ
		goto ae
	}
	goto ak
af:
	T = aH
	aI = S
	goto n
ag:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[10]))))
	T = o + 2
	aI = bB | S&127<<8
	goto n
al:
	w = aP
	goto d
o:
	aO = aL - aN
	if aO < 0 {
		w = U
		goto d
	}
	aP = U ^ 1
	if W != 292 {
		p = W
		U = aP
		aL = aO
		goto T
	}
	goto al
U:
	W = aM
	aN = V
	goto o
V:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[11]))))
	W = p + 2
	aN = bC | V&127<<8
	goto o
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bI, d, am, Q, an, C, o, q, D, bJ, R, bK, E, ao, S int32
	var ap, T, aq, r, k, ar, as, at, au, av, aw, bL, s, bM, ax, ay int32
	var az, aA, bN, aB, bO, u, bP, aC, F, U, V, bQ, bR, bS, W, aD int32
	var aE, aF, bT, aG, v, w, bU, X, aH, aI, bV, aJ, aK, Y, aL, c int32
	var G, H, bW, I, f, bX, g, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bY, x, bZ, bl, J, Z int32
	var aa, b0, b1, b2, ab, bm, bn, b3, bo, ac, y, t, b4, bp, bq, br int32
	var bs, b5, bt, b6, z, b7, bu, K, ad, ae, b8, b9, ca, af, bv, bw int32
	var cb, bx, L, N, p, O, by, ag, bz, bA, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, h, i, j, ah, cq, A, cr, ai int32
	var bB, bC, cs, bD, ct, B, cu, bE, P, aj, ak, cv, cw, cx, al, bF int32
	var bG, cy, bH, l, n int32
	_, _, _, _, _, _ = bJ, bM, bU, bW, b4, cr
	e = 0
	bI = m.G0
	d = bI - 128
	m.G0 = d
	am = l2 & 1073741823
	if am == e {
		l = l1
		n = e
		goto b
	}
	if l2&1073676288 == 0 {
		goto j
	}
	if l2&65504 != 0 {
		goto k
	}
	bx = 16
	L = l2 & bx
	N = l2 & 15
	p = int32(uint32(am)>>(uint(bx)%32)) - 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) < uint32(O) {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = by + O
	if uint32(p) < uint32(ag) {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bA = bz + ag
	if uint32(bA) <= uint32(p) {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn532(m, d+32, l0, p-ag, N+2, base.B2i32(L != 0), cg, bz)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+32))
	l = ci
	n = ch
b:
	m.StepsLeft = b - 1
	Fn525(m, l0, n)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 128
	m.StepsLeft = b
	return l
c:
	l = 1589
	n = 17
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 1605
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = 6889127544371
	*(*int64)(unsafe.Add(a, uint32(d)+108)) = 6906307412000
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = 6902012446282
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = 6889127544377
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 137438955079
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 6889127544388
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 6764573491232
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 6910602380868
	if j != 0 {
		goto c
	}
	ah = i<<2 + 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d+52+ah)))
	A = *(*int32)(unsafe.Add(a, uint32(C)))
	cr = base.B2i32(2 < uint32(A))
	if 2 < uint32(A) {
		goto p
	}
	ai = C
q:
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 2 < uint32(A) {
		goto r
	}
	bC = 2
s:
	if bB != bC {
		goto t
	}
	ct = m.G0
	B = ct - 16
	m.G0 = B
	cu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 2 < uint32(bE) {
		goto u
	}
	P = bE
v:
	if P == -1 {
		goto d
	}
	if P != 0 {
		goto w
	}
	aj = 0
x:
	if aj == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn530(m, B+8, o, aj+1)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ak != -2147483647 {
		goto y
	}
	m.G0 = B + 16
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	al = H
	bF = cw
	bG = cx
z:
	*(*int32)(unsafe.Add(a, uint32(bG+bF<<2))) = cq
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cy + 1
	bH = ah + 4
	if bH != 76 {
		ah = bH
		goto o
	}
	goto c
m:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn531(m, d+24, l0, p-O, N+1, base.B2i32(L != 0), cn, by)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	l = cp
	n = co
	goto b
l:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn532(m, d+16, l0, p, N+2, base.B2i32(L != 0), ck, O)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = cm
	n = cl
	goto b
A:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn193(m, S, cj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Q = l1 - 44032
	if 11172 <= uint32(Q) {
		goto B
	}
	ap = 60
	T = l0 + ap
	aq = 56
	r = l0 + aq
	k = l0 + 52
	ar = 65535
	as = Q & ar
	at = 28
	au = base.I32_rem_u_s(as, at)
	av = 588
	aw = base.I32_div_u_s(as, av)
	bL = base.I32_div_u_s((Q-aw*av)&ar, at)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bM = base.B2i32(2 < uint32(s))
	if 2 < uint32(s) {
		goto C
	}
	ax = ap
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+ax)))
	if 2 < uint32(s) {
		goto E
	}
	az = 2
F:
	if ay != az {
		goto G
	}
	bO = m.G0
	u = bO - 16
	m.G0 = u
	bP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 2 < uint32(aC) {
		goto H
	}
	F = aC
I:
	if F == -1 {
		goto e
	}
	if F != 0 {
		goto J
	}
	U = 0
K:
	if U == -1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn530(m, u+8, k, U+1)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if V != -2147483647 {
		goto L
	}
	m.G0 = u + 16
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	W = r
	aD = bR
	aE = bS
M:
	*(*int32)(unsafe.Add(a, uint32(aE+aD<<2))) = bL + 4449
	aF = 1
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bT + aF
	aG = aw | 4352
	if au == 0 {
		l = aG
		n = aF
		goto b
	}
	v = 2
	w = *(*int32)(unsafe.Add(a, uint32(T)))
	bU = base.B2i32(uint32(v) < uint32(w))
	if uint32(v) < uint32(w) {
		goto N
	}
	X = T
O:
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(v) < uint32(w) {
		goto P
	}
	aI = 2
Q:
	if aH == aI {
		goto R
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(v) < uint32(w) {
		goto S
	}
	aJ = k
T:
	ab = X
	bm = aH
	bn = aJ
U:
	*(*int32)(unsafe.Add(a, uint32(bn+bm<<2))) = au + 4519
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3 + 1
	l = aG
	n = v
	goto b
R:
	bY = m.G0
	x = bY - 16
	m.G0 = x
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 2 < uint32(bl) {
		goto V
	}
	J = bl
W:
	if J == -1 {
		goto f
	}
	if J != 0 {
		goto X
	}
	Z = 0
Y:
	if Z == -1 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn530(m, x+8, k, Z+1)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aa != -2147483647 {
		goto Z
	}
	m.G0 = x + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = r
	bm = b1
	bn = b2
	goto U
aa:
	if uint32(l2&63488^-1058816) < 4293855232 {
		goto ab
	}
	bk = an
ac:
	l = bk
	n = e
	goto b
g:
	H = l0 + 56
	bW = base.B2i32(2 < uint32(G))
	if 2 < uint32(G) {
		goto ad
	}
	I = C
ae:
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(c) <= uint32(f) {
		goto af
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2 < uint32(G) {
		goto ag
	}
	g = o
ah:
	*(*int32)(unsafe.Add(a, uint32(g+f<<2))) = 1604
	aM = 1
	aN = f + aM
	if aN == c {
		h = c
		i = aM
		j = e
		goto a
	}
	aO = 2
	*(*int32)(unsafe.Add(a, uint32(g+aN<<(uint(aO)%32)))) = 1609
	aP = f + aO
	if c == aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g+aP<<2))) = 32
	aQ = 3
	aR = f + aQ
	if aR == c {
		h = c
		i = aQ
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+aR<<2))) = 1575
	aS = 4
	aT = f + aS
	if aT == c {
		h = c
		i = aS
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+aT<<2))) = 1604
	aU = 5
	aV = f + aU
	if aV == c {
		h = c
		i = aU
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+aV<<2))) = 1604
	aW = 6
	aX = f + aW
	if aX == c {
		h = c
		i = aW
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+aX<<2))) = 1607
	aY = 7
	aZ = f + aY
	if aZ == c {
		h = c
		i = aY
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+aZ<<2))) = 32
	a0 = 8
	a1 = f + a0
	if a1 == c {
		h = c
		i = a0
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+a1<<2))) = 1593
	a2 = 9
	a3 = f + a2
	if a3 == c {
		h = c
		i = a2
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+a3<<2))) = 1604
	a4 = 10
	a5 = f + a4
	if a5 == c {
		h = c
		i = a4
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+a5<<2))) = 1610
	a6 = 11
	a7 = f + a6
	if a7 == c {
		h = c
		i = a6
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+a7<<2))) = 1607
	a8 = 12
	a9 = f + a8
	if a9 == c {
		h = c
		i = a8
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+a9<<2))) = 32
	ba = 13
	bb = f + ba
	if bb == c {
		h = c
		i = ba
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+bb<<2))) = 1608
	bc = 14
	bd = f + bc
	if bd == c {
		h = c
		i = bc
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+bd<<2))) = 1587
	be = 15
	bf = f + be
	if bf == c {
		h = c
		i = be
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+bf<<2))) = 1604
	bg = 16
	bh = f + bg
	if bh == c {
		h = c
		i = bg
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+bh<<2))) = 1605
	bi = 17
	bj = f + bi
	if bj == c {
		h = c
		i = bi
		j = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	goto c
aj:
	aK = 2
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(Y) <= uint32(aK) {
		goto ak
	}
	aL = Y
al:
	c = aL
	G = Y
	goto g
B:
	an = l2 & 65535
	if an != 1 {
		goto aa
	}
	C = l0 + 60
	o = l0 + 52
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	D = 2
	bJ = base.B2i32(uint32(D) < uint32(q))
	if uint32(D) < uint32(q) {
		goto am
	}
	R = D
an:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(D) < uint32(q) {
		goto ao
	}
	E = q
ap:
	if 16 < uint32(R-E) {
		c = R
		G = q
		goto g
	}
	if 4294967278 < uint32(E) {
		goto h
	}
	ao = base.I32_clz(E + 16)
	if ao == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11165(m, d+8, o, int32(base.Ui32(int32(-1))>>(uint(ao)%32))+1, 25311832)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == -2147483647 {
		goto aj
	}
	if S != 0 {
		goto A
	}
h:
	m.StepsLeft = b - 1
	Fn197(m, 25335952, 35, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	R = q
	goto an
ao:
	E = bK
	goto ap
C:
	ax = aq
	goto D
E:
	az = s
	goto F
G:
	if 2 < uint32(s) {
		goto aq
	}
	aA = T
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 2 < uint32(s) {
		goto as
	}
	aB = k
at:
	W = aA
	aD = ay
	aE = aB
	goto M
aq:
	aA = r
	goto ar
as:
	aB = bN
	goto at
au:
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	Fn193(m, V, bQ)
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
H:
	F = bP
	goto I
J:
	U = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(F)) % 32))
	goto K
L:
	if V != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	X = r
	goto O
P:
	aI = w
	goto Q
S:
	aJ = bV
	goto T
ak:
	aL = aK
	goto al
ad:
	I = H
	goto ae
af:
	h = f
	i = e
	j = e
	goto a
ag:
	g = bX
	goto ah
ai:
	h = c
	i = 2
	j = e
	goto a
ab:
	bk = 65533
	goto ac
av:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	Fn193(m, aa, b0)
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
V:
	J = bZ
	goto W
X:
	Z = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(J)) % 32))
	goto Y
Z:
	if aa != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = 56
	ac = l0 + bo
	y = l0 + 52
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	b4 = base.B2i32(2 < uint32(t))
	if 2 < uint32(t) {
		goto aw
	}
	bp = 60
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+bp)))
	if 2 < uint32(t) {
		goto ay
	}
	br = 2
az:
	if bq != br {
		goto aA
	}
	b6 = m.G0
	z = b6 - 16
	m.G0 = z
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 2 < uint32(bu) {
		goto aB
	}
	K = bu
aC:
	if K == -1 {
		goto i
	}
	if K != 0 {
		goto aD
	}
	ad = 0
aE:
	if ad == -1 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn530(m, z+8, y, ad+1)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ae != -2147483647 {
		goto aF
	}
	m.G0 = z + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	af = ac
	bv = b9
	bw = ca
aG:
	*(*int32)(unsafe.Add(a, uint32(bw+bv<<2))) = int32(uint32(l2)>>15)&32767 | -16777216
	cb = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = cb + 1
	l = l2 & 32767
	n = e
	goto b
aw:
	bp = bo
	goto ax
ay:
	br = t
	goto az
aA:
	if 2 < uint32(t) {
		goto aH
	}
	bs = l0 + 60
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 2 < uint32(t) {
		goto aJ
	}
	bt = y
aK:
	af = bs
	bv = bq
	bw = bt
	goto aG
aH:
	bs = ac
	goto aI
aJ:
	bt = b5
	goto aK
aL:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	Fn193(m, ae, b8)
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
aB:
	K = b7
	goto aC
aD:
	ad = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(K)) % 32))
	goto aE
aF:
	if ae != 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn531(m, d+40, l0, p-bA, N+1, base.B2i32(L != 0), cc, cd)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+40))
	l = cf
	n = ce
	goto b
p:
	ai = H
	goto q
r:
	bC = A
	goto s
t:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 2 < uint32(A) {
		goto aM
	}
	bD = o
aN:
	al = ai
	bF = bB
	bG = bD
	goto z
aM:
	bD = cs
	goto aN
aO:
	cv = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	Fn193(m, ak, cv)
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
u:
	P = cu
	goto v
w:
	aj = int32(base.Ui32(int32(-1)) >> (uint(base.I32_clz(P)) % 32))
	goto x
y:
	if ak != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn301(m, 25335952, 17, 25336016)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a1, c, a2, d, ab, ac, a3, O, a4, F, G, a5, ad, a6, ae int32
	var a7, C, a8, P, H, af, ag, e, a9, ba, ah, ai, Q, R, p, bb int32
	var aj, q, bc, i, r, f, ak, al, S, am, I, j, an, T, ao, x int32
	var ap, aq, U, ar, y, s, as, at, au, J, bd, be, av, bf, bg, bh int32
	var bi, aw int32
	var ax, ay, K, az, aA, k, V, aB, aC, bj, W, aD, aE, aF, bk, bl int64
	var z, aG, aH, t, aI, bm, D, aJ, aK, aL, bn, L, X, aM, aN, A int64
	var g, bo, aO, aP, aQ, aR, aS, aT, aU, Y, l, aV, aW, N, bp, E int64
	var B, Z, u, n, aa, aX, aY, aZ int64
	var v, a0, o, h float64
	_ = ba
	w = 0
	a1 = m.G0
	c = a1 - 624
	m.G0 = c
	if l1 == w {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = c + 584
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O | 4
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 600
	F = 0
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = -523986010112
	*(*uint8)(unsafe.Add(a, uint32(c)+620)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(c)+616)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = a3
	G = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = a4
	m.StepsLeft = b - 1
	a5 = Fn6585(m, O, l2+16, F)
	a = m.M
	b = m.StepsLeft
	if a5 != 0 {
		goto n
	}
	av = w
o:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+600))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+604))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+588))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+592))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	aw = av
p:
	m.G0 = c + 624
	m.StepsLeft = b
	return aw
m:
	a2 = m.G0
	d = a2 - 144
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	ab = d + 96
	m.StepsLeft = b - 1
	Fn1068(m, ab, d+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	ac = d + 48
	m.StepsLeft = b - 1
	Fn1068(m, ac, d+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(d))) = 8505237
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 144
	aw = w
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 2047
	ad = 0
	base.MemoryFill(m, c+24, ad, int32(552))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6
	ae = c + 16
	m.StepsLeft = b - 1
	a7 = Fn6586(m, O, ae, c+7)
	a = m.M
	b = m.StepsLeft
	if a7 == ad {
		J = w
		goto g
	}
	C = 0
	ax = 9007199254740992
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if a8 != 0 {
		goto r
	}
	ay = ax - 1
	if ay == 0 {
		goto s
	}
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if 18446743536838639615 < uint64(K) {
		goto t
	}
	P = 4
	H = C & 255
	if H == P {
		q = P
		goto c
	}
	if uint64(K) < 18446743528248705024 {
		goto u
	}
	v = base.F64_convert_i32_s(base.I32_wrap_i64(K))
v:
	if base.F64_ne(v, v) != 0 {
		q = P
		goto c
	}
	if base.F64_eq(v, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	if base.F64_eq(v, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto x
	}
	az = base.I64_reinterpret_f64(v)
	aA = az & 9223372036854775807
	if base.B2i32(4503599627370494 < uint64(aA-1))&base.B2i32(9214364837600034815 < uint64(aA-4503599627370496))&base.B2i32(az != 0) != 0 {
		goto y
	}
	if 1 < uint32(H) {
		q = C
		goto c
	}
	e = c + 24
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+552))
	if a9 == 0 {
		goto z
	}
A:
	k = base.I64_reinterpret_f64(v)
	ah = base.I32_wrap_i64(int64(uint64(k) >> 52))
	ai = 2047
	Q = ah & ai
	if Q != ai {
		goto B
	}
	aB = k & 4503599627370495
	if aB == 0 {
		goto C
	}
	bj = *(*int64)(unsafe.Add(a, uint32(e)+544))
	if uint64(aB) < uint64(bj&4503599627370495) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+544)) = k & 9223372036854775807
a:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+552))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(e)+552)) = bb - aj
	q = aj
c:
	m.StepsLeft = b - 1
	bc = Fn6586(m, c+584, ae, c+7)
	a = m.M
	b = m.StepsLeft
	if bc != 0 {
		C = q
		ax = ay
		goto q
	}
	J = w
g:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	av = J
	goto o
i:
	m.StepsLeft = b - 1
	Fn11038(m, l0, au, 0, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6587(m, c+584)
	a = m.M
	b = m.StepsLeft
	J = w
	goto g
r:
	switch C&255 - 1 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
		h = math.Float64frombits(uint64(0x8000000000000000))
	}
e:
	at = 0
	aa = base.I64_reinterpret_f64(h)
	aX = aa & 9223372036854775807
	aY = 9218868437227405312
	if base.B2i32(base.F64_ge(h, float64(-2.147483648e+09)) == at)|(base.B2i32(aa == int64(-9223372036854775807-1))|base.B2i32(aX == aY)|base.B2i32(uint64(aY) < uint64(aX)))|(base.B2i32(base.F64_le(h, float64(2.147483647e+09)) == at)|base.F64_ne(h, base.F64_trunc(h))) != 0 {
		goto H
	}
	aZ = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(h)) | -541165879296
I:
	*(*int64)(unsafe.Add(a, uint32(l2))) = aZ
	J = 1
	goto g
s:
	au = 820
	goto i
t:
	au = 821
	goto i
u:
	v = base.F64_reinterpret_i64(K)
	goto v
w:
	if H == 3 {
		goto J
	}
	af = 2
K:
	q = af
	goto c
J:
	af = 4
	goto K
x:
	if H == 2 {
		goto L
	}
	ag = 3
M:
	q = ag
	goto c
L:
	ag = 4
	goto M
y:
	q = C
	goto c
z:
	m.StepsLeft = b - 1
	ba = Fn7437(m, e)
	a = m.M
	b = m.StepsLeft
	goto A
j:
	aD = int64(uint64(W) >> (uint(base.I64_extend_i32_u(32-R)) % 64))
	aE = W << (uint(base.I64_extend_i32_u(R)) % 64) & 4294967295
	p = e + int32(uint32(Q)>>5)<<3
	aF = *(*int64)(unsafe.Add(a, uint32(p)))
	if k < 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = aE + aF
	bl = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bl + aD
	goto a
O:
	W = V | 4503599627370496
	R = ah & 31
	goto j
B:
	V = k & 4503599627370495
	if Q != 0 {
		goto O
	}
	if base.B2i32(V == 0) == 0 {
		W = V
		R = 1
		goto j
	}
	goto a
C:
	aC = *(*int64)(unsafe.Add(a, uint32(e)+536))
	if aC == 0 {
		goto P
	}
	if k == aC {
		goto a
	}
	a0 = base.F64_reinterpret_i64(k)
	*(*float64)(unsafe.Add(a, uint32(e)+536)) = base.F64_sub(a0, a0)
	goto a
P:
	*(*int64)(unsafe.Add(a, uint32(e)+536)) = k
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(p))) = aF - aE
	bk = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bk - aD
	goto a
D:
	z = 0
	i = c + 24
	aG = *(*int64)(unsafe.Add(a, uint32(i)+544))
	if base.B2i32(aG == z) == 0 {
		goto Q
	}
	aH = *(*int64)(unsafe.Add(a, uint32(i)+536))
	if base.B2i32(aH == 0) == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	r = Fn7437(m, i)
	a = m.M
	b = m.StepsLeft
	t = *(*int64)(unsafe.Add(a, uint32(i+r<<3)))
	if 1 < uint32(r) {
		goto h
	}
	if t == 0 {
		o = float64(0)
		goto b
	}
	if r == 0 {
		goto S
	}
	bm = *(*int64)(unsafe.Add(a, uint32(i)))
	D = t<<31 + bm>>1
	if D < 0 {
		goto T
	}
	if 4503599627370495 < uint64(D) {
		goto h
	}
	o = base.F64_reinterpret_i64(D)
b:
	h = o
	goto e
F:
	h = math.Float64frombits(uint64(0xfff0000000000000))
	goto e
E:
	h = math.Float64frombits(uint64(0x7ff0000000000000))
	goto e
G:
	h = math.Float64frombits(uint64(0x7ff8000000000000))
	goto e
Q:
	o = base.F64_reinterpret_i64(aG)
	goto b
R:
	o = base.F64_reinterpret_i64(aH)
	goto b
h:
	f = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(base.F64_convert_i64_s(t)))>>52)) & 2047
	ak = 1077 - f
	aJ = t << (uint(base.I64_extend_i32_u(ak)) % 64)
	al = r - 1
	aK = *(*int64)(unsafe.Add(a, uint32(i+al<<3)))
	if 1045 < uint32(f) {
		I = ak
		L = aK
		X = aJ
		j = al
		goto k
	}
	S = 1045 - f
	aL = aK<<(uint(base.I64_extend_i32_u(S))%64) + aJ
	if uint32(r) < 2 {
		goto U
	}
	am = r - 2
	bn = *(*int64)(unsafe.Add(a, uint32(i+am<<3)))
	I = S
	L = bn
	X = aL
	j = am
k:
	aM = -1
	aN = base.I64_extend_i32_u(32 - I)
	A = L & (aM<<(uint(aN)%64) ^ aM)
	g = L>>(uint(aN)%64) + X
	if 0 <= g {
		goto V
	}
	aO = 0
	aP = aO - g
	if base.B2i32(aP&18014398509481984 == aO) == 0 {
		goto W
	}
	aQ = g << 1
	aR = 0
	aS = base.I64_extend_i32_u(31 - I)
	if A&(int64(4294967296)<<(uint(aS)%64)>>32) == aR {
		goto X
	}
	aT = base.I64_extend32_s(base.I64_rotl(int64(-2), aS)) & A
	aU = aQ | 1
Y:
	Y = aT
	x = f - 1
	l = aR - aU
Z:
	aV = 3
	aW = l & aV
	if aW == aV {
		goto aa
	}
	N = int64(-9223372036854775807 - 1)
	if base.B2i32(l&4 == 0)|base.B2i32(uint64(aW) < 2) != 0 {
		u = l
		n = N
		s = x
		goto d
	}
	ap = 0
	if base.B2i32(j <= ap)|base.B2i32(Y != 0) == ap {
		goto ab
	}
ac:
	if Y != 0 {
		u = l
		n = N
		s = x
		goto d
	}
	E = l
	B = N
	y = x
f:
	Z = E + 4
	if Z&36028797018963968 == 0 {
		u = Z
		n = B
		s = y
		goto d
	}
	u = int64(uint64(Z) >> 1)
	n = B
	s = y + 1
d:
	as = r<<5 + s - 1075
	if 2047 <= as {
		o = base.F64_reinterpret_i64(n | 9218868437227405312)
		goto b
	}
	o = base.F64_reinterpret_i64(int64(uint64(u)>>2)&4503599627370495 + n + base.I64_extend_i32_u(as)<<52)
	goto b
S:
	aI = t >> 63
	o = base.F64_reinterpret_i64(t&int64(-9223372036854775807-1) | int64(uint64(t^aI-aI)>>1))
	goto b
T:
	if uint64(D) < 18442240474082181121 {
		goto h
	}
	o = base.F64_reinterpret_i64(int64(-9223372036854775807-1) - D)
	goto b
U:
	I = S
	L = 0
	X = aL
	j = -1
	goto k
V:
	if g&2 == 0 {
		u = g
		n = z
		s = f
		goto d
	}
	if g&5 != 0 {
		E = g
		B = z
		y = f
		goto f
	}
	if base.B2i32(j <= 0)|base.B2i32(A != 0) != 0 {
		goto l
	}
	an = j + 1
	T = j<<3 + i - 8
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int64)(unsafe.Add(a, uint32(T)))
	if bo == 0 {
		goto ae
	}
	E = g
	B = z
	y = f
	goto f
l:
	if base.B2i32(A == 0) == 0 {
		E = g
		B = z
		y = f
		goto f
	}
	u = g
	n = z
	s = f
	goto d
ae:
	ao = an - 1
	if 2 <= uint32(ao) {
		an = ao
		T = T - 8
		goto ad
	}
	goto l
W:
	Y = A
	x = f
	l = aP
	goto Z
X:
	aT = A
	aU = aQ
	goto Y
aa:
	E = l
	B = int64(-9223372036854775807 - 1)
	y = x
	goto f
ab:
	aq = j + 1
	U = j<<3 + i - 8
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int64)(unsafe.Add(a, uint32(U)))
	if base.B2i32(bp == 0) == 0 {
		u = l
		n = N
		s = x
		goto d
	}
	ar = aq - 1
	if 2 <= uint32(ar) {
		aq = ar
		U = U - 8
		goto af
	}
	goto ac
H:
	aZ = aa
	goto I
}
func Fn2564(m *base.Module, l0 int32, l1 int32) int32 {
	var ab uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cs, c, ct, L, aQ, e, f, A, cu, B, aR, aS, N, aT, ac, ad int32
	var aU, aV, aW, aX, cv, aY, aZ, a0, a1, ae, af, ag, a2, cw, a3, a4 int32
	var a5, a6, cx, cy, cz, cA, C, cB, D, O, a7, ah, ai, a8, a9, ba int32
	var bb, cC, bc, bd, be, bf, aj, ak, al, bg, cD, bh, bi, bj, bk, E int32
	var cE, cF, cG, bl, cH, bm, cI, k, cJ, cK, cL, bn, am, s, bo, cM int32
	var cN, cO, cP, cQ, cR, cS, P, cT, cU, an, cV, cW, cX, cY, F, ao int32
	var cZ, bp, bq, c0, c1, g, ap, c2, br, bs, bt, bu, bv, bw, l, c3 int32
	var Q, G, aq, c4, R, H, c5, S, c6, c7, d, t, c8, c9, da, db int32
	var bx, dc, by, n, dd, de, df, bz, ar, u, bA, dg, dh, di, dj, dk int32
	var dl, dm, T, dn, do, as, dp, dq, dr, ds, I, at, dt, o, bB, p int32
	var U, du, au, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, v, bC, av int32
	var bD, dF, V, h, bE, dG, dH, bF, bG, aw, bH, dI, bI, W, ax, bJ int32
	var ay, az, bK, bL, bM, aA, bN, bO, aB, bP, aC, aD, aE, dJ, bQ, bR int32
	var aF, dK, bS, bT, dL, bU, dM, bV, aG, dN, dO, aH, J, i, dP, dQ int32
	var dR, dS, bW, bX, dT, bY, bZ, aI, aJ, b0, X, aK, b1, b2, w, aL int32
	var b3, q, b4, b5, j, dU, dV, dW, dX, b6, b7, dY, b8, b9, aM, dZ int32
	var Y, ca, r, x, d0, cb, d1, cc, aN, d2, cd, d3, d4, d5, ce, d6 int32
	var d7, cf, y, Z, d8, K, d9, cg, z, ch, ea, eb, ci, cj, ec, aO int32
	var ck, cl, ed, ee, aa, ef, cm, cn, eg, aP, eh, ei, ej, ek, co, el int32
	var cp, cq int32
	var cr, em int64
	_, _, _, _, _, _, _, _, _, _, _ = cG, cX, db, dr, dP, dQ, dR, dU, dV, dW, ej
	cs = m.G0
	c = cs - 32
	m.G0 = c
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ct == 1 {
		goto v
	}
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bw)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if l != 0 {
		goto w
	}
	Q = 0
x:
	G = l + Q<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	aq = G + Q<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	if l == 0 {
		S = G
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1 < uint32(c4) {
		S = G
		goto l
	}
	R = l + 4
	H = Q<<2 + l + 8
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aq) <= uint32(H) {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(c5) < 2 {
		R = R + 4
		H = H + 8
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	S = H
l:
	c6 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if S != aq {
		goto A
	}
B:
	K = c + 8
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+20)))
	if d9 != 1 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)+16))
	em = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = em + 256
	z = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	ci = 32 - eb
	cj = int32(1) << (uint(ci) % 32)
	ec = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ec != 0 {
		goto C
	}
	aO = 0
D:
	if uint32(ch+ea) < uint32(int32(uint32(aO*3)>>2)) {
		goto f
	}
	ck = 2
	if uint32(ch) < uint32(int32(uint32(aO)>>(uint(ck)%32))) {
		goto E
	}
	cl = cj
F:
	m.StepsLeft = b - 1
	ed = Fn2567(m, z, cl)
	a = m.M
	b = m.StepsLeft
	if ed != 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2534(m, z)
	a = m.M
	b = m.StepsLeft
f:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(K)+21)))
	if ee != 1 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	cm = ef << 2
	if 12 <= uint32(cm) {
		goto G
	}
	aP = 4
H:
	eh = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if eh == 0 {
		goto g
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if int32(uint32(aP)>>(uint(32-ei)%32)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ej = Fn2567(m, aa, aP)
	a = m.M
	b = m.StepsLeft
g:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	co = ek
I:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	cp = 1
	cq = el ^ cp | base.B2i32(co != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(cq)
	m.G0 = c + 32
	m.StepsLeft = b
	return (cq ^ -1) & cp
v:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aQ == 0 {
		goto J
	}
	e = L
	f = L
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cu == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aR = -2
	aS = A * -480352335
	if uint32(aS) <= 1 {
		goto L
	}
	N = aS & aR
M:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ac = int32(uint32(N) >> (uint(aT) % 32))
	ad = *(*int32)(unsafe.Add(a, uint32(B+ac<<2)))
	if ad == 0 {
		goto e
	}
	aU = 32 - aT
	if B != 0 {
		goto N
	}
	aV = 0
O:
	aW = B + aV<<2
	if N == ad&-2 {
		goto P
	}
Q:
	aY = -1
	aZ = int32(int64(aY<<(uint(aU)%32)) ^ int64(aY))
	a0 = aZ & (ac + 1)
	a1 = *(*int32)(unsafe.Add(a, uint32(B+a0<<2)))
	if a1 == 0 {
		goto e
	}
	ae = 2
	af = a1
	ag = a0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == af&-2 {
		goto S
	}
T:
	a3 = (ae + ag) & aZ
	a4 = *(*int32)(unsafe.Add(a, uint32(B+a3<<2)))
	if a4 != 0 {
		ae = ae + 1
		af = a4
		ag = a3
		goto R
	}
e:
	cx = 0
	cy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if cy&1 == cx {
		g = f
		goto a
	}
	cz = 0
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	C = cA & -8
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cB == cz {
		g = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C != 0 {
		goto U
	}
	O = -2
V:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ah = int32(uint32(O) >> (uint(a7) % 32))
	ai = *(*int32)(unsafe.Add(a, uint32(D+ah<<2)))
	if ai == 0 {
		g = f
		goto a
	}
	a8 = 32 - a7
	if D != 0 {
		goto W
	}
	a9 = 0
X:
	ba = D + a9<<2
	if O == ai&-2 {
		goto Y
	}
Z:
	bc = -1
	bd = int32(int64(bc<<(uint(a8)%32)) ^ int64(bc))
	be = bd & (ah + 1)
	bf = *(*int32)(unsafe.Add(a, uint32(D+be<<2)))
	if bf == 0 {
		g = f
		goto a
	}
	aj = 2
	ak = bf
	al = be
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == ak&-2 {
		goto ab
	}
ac:
	bh = (aj + al) & bd
	bi = *(*int32)(unsafe.Add(a, uint32(D+bh<<2)))
	if bi != 0 {
		aj = aj + 1
		ak = bi
		al = bh
		goto aa
	}
	g = f
a:
	ap = e + 4
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ap != c2+br<<2 {
		e = ap
		f = g
		goto K
	}
	bs = br
	bt = ap
	bu = g
ad:
	bv = bs - (bt-bu)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bv
	co = bv
	goto I
J:
	bs = 0
	bt = L + aQ<<2
	bu = L
	goto ad
m:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	m.StepsLeft = b - 1
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, l1, E+4, 8500852)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bl != 0 {
		goto ae
	}
	bm = 0
af:
	cI = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if cJ&1 != 0 {
		goto ag
	}
	am = k
ah:
	s = am
ai:
	ab++
	if ab&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	if cM&48 != 0 {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if cO != 25437567 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s&-1048576)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+672))
	cR = *(*int32)(unsafe.Add(a, uint32(bo)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cQ == cS {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if P == 0 {
		F = k
		goto i
	}
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if cT&1 != 0 {
		goto aj
	}
	an = P
ak:
	if an != 0 {
		s = an
		goto ai
	}
	F = k
i:
	if F != 0 {
		ao = F
		goto n
	}
	bp = 0
	bq = 1
al:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if bp != c0 {
		goto am
	}
an:
	if bq&base.B2i32(bm == cI) != 0 {
		g = f
		goto a
	}
	if e != f {
		goto ao
	}
ap:
	g = f + 4
	goto a
L:
	N = aR
	goto M
N:
	aV = int32(1) << (uint(aU) % 32)
	goto O
o:
	if 1 < uint32(a5) {
		E = a6
		goto m
	}
	goto e
P:
	aX = aW + ac<<3
	cv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cv == A {
		a5 = ad
		a6 = aX
		goto o
	}
	goto Q
S:
	a2 = aW + ag<<3
	cw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cw == A {
		a5 = af
		a6 = a2
		goto o
	}
	goto T
U:
	O = C * -480352335
	goto V
W:
	a9 = int32(1) << (uint(a8) % 32)
	goto X
p:
	if uint32(bj) < 2 {
		g = f
		goto a
	}
	E = bk
	goto m
Y:
	bb = ba + ah<<3
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cC == C {
		bj = ai
		bk = bb
		goto p
	}
	goto Z
ab:
	bg = ba + al<<3
	cD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cD == C {
		bj = ak
		bk = bg
		goto p
	}
	goto ac
ae:
	cH = *(*int32)(unsafe.Add(a, uint32(bl&-1048576)))
	bm = cH
	goto af
n:
	cZ = *(*int32)(unsafe.Add(a, uint32(ao&-1048576)))
	bp = ao
	bq = base.B2i32(cZ == 0)
	goto al
ag:
	cK = 0
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	bn = cL & -8
	if bn == cK {
		ao = k
		goto n
	}
	am = bn
	goto ah
aq:
	if s == am {
		F = k
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	m.StepsLeft = b - 1
	cX = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, 8397213)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	F = cY
	goto i
h:
	goto aq
aj:
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	an = cU & -8
	goto ak
am:
	m.StepsLeft = b - 1
	Fn2565(m, l0+32, E, e, e)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	goto ap
w:
	Q = bw << (uint(32-c3) % 32)
	goto x
A:
	c7 = m.G1
	d = l0 - -64
	t = S
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, l1, t+4, 8500852)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bx != 0 {
		goto as
	}
	by = 1
at:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if dd&1 != 0 {
		goto au
	}
	ar = n
av:
	u = ar
aw:
	ab++
	if ab&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+4)))
	if dg&48 != 0 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if di != 25437567 {
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(u&-1048576)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+672))
	dl = *(*int32)(unsafe.Add(a, uint32(bA)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if dk == dm {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if T == 0 {
		I = n
		goto k
	}
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if dn&1 != 0 {
		goto ax
	}
	as = T
ay:
	if as != 0 {
		u = as
		goto aw
	}
	I = n
k:
	if I != 0 {
		at = I
		goto q
	}
	o = 0
	bB = 1
az:
	p = *(*int32)(unsafe.Add(a, uint32(t)))
	if o != p {
		goto aA
	}
aB:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bV = 0
	if dM&base.B2i32(by&bB == bV) == bV {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(dN)>>1)) <= uint32(aG) {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if dO == aG {
		goto aC
	}
	cd = aG
aD:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d3+cd<<2))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d5 + 1
r:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = d6 + 8
	Z = d7 + 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cf) <= uint32(y) {
		goto aF
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(d8) < 2 {
		y = y + 8
		Z = Z + 4
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if y != cf {
		t = y
		goto ar
	}
	goto B
as:
	dc = *(*int32)(unsafe.Add(a, uint32(bx&-1048576)))
	by = base.B2i32(dc == 0)
	goto at
q:
	dt = *(*int32)(unsafe.Add(a, uint32(at&-1048576)))
	o = at
	bB = base.B2i32(dt == 0)
	goto az
au:
	de = 0
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	bz = df & -8
	if bz == de {
		at = n
		goto q
	}
	ar = bz
	goto av
aG:
	if u == ar {
		I = n
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	m.StepsLeft = b - 1
	dr = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, 8397213)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = ds
	goto k
j:
	goto aG
ax:
	do = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	as = do & -8
	goto ay
aA:
	if p == 0 {
		v = o
		goto c
	}
	U = p & -1048576
	du = *(*int32)(unsafe.Add(a, uint32(U)))
	if du != 0 {
		v = o
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(U)+32))
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	if dv == 0 {
		v = o
		goto c
	}
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(dw)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		v = o
		goto c
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	if dx == 1 {
		goto aH
	}
aI:
	dB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	Fn3508(m, dB, p, dD)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = dE
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	bC = 8
	av = c + bC
	bD = c + 4
	dF = m.G0
	V = dF - 16
	m.G0 = V
	h = *(*int32)(unsafe.Add(a, uint32(av)+16))
	cr = *(*int64)(unsafe.Add(a, uint32(av)))
	bE = base.I32_wrap_i64(cr)
	dG = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int64)(unsafe.Add(a, uint32(bE))) = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = cr
	dH = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.StepsLeft = b - 1
	Fn2560(m, h, V+bC)
	a = m.M
	b = m.StepsLeft
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bG = 32 - bF
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = -2
	dI = *(*int32)(unsafe.Add(a, uint32(bD)))
	bI = dI * -480352335
	if uint32(bI) <= 1 {
		goto aJ
	}
	W = bI & bH
aK:
	ax = int32(uint32(W) >> (uint(bF) % 32))
	bJ = 2
	ay = aw + ax<<(uint(bJ)%32)
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(az) < uint32(bJ) {
		goto aL
	}
	bL = -1
	bM = ax
	aA = 1
	bN = ay
	bO = az
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO | aB
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aC = (bM + aA) & int32(int64(bL<<(uint(bG)%32))^int64(bL))
	aD = bP + aC<<2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(aB) < uint32(aE) {
		bM = aC
		aA = aA + aB
		bN = aD
		bO = aE
		goto aM
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bQ = aD
	bR = aE
	aF = bP + int32(1)<<(uint(32-dJ)%32)<<2 + aC<<3
aN:
	if bR == 1 {
		goto aO
	}
	bT = W
aP:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bT
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH
	dL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dL + bU
	*(*uint8)(unsafe.Add(a, uint32(av)+20)) = uint8(bU)
	m.G0 = V + 16
	goto aB
aH:
	dy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+68))
	dA = *(*int32)(unsafe.Add(a, uint32(c7+172)))
	if dz != dA {
		v = o
		goto c
	}
	goto aI
aJ:
	W = bH
	goto aK
aL:
	if aw != 0 {
		goto aQ
	}
	bK = 0
aR:
	bQ = ay
	bR = az
	aF = aw + bK<<2 + ax<<3
	goto aN
aQ:
	bK = int32(1) << (uint(bG) % 32)
	goto aR
aO:
	dK = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = dK - bS
	bT = W | bS
	goto aP
s:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ce
	goto r
aC:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aH == 4 {
		goto aS
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X != 0 {
		goto aT
	}
	w = 1
aU:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = w << 2
	m.StepsLeft = b - 1
	q = Fn1064(m, aH, b3)
	a = m.M
	b = m.StepsLeft
	b4 = base.B2i32(uint32(w) <= uint32(aL))
	b5 = 0
	if b4|base.B2i32(q == b5) == b5 {
		goto aV
	}
	if q != 0 {
		r = q
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Y = Fn3834(m, dZ, 2, b3, aH)
	a = m.M
	b = m.StepsLeft
	ca = 0
	if b4|base.B2i32(Y == ca) == ca {
		goto aW
	}
	if Y != 0 {
		r = Y
		goto b
	}
t:
	aN = 0
u:
	if aN == 0 {
		goto s
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cd = d2
	goto aD
d:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cb = d0 << 2
	if cb != 0 {
		goto aX
	}
aY:
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	aN = cc
	goto u
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	aN = 1
	goto u
aS:
	m.StepsLeft = b - 1
	J = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if J != 0 {
		goto aZ
	}
	aJ = 0
	m.StepsLeft = b - 1
	b0 = Fn3834(m, i, aJ, 4, aJ)
	a = m.M
	b = m.StepsLeft
	if b0 == aJ {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1132(m, d, 4)
	a = m.M
	b = m.StepsLeft
	x = b0
	goto d
aZ:
	dP = 48
	dQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	dR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(int32(4))))
	dS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(dS) < uint32(bW) {
		x = J
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	dT = *(*int32)(unsafe.Add(a, uint32(bX)+968))
	if dT != 0 {
		x = J
		goto d
	}
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if bZ == -1 {
		goto a0
	}
	aI = bZ
a1:
	if uint32(bY) < uint32(aI) {
		x = J
		goto d
	}
	m.StepsLeft = b - 1
	Fn3485(m, bX+832, i, 5, bY, aI)
	a = m.M
	b = m.StepsLeft
	x = J
	goto d
a0:
	aI = bW
	goto a1
aT:
	if 268435455 < uint32(X) {
		goto t
	}
	aK = 1
	b1 = 3
	b2 = X << (uint(b1) % 32)
	w = X<<(uint(aK)%32) | base.B2i32(uint32(b1) < uint32(aK<<(uint(0-base.I32_clz(b2-aK))%32)-b2))
	goto aU
aV:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	dU = 48
	dV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	dW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32((w-aL)<<2)))
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(dX) < uint32(b6) {
		r = q
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	dY = *(*int32)(unsafe.Add(a, uint32(b7)+968))
	if dY != 0 {
		r = q
		goto b
	}
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if b9 == -1 {
		goto a2
	}
	aM = b9
a3:
	if uint32(b8) < uint32(aM) {
		r = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, b7+832, j, 5, b8, aM)
	a = m.M
	b = m.StepsLeft
	r = q
	goto b
a2:
	aM = b6
	goto a3
aW:
	m.StepsLeft = b - 1
	Fn1132(m, d, (w-aL)<<2)
	a = m.M
	b = m.StepsLeft
	r = Y
	goto b
aX:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, x, d1, cb)
	goto aY
C:
	aO = cj
	goto D
E:
	cl = ck << (uint(ci) % 32)
	goto F
G:
	cn = 1
	eg = base.I32_div_u_s(cm|2, int32(3))
	aP = cn << (uint(0-base.I32_clz(eg-cn)) % 32)
	goto H
}
func Fn2572(m *base.Module, l0 int32, l1 int32) int32 {
	var ab uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cs, c, ct, L, aQ, e, f, A, cu, B, aR, aS, N, aT, ac, ad int32
	var aU, aV, aW, aX, cv, aY, aZ, a0, a1, ae, af, ag, a2, cw, a3, a4 int32
	var a5, a6, cx, cy, cz, cA, C, cB, D, O, a7, ah, ai, a8, a9, ba int32
	var bb, cC, bc, bd, be, bf, aj, ak, al, bg, cD, bh, bi, bj, bk, E int32
	var cE, cF, cG, bl, cH, bm, cI, k, cJ, cK, cL, bn, am, s, bo, cM int32
	var cN, cO, cP, cQ, cR, cS, P, cT, cU, an, cV, cW, cX, cY, F, ao int32
	var cZ, bp, bq, c0, c1, g, ap, c2, br, bs, bt, bu, bv, bw, l, c3 int32
	var Q, G, aq, c4, R, H, c5, S, c6, c7, d, t, c8, c9, da, db int32
	var bx, dc, by, n, dd, de, df, bz, ar, u, bA, dg, dh, di, dj, dk int32
	var dl, dm, T, dn, do, as, dp, dq, dr, ds, I, at, dt, o, bB, p int32
	var U, du, au, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, v, bC, av int32
	var bD, dF, V, h, bE, dG, dH, bF, bG, aw, bH, dI, bI, W, ax, bJ int32
	var ay, az, bK, bL, bM, aA, bN, bO, aB, bP, aC, aD, aE, dJ, bQ, bR int32
	var aF, dK, bS, bT, dL, bU, dM, bV, aG, dN, dO, aH, J, i, dP, dQ int32
	var dR, dS, bW, bX, dT, bY, bZ, aI, aJ, b0, X, aK, b1, b2, w, aL int32
	var b3, q, b4, b5, j, dU, dV, dW, dX, b6, b7, dY, b8, b9, aM, dZ int32
	var Y, ca, r, x, d0, cb, d1, cc, aN, d2, cd, d3, d4, d5, ce, d6 int32
	var d7, cf, y, Z, d8, K, d9, cg, z, ch, ea, eb, ci, cj, ec, aO int32
	var ck, cl, ed, ee, aa, ef, cm, cn, eg, aP, eh, ei, ej, ek, co, el int32
	var cp, cq int32
	var cr, em int64
	_, _, _, _, _, _, _, _, _, _, _ = cG, cX, db, dr, dP, dQ, dR, dU, dV, dW, ej
	cs = m.G0
	c = cs - 32
	m.G0 = c
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ct == 1 {
		goto v
	}
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bw)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if l != 0 {
		goto w
	}
	Q = 0
x:
	G = l + Q<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	aq = G + Q<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	if l == 0 {
		S = G
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1 < uint32(c4) {
		S = G
		goto l
	}
	R = l + 4
	H = Q<<2 + l + 8
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aq) <= uint32(H) {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(c5) < 2 {
		R = R + 4
		H = H + 8
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	S = H
l:
	c6 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if S != aq {
		goto A
	}
B:
	K = c + 8
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+20)))
	if d9 != 1 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)+16))
	em = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = em + 256
	z = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(z)+20))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	ci = 32 - eb
	cj = int32(1) << (uint(ci) % 32)
	ec = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ec != 0 {
		goto C
	}
	aO = 0
D:
	if uint32(ch+ea) < uint32(int32(uint32(aO*3)>>2)) {
		goto f
	}
	ck = 2
	if uint32(ch) < uint32(int32(uint32(aO)>>(uint(ck)%32))) {
		goto E
	}
	cl = cj
F:
	m.StepsLeft = b - 1
	ed = Fn2497(m, z, cl, 0)
	a = m.M
	b = m.StepsLeft
	if ed != 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2534(m, z)
	a = m.M
	b = m.StepsLeft
f:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(K)+21)))
	if ee != 1 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	cm = ef << 2
	if 12 <= uint32(cm) {
		goto G
	}
	aP = 4
H:
	eh = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if eh == 0 {
		goto g
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if int32(uint32(aP)>>(uint(32-ei)%32)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ej = Fn2497(m, aa, aP, 0)
	a = m.M
	b = m.StepsLeft
g:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	co = ek
I:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	cp = 1
	cq = el ^ cp | base.B2i32(co != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(cq)
	m.G0 = c + 32
	m.StepsLeft = b
	return (cq ^ -1) & cp
v:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aQ == 0 {
		goto J
	}
	e = L
	f = L
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cu == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aR = -2
	aS = A * -480352335
	if uint32(aS) <= 1 {
		goto L
	}
	N = aS & aR
M:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ac = int32(uint32(N) >> (uint(aT) % 32))
	ad = *(*int32)(unsafe.Add(a, uint32(B+ac<<2)))
	if ad == 0 {
		goto e
	}
	aU = 32 - aT
	if B != 0 {
		goto N
	}
	aV = 0
O:
	aW = B + aV<<2
	if N == ad&-2 {
		goto P
	}
Q:
	aY = -1
	aZ = int32(int64(aY<<(uint(aU)%32)) ^ int64(aY))
	a0 = aZ & (ac + 1)
	a1 = *(*int32)(unsafe.Add(a, uint32(B+a0<<2)))
	if a1 == 0 {
		goto e
	}
	ae = 2
	af = a1
	ag = a0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == af&-2 {
		goto S
	}
T:
	a3 = (ae + ag) & aZ
	a4 = *(*int32)(unsafe.Add(a, uint32(B+a3<<2)))
	if a4 != 0 {
		ae = ae + 1
		af = a4
		ag = a3
		goto R
	}
e:
	cx = 0
	cy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if cy&1 == cx {
		g = f
		goto a
	}
	cz = 0
	cA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	C = cA & -8
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if cB == cz {
		g = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C != 0 {
		goto U
	}
	O = -2
V:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	ah = int32(uint32(O) >> (uint(a7) % 32))
	ai = *(*int32)(unsafe.Add(a, uint32(D+ah<<2)))
	if ai == 0 {
		g = f
		goto a
	}
	a8 = 32 - a7
	if D != 0 {
		goto W
	}
	a9 = 0
X:
	ba = D + a9<<2
	if O == ai&-2 {
		goto Y
	}
Z:
	bc = -1
	bd = int32(int64(bc<<(uint(a8)%32)) ^ int64(bc))
	be = bd & (ah + 1)
	bf = *(*int32)(unsafe.Add(a, uint32(D+be<<2)))
	if bf == 0 {
		g = f
		goto a
	}
	aj = 2
	ak = bf
	al = be
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == ak&-2 {
		goto ab
	}
ac:
	bh = (aj + al) & bd
	bi = *(*int32)(unsafe.Add(a, uint32(D+bh<<2)))
	if bi != 0 {
		aj = aj + 1
		ak = bi
		al = bh
		goto aa
	}
	g = f
a:
	ap = e + 4
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if ap != c2+br<<2 {
		e = ap
		f = g
		goto K
	}
	bs = br
	bt = ap
	bu = g
ad:
	bv = bs - (bt-bu)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bv
	co = bv
	goto I
J:
	bs = 0
	bt = L + aQ<<2
	bu = L
	goto ad
m:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	m.StepsLeft = b - 1
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, l1, E+4, 8500852)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bl != 0 {
		goto ae
	}
	bm = 0
af:
	cI = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	if cJ&1 != 0 {
		goto ag
	}
	am = k
ah:
	s = am
ai:
	ab++
	if ab&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	if cM&48 != 0 {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if cO != 25437567 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s&-1048576)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+672))
	cR = *(*int32)(unsafe.Add(a, uint32(bo)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cQ == cS {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if P == 0 {
		F = k
		goto i
	}
	cT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	if cT&1 != 0 {
		goto aj
	}
	an = P
ak:
	if an != 0 {
		s = an
		goto ai
	}
	F = k
i:
	if F != 0 {
		ao = F
		goto n
	}
	bp = 0
	bq = 1
al:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if bp != c0 {
		goto am
	}
an:
	if bq&base.B2i32(bm == cI) != 0 {
		g = f
		goto a
	}
	if e != f {
		goto ao
	}
ap:
	g = f + 4
	goto a
L:
	N = aR
	goto M
N:
	aV = int32(1) << (uint(aU) % 32)
	goto O
o:
	if 1 < uint32(a5) {
		E = a6
		goto m
	}
	goto e
P:
	aX = aW + ac<<3
	cv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cv == A {
		a5 = ad
		a6 = aX
		goto o
	}
	goto Q
S:
	a2 = aW + ag<<3
	cw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cw == A {
		a5 = af
		a6 = a2
		goto o
	}
	goto T
U:
	O = C * -480352335
	goto V
W:
	a9 = int32(1) << (uint(a8) % 32)
	goto X
p:
	if uint32(bj) < 2 {
		g = f
		goto a
	}
	E = bk
	goto m
Y:
	bb = ba + ah<<3
	cC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cC == C {
		bj = ai
		bk = bb
		goto p
	}
	goto Z
ab:
	bg = ba + al<<3
	cD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cD == C {
		bj = ak
		bk = bg
		goto p
	}
	goto ac
ae:
	cH = *(*int32)(unsafe.Add(a, uint32(bl&-1048576)))
	bm = cH
	goto af
n:
	cZ = *(*int32)(unsafe.Add(a, uint32(ao&-1048576)))
	bp = ao
	bq = base.B2i32(cZ == 0)
	goto al
ag:
	cK = 0
	cL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)))))
	bn = cL & -8
	if bn == cK {
		ao = k
		goto n
	}
	am = bn
	goto ah
aq:
	if s == am {
		F = k
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	m.StepsLeft = b - 1
	cX = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, 8397213)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	F = cY
	goto i
h:
	goto aq
aj:
	cU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P)))))
	an = cU & -8
	goto ak
am:
	m.StepsLeft = b - 1
	Fn2573(m, l0+32, E, e, e)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	goto ap
w:
	Q = bw << (uint(32-c3) % 32)
	goto x
A:
	c7 = m.G1
	d = l0 - -64
	t = S
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	m.StepsLeft = b - 1
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, l1, t+4, 8500852)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bx != 0 {
		goto as
	}
	by = 1
at:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if dd&1 != 0 {
		goto au
	}
	ar = n
av:
	u = ar
aw:
	ab++
	if ab&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+4)))
	if dg&48 != 0 {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if di != 25437567 {
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(u&-1048576)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+672))
	dl = *(*int32)(unsafe.Add(a, uint32(bA)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if dk == dm {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if T == 0 {
		I = n
		goto k
	}
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if dn&1 != 0 {
		goto ax
	}
	as = T
ay:
	if as != 0 {
		u = as
		goto aw
	}
	I = n
k:
	if I != 0 {
		at = I
		goto q
	}
	o = 0
	bB = 1
az:
	p = *(*int32)(unsafe.Add(a, uint32(t)))
	if o != p {
		goto aA
	}
aB:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bV = 0
	if dM&base.B2i32(by&bB == bV) == bV {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(dN)>>1)) <= uint32(aG) {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if dO == aG {
		goto aC
	}
	cd = aG
aD:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d3+cd<<2))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d5 + 1
r:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = d6 + 8
	Z = d7 + 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cf) <= uint32(y) {
		goto aF
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(d8) < 2 {
		y = y + 8
		Z = Z + 4
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if y != cf {
		t = y
		goto ar
	}
	goto B
as:
	dc = *(*int32)(unsafe.Add(a, uint32(bx&-1048576)))
	by = base.B2i32(dc == 0)
	goto at
q:
	dt = *(*int32)(unsafe.Add(a, uint32(at&-1048576)))
	o = at
	bB = base.B2i32(dt == 0)
	goto az
au:
	de = 0
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	bz = df & -8
	if bz == de {
		at = n
		goto q
	}
	ar = bz
	goto av
aG:
	if u == ar {
		I = n
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	m.StepsLeft = b - 1
	dr = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, 8397213)
	a = m.M
	b = m.StepsLeft
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = ds
	goto k
j:
	goto aG
ax:
	do = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	as = do & -8
	goto ay
aA:
	if p == 0 {
		v = o
		goto c
	}
	U = p & -1048576
	du = *(*int32)(unsafe.Add(a, uint32(U)))
	if du != 0 {
		v = o
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(U)+32))
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au)+8))))
	if dv == 0 {
		v = o
		goto c
	}
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(dw)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		v = o
		goto c
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	if dx == 1 {
		goto aH
	}
aI:
	dB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	Fn3508(m, dB, p, dD)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = dE
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	bC = 8
	av = c + bC
	bD = c + 4
	dF = m.G0
	V = dF - 16
	m.G0 = V
	h = *(*int32)(unsafe.Add(a, uint32(av)+16))
	cr = *(*int64)(unsafe.Add(a, uint32(av)))
	bE = base.I32_wrap_i64(cr)
	dG = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int64)(unsafe.Add(a, uint32(bE))) = 0
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = cr
	dH = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.StepsLeft = b - 1
	Fn2560(m, h, V+bC)
	a = m.M
	b = m.StepsLeft
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bG = 32 - bF
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = -2
	dI = *(*int32)(unsafe.Add(a, uint32(bD)))
	bI = dI * -480352335
	if uint32(bI) <= 1 {
		goto aJ
	}
	W = bI & bH
aK:
	ax = int32(uint32(W) >> (uint(bF) % 32))
	bJ = 2
	ay = aw + ax<<(uint(bJ)%32)
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(az) < uint32(bJ) {
		goto aL
	}
	bL = -1
	bM = ax
	aA = 1
	bN = ay
	bO = az
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO | aB
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aC = (bM + aA) & int32(int64(bL<<(uint(bG)%32))^int64(bL))
	aD = bP + aC<<2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(aB) < uint32(aE) {
		bM = aC
		aA = aA + aB
		bN = aD
		bO = aE
		goto aM
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	bQ = aD
	bR = aE
	aF = bP + int32(1)<<(uint(32-dJ)%32)<<2 + aC<<3
aN:
	if bR == 1 {
		goto aO
	}
	bT = W
aP:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bT
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH
	dL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dL + bU
	*(*uint8)(unsafe.Add(a, uint32(av)+20)) = uint8(bU)
	m.G0 = V + 16
	goto aB
aH:
	dy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+68))
	dA = *(*int32)(unsafe.Add(a, uint32(c7+172)))
	if dz != dA {
		v = o
		goto c
	}
	goto aI
aJ:
	W = bH
	goto aK
aL:
	if aw != 0 {
		goto aQ
	}
	bK = 0
aR:
	bQ = ay
	bR = az
	aF = aw + bK<<2 + ax<<3
	goto aN
aQ:
	bK = int32(1) << (uint(bG) % 32)
	goto aR
aO:
	dK = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = dK - bS
	bT = W | bS
	goto aP
s:
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ce
	goto r
aC:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aH == 4 {
		goto aS
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X != 0 {
		goto aT
	}
	w = 1
aU:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b3 = w << 2
	m.StepsLeft = b - 1
	q = Fn1064(m, aH, b3)
	a = m.M
	b = m.StepsLeft
	b4 = base.B2i32(uint32(w) <= uint32(aL))
	b5 = 0
	if b4|base.B2i32(q == b5) == b5 {
		goto aV
	}
	if q != 0 {
		r = q
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Y = Fn3834(m, dZ, 2, b3, aH)
	a = m.M
	b = m.StepsLeft
	ca = 0
	if b4|base.B2i32(Y == ca) == ca {
		goto aW
	}
	if Y != 0 {
		r = Y
		goto b
	}
t:
	aN = 0
u:
	if aN == 0 {
		goto s
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cd = d2
	goto aD
d:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cb = d0 << 2
	if cb != 0 {
		goto aX
	}
aY:
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	aN = cc
	goto u
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	aN = 1
	goto u
aS:
	m.StepsLeft = b - 1
	J = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if J != 0 {
		goto aZ
	}
	aJ = 0
	m.StepsLeft = b - 1
	b0 = Fn3834(m, i, aJ, 4, aJ)
	a = m.M
	b = m.StepsLeft
	if b0 == aJ {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1132(m, d, 4)
	a = m.M
	b = m.StepsLeft
	x = b0
	goto d
aZ:
	dP = 48
	dQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	dR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(int32(4))))
	dS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(dS) < uint32(bW) {
		x = J
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	dT = *(*int32)(unsafe.Add(a, uint32(bX)+968))
	if dT != 0 {
		x = J
		goto d
	}
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if bZ == -1 {
		goto a0
	}
	aI = bZ
a1:
	if uint32(bY) < uint32(aI) {
		x = J
		goto d
	}
	m.StepsLeft = b - 1
	Fn3485(m, bX+832, i, 5, bY, aI)
	a = m.M
	b = m.StepsLeft
	x = J
	goto d
a0:
	aI = bW
	goto a1
aT:
	if 268435455 < uint32(X) {
		goto t
	}
	aK = 1
	b1 = 3
	b2 = X << (uint(b1) % 32)
	w = X<<(uint(aK)%32) | base.B2i32(uint32(b1) < uint32(aK<<(uint(0-base.I32_clz(b2-aK))%32)-b2))
	goto aU
aV:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	dU = 48
	dV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	dW = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(j)+48)), base.Ui32((w-aL)<<2)))
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if uint32(dX) < uint32(b6) {
		r = q
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	dY = *(*int32)(unsafe.Add(a, uint32(b7)+968))
	if dY != 0 {
		r = q
		goto b
	}
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+48))))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if b9 == -1 {
		goto a2
	}
	aM = b9
a3:
	if uint32(b8) < uint32(aM) {
		r = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, b7+832, j, 5, b8, aM)
	a = m.M
	b = m.StepsLeft
	r = q
	goto b
a2:
	aM = b6
	goto a3
aW:
	m.StepsLeft = b - 1
	Fn1132(m, d, (w-aL)<<2)
	a = m.M
	b = m.StepsLeft
	r = Y
	goto b
aX:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, x, d1, cb)
	goto aY
C:
	aO = cj
	goto D
E:
	cl = ck << (uint(ci) % 32)
	goto F
G:
	cn = 1
	eg = base.I32_div_u_s(cm|2, int32(3))
	aP = cn << (uint(0-base.I32_clz(eg-cn)) % 32)
	goto H
}
func Fn2576(m *base.Module, l0 int32, l1 int32) int32 {
	var R uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bU, c, bV, D, az, d, e, t, bW, u, aA, aB, E, aC, S, T int32
	var aD, aE, aF, aG, bX, aH, aI, aJ, aK, U, V, W, aL, bY, aM, aN int32
	var aO, aP, bZ, b0, b1, b2, v, b3, w, F, aQ, X, Y, aR, aS, aT int32
	var aU, b4, aV, aW, aX, aY, Z, aa, ab, aZ, b5, a0, a1, a2, a3, x int32
	var b6, b7, b8, a4, b9, a5, ca, h, cb, cc, cd, a6, ac, n, a7, ce int32
	var cf, cg, ch, ci, cj, ck, G, cl, cm, ad, cn, co, cp, cq, y, ae int32
	var cr, a8, a9, cs, ct, f, af, cu, ba, bb, bc, bd, be, bf, i, cv int32
	var H, z, ag, cw, I, A, cx, J, cy, cz, o, cA, cB, cC, cD, bg int32
	var cE, bh, j, cF, cG, cH, bi, ah, p, bj, cI, cJ, cK, cL, cM, cN int32
	var cO, K, cP, cQ, ai, cR, cS, cT, cU, B, aj, cV, k, bk, l, L int32
	var cW, ak, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, q, bl, al, bm int32
	var c7, N, g, bn, c8, c9, bo, bp, am, bq, da, br, O, an, bs, ao int32
	var ap, bt, bu, bv, aq, bw, bx, ar, by, as, at, au, db, bz, bA, av int32
	var dc, bB, bC, dd, bD, de, bE, aw, df, dg, dh, di, bF, dj, dk, dl int32
	var bG, dm, dn, bH, r, P, do, C, dp, bI, s, bJ, dq, dr, bK, bL int32
	var ds, ax, bM, bN, dt, du, Q, dv, bO, bP, dw, ay, dx, dy, dz, dA int32
	var bQ, dB, bR, bS int32
	var bT, dC int64
	_, _, _, _, _ = b8, cp, cD, cT, dz
	bU = m.G0
	c = bU - 32
	m.G0 = c
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bV == 1 {
		goto r
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bf)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i != 0 {
		goto s
	}
	H = 0
t:
	z = i + H<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	ag = z + H<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	if i == 0 {
		J = z
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(cw) {
		J = z
		goto j
	}
	I = i + 4
	A = H<<2 + i + 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) <= uint32(A) {
		goto v
	}
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cx) < 2 {
		I = I + 4
		A = A + 8
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	J = A
j:
	cy = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if J != ag {
		goto w
	}
x:
	C = c + 8
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+20)))
	if dp != 1 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dC = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = dC + 256
	s = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	bK = 32 - dr
	bL = int32(1) << (uint(bK) % 32)
	ds = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if ds != 0 {
		goto y
	}
	ax = 0
z:
	if uint32(bJ+dq) < uint32(int32(uint32(ax*3)>>2)) {
		goto d
	}
	bM = 2
	if uint32(bJ) < uint32(int32(uint32(ax)>>(uint(bM)%32))) {
		goto A
	}
	bN = bL
B:
	m.StepsLeft = b - 1
	dt = Fn2567(m, s, bN)
	a = m.M
	b = m.StepsLeft
	if dt != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2534(m, s)
	a = m.M
	b = m.StepsLeft
d:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(C)+21)))
	if du != 1 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	bO = dv << 2
	if 12 <= uint32(bO) {
		goto C
	}
	ay = 4
D:
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if dx == 0 {
		goto e
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if int32(uint32(ay)>>(uint(32-dy)%32)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	dz = Fn2567(m, Q, ay)
	a = m.M
	b = m.StepsLeft
e:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bQ = dA
E:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bR = 1
	bS = dB ^ bR | base.B2i32(bQ != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(bS)
	m.G0 = c + 32
	m.StepsLeft = b
	return (bS ^ -1) & bR
r:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if az == 0 {
		goto F
	}
	d = D
	e = D
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bW == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aA = -2
	aB = t * -480352335
	if uint32(aB) <= 1 {
		goto H
	}
	E = aB & aA
I:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	S = int32(uint32(E) >> (uint(aC) % 32))
	T = *(*int32)(unsafe.Add(a, uint32(u+S<<2)))
	if T == 0 {
		goto c
	}
	aD = 32 - aC
	if u != 0 {
		goto J
	}
	aE = 0
K:
	aF = u + aE<<2
	if E == T&-2 {
		goto L
	}
M:
	aH = -1
	aI = int32(int64(aH<<(uint(aD)%32)) ^ int64(aH))
	aJ = aI & (S + 1)
	aK = *(*int32)(unsafe.Add(a, uint32(u+aJ<<2)))
	if aK == 0 {
		goto c
	}
	U = 2
	V = aK
	W = aJ
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == V&-2 {
		goto O
	}
P:
	aM = (U + W) & aI
	aN = *(*int32)(unsafe.Add(a, uint32(u+aM<<2)))
	if aN != 0 {
		U = U + 1
		V = aN
		W = aM
		goto N
	}
c:
	bZ = 0
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if b0&1 == bZ {
		f = e
		goto a
	}
	b1 = 0
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	v = b2 & -8
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b3 == b1 {
		f = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v != 0 {
		goto Q
	}
	F = -2
R:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	X = int32(uint32(F) >> (uint(aQ) % 32))
	Y = *(*int32)(unsafe.Add(a, uint32(w+X<<2)))
	if Y == 0 {
		f = e
		goto a
	}
	aR = 32 - aQ
	if w != 0 {
		goto S
	}
	aS = 0
T:
	aT = w + aS<<2
	if F == Y&-2 {
		goto U
	}
V:
	aV = -1
	aW = int32(int64(aV<<(uint(aR)%32)) ^ int64(aV))
	aX = aW & (X + 1)
	aY = *(*int32)(unsafe.Add(a, uint32(w+aX<<2)))
	if aY == 0 {
		f = e
		goto a
	}
	Z = 2
	aa = aY
	ab = aX
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == aa&-2 {
		goto X
	}
Y:
	a0 = (Z + ab) & aW
	a1 = *(*int32)(unsafe.Add(a, uint32(w+a0<<2)))
	if a1 != 0 {
		Z = Z + 1
		aa = a1
		ab = a0
		goto W
	}
	f = e
a:
	af = d + 4
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if af != cu+ba<<2 {
		d = af
		e = f
		goto G
	}
	bb = ba
	bc = af
	bd = f
Z:
	be = bb - (bc-bd)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = be
	bQ = be
	goto E
F:
	bb = 0
	bc = D + az<<2
	bd = D
	goto Z
k:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	m.StepsLeft = b - 1
	b8 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, l1, x+4, 8500852)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if a4 != 0 {
		goto aa
	}
	a5 = 0
ab:
	ca = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if cb&1 != 0 {
		goto ac
	}
	ac = h
ad:
	n = ac
ae:
	R++
	if R&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if ce&48 != 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg != 25437567 {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n&-1048576)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+672))
	cj = *(*int32)(unsafe.Add(a, uint32(a7)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ci == ck {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if G == 0 {
		y = h
		goto g
	}
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if cl&1 != 0 {
		goto af
	}
	ad = G
ag:
	if ad != 0 {
		n = ad
		goto ae
	}
	y = h
g:
	if y != 0 {
		ae = y
		goto l
	}
	a8 = 0
	a9 = 1
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(x)))
	if a8 != cs {
		goto ai
	}
aj:
	if a9&base.B2i32(a5 == ca) != 0 {
		f = e
		goto a
	}
	if d != e {
		goto ak
	}
al:
	f = e + 4
	goto a
H:
	E = aA
	goto I
J:
	aE = int32(1) << (uint(aD) % 32)
	goto K
m:
	if 1 < uint32(aO) {
		x = aP
		goto k
	}
	goto c
L:
	aG = aF + S<<3
	bX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bX == t {
		aO = T
		aP = aG
		goto m
	}
	goto M
O:
	aL = aF + W<<3
	bY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bY == t {
		aO = V
		aP = aL
		goto m
	}
	goto P
Q:
	F = v * -480352335
	goto R
S:
	aS = int32(1) << (uint(aR) % 32)
	goto T
n:
	if uint32(a2) < 2 {
		f = e
		goto a
	}
	x = a3
	goto k
U:
	aU = aT + X<<3
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b4 == v {
		a2 = Y
		a3 = aU
		goto n
	}
	goto V
X:
	aZ = aT + ab<<3
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if b5 == v {
		a2 = aa
		a3 = aZ
		goto n
	}
	goto Y
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(a4&-1048576)))
	a5 = b9
	goto ab
l:
	cr = *(*int32)(unsafe.Add(a, uint32(ae&-1048576)))
	a8 = ae
	a9 = base.B2i32(cr == 0)
	goto ah
ac:
	cc = 0
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	a6 = cd & -8
	if a6 == cc {
		ae = h
		goto l
	}
	ac = a6
	goto ad
am:
	if n == ac {
		y = h
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	m.StepsLeft = b - 1
	cp = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 8397213)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	y = cq
	goto g
f:
	goto am
af:
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	ad = cm & -8
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn2565(m, l0+32, x, d, d)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	goto al
s:
	H = bf << (uint(32-cv) % 32)
	goto t
w:
	cz = m.G1
	o = J
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, l1, o+4, 8500852)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bg != 0 {
		goto ao
	}
	bh = 1
ap:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if cF&1 != 0 {
		goto aq
	}
	ah = j
ar:
	p = ah
as:
	R++
	if R&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+4)))
	if cI&48 != 0 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if cK != 25437567 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p&-1048576)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+672))
	cN = *(*int32)(unsafe.Add(a, uint32(bj)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cM == cO {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if K == 0 {
		B = j
		goto i
	}
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if cP&1 != 0 {
		goto at
	}
	ai = K
au:
	if ai != 0 {
		p = ai
		goto as
	}
	B = j
i:
	if B != 0 {
		aj = B
		goto o
	}
	k = 0
	bk = 1
av:
	l = *(*int32)(unsafe.Add(a, uint32(o)))
	if k != l {
		goto aw
	}
ax:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bE = 0
	if de&base.B2i32(bh&bk == bE) == bE {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(df)>>1)) <= uint32(aw) {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if dg == aw {
		goto ay
	}
	bF = aw
az:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dj+bF<<2))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dl + 1
p:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = dm + 8
	P = dn + 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bH) <= uint32(r) {
		goto aB
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(do) < 2 {
		r = r + 8
		P = P + 4
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if r != bH {
		o = r
		goto an
	}
	goto x
ao:
	cE = *(*int32)(unsafe.Add(a, uint32(bg&-1048576)))
	bh = base.B2i32(cE == 0)
	goto ap
o:
	cV = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)))
	k = aj
	bk = base.B2i32(cV == 0)
	goto av
aq:
	cG = 0
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	bi = cH & -8
	if bi == cG {
		aj = j
		goto o
	}
	ah = bi
	goto ar
aC:
	if p == ah {
		B = j
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, 8397213)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = cU
	goto i
h:
	goto aC
at:
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	ai = cQ & -8
	goto au
aw:
	if l == 0 {
		q = k
		goto b
	}
	L = l & -1048576
	cW = *(*int32)(unsafe.Add(a, uint32(L)))
	if cW != 0 {
		q = k
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(L)+32))
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	if cX == 0 {
		q = k
		goto b
	}
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(cY)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		q = k
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if cZ == 1 {
		goto aD
	}
aE:
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	Fn3508(m, c3, l, c5)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = c6
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	bl = 8
	al = c + bl
	bm = c + 4
	c7 = m.G0
	N = c7 - 16
	m.G0 = N
	g = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bT = *(*int64)(unsafe.Add(a, uint32(al)))
	bn = base.I32_wrap_i64(bT)
	c8 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int64)(unsafe.Add(a, uint32(bn))) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bT
	c9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = b - 1
	Fn2560(m, g, N+bl)
	a = m.M
	b = m.StepsLeft
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bp = 32 - bo
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = -2
	da = *(*int32)(unsafe.Add(a, uint32(bm)))
	br = da * -480352335
	if uint32(br) <= 1 {
		goto aF
	}
	O = br & bq
aG:
	an = int32(uint32(O) >> (uint(bo) % 32))
	bs = 2
	ao = am + an<<(uint(bs)%32)
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(ap) < uint32(bs) {
		goto aH
	}
	bu = -1
	bv = an
	aq = 1
	bw = ao
	bx = ap
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx | ar
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = (bv + aq) & int32(int64(bu<<(uint(bp)%32))^int64(bu))
	at = by + as<<2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(ar) < uint32(au) {
		bv = as
		aq = aq + ar
		bw = at
		bx = au
		goto aI
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bz = at
	bA = au
	av = by + int32(1)<<(uint(32-db)%32)<<2 + as<<3
aJ:
	if bA == 1 {
		goto aK
	}
	bC = O
aL:
	*(*int32)(unsafe.Add(a, uint32(bz))) = bC
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(av))) = c9
	dd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = dd + bD
	*(*uint8)(unsafe.Add(a, uint32(al)+20)) = uint8(bD)
	m.G0 = N + 16
	goto ax
aD:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+68))
	c2 = *(*int32)(unsafe.Add(a, uint32(cz+172)))
	if c1 != c2 {
		q = k
		goto b
	}
	goto aE
aF:
	O = bq
	goto aG
aH:
	if am != 0 {
		goto aM
	}
	bt = 0
aN:
	bz = ao
	bA = ap
	av = am + bt<<2 + an<<3
	goto aJ
aM:
	bt = int32(1) << (uint(bp) % 32)
	goto aN
aK:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = dc - bB
	bC = O | bB
	goto aL
q:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bG
	goto p
ay:
	m.StepsLeft = b - 1
	dh = Fn2496(m, l0 - -64)
	a = m.M
	b = m.StepsLeft
	if dh == 0 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bF = di
	goto az
y:
	ax = bL
	goto z
A:
	bN = bM << (uint(bK) % 32)
	goto B
C:
	bP = 1
	dw = base.I32_div_u_s(bO|2, int32(3))
	ay = bP << (uint(0-base.I32_clz(dw-bP)) % 32)
	goto D
}
func Fn2579(m *base.Module, l0 int32, l1 int32) int32 {
	var R uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bU, c, bV, D, az, d, e, t, bW, u, aA, aB, E, aC, S, T int32
	var aD, aE, aF, aG, bX, aH, aI, aJ, aK, U, V, W, aL, bY, aM, aN int32
	var aO, aP, bZ, b0, b1, b2, v, b3, w, F, aQ, X, Y, aR, aS, aT int32
	var aU, b4, aV, aW, aX, aY, Z, aa, ab, aZ, b5, a0, a1, a2, a3, x int32
	var b6, b7, b8, a4, b9, a5, ca, h, cb, cc, cd, a6, ac, n, a7, ce int32
	var cf, cg, ch, ci, cj, ck, G, cl, cm, ad, cn, co, cp, cq, y, ae int32
	var cr, a8, a9, cs, ct, f, af, cu, ba, bb, bc, bd, be, bf, i, cv int32
	var H, z, ag, cw, I, A, cx, J, cy, cz, o, cA, cB, cC, cD, bg int32
	var cE, bh, j, cF, cG, cH, bi, ah, p, bj, cI, cJ, cK, cL, cM, cN int32
	var cO, K, cP, cQ, ai, cR, cS, cT, cU, B, aj, cV, k, bk, l, L int32
	var cW, ak, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, q, bl, al, bm int32
	var c7, N, g, bn, c8, c9, bo, bp, am, bq, da, br, O, an, bs, ao int32
	var ap, bt, bu, bv, aq, bw, bx, ar, by, as, at, au, db, bz, bA, av int32
	var dc, bB, bC, dd, bD, de, bE, aw, df, dg, dh, di, bF, dj, dk, dl int32
	var bG, dm, dn, bH, r, P, do, C, dp, bI, s, bJ, dq, dr, bK, bL int32
	var ds, ax, bM, bN, dt, du, Q, dv, bO, bP, dw, ay, dx, dy, dz, dA int32
	var bQ, dB, bR, bS int32
	var bT, dC int64
	_, _, _, _, _ = b8, cp, cD, cT, dz
	bU = m.G0
	c = bU - 32
	m.G0 = c
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bV == 1 {
		goto r
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bf)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i != 0 {
		goto s
	}
	H = 0
t:
	z = i + H<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	ag = z + H<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	if i == 0 {
		J = z
		goto j
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1 < uint32(cw) {
		J = z
		goto j
	}
	I = i + 4
	A = H<<2 + i + 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) <= uint32(A) {
		goto v
	}
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(cx) < 2 {
		I = I + 4
		A = A + 8
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	J = A
j:
	cy = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 32
	if J != ag {
		goto w
	}
x:
	C = c + 8
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+20)))
	if dp != 1 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dC = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = dC + 256
	s = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	bK = 32 - dr
	bL = int32(1) << (uint(bK) % 32)
	ds = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if ds != 0 {
		goto y
	}
	ax = 0
z:
	if uint32(bJ+dq) < uint32(int32(uint32(ax*3)>>2)) {
		goto d
	}
	bM = 2
	if uint32(bJ) < uint32(int32(uint32(ax)>>(uint(bM)%32))) {
		goto A
	}
	bN = bL
B:
	m.StepsLeft = b - 1
	dt = Fn2497(m, s, bN, 0)
	a = m.M
	b = m.StepsLeft
	if dt != 2 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2534(m, s)
	a = m.M
	b = m.StepsLeft
d:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(C)+21)))
	if du != 1 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	bO = dv << 2
	if 12 <= uint32(bO) {
		goto C
	}
	ay = 4
D:
	dx = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if dx == 0 {
		goto e
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if int32(uint32(ay)>>(uint(32-dy)%32)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	dz = Fn2497(m, Q, ay, 0)
	a = m.M
	b = m.StepsLeft
e:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bQ = dA
E:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bR = 1
	bS = dB ^ bR | base.B2i32(bQ != 0)
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(bS)
	m.G0 = c + 32
	m.StepsLeft = b
	return (bS ^ -1) & bR
r:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if az == 0 {
		goto F
	}
	d = D
	e = D
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bW == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aA = -2
	aB = t * -480352335
	if uint32(aB) <= 1 {
		goto H
	}
	E = aB & aA
I:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	S = int32(uint32(E) >> (uint(aC) % 32))
	T = *(*int32)(unsafe.Add(a, uint32(u+S<<2)))
	if T == 0 {
		goto c
	}
	aD = 32 - aC
	if u != 0 {
		goto J
	}
	aE = 0
K:
	aF = u + aE<<2
	if E == T&-2 {
		goto L
	}
M:
	aH = -1
	aI = int32(int64(aH<<(uint(aD)%32)) ^ int64(aH))
	aJ = aI & (S + 1)
	aK = *(*int32)(unsafe.Add(a, uint32(u+aJ<<2)))
	if aK == 0 {
		goto c
	}
	U = 2
	V = aK
	W = aJ
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == V&-2 {
		goto O
	}
P:
	aM = (U + W) & aI
	aN = *(*int32)(unsafe.Add(a, uint32(u+aM<<2)))
	if aN != 0 {
		U = U + 1
		V = aN
		W = aM
		goto N
	}
c:
	bZ = 0
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	if b0&1 == bZ {
		f = e
		goto a
	}
	b1 = 0
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	v = b2 & -8
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b3 == b1 {
		f = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v != 0 {
		goto Q
	}
	F = -2
R:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	X = int32(uint32(F) >> (uint(aQ) % 32))
	Y = *(*int32)(unsafe.Add(a, uint32(w+X<<2)))
	if Y == 0 {
		f = e
		goto a
	}
	aR = 32 - aQ
	if w != 0 {
		goto S
	}
	aS = 0
T:
	aT = w + aS<<2
	if F == Y&-2 {
		goto U
	}
V:
	aV = -1
	aW = int32(int64(aV<<(uint(aR)%32)) ^ int64(aV))
	aX = aW & (X + 1)
	aY = *(*int32)(unsafe.Add(a, uint32(w+aX<<2)))
	if aY == 0 {
		f = e
		goto a
	}
	Z = 2
	aa = aY
	ab = aX
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == aa&-2 {
		goto X
	}
Y:
	a0 = (Z + ab) & aW
	a1 = *(*int32)(unsafe.Add(a, uint32(w+a0<<2)))
	if a1 != 0 {
		Z = Z + 1
		aa = a1
		ab = a0
		goto W
	}
	f = e
a:
	af = d + 4
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if af != cu+ba<<2 {
		d = af
		e = f
		goto G
	}
	bb = ba
	bc = af
	bd = f
Z:
	be = bb - (bc-bd)>>2
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = be
	bQ = be
	goto E
F:
	bb = 0
	bc = D + az<<2
	bd = D
	goto Z
k:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	m.StepsLeft = b - 1
	b8 = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, l1, x+4, 8500852)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if a4 != 0 {
		goto aa
	}
	a5 = 0
ab:
	ca = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	if cb&1 != 0 {
		goto ac
	}
	ac = h
ad:
	n = ac
ae:
	R++
	if R&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if ce&48 != 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg != 25437567 {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n&-1048576)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+672))
	cj = *(*int32)(unsafe.Add(a, uint32(a7)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ci == ck {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if G == 0 {
		y = h
		goto g
	}
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	if cl&1 != 0 {
		goto af
	}
	ad = G
ag:
	if ad != 0 {
		n = ad
		goto ae
	}
	y = h
g:
	if y != 0 {
		ae = y
		goto l
	}
	a8 = 0
	a9 = 1
ah:
	cs = *(*int32)(unsafe.Add(a, uint32(x)))
	if a8 != cs {
		goto ai
	}
aj:
	if a9&base.B2i32(a5 == ca) != 0 {
		f = e
		goto a
	}
	if d != e {
		goto ak
	}
al:
	f = e + 4
	goto a
H:
	E = aA
	goto I
J:
	aE = int32(1) << (uint(aD) % 32)
	goto K
m:
	if 1 < uint32(aO) {
		x = aP
		goto k
	}
	goto c
L:
	aG = aF + S<<3
	bX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bX == t {
		aO = T
		aP = aG
		goto m
	}
	goto M
O:
	aL = aF + W<<3
	bY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bY == t {
		aO = V
		aP = aL
		goto m
	}
	goto P
Q:
	F = v * -480352335
	goto R
S:
	aS = int32(1) << (uint(aR) % 32)
	goto T
n:
	if uint32(a2) < 2 {
		f = e
		goto a
	}
	x = a3
	goto k
U:
	aU = aT + X<<3
	b4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b4 == v {
		a2 = Y
		a3 = aU
		goto n
	}
	goto V
X:
	aZ = aT + ab<<3
	b5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if b5 == v {
		a2 = aa
		a3 = aZ
		goto n
	}
	goto Y
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(a4&-1048576)))
	a5 = b9
	goto ab
l:
	cr = *(*int32)(unsafe.Add(a, uint32(ae&-1048576)))
	a8 = ae
	a9 = base.B2i32(cr == 0)
	goto ah
ac:
	cc = 0
	cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	a6 = cd & -8
	if a6 == cc {
		ae = h
		goto l
	}
	ac = a6
	goto ad
am:
	if n == ac {
		y = h
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	m.StepsLeft = b - 1
	cp = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 8397213)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	y = cq
	goto g
f:
	goto am
af:
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)))))
	ad = cm & -8
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn2573(m, l0+32, x, d, d)
	a = m.M
	b = m.StepsLeft
	goto aj
ak:
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	goto al
s:
	H = bf << (uint(32-cv) % 32)
	goto t
w:
	cz = m.G1
	o = J
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	m.StepsLeft = b - 1
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, l1, o+4, 8500852)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bg != 0 {
		goto ao
	}
	bh = 1
ap:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if cF&1 != 0 {
		goto aq
	}
	ah = j
ar:
	p = ah
as:
	R++
	if R&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+4)))
	if cI&48 != 0 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if cK != 25437567 {
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p&-1048576)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+672))
	cN = *(*int32)(unsafe.Add(a, uint32(bj)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cM == cO {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if K == 0 {
		B = j
		goto i
	}
	cP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	if cP&1 != 0 {
		goto at
	}
	ai = K
au:
	if ai != 0 {
		p = ai
		goto as
	}
	B = j
i:
	if B != 0 {
		aj = B
		goto o
	}
	k = 0
	bk = 1
av:
	l = *(*int32)(unsafe.Add(a, uint32(o)))
	if k != l {
		goto aw
	}
ax:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	bE = 0
	if de&base.B2i32(bh&bk == bE) == bE {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if uint32(int32(uint32(df)>>1)) <= uint32(aw) {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if dg == aw {
		goto ay
	}
	bF = aw
az:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dj+bF<<2))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dl + 1
p:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = dm + 8
	P = dn + 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bH) <= uint32(r) {
		goto aB
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(do) < 2 {
		r = r + 8
		P = P + 4
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if r != bH {
		o = r
		goto an
	}
	goto x
ao:
	cE = *(*int32)(unsafe.Add(a, uint32(bg&-1048576)))
	bh = base.B2i32(cE == 0)
	goto ap
o:
	cV = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)))
	k = aj
	bk = base.B2i32(cV == 0)
	goto av
aq:
	cG = 0
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	bi = cH & -8
	if bi == cG {
		aj = j
		goto o
	}
	ah = bi
	goto ar
aC:
	if p == ah {
		B = j
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	m.StepsLeft = b - 1
	cT = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+4, 8397213)
	a = m.M
	b = m.StepsLeft
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = cU
	goto i
h:
	goto aC
at:
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)))))
	ai = cQ & -8
	goto au
aw:
	if l == 0 {
		q = k
		goto b
	}
	L = l & -1048576
	cW = *(*int32)(unsafe.Add(a, uint32(L)))
	if cW != 0 {
		q = k
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(L)+32))
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)+8))))
	if cX == 0 {
		q = k
		goto b
	}
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(cY)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		q = k
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if cZ == 1 {
		goto aD
	}
aE:
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	Fn3508(m, c3, l, c5)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = c6
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	bl = 8
	al = c + bl
	bm = c + 4
	c7 = m.G0
	N = c7 - 16
	m.G0 = N
	g = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bT = *(*int64)(unsafe.Add(a, uint32(al)))
	bn = base.I32_wrap_i64(bT)
	c8 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int64)(unsafe.Add(a, uint32(bn))) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bT
	c9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = b - 1
	Fn2560(m, g, N+bl)
	a = m.M
	b = m.StepsLeft
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bp = 32 - bo
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bq = -2
	da = *(*int32)(unsafe.Add(a, uint32(bm)))
	br = da * -480352335
	if uint32(br) <= 1 {
		goto aF
	}
	O = br & bq
aG:
	an = int32(uint32(O) >> (uint(bo) % 32))
	bs = 2
	ao = am + an<<(uint(bs)%32)
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(ap) < uint32(bs) {
		goto aH
	}
	bu = -1
	bv = an
	aq = 1
	bw = ao
	bx = ap
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx | ar
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = (bv + aq) & int32(int64(bu<<(uint(bp)%32))^int64(bu))
	at = by + as<<2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(ar) < uint32(au) {
		bv = as
		aq = aq + ar
		bw = at
		bx = au
		goto aI
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bz = at
	bA = au
	av = by + int32(1)<<(uint(32-db)%32)<<2 + as<<3
aJ:
	if bA == 1 {
		goto aK
	}
	bC = O
aL:
	*(*int32)(unsafe.Add(a, uint32(bz))) = bC
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(av))) = c9
	dd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = dd + bD
	*(*uint8)(unsafe.Add(a, uint32(al)+20)) = uint8(bD)
	m.G0 = N + 16
	goto ax
aD:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+68))
	c2 = *(*int32)(unsafe.Add(a, uint32(cz+172)))
	if c1 != c2 {
		q = k
		goto b
	}
	goto aE
aF:
	O = bq
	goto aG
aH:
	if am != 0 {
		goto aM
	}
	bt = 0
aN:
	bz = ao
	bA = ap
	av = am + bt<<2 + an<<3
	goto aJ
aM:
	bt = int32(1) << (uint(bp) % 32)
	goto aN
aK:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = dc - bB
	bC = O | bB
	goto aL
q:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bG
	goto p
ay:
	m.StepsLeft = b - 1
	dh = Fn2496(m, l0 - -64)
	a = m.M
	b = m.StepsLeft
	if dh == 0 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bF = di
	goto az
y:
	ax = bL
	goto z
A:
	bN = bM << (uint(bK) % 32)
	goto B
C:
	bP = 1
	dw = base.I32_div_u_s(bO|2, int32(3))
	ay = bP << (uint(0-base.I32_clz(dw-bP)) % 32)
	goto D
}
func Fn3061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b3, c, b4, ak, q, z, k, al, b5, l, b6, b7, b8, b9, A int32
	var aM, aN, aO, ca, am, cb, cc, r, aP, cd, an, ce, aQ, cf, cg, ch int32
	var ci, B, aR, aS, aT, cj, ao, ck, cl, cm, aU, aV, aW, cn, co, cp int32
	var cq, cr, aX, ap, C, aY, D, s, aZ, cs, ct, cu, E, a0, a1, aq int32
	var cv, ar, a2, t, a3, cw, cx, cy, F, a4, cz, cA, cB, n, cC, cD int32
	var a5, cE, cF, G, a6, cG, cH, cI, cJ, cK, a7, cL, cM, cN, cO, a8 int32
	var cP, cQ, a9, cR, cS, as, cT, at, H, cU, cV, I, au, cW, cX, cY int32
	var cZ, c0, c1, c2, ba, c3, c4, c5, c6, bb, av, J, bc, K, u, bd int32
	var c7, c8, c9, L, be, bf, aw, da, ax, bg, v, bh, db, dc, dd, N int32
	var bi, de, df, dg, o, dh, di, ay, dj, dk, i, bj, dl, p, az, bk int32
	var bl, dm, dn, do, dp, bm, dq, dr, bn, ds, dt, bo, du, dv, aA, aB int32
	var O, bp, aC, dw, dx, dy, dz, dA, dB, dC, bq, dD, P, dE, dF, dG int32
	var dH, Q, dI, br, bs, bt, dJ, dK, bu, e, bv, dL, w, dM, bw, R int32
	var dN, dO, dP, dQ, dR, dS, dT, S, bx, dU, T, by, bz, dV, U, bA int32
	var bB, aD, V, bC, bD, aE, dW, bE, dX, dY, dZ, d0, d1, W, d2, d3 int32
	var d4, d5, aF, d6, d7, d8, d9, X, ea, eb, bF, ec, ed, aG, ee, ef int32
	var eg, Y, bG, eh, bH, f, bI, ei, x, ej, bJ, Z, ek, el, em, en int32
	var eo, ep, eq, aa, bK, er, ab, bL, bM, es, ac, bN, bO, aH, ad, bP int32
	var bQ, aI, et, bR, eu, ev, ew, ex, ey, ae, ez, eA, eB, eC, aJ, eD int32
	var eE, eF, eG, af, eH, d, bS, eI, bT, ag, eJ, eK, eL, eM, eN, eO int32
	var j, aK, bU, eP, eQ, eR, eS, eT, bV, eU, eV, eW, aL, eX, eY, bW int32
	var eZ, e0, e1, e2, bX, e3, e4, e5, bY, ah, e6, e7, e8, e9, fa, fb int32
	var fc, fd, y, h, fe, bZ, ai, ff, fg, fh, fi, fj, fk, b0, aj, fl int32
	var fm, fn, fo, fp, fq, fr int32
	var b1, b2, fs, ft, fu int64
	_ = cL
	g = 0
	b3 = m.G0
	c = b3 - 112
	m.G0 = c
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	z = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	k = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if k == g {
		goto B
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(r)
	if cc == 1078 {
		goto C
	}
	aP = r
D:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aP
	cd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 416
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ce
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0 + 424
	b2 = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b2
	cf = 9
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(cf)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = b2
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ci
	if an == aQ {
		ao = 1
		goto l
	}
	B = an
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if int32(1)<<(uint(aR)%32)&212480 != 0 {
		goto F
	}
	aS = 0
G:
	if aS != 0 {
		goto H
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aT != 0 {
		B = aT
		goto E
	}
	ao = 1
l:
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	m.StepsLeft = b - 1
	cl = Fn2985(m, l0, cd)
	a = m.M
	b = m.StepsLeft
	if cl == 0 {
		h = g
		goto a
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aU = cm - 1057
	aV = 0
	if base.B2i32(21 < uint32(aU))|base.B2i32(int32(1)<<(uint(aU)%32)&2097167 == aV) == aV {
		goto I
	}
	co = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	cp = Fn2985(m, l0, co)
	a = m.M
	b = m.StepsLeft
	if cp == 0 {
		h = g
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if cq == 0 {
		goto g
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if cr&1 != 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = ap - aX
	if base.B2i32(0 < aX) == base.B2i32(C < ap) {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
a:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if fe != 0 {
		goto K
	}
L:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if fk != 0 {
		goto M
	}
N:
	m.G0 = c + 112
	m.StepsLeft = b
	return h
h:
	if z != 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	O = c + 16
	bp = 0
	aC = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if aC == bp {
		goto m
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+28)))
	if dw != 1 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(O)))
	dy = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	m.StepsLeft = b - 1
	dz = Fn3010(m, dx, 213, dy)
	a = m.M
	b = m.StepsLeft
	if dz == 0 {
		bq = bp
		goto P
	}
m:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+68)))
	if dA == 0 {
		goto Q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	dC = Fn2984(m, c+28, dB, c+8)
	a = m.M
	b = m.StepsLeft
	bq = dC
P:
	if bq == 0 {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
R:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if dD != 0 {
		goto S
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(P)+424))
	*(*int32)(unsafe.Add(a, uint32(P)+424)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = P + 424
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+80))
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(dH)
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = dG
	m.StepsLeft = b - 1
	dI = Fn3021(m, l0, b4, Q, Q)
	a = m.M
	b = m.StepsLeft
	if dI == Q {
		h = g
		goto a
	}
	br = 0
	bs = base.B2i32(q != br)
	if q == br {
		goto T
	}
	bt = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(bt)
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(dJ)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bt)
	dK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dK
	bu = 16
	e = c + bu
	bv = c + 8
	dL = m.G0
	w = dL - bu
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bs
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if dM != 0 {
		goto U
	}
V:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	if dT != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
B:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = c + 28
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = c + 56
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	b6 = 9
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(b6)
	b1 = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b1
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 416
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0 + 424
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = b1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b9
	if al == l {
		am = 1
		goto n
	}
	A = al
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if int32(1)<<(uint(aM)%32)&212480 != 0 {
		goto Y
	}
	aN = 0
Z:
	if aN != 0 {
		goto aa
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aO != 0 {
		A = aO
		goto X
	}
	am = 1
n:
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = am
	goto h
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(A)+48))
	am = ca + 1
	goto n
Y:
	aN = base.B2i32(uint32(aM) <= 17)
	goto Z
C:
	aP = l2
	goto D
H:
	cj = *(*int32)(unsafe.Add(a, uint32(B)+48))
	ao = cj + 1
	goto l
F:
	aS = base.B2i32(uint32(aR) <= 17)
	goto G
I:
	aW = 0
	m.StepsLeft = b - 1
	cn = Fn3021(m, l0, k, aW, aW)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto h
	}
	h = g
	goto a
g:
	a5 = 0
	m.StepsLeft = b - 1
	cE = Fn3021(m, l0, k, 1, a5)
	a = m.M
	b = m.StepsLeft
	if cE == a5 {
		h = g
		goto a
	}
	cF = 226
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a6 = G + 1
	if a6 < 0 {
		goto ab
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G == cI {
		goto ac
	}
	a7 = a6
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a7
	cL = 25498768
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if cM&1 != 0 {
		goto ae
	}
af:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(cO+G))) = uint8(cF)
	a8 = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	if 0 <= a8 {
		a9 = a8
		goto ag
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(cP+G)+1)))
	a9 = cQ + 2
ag:
	cR = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	as = cR + (cS - a9)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = as
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cT) < uint32(as) {
		goto ah
	}
ai:
	at = 1
o:
	if at == 0 {
		h = g
		goto a
	}
	goto h
b:
	if n == 0 {
		h = g
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = cD
	fs = *(*int64)(unsafe.Add(a, uint32(l0)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = fs
	goto g
p:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(cA)+74)) = uint8(cB)
	n = 0
	goto b
aj:
	m.StepsLeft = b - 1
	Fn10874(m, t, F)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn10874(m, s, E)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aY = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = ap
	if 16 <= C {
		goto al
	}
	a2 = C
am:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	a3 = t + 1
	if a3 < 0 {
		goto p
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if t == cw {
		goto an
	}
	F = a3
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = F
	if uint32(F) <= uint32(t) {
		goto aj
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if a4 == 0 {
		goto ap
	}
	cz = a2&15 | 96
	*(*uint8)(unsafe.Add(a, uint32(a4+t))) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	n = 1
	goto b
al:
	D = C
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aZ = s + 1
	if aZ < 0 {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if s == cs {
		goto ar
	}
	E = aZ
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = E
	if uint32(E) <= uint32(s) {
		goto ak
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if a0 == 0 {
		goto at
	}
	a1 = 127
	if uint32(a1) <= uint32(D) {
		goto au
	}
	aq = D
av:
	cv = aq | 128
	*(*uint8)(unsafe.Add(a, uint32(a0+s))) = uint8(cv)
	ar = D - aq
	if 15 < ar {
		D = ar
		goto aq
	}
	a2 = ar
	goto am
ar:
	m.StepsLeft = b - 1
	ct = Fn3002(m, aY, 1)
	a = m.M
	b = m.StepsLeft
	if ct != 0 {
		cu = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		E = cu + 1
		goto as
	}
	n = 0
	goto b
at:
	n = 0
	goto b
au:
	aq = a1
	goto av
an:
	m.StepsLeft = b - 1
	cx = Fn3002(m, aY, 1)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		cy = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		F = cy + 1
		goto ao
	}
	n = 0
	goto b
ap:
	n = 0
	goto b
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(cG)+74)) = uint8(cH)
	at = 0
	goto o
ac:
	m.StepsLeft = b - 1
	cJ = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		cK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		a7 = cK + 1
		goto ad
	}
	at = 0
	goto o
ae:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = cN + 1
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = as
	goto ai
q:
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c + 16
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bS == 1 {
		goto aw
	}
	bW = bS
ax:
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bW|eZ != 0 {
		goto r
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e1 = Fn2985(m, e0, eH)
	a = m.M
	b = m.StepsLeft
	if e1 != 0 {
		goto r
	}
	y = 0
d:
	h = y
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	bH = 16
	f = c + bH
	bI = c + 8
	ei = m.G0
	x = ei - bH
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bs
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if ej != 0 {
		goto ay
	}
az:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	if eq != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
O:
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(H)
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(H)
	cV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cV
	I = c + 16
	au = *(*int32)(unsafe.Add(a, uint32(I)+72))
	if au == H {
		goto s
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(au)+28)))
	if cW != 1 {
		goto s
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	cY = *(*int32)(unsafe.Add(a, uint32(au)+56))
	m.StepsLeft = b - 1
	cZ = Fn3010(m, cX, 213, cY)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		ba = H
		goto aC
	}
s:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+68)))
	if c0 == 0 {
		goto aD
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	c2 = Fn2984(m, c+28, c1, c+8)
	a = m.M
	b = m.StepsLeft
	ba = c2
aC:
	if ba == 0 {
		h = g
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	c4 = Fn2985(m, l0, c3)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		h = g
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if c5 == 0 {
		goto i
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if c6&1 != 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = av - bb
	if base.B2i32(0 < bb) == base.B2i32(J < av) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ay = 0
	m.StepsLeft = b - 1
	dj = Fn3021(m, l0, z, ay, ay)
	a = m.M
	b = m.StepsLeft
	if dj == ay {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if dk == 0 {
		goto aB
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = 0
	m.StepsLeft = b - 1
	dl = Fn2990(m, i, 154, c+52)
	a = m.M
	b = m.StepsLeft
	if dl == bj {
		aA = bj
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+20))
	az = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if az != -1 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(i)+176)) = p
	bl = p + 5
	if bl < 0 {
		goto aH
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)+300))
	dp = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(dp-p) <= 4 {
		goto aI
	}
	bn = bl
aJ:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bn
	ds = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dt = 151
	*(*uint8)(unsafe.Add(a, uint32(ds+p))) = uint8(dt)
	bo = *(*int32)(unsafe.Add(a, uint32(i)+184))
	du = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(du) < uint32(bo) {
		goto aK
	}
aL:
	dv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(dv+p)+1)) = do
	aB = 1
t:
	if aB != 0 {
		goto R
	}
	h = g
	goto a
c:
	if o == 0 {
		h = g
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = di
	ft = *(*int64)(unsafe.Add(a, uint32(l0)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = ft
	goto i
u:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(df)+74)) = uint8(dg)
	o = 0
	goto c
aM:
	m.StepsLeft = b - 1
	Fn10874(m, v, N)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn10874(m, u, L)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	bc = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = av
	if 16 <= J {
		goto aO
	}
	bg = J
aP:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bh = v + 1
	if bh < 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if v == db {
		goto aQ
	}
	N = bh
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = N
	if uint32(N) <= uint32(v) {
		goto aM
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if bi == 0 {
		goto aS
	}
	de = bg&15 | 96
	*(*uint8)(unsafe.Add(a, uint32(bi+v))) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	o = 1
	goto c
aO:
	K = J
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bd = u + 1
	if bd < 0 {
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if u == c7 {
		goto aU
	}
	L = bd
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = L
	if uint32(L) <= uint32(u) {
		goto aN
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if be == 0 {
		goto aW
	}
	bf = 127
	if uint32(bf) <= uint32(K) {
		goto aX
	}
	aw = K
aY:
	da = aw | 128
	*(*uint8)(unsafe.Add(a, uint32(be+u))) = uint8(da)
	ax = K - aw
	if 15 < ax {
		K = ax
		goto aT
	}
	bg = ax
	goto aP
aU:
	m.StepsLeft = b - 1
	c8 = Fn3002(m, bc, 1)
	a = m.M
	b = m.StepsLeft
	if c8 != 0 {
		c9 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		L = c9 + 1
		goto aV
	}
	o = 0
	goto c
aW:
	o = 0
	goto c
aX:
	aw = bf
	goto aY
aQ:
	m.StepsLeft = b - 1
	dc = Fn3002(m, bc, 1)
	a = m.M
	b = m.StepsLeft
	if dc != 0 {
		dd = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		N = dd + 1
		goto aR
	}
	o = 0
	goto c
aS:
	o = 0
	goto c
aZ:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aB = aA
	goto t
aF:
	bk = az + 5
	if bk < az {
		goto aZ
	}
	if p == bk {
		aA = 1
		goto j
	}
	goto aG
aH:
	dm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(dm)+74)) = uint8(dn)
	aB = 0
	goto t
aI:
	bm = 0
	m.StepsLeft = b - 1
	dq = Fn2959(m, i+12, 5)
	a = m.M
	b = m.StepsLeft
	if dq == bm {
		aA = bm
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bn = dr + 5
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = bo
	goto aL
Q:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if X == 0 {
		h = g
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	eb = Fn2985(m, l0, ea)
	a = m.M
	b = m.StepsLeft
	if eb == 0 {
		h = g
		goto a
	}
	bF = 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if ec == 0 {
		Y = bF
		goto k
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if ed&1 != 0 {
		Y = bF
		goto k
	}
	aG = 0
	m.StepsLeft = b - 1
	ee = Fn2988(m, l0, 6, aG)
	a = m.M
	b = m.StepsLeft
	if ee == aG {
		Y = aG
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = eg
	fu = *(*int64)(unsafe.Add(a, uint32(l0)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = fu
	Y = 1
k:
	if Y == 0 {
		h = g
		goto a
	}
	bG = 0
	m.StepsLeft = b - 1
	eh = Fn3021(m, l0, q, 1, bG)
	a = m.M
	b = m.StepsLeft
	if eh == bG {
		h = g
		goto a
	}
	goto q
U:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bw != 0 {
		goto a1
	}
a2:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+76))
	dR = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(dS)
	goto V
a1:
	R = *(*int32)(unsafe.Add(a, uint32(e)+84))
	dN = *(*int32)(unsafe.Add(a, uint32(R)+140))
	dO = *(*int32)(unsafe.Add(a, uint32(R)+144))
	*(*int32)(unsafe.Add(a, uint32(dN+dO<<2))) = bw
	dP = *(*int32)(unsafe.Add(a, uint32(R)+144))
	*(*int32)(unsafe.Add(a, uint32(R)+144)) = dP + 1
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 0
	goto a2
a3:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
W:
	S = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if S == -1 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = -1
	m.StepsLeft = b - 1
	dU = Fn2991(m, bx, w+12)
	a = m.M
	b = m.StepsLeft
	if dU == 0 {
		goto a5
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	by = T - S
	bz = 0
	if base.B2i32(by < T)^base.B2i32(bz < S) == bz {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = w + 16
	goto a0
v:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if aE == 0 {
		goto w
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+28)))
	if dW != 1 {
		goto w
	}
	bE = 0
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	dY = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	m.StepsLeft = b - 1
	dZ = Fn3010(m, dX, 213, dY)
	a = m.M
	b = m.StepsLeft
	if dZ == bE {
		X = bE
		goto e
	}
w:
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if d0 != 1 {
		goto x
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if d1 != 0 {
		goto a3
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = W + 424
	d2 = *(*int32)(unsafe.Add(a, uint32(W)+424))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = d2
	*(*int32)(unsafe.Add(a, uint32(W)+424)) = c + 92
	d3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+80))
	d5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(d5)
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = d4
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	if d6 == aF {
		goto x
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.StepsLeft = b - 1
	d9 = Fn2985(m, d7, d8)
	a = m.M
	b = m.StepsLeft
	if d9 == 0 {
		X = aF
		goto e
	}
x:
	X = 1
	goto e
a5:
	X = 0
	goto e
a6:
	dV = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	U = S
	bA = by
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = U + (dV + 1)
	aD = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA
	if aD == 0 {
		goto v
	}
	V = U + aD
	if base.B2i32(aD < 0) != base.B2i32(V < U) {
		goto a4
	}
	bC = T - V
	bD = 0
	if base.B2i32(bC < T)^base.B2i32(bD < V) == bD {
		U = V
		bA = bC
		goto a8
	}
	goto a7
a9:
	if af == 0 {
		h = g
		goto a
	}
	goto q
ay:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if bJ != 0 {
		goto ba
	}
bb:
	en = *(*int32)(unsafe.Add(a, uint32(f)+76))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+80))
	*(*int32)(unsafe.Add(a, uint32(en))) = eo
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(ep)
	goto az
ba:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+84))
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+140))
	el = *(*int32)(unsafe.Add(a, uint32(Z)+144))
	*(*int32)(unsafe.Add(a, uint32(ek+el<<2))) = bJ
	em = *(*int32)(unsafe.Add(a, uint32(Z)+144))
	*(*int32)(unsafe.Add(a, uint32(Z)+144)) = em + 1
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	goto bb
bc:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if aa == -1 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = -1
	m.StepsLeft = b - 1
	er = Fn2991(m, bK, x+12)
	a = m.M
	b = m.StepsLeft
	if er == 0 {
		goto be
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bL = ab - aa
	bM = 0
	if base.B2i32(bL < ab)^base.B2i32(bM < aa) == bM {
		goto bf
	}
bg:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = x + 16
	goto a9
y:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if aI == 0 {
		goto z
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+28)))
	if et != 1 {
		goto z
	}
	bR = 0
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	ev = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	m.StepsLeft = b - 1
	ew = Fn3010(m, eu, 213, ev)
	a = m.M
	b = m.StepsLeft
	if ew == bR {
		af = bR
		goto f
	}
z:
	ex = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ex != 1 {
		goto A
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(f)+92)))
	if ey != 0 {
		goto bc
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = ae + 424
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+424))
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = ez
	*(*int32)(unsafe.Add(a, uint32(ae)+424)) = c + 92
	eA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+80))
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(eC)
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = eB
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+4)))
	if eD == aJ {
		goto A
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	eF = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.StepsLeft = b - 1
	eG = Fn2985(m, eE, eF)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		af = aJ
		goto f
	}
A:
	af = 1
	goto f
be:
	af = 0
	goto f
bf:
	es = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	ac = aa
	bN = bL
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = ac + (es + 1)
	aH = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	if aH == 0 {
		goto y
	}
	ad = ac + aH
	if base.B2i32(aH < 0) != base.B2i32(ad < ac) {
		goto bd
	}
	bP = ab - ad
	bQ = 0
	if base.B2i32(bP < ab)^base.B2i32(bQ < ad) == bQ {
		ac = ad
		bN = bP
		goto bh
	}
	goto bg
r:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	if e2 != 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if eI != 0 {
		goto bj
	}
bk:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bU = aK + 1
	if bU < 0 {
		goto bl
	}
	eR = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aK == eR {
		goto bm
	}
	bV = bU
bn:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bV
	eU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eV = 226
	*(*uint8)(unsafe.Add(a, uint32(eU+aK))) = uint8(eV)
	eW = *(*int32)(unsafe.Add(a, uint32(j)+184))
	aL = eW - 1
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = aL
	eX = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(eX) < uint32(aL) {
		goto bo
	}
bp:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bW = eY
	goto ax
bj:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if bT != 0 {
		goto bq
	}
br:
	eM = *(*int32)(unsafe.Add(a, uint32(d)+76))
	eN = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(eO)
	goto bk
bq:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+84))
	eJ = *(*int32)(unsafe.Add(a, uint32(ag)+140))
	eK = *(*int32)(unsafe.Add(a, uint32(ag)+144))
	*(*int32)(unsafe.Add(a, uint32(eJ+eK<<2))) = bT
	eL = *(*int32)(unsafe.Add(a, uint32(ag)+144))
	*(*int32)(unsafe.Add(a, uint32(ag)+144)) = eL + 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	goto br
bl:
	eP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(eP)+74)) = uint8(eQ)
	y = 0
	goto d
bm:
	m.StepsLeft = b - 1
	eS = Fn11124(m, j+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if eS == 0 {
		y = 0
		goto d
	}
	eT = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bV = eT + 1
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = aL
	goto bp
bi:
	bX = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	e4 = Fn2989(m, c+28, e3, 153, 5)
	a = m.M
	b = m.StepsLeft
	if e4 == bX {
		y = bX
		goto d
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	if e5 != 0 {
		goto bs
	}
bt:
	y = 1
	goto d
bs:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bY != 0 {
		goto bu
	}
bv:
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	fd = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(fd)
	goto bt
bu:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+48))
	e6 = *(*int32)(unsafe.Add(a, uint32(ah)+140))
	e7 = *(*int32)(unsafe.Add(a, uint32(ah)+144))
	*(*int32)(unsafe.Add(a, uint32(e6+e7<<2))) = bY
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)+144))
	*(*int32)(unsafe.Add(a, uint32(ah)+144)) = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	goto bv
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if bZ != 0 {
		goto bw
	}
bx:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	goto L
bw:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ff = *(*int32)(unsafe.Add(a, uint32(ai)+140))
	fg = *(*int32)(unsafe.Add(a, uint32(ai)+144))
	*(*int32)(unsafe.Add(a, uint32(ff+fg<<2))) = bZ
	fh = *(*int32)(unsafe.Add(a, uint32(ai)+144))
	*(*int32)(unsafe.Add(a, uint32(ai)+144)) = fh + 1
	goto bx
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if b0 != 0 {
		goto by
	}
bz:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fr
	goto N
by:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fl = *(*int32)(unsafe.Add(a, uint32(aj)+140))
	fm = *(*int32)(unsafe.Add(a, uint32(aj)+144))
	*(*int32)(unsafe.Add(a, uint32(fl+fm<<2))) = b0
	fn = *(*int32)(unsafe.Add(a, uint32(aj)+144))
	*(*int32)(unsafe.Add(a, uint32(aj)+144)) = fn + 1
	goto bz
}
func Fn3065(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cp, f, h, l, r, cq, cr, cs, ct, cu, aW, cv, cw, cx, X, cy int32
	var Y, aX, cz, cA, cB, cC, cD, aY, cE, cF, cG, Z, cH, aa, aZ, cI int32
	var cJ, cK, cL, cM, a0, cN, a1, cO, cP, cQ, ab, cR, cS, cT, cU, cV int32
	var cW, a2, cX, cY, a3, cZ, c, ac, a4, c0, c1, c2, c3, c4, a5, c5 int32
	var c6, c7, ad, c8, g, c9, ae, da, db, a6, s, dc, dd, de, df, dg int32
	var dh, a7, a8, di, dj, n, dk, a9, dl, dm, dn, do, dp, dq, t, af int32
	var ba, dr, ds, dt, du, dv, bb, dw, dx, dy, ag, dz, ah, bc, dA, dB int32
	var dC, dD, dE, bd, dF, dG, dH, ai, dI, aj, be, dJ, dK, dL, dM, dN int32
	var bf, dO, dP, dQ, ak, dR, al, bg, dS, dT, dU, dV, dW, bh, dX, bi int32
	var dY, dZ, d0, am, d1, an, bj, d2, d3, d4, d5, d6, bk, d7, d8, bl int32
	var d9, ea, o, ao, u, bm, eb, ec, ed, ee, ef, bn, ap, eg, eh, ei int32
	var aq, bo, ej, ar, v, ek, el, as, em, at, au, bp, en, eo, ep, eq int32
	var er, bq, es, et, br, eu, av, bs, ev, ew, ex, ey, ez, bt, eA, eB int32
	var eC, aw, eD, eE, eF, w, bu, eG, eH, eI, eJ, eK, bv, eL, eM, eN int32
	var eO, bw, eP, eQ, bx, eR, eS, ax, eT, ay, e, by, eU, p, eV, eW int32
	var bz, x, eX, eY, eZ, e0, e1, e2, e3, e4, az, y, e5, z, bA, bB int32
	var e6, A, bC, bD, aA, B, bE, bF, e7, bG, e8, bH, e9, fa, C, fb int32
	var fc, fd, fe, D, ff, E, bI, fg, fh, fi, fj, fk, bJ, fl, fm, fn int32
	var fo, bK, fp, fq, bL, fr, fs, aB, ft, aC, fu, F, bM, fv, fw, fx int32
	var fy, fz, bN, fA, fB, fC, fD, bO, fE, fF, bP, fG, fH, aD, fI, aE int32
	var fJ, G, bQ, fK, fL, fM, fN, fO, bR, fP, fQ, fR, fS, bS, fT, fU int32
	var bT, fV, fW, aF, fX, aG, fY, q, aH, H, bU, fZ, f0, f1, f2, f3 int32
	var bV, aI, f4, f5, f6, aJ, bW, f7, aK, I, f8, f9, aL, ga, aM, gb int32
	var aN, bX, gc, gd, ge, gf, gg, bY, gh, bZ, gi, b0, gj, aO, i, gk int32
	var k, gl, gm, b1, J, gn, gp, gq, gr, gs, gt, K, b2, gu, L, b3 int32
	var b4, gv, N, b5, b6, aP, O, b7, b8, P, b9, aQ, Q, ca, cb, gw int32
	var R, cc, cd, aR, S, ce, cf, T, gx, U, cg, gy, gz, gA, gB, gC int32
	var ch, gD, gE, gF, gG, ci, gH, gI, cj, gJ, gK, aS, gL, aT, gM, gN int32
	var V, ck, gO, gP, gQ, gR, gS, cl, gT, gU, gV, gW, cm, gX, gY, cn int32
	var gZ, g0, aU, g1, aV, d, g2, co, W, g3, g4, g5, g6, g7, j int32
	_, _, _, _, _, _ = eL, fl, fA, fP, gD, gT
	cp = m.G0
	f = cp - 48
	m.G0 = f
	h = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = l + 1
	if l1 != 2 {
		goto x
	}
	if r < 0 {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == cU {
		goto z
	}
	a2 = r
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a2
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cY = 231
	*(*uint8)(unsafe.Add(a, uint32(cX+l))) = uint8(cY)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(a3) <= uint32(cZ) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = a3
e:
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a4 = ac + 1
	if a4 < c {
		goto B
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ac == c2 {
		goto C
	}
	a5 = a4
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a5
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c6 = 52
	*(*uint8)(unsafe.Add(a, uint32(c5+ac))) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ad = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ad
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(c8) < uint32(ad) {
		goto E
	}
F:
	g = f + 8
	c9 = m.G0
	ae = c9 - 16
	m.G0 = ae
	da = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if da != 0 {
		goto j
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if db == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if a6 != 0 {
		goto G
	}
H:
	df = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(dh)
j:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	di = Fn2990(m, a8, 154, f+12)
	a = m.M
	b = m.StepsLeft
	if di == 0 {
		t = a7
		goto f
	}
	m.StepsLeft = b - 1
	dj = Fn2991(m, a8, ae+12)
	a = m.M
	b = m.StepsLeft
	if dj == 0 {
		t = a7
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	dk = *(*int32)(unsafe.Add(a, uint32(n)+184))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dk
	a9 = 1
	dl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if dl != 0 {
		t = a9
		goto f
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if dm != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n + 424
	dn = *(*int32)(unsafe.Add(a, uint32(n)+424))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = dn
	*(*int32)(unsafe.Add(a, uint32(n)+424)) = f + 28
	do = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+80))
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(dq)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = dp
	t = a9
f:
	m.G0 = ae + 16
	if t == 0 {
		d = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = af + 1
	if ba < 0 {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if af == dt {
		goto K
	}
	bb = ba
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bb
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dx = 226
	*(*uint8)(unsafe.Add(a, uint32(dw+af))) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ag = dy - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ag
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dz) < uint32(ag) {
		goto M
	}
N:
	if l1 == 2 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = ah + 1
	if bc < 0 {
		goto O
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah == dC {
		goto P
	}
	bd = bc
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bd
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dG = 228
	*(*uint8)(unsafe.Add(a, uint32(dF+ah))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ai = dH + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ai
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dI) < uint32(ai) {
		goto R
	}
S:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	be = aj + 2
	if be < 0 {
		goto T
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(dL-aj) <= 1 {
		goto U
	}
	bf = be
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bf
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dP = 269
	*(*uint16)(unsafe.Add(a, uint32(dO+aj))) = uint16(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ak = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ak
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dR) < uint32(ak) {
		goto W
	}
X:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bg = al + 1
	if bg < 0 {
		goto Y
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if al == dU {
		goto Z
	}
	bh = bg
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bh
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = dX + bi
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dZ = 77
	*(*uint8)(unsafe.Add(a, uint32(dY+al))) = uint8(dZ)
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	am = d0 - bi
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = am
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(am) <= uint32(d1) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = am
k:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bj = an + 1
	if bj < 0 {
		goto ab
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if an == d4 {
		goto ac
	}
	bk = bj
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bk
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d8 = 231
	*(*uint8)(unsafe.Add(a, uint32(d7+an))) = uint8(d8)
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(d9) < uint32(bl) {
		goto ae
	}
af:
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if ea == 1 {
		goto ag
	}
	o = 119
ah:
	ao = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bm = u + 3
	if bm < ao {
		goto ai
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(ed-u) <= 2 {
		goto aj
	}
	bn = bm
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bn
	ap = o << 3
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[17]))))
	if eg&1 != 0 {
		goto al
	}
am:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = ei + u
	*(*uint8)(unsafe.Add(a, uint32(aq)+2)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(aq)+1)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(o)
	bo = int32(*(*int8)(unsafe.Add(a, uint32(ap)+uint32(_consts[18]))))
	if 0 <= bo {
		v = bo
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ej+u)+1)))
	if 3 <= uint32(o-131) {
		goto an
	}
	v = ar + 3
g:
	ek = int32(*(*int8)(unsafe.Add(a, uint32(ap)+uint32(_consts[19]))))
	el = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	as = ek + (el - v)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = as
	em = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(em) < uint32(as) {
		goto ao
	}
ap:
	at = 1
l:
	if at == 0 {
		d = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bp = au + 2
	if bp < 0 {
		goto aq
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(ep-au) <= 1 {
		goto ar
	}
	bq = bp
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bq
	es = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	et = 870
	*(*uint16)(unsafe.Add(a, uint32(es+au))) = uint16(et)
	br = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(eu) < uint32(br) {
		goto at
	}
au:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bs = av + 1
	if bs < 0 {
		goto av
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if av == ex {
		goto aw
	}
	bt = bs
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eB = 228
	*(*uint8)(unsafe.Add(a, uint32(eA+av))) = uint8(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aw = eC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aw
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(eD) < uint32(aw) {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	eE = Fn3011(m, l0, 76, 536871223)
	a = m.M
	b = m.StepsLeft
	if eE == 0 {
		d = c
		goto a
	}
	eF = 104
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bu = w + 1
	if bu < 0 {
		goto aA
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == eI {
		goto aB
	}
	bv = bu
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bv
	eL = 25497792
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if eM&1 != 0 {
		goto aD
	}
aE:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(eO+w))) = uint8(eF)
	bw = int32(*(*int8)(unsafe.Add(a, _consts[21])))
	if 0 <= bw {
		bx = bw
		goto aF
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(eP+w)+1)))
	bx = eQ + 2
aF:
	eR = int32(*(*int8)(unsafe.Add(a, _consts[22])))
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ax = eR + (eS - bx)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ax
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(eT) < uint32(ax) {
		goto aG
	}
aH:
	ay = 1
m:
	if ay == 0 {
		d = c
		goto a
	}
	e = f + 8
	by = 0
	eU = m.G0
	p = eU - 16
	m.G0 = p
	eV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if eV != 0 {
		goto n
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if eW == 0 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if bz != 0 {
		goto aI
	}
aJ:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(e2)
n:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	e4 = Fn2990(m, e3, 153, f+16)
	a = m.M
	b = m.StepsLeft
	if e4 == 0 {
		D = by
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y != -1 {
		goto aK
	}
	bG = az
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -1
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bG)+184)) = e8
	bH = 1
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if e9 != 0 {
		D = bH
		goto h
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if fa != 0 {
		goto aM
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C + 424
	fb = *(*int32)(unsafe.Add(a, uint32(C)+424))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fb
	*(*int32)(unsafe.Add(a, uint32(C)+424)) = f + 28
	fc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+80))
	fe = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = fd
	D = bH
h:
	m.G0 = p + 16
	if D == 0 {
		d = c
		goto a
	}
	if l1 == 2 {
		goto aN
	}
aO:
	fJ = 231
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bQ = G + 1
	if bQ < 0 {
		goto aP
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G == fM {
		goto aQ
	}
	bR = bQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bR
	fP = 25498808
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if fQ&1 != 0 {
		goto aS
	}
aT:
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(fS+G))) = uint8(fJ)
	bS = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	if 0 <= bS {
		bT = bS
		goto aU
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT+G)+1)))
	bT = fU + 2
aU:
	fV = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aF = fV + (fW - bT)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aF
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fX) < uint32(aF) {
		goto aV
	}
aW:
	aG = 1
o:
	if aG == 0 {
		d = c
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if fY == 1 {
		goto aX
	}
	q = 119
aY:
	aH = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bU = H + 3
	if bU < aH {
		goto aZ
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(f1-H) <= 2 {
		goto a0
	}
	bV = bU
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bV
	aI = q << 3
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[17]))))
	if f4&1 != 0 {
		goto a2
	}
a3:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = f6 + H
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(aJ)+1)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(q)
	bW = int32(*(*int8)(unsafe.Add(a, uint32(aI)+uint32(_consts[18]))))
	if 0 <= bW {
		I = bW
		goto i
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(f7+H)+1)))
	if 3 <= uint32(q-131) {
		goto a4
	}
	I = aK + 3
i:
	f8 = int32(*(*int8)(unsafe.Add(a, uint32(aI)+uint32(_consts[19]))))
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aL = f8 + (f9 - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aL
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ga) < uint32(aL) {
		goto a5
	}
a6:
	aM = 1
p:
	if aM == 0 {
		d = c
		goto a
	}
	gb = 4
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bX = aN + 2
	if bX < 0 {
		goto a7
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(ge-aN) <= 1 {
		goto a8
	}
	bY = bX
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bY
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bZ = gh + aN
	*(*uint8)(unsafe.Add(a, uint32(bZ)+1)) = uint8(gb)
	gi = 102
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(gi)
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(gj) < uint32(b0) {
		goto ba
	}
bb:
	aO = 1
q:
	if aO == 0 {
		d = c
		goto a
	}
	i = f + 8
	gk = m.G0
	k = gk - 16
	m.G0 = k
	gl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if gl != 0 {
		goto r
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+36)))
	if gm == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if b1 != 0 {
		goto bc
	}
bd:
	gr = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gs = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs
	gt = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(gt)
r:
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if K == -1 {
		goto s
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = -1
	m.StepsLeft = b - 1
	gu = Fn2991(m, b2, k+8)
	a = m.M
	b = m.StepsLeft
	if gu == 0 {
		goto be
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b3 = L - K
	b4 = 0
	if base.B2i32(b3 < L)^base.B2i32(b4 < K) == b4 {
		goto bf
	}
c:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 48
	m.StepsLeft = b
	return j
x:
	if r < 0 {
		goto bg
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == cs {
		goto bh
	}
	aW = r
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aW
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cw = 228
	*(*uint8)(unsafe.Add(a, uint32(cv+l))) = uint8(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	X = cx + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = X
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cy) < uint32(X) {
		goto bj
	}
bk:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aX = Y + 2
	if aX < 0 {
		goto bl
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(cB-Y) <= 1 {
		goto bm
	}
	aY = aX
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aY
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cF = 2829
	*(*uint16)(unsafe.Add(a, uint32(cE+Y))) = uint16(cF)
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Z = cG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = Z
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cH) < uint32(Z) {
		goto bo
	}
bp:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aZ = aa + 1
	if aZ < 0 {
		goto bq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa == cK {
		goto br
	}
	a0 = aZ
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a0
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = cN + a1
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cP = 77
	*(*uint8)(unsafe.Add(a, uint32(cO+aa))) = uint8(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ab = cQ - a1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ab
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ab) <= uint32(cR) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ab
	goto e
bg:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+74)) = uint8(cr)
	j = 0
	goto b
bh:
	m.StepsLeft = b - 1
	ct = Fn11124(m, h, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ct != 0 {
		cu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aW = cu + 1
		goto bi
	}
	j = 0
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = X
	goto bk
bl:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(cz)+74)) = uint8(cA)
	j = 0
	goto b
bm:
	m.StepsLeft = b - 1
	cC = Fn11124(m, h, 2, 128)
	a = m.M
	b = m.StepsLeft
	if cC != 0 {
		cD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		aY = cD + 2
		goto bn
	}
	j = 0
	goto b
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = Z
	goto bp
bq:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(cI)+74)) = uint8(cJ)
	j = 0
	goto b
br:
	m.StepsLeft = b - 1
	cL = Fn11124(m, h, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cL != 0 {
		cM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		a0 = cM + 1
		goto bs
	}
	j = 0
	goto b
y:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(cS)+74)) = uint8(cT)
	j = 0
	goto b
z:
	m.StepsLeft = b - 1
	cV = Fn11124(m, h, 1, 128)
	a = m.M
	b = m.StepsLeft
	if cV != 0 {
		cW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		a2 = cW + 1
		goto A
	}
	j = 0
	goto b
a:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if g2 == 0 {
		j = d
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if co != 0 {
		goto bt
	}
bu:
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g7
	j = d
	goto b
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c0)+74)) = uint8(c1)
	d = c
	goto a
C:
	m.StepsLeft = b - 1
	c3 = Fn11124(m, h, 1, 128)
	a = m.M
	b = m.StepsLeft
	if c3 == 0 {
		d = c
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a5 = c4 + 1
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ad
	goto F
G:
	s = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+140))
	dd = *(*int32)(unsafe.Add(a, uint32(s)+144))
	*(*int32)(unsafe.Add(a, uint32(dc+dd<<2))) = a6
	de = *(*int32)(unsafe.Add(a, uint32(s)+144))
	*(*int32)(unsafe.Add(a, uint32(s)+144)) = de + 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(dr)+74)) = uint8(ds)
	d = c
	goto a
K:
	m.StepsLeft = b - 1
	du = Fn11124(m, h, 1, 128)
	a = m.M
	b = m.StepsLeft
	if du == 0 {
		d = c
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bb = dv + 1
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ag
	goto N
O:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(dA)+74)) = uint8(dB)
	d = c
	goto a
P:
	m.StepsLeft = b - 1
	dD = Fn11124(m, h, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		d = c
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bd = dE + 1
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ai
	goto S
T:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(dJ)+74)) = uint8(dK)
	d = c
	goto a
U:
	m.StepsLeft = b - 1
	dM = Fn11124(m, h, 2, 128)
	a = m.M
	b = m.StepsLeft
	if dM == 0 {
		d = c
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bf = dN + 2
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ak
	goto X
Y:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(dS)+74)) = uint8(dT)
	d = c
	goto a
Z:
	m.StepsLeft = b - 1
	dV = Fn11124(m, h, 1, 128)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		d = c
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bh = dW + 1
	goto aa
ab:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d3 = 1
	*(*uint8)(unsafe.Add(a, uint32(d2)+74)) = uint8(d3)
	d = c
	goto a
ac:
	m.StepsLeft = b - 1
	d5 = Fn11124(m, h, 1, 128)
	a = m.M
	b = m.StepsLeft
	if d5 == 0 {
		d = c
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bk = d6 + 1
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bl
	goto af
ag:
	o = 120
	goto ah
ai:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ec = 1
	*(*uint8)(unsafe.Add(a, uint32(eb)+74)) = uint8(ec)
	at = 0
	goto l
aj:
	m.StepsLeft = b - 1
	ee = Fn2959(m, l0+12, 3)
	a = m.M
	b = m.StepsLeft
	if ee != 0 {
		ef = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bn = ef + 3
		goto ak
	}
	at = 0
	goto l
al:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = eh + 1
	goto am
an:
	if o == 227 {
		v = ar
		goto g
	}
	v = ar + 2
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = as
	goto ap
aq:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(en)+74)) = uint8(eo)
	d = c
	goto a
ar:
	m.StepsLeft = b - 1
	eq = Fn11124(m, h, 2, 128)
	a = m.M
	b = m.StepsLeft
	if eq == 0 {
		d = c
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bq = er + 2
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = br
	goto au
av:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(ev)+74)) = uint8(ew)
	d = c
	goto a
aw:
	m.StepsLeft = b - 1
	ey = Fn11124(m, h, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ey == 0 {
		d = c
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bt = ez + 1
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aw
	goto az
aA:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eH = 1
	*(*uint8)(unsafe.Add(a, uint32(eG)+74)) = uint8(eH)
	ay = 0
	goto m
aB:
	m.StepsLeft = b - 1
	eJ = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if eJ != 0 {
		eK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bv = eK + 1
		goto aC
	}
	ay = 0
	goto m
aD:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = eN + 1
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ax
	goto aH
aI:
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+140))
	eY = *(*int32)(unsafe.Add(a, uint32(x)+144))
	*(*int32)(unsafe.Add(a, uint32(eX+eY<<2))) = bz
	eZ = *(*int32)(unsafe.Add(a, uint32(x)+144))
	*(*int32)(unsafe.Add(a, uint32(x)+144)) = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto aJ
aM:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = -1
	m.StepsLeft = b - 1
	e5 = Fn2991(m, az, p+12)
	a = m.M
	b = m.StepsLeft
	if e5 == 0 {
		D = by
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bA = z - y
	bB = 0
	if base.B2i32(bA < z)^base.B2i32(bB < y) == bB {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
by:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = e7
	goto aL
bw:
	e6 = *(*int32)(unsafe.Add(a, uint32(az)+16))
	A = y
	bC = bA
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = A + (e6 + 1)
	aA = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	if aA == 0 {
		goto by
	}
	B = A + aA
	if base.B2i32(aA < 0) != base.B2i32(B < A) {
		goto bv
	}
	bE = z - B
	bF = 0
	if base.B2i32(bE < z)^base.B2i32(bF < B) == bF {
		A = B
		bC = bE
		goto bz
	}
	goto bx
aN:
	ff = 231
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bI = E + 1
	if bI < 0 {
		goto bA
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == fi {
		goto bB
	}
	bJ = bI
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bJ
	fl = 25498808
	fm = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if fm&1 != 0 {
		goto bD
	}
bE:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(fo+E))) = uint8(ff)
	bK = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	if 0 <= bK {
		bL = bK
		goto bF
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(fp+E)+1)))
	bL = fq + 2
bF:
	fr = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aB = fr + (fs - bL)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aB
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ft) < uint32(aB) {
		goto bG
	}
bH:
	aC = 1
t:
	if aC == 0 {
		d = c
		goto a
	}
	fu = 226
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bM = F + 1
	if bM < 0 {
		goto bI
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F == fx {
		goto bJ
	}
	bN = bM
bK:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bN
	fA = 25498768
	fB = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if fB&1 != 0 {
		goto bL
	}
bM:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(fD+F))) = uint8(fu)
	bO = int32(*(*int8)(unsafe.Add(a, _consts[15])))
	if 0 <= bO {
		bP = bO
		goto bN
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(fE+F)+1)))
	bP = fF + 2
bN:
	fG = int32(*(*int8)(unsafe.Add(a, _consts[16])))
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aD = fG + (fH - bP)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aD
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fI) < uint32(aD) {
		goto bO
	}
bP:
	aE = 1
u:
	if aE == 0 {
		d = c
		goto a
	}
	goto aO
bA:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fh = 1
	*(*uint8)(unsafe.Add(a, uint32(fg)+74)) = uint8(fh)
	aC = 0
	goto t
bB:
	m.StepsLeft = b - 1
	fj = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if fj != 0 {
		fk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bJ = fk + 1
		goto bC
	}
	aC = 0
	goto t
bD:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = fn + 1
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aB
	goto bH
bI:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(fv)+74)) = uint8(fw)
	aE = 0
	goto u
bJ:
	m.StepsLeft = b - 1
	fy = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if fy != 0 {
		fz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bN = fz + 1
		goto bK
	}
	aE = 0
	goto u
bL:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = fC + 1
	goto bM
bO:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aD
	goto bP
aP:
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fL = 1
	*(*uint8)(unsafe.Add(a, uint32(fK)+74)) = uint8(fL)
	aG = 0
	goto o
aQ:
	m.StepsLeft = b - 1
	fN = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if fN != 0 {
		fO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bR = fO + 1
		goto aR
	}
	aG = 0
	goto o
aS:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = fR + 1
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aF
	goto aW
aX:
	q = 120
	goto aY
aZ:
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f0 = 1
	*(*uint8)(unsafe.Add(a, uint32(fZ)+74)) = uint8(f0)
	aM = 0
	goto p
a0:
	m.StepsLeft = b - 1
	f2 = Fn2959(m, l0+12, 3)
	a = m.M
	b = m.StepsLeft
	if f2 != 0 {
		f3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bV = f3 + 3
		goto a1
	}
	aM = 0
	goto p
a2:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = f5 + 1
	goto a3
a4:
	if q == 227 {
		I = aK
		goto i
	}
	I = aK + 2
	goto i
a5:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aL
	goto a6
a7:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(gc)+74)) = uint8(gd)
	aO = 0
	goto q
a8:
	m.StepsLeft = b - 1
	gf = Fn2959(m, l0+12, 2)
	a = m.M
	b = m.StepsLeft
	if gf != 0 {
		gg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bY = gg + 2
		goto a9
	}
	aO = 0
	goto q
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = b0
	goto bb
bQ:
	if T == 0 {
		d = c
		goto a
	}
	gx = 228
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cg = U + 1
	if cg < 0 {
		goto bR
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if U == gA {
		goto bS
	}
	ch = cg
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ch
	gD = 25498784
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if gE&1 != 0 {
		goto bU
	}
bV:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(gG+U))) = uint8(gx)
	ci = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	if 0 <= ci {
		cj = ci
		goto bW
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(gH+U)+1)))
	cj = gI + 2
bW:
	gJ = int32(*(*int8)(unsafe.Add(a, _consts[28])))
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aS = gJ + (gK - cj)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aS
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(gL) < uint32(aS) {
		goto bX
	}
bY:
	aT = 1
v:
	if aT == 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	gM = Fn3011(m, l0, 76, 536871223)
	a = m.M
	b = m.StepsLeft
	if gM == 0 {
		d = c
		goto a
	}
	gN = 231
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ck = V + 1
	if ck < 0 {
		goto bZ
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if V == gQ {
		goto b0
	}
	cl = ck
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cl
	gT = 25498808
	gU = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if gU&1 != 0 {
		goto b2
	}
b3:
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(gW+V))) = uint8(gN)
	cm = int32(*(*int8)(unsafe.Add(a, _consts[24])))
	if 0 <= cm {
		cn = cm
		goto b4
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(gX+V)+1)))
	cn = gY + 2
b4:
	gZ = int32(*(*int8)(unsafe.Add(a, _consts[25])))
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aU = gZ + (g0 - cn)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aU
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(g1) < uint32(aU) {
		goto b5
	}
b6:
	aV = 1
w:
	d = aV
	goto a
bc:
	J = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gn = *(*int32)(unsafe.Add(a, uint32(J)+140))
	gp = *(*int32)(unsafe.Add(a, uint32(J)+144))
	*(*int32)(unsafe.Add(a, uint32(gn+gp<<2))) = b1
	gq = *(*int32)(unsafe.Add(a, uint32(J)+144))
	*(*int32)(unsafe.Add(a, uint32(J)+144)) = gq + 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	goto bd
d:
	m.G0 = k + 16
	goto bQ
s:
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if P == -1 {
		goto b7
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = -1
	m.StepsLeft = b - 1
	aQ = Fn2991(m, b9, k+12)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		T = aQ
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ca = Q - P
	cb = 0
	if base.B2i32(ca < Q)^base.B2i32(cb < P) == cb {
		goto b8
	}
b9:
	goto c
be:
	T = 0
	goto d
bf:
	gv = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	N = K
	b5 = b3
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = N + (gv + 1)
	aP = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5
	if aP == 0 {
		goto s
	}
	O = N + aP
	if base.B2i32(aP < 0) != base.B2i32(O < N) {
		goto c
	}
	b7 = L - O
	b8 = 0
	if base.B2i32(b7 < L)^base.B2i32(b8 < O) == b8 {
		N = O
		b5 = b7
		goto ca
	}
	goto c
b7:
	T = 1
	goto d
b8:
	gw = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	R = P
	cc = ca
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = R + (gw + 1)
	aR = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc
	if aR == 0 {
		T = aQ
		goto d
	}
	S = R + aR
	if base.B2i32(aR < 0) != base.B2i32(S < R) {
		goto c
	}
	ce = Q - S
	cf = 0
	if base.B2i32(ce < Q)^base.B2i32(cf < S) == cf {
		R = S
		cc = ce
		goto cb
	}
	goto b9
bR:
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(gy)+74)) = uint8(gz)
	aT = 0
	goto v
bS:
	m.StepsLeft = b - 1
	gB = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if gB != 0 {
		gC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ch = gC + 1
		goto bT
	}
	aT = 0
	goto v
bU:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = gF + 1
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aS
	goto bY
bZ:
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gP = 1
	*(*uint8)(unsafe.Add(a, uint32(gO)+74)) = uint8(gP)
	aV = 0
	goto w
b0:
	m.StepsLeft = b - 1
	gR = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if gR != 0 {
		gS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		cl = gS + 1
		goto b1
	}
	aV = 0
	goto w
b2:
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = gV + 1
	goto b3
b5:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aU
	goto b6
bt:
	W = *(*int32)(unsafe.Add(a, uint32(f)+36))
	g3 = *(*int32)(unsafe.Add(a, uint32(W)+140))
	g4 = *(*int32)(unsafe.Add(a, uint32(W)+144))
	*(*int32)(unsafe.Add(a, uint32(g3+g4<<2))) = co
	g5 = *(*int32)(unsafe.Add(a, uint32(W)+144))
	*(*int32)(unsafe.Add(a, uint32(W)+144)) = g5 + 1
	goto bu
}
func Fn3211(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, Y, Z, be, aa, A, q, o, B, ab, f, r, ac, ad, b, g int32
	var ae, h, af, ag, ah, ai, aj, ak, i, C, al, am, an, e, s, ao int32
	var ap, aq, ar, D, as, E, at, F, au, av, aw, G, ax, ay, az, H int32
	var aA, I, J, aB, bf, aC, j, bg, bh, bi, bj, bk, bl, bm, bn, aD int32
	var aE, aF, aG, bo, aH, aI, v, aJ, aK, aL, w, K, aM, L, N, aN int32
	var aO, O, aP, aQ, aR, P, aS, Q, R, S, bp, aT, aU, n, bq, aV int32
	var aW, k, br, aX, t, aY, T, aZ, x, a0, y, U, a1, a2, V, bs int32
	var a3, a4, a5, a6, W, z, X, bt, a7, a8, a9, ba, bb, l int32
	var bc, bd, c, p, bu, bv, bw int64
	u = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aa = base.I32_wrap_i64(bc) & 255
	A = 32 - aa
	q = int32(1) << (uint(A) % 32)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		goto e
	}
	B = u
f:
	if uint32(int32(uint32(B*3)>>2)) <= uint32(Z+be) {
		goto g
	}
	aH = A
	aI = aa
	v = o
	aJ = q
h:
	aK = -2
	aL = Y * -480352335
	if uint32(aL) <= 1 {
		goto i
	}
	w = aL & aK
j:
	K = int32(uint32(w) >> (uint(aI) % 32))
	aM = 2
	L = v + K<<(uint(aM)%32)
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(N) < uint32(aM) {
		goto k
	}
	aO = -1
	O = 1
	aP = K
	aQ = L
	aR = N
l:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR | P
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = (O + aP) & int32(int64(aO<<(uint(aH)%32))^int64(aO))
	R = aS + Q<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(P) < uint32(S) {
		O = O + P
		aP = Q
		aQ = R
		aR = S
		goto l
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aT = R
	aU = S
	n = aS + int32(1)<<(uint(32-bp)%32)<<2 + Q*48
m:
	if aU == 1 {
		goto n
	}
	aW = w
o:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aW
	k = 0
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = k
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 27
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aX = br + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aX
	if aX == k {
		l = k
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = -2
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = T * -480352335
	if uint32(aZ) <= 1 {
		goto p
	}
	x = aZ & aY
q:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	y = int32(uint32(x) >> (uint(a0) % 32))
	U = *(*int32)(unsafe.Add(a, uint32(t+y<<2)))
	if U == 0 {
		l = k
		goto a
	}
	a1 = 32 - a0
	if t != 0 {
		goto r
	}
	a2 = 0
s:
	V = t + a2<<2
	if x == U&-2 {
		goto t
	}
u:
	a3 = -1
	a4 = int32(int64(a3<<(uint(a1)%32)) ^ int64(a3))
	a5 = a4 & (y + 1)
	a6 = *(*int32)(unsafe.Add(a, uint32(t+a5<<2)))
	if a6 == 0 {
		l = k
		goto a
	}
	W = 2
	z = a5
	X = a6
v:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if x == X&-2 {
		goto w
	}
x:
	a7 = (W + z) & a4
	a8 = *(*int32)(unsafe.Add(a, uint32(t+a7<<2)))
	if a8 != 0 {
		W = W + 1
		z = a7
		X = a8
		goto v
	}
	l = k
a:
	m.StepsLeft = d
	return l
e:
	B = q
	goto f
g:
	ab = 2
	if uint32(Z) < uint32(int32(uint32(B)>>(uint(ab)%32))) {
		goto y
	}
	f = q
z:
	if 1073741824 < uint32(f) {
		l = u
		goto a
	}
	bd = base.I64_extend_i32_u(f) * 52
	if base.I32_wrap_i64(int64(uint64(bd)>>32)) != 0 {
		l = u
		goto a
	}
	m.StepsLeft = d - 1
	r = Fn1061(m, base.I32_wrap_i64(bd))
	a = m.M
	d = m.StepsLeft
	if r == 0 {
		l = u
		goto a
	}
	if f == 0 {
		goto c
	}
	ac = f & 7
	ad = r + f<<2
	if uint32(f) < 8 {
		goto A
	}
	b = ad
	g = r
	ae = f & 2147483640
B:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(g+4))) = h
	*(*int64)(unsafe.Add(a, uint32(b+88))) = c
	*(*int64)(unsafe.Add(a, uint32(b+80))) = c
	*(*int64)(unsafe.Add(a, uint32(b+72))) = c
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	af = 8
	*(*int32)(unsafe.Add(a, uint32(g+af))) = h
	*(*int64)(unsafe.Add(a, uint32(b+136))) = c
	*(*int64)(unsafe.Add(a, uint32(b+128))) = c
	*(*int64)(unsafe.Add(a, uint32(b+120))) = c
	*(*int64)(unsafe.Add(a, uint32(b+112))) = c
	*(*int64)(unsafe.Add(a, uint32(b+104))) = c
	*(*int64)(unsafe.Add(a, uint32(b+96))) = c
	*(*int32)(unsafe.Add(a, uint32(g+12))) = h
	*(*int64)(unsafe.Add(a, uint32(b+184))) = c
	*(*int64)(unsafe.Add(a, uint32(b+176))) = c
	*(*int64)(unsafe.Add(a, uint32(b+168))) = c
	*(*int64)(unsafe.Add(a, uint32(b+160))) = c
	*(*int64)(unsafe.Add(a, uint32(b+152))) = c
	*(*int64)(unsafe.Add(a, uint32(b+144))) = c
	*(*int32)(unsafe.Add(a, uint32(g+16))) = h
	*(*int64)(unsafe.Add(a, uint32(b+232))) = c
	*(*int64)(unsafe.Add(a, uint32(b+224))) = c
	*(*int64)(unsafe.Add(a, uint32(b+216))) = c
	*(*int64)(unsafe.Add(a, uint32(b+208))) = c
	*(*int64)(unsafe.Add(a, uint32(b+200))) = c
	*(*int64)(unsafe.Add(a, uint32(b+192))) = c
	*(*int32)(unsafe.Add(a, uint32(g+20))) = h
	*(*int64)(unsafe.Add(a, uint32(b+280))) = c
	*(*int64)(unsafe.Add(a, uint32(b+272))) = c
	*(*int64)(unsafe.Add(a, uint32(b+264))) = c
	*(*int64)(unsafe.Add(a, uint32(b+256))) = c
	*(*int64)(unsafe.Add(a, uint32(b+248))) = c
	*(*int64)(unsafe.Add(a, uint32(b+240))) = c
	*(*int32)(unsafe.Add(a, uint32(g+24))) = h
	*(*int64)(unsafe.Add(a, uint32(b+328))) = c
	*(*int64)(unsafe.Add(a, uint32(b+320))) = c
	*(*int64)(unsafe.Add(a, uint32(b+312))) = c
	*(*int64)(unsafe.Add(a, uint32(b+304))) = c
	*(*int64)(unsafe.Add(a, uint32(b+296))) = c
	*(*int64)(unsafe.Add(a, uint32(b+288))) = c
	*(*int32)(unsafe.Add(a, uint32(g+28))) = h
	*(*int64)(unsafe.Add(a, uint32(b+376))) = c
	*(*int64)(unsafe.Add(a, uint32(b+368))) = c
	*(*int64)(unsafe.Add(a, uint32(b+360))) = c
	*(*int64)(unsafe.Add(a, uint32(b+352))) = c
	*(*int64)(unsafe.Add(a, uint32(b+344))) = c
	*(*int64)(unsafe.Add(a, uint32(b+336))) = c
	ag = g + 32
	ah = b + 384
	ai = ae - af
	if ai != 0 {
		b = ah
		g = ag
		ae = ai
		goto B
	}
	if ac == 0 {
		goto c
	}
	aj = ah
	ak = ag
C:
	i = aj
	C = ak
	al = ac
D:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	am = al - 1
	if am != 0 {
		i = i + 48
		C = C + 4
		al = am
		goto D
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	if uint32(f) < 2 {
		goto E
	}
	an = base.I32_clz(f - 1)
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(an) | bc&-256 + 256
	if o != 0 {
		goto G
	}
H:
	m.StepsLeft = d - 1
	Fn1062(m, o)
	a = m.M
	d = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aG = 32 - aF
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = aG
	aI = aF
	v = bo
	aJ = int32(1) << (uint(aG) % 32)
	goto h
y:
	f = ab << (uint(A) % 32)
	goto z
A:
	aj = ad
	ak = r
	goto C
E:
	an = 32
	goto F
G:
	e = o + q<<2
	s = o
	ao = 0
I:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(ap) < 2 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ar = 32 - aq
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = ap & -2
	E = int32(uint32(as) >> (uint(aq) % 32))
	at = 2
	F = D + E<<(uint(at)%32)
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(au) < uint32(at) {
		goto J
	}
	aw = -1
	G = 1
	ax = F
	ay = E
	az = au
K:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	H = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = az | H
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = (G + ay) & int32(int64(aw<<(uint(ar)%32))^int64(aw))
	J = aA + I<<2
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(H) < uint32(aB) {
		G = G + H
		ax = J
		ay = I
		az = aB
		goto K
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aC = J
	j = aA + int32(1)<<(uint(32-bf)%32)<<2 + I*48
L:
	*(*int32)(unsafe.Add(a, uint32(aC))) = as
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	bu = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bu
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bj
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	bv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bv&-256 + 286
	bk = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = bk
	bw = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bw
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if bl != 0 {
		goto M
	}
N:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bn) < 2 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aD == 0 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn1062(m, aD)
	a = m.M
	d = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aE = ao + 1
	if aE != q {
		e = e + 48
		s = s + 4
		ao = aE
		goto I
	}
	goto H
J:
	if D != 0 {
		goto O
	}
	av = 0
P:
	aC = F
	j = D + av<<2 + E*48
	goto L
O:
	av = int32(1) << (uint(ar) % 32)
	goto P
M:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(bm)
	goto N
i:
	w = aK
	goto j
k:
	if v != 0 {
		goto Q
	}
	aN = 0
R:
	aT = L
	aU = N
	n = v + aN<<2 + K*48
	goto m
Q:
	aN = aJ
	goto R
n:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bq - aV
	aW = w | aV
	goto o
p:
	x = aY
	goto q
r:
	a2 = int32(1) << (uint(a1) % 32)
	goto s
d:
	if 1 < uint32(ba) {
		goto S
	}
	bb = 0
T:
	l = bb
	goto a
t:
	bs = *(*int32)(unsafe.Add(a, uint32(V+y*48)))
	if bs == T {
		a9 = y
		ba = U
		goto d
	}
	goto u
w:
	bt = *(*int32)(unsafe.Add(a, uint32(V+z*48)))
	if bt == T {
		a9 = z
		ba = X
		goto d
	}
	goto x
S:
	bb = V + a9*48 + 8
	goto T
}
func Fn3987(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, fX, c, b7, fY, aW, y, al, fZ, f0, am, aX, aY, aZ, f1, f2 int32
	var a0, b8, I, b9, ca, x, f3, f4, f5, f6, f7, cb, a1, f8, f9, J int32
	var ga, a2, gb, cc, a3, gc, a4, gd, ge, gf, gg, cd, ce, gh, cf, gi int32
	var z, A, cg, an, a5, gj, ch, a6, a7, a8, gk, ci, cj, ck, a9, cl int32
	var gl, ao, cm, ap, gm, gn, aq, ba, bb, bc, gp, gq, bd, cn, co, gr int32
	var f, ar, cp, gs, cq, be, K, cr, j, bf, L, N, O, g, P, s int32
	var bg, cs, ct, cu, B, bh, bi, cv, bj, gt, cw, cx, cy, bk, cz, cA int32
	var C, gu, cB, cC, cD, gv, cE, cF, gw, cG, cH, gx, cI, cJ, cK, gy int32
	var cL, cM, bl, bm, cN, cO, cP, cQ, cR, cS, cT, cU, Q, cV, cW, cX int32
	var cY, bn, cZ, c0, c1, as, at, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, au, av, dd, de, df, dg, bo, dh, bp, di, dj, gz, aw, dk int32
	var n, bq, br, gA, gB, dl, gC, dm, gD, gE, gF, gG, gH, gI, gJ, bs int32
	var ax, gK, gL, dn, gM, gN, R, do, dp, ay, az, S, dq, T, dr, ds int32
	var U, gO, gP, dt, gQ, gR, V, du, dv, aA, aB, aC, dw, gS, t, bt int32
	var gT, gU, u, bu, gV, dx, W, dy, gW, gX, dz, X, gY, gZ, Y, g0 int32
	var g1, bv, g2, g3, g4, g5, g6, g7, dA, dB, p, bw, dC, g8, dD, dE int32
	var bx, by, dF, g9, ha, bz, q, dG, dH, dI, dJ, d, aD, dK, hb, dL int32
	var bA, Z, dM, k, bB, aa, ab, ac, h, ad, v, bC, dN, dO, dP, D int32
	var bD, bE, dQ, bF, hc, dR, dS, dT, bG, dU, dV, E, hd, dW, dX, dY int32
	var he, dZ, d0, hf, d1, d2, hg, d3, d4, d5, hh, d6, d7, bH, bI, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, ae, eg, eh, ei, ej, bJ, ek, el, em int32
	var aE, aF, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, aG, aH, ey int32
	var ez, eA, eB, bK, eC, bL, eD, eE, hi, aI, eF, e, aJ, eG, hj, eH int32
	var bM, af, eI, l, bN, ag, ah, ai, i, aj, w, bO, eJ, eK, eL, F int32
	var bP, bQ, eM, bR, hk, eN, eO, eP, bS, eQ, eR, G, hl, eS, eT, eU int32
	var hm, eV, eW, hn, eX, eY, ho, eZ, e0, e1, hp, e2, e3, bT, bU, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, ak, fc, fd, fe, ff, bV, fg, fh, fi int32
	var aK, aL, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, aM, aN, fu int32
	var fv, fw, fx, bW, fy, bX, fz, fA, hq, aO, fB, fC, fD, aP, aQ, hr int32
	var hs, fE, ht, fF, hu, bY, aR, hv, fG, hw, hx, aS, bZ, fH, fI, hy int32
	var b0, b1, fJ, aT, aU, fK, hz, b2, fL, b3, fM, H, r int32
	var aV, fN, b4, fO, hA, hB, hC, hD, hE, fP, hF, hG, hH, hI, hJ, hK int64
	var hL, hM, fQ, b5, fR, hN, hO, hP, hQ, hR, fS, hS, hT, hU, hV, hW int64
	var hX, fT, b6, fU, hY, hZ, h0, h1, h2, fV, h3, h4, h5, h6, h7, h8 int64
	var fW int64
	o = 0
	fX = m.G0
	c = fX - 48
	m.G0 = c
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fY = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if fY != 2 {
		r = o
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b7)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	fZ = *(*int32)(unsafe.Add(a, uint32(al)+32))
	if uint32(fZ) <= 31 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aY = (0-aX)&7 + aX
	aZ = aY + 32
	f1 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if base.B2i32(uint32(f1) < uint32(aZ))|base.B2i32(uint32(aZ) < uint32(aX)) != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = aZ
	if aY != 0 {
		b8 = aY
		goto B
	}
o:
	m.StepsLeft = b - 1
	f2 = Fn2611(m, al, 32)
	a = m.M
	b = m.StepsLeft
	a0 = f2
C:
	if a0 == 0 {
		goto D
	}
	b8 = a0
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b8
	I = 1
	b9 = aW
	ca = o
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(b9)))
	if x == l0 {
		goto F
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(x)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+20))
	m.StepsLeft = b - 1
	f5 = m.T0[f4].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	if f5 == -2147483648 {
		r = o
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(x)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	m.StepsLeft = b - 1
	cb = m.T0[f7].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		r = o
		goto b
	}
	a1 = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(x)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+60))
	m.StepsLeft = b - 1
	J = m.T0[f9].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	if J == a1 {
		ao = a1
		goto g
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(J)+48)))
	if ga != 0 {
		ao = a1
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+44))
	gb = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if gb <= 0 {
		goto G
	}
	cc = I
	a3 = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = gc + a3*12
	gd = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if gd == 1 {
		goto I
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if gg&1 != 0 {
		a9 = 0
		goto J
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	if ce <= 0 {
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = cf
	A = cf << 3
	cg = ce
	an = gi
	a5 = gh
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int64(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if z < an {
		goto L
	}
	ch = 1
	a6 = an<<(uint(ch)%32) | ch
	m.StepsLeft = b - 1
	a7 = Fn11164(m, y, a6, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	a8 = 0
	if base.B2i32(A == a8)|base.B2i32(z <= a8) == a8 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(A+a7))) = aV<<32 | aV
	ci = a6
O:
	cj = 1
	ck = cg - cj
	if ck != 0 {
		z = z + cj
		A = A + 8
		cg = ck
		an = ci
		a5 = a5 + 2
		goto K
	}
p:
	a9 = cc
J:
	cl = a3 + 1
	gl = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if cl < gl {
		cc = a9
		a3 = cl
		goto H
	}
	ao = a9
g:
	cm = ca + 1
	if cm != 101 {
		I = ao
		b9 = cb + 40
		ca = cm
		goto E
	}
	r = o
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return r
c:
	r = H
	goto b
q:
	if I&1 == 0 {
		H = o
		goto c
	}
	d = c + 24
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aD < 2 {
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	hb = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	dL = hb
	bA = dK + 8
	Z = 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(bA)))
	if uint32(dL+1) < uint32(base.I32_wrap_i64(fQ)) {
		goto Q
	}
	if Z == aD {
		goto h
	}
	k = Z
	bB = Z
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = *(*int64)(unsafe.Add(a, uint32(aa+bB<<3)))
	ab = base.I32_wrap_i64(int64(uint64(b5) >> 32))
	ac = base.I32_wrap_i64(b5)
	h = k
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = h << 3
	v = h
	bC = aa - 8 + ad
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = 0
	if v <= dN {
		D = dN
		goto U
	}
	fR = *(*int64)(unsafe.Add(a, uint32(bC)))
	if uint32(ab+1) < uint32(base.I32_wrap_i64(fR)) {
		goto V
	}
	dO = 1
	dP = v - dO
	if uint32(ac) <= uint32(base.I32_wrap_i64(int64(uint64(fR)>>32))+dO) {
		v = dP
		bC = bC - 8
		goto T
	}
	D = dP + 1
U:
	if h == D {
		goto W
	}
	d7 = D << 3
	bH = aa + d7
	bI = D + 1
	if h == bI {
		goto X
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ad+aa-4)))
	if uint32(ab) < uint32(ec) {
		goto Y
	}
	ed = ab
Z:
	ee = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(ac) < uint32(ee) {
		goto aa
	}
	ef = ee
ab:
	if k <= h {
		goto d
	}
	ae = k - h
	if h <= D {
		goto ac
	}
	eu = 0
	if h+1 != k {
		goto ad
	}
	eC = eu
ae:
	bL = 3
	eD = eC << (uint(bL) % 32)
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	hX = *(*int64)(unsafe.Add(a, uint32(eE+h<<(uint(bL)%32)+eD)))
	*(*int64)(unsafe.Add(a, uint32(eD+(eE+bI<<(uint(bL)%32))))) = hX
d:
	hi = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(hi+d7))) = base.I64_extend_i32_u(ef) | base.I64_extend_i32_u(ed)<<32
	aI = k - h + D + 1
r:
	eF = bB + 1
	if eF < aD {
		k = aI
		bB = eF
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
h:
	if dJ == 0 {
		goto s
	}
	e = c + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aJ < 2 {
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	hj = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = hj
	bM = eG + 8
	af = 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = *(*int64)(unsafe.Add(a, uint32(bM)))
	if uint32(eH+1) < uint32(base.I32_wrap_i64(fT)) {
		goto ag
	}
	if af == aJ {
		goto i
	}
	l = af
	bN = af
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = *(*int64)(unsafe.Add(a, uint32(ag+bN<<3)))
	ah = base.I32_wrap_i64(int64(uint64(b6) >> 32))
	ai = base.I32_wrap_i64(b6)
	i = l
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = i << 3
	w = i
	bO = ag - 8 + aj
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = 0
	if w <= eJ {
		F = eJ
		goto ak
	}
	fU = *(*int64)(unsafe.Add(a, uint32(bO)))
	if uint32(ah+1) < uint32(base.I32_wrap_i64(fU)) {
		goto al
	}
	eK = 1
	eL = w - eK
	if uint32(ai) <= uint32(base.I32_wrap_i64(int64(uint64(fU)>>32))+eK) {
		w = eL
		bO = bO - 8
		goto aj
	}
	F = eL + 1
ak:
	if i == F {
		goto am
	}
	e3 = F << 3
	bT = ag + e3
	bU = F + 1
	if i == bU {
		goto an
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aj+ag-4)))
	if uint32(ah) < uint32(e8) {
		goto ao
	}
	e9 = ah
ap:
	fa = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(ai) < uint32(fa) {
		goto aq
	}
	fb = fa
ar:
	if l <= i {
		goto e
	}
	ak = l - i
	if i <= F {
		goto as
	}
	fq = 0
	if i+1 != l {
		goto at
	}
	fy = fq
au:
	bX = 3
	fz = fy << (uint(bX) % 32)
	fA = *(*int32)(unsafe.Add(a, uint32(e)))
	h8 = *(*int64)(unsafe.Add(a, uint32(fA+i<<(uint(bX)%32)+fz)))
	*(*int64)(unsafe.Add(a, uint32(fz+(fA+bU<<(uint(bX)%32))))) = h8
e:
	hq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(hq+e3))) = base.I64_extend_i32_u(fb) | base.I64_extend_i32_u(e9)<<32
	aO = l - i + F + 1
t:
	fB = bN + 1
	if fB < aJ {
		l = aO
		bN = fB
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
i:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = fC
	aQ = fC
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fD <= aP {
		aS = 0
		goto j
	}
	hr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hr <= aQ {
		aS = 0
		goto j
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d)))
	fE = 3
	ht = *(*int32)(unsafe.Add(a, uint32(e)))
	fF = ht + aQ<<(uint(fE)%32)
	hu = *(*int32)(unsafe.Add(a, uint32(fF)))
	bY = aP
	aR = hs + aP<<(uint(fE)%32)
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if uint32(hu) <= uint32(hv) {
		goto ax
	}
	fG = bY + 1
	if fD != fG {
		bY = fG
		aR = aR + 8
		goto aw
	}
	aS = 0
j:
	if aS != 0 {
		goto s
	}
	r = 4
	goto b
u:
	dJ = 0
	goto q
ay:
	dG = *(*int32)(unsafe.Add(a, uint32(dz)+40))
	dH = 0
	if base.B2i32(dG == dH)|br == dH {
		goto u
	}
	if dG != 0 {
		goto az
	}
	dI = 1
aA:
	r = dI
	goto b
a:
	if br == 0 {
		dJ = q
		goto q
	}
	r = 2
	goto b
v:
	gW = *(*int32)(unsafe.Add(a, uint32(W)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+32))
	m.StepsLeft = b - 1
	dz = m.T0[gX].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	if dz != 0 {
		goto aB
	}
	X = 0
	if dy&1 == X {
		q = X
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(W)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+60))
	m.StepsLeft = b - 1
	Y = m.T0[gZ].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		q = X
		goto a
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+48)))
	if g0 != 0 {
		q = X
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(g1)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if g2 == 1 {
		goto aC
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if g5&1 != 0 {
		q = X
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(g7))))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dA
	dB = c + 36
	p = c + 12
	bw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bw < dC {
		goto aD
	}
	hM = *(*int64)(unsafe.Add(a, uint32(dB)))
	dD = 1
	dE = dC<<(uint(dD)%32) | dD
	m.StepsLeft = b - 1
	bx = Fn11164(m, y, dE, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < by {
		goto aE
	}
	bz = by
aF:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bz + 1
	*(*int64)(unsafe.Add(a, uint32(bx+bz<<3))) = hM
aG:
	q = 1
	goto a
aH:
	gU = m.G0
	u = gU - 1056
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 8398187
	bu = u + 32
	m.StepsLeft = b - 1
	Fn3720(m, bu, 8452071, u+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	gV = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	Fn973(m, gV, 8631474, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = bu
	base.Wasm_trap_unreachable()
	for {
	}
D:
	gS = m.G0
	t = gS - 1056
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 8398187
	bt = t + 32
	m.StepsLeft = b - 1
	Fn3720(m, bt, 8452071, t+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	gT = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	Fn973(m, gT, 8631474, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = bt
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	f0 = Fn2612(m, al, 32)
	a = m.M
	b = m.StepsLeft
	a0 = f0
	goto C
F:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 2
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	gm = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if uint32(gm) <= 15 {
		goto aI
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bb = (0-ba)&7 + ba
	bc = bb + 16
	gp = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if base.B2i32(uint32(gp) < uint32(bc))|base.B2i32(uint32(bc) < uint32(ba)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bc
	if bb != 0 {
		cn = bb
		goto aJ
	}
w:
	m.StepsLeft = b - 1
	gq = Fn2611(m, ap, 16)
	a = m.M
	b = m.StepsLeft
	bd = gq
aK:
	if bd == 0 {
		goto aH
	}
	cn = bd
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if co == 0 {
		goto x
	}
	gr = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if gr == 0 {
		goto x
	}
	if I&1 == 0 {
		H = o
		goto c
	}
	f = c + 24
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ar < 2 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	gs = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	cq = gs
	be = cp + 8
	K = 1
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*int64)(unsafe.Add(a, uint32(be)))
	if uint32(cq+1) < uint32(base.I32_wrap_i64(fN)) {
		goto aM
	}
	if K == ar {
		goto k
	}
	j = K
	bf = K
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	b4 = *(*int64)(unsafe.Add(a, uint32(L+bf<<3)))
	N = base.I32_wrap_i64(int64(uint64(b4) >> 32))
	O = base.I32_wrap_i64(b4)
	g = j
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = g << 3
	s = g
	bg = L - 8 + P
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = 0
	if s <= cs {
		B = cs
		goto aQ
	}
	fO = *(*int64)(unsafe.Add(a, uint32(bg)))
	if uint32(N+1) < uint32(base.I32_wrap_i64(fO)) {
		goto aR
	}
	ct = 1
	cu = s - ct
	if uint32(O) <= uint32(base.I32_wrap_i64(int64(uint64(fO)>>32))+ct) {
		s = cu
		bg = bg - 8
		goto aP
	}
	B = cu + 1
aQ:
	if g == B {
		goto aS
	}
	cM = B << 3
	bl = L + cM
	bm = B + 1
	if g == bm {
		goto aT
	}
	cR = *(*int32)(unsafe.Add(a, uint32(P+L-4)))
	if uint32(N) < uint32(cR) {
		goto aU
	}
	cS = N
aV:
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(O) < uint32(cT) {
		goto aW
	}
	cU = cT
aX:
	if j <= g {
		goto f
	}
	Q = j - g
	if g <= B {
		goto aY
	}
	c9 = 0
	if g+1 != j {
		goto aZ
	}
	dh = c9
a0:
	bp = 3
	di = dh << (uint(bp) % 32)
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	hK = *(*int64)(unsafe.Add(a, uint32(dj+g<<(uint(bp)%32)+di)))
	*(*int64)(unsafe.Add(a, uint32(di+(dj+bm<<(uint(bp)%32))))) = hK
f:
	gz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(gz+cM))) = base.I64_extend_i32_u(cU) | base.I64_extend_i32_u(cS)<<32
	aw = j - g + B + 1
y:
	dk = bf + 1
	if dk < ar {
		j = aw
		bf = dk
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
k:
	H = o
	goto c
G:
	ao = I
	goto g
I:
	ge = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(J)+36))
	m.StepsLeft = b - 1
	Fn4040(m, ge, gf, y, c+24)
	a = m.M
	b = m.StepsLeft
	goto p
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z + 1
	gj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(gj+A))) = aV<<32 | aV
	ci = an
	goto O
M:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	base.MemoryCopy(m, a7, gk, A)
	goto N
aI:
	m.StepsLeft = b - 1
	gn = Fn2612(m, ap, 16)
	a = m.M
	b = m.StepsLeft
	bd = gn
	goto aK
x:
	n = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1000
	bq = 0
	m.StepsLeft = b - 1
	br = Fn4041(m, n, bq, c+44)
	a = m.M
	b = m.StepsLeft
	gA = *(*int32)(unsafe.Add(a, uint32(n)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+56))
	m.StepsLeft = b - 1
	dl = m.T0[gB].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	if dl != 0 {
		goto a1
	}
	dm = bq
a2:
	gD = *(*int32)(unsafe.Add(a, uint32(n)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+56))
	m.StepsLeft = b - 1
	gF = m.T0[gE].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	if gF != 0 {
		goto a3
	}
	bs = bq
a4:
	ax = 1
	gK = *(*int32)(unsafe.Add(a, uint32(n)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+56))
	m.StepsLeft = b - 1
	dn = m.T0[gL].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	if dn != 0 {
		ay = dn
		az = ax
		goto l
	}
	gM = *(*int32)(unsafe.Add(a, uint32(n)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+36))
	m.StepsLeft = b - 1
	R = m.T0[gN].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		dx = bs
		W = n
		dy = ax
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(R)+64))
	if 9 < uint32(do) {
		ay = R
		az = ax
		goto l
	}
	dp = int32(1) << (uint(do) % 32)
	if dp&760 != 0 {
		q = 0
		goto a
	}
	if dp&3 == 0 {
		ay = R
		az = ax
		goto l
	}
	ay = R
	az = 0
l:
	S = bs
	dq = ay
	T = az
	dr = 100
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = 0
	U = *(*int32)(unsafe.Add(a, uint32(dq)+40))
	gO = *(*int32)(unsafe.Add(a, uint32(U)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+56))
	m.StepsLeft = b - 1
	dt = m.T0[gP].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	b = m.StepsLeft
	if dt != 0 {
		goto a6
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(U)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+36))
	m.StepsLeft = b - 1
	V = m.T0[gR].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		dx = S
		W = U
		dy = T
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(V)+64))
	if 9 < uint32(du) {
		aA = S
		aB = V
		aC = T
		goto m
	}
	dv = int32(1) << (uint(du) % 32)
	if dv&3 == 0 {
		goto a7
	}
	aA = S
	aB = V
	aC = 0
m:
	dw = dr - 1
	if dw != 0 {
		S = aA
		dq = aB
		T = aC
		dr = dw
		goto a5
	}
	q = ds
	goto a
aM:
	cr = K + 1
	if ar != cr {
		cq = base.I32_wrap_i64(int64(uint64(fN) >> 32))
		be = be + 8
		K = cr
		goto aL
	}
	goto k
aR:
	g = s - 1
	goto aO
aS:
	if g < j {
		goto a8
	}
	cL = L
a9:
	*(*int64)(unsafe.Add(a, uint32(cL+g<<3))) = b4
	aw = j + 1
	goto y
a8:
	bh = j - g
	bi = bh & 3
	if bi != 0 {
		goto ba
	}
	bk = bh
bb:
	if uint32(g-j) <= 4294967292 {
		goto bc
	}
bd:
	gy = *(*int32)(unsafe.Add(a, uint32(f)))
	cL = gy
	goto a9
ba:
	cv = bi
	bj = j << 3
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(f)))
	cw = gt + bj
	cx = 8
	hA = *(*int64)(unsafe.Add(a, uint32(cw-cx)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = hA
	cy = cv - 1
	if cy != 0 {
		cv = cy
		bj = bj - cx
		goto be
	}
	bk = bh - bi
	goto bb
bc:
	cz = 3
	cA = bk + 4
	C = bk<<(uint(cz)%32) + g<<(uint(cz)%32) - 32
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)))
	cB = gu + C
	cC = 32
	cD = 24
	hB = *(*int64)(unsafe.Add(a, uint32(cB+cD)))
	*(*int64)(unsafe.Add(a, uint32(cB+cC))) = hB
	gv = *(*int32)(unsafe.Add(a, uint32(f)))
	cE = gv + C
	cF = 16
	hC = *(*int64)(unsafe.Add(a, uint32(cE+cF)))
	*(*int64)(unsafe.Add(a, uint32(cE+cD))) = hC
	gw = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = gw + C
	cH = 8
	hD = *(*int64)(unsafe.Add(a, uint32(cG+cH)))
	*(*int64)(unsafe.Add(a, uint32(cG+cF))) = hD
	gx = *(*int32)(unsafe.Add(a, uint32(f)))
	cI = gx + C
	hE = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(cI+cH))) = hE
	cJ = 4
	cK = cA - cJ
	if cJ < cK {
		cA = cK
		C = C - cC
		goto bf
	}
	goto bd
aT:
	fP = *(*int64)(unsafe.Add(a, uint32(bl)))
	cN = base.I32_wrap_i64(int64(uint64(fP) >> 32))
	if uint32(cN) < uint32(N) {
		goto bg
	}
	cO = cN
bh:
	cP = base.I32_wrap_i64(fP)
	if uint32(O) < uint32(cP) {
		goto bi
	}
	cQ = cP
bj:
	*(*int64)(unsafe.Add(a, uint32(bl))) = base.I64_extend_i32_u(cO)<<32 | base.I64_extend_i32_u(cQ)
	aw = j
	goto y
bg:
	cO = N
	goto bh
bi:
	cQ = O
	goto bj
aU:
	cS = cR
	goto aV
aW:
	cU = O
	goto aX
aY:
	if Q&1 != 0 {
		goto bk
	}
	bn = Q
bl:
	if j == g+1 {
		goto f
	}
	cZ = bn << 3
	c0 = 0
	if c0 < s {
		goto bm
	}
	c1 = c0
bn:
	as = cZ + c1<<3
	at = cZ + P - 8
	c2 = bn + 2
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	hG = *(*int64)(unsafe.Add(a, uint32(at+c3)))
	*(*int64)(unsafe.Add(a, uint32(c3+as))) = hG
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	c5 = 8
	hH = *(*int64)(unsafe.Add(a, uint32(at+c4-c5)))
	*(*int64)(unsafe.Add(a, uint32(c4+as-c5))) = hH
	c6 = 16
	c7 = 2
	c8 = c2 - c7
	if c7 < c8 {
		as = as - c6
		at = at - c6
		c2 = c8
		goto bo
	}
	goto f
bk:
	cV = Q - 1
	cW = 3
	cX = cV << (uint(cW) % 32)
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	hF = *(*int64)(unsafe.Add(a, uint32(cY+P+cX)))
	*(*int64)(unsafe.Add(a, uint32(cX+(cY+bm<<(uint(cW)%32))))) = hF
	bn = cV
	goto bl
bm:
	c1 = s
	goto bn
aZ:
	da = 0
	if da < s {
		goto bp
	}
	db = da
bq:
	dc = c9
	au = db<<3 + 16
	av = P
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	de = 8
	hI = *(*int64)(unsafe.Add(a, uint32(dd+av)))
	*(*int64)(unsafe.Add(a, uint32(dd+au-de))) = hI
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	hJ = *(*int64)(unsafe.Add(a, uint32(df+av+de)))
	*(*int64)(unsafe.Add(a, uint32(df+au))) = hJ
	dg = 16
	bo = dc + 2
	if Q&-2 != bo {
		dc = bo
		au = au + dg
		av = av + dg
		goto br
	}
	if Q&1 == 0 {
		goto f
	}
	dh = bo
	goto a0
bp:
	db = s
	goto bq
a1:
	gC = *(*int32)(unsafe.Add(a, uint32(dl)+44))
	dm = base.B2i32(gC == 2)
	goto a2
a3:
	gG = *(*int32)(unsafe.Add(a, uint32(n)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+56))
	m.StepsLeft = b - 1
	gI = m.T0[gH].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+44))
	bs = base.B2i32(gJ == 0)
	goto a4
a6:
	aA = 0
	aB = dt
	aC = T
	goto m
a7:
	if dv&760 == 0 {
		aA = S
		aB = V
		aC = T
		goto m
	}
	q = ds
	goto a
aB:
	if dx != 0 {
		goto ay
	}
	if br == 0 {
		goto u
	}
	r = 2
	goto b
aC:
	g3 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	m.StepsLeft = b - 1
	Fn4040(m, g3, g4, y, c+12)
	a = m.M
	b = m.StepsLeft
	q = 1
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bw + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(p)))
	hL = *(*int64)(unsafe.Add(a, uint32(dB)))
	*(*int64)(unsafe.Add(a, uint32(g8+bw<<3))) = hL
	goto aG
aE:
	dF = by << 3
	if dF != 0 {
		goto bs
	}
bt:
	ha = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = ha
	goto aF
bs:
	g9 = *(*int32)(unsafe.Add(a, uint32(p)))
	base.MemoryCopy(m, bx, g9, dF)
	goto bt
az:
	dI = 2
	goto aA
Q:
	dM = Z + 1
	if aD != dM {
		dL = base.I32_wrap_i64(int64(uint64(fQ) >> 32))
		bA = bA + 8
		Z = dM
		goto P
	}
	goto h
V:
	h = v - 1
	goto S
W:
	if h < k {
		goto bu
	}
	d6 = aa
bv:
	*(*int64)(unsafe.Add(a, uint32(d6+h<<3))) = b5
	aI = k + 1
	goto r
bu:
	bD = k - h
	bE = bD & 3
	if bE != 0 {
		goto bw
	}
	bG = bD
bx:
	if uint32(h-k) <= 4294967292 {
		goto by
	}
bz:
	hh = *(*int32)(unsafe.Add(a, uint32(d)))
	d6 = hh
	goto bv
bw:
	dQ = bE
	bF = k << 3
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = *(*int32)(unsafe.Add(a, uint32(d)))
	dR = hc + bF
	dS = 8
	hN = *(*int64)(unsafe.Add(a, uint32(dR-dS)))
	*(*int64)(unsafe.Add(a, uint32(dR))) = hN
	dT = dQ - 1
	if dT != 0 {
		dQ = dT
		bF = bF - dS
		goto bA
	}
	bG = bD - bE
	goto bx
by:
	dU = 3
	dV = bG + 4
	E = bG<<(uint(dU)%32) + h<<(uint(dU)%32) - 32
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(d)))
	dW = hd + E
	dX = 32
	dY = 24
	hO = *(*int64)(unsafe.Add(a, uint32(dW+dY)))
	*(*int64)(unsafe.Add(a, uint32(dW+dX))) = hO
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	dZ = he + E
	d0 = 16
	hP = *(*int64)(unsafe.Add(a, uint32(dZ+d0)))
	*(*int64)(unsafe.Add(a, uint32(dZ+dY))) = hP
	hf = *(*int32)(unsafe.Add(a, uint32(d)))
	d1 = hf + E
	d2 = 8
	hQ = *(*int64)(unsafe.Add(a, uint32(d1+d2)))
	*(*int64)(unsafe.Add(a, uint32(d1+d0))) = hQ
	hg = *(*int32)(unsafe.Add(a, uint32(d)))
	d3 = hg + E
	hR = *(*int64)(unsafe.Add(a, uint32(d3)))
	*(*int64)(unsafe.Add(a, uint32(d3+d2))) = hR
	d4 = 4
	d5 = dV - d4
	if d4 < d5 {
		dV = d5
		E = E - dX
		goto bB
	}
	goto bz
X:
	fS = *(*int64)(unsafe.Add(a, uint32(bH)))
	d8 = base.I32_wrap_i64(int64(uint64(fS) >> 32))
	if uint32(d8) < uint32(ab) {
		goto bC
	}
	d9 = d8
bD:
	ea = base.I32_wrap_i64(fS)
	if uint32(ac) < uint32(ea) {
		goto bE
	}
	eb = ea
bF:
	*(*int64)(unsafe.Add(a, uint32(bH))) = base.I64_extend_i32_u(d9)<<32 | base.I64_extend_i32_u(eb)
	aI = k
	goto r
bC:
	d9 = ab
	goto bD
bE:
	eb = ac
	goto bF
Y:
	ed = ec
	goto Z
aa:
	ef = ac
	goto ab
ac:
	if ae&1 != 0 {
		goto bG
	}
	bJ = ae
bH:
	if k == h+1 {
		goto d
	}
	ek = bJ << 3
	el = 0
	if el < v {
		goto bI
	}
	em = el
bJ:
	aE = ek + em<<3
	aF = ek + ad - 8
	en = bJ + 2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	hT = *(*int64)(unsafe.Add(a, uint32(aF+eo)))
	*(*int64)(unsafe.Add(a, uint32(eo+aE))) = hT
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = 8
	hU = *(*int64)(unsafe.Add(a, uint32(aF+ep-eq)))
	*(*int64)(unsafe.Add(a, uint32(ep+aE-eq))) = hU
	er = 16
	es = 2
	et = en - es
	if es < et {
		aE = aE - er
		aF = aF - er
		en = et
		goto bK
	}
	goto d
bG:
	eg = ae - 1
	eh = 3
	ei = eg << (uint(eh) % 32)
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	hS = *(*int64)(unsafe.Add(a, uint32(ej+ad+ei)))
	*(*int64)(unsafe.Add(a, uint32(ei+(ej+bI<<(uint(eh)%32))))) = hS
	bJ = eg
	goto bH
bI:
	em = v
	goto bJ
ad:
	ev = 0
	if ev < v {
		goto bL
	}
	ew = ev
bM:
	ex = eu
	aG = ew<<3 + 16
	aH = ad
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	ez = 8
	hV = *(*int64)(unsafe.Add(a, uint32(ey+aH)))
	*(*int64)(unsafe.Add(a, uint32(ey+aG-ez))) = hV
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	hW = *(*int64)(unsafe.Add(a, uint32(eA+aH+ez)))
	*(*int64)(unsafe.Add(a, uint32(eA+aG))) = hW
	eB = 16
	bK = ex + 2
	if ae&-2 != bK {
		ex = bK
		aG = aG + eB
		aH = aH + eB
		goto bN
	}
	if ae&1 == 0 {
		goto d
	}
	eC = bK
	goto ae
bL:
	ew = v
	goto bM
s:
	if dm == 0 {
		H = o
		goto c
	}
	bZ = 0
	fH = c + 24
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	if fI <= bZ {
		b3 = 1
		goto n
	}
	hy = *(*int32)(unsafe.Add(a, uint32(fH)))
	b0 = bZ
	b1 = bZ
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = *(*int64)(unsafe.Add(a, uint32(hy+b1<<3)))
	fJ = base.I32_wrap_i64(fW)
	aT = b0
	aU = b0<<2 + 25407008
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if uint32(fJ) < uint32(fK) {
		goto bQ
	}
	if aT < 6 {
		aT = aT + 2
		aU = aU + 8
		goto bP
	}
	fM = 0
bR:
	if fM == 0 {
		H = o
		goto c
	}
	H = 3
	goto c
ag:
	eI = af + 1
	if aJ != eI {
		eH = base.I32_wrap_i64(int64(uint64(fT) >> 32))
		bM = bM + 8
		af = eI
		goto af
	}
	goto i
al:
	i = w - 1
	goto ai
am:
	if i < l {
		goto bS
	}
	e2 = ag
bT:
	*(*int64)(unsafe.Add(a, uint32(e2+i<<3))) = b6
	aO = l + 1
	goto t
bS:
	bP = l - i
	bQ = bP & 3
	if bQ != 0 {
		goto bU
	}
	bS = bP
bV:
	if uint32(i-l) <= 4294967292 {
		goto bW
	}
bX:
	hp = *(*int32)(unsafe.Add(a, uint32(e)))
	e2 = hp
	goto bT
bU:
	eM = bQ
	bR = l << 3
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int32)(unsafe.Add(a, uint32(e)))
	eN = hk + bR
	eO = 8
	hY = *(*int64)(unsafe.Add(a, uint32(eN-eO)))
	*(*int64)(unsafe.Add(a, uint32(eN))) = hY
	eP = eM - 1
	if eP != 0 {
		eM = eP
		bR = bR - eO
		goto bY
	}
	bS = bP - bQ
	goto bV
bW:
	eQ = 3
	eR = bS + 4
	G = bS<<(uint(eQ)%32) + i<<(uint(eQ)%32) - 32
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)))
	eS = hl + G
	eT = 32
	eU = 24
	hZ = *(*int64)(unsafe.Add(a, uint32(eS+eU)))
	*(*int64)(unsafe.Add(a, uint32(eS+eT))) = hZ
	hm = *(*int32)(unsafe.Add(a, uint32(e)))
	eV = hm + G
	eW = 16
	h0 = *(*int64)(unsafe.Add(a, uint32(eV+eW)))
	*(*int64)(unsafe.Add(a, uint32(eV+eU))) = h0
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	eX = hn + G
	eY = 8
	h1 = *(*int64)(unsafe.Add(a, uint32(eX+eY)))
	*(*int64)(unsafe.Add(a, uint32(eX+eW))) = h1
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	eZ = ho + G
	h2 = *(*int64)(unsafe.Add(a, uint32(eZ)))
	*(*int64)(unsafe.Add(a, uint32(eZ+eY))) = h2
	e0 = 4
	e1 = eR - e0
	if e0 < e1 {
		eR = e1
		G = G - eT
		goto bZ
	}
	goto bX
an:
	fV = *(*int64)(unsafe.Add(a, uint32(bT)))
	e4 = base.I32_wrap_i64(int64(uint64(fV) >> 32))
	if uint32(e4) < uint32(ah) {
		goto b0
	}
	e5 = e4
b1:
	e6 = base.I32_wrap_i64(fV)
	if uint32(ai) < uint32(e6) {
		goto b2
	}
	e7 = e6
b3:
	*(*int64)(unsafe.Add(a, uint32(bT))) = base.I64_extend_i32_u(e5)<<32 | base.I64_extend_i32_u(e7)
	aO = l
	goto t
b0:
	e5 = ah
	goto b1
b2:
	e7 = ai
	goto b3
ao:
	e9 = e8
	goto ap
aq:
	fb = ai
	goto ar
as:
	if ak&1 != 0 {
		goto b4
	}
	bV = ak
b5:
	if l == i+1 {
		goto e
	}
	fg = bV << 3
	fh = 0
	if fh < w {
		goto b6
	}
	fi = fh
b7:
	aK = fg + fi<<3
	aL = fg + aj - 8
	fj = bV + 2
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	h4 = *(*int64)(unsafe.Add(a, uint32(aL+fk)))
	*(*int64)(unsafe.Add(a, uint32(fk+aK))) = h4
	fl = *(*int32)(unsafe.Add(a, uint32(e)))
	fm = 8
	h5 = *(*int64)(unsafe.Add(a, uint32(aL+fl-fm)))
	*(*int64)(unsafe.Add(a, uint32(fl+aK-fm))) = h5
	fn = 16
	fo = 2
	fp = fj - fo
	if fo < fp {
		aK = aK - fn
		aL = aL - fn
		fj = fp
		goto b8
	}
	goto e
b4:
	fc = ak - 1
	fd = 3
	fe = fc << (uint(fd) % 32)
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	h3 = *(*int64)(unsafe.Add(a, uint32(ff+aj+fe)))
	*(*int64)(unsafe.Add(a, uint32(fe+(ff+bU<<(uint(fd)%32))))) = h3
	bV = fc
	goto b5
b6:
	fi = w
	goto b7
at:
	fr = 0
	if fr < w {
		goto b9
	}
	fs = fr
ca:
	ft = fq
	aM = fs<<3 + 16
	aN = aj
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	fv = 8
	h6 = *(*int64)(unsafe.Add(a, uint32(fu+aN)))
	*(*int64)(unsafe.Add(a, uint32(fu+aM-fv))) = h6
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	h7 = *(*int64)(unsafe.Add(a, uint32(fw+aN+fv)))
	*(*int64)(unsafe.Add(a, uint32(fw+aM))) = h7
	fx = 16
	bW = ft + 2
	if ak&-2 != bW {
		ft = bW
		aM = aM + fx
		aN = aN + fx
		goto cb
	}
	if ak&1 == 0 {
		goto e
	}
	fy = bW
	goto au
b9:
	fs = w
	goto ca
cc:
	aS = 1
	goto j
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(hw) < uint32(hx) {
		aP = bY
		aQ = aQ + 1
		goto av
	}
	goto cc
n:
	fM = b3
	goto bR
z:
	b3 = b2
	goto n
bQ:
	hz = *(*int32)(unsafe.Add(a, uint32(aU)))
	b2 = base.B2i32(uint32(hz) <= uint32(fJ)) & base.B2i32(uint32(base.I32_wrap_i64(int64(uint64(fW)>>32))) < uint32(fK))
	if b2 == 0 {
		b3 = b2
		goto n
	}
	fL = b1 + 1
	if fL != fI {
		b0 = aT
		b1 = fL
		goto bO
	}
	goto z
	goto z
}
func Fn4878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, Q, bn, d, bo, bp, R, S, bq, br, bs, v, bt, bu, bv, g int32
	var bw, bx, by, bz, bA, bB, n, bC, bD, bE, bF, e, bG, T, U, V int32
	var W, X, bH, bI, bJ, Y, bK, bL, bM, Z, bN, bO, w, bP, bQ, bR int32
	var aa, bS, bT, bU, bV, bW, o, bX, bY, bZ, k, b0, b1, x, b2, ab int32
	var p, ac, b3, b4, b5, ad, b6, b7, b8, ae, b9, ca, y, cb, cc, cd int32
	var af, ce, cf, cg, ch, ci, ag, z, cj, ck, ah, cl, cm, cn, ai, co int32
	var cp, cq, aj, cr, cs, A, ct, cu, cv, ak, cw, cx, cy, cz, cA, al int32
	var am, cB, cC, cD, an, cE, cF, cG, ao, cH, cI, B, cJ, cK, cL, ap int32
	var cM, cN, cO, cP, cQ, cR, cS, q, cT, cU, cV, cW, f, cX, aq, ar int32
	var as, at, au, cY, cZ, c0, av, c1, c2, c3, aw, c4, c5, C, c6, c7 int32
	var c8, ax, c9, da, db, dc, dd, ay, az, h, aA, aB, de, df, r, s int32
	var dg, aC, dh, di, dj, aD, aE, aF, aG, D, E, dk, dl, aH, F, aI int32
	var aJ, j, dm, aK, c, aL, dn, do, dp, aM, dq, aN, dr, aO, ds, dt int32
	var G, du, dv, dw, aP, dx, aQ, dy, dz, dA, aR, dB, dC, dD, aS, dE int32
	var dF, aT, dG, dH, H, dI, dJ, dK, aU, dL, dM, dN, aV, dO, dP, I int32
	var dQ, dR, dS, aW, dT, dU, dV, aX, dW, dX, J, dY, dZ, d0, aY, d1 int32
	var d2, d3, d4, aZ, d5, d6, d7, a0, d8, d9, a1, ea, eb, K, ec, ed int32
	var ee, a2, ef, eg, eh, a3, ei, ej, L, ek, el, em, a4, en, eo, ep int32
	var a5, eq, er, N, es, et, eu, a6, ev, ew, ex, ey, a7, ez, eA, eB int32
	var a8, eC, eD, eE, eF, l, a9, eG, eH, eI, ba, eJ, eK, eL, bb, eM int32
	var eN, O, eO, eP, eQ, bc, eR, eS, eT, eU, eV, bd, be, t, eW, eX int32
	var bf, eY, eZ, e0, bg, e1, e2, e3, e4, bh, e5, e6, e7, bi, e8, e9 int32
	var bj, u, fa, fb, fc, bk, fd, fe, ff, fg, fh int32
	var P, bl, bm int64
	i = l1
	Q = 0
	bn = m.G0
	d = bn - 48
	m.G0 = d
	*(*uint16)(unsafe.Add(a, uint32(d)+44)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(d)+46)) = uint16(i)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if bo == Q {
		goto i
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
	m.StepsLeft = b - 1
	Fn11171(m, l0, i, 13, 25)
	a = m.M
	b = m.StepsLeft
	l = l0 + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a9 == eG {
		goto j
	}
	ba = a9
k:
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eK = 93
	*(*uint8)(unsafe.Add(a, uint32(ba+eJ))) = uint8(eK)
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bb = eL + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bb
	O = bb
l:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eO == O {
		goto m
	}
	bc = O
n:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(bc+eR))) = uint8(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eT + 1
o:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = eV + bd
	m.StepsLeft = b - 1
	Fn4706(m, l0, i)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if eF&bd != 0 {
		goto p
	}
	if t == be {
		goto q
	}
	bh = t
r:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e6 = 97
	*(*uint8)(unsafe.Add(a, uint32(bh+e5))) = uint8(e6)
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bi = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bi
	bj = bi
s:
	u = bj
b:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if fa == u {
		goto t
	}
	bk = u
u:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(bk+fd))) = uint8(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ff + 1
v:
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = fh + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, i)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
w:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+306)))
	P = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	R = 0
	if base.B2i32(bp|base.B2i32(P&32 == 0) == R)&base.B2i32(P&528 != 16) == R {
		goto y
	}
	m.StepsLeft = b - 1
	Fn11171(m, l0, i, 13, 25)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	bq = *(*int32)(unsafe.Add(a, uint32(S)+8))
	br = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	m.StepsLeft = b - 1
	Fn11176(m, l0, i, S, br, 9, 59)
	a = m.M
	b = m.StepsLeft
z:
	if l4 == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	bt = (l6 | (base.B2i32(v == 131) | base.B2i32(v == 134))) & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(bt)
	if l6 != 0 {
		g = l2
		goto d
	}
	switch v - 131 {
	case 0, 3:
		g = l2
		goto d
	default:
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	g = bv
d:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 46
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 43
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[30])))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+1480))
	m.StepsLeft = b - 1
	Fn6986(m, d+12, g, bz)
	a = m.M
	b = m.StepsLeft
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bA == 0 {
		goto x
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if bB&4 != 0 {
		goto A
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if cR == 1 {
		goto B
	}
C:
	q = d + 20
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if cU == 1 {
		goto D
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if int32(1)<<(uint(aq)%32)&121 != 0 {
		goto E
	}
	ar = 0
F:
	if ar == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn11176(m, l0, i, l2, base.I32_wrap_i64(P), 6, 58)
	a = m.M
	b = m.StepsLeft
	goto z
a:
	az = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	h = int32(uint32(az)>>6) & 31
	aA = 1023
	aB = int32(uint32(az)>>11) & aA
	if aB == aA {
		goto H
	}
	E = aB
I:
	if uint32(E) <= uint32(h) {
		j = 0
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l4)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aH = E - h
	if base.B2i32(dl == 25358736)|base.B2i32(7 <= uint32(aH)) == 0 {
		j = 6
		goto e
	}
	F = 16
	aI = aH<<3 + F
	if uint32(aI) <= uint32(F) {
		goto J
	}
	aJ = aI
K:
	j = int32(uint32(int32(1)<<(uint(0-base.I32_clz(aJ-1))%32))>>3) - 2
e:
	if uint32(h) <= 16 {
		goto L
	}
	aK = 25
M:
	c = l0 + 16
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aL == dn {
		goto N
	}
	aM = aL
O:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(aM+dq))) = uint8(aN)
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = dr + aN
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aO
	G = aO
P:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if du == G {
		goto Q
	}
	aP = G
R:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(aP+dx))) = uint8(aQ)
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dy + aQ
S:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = dA + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR == dB {
		goto T
	}
	aS = aR
U:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(aS+dE))) = uint8(h)
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = dF + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	H = aT
V:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dI == H {
		goto W
	}
	aU = H
X:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	dM = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aU+dL))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = dN + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	I = aV
Y:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dQ == I {
		goto Z
	}
	aW = I
aa:
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	dU = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aW+dT))) = uint8(dU)
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = dV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	J = aX
ab:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dY == J {
		goto ac
	}
	aY = J
ad:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	d2 = int32(uint32(h) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aY+d1))) = uint8(d2)
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d3 + 1
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ == d5 {
		goto af
	}
	a0 = aZ
ag:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(a0+d8))) = uint8(j)
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = d9 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	K = a1
ah:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ec == K {
		goto ai
	}
	a2 = K
aj:
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	eg = int32(uint32(j) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a2+ef))) = uint8(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = eh + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a3
	L = a3
ak:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ek == L {
		goto al
	}
	a4 = L
am:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	eo = int32(uint32(j) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(a4+en))) = uint8(eo)
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = ep + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5
	N = a5
an:
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if es == N {
		goto ao
	}
	a6 = N
ap:
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	ew = int32(uint32(j) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(a6+ev))) = uint8(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ex + 1
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a7 == ez {
		goto ar
	}
	a8 = a7
as:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(a8+eC))) = uint8(aK)
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eD + 1
at:
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l4), 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l5), 12)
	a = m.M
	b = m.StepsLeft
	goto c
A:
	n = d + 20
	bC = *(*int32)(unsafe.Add(a, uint32(n)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if bD == 1 {
		goto au
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if int32(1)<<(uint(T)%32)&121 != 0 {
		goto av
	}
	U = 0
aw:
	if U == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8601777
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bX == 0 {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, o, bZ, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	k = int32(uint32(bY) >> 8)
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	x = int32(uint32(b1)>>6) & 31
	if uint32(k) < uint32(x) {
		goto ay
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = b2 + (k-x)<<3
az:
	bl = *(*int64)(unsafe.Add(a, uint32(ab)))
	if bl&-4294967296 == -498216206336 {
		goto aA
	}
	al = l0 + 16
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if am == cB {
		goto aB
	}
	an = am
aC:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cF = 80
	*(*uint8)(unsafe.Add(a, uint32(an+cE))) = uint8(cF)
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ao = cG + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao
	B = ao
aD:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cJ == B {
		goto aE
	}
	ap = B
aF:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+cM))) = uint8(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cO + 1
aG:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cQ + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(k-x), 0)
	a = m.M
	b = m.StepsLeft
	goto a
au:
	bE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	o = bF
	goto f
av:
	U = base.B2i32(uint32(T) <= 6)
	goto aw
ax:
	V = e + 16
	m.StepsLeft = b - 1
	W = Fn4824(m, e, 0)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if X == bH {
		goto aH
	}
	Y = X
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+bK))) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Z = bM + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	w = Z
aJ:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bP == w {
		goto aK
	}
	aa = w
aL:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+bS))) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bU + 1
aM:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bW + 1
	m.StepsLeft = b - 1
	Fn4706(m, e, W)
	a = m.M
	b = m.StepsLeft
	o = W
	goto f
aN:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = bO
	goto aJ
aH:
	m.StepsLeft = b - 1
	bI = Fn1773(m, V, 1)
	a = m.M
	b = m.StepsLeft
	if bI == 0 {
		goto aN
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Y = bJ
	goto aI
aO:
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bV)
	goto aM
aK:
	m.StepsLeft = b - 1
	bQ = Fn1773(m, V, 1)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto aO
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aa = bR
	goto aL
ay:
	ab = g + k<<3 + 16
	goto az
aA:
	p = l0 + 16
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ac == b3 {
		goto aP
	}
	ad = ac
aQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b7 = 101
	*(*uint8)(unsafe.Add(a, uint32(ad+b6))) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	y = ae
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cb == y {
		goto aS
	}
	af = y
aT:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(af+ce))) = uint8(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cg + 1
aU:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ci + ag
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z + ag
	m.StepsLeft = b - 1
	Fn4706(m, l0, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(base.I32_wrap_i64(bl)), 5)
	a = m.M
	b = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah == cl {
		goto aV
	}
	ai = ah
aW:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cp = 79
	*(*uint8)(unsafe.Add(a, uint32(ai+co))) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = cq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj
	A = aj
aX:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ct == A {
		goto aY
	}
	ak = A
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+cw))) = uint8(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cy + 1
a0:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cA + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(k-int32(uint32(ck)>>6)&31), 0)
	a = m.M
	b = m.StepsLeft
	goto a
a1:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = ca
	goto aR
aP:
	m.StepsLeft = b - 1
	b4 = Fn1773(m, p, 1)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		goto a1
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = b5
	goto aQ
a2:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ch)
	goto aU
aS:
	m.StepsLeft = b - 1
	cc = Fn1773(m, p, 1)
	a = m.M
	b = m.StepsLeft
	if cc == 0 {
		goto a2
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = cd
	goto aT
a3:
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = cs
	goto aX
aV:
	m.StepsLeft = b - 1
	cm = Fn11088(m, p, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cm == 0 {
		goto a3
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = cn
	goto aW
a4:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cz)
	goto a0
aY:
	m.StepsLeft = b - 1
	cu = Fn11088(m, p, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		goto a4
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = cv
	goto aZ
a5:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cH)
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = cI
	goto aD
aB:
	m.StepsLeft = b - 1
	cC = Fn11088(m, al, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto a5
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = cD
	goto aC
a6:
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cP)
	goto aG
aE:
	m.StepsLeft = b - 1
	cK = Fn11088(m, al, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cK == 0 {
		goto a6
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = cL
	goto aF
B:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+306)))
	if cS != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	if base.B2i32(bm&32 == 0)|base.B2i32(bm&528 == 16) != 0 {
		goto a
	}
	goto C
g:
	m.StepsLeft = b - 1
	Fn11169(m, l0, ay, g, 6, 0, 56)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	cV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	ay = cW
	goto g
E:
	ar = base.B2i32(uint32(aq) <= 6)
	goto F
G:
	as = f + 16
	m.StepsLeft = b - 1
	at = Fn4824(m, f, 0)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if au == cY {
		goto a7
	}
	av = au
a8:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(av+c1))) = uint8(c2)
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aw = c3 + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aw
	C = aw
a9:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if c6 == C {
		goto ba
	}
	ax = C
bb:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+c9))) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = db + 1
bc:
	dd = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = dd + 1
	m.StepsLeft = b - 1
	Fn4706(m, f, at)
	a = m.M
	b = m.StepsLeft
	ay = at
	goto g
bd:
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(c4)
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = c5
	goto a9
a7:
	m.StepsLeft = b - 1
	cZ = Fn1773(m, as, 1)
	a = m.M
	b = m.StepsLeft
	if cZ == 0 {
		goto bd
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	av = c0
	goto a8
be:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(dc)
	goto bc
ba:
	m.StepsLeft = b - 1
	c7 = Fn1773(m, as, 1)
	a = m.M
	b = m.StepsLeft
	if c7 == 0 {
		goto be
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ax = c8
	goto bb
H:
	de = *(*int32)(unsafe.Add(a, uint32(l4)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(df+5))))
	s = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if s == 0 {
		D = r
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aC = dg&15 - 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if dh&8 != 0 {
		goto bf
	}
	dj = *(*int32)(unsafe.Add(a, uint32(s+aC<<2)+44))
	aD = dj
bg:
	aE = int32(uint32(aD) >> 8)
	if aE == 16777215 {
		D = r
		goto h
	}
	aF = aE + 1
	if uint32(r) < uint32(aF) {
		goto bh
	}
	aG = r
bi:
	D = aG
h:
	E = D
	goto I
bf:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(s+aC<<1)+36)))
	aD = di
	goto bg
bh:
	aG = aF
	goto bi
J:
	aJ = F
	goto K
L:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))))
	aK = dm
	goto M
bj:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = dt
	goto P
N:
	m.StepsLeft = b - 1
	do = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		goto bj
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aM = dp
	goto O
bk:
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(dz)
	goto S
Q:
	m.StepsLeft = b - 1
	dv = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if dv == 0 {
		goto bk
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = dw
	goto R
bl:
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = dH
	goto V
T:
	m.StepsLeft = b - 1
	dC = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if dC == 0 {
		goto bl
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = dD
	goto U
bm:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(dO)
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = dP
	goto Y
W:
	m.StepsLeft = b - 1
	dJ = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if dJ == 0 {
		goto bm
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = dK
	goto X
bn:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(dW)
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = dX
	goto ab
Z:
	m.StepsLeft = b - 1
	dR = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if dR == 0 {
		goto bn
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = dS
	goto aa
bo:
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(d4)
	goto ae
ac:
	m.StepsLeft = b - 1
	dZ = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if dZ == 0 {
		goto bo
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = d0
	goto ad
bp:
	ea = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = eb
	goto ah
af:
	m.StepsLeft = b - 1
	d6 = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if d6 == 0 {
		goto bp
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = d7
	goto ag
bq:
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ei)
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = ej
	goto ak
ai:
	m.StepsLeft = b - 1
	ed = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if ed == 0 {
		goto bq
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = ee
	goto aj
br:
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = er
	goto an
al:
	m.StepsLeft = b - 1
	el = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if el == 0 {
		goto br
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = em
	goto am
bs:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ey)
	goto aq
ao:
	m.StepsLeft = b - 1
	et = Fn1773(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if et == 0 {
		goto bs
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = eu
	goto ap
bt:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(eE)
	goto at
ar:
	m.StepsLeft = b - 1
	eA = Fn11088(m, c, 1, 64)
	a = m.M
	b = m.StepsLeft
	if eA == 0 {
		goto bt
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a8 = eB
	goto as
bu:
	eM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = eN
	goto l
j:
	m.StepsLeft = b - 1
	eH = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if eH == 0 {
		goto bu
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = eI
	goto k
bv:
	eU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(eU)
	goto o
m:
	m.StepsLeft = b - 1
	eP = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if eP == 0 {
		goto bv
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = eQ
	goto n
p:
	if t == be {
		goto bw
	}
	bf = t
bx:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eZ = 96
	*(*uint8)(unsafe.Add(a, uint32(bf+eY))) = uint8(eZ)
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bg = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bg
	u = bg
	goto b
by:
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(e1)
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = e2
	goto b
bw:
	m.StepsLeft = b - 1
	eW = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if eW == 0 {
		goto by
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bf = eX
	goto bx
bz:
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(e8)
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bj = e9
	goto s
q:
	m.StepsLeft = b - 1
	e3 = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if e3 == 0 {
		goto bz
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bh = e4
	goto r
bA:
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(fg)
	goto v
t:
	m.StepsLeft = b - 1
	fb = Fn11088(m, l, 1, 64)
	a = m.M
	b = m.StepsLeft
	if fb == 0 {
		goto bA
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bk = fc
	goto u
}
func Fn5166(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, aR, d7, d8, b1, d9, b2, aS, b3, ea, eb, ec, b4, ed, U, g int32
	var b5, b6, ee, b7, h, b8, b9, ca, s, E, V, ef, eg, eh, cb, W int32
	var ei, X, aT, F, n, Y, ej, ek, aU, aV, el, em, Z, en, aa, eo int32
	var ab, aW, t, ac, ep, aX, aY, cc, cd, aZ, ce, cf, ad, eq, er, es int32
	var et, eu, ev, ew, ae, ex, ey, ez, eA, cg, ch, eB, ci, i, cj, ck int32
	var cl, u, G, af, eC, eD, eE, cm, ag, eF, ah, a0, H, o, ai, eG int32
	var eH, a1, a2, eI, eJ, aj, eK, ak, eL, al, a3, v, am, eM, a4, a5 int32
	var cn, co, a6, cp, cq, an, eN, eO, eP, eQ, eR, eS, eT, ao, eU, eV int32
	var eW, w, eX, c, eY, e, cr, eZ, d, a7, e0, a8, cs, a9, e1, e2 int32
	var e3, ba, e4, e5, ap, e6, e7, ct, e8, e9, x, bb, fa, fb, cu, fc int32
	var cv, bc, cw, fd, I, cx, cy, fe, cz, ff, cA, j, cB, cC, cD, y int32
	var J, aq, fg, fh, fi, cE, ar, fj, as, bd, K, p, at, fk, fl, be int32
	var bf, fm, fn, au, fo, av, fp, aw, bg, z, ax, fq, bh, bi, cF, cG int32
	var bj, cH, cI, ay, fr, fs, ft, fu, fv, fw, fx, az, fy, fz, fA, fB int32
	var cJ, fC, cK, k, cL, cM, cN, A, L, aA, fD, fE, fF, cO, aB, fG int32
	var aC, bk, N, q, aD, fH, fI, bl, bm, fJ, fK, aE, fL, aF, fM, aG int32
	var bn, B, aH, fN, bo, bp, cP, cQ, bq, cR, cS, aI, fO, fP, fQ, fR int32
	var fS, fT, fU, aJ, cT, C, cU, br, fV, O, cV, cW, cX, bs, cY, bt int32
	var cZ, aK, bu, bv, bw, bx, fW, c0, c1, by, c2, bz, c3, c4, bA, bB int32
	var bC, c5, fX, bD, c6, bE, c7, bF, bG, bH, c8, c9, r, bI, fY, da int32
	var fZ, db, bJ, f0, f1, dc, dd, f2, f3, de, f4, df, dg, f5, f6, dh int32
	var f7, f8, di, f9, P, dj, bK, bL, dk, aL, dl, bM, dm, bN, dn, do int32
	var dp, aM, ga, gb, dq, dr, ds, dt, du, bO, bP, bQ, dv, aN, gc, gd int32
	var dw, dx, dy, aO, dz, dA, Q, f, bR, ge, gf, gg, gh, dB, gi, gj int32
	var gk, gl, gm, dC, gn, dD, dE, dF, gp, gq, dG, gr, dH, dI, bS, bT int32
	var gs, l, gt, dJ, bU, dK, dL, dM, bV, gu, gv, dN, gw, gx, dO, gy int32
	var gz, gA, gB, dP, bW, gC, gD, gE, dQ, dR, dS, aP, gF, D, bX, gG int32
	var dT, dU, R, dV, gH, gI, gJ, dW, dX, dY, S, dZ, gK, gL, gM, gN int32
	var gO, aQ, gP, gQ, gR, gS, gT, bY, d0, bZ, gU, gV, gW, d1, gX, d2 int32
	var b0, d3, gY, gZ, g0, d4, d5, d6, g1 int32
	var g2, g3, g4, g5 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eh, el, em, ep, eE, eI, eJ, eM, fi, fm, fn, fq, fF, fJ, fK, fN
	_, _ = gC, gQ
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	switch aR {
	case 0:
		goto E
	case 1, 11:
		goto F
	case 2, 3, 4, 5, 6, 7, 8:
		goto G
	case 9:
		goto H
	default:
	case 14:
		goto I
	case 15, 16:
		goto J
	}
b:
	m.StepsLeft = b
	return
f:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if d4&2 != 0 {
		goto K
	}
	d5 = 12
L:
	d6 = d4&-4 + d5
	g1 = *(*int32)(unsafe.Add(a, uint32(d6)))
	g5 = *(*int64)(unsafe.Add(a, uint32(g1+16)))
	*(*uint32)(unsafe.Add(a, uint32(d6))) = uint32(g5)
	m.StepsLeft = b
	return
J:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8605689
	base.Wasm_trap_unreachable()
	for {
	}
I:
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ)+832)))
	if g0&1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6512(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto b
F:
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+832)))
	if gW&1 != 0 {
		goto M
	}
	d2 = T
	b0 = aR
N:
	if int32(1)<<(uint(b0)%32)&12800 != 0 {
		goto O
	}
	d3 = 0
P:
	if d3 == 0 {
		goto Q
	}
R:
	goto f
E:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+832)))
	if eW&1 == 0 {
		bZ = T
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eX = m.G0
	c = eX - 32
	m.G0 = c
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = *(*int32)(unsafe.Add(a, uint32(eY)+656))
	if e != 0 {
		goto S
	}
T:
	m.G0 = c + 32
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+4)))
	if 13 < uint32(d0) {
		bZ = bY
		goto x
	}
	if int32(1)<<(uint(d0)%32)&12800 != 0 {
		goto U
	}
	bZ = bY
x:
	gU = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if gU == 0 {
		goto b
	}
U:
	goto f
H:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+832)))
	if ec&1 != 0 {
		goto V
	}
W:
	goto f
G:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+832)))
	if d8&1 != 0 {
		goto X
	}
	b2 = T
	aS = aR
Y:
	if int32(1)<<(uint(aS)%32)&12800 != 0 {
		goto Z
	}
	b3 = 0
aa:
	if b3 == 0 {
		goto ab
	}
ac:
	goto f
X:
	m.StepsLeft = b - 1
	Fn6512(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+4)))
	b2 = b1
	aS = d9
	goto Y
Z:
	b3 = base.B2i32(uint32(aS) <= 13)
	goto aa
ab:
	ea = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if ea == 0 {
		goto b
	}
	goto ac
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ed = m.G0
	U = ed - 16
	m.G0 = U
	g = b4 & -4
	b5 = b4 & 3
	switch b5 - 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	default:
	}
	ae = g + 12
m:
	ex = *(*int32)(unsafe.Add(a, uint32(ae)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eA)+656))
	if cg != 0 {
		goto ag
	}
ah:
	m.G0 = U + 16
	goto W
ae:
	ae = g + 28
	goto m
af:
	b6 = 0
	ee = m.G0
	b7 = 32
	h = ee - b7
	m.G0 = h
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b6
	b9 = g + b7
	m.StepsLeft = b - 1
	ca = Fn7352(m, b8, h+8)
	a = m.M
	b = m.StepsLeft
	if ca == b6 {
		ad = b9
		goto n
	}
	s = b8
	E = ca
	V = b9
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+24)))
	if uint32((eg-1)&255) < 2 {
		ad = V
		goto n
	}
	eh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(E)+280)), base.Ui32(int32(1))))
	cb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+276))))
	W = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if W != 0 {
		goto aj
	}
ak:
	el = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(E)+280)), base.Ui32(int32(1))))
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	cf = Fn7352(m, ce, h+8)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		s = ce
		E = cf
		V = aZ
		goto ai
	}
	ad = aZ
n:
	eq = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	m.StepsLeft = b - 1
	er = Fn7170(m, eq)
	a = m.M
	b = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	m.G0 = h + 32
	ew = *(*int32)(unsafe.Add(a, uint32(ev+56)))
	ae = ew + 836
	goto m
ad:
	ae = g + 12
	goto m
al:
	m.StepsLeft = b - 1
	Fn10874(m, t, Z)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.StepsLeft = b - 1
	Fn10874(m, F, W)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
an:
	em = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(E)+280)), base.Ui32(int32(1))))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+132))
	if Z == 0 {
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aa = s - en
	eo = *(*int32)(unsafe.Add(a, uint32(n)+128))
	ab = 0
	aW = Z
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(uint32(aW-ab)>>1) + ab
	if uint32(Z) <= uint32(t) {
		goto al
	}
	ac = *(*int32)(unsafe.Add(a, uint32(eo+t<<2)))
	if ac != aa {
		goto ap
	}
	cc = 12
	m.StepsLeft = b - 1
	Fn7090(m, h+cc, n+104, t, n+84)
	a = m.M
	b = m.StepsLeft
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if uint32(cc) < uint32(cd) {
		goto g
	}
	if int32(1)<<(uint(cd)%32)&4246 != 0 {
		ad = V
		goto n
	}
	goto g
aj:
	ei = *(*int32)(unsafe.Add(a, uint32(cb)))
	X = 0
	aT = W
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(uint32(aT-X)>>1) + X
	if uint32(W) <= uint32(F) {
		goto am
	}
	n = *(*int32)(unsafe.Add(a, uint32(ei+F<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ej = base.B2i32(uint32(s) < uint32(Y))
	if ej == 0 {
		goto ar
	}
as:
	if uint32(s) < uint32(Y) {
		goto at
	}
	aU = aT
au:
	if uint32(s) < uint32(Y) {
		goto av
	}
	aV = F + 1
aw:
	if aU != aV {
		X = aV
		aT = aU
		goto aq
	}
	goto ak
ar:
	ek = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(s) < uint32(Y+ek) {
		goto an
	}
	goto as
at:
	aU = F
	goto au
av:
	aV = X
	goto aw
ap:
	ep = base.B2i32(uint32(aa) < uint32(ac))
	if uint32(aa) < uint32(ac) {
		goto ax
	}
	aX = aW
ay:
	if uint32(aa) < uint32(ac) {
		goto az
	}
	aY = t + 1
aA:
	if aX != aY {
		ab = aY
		aW = aX
		goto ao
	}
	goto g
ax:
	aX = t
	goto ay
az:
	aY = ab
	goto aA
ag:
	switch b5 - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
	}
	ao = g + 12
o:
	eU = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = eU
	m.StepsLeft = b - 1
	Fn6504(m, cg+120, U+12)
	a = m.M
	b = m.StepsLeft
	goto ah
aC:
	ao = g + 28
	goto o
aD:
	ch = 0
	eB = m.G0
	ci = 32
	i = eB - ci
	m.G0 = i
	cj = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ch
	ck = g + ci
	m.StepsLeft = b - 1
	cl = Fn7352(m, cj, i+8)
	a = m.M
	b = m.StepsLeft
	if cl == ch {
		an = ck
		goto p
	}
	u = cj
	G = cl
	af = ck
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+24)))
	if uint32((eD-1)&255) < 2 {
		an = af
		goto p
	}
	eE = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(G)+280)), base.Ui32(int32(1))))
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G)+276))))
	ag = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if ag != 0 {
		goto aF
	}
aG:
	eI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G)+280)), base.Ui32(int32(1))))
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	cp = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	cq = Fn7352(m, cp, i+8)
	a = m.M
	b = m.StepsLeft
	if cq != 0 {
		u = cp
		G = cq
		af = a6
		goto aE
	}
	an = a6
p:
	eN = *(*int32)(unsafe.Add(a, uint32(an+8)))
	m.StepsLeft = b - 1
	eO = Fn7170(m, eN)
	a = m.M
	b = m.StepsLeft
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	m.G0 = i + 32
	eT = *(*int32)(unsafe.Add(a, uint32(eS+56)))
	ao = eT + 836
	goto o
aB:
	ao = g + 12
	goto o
aH:
	m.StepsLeft = b - 1
	Fn10874(m, v, aj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	Fn10874(m, H, ag)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	eJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G)+280)), base.Ui32(int32(1))))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if aj == 0 {
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ak = u - eK
	eL = *(*int32)(unsafe.Add(a, uint32(o)+128))
	al = 0
	a3 = aj
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(uint32(a3-al)>>1) + al
	if uint32(aj) <= uint32(v) {
		goto aH
	}
	am = *(*int32)(unsafe.Add(a, uint32(eL+v<<2)))
	if am != ak {
		goto aL
	}
	cn = 12
	m.StepsLeft = b - 1
	Fn7090(m, i+cn, o+104, v, o+84)
	a = m.M
	b = m.StepsLeft
	co = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if uint32(cn) < uint32(co) {
		goto h
	}
	if int32(1)<<(uint(co)%32)&4246 != 0 {
		an = af
		goto p
	}
	goto h
aF:
	eF = *(*int32)(unsafe.Add(a, uint32(cm)))
	ah = 0
	a0 = ag
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(uint32(a0-ah)>>1) + ah
	if uint32(ag) <= uint32(H) {
		goto aI
	}
	o = *(*int32)(unsafe.Add(a, uint32(eF+H<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eG = base.B2i32(uint32(u) < uint32(ai))
	if eG == 0 {
		goto aN
	}
aO:
	if uint32(u) < uint32(ai) {
		goto aP
	}
	a1 = a0
aQ:
	if uint32(u) < uint32(ai) {
		goto aR
	}
	a2 = H + 1
aS:
	if a1 != a2 {
		ah = a2
		a0 = a1
		goto aM
	}
	goto aG
aN:
	eH = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(u) < uint32(ai+eH) {
		goto aJ
	}
	goto aO
aP:
	a1 = H
	goto aQ
aR:
	a2 = ah
	goto aS
aL:
	eM = base.B2i32(uint32(ak) < uint32(am))
	if uint32(ak) < uint32(am) {
		goto aT
	}
	a4 = a3
aU:
	if uint32(ak) < uint32(am) {
		goto aV
	}
	a5 = v + 1
aW:
	if a4 != a5 {
		al = a5
		a3 = a4
		goto aK
	}
	goto h
aT:
	a4 = v
	goto aU
aV:
	a5 = al
	goto aW
y:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	cr = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + cr
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + cr
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eZ
	d = w & -4
	a7 = w & 3
	switch a7 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	x = e9
i:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if bb == 0 {
		goto y
	}
	fa = *(*int32)(unsafe.Add(a, uint32(x)+52))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(fb)+20))
	fc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(fc) <= uint32(cu) {
		goto y
	}
	cv = bb + 8
	if cv != 0 {
		goto aZ
	}
	bc = 4
a0:
	if bc != 0 {
		goto a1
	}
	cw = 4
a2:
	fd = *(*int32)(unsafe.Add(a, uint32(cu<<2+cw)))
	I = fd & -8
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if int32(1)<<(uint(cx)%32)&12800 != 0 {
		goto a3
	}
	cy = 0
a4:
	if cy == 0 {
		goto a5
	}
a6:
	switch a7 - 1 {
	case 0:
		goto a7
	case 1:
		goto a8
	case 2:
		goto a9
	default:
	}
	az = d + 12
q:
	fy = *(*int32)(unsafe.Add(a, uint32(az)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	if fB != 25511584 {
		goto z
	}
	switch a7 - 1 {
	case 0:
		goto ba
	case 1:
		goto bb
	case 2:
		goto bc
	default:
	}
	aJ = d + 12
r:
	cT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cT
	C = c + 24
	m.StepsLeft = b - 1
	Fn6504(m, e+120, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cT
	cU = 8
	br = e + cU
	fV = *(*int32)(unsafe.Add(a, uint32(br)+52))
	if fV == 0 {
		goto bd
	}
	O = *(*int32)(unsafe.Add(a, uint32(br)+48))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(br)+40)))
	cW = 32 - cV
	if O != 0 {
		goto be
	}
	cX = 0
bf:
	bs = O + cX<<2
	cY = -2
	bt = *(*int32)(unsafe.Add(a, uint32(c+cU)))
	cZ = bt * -480352335
	if uint32(cZ) <= 1 {
		goto bg
	}
	aK = cZ & cY
bh:
	bu = int32(uint32(aK) >> (uint(cV) % 32))
	bv = bs + bu<<3
	bw = O + bu<<2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx == 0 {
		bF = bv
		bG = bw
		goto A
	}
	if aK == bx&-2 {
		goto bi
	}
bj:
	c0 = -1
	c1 = int32(int64(c0<<(uint(cW)%32)) ^ int64(c0))
	by = c1 & (bu + 1)
	c2 = bs + by<<3
	bz = O + by<<2
	c3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if c3 == 0 {
		bF = c2
		bG = bz
		goto A
	}
	c4 = by
	bA = 2
	bB = c2
	bC = c3
	c5 = bz
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == bC&-2 {
		goto bl
	}
bm:
	bD = (c4 + bA) & c1
	c6 = bs + bD<<3
	bE = O + bD<<2
	c7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if c7 != 0 {
		c4 = bD
		bA = bA + 1
		bB = c6
		bC = c7
		c5 = bE
		goto bk
	}
	bF = c6
	bG = bE
A:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(C))) = bF
s:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dh == 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if uint32(f8) <= 1 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if di == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = di
bn:
	m.StepsLeft = b - 1
	Fn6509(m, l0, c+20, w)
	a = m.M
	b = m.StepsLeft
z:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gT
	goto T
aY:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cs = a8 & 3
	if 2 <= uint32(cs) {
		goto bo
	}
	ba = a8 & -4
	e4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)))))
	if e4&1 != 0 {
		goto bp
	}
	ap = ba
bq:
	e6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if e6&1 != 0 {
		goto br
	}
	ct = ap
bs:
	e8 = *(*int32)(unsafe.Add(a, uint32(ct+32)))
	x = e8
	goto i
aX:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = e0
	goto i
bt:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if cs == 3 {
		goto bt
	}
	a9 = a8 & -4
	e1 = 0
	e2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)))))
	if e2&1 == e1 {
		x = a9
		goto i
	}
	e3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9)))))
	x = e3 & -8
	goto i
bp:
	e5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)))))
	ap = e5 & -8
	goto bq
br:
	e7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	ct = e7 & -8
	goto bs
a:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gR == 0 {
		goto z
	}
	goto bn
bu:
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if f9 == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+104))
	dj = -2
	bK = -1640531527
	bL = 5
	dk = (I ^ base.I32_rotl(base.I32_rotl(base.I32_rotl(w*bK, bL)*bK, bL)*bK, bL)) * -480352335
	if uint32(dk) <= 1 {
		goto bv
	}
	aL = dk & dj
bw:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	bM = int32(uint32(aL) >> (uint(dl) % 32))
	dm = P + bM<<2
	bN = *(*int32)(unsafe.Add(a, uint32(dm)))
	if bN == 0 {
		goto a
	}
	dn = 32 - dl
	if P != 0 {
		goto bx
	}
	do = 0
by:
	dp = P + do<<2
	if bN&-2 != aL {
		goto t
	}
	aM = dp + bM*24
	ga = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ga != w {
		goto t
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if g2 != 0 {
		goto t
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if gb == I {
		aO = aM
		dz = bN
		dA = dm
		goto B
	}
t:
	dq = -1
	dr = int32(int64(dq<<(uint(dn)%32)) ^ int64(dq))
	ds = dr & (bM + 1)
	dt = P + ds<<2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du == 0 {
		goto a
	}
	bO = 2
	bP = ds
	bQ = du
	dv = dt
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ&-2 != aL {
		goto u
	}
	aN = dp + bP*24
	gc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if gc != w {
		goto u
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if g3 != 0 {
		goto u
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if gd == I {
		aO = aN
		dz = bQ
		dA = dv
		goto B
	}
u:
	dw = (bP + bO) & dr
	dx = P + dw<<2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	if dy != 0 {
		bO = bO + 1
		bP = dw
		bQ = dy
		dv = dx
		goto bz
	}
	goto a
aZ:
	bc = cv
	goto a0
a1:
	cw = bc
	goto a2
a3:
	cy = base.B2i32(uint32(cx) <= 13)
	goto a4
a5:
	fe = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if fe == 0 {
		goto bu
	}
	goto a6
a8:
	az = d + 28
	goto q
a9:
	cz = 0
	ff = m.G0
	cA = 32
	j = ff - cA
	m.G0 = j
	cB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cz
	cC = d + cA
	m.StepsLeft = b - 1
	cD = Fn7352(m, cB, j+8)
	a = m.M
	b = m.StepsLeft
	if cD == cz {
		ay = cC
		goto v
	}
	y = cB
	J = cD
	aq = cC
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+24)))
	if uint32((fh-1)&255) < 2 {
		ay = aq
		goto v
	}
	fi = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(J)+280)), base.Ui32(int32(1))))
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)+276))))
	ar = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if ar != 0 {
		goto bB
	}
bC:
	fm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(J)+280)), base.Ui32(int32(1))))
j:
	bj = *(*int32)(unsafe.Add(a, uint32(aq)))
	cH = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	m.StepsLeft = b - 1
	cI = Fn7352(m, cH, j+8)
	a = m.M
	b = m.StepsLeft
	if cI != 0 {
		y = cH
		J = cI
		aq = bj
		goto bA
	}
	ay = bj
v:
	fr = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	m.StepsLeft = b - 1
	fs = Fn7170(m, fr)
	a = m.M
	b = m.StepsLeft
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	m.G0 = j + 32
	fx = *(*int32)(unsafe.Add(a, uint32(fw+56)))
	az = fx + 836
	goto q
a7:
	az = d + 12
	goto q
bD:
	m.StepsLeft = b - 1
	Fn10874(m, z, au)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	m.StepsLeft = b - 1
	Fn10874(m, K, ar)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	fn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(J)+280)), base.Ui32(int32(1))))
	au = *(*int32)(unsafe.Add(a, uint32(p)+132))
	if au == 0 {
		goto j
	}
	fo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	av = y - fo
	fp = *(*int32)(unsafe.Add(a, uint32(p)+128))
	aw = 0
	bg = au
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(uint32(bg-aw)>>1) + aw
	if uint32(au) <= uint32(z) {
		goto bD
	}
	ax = *(*int32)(unsafe.Add(a, uint32(fp+z<<2)))
	if ax != av {
		goto bH
	}
	cF = 12
	m.StepsLeft = b - 1
	Fn7090(m, j+cF, p+104, z, p+84)
	a = m.M
	b = m.StepsLeft
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+20)))
	if uint32(cF) < uint32(cG) {
		goto j
	}
	if int32(1)<<(uint(cG)%32)&4246 != 0 {
		ay = aq
		goto v
	}
	goto j
bB:
	fj = *(*int32)(unsafe.Add(a, uint32(cE)))
	as = 0
	bd = ar
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(uint32(bd-as)>>1) + as
	if uint32(ar) <= uint32(K) {
		goto bE
	}
	p = *(*int32)(unsafe.Add(a, uint32(fj+K<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fk = base.B2i32(uint32(y) < uint32(at))
	if fk == 0 {
		goto bJ
	}
bK:
	if uint32(y) < uint32(at) {
		goto bL
	}
	be = bd
bM:
	if uint32(y) < uint32(at) {
		goto bN
	}
	bf = K + 1
bO:
	if be != bf {
		as = bf
		bd = be
		goto bI
	}
	goto bC
bJ:
	fl = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(y) < uint32(at+fl) {
		goto bF
	}
	goto bK
bL:
	be = K
	goto bM
bN:
	bf = as
	goto bO
bH:
	fq = base.B2i32(uint32(av) < uint32(ax))
	if uint32(av) < uint32(ax) {
		goto bP
	}
	bh = bg
bQ:
	if uint32(av) < uint32(ax) {
		goto bR
	}
	bi = z + 1
bS:
	if bh != bi {
		aw = bi
		bg = bh
		goto bG
	}
	goto j
bP:
	bh = z
	goto bQ
bR:
	bi = aw
	goto bS
bb:
	aJ = d + 28
	goto r
bc:
	cJ = 0
	fC = m.G0
	cK = 32
	k = fC - cK
	m.G0 = k
	cL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cJ
	cM = d + cK
	m.StepsLeft = b - 1
	cN = Fn7352(m, cL, k+8)
	a = m.M
	b = m.StepsLeft
	if cN == cJ {
		aI = cM
		goto w
	}
	A = cL
	L = cN
	aA = cM
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+24)))
	if uint32((fE-1)&255) < 2 {
		aI = aA
		goto w
	}
	fF = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(L)+280)), base.Ui32(int32(1))))
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+276))))
	aB = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if aB != 0 {
		goto bU
	}
bV:
	fJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(L)+280)), base.Ui32(int32(1))))
k:
	bq = *(*int32)(unsafe.Add(a, uint32(aA)))
	cR = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	m.StepsLeft = b - 1
	cS = Fn7352(m, cR, k+8)
	a = m.M
	b = m.StepsLeft
	if cS != 0 {
		A = cR
		L = cS
		aA = bq
		goto bT
	}
	aI = bq
w:
	fO = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	fP = Fn7170(m, fO)
	a = m.M
	b = m.StepsLeft
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	m.G0 = k + 32
	fU = *(*int32)(unsafe.Add(a, uint32(fT+56)))
	aJ = fU + 836
	goto r
ba:
	aJ = d + 12
	goto r
bW:
	m.StepsLeft = b - 1
	Fn10874(m, B, aE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn10874(m, N, aB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	fK = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(L)+280)), base.Ui32(int32(1))))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if aE == 0 {
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aF = A - fL
	fM = *(*int32)(unsafe.Add(a, uint32(q)+128))
	aG = 0
	bn = aE
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(uint32(bn-aG)>>1) + aG
	if uint32(aE) <= uint32(B) {
		goto bW
	}
	aH = *(*int32)(unsafe.Add(a, uint32(fM+B<<2)))
	if aH != aF {
		goto b0
	}
	cP = 12
	m.StepsLeft = b - 1
	Fn7090(m, k+cP, q+104, B, q+84)
	a = m.M
	b = m.StepsLeft
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if uint32(cP) < uint32(cQ) {
		goto k
	}
	if int32(1)<<(uint(cQ)%32)&4246 != 0 {
		aI = aA
		goto w
	}
	goto k
bU:
	fG = *(*int32)(unsafe.Add(a, uint32(cO)))
	aC = 0
	bk = aB
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(uint32(bk-aC)>>1) + aC
	if uint32(aB) <= uint32(N) {
		goto bX
	}
	q = *(*int32)(unsafe.Add(a, uint32(fG+N<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fH = base.B2i32(uint32(A) < uint32(aD))
	if fH == 0 {
		goto b2
	}
b3:
	if uint32(A) < uint32(aD) {
		goto b4
	}
	bl = bk
b5:
	if uint32(A) < uint32(aD) {
		goto b6
	}
	bm = N + 1
b7:
	if bl != bm {
		aC = bm
		bk = bl
		goto b1
	}
	goto bV
b2:
	fI = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(A) < uint32(aD+fI) {
		goto bY
	}
	goto b3
b4:
	bl = N
	goto b5
b6:
	bm = aC
	goto b7
b0:
	fN = base.B2i32(uint32(aF) < uint32(aH))
	if uint32(aF) < uint32(aH) {
		goto b8
	}
	bo = bn
b9:
	if uint32(aF) < uint32(aH) {
		goto ca
	}
	bp = B + 1
cb:
	if bo != bp {
		aG = bp
		bn = bo
		goto bZ
	}
	goto k
b8:
	bo = B
	goto b9
ca:
	bp = aG
	goto cb
bd:
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	goto s
be:
	cX = int32(1) << (uint(cW) % 32)
	goto bf
bg:
	aK = cY
	goto bh
C:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if uint32(c8) < 2 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	bI = r & -1048576
	fY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if fY != 0 {
		goto c
	}
	da = bI - -64
	fZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(da+int32(uint32(r)>>6)&16380-256)))))
	db = int32(uint32(r) >> 3)
	if int32(uint32(fZ)>>(uint(db)%32))&1 != 0 {
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+32))
	f0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ)+8))))
	if f0 != 0 {
		goto cc
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if f4 == 1 {
		goto c
	}
	df = 1
	dg = db&131071 + df
	f5 = 0
	f6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(da+int32(uint32(dg)>>3)&32764-256)))))
	if int32(uint32(f6)>>(uint(dg)%32))&df == f5 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3593(m, r)
	a = m.M
	b = m.StepsLeft
c:
	goto s
bi:
	fW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if fW == bt {
		bH = bv
		c8 = bx
		c9 = bw
		goto C
	}
	goto bj
bl:
	fX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if fX == bt {
		bH = bB
		c8 = bC
		c9 = c5
		goto C
	}
	goto bm
cc:
	f1 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	dc = 7
	dd = r & dc
	if dd == dc {
		goto cd
	}
	de = dd
ce:
	m.StepsLeft = b - 1
	Fn3508(m, f1, r&-8, de)
	a = m.M
	b = m.StepsLeft
	goto s
cd:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2<<2)+uint32(_consts[12])))
	de = f3
	goto ce
bv:
	aL = dj
	goto bw
bx:
	do = int32(1) << (uint(dn) % 32)
	goto by
B:
	if uint32(dz) < 2 {
		goto a
	}
	Q = e + 88
	f = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if f == 0 {
		goto d
	}
	bR = f & -1048576
	ge = *(*int32)(unsafe.Add(a, uint32(bR)))
	if ge != 0 {
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bR)+32))
	gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gf)+8))))
	if gg != 0 {
		goto cf
	}
	dC = bR - -64
	gn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dC+int32(uint32(f)>>6)&16380-256)))))
	dD = int32(uint32(f) >> 3)
	if int32(uint32(gn)>>(uint(dD)%32))&1 != 0 {
		goto d
	}
	dE = 1
	dF = dD&131071 + dE
	gp = 0
	gq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dC+int32(uint32(dF)>>3)&32764-256)))))
	if int32(uint32(gq)>>(uint(dF)%32))&dE == gp {
		goto d
	}
	dG = 7
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	dH = *(*int32)(unsafe.Add(a, uint32(gr<<2)+uint32(_consts[12])))
	if uint32(dG) <= uint32(dH) {
		goto cg
	}
	dI = dH
ch:
	bS = f | dI
	bT = 0
	gs = m.G0
	l = gs - 16
	m.G0 = l
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(bT)
	gt = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gt+172)))
	if dJ != 0 {
		goto ci
	}
	dM = bT
cj:
	bV = bS & -1048576
	gu = *(*int32)(unsafe.Add(a, uint32(bV)))
	if gu == 0 {
		goto ck
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bS&-8-8)))
	dN = gv & -4
cl:
	gw = *(*int32)(unsafe.Add(a, uint32(dN)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	if gx != 1 {
		goto cm
	}
	dP = dM
cn:
	if dP == 0 {
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bW == 0 {
		goto D
	}
	gC = 8
	gD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bW)+8))))
	gE = gD - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bW)+8)), uint32(gE))
D:
	m.G0 = l + 16
d:
	dR = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dR
	dS = 16
	g4 = *(*int64)(unsafe.Add(a, uint32(dR+dS)))
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(g4)
	aP = c + 24
	m.StepsLeft = b - 1
	Fn6504(m, e+120, aP)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(aO) | base.I64_extend_i32_u(dA)<<32
	gF = m.G0
	D = gF - dS
	m.G0 = D
	bX = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if gG&1 != 0 {
		goto co
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(bX))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(aP)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	if dY == dW {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(dY&-1048576)))
	if S == 0 {
		goto e
	}
	dZ = dX + 16
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = dZ
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(S)+273)))
	if gK != 1 {
		goto e
	}
	gL = *(*int32)(unsafe.Add(a, uint32(S)+156))
	if dZ == gL {
		goto cp
	}
	m.StepsLeft = b - 1
	Fn1413(m, S+128, D+12)
	a = m.M
	b = m.StepsLeft
e:
	gM = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = gM - 1
	m.G0 = D + 16
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	gO = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if gO != 0 {
		goto cq
	}
	aQ = 0
cr:
	if uint32(aQ) < 5 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if uint32(int32(uint32(aQ)>>2)) < uint32(gP) {
		goto a
	}
	m.StepsLeft = b - 1
	gQ = Fn6506(m, Q, int32(uint32(aQ)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
cf:
	gh = 0
	dB = f & -1048576
	gi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dB|int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(gi)>>(uint(int32(uint32(f)>>3))%32))&1 == gh {
		goto cs
	}
ct:
	goto d
cs:
	gj = *(*int32)(unsafe.Add(a, uint32(dB)+32))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl<<2)+uint32(_consts[12])))
	m.StepsLeft = b - 1
	Fn3508(m, gk, f, gm)
	a = m.M
	b = m.StepsLeft
	goto ct
cg:
	dI = dG
	goto ch
ci:
	bU = *(*int32)(unsafe.Add(a, uint32(dJ)+76))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bU
	if bU != 0 {
		goto cu
	}
cv:
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(dL)
	dM = dL
	goto cj
cu:
	dK = 0
	m.StepsLeft = b - 1
	Fn1154(m, bU, 8495374, dK, l+8, 31, dK)
	a = m.M
	b = m.StepsLeft
	goto cv
cw:
	dQ = 0
	m.StepsLeft = b - 1
	Fn10874(m, dQ, dQ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	dN = bV + 32
	goto cl
cm:
	dO = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(dO)+3444))
	if gy == 0 {
		goto cw
	}
	gz = *(*int32)(unsafe.Add(a, uint32(dO)+3440))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	m.StepsLeft = b - 1
	Fn3524(m, gA, bS)
	a = m.M
	b = m.StepsLeft
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	dP = gB
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(bX))) = 1
	dT = *(*int32)(unsafe.Add(a, uint32(aP)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	if dU == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(dU&-1048576)))
	if R == 0 {
		goto l
	}
	dV = dT + 16
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dV
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(R)+273)))
	if gH != 1 {
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(R)+156))
	if dV == gI {
		goto cx
	}
	m.StepsLeft = b - 1
	Fn1413(m, R+128, D+8)
	a = m.M
	b = m.StepsLeft
l:
	gJ = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = gJ + 1
	goto e
cx:
	*(*int32)(unsafe.Add(a, uint32(R)+156)) = 0
	goto l
cp:
	*(*int32)(unsafe.Add(a, uint32(S)+156)) = 0
	goto e
cq:
	aQ = int32(1) << (uint(32-gN) % 32)
	goto cr
M:
	m.StepsLeft = b - 1
	Fn6512(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+4)))
	d2 = d1
	b0 = gX
	goto N
O:
	d3 = base.B2i32(uint32(b0) <= 13)
	goto P
Q:
	gY = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	if gY == 0 {
		goto b
	}
	goto R
K:
	d5 = 28
	goto L
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, g, h, dd, be, bf, de, df, bg, bh, N, dg, bi, bj, dh int32
	var D, di, as, E, dj, at, bk, bl, dk, bm, bn, dl, dm, dn, c, do int32
	var dp, bo, O, s, dq, bp, bq, dr, br, bs, ds, bt, bu, bv, au, bw int32
	var k, bx, av, i, by, aw, P, Q, dt, ax, R, du, ay, S, dv, az int32
	var aA, bz, T, U, V, bA, dw, dx, aB, dy, dz, aC, aD, bB, aE, dA int32
	var dB, bC, bD, dC, bE, bF, t, dD, bG, bH, dE, F, dF, aF, G, dG int32
	var aG, bI, bJ, dH, bK, bL, dI, dJ, dK, d, dL, dM, bM, W, u, dN int32
	var bN, bO, dO, bP, bQ, dP, bR, bS, bT, aH, bU, l, v, aI, j, dQ int32
	var aJ, p, aK, dR, X, aL, bV, dS, aM, bW, Y, aN, bX, Z, q, bY int32
	var bZ, aa, b0, H, dT, ab, dU, aO, b1, dV, dW, b2, b3, dX, dY, b4 int32
	var b5, dZ, d0, aP, b6, b7, aQ, ac, b8, d1, d2, b9, ca, cb, cc, cd int32
	var d3, ce, cf, ad, d4, cg, ch, d5, I, d6, aR, J, d7, aS, ci, cj int32
	var d8, ck, cl, d9, ea, eb, e, ec, ed, cm, ae, w, ee, cn, co, ef int32
	var cp, cq, eg, cr, cs, ct, aT, cu, n, cv, cw, aU, x, cx, aV, af int32
	var eh, ei, aW, y, cy, ej, aX, cz, aY, ag, cA, aZ, ah, ai, r, aj int32
	var cB, ek, cC, cD, el, a0, cE, a1, a2, cF, ak, cG, al, a3, cH, am int32
	var em, en, cI, cJ, eo, ep, cK, cL, eq, er, a4, cM, es, et, a5, cN int32
	var cO, cP, an, a6, cQ, eu, ev, cR, cS, ew, ao, cT, ex, cU, cV, ey int32
	var cW, ap, aq, ez, cX, cY, eA, K, eB, a7, L, eC, a8, cZ, c0, eD int32
	var c1, c2, eE, eF, eG, f, eH, eI, c3, ar, z, eJ, c4, c5, eK, c6 int32
	var c7, eL, c8, c9, da, a9, db, o, dc, eM, ba, bb, bc, bd, A int32
	_, _ = df, d3
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if g == 0 {
		A = B
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if h == 0 {
		goto w
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)))
	be = 8
	bf = dd & be
	de = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if de&be == 0 {
		goto x
	}
	if bf != 0 {
		goto y
	}
	bE = l2
	bF = l1
z:
	if uint32(h) < uint32(g) {
		goto A
	}
	t = h
B:
	if 32769 <= uint32(t) {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1313)))
	if 0 < uint32(dF) {
		goto D
	}
	m.StepsLeft = b - 1
	dK = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	d = dK
c:
	if d != 0 {
		goto E
	}
F:
	bU = 0
G:
	l = bU
d:
	if l == 0 {
		A = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bF)))
	j = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if uint32(v) < uint32(j) {
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(v) < 3 {
		goto H
	}
	aJ = dQ
I:
	if aJ != 0 {
		goto J
	}
	p = 4
K:
	aK = *(*int32)(unsafe.Add(a, uint32(bE)))
	dR = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	X = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if uint32(X) < 3 {
		goto L
	}
	aL = dR
M:
	if j == 0 {
		goto p
	}
	bV = j << 2
	if bV != 0 {
		goto N
	}
O:
	Y = p
	aN = j - 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX - 1
	if bX != 0 {
		goto p
	}
	if aN != 0 {
		Y = Y + 4
		aN = aN - 1
		goto P
	}
p:
	if aL != 0 {
		goto Q
	}
	Z = 4
R:
	if uint32(j) < uint32(X) {
		goto S
	}
	q = X
T:
	if q == 0 {
		goto q
	}
	bY = q & 3
	bZ = 0
	if 4 <= uint32(q) {
		goto U
	}
	b6 = bZ
V:
	b7 = b6 << 2
	aQ = Z + b7
	ac = p + b7
	b8 = bY
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = d1 ^ d2
	b9 = 4
	ca = b8 - 1
	if ca != 0 {
		aQ = aQ + b9
		ac = ac + b9
		b8 = ca
		goto W
	}
q:
	cb = X - q
	if cb != v-j {
		goto e
	}
	if j == v {
		goto r
	}
	cc = cb << 2
	if cc == 0 {
		goto r
	}
	cd = 2
	base.MemoryCopy(m, p+j<<(uint(cd)%32), Z+q<<(uint(cd)%32), cc)
r:
	if v == 0 {
		goto X
	}
	ao = p
	cT = v
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	cU = ex + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cU
	if cU != 0 {
		goto Z
	}
	cV = cT - 1
	if cV != 0 {
		ao = ao + 4
		cT = cV
		goto Y
	}
X:
	cW = 0
	ap = t & 134217727
	aq = ap + 1
	if 32769 <= uint32(aq) {
		goto aa
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1313)))
	if uint32(cW) < uint32(eB) {
		goto ab
	}
	m.StepsLeft = b - 1
	eG = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	f = eG
f:
	if f != 0 {
		goto ac
	}
ad:
	db = 0
ae:
	o = db
g:
	if o == 0 {
		A = cW
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(dc) <= uint32(ap) {
		goto af
	}
	eM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(dc) < 3 {
		goto ag
	}
	ba = eM
ah:
	if ba != 0 {
		goto ai
	}
	bb = 4
aj:
	bc = ap << 2
	*(*int32)(unsafe.Add(a, uint32(bb+bc))) = 1
	bd = 0
	if base.B2i32(ap == bd)|base.B2i32(bc == bd) == bd {
		goto ak
	}
al:
	A = o
a:
	m.StepsLeft = b
	return A
e:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8618966
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619111
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return C
y:
	d3 = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto am
	}
	ce = C
an:
	cf = 0
	ad = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if 32769 <= uint32(ad) {
		goto ao
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1313)))
	if uint32(cf) < uint32(d6) {
		goto ap
	}
	m.StepsLeft = b - 1
	eb = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	e = eb
h:
	if e != 0 {
		goto aq
	}
ar:
	cu = 0
as:
	n = cu
i:
	if n == 0 {
		A = cf
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(g) < uint32(h) {
		goto at
	}
	cw = l1
au:
	aU = *(*int32)(unsafe.Add(a, uint32(cw)))
	x = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if cv != x {
		goto e
	}
	if uint32(g) < uint32(h) {
		goto av
	}
	cx = l2
aw:
	aV = *(*int32)(unsafe.Add(a, uint32(cx)))
	af = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(cv) < 3 {
		goto ax
	}
	aW = ei
ay:
	if aW != 0 {
		goto az
	}
	y = 4
aA:
	if x == 0 {
		goto s
	}
	cy = x << 2
	if cy != 0 {
		goto aB
	}
aC:
	aY = x - 1
	ag = y
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = cA - 1
	if cA != 0 {
		goto s
	}
	if aY != 0 {
		aY = aY - 1
		ag = ag + 4
		goto aD
	}
s:
	if uint32(x) < uint32(af) {
		goto b
	}
	if af != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if bf != 0 {
		goto aG
	}
	df = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto aH
	}
	bg = C
aI:
	bh = 0
	N = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if 32769 <= uint32(N) {
		goto aJ
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1313)))
	if uint32(bh) < uint32(di) {
		goto aK
	}
	m.StepsLeft = b - 1
	dn = Fn3396(m, l0, 42)
	a = m.M
	b = m.StepsLeft
	c = dn
j:
	if c != 0 {
		goto aL
	}
aM:
	bw = 0
aN:
	k = bw
k:
	if k == 0 {
		A = bh
		goto a
	}
	if uint32(g) < uint32(h) {
		goto aO
	}
	bx = l2
aP:
	av = *(*int32)(unsafe.Add(a, uint32(bx)))
	i = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if uint32(g) < uint32(h) {
		goto aQ
	}
	by = l1
aR:
	aw = *(*int32)(unsafe.Add(a, uint32(by)))
	P = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if uint32(P) < uint32(i) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(Q) < uint32(i) {
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(P) < 3 {
		goto aS
	}
	ax = dt
aT:
	if ax != 0 {
		goto aU
	}
	R = 4
aV:
	du = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(Q) < 3 {
		goto aW
	}
	ay = du
aX:
	if ay != 0 {
		goto aY
	}
	S = 4
aZ:
	if i == 0 {
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(i) < 3 {
		goto a0
	}
	az = dv
a1:
	if az != 0 {
		goto a2
	}
	aA = 4
a3:
	bz = 0
	if i != 1 {
		goto a4
	}
	bB = bz
a5:
	aE = bB << 2
	dA = *(*int32)(unsafe.Add(a, uint32(aE+R)))
	dB = *(*int32)(unsafe.Add(a, uint32(aE+aA)))
	*(*int32)(unsafe.Add(a, uint32(S+aE))) = dA ^ dB
t:
	if Q != P {
		goto e
	}
	if i == P {
		goto u
	}
	bC = (Q - i) << 2
	if bC == 0 {
		goto u
	}
	bD = i << 2
	base.MemoryCopy(m, S+bD, bD+R, bC)
u:
	m.StepsLeft = b - 1
	dC = Fn5355(m, l0, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return dC
aG:
	bE = l1
	bF = l2
	goto z
aH:
	bg = B
	goto aI
aJ:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dg + bi
	bj = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bj)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dh - bi
	k = bj
	goto k
aK:
	as = D + 1424
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	bk = at + 24
	if !(uint32(bk) <= uint32(dj)) {
		m.StepsLeft = b - 1
		dm = Fn3395(m, l0, 1, 42, 16, as)
		a = m.M
		b = m.StepsLeft
		c = dm
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = as | bl
	dk = *(*int32)(unsafe.Add(a, uint32(D)+1440))
	bm = dk + bl
	*(*int32)(unsafe.Add(a, uint32(D)+1440)) = bm
	bn = at + 8
	if bm != 200 {
		c = bn
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(E)+156))
	*(*int32)(unsafe.Add(a, uint32(D)+1432)) = dl
	*(*int32)(unsafe.Add(a, uint32(E)+156)) = as
	c = bn
	goto j
aL:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	do = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(do))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	if uint32(N) < 3 {
		bw = c
		goto aN
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bo = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	O = (N<<2 + 7) & 524280
	if base.B2i32(bo == 0)|base.B2i32(1024 < uint32(O)) != 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	bq = bp + O
	if uint32(dq) < uint32(bq) {
		goto a6
	}
	bt = bp
	bu = bq
a7:
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	k = c
	goto k
l:
	m.StepsLeft = b - 1
	bv = Fn3406(m, dp+996, O, base.B2i32(bo != 0))
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(au))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	goto aM
a6:
	m.StepsLeft = b - 1
	dr = Fn3680(m, s)
	a = m.M
	b = m.StepsLeft
	if dr != 99 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = br + O
	ds = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(ds) < uint32(bs) {
		goto l
	}
	bt = br
	bu = bs
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	k = c
	goto k
aO:
	bx = l1
	goto aP
aQ:
	by = l2
	goto aR
aS:
	ax = aw + 8
	goto aT
aU:
	R = ax
	goto aV
aW:
	ay = k + 8
	goto aX
aY:
	S = ay
	goto aZ
a0:
	az = av + 8
	goto a1
a2:
	aA = az
	goto a3
a4:
	T = aA
	U = R
	V = S
	bA = bz
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	dx = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(V))) = dw ^ dx
	aB = 4
	dy = *(*int32)(unsafe.Add(a, uint32(U+aB)))
	dz = *(*int32)(unsafe.Add(a, uint32(T+aB)))
	*(*int32)(unsafe.Add(a, uint32(V+aB))) = dy ^ dz
	aC = 8
	aD = bA + 2
	if i&-2 != aD {
		T = T + aC
		U = U + aC
		V = V + aC
		bA = aD
		goto a9
	}
	if i&1 == 0 {
		goto t
	}
	bB = aD
	goto a5
A:
	t = g
	goto B
C:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dD + bG
	bH = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, bH)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dE - bG
	l = bH
	goto d
D:
	aF = F + 1424
	G = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	bI = aG + 24
	if !(uint32(bI) <= uint32(dG)) {
		m.StepsLeft = b - 1
		dJ = Fn3395(m, l0, 1, 42, 16, aF)
		a = m.M
		b = m.StepsLeft
		d = dJ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bI
	bJ = 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF | bJ
	dH = *(*int32)(unsafe.Add(a, uint32(F)+1440))
	bK = dH + bJ
	*(*int32)(unsafe.Add(a, uint32(F)+1440)) = bK
	bL = aG + 8
	if bK != 200 {
		d = bL
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(G)+156))
	*(*int32)(unsafe.Add(a, uint32(F)+1432)) = dI
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = aF
	d = bL
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	dL = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(dL))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	if uint32(t) < 3 {
		bU = d
		goto G
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bM = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	W = (t<<2 + 7) & 524280
	if base.B2i32(bM == 0)|base.B2i32(1024 < uint32(W)) != 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	bO = bN + W
	if uint32(dN) < uint32(bO) {
		goto ba
	}
	bR = bN
	bS = bO
bb:
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bR
	l = d
	goto d
m:
	m.StepsLeft = b - 1
	bT = Fn3406(m, dM+996, W, base.B2i32(bM != 0))
	a = m.M
	b = m.StepsLeft
	if bT != 0 {
		goto bc
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(aH))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	goto F
ba:
	m.StepsLeft = b - 1
	dO = Fn3680(m, u)
	a = m.M
	b = m.StepsLeft
	if dO != 99 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	bQ = bP + W
	dP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(dP) < uint32(bQ) {
		goto m
	}
	bR = bP
	bS = bQ
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bT
	l = d
	goto d
H:
	aJ = l + 8
	goto I
J:
	p = aJ
	goto K
L:
	aL = aK + 8
	goto M
N:
	dS = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if uint32(j) < 3 {
		goto bd
	}
	aM = dS
be:
	if aM != 0 {
		goto bf
	}
	bW = 4
bg:
	base.MemoryCopy(m, p, bW, bV)
	goto O
bd:
	aM = aI + 8
	goto be
bf:
	bW = aM
	goto bg
Q:
	Z = aL
	goto R
S:
	q = j
	goto T
U:
	aa = 0
	b0 = bZ
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = p + aa
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	ab = aa + Z
	dU = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(H))) = dT ^ dU
	aO = 4
	b1 = H + aO
	dV = *(*int32)(unsafe.Add(a, uint32(b1)))
	dW = *(*int32)(unsafe.Add(a, uint32(ab+aO)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = dV ^ dW
	b2 = 8
	b3 = H + b2
	dX = *(*int32)(unsafe.Add(a, uint32(b3)))
	dY = *(*int32)(unsafe.Add(a, uint32(ab+b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dX ^ dY
	b4 = 12
	b5 = H + b4
	dZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ab+b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = dZ ^ d0
	aP = b0 + aO
	if q&-4 != aP {
		aa = aa + 16
		b0 = aP
		goto bh
	}
	if bY == 0 {
		goto q
	}
	b6 = aP
	goto V
am:
	ce = B
	goto an
ao:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = d4 + cg
	ch = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, ch)
	a = m.M
	b = m.StepsLeft
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = d5 - cg
	n = ch
	goto i
ap:
	aR = I + 1424
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(J)))
	ci = aS + 24
	if !(uint32(ci) <= uint32(d7)) {
		m.StepsLeft = b - 1
		ea = Fn3395(m, l0, 1, 42, 16, aR)
		a = m.M
		b = m.StepsLeft
		e = ea
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR | cj
	d8 = *(*int32)(unsafe.Add(a, uint32(I)+1440))
	ck = d8 + cj
	*(*int32)(unsafe.Add(a, uint32(I)+1440)) = ck
	cl = aS + 8
	if ck != 200 {
		e = cl
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+156))
	*(*int32)(unsafe.Add(a, uint32(I)+1432)) = d9
	*(*int32)(unsafe.Add(a, uint32(J)+156)) = aR
	e = cl
	goto h
aq:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	ec = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(ec))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	if uint32(ad) < 3 {
		cu = e
		goto as
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cm = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	ae = (ad<<2 + 7) & 524280
	if base.B2i32(cm == 0)|base.B2i32(1024 < uint32(ae)) != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ee = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	co = cn + ae
	if uint32(ee) < uint32(co) {
		goto bi
	}
	cr = cn
	cs = co
bj:
	*(*int32)(unsafe.Add(a, uint32(w))) = cs
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cr
	n = e
	goto i
n:
	m.StepsLeft = b - 1
	ct = Fn3406(m, ed+996, ae, base.B2i32(cm != 0))
	a = m.M
	b = m.StepsLeft
	if ct != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(aT))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	goto ar
bi:
	m.StepsLeft = b - 1
	ef = Fn3680(m, w)
	a = m.M
	b = m.StepsLeft
	if ef != 99 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	cq = cp + ae
	eg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(eg) < uint32(cq) {
		goto n
	}
	cr = cp
	cs = cq
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ct
	n = e
	goto i
at:
	cw = l2
	goto au
av:
	cx = l1
	goto aw
ax:
	aW = n + 8
	goto ay
az:
	y = aW
	goto aA
aB:
	ej = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(x) < 3 {
		goto bl
	}
	aX = ej
bm:
	if aX != 0 {
		goto bn
	}
	cz = 4
bo:
	base.MemoryCopy(m, y, cz, cy)
	goto aC
bl:
	aX = aU + 8
	goto bm
bn:
	cz = aX
	goto bo
bp:
	el = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = el ^ (cB - 1)
	if ai == 0 {
		goto v
	}
	a0 = 0
	cE = 1
	a1 = a0 - ai
	if uint32(a1) <= uint32(cE) {
		goto bq
	}
	a2 = a1
br:
	cF = a2 & 3
	if 4 <= uint32(a1) {
		goto bs
	}
	cN = a0
bt:
	cO = cN << 2
	cP = 4
	an = y + cO + r + cP
	a6 = cO + ah + r + cP
	cQ = cF
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a6)))
	ev = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = eu ^ ev
	cR = 4
	cS = cQ - 1
	if cS != 0 {
		an = an + cR
		a6 = a6 + cR
		cQ = cS
		goto bu
	}
v:
	m.StepsLeft = b - 1
	ew = Fn5355(m, l0, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ew
aE:
	if uint32(af) < 3 {
		goto bv
	}
	aZ = eh
bw:
	if aZ != 0 {
		goto bx
	}
	ah = 4
by:
	ai = 1 - af
	r = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = r + y
	cB = *(*int32)(unsafe.Add(a, uint32(r+ah)))
	if cB != 0 {
		goto bp
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ek ^ -1
	cC = 1
	cD = ai + cC
	if cD != cC {
		ai = cD
		r = r + 4
		goto bz
	}
	goto aF
bv:
	aZ = aV + 8
	goto bw
bx:
	ah = aZ
	goto by
bq:
	a2 = cE
	goto br
bs:
	ak = r
	cG = a0
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = ak + y
	a3 = 4
	cH = al + a3
	am = ak + ah
	em = *(*int32)(unsafe.Add(a, uint32(am+a3)))
	en = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = em ^ en
	cI = 8
	cJ = al + cI
	eo = *(*int32)(unsafe.Add(a, uint32(am+cI)))
	ep = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eo ^ ep
	cK = 12
	cL = al + cK
	eq = *(*int32)(unsafe.Add(a, uint32(am+cK)))
	er = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = eq ^ er
	a4 = 16
	cM = al + a4
	es = *(*int32)(unsafe.Add(a, uint32(am+a4)))
	et = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = es ^ et
	a5 = cG + a3
	if a2&-4 != a5 {
		ak = ak + a4
		cG = a5
		goto bA
	}
	if cF == 0 {
		goto v
	}
	cN = a5
	goto bt
Z:
	m.StepsLeft = b - 1
	ey = Fn5355(m, l0, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return ey
aa:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ez + cX
	cY = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 695, cY)
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eA - cX
	o = cY
	goto g
ab:
	a7 = K + 1424
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	cZ = a8 + 24
	if !(uint32(cZ) <= uint32(eC)) {
		m.StepsLeft = b - 1
		eF = Fn3395(m, l0, 1, 42, 16, a7)
		a = m.M
		b = m.StepsLeft
		f = eF
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cZ
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 | c0
	eD = *(*int32)(unsafe.Add(a, uint32(K)+1440))
	c1 = eD + c0
	*(*int32)(unsafe.Add(a, uint32(K)+1440)) = c1
	c2 = a8 + 8
	if c1 != 200 {
		f = c2
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(L)+156))
	*(*int32)(unsafe.Add(a, uint32(K)+1432)) = eE
	*(*int32)(unsafe.Add(a, uint32(L)+156)) = a7
	f = c2
	goto f
ac:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	eH = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(eH))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	if uint32(aq) < 3 {
		db = f
		goto ae
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c3 = *(*int32)(unsafe.Add(a, uint32(f&-1048576)))
	ar = (aq<<2 + 7) & 524280
	if base.B2i32(c3 == 0)|base.B2i32(1024 < uint32(ar)) != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	c5 = c4 + ar
	if uint32(eJ) < uint32(c5) {
		goto bB
	}
	c8 = c4
	c9 = c5
bC:
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c8
	o = f
	goto g
o:
	m.StepsLeft = b - 1
	da = Fn3406(m, eI+996, ar, base.B2i32(c3 != 0))
	a = m.M
	b = m.StepsLeft
	if da != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a9
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(f))), uint32(a9))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a9
	goto ad
bB:
	m.StepsLeft = b - 1
	eK = Fn3680(m, z)
	a = m.M
	b = m.StepsLeft
	if eK != 99 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	c7 = c6 + ar
	eL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(eL) < uint32(c7) {
		goto o
	}
	c8 = c6
	c9 = c7
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = da
	o = f
	goto g
ag:
	ba = o + 8
	goto ah
ai:
	bb = ba
	goto aj
ak:
	base.MemoryFill(m, bb, int32(0), bc)
	goto al
}
func Fn5502(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bN, k, D, bO, V, ax, bP, J, bQ, c, l, v, ak, bR, w, K int32
	var E, bS, ay, az, N, al, bT, aA, aB, bU, aC, O, am, bV, aD, aE int32
	var aF, r, g, bW, bX, bY, bZ, b0, aG, W, aH, h, d, aI, b1, b2 int32
	var b3, aJ, b4, b5, b6, aK, aL, aM, b7, aN, X, aO, s, b8, aP, b9 int32
	var ca, cb, cc, aQ, aR, aS, Y, aT, cd, aU, aV, ce, an, cf, aW, aX int32
	var cg, aY, ao, aZ, Z, a0, a1, ch, ap, a2, a3, ci, cj, ck, cl, a4 int32
	var P, cm, f, a5, cn, Q, n, a6, co, aa, cp, cq, a7, a8, ab, cr int32
	var o, x, cs, ct, y, L, F, a9, ba, bb, R, aq, cu, bc, bd, be int32
	var bf, S, ar, cv, bg, bh, bi, t, i, bj, cw, cx, cy, cz, bk, ac int32
	var bl, e, j, as, cA, cB, cC, bm, bn, cD, cE, bo, bp, bq, cF, br int32
	var ad, bs, u, cG, bt, cH, cI, cJ, cK, bu, cL, cM, cN, cO, G, cP int32
	var ae, bv, cQ, af, bw, cR, bx, cS, by, cT, ag, cU, bz, cV int32
	var cW, cX, cY, ah, T, ai, p, z, at, bA, H, A, cZ, bB, bC, c0 int64
	var c1, bD, bE, c2, c3, c4, c5, c6, c7, bF, c8, c9, U, aj, q, B int64
	var au, bG, I, C, da, bH, bI, db, dc, bJ, dd, de, av, aw, bK, bL int64
	var bM, df int64
	_, _, _, _, _ = b1, b5, cA, cD, cQ
	bN = m.G0
	k = bN - 32
	m.G0 = k
	D = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if D != 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cm = m.G0
	f = cm - 32
	m.G0 = f
	a5 = l0 + 8
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(P)+740)))
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(cn)
	bF = *(*int64)(unsafe.Add(a, uint32(P)+732))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	c8 = int64(*(*uint16)(unsafe.Add(a, uint32(a5))))
	if c8|(bF^6581877) == 0 {
		goto x
	}
y:
	m.G0 = f + 32
i:
	m.G0 = k + 32
	m.StepsLeft = b
	return
w:
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bO + 1
	V = l1 + 776
	cW = int64(*(*uint16)(unsafe.Add(a, uint32(l1+784))))
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+776))
	if cW|(cX^6581877) != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ax
	m.StepsLeft = b - 1
	bP = Fn1018(m, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bP
	cY = *(*int64)(unsafe.Add(a, uint32(k)+12))
	*(*int64)(unsafe.Add(a, uint32(k))) = cY
	J = k + 22
	bQ = m.G0
	c = bQ - 144
	m.G0 = c
	ah = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ah
	l = c + 124
	v = c + 24
	ak = 0
	bR = m.G0
	w = bR - 16
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	T = *(*int64)(unsafe.Add(a, uint32(v)))
	ai = int64(uint64(T) >> 32)
	K = base.I32_wrap_i64(ai)
	E = base.I32_wrap_i64(T)
	if ai != 2 {
		goto z
	}
	if uint64(T) < 8589934592 {
		goto e
	}
	N = 2
A:
	al = ak
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(E+al))))
	if 26 <= uint32((bT-97)&255) {
		goto e
	}
	aA = al + 1
	if aA != N {
		al = aA
		goto B
	}
	if N != 0 {
		goto C
	}
D:
	aB = N + base.B2i32(ai != 2)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = K - aB
	aF = aB
E:
	*(*int32)(unsafe.Add(a, uint32(v))) = E + aF
	p = *(*int64)(unsafe.Add(a, uint32(v)))
	z = int64(uint64(p) >> 32)
	r = base.I32_wrap_i64(z)
	g = base.I32_wrap_i64(p)
	if p&-4294967296 != 17179869184 {
		goto F
	}
G:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 25 < uint32((bX-65)&255) {
		h = g
		d = r
		H = p
		A = z
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if 25 < uint32((bY-97)&255) {
		h = g
		d = r
		H = p
		A = z
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 25 < uint32((bZ-97)&255) {
		h = g
		d = r
		H = p
		A = z
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 25 < uint32((b0-97)&255) {
		h = g
		d = r
		H = p
		A = z
		goto c
	}
	aG = 4
	if uint32(aG) <= uint32(r) {
		goto H
	}
	W = r
I:
	if W != 0 {
		goto J
	}
K:
	aH = W + base.B2i32(z != 4)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r - aH
	*(*int32)(unsafe.Add(a, uint32(v))) = g + aH
	at = *(*int64)(unsafe.Add(a, uint32(v)))
	bA = int64(uint64(at) >> 32)
	h = base.I32_wrap_i64(at)
	d = base.I32_wrap_i64(bA)
	H = at
	A = bA
c:
	if A != 2 {
		goto L
	}
M:
	b1 = base.B2i32(uint32(d) < 2)
	if uint32(d) < 2 {
		s = d
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 25 < uint32((b2-65)&255) {
		s = d
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 26 <= uint32((b3-65)&255) {
		s = d
		goto a
	}
	if uint32(d) < 2 {
		goto N
	}
	aJ = 2
O:
	X = aJ
	aO = 2
P:
	if X != 0 {
		goto Q
	}
R:
	s = d - X - base.B2i32(aO != d)
a:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(b8)
	cZ = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cZ
	aP = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(aP)
	b9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(aP)
k:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if ca == 0 {
		goto l
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if cb != 0 {
		goto l
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cc)
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+124))
	*(*int64)(unsafe.Add(a, uint32(c))) = c0
	m.StepsLeft = b - 1
	Fn5127(m, J, c)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = c + 144
	a3 = l1 + 784
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(k)+30)))
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(ci)
	c4 = *(*int64)(unsafe.Add(a, uint32(k)+22))
	*(*int64)(unsafe.Add(a, uint32(V))) = c4
	c5 = int64(*(*uint16)(unsafe.Add(a, uint32(a3))))
	c6 = *(*int64)(unsafe.Add(a, uint32(V)))
	if c5|(c6^6581877) != 0 {
		goto j
	}
	cj = 90
	*(*uint16)(unsafe.Add(a, uint32(l1)+784)) = uint16(cj)
	*(*int64)(unsafe.Add(a, uint32(l1)+776)) = 6519658076493344373
j:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(V)+8)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ck)
	c7 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	cl = *(*int32)(unsafe.Add(a, uint32(D)))
	a4 = cl - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(l))) = bC
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(l))) = bB
	goto k
S:
	if ai != 3 {
		goto T
	}
U:
	aC = 3
	if uint32(aC) <= uint32(K) {
		goto V
	}
	O = K
W:
	am = ak
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(E+am))))
	if uint32((bV-97)&255) < 26 {
		goto Y
	}
	goto e
z:
	if uint64(T) < 12884901888 {
		goto n
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bS != 45 {
		goto S
	}
	ay = 2
	if uint32(ay) <= uint32(K) {
		goto Z
	}
	az = K
aa:
	N = az
	goto A
Z:
	az = ay
	goto aa
C:
	base.MemoryCopy(m, w, E, N)
	goto D
T:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	if bU != 45 {
		goto n
	}
	goto U
V:
	O = aC
	goto W
ab:
	if O != 0 {
		goto ac
	}
ad:
	aE = O + base.B2i32(17179869183 < uint64(T))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = K - aE
	aF = aE
	goto E
Y:
	aD = am + 1
	if aD != O {
		am = aD
		goto X
	}
	goto ab
ac:
	base.MemoryCopy(m, w, E, O)
	goto ad
F:
	if uint64(p) < 21474836480 {
		h = g
		d = r
		H = p
		A = z
		goto c
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bW != 45 {
		h = g
		d = r
		H = p
		A = z
		goto c
	}
	goto G
H:
	W = aG
	goto I
J:
	base.MemoryCopy(m, w|3, g, W)
	goto K
ae:
	if A != 3 {
		goto af
	}
ag:
	b5 = base.B2i32(uint32(d) < 3)
	if uint32(d) < 3 {
		s = d
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aK = 48
	aL = 255
	aM = 9
	if base.B2i32(uint32(aM) < uint32((b6-aK)&aL))|base.B2i32(uint32(aM) < uint32((aI-aK)&aL)) != 0 {
		s = d
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 9 < uint32((b7-48)&255) {
		s = d
		goto a
	}
	if uint32(d) < 3 {
		goto ah
	}
	aN = 3
ai:
	X = aN
	aO = 3
	goto P
L:
	if uint64(H) < 12884901888 {
		s = d
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if aI != 45 {
		goto ae
	}
	goto M
N:
	aJ = d
	goto O
af:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if b4 != 45 {
		s = d
		goto a
	}
	goto ag
ah:
	aN = d
	goto ai
Q:
	base.MemoryCopy(m, w|7, h, X)
	goto R
aj:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8585424
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c1 = int64(uint64(ah) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(c)+36)) = uint32(c1)
	aQ = base.I32_wrap_i64(ah)
	if aQ != 0 {
		goto ak
	}
	aR = 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aR
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bD
	bE = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bE
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bD
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(aS)
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aS
	Y = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Y
	aT = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aT
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c2
	m.StepsLeft = b - 1
	Fn2207(m, c+45, c+16, c+48)
	a = m.M
	b = m.StepsLeft
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if cd != 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if Y != aU {
		goto am
	}
an:
	aV = c + 48
	m.StepsLeft = b - 1
	Fn2187(m, c+45, aV)
	a = m.M
	b = m.StepsLeft
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if ce == 0 {
		goto aj
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if 3 < uint32(an) {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	cf = 0
	*(*uint16)(unsafe.Add(a, uint32(J)+8)) = uint16(cf)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	if an != 0 {
		goto ao
	}
ap:
	if aW != 0 {
		goto aq
	}
ar:
	if aX == 0 {
		goto p
	}
	base.MemoryCopy(m, k+29, c+63, aX)
p:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	if aY != 0 {
		goto as
	}
at:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aZ != 0 {
		goto au
	}
	ap = ao
av:
	if ap != aT {
		goto aw
	}
ax:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if a2 == Y {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto m
ak:
	aR = aQ
	goto al
o:
	cg = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(J)+8)) = uint16(cg)
	c3 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(J))) = c3
	goto p
am:
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Y
	goto an
ao:
	base.MemoryCopy(m, J, aV|1, an)
	goto ap
aq:
	base.MemoryCopy(m, k+25, c+58, aW)
	goto ar
as:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	Z = ao
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	if a0 != 0 {
		goto az
	}
aA:
	a1 = Z + 4
	if uint32(a1) < uint32(ao+aZ<<2) {
		Z = a1
		goto ay
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ap = ch
	goto av
az:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto aA
aw:
	m.StepsLeft = b - 1
	Fn1062(m, ap)
	a = m.M
	b = m.StepsLeft
	goto ax
x:
	Q = m.G0
	n = Q + -64
	m.G0 = n
	a6 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a6 == 0 {
		goto aB
	}
	aa = a6
aC:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	switch cp {
	case 0:
		ab = 8637602
		goto f
	case 1:
		goto aD
	case 2:
		goto aE
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = 0
	m.StepsLeft = b - 1
	co = Fn8475(m, Q+-28)
	a = m.M
	b = m.StepsLeft
	aa = co
	goto aC
f:
	m.StepsLeft = b - 1
	cr = Fn1018(m, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = cr
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = ab
	c9 = *(*int64)(unsafe.Add(a, uint32(n)+56))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = c9
	o = Q + -28
	x = Q + -40
	cs = 0
	ct = m.G0
	y = ct - 16
	*(*uint16)(unsafe.Add(a, uint32(y)+8)) = uint16(cs)
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	U = *(*int64)(unsafe.Add(a, uint32(x)))
	aj = int64(uint64(U) >> 32)
	L = base.I32_wrap_i64(aj)
	F = base.I32_wrap_i64(U)
	if aj != 2 {
		goto aF
	}
	if uint64(U) < 8589934592 {
		goto g
	}
	R = 2
aG:
	aq = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aq+F))))
	if 26 <= uint32((cu-97)&255) {
		goto g
	}
	bc = aq + 1
	if bc != R {
		aq = bc
		goto aH
	}
	if R != 0 {
		goto aI
	}
aJ:
	bd = R + base.B2i32(aj != 2)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = L - bd
	bi = bd
aK:
	*(*int32)(unsafe.Add(a, uint32(x))) = bi + F
	q = *(*int64)(unsafe.Add(a, uint32(x)))
	B = int64(uint64(q) >> 32)
	t = base.I32_wrap_i64(B)
	i = base.I32_wrap_i64(q)
	if q&-4294967296 == 17179869184 {
		goto q
	}
	if uint64(q) < 21474836480 {
		e = t
		j = i
		I = q
		C = B
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bj == 95 {
		goto q
	}
	if bj != 45 {
		e = t
		j = i
		I = q
		C = B
		goto d
	}
q:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 25 < uint32((cw-65)&255) {
		e = t
		j = i
		I = q
		C = B
		goto d
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 25 < uint32((cx-97)&255) {
		e = t
		j = i
		I = q
		C = B
		goto d
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if 25 < uint32((cy-97)&255) {
		e = t
		j = i
		I = q
		C = B
		goto d
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if 25 < uint32((cz-97)&255) {
		e = t
		j = i
		I = q
		C = B
		goto d
	}
	bk = 4
	if uint32(bk) <= uint32(t) {
		goto aL
	}
	ac = t
aM:
	if ac != 0 {
		goto aN
	}
aO:
	bl = ac + base.B2i32(B != 4)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t - bl
	*(*int32)(unsafe.Add(a, uint32(x))) = bl + i
	au = *(*int64)(unsafe.Add(a, uint32(x)))
	bG = int64(uint64(au) >> 32)
	e = base.I32_wrap_i64(bG)
	j = base.I32_wrap_i64(au)
	I = au
	C = bG
d:
	if C == 2 {
		goto r
	}
	if uint64(I) < 12884901888 {
		u = e
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if as == 95 {
		goto r
	}
	if as != 45 {
		goto aP
	}
r:
	cA = base.B2i32(uint32(e) < 2)
	if uint32(e) < 2 {
		u = e
		goto b
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 25 < uint32((cB-65)&255) {
		u = e
		goto b
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 26 <= uint32((cC-65)&255) {
		u = e
		goto b
	}
	if uint32(e) < 2 {
		goto aQ
	}
	bm = 2
aR:
	ad = bm
	bs = 2
aS:
	if ad != 0 {
		goto aT
	}
aU:
	u = e - ad - base.B2i32(bs != e)
b:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(y)+8)))
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(cG)
	da = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(o))) = da
	bt = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+17)) = uint16(bt)
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*uint8)(unsafe.Add(a, uint32(o)+19)) = uint8(bt)
s:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+52)))
	if cI != 0 {
		goto aV
	}
	cK = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(cK)
	dc = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dc
aW:
	m.G0 = n - -64
	bu = f + 24
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(cL)
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bJ
	dd = int64(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if dd|(bJ^6581877) == 0 {
		goto aX
	}
aY:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(cN)
	de = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = de
	cO = m.G0
	G = cO - 16
	m.G0 = G
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	ae = G + 8
	if cP != 0 {
		goto aZ
	}
	av = 2
a0:
	bv = base.I32_wrap_i64(av)
	if bv != 0 {
		goto a1
	}
a2:
	*(*uint8)(unsafe.Add(a, uint32(G)+7)) = uint8(av)
	m.StepsLeft = b - 1
	cQ = Fn2193(m, G+7)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G)+7)))
	aw = base.I64_extend_i32_u(af)
	bK = *(*int64)(unsafe.Add(a, _consts[35]))
	if aw == int64(uint64(bK)>>32) {
		goto a3
	}
a4:
	bL = *(*int64)(unsafe.Add(a, _consts[36]))
	if aw == int64(uint64(bL)>>32) {
		goto a5
	}
a6:
	bM = *(*int64)(unsafe.Add(a, _consts[37]))
	if aw == int64(uint64(bM)>>32) {
		goto a7
	}
a8:
	ag = 0
h:
	m.G0 = G + 16
	if base.B2i32(ag == 0) == 0 {
		goto a9
	}
ba:
	bz = P + 732
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	*(*uint16)(unsafe.Add(a, uint32(bz)+8)) = uint16(cV)
	df = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(bz))) = df
	goto y
aD:
	ab = aa + 19
	goto f
aE:
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if a7 != 0 {
		goto bb
	}
	a8 = 8637602
bc:
	ab = a8
	goto f
bb:
	a8 = a7
	goto bc
g:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(o))) = bI
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(o))) = bH
	goto s
bd:
	if aj == 3 {
		goto u
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F)+3)))
	if be == 95 {
		goto u
	}
	if be != 45 {
		goto t
	}
u:
	bf = 3
	if uint32(bf) <= uint32(L) {
		goto be
	}
	S = L
bf:
	ar = 0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ar+F))))
	if uint32((cv-97)&255) < 26 {
		goto bh
	}
	goto g
aF:
	if uint64(U) < 12884901888 {
		goto t
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if base.B2i32(a9 != 95)&base.B2i32(a9 != 45) != 0 {
		goto bd
	}
	ba = 2
	if uint32(ba) <= uint32(L) {
		goto bi
	}
	bb = L
bj:
	R = bb
	goto aG
bi:
	bb = ba
	goto bj
aI:
	base.MemoryCopy(m, y, F, R)
	goto aJ
be:
	S = bf
	goto bf
bk:
	if S != 0 {
		goto bl
	}
bm:
	bh = S + base.B2i32(17179869183 < uint64(U))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = L - bh
	bi = bh
	goto aK
bh:
	bg = ar + 1
	if bg != S {
		ar = bg
		goto bg
	}
	goto bk
bl:
	base.MemoryCopy(m, y, F, S)
	goto bm
aL:
	ac = bk
	goto aM
aN:
	base.MemoryCopy(m, y|3, i, ac)
	goto aO
aP:
	if C == 3 {
		goto v
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if bn == 95 {
		goto v
	}
	if bn != 45 {
		u = e
		goto b
	}
v:
	cD = base.B2i32(uint32(e) < 3)
	if uint32(e) < 3 {
		u = e
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bo = 48
	bp = 255
	bq = 9
	if base.B2i32(uint32(bq) < uint32((cE-bo)&bp))|base.B2i32(uint32(bq) < uint32((as-bo)&bp)) != 0 {
		u = e
		goto b
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32((cF-48)&255) {
		u = e
		goto b
	}
	if uint32(e) < 3 {
		goto bn
	}
	br = 3
bo:
	ad = br
	bs = 3
	goto aS
aQ:
	bm = e
	goto aR
bn:
	br = e
	goto bo
aT:
	base.MemoryCopy(m, y|7, j, ad)
	goto aU
aV:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(n)+44)))
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(cJ)
	db = *(*int64)(unsafe.Add(a, uint32(n)+36))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = db
	m.StepsLeft = b - 1
	Fn5127(m, l0, Q+-56)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	cM = 90
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(cM)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 6519658076493344373
	goto aY
aZ:
	av = 3
	goto a0
a1:
	base.MemoryCopy(m, ae, f, bv)
	goto a2
a3:
	bw = base.I32_wrap_i64(bK)
	m.StepsLeft = b - 1
	cR = Fn1011(m, ae, bw, af)
	a = m.M
	b = m.StepsLeft
	if cR == 0 {
		ag = bw
		goto h
	}
	goto a4
a5:
	bx = base.I32_wrap_i64(bL)
	m.StepsLeft = b - 1
	cS = Fn1011(m, ae, bx, af)
	a = m.M
	b = m.StepsLeft
	if cS == 0 {
		ag = bx
		goto h
	}
	goto a6
a7:
	by = base.I32_wrap_i64(bM)
	m.StepsLeft = b - 1
	cT = Fn1011(m, ae, by, af)
	a = m.M
	b = m.StepsLeft
	if cT == 0 {
		ag = by
		goto h
	}
	goto a8
a9:
	cU = *(*int32)(unsafe.Add(a, uint32(P)+68))
	m.StepsLeft = b - 1
	Fn6676(m, P+24256, cU)
	a = m.M
	b = m.StepsLeft
	goto ba
}
func Fn6057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bK, b, i, s, J, t, bL, bM, bN, bO, aj, bP, l, ak, bQ, bR int32
	var bS, bT, bU, bV, e, K, bW, al, bX, am, L, bY, bZ, an, ao, b0 int32
	var b1, ap, b2, aq, ar, b3, b4, as, b5, u, b6, b7, at, au, av, aw int32
	var b8, N, v, w, O, b9, x, ca, cb, cc, ax, cd, ce, P, cf, cg int32
	var ay, ch, ci, cj, ck, cl, cm, cn, az, n, Q, R, co, S, aA, cp int32
	var cq, cr, aB, cs, h, ct, aC, aD, p, cu, T, j, U, cv, cw, aE int32
	var aF, cx, cy, cz, cA, cB, cC, V, aG, aH, cD, f, cE, aI, W, aJ int32
	var cF, y, aK, aL, cG, aM, aN, aO, aP, aQ, cH, cI, cJ, aR, aS, aT int32
	var cK, z, cL, cM, aU, X, cN, cO, aV, cP, cQ, aW, cR, cS, aX, aY int32
	var aZ, Y, cT, cU, A, cV, a0, a1, cW, cX, cY, cZ, a2, a3, a4, c0 int32
	var c1, c2, c3, a5, a6, c4, c5, c6, c7, c8, c9, o, da, Z, a7, db int32
	var aa, dc, a8, dd, de, df, a9, dg, dh, ab, di, dj, dk, dl, dm, ba int32
	var bb, dn, bc, do, dp, bd, be, dq, d, dr, bf, ds, dt, B, du, bg int32
	var dv, dw, ac, dx, dy, bh, dz, bi, bj, dA, dB, bk, dC, dD, dE, dF int32
	var dG, dH, q, bl, dI, dJ, bm, bn, dK, k, bo, bp, dL, dM, dN, C int32
	var ad, dO, g, dP, bq, ae, br, dQ, D, bs, bt, dR, bu, bv, bw, bx int32
	var by, dS, dT, dU, bz, bA, bB, dV, E, dW, dX, bC, af, dY, dZ, bD int32
	var d0, bE, d1, d2, bF, d3, d4, bG, bH, bI, ag, d5, d6, d7, d8, d9 int32
	var ea, F, eb, ec, ah, ed, ee, ef, eg, G int32
	var eh, r, ei, ej, ai, H, ek, el, em, I, en, bJ int64
	bK = m.G0
	b = bK - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bM&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if bO != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if bP&48 != 0 {
		u = i
		goto d
	}
	l = i
	ak = aj
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR != 25437567 {
		u = l
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+672))
	bU = *(*int32)(unsafe.Add(a, uint32(ak)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bT == bV {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if bW != 0 {
		goto b
	}
	al = K - -64
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(e)>>6)&16380-256)))))
	am = int32(uint32(e) >> 3)
	if int32(uint32(bX)>>(uint(am)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if bY != 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b2 == 1 {
		goto b
	}
	aq = 1
	ar = am&131071 + aq
	b3 = 0
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(ar)>>3)&32764-256)))))
	if int32(uint32(b4)>>(uint(ar)%32))&aq == b3 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if b5&48 == 0 {
		l = e
		ak = as
		goto t
	}
	u = e
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	at = *(*int32)(unsafe.Add(a, uint32(b7)))
	if base.B2i32(25493792 <= uint32(at))&base.B2i32(uint32(at) < 25494656) != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = b8
	v = au
	w = aw
	O = av
i:
	if N != 25358736 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = b9 - 16
	ca = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ca != cb {
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cc&128 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)+968))
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	P = *(*int32)(unsafe.Add(a, uint32(ce+56)))
	cf = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != cf {
		goto w
	}
	az = x
x:
	n = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co
	if n < R {
		goto y
	}
	if 97 <= uint32(n) {
		goto z
	}
A:
	aG = 0
	aH = b + 48
	cD = m.G0
	f = cD - 16
	m.G0 = f
	cE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cE != 0 {
		y = 9
		goto j
	}
	aI = 1
	if uint32(n) <= uint32(aI) {
		goto B
	}
	W = n
C:
	aJ = (0-W)&7 + W
	if 103 < uint32(aJ) {
		y = 25
		goto j
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>3))+uint32(_consts[38]))))
	y = cF
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cK = Fn6082(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cK
E:
	if z != 0 {
		goto F
	}
	X = 0
G:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+796))
	if cO != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if X != 0 {
		goto J
	}
	aX = aV
	aY = aG
	aZ = Q
K:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	Y = aY
k:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	G = Y
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bL = Fn6200(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bL
	goto e
f:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	G = ah
	goto e
c:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	ah = F
	goto f
L:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	F = ba
	goto c
l:
	q = 0
	bl = b + 112
	m.StepsLeft = c - 1
	dI = Fn1138(m, l0, bl, b+16)
	a = m.M
	c = m.StepsLeft
	if dI == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 2147483648 <= uint64(I) {
		goto M
	}
	bm = b + 48
	if 97 <= uint64(I) {
		goto N
	}
	bJ = I
O:
	ad = base.I32_wrap_i64(bJ)
	dO = m.G0
	g = dO - 16
	m.G0 = g
	dP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dP != 0 {
		D = 9
		goto m
	}
	bq = 1
	if uint32(ad) <= uint32(bq) {
		goto P
	}
	ae = ad
Q:
	br = (0-ae)&7 + ae
	if 103 < uint32(br) {
		D = 25
		goto m
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(br)>>3))+uint32(_consts[38]))))
	D = dQ
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bs != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dV = Fn6082(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dV
S:
	if E != 0 {
		goto T
	}
	af = 0
U:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+796))
	if dZ != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bD
	if af != 0 {
		goto X
	}
	bG = bD
	bH = q
	bI = o
Y:
	*(*int32)(unsafe.Add(a, uint32(bI))) = bG
	ag = bH
n:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	F = ag
	goto c
g:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	bb = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ek | -498216206336
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bc = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[30])))
	bd = dp + 940
	be = 32
	dq = m.G0
	d = dq - be
	m.G0 = d
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dr
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ds = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+bb)))
	B = *(*int32)(unsafe.Add(a, uint32(dt)+844))
	du = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bc, B, l0, du)
	a = m.M
	c = m.StepsLeft
	bg = d + 16
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dv != 0 {
		goto Z
	}
	bj = 0
	m.StepsLeft = c - 1
	dA = Fn6640(m, l0, bf+72, bd, bg)
	a = m.M
	c = m.StepsLeft
	if dA == bj {
		bk = bj
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dB = Fn5157(m, l0, bg, 8637704, b+40, b+be, 0)
	a = m.M
	c = m.StepsLeft
	bk = dB
aa:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	m.G0 = d + 32
	if bk == 0 {
		goto L
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(em)
	dE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	goto l
v:
	m.StepsLeft = c - 1
	dl = Fn6200(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dl
	goto e
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	an = 7
	ao = e & an
	if ao == an {
		goto ac
	}
	ap = ao
ad:
	m.StepsLeft = c - 1
	Fn3508(m, bZ, e&-8, ap)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[12])))
	ap = b1
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	a1 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a1
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[39])))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY | 4
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	a2 = b + a1
	a3 = b + 124
	a4 = b + 136
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if a5 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c4 = Fn6978(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	if c4 != 0 {
		goto o
	}
	ah = 0
	goto f
w:
	cg = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if cg == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if ay == 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ch != ay {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[39])))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, ck|4)
	a = m.M
	c = m.StepsLeft
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	az = cn - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	Y = R
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	S = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, n, 8637760)
	a = m.M
	c = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+88))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+796))
	if cr != 0 {
		goto ag
	}
ah:
	if aA == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	goto A
ag:
	aB = 0
	cs = m.G0
	h = cs - 16
	m.G0 = h
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	aC = *(*int32)(unsafe.Add(a, uint32(ct)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+248))
	*(*int32)(unsafe.Add(a, uint32(aC)+248)) = aB
	if aD == aB {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cu {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = T + 1
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1304)))
	if cv != 0 {
		V = T
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cw == 4 {
		V = T
		goto q
	}
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+1304)) = uint8(aE)
	aF = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aF
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aD
	cx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cy, j, h+aF)
	a = m.M
	c = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+1304)) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(p)+160))
	V = cC - aE
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = V
p:
	m.G0 = h + 16
	goto ah
ai:
	Y = 0
	goto k
B:
	W = aI
	goto C
D:
	aL = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aM = 4
	m.StepsLeft = c - 1
	aN = Fn5881(m, l0, 25493816, cG, aK, aM, aL)
	a = m.M
	c = m.StepsLeft
	aO = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	if aN != 0 {
		goto aj
	}
	aR = aL
	aS = aP
	aT = aO
ak:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	z = aR
	goto E
aj:
	aQ = 0
	m.StepsLeft = c - 1
	cH = Fn1633(m, l0, (y+2)&255, aQ, f+12, aQ)
	a = m.M
	c = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = cH
	aS = cJ
	aT = cI
	goto ak
F:
	cL = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.StepsLeft = c - 1
	cM = Fn5318(m, z, l0, cL, aG, n, 1)
	a = m.M
	c = m.StepsLeft
	if cM != 0 {
		goto al
	}
	aU = 0
am:
	X = aU
	goto G
al:
	aU = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cP = Fn5837(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cP != 0 {
		goto an
	}
	aW = 0
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = cS
	aY = aW
	aZ = cR
	goto K
an:
	aW = cQ
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = da
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dk
	goto l
aq:
	m.StepsLeft = c - 1
	c7 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	if c7 != 0 {
		goto o
	}
	ah = 0
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a6 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Z = base.I32_wrap_i64(r)
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	db = *(*int32)(unsafe.Add(a, uint32(a7)))
	aa = *(*int32)(unsafe.Add(a, uint32(db)))
	if base.B2i32(aa == 25515568)|base.B2i32(aa == 25515592) != 0 {
		ai = r
		goto g
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if dc&48 == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if a9 == 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if dg != 0 {
		ai = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	m.StepsLeft = c - 1
	ab = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto as
	}
at:
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	F = 0
	goto c
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(a8)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+132))
	m.StepsLeft = c - 1
	df = m.T0[de].(func(*base.Module, int32, int32) int32)(m, a8, Z)
	a = m.M
	c = m.StepsLeft
	if df == 0 {
		goto h
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ai = ei
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = int32(uint32(dw) >> 8)
	dx = *(*int32)(unsafe.Add(a, uint32(B)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	bh = int32(uint32(dy)>>6) & 31
	if uint32(ac) < uint32(bh) {
		goto au
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = dz + (ac-bh)<<3
av:
	el = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = el
	goto ab
au:
	bi = B + ac<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ag = q
	goto n
N:
	bn = base.I32_wrap_i64(I)
	dK = m.G0
	k = dK - 16
	m.G0 = k
	if bn < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bn, 8637760)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+88))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+796))
	if dN == 0 {
		C = bp
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bp
r:
	m.G0 = k + 16
	if C == 0 {
		ag = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	en = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bJ = en
	goto O
aw:
	bo = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bo)
	a = m.M
	c = m.StepsLeft
	C = bo
	goto r
P:
	ae = bq
	goto Q
R:
	bt = 0
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bu = 4
	m.StepsLeft = c - 1
	bv = Fn5881(m, l0, 25493816, dR, bs, bu, bt)
	a = m.M
	c = m.StepsLeft
	bw = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bv
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bu
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bx
	if bv != 0 {
		goto ax
	}
	bz = bt
	bA = bx
	bB = bw
ay:
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA
	E = bz
	goto S
ax:
	by = 0
	m.StepsLeft = c - 1
	dS = Fn1633(m, l0, (D+2)&255, by, g+12, by)
	a = m.M
	c = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = dS
	bA = dU
	bB = dT
	goto ay
T:
	dW = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = c - 1
	dX = Fn5318(m, E, l0, dW, 0, ad, 1)
	a = m.M
	c = m.StepsLeft
	if dX != 0 {
		goto az
	}
	bC = 0
aA:
	af = bC
	goto U
az:
	bC = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bE = 0
	m.StepsLeft = c - 1
	d1 = Fn6201(m, l0, b+32, bl, d0, bE)
	a = m.M
	c = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d1 != 0 {
		goto aB
	}
	bF = bE
aC:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = d4
	bH = bF
	bI = d3
	goto Y
aB:
	bF = d2
	goto aC
}
func Fn6058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, b, i, s, J, t, bN, bO, bP, bQ, aj, bR, l, ak, bS, bT int32
	var bU, bV, bW, bX, e, K, bY, al, bZ, am, L, b0, b1, an, ao, b2 int32
	var b3, ap, b4, aq, ar, b5, b6, as, b7, u, b8, b9, at, au, av, aw int32
	var ca, N, v, w, O, cb, x, cc, cd, ce, ax, cf, cg, P, ch, ci int32
	var ay, cj, ck, cl, cm, cn, co, cp, az, o, Q, aA, cq, R, aB, cr int32
	var cs, ct, aC, cu, h, cv, aD, aE, p, cw, S, j, T, cx, cy, aF int32
	var aG, cz, cA, cB, cC, cD, cE, U, aH, aI, cF, f, cG, V, aJ, W int32
	var aK, cH, y, aL, aM, cI, aN, aO, aP, aQ, aR, cJ, cK, cL, aS, aT int32
	var aU, cM, z, cN, cO, aV, X, cP, cQ, aW, cR, cS, aX, cT, cU, aY int32
	var aZ, a0, Y, cV, cW, A, cX, a1, a2, cY, cZ, c0, c1, a3, a4, a5 int32
	var c2, c3, c4, c5, a6, a7, c6, c7, c8, c9, da, db, n, dc, Z, a8 int32
	var dd, aa, de, a9, df, dg, dh, ba, di, dj, ab, dk, dl, dm, dn, do int32
	var bb, bc, dp, bd, dq, dr, be, bf, ds, d, dt, bg, du, dv, B, dw int32
	var bh, dx, dy, ac, dz, dA, bi, dB, bj, bk, dC, dD, bl, dE, dF, dG int32
	var dH, dI, dJ, q, bm, dK, dL, bn, bo, dM, k, bp, bq, dN, dO, dP int32
	var C, br, dQ, g, dR, ad, bs, ae, bt, dS, D, bu, bv, dT, bw, bx int32
	var by, bz, bA, dU, dV, dW, bB, bC, bD, dX, E, dY, dZ, bE, af, d0 int32
	var d1, bF, d2, bG, d3, d4, bH, d5, d6, bI, bJ, bK, ag, d7, d8, d9 int32
	var ea, eb, ec, F, ed, ee, ah, ef, eg, eh, ei, G int32
	var ej, r, ek, el, ai, H, em, en, eo, I, ep, bL int64
	bM = m.G0
	b = bM - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bO&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if bR&48 != 0 {
		u = i
		goto d
	}
	l = i
	ak = aj
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 25437567 {
		u = l
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+672))
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == bX {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if bY != 0 {
		goto b
	}
	al = K - -64
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(e)>>6)&16380-256)))))
	am = int32(uint32(e) >> 3)
	if int32(uint32(bZ)>>(uint(am)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if b0 != 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b4 == 1 {
		goto b
	}
	aq = 1
	ar = am&131071 + aq
	b5 = 0
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(ar)>>3)&32764-256)))))
	if int32(uint32(b6)>>(uint(ar)%32))&aq == b5 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if b7&48 == 0 {
		l = e
		ak = as
		goto t
	}
	u = e
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	at = *(*int32)(unsafe.Add(a, uint32(b9)))
	if base.B2i32(25493792 <= uint32(at))&base.B2i32(uint32(at) < 25494656) != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ca = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = ca
	v = au
	w = aw
	O = av
i:
	if N != 25358736 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = cb - 16
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cc != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ce&128 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ax)+968))
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	P = *(*int32)(unsafe.Add(a, uint32(cg+56)))
	ch = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != ch {
		goto w
	}
	az = x
x:
	o = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if 1073741824 <= uint32(o) {
		goto y
	}
	if 49 <= uint32(o) {
		goto z
	}
A:
	aH = 0
	aI = b + 48
	cF = m.G0
	f = cF - 16
	m.G0 = f
	cG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cG != 0 {
		y = 9
		goto j
	}
	V = 1
	aJ = o << (uint(V) % 32)
	if uint32(aJ) <= uint32(V) {
		goto B
	}
	W = aJ
C:
	aK = (0-W)&7 + W
	if 103 < uint32(aK) {
		y = 25
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>3))+uint32(_consts[38]))))
	y = cH
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aL != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cM = Fn6083(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cM
E:
	if z != 0 {
		goto F
	}
	X = 0
G:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+796))
	if cQ != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	if X != 0 {
		goto J
	}
	aY = aW
	aZ = aH
	a0 = Q
K:
	*(*int32)(unsafe.Add(a, uint32(a0))) = aY
	Y = aZ
k:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	G = Y
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bN = Fn6202(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bN
	goto e
f:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	G = ah
	goto e
c:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	ah = F
	goto f
L:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	F = bb
	goto c
l:
	q = 0
	bm = b + 112
	m.StepsLeft = c - 1
	dK = Fn1138(m, l0, bm, b+16)
	a = m.M
	c = m.StepsLeft
	if dK == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 1073741824 <= uint64(I) {
		goto M
	}
	bn = b + 48
	if 49 <= uint64(I) {
		goto N
	}
	bL = I
O:
	br = base.I32_wrap_i64(bL)
	dQ = m.G0
	g = dQ - 16
	m.G0 = g
	dR = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dR != 0 {
		D = 9
		goto m
	}
	ad = 1
	bs = br << (uint(ad) % 32)
	if uint32(bs) <= uint32(ad) {
		goto P
	}
	ae = bs
Q:
	bt = (0-ae)&7 + ae
	if 103 < uint32(bt) {
		D = 25
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>3))+uint32(_consts[38]))))
	D = dS
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dX = Fn6083(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dX
S:
	if E != 0 {
		goto T
	}
	af = 0
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+796))
	if d1 != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	if af != 0 {
		goto X
	}
	bI = bF
	bJ = q
	bK = n
Y:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bI
	ag = bJ
n:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	F = ag
	goto c
g:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	bc = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	em = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em | -498216206336
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bd = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bd
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	be = dr + 940
	bf = 32
	ds = m.G0
	d = ds - bf
	m.G0 = d
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	du = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	dv = *(*int32)(unsafe.Add(a, uint32(du+bc)))
	B = *(*int32)(unsafe.Add(a, uint32(dv)+844))
	dw = *(*int32)(unsafe.Add(a, uint32(be)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bd, B, l0, dw)
	a = m.M
	c = m.StepsLeft
	bh = d + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dx != 0 {
		goto Z
	}
	bk = 0
	m.StepsLeft = c - 1
	dC = Fn6640(m, l0, bg+72, be, bh)
	a = m.M
	c = m.StepsLeft
	if dC == bk {
		bl = bk
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dD = Fn5157(m, l0, bh, 8637704, b+40, b+bf, 0)
	a = m.M
	c = m.StepsLeft
	bl = dD
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	m.G0 = d + 32
	if bl == 0 {
		goto L
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(eo)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	goto l
v:
	m.StepsLeft = c - 1
	dn = Fn6202(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto e
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	an = 7
	ao = e & an
	if ao == an {
		goto ac
	}
	ap = ao
ad:
	m.StepsLeft = c - 1
	Fn3508(m, b1, e&-8, ap)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[12])))
	ap = b3
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a1 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	a2 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a2
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[39])))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c0 | 4
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a3 = b + a2
	a4 = b + 124
	a5 = b + 136
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if a6 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c6 = Fn6978(m, l0, l1, a3, a4, a5)
	a = m.M
	c = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c6 != 0 {
		goto o
	}
	ah = 0
	goto f
w:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if ci == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if ay == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cj != ay {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, cm|4)
	a = m.M
	c = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	az = cp - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	Y = aA
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	R = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, o<<1, 8637760)
	a = m.M
	c = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+796))
	if ct != 0 {
		goto ag
	}
ah:
	if aB == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	goto A
ag:
	aC = 0
	cu = m.G0
	h = cu - 16
	m.G0 = h
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	aD = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+248))
	*(*int32)(unsafe.Add(a, uint32(aD)+248)) = aC
	if aE == aC {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cw {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = S + 1
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1304)))
	if cx != 0 {
		U = S
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cy == 4 {
		U = S
		goto q
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(aF)
	aG = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aG
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aE
	cz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cA, j, h+aG)
	a = m.M
	c = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(p)+160))
	U = cE - aF
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = U
p:
	m.G0 = h + 16
	goto ah
ai:
	Y = 0
	goto k
B:
	W = V
	goto C
D:
	aM = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aN = 4
	m.StepsLeft = c - 1
	aO = Fn5881(m, l0, 25493840, cI, aL, aN, aM)
	a = m.M
	c = m.StepsLeft
	aP = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aN
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aQ
	if aO != 0 {
		goto aj
	}
	aS = aM
	aT = aQ
	aU = aP
ak:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	z = aS
	goto E
aj:
	aR = 0
	m.StepsLeft = c - 1
	cJ = Fn1633(m, l0, (y+2)&255, aR, f+12, aR)
	a = m.M
	c = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = cJ
	aT = cL
	aU = cK
	goto ak
F:
	cN = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = c - 1
	cO = Fn5318(m, z, l0, cN, aH, o, 2)
	a = m.M
	c = m.StepsLeft
	if cO != 0 {
		goto al
	}
	aV = 0
am:
	X = aV
	goto G
al:
	aV = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cR = Fn5838(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cR != 0 {
		goto an
	}
	aX = 0
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aY = cU
	aZ = aX
	a0 = cT
	goto K
an:
	aX = cS
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dm
	goto l
aq:
	m.StepsLeft = c - 1
	c9 = m.T0[a7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a3, a4, a5)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if c9 != 0 {
		goto o
	}
	ah = 0
	goto f
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if a7 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Z = base.I32_wrap_i64(r)
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	dd = *(*int32)(unsafe.Add(a, uint32(a8)))
	aa = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(aa == 25515568)|base.B2i32(aa == 25515592) != 0 {
		ai = r
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if de&48 == 0 {
		goto ar
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ba == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	if di != 0 {
		ai = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	el = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el | -498216206336
	m.StepsLeft = c - 1
	ab = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto as
	}
at:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	F = 0
	goto c
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a9)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+132))
	m.StepsLeft = c - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, a9, Z)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto h
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ai = ek
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = int32(uint32(dy) >> 8)
	dz = *(*int32)(unsafe.Add(a, uint32(B)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	bi = int32(uint32(dA)>>6) & 31
	if uint32(ac) < uint32(bi) {
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bj = dB + (ac-bi)<<3
av:
	en = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = en
	goto ab
au:
	bj = B + ac<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ag = q
	goto n
N:
	bo = base.I32_wrap_i64(I) << 1
	dM = m.G0
	k = dM - 16
	m.G0 = k
	if bo < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bo, 8637760)
	a = m.M
	c = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+88))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+796))
	if dP == 0 {
		C = bq
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bq
r:
	m.G0 = k + 16
	if C == 0 {
		ag = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	ep = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = ep
	goto O
aw:
	bp = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bp)
	a = m.M
	c = m.StepsLeft
	C = bp
	goto r
P:
	ae = ad
	goto Q
R:
	bv = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = 4
	m.StepsLeft = c - 1
	bx = Fn5881(m, l0, 25493840, dT, bu, bw, bv)
	a = m.M
	c = m.StepsLeft
	by = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bz
	if bx != 0 {
		goto ax
	}
	bB = bv
	bC = bz
	bD = by
ay:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	E = bB
	goto S
ax:
	bA = 0
	m.StepsLeft = c - 1
	dU = Fn1633(m, l0, (D+2)&255, bA, g+12, bA)
	a = m.M
	c = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = dU
	bC = dW
	bD = dV
	goto ay
T:
	dY = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.StepsLeft = c - 1
	dZ = Fn5318(m, E, l0, dY, 0, br, 2)
	a = m.M
	c = m.StepsLeft
	if dZ != 0 {
		goto az
	}
	bE = 0
aA:
	af = bE
	goto U
az:
	bE = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = 0
	m.StepsLeft = c - 1
	d3 = Fn6203(m, l0, b+32, bm, d2, bG)
	a = m.M
	c = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d3 != 0 {
		goto aB
	}
	bH = bG
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = d6
	bJ = bH
	bK = d5
	goto Y
aB:
	bH = d4
	goto aC
}
func Fn6059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, b, i, s, J, t, bN, bO, bP, bQ, aj, bR, l, ak, bS, bT int32
	var bU, bV, bW, bX, e, K, bY, al, bZ, am, L, b0, b1, an, ao, b2 int32
	var b3, ap, b4, aq, ar, b5, b6, as, b7, u, b8, b9, at, au, av, aw int32
	var ca, N, v, w, O, cb, x, cc, cd, ce, ax, cf, cg, P, ch, ci int32
	var ay, cj, ck, cl, cm, cn, co, cp, az, o, Q, aA, cq, R, aB, cr int32
	var cs, ct, aC, cu, h, cv, aD, aE, p, cw, S, j, T, cx, cy, aF int32
	var aG, cz, cA, cB, cC, cD, cE, U, aH, aI, cF, f, cG, V, aJ, W int32
	var aK, cH, y, aL, aM, cI, aN, aO, aP, aQ, aR, cJ, cK, cL, aS, aT int32
	var aU, cM, z, cN, cO, aV, X, cP, cQ, aW, cR, cS, aX, cT, cU, aY int32
	var aZ, a0, Y, cV, cW, A, cX, a1, a2, cY, cZ, c0, c1, a3, a4, a5 int32
	var c2, c3, c4, c5, a6, a7, c6, c7, c8, c9, da, db, n, dc, Z, a8 int32
	var dd, aa, de, a9, df, dg, dh, ba, di, dj, ab, dk, dl, dm, dn, do int32
	var bb, bc, dp, bd, dq, dr, be, bf, ds, d, dt, bg, du, dv, B, dw int32
	var bh, dx, dy, ac, dz, dA, bi, dB, bj, bk, dC, dD, bl, dE, dF, dG int32
	var dH, dI, dJ, q, bm, dK, dL, bn, bo, dM, k, bp, bq, dN, dO, dP int32
	var C, br, dQ, g, dR, ad, bs, ae, bt, dS, D, bu, bv, dT, bw, bx int32
	var by, bz, bA, dU, dV, dW, bB, bC, bD, dX, E, dY, dZ, bE, af, d0 int32
	var d1, bF, d2, bG, d3, d4, bH, d5, d6, bI, bJ, bK, ag, d7, d8, d9 int32
	var ea, eb, ec, F, ed, ee, ah, ef, eg, eh, ei, G int32
	var ej, r, ek, el, ai, H, em, en, eo, I, ep, bL int64
	bM = m.G0
	b = bM - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bO&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if bR&48 != 0 {
		u = i
		goto d
	}
	l = i
	ak = aj
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 25437567 {
		u = l
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+672))
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == bX {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if bY != 0 {
		goto b
	}
	al = K - -64
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(e)>>6)&16380-256)))))
	am = int32(uint32(e) >> 3)
	if int32(uint32(bZ)>>(uint(am)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if b0 != 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b4 == 1 {
		goto b
	}
	aq = 1
	ar = am&131071 + aq
	b5 = 0
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(ar)>>3)&32764-256)))))
	if int32(uint32(b6)>>(uint(ar)%32))&aq == b5 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if b7&48 == 0 {
		l = e
		ak = as
		goto t
	}
	u = e
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	at = *(*int32)(unsafe.Add(a, uint32(b9)))
	if base.B2i32(25493792 <= uint32(at))&base.B2i32(uint32(at) < 25494656) != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ca = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = ca
	v = au
	w = aw
	O = av
i:
	if N != 25358736 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = cb - 16
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cc != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ce&128 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ax)+968))
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	P = *(*int32)(unsafe.Add(a, uint32(cg+56)))
	ch = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != ch {
		goto w
	}
	az = x
x:
	o = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if 1073741824 <= uint32(o) {
		goto y
	}
	if 49 <= uint32(o) {
		goto z
	}
A:
	aH = 0
	aI = b + 48
	cF = m.G0
	f = cF - 16
	m.G0 = f
	cG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cG != 0 {
		y = 9
		goto j
	}
	V = 1
	aJ = o << (uint(V) % 32)
	if uint32(aJ) <= uint32(V) {
		goto B
	}
	W = aJ
C:
	aK = (0-W)&7 + W
	if 103 < uint32(aK) {
		y = 25
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>3))+uint32(_consts[38]))))
	y = cH
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aL != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cM = Fn6084(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cM
E:
	if z != 0 {
		goto F
	}
	X = 0
G:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+796))
	if cQ != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	if X != 0 {
		goto J
	}
	aY = aW
	aZ = aH
	a0 = Q
K:
	*(*int32)(unsafe.Add(a, uint32(a0))) = aY
	Y = aZ
k:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	G = Y
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bN = Fn6204(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bN
	goto e
f:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	G = ah
	goto e
c:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	ah = F
	goto f
L:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	F = bb
	goto c
l:
	q = 0
	bm = b + 112
	m.StepsLeft = c - 1
	dK = Fn1138(m, l0, bm, b+16)
	a = m.M
	c = m.StepsLeft
	if dK == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 1073741824 <= uint64(I) {
		goto M
	}
	bn = b + 48
	if 49 <= uint64(I) {
		goto N
	}
	bL = I
O:
	br = base.I32_wrap_i64(bL)
	dQ = m.G0
	g = dQ - 16
	m.G0 = g
	dR = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dR != 0 {
		D = 9
		goto m
	}
	ad = 1
	bs = br << (uint(ad) % 32)
	if uint32(bs) <= uint32(ad) {
		goto P
	}
	ae = bs
Q:
	bt = (0-ae)&7 + ae
	if 103 < uint32(bt) {
		D = 25
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>3))+uint32(_consts[38]))))
	D = dS
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dX = Fn6084(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dX
S:
	if E != 0 {
		goto T
	}
	af = 0
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+796))
	if d1 != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	if af != 0 {
		goto X
	}
	bI = bF
	bJ = q
	bK = n
Y:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bI
	ag = bJ
n:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	F = ag
	goto c
g:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	bc = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	em = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em | -498216206336
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bd = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bd
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	be = dr + 940
	bf = 32
	ds = m.G0
	d = ds - bf
	m.G0 = d
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	du = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	dv = *(*int32)(unsafe.Add(a, uint32(du+bc)))
	B = *(*int32)(unsafe.Add(a, uint32(dv)+844))
	dw = *(*int32)(unsafe.Add(a, uint32(be)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bd, B, l0, dw)
	a = m.M
	c = m.StepsLeft
	bh = d + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dx != 0 {
		goto Z
	}
	bk = 0
	m.StepsLeft = c - 1
	dC = Fn6640(m, l0, bg+72, be, bh)
	a = m.M
	c = m.StepsLeft
	if dC == bk {
		bl = bk
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dD = Fn5157(m, l0, bh, 8637704, b+40, b+bf, 0)
	a = m.M
	c = m.StepsLeft
	bl = dD
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	m.G0 = d + 32
	if bl == 0 {
		goto L
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(eo)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	goto l
v:
	m.StepsLeft = c - 1
	dn = Fn6204(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto e
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	an = 7
	ao = e & an
	if ao == an {
		goto ac
	}
	ap = ao
ad:
	m.StepsLeft = c - 1
	Fn3508(m, b1, e&-8, ap)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[12])))
	ap = b3
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a1 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	a2 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a2
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[39])))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c0 | 4
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a3 = b + a2
	a4 = b + 124
	a5 = b + 136
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if a6 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c6 = Fn6978(m, l0, l1, a3, a4, a5)
	a = m.M
	c = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c6 != 0 {
		goto o
	}
	ah = 0
	goto f
w:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if ci == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if ay == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cj != ay {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, cm|4)
	a = m.M
	c = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	az = cp - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	Y = aA
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	R = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, o<<1, 8637760)
	a = m.M
	c = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+796))
	if ct != 0 {
		goto ag
	}
ah:
	if aB == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	goto A
ag:
	aC = 0
	cu = m.G0
	h = cu - 16
	m.G0 = h
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	aD = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+248))
	*(*int32)(unsafe.Add(a, uint32(aD)+248)) = aC
	if aE == aC {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cw {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = S + 1
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1304)))
	if cx != 0 {
		U = S
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cy == 4 {
		U = S
		goto q
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(aF)
	aG = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aG
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aE
	cz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cA, j, h+aG)
	a = m.M
	c = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(p)+160))
	U = cE - aF
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = U
p:
	m.G0 = h + 16
	goto ah
ai:
	Y = 0
	goto k
B:
	W = V
	goto C
D:
	aM = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aN = 4
	m.StepsLeft = c - 1
	aO = Fn5881(m, l0, 25493864, cI, aL, aN, aM)
	a = m.M
	c = m.StepsLeft
	aP = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aN
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aQ
	if aO != 0 {
		goto aj
	}
	aS = aM
	aT = aQ
	aU = aP
ak:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	z = aS
	goto E
aj:
	aR = 0
	m.StepsLeft = c - 1
	cJ = Fn1633(m, l0, (y+2)&255, aR, f+12, aR)
	a = m.M
	c = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = cJ
	aT = cL
	aU = cK
	goto ak
F:
	cN = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = c - 1
	cO = Fn5318(m, z, l0, cN, aH, o, 2)
	a = m.M
	c = m.StepsLeft
	if cO != 0 {
		goto al
	}
	aV = 0
am:
	X = aV
	goto G
al:
	aV = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cR = Fn5839(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cR != 0 {
		goto an
	}
	aX = 0
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aY = cU
	aZ = aX
	a0 = cT
	goto K
an:
	aX = cS
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dm
	goto l
aq:
	m.StepsLeft = c - 1
	c9 = m.T0[a7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a3, a4, a5)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if c9 != 0 {
		goto o
	}
	ah = 0
	goto f
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if a7 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Z = base.I32_wrap_i64(r)
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	dd = *(*int32)(unsafe.Add(a, uint32(a8)))
	aa = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(aa == 25515568)|base.B2i32(aa == 25515592) != 0 {
		ai = r
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if de&48 == 0 {
		goto ar
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ba == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	if di != 0 {
		ai = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	el = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el | -498216206336
	m.StepsLeft = c - 1
	ab = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto as
	}
at:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	F = 0
	goto c
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a9)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+132))
	m.StepsLeft = c - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, a9, Z)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto h
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ai = ek
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = int32(uint32(dy) >> 8)
	dz = *(*int32)(unsafe.Add(a, uint32(B)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	bi = int32(uint32(dA)>>6) & 31
	if uint32(ac) < uint32(bi) {
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bj = dB + (ac-bi)<<3
av:
	en = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = en
	goto ab
au:
	bj = B + ac<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ag = q
	goto n
N:
	bo = base.I32_wrap_i64(I) << 1
	dM = m.G0
	k = dM - 16
	m.G0 = k
	if bo < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bo, 8637760)
	a = m.M
	c = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+88))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+796))
	if dP == 0 {
		C = bq
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bq
r:
	m.G0 = k + 16
	if C == 0 {
		ag = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	ep = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = ep
	goto O
aw:
	bp = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bp)
	a = m.M
	c = m.StepsLeft
	C = bp
	goto r
P:
	ae = ad
	goto Q
R:
	bv = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = 4
	m.StepsLeft = c - 1
	bx = Fn5881(m, l0, 25493864, dT, bu, bw, bv)
	a = m.M
	c = m.StepsLeft
	by = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bz
	if bx != 0 {
		goto ax
	}
	bB = bv
	bC = bz
	bD = by
ay:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	E = bB
	goto S
ax:
	bA = 0
	m.StepsLeft = c - 1
	dU = Fn1633(m, l0, (D+2)&255, bA, g+12, bA)
	a = m.M
	c = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = dU
	bC = dW
	bD = dV
	goto ay
T:
	dY = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.StepsLeft = c - 1
	dZ = Fn5318(m, E, l0, dY, 0, br, 2)
	a = m.M
	c = m.StepsLeft
	if dZ != 0 {
		goto az
	}
	bE = 0
aA:
	af = bE
	goto U
az:
	bE = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = 0
	m.StepsLeft = c - 1
	d3 = Fn6205(m, l0, b+32, bm, d2, bG)
	a = m.M
	c = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d3 != 0 {
		goto aB
	}
	bH = bG
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = d6
	bJ = bH
	bK = d5
	goto Y
aB:
	bH = d4
	goto aC
}
func Fn6060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, b, i, s, J, t, bN, bO, bP, bQ, ah, bR, l, ai, bS, bT int32
	var bU, bV, bW, bX, e, K, bY, aj, bZ, ak, L, b0, b1, al, am, b2 int32
	var b3, an, b4, ao, ap, b5, b6, aq, b7, u, b8, b9, ar, as, at, au int32
	var ca, N, v, w, O, cb, x, cc, cd, ce, av, cf, cg, P, ch, ci int32
	var aw, cj, ck, cl, cm, cn, co, cp, ax, o, Q, ay, cq, R, az, cr int32
	var cs, ct, aA, cu, h, cv, aB, aC, p, cw, S, j, T, cx, cy, aD int32
	var aE, cz, cA, cB, cC, cD, cE, U, aF, aG, cF, f, cG, aH, aI, V int32
	var aJ, cH, y, aK, aL, cI, aM, aN, aO, aP, aQ, cJ, cK, cL, aR, aS int32
	var aT, cM, z, cN, cO, aU, W, cP, cQ, aV, cR, cS, aW, cT, cU, aX int32
	var aY, aZ, X, cV, cW, A, cX, a0, a1, cY, cZ, c0, c1, a2, a3, a4 int32
	var c2, c3, c4, c5, a5, a6, c6, c7, c8, c9, da, db, n, dc, Y, a7 int32
	var dd, Z, de, a8, df, dg, dh, a9, di, dj, aa, dk, dl, dm, dn, do int32
	var ba, bb, dp, bc, dq, dr, bd, be, ds, d, dt, bf, du, dv, B, dw int32
	var bg, dx, dy, ab, dz, dA, bh, dB, bi, bj, dC, dD, bk, dE, dF, dG int32
	var dH, dI, dJ, q, bl, dK, dL, bm, bn, dM, k, bo, bp, dN, dO, dP int32
	var C, bq, dQ, g, dR, br, bs, ac, bt, dS, D, bu, bv, dT, bw, bx int32
	var by, bz, bA, dU, dV, dW, bB, bC, bD, dX, E, dY, dZ, bE, ad, d0 int32
	var d1, bF, d2, bG, d3, d4, bH, d5, d6, bI, bJ, bK, ae, d7, d8, d9 int32
	var ea, eb, ec, F, ed, ee, af, ef, eg, eh, ei, G int32
	var ej, r, ek, el, ag, H, em, en, eo, I, ep, bL int64
	bM = m.G0
	b = bM - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bO&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if bR&48 != 0 {
		u = i
		goto d
	}
	l = i
	ai = ah
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 25437567 {
		u = l
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+672))
	bW = *(*int32)(unsafe.Add(a, uint32(ai)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == bX {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if bY != 0 {
		goto b
	}
	aj = K - -64
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(e)>>6)&16380-256)))))
	ak = int32(uint32(e) >> 3)
	if int32(uint32(bZ)>>(uint(ak)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if b0 != 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b4 == 1 {
		goto b
	}
	ao = 1
	ap = ak&131071 + ao
	b5 = 0
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(ap)>>3)&32764-256)))))
	if int32(uint32(b6)>>(uint(ap)%32))&ao == b5 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if b7&48 == 0 {
		l = e
		ai = aq
		goto t
	}
	u = e
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)))
	if base.B2i32(25493792 <= uint32(ar))&base.B2i32(uint32(ar) < 25494656) != 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	ca = *(*int32)(unsafe.Add(a, uint32(au)))
	N = ca
	v = as
	w = au
	O = at
i:
	if N != 25358736 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = cb - 16
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cc != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ce&128 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(av)+968))
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av)+72))
	P = *(*int32)(unsafe.Add(a, uint32(cg+56)))
	ch = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != ch {
		goto w
	}
	ax = x
x:
	o = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if 536870912 <= uint32(o) {
		goto y
	}
	if 25 <= uint32(o) {
		goto z
	}
A:
	aF = 0
	aG = b + 48
	cF = m.G0
	f = cF - 16
	m.G0 = f
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cG != 0 {
		y = 9
		goto j
	}
	aH = 1
	aI = o << 2
	if uint32(aI) <= uint32(aH) {
		goto B
	}
	V = aI
C:
	aJ = (0-V)&7 + V
	if 103 < uint32(aJ) {
		y = 25
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>3))+uint32(_consts[38]))))
	y = cH
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cM = Fn6085(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cM
E:
	if z != 0 {
		goto F
	}
	W = 0
G:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+796))
	if cQ != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if W != 0 {
		goto J
	}
	aX = aV
	aY = aF
	aZ = Q
K:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	X = aY
k:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	G = X
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bN = Fn6206(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bN
	goto e
f:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	G = af
	goto e
c:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	af = F
	goto f
L:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	F = ba
	goto c
l:
	q = 0
	bl = b + 112
	m.StepsLeft = c - 1
	dK = Fn1138(m, l0, bl, b+16)
	a = m.M
	c = m.StepsLeft
	if dK == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 536870912 <= uint64(I) {
		goto M
	}
	bm = b + 48
	if 25 <= uint64(I) {
		goto N
	}
	bL = I
O:
	bq = base.I32_wrap_i64(bL)
	dQ = m.G0
	g = dQ - 16
	m.G0 = g
	dR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dR != 0 {
		D = 9
		goto m
	}
	br = 1
	bs = bq << 2
	if uint32(bs) <= uint32(br) {
		goto P
	}
	ac = bs
Q:
	bt = (0-ac)&7 + ac
	if 103 < uint32(bt) {
		D = 25
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>3))+uint32(_consts[38]))))
	D = dS
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dX = Fn6085(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dX
S:
	if E != 0 {
		goto T
	}
	ad = 0
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+796))
	if d1 != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	if ad != 0 {
		goto X
	}
	bI = bF
	bJ = q
	bK = n
Y:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bI
	ae = bJ
n:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	F = ae
	goto c
g:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	bb = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	em = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em | -498216206336
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bc = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	bd = dr + 940
	be = 32
	ds = m.G0
	d = ds - be
	m.G0 = d
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	du = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	dv = *(*int32)(unsafe.Add(a, uint32(du+bb)))
	B = *(*int32)(unsafe.Add(a, uint32(dv)+844))
	dw = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bc, B, l0, dw)
	a = m.M
	c = m.StepsLeft
	bg = d + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dx != 0 {
		goto Z
	}
	bj = 0
	m.StepsLeft = c - 1
	dC = Fn6640(m, l0, bf+72, bd, bg)
	a = m.M
	c = m.StepsLeft
	if dC == bj {
		bk = bj
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dD = Fn5157(m, l0, bg, 8637704, b+40, b+be, 0)
	a = m.M
	c = m.StepsLeft
	bk = dD
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	m.G0 = d + 32
	if bk == 0 {
		goto L
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(eo)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	goto l
v:
	m.StepsLeft = c - 1
	dn = Fn6206(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto e
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	al = 7
	am = e & al
	if am == al {
		goto ac
	}
	an = am
ad:
	m.StepsLeft = c - 1
	Fn3508(m, b1, e&-8, an)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[12])))
	an = b3
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	a1 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a1
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[39])))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c0 | 4
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	a2 = b + a1
	a3 = b + 124
	a4 = b + 136
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if a5 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c6 = Fn6978(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c6 != 0 {
		goto o
	}
	af = 0
	goto f
w:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if ci == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if aw == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cj != aw {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, cm|4)
	a = m.M
	c = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	ax = cp - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	X = ay
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	R = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, o<<2, 8637760)
	a = m.M
	c = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+796))
	if ct != 0 {
		goto ag
	}
ah:
	if az == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	goto A
ag:
	aA = 0
	cu = m.G0
	h = cu - 16
	m.G0 = h
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+248))
	*(*int32)(unsafe.Add(a, uint32(aB)+248)) = aA
	if aC == aA {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cw {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = S + 1
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1304)))
	if cx != 0 {
		U = S
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cy == 4 {
		U = S
		goto q
	}
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(aD)
	aE = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aE
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	cz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cA, j, h+aE)
	a = m.M
	c = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(p)+160))
	U = cE - aD
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = U
p:
	m.G0 = h + 16
	goto ah
ai:
	X = 0
	goto k
B:
	V = aH
	goto C
D:
	aL = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aM = 4
	m.StepsLeft = c - 1
	aN = Fn5881(m, l0, 25493888, cI, aK, aM, aL)
	a = m.M
	c = m.StepsLeft
	aO = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	if aN != 0 {
		goto aj
	}
	aR = aL
	aS = aP
	aT = aO
ak:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	z = aR
	goto E
aj:
	aQ = 0
	m.StepsLeft = c - 1
	cJ = Fn1633(m, l0, (y+2)&255, aQ, f+12, aQ)
	a = m.M
	c = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = cJ
	aS = cL
	aT = cK
	goto ak
F:
	cN = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = c - 1
	cO = Fn5318(m, z, l0, cN, aF, o, 4)
	a = m.M
	c = m.StepsLeft
	if cO != 0 {
		goto al
	}
	aU = 0
am:
	W = aU
	goto G
al:
	aU = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cR = Fn5840(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cR != 0 {
		goto an
	}
	aW = 0
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = cU
	aY = aW
	aZ = cT
	goto K
an:
	aW = cS
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dm
	goto l
aq:
	m.StepsLeft = c - 1
	c9 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if c9 != 0 {
		goto o
	}
	af = 0
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a6 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Y = base.I32_wrap_i64(r)
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dd = *(*int32)(unsafe.Add(a, uint32(a7)))
	Z = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(Z == 25515568)|base.B2i32(Z == 25515592) != 0 {
		ag = r
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if de&48 == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if a9 == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if di != 0 {
		ag = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	el = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el | -498216206336
	m.StepsLeft = c - 1
	aa = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if aa != 0 {
		goto as
	}
at:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	F = 0
	goto c
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+132))
	m.StepsLeft = c - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, a8, Y)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto h
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ag = ek
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = int32(uint32(dy) >> 8)
	dz = *(*int32)(unsafe.Add(a, uint32(B)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	bh = int32(uint32(dA)>>6) & 31
	if uint32(ab) < uint32(bh) {
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = dB + (ab-bh)<<3
av:
	en = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = en
	goto ab
au:
	bi = B + ab<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ae = q
	goto n
N:
	bn = base.I32_wrap_i64(I) << 2
	dM = m.G0
	k = dM - 16
	m.G0 = k
	if bn < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bn, 8637760)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+88))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+796))
	if dP == 0 {
		C = bp
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bp
r:
	m.G0 = k + 16
	if C == 0 {
		ae = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	ep = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = ep
	goto O
aw:
	bo = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bo)
	a = m.M
	c = m.StepsLeft
	C = bo
	goto r
P:
	ac = br
	goto Q
R:
	bv = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = 4
	m.StepsLeft = c - 1
	bx = Fn5881(m, l0, 25493888, dT, bu, bw, bv)
	a = m.M
	c = m.StepsLeft
	by = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bz
	if bx != 0 {
		goto ax
	}
	bB = bv
	bC = bz
	bD = by
ay:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	E = bB
	goto S
ax:
	bA = 0
	m.StepsLeft = c - 1
	dU = Fn1633(m, l0, (D+2)&255, bA, g+12, bA)
	a = m.M
	c = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = dU
	bC = dW
	bD = dV
	goto ay
T:
	dY = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = c - 1
	dZ = Fn5318(m, E, l0, dY, 0, bq, 4)
	a = m.M
	c = m.StepsLeft
	if dZ != 0 {
		goto az
	}
	bE = 0
aA:
	ad = bE
	goto U
az:
	bE = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = 0
	m.StepsLeft = c - 1
	d3 = Fn6207(m, l0, b+32, bl, d2, bG)
	a = m.M
	c = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d3 != 0 {
		goto aB
	}
	bH = bG
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = d6
	bJ = bH
	bK = d5
	goto Y
aB:
	bH = d4
	goto aC
}
func Fn6061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, b, i, s, J, t, bN, bO, bP, bQ, ah, bR, l, ai, bS, bT int32
	var bU, bV, bW, bX, e, K, bY, aj, bZ, ak, L, b0, b1, al, am, b2 int32
	var b3, an, b4, ao, ap, b5, b6, aq, b7, u, b8, b9, ar, as, at, au int32
	var ca, N, v, w, O, cb, x, cc, cd, ce, av, cf, cg, P, ch, ci int32
	var aw, cj, ck, cl, cm, cn, co, cp, ax, o, Q, ay, cq, R, az, cr int32
	var cs, ct, aA, cu, h, cv, aB, aC, p, cw, S, j, T, cx, cy, aD int32
	var aE, cz, cA, cB, cC, cD, cE, U, aF, aG, cF, f, cG, aH, aI, V int32
	var aJ, cH, y, aK, aL, cI, aM, aN, aO, aP, aQ, cJ, cK, cL, aR, aS int32
	var aT, cM, z, cN, cO, aU, W, cP, cQ, aV, cR, cS, aW, cT, cU, aX int32
	var aY, aZ, X, cV, cW, A, cX, a0, a1, cY, cZ, c0, c1, a2, a3, a4 int32
	var c2, c3, c4, c5, a5, a6, c6, c7, c8, c9, da, db, n, dc, Y, a7 int32
	var dd, Z, de, a8, df, dg, dh, a9, di, dj, aa, dk, dl, dm, dn, do int32
	var ba, bb, dp, bc, dq, dr, bd, be, ds, d, dt, bf, du, dv, B, dw int32
	var bg, dx, dy, ab, dz, dA, bh, dB, bi, bj, dC, dD, bk, dE, dF, dG int32
	var dH, dI, dJ, q, bl, dK, dL, bm, bn, dM, k, bo, bp, dN, dO, dP int32
	var C, bq, dQ, g, dR, br, bs, ac, bt, dS, D, bu, bv, dT, bw, bx int32
	var by, bz, bA, dU, dV, dW, bB, bC, bD, dX, E, dY, dZ, bE, ad, d0 int32
	var d1, bF, d2, bG, d3, d4, bH, d5, d6, bI, bJ, bK, ae, d7, d8, d9 int32
	var ea, eb, ec, F, ed, ee, af, ef, eg, eh, ei, G int32
	var ej, r, ek, el, ag, H, em, en, eo, I, ep, bL int64
	bM = m.G0
	b = bM - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bO&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if bR&48 != 0 {
		u = i
		goto d
	}
	l = i
	ai = ah
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 25437567 {
		u = l
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+672))
	bW = *(*int32)(unsafe.Add(a, uint32(ai)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == bX {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if bY != 0 {
		goto b
	}
	aj = K - -64
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(e)>>6)&16380-256)))))
	ak = int32(uint32(e) >> 3)
	if int32(uint32(bZ)>>(uint(ak)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if b0 != 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b4 == 1 {
		goto b
	}
	ao = 1
	ap = ak&131071 + ao
	b5 = 0
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(ap)>>3)&32764-256)))))
	if int32(uint32(b6)>>(uint(ap)%32))&ao == b5 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if b7&48 == 0 {
		l = e
		ai = aq
		goto t
	}
	u = e
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)))
	if base.B2i32(25493792 <= uint32(ar))&base.B2i32(uint32(ar) < 25494656) != 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	ca = *(*int32)(unsafe.Add(a, uint32(au)))
	N = ca
	v = as
	w = au
	O = at
i:
	if N != 25358736 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = cb - 16
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cc != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ce&128 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(av)+968))
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av)+72))
	P = *(*int32)(unsafe.Add(a, uint32(cg+56)))
	ch = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != ch {
		goto w
	}
	ax = x
x:
	o = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if 536870912 <= uint32(o) {
		goto y
	}
	if 25 <= uint32(o) {
		goto z
	}
A:
	aF = 0
	aG = b + 48
	cF = m.G0
	f = cF - 16
	m.G0 = f
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cG != 0 {
		y = 9
		goto j
	}
	aH = 1
	aI = o << 2
	if uint32(aI) <= uint32(aH) {
		goto B
	}
	V = aI
C:
	aJ = (0-V)&7 + V
	if 103 < uint32(aJ) {
		y = 25
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>3))+uint32(_consts[38]))))
	y = cH
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cM = Fn6086(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cM
E:
	if z != 0 {
		goto F
	}
	W = 0
G:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+796))
	if cQ != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if W != 0 {
		goto J
	}
	aX = aV
	aY = aF
	aZ = Q
K:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	X = aY
k:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	G = X
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bN = Fn6208(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bN
	goto e
f:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	G = af
	goto e
c:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	af = F
	goto f
L:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	F = ba
	goto c
l:
	q = 0
	bl = b + 112
	m.StepsLeft = c - 1
	dK = Fn1138(m, l0, bl, b+16)
	a = m.M
	c = m.StepsLeft
	if dK == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 536870912 <= uint64(I) {
		goto M
	}
	bm = b + 48
	if 25 <= uint64(I) {
		goto N
	}
	bL = I
O:
	bq = base.I32_wrap_i64(bL)
	dQ = m.G0
	g = dQ - 16
	m.G0 = g
	dR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dR != 0 {
		D = 9
		goto m
	}
	br = 1
	bs = bq << 2
	if uint32(bs) <= uint32(br) {
		goto P
	}
	ac = bs
Q:
	bt = (0-ac)&7 + ac
	if 103 < uint32(bt) {
		D = 25
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>3))+uint32(_consts[38]))))
	D = dS
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dX = Fn6086(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dX
S:
	if E != 0 {
		goto T
	}
	ad = 0
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+796))
	if d1 != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	if ad != 0 {
		goto X
	}
	bI = bF
	bJ = q
	bK = n
Y:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bI
	ae = bJ
n:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	F = ae
	goto c
g:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	bb = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	em = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em | -498216206336
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bc = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	bd = dr + 940
	be = 32
	ds = m.G0
	d = ds - be
	m.G0 = d
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	du = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	dv = *(*int32)(unsafe.Add(a, uint32(du+bb)))
	B = *(*int32)(unsafe.Add(a, uint32(dv)+844))
	dw = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bc, B, l0, dw)
	a = m.M
	c = m.StepsLeft
	bg = d + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dx != 0 {
		goto Z
	}
	bj = 0
	m.StepsLeft = c - 1
	dC = Fn6640(m, l0, bf+72, bd, bg)
	a = m.M
	c = m.StepsLeft
	if dC == bj {
		bk = bj
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dD = Fn5157(m, l0, bg, 8637704, b+40, b+be, 0)
	a = m.M
	c = m.StepsLeft
	bk = dD
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	m.G0 = d + 32
	if bk == 0 {
		goto L
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(eo)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	goto l
v:
	m.StepsLeft = c - 1
	dn = Fn6208(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto e
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	al = 7
	am = e & al
	if am == al {
		goto ac
	}
	an = am
ad:
	m.StepsLeft = c - 1
	Fn3508(m, b1, e&-8, an)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[12])))
	an = b3
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	a1 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a1
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[39])))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c0 | 4
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	a2 = b + a1
	a3 = b + 124
	a4 = b + 136
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if a5 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c6 = Fn6978(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c6 != 0 {
		goto o
	}
	af = 0
	goto f
w:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if ci == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if aw == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cj != aw {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, cm|4)
	a = m.M
	c = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	ax = cp - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	X = ay
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	R = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, o<<2, 8637760)
	a = m.M
	c = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+796))
	if ct != 0 {
		goto ag
	}
ah:
	if az == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	goto A
ag:
	aA = 0
	cu = m.G0
	h = cu - 16
	m.G0 = h
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+248))
	*(*int32)(unsafe.Add(a, uint32(aB)+248)) = aA
	if aC == aA {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cw {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = S + 1
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1304)))
	if cx != 0 {
		U = S
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cy == 4 {
		U = S
		goto q
	}
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(aD)
	aE = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aE
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	cz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cA, j, h+aE)
	a = m.M
	c = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(p)+160))
	U = cE - aD
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = U
p:
	m.G0 = h + 16
	goto ah
ai:
	X = 0
	goto k
B:
	V = aH
	goto C
D:
	aL = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aM = 4
	m.StepsLeft = c - 1
	aN = Fn5881(m, l0, 25493912, cI, aK, aM, aL)
	a = m.M
	c = m.StepsLeft
	aO = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	if aN != 0 {
		goto aj
	}
	aR = aL
	aS = aP
	aT = aO
ak:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	z = aR
	goto E
aj:
	aQ = 0
	m.StepsLeft = c - 1
	cJ = Fn1633(m, l0, (y+2)&255, aQ, f+12, aQ)
	a = m.M
	c = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = cJ
	aS = cL
	aT = cK
	goto ak
F:
	cN = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = c - 1
	cO = Fn5318(m, z, l0, cN, aF, o, 4)
	a = m.M
	c = m.StepsLeft
	if cO != 0 {
		goto al
	}
	aU = 0
am:
	W = aU
	goto G
al:
	aU = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cR = Fn5840(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cR != 0 {
		goto an
	}
	aW = 0
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = cU
	aY = aW
	aZ = cT
	goto K
an:
	aW = cS
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dm
	goto l
aq:
	m.StepsLeft = c - 1
	c9 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if c9 != 0 {
		goto o
	}
	af = 0
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a6 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Y = base.I32_wrap_i64(r)
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dd = *(*int32)(unsafe.Add(a, uint32(a7)))
	Z = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(Z == 25515568)|base.B2i32(Z == 25515592) != 0 {
		ag = r
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if de&48 == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if a9 == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if di != 0 {
		ag = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	el = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el | -498216206336
	m.StepsLeft = c - 1
	aa = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if aa != 0 {
		goto as
	}
at:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	F = 0
	goto c
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+132))
	m.StepsLeft = c - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, a8, Y)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto h
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ag = ek
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = int32(uint32(dy) >> 8)
	dz = *(*int32)(unsafe.Add(a, uint32(B)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	bh = int32(uint32(dA)>>6) & 31
	if uint32(ab) < uint32(bh) {
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = dB + (ab-bh)<<3
av:
	en = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = en
	goto ab
au:
	bi = B + ab<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ae = q
	goto n
N:
	bn = base.I32_wrap_i64(I) << 2
	dM = m.G0
	k = dM - 16
	m.G0 = k
	if bn < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bn, 8637760)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+88))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+796))
	if dP == 0 {
		C = bp
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bp
r:
	m.G0 = k + 16
	if C == 0 {
		ae = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	ep = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = ep
	goto O
aw:
	bo = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bo)
	a = m.M
	c = m.StepsLeft
	C = bo
	goto r
P:
	ac = br
	goto Q
R:
	bv = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = 4
	m.StepsLeft = c - 1
	bx = Fn5881(m, l0, 25493912, dT, bu, bw, bv)
	a = m.M
	c = m.StepsLeft
	by = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bz
	if bx != 0 {
		goto ax
	}
	bB = bv
	bC = bz
	bD = by
ay:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	E = bB
	goto S
ax:
	bA = 0
	m.StepsLeft = c - 1
	dU = Fn1633(m, l0, (D+2)&255, bA, g+12, bA)
	a = m.M
	c = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = dU
	bC = dW
	bD = dV
	goto ay
T:
	dY = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = c - 1
	dZ = Fn5318(m, E, l0, dY, 0, bq, 4)
	a = m.M
	c = m.StepsLeft
	if dZ != 0 {
		goto az
	}
	bE = 0
aA:
	ad = bE
	goto U
az:
	bE = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = 0
	m.StepsLeft = c - 1
	d3 = Fn6207(m, l0, b+32, bl, d2, bG)
	a = m.M
	c = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d3 != 0 {
		goto aB
	}
	bH = bG
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = d6
	bJ = bH
	bK = d5
	goto Y
aB:
	bH = d4
	goto aC
}
func Fn6062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, b, i, s, J, t, bN, bO, bP, bQ, ah, bR, l, ai, bS, bT int32
	var bU, bV, bW, bX, e, K, bY, aj, bZ, ak, L, b0, b1, al, am, b2 int32
	var b3, an, b4, ao, ap, b5, b6, aq, b7, u, b8, b9, ar, as, at, au int32
	var ca, N, v, w, O, cb, x, cc, cd, ce, av, cf, cg, P, ch, ci int32
	var aw, cj, ck, cl, cm, cn, co, cp, ax, o, Q, ay, cq, R, az, cr int32
	var cs, ct, aA, cu, h, cv, aB, aC, p, cw, S, j, T, cx, cy, aD int32
	var aE, cz, cA, cB, cC, cD, cE, U, aF, aG, cF, f, cG, aH, aI, V int32
	var aJ, cH, y, aK, aL, cI, aM, aN, aO, aP, aQ, cJ, cK, cL, aR, aS int32
	var aT, cM, z, cN, cO, aU, W, cP, cQ, aV, cR, cS, aW, cT, cU, aX int32
	var aY, aZ, X, cV, cW, A, cX, a0, a1, cY, cZ, c0, c1, a2, a3, a4 int32
	var c2, c3, c4, c5, a5, a6, c6, c7, c8, c9, da, db, n, dc, Y, a7 int32
	var dd, Z, de, a8, df, dg, dh, a9, di, dj, aa, dk, dl, dm, dn, do int32
	var ba, bb, dp, bc, dq, dr, bd, be, ds, d, dt, bf, du, dv, B, dw int32
	var bg, dx, dy, ab, dz, dA, bh, dB, bi, bj, dC, dD, bk, dE, dF, dG int32
	var dH, dI, dJ, q, bl, dK, dL, bm, bn, dM, k, bo, bp, dN, dO, dP int32
	var C, bq, dQ, g, dR, br, bs, ac, bt, dS, D, bu, bv, dT, bw, bx int32
	var by, bz, bA, dU, dV, dW, bB, bC, bD, dX, E, dY, dZ, bE, ad, d0 int32
	var d1, bF, d2, bG, d3, d4, bH, d5, d6, bI, bJ, bK, ae, d7, d8, d9 int32
	var ea, eb, ec, F, ed, ee, af, ef, eg, eh, ei, G int32
	var ej, r, ek, el, ag, H, em, en, eo, I, ep, bL int64
	bM = m.G0
	b = bM - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bO&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if bR&48 != 0 {
		u = i
		goto d
	}
	l = i
	ai = ah
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 25437567 {
		u = l
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+672))
	bW = *(*int32)(unsafe.Add(a, uint32(ai)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == bX {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if bY != 0 {
		goto b
	}
	aj = K - -64
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(e)>>6)&16380-256)))))
	ak = int32(uint32(e) >> 3)
	if int32(uint32(bZ)>>(uint(ak)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if b0 != 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b4 == 1 {
		goto b
	}
	ao = 1
	ap = ak&131071 + ao
	b5 = 0
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(ap)>>3)&32764-256)))))
	if int32(uint32(b6)>>(uint(ap)%32))&ao == b5 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if b7&48 == 0 {
		l = e
		ai = aq
		goto t
	}
	u = e
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)))
	if base.B2i32(25493792 <= uint32(ar))&base.B2i32(uint32(ar) < 25494656) != 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	ca = *(*int32)(unsafe.Add(a, uint32(au)))
	N = ca
	v = as
	w = au
	O = at
i:
	if N != 25358736 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = cb - 16
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cc != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ce&128 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(av)+968))
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av)+72))
	P = *(*int32)(unsafe.Add(a, uint32(cg+56)))
	ch = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != ch {
		goto w
	}
	ax = x
x:
	o = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if 536870912 <= uint32(o) {
		goto y
	}
	if 25 <= uint32(o) {
		goto z
	}
A:
	aF = 0
	aG = b + 48
	cF = m.G0
	f = cF - 16
	m.G0 = f
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cG != 0 {
		y = 9
		goto j
	}
	aH = 1
	aI = o << 2
	if uint32(aI) <= uint32(aH) {
		goto B
	}
	V = aI
C:
	aJ = (0-V)&7 + V
	if 103 < uint32(aJ) {
		y = 25
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>3))+uint32(_consts[38]))))
	y = cH
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cM = Fn6087(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cM
E:
	if z != 0 {
		goto F
	}
	W = 0
G:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+796))
	if cQ != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if W != 0 {
		goto J
	}
	aX = aV
	aY = aF
	aZ = Q
K:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	X = aY
k:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	G = X
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bN = Fn6209(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bN
	goto e
f:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	G = af
	goto e
c:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	af = F
	goto f
L:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	F = ba
	goto c
l:
	q = 0
	bl = b + 112
	m.StepsLeft = c - 1
	dK = Fn1138(m, l0, bl, b+16)
	a = m.M
	c = m.StepsLeft
	if dK == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 536870912 <= uint64(I) {
		goto M
	}
	bm = b + 48
	if 25 <= uint64(I) {
		goto N
	}
	bL = I
O:
	bq = base.I32_wrap_i64(bL)
	dQ = m.G0
	g = dQ - 16
	m.G0 = g
	dR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dR != 0 {
		D = 9
		goto m
	}
	br = 1
	bs = bq << 2
	if uint32(bs) <= uint32(br) {
		goto P
	}
	ac = bs
Q:
	bt = (0-ac)&7 + ac
	if 103 < uint32(bt) {
		D = 25
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>3))+uint32(_consts[38]))))
	D = dS
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dX = Fn6087(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dX
S:
	if E != 0 {
		goto T
	}
	ad = 0
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+796))
	if d1 != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	if ad != 0 {
		goto X
	}
	bI = bF
	bJ = q
	bK = n
Y:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bI
	ae = bJ
n:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	F = ae
	goto c
g:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	bb = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	em = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em | -498216206336
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bc = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	bd = dr + 940
	be = 32
	ds = m.G0
	d = ds - be
	m.G0 = d
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	du = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	dv = *(*int32)(unsafe.Add(a, uint32(du+bb)))
	B = *(*int32)(unsafe.Add(a, uint32(dv)+844))
	dw = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bc, B, l0, dw)
	a = m.M
	c = m.StepsLeft
	bg = d + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dx != 0 {
		goto Z
	}
	bj = 0
	m.StepsLeft = c - 1
	dC = Fn6640(m, l0, bf+72, bd, bg)
	a = m.M
	c = m.StepsLeft
	if dC == bj {
		bk = bj
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dD = Fn5157(m, l0, bg, 8637704, b+40, b+be, 0)
	a = m.M
	c = m.StepsLeft
	bk = dD
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	m.G0 = d + 32
	if bk == 0 {
		goto L
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(eo)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	goto l
v:
	m.StepsLeft = c - 1
	dn = Fn6209(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto e
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	al = 7
	am = e & al
	if am == al {
		goto ac
	}
	an = am
ad:
	m.StepsLeft = c - 1
	Fn3508(m, b1, e&-8, an)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[12])))
	an = b3
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	a1 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a1
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[39])))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c0 | 4
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	a2 = b + a1
	a3 = b + 124
	a4 = b + 136
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if a5 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c6 = Fn6978(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c6 != 0 {
		goto o
	}
	af = 0
	goto f
w:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if ci == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if aw == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cj != aw {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, cm|4)
	a = m.M
	c = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	ax = cp - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	X = ay
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	R = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, o<<2, 8637760)
	a = m.M
	c = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+796))
	if ct != 0 {
		goto ag
	}
ah:
	if az == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	goto A
ag:
	aA = 0
	cu = m.G0
	h = cu - 16
	m.G0 = h
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+248))
	*(*int32)(unsafe.Add(a, uint32(aB)+248)) = aA
	if aC == aA {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cw {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = S + 1
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1304)))
	if cx != 0 {
		U = S
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cy == 4 {
		U = S
		goto q
	}
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(aD)
	aE = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aE
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	cz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cA, j, h+aE)
	a = m.M
	c = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(p)+160))
	U = cE - aD
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = U
p:
	m.G0 = h + 16
	goto ah
ai:
	X = 0
	goto k
B:
	V = aH
	goto C
D:
	aL = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aM = 4
	m.StepsLeft = c - 1
	aN = Fn5881(m, l0, 25493936, cI, aK, aM, aL)
	a = m.M
	c = m.StepsLeft
	aO = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	if aN != 0 {
		goto aj
	}
	aR = aL
	aS = aP
	aT = aO
ak:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	z = aR
	goto E
aj:
	aQ = 0
	m.StepsLeft = c - 1
	cJ = Fn1633(m, l0, (y+2)&255, aQ, f+12, aQ)
	a = m.M
	c = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = cJ
	aS = cL
	aT = cK
	goto ak
F:
	cN = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = c - 1
	cO = Fn5318(m, z, l0, cN, aF, o, 4)
	a = m.M
	c = m.StepsLeft
	if cO != 0 {
		goto al
	}
	aU = 0
am:
	W = aU
	goto G
al:
	aU = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cR = Fn5841(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cR != 0 {
		goto an
	}
	aW = 0
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = cU
	aY = aW
	aZ = cT
	goto K
an:
	aW = cS
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dm
	goto l
aq:
	m.StepsLeft = c - 1
	c9 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if c9 != 0 {
		goto o
	}
	af = 0
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a6 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Y = base.I32_wrap_i64(r)
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dd = *(*int32)(unsafe.Add(a, uint32(a7)))
	Z = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(Z == 25515568)|base.B2i32(Z == 25515592) != 0 {
		ag = r
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if de&48 == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if a9 == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if di != 0 {
		ag = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	el = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el | -498216206336
	m.StepsLeft = c - 1
	aa = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if aa != 0 {
		goto as
	}
at:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	F = 0
	goto c
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+132))
	m.StepsLeft = c - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, a8, Y)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto h
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ag = ek
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = int32(uint32(dy) >> 8)
	dz = *(*int32)(unsafe.Add(a, uint32(B)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	bh = int32(uint32(dA)>>6) & 31
	if uint32(ab) < uint32(bh) {
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = dB + (ab-bh)<<3
av:
	en = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = en
	goto ab
au:
	bi = B + ab<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ae = q
	goto n
N:
	bn = base.I32_wrap_i64(I) << 2
	dM = m.G0
	k = dM - 16
	m.G0 = k
	if bn < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bn, 8637760)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+88))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+796))
	if dP == 0 {
		C = bp
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bp
r:
	m.G0 = k + 16
	if C == 0 {
		ae = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	ep = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = ep
	goto O
aw:
	bo = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bo)
	a = m.M
	c = m.StepsLeft
	C = bo
	goto r
P:
	ac = br
	goto Q
R:
	bv = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = 4
	m.StepsLeft = c - 1
	bx = Fn5881(m, l0, 25493936, dT, bu, bw, bv)
	a = m.M
	c = m.StepsLeft
	by = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bz
	if bx != 0 {
		goto ax
	}
	bB = bv
	bC = bz
	bD = by
ay:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	E = bB
	goto S
ax:
	bA = 0
	m.StepsLeft = c - 1
	dU = Fn1633(m, l0, (D+2)&255, bA, g+12, bA)
	a = m.M
	c = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = dU
	bC = dW
	bD = dV
	goto ay
T:
	dY = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = c - 1
	dZ = Fn5318(m, E, l0, dY, 0, bq, 4)
	a = m.M
	c = m.StepsLeft
	if dZ != 0 {
		goto az
	}
	bE = 0
aA:
	ad = bE
	goto U
az:
	bE = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = 0
	m.StepsLeft = c - 1
	d3 = Fn6210(m, l0, b+32, bl, d2, bG)
	a = m.M
	c = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d3 != 0 {
		goto aB
	}
	bH = bG
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = d6
	bJ = bH
	bK = d5
	goto Y
aB:
	bH = d4
	goto aC
}
func Fn6063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, b, i, s, J, t, bN, bO, bP, bQ, ah, bR, l, ai, bS, bT int32
	var bU, bV, bW, bX, e, K, bY, aj, bZ, ak, L, b0, b1, al, am, b2 int32
	var b3, an, b4, ao, ap, b5, b6, aq, b7, u, b8, b9, ar, as, at, au int32
	var ca, N, v, w, O, cb, x, cc, cd, ce, av, cf, cg, P, ch, ci int32
	var aw, cj, ck, cl, cm, cn, co, cp, ax, o, Q, ay, cq, R, az, cr int32
	var cs, ct, aA, cu, h, cv, aB, aC, p, cw, S, j, T, cx, cy, aD int32
	var aE, cz, cA, cB, cC, cD, cE, U, aF, aG, cF, f, cG, aH, aI, V int32
	var aJ, cH, y, aK, aL, cI, aM, aN, aO, aP, aQ, cJ, cK, cL, aR, aS int32
	var aT, cM, z, cN, cO, aU, W, cP, cQ, aV, cR, cS, aW, cT, cU, aX int32
	var aY, aZ, X, cV, cW, A, cX, a0, a1, cY, cZ, c0, c1, a2, a3, a4 int32
	var c2, c3, c4, c5, a5, a6, c6, c7, c8, c9, da, db, n, dc, Y, a7 int32
	var dd, Z, de, a8, df, dg, dh, a9, di, dj, aa, dk, dl, dm, dn, do int32
	var ba, bb, dp, bc, dq, dr, bd, be, ds, d, dt, bf, du, dv, B, dw int32
	var bg, dx, dy, ab, dz, dA, bh, dB, bi, bj, dC, dD, bk, dE, dF, dG int32
	var dH, dI, dJ, q, bl, dK, dL, bm, bn, dM, k, bo, bp, dN, dO, dP int32
	var C, bq, dQ, g, dR, br, bs, ac, bt, dS, D, bu, bv, dT, bw, bx int32
	var by, bz, bA, dU, dV, dW, bB, bC, bD, dX, E, dY, dZ, bE, ad, d0 int32
	var d1, bF, d2, bG, d3, d4, bH, d5, d6, bI, bJ, bK, ae, d7, d8, d9 int32
	var ea, eb, ec, F, ed, ee, af, ef, eg, eh, ei, G int32
	var ej, r, ek, el, ag, H, em, en, eo, I, ep, bL int64
	bM = m.G0
	b = bM - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bO&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if bR&48 != 0 {
		u = i
		goto d
	}
	l = i
	ai = ah
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 25437567 {
		u = l
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+672))
	bW = *(*int32)(unsafe.Add(a, uint32(ai)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == bX {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if bY != 0 {
		goto b
	}
	aj = K - -64
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(e)>>6)&16380-256)))))
	ak = int32(uint32(e) >> 3)
	if int32(uint32(bZ)>>(uint(ak)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if b0 != 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b4 == 1 {
		goto b
	}
	ao = 1
	ap = ak&131071 + ao
	b5 = 0
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(ap)>>3)&32764-256)))))
	if int32(uint32(b6)>>(uint(ap)%32))&ao == b5 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if b7&48 == 0 {
		l = e
		ai = aq
		goto t
	}
	u = e
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)))
	if base.B2i32(25493792 <= uint32(ar))&base.B2i32(uint32(ar) < 25494656) != 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	ca = *(*int32)(unsafe.Add(a, uint32(au)))
	N = ca
	v = as
	w = au
	O = at
i:
	if N != 25358736 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = cb - 16
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cc != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ce&128 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(av)+968))
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av)+72))
	P = *(*int32)(unsafe.Add(a, uint32(cg+56)))
	ch = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != ch {
		goto w
	}
	ax = x
x:
	o = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if 268435456 <= uint32(o) {
		goto y
	}
	if 13 <= uint32(o) {
		goto z
	}
A:
	aF = 0
	aG = b + 48
	cF = m.G0
	f = cF - 16
	m.G0 = f
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cG != 0 {
		y = 9
		goto j
	}
	aH = 1
	aI = o << 3
	if uint32(aI) <= uint32(aH) {
		goto B
	}
	V = aI
C:
	aJ = (0-V)&7 + V
	if 103 < uint32(aJ) {
		y = 25
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>3))+uint32(_consts[38]))))
	y = cH
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cM = Fn6088(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cM
E:
	if z != 0 {
		goto F
	}
	W = 0
G:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+796))
	if cQ != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if W != 0 {
		goto J
	}
	aX = aV
	aY = aF
	aZ = Q
K:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	X = aY
k:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	G = X
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bN = Fn6211(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bN
	goto e
f:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	G = af
	goto e
c:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	af = F
	goto f
L:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	F = ba
	goto c
l:
	q = 0
	bl = b + 112
	m.StepsLeft = c - 1
	dK = Fn1138(m, l0, bl, b+16)
	a = m.M
	c = m.StepsLeft
	if dK == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 268435456 <= uint64(I) {
		goto M
	}
	bm = b + 48
	if 13 <= uint64(I) {
		goto N
	}
	bL = I
O:
	bq = base.I32_wrap_i64(bL)
	dQ = m.G0
	g = dQ - 16
	m.G0 = g
	dR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dR != 0 {
		D = 9
		goto m
	}
	br = 1
	bs = bq << 3
	if uint32(bs) <= uint32(br) {
		goto P
	}
	ac = bs
Q:
	bt = (0-ac)&7 + ac
	if 103 < uint32(bt) {
		D = 25
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>3))+uint32(_consts[38]))))
	D = dS
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dX = Fn6088(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dX
S:
	if E != 0 {
		goto T
	}
	ad = 0
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+796))
	if d1 != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	if ad != 0 {
		goto X
	}
	bI = bF
	bJ = q
	bK = n
Y:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bI
	ae = bJ
n:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	F = ae
	goto c
g:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	bb = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	em = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em | -498216206336
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bc = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	bd = dr + 940
	be = 32
	ds = m.G0
	d = ds - be
	m.G0 = d
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	du = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	dv = *(*int32)(unsafe.Add(a, uint32(du+bb)))
	B = *(*int32)(unsafe.Add(a, uint32(dv)+844))
	dw = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bc, B, l0, dw)
	a = m.M
	c = m.StepsLeft
	bg = d + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dx != 0 {
		goto Z
	}
	bj = 0
	m.StepsLeft = c - 1
	dC = Fn6640(m, l0, bf+72, bd, bg)
	a = m.M
	c = m.StepsLeft
	if dC == bj {
		bk = bj
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dD = Fn5157(m, l0, bg, 8637704, b+40, b+be, 0)
	a = m.M
	c = m.StepsLeft
	bk = dD
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	m.G0 = d + 32
	if bk == 0 {
		goto L
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(eo)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	goto l
v:
	m.StepsLeft = c - 1
	dn = Fn6211(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto e
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	al = 7
	am = e & al
	if am == al {
		goto ac
	}
	an = am
ad:
	m.StepsLeft = c - 1
	Fn3508(m, b1, e&-8, an)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[12])))
	an = b3
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	a1 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a1
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[39])))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c0 | 4
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	a2 = b + a1
	a3 = b + 124
	a4 = b + 136
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if a5 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c6 = Fn6978(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c6 != 0 {
		goto o
	}
	af = 0
	goto f
w:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if ci == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if aw == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cj != aw {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, cm|4)
	a = m.M
	c = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	ax = cp - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	X = ay
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	R = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, o<<3, 8637760)
	a = m.M
	c = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+796))
	if ct != 0 {
		goto ag
	}
ah:
	if az == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	goto A
ag:
	aA = 0
	cu = m.G0
	h = cu - 16
	m.G0 = h
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+248))
	*(*int32)(unsafe.Add(a, uint32(aB)+248)) = aA
	if aC == aA {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cw {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = S + 1
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1304)))
	if cx != 0 {
		U = S
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cy == 4 {
		U = S
		goto q
	}
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(aD)
	aE = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aE
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	cz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cA, j, h+aE)
	a = m.M
	c = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(p)+160))
	U = cE - aD
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = U
p:
	m.G0 = h + 16
	goto ah
ai:
	X = 0
	goto k
B:
	V = aH
	goto C
D:
	aL = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aM = 4
	m.StepsLeft = c - 1
	aN = Fn5881(m, l0, 25493960, cI, aK, aM, aL)
	a = m.M
	c = m.StepsLeft
	aO = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	if aN != 0 {
		goto aj
	}
	aR = aL
	aS = aP
	aT = aO
ak:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	z = aR
	goto E
aj:
	aQ = 0
	m.StepsLeft = c - 1
	cJ = Fn1633(m, l0, (y+2)&255, aQ, f+12, aQ)
	a = m.M
	c = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = cJ
	aS = cL
	aT = cK
	goto ak
F:
	cN = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = c - 1
	cO = Fn5318(m, z, l0, cN, aF, o, 8)
	a = m.M
	c = m.StepsLeft
	if cO != 0 {
		goto al
	}
	aU = 0
am:
	W = aU
	goto G
al:
	aU = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cR = Fn5842(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cR != 0 {
		goto an
	}
	aW = 0
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = cU
	aY = aW
	aZ = cT
	goto K
an:
	aW = cS
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dm
	goto l
aq:
	m.StepsLeft = c - 1
	c9 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if c9 != 0 {
		goto o
	}
	af = 0
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a6 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Y = base.I32_wrap_i64(r)
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dd = *(*int32)(unsafe.Add(a, uint32(a7)))
	Z = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(Z == 25515568)|base.B2i32(Z == 25515592) != 0 {
		ag = r
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if de&48 == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if a9 == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if di != 0 {
		ag = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	el = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el | -498216206336
	m.StepsLeft = c - 1
	aa = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if aa != 0 {
		goto as
	}
at:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	F = 0
	goto c
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+132))
	m.StepsLeft = c - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, a8, Y)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto h
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ag = ek
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = int32(uint32(dy) >> 8)
	dz = *(*int32)(unsafe.Add(a, uint32(B)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	bh = int32(uint32(dA)>>6) & 31
	if uint32(ab) < uint32(bh) {
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = dB + (ab-bh)<<3
av:
	en = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = en
	goto ab
au:
	bi = B + ab<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ae = q
	goto n
N:
	bn = base.I32_wrap_i64(I) << 3
	dM = m.G0
	k = dM - 16
	m.G0 = k
	if bn < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bn, 8637760)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+88))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+796))
	if dP == 0 {
		C = bp
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bp
r:
	m.G0 = k + 16
	if C == 0 {
		ae = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	ep = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = ep
	goto O
aw:
	bo = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bo)
	a = m.M
	c = m.StepsLeft
	C = bo
	goto r
P:
	ac = br
	goto Q
R:
	bv = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = 4
	m.StepsLeft = c - 1
	bx = Fn5881(m, l0, 25493960, dT, bu, bw, bv)
	a = m.M
	c = m.StepsLeft
	by = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bz
	if bx != 0 {
		goto ax
	}
	bB = bv
	bC = bz
	bD = by
ay:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	E = bB
	goto S
ax:
	bA = 0
	m.StepsLeft = c - 1
	dU = Fn1633(m, l0, (D+2)&255, bA, g+12, bA)
	a = m.M
	c = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = dU
	bC = dW
	bD = dV
	goto ay
T:
	dY = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = c - 1
	dZ = Fn5318(m, E, l0, dY, 0, bq, 8)
	a = m.M
	c = m.StepsLeft
	if dZ != 0 {
		goto az
	}
	bE = 0
aA:
	ad = bE
	goto U
az:
	bE = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = 0
	m.StepsLeft = c - 1
	d3 = Fn6212(m, l0, b+32, bl, d2, bG)
	a = m.M
	c = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d3 != 0 {
		goto aB
	}
	bH = bG
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = d6
	bJ = bH
	bK = d5
	goto Y
aB:
	bH = d4
	goto aC
}
func Fn6064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bK, b, i, s, J, t, bL, bM, bN, bO, aj, bP, l, ak, bQ, bR int32
	var bS, bT, bU, bV, e, K, bW, al, bX, am, L, bY, bZ, an, ao, b0 int32
	var b1, ap, b2, aq, ar, b3, b4, as, b5, u, b6, b7, at, au, av, aw int32
	var b8, N, v, w, O, b9, x, ca, cb, cc, ax, cd, ce, P, cf, cg int32
	var ay, ch, ci, cj, ck, cl, cm, cn, az, n, Q, R, co, S, aA, cp int32
	var cq, cr, aB, cs, h, ct, aC, aD, p, cu, T, j, U, cv, cw, aE int32
	var aF, cx, cy, cz, cA, cB, cC, V, aG, aH, cD, f, cE, aI, W, aJ int32
	var cF, y, aK, aL, cG, aM, aN, aO, aP, aQ, cH, cI, cJ, aR, aS, aT int32
	var cK, z, cL, cM, aU, X, cN, cO, aV, cP, cQ, aW, cR, cS, aX, aY int32
	var aZ, Y, cT, cU, A, cV, a0, a1, cW, cX, cY, cZ, a2, a3, a4, c0 int32
	var c1, c2, c3, a5, a6, c4, c5, c6, c7, c8, c9, o, da, Z, a7, db int32
	var aa, dc, a8, dd, de, df, a9, dg, dh, ab, di, dj, dk, dl, dm, ba int32
	var bb, dn, bc, do, dp, bd, be, dq, d, dr, bf, ds, dt, B, du, bg int32
	var dv, dw, ac, dx, dy, bh, dz, bi, bj, dA, dB, bk, dC, dD, dE, dF int32
	var dG, dH, q, bl, dI, dJ, bm, bn, dK, k, bo, bp, dL, dM, dN, C int32
	var ad, dO, g, dP, bq, ae, br, dQ, D, bs, bt, dR, bu, bv, bw, bx int32
	var by, dS, dT, dU, bz, bA, bB, dV, E, dW, dX, bC, af, dY, dZ, bD int32
	var d0, bE, d1, d2, bF, d3, d4, bG, bH, bI, ag, d5, d6, d7, d8, d9 int32
	var ea, F, eb, ec, ah, ed, ee, ef, eg, G int32
	var eh, r, ei, ej, ai, H, ek, el, em, I, en, bJ int64
	bK = m.G0
	b = bK - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bM&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if bO != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if bP&48 != 0 {
		u = i
		goto d
	}
	l = i
	ak = aj
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR != 25437567 {
		u = l
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+672))
	bU = *(*int32)(unsafe.Add(a, uint32(ak)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bT == bV {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if bW != 0 {
		goto b
	}
	al = K - -64
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(e)>>6)&16380-256)))))
	am = int32(uint32(e) >> 3)
	if int32(uint32(bX)>>(uint(am)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if bY != 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b2 == 1 {
		goto b
	}
	aq = 1
	ar = am&131071 + aq
	b3 = 0
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(ar)>>3)&32764-256)))))
	if int32(uint32(b4)>>(uint(ar)%32))&aq == b3 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if b5&48 == 0 {
		l = e
		ak = as
		goto t
	}
	u = e
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	at = *(*int32)(unsafe.Add(a, uint32(b7)))
	if base.B2i32(25493792 <= uint32(at))&base.B2i32(uint32(at) < 25494656) != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = b8
	v = au
	w = aw
	O = av
i:
	if N != 25358736 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = b9 - 16
	ca = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ca != cb {
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cc&128 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)+968))
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	P = *(*int32)(unsafe.Add(a, uint32(ce+56)))
	cf = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != cf {
		goto w
	}
	az = x
x:
	n = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co
	if n < R {
		goto y
	}
	if 97 <= uint32(n) {
		goto z
	}
A:
	aG = 0
	aH = b + 48
	cD = m.G0
	f = cD - 16
	m.G0 = f
	cE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cE != 0 {
		y = 9
		goto j
	}
	aI = 1
	if uint32(n) <= uint32(aI) {
		goto B
	}
	W = n
C:
	aJ = (0-W)&7 + W
	if 103 < uint32(aJ) {
		y = 25
		goto j
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>3))+uint32(_consts[38]))))
	y = cF
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cK = Fn6089(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cK
E:
	if z != 0 {
		goto F
	}
	X = 0
G:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+796))
	if cO != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if X != 0 {
		goto J
	}
	aX = aV
	aY = aG
	aZ = Q
K:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	Y = aY
k:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	G = Y
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bL = Fn6213(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bL
	goto e
f:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	G = ah
	goto e
c:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	ah = F
	goto f
L:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	F = ba
	goto c
l:
	q = 0
	bl = b + 112
	m.StepsLeft = c - 1
	dI = Fn1138(m, l0, bl, b+16)
	a = m.M
	c = m.StepsLeft
	if dI == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 2147483648 <= uint64(I) {
		goto M
	}
	bm = b + 48
	if 97 <= uint64(I) {
		goto N
	}
	bJ = I
O:
	ad = base.I32_wrap_i64(bJ)
	dO = m.G0
	g = dO - 16
	m.G0 = g
	dP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dP != 0 {
		D = 9
		goto m
	}
	bq = 1
	if uint32(ad) <= uint32(bq) {
		goto P
	}
	ae = ad
Q:
	br = (0-ae)&7 + ae
	if 103 < uint32(br) {
		D = 25
		goto m
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(br)>>3))+uint32(_consts[38]))))
	D = dQ
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bs != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dV = Fn6089(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dV
S:
	if E != 0 {
		goto T
	}
	af = 0
U:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+796))
	if dZ != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bD
	if af != 0 {
		goto X
	}
	bG = bD
	bH = q
	bI = o
Y:
	*(*int32)(unsafe.Add(a, uint32(bI))) = bG
	ag = bH
n:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	F = ag
	goto c
g:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	bb = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ek | -498216206336
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bc = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[30])))
	bd = dp + 940
	be = 32
	dq = m.G0
	d = dq - be
	m.G0 = d
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dr
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ds = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+bb)))
	B = *(*int32)(unsafe.Add(a, uint32(dt)+844))
	du = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bc, B, l0, du)
	a = m.M
	c = m.StepsLeft
	bg = d + 16
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dv != 0 {
		goto Z
	}
	bj = 0
	m.StepsLeft = c - 1
	dA = Fn6640(m, l0, bf+72, bd, bg)
	a = m.M
	c = m.StepsLeft
	if dA == bj {
		bk = bj
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dB = Fn5157(m, l0, bg, 8637704, b+40, b+be, 0)
	a = m.M
	c = m.StepsLeft
	bk = dB
aa:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	m.G0 = d + 32
	if bk == 0 {
		goto L
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(em)
	dE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	goto l
v:
	m.StepsLeft = c - 1
	dl = Fn6213(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dl
	goto e
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	an = 7
	ao = e & an
	if ao == an {
		goto ac
	}
	ap = ao
ad:
	m.StepsLeft = c - 1
	Fn3508(m, bZ, e&-8, ap)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[12])))
	ap = b1
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	a1 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a1
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[39])))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY | 4
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	a2 = b + a1
	a3 = b + 124
	a4 = b + 136
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if a5 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c4 = Fn6978(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	if c4 != 0 {
		goto o
	}
	ah = 0
	goto f
w:
	cg = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if cg == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if ay == 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ch != ay {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[39])))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, ck|4)
	a = m.M
	c = m.StepsLeft
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	az = cn - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	Y = R
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	S = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, n, 8637760)
	a = m.M
	c = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+88))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+796))
	if cr != 0 {
		goto ag
	}
ah:
	if aA == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	goto A
ag:
	aB = 0
	cs = m.G0
	h = cs - 16
	m.G0 = h
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	aC = *(*int32)(unsafe.Add(a, uint32(ct)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+248))
	*(*int32)(unsafe.Add(a, uint32(aC)+248)) = aB
	if aD == aB {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cu {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = T + 1
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1304)))
	if cv != 0 {
		V = T
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cw == 4 {
		V = T
		goto q
	}
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+1304)) = uint8(aE)
	aF = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aF
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aD
	cx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cy, j, h+aF)
	a = m.M
	c = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+1304)) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(p)+160))
	V = cC - aE
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = V
p:
	m.G0 = h + 16
	goto ah
ai:
	Y = 0
	goto k
B:
	W = aI
	goto C
D:
	aL = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aM = 4
	m.StepsLeft = c - 1
	aN = Fn5881(m, l0, 25493984, cG, aK, aM, aL)
	a = m.M
	c = m.StepsLeft
	aO = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	if aN != 0 {
		goto aj
	}
	aR = aL
	aS = aP
	aT = aO
ak:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	z = aR
	goto E
aj:
	aQ = 0
	m.StepsLeft = c - 1
	cH = Fn1633(m, l0, (y+2)&255, aQ, f+12, aQ)
	a = m.M
	c = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = cH
	aS = cJ
	aT = cI
	goto ak
F:
	cL = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.StepsLeft = c - 1
	cM = Fn5318(m, z, l0, cL, aG, n, 1)
	a = m.M
	c = m.StepsLeft
	if cM != 0 {
		goto al
	}
	aU = 0
am:
	X = aU
	goto G
al:
	aU = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cP = Fn5843(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cP != 0 {
		goto an
	}
	aW = 0
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = cS
	aY = aW
	aZ = cR
	goto K
an:
	aW = cQ
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = da
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dk
	goto l
aq:
	m.StepsLeft = c - 1
	c7 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	if c7 != 0 {
		goto o
	}
	ah = 0
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a6 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Z = base.I32_wrap_i64(r)
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	db = *(*int32)(unsafe.Add(a, uint32(a7)))
	aa = *(*int32)(unsafe.Add(a, uint32(db)))
	if base.B2i32(aa == 25515568)|base.B2i32(aa == 25515592) != 0 {
		ai = r
		goto g
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if dc&48 == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if a9 == 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if dg != 0 {
		ai = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	m.StepsLeft = c - 1
	ab = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto as
	}
at:
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	F = 0
	goto c
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(a8)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+132))
	m.StepsLeft = c - 1
	df = m.T0[de].(func(*base.Module, int32, int32) int32)(m, a8, Z)
	a = m.M
	c = m.StepsLeft
	if df == 0 {
		goto h
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ai = ei
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = int32(uint32(dw) >> 8)
	dx = *(*int32)(unsafe.Add(a, uint32(B)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	bh = int32(uint32(dy)>>6) & 31
	if uint32(ac) < uint32(bh) {
		goto au
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = dz + (ac-bh)<<3
av:
	el = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = el
	goto ab
au:
	bi = B + ac<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ag = q
	goto n
N:
	bn = base.I32_wrap_i64(I)
	dK = m.G0
	k = dK - 16
	m.G0 = k
	if bn < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bn, 8637760)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+88))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+796))
	if dN == 0 {
		C = bp
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bp
r:
	m.G0 = k + 16
	if C == 0 {
		ag = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	en = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bJ = en
	goto O
aw:
	bo = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bo)
	a = m.M
	c = m.StepsLeft
	C = bo
	goto r
P:
	ae = bq
	goto Q
R:
	bt = 0
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bu = 4
	m.StepsLeft = c - 1
	bv = Fn5881(m, l0, 25493984, dR, bs, bu, bt)
	a = m.M
	c = m.StepsLeft
	bw = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bv
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bu
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bx
	if bv != 0 {
		goto ax
	}
	bz = bt
	bA = bx
	bB = bw
ay:
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA
	E = bz
	goto S
ax:
	by = 0
	m.StepsLeft = c - 1
	dS = Fn1633(m, l0, (D+2)&255, by, g+12, by)
	a = m.M
	c = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = dS
	bA = dU
	bB = dT
	goto ay
T:
	dW = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = c - 1
	dX = Fn5318(m, E, l0, dW, 0, ad, 1)
	a = m.M
	c = m.StepsLeft
	if dX != 0 {
		goto az
	}
	bC = 0
aA:
	af = bC
	goto U
az:
	bC = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bE = 0
	m.StepsLeft = c - 1
	d1 = Fn6214(m, l0, b+32, bl, d0, bE)
	a = m.M
	c = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d1 != 0 {
		goto aB
	}
	bF = bE
aC:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = d4
	bH = bF
	bI = d3
	goto Y
aB:
	bF = d2
	goto aC
}
func Fn6065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, b, i, s, J, t, bN, bO, bP, bQ, ah, bR, l, ai, bS, bT int32
	var bU, bV, bW, bX, e, K, bY, aj, bZ, ak, L, b0, b1, al, am, b2 int32
	var b3, an, b4, ao, ap, b5, b6, aq, b7, u, b8, b9, ar, as, at, au int32
	var ca, N, v, w, O, cb, x, cc, cd, ce, av, cf, cg, P, ch, ci int32
	var aw, cj, ck, cl, cm, cn, co, cp, ax, o, Q, ay, cq, R, az, cr int32
	var cs, ct, aA, cu, h, cv, aB, aC, p, cw, S, j, T, cx, cy, aD int32
	var aE, cz, cA, cB, cC, cD, cE, U, aF, aG, cF, f, cG, aH, aI, V int32
	var aJ, cH, y, aK, aL, cI, aM, aN, aO, aP, aQ, cJ, cK, cL, aR, aS int32
	var aT, cM, z, cN, cO, aU, W, cP, cQ, aV, cR, cS, aW, cT, cU, aX int32
	var aY, aZ, X, cV, cW, A, cX, a0, a1, cY, cZ, c0, c1, a2, a3, a4 int32
	var c2, c3, c4, c5, a5, a6, c6, c7, c8, c9, da, db, n, dc, Y, a7 int32
	var dd, Z, de, a8, df, dg, dh, a9, di, dj, aa, dk, dl, dm, dn, do int32
	var ba, bb, dp, bc, dq, dr, bd, be, ds, d, dt, bf, du, dv, B, dw int32
	var bg, dx, dy, ab, dz, dA, bh, dB, bi, bj, dC, dD, bk, dE, dF, dG int32
	var dH, dI, dJ, q, bl, dK, dL, bm, bn, dM, k, bo, bp, dN, dO, dP int32
	var C, bq, dQ, g, dR, br, bs, ac, bt, dS, D, bu, bv, dT, bw, bx int32
	var by, bz, bA, dU, dV, dW, bB, bC, bD, dX, E, dY, dZ, bE, ad, d0 int32
	var d1, bF, d2, bG, d3, d4, bH, d5, d6, bI, bJ, bK, ae, d7, d8, d9 int32
	var ea, eb, ec, F, ed, ee, af, ef, eg, eh, ei, G int32
	var ej, r, ek, el, ag, H, em, en, eo, I, ep, bL int64
	bM = m.G0
	b = bM - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bO&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if bR&48 != 0 {
		u = i
		goto d
	}
	l = i
	ai = ah
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 25437567 {
		u = l
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+672))
	bW = *(*int32)(unsafe.Add(a, uint32(ai)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == bX {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if bY != 0 {
		goto b
	}
	aj = K - -64
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(e)>>6)&16380-256)))))
	ak = int32(uint32(e) >> 3)
	if int32(uint32(bZ)>>(uint(ak)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if b0 != 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b4 == 1 {
		goto b
	}
	ao = 1
	ap = ak&131071 + ao
	b5 = 0
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(ap)>>3)&32764-256)))))
	if int32(uint32(b6)>>(uint(ap)%32))&ao == b5 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if b7&48 == 0 {
		l = e
		ai = aq
		goto t
	}
	u = e
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)))
	if base.B2i32(25493792 <= uint32(ar))&base.B2i32(uint32(ar) < 25494656) != 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	ca = *(*int32)(unsafe.Add(a, uint32(au)))
	N = ca
	v = as
	w = au
	O = at
i:
	if N != 25358736 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = cb - 16
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cc != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ce&128 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(av)+968))
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av)+72))
	P = *(*int32)(unsafe.Add(a, uint32(cg+56)))
	ch = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != ch {
		goto w
	}
	ax = x
x:
	o = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if 268435456 <= uint32(o) {
		goto y
	}
	if 13 <= uint32(o) {
		goto z
	}
A:
	aF = 0
	aG = b + 48
	cF = m.G0
	f = cF - 16
	m.G0 = f
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cG != 0 {
		y = 9
		goto j
	}
	aH = 1
	aI = o << 3
	if uint32(aI) <= uint32(aH) {
		goto B
	}
	V = aI
C:
	aJ = (0-V)&7 + V
	if 103 < uint32(aJ) {
		y = 25
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>3))+uint32(_consts[38]))))
	y = cH
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cM = Fn6090(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cM
E:
	if z != 0 {
		goto F
	}
	W = 0
G:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+796))
	if cQ != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if W != 0 {
		goto J
	}
	aX = aV
	aY = aF
	aZ = Q
K:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	X = aY
k:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	G = X
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bN = Fn6215(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bN
	goto e
f:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	G = af
	goto e
c:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	af = F
	goto f
L:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	F = ba
	goto c
l:
	q = 0
	bl = b + 112
	m.StepsLeft = c - 1
	dK = Fn1138(m, l0, bl, b+16)
	a = m.M
	c = m.StepsLeft
	if dK == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 268435456 <= uint64(I) {
		goto M
	}
	bm = b + 48
	if 13 <= uint64(I) {
		goto N
	}
	bL = I
O:
	bq = base.I32_wrap_i64(bL)
	dQ = m.G0
	g = dQ - 16
	m.G0 = g
	dR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dR != 0 {
		D = 9
		goto m
	}
	br = 1
	bs = bq << 3
	if uint32(bs) <= uint32(br) {
		goto P
	}
	ac = bs
Q:
	bt = (0-ac)&7 + ac
	if 103 < uint32(bt) {
		D = 25
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>3))+uint32(_consts[38]))))
	D = dS
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dX = Fn6090(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dX
S:
	if E != 0 {
		goto T
	}
	ad = 0
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+796))
	if d1 != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	if ad != 0 {
		goto X
	}
	bI = bF
	bJ = q
	bK = n
Y:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bI
	ae = bJ
n:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	F = ae
	goto c
g:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	bb = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	em = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em | -498216206336
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bc = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	bd = dr + 940
	be = 32
	ds = m.G0
	d = ds - be
	m.G0 = d
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	du = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	dv = *(*int32)(unsafe.Add(a, uint32(du+bb)))
	B = *(*int32)(unsafe.Add(a, uint32(dv)+844))
	dw = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bc, B, l0, dw)
	a = m.M
	c = m.StepsLeft
	bg = d + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dx != 0 {
		goto Z
	}
	bj = 0
	m.StepsLeft = c - 1
	dC = Fn6640(m, l0, bf+72, bd, bg)
	a = m.M
	c = m.StepsLeft
	if dC == bj {
		bk = bj
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dD = Fn5157(m, l0, bg, 8637704, b+40, b+be, 0)
	a = m.M
	c = m.StepsLeft
	bk = dD
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	m.G0 = d + 32
	if bk == 0 {
		goto L
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(eo)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	goto l
v:
	m.StepsLeft = c - 1
	dn = Fn6215(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto e
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	al = 7
	am = e & al
	if am == al {
		goto ac
	}
	an = am
ad:
	m.StepsLeft = c - 1
	Fn3508(m, b1, e&-8, an)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[12])))
	an = b3
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	a1 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a1
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[39])))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c0 | 4
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	a2 = b + a1
	a3 = b + 124
	a4 = b + 136
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if a5 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c6 = Fn6978(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c6 != 0 {
		goto o
	}
	af = 0
	goto f
w:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if ci == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if aw == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cj != aw {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, cm|4)
	a = m.M
	c = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	ax = cp - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	X = ay
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	R = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, o<<3, 8637760)
	a = m.M
	c = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+796))
	if ct != 0 {
		goto ag
	}
ah:
	if az == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	goto A
ag:
	aA = 0
	cu = m.G0
	h = cu - 16
	m.G0 = h
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+248))
	*(*int32)(unsafe.Add(a, uint32(aB)+248)) = aA
	if aC == aA {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cw {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = S + 1
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1304)))
	if cx != 0 {
		U = S
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cy == 4 {
		U = S
		goto q
	}
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(aD)
	aE = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aE
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	cz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cA, j, h+aE)
	a = m.M
	c = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(p)+160))
	U = cE - aD
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = U
p:
	m.G0 = h + 16
	goto ah
ai:
	X = 0
	goto k
B:
	V = aH
	goto C
D:
	aL = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aM = 4
	m.StepsLeft = c - 1
	aN = Fn5881(m, l0, 25494008, cI, aK, aM, aL)
	a = m.M
	c = m.StepsLeft
	aO = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	if aN != 0 {
		goto aj
	}
	aR = aL
	aS = aP
	aT = aO
ak:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	z = aR
	goto E
aj:
	aQ = 0
	m.StepsLeft = c - 1
	cJ = Fn1633(m, l0, (y+2)&255, aQ, f+12, aQ)
	a = m.M
	c = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = cJ
	aS = cL
	aT = cK
	goto ak
F:
	cN = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = c - 1
	cO = Fn5318(m, z, l0, cN, aF, o, 8)
	a = m.M
	c = m.StepsLeft
	if cO != 0 {
		goto al
	}
	aU = 0
am:
	W = aU
	goto G
al:
	aU = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cR = Fn5844(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cR != 0 {
		goto an
	}
	aW = 0
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = cU
	aY = aW
	aZ = cT
	goto K
an:
	aW = cS
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dm
	goto l
aq:
	m.StepsLeft = c - 1
	c9 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if c9 != 0 {
		goto o
	}
	af = 0
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a6 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Y = base.I32_wrap_i64(r)
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dd = *(*int32)(unsafe.Add(a, uint32(a7)))
	Z = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(Z == 25515568)|base.B2i32(Z == 25515592) != 0 {
		ag = r
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if de&48 == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if a9 == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if di != 0 {
		ag = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	el = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el | -498216206336
	m.StepsLeft = c - 1
	aa = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if aa != 0 {
		goto as
	}
at:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	F = 0
	goto c
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+132))
	m.StepsLeft = c - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, a8, Y)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto h
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ag = ek
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = int32(uint32(dy) >> 8)
	dz = *(*int32)(unsafe.Add(a, uint32(B)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	bh = int32(uint32(dA)>>6) & 31
	if uint32(ab) < uint32(bh) {
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = dB + (ab-bh)<<3
av:
	en = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = en
	goto ab
au:
	bi = B + ab<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ae = q
	goto n
N:
	bn = base.I32_wrap_i64(I) << 3
	dM = m.G0
	k = dM - 16
	m.G0 = k
	if bn < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bn, 8637760)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+88))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+796))
	if dP == 0 {
		C = bp
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bp
r:
	m.G0 = k + 16
	if C == 0 {
		ae = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	ep = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = ep
	goto O
aw:
	bo = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bo)
	a = m.M
	c = m.StepsLeft
	C = bo
	goto r
P:
	ac = br
	goto Q
R:
	bv = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = 4
	m.StepsLeft = c - 1
	bx = Fn5881(m, l0, 25494008, dT, bu, bw, bv)
	a = m.M
	c = m.StepsLeft
	by = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bz
	if bx != 0 {
		goto ax
	}
	bB = bv
	bC = bz
	bD = by
ay:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	E = bB
	goto S
ax:
	bA = 0
	m.StepsLeft = c - 1
	dU = Fn1633(m, l0, (D+2)&255, bA, g+12, bA)
	a = m.M
	c = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = dU
	bC = dW
	bD = dV
	goto ay
T:
	dY = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = c - 1
	dZ = Fn5318(m, E, l0, dY, 0, bq, 8)
	a = m.M
	c = m.StepsLeft
	if dZ != 0 {
		goto az
	}
	bE = 0
aA:
	ad = bE
	goto U
az:
	bE = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = 0
	m.StepsLeft = c - 1
	d3 = Fn6216(m, l0, b+32, bl, d2, bG)
	a = m.M
	c = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d3 != 0 {
		goto aB
	}
	bH = bG
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = d6
	bJ = bH
	bK = d5
	goto Y
aB:
	bH = d4
	goto aC
}
func Fn6066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, b, i, s, J, t, bN, bO, bP, bQ, ah, bR, l, ai, bS, bT int32
	var bU, bV, bW, bX, e, K, bY, aj, bZ, ak, L, b0, b1, al, am, b2 int32
	var b3, an, b4, ao, ap, b5, b6, aq, b7, u, b8, b9, ar, as, at, au int32
	var ca, N, v, w, O, cb, x, cc, cd, ce, av, cf, cg, P, ch, ci int32
	var aw, cj, ck, cl, cm, cn, co, cp, ax, o, Q, ay, cq, R, az, cr int32
	var cs, ct, aA, cu, h, cv, aB, aC, p, cw, S, j, T, cx, cy, aD int32
	var aE, cz, cA, cB, cC, cD, cE, U, aF, aG, cF, f, cG, aH, aI, V int32
	var aJ, cH, y, aK, aL, cI, aM, aN, aO, aP, aQ, cJ, cK, cL, aR, aS int32
	var aT, cM, z, cN, cO, aU, W, cP, cQ, aV, cR, cS, aW, cT, cU, aX int32
	var aY, aZ, X, cV, cW, A, cX, a0, a1, cY, cZ, c0, c1, a2, a3, a4 int32
	var c2, c3, c4, c5, a5, a6, c6, c7, c8, c9, da, db, n, dc, Y, a7 int32
	var dd, Z, de, a8, df, dg, dh, a9, di, dj, aa, dk, dl, dm, dn, do int32
	var ba, bb, dp, bc, dq, dr, bd, be, ds, d, dt, bf, du, dv, B, dw int32
	var bg, dx, dy, ab, dz, dA, bh, dB, bi, bj, dC, dD, bk, dE, dF, dG int32
	var dH, dI, dJ, q, bl, dK, dL, bm, bn, dM, k, bo, bp, dN, dO, dP int32
	var C, bq, dQ, g, dR, br, bs, ac, bt, dS, D, bu, bv, dT, bw, bx int32
	var by, bz, bA, dU, dV, dW, bB, bC, bD, dX, E, dY, dZ, bE, ad, d0 int32
	var d1, bF, d2, bG, d3, d4, bH, d5, d6, bI, bJ, bK, ae, d7, d8, d9 int32
	var ea, eb, ec, F, ed, ee, af, ef, eg, eh, ei, G int32
	var ej, r, ek, el, ag, H, em, en, eo, I, ep, bL int64
	bM = m.G0
	b = bM - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bO&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if bR&48 != 0 {
		u = i
		goto d
	}
	l = i
	ai = ah
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 25437567 {
		u = l
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+672))
	bW = *(*int32)(unsafe.Add(a, uint32(ai)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == bX {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if bY != 0 {
		goto b
	}
	aj = K - -64
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(e)>>6)&16380-256)))))
	ak = int32(uint32(e) >> 3)
	if int32(uint32(bZ)>>(uint(ak)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if b0 != 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b4 == 1 {
		goto b
	}
	ao = 1
	ap = ak&131071 + ao
	b5 = 0
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj+int32(uint32(ap)>>3)&32764-256)))))
	if int32(uint32(b6)>>(uint(ap)%32))&ao == b5 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if b7&48 == 0 {
		l = e
		ai = aq
		goto t
	}
	u = e
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)))
	if base.B2i32(25493792 <= uint32(ar))&base.B2i32(uint32(ar) < 25494656) != 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	ca = *(*int32)(unsafe.Add(a, uint32(au)))
	N = ca
	v = as
	w = au
	O = at
i:
	if N != 25358736 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = cb - 16
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cc != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ce&128 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(av)+968))
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(av)+72))
	P = *(*int32)(unsafe.Add(a, uint32(cg+56)))
	ch = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != ch {
		goto w
	}
	ax = x
x:
	o = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if 268435456 <= uint32(o) {
		goto y
	}
	if 13 <= uint32(o) {
		goto z
	}
A:
	aF = 0
	aG = b + 48
	cF = m.G0
	f = cF - 16
	m.G0 = f
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cG != 0 {
		y = 9
		goto j
	}
	aH = 1
	aI = o << 3
	if uint32(aI) <= uint32(aH) {
		goto B
	}
	V = aI
C:
	aJ = (0-V)&7 + V
	if 103 < uint32(aJ) {
		y = 25
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>3))+uint32(_consts[38]))))
	y = cH
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cM = Fn6091(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cM
E:
	if z != 0 {
		goto F
	}
	W = 0
G:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+796))
	if cQ != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if W != 0 {
		goto J
	}
	aX = aV
	aY = aF
	aZ = Q
K:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	X = aY
k:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	G = X
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bN = Fn6217(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bN
	goto e
f:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	G = af
	goto e
c:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	af = F
	goto f
L:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	F = ba
	goto c
l:
	q = 0
	bl = b + 112
	m.StepsLeft = c - 1
	dK = Fn1138(m, l0, bl, b+16)
	a = m.M
	c = m.StepsLeft
	if dK == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 268435456 <= uint64(I) {
		goto M
	}
	bm = b + 48
	if 13 <= uint64(I) {
		goto N
	}
	bL = I
O:
	bq = base.I32_wrap_i64(bL)
	dQ = m.G0
	g = dQ - 16
	m.G0 = g
	dR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dR != 0 {
		D = 9
		goto m
	}
	br = 1
	bs = bq << 3
	if uint32(bs) <= uint32(br) {
		goto P
	}
	ac = bs
Q:
	bt = (0-ac)&7 + ac
	if 103 < uint32(bt) {
		D = 25
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>3))+uint32(_consts[38]))))
	D = dS
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dX = Fn6091(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dX
S:
	if E != 0 {
		goto T
	}
	ad = 0
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+796))
	if d1 != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	if ad != 0 {
		goto X
	}
	bI = bF
	bJ = q
	bK = n
Y:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bI
	ae = bJ
n:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	F = ae
	goto c
g:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	bb = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	em = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em | -498216206336
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bc = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	bd = dr + 940
	be = 32
	ds = m.G0
	d = ds - be
	m.G0 = d
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	du = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	dv = *(*int32)(unsafe.Add(a, uint32(du+bb)))
	B = *(*int32)(unsafe.Add(a, uint32(dv)+844))
	dw = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bc, B, l0, dw)
	a = m.M
	c = m.StepsLeft
	bg = d + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dx != 0 {
		goto Z
	}
	bj = 0
	m.StepsLeft = c - 1
	dC = Fn6640(m, l0, bf+72, bd, bg)
	a = m.M
	c = m.StepsLeft
	if dC == bj {
		bk = bj
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dD = Fn5157(m, l0, bg, 8637704, b+40, b+be, 0)
	a = m.M
	c = m.StepsLeft
	bk = dD
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	m.G0 = d + 32
	if bk == 0 {
		goto L
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(eo)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	goto l
v:
	m.StepsLeft = c - 1
	dn = Fn6217(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto e
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	al = 7
	am = e & al
	if am == al {
		goto ac
	}
	an = am
ad:
	m.StepsLeft = c - 1
	Fn3508(m, b1, e&-8, an)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[12])))
	an = b3
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	a1 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a1
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[39])))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c0 | 4
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	a2 = b + a1
	a3 = b + 124
	a4 = b + 136
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if a5 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c6 = Fn6978(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c6 != 0 {
		goto o
	}
	af = 0
	goto f
w:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if ci == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if aw == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cj != aw {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, cm|4)
	a = m.M
	c = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	ax = cp - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	X = ay
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	R = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, o<<3, 8637760)
	a = m.M
	c = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+796))
	if ct != 0 {
		goto ag
	}
ah:
	if az == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	goto A
ag:
	aA = 0
	cu = m.G0
	h = cu - 16
	m.G0 = h
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+248))
	*(*int32)(unsafe.Add(a, uint32(aB)+248)) = aA
	if aC == aA {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cw {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = S + 1
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1304)))
	if cx != 0 {
		U = S
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cy == 4 {
		U = S
		goto q
	}
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(aD)
	aE = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aE
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	cz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cA, j, h+aE)
	a = m.M
	c = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(p)+160))
	U = cE - aD
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = U
p:
	m.G0 = h + 16
	goto ah
ai:
	X = 0
	goto k
B:
	V = aH
	goto C
D:
	aL = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aM = 4
	m.StepsLeft = c - 1
	aN = Fn5881(m, l0, 25494032, cI, aK, aM, aL)
	a = m.M
	c = m.StepsLeft
	aO = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	if aN != 0 {
		goto aj
	}
	aR = aL
	aS = aP
	aT = aO
ak:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	z = aR
	goto E
aj:
	aQ = 0
	m.StepsLeft = c - 1
	cJ = Fn1633(m, l0, (y+2)&255, aQ, f+12, aQ)
	a = m.M
	c = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = cJ
	aS = cL
	aT = cK
	goto ak
F:
	cN = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = c - 1
	cO = Fn5318(m, z, l0, cN, aF, o, 8)
	a = m.M
	c = m.StepsLeft
	if cO != 0 {
		goto al
	}
	aU = 0
am:
	W = aU
	goto G
al:
	aU = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cR = Fn5844(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cR != 0 {
		goto an
	}
	aW = 0
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = cU
	aY = aW
	aZ = cT
	goto K
an:
	aW = cS
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dm
	goto l
aq:
	m.StepsLeft = c - 1
	c9 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if c9 != 0 {
		goto o
	}
	af = 0
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a6 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Y = base.I32_wrap_i64(r)
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dd = *(*int32)(unsafe.Add(a, uint32(a7)))
	Z = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(Z == 25515568)|base.B2i32(Z == 25515592) != 0 {
		ag = r
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if de&48 == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if a9 == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if di != 0 {
		ag = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	el = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el | -498216206336
	m.StepsLeft = c - 1
	aa = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if aa != 0 {
		goto as
	}
at:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	F = 0
	goto c
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+132))
	m.StepsLeft = c - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, a8, Y)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto h
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ag = ek
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, aa)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ab = int32(uint32(dy) >> 8)
	dz = *(*int32)(unsafe.Add(a, uint32(B)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	bh = int32(uint32(dA)>>6) & 31
	if uint32(ab) < uint32(bh) {
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = dB + (ab-bh)<<3
av:
	en = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = en
	goto ab
au:
	bi = B + ab<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ae = q
	goto n
N:
	bn = base.I32_wrap_i64(I) << 3
	dM = m.G0
	k = dM - 16
	m.G0 = k
	if bn < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bn, 8637760)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+88))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+796))
	if dP == 0 {
		C = bp
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bp
r:
	m.G0 = k + 16
	if C == 0 {
		ae = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	ep = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = ep
	goto O
aw:
	bo = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bo)
	a = m.M
	c = m.StepsLeft
	C = bo
	goto r
P:
	ac = br
	goto Q
R:
	bv = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = 4
	m.StepsLeft = c - 1
	bx = Fn5881(m, l0, 25494032, dT, bu, bw, bv)
	a = m.M
	c = m.StepsLeft
	by = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bz
	if bx != 0 {
		goto ax
	}
	bB = bv
	bC = bz
	bD = by
ay:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	E = bB
	goto S
ax:
	bA = 0
	m.StepsLeft = c - 1
	dU = Fn1633(m, l0, (D+2)&255, bA, g+12, bA)
	a = m.M
	c = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = dU
	bC = dW
	bD = dV
	goto ay
T:
	dY = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = c - 1
	dZ = Fn5318(m, E, l0, dY, 0, bq, 8)
	a = m.M
	c = m.StepsLeft
	if dZ != 0 {
		goto az
	}
	bE = 0
aA:
	ad = bE
	goto U
az:
	bE = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = 0
	m.StepsLeft = c - 1
	d3 = Fn6216(m, l0, b+32, bl, d2, bG)
	a = m.M
	c = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d3 != 0 {
		goto aB
	}
	bH = bG
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = d6
	bJ = bH
	bK = d5
	goto Y
aB:
	bH = d4
	goto aC
}
func Fn6067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bM, b, i, s, J, t, bN, bO, bP, bQ, aj, bR, l, ak, bS, bT int32
	var bU, bV, bW, bX, e, K, bY, al, bZ, am, L, b0, b1, an, ao, b2 int32
	var b3, ap, b4, aq, ar, b5, b6, as, b7, u, b8, b9, at, au, av, aw int32
	var ca, N, v, w, O, cb, x, cc, cd, ce, ax, cf, cg, P, ch, ci int32
	var ay, cj, ck, cl, cm, cn, co, cp, az, o, Q, aA, cq, R, aB, cr int32
	var cs, ct, aC, cu, h, cv, aD, aE, p, cw, S, j, T, cx, cy, aF int32
	var aG, cz, cA, cB, cC, cD, cE, U, aH, aI, cF, f, cG, V, aJ, W int32
	var aK, cH, y, aL, aM, cI, aN, aO, aP, aQ, aR, cJ, cK, cL, aS, aT int32
	var aU, cM, z, cN, cO, aV, X, cP, cQ, aW, cR, cS, aX, cT, cU, aY int32
	var aZ, a0, Y, cV, cW, A, cX, a1, a2, cY, cZ, c0, c1, a3, a4, a5 int32
	var c2, c3, c4, c5, a6, a7, c6, c7, c8, c9, da, db, n, dc, Z, a8 int32
	var dd, aa, de, a9, df, dg, dh, ba, di, dj, ab, dk, dl, dm, dn, do int32
	var bb, bc, dp, bd, dq, dr, be, bf, ds, d, dt, bg, du, dv, B, dw int32
	var bh, dx, dy, ac, dz, dA, bi, dB, bj, bk, dC, dD, bl, dE, dF, dG int32
	var dH, dI, dJ, q, bm, dK, dL, bn, bo, dM, k, bp, bq, dN, dO, dP int32
	var C, br, dQ, g, dR, ad, bs, ae, bt, dS, D, bu, bv, dT, bw, bx int32
	var by, bz, bA, dU, dV, dW, bB, bC, bD, dX, E, dY, dZ, bE, af, d0 int32
	var d1, bF, d2, bG, d3, d4, bH, d5, d6, bI, bJ, bK, ag, d7, d8, d9 int32
	var ea, eb, ec, F, ed, ee, ah, ef, eg, eh, ei, G int32
	var ej, r, ek, el, ai, H, em, en, eo, I, ep, bL int64
	bM = m.G0
	b = bM - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bO&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if bQ != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if bR&48 != 0 {
		u = i
		goto d
	}
	l = i
	ak = aj
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT != 25437567 {
		u = l
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+672))
	bW = *(*int32)(unsafe.Add(a, uint32(ak)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if bV == bX {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if bY != 0 {
		goto b
	}
	al = K - -64
	bZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(e)>>6)&16380-256)))))
	am = int32(uint32(e) >> 3)
	if int32(uint32(bZ)>>(uint(am)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	b0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if b0 != 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b4 == 1 {
		goto b
	}
	aq = 1
	ar = am&131071 + aq
	b5 = 0
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(ar)>>3)&32764-256)))))
	if int32(uint32(b6)>>(uint(ar)%32))&aq == b5 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if b7&48 == 0 {
		l = e
		ak = as
		goto t
	}
	u = e
d:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	at = *(*int32)(unsafe.Add(a, uint32(b9)))
	if base.B2i32(25493792 <= uint32(at))&base.B2i32(uint32(at) < 25494656) != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ca = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = ca
	v = au
	w = aw
	O = av
i:
	if N != 25358736 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = cb - 16
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cc != cd {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ce&128 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ax)+968))
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	P = *(*int32)(unsafe.Add(a, uint32(cg+56)))
	ch = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != ch {
		goto w
	}
	az = x
x:
	o = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if 1073741824 <= uint32(o) {
		goto y
	}
	if 49 <= uint32(o) {
		goto z
	}
A:
	aH = 0
	aI = b + 48
	cF = m.G0
	f = cF - 16
	m.G0 = f
	cG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cG != 0 {
		y = 9
		goto j
	}
	V = 1
	aJ = o << (uint(V) % 32)
	if uint32(aJ) <= uint32(V) {
		goto B
	}
	W = aJ
C:
	aK = (0-W)&7 + W
	if 103 < uint32(aK) {
		y = 25
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aK)>>3))+uint32(_consts[38]))))
	y = cH
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aL != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cM = Fn6092(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cM
E:
	if z != 0 {
		goto F
	}
	X = 0
G:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+796))
	if cQ != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	if X != 0 {
		goto J
	}
	aY = aW
	aZ = aH
	a0 = Q
K:
	*(*int32)(unsafe.Add(a, uint32(a0))) = aY
	Y = aZ
k:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	G = Y
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bN = Fn6218(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bN
	goto e
f:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei
	G = ah
	goto e
c:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	ah = F
	goto f
L:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	F = bb
	goto c
l:
	q = 0
	bm = b + 112
	m.StepsLeft = c - 1
	dK = Fn1138(m, l0, bm, b+16)
	a = m.M
	c = m.StepsLeft
	if dK == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dL
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 1073741824 <= uint64(I) {
		goto M
	}
	bn = b + 48
	if 49 <= uint64(I) {
		goto N
	}
	bL = I
O:
	br = base.I32_wrap_i64(bL)
	dQ = m.G0
	g = dQ - 16
	m.G0 = g
	dR = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dR != 0 {
		D = 9
		goto m
	}
	ad = 1
	bs = br << (uint(ad) % 32)
	if uint32(bs) <= uint32(ad) {
		goto P
	}
	ae = bs
Q:
	bt = (0-ae)&7 + ae
	if 103 < uint32(bt) {
		D = 25
		goto m
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>3))+uint32(_consts[38]))))
	D = dS
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dX = Fn6092(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dX
S:
	if E != 0 {
		goto T
	}
	af = 0
U:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+796))
	if d1 != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	if af != 0 {
		goto X
	}
	bI = bF
	bJ = q
	bK = n
Y:
	*(*int32)(unsafe.Add(a, uint32(bK))) = bI
	ag = bJ
n:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	F = ag
	goto c
g:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	bc = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	em = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em | -498216206336
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bd = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bd
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[30])))
	be = dr + 940
	bf = 32
	ds = m.G0
	d = ds - bf
	m.G0 = d
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dt
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	du = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	dv = *(*int32)(unsafe.Add(a, uint32(du+bc)))
	B = *(*int32)(unsafe.Add(a, uint32(dv)+844))
	dw = *(*int32)(unsafe.Add(a, uint32(be)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bd, B, l0, dw)
	a = m.M
	c = m.StepsLeft
	bh = d + 16
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dx != 0 {
		goto Z
	}
	bk = 0
	m.StepsLeft = c - 1
	dC = Fn6640(m, l0, bg+72, be, bh)
	a = m.M
	c = m.StepsLeft
	if dC == bk {
		bl = bk
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dD = Fn5157(m, l0, bh, 8637704, b+40, b+bf, 0)
	a = m.M
	c = m.StepsLeft
	bl = dD
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	m.G0 = d + 32
	if bl == 0 {
		goto L
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(eo)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	goto l
v:
	m.StepsLeft = c - 1
	dn = Fn6218(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dn
	goto e
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	an = 7
	ao = e & an
	if ao == an {
		goto ac
	}
	ap = ao
ad:
	m.StepsLeft = c - 1
	Fn3508(m, b1, e&-8, ap)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2<<2)+uint32(_consts[12])))
	ap = b3
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a1 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	a2 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a2
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[39])))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c0 | 4
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a3 = b + a2
	a4 = b + 124
	a5 = b + 136
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if a6 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c6 = Fn6978(m, l0, l1, a3, a4, a5)
	a = m.M
	c = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c6 != 0 {
		goto o
	}
	ah = 0
	goto f
w:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if ci == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if ay == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cj != ay {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[39])))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, cm|4)
	a = m.M
	c = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	az = cp - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	Y = aA
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	R = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, o<<1, 8637760)
	a = m.M
	c = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+796))
	if ct != 0 {
		goto ag
	}
ah:
	if aB == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	goto A
ag:
	aC = 0
	cu = m.G0
	h = cu - 16
	m.G0 = h
	cv = *(*int32)(unsafe.Add(a, uint32(R)))
	aD = *(*int32)(unsafe.Add(a, uint32(cv)+88))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+248))
	*(*int32)(unsafe.Add(a, uint32(aD)+248)) = aC
	if aE == aC {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cw {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = S + 1
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1304)))
	if cx != 0 {
		U = S
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cy == 4 {
		U = S
		goto q
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(aF)
	aG = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aG
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aE
	cz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cA, j, h+aG)
	a = m.M
	c = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+1304)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(p)+160))
	U = cE - aF
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = U
p:
	m.G0 = h + 16
	goto ah
ai:
	Y = 0
	goto k
B:
	W = V
	goto C
D:
	aM = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aN = 4
	m.StepsLeft = c - 1
	aO = Fn5881(m, l0, 25494056, cI, aL, aN, aM)
	a = m.M
	c = m.StepsLeft
	aP = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aN
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aQ
	if aO != 0 {
		goto aj
	}
	aS = aM
	aT = aQ
	aU = aP
ak:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	z = aS
	goto E
aj:
	aR = 0
	m.StepsLeft = c - 1
	cJ = Fn1633(m, l0, (y+2)&255, aR, f+12, aR)
	a = m.M
	c = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = cJ
	aT = cL
	aU = cK
	goto ak
F:
	cN = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = c - 1
	cO = Fn5318(m, z, l0, cN, aH, o, 2)
	a = m.M
	c = m.StepsLeft
	if cO != 0 {
		goto al
	}
	aV = 0
am:
	X = aV
	goto G
al:
	aV = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cR = Fn5845(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cR != 0 {
		goto an
	}
	aX = 0
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aY = cU
	aZ = aX
	a0 = cT
	goto K
an:
	aX = cS
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dm
	goto l
aq:
	m.StepsLeft = c - 1
	c9 = m.T0[a7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a3, a4, a5)
	a = m.M
	c = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if c9 != 0 {
		goto o
	}
	ah = 0
	goto f
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if a7 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Z = base.I32_wrap_i64(r)
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	dd = *(*int32)(unsafe.Add(a, uint32(a8)))
	aa = *(*int32)(unsafe.Add(a, uint32(dd)))
	if base.B2i32(aa == 25515568)|base.B2i32(aa == 25515592) != 0 {
		ai = r
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if de&48 == 0 {
		goto ar
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ba == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	if di != 0 {
		ai = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	el = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = el | -498216206336
	m.StepsLeft = c - 1
	ab = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto as
	}
at:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	F = 0
	goto c
ar:
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	df = *(*int32)(unsafe.Add(a, uint32(a9)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+132))
	m.StepsLeft = c - 1
	dh = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, a9, Z)
	a = m.M
	c = m.StepsLeft
	if dh == 0 {
		goto h
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ai = ek
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = int32(uint32(dy) >> 8)
	dz = *(*int32)(unsafe.Add(a, uint32(B)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	bi = int32(uint32(dA)>>6) & 31
	if uint32(ac) < uint32(bi) {
		goto au
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bj = dB + (ac-bi)<<3
av:
	en = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = en
	goto ab
au:
	bj = B + ac<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ag = q
	goto n
N:
	bo = base.I32_wrap_i64(I) << 1
	dM = m.G0
	k = dM - 16
	m.G0 = k
	if bo < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bo, 8637760)
	a = m.M
	c = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+88))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+796))
	if dP == 0 {
		C = bq
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bq
r:
	m.G0 = k + 16
	if C == 0 {
		ag = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	ep = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bL = ep
	goto O
aw:
	bp = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bp)
	a = m.M
	c = m.StepsLeft
	C = bp
	goto r
P:
	ae = ad
	goto Q
R:
	bv = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bw = 4
	m.StepsLeft = c - 1
	bx = Fn5881(m, l0, 25494056, dT, bu, bw, bv)
	a = m.M
	c = m.StepsLeft
	by = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bx
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bw
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bz
	if bx != 0 {
		goto ax
	}
	bB = bv
	bC = bz
	bD = by
ay:
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC
	E = bB
	goto S
ax:
	bA = 0
	m.StepsLeft = c - 1
	dU = Fn1633(m, l0, (D+2)&255, bA, g+12, bA)
	a = m.M
	c = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bB = dU
	bC = dW
	bD = dV
	goto ay
T:
	dY = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.StepsLeft = c - 1
	dZ = Fn5318(m, E, l0, dY, 0, br, 2)
	a = m.M
	c = m.StepsLeft
	if dZ != 0 {
		goto az
	}
	bE = 0
aA:
	af = bE
	goto U
az:
	bE = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = 0
	m.StepsLeft = c - 1
	d3 = Fn6219(m, l0, b+32, bm, d2, bG)
	a = m.M
	c = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d3 != 0 {
		goto aB
	}
	bH = bG
aC:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = d6
	bJ = bH
	bK = d5
	goto Y
aB:
	bH = d4
	goto aC
}
func Fn6068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bK, b, i, s, J, t, bL, bM, bN, bO, aj, bP, l, ak, bQ, bR int32
	var bS, bT, bU, bV, e, K, bW, al, bX, am, L, bY, bZ, an, ao, b0 int32
	var b1, ap, b2, aq, ar, b3, b4, as, b5, u, b6, b7, at, au, av, aw int32
	var b8, N, v, w, O, b9, x, ca, cb, cc, ax, cd, ce, P, cf, cg int32
	var ay, ch, ci, cj, ck, cl, cm, cn, az, n, Q, R, co, S, aA, cp int32
	var cq, cr, aB, cs, h, ct, aC, aD, p, cu, T, j, U, cv, cw, aE int32
	var aF, cx, cy, cz, cA, cB, cC, V, aG, aH, cD, f, cE, aI, W, aJ int32
	var cF, y, aK, aL, cG, aM, aN, aO, aP, aQ, cH, cI, cJ, aR, aS, aT int32
	var cK, z, cL, cM, aU, X, cN, cO, aV, cP, cQ, aW, cR, cS, aX, aY int32
	var aZ, Y, cT, cU, A, cV, a0, a1, cW, cX, cY, cZ, a2, a3, a4, c0 int32
	var c1, c2, c3, a5, a6, c4, c5, c6, c7, c8, c9, o, da, Z, a7, db int32
	var aa, dc, a8, dd, de, df, a9, dg, dh, ab, di, dj, dk, dl, dm, ba int32
	var bb, dn, bc, do, dp, bd, be, dq, d, dr, bf, ds, dt, B, du, bg int32
	var dv, dw, ac, dx, dy, bh, dz, bi, bj, dA, dB, bk, dC, dD, dE, dF int32
	var dG, dH, q, bl, dI, dJ, bm, bn, dK, k, bo, bp, dL, dM, dN, C int32
	var ad, dO, g, dP, bq, ae, br, dQ, D, bs, bt, dR, bu, bv, bw, bx int32
	var by, dS, dT, dU, bz, bA, bB, dV, E, dW, dX, bC, af, dY, dZ, bD int32
	var d0, bE, d1, d2, bF, d3, d4, bG, bH, bI, ag, d5, d6, d7, d8, d9 int32
	var ea, F, eb, ec, ah, ed, ee, ef, eg, G int32
	var eh, r, ei, ej, ai, H, ek, el, em, I, en, bJ int64
	bK = m.G0
	b = bK - 144
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) == 0 {
		goto s
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bM&48 != 0 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if bO != 25437567 {
		N = t
		v = i
		w = J
		O = s
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if bP&48 != 0 {
		u = i
		goto d
	}
	l = i
	ak = aj
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR != 25437567 {
		u = l
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+672))
	bU = *(*int32)(unsafe.Add(a, uint32(ak)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bT == bV {
		u = l
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if e == 0 {
		goto b
	}
	K = e & -1048576
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if bW != 0 {
		goto b
	}
	al = K - -64
	bX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(e)>>6)&16380-256)))))
	am = int32(uint32(e) >> 3)
	if int32(uint32(bX)>>(uint(am)%32))&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	if bY != 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if b2 == 1 {
		goto b
	}
	aq = 1
	ar = am&131071 + aq
	b3 = 0
	b4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(ar)>>3)&32764-256)))))
	if int32(uint32(b4)>>(uint(ar)%32))&aq == b3 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, e)
	a = m.M
	c = m.StepsLeft
b:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if b5&48 == 0 {
		l = e
		ak = as
		goto t
	}
	u = e
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	at = *(*int32)(unsafe.Add(a, uint32(b7)))
	if base.B2i32(25493792 <= uint32(at))&base.B2i32(uint32(at) < 25494656) != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = b8
	v = au
	w = aw
	O = av
i:
	if N != 25358736 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = b9 - 16
	ca = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ca != cb {
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cc&128 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ax)+968))
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	P = *(*int32)(unsafe.Add(a, uint32(ce+56)))
	cf = *(*int32)(unsafe.Add(a, uint32(P)+872))
	if O != cf {
		goto w
	}
	az = x
x:
	n = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Q = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co
	if n < R {
		goto y
	}
	if 97 <= uint32(n) {
		goto z
	}
A:
	aG = 0
	aH = b + 48
	cD = m.G0
	f = cD - 16
	m.G0 = f
	cE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cE != 0 {
		y = 9
		goto j
	}
	aI = 1
	if uint32(n) <= uint32(aI) {
		goto B
	}
	W = n
C:
	aJ = (0-W)&7 + W
	if 103 < uint32(aJ) {
		y = 25
		goto j
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>3))+uint32(_consts[38]))))
	y = cF
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aK != 0 {
		goto D
	}
	m.StepsLeft = c - 1
	cK = Fn6081(m, l0, y, 0)
	a = m.M
	c = m.StepsLeft
	z = cK
E:
	if z != 0 {
		goto F
	}
	X = 0
G:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+796))
	if cO != 0 {
		goto H
	}
I:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = X
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	if X != 0 {
		goto J
	}
	aX = aV
	aY = aG
	aZ = Q
K:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	Y = aY
k:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	G = Y
e:
	m.G0 = b + 144
	m.StepsLeft = c
	return G
s:
	m.StepsLeft = c - 1
	bL = Fn6198(m, l0, l1, 0, l2)
	a = m.M
	c = m.StepsLeft
	G = bL
	goto e
f:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	G = ah
	goto e
c:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	ah = F
	goto f
L:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	F = ba
	goto c
l:
	q = 0
	bl = b + 112
	m.StepsLeft = c - 1
	dI = Fn1138(m, l0, bl, b+16)
	a = m.M
	c = m.StepsLeft
	if dI == q {
		F = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 2147483648 <= uint64(I) {
		goto M
	}
	bm = b + 48
	if 97 <= uint64(I) {
		goto N
	}
	bJ = I
O:
	ad = base.I32_wrap_i64(bJ)
	dO = m.G0
	g = dO - 16
	m.G0 = g
	dP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dP != 0 {
		D = 9
		goto m
	}
	bq = 1
	if uint32(ad) <= uint32(bq) {
		goto P
	}
	ae = ad
Q:
	br = (0-ae)&7 + ae
	if 103 < uint32(br) {
		D = 25
		goto m
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(br)>>3))+uint32(_consts[38]))))
	D = dQ
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bs != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	dV = Fn6081(m, l0, D, 0)
	a = m.M
	c = m.StepsLeft
	E = dV
S:
	if E != 0 {
		goto T
	}
	af = 0
U:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+796))
	if dZ != 0 {
		goto V
	}
W:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bD
	if af != 0 {
		goto X
	}
	bG = bD
	bH = q
	bI = o
Y:
	*(*int32)(unsafe.Add(a, uint32(bI))) = bG
	ag = bH
n:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	F = ag
	goto c
g:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	bb = 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ek | -498216206336
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bc = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + bc
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[30])))
	bd = dp + 940
	be = 32
	dq = m.G0
	d = dq - be
	m.G0 = d
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dr
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ds = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+bb)))
	B = *(*int32)(unsafe.Add(a, uint32(dt)+844))
	du = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = c - 1
	Fn6985(m, d+bc, B, l0, du)
	a = m.M
	c = m.StepsLeft
	bg = d + 16
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if dv != 0 {
		goto Z
	}
	bj = 0
	m.StepsLeft = c - 1
	dA = Fn6640(m, l0, bf+72, bd, bg)
	a = m.M
	c = m.StepsLeft
	if dA == bj {
		bk = bj
		goto aa
	}
ab:
	m.StepsLeft = c - 1
	dB = Fn5157(m, l0, bg, 8637704, b+40, b+be, 0)
	a = m.M
	c = m.StepsLeft
	bk = dB
aa:
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD
	m.G0 = d + 32
	if bk == 0 {
		goto L
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(em)
	dE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25358400
	dG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH
	goto l
v:
	m.StepsLeft = c - 1
	dl = Fn6198(m, l0, l1, 1, l2)
	a = m.M
	c = m.StepsLeft
	G = dl
	goto e
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	an = 7
	ao = e & an
	if ao == an {
		goto ac
	}
	ap = ao
ad:
	m.StepsLeft = c - 1
	Fn3508(m, bZ, e&-8, ap)
	a = m.M
	c = m.StepsLeft
	goto b
ac:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0<<2)+uint32(_consts[12])))
	ap = b1
	goto ad
a:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -523986010112
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = b + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	a1 = 48
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + a1
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[39])))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY | 4
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	a2 = b + a1
	a3 = b + 124
	a4 = b + 136
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if a5 != 0 {
		goto ae
	}
af:
	m.StepsLeft = c - 1
	c4 = Fn6978(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	if c4 != 0 {
		goto o
	}
	ah = 0
	goto f
w:
	cg = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if cg == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if ay == 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ch != ay {
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[39])))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	m.StepsLeft = c - 1
	Fn6986(m, b+40, v, ck|4)
	a = m.M
	c = m.StepsLeft
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	az = cn - 16
	goto x
y:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	Y = R
	goto k
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	S = b + 24
	m.StepsLeft = c - 1
	Fn5282(m, b+128, l0, n, 8637760)
	a = m.M
	c = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+88))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+796))
	if cr != 0 {
		goto ag
	}
ah:
	if aA == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	goto A
ag:
	aB = 0
	cs = m.G0
	h = cs - 16
	m.G0 = h
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	aC = *(*int32)(unsafe.Add(a, uint32(ct)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+248))
	*(*int32)(unsafe.Add(a, uint32(aC)+248)) = aB
	if aD == aB {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(S)))
	cu = *(*int32)(unsafe.Add(a, uint32(p)+1100))
	if 1 < cu {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+160))
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = T + 1
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+84))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1304)))
	if cv != 0 {
		V = T
		goto q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)+1100))
	if cw == 4 {
		V = T
		goto q
	}
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+1304)) = uint8(aE)
	aF = 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j + aF
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aD
	cx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(j)+88))
	m.StepsLeft = c - 1
	Fn5501(m, cy, j, h+aF)
	a = m.M
	c = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(U)+1304)) = uint8(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(p)+160))
	V = cC - aE
q:
	*(*int32)(unsafe.Add(a, uint32(p)+160)) = V
p:
	m.G0 = h + 16
	goto ah
ai:
	Y = 0
	goto k
B:
	W = aI
	goto C
D:
	aL = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aM = 4
	m.StepsLeft = c - 1
	aN = Fn5881(m, l0, 25493792, cG, aK, aM, aL)
	a = m.M
	c = m.StepsLeft
	aO = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + aM
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aP
	if aN != 0 {
		goto aj
	}
	aR = aL
	aS = aP
	aT = aO
ak:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	z = aR
	goto E
aj:
	aQ = 0
	m.StepsLeft = c - 1
	cH = Fn1633(m, l0, (y+2)&255, aQ, f+12, aQ)
	a = m.M
	c = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = cH
	aS = cJ
	aT = cI
	goto ak
F:
	cL = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.StepsLeft = c - 1
	cM = Fn5318(m, z, l0, cL, aG, n, 1)
	a = m.M
	c = m.StepsLeft
	if cM != 0 {
		goto al
	}
	aU = 0
am:
	X = aU
	goto G
al:
	aU = z
	goto am
H:
	m.StepsLeft = c - 1
	Fn5496(m, f)
	a = m.M
	c = m.StepsLeft
	goto I
J:
	m.StepsLeft = c - 1
	cP = Fn5836(m, l0, b+136, l1)
	a = m.M
	c = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cP != 0 {
		goto an
	}
	aW = 0
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aX = cS
	aY = aW
	aZ = cR
	goto K
an:
	aW = cQ
	goto ao
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	o = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = da
	r = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if r&-17179869184 != -532575944704 {
		goto ap
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dk
	goto l
aq:
	m.StepsLeft = c - 1
	c7 = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, a2, a3, a4)
	a = m.M
	c = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	if c7 != 0 {
		goto o
	}
	ah = 0
	goto f
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a6 != 0 {
		goto aq
	}
	goto af
ap:
	if r&-4294967296 != -498216206336 {
		goto h
	}
	Z = base.I32_wrap_i64(r)
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	db = *(*int32)(unsafe.Add(a, uint32(a7)))
	aa = *(*int32)(unsafe.Add(a, uint32(db)))
	if base.B2i32(aa == 25515568)|base.B2i32(aa == 25515592) != 0 {
		ai = r
		goto g
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if dc&48 == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if a9 == 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	if dg != 0 {
		ai = r
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej | -498216206336
	m.StepsLeft = c - 1
	ab = Fn6416(m, l0, 1, b+48, 25355324)
	a = m.M
	c = m.StepsLeft
	if ab != 0 {
		goto as
	}
at:
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	F = 0
	goto c
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(a8)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+132))
	m.StepsLeft = c - 1
	df = m.T0[de].(func(*base.Module, int32, int32) int32)(m, a8, Z)
	a = m.M
	c = m.StepsLeft
	if df == 0 {
		goto h
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ai = ei
	goto g
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	m.StepsLeft = c - 1
	Fn11038(m, l0, 70, b, 3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
	goto at
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = int32(uint32(dw) >> 8)
	dx = *(*int32)(unsafe.Add(a, uint32(B)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	bh = int32(uint32(dy)>>6) & 31
	if uint32(ac) < uint32(bh) {
		goto au
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bi = dz + (ac-bh)<<3
av:
	el = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = el
	goto ab
au:
	bi = B + ac<<3 + 16
	goto av
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	c = m.StepsLeft
	ag = q
	goto n
N:
	bn = base.I32_wrap_i64(I)
	dK = m.G0
	k = dK - 16
	m.G0 = k
	if bn < 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l0
	m.StepsLeft = c - 1
	Fn5282(m, k+4, l0, bn, 8637760)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+88))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+796))
	if dN == 0 {
		C = bp
		goto r
	}
	m.StepsLeft = c - 1
	Fn5496(m, k+12)
	a = m.M
	c = m.StepsLeft
	C = bp
r:
	m.G0 = k + 16
	if C == 0 {
		ag = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	en = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bJ = en
	goto O
aw:
	bo = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 33, bo)
	a = m.M
	c = m.StepsLeft
	C = bo
	goto r
P:
	ae = bq
	goto Q
R:
	bt = 0
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bu = 4
	m.StepsLeft = c - 1
	bv = Fn5881(m, l0, 25493792, dR, bs, bu, bt)
	a = m.M
	c = m.StepsLeft
	bw = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bv
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + bu
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bx
	if bv != 0 {
		goto ax
	}
	bz = bt
	bA = bx
	bB = bw
ay:
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA
	E = bz
	goto S
ax:
	by = 0
	m.StepsLeft = c - 1
	dS = Fn1633(m, l0, (D+2)&255, by, g+12, by)
	a = m.M
	c = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = dS
	bA = dU
	bB = dT
	goto ay
T:
	dW = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.StepsLeft = c - 1
	dX = Fn5318(m, E, l0, dW, 0, ad, 1)
	a = m.M
	c = m.StepsLeft
	if dX != 0 {
		goto az
	}
	bC = 0
aA:
	af = bC
	goto U
az:
	bC = E
	goto aA
V:
	m.StepsLeft = c - 1
	Fn5496(m, g)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bE = 0
	m.StepsLeft = c - 1
	d1 = Fn6199(m, l0, b+32, bl, d0, bE)
	a = m.M
	c = m.StepsLeft
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d1 != 0 {
		goto aB
	}
	bF = bE
aC:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bG = d4
	bH = bF
	bI = d3
	goto Y
aB:
	bF = d2
	goto aC
}
func Fn6997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var bt, b, F, i, x, ag, bu, bv, bw, ah, bx, ai, aj, by, ak, G int32
	var bz, al, p, am, bA, bB, H, an, bC, g, ao, r, bD, bE, ap, bF int32
	var bG, bH, bI, k, aq, y, bJ, bK, ar, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, s, as, at, au, I, bU, av, bV, t, bW, bX, bY, bZ, b0 int32
	var b1, c, z, b2, j, e, b3, aw, b4, ax, h, b5, b6, ay, az, b7 int32
	var u, aA, aB, aC, J, aD, b8, b9, aE, aF, ca, K, aG, A, aH, aI int32
	var L, N, aJ, aK, cb, aL, aM, aN, aO, aP, O, aQ, P, Q, aR, aS int32
	var aT, aU, cc, aV, aW, aX, R, aY, v, w, S, aZ, cd, ce, T, a0 int32
	var cf, cg, ch, U, V, a1, ci, W, cj, X, a2, Y, ck, Z, a3, a4 int32
	var cl, cm, cn, co, cp, cq, cr, cs, aa, ct, f, cu, cv, cw, cx, cy int32
	var cz, cA, cB, a5, a6, a7, l, n, a8, o, q, cC, cD, cE, a9, ba int32
	var cF, cG, cH, cI, bb, cJ, B, bc, C, cK, cL, cM, cN, cO, bd, ab int32
	var cP, cQ, D, cR, cS, be, cT, cU, cV, cW, cX, cY, bf, cZ, c0, c1 int32
	var ac, ad, c2, bg, c3, bh, c4, bi, c5, c6, c7, bj, c8, c9, ae, da int32
	var bk, db, dc, dd, E int32
	var af, bl, bm, bn, bo, bp, de, bq, br, bs int64
	bt = m.G0
	b = bt - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i&1 != 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(by)))
	if base.B2i32(uint32(ak) < 25493792)|base.B2i32(25494656 <= uint32(ak)) != 0 {
		c = i
		z = aj
		goto m
	}
	if i&6 != 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if G == 0 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if al&64 != 0 {
		goto z
	}
	p = bz
A:
	am = al & 1024
	if am != 0 {
		goto B
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	H = bB
C:
	if uint32((H-48)&65535) < 10 {
		goto k
	}
	an = H & 65535
	switch an - 73 {
	case 0, 5:
		goto k
	case 1, 2, 3, 4:
		goto n
	default:
	}
	if an == 45 {
		goto k
	}
n:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(b))) = bm
f:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bC != 0 {
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	c = bZ
	z = b1
m:
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = b2 & 15
	if j == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(z)+16))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b3&64 != 0 {
		goto E
	}
F:
	a4 = 0
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cl == c {
		l = e
		n = a4
		goto a
	}
	if j == 1 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cm == c {
		a8 = e
		goto o
	}
	if uint32(j) < 3 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cn == c {
		a7 = e
		goto p
	}
	if j == 3 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if c == co {
		goto G
	}
	if uint32(j) < 5 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cp == c {
		a6 = e
		goto q
	}
	if j == 5 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c == cq {
		goto H
	}
	if uint32(j) < 7 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cr == c {
		a5 = e
		goto r
	}
	if j == 7 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cs != c {
		goto b
	}
	o = e
	q = 7
e:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if cC&8 != 0 {
		goto I
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o+q<<2)+44))
	a9 = cE
J:
	*(*int32)(unsafe.Add(a, uint32(l3))) = a9
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(ba)
	E = ba
l:
	m.G0 = b + 32
	m.StepsLeft = d
	return E
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ab
	if ab != 0 {
		goto K
	}
	bk = 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bk
	if ae != 0 {
		goto M
	}
N:
	dc = *(*int32)(unsafe.Add(a, uint32(b)))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dc)+1152)) = dd
	E = bf
	goto l
O:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad
	c9 = 3
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(c9)
	goto g
h:
	E = 1
	goto l
c:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bb = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if bb == 0 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if cJ == 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+1152))
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B != 0 {
		goto P
	}
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	D = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+792))
	*(*int32)(unsafe.Add(a, uint32(D)+792)) = cR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = D
	cS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cS
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(be)
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+16))
	m.StepsLeft = d - 1
	bf = m.T0[cY].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, b+16)
	a = m.M
	d = m.StepsLeft
	if bf == be {
		goto g
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cZ != 0 {
		goto R
	}
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(c0)
	goto g
o:
	o = a8
	q = 1
	goto e
a:
	o = l
	q = n
	goto e
p:
	l = a7
	n = 2
	goto a
q:
	l = a6
	n = 4
	goto a
r:
	l = a5
	n = 6
	goto a
S:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
x:
	x = int32(uint32(i) >> 1)
	ag = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ag-12)))
	if uint32(bu) <= uint32(x) {
		goto T
	}
	af = *(*int64)(unsafe.Add(a, uint32(ag+x<<3)))
	bv = base.B2i32(af&-4294967296 == -506806140928)
	if bv&base.B2i32(base.I32_wrap_i64(af) != 1) != 0 {
		goto S
	}
	if af&-4294967296 != -506806140928 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = x
		bw = 3
		*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(bw)
		goto h
	}
T:
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(bx)))
	if base.B2i32(uint32(ai) < 25493792)|base.B2i32(25494656 <= uint32(ai)) != 0 {
		c = i
		z = ah
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(x)
	goto f
y:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	goto f
k:
	if am != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + G<<1
	m.StepsLeft = d - 1
	Fn6193(m, b, b+16)
	a = m.M
	d = m.StepsLeft
	goto f
z:
	p = i + 8
	goto A
B:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	H = bA
	goto C
U:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + G
	m.StepsLeft = d - 1
	Fn6195(m, b, b+24)
	a = m.M
	d = m.StepsLeft
	goto f
D:
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if ao != 0 {
		t = ao
		goto i
	}
	r = 0
	bD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD-16))))
	if bE&8 != 0 {
		k = r
		goto d
	}
	bo = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bo&-4294967296 == -515396075520 {
		k = r
		goto d
	}
	ap = base.I32_wrap_i64(bo)
	if ap == 0 {
		k = r
		goto d
	}
	bp = *(*int64)(unsafe.Add(a, uint32(ap+40)))
	if base.B2i32(bp&8 == 0) == 0 {
		goto V
	}
	if bp&16 == 0 {
		k = r
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bF != 0 {
		k = r
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if bG != 0 {
		k = r
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if bH != 0 {
		k = 1
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	k = base.B2i32(bI != 0)
d:
	aq = k
W:
	if aq != 0 {
		goto X
	}
	y = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ-16))))
	if bK&8 == y {
		t = y
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(ar)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN != 25489056 {
		t = y
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if bO == 0 {
		t = y
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP)+8))))
	bR = *(*int32)(unsafe.Add(a, uint32(g+32)))
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	s = *(*int32)(unsafe.Add(a, uint32(bT)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto Y
	}
	as = 25494368
	if uint32(s) < uint32(as) {
		goto Z
	}
	at = as
aa:
	if uint32(s) < 25494080 {
		goto ab
	}
	au = at
ac:
	I = base.I32_div_s(s-au, int32(24))
	if base.B2i32(14 < uint32(I))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(I)%32))&1 == 0) != 0 {
		goto ad
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[40])))
	av = bU
ae:
	bV = base.I32_div_u_s(bQ-bR, av)
	t = bV
i:
	if !(uint64(base.I64_extend_i32_u(t)) <= uint64(bn)) {
		*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(bn)
		bW = 4
		*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(bW)
		goto h
	}
X:
	bX = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+5)) = uint8(bX)
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(bY)
	goto h
V:
	aq = 1
	goto W
ad:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	av = 1
	goto ae
Z:
	at = 25494080
	goto aa
ab:
	au = 25493792
	goto ac
E:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if aw == 0 {
		goto af
	}
	h = aw
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != b5 {
		goto ah
	}
	ay = h
ai:
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az != 0 {
		U = az
		goto t
	}
	goto c
u:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= ci {
		goto aj
	}
ak:
	goto F
af:
	m.StepsLeft = d - 1
	b4 = Fn5470(m, e, l0)
	a = m.M
	d = m.StepsLeft
	if b4 == 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if ax == 0 {
		goto u
	}
	h = ax
	goto ag
t:
	V = U & -8
	if V == 0 {
		goto c
	}
	a1 = U & 7
	if base.B2i32(V == e)&base.B2i32(uint32(j) <= uint32(a1)) != 0 {
		goto c
	}
	o = V
	q = a1
	goto e
al:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if b7 == 0 {
		goto am
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	aB = 32 - aA
	if u != 0 {
		goto an
	}
	aC = 0
ao:
	J = u + aC<<2
	aD = c & 7
	if aD != 0 {
		goto ap
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = 192
	if b9&aE == aE {
		goto aq
	}
	aF = 20
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(c+aF)))
	K = ca
v:
	aG = K * -1640531527
	if uint32(aG) <= 1 {
		goto as
	}
	A = aG & -2
at:
	aH = int32(uint32(A) >> (uint(aA) % 32))
	aI = aH << 2
	L = J + aI
	N = aI + u
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if aJ == 0 {
		v = L
		w = N
		goto j
	}
	if A == aJ&-2 {
		goto au
	}
av:
	aL = -1
	aM = int32(int64(aL<<(uint(aB)%32)) ^ int64(aL))
	aN = aM & (aH + 1)
	aO = aN << 2
	aP = J + aO
	O = aO + u
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aQ == 0 {
		v = aP
		w = O
		goto j
	}
	P = 2
	Q = aP
	aR = aQ
	aS = O
	aT = aN
aw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if A == aR&-2 {
		goto ax
	}
ay:
	aV = (P + aT) & aM
	aW = aV << 2
	aX = J + aW
	R = aW + u
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if aY != 0 {
		P = P + 1
		Q = aX
		aR = aY
		aS = R
		aT = aV
		goto aw
	}
	v = aX
	w = R
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = v
az:
	de = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = de
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	S = 0
	aZ = base.I32_wrap_i64(bq)
	if aZ == S {
		T = S
		goto w
	}
	cd = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bq)>>32)))))
	if uint32(cd) < 2 {
		T = S
		goto w
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)))
	T = ce
w:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a0 == 0 {
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if uint32(cg) < 2 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a0)))
	U = ch
	goto t
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b6 != c {
		goto al
	}
	ay = h + 8
	goto ai
am:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	goto az
an:
	aC = int32(1) << (uint(aB) % 32)
	goto ao
ap:
	if aD != 4 {
		K = c * -1640531527
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c^4)+8))
	K = b8
	goto v
aq:
	aF = 28
	goto ar
as:
	A = -2
	goto at
au:
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	cb = *(*int32)(unsafe.Add(a, uint32(aK&-8+aK&7<<2)+4))
	if cb == c {
		v = L
		w = N
		goto j
	}
	goto av
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	cc = *(*int32)(unsafe.Add(a, uint32(aU&-8+aU&7<<2)+4))
	if cc == c {
		v = Q
		w = aS
		goto j
	}
	goto ay
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	W = l0 + 1104
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if W == cj {
		goto aA
	}
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	Y = l0 + 1128
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if Y == ck {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto ak
aA:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = X + 3936
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = a2
	*(*int32)(unsafe.Add(a, uint32(a2))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+3940)) = W
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = Z + 3816
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a3
	*(*int32)(unsafe.Add(a, uint32(a3))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+3820)) = Y
	goto aD
b:
	aa = e
aE:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ct&16 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cu == c {
		l = f
		n = a4
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cv == c {
		a8 = f
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cw == c {
		a7 = f
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c == cx {
		goto aF
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cy == c {
		a6 = f
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if c == cz {
		goto aG
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cA == c {
		a5 = f
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cB != c {
		aa = f
		goto aE
	}
	l = f
	n = 7
	goto a
G:
	o = e
	q = 3
	goto e
H:
	o = e
	q = 5
	goto e
aF:
	l = f
	n = 3
	goto a
aG:
	l = f
	n = 5
	goto a
I:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(o+q<<1)+36)))
	a9 = cD
	goto J
s:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(c8)
	goto h
R:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac&1 != 0 {
		goto aH
	}
	bi = ac
aI:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = d - 1
	Fn6985(m, b+24, c5, l0, bi)
	a = m.M
	d = m.StepsLeft
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if c6 != 0 {
		goto aJ
	}
	bj = 0
aK:
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(bj)
	goto g
aL:
	c1 = 256
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(c1)
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = B
	E = 1
	goto l
P:
	C = B
aM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if bc == cL {
		goto aN
	}
aO:
	bd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bd != 0 {
		C = bd
		goto aM
	}
	goto Q
aN:
	cM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cN == cO {
		goto aL
	}
	goto aO
aH:
	ad = int32(uint32(ac) >> 1)
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bg-12)))
	if uint32(ad) < uint32(c3) {
		goto aP
	}
	bh = 0
aQ:
	if bh != 0 {
		goto O
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = c4
	goto aI
aR:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	br = *(*int64)(unsafe.Add(a, uint32(bg+ad<<3)))
	bs = br & -4294967296
	if base.B2i32(base.I32_wrap_i64(br) != 1)&base.B2i32(bs == -506806140928) != 0 {
		goto aR
	}
	bh = base.B2i32(bs != -506806140928)
	goto aQ
aJ:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3))) = c7
	bj = 1
	goto aK
K:
	da = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bk = da
	goto L
M:
	db = *(*int32)(unsafe.Add(a, uint32(ae)+792))
	*(*int32)(unsafe.Add(a, uint32(ae)+792)) = db - 1
	goto N
}
func Fn7006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bz, b, am, an, x, bA, ao, i, f, I, ap, bB, aq, bC, ar, as int32
	var bD, at, J, bE, au, n, av, bF, bG, y, aw, bH, bI, q, r, bJ int32
	var d, z, bK, j, e, bL, ax, bM, ay, h, bN, bO, az, aA, g, aB int32
	var o, bP, bQ, aC, bR, bS, bT, bU, l, aD, A, bV, bW, aE, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, s, aF, aG, aH, K, b6, aI, b7, t int32
	var L, b8, u, aJ, aK, aL, N, aM, b9, ca, aN, aO, cb, O, aP, B int32
	var aQ, aR, P, Q, aS, aT, cc, aU, aV, aW, aX, aY, R, aZ, S, T int32
	var a0, a1, a2, a3, cd, a4, a5, a6, U, a7, v, w, V, a8, ce, cf int32
	var W, a9, cg, ch, ci, X, ba, cj, Y, ck, Z, bb, aa, cl, ab, bc int32
	var cm, cn, co, cp, cq, cr, cs, ct, ac, cu, k, cv, cw, cx, cy, cz int32
	var cA, cB, cC, ad, C, cD, ae, cE, bd, cF, D, E, cG, cH, cI, cJ int32
	var cK, be, af, ag, cL, cM, F, cN, cO, bf, cP, cQ, cR, cS, cT, bg int32
	var cU, bh, ah, bi, bj, cV, cW, G, ai, cX, bk, cY, cZ, c0, aj, c1 int32
	var c2, c3, ak, al, p, c4, c5, c6, bl, c7, c8, c9, bm, bn, da, db int32
	var dc, bo, dd, de, bp, H, df, dg int32
	var bq, br, bs, dh, bt, bu, bv, di, bw, bx, by int64
	bz = m.G0
	b = bz - 48
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	an = 12
	x = l0 + an
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	ao = b + an
	i = am
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f&1 != 0 {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	bD = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(bD)))
	if base.B2i32(uint32(at) < 25493792)|base.B2i32(25494656 <= uint32(at)) != 0 {
		d = f
		z = as
		goto k
	}
	if f&6 != 0 {
		q = f
		r = i
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J == 0 {
		q = f
		r = i
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au&64 != 0 {
		goto y
	}
	n = bE
z:
	av = au & 1024
	if av != 0 {
		goto A
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	y = bG
B:
	if uint32((y-48)&65535) < 10 {
		goto l
	}
	switch y - 73 {
	case 0, 5:
		goto l
	case 1, 2, 3, 4:
		q = f
		r = i
		goto e
	default:
	}
	if y != 45 {
		q = f
		r = i
		goto e
	}
l:
	if av != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + J<<1
	m.StepsLeft = c - 1
	Fn6193(m, b+16, b+32)
	a = m.M
	c = m.StepsLeft
D:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bH != 0 {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = bI
	r = aw
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	d = q
	z = bJ
k:
	bK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j = bK & 15
	if j == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bL&64 == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if ax == 0 {
		goto F
	}
	h = ax
G:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if d != bN {
		goto H
	}
	az = h
I:
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if aA != 0 {
		X = aA
		goto n
	}
d:
	ad = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	bd = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	if bd == ad {
		ak = ad
		al = ae
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if cF == 0 {
		ak = ad
		al = ae
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+1152))
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if D != 0 {
		goto J
	}
K:
	af = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	F = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(F)+792))
	*(*int32)(unsafe.Add(a, uint32(F)+792)) = cN + af
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = F
	cO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cO
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bf)
	cP = *(*int32)(unsafe.Add(a, uint32(C)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	m.StepsLeft = c - 1
	bg = m.T0[cT].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ao, l2, b+32)
	a = m.M
	c = m.StepsLeft
	if bg == bf {
		G = af
		goto h
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if cU&1 == 0 {
		G = af
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah&1 == 0 {
		goto p
	}
	bi = int32(uint32(ah) >> 1)
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(bj-12)))
	if uint32(cV) <= uint32(bi) {
		goto p
	}
	bx = *(*int64)(unsafe.Add(a, uint32(bj+bi<<3)))
	by = bx & -4294967296
	if base.B2i32(base.I32_wrap_i64(bx) == 1)|base.B2i32(by != -506806140928) == 0 {
		goto L
	}
	if by != -506806140928 {
		G = 0
		goto h
	}
p:
	m.StepsLeft = c - 1
	Fn6985(m, b+40, bh, l0, ah)
	a = m.M
	c = m.StepsLeft
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	G = base.B2i32(cW == 0)
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ag
	if ag != 0 {
		goto M
	}
	bk = 0
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bk
	if ai != 0 {
		goto O
	}
P:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cZ)+1152)) = c0
	if bg == 0 {
		goto Q
	}
	if G == 0 {
		goto a
	}
	aj = 0
q:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	ak = aj
	al = c3
o:
	if ak != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if p == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+4)))
	if c5&16 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c6
	bl = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bm = *(*int32)(unsafe.Add(a, uint32(c9)+20))
	if bm == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if bn == 0 {
		goto r
	}
	m.StepsLeft = c - 1
	da = m.T0[bn].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, bl, l2, l3)
	a = m.M
	c = m.StepsLeft
	bo = da
S:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	de = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	H = bo
j:
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	m.G0 = b + 48
	m.StepsLeft = c
	return H
T:
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bp)
	H = bp
	goto j
a:
	goto T
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	i = p
	goto w
r:
	m.StepsLeft = c - 1
	dc = Fn7006(m, l0, bl, l2, l3)
	a = m.M
	c = m.StepsLeft
	bo = dc
	goto S
i:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(db)
	H = 1
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = D
	goto i
V:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cm == d {
		goto a
	}
	if j == 1 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn == d {
		goto a
	}
	if uint32(j) < 3 {
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if co == d {
		goto a
	}
	if j == 3 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cp == d {
		goto a
	}
	if uint32(j) < 5 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cq == d {
		goto a
	}
	if j == 5 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cr == d {
		goto a
	}
	if uint32(j) < 7 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cs == d {
		goto a
	}
	if j == 7 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ct == d {
		goto a
	}
b:
	ac = e
W:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cu&16 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cv == d {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cw == d {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cx == d {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cy == d {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cz == d {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if cA == d {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if cB == d {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if d != cC {
		ac = k
		goto W
	}
	goto a
s:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= cj {
		goto X
	}
Y:
	goto m
n:
	ba = X & -8
	if base.B2i32(ba == 0)|base.B2i32(e == ba)&base.B2i32(uint32(j) <= uint32(X&7)) != 0 {
		goto d
	}
	goto a
Z:
	L = b + 16
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if b8 == 0 {
		goto aa
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	aK = 32 - aJ
	if u != 0 {
		goto ab
	}
	aL = 0
ac:
	N = u + aL<<2
	aM = d & 7
	if aM != 0 {
		goto ad
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = 192
	if ca&aN == aN {
		goto ae
	}
	aO = 20
af:
	cb = *(*int32)(unsafe.Add(a, uint32(d+aO)))
	O = cb
t:
	aP = O * -1640531527
	if uint32(aP) <= 1 {
		goto ag
	}
	B = aP & -2
ah:
	aQ = int32(uint32(B) >> (uint(aJ) % 32))
	aR = aQ << 2
	P = N + aR
	Q = aR + u
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aS == 0 {
		v = P
		w = Q
		goto f
	}
	if B == aS&-2 {
		goto ai
	}
aj:
	aU = -1
	aV = int32(int64(aU<<(uint(aK)%32)) ^ int64(aU))
	aW = aV & (aQ + 1)
	aX = aW << 2
	aY = N + aX
	R = aX + u
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if aZ == 0 {
		v = aY
		w = R
		goto f
	}
	S = 2
	T = aY
	a0 = aZ
	a1 = R
	a2 = aW
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == a0&-2 {
		goto al
	}
am:
	a4 = (S + a2) & aV
	a5 = a4 << 2
	a6 = N + a5
	U = a5 + u
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a7 != 0 {
		S = S + 1
		T = a6
		a0 = a7
		a1 = U
		a2 = a4
		goto ak
	}
	v = a6
	w = U
f:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(L))) = v
an:
	di = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = di
	bw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	V = 0
	a8 = base.I32_wrap_i64(bw)
	if a8 == V {
		W = V
		goto u
	}
	ce = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bw)>>32)))))
	if uint32(ce) < 2 {
		W = V
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a8)))
	W = cf
u:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a9 == 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if uint32(ch) < 2 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a9)))
	X = ci
	goto n
v:
	aB = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if aB != 0 {
		t = aB
		goto g
	}
	o = 0
	bP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP-16))))
	if bQ&8 != 0 {
		l = o
		goto c
	}
	bu = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bu&-4294967296 == -515396075520 {
		l = o
		goto c
	}
	aC = base.I32_wrap_i64(bu)
	if aC == 0 {
		l = o
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(aC+40)))
	if base.B2i32(bv&8 == 0) == 0 {
		goto ao
	}
	if bv&16 == 0 {
		l = o
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bR != 0 {
		l = o
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if bS != 0 {
		l = o
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if bT != 0 {
		l = 1
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	l = base.B2i32(bU != 0)
c:
	aD = l
ap:
	if aD != 0 {
		aj = 1
		goto q
	}
	A = 0
	bV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV-16))))
	if bW&8 == A {
		t = A
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bX = *(*int32)(unsafe.Add(a, uint32(aE)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ != 25489056 {
		t = A
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if b0 == 0 {
		t = A
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	b2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1)+8))))
	b3 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	s = *(*int32)(unsafe.Add(a, uint32(b5)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto aq
	}
	aF = 25494368
	if uint32(s) < uint32(aF) {
		goto ar
	}
	aG = aF
as:
	if uint32(s) < 25494080 {
		goto at
	}
	aH = aG
au:
	K = base.I32_div_s(s-aH, int32(24))
	if base.B2i32(14 < uint32(K))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(K)%32))&1 == 0) != 0 {
		goto av
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[40])))
	aI = b6
aw:
	b7 = base.I32_div_u_s(b2-b3, aI)
	t = b7
g:
	if uint64(bt) < uint64(base.I64_extend_i32_u(t)) {
		goto a
	}
	aj = 1
	goto q
E:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	g = aw
	bt = dh
	goto v
x:
	I = int32(uint32(f) >> 1)
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ap-12)))
	if uint32(I) < uint32(bB) {
		goto ax
	}
ay:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(bC)))
	if base.B2i32(uint32(ar) < 25493792)|base.B2i32(25494656 <= uint32(ar)) != 0 {
		d = f
		z = aq
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	bs = base.I64_extend_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	g = i
	bt = bs
	goto v
ax:
	bq = *(*int64)(unsafe.Add(a, uint32(ap+I<<3)))
	br = bq & -4294967296
	if base.B2i32(base.I32_wrap_i64(bq) != 1)&base.B2i32(br == -506806140928) != 0 {
		goto V
	}
	if br != -506806140928 {
		goto a
	}
	goto ay
y:
	n = f + 8
	goto z
A:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	y = bF
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + J
	m.StepsLeft = c - 1
	Fn6195(m, b+16, b+40)
	a = m.M
	c = m.StepsLeft
	goto D
F:
	m.StepsLeft = c - 1
	bM = Fn5470(m, e, l0)
	a = m.M
	c = m.StepsLeft
	if bM == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if ay == 0 {
		goto s
	}
	h = ay
	goto G
H:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bO != d {
		goto Z
	}
	az = h + 8
	goto I
ao:
	aD = 1
	goto ap
av:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aI = 1
	goto aw
ar:
	aG = 25494080
	goto as
at:
	aH = 25493792
	goto au
aa:
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	goto an
ab:
	aL = int32(1) << (uint(aK) % 32)
	goto ac
ad:
	if aM != 4 {
		O = d * -1640531527
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d^4)+8))
	O = b9
	goto t
ae:
	aO = 28
	goto af
ag:
	B = -2
	goto ah
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	cc = *(*int32)(unsafe.Add(a, uint32(aT&-8+aT&7<<2)+4))
	if cc == d {
		v = P
		w = Q
		goto f
	}
	goto aj
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	cd = *(*int32)(unsafe.Add(a, uint32(a3&-8+a3&7<<2)+4))
	if cd == d {
		v = T
		w = a1
		goto f
	}
	goto am
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	Y = l0 + 1104
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if Y == ck {
		goto az
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aa = l0 + 1128
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if aa == cl {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto Y
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = Z + 3936
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bb
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+3940)) = Y
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = ab + 3816
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bc
	*(*int32)(unsafe.Add(a, uint32(bc))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+3820)) = aa
	goto aC
J:
	E = D
aD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if C == cH {
		goto aE
	}
aF:
	be = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if be != 0 {
		E = be
		goto aD
	}
	goto K
aE:
	cI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cJ == cK {
		goto U
	}
	goto aF
L:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bk = cX
	goto N
O:
	cY = *(*int32)(unsafe.Add(a, uint32(ai)+792))
	*(*int32)(unsafe.Add(a, uint32(ai)+792)) = cY - 1
	goto P
Q:
	H = 0
	goto j
}
func Fn7098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var by, b, ax, ay, bz, D, az, S, bA, bB, bC, aA, bD, aB, bE, T int32
	var U, bF, bG, bH, bI, bJ, V, bK, bL, bM, bN, aC, k, bO, aD, bP int32
	var W, X, bQ, bR, bS, bT, bU, Y, bV, bW, bX, bY, aE, l, bZ, b0 int32
	var b1, b2, w, b3, f, aF, b4, b5, b6, b7, d, b8, b9, ca, cb, cc int32
	var cd, ce, cf, aG, cg, aH, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, e, n, aI, aJ, aK, Z, ct, o, aa, aL, aM, cu, ab, cv int32
	var aN, E, cw, p, aO, F, ac, ad, aP, cx, aQ, aR, G, aS, aT, H int32
	var cy, aU, cz, cA, I, aV, aW, cB, aX, cC, ae, cD, aY, J, cE, q int32
	var cF, x, K, aZ, h, r, y, a0, af, a1, a2, a3, a4, ag, a5, a6 int32
	var L, z, a7, N, a8, a9, O, cG, ba, cH, cI, P, bb, bc, cJ, bd int32
	var be, ah, bf, bg, cK, bh, cL, i, bi, ai, A, s, bj, bk, cM, bl int32
	var cN, cO, t, bm, cP, bn, bo, bp, bq, aj, cQ, cR, cS, cT, br, cU int32
	var cV, ak, cW, B, cX, cY, cZ, c0, bs, al, c1, am, c2, c3, c4, c5 int32
	var c6, Q, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, R, dj int32
	var dk, dl, dm, C, dn, do, dp, dq, dr, ds, bt, dt, du, an int32
	var ao, u, ap, aq, ar, v, as, at, au, av, aw, dv, g, j, dw, dx int64
	var bu, bv, bw, bx float64
	_ = cO
	by = m.G0
	b = by - 128
	m.G0 = b
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	if ao&-17179869184 == -532575944704 {
		an = 1
		goto j
	}
	if ao&-4294967296 != -498216206336 {
		goto t
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+124)) = uint32(ao)
	ay = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	D = b + 124
	az = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if az == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(az)+296))
	if S == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	m.StepsLeft = c - 1
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	c = m.StepsLeft
	if bC == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	aA = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD
	aB = b + 48
	m.StepsLeft = c - 1
	bE = Fn5493(m, l1, D, 8460757, aB)
	a = m.M
	c = m.StepsLeft
	if bE == 0 {
		goto k
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	ap = u & -4294967296
	if ap != -541165879296 {
		goto u
	}
	k = base.B2i32(base.I32_wrap_i64(u) != 0)
b:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	aD = b + 104
	m.StepsLeft = c - 1
	bP = Fn5493(m, l1, D, 8478001, aD)
	a = m.M
	c = m.StepsLeft
	if bP == 0 {
		goto v
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	as = v & -4294967296
	if as != -541165879296 {
		goto w
	}
	l = base.B2i32(base.I32_wrap_i64(v) != 0)
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(l)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
f:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -523986010112
	w = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	f = 0
	aF = b + 104
	m.StepsLeft = c - 1
	b4 = Fn5493(m, l1, D, 8433615, aF)
	a = m.M
	c = m.StepsLeft
	if b4 == f {
		C = f
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if av&-17179869184 == -532575944704 {
		goto x
	}
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b6)
	if av&-4294967296 == -489626271744 {
		goto y
	}
	b7 = m.G0
	d = b7 - 16
	m.G0 = d
	aw = *(*int64)(unsafe.Add(a, uint32(aF)))
	if aw&-4294967296 == -498216206336 {
		goto z
	}
	g = aw
A:
	j = g & -4294967296
	if j != -541165879296 {
		goto B
	}
	m.StepsLeft = c - 1
	cc = Fn1778(m, l1, base.I32_wrap_i64(g), 0)
	a = m.M
	c = m.StepsLeft
	e = cc
a:
	m.G0 = d + 16
	n = e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	aI = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	if n == 0 {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if aK&16 == 0 {
		goto E
	}
	o = n
	aa = aK
F:
	aL = o + 8
	aM = aa & 64
	if aa&1024 != 0 {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aM != 0 {
		goto H
	}
	ae = cC
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae + cD<<1
	aY = b + 24
	J = b + 80
	cE = m.G0
	q = cE - 16
	m.G0 = q
	cF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	x = *(*int32)(unsafe.Add(a, uint32(J)))
	K = cF - x
	if 2 <= uint32(K) {
		goto J
	}
	N = 0
K:
	a8 = N + 1
	m.StepsLeft = c - 1
	a9 = Fn1061(m, a8)
	a = m.M
	c = m.StepsLeft
	if a9 == 0 {
		goto L
	}
	P = a9
	bb = K
M:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = int32(uint32(bb) >> 1)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	if x != 0 {
		goto N
	}
	bc = 2
O:
	m.StepsLeft = c - 1
	Fn324(m, bc, q+12, P, q+8)
	a = m.M
	c = m.StepsLeft
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(P+N))) = uint8(cJ)
	bd = P
P:
	*(*int32)(unsafe.Add(a, uint32(aY))) = bd
	m.G0 = q + 16
	be = aY
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(be)))
	if ah == 0 {
		goto l
	}
	bf = 8
	m.StepsLeft = c - 1
	bg = Fn1061(m, bf)
	a = m.M
	c = m.StepsLeft
	if bg != 0 {
		goto R
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bh = 0
	m.StepsLeft = c - 1
	cL = Fn5610(m, cK, bh, bf, bh, l1)
	a = m.M
	c = m.StepsLeft
	i = cL
S:
	if i != 0 {
		goto T
	}
	ai = ah
U:
	A = l0 + 8
	if i == 0 {
		goto V
	}
	cN = 0
	cO = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(int32(1))))
	t = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	if t == cN {
		goto e
	}
	bm = 1
	cP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(bm)))
	if cP != bm {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bo
	if bn == bo {
		aj = t
		goto m
	}
	bp = t
	bq = bn
W:
	m.StepsLeft = c - 1
	Fn1062(m, bq)
	a = m.M
	c = m.StepsLeft
	aj = bp
m:
	m.StepsLeft = c - 1
	Fn1062(m, aj)
	a = m.M
	c = m.StepsLeft
e:
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if ai != 0 {
		goto X
	}
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	if cQ == 0 {
		C = f
		goto d
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -523986010112
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT
	br = b + 88
	m.StepsLeft = c - 1
	cU = Fn5493(m, l1, D, 8441304, br)
	a = m.M
	c = m.StepsLeft
	if cU == 0 {
		R = f
		goto g
	}
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+92)))
	if dw<<32 != -523986010112 {
		goto aa
	}
ab:
	R = 1
g:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	C = R
d:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	do = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	bt = C
ac:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	du = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(dt))) = du
	an = bt
j:
	m.G0 = b + 128
	m.StepsLeft = c
	return an
t:
	ax = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 414, ax, 3)
	a = m.M
	c = m.StepsLeft
	an = ax
	goto j
k:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds
	bt = 0
	goto ac
v:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq
	goto k
ad:
	if u&-17179869184 == -532575944704 {
		k = 0
		goto b
	}
	if uint64(u) <= 18446743528248705023 {
		goto ae
	}
	if ap == -485331304448 {
		k = 1
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(aB)))
	ar = aq & -4294967296
	if ar != -493921239040 {
		goto af
	}
ag:
	bN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aq))+4))
	aC = base.B2i32(bN != 0)
ah:
	k = aC
	goto b
u:
	if ap != -515396075520 {
		goto ad
	}
	k = base.B2i32(base.I32_wrap_i64(u) != 0)
	goto b
ae:
	bu = base.F64_reinterpret_i64(u)
	bv = float64(0)
	k = base.F64_gt(bu, bv) | base.F64_lt(bu, bv)
	goto b
ai:
	T = base.I32_wrap_i64(aq)
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if bF&48 != 0 {
		V = U
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if bH != 25437567 {
		V = U
		goto n
	}
	m.StepsLeft = c - 1
	bI = Fn5119(m, T)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	V = bJ
n:
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+4)))
	aC = base.B2i32(bM&64 == 0)
	goto ah
af:
	if ar == -489626271744 {
		goto ag
	}
	if ar == -498216206336 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if v&-17179869184 == -532575944704 {
		l = 0
		goto c
	}
	if uint64(v) <= 18446743528248705023 {
		goto ak
	}
	if as == -485331304448 {
		l = 1
		goto c
	}
	at = *(*int64)(unsafe.Add(a, uint32(aD)))
	au = at & -4294967296
	if au != -493921239040 {
		goto al
	}
am:
	bY = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(at))+4))
	aE = base.B2i32(bY != 0)
an:
	l = aE
	goto c
w:
	if as != -515396075520 {
		goto aj
	}
	l = base.B2i32(base.I32_wrap_i64(v) != 0)
	goto c
ak:
	bw = base.F64_reinterpret_i64(v)
	bx = float64(0)
	l = base.F64_gt(bw, bx) | base.F64_lt(bw, bx)
	goto c
ao:
	W = base.I32_wrap_i64(at)
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if bQ&48 != 0 {
		Y = X
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if bS != 25437567 {
		Y = X
		goto o
	}
	m.StepsLeft = c - 1
	bT = Fn5119(m, W)
	a = m.M
	c = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	Y = bU
o:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+4)))
	aE = base.B2i32(bX&64 == 0)
	goto an
al:
	if au == -489626271744 {
		goto am
	}
	if au == -498216206336 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	C = f
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	C = f
	goto d
x:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b5)
	goto Z
y:
	n = base.I32_wrap_i64(av)
	goto C
ap:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[30])))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+1300))
	e = cs
	goto a
aq:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	e = 0
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = l1 + 52
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b8
	m.StepsLeft = c - 1
	b9 = Fn6869(m, l1, 3, d+8)
	a = m.M
	c = m.StepsLeft
	if b9 == 0 {
		goto aq
	}
	dv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	g = dv
	goto A
ar:
	if uint64(g) <= 18446743528248705023 {
		goto as
	}
	if j <= -493921239041 {
		goto at
	}
	if j != -493921239040 {
		goto au
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(g)
	*(*int32)(unsafe.Add(a, uint32(d))) = l1 + 32
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ch
	m.StepsLeft = c - 1
	ci = Fn5390(m, l1, d+8, 10)
	a = m.M
	c = m.StepsLeft
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	e = ci
	goto a
B:
	if j != -489626271744 {
		goto ar
	}
	e = base.I32_wrap_i64(g)
	goto a
as:
	m.StepsLeft = c - 1
	cd = Fn1790(m, l1, base.F64_reinterpret_i64(g), 10)
	a = m.M
	c = m.StepsLeft
	e = cd
	goto a
p:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[30])))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+2112))
	e = cn
	goto a
at:
	if j == -532575944704 {
		goto ap
	}
	if j != -515396075520 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[30])))
	if base.I32_wrap_i64(g) != 0 {
		goto av
	}
	aG = 544
aw:
	cg = *(*int32)(unsafe.Add(a, uint32(cf+aG)))
	e = cg
	goto a
av:
	aG = 1876
	goto aw
au:
	if j != -485331304448 {
		goto p
	}
	aH = 0
	m.StepsLeft = c - 1
	Fn1069(m, l1, 634, aH)
	a = m.M
	c = m.StepsLeft
	e = aH
	goto a
E:
	m.StepsLeft = c - 1
	Z = Fn5955(m, n, l1)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	o = Z
	aa = ct
	goto F
G:
	cu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aM != 0 {
		goto ax
	}
	ab = cu
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab + cv
	aN = b + 24
	E = b + 80
	cw = m.G0
	p = cw - 16
	m.G0 = p
	aO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	ac = aO - F
	if ac != 0 {
		goto az
	}
	G = 0
aA:
	aS = G + 1
	m.StepsLeft = c - 1
	aT = Fn1061(m, aS)
	a = m.M
	c = m.StepsLeft
	if aT == 0 {
		goto aB
	}
	I = aT
	aV = ac
aC:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = G
	if F != 0 {
		goto aD
	}
	aW = 1
aE:
	m.StepsLeft = c - 1
	Fn317(m, aW, p+12, I, p+8)
	a = m.M
	c = m.StepsLeft
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(I+G))) = uint8(cB)
	aX = I
aF:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aX
	m.G0 = p + 16
	be = aN
	goto Q
ax:
	ab = aL
	goto ay
az:
	ad = F
	aP = ac
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aQ = aP + int32(uint32(cx)>>7)
	aR = ad + 1
	if uint32(aR) < uint32(aO) {
		ad = aR
		aP = aQ
		goto aG
	}
	G = aQ
	goto aA
aB:
	H = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = c - 1
	aU = Fn5610(m, cy, H, aS, H, l1)
	a = m.M
	c = m.StepsLeft
	if aU == H {
		aX = H
		goto aF
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	I = aU
	aV = cz - cA
	goto aC
aD:
	aW = F
	goto aE
H:
	ae = aL
	goto I
J:
	aZ = x + K&-2
	h = x
	r = int32(uint32(K) >> 1)
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(y) < 128 {
		L = h
		z = r
		goto h
	}
	if y&63488 != 55296 {
		goto aI
	}
	a0 = 56320
	if y&a0 != a0 {
		goto aJ
	}
aK:
	L = h
	z = r + 2
h:
	a7 = L + 2
	if uint32(a7) < uint32(aZ) {
		h = a7
		r = z
		goto aH
	}
	N = z
	goto K
aL:
	L = h
	z = r + 2
	goto h
q:
	ag = int32(uint32(a3) >> 11)
	a5 = a2
aM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = a5 + 1
	if ag != 0 {
		ag = int32(uint32(ag) >> 5)
		a5 = a6
		goto aM
	}
	L = a4
	z = a6
	goto h
aI:
	a2 = r
	a3 = y
	a4 = h
	goto q
aN:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if a1&64512 != 56320 {
		goto aL
	}
	a2 = r - 1
	a3 = y<<10 + a1 - 56613888
	a4 = af
	goto q
aJ:
	af = h + 2
	if af != aZ {
		goto aN
	}
	goto aK
L:
	O = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = c - 1
	ba = Fn5610(m, cG, O, a8, O, l1)
	a = m.M
	c = m.StepsLeft
	if ba == O {
		bd = O
		goto P
	}
	cH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	P = ba
	bb = cH - cI
	goto M
N:
	bc = x
	goto O
R:
	i = bg
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ah
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	ai = bi
	goto U
V:
	s = *(*int32)(unsafe.Add(a, uint32(A)))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if s == bj {
		goto e
	}
	bk = 1
	cM = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(bk)))
	if cM != bk {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	if bl != 0 {
		bp = s
		bq = bl
		goto W
	}
	aj = s
	goto m
X:
	m.StepsLeft = c - 1
	Fn1062(m, ai)
	a = m.M
	c = m.StepsLeft
	goto Y
aO:
	df = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	di = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	R = f
	goto g
aa:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = b + 40
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ak | 4
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 56
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	m.StepsLeft = c - 1
	cX = Fn6585(m, ak, br, B)
	a = m.M
	c = m.StepsLeft
	if cX == B {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[30])))
	dx = int64(*(*uint32)(unsafe.Add(a, uint32(c0)+968)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx | -489626271744
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	bs = 0
	al = b + 16
	m.StepsLeft = c - 1
	c1 = Fn6586(m, ak, al, b+7)
	a = m.M
	c = m.StepsLeft
	if c1 == bs {
		Q = bs
		goto i
	}
aP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if am != 0 {
		Q = am
		goto i
	}
	m.StepsLeft = c - 1
	c2 = Fn6521(m, l1, al, b+32, b+6)
	a = m.M
	c = m.StepsLeft
	if c2 != 0 {
		goto aQ
	}
r:
	Q = 0
i:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	da = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	db = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	de = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	if Q == 0 {
		R = f
		goto g
	}
	goto ab
aR:
	Q = am
	goto i
s:
	m.StepsLeft = c - 1
	c6 = Fn6586(m, b+40, al, b+7)
	a = m.M
	c = m.StepsLeft
	if c6 != 0 {
		goto aP
	}
	goto aR
aS:
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(c5)
	goto s
aQ:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if c3 != 1 {
		goto s
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if c4 != 1 {
		goto aS
	}
	m.StepsLeft = c - 1
	Fn11038(m, l1, 415, 0, 3)
	a = m.M
	c = m.StepsLeft
	goto r
	goto r
}
func Fn7257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bf, c, ag, ah, bg, g, ai, aj, G, bh, bi, bj, j, bk, t int32
	var bl, bm, ak, bn, u, z, bo, bp, bq, al, e, am, an, br, bs, ao int32
	var ap, H, I, bt, bu, bv, bw, bx, J, by, bz, bA, bB, aq, o, bC int32
	var bD, bE, bF, K, bG, ar, bH, bI, L, as, at, bJ, f, bK, au, av int32
	var bL, aw, bM, ax, bN, bO, bP, bQ, ay, az, bR, aA, aB, bS, aC, bT int32
	var bU, bV, aD, bW, v, bX, bY, bZ, A, b0, d, b1, N, b2, aE, O int32
	var b3, aF, aG, b4, b5, l, aH, aI, b6, k, b7, b8, b9, ca, aJ, aK int32
	var cb, aL, aM, P, cc, p, cd, w, ce, cf, aN, h, cg, q, ch, ci int32
	var cj, aO, Q, aP, n, R, S, ck, cl, cm, aQ, cn, aR, T, B, U int32
	var aS, co, V, x, aT, aU, cp, aV, cq, cr, cs, ct, cu, cv, cw, W int32
	var cx, cy, aW, cz, C, cA, cB, cC, aX, cD, aY, X, cE, i, aZ, cF int32
	var cG, cH, a0, cI, Y, a1, a2, cJ, cK, cL, a3, a4, a5, a6, cM, cN int32
	var a7, cO, cP, Z, cQ, cR, cS, cT, aa, cU, cV, D, cW, E, cX, cY int32
	var F, cZ int32
	var c0, a8, c1, ab, r, ac, ad, ae, a9, ba, bb, y, af, c2, bc, c3 int64
	var bd, be float64
	_, _, _, _, _ = b4, b7, b8, b9, cg
	s = 0
	bf = m.G0
	c = bf - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = l1
	ag = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ag
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ah = base.B2i32(c0 == -506806140923)
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(ah)
	if ah == s {
		goto q
	}
	if uint32(l1) <= 1 {
		goto r
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(ag)))
	if a8&-4294967296 == -498216206336 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 405, 0, 3)
	a = m.M
	b = m.StepsLeft
	D = s
c:
	m.G0 = c + 224
	m.StepsLeft = b
	return D
u:
	cY = m.G0
	F = cY - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	m.StepsLeft = b - 1
	cZ = Fn10873(m, 8584077, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = cZ
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cW = m.G0
	E = cW - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	m.StepsLeft = b - 1
	cX = Fn10873(m, 8584077, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[13])) = cX
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8619528
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25519340
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c+48, 1)
	a = m.M
	b = m.StepsLeft
	D = s
	goto c
r:
	bg = m.G0
	g = bg - 144
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 2
	ai = g + 96
	m.StepsLeft = b - 1
	Fn1068(m, ai, g+32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l1
	aj = g + 48
	m.StepsLeft = b - 1
	Fn1068(m, aj, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8452466
	*(*int32)(unsafe.Add(a, uint32(g))) = 8470375
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai
	m.StepsLeft = b - 1
	Fn1069(m, l0, 2, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + 144
	D = s
	goto c
x:
	j = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = j
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 152
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = G
	t = 0
	bl = *(*int32)(unsafe.Add(a, _consts[41]))
	bm = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if bl == bm {
		goto y
	}
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	if c1<<32 != -498216206336 {
		goto z
	}
	ak = c + 112
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak | 4
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 128
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = -523986010112
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = u
	z = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = c + 152
	m.StepsLeft = b - 1
	bo = Fn6585(m, ak, l2+24, u)
	a = m.M
	b = m.StepsLeft
	if bo == u {
		Z = t
		goto h
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(bp)
	bq = m.G0
	al = 32
	e = bq - al
	m.G0 = e
	if l1 == 2 {
		goto A
	}
	am = l2 + al
B:
	ab = *(*int64)(unsafe.Add(a, uint32(am)))
	if ab&-17179869184 == -532575944704 {
		K = 1
		goto i
	}
	if ab&-4294967296 != -498216206336 {
		goto C
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+28)) = uint32(ab)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 12
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -523986010112
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bs
	ao = e + 8
	m.StepsLeft = b - 1
	ap = Fn5493(m, l0, e+28, 8485973, ao)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto D
	}
E:
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	K = ap
i:
	m.G0 = e + 32
	if K == 0 {
		Z = t
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bG
	ar = c + 104
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+111)))
	if bH != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	bI = Fn6538(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = t
F:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	Z = a7
h:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)+116))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	aa = Z
k:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	D = aa
	goto c
s:
	G = base.I32_wrap_i64(a8)
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj == 25520368 {
		goto x
	}
	goto t
y:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 409, 0, 1)
	a = m.M
	b = m.StepsLeft
	aa = t
	goto k
z:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 406, 0, 3)
	a = m.M
	b = m.StepsLeft
	aa = t
	goto k
A:
	am = 8637704
	goto B
C:
	an = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 411, an, 3)
	a = m.M
	b = m.StepsLeft
	K = an
	goto i
D:
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ac = r & -4294967296
	if ac != -541165879296 {
		goto G
	}
	o = base.B2i32(base.I32_wrap_i64(r) != 0)
a:
	*(*uint8)(unsafe.Add(a, uint32(c+111))) = uint8(o)
	goto E
H:
	if r&-17179869184 == -532575944704 {
		o = 0
		goto a
	}
	if uint64(r) <= 18446743528248705023 {
		goto I
	}
	if ac == -485331304448 {
		o = 1
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(ao)))
	ae = ad & -4294967296
	if ae != -493921239040 {
		goto J
	}
K:
	bB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ad))+4))
	aq = base.B2i32(bB != 0)
L:
	o = aq
	goto a
G:
	if ac != -515396075520 {
		goto H
	}
	o = base.B2i32(base.I32_wrap_i64(r) != 0)
	goto a
I:
	bd = base.F64_reinterpret_i64(r)
	be = float64(0)
	o = base.F64_gt(bd, be) | base.F64_lt(bd, be)
	goto a
M:
	H = base.I32_wrap_i64(ad)
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if bt&48 != 0 {
		J = I
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if bv != 25437567 {
		J = I
		goto l
	}
	m.StepsLeft = b - 1
	bw = Fn5119(m, H)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	J = bx
l:
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	aq = base.B2i32(bA&64 == 0)
	goto L
J:
	if ae == -489626271744 {
		goto K
	}
	if ae == -498216206336 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
j:
	L = c + 164
	as = 79
	at = 0
	bJ = m.G0
	f = bJ - 32
	m.G0 = f
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = f + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = at
	av = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bL&1 == at {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	bM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+bM<<3)))
	bN = *(*int32)(unsafe.Add(a, uint32(aw-16)))
	if ax == bN {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 20
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = au
	m.StepsLeft = b - 1
	bO = Fn6852(m, l0, f+28, as, f+16)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	if bO == 0 {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ay != 0 {
		v = ay
		goto d
	}
m:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bR = *(*int32)(unsafe.Add(a, uint32(az)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(bR+56)))
	aB = 632
	bS = *(*int32)(unsafe.Add(a, uint32(aA+aB)))
	if bS != 0 {
		goto O
	}
	aC = az + 72
	m.StepsLeft = b - 1
	bT = Fn6632(m, l0, aC, as, 1)
	a = m.M
	b = m.StepsLeft
	if bT == 0 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aC)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+56)))
	aD = bV
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(aD+aB)+4))
	v = bW
d:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = v
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bZ
	if v == 0 {
		goto R
	}
	A = 0
	b0 = m.G0
	d = b0 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	b1 = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(b1)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	N = Fn6850(m, l0, 25520440, c+92, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b2
	if N == A {
		w = A
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+160)))
	a9 = *(*int64)(unsafe.Add(a, uint32(aE+16)))
	O = base.I32_wrap_i64(a9)
	b3 = *(*int32)(unsafe.Add(a, uint32(O+28)))
	m.StepsLeft = b - 1
	aF = Fn1063(m, b3, 1)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(aE) | -498216206336
	aG = 0
	m.StepsLeft = b - 1
	Fn1206(m, N, aG, d)
	a = m.M
	b = m.StepsLeft
	b4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(int32(1))))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b5+24))) = a9 & 4294967295
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if aH == aG {
		p = l
		goto b
	}
	aI = l & -1048576
	b6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if b6 != 0 {
		p = l
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	b7 = 48
	b8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	b9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(aH)))
	ca = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(ca) < uint32(aJ) {
		p = l
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = *(*int32)(unsafe.Add(a, uint32(aK)+968))
	if cb != 0 {
		p = l
		goto b
	}
	aL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if aM == -1 {
		goto T
	}
	P = aM
U:
	if uint32(aL) < uint32(P) {
		p = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, aK+832, k, 5, aL, P)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	p = cc
b:
	*(*int64)(unsafe.Add(a, uint32(l+32))) = base.I64_extend_i32_u(aF)
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	if ba == 0 {
		goto V
	}
	bb = ba | -498216206336
W:
	*(*int64)(unsafe.Add(a, uint32(d))) = bb
	m.StepsLeft = b - 1
	Fn1206(m, p, 3, d)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w = cd
n:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aN
	if w == 0 {
		goto X
	}
	h = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if h != 0 {
		goto Y
	}
Z:
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	if ch != 1 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if cj != 0 {
		goto aa
	}
ab:
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = c3 | -498216206336
	C = 1
e:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	cC = 0
	aX = 1
	cD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(aX)))
	if cD == aX {
		goto ac
	}
ad:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a3 = cL
	a4 = C
	a5 = cK
ae:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a3
	a6 = a4
af:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	a7 = a6
	goto F
N:
	v = 0
	goto d
O:
	aD = aA
	goto Q
P:
	v = 0
	goto d
R:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	a6 = 0
	goto af
S:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	w = A
	goto n
T:
	P = aJ
	goto U
V:
	bb = -532575944704
	goto W
X:
	a3 = aN
	a4 = 0
	a5 = j
	goto ae
Y:
	cg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h))), base.Ui32(int32(1))))
	goto Z
aa:
	aO = c - -64
	Q = c + 200
	aP = 0
	n = aP
	R = aP
	S = s
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ck = Fn6586(m, c+112, aO, c+55)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	if cl == 1 {
		goto ah
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aT) <= uint32(n) {
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(aU) <= uint32(n) {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	y = *(*int64)(unsafe.Add(a, uint32(cp+R)))
	af = y & 510
	if base.B2i32(af != 232)&base.B2i32(af != 210) == 0 {
		goto ai
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+S)))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+80))
	c2 = *(*int64)(unsafe.Add(a, uint32(cs+32)))
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(Q))) = bc
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 176 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 25394872
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ct
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = y
	m.StepsLeft = b - 1
	cu = Fn7431(m, l0, aO, c+40, Q, base.B2i32(y&506 == 248)&base.B2i32(237 < uint64(af)))
	a = m.M
	b = m.StepsLeft
	if cu == 0 {
		cv = *(*int32)(unsafe.Add(a, uint32(c)+180))
		cw = *(*int32)(unsafe.Add(a, uint32(c)+184))
		*(*int32)(unsafe.Add(a, uint32(cv))) = cw
		C = 0
		goto e
	}
	m.StepsLeft = b - 1
	Fn7430(m, c+192, base.I32_wrap_i64(c2)+cr)
	a = m.M
	b = m.StepsLeft
	cx = *(*int32)(unsafe.Add(a, uint32(c)+180))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	aW = n + 1
	cz = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(aW) < uint32(cz) {
		n = aW
		R = R + 8
		S = S + 4
		goto ag
	}
	goto ab
f:
	C = 0
	goto e
g:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto f
aj:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto f
	}
	W = x
	goto g
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cm
	aQ = c + 32
	cn = m.G0
	aR = 16
	T = cn - aR
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aQ
	m.StepsLeft = b - 1
	B = Fn5133(m, 8403555, aQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + aR
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	U = 16
	aS = c + U
	co = m.G0
	V = co - U
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aS
	m.StepsLeft = b - 1
	x = Fn5133(m, 8403555, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + U
	if B == 0 {
		goto aj
	}
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
		*(*int32)(unsafe.Add(a, uint32(c))) = B
		m.StepsLeft = b - 1
		Fn11038(m, l0, 407, c, 3)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, x)
		a = m.M
		b = m.StepsLeft
		W = B
		goto g
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	W = B
	goto g
ai:
	aV = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 402, aV, 3)
	a = m.M
	b = m.StepsLeft
	C = aV
	goto e
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aY != h+20 {
		goto ak
	}
al:
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if X == 0 {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	i = X - cE
	aZ = 1
	cF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(aZ)))
	if cF != aZ {
		goto o
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cG == 1 {
		goto am
	}
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if a0 != 0 {
		goto ao
	}
ap:
	cI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cI != 0 {
		goto aq
	}
p:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto ad
ak:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(cH)
	m.StepsLeft = b - 1
	Fn3820(m, i)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	goto ap
aq:
	Y = i + 16
	a1 = cC
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3821(m, Y)
	a = m.M
	b = m.StepsLeft
	a2 = a1 + 1
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(a2) < uint32(cJ) {
		Y = Y + 312
		a1 = a2
		goto ar
	}
	goto p
	goto p
}
func Fn8284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cB, b, d, I, ak, al, am, cC, cD, cE, cF, cG, cH, an, cI, ao int32
	var ap, J, cJ, cK, cL, aq, ar, as, cM, at, au, av, aw, ax, ay, cN int32
	var K, cO, cP, az, aA, cQ, cR, aB, aC, L, aD, q, cS, l, aE, r int32
	var aF, aG, aH, s, aI, aJ, cT, cU, aK, cV, cW, aL, aM, aN, cX, cY int32
	var aO, h, cZ, c0, N, c1, i, c2, c3, aP, aQ, aR, c4, aS, aT, aU int32
	var aV, c5, aW, aX, O, c6, aY, aZ, c7, c8, a0, a1, P, a2, t, c9 int32
	var a3, a4, u, a5, a6, a7, v, da, Q, db, a8, a9, w, ba, dc, e int32
	var bb, bc, bd, dd, de, be, bf, df, dg, bg, bh, bi, dh, f, di, j int32
	var dj, dk, bj, bk, bl, dl, bm, bn, bo, bp, dm, bq, br, R, dn, bs int32
	var bt, do, dp, bu, bv, S, bw, x, dq, bx, T, by, y, bz, bA, z int32
	var bB, bC, A, U, dr, bD, ds, k, dt, du, bE, bF, bG, dv, bH, bI int32
	var bJ, bK, dw, bL, bM, V, dx, bN, bO, dy, dz, bP, bQ, W, bR, B int32
	var dA, bS, X, bT, C, bU, bV, bW, bX, D, Y, dB, bY, dC, dD, bZ int32
	var dE, dF, dG, Z, aa, E, dH, b0, b1, b2, dI, g int32
	var F, dJ, dK, dL, dM, G, b3, ab, b4, b5, ac, dN, dO, dP, dQ, b6 int64
	var b7, b8, ad, b9, ca, n, ae, cb, cc, cd, ce, dR, dS, dT, dU, cf int64
	var cg, ch, af, ci, cj, o, ag, ck, cl, cm, dV, dW, dX, dY, cn, co int64
	var cp, ah, cq, cr, p, ai, cs, ct, cu, cv, cw, dZ, d0, d1, cx, cy int64
	var cz, d2, d3, aj, H, d4, d5, d6, d7 int64
	var cA float64
	cB = m.G0
	b = cB - 144
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d+271820) < 547580 {
		goto a
	}
	if d < 0 {
		goto m
	}
	if d != 275760 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if an == 9 {
		goto n
	}
	if an < 10 {
		goto a
	}
c:
	ao = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 755, ao, 1)
	a = m.M
	c = m.StepsLeft
	g = ao
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return g
a:
	ap = b + 24
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	dJ = int64(*(*int32)(unsafe.Add(a, uint32(l2)+24)))
	dK = int64(*(*int32)(unsafe.Add(a, uint32(l2)+16)))
	dL = int64(*(*int32)(unsafe.Add(a, uint32(l2)+12)))
	dM = int64(*(*int32)(unsafe.Add(a, uint32(l2)+20)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cL = base.I32_rem_s(d, int32(100))
	if cL != 0 {
		goto o
	}
	aq = 15
p:
	if aq&d != 0 {
		goto q
	}
	ar = 25534708
r:
	as = 4
	cM = *(*int32)(unsafe.Add(a, uint32(cK<<2+ar-as)))
	at = d - 1969
	au = base.I32_div_s(at, as)
	av = d - 1601
	aw = 400
	ax = base.I32_div_s(av, aw)
	ay = d - 1901
	cN = base.I32_div_s(ay, int32(-100))
	K = 31
	cO = base.I32_rem_s(ay, int32(100))
	G = dJ + (dK*60000 + dL*3600000 + dM*1000) + base.I64_extend_i32_s(cJ+(cM+(au+(ax+d*365+cN)+(av-ax*aw)>>(uint(K)%32)+int32(uint32(cO)>>(uint(K)%32))+(at-au<<2)>>(uint(K)%32)))-719051)*86400000
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int64)(unsafe.Add(a, uint32(cP+32)))
	if b3&-4294967296 == -541165879296 {
		goto s
	}
	m.StepsLeft = c - 1
	r = Fn8282(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		g = J
		goto b
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	cA = base.F64_convert_i64_s(G)
	aH = 4
	s = b + 48
	aI = b + 112
	aJ = b + 96
	cT = *(*int32)(unsafe.Add(a, uint32(aG)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+80))
	m.StepsLeft = c - 1
	m.T0[cU].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, aG, cA, aH, aH, s, aI, aJ)
	a = m.M
	c = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aK <= aF {
		goto t
	}
	if aK == 7 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, 0, 1)
	a = m.M
	c = m.StepsLeft
	g = J
	goto b
m:
	if d != -271821 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if base.B2i32(I == 4)&base.B2i32(ak == 19) == 0 {
		goto u
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if cH != 0 {
		goto a
	}
	goto c
u:
	al = 4
	if I == al {
		goto v
	}
	am = base.B2i32(al < I)
w:
	if am != 0 {
		goto a
	}
	goto c
v:
	am = base.B2i32(19 < ak)
	goto w
n:
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 14 <= cI {
		goto c
	}
	goto a
o:
	aq = 3
	goto p
q:
	ar = 25534656
	goto r
f:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	g = 0
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = dI
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l3))) = d7
	g = 1
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	goto h
d:
	E = aa
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aj = *(*int64)(unsafe.Add(a, uint32(E)))
	if aj < -8640000000000 {
		goto i
	}
	dH = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if aj == 8640000000000 {
		goto A
	}
	b0 = base.B2i32(aj < 8640000000001)
B:
	if b0 == 0 {
		goto i
	}
	b1 = E + 16
	if Z != b1 {
		E = b1
		goto z
	}
	goto h
s:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967296
	b4 = 1000
	b5 = base.I64_div_s(G, b4)
	ac = G - b5*b4
	az = base.I32_wrap_i64(ac)
	if ac < ab {
		goto C
	}
	aA = az
D:
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aB = cQ + cR*1000
	aC = 0
	if aC < aB {
		goto E
	}
	L = aC
F:
	if 999999 <= L {
		goto G
	}
	aD = L
H:
	q = aA*1000000 + aD
	cS = base.B2i32(999999999 < uint32(q))
	if 999999999 < uint32(q) {
		goto I
	}
	l = q
J:
	if l < 0 {
		goto K
	}
	aE = l
L:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_s(l>>31) + (base.I64_extend_i32_u(cS) + (b5 + base.I64_extend32_s(b3)*-60 + ac>>63))
	Z = ap
	aa = b + 8
	goto d
C:
	aA = az + 1000
	goto D
E:
	L = aB
	goto F
G:
	aD = 999999
	goto H
I:
	l = q - 1000000000
	goto J
K:
	aE = l + 1000000000
	goto L
M:
	w = 0
	ba = b + 48
	dc = m.G0
	e = dc - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	bc = 4
	bd = 12
	dd = *(*int32)(unsafe.Add(a, uint32(bb)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+80))
	m.StepsLeft = c - 1
	m.T0[de].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, bb, base.F64_convert_i64_s(G), bc, bd, e+bd, e+8, e+bc)
	a = m.M
	c = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w < be {
		goto N
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = df + dg
	bh = 0
O:
	*(*uint8)(unsafe.Add(a, uint32(ba)+4)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(ba))) = bg
	m.G0 = e + 16
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if bi != 0 {
		goto P
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh == h {
		goto y
	}
	f = b + 48
	dR = int64(*(*int32)(unsafe.Add(a, uint32(l2)+24)))
	dS = int64(*(*int32)(unsafe.Add(a, uint32(l2)+16)))
	dT = int64(*(*int32)(unsafe.Add(a, uint32(l2)+12)))
	dU = int64(*(*int32)(unsafe.Add(a, uint32(l2)+20)))
	di = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	dj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dk = base.I32_rem_s(j, int32(100))
	if dk != 0 {
		goto Q
	}
	bj = 15
R:
	if bj&j != 0 {
		goto S
	}
	bk = 25534708
T:
	bl = 4
	dl = *(*int32)(unsafe.Add(a, uint32(dj<<2+bk-bl)))
	bm = j - 1601
	bn = 400
	bo = base.I32_div_s(bm, bn)
	bp = j - 1901
	dm = base.I32_div_s(bp, int32(-100))
	bq = j - 1969
	br = base.I32_div_s(bq, bl)
	R = 31
	dn = base.I32_rem_s(bp, int32(100))
	cf = dR + (dS*60000 + dT*3600000 + dU*1000) + base.I64_extend_i32_s(di+(j*365+dl+bo+dm+br)+(bm-bo*bn)>>(uint(R)%32)+int32(uint32(dn)>>(uint(R)%32))+(bq-br<<2)>>(uint(R)%32)-719051)*86400000
	cg = 1000
	ch = base.I64_div_s(cf, cg)
	af = cf - ch*cg
	bs = base.I32_wrap_i64(af)
	if af < 0 {
		goto U
	}
	bt = bs
V:
	do = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bu = do + dp*1000
	bv = 0
	if bv < bu {
		goto W
	}
	S = bv
X:
	if 999999 <= S {
		goto Y
	}
	bw = S
Z:
	x = bt*1000000 + bw
	dq = base.B2i32(999999999 < uint32(x))
	if 999999999 < uint32(x) {
		goto aa
	}
	bx = x
ab:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(dq) + (af>>63 + ch)
	T = 1000
	by = base.I32_div_s(h, T)
	y = h - by*T
	if y < 0 {
		goto ac
	}
	bz = y
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz * 1000000
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_s(y>>31 + by)
	bA = b + 112
	z = b + 96
	bB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = bC - bB
	if base.B2i32(0 < bB) == base.B2i32(A < bC) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 4294967296
	Z = ap
	aa = b + 8
	goto d
af:
	if Q != 0 {
		goto g
	}
	a9 = v
	cd = n
	goto j
ag:
	if aO == 7 {
		goto f
	}
	a8 = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 532, a8, 1)
	a = m.M
	c = m.StepsLeft
	g = a8
	goto b
t:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = 12
	cX = *(*int32)(unsafe.Add(a, uint32(aM)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+80))
	m.StepsLeft = c - 1
	m.T0[cY].(func(*base.Module, int32, float64, int32, int32, int32, int32, int32))(m, aM, cA, aN, aN, s, aI, aJ)
	a = m.M
	c = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL < aO {
		goto ag
	}
	h = cV + cW
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	N = cZ + c0
	if h != N {
		goto M
	}
	dN = int64(*(*int32)(unsafe.Add(a, uint32(l2)+24)))
	dO = int64(*(*int32)(unsafe.Add(a, uint32(l2)+16)))
	dP = int64(*(*int32)(unsafe.Add(a, uint32(l2)+12)))
	dQ = int64(*(*int32)(unsafe.Add(a, uint32(l2)+20)))
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c3 = base.I32_rem_s(i, int32(100))
	if c3 != 0 {
		goto ah
	}
	aP = 15
ai:
	if aP&i != 0 {
		goto aj
	}
	aQ = 25534708
ak:
	aR = 4
	c4 = *(*int32)(unsafe.Add(a, uint32(c2<<2+aQ-aR)))
	aS = i - 1601
	aT = 400
	aU = base.I32_div_s(aS, aT)
	aV = i - 1901
	c5 = base.I32_div_s(aV, int32(-100))
	aW = i - 1969
	aX = base.I32_div_s(aW, aR)
	O = 31
	c6 = base.I32_rem_s(aV, int32(100))
	b6 = dN + (dO*60000 + dP*3600000 + dQ*1000) + base.I64_extend_i32_s(c1+(i*365+c4+aU+c5+aX)+(aS-aU*aT)>>(uint(O)%32)+int32(uint32(c6)>>(uint(O)%32))+(aW-aX<<2)>>(uint(O)%32)-719051)*86400000
	b7 = 1000
	b8 = base.I64_div_s(b6, b7)
	ad = b6 - b8*b7
	aY = base.I32_wrap_i64(ad)
	if ad < 0 {
		goto al
	}
	aZ = aY
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	a0 = c7 + c8*1000
	a1 = 0
	if a1 < a0 {
		goto an
	}
	P = a1
ao:
	if 999999 <= P {
		goto ap
	}
	a2 = P
aq:
	t = aZ*1000000 + a2
	c9 = base.B2i32(999999999 < uint32(t))
	if 999999999 < uint32(t) {
		goto ar
	}
	a3 = t
as:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(c9) + (ad>>63 + b8)
	a4 = 1000
	u = base.I32_rem_s(h, a4)
	if u < 0 {
		goto at
	}
	a5 = u
au:
	a6 = a5 * 1000000
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = a7 - a6
	if base.B2i32(0 < a6) != base.B2i32(v < a7) {
		goto x
	}
	da = base.I32_div_s(h, int32(1000))
	b9 = base.I64_extend_i32_s(da + u>>31)
	ca = *(*int64)(unsafe.Add(a, uint32(b)+48))
	n = ca - b9
	Q = base.B2i32(0 < b9) ^ base.B2i32(n < ca)
	if 0 <= v {
		goto af
	}
	ae = n - 1
	db = base.B2i32(n <= ae)
	if Q|db != 0 {
		goto g
	}
	if n <= ae {
		goto av
	}
	cb = ae
aw:
	if Q != 0 {
		goto ax
	}
	cc = cb
ay:
	a9 = v + 1000000000
	cd = cc
	goto j
ah:
	aP = 3
	goto ai
aj:
	aQ = 25534656
	goto ak
al:
	aZ = aY + 1000
	goto am
an:
	P = a0
	goto ao
ap:
	a2 = 999999
	goto aq
ar:
	a3 = t - 1000000000
	goto as
at:
	a5 = u + a4
	goto au
av:
	cb = 0
	goto aw
ax:
	cc = -1
	goto ay
N:
	if be == 7 {
		goto az
	}
	bf = 4
aA:
	bg = w
	bh = bf
	goto O
az:
	bf = 2
	goto aA
P:
	switch bi - 2 {
	case 0:
		goto aB
	default:
	case 2:
		goto aC
	case 4:
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8590939
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = w
	goto b
aB:
	m.StepsLeft = c - 1
	Fn6684(m, l0)
	a = m.M
	c = m.StepsLeft
	goto e
aD:
	m.StepsLeft = c - 1
	Fn6732(m, l0)
	a = m.M
	c = m.StepsLeft
	goto e
aC:
	m.StepsLeft = c - 1
	Fn1069(m, l0, 532, 0)
	a = m.M
	c = m.StepsLeft
	goto e
Q:
	bj = 3
	goto R
S:
	bk = 25534656
	goto T
U:
	bt = bs + 1000
	goto V
W:
	S = bu
	goto X
Y:
	bw = 999999
	goto Z
aa:
	bx = x - 1000000000
	goto ab
ac:
	bz = y + T
	goto ad
aE:
	dV = int64(*(*int32)(unsafe.Add(a, uint32(l2)+24)))
	dW = int64(*(*int32)(unsafe.Add(a, uint32(l2)+16)))
	dX = int64(*(*int32)(unsafe.Add(a, uint32(l2)+12)))
	dY = int64(*(*int32)(unsafe.Add(a, uint32(l2)+20)))
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	du = base.I32_rem_s(k, int32(100))
	if du != 0 {
		goto aF
	}
	bE = 15
aG:
	if bE&k != 0 {
		goto aH
	}
	bF = 25534708
aI:
	bG = 4
	dv = *(*int32)(unsafe.Add(a, uint32(dt<<2+bF-bG)))
	bH = k - 1601
	bI = 400
	bJ = base.I32_div_s(bH, bI)
	bK = k - 1901
	dw = base.I32_div_s(bK, int32(-100))
	bL = k - 1969
	bM = base.I32_div_s(bL, bG)
	V = 31
	dx = base.I32_rem_s(bK, int32(100))
	cn = dV + (dW*60000 + dX*3600000 + dY*1000) + base.I64_extend_i32_s(ds+(k*365+dv+bJ+dw+bM)+(bH-bJ*bI)>>(uint(V)%32)+int32(uint32(dx)>>(uint(V)%32))+(bL-bM<<2)>>(uint(V)%32)-719051)*86400000
	co = 1000
	cp = base.I64_div_s(cn, co)
	ah = cn - cp*co
	bN = base.I32_wrap_i64(ah)
	if ah < 0 {
		goto aJ
	}
	bO = bN
aK:
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bP = dy + dz*1000
	bQ = 0
	if bQ < bP {
		goto aL
	}
	W = bQ
aM:
	if 999999 <= W {
		goto aN
	}
	bR = W
aO:
	B = bO*1000000 + bR
	dA = base.B2i32(999999999 < uint32(B))
	if 999999999 < uint32(B) {
		goto aP
	}
	bS = B
aQ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(dA) + (ah>>63 + cp)
	X = 1000
	bT = base.I32_div_s(N, X)
	C = N - bT*X
	if C < 0 {
		goto aR
	}
	bU = C
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU * 1000000
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_s(C>>31 + bT)
	bV = b + 80
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = bX - bW
	if base.B2i32(0 < bW) == base.B2i32(D < bX) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ci = *(*int64)(unsafe.Add(a, uint32(z)))
	cj = *(*int64)(unsafe.Add(a, uint32(f)))
	o = cj - ci
	U = base.B2i32(0 < ci) ^ base.B2i32(o < cj)
	if A < 0 {
		goto aU
	}
	if U != 0 {
		goto k
	}
	bD = A
	cm = o
aV:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(bA))) = cm
	goto aE
aU:
	ag = o - 1
	dr = base.B2i32(o <= ag)
	if U|dr != 0 {
		goto k
	}
	if o <= ag {
		goto aW
	}
	ck = ag
aX:
	if U != 0 {
		goto aY
	}
	cl = ck
aZ:
	bD = A + 1000000000
	cm = cl
	goto aV
aW:
	ck = 0
	goto aX
aY:
	cl = -1
	goto aZ
aF:
	bE = 3
	goto aG
aH:
	bF = 25534656
	goto aI
aJ:
	bO = bN + 1000
	goto aK
aL:
	W = bP
	goto aM
aN:
	bR = 999999
	goto aO
aP:
	bS = B - 1000000000
	goto aQ
aR:
	bU = C + X
	goto aS
a0:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+112))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if cv == cw {
		goto a1
	}
	bZ = base.B2i32(cw < cv)
a2:
	if bZ == 1 {
		goto a3
	}
a4:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cx
	dF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
	cy = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = b + 40
	aa = b + 8
	goto d
l:
	*(*int32)(unsafe.Add(a, _consts[13])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	cq = *(*int64)(unsafe.Add(a, uint32(bV)))
	cr = *(*int64)(unsafe.Add(a, uint32(f)))
	p = cr - cq
	Y = base.B2i32(0 < cq) ^ base.B2i32(p < cr)
	if D < 0 {
		goto a5
	}
	if Y != 0 {
		goto l
	}
	bY = D
	cu = p
a6:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(z))) = cu
	goto a0
a5:
	ai = p - 1
	dB = base.B2i32(p <= ai)
	if Y|dB != 0 {
		goto l
	}
	if p <= ai {
		goto a7
	}
	cs = ai
a8:
	if Y != 0 {
		goto a9
	}
	ct = cs
ba:
	bY = D + 1000000000
	cu = ct
	goto a6
a7:
	cs = 0
	goto a8
a9:
	ct = -1
	goto ba
a1:
	bZ = base.B2i32(uint32(dD) < uint32(dC))
	goto a2
a3:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dZ
	*(*uint32)(unsafe.Add(a, uint32(b)+104)) = uint32(d1)
	goto a4
bb:
	b2 = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 730, b2, 1)
	a = m.M
	c = m.StepsLeft
	g = b2
	goto b
i:
	goto bb
A:
	b0 = base.B2i32(dH == 0)
	goto B
}
func Fn10008(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, c, bw, bx, z, by, ak, al, am, bz, an, J, ao, u, ap, aq int32
	var ar, A, i, bA, as, d, K, L, at, au, B, j, N, C, r, av int32
	var bB, aw, bC, bD, bE, k, ax, bF, bG, bH, bI, bJ, bK, bL, bM, ay int32
	var bN, az, bO, O, P, bP, Q, aA, bQ, aB, bR, aC, aD, R, S, T int32
	var aE, aF, aG, U, aH, V, bS, bT, bU, bV, e, aI, aJ, W, bW, aK int32
	var aL, aM, bX, aN, bY, bZ, b0, b1, b2, X, aO, b3, b4, b5, s, b6 int32
	var b7, aP, b8, b9, ca, cb, cc, Y, aQ, cd, ce, cf, v, Z, aR, f int32
	var cg, aa, ch, aS, aT, l, aU, aV, ci, cj, ck, aW, cl, aX, cm, aY int32
	var cn, co, aZ, cp, a0, cq, a1, D, cr, cs, a2, ct, a3, cu, a4, cv int32
	var cw, a5, cx, a6, cy, a7, cz, ab, a8, a9, t, cA, g, cB, ac, cC int32
	var ba, cD, cE, cF, cG, E, cH, F, cI, cJ, cK, w, cL, cM, ad, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, bb, n, bc, bd, be, ae, o, bf, af int32
	var x, G, cV, cW, bg, cX, cY, cZ, c0, c1, c2, c3, H, c4, c5, bh int32
	var c6, bi, c7, bj, c8, c9, bk, da, bl, db, bm, ag, dc, dd, bn int32
	var bo int64
	var y, p, bp, h, bq, q, br, I, ah, bs, ai, bt, bu, aj float64
	_, _ = bJ, cZ
	bv = m.G0
	c = bv - 144
	m.G0 = c
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bw {
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if bx != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if z != 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if am == 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = am
	J = bz
	ao = l0 + 72
u:
	u = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if u <= 0 {
		goto v
	}
	ap = 1
	bo = base.I64_extend_i32_u(ap) * base.I64_extend_i32_u(u)
	aq = base.I32_wrap_i64(bo)
	if uint32(ap|u) < 65536 {
		A = aq
		goto w
	}
	if base.I32_wrap_i64(int64(uint64(bo)>>32)) != 0 {
		goto x
	}
	ar = aq
y:
	A = ar
w:
	m.StepsLeft = b - 1
	i = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto p
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(i-4))))
	as = 0
	if base.B2i32(bA&3 == as)|base.B2i32(A == as) != 0 {
		goto p
	}
	base.MemoryFill(m, i, int32(0), A)
p:
	if i == 0 {
		goto z
	}
	d = J
	y = float64(-1.84303902528e+17)
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+72))
	L = *(*int32)(unsafe.Add(a, uint32(d)+68))
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(at)
	au = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = au
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	B = 0
	m.StepsLeft = b - 1
	j = Fn8750(m, c+72, d+4, B)
	a = m.M
	b = m.StepsLeft
	N = B
	C = B
	r = B
	p = float64(1.838821689216e+17)
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = C + i
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bB != 0 {
		e = r
		h = p
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ao)))
	bC = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if C < bC {
		goto C
	}
	k = 0
D:
	ax = 0
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+36))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, k, y, L, K, ax, c+136)
	a = m.M
	b = m.StepsLeft
	if bH == ax {
		goto E
	}
	m.StepsLeft = b - 1
	bJ = Fn8750(m, c+8, k+4, 0)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	b = m.StepsLeft
	if bM != 0 {
		e = r
		h = p
		goto c
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if ay&1 != 0 {
		goto F
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(c)+76)))
	if az&1 != 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = base.I32_extend16_s(ay)
	if O < 0 {
		goto G
	}
	P = O >> 5
H:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Q = base.I32_extend16_s(az)
	if Q < 0 {
		goto I
	}
	aA = Q >> 5
J:
	if P != aA {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if O&2 != 0 {
		goto K
	}
	aB = bQ
L:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if Q&2 != 0 {
		goto M
	}
	aC = bR
N:
	aD = P << 1
	R = 0
	if aD == R {
		V = R
		goto q
	}
	S = aB
	T = aC
	aE = aD
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aF == aG {
		goto P
	}
	V = aF - aG
q:
	if V != 0 {
		goto d
	}
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+68))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if bS != bT {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)+72))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if bU == bV {
		e = r
		h = p
		goto c
	}
d:
	bp = *(*float64)(unsafe.Add(a, uint32(c)+136))
	if base.F64_lt(bp, p) == 0 {
		e = r
		h = p
		goto c
	}
	e = k
	h = bp
c:
	aI = C + 1
	if u != aI {
		N = N + 4
		C = aI
		r = e
		p = h
		goto B
	}
	if e != 0 {
		goto r
	}
	aJ = u
	W = i
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bW == 0 {
		goto r
	}
	aK = 1
	aL = aJ - aK
	if aL != 0 {
		aJ = aL
		W = W + aK
		goto R
	}
S:
	D = c + 8
	*(*int32)(unsafe.Add(a, uint32(D))) = 25837860
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if cr&4 == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)+16))
	a2 = cs - 4
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = ct - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	if a3 != 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(D)+16))
	a4 = cu - 4
	if a4 == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if cv&4 == 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a5 = cw - 4
	cx = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cx - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 != 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a7 = cy - 4
	if a7 == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = cz
	a8 = d
	bs = y
T:
	if ab == 0 {
		goto o
	}
	a9 = ab
	t = a8
	ai = bs
U:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cA == 0 {
		goto V
	}
	E = a9
W:
	cH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if 2 <= uint32(cI) {
		goto X
	}
	w = 0
Y:
	cL = *(*int32)(unsafe.Add(a, uint32(t)+68))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+72))
	ad = 0
	cN = *(*int32)(unsafe.Add(a, uint32(F)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+36))
	m.StepsLeft = b - 1
	cP = m.T0[cO].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, F, ai, cL, cM, ad, c+72)
	a = m.M
	b = m.StepsLeft
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+68))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+72))
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+36))
	m.StepsLeft = b - 1
	cU = m.T0[cT].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, w, ai, cQ, cR, ad, c+8)
	a = m.M
	b = m.StepsLeft
	if cU != 0 {
		goto Z
	}
	bb = ad
aa:
	if bb == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = 0
	if n|base.B2i32(bd < bc) == bd {
		goto ac
	}
	ae = bc
ad:
	m.StepsLeft = b - 1
	o = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	bf = 0
	if o|base.B2i32(bf < ae) == bf {
		goto ae
	}
	if 0 < ae {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	bt = *(*float64)(unsafe.Add(a, uint32(c)+72))
	bu = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = base.F64_lt(bt, bu)
	if af != 0 {
		goto ag
	}
	x = w
ah:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	if af != 0 {
		goto ai
	}
	aj = bu
aj:
	*(*float64)(unsafe.Add(a, uint32(n))) = aj
	if af != 0 {
		goto ak
	}
	G = F
al:
	cV = *(*int32)(unsafe.Add(a, uint32(x)+68))
	cW = *(*int32)(unsafe.Add(a, uint32(x)+72))
	bg = 0
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+36))
	m.StepsLeft = b - 1
	cZ = m.T0[cY].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, G, aj, cV, cW, bg, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn8933(m, c0, n, l1)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn8933(m, c1, o, l1)
	a = m.M
	b = m.StepsLeft
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bg < c2 {
		goto a
	}
o:
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(c3)
e:
	m.G0 = c + 144
	m.StepsLeft = b
	return
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ag != 0 {
		goto am
	}
an:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bn
	goto e
b:
	H = c + 8
	*(*int32)(unsafe.Add(a, uint32(H))) = 25837860
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if c4&4 == 0 {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bh = c5 - 4
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if bi != 0 {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bj = c7 - 4
	if bj == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if c8&4 == 0 {
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bk = c9 - 4
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = da - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bl != 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = db - 4
	if bm == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
i:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	if n == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto a
af:
	if o == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto j
t:
	by = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if by != 2 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 27
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if al != 0 {
		an = al
		J = ak
		ao = l0 + 72
		goto u
	}
	a9 = z
	t = ak
	ai = float64(-1.84303902528e+17)
	goto U
v:
	ab = z
	a8 = J
	bs = float64(-1.84303902528e+17)
	goto T
x:
	ar = -1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto a
ao:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	bD = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+N)))
	k = bE
	goto D
E:
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bI)
	e = r
	h = p
	goto c
F:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if bN&1 != 0 {
		goto Q
	}
	goto d
G:
	P = bO
	goto H
I:
	aA = bP
	goto J
K:
	aB = c + 14
	goto L
M:
	aC = c + 78
	goto N
P:
	U = 1
	aH = aE - U
	if aH != 0 {
		S = S + U
		T = T + U
		aE = aH
		goto O
	}
	V = R
	goto q
r:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aM == 0 {
		v = e
		I = h
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	m.StepsLeft = b - 1
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, aN, d)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		s = e
		q = h
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b2)))
	aO = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+36))
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, X, y, L, K, aO, c+136)
	a = m.M
	b = m.StepsLeft
	if b5 == aO {
		s = e
		q = h
		goto l
	}
	bq = *(*float64)(unsafe.Add(a, uint32(c)+136))
	if base.F64_lt(bq, h) == 0 {
		s = e
		q = h
		goto l
	}
	s = X
	q = bq
l:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	m.StepsLeft = b - 1
	ca = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, aP, d)
	a = m.M
	b = m.StepsLeft
	if ca != 0 {
		v = s
		I = q
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aQ = 0
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+36))
	m.StepsLeft = b - 1
	cf = m.T0[ce].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, Y, y, L, K, aQ, c+136)
	a = m.M
	b = m.StepsLeft
	if cf == aQ {
		v = s
		I = q
		goto k
	}
	br = *(*float64)(unsafe.Add(a, uint32(c)+136))
	if base.F64_lt(br, q) != 0 {
		Z = Y
		ah = br
		goto ap
	}
	v = s
	I = q
k:
	if v == 0 {
		goto S
	}
	Z = v
	ah = I
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aR == 0 {
		goto aq
	}
	aT = aR
ar:
	m.StepsLeft = b - 1
	l = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = 0
	if l|base.B2i32(aV < aU) == aV {
		goto as
	}
	if 0 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l))) = ah
	m.StepsLeft = b - 1
	Fn8933(m, aT, l, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if cj&4 == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aW = ck - 4
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cl - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aY = cm - 4
	if aY == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(j))) = 25837860
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if cn&4 == 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aZ = co - 4
	cp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cp - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 != 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a1 = cq - 4
	if a1 == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
n:
	if ci <= 0 {
		d = Z
		y = ah
		goto A
	}
	goto ao
aq:
	m.StepsLeft = b - 1
	f = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto au
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 5851
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 25857440
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ch <= aa {
		goto av
	}
aw:
	m.StepsLeft = b - 1
	Fn8930(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
au:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cg {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 8
	aT = f
	goto ar
av:
	m.StepsLeft = b - 1
	aS = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aS
	if aS != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto aw
as:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
at:
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto b
V:
	m.StepsLeft = b - 1
	g = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto ay
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 5851
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 25857440
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cC <= ac {
		goto az
	}
s:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = cG
	goto W
ay:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cB {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto a
az:
	m.StepsLeft = b - 1
	ba = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ba
	if ba != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto s
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	m.StepsLeft = b - 1
	m.T0[cF].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	goto a
X:
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	w = cK
	goto Y
Z:
	bb = cP
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 27
	goto a
ac:
	be = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = be
	ae = be
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto j
ag:
	x = F
	goto ah
ai:
	aj = bt
	goto aj
ak:
	G = w
	goto al
am:
	dc = *(*int32)(unsafe.Add(a, uint32(ag)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	m.StepsLeft = b - 1
	m.T0[dd].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	goto an
}
func Fn10407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dx, c, dy, d, R, dz, o, an, dA, ao, dB, ap, a4, aq, ar, a5 int32
	var dC, a6, a7, a8, a9, ba, bb, bc, p, q, bd, dD, be, dE, bf, dF int32
	var bg, dG, S, dH, dI, dJ, dK, bh, bi, bj, dL, dM, dN, bk, dO, bl int32
	var dP, bm, dQ, dR, as, bn, j, dS, C, bo, at, J, bp, bq, T, dT int32
	var br, bs, bt, e, x, y, bu, bv, K, bw, au, U, bx, by, dU, av int32
	var f, v, L, D, dV, bz, bA, aw, bB, bC, ax, bD, bE, ay, bF, A int32
	var E, V, bG, bH, bI, az, bJ, bK, aA, W, bL, aB, X, Y, aC, bM int32
	var bN, bO, bP, bQ, dW, dX, l, aD, dY, aE, dZ, aF, bR, aG, aH, bS int32
	var d0, bT, bU, bV, bW, bX, bY, bZ, r, s, b0, d1, b1, d2, b2, d3 int32
	var b3, d4, Z, d5, d6, d7, d8, b4, b5, b6, d9, ea, eb, b7, ec, b8 int32
	var ed, b9, ee, ef, ca, aI, eg, cb, cc, cd, eh, ei, aJ, h, ej, aa int32
	var N, aK, ce, ek, el, k, F, cf, aL, em, cg, en, eo, aM, ep, eq int32
	var er, G, w, es, i, ab, ac, et, ch, eu, ci, ev, cj, ew, ck, cl int32
	var ex, ey, cm, ez, cn, eA, co, eB, eC, cp, eD, cq, eE, cr, aN, cs int32
	var eF, O, ct, cu, cv, ad, eG, cw, aO, cx, ae, cy, cz, eH, eI, eJ int32
	var eK, cA, eL, cB, eM, cC, P, cD, aP, af, cE, cF, eN, aQ, g, z int32
	var Q, H, eO, cG, cH, aR, cI, cJ, aS, cK, cL, aT, cM, B, I, ag int32
	var cN, cO, cP, aU, cQ, cR, aV, ah, cS, aW, ai, aj, aX, cT, cU, cV int32
	var cW, cX, eP, eQ, n, aY, eR, aZ, eS, a0, cY, a1, a2, cZ, eT, c0 int32
	var c1, c2, c3, c4, c5, c6, t, u, c7, eU, c8, eV, c9, eW, da, eX int32
	var ak, eY, eZ, e0, e1, db, dc, dd, e2, e3, e4, de, e5, df, e6, dg int32
	var e7, e8, dh, di, e9, dj, dk, dl, fa, fb, fc, fd, dm, fe, dn, ff int32
	var do, dp, al, fg, dq, a3, dr, am, ds, dt, fh, fi, fj, fk, du, fl int32
	var dv, fm, dw int32
	_, _ = ei, fb
	dx = m.G0
	c = dx - 160
	m.G0 = c
	dy = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < dy {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = c + 96
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	dz = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dz)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if R != 0 {
		goto z
	}
j:
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	m.StepsLeft = b - 1
	as = Fn8593(m, dR, d)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 2
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fj&4 == 0 {
		goto d
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	du = fk - 4
	fl = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = fl - 1
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	if dv != 0 {
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dw = fm - 4
	if dw == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, dw)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 160
	m.StepsLeft = b
	return
z:
	m.StepsLeft = b - 1
	o = Fn1018(m, R)
	a = m.M
	b = m.StepsLeft
	an = 0
	m.StepsLeft = b - 1
	dA = Fn8754(m, d, o, o, an, an, an)
	a = m.M
	b = m.StepsLeft
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if dA != 0 {
		goto B
	}
	if ao&4 == 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = dN - 4
	dO = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dO - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bl != 0 {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = dP - 4
	if bm == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
k:
	dQ = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dQ)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto j
B:
	if 0 < o {
		goto C
	}
	bj = ao
D:
	dL = bj&31 | o<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dL)
	goto j
E:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	dM = bi | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(dM)
	goto j
C:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ao&2 != 0 {
		goto F
	}
	ap = dB
G:
	a4 = o & 7
	if a4 == 0 {
		goto H
	}
	aq = R
	ar = ap
	a5 = a4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(dC)
	a6 = ar + 2
	a7 = 1
	a8 = aq + a7
	a9 = a5 - a7
	if a9 != 0 {
		aq = a8
		ar = a6
		a5 = a9
		goto I
	}
	ba = a8
	bb = a6
	bc = o & -8
J:
	if 8 <= uint32(o) {
		goto K
	}
L:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(o) {
		goto E
	}
	bj = bi
	goto D
F:
	ap = c + 102
	goto G
H:
	ba = R
	bb = ap
	bc = o
	goto J
K:
	p = ba
	q = bb
	bd = bc + 8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(dD)
	be = 2
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	*(*uint16)(unsafe.Add(a, uint32(q+be))) = uint16(dE)
	bf = 4
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(p+be))))
	*(*uint16)(unsafe.Add(a, uint32(q+bf))) = uint16(dF)
	bg = 6
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	*(*uint16)(unsafe.Add(a, uint32(q+bg))) = uint16(dG)
	S = 8
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p+bf))))
	*(*uint16)(unsafe.Add(a, uint32(q+S))) = uint16(dH)
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	*(*uint16)(unsafe.Add(a, uint32(q+10))) = uint16(dI)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(p+bg))))
	*(*uint16)(unsafe.Add(a, uint32(q+12))) = uint16(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	*(*uint16)(unsafe.Add(a, uint32(q+14))) = uint16(dK)
	bh = bd - S
	if S < bh {
		p = p + S
		q = q + 16
		bd = bh
		goto M
	}
	goto L
a:
	if j == 0 {
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dp != 0 {
		goto N
	}
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dr = 0
	if base.B2i32(a3 == dr)|base.B2i32(a3 == 25542640) == dr {
		goto P
	}
Q:
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ds = 0
	if base.B2i32(am == 25542640)|base.B2i32(am == ds)|base.B2i32(am == j+20) == ds {
		goto R
	}
S:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = dt
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dt
	fh = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if base.B2i32(j == 25542640)|base.B2i32(fh != 19700503) != 0 {
		goto e
	}
	fi = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if fi != 19641227 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto e
T:
	P = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(cD)
	aP = cD
	af = P
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = 10
	cF = base.I32_div_u_s(af, cE)
	eN = af - cF*cE | 48
	*(*uint8)(unsafe.Add(a, uint32(aP+c+44))) = uint8(eN)
	aQ = aP - 1
	if 9 < uint32(af) {
		aP = aQ
		af = cF
		goto V
	}
	g = c + 16
	z = c + 80
	Q = aQ + c
	H = Q + 45
	if (H^z)&3 != 0 {
		goto W
	}
	if H&3 == 0 {
		B = H
		I = z
		goto f
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cG)
	if cG == 0 {
		goto b
	}
	cH = c + 81
	aR = Q + 46
	if aR&3 == 0 {
		goto X
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(cI)
	if cI == 0 {
		goto b
	}
	cJ = c + 82
	aS = Q + 47
	if aS&3 == 0 {
		goto Y
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(cK)
	if cK == 0 {
		goto b
	}
	cL = c + 83
	aT = Q + 48
	if aT&3 == 0 {
		goto Z
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(cM)
	if cM == 0 {
		goto b
	}
	B = Q + 49
	I = c + 84
f:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	cN = -2139062144
	if (16843008-ag|ag)&cN != cN {
		aW = B
		ai = ag
		aj = I
		goto v
	}
	cO = B
	cP = ag
	aU = I
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cP
	cQ = 4
	cR = aU + cQ
	aV = cO + cQ
	ah = *(*int32)(unsafe.Add(a, uint32(aV)))
	cS = -2139062144
	if (16843008-ah|ah)&cS == cS {
		cO = aV
		cP = ah
		aU = cR
		goto aa
	}
	aW = aV
	ai = ah
	aj = cR
v:
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ai)
	if ai&255 == 0 {
		goto b
	}
	aX = aW + 1
	cT = aj
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = 1
	cV = cT + cU
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(cW)
	if cW != 0 {
		aX = aX + cU
		cT = cV
		goto ab
	}
b:
	cX = 0 - aQ
	eP = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(eP)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	if z != 0 {
		goto ac
	}
l:
	e8 = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	dh = Fn8593(m, e8, g)
	a = m.M
	b = m.StepsLeft
	di = P << 6
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = di + e9
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(dj)+4)))
	if dk&1 != 0 {
		goto ad
	}
	dl = dk & 30
ae:
	*(*uint16)(unsafe.Add(a, uint32(dj)+4)) = uint16(dl)
	if dh != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if fc&4 == 0 {
		goto m
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dm = fd - 4
	fe = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = fe - 1
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	if dn != 0 {
		goto m
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+32))
	do = ff - 4
	if do == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, do)
	a = m.M
	b = m.StepsLeft
m:
	if P != l6 {
		P = P + 1
		goto U
	}
	goto a
A:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bn
	m.StepsLeft = b - 1
	j = Fn8850(m, l4, l5, bn, c+92)
	a = m.M
	b = m.StepsLeft
	dS = *(*int32)(unsafe.Add(a, uint32(c)+92))
	C = l6 + 1
	if 67108863 < uint32(C) {
		goto ah
	}
	bo = C<<6 | 4
ai:
	m.StepsLeft = b - 1
	at = Fn1061(m, bo)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	goto a
ah:
	bo = -1
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(at))) = C
	J = at + 4
	if C == 0 {
		goto ak
	}
	bp = 7
	if l6&bp != bp {
		goto al
	}
	bt = J
am:
	if 7 <= uint32(l6&67108863) {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	if l6 < 0 {
		goto a
	}
	bv = 0
	if base.B2i32(j == bv)|base.B2i32(bv < dS) != 0 {
		goto T
	}
	K = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(bw)
	au = bw
	U = K
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 10
	by = base.I32_div_u_s(U, bx)
	dU = U - by*bx | 48
	*(*uint8)(unsafe.Add(a, uint32(au+c+44))) = uint8(dU)
	av = au - 1
	if 9 < uint32(U) {
		au = av
		U = by
		goto aq
	}
	f = c + 16
	v = c + 80
	L = av + c
	D = L + 45
	if (D^v)&3 != 0 {
		goto ar
	}
	if D&3 == 0 {
		A = D
		E = v
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bz)
	if bz == 0 {
		goto c
	}
	bA = c + 81
	aw = L + 46
	if aw&3 == 0 {
		goto as
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(bB)
	if bB == 0 {
		goto c
	}
	bC = c + 82
	ax = L + 47
	if ax&3 == 0 {
		goto at
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(bD)
	if bD == 0 {
		goto c
	}
	bE = c + 83
	ay = L + 48
	if ay&3 == 0 {
		goto au
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(bF)
	if bF == 0 {
		goto c
	}
	A = L + 49
	E = c + 84
g:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	bG = -2139062144
	if (16843008-V|V)&bG != bG {
		aB = A
		X = V
		Y = E
		goto w
	}
	bH = A
	bI = V
	az = E
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bI
	bJ = 4
	bK = az + bJ
	aA = bH + bJ
	W = *(*int32)(unsafe.Add(a, uint32(aA)))
	bL = -2139062144
	if (16843008-W|W)&bL == bL {
		bH = aA
		bI = W
		az = bK
		goto av
	}
	aB = aA
	X = W
	Y = bK
w:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(X)
	if X&255 == 0 {
		goto c
	}
	aC = aB + 1
	bM = Y
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 1
	bO = bM + bN
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(bP)
	if bP != 0 {
		aC = aC + bN
		bM = bO
		goto aw
	}
c:
	bQ = 0 - av
	dW = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(dW)
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	if v != 0 {
		goto ax
	}
n:
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	ca = Fn8593(m, ef, f)
	a = m.M
	b = m.StepsLeft
	aI = K << 6
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	cb = aI + eg
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+4)))
	if cc&1 != 0 {
		goto ay
	}
	cd = cc & 30
az:
	*(*uint16)(unsafe.Add(a, uint32(cb)+4)) = uint16(cd)
	if ca != 0 {
		goto aA
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aJ
	m.StepsLeft = b - 1
	h = Fn8850(m, j, v, aJ, c+92)
	a = m.M
	b = m.StepsLeft
	ej = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ej <= aJ {
		goto aB
	}
aC:
	if h == 0 {
		goto h
	}
aD:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cv != 0 {
		goto aE
	}
aF:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cx = 0
	if base.B2i32(aO == cx)|base.B2i32(aO == 25542640) == cx {
		goto aG
	}
aH:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cy = 0
	if base.B2i32(ae == 25542640)|base.B2i32(ae == cy)|base.B2i32(ae == h+20) == cy {
		goto aI
	}
aJ:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = cz
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cz
	eH = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if base.B2i32(h == 25542640)|base.B2i32(eH != 19700503) != 0 {
		goto h
	}
	eI = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if eI != 19641227 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if eJ&4 == 0 {
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cA = eK - 4
	eL = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = eL - 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	if cB != 0 {
		goto o
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cC = eM - 4
	if cC == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
o:
	if K != l6 {
		K = K + 1
		goto ap
	}
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
al:
	bq = (l6 + 1) & 7
	T = J
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 25837860
	dT = 2
	*(*uint16)(unsafe.Add(a, uint32(T+4))) = uint16(dT)
	br = T - -64
	bs = bq - 1
	if bs != 0 {
		bq = bs
		T = br
		goto aK
	}
	bt = br
	goto am
an:
	e = bt
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 25837860
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(e+452))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(e+448))) = x
	*(*uint16)(unsafe.Add(a, uint32(e+388))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(e+384))) = x
	*(*uint16)(unsafe.Add(a, uint32(e+324))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(e+320))) = x
	*(*uint16)(unsafe.Add(a, uint32(e+260))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(e+256))) = x
	*(*uint16)(unsafe.Add(a, uint32(e+196))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(e+192))) = x
	*(*uint16)(unsafe.Add(a, uint32(e+132))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(e+128))) = x
	*(*uint16)(unsafe.Add(a, uint32(e+68))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = x
	*(*uint16)(unsafe.Add(a, uint32(e+4))) = uint16(y)
	bu = e + 512
	if bu != J+C<<6 {
		e = bu
		goto aL
	}
	goto ao
ar:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aB = D
	X = dV
	Y = v
	goto w
as:
	A = aw
	E = bA
	goto g
at:
	A = ax
	E = bC
	goto g
au:
	A = ay
	E = bE
	goto g
ax:
	if bQ < 0 {
		goto aM
	}
	l = bQ
aN:
	aD = 0
	m.StepsLeft = b - 1
	dY = Fn8754(m, f, l, l, aD, aD, aD)
	a = m.M
	b = m.StepsLeft
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if dY != 0 {
		goto aO
	}
	if aE&4 == 0 {
		goto p
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b7 = eb - 4
	ec = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = ec - 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	if b8 != 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b9 = ed - 4
	if b9 == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
p:
	ee = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ee)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto n
aM:
	m.StepsLeft = b - 1
	dX = Fn1018(m, v)
	a = m.M
	b = m.StepsLeft
	l = dX
	goto aN
aO:
	if 0 < l {
		goto aP
	}
	b6 = aE
aQ:
	d9 = b6&31 | l<<5
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(d9)
	goto n
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	ea = b5 | 65504
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ea)
	goto n
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aE&2 != 0 {
		goto aS
	}
	aF = dZ
aT:
	bR = l & 7
	if bR == 0 {
		goto aU
	}
	aG = v
	aH = aF
	bS = bR
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(d0)
	bT = aH + 2
	bU = 1
	bV = aG + bU
	bW = bS - bU
	if bW != 0 {
		aG = bV
		aH = bT
		bS = bW
		goto aV
	}
	bX = bV
	bY = bT
	bZ = l & -8
aW:
	if 8 <= uint32(l) {
		goto aX
	}
aY:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if 1023 < uint32(l) {
		goto aR
	}
	b6 = b5
	goto aQ
aS:
	aF = c + 22
	goto aT
aU:
	bX = v
	bY = aF
	bZ = l
	goto aW
aX:
	r = bX
	s = bY
	b0 = bZ + 8
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(d1)
	b1 = 2
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	*(*uint16)(unsafe.Add(a, uint32(s+b1))) = uint16(d2)
	b2 = 4
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(r+b1))))
	*(*uint16)(unsafe.Add(a, uint32(s+b2))) = uint16(d3)
	b3 = 6
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	*(*uint16)(unsafe.Add(a, uint32(s+b3))) = uint16(d4)
	Z = 8
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(r+b2))))
	*(*uint16)(unsafe.Add(a, uint32(s+Z))) = uint16(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	*(*uint16)(unsafe.Add(a, uint32(s+10))) = uint16(d6)
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(r+b3))))
	*(*uint16)(unsafe.Add(a, uint32(s+12))) = uint16(d7)
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+7))))
	*(*uint16)(unsafe.Add(a, uint32(s+14))) = uint16(d8)
	b4 = b0 - Z
	if Z < b4 {
		r = r + Z
		s = s + 16
		b0 = b4
		goto aZ
	}
	goto aY
ay:
	cd = 2
	goto az
aA:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ei = Fn8750(m, eh+aI, ca, 1)
	a = m.M
	b = m.StepsLeft
	goto h
aB:
	if h == 0 {
		goto a0
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if N&-268435456 == 1610612736 {
		goto a1
	}
	if 268435455 < uint32(N) {
		goto a2
	}
	if N != 0 {
		goto a3
	}
	aM = 25856192
a4:
	ep = *(*int32)(unsafe.Add(a, uint32(aM)))
	G = aM + 4
	w = ep
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	es = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = es + aI
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if ab&16 == 0 {
		goto a5
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	goto aD
x:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cu
	goto aC
a0:
	cu = 1
	goto x
a6:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	G = k + 6
	w = eq | er<<16
	goto i
a1:
	aK = N & 268435455
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if aK < ce {
		goto a7
	}
	el = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	k = el + (aK-ce)<<1
a8:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if F&64512 != 56320 {
		goto a9
	}
	if uint32(F) <= 57326 {
		goto ba
	}
	if 57342 < uint32(F) {
		goto a6
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	G = k + 4
	w = en | F<<16 + 537985024
	goto i
a7:
	ek = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	k = ek + aK<<1
	goto a8
a9:
	if F != 0 {
		goto bb
	}
	cg = k
bc:
	G = k
	w = (cg - k) >> 1
	goto i
bb:
	cf = k
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = cf + 2
	em = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if em != 0 {
		cf = aL
		goto bd
	}
	cg = aL
	goto bc
ba:
	G = k + 2
	w = F & 1023
	goto i
a2:
	cu = 17
	goto x
a3:
	eo = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	aM = eo + N<<2
	goto a4
a5:
	ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ac == 0 {
		goto be
	}
	ck = -1
	cl = base.B2i32(w == ck)
	if cl&1|base.B2i32(w < ck) == 0 {
		goto bf
	}
bg:
	if ab&4 == 0 {
		goto r
	}
	ey = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cm = ey - 4
	ez = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = ez - 1
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	if cn != 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	co = eA - 4
	if co == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
r:
	eB = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(eB)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto q
be:
	if ab&4 == 0 {
		goto s
	}
	et = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ch = et - 4
	eu = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = eu - 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	if ci != 0 {
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cj = ev - 4
	if cj == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
s:
	ew = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ew)
	goto q
y:
	if ab&4 == 0 {
		goto t
	}
	eC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cp = eC - 4
	eD = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = eD - 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	if cq != 0 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cr = eE - 4
	if cr == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, cr)
	a = m.M
	b = m.StepsLeft
t:
	if w == -1 {
		goto bh
	}
	O = w
bi:
	if O <= 1023 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	ct = 65512
bk:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ct)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O + 0
	goto q
bf:
	if cl|1 != 0 {
		goto y
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(ac+w<<1))))
	if ex == 0 {
		goto y
	}
	goto bg
bh:
	aN = 0
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = aN + 2
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(ac+aN))))
	if eF != 0 {
		aN = cs
		goto bl
	}
	O = (cs - 2) >> 1
	goto bi
bj:
	ct = O<<5 | 8
	goto bk
aE:
	ad = cv
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ad)+64))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = eG - 1
	cw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if cw != 0 {
		ad = cw
		goto bm
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto aJ
W:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aW = H
	ai = eO
	aj = z
	goto v
X:
	B = aR
	I = cH
	goto f
Y:
	B = aS
	I = cJ
	goto f
Z:
	B = aT
	I = cL
	goto f
ac:
	if cX < 0 {
		goto bn
	}
	n = cX
bo:
	aY = 0
	m.StepsLeft = b - 1
	eR = Fn8754(m, g, n, n, aY, aY, aY)
	a = m.M
	b = m.StepsLeft
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if eR != 0 {
		goto bp
	}
	if aZ&4 == 0 {
		goto u
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	de = e4 - 4
	e5 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = e5 - 1
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	if df != 0 {
		goto u
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dg = e6 - 4
	if dg == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
u:
	e7 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(e7)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto l
bn:
	m.StepsLeft = b - 1
	eQ = Fn1018(m, z)
	a = m.M
	b = m.StepsLeft
	n = eQ
	goto bo
bp:
	if 0 < n {
		goto bq
	}
	dd = aZ
br:
	e2 = dd&31 | n<<5
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(e2)
	goto l
bs:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	e3 = dc | 65504
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(e3)
	goto l
bq:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aZ&2 != 0 {
		goto bt
	}
	a0 = eS
bu:
	cY = n & 7
	if cY == 0 {
		goto bv
	}
	a1 = z
	a2 = a0
	cZ = cY
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(eT)
	c0 = a2 + 2
	c1 = 1
	c2 = a1 + c1
	c3 = cZ - c1
	if c3 != 0 {
		a1 = c2
		a2 = c0
		cZ = c3
		goto bw
	}
	c4 = c2
	c5 = c0
	c6 = n & -8
bx:
	if 8 <= uint32(n) {
		goto by
	}
bz:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if 1023 < uint32(n) {
		goto bs
	}
	dd = dc
	goto br
bt:
	a0 = c + 22
	goto bu
bv:
	c4 = z
	c5 = a0
	c6 = n
	goto bx
by:
	t = c4
	u = c5
	c7 = c6 + 8
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(eU)
	c8 = 2
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	*(*uint16)(unsafe.Add(a, uint32(u+c8))) = uint16(eV)
	c9 = 4
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(t+c8))))
	*(*uint16)(unsafe.Add(a, uint32(u+c9))) = uint16(eW)
	da = 6
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	*(*uint16)(unsafe.Add(a, uint32(u+da))) = uint16(eX)
	ak = 8
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(t+c9))))
	*(*uint16)(unsafe.Add(a, uint32(u+ak))) = uint16(eY)
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	*(*uint16)(unsafe.Add(a, uint32(u+10))) = uint16(eZ)
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+da))))
	*(*uint16)(unsafe.Add(a, uint32(u+12))) = uint16(e0)
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	*(*uint16)(unsafe.Add(a, uint32(u+14))) = uint16(e1)
	db = c7 - ak
	if ak < db {
		t = t + ak
		u = u + 16
		c7 = db
		goto bA
	}
	goto bz
ad:
	dl = 2
	goto ae
af:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	fb = Fn8750(m, fa+di, dh, 1)
	a = m.M
	b = m.StepsLeft
	goto ag
N:
	al = dp
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = *(*int32)(unsafe.Add(a, uint32(al)+64))
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = fg - 1
	dq = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if dq != 0 {
		al = dq
		goto bB
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto S
}
func Fn10428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, bb, b, bc, bd, be, bf, bg, bh, bi, d, x, bj, k, bk, bl int32
	var P, bm, Q, R, bn, y, bo, l, bp, S, bq, br, T, bs, U, V int32
	var W, X, bt, bu, Y, bv, bw, bx, z, Z, by, bz, aa, bA, ab, ac int32
	var ad, ae, bB, bC, af, bD, bE, bF, bG, ag, e, f, bH, bI, bJ, A int32
	var ah, bK, bL, B, bM, ai, bN, aj, bO, bP, ak, al, am, bQ, bR, an int32
	var ao, bS, C, bT, bU, bV, n, ap, bW, bX, bY, aq, bZ, b0, ar, b1 int32
	var b2, b3, as, b4, b5, b6, D, E, b7, at, b8, au, b9, ca, av, cb int32
	var cc, cd, ce, cf, aw, F, cg, G, ax, ay, ch, ci, az, cj, aA, ck int32
	var aB, cl, cm, aC, cn, aD, co, aE, aF, H, o, aG, aH, cp, cq, aI int32
	var aJ, p, aK, h, aL, g, aM, cr, I, cs, aN, q, aO, ct, J, cu int32
	var r, cv, cw, s, K, aP, t, L, i, cx, N, j, cy, aQ, aR, aS int32
	var cz, aT, aU, cA, u, aV, cB, cC, aW, cD, cE, cF, cG, cH, aX, cI int32
	var aY, cJ, aZ, cK, cL, a0, cM, a1, cN, a2, cO, cP, a3, cQ, a4, cR int32
	var a5 int32
	var a6, a7, a8, cS, cT, cU int64
	var a9, v, ba, O float64
	_, _, _, _, _, _, _, _, _, _ = bk, bQ, b3, b8, cd, cp, cq, cz, cA, cF
	w = 0
	bb = m.G0
	b = bb - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = w
	bc = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 25837860
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+104))
	m.StepsLeft = c - 1
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, b+268)
	a = m.M
	c = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if w < bg {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	m.StepsLeft = c - 1
	d = m.T0[bi].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	c = m.StepsLeft
	x = b + 136
	bj = m.G0
	k = bj - 16
	m.G0 = k
	if x != 0 {
		goto q
	}
r:
	m.G0 = k + 16
	cS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	cT = base.I64_div_s(cS, int64(1000))
	P = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if P < bm {
		e = w
		f = P
		goto b
	}
	a9 = float64(1.838821689216e+17)
	cU = *(*int64)(unsafe.Add(a, uint32(b)+136))
	v = base.F64_convert_i64_s(cT + cU*1000)
	if base.F64_gt(v, a9) != 0 {
		goto s
	}
	ba = float64(-1.84303902528e+17)
	if base.F64_lt(v, ba) != 0 {
		goto t
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(v)&9223372036854775807) {
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	y = bn
	O = v
l:
	*(*float64)(unsafe.Add(a, uint32(d)+128)) = O
	bo = y&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(bo)
	l = 0
	base.MemoryFill(m, d+4, l, int32(120))
	bp = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(bp)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if S&1 == l {
		goto u
	}
	X = S
v:
	if X&2 == 0 {
		goto w
	}
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if Z&1 == 0 {
		goto y
	}
	ae = Z
z:
	if ae&2 == 0 {
		goto A
	}
B:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+84))
	e = z
	f = bG
b:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	m.StepsLeft = c - 1
	m.T0[bI].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if 0 < bJ {
		goto a
	}
	A = e - f
	if A < -2 {
		goto a
	}
	ah = A + 2
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if bK <= ah {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	B = bL + ah*12
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if A != bM {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ai == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+208)))
	if aj&1 != 0 {
		goto C
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ak = base.I32_extend16_s(aj)
	if ak < 0 {
		goto D
	}
	al = ak >> 5
E:
	am = al
F:
	m.StepsLeft = c - 1
	bQ = Fn8759(m, b+204, 0, am, ai, 0, bN)
	a = m.M
	c = m.StepsLeft
a:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	an = int32(*(*int16)(unsafe.Add(a, uint32(b)+208)))
	if an < 0 {
		goto G
	}
	ao = an >> 5
H:
	if ao <= 0 {
		goto m
	}
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	if uint32(bS) < 32 {
		goto m
	}
	C = 256
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+164)))
	if uint32(bT) < 32 {
		n = C
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bU == 0 {
		n = C
		goto e
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if bV != 0 {
		n = C
		goto e
	}
m:
	n = bf
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(ap)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+100))
	m.StepsLeft = c - 1
	m.T0[bX].(func(*base.Module, int32, int32, int32))(m, ap, n, b+268)
	a = m.M
	c = m.StepsLeft
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	if uint32(bY) <= 31 {
		goto I
	}
	as = l0 + 96
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+164)))
	if 32 <= uint32(b4) {
		goto J
	}
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	D = int32(*(*int16)(unsafe.Add(a, uint32(b)+208)))
	if D < 0 {
		goto L
	}
	E = D >> 5
M:
	if 0 < E {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b9 = *(*int32)(unsafe.Add(a, uint32(au)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	m.StepsLeft = c - 1
	m.T0[ca].(func(*base.Module, int32, int32))(m, au, as)
	a = m.M
	c = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+32))
	m.StepsLeft = c - 1
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32, int32) int32)(m, av, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 25837860
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if cO&4 == 0 {
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	a3 = cP - 4
	cQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4
	if a4 != 0 {
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+220))
	a5 = cR - 4
	if a5 == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, a5)
	a = m.M
	c = m.StepsLeft
f:
	m.G0 = b + 272
	m.StepsLeft = c
	return l2
q:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	m.StepsLeft = c - 1
	bk = Fn918(m, 0, 1000, k+8)
	a = m.M
	c = m.StepsLeft
	a6 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	a7 = 1000000000
	a8 = base.I64_div_u_s(a6, a7)
	*(*int64)(unsafe.Add(a, uint32(x))) = a8
	bl = base.I32_div_u_s(base.I32_wrap_i64(a6-a8*a7), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(bl)
	goto r
d:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 1
	ag = 0
	e = ag
	f = ag
	goto b
s:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if Q&16 != 0 {
		y = Q
		O = a9
		goto l
	}
	goto d
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if R&16 != 0 {
		y = R
		O = ba
		goto l
	}
	goto d
u:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+124))
	m.StepsLeft = c - 1
	m.T0[br].(func(*base.Module, int32, int32))(m, l1, b+268)
	a = m.M
	c = m.StepsLeft
	T = 0
	bs = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if T < bs {
		e = l
		f = T
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if U&20 == 4 {
		goto O
	}
	V = -12
P:
	W = V&U | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(W)
	X = W
	goto v
O:
	V = -10
	goto P
w:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	m.StepsLeft = c - 1
	m.T0[bu].(func(*base.Module, int32, int32))(m, l1, b+268)
	a = m.M
	c = m.StepsLeft
	Y = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if Y < bv {
		e = l
		f = Y
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	bx = bw | 6
	*(*uint8)(unsafe.Add(a, uint32(l1)+140)) = uint8(bx)
	goto x
y:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+124))
	m.StepsLeft = c - 1
	m.T0[bz].(func(*base.Module, int32, int32))(m, d, b+268)
	a = m.M
	c = m.StepsLeft
	aa = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aa < bA {
		e = z
		f = aa
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if ab&20 == 4 {
		goto Q
	}
	ac = -12
R:
	ad = ac&ab | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(ad)
	ae = ad
	goto z
Q:
	ac = -10
	goto R
A:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+128))
	m.StepsLeft = c - 1
	m.T0[bC].(func(*base.Module, int32, int32))(m, d, b+268)
	a = m.M
	c = m.StepsLeft
	af = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if af < bD {
		e = z
		f = af
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	bF = bE | 6
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(bF)
	goto B
C:
	bO = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(bO)
	am = 0
	goto F
D:
	al = bP
	goto E
G:
	ao = bR
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	m.StepsLeft = c - 1
	m.T0[b0].(func(*base.Module, int32, int32))(m, aq, l0+160)
	a = m.M
	c = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	m.StepsLeft = c - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32, int32, int32) int32)(m, ar, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	goto c
S:
	ce = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(ce)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25837860
	cf = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(b)+208)))
	if aw < 0 {
		goto T
	}
	F = aw >> 5
U:
	if 0 < F {
		goto V
	}
	aI = as
W:
	aJ = 0
	m.StepsLeft = c - 1
	p = Fn8750(m, b+136, aI, aJ)
	a = m.M
	c = m.StepsLeft
	aK = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25837860
	h = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 160
	aL = b + 8
	g = b + 72
	aM = b + 268
	cr = m.G0
	I = cr - 16
	m.G0 = I
	cs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aJ < cs {
		goto g
	}
	if base.B2i32(aL == 0)&1|0 != 0 {
		goto h
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	q = base.I32_extend16_s(aN)
	aO = aN & 17
	if aO != 0 {
		J = 0
		goto n
	}
	if q&2 != 0 {
		J = h + 10
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = ct
n:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q < 0 {
		goto X
	}
	r = q >> 5
Y:
	if r != 0 {
		goto Z
	}
aa:
	if aO != 0 {
		s = 0
		goto o
	}
	if q&2 != 0 {
		s = h + 10
		goto o
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	s = cw
o:
	if r < 2 {
		goto g
	}
	K = 1
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = 1
	t = K + aP
	L = int32(*(*uint16)(unsafe.Add(a, uint32(s+K<<(uint(aP)%32)))))
	if uint32(L) <= 255 {
		goto ac
	}
	aT = s + t<<1
	aU = L - 256
	m.StepsLeft = c - 1
	cA = Fn8749(m, g, aT, 0, aU)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aT
	u = aU + t
p:
	if u < r {
		K = u
		goto ab
	}
g:
	m.G0 = I + 16
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(aV)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	m.StepsLeft = c - 1
	m.T0[cC].(func(*base.Module, int32, int32))(m, aV, g)
	a = m.M
	c = m.StepsLeft
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cD = *(*int32)(unsafe.Add(a, uint32(aW)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+32))
	m.StepsLeft = c - 1
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32, int32) int32)(m, aW, l1, l2, l3)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if cG&4 == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aX = cH - 4
	cI = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cI - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = cJ - 4
	if aZ == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, aZ)
	a = m.M
	c = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(p))) = 25837860
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if cK&4 == 0 {
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a0 = cL - 4
	cM = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = cM - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a2 = cN - 4
	if a2 == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, a2)
	a = m.M
	c = m.StepsLeft
	goto c
J:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if b5 != 0 {
		goto S
	}
	goto K
L:
	E = b6
	goto M
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if D&2 != 0 {
		goto ad
	}
	at = b7
ae:
	m.StepsLeft = c - 1
	b8 = Fn8749(m, l2, at, 0, E)
	a = m.M
	c = m.StepsLeft
	goto c
ad:
	at = b + 210
	goto ae
T:
	F = cf
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25902856
	cg = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(cg)
	G = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	ax = 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25902860
	ay = 72
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 3
	m.StepsLeft = c - 1
	Fn8777(m, b+204, F, b+ay, 1, b+8, ax)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ch&4 == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+24))
	az = ci - 4
	cj = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = cj - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto j
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aB = ck - 4
	if aB == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, aB)
	a = m.M
	c = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25902860
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25837860
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if cl&4 == 0 {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aC = cm - 4
	cn = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cn - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aE = co - 4
	if aE == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, aE)
	a = m.M
	c = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25902856
	aF = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(aF)
	H = b + 204
	o = 0
	aG = b + 72
	aH = 1
	m.StepsLeft = c - 1
	cp = Fn8759(m, H, o, o, aG, o, aH)
	a = m.M
	c = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(aF)
	m.StepsLeft = c - 1
	cq = Fn8749(m, H, aG, o, aH)
	a = m.M
	c = m.StepsLeft
	aI = H
	goto W
h:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 1
	goto g
X:
	r = cu
	goto Y
Z:
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if uint32(aK) < uint32(cv) {
		goto h
	}
	goto aa
ac:
	i = *(*int32)(unsafe.Add(a, uint32(aL+L<<2)))
	if base.B2i32(i == 0)|base.B2i32(i == g) != 0 {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if N < 0 {
		goto af
	}
	j = N >> 5
ag:
	if j == 0 {
		u = t
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if N&2 != 0 {
		goto ah
	}
	aQ = cy
ai:
	aR = 0
	if aR < j {
		goto aj
	}
	aS = aR
ak:
	m.StepsLeft = c - 1
	cz = Fn8749(m, g, aQ, j>>31&j, aS)
	a = m.M
	c = m.StepsLeft
	u = t
	goto p
af:
	j = cx
	goto ag
ah:
	aQ = i + 6
	goto ai
aj:
	aS = j
	goto ak
}
func Fn10471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, nO, gR, nP, nQ, nR, nS, nT, cb, nU, nV, nW, nX, cc, nY, nZ int32
	var n0, n1, n2, n3, gS, n4, gT, n5, cd, ce, n6, cf, gU, n7, gV, n8 int32
	var gW, gX, cg, ch, ci, gY, gZ, g0, cj, g1, ck, c, d, cl, U, n9 int32
	var V, oa, W, ob, X, oc, Y, od, Z, oe, aa, of, ab, og, ac, oh int32
	var ad, oi, ae, oj, af, ok, ag, ol, ah, om, ai, on, aj, oo, ak, op int32
	var al, oq, am, or, an, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC int32
	var oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS int32
	var oT, oU, oV, oW, g2, g3, oX, oY, g4, g5, g6, cm, cn, ao, g7, ap int32
	var g8, oZ, co, aq, g9, o0, cp, cq, o1, cr, ha, o2, hb, o3, hc, o4 int32
	var hd, cs, he, h, hf, hg, hh, ct, cu, ar, hi, as, hj, o5, cv, at int32
	var hk, o6, cw, cx, o7, cy, hl, o8, hm, o9, hn, pa, ho, cz, hp, i int32
	var hq, hr, hs, cA, cB, au, ht, av, hu, pb, cC, aw, hv, pc, cD, cE int32
	var pd, cF, hw, pe, hx, pf, hy, pg, hz, cG, hA, j, hB, hC, hD, cH int32
	var cI, ax, hE, ay, hF, ph, cJ, az, hG, pi, cK, cL, pj, cM, hH, pk int32
	var hI, pl, hJ, pm, hK, cN, hL, k, hM, hN, hO, cO, cP, aA, hP, aB int32
	var hQ, pn, cQ, aC, hR, po, cR, cS, pp, cT, hS, pq, hT, pr, hU, ps int32
	var hV, cU, hW, l, hX, hY, hZ, cV, cW, aD, h0, aE, h1, pt, cX, aF int32
	var h2, pu, cY, cZ, pv, c0, h3, pw, h4, px, h5, py, h6, c1, h7, n int32
	var h8, h9, ia, c2, c3, aG, ib, aH, ic, pz, c4, aI, id, pA, c5, c6 int32
	var pB, c7, ie, pC, ig, pD, ih, pE, ii, c8, ij, o, ik, il, im, c9 int32
	var da, aJ, in, aK, io, pF, db, aL, ip, pG, dc, dd, pH, de, iq, pI int32
	var ir, pJ, is, pK, it, df, iu, p, iv, iw, ix, dg, dh, aM, iy, aN int32
	var iz, pL, di, aO, iA, pM, dj, dk, pN, dl, iB, pO, iC, pP, iD, pQ int32
	var iE, dm, iF, q, iG, iH, iI, dn, do, aP, iJ, aQ, iK, pR, dp, aR int32
	var iL, pS, dq, dr, pT, ds, iM, pU, iN, pV, iO, pW, iP, dt, iQ, r int32
	var iR, iS, iT, du, dv, aS, iU, aT, iV, pX, dw, aU, iW, pY, dx, dy int32
	var pZ, dz, iX, p0, iY, p1, iZ, p2, i0, dA, i1, s, i2, i3, i4, dB int32
	var dC, aV, i5, aW, i6, p3, dD, aX, i7, p4, dE, dF, p5, dG, i8, p6 int32
	var i9, p7, ja, p8, jb, dH, jc, t, jd, je, jf, dI, dJ, aY, jg, aZ int32
	var jh, p9, dK, a0, ji, qa, dL, dM, qb, dN, jj, qc, jk, qd, jl, qe int32
	var jm, dO, jn, u, jo, jp, jq, dP, dQ, a1, jr, a2, js, qf, dR, a3 int32
	var jt, qg, dS, dT, qh, dU, ju, qi, jv, qj, jw, qk, jx, dV, jy, v int32
	var jz, jA, jB, dW, dX, a4, jC, a5, jD, ql, dY, a6, jE, qm, dZ, d0 int32
	var qn, d1, jF, qo, jG, qp, jH, qq, jI, d2, jJ, w, jK, jL, jM, d3 int32
	var d4, a7, jN, a8, jO, qr, d5, a9, jP, qs, d6, d7, qt, d8, jQ, qu int32
	var jR, qv, jS, qw, jT, d9, jU, x, jV, jW, jX, ea, eb, ba, jY, bb int32
	var jZ, qx, ec, bc, j0, qy, ed, ee, qz, ef, j1, qA, j2, qB, j3, qC int32
	var j4, eg, j5, y, j6, j7, j8, eh, ei, bd, j9, be, ka, qD, ej, bf int32
	var kb, qE, ek, el, qF, em, kc, qG, kd, qH, ke, qI, kf, en, kg, z int32
	var kh, ki, kj, eo, ep, bg, kk, bh, kl, qJ, eq, bi, km, qK, er, es int32
	var qL, et, kn, qM, ko, qN, kp, qO, kq, eu, kr, A, ks, kt, ku, ev int32
	var ew, bj, kv, bk, kw, qP, ex, bl, kx, qQ, ey, ez, qR, eA, ky, qS int32
	var kz, qT, kA, qU, kB, eB, kC, B, kD, kE, eC, bm, kF, kG, qV, kH int32
	var qW, eD, eE, qX, eF, kI, qY, kJ, qZ, kK, q0, eG, kL, kM, kN, eH int32
	var eI, eJ, bn, kO, bo, kP, q1, eK, bp, kQ, q2, eL, eM, q3, eN, kR int32
	var q4, kS, q5, kT, q6, kU, eO, kV, C, kW, kX, kY, eP, eQ, eR, bq int32
	var kZ, br, k0, q7, eS, bs, k1, q8, eT, eU, q9, eV, k2, ra, k3, rb int32
	var k4, rc, k5, eW, k6, D, k7, k8, k9, eX, eY, eZ, bt, la, bu, lb int32
	var rd, e0, bv, lc, re, e1, e2, rf, e3, ld, rg, le, rh, lf, ri, lg int32
	var e4, lh, E, li, lj, lk, e5, e6, e7, bw, ll, bx, lm, rj, e8, by int32
	var ln, rk, e9, fa, rl, fb, lo, rm, lp, rn, lq, ro, lr, fc, ls, F int32
	var lt, lu, lv, fd, fe, ff, bz, lw, bA, lx, rp, fg, bB, ly, rq, fh int32
	var fi, rr, fj, lz, rs, lA, rt, lB, ru, lC, fk, lD, G, lE, lF, lG int32
	var fl, fm, fn, bC, lH, bD, lI, rv, fo, bE, lJ, rw, fp, fq, rx, fr int32
	var lK, ry, lL, rz, lM, rA, lN, fs, lO, H, lP, lQ, lR, ft, fu, fv int32
	var bF, lS, bG, lT, rB, fw, bH, lU, rC, fx, fy, rD, fz, lV, rE, lW int32
	var rF, lX, rG, lY, fA, lZ, I, l2, l3, l4, fB, fC, fD, bI, l5, bJ int32
	var l6, rH, fE, bK, l7, rI, fF, fG, rJ, fH, l8, rK, l9, rL, ma, rM int32
	var mb, fI, mc, J, md, me, mf, fJ, fK, fL, bL, mg, bM, mh, rN, fM int32
	var bN, mi, rO, fN, fO, rP, fP, mj, rQ, mk, rR, ml, rS, mm, fQ, mn int32
	var K, mo, mp, mq, fR, fS, fT, bO, mr, bP, ms, rT, fU, bQ, mt, rU int32
	var fV, fW, rV, fX, mu, rW, mv, rX, mw, rY, mx, fY, my, L, mz, mA int32
	var mB, fZ, f0, f1, bR, mC, bS, mD, rZ, f2, bT, mE, r0, f3, f4, r1 int32
	var f5, mF, r2, mG, r3, mH, r4, mI, f6, mJ, N, mK, mL, mM, f7, f8 int32
	var f9, bU, mN, bV, mO, r5, ga, bW, mP, r6, gb, gc, r7, gd, mQ, r8 int32
	var mR, r9, mS, sa, mT, ge, mU, O, mV, mW, mX, gf, gg, gh, bX, mY int32
	var bY, mZ, sb, gi, bZ, m0, sc, gj, gk, sd, gl, m1, se, m2, sf, m3 int32
	var sg, m4, gm, m5, P, m6, m7, m8, g, gn, gp, b0, m9, b1, na, sh int32
	var gq, b2, nb, si, gr, gs, sj, gt, nc, sk, nd, sl, ne, sm, nf, gu int32
	var ng, Q, nh, ni, nj, gv, gw, b3, nk, b4, nl, sn, gx, b5, nm, so int32
	var gy, gz, sp, gA, nn, sq, no, sr, np, ss, nq, gB, nr, R, ns, gC int32
	var gD, nt, nu, nv, nw, st, su, nx, ny, gE, sv, sw, nz, nA, gF, sx int32
	var nB, gG, sy, b6, sz, gH, gI, gJ, nC, nD, gK, gL, b7, nE, b8, nF int32
	var sA, gM, b9, nG, sB, gN, gO, sC, gP, nH, sD, nI, sE, nJ, sF, nK int32
	var gQ, nL, S, ca, nM, T, nN, sG, sH, e int32
	var sI, sJ, sK, sL, sM, sN int64
	var sO, sP float64
	f = 0
	if l0 != l1 {
		goto R
	}
S:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+96)))
	if gS&1 != 0 {
		goto T
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+96)))
	if gT&1 != 0 {
		e = f
		goto b
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	cd = base.I32_extend16_s(gS)
	if cd < 0 {
		goto U
	}
	ce = cd >> 5
V:
	n6 = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	cf = base.I32_extend16_s(gT)
	if cf < 0 {
		goto W
	}
	gU = cf >> 5
X:
	if ce != gU {
		e = f
		goto b
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if cd&2 != 0 {
		goto Y
	}
	gV = n7
Z:
	n8 = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if cf&2 != 0 {
		goto aa
	}
	gW = n8
ab:
	gX = ce << 1
	cg = 0
	if gX == cg {
		ck = cg
		goto P
	}
	ch = gV
	ci = gW
	gY = gX
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if gZ == g0 {
		goto ad
	}
	ck = gZ - g0
P:
	if ck != 0 {
		e = f
		goto b
	}
ae:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if c == 0 {
		e = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if d == 0 {
		e = f
		goto b
	}
	cl = 1
	if c == d {
		T = cl
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U != n9 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V != oa {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ob = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if W != ob {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	oc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if X != oc {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	od = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if Y != od {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	oe = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if Z != oe {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	of = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aa != of {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+64))
	og = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if ab != og {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+72))
	oh = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ac != oh {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+80))
	oi = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if ad != oi {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+88))
	oj = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ae != oj {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ok = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if af != ok {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ol = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ag != ol {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+112))
	om = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ah != om {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+120))
	on = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if ai != on {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	oo = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if aj != oo {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+136))
	op = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if ak != op {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+144))
	oq = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if al != oq {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+152))
	or = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if am != or {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+160))
	os = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if an != os {
		goto a
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c)+232))
	ou = *(*int32)(unsafe.Add(a, uint32(d)+232))
	if ot != ou {
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, uint32(c)+240))
	ow = *(*int32)(unsafe.Add(a, uint32(d)+240))
	if ov != ow {
		goto a
	}
	ox = *(*int32)(unsafe.Add(a, uint32(c)+248))
	oy = *(*int32)(unsafe.Add(a, uint32(d)+248))
	if ox != oy {
		goto a
	}
	oz = *(*int32)(unsafe.Add(a, uint32(c)+256))
	oA = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if oz != oA {
		goto a
	}
	oB = *(*int32)(unsafe.Add(a, uint32(c)+264))
	oC = *(*int32)(unsafe.Add(a, uint32(d)+264))
	if oB != oC {
		goto a
	}
	oD = *(*int32)(unsafe.Add(a, uint32(c)+272))
	oE = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if oD != oE {
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(c)+280))
	oG = *(*int32)(unsafe.Add(a, uint32(d)+280))
	if oF != oG {
		goto a
	}
	oH = *(*int32)(unsafe.Add(a, uint32(c)+288))
	oI = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if oH != oI {
		goto a
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+296))
	oK = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if oJ != oK {
		goto a
	}
	oL = *(*int32)(unsafe.Add(a, uint32(c)+448))
	oM = *(*int32)(unsafe.Add(a, uint32(d)+448))
	if oL != oM {
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, uint32(c)+456))
	oO = *(*int32)(unsafe.Add(a, uint32(d)+456))
	if oN != oO {
		goto a
	}
	oP = *(*int32)(unsafe.Add(a, uint32(c)+464))
	oQ = *(*int32)(unsafe.Add(a, uint32(d)+464))
	if oP != oQ {
		goto a
	}
	oR = *(*int32)(unsafe.Add(a, uint32(c)+472))
	oS = *(*int32)(unsafe.Add(a, uint32(d)+472))
	if oR != oS {
		goto a
	}
	oT = *(*int32)(unsafe.Add(a, uint32(c)+480))
	oU = *(*int32)(unsafe.Add(a, uint32(d)+480))
	if oT != oU {
		goto a
	}
	oV = *(*int32)(unsafe.Add(a, uint32(c)+488))
	oW = *(*int32)(unsafe.Add(a, uint32(d)+488))
	if oV != oW {
		goto a
	}
	sI = *(*int64)(unsafe.Add(a, uint32(c)+416))
	sJ = *(*int64)(unsafe.Add(a, uint32(d)+416))
	g2 = 424
	sK = *(*int64)(unsafe.Add(a, uint32(c+g2)))
	sL = *(*int64)(unsafe.Add(a, uint32(d+g2)))
	g3 = 440
	oX = *(*int32)(unsafe.Add(a, uint32(c+g3)))
	oY = *(*int32)(unsafe.Add(a, uint32(d+g3)))
	g4 = 432
	sM = *(*int64)(unsafe.Add(a, uint32(c+g4)))
	sN = *(*int64)(unsafe.Add(a, uint32(d+g4)))
	if sI^sJ|(sK^sL)|(base.I64_extend_i32_u(oX^oY)|(sM^sN)) != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(g5 == g6)|base.B2i32(U <= 0) != 0 {
		h = 1
		goto d
	}
	cm = U << 6
	cn = g5
	ao = g6
	g7 = U + 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = cn + cm
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(ap-60))))
	if g8&1 != 0 {
		goto ag
	}
	co = 0
	aq = ao + cm
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(aq-60))))
	if g9&1 != 0 {
		h = co
		goto d
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(ap-56)))
	cp = base.I32_extend16_s(g8)
	if cp < 0 {
		goto ah
	}
	cq = cp >> 5
ai:
	o1 = *(*int32)(unsafe.Add(a, uint32(aq-56)))
	cr = base.I32_extend16_s(g9)
	if cr < 0 {
		goto aj
	}
	ha = cr >> 5
ak:
	if cq != ha {
		h = co
		goto d
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(ap-48)))
	if cp&2 != 0 {
		goto al
	}
	hb = o2
am:
	o3 = *(*int32)(unsafe.Add(a, uint32(aq-48)))
	if cr&2 != 0 {
		goto an
	}
	hc = o3
ao:
	m.StepsLeft = b - 1
	o4 = Fn1011(m, hb, hc, cq<<1)
	a = m.M
	b = m.StepsLeft
	if o4 != 0 {
		h = co
		goto d
	}
ap:
	hd = -64
	cs = 1
	he = g7 - cs
	if uint32(cs) < uint32(he) {
		cn = cn + hd
		ao = ao + hd
		g7 = he
		goto af
	}
	h = cs
d:
	hf = h
aq:
	if hf == 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(hg == hh)|base.B2i32(V <= 0) != 0 {
		i = 1
		goto e
	}
	ct = V << 6
	cu = hg
	ar = hh
	hi = V + 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = cu + ct
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(as-60))))
	if hj&1 != 0 {
		goto as
	}
	cv = 0
	at = ar + ct
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(at-60))))
	if hk&1 != 0 {
		i = cv
		goto e
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(as-56)))
	cw = base.I32_extend16_s(hj)
	if cw < 0 {
		goto at
	}
	cx = cw >> 5
au:
	o7 = *(*int32)(unsafe.Add(a, uint32(at-56)))
	cy = base.I32_extend16_s(hk)
	if cy < 0 {
		goto av
	}
	hl = cy >> 5
aw:
	if cx != hl {
		i = cv
		goto e
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(as-48)))
	if cw&2 != 0 {
		goto ax
	}
	hm = o8
ay:
	o9 = *(*int32)(unsafe.Add(a, uint32(at-48)))
	if cy&2 != 0 {
		goto az
	}
	hn = o9
aA:
	m.StepsLeft = b - 1
	pa = Fn1011(m, hm, hn, cx<<1)
	a = m.M
	b = m.StepsLeft
	if pa != 0 {
		i = cv
		goto e
	}
aB:
	ho = -64
	cz = 1
	hp = hi - cz
	if uint32(cz) < uint32(hp) {
		cu = cu + ho
		ar = ar + ho
		hi = hp
		goto ar
	}
	i = cz
e:
	hq = i
aC:
	if hq == 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if base.B2i32(hr == hs)|base.B2i32(W <= 0) != 0 {
		j = 1
		goto f
	}
	cA = W << 6
	cB = hr
	au = hs
	ht = W + 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = cB + cA
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(av-60))))
	if hu&1 != 0 {
		goto aE
	}
	cC = 0
	aw = au + cA
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(aw-60))))
	if hv&1 != 0 {
		j = cC
		goto f
	}
	pc = *(*int32)(unsafe.Add(a, uint32(av-56)))
	cD = base.I32_extend16_s(hu)
	if cD < 0 {
		goto aF
	}
	cE = cD >> 5
aG:
	pd = *(*int32)(unsafe.Add(a, uint32(aw-56)))
	cF = base.I32_extend16_s(hv)
	if cF < 0 {
		goto aH
	}
	hw = cF >> 5
aI:
	if cE != hw {
		j = cC
		goto f
	}
	pe = *(*int32)(unsafe.Add(a, uint32(av-48)))
	if cD&2 != 0 {
		goto aJ
	}
	hx = pe
aK:
	pf = *(*int32)(unsafe.Add(a, uint32(aw-48)))
	if cF&2 != 0 {
		goto aL
	}
	hy = pf
aM:
	m.StepsLeft = b - 1
	pg = Fn1011(m, hx, hy, cE<<1)
	a = m.M
	b = m.StepsLeft
	if pg != 0 {
		j = cC
		goto f
	}
aN:
	hz = -64
	cG = 1
	hA = ht - cG
	if uint32(cG) < uint32(hA) {
		cB = cB + hz
		au = au + hz
		ht = hA
		goto aD
	}
	j = cG
f:
	hB = j
aO:
	if hB == 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if base.B2i32(hC == hD)|base.B2i32(X <= 0) != 0 {
		k = 1
		goto g
	}
	cH = X << 6
	cI = hC
	ax = hD
	hE = X + 1
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = cI + cH
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(ay-60))))
	if hF&1 != 0 {
		goto aQ
	}
	cJ = 0
	az = ax + cH
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(az-60))))
	if hG&1 != 0 {
		k = cJ
		goto g
	}
	pi = *(*int32)(unsafe.Add(a, uint32(ay-56)))
	cK = base.I32_extend16_s(hF)
	if cK < 0 {
		goto aR
	}
	cL = cK >> 5
aS:
	pj = *(*int32)(unsafe.Add(a, uint32(az-56)))
	cM = base.I32_extend16_s(hG)
	if cM < 0 {
		goto aT
	}
	hH = cM >> 5
aU:
	if cL != hH {
		k = cJ
		goto g
	}
	pk = *(*int32)(unsafe.Add(a, uint32(ay-48)))
	if cK&2 != 0 {
		goto aV
	}
	hI = pk
aW:
	pl = *(*int32)(unsafe.Add(a, uint32(az-48)))
	if cM&2 != 0 {
		goto aX
	}
	hJ = pl
aY:
	m.StepsLeft = b - 1
	pm = Fn1011(m, hI, hJ, cL<<1)
	a = m.M
	b = m.StepsLeft
	if pm != 0 {
		k = cJ
		goto g
	}
aZ:
	hK = -64
	cN = 1
	hL = hE - cN
	if uint32(cN) < uint32(hL) {
		cI = cI + hK
		ax = ax + hK
		hE = hL
		goto aP
	}
	k = cN
g:
	hM = k
a0:
	if hM == 0 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if base.B2i32(hN == hO)|base.B2i32(Y <= 0) != 0 {
		l = 1
		goto h
	}
	cO = Y << 6
	cP = hN
	aA = hO
	hP = Y + 1
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = cP + cO
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(aB-60))))
	if hQ&1 != 0 {
		goto a2
	}
	cQ = 0
	aC = aA + cO
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(aC-60))))
	if hR&1 != 0 {
		l = cQ
		goto h
	}
	po = *(*int32)(unsafe.Add(a, uint32(aB-56)))
	cR = base.I32_extend16_s(hQ)
	if cR < 0 {
		goto a3
	}
	cS = cR >> 5
a4:
	pp = *(*int32)(unsafe.Add(a, uint32(aC-56)))
	cT = base.I32_extend16_s(hR)
	if cT < 0 {
		goto a5
	}
	hS = cT >> 5
a6:
	if cS != hS {
		l = cQ
		goto h
	}
	pq = *(*int32)(unsafe.Add(a, uint32(aB-48)))
	if cR&2 != 0 {
		goto a7
	}
	hT = pq
a8:
	pr = *(*int32)(unsafe.Add(a, uint32(aC-48)))
	if cT&2 != 0 {
		goto a9
	}
	hU = pr
ba:
	m.StepsLeft = b - 1
	ps = Fn1011(m, hT, hU, cS<<1)
	a = m.M
	b = m.StepsLeft
	if ps != 0 {
		l = cQ
		goto h
	}
bb:
	hV = -64
	cU = 1
	hW = hP - cU
	if uint32(cU) < uint32(hW) {
		cP = cP + hV
		aA = aA + hV
		hP = hW
		goto a1
	}
	l = cU
h:
	hX = l
bc:
	if hX == 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.B2i32(hY == hZ)|base.B2i32(Z <= 0) != 0 {
		n = 1
		goto i
	}
	cV = Z << 6
	cW = hY
	aD = hZ
	h0 = Z + 1
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = cW + cV
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(aE-60))))
	if h1&1 != 0 {
		goto be
	}
	cX = 0
	aF = aD + cV
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(aF-60))))
	if h2&1 != 0 {
		n = cX
		goto i
	}
	pu = *(*int32)(unsafe.Add(a, uint32(aE-56)))
	cY = base.I32_extend16_s(h1)
	if cY < 0 {
		goto bf
	}
	cZ = cY >> 5
bg:
	pv = *(*int32)(unsafe.Add(a, uint32(aF-56)))
	c0 = base.I32_extend16_s(h2)
	if c0 < 0 {
		goto bh
	}
	h3 = c0 >> 5
bi:
	if cZ != h3 {
		n = cX
		goto i
	}
	pw = *(*int32)(unsafe.Add(a, uint32(aE-48)))
	if cY&2 != 0 {
		goto bj
	}
	h4 = pw
bk:
	px = *(*int32)(unsafe.Add(a, uint32(aF-48)))
	if c0&2 != 0 {
		goto bl
	}
	h5 = px
bm:
	m.StepsLeft = b - 1
	py = Fn1011(m, h4, h5, cZ<<1)
	a = m.M
	b = m.StepsLeft
	if py != 0 {
		n = cX
		goto i
	}
bn:
	h6 = -64
	c1 = 1
	h7 = h0 - c1
	if uint32(c1) < uint32(h7) {
		cW = cW + h6
		aD = aD + h6
		h0 = h7
		goto bd
	}
	n = c1
i:
	h8 = n
bo:
	if h8 == 0 {
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if base.B2i32(h9 == ia)|base.B2i32(aa <= 0) != 0 {
		o = 1
		goto j
	}
	c2 = aa << 6
	c3 = h9
	aG = ia
	ib = aa + 1
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = c3 + c2
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(aH-60))))
	if ic&1 != 0 {
		goto bq
	}
	c4 = 0
	aI = aG + c2
	id = int32(*(*uint16)(unsafe.Add(a, uint32(aI-60))))
	if id&1 != 0 {
		o = c4
		goto j
	}
	pA = *(*int32)(unsafe.Add(a, uint32(aH-56)))
	c5 = base.I32_extend16_s(ic)
	if c5 < 0 {
		goto br
	}
	c6 = c5 >> 5
bs:
	pB = *(*int32)(unsafe.Add(a, uint32(aI-56)))
	c7 = base.I32_extend16_s(id)
	if c7 < 0 {
		goto bt
	}
	ie = c7 >> 5
bu:
	if c6 != ie {
		o = c4
		goto j
	}
	pC = *(*int32)(unsafe.Add(a, uint32(aH-48)))
	if c5&2 != 0 {
		goto bv
	}
	ig = pC
bw:
	pD = *(*int32)(unsafe.Add(a, uint32(aI-48)))
	if c7&2 != 0 {
		goto bx
	}
	ih = pD
by:
	m.StepsLeft = b - 1
	pE = Fn1011(m, ig, ih, c6<<1)
	a = m.M
	b = m.StepsLeft
	if pE != 0 {
		o = c4
		goto j
	}
bz:
	ii = -64
	c8 = 1
	ij = ib - c8
	if uint32(c8) < uint32(ij) {
		c3 = c3 + ii
		aG = aG + ii
		ib = ij
		goto bp
	}
	o = c8
j:
	ik = o
bA:
	if ik == 0 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)+60))
	im = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if base.B2i32(il == im)|base.B2i32(ab <= 0) != 0 {
		p = 1
		goto k
	}
	c9 = ab << 6
	da = il
	aJ = im
	in = ab + 1
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = da + c9
	io = int32(*(*uint16)(unsafe.Add(a, uint32(aK-60))))
	if io&1 != 0 {
		goto bC
	}
	db = 0
	aL = aJ + c9
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(aL-60))))
	if ip&1 != 0 {
		p = db
		goto k
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aK-56)))
	dc = base.I32_extend16_s(io)
	if dc < 0 {
		goto bD
	}
	dd = dc >> 5
bE:
	pH = *(*int32)(unsafe.Add(a, uint32(aL-56)))
	de = base.I32_extend16_s(ip)
	if de < 0 {
		goto bF
	}
	iq = de >> 5
bG:
	if dd != iq {
		p = db
		goto k
	}
	pI = *(*int32)(unsafe.Add(a, uint32(aK-48)))
	if dc&2 != 0 {
		goto bH
	}
	ir = pI
bI:
	pJ = *(*int32)(unsafe.Add(a, uint32(aL-48)))
	if de&2 != 0 {
		goto bJ
	}
	is = pJ
bK:
	m.StepsLeft = b - 1
	pK = Fn1011(m, ir, is, dd<<1)
	a = m.M
	b = m.StepsLeft
	if pK != 0 {
		p = db
		goto k
	}
bL:
	it = -64
	df = 1
	iu = in - df
	if uint32(df) < uint32(iu) {
		da = da + it
		aJ = aJ + it
		in = iu
		goto bB
	}
	p = df
k:
	iv = p
bM:
	if iv == 0 {
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ix = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if base.B2i32(iw == ix)|base.B2i32(ac <= 0) != 0 {
		q = 1
		goto l
	}
	dg = ac << 6
	dh = iw
	aM = ix
	iy = ac + 1
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = dh + dg
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(aN-60))))
	if iz&1 != 0 {
		goto bO
	}
	di = 0
	aO = aM + dg
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(aO-60))))
	if iA&1 != 0 {
		q = di
		goto l
	}
	pM = *(*int32)(unsafe.Add(a, uint32(aN-56)))
	dj = base.I32_extend16_s(iz)
	if dj < 0 {
		goto bP
	}
	dk = dj >> 5
bQ:
	pN = *(*int32)(unsafe.Add(a, uint32(aO-56)))
	dl = base.I32_extend16_s(iA)
	if dl < 0 {
		goto bR
	}
	iB = dl >> 5
bS:
	if dk != iB {
		q = di
		goto l
	}
	pO = *(*int32)(unsafe.Add(a, uint32(aN-48)))
	if dj&2 != 0 {
		goto bT
	}
	iC = pO
bU:
	pP = *(*int32)(unsafe.Add(a, uint32(aO-48)))
	if dl&2 != 0 {
		goto bV
	}
	iD = pP
bW:
	m.StepsLeft = b - 1
	pQ = Fn1011(m, iC, iD, dk<<1)
	a = m.M
	b = m.StepsLeft
	if pQ != 0 {
		q = di
		goto l
	}
bX:
	iE = -64
	dm = 1
	iF = iy - dm
	if uint32(dm) < uint32(iF) {
		dh = dh + iE
		aM = aM + iE
		iy = iF
		goto bN
	}
	q = dm
l:
	iG = q
bY:
	if iG == 0 {
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	iI = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if base.B2i32(iH == iI)|base.B2i32(ad <= 0) != 0 {
		r = 1
		goto m
	}
	dn = ad << 6
	do = iH
	aP = iI
	iJ = ad + 1
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = do + dn
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(aQ-60))))
	if iK&1 != 0 {
		goto b0
	}
	dp = 0
	aR = aP + dn
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(aR-60))))
	if iL&1 != 0 {
		r = dp
		goto m
	}
	pS = *(*int32)(unsafe.Add(a, uint32(aQ-56)))
	dq = base.I32_extend16_s(iK)
	if dq < 0 {
		goto b1
	}
	dr = dq >> 5
b2:
	pT = *(*int32)(unsafe.Add(a, uint32(aR-56)))
	ds = base.I32_extend16_s(iL)
	if ds < 0 {
		goto b3
	}
	iM = ds >> 5
b4:
	if dr != iM {
		r = dp
		goto m
	}
	pU = *(*int32)(unsafe.Add(a, uint32(aQ-48)))
	if dq&2 != 0 {
		goto b5
	}
	iN = pU
b6:
	pV = *(*int32)(unsafe.Add(a, uint32(aR-48)))
	if ds&2 != 0 {
		goto b7
	}
	iO = pV
b8:
	m.StepsLeft = b - 1
	pW = Fn1011(m, iN, iO, dr<<1)
	a = m.M
	b = m.StepsLeft
	if pW != 0 {
		r = dp
		goto m
	}
b9:
	iP = -64
	dt = 1
	iQ = iJ - dt
	if uint32(dt) < uint32(iQ) {
		do = do + iP
		aP = aP + iP
		iJ = iQ
		goto bZ
	}
	r = dt
m:
	iR = r
ca:
	if iR == 0 {
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	iT = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if base.B2i32(iS == iT)|base.B2i32(ae <= 0) != 0 {
		s = 1
		goto n
	}
	du = ae << 6
	dv = iS
	aS = iT
	iU = ae + 1
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = dv + du
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(aT-60))))
	if iV&1 != 0 {
		goto cc
	}
	dw = 0
	aU = aS + du
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(aU-60))))
	if iW&1 != 0 {
		s = dw
		goto n
	}
	pY = *(*int32)(unsafe.Add(a, uint32(aT-56)))
	dx = base.I32_extend16_s(iV)
	if dx < 0 {
		goto cd
	}
	dy = dx >> 5
ce:
	pZ = *(*int32)(unsafe.Add(a, uint32(aU-56)))
	dz = base.I32_extend16_s(iW)
	if dz < 0 {
		goto cf
	}
	iX = dz >> 5
cg:
	if dy != iX {
		s = dw
		goto n
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(aT-48)))
	if dx&2 != 0 {
		goto ch
	}
	iY = p0
ci:
	p1 = *(*int32)(unsafe.Add(a, uint32(aU-48)))
	if dz&2 != 0 {
		goto cj
	}
	iZ = p1
ck:
	m.StepsLeft = b - 1
	p2 = Fn1011(m, iY, iZ, dy<<1)
	a = m.M
	b = m.StepsLeft
	if p2 != 0 {
		s = dw
		goto n
	}
cl:
	i0 = -64
	dA = 1
	i1 = iU - dA
	if uint32(dA) < uint32(i1) {
		dv = dv + i0
		aS = aS + i0
		iU = i1
		goto cb
	}
	s = dA
n:
	i2 = s
cm:
	if i2 == 0 {
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if base.B2i32(i3 == i4)|base.B2i32(af <= 0) != 0 {
		t = 1
		goto o
	}
	dB = af << 6
	dC = i3
	aV = i4
	i5 = af + 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = dC + dB
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(aW-60))))
	if i6&1 != 0 {
		goto co
	}
	dD = 0
	aX = aV + dB
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(aX-60))))
	if i7&1 != 0 {
		t = dD
		goto o
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(aW-56)))
	dE = base.I32_extend16_s(i6)
	if dE < 0 {
		goto cp
	}
	dF = dE >> 5
cq:
	p5 = *(*int32)(unsafe.Add(a, uint32(aX-56)))
	dG = base.I32_extend16_s(i7)
	if dG < 0 {
		goto cr
	}
	i8 = dG >> 5
cs:
	if dF != i8 {
		t = dD
		goto o
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(aW-48)))
	if dE&2 != 0 {
		goto ct
	}
	i9 = p6
cu:
	p7 = *(*int32)(unsafe.Add(a, uint32(aX-48)))
	if dG&2 != 0 {
		goto cv
	}
	ja = p7
cw:
	m.StepsLeft = b - 1
	p8 = Fn1011(m, i9, ja, dF<<1)
	a = m.M
	b = m.StepsLeft
	if p8 != 0 {
		t = dD
		goto o
	}
cx:
	jb = -64
	dH = 1
	jc = i5 - dH
	if uint32(dH) < uint32(jc) {
		dC = dC + jb
		aV = aV + jb
		i5 = jc
		goto cn
	}
	t = dH
o:
	jd = t
cy:
	if jd == 0 {
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(c)+100))
	jf = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if base.B2i32(je == jf)|base.B2i32(ag <= 0) != 0 {
		u = 1
		goto p
	}
	dI = ag << 6
	dJ = je
	aY = jf
	jg = ag + 1
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = dJ + dI
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(aZ-60))))
	if jh&1 != 0 {
		goto cA
	}
	dK = 0
	a0 = aY + dI
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(a0-60))))
	if ji&1 != 0 {
		u = dK
		goto p
	}
	qa = *(*int32)(unsafe.Add(a, uint32(aZ-56)))
	dL = base.I32_extend16_s(jh)
	if dL < 0 {
		goto cB
	}
	dM = dL >> 5
cC:
	qb = *(*int32)(unsafe.Add(a, uint32(a0-56)))
	dN = base.I32_extend16_s(ji)
	if dN < 0 {
		goto cD
	}
	jj = dN >> 5
cE:
	if dM != jj {
		u = dK
		goto p
	}
	qc = *(*int32)(unsafe.Add(a, uint32(aZ-48)))
	if dL&2 != 0 {
		goto cF
	}
	jk = qc
cG:
	qd = *(*int32)(unsafe.Add(a, uint32(a0-48)))
	if dN&2 != 0 {
		goto cH
	}
	jl = qd
cI:
	m.StepsLeft = b - 1
	qe = Fn1011(m, jk, jl, dM<<1)
	a = m.M
	b = m.StepsLeft
	if qe != 0 {
		u = dK
		goto p
	}
cJ:
	jm = -64
	dO = 1
	jn = jg - dO
	if uint32(dO) < uint32(jn) {
		dJ = dJ + jm
		aY = aY + jm
		jg = jn
		goto cz
	}
	u = dO
p:
	jo = u
cK:
	if jo == 0 {
		goto a
	}
	jp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	jq = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if base.B2i32(jp == jq)|base.B2i32(ah <= 0) != 0 {
		v = 1
		goto q
	}
	dP = ah << 6
	dQ = jp
	a1 = jq
	jr = ah + 1
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = dQ + dP
	js = int32(*(*uint16)(unsafe.Add(a, uint32(a2-60))))
	if js&1 != 0 {
		goto cM
	}
	dR = 0
	a3 = a1 + dP
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(a3-60))))
	if jt&1 != 0 {
		v = dR
		goto q
	}
	qg = *(*int32)(unsafe.Add(a, uint32(a2-56)))
	dS = base.I32_extend16_s(js)
	if dS < 0 {
		goto cN
	}
	dT = dS >> 5
cO:
	qh = *(*int32)(unsafe.Add(a, uint32(a3-56)))
	dU = base.I32_extend16_s(jt)
	if dU < 0 {
		goto cP
	}
	ju = dU >> 5
cQ:
	if dT != ju {
		v = dR
		goto q
	}
	qi = *(*int32)(unsafe.Add(a, uint32(a2-48)))
	if dS&2 != 0 {
		goto cR
	}
	jv = qi
cS:
	qj = *(*int32)(unsafe.Add(a, uint32(a3-48)))
	if dU&2 != 0 {
		goto cT
	}
	jw = qj
cU:
	m.StepsLeft = b - 1
	qk = Fn1011(m, jv, jw, dT<<1)
	a = m.M
	b = m.StepsLeft
	if qk != 0 {
		v = dR
		goto q
	}
cV:
	jx = -64
	dV = 1
	jy = jr - dV
	if uint32(dV) < uint32(jy) {
		dQ = dQ + jx
		a1 = a1 + jx
		jr = jy
		goto cL
	}
	v = dV
q:
	jz = v
cW:
	if jz == 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)+116))
	jB = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if base.B2i32(jA == jB)|base.B2i32(ai <= 0) != 0 {
		w = 1
		goto r
	}
	dW = ai << 6
	dX = jA
	a4 = jB
	jC = ai + 1
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = dX + dW
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(a5-60))))
	if jD&1 != 0 {
		goto cY
	}
	dY = 0
	a6 = a4 + dW
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(a6-60))))
	if jE&1 != 0 {
		w = dY
		goto r
	}
	qm = *(*int32)(unsafe.Add(a, uint32(a5-56)))
	dZ = base.I32_extend16_s(jD)
	if dZ < 0 {
		goto cZ
	}
	d0 = dZ >> 5
c0:
	qn = *(*int32)(unsafe.Add(a, uint32(a6-56)))
	d1 = base.I32_extend16_s(jE)
	if d1 < 0 {
		goto c1
	}
	jF = d1 >> 5
c2:
	if d0 != jF {
		w = dY
		goto r
	}
	qo = *(*int32)(unsafe.Add(a, uint32(a5-48)))
	if dZ&2 != 0 {
		goto c3
	}
	jG = qo
c4:
	qp = *(*int32)(unsafe.Add(a, uint32(a6-48)))
	if d1&2 != 0 {
		goto c5
	}
	jH = qp
c6:
	m.StepsLeft = b - 1
	qq = Fn1011(m, jG, jH, d0<<1)
	a = m.M
	b = m.StepsLeft
	if qq != 0 {
		w = dY
		goto r
	}
c7:
	jI = -64
	d2 = 1
	jJ = jC - d2
	if uint32(d2) < uint32(jJ) {
		dX = dX + jI
		a4 = a4 + jI
		jC = jJ
		goto cX
	}
	w = d2
r:
	jK = w
c8:
	if jK == 0 {
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	jM = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if base.B2i32(jL == jM)|base.B2i32(aj <= 0) != 0 {
		x = 1
		goto s
	}
	d3 = aj << 6
	d4 = jL
	a7 = jM
	jN = aj + 1
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = d4 + d3
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(a8-60))))
	if jO&1 != 0 {
		goto da
	}
	d5 = 0
	a9 = a7 + d3
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(a9-60))))
	if jP&1 != 0 {
		x = d5
		goto s
	}
	qs = *(*int32)(unsafe.Add(a, uint32(a8-56)))
	d6 = base.I32_extend16_s(jO)
	if d6 < 0 {
		goto db
	}
	d7 = d6 >> 5
dc:
	qt = *(*int32)(unsafe.Add(a, uint32(a9-56)))
	d8 = base.I32_extend16_s(jP)
	if d8 < 0 {
		goto dd
	}
	jQ = d8 >> 5
de:
	if d7 != jQ {
		x = d5
		goto s
	}
	qu = *(*int32)(unsafe.Add(a, uint32(a8-48)))
	if d6&2 != 0 {
		goto df
	}
	jR = qu
dg:
	qv = *(*int32)(unsafe.Add(a, uint32(a9-48)))
	if d8&2 != 0 {
		goto dh
	}
	jS = qv
di:
	m.StepsLeft = b - 1
	qw = Fn1011(m, jR, jS, d7<<1)
	a = m.M
	b = m.StepsLeft
	if qw != 0 {
		x = d5
		goto s
	}
dj:
	jT = -64
	d9 = 1
	jU = jN - d9
	if uint32(d9) < uint32(jU) {
		d4 = d4 + jT
		a7 = a7 + jT
		jN = jU
		goto c9
	}
	x = d9
s:
	jV = x
dk:
	if jV == 0 {
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c)+132))
	jX = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if base.B2i32(jW == jX)|base.B2i32(ak <= 0) != 0 {
		y = 1
		goto t
	}
	ea = ak << 6
	eb = jW
	ba = jX
	jY = ak + 1
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = eb + ea
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(bb-60))))
	if jZ&1 != 0 {
		goto dm
	}
	ec = 0
	bc = ba + ea
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(bc-60))))
	if j0&1 != 0 {
		y = ec
		goto t
	}
	qy = *(*int32)(unsafe.Add(a, uint32(bb-56)))
	ed = base.I32_extend16_s(jZ)
	if ed < 0 {
		goto dn
	}
	ee = ed >> 5
do:
	qz = *(*int32)(unsafe.Add(a, uint32(bc-56)))
	ef = base.I32_extend16_s(j0)
	if ef < 0 {
		goto dp
	}
	j1 = ef >> 5
dq:
	if ee != j1 {
		y = ec
		goto t
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bb-48)))
	if ed&2 != 0 {
		goto dr
	}
	j2 = qA
ds:
	qB = *(*int32)(unsafe.Add(a, uint32(bc-48)))
	if ef&2 != 0 {
		goto dt
	}
	j3 = qB
du:
	m.StepsLeft = b - 1
	qC = Fn1011(m, j2, j3, ee<<1)
	a = m.M
	b = m.StepsLeft
	if qC != 0 {
		y = ec
		goto t
	}
dv:
	j4 = -64
	eg = 1
	j5 = jY - eg
	if uint32(eg) < uint32(j5) {
		eb = eb + j4
		ba = ba + j4
		jY = j5
		goto dl
	}
	y = eg
t:
	j6 = y
dw:
	if j6 == 0 {
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if base.B2i32(j7 == j8)|base.B2i32(al <= 0) != 0 {
		z = 1
		goto u
	}
	eh = al << 6
	ei = j7
	bd = j8
	j9 = al + 1
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = ei + eh
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(be-60))))
	if ka&1 != 0 {
		goto dy
	}
	ej = 0
	bf = bd + eh
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(bf-60))))
	if kb&1 != 0 {
		z = ej
		goto u
	}
	qE = *(*int32)(unsafe.Add(a, uint32(be-56)))
	ek = base.I32_extend16_s(ka)
	if ek < 0 {
		goto dz
	}
	el = ek >> 5
dA:
	qF = *(*int32)(unsafe.Add(a, uint32(bf-56)))
	em = base.I32_extend16_s(kb)
	if em < 0 {
		goto dB
	}
	kc = em >> 5
dC:
	if el != kc {
		z = ej
		goto u
	}
	qG = *(*int32)(unsafe.Add(a, uint32(be-48)))
	if ek&2 != 0 {
		goto dD
	}
	kd = qG
dE:
	qH = *(*int32)(unsafe.Add(a, uint32(bf-48)))
	if em&2 != 0 {
		goto dF
	}
	ke = qH
dG:
	m.StepsLeft = b - 1
	qI = Fn1011(m, kd, ke, el<<1)
	a = m.M
	b = m.StepsLeft
	if qI != 0 {
		z = ej
		goto u
	}
dH:
	kf = -64
	en = 1
	kg = j9 - en
	if uint32(en) < uint32(kg) {
		ei = ei + kf
		bd = bd + kf
		j9 = kg
		goto dx
	}
	z = en
u:
	kh = z
dI:
	if kh == 0 {
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)+148))
	kj = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if base.B2i32(ki == kj)|base.B2i32(am <= 0) != 0 {
		A = 1
		goto v
	}
	eo = am << 6
	ep = ki
	bg = kj
	kk = am + 1
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = ep + eo
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(bh-60))))
	if kl&1 != 0 {
		goto dK
	}
	eq = 0
	bi = bg + eo
	km = int32(*(*uint16)(unsafe.Add(a, uint32(bi-60))))
	if km&1 != 0 {
		A = eq
		goto v
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bh-56)))
	er = base.I32_extend16_s(kl)
	if er < 0 {
		goto dL
	}
	es = er >> 5
dM:
	qL = *(*int32)(unsafe.Add(a, uint32(bi-56)))
	et = base.I32_extend16_s(km)
	if et < 0 {
		goto dN
	}
	kn = et >> 5
dO:
	if es != kn {
		A = eq
		goto v
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bh-48)))
	if er&2 != 0 {
		goto dP
	}
	ko = qM
dQ:
	qN = *(*int32)(unsafe.Add(a, uint32(bi-48)))
	if et&2 != 0 {
		goto dR
	}
	kp = qN
dS:
	m.StepsLeft = b - 1
	qO = Fn1011(m, ko, kp, es<<1)
	a = m.M
	b = m.StepsLeft
	if qO != 0 {
		A = eq
		goto v
	}
dT:
	kq = -64
	eu = 1
	kr = kk - eu
	if uint32(eu) < uint32(kr) {
		ep = ep + kq
		bg = bg + kq
		kk = kr
		goto dJ
	}
	A = eu
v:
	ks = A
dU:
	if ks == 0 {
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ku = *(*int32)(unsafe.Add(a, uint32(d)+156))
	if base.B2i32(kt == ku)|base.B2i32(an <= 0) != 0 {
		B = 1
		goto w
	}
	ev = an << 6
	ew = kt
	bj = ku
	kv = an + 1
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = ew + ev
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(bk-60))))
	if kw&1 != 0 {
		goto dW
	}
	ex = 0
	bl = bj + ev
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(bl-60))))
	if kx&1 != 0 {
		B = ex
		goto w
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(bk-56)))
	ey = base.I32_extend16_s(kw)
	if ey < 0 {
		goto dX
	}
	ez = ey >> 5
dY:
	qR = *(*int32)(unsafe.Add(a, uint32(bl-56)))
	eA = base.I32_extend16_s(kx)
	if eA < 0 {
		goto dZ
	}
	ky = eA >> 5
d0:
	if ez != ky {
		B = ex
		goto w
	}
	qS = *(*int32)(unsafe.Add(a, uint32(bk-48)))
	if ey&2 != 0 {
		goto d1
	}
	kz = qS
d2:
	qT = *(*int32)(unsafe.Add(a, uint32(bl-48)))
	if eA&2 != 0 {
		goto d3
	}
	kA = qT
d4:
	m.StepsLeft = b - 1
	qU = Fn1011(m, kz, kA, ez<<1)
	a = m.M
	b = m.StepsLeft
	if qU != 0 {
		B = ex
		goto w
	}
d5:
	kB = -64
	eB = 1
	kC = kv - eB
	if uint32(eB) < uint32(kC) {
		ew = ew + kB
		bj = bj + kB
		kv = kC
		goto dV
	}
	B = eB
w:
	kD = B
d6:
	if kD == 0 {
		goto a
	}
	kE = 164
	eC = c + kE
	bm = d + kE
	kF = 0
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(eC)+4)))
	if kG&1 != 0 {
		goto d7
	}
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+4)))
	if kH&1 != 0 {
		eG = kF
		goto Q
	}
	qW = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	eD = base.I32_extend16_s(kG)
	if eD < 0 {
		goto d8
	}
	eE = eD >> 5
d9:
	qX = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	eF = base.I32_extend16_s(kH)
	if eF < 0 {
		goto ea
	}
	kI = eF >> 5
eb:
	if eE != kI {
		eG = kF
		goto Q
	}
	qY = *(*int32)(unsafe.Add(a, uint32(eC)+16))
	if eD&2 != 0 {
		goto ec
	}
	kJ = qY
ed:
	qZ = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if eF&2 != 0 {
		goto ee
	}
	kK = qZ
ef:
	m.StepsLeft = b - 1
	q0 = Fn1011(m, kJ, kK, eE<<1)
	a = m.M
	b = m.StepsLeft
	eG = base.B2i32(q0 == 0)
Q:
	kL = eG
eg:
	if kL == 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c)+228))
	kN = *(*int32)(unsafe.Add(a, uint32(d)+228))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if base.B2i32(kM == kN)|base.B2i32(eH <= 0) != 0 {
		C = 1
		goto x
	}
	eI = eH << 6
	eJ = kM
	bn = kN
	kO = eH + 1
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = eJ + eI
	kP = int32(*(*uint16)(unsafe.Add(a, uint32(bo-60))))
	if kP&1 != 0 {
		goto ei
	}
	eK = 0
	bp = bn + eI
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(bp-60))))
	if kQ&1 != 0 {
		C = eK
		goto x
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(bo-56)))
	eL = base.I32_extend16_s(kP)
	if eL < 0 {
		goto ej
	}
	eM = eL >> 5
ek:
	q3 = *(*int32)(unsafe.Add(a, uint32(bp-56)))
	eN = base.I32_extend16_s(kQ)
	if eN < 0 {
		goto el
	}
	kR = eN >> 5
em:
	if eM != kR {
		C = eK
		goto x
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bo-48)))
	if eL&2 != 0 {
		goto en
	}
	kS = q4
eo:
	q5 = *(*int32)(unsafe.Add(a, uint32(bp-48)))
	if eN&2 != 0 {
		goto ep
	}
	kT = q5
eq:
	m.StepsLeft = b - 1
	q6 = Fn1011(m, kS, kT, eM<<1)
	a = m.M
	b = m.StepsLeft
	if q6 != 0 {
		C = eK
		goto x
	}
er:
	kU = -64
	eO = 1
	kV = kO - eO
	if uint32(eO) < uint32(kV) {
		eJ = eJ + kU
		bn = bn + kU
		kO = kV
		goto eh
	}
	C = eO
x:
	kW = C
es:
	if kW == 0 {
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c)+236))
	kY = *(*int32)(unsafe.Add(a, uint32(d)+236))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if base.B2i32(kX == kY)|base.B2i32(eP <= 0) != 0 {
		D = 1
		goto y
	}
	eQ = eP << 6
	eR = kX
	bq = kY
	kZ = eP + 1
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = eR + eQ
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(br-60))))
	if k0&1 != 0 {
		goto eu
	}
	eS = 0
	bs = bq + eQ
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(bs-60))))
	if k1&1 != 0 {
		D = eS
		goto y
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(br-56)))
	eT = base.I32_extend16_s(k0)
	if eT < 0 {
		goto ev
	}
	eU = eT >> 5
ew:
	q9 = *(*int32)(unsafe.Add(a, uint32(bs-56)))
	eV = base.I32_extend16_s(k1)
	if eV < 0 {
		goto ex
	}
	k2 = eV >> 5
ey:
	if eU != k2 {
		D = eS
		goto y
	}
	ra = *(*int32)(unsafe.Add(a, uint32(br-48)))
	if eT&2 != 0 {
		goto ez
	}
	k3 = ra
eA:
	rb = *(*int32)(unsafe.Add(a, uint32(bs-48)))
	if eV&2 != 0 {
		goto eB
	}
	k4 = rb
eC:
	m.StepsLeft = b - 1
	rc = Fn1011(m, k3, k4, eU<<1)
	a = m.M
	b = m.StepsLeft
	if rc != 0 {
		D = eS
		goto y
	}
eD:
	k5 = -64
	eW = 1
	k6 = kZ - eW
	if uint32(eW) < uint32(k6) {
		eR = eR + k5
		bq = bq + k5
		kZ = k6
		goto et
	}
	D = eW
y:
	k7 = D
eE:
	if k7 == 0 {
		goto a
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+244))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if base.B2i32(k8 == k9)|base.B2i32(eX <= 0) != 0 {
		E = 1
		goto z
	}
	eY = eX << 6
	eZ = k8
	bt = k9
	la = eX + 1
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = eZ + eY
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(bu-60))))
	if lb&1 != 0 {
		goto eG
	}
	e0 = 0
	bv = bt + eY
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(bv-60))))
	if lc&1 != 0 {
		E = e0
		goto z
	}
	re = *(*int32)(unsafe.Add(a, uint32(bu-56)))
	e1 = base.I32_extend16_s(lb)
	if e1 < 0 {
		goto eH
	}
	e2 = e1 >> 5
eI:
	rf = *(*int32)(unsafe.Add(a, uint32(bv-56)))
	e3 = base.I32_extend16_s(lc)
	if e3 < 0 {
		goto eJ
	}
	ld = e3 >> 5
eK:
	if e2 != ld {
		E = e0
		goto z
	}
	rg = *(*int32)(unsafe.Add(a, uint32(bu-48)))
	if e1&2 != 0 {
		goto eL
	}
	le = rg
eM:
	rh = *(*int32)(unsafe.Add(a, uint32(bv-48)))
	if e3&2 != 0 {
		goto eN
	}
	lf = rh
eO:
	m.StepsLeft = b - 1
	ri = Fn1011(m, le, lf, e2<<1)
	a = m.M
	b = m.StepsLeft
	if ri != 0 {
		E = e0
		goto z
	}
eP:
	lg = -64
	e4 = 1
	lh = la - e4
	if uint32(e4) < uint32(lh) {
		eZ = eZ + lg
		bt = bt + lg
		la = lh
		goto eF
	}
	E = e4
z:
	li = E
eQ:
	if li == 0 {
		goto a
	}
	lj = *(*int32)(unsafe.Add(a, uint32(c)+252))
	lk = *(*int32)(unsafe.Add(a, uint32(d)+252))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if base.B2i32(lj == lk)|base.B2i32(e5 <= 0) != 0 {
		F = 1
		goto A
	}
	e6 = e5 << 6
	e7 = lj
	bw = lk
	ll = e5 + 1
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = e7 + e6
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(bx-60))))
	if lm&1 != 0 {
		goto eS
	}
	e8 = 0
	by = bw + e6
	ln = int32(*(*uint16)(unsafe.Add(a, uint32(by-60))))
	if ln&1 != 0 {
		F = e8
		goto A
	}
	rk = *(*int32)(unsafe.Add(a, uint32(bx-56)))
	e9 = base.I32_extend16_s(lm)
	if e9 < 0 {
		goto eT
	}
	fa = e9 >> 5
eU:
	rl = *(*int32)(unsafe.Add(a, uint32(by-56)))
	fb = base.I32_extend16_s(ln)
	if fb < 0 {
		goto eV
	}
	lo = fb >> 5
eW:
	if fa != lo {
		F = e8
		goto A
	}
	rm = *(*int32)(unsafe.Add(a, uint32(bx-48)))
	if e9&2 != 0 {
		goto eX
	}
	lp = rm
eY:
	rn = *(*int32)(unsafe.Add(a, uint32(by-48)))
	if fb&2 != 0 {
		goto eZ
	}
	lq = rn
e0:
	m.StepsLeft = b - 1
	ro = Fn1011(m, lp, lq, fa<<1)
	a = m.M
	b = m.StepsLeft
	if ro != 0 {
		F = e8
		goto A
	}
e1:
	lr = -64
	fc = 1
	ls = ll - fc
	if uint32(fc) < uint32(ls) {
		e7 = e7 + lr
		bw = bw + lr
		ll = ls
		goto eR
	}
	F = fc
A:
	lt = F
e2:
	if lt == 0 {
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(c)+260))
	lv = *(*int32)(unsafe.Add(a, uint32(d)+260))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if base.B2i32(lu == lv)|base.B2i32(fd <= 0) != 0 {
		G = 1
		goto B
	}
	fe = fd << 6
	ff = lu
	bz = lv
	lw = fd + 1
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = ff + fe
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(bA-60))))
	if lx&1 != 0 {
		goto e4
	}
	fg = 0
	bB = bz + fe
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(bB-60))))
	if ly&1 != 0 {
		G = fg
		goto B
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bA-56)))
	fh = base.I32_extend16_s(lx)
	if fh < 0 {
		goto e5
	}
	fi = fh >> 5
e6:
	rr = *(*int32)(unsafe.Add(a, uint32(bB-56)))
	fj = base.I32_extend16_s(ly)
	if fj < 0 {
		goto e7
	}
	lz = fj >> 5
e8:
	if fi != lz {
		G = fg
		goto B
	}
	rs = *(*int32)(unsafe.Add(a, uint32(bA-48)))
	if fh&2 != 0 {
		goto e9
	}
	lA = rs
fa:
	rt = *(*int32)(unsafe.Add(a, uint32(bB-48)))
	if fj&2 != 0 {
		goto fb
	}
	lB = rt
fc:
	m.StepsLeft = b - 1
	ru = Fn1011(m, lA, lB, fi<<1)
	a = m.M
	b = m.StepsLeft
	if ru != 0 {
		G = fg
		goto B
	}
fd:
	lC = -64
	fk = 1
	lD = lw - fk
	if uint32(fk) < uint32(lD) {
		ff = ff + lC
		bz = bz + lC
		lw = lD
		goto e3
	}
	G = fk
B:
	lE = G
fe:
	if lE == 0 {
		goto a
	}
	lF = *(*int32)(unsafe.Add(a, uint32(c)+268))
	lG = *(*int32)(unsafe.Add(a, uint32(d)+268))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if base.B2i32(lF == lG)|base.B2i32(fl <= 0) != 0 {
		H = 1
		goto C
	}
	fm = fl << 6
	fn = lF
	bC = lG
	lH = fl + 1
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = fn + fm
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(bD-60))))
	if lI&1 != 0 {
		goto fg
	}
	fo = 0
	bE = bC + fm
	lJ = int32(*(*uint16)(unsafe.Add(a, uint32(bE-60))))
	if lJ&1 != 0 {
		H = fo
		goto C
	}
	rw = *(*int32)(unsafe.Add(a, uint32(bD-56)))
	fp = base.I32_extend16_s(lI)
	if fp < 0 {
		goto fh
	}
	fq = fp >> 5
fi:
	rx = *(*int32)(unsafe.Add(a, uint32(bE-56)))
	fr = base.I32_extend16_s(lJ)
	if fr < 0 {
		goto fj
	}
	lK = fr >> 5
fk:
	if fq != lK {
		H = fo
		goto C
	}
	ry = *(*int32)(unsafe.Add(a, uint32(bD-48)))
	if fp&2 != 0 {
		goto fl
	}
	lL = ry
fm:
	rz = *(*int32)(unsafe.Add(a, uint32(bE-48)))
	if fr&2 != 0 {
		goto fn
	}
	lM = rz
fo:
	m.StepsLeft = b - 1
	rA = Fn1011(m, lL, lM, fq<<1)
	a = m.M
	b = m.StepsLeft
	if rA != 0 {
		H = fo
		goto C
	}
fp:
	lN = -64
	fs = 1
	lO = lH - fs
	if uint32(fs) < uint32(lO) {
		fn = fn + lN
		bC = bC + lN
		lH = lO
		goto ff
	}
	H = fs
C:
	lP = H
fq:
	if lP == 0 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+276))
	lR = *(*int32)(unsafe.Add(a, uint32(d)+276))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if base.B2i32(lQ == lR)|base.B2i32(ft <= 0) != 0 {
		I = 1
		goto D
	}
	fu = ft << 6
	fv = lQ
	bF = lR
	lS = ft + 1
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = fv + fu
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(bG-60))))
	if lT&1 != 0 {
		goto fs
	}
	fw = 0
	bH = bF + fu
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(bH-60))))
	if lU&1 != 0 {
		I = fw
		goto D
	}
	rC = *(*int32)(unsafe.Add(a, uint32(bG-56)))
	fx = base.I32_extend16_s(lT)
	if fx < 0 {
		goto ft
	}
	fy = fx >> 5
fu:
	rD = *(*int32)(unsafe.Add(a, uint32(bH-56)))
	fz = base.I32_extend16_s(lU)
	if fz < 0 {
		goto fv
	}
	lV = fz >> 5
fw:
	if fy != lV {
		I = fw
		goto D
	}
	rE = *(*int32)(unsafe.Add(a, uint32(bG-48)))
	if fx&2 != 0 {
		goto fx
	}
	lW = rE
fy:
	rF = *(*int32)(unsafe.Add(a, uint32(bH-48)))
	if fz&2 != 0 {
		goto fz
	}
	lX = rF
fA:
	m.StepsLeft = b - 1
	rG = Fn1011(m, lW, lX, fy<<1)
	a = m.M
	b = m.StepsLeft
	if rG != 0 {
		I = fw
		goto D
	}
fB:
	lY = -64
	fA = 1
	lZ = lS - fA
	if uint32(fA) < uint32(lZ) {
		fv = fv + lY
		bF = bF + lY
		lS = lZ
		goto fr
	}
	I = fA
D:
	l2 = I
fC:
	if l2 == 0 {
		goto a
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	l4 = *(*int32)(unsafe.Add(a, uint32(d)+284))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if base.B2i32(l3 == l4)|base.B2i32(fB <= 0) != 0 {
		J = 1
		goto E
	}
	fC = fB << 6
	fD = l3
	bI = l4
	l5 = fB + 1
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = fD + fC
	l6 = int32(*(*uint16)(unsafe.Add(a, uint32(bJ-60))))
	if l6&1 != 0 {
		goto fE
	}
	fE = 0
	bK = bI + fC
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(bK-60))))
	if l7&1 != 0 {
		J = fE
		goto E
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bJ-56)))
	fF = base.I32_extend16_s(l6)
	if fF < 0 {
		goto fF
	}
	fG = fF >> 5
fG:
	rJ = *(*int32)(unsafe.Add(a, uint32(bK-56)))
	fH = base.I32_extend16_s(l7)
	if fH < 0 {
		goto fH
	}
	l8 = fH >> 5
fI:
	if fG != l8 {
		J = fE
		goto E
	}
	rK = *(*int32)(unsafe.Add(a, uint32(bJ-48)))
	if fF&2 != 0 {
		goto fJ
	}
	l9 = rK
fK:
	rL = *(*int32)(unsafe.Add(a, uint32(bK-48)))
	if fH&2 != 0 {
		goto fL
	}
	ma = rL
fM:
	m.StepsLeft = b - 1
	rM = Fn1011(m, l9, ma, fG<<1)
	a = m.M
	b = m.StepsLeft
	if rM != 0 {
		J = fE
		goto E
	}
fN:
	mb = -64
	fI = 1
	mc = l5 - fI
	if uint32(fI) < uint32(mc) {
		fD = fD + mb
		bI = bI + mb
		l5 = mc
		goto fD
	}
	J = fI
E:
	md = J
fO:
	if md == 0 {
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(c)+292))
	mf = *(*int32)(unsafe.Add(a, uint32(d)+292))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if base.B2i32(me == mf)|base.B2i32(fJ <= 0) != 0 {
		K = 1
		goto F
	}
	fK = fJ << 6
	fL = me
	bL = mf
	mg = fJ + 1
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = fL + fK
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(bM-60))))
	if mh&1 != 0 {
		goto fQ
	}
	fM = 0
	bN = bL + fK
	mi = int32(*(*uint16)(unsafe.Add(a, uint32(bN-60))))
	if mi&1 != 0 {
		K = fM
		goto F
	}
	rO = *(*int32)(unsafe.Add(a, uint32(bM-56)))
	fN = base.I32_extend16_s(mh)
	if fN < 0 {
		goto fR
	}
	fO = fN >> 5
fS:
	rP = *(*int32)(unsafe.Add(a, uint32(bN-56)))
	fP = base.I32_extend16_s(mi)
	if fP < 0 {
		goto fT
	}
	mj = fP >> 5
fU:
	if fO != mj {
		K = fM
		goto F
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(bM-48)))
	if fN&2 != 0 {
		goto fV
	}
	mk = rQ
fW:
	rR = *(*int32)(unsafe.Add(a, uint32(bN-48)))
	if fP&2 != 0 {
		goto fX
	}
	ml = rR
fY:
	m.StepsLeft = b - 1
	rS = Fn1011(m, mk, ml, fO<<1)
	a = m.M
	b = m.StepsLeft
	if rS != 0 {
		K = fM
		goto F
	}
fZ:
	mm = -64
	fQ = 1
	mn = mg - fQ
	if uint32(fQ) < uint32(mn) {
		fL = fL + mm
		bL = bL + mm
		mg = mn
		goto fP
	}
	K = fQ
F:
	mo = K
f0:
	if mo == 0 {
		goto a
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)+444))
	mq = *(*int32)(unsafe.Add(a, uint32(d)+444))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if base.B2i32(mp == mq)|base.B2i32(fR <= 0) != 0 {
		L = 1
		goto G
	}
	fS = fR << 6
	fT = mp
	bO = mq
	mr = fR + 1
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = fT + fS
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(bP-60))))
	if ms&1 != 0 {
		goto f2
	}
	fU = 0
	bQ = bO + fS
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(bQ-60))))
	if mt&1 != 0 {
		L = fU
		goto G
	}
	rU = *(*int32)(unsafe.Add(a, uint32(bP-56)))
	fV = base.I32_extend16_s(ms)
	if fV < 0 {
		goto f3
	}
	fW = fV >> 5
f4:
	rV = *(*int32)(unsafe.Add(a, uint32(bQ-56)))
	fX = base.I32_extend16_s(mt)
	if fX < 0 {
		goto f5
	}
	mu = fX >> 5
f6:
	if fW != mu {
		L = fU
		goto G
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bP-48)))
	if fV&2 != 0 {
		goto f7
	}
	mv = rW
f8:
	rX = *(*int32)(unsafe.Add(a, uint32(bQ-48)))
	if fX&2 != 0 {
		goto f9
	}
	mw = rX
ga:
	m.StepsLeft = b - 1
	rY = Fn1011(m, mv, mw, fW<<1)
	a = m.M
	b = m.StepsLeft
	if rY != 0 {
		L = fU
		goto G
	}
gb:
	mx = -64
	fY = 1
	my = mr - fY
	if uint32(fY) < uint32(my) {
		fT = fT + mx
		bO = bO + mx
		mr = my
		goto f1
	}
	L = fY
G:
	mz = L
gc:
	if mz == 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c)+452))
	mB = *(*int32)(unsafe.Add(a, uint32(d)+452))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if base.B2i32(mA == mB)|base.B2i32(fZ <= 0) != 0 {
		N = 1
		goto H
	}
	f0 = fZ << 6
	f1 = mA
	bR = mB
	mC = fZ + 1
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = f1 + f0
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(bS-60))))
	if mD&1 != 0 {
		goto ge
	}
	f2 = 0
	bT = bR + f0
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(bT-60))))
	if mE&1 != 0 {
		N = f2
		goto H
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(bS-56)))
	f3 = base.I32_extend16_s(mD)
	if f3 < 0 {
		goto gf
	}
	f4 = f3 >> 5
gg:
	r1 = *(*int32)(unsafe.Add(a, uint32(bT-56)))
	f5 = base.I32_extend16_s(mE)
	if f5 < 0 {
		goto gh
	}
	mF = f5 >> 5
gi:
	if f4 != mF {
		N = f2
		goto H
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(bS-48)))
	if f3&2 != 0 {
		goto gj
	}
	mG = r2
gk:
	r3 = *(*int32)(unsafe.Add(a, uint32(bT-48)))
	if f5&2 != 0 {
		goto gl
	}
	mH = r3
gm:
	m.StepsLeft = b - 1
	r4 = Fn1011(m, mG, mH, f4<<1)
	a = m.M
	b = m.StepsLeft
	if r4 != 0 {
		N = f2
		goto H
	}
gn:
	mI = -64
	f6 = 1
	mJ = mC - f6
	if uint32(f6) < uint32(mJ) {
		f1 = f1 + mI
		bR = bR + mI
		mC = mJ
		goto gd
	}
	N = f6
H:
	mK = N
gp:
	if mK == 0 {
		goto a
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c)+460))
	mM = *(*int32)(unsafe.Add(a, uint32(d)+460))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if base.B2i32(mL == mM)|base.B2i32(f7 <= 0) != 0 {
		O = 1
		goto I
	}
	f8 = f7 << 6
	f9 = mL
	bU = mM
	mN = f7 + 1
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = f9 + f8
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(bV-60))))
	if mO&1 != 0 {
		goto gr
	}
	ga = 0
	bW = bU + f8
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(bW-60))))
	if mP&1 != 0 {
		O = ga
		goto I
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(bV-56)))
	gb = base.I32_extend16_s(mO)
	if gb < 0 {
		goto gs
	}
	gc = gb >> 5
gt:
	r7 = *(*int32)(unsafe.Add(a, uint32(bW-56)))
	gd = base.I32_extend16_s(mP)
	if gd < 0 {
		goto gu
	}
	mQ = gd >> 5
gv:
	if gc != mQ {
		O = ga
		goto I
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(bV-48)))
	if gb&2 != 0 {
		goto gw
	}
	mR = r8
gx:
	r9 = *(*int32)(unsafe.Add(a, uint32(bW-48)))
	if gd&2 != 0 {
		goto gy
	}
	mS = r9
gz:
	m.StepsLeft = b - 1
	sa = Fn1011(m, mR, mS, gc<<1)
	a = m.M
	b = m.StepsLeft
	if sa != 0 {
		O = ga
		goto I
	}
gA:
	mT = -64
	ge = 1
	mU = mN - ge
	if uint32(ge) < uint32(mU) {
		f9 = f9 + mT
		bU = bU + mT
		mN = mU
		goto gq
	}
	O = ge
I:
	mV = O
gB:
	if mV == 0 {
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c)+468))
	mX = *(*int32)(unsafe.Add(a, uint32(d)+468))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+472))
	if base.B2i32(mW == mX)|base.B2i32(gf <= 0) != 0 {
		P = 1
		goto J
	}
	gg = gf << 6
	gh = mW
	bX = mX
	mY = gf + 1
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = gh + gg
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(bY-60))))
	if mZ&1 != 0 {
		goto gD
	}
	gi = 0
	bZ = bX + gg
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ-60))))
	if m0&1 != 0 {
		P = gi
		goto J
	}
	sc = *(*int32)(unsafe.Add(a, uint32(bY-56)))
	gj = base.I32_extend16_s(mZ)
	if gj < 0 {
		goto gE
	}
	gk = gj >> 5
gF:
	sd = *(*int32)(unsafe.Add(a, uint32(bZ-56)))
	gl = base.I32_extend16_s(m0)
	if gl < 0 {
		goto gG
	}
	m1 = gl >> 5
gH:
	if gk != m1 {
		P = gi
		goto J
	}
	se = *(*int32)(unsafe.Add(a, uint32(bY-48)))
	if gj&2 != 0 {
		goto gI
	}
	m2 = se
gJ:
	sf = *(*int32)(unsafe.Add(a, uint32(bZ-48)))
	if gl&2 != 0 {
		goto gK
	}
	m3 = sf
gL:
	m.StepsLeft = b - 1
	sg = Fn1011(m, m2, m3, gk<<1)
	a = m.M
	b = m.StepsLeft
	if sg != 0 {
		P = gi
		goto J
	}
gM:
	m4 = -64
	gm = 1
	m5 = mY - gm
	if uint32(gm) < uint32(m5) {
		gh = gh + m4
		bX = bX + m4
		mY = m5
		goto gC
	}
	P = gm
J:
	m6 = P
gN:
	if m6 == 0 {
		goto a
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+476))
	m8 = *(*int32)(unsafe.Add(a, uint32(d)+476))
	g = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if base.B2i32(m7 == m8)|base.B2i32(g <= 0) != 0 {
		Q = 1
		goto K
	}
	gn = g << 6
	gp = m7
	b0 = m8
	m9 = g + 1
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = gp + gn
	na = int32(*(*uint16)(unsafe.Add(a, uint32(b1-60))))
	if na&1 != 0 {
		goto gP
	}
	gq = 0
	b2 = b0 + gn
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(b2-60))))
	if nb&1 != 0 {
		Q = gq
		goto K
	}
	si = *(*int32)(unsafe.Add(a, uint32(b1-56)))
	gr = base.I32_extend16_s(na)
	if gr < 0 {
		goto gQ
	}
	gs = gr >> 5
gR:
	sj = *(*int32)(unsafe.Add(a, uint32(b2-56)))
	gt = base.I32_extend16_s(nb)
	if gt < 0 {
		goto gS
	}
	nc = gt >> 5
gT:
	if gs != nc {
		Q = gq
		goto K
	}
	sk = *(*int32)(unsafe.Add(a, uint32(b1-48)))
	if gr&2 != 0 {
		goto gU
	}
	nd = sk
gV:
	sl = *(*int32)(unsafe.Add(a, uint32(b2-48)))
	if gt&2 != 0 {
		goto gW
	}
	ne = sl
gX:
	m.StepsLeft = b - 1
	sm = Fn1011(m, nd, ne, gs<<1)
	a = m.M
	b = m.StepsLeft
	if sm != 0 {
		Q = gq
		goto K
	}
gY:
	nf = -64
	gu = 1
	ng = m9 - gu
	if uint32(gu) < uint32(ng) {
		gp = gp + nf
		b0 = b0 + nf
		m9 = ng
		goto gO
	}
	Q = gu
K:
	nh = Q
gZ:
	if nh == 0 {
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, uint32(c)+484))
	nj = *(*int32)(unsafe.Add(a, uint32(d)+484))
	if base.B2i32(ni == nj)|base.B2i32(g <= 0) != 0 {
		R = 1
		goto L
	}
	gv = g << 6
	gw = ni
	b3 = nj
	nk = g + 1
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = gw + gv
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(b4-60))))
	if nl&1 != 0 {
		goto g1
	}
	gx = 0
	b5 = b3 + gv
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(b5-60))))
	if nm&1 != 0 {
		R = gx
		goto L
	}
	so = *(*int32)(unsafe.Add(a, uint32(b4-56)))
	gy = base.I32_extend16_s(nl)
	if gy < 0 {
		goto g2
	}
	gz = gy >> 5
g3:
	sp = *(*int32)(unsafe.Add(a, uint32(b5-56)))
	gA = base.I32_extend16_s(nm)
	if gA < 0 {
		goto g4
	}
	nn = gA >> 5
g5:
	if gz != nn {
		R = gx
		goto L
	}
	sq = *(*int32)(unsafe.Add(a, uint32(b4-48)))
	if gy&2 != 0 {
		goto g6
	}
	no = sq
g7:
	sr = *(*int32)(unsafe.Add(a, uint32(b5-48)))
	if gA&2 != 0 {
		goto g8
	}
	np = sr
g9:
	m.StepsLeft = b - 1
	ss = Fn1011(m, no, np, gz<<1)
	a = m.M
	b = m.StepsLeft
	if ss != 0 {
		R = gx
		goto L
	}
ha:
	nq = -64
	gB = 1
	nr = nk - gB
	if uint32(gB) < uint32(nr) {
		gw = gw + nq
		b3 = b3 + nq
		nk = nr
		goto g0
	}
	R = gB
L:
	ns = R
hb:
	if ns == 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c)+300))
	gD = *(*int32)(unsafe.Add(a, uint32(d)+300))
	if gC|gD == 0 {
		goto hc
	}
	nB = 0
	if base.B2i32(gC == nB)|base.B2i32(gD == nB) != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c)+308))
	sy = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if gG != sy {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	sz = *(*int32)(unsafe.Add(a, uint32(d)+312))
	if b6 != sz {
		goto a
	}
	if gG <= 0 {
		T = cl
		goto c
	}
	gH = 1
	gI = gC
	gJ = gD
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = *(*int32)(unsafe.Add(a, uint32(gI)))
	nD = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if base.B2i32(nC == nD)|base.B2i32(b6 <= 0) != 0 {
		S = 1
		goto M
	}
	gK = b6 << 6
	gL = nC
	b7 = nD
	nE = b6 + 1
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = gL + gK
	nF = int32(*(*uint16)(unsafe.Add(a, uint32(b8-60))))
	if nF&1 != 0 {
		goto hf
	}
	gM = 0
	b9 = b7 + gK
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(b9-60))))
	if nG&1 != 0 {
		S = gM
		goto M
	}
	sB = *(*int32)(unsafe.Add(a, uint32(b8-56)))
	gN = base.I32_extend16_s(nF)
	if gN < 0 {
		goto hg
	}
	gO = gN >> 5
hh:
	sC = *(*int32)(unsafe.Add(a, uint32(b9-56)))
	gP = base.I32_extend16_s(nG)
	if gP < 0 {
		goto hi
	}
	nH = gP >> 5
hj:
	if gO != nH {
		S = gM
		goto M
	}
	sD = *(*int32)(unsafe.Add(a, uint32(b8-48)))
	if gN&2 != 0 {
		goto hk
	}
	nI = sD
hl:
	sE = *(*int32)(unsafe.Add(a, uint32(b9-48)))
	if gP&2 != 0 {
		goto hm
	}
	nJ = sE
hn:
	m.StepsLeft = b - 1
	sF = Fn1011(m, nI, nJ, gO<<1)
	a = m.M
	b = m.StepsLeft
	if sF != 0 {
		S = gM
		goto M
	}
ho:
	nK = -64
	gQ = 1
	nL = nE - gQ
	if uint32(gQ) < uint32(nL) {
		gL = gL + nK
		b7 = b7 + nK
		nE = nL
		goto he
	}
	S = gQ
M:
	ca = S
hp:
	if gG <= gH {
		T = ca
		goto c
	}
	nM = 4
	if ca != 0 {
		gH = gH + 1
		gI = gI + nM
		gJ = gJ + nM
		goto hd
	}
	T = ca
c:
	nN = T
hq:
	if nN == 0 {
		e = f
		goto b
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+352)))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+352)))
	if sG != sH {
		e = f
		goto b
	}
	sO = *(*float64)(unsafe.Add(a, uint32(l0)+328))
	sP = *(*float64)(unsafe.Add(a, uint32(l1)+328))
	e = base.F64_eq(sO, sP)
b:
	m.StepsLeft = b
	return e
R:
	nO = *(*int32)(unsafe.Add(a, uint32(l0)))
	gR = 4
	nP = *(*int32)(unsafe.Add(a, uint32(nO-gR)))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(l1)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR-gR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+4))
	if nQ != nT {
		e = f
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cb == 0 {
		e = f
		goto b
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	nV = *(*int32)(unsafe.Add(a, uint32(cb)))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+20))
	m.StepsLeft = b - 1
	nX = m.T0[nW].(func(*base.Module, int32, int32) int32)(m, cb, nU)
	a = m.M
	b = m.StepsLeft
	if nX == 0 {
		e = f
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cc == 0 {
		e = f
		goto b
	}
	nY = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	nZ = *(*int32)(unsafe.Add(a, uint32(cc)))
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+12))
	m.StepsLeft = b - 1
	n1 = m.T0[n0].(func(*base.Module, int32, int32) int32)(m, cc, nY)
	a = m.M
	b = m.StepsLeft
	if n1 == 0 {
		e = f
		goto b
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if n2 != n3 {
		e = f
		goto b
	}
	goto S
T:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	if n4&1 != 0 {
		goto ae
	}
	e = f
	goto b
U:
	ce = n5
	goto V
W:
	gU = n6
	goto X
Y:
	gV = l0 + 98
	goto Z
aa:
	gW = l1 + 98
	goto ab
ad:
	cj = 1
	g1 = gY - cj
	if g1 != 0 {
		ch = ch + cj
		ci = ci + cj
		gY = g1
		goto ac
	}
	ck = cg
	goto P
a:
	nN = 0
	goto hq
ag:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao+cm-60))))
	if oZ&1 != 0 {
		goto ap
	}
	hf = 0
	goto aq
ah:
	cq = o0
	goto ai
aj:
	ha = o1
	goto ak
al:
	hb = ap - 58
	goto am
an:
	hc = aq - 58
	goto ao
as:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+ct-60))))
	if o5&1 != 0 {
		goto aB
	}
	hq = 0
	goto aC
at:
	cx = o6
	goto au
av:
	hl = o7
	goto aw
ax:
	hm = as - 58
	goto ay
az:
	hn = at - 58
	goto aA
aE:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(au+cA-60))))
	if pb&1 != 0 {
		goto aN
	}
	hB = 0
	goto aO
aF:
	cE = pc
	goto aG
aH:
	hw = pd
	goto aI
aJ:
	hx = av - 58
	goto aK
aL:
	hy = aw - 58
	goto aM
aQ:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(ax+cH-60))))
	if ph&1 != 0 {
		goto aZ
	}
	hM = 0
	goto a0
aR:
	cL = pi
	goto aS
aT:
	hH = pj
	goto aU
aV:
	hI = ay - 58
	goto aW
aX:
	hJ = az - 58
	goto aY
a2:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(aA+cO-60))))
	if pn&1 != 0 {
		goto bb
	}
	hX = 0
	goto bc
a3:
	cS = po
	goto a4
a5:
	hS = pp
	goto a6
a7:
	hT = aB - 58
	goto a8
a9:
	hU = aC - 58
	goto ba
be:
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(aD+cV-60))))
	if pt&1 != 0 {
		goto bn
	}
	h8 = 0
	goto bo
bf:
	cZ = pu
	goto bg
bh:
	h3 = pv
	goto bi
bj:
	h4 = aE - 58
	goto bk
bl:
	h5 = aF - 58
	goto bm
bq:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(aG+c2-60))))
	if pz&1 != 0 {
		goto bz
	}
	ik = 0
	goto bA
br:
	c6 = pA
	goto bs
bt:
	ie = pB
	goto bu
bv:
	ig = aH - 58
	goto bw
bx:
	ih = aI - 58
	goto by
bC:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+c9-60))))
	if pF&1 != 0 {
		goto bL
	}
	iv = 0
	goto bM
bD:
	dd = pG
	goto bE
bF:
	iq = pH
	goto bG
bH:
	ir = aK - 58
	goto bI
bJ:
	is = aL - 58
	goto bK
bO:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(aM+dg-60))))
	if pL&1 != 0 {
		goto bX
	}
	iG = 0
	goto bY
bP:
	dk = pM
	goto bQ
bR:
	iB = pN
	goto bS
bT:
	iC = aN - 58
	goto bU
bV:
	iD = aO - 58
	goto bW
b0:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(aP+dn-60))))
	if pR&1 != 0 {
		goto b9
	}
	iR = 0
	goto ca
b1:
	dr = pS
	goto b2
b3:
	iM = pT
	goto b4
b5:
	iN = aQ - 58
	goto b6
b7:
	iO = aR - 58
	goto b8
cc:
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(aS+du-60))))
	if pX&1 != 0 {
		goto cl
	}
	i2 = 0
	goto cm
cd:
	dy = pY
	goto ce
cf:
	iX = pZ
	goto cg
ch:
	iY = aT - 58
	goto ci
cj:
	iZ = aU - 58
	goto ck
co:
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(aV+dB-60))))
	if p3&1 != 0 {
		goto cx
	}
	jd = 0
	goto cy
cp:
	dF = p4
	goto cq
cr:
	i8 = p5
	goto cs
ct:
	i9 = aW - 58
	goto cu
cv:
	ja = aX - 58
	goto cw
cA:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+dI-60))))
	if p9&1 != 0 {
		goto cJ
	}
	jo = 0
	goto cK
cB:
	dM = qa
	goto cC
cD:
	jj = qb
	goto cE
cF:
	jk = aZ - 58
	goto cG
cH:
	jl = a0 - 58
	goto cI
cM:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(a1+dP-60))))
	if qf&1 != 0 {
		goto cV
	}
	jz = 0
	goto cW
cN:
	dT = qg
	goto cO
cP:
	ju = qh
	goto cQ
cR:
	jv = a2 - 58
	goto cS
cT:
	jw = a3 - 58
	goto cU
cY:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(a4+dW-60))))
	if ql&1 != 0 {
		goto c7
	}
	jK = 0
	goto c8
cZ:
	d0 = qm
	goto c0
c1:
	jF = qn
	goto c2
c3:
	jG = a5 - 58
	goto c4
c5:
	jH = a6 - 58
	goto c6
da:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(a7+d3-60))))
	if qr&1 != 0 {
		goto dj
	}
	jV = 0
	goto dk
db:
	d7 = qs
	goto dc
dd:
	jQ = qt
	goto de
df:
	jR = a8 - 58
	goto dg
dh:
	jS = a9 - 58
	goto di
dm:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(ba+ea-60))))
	if qx&1 != 0 {
		goto dv
	}
	j6 = 0
	goto dw
dn:
	ee = qy
	goto do
dp:
	j1 = qz
	goto dq
dr:
	j2 = bb - 58
	goto ds
dt:
	j3 = bc - 58
	goto du
dy:
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(bd+eh-60))))
	if qD&1 != 0 {
		goto dH
	}
	kh = 0
	goto dI
dz:
	el = qE
	goto dA
dB:
	kc = qF
	goto dC
dD:
	kd = be - 58
	goto dE
dF:
	ke = bf - 58
	goto dG
dK:
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(bg+eo-60))))
	if qJ&1 != 0 {
		goto dT
	}
	ks = 0
	goto dU
dL:
	es = qK
	goto dM
dN:
	kn = qL
	goto dO
dP:
	ko = bh - 58
	goto dQ
dR:
	kp = bi - 58
	goto dS
dW:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(bj+ev-60))))
	if qP&1 != 0 {
		goto d5
	}
	kD = 0
	goto d6
dX:
	ez = qQ
	goto dY
dZ:
	ky = qR
	goto d0
d1:
	kz = bk - 58
	goto d2
d3:
	kA = bl - 58
	goto d4
d7:
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	kL = qV & 1
	goto eg
d8:
	eE = qW
	goto d9
ea:
	kI = qX
	goto eb
ec:
	kJ = c + 170
	goto ed
ee:
	kK = d + 170
	goto ef
ei:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(bn+eI-60))))
	if q1&1 != 0 {
		goto er
	}
	kW = 0
	goto es
ej:
	eM = q2
	goto ek
el:
	kR = q3
	goto em
en:
	kS = bo - 58
	goto eo
ep:
	kT = bp - 58
	goto eq
eu:
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+eQ-60))))
	if q7&1 != 0 {
		goto eD
	}
	k7 = 0
	goto eE
ev:
	eU = q8
	goto ew
ex:
	k2 = q9
	goto ey
ez:
	k3 = br - 58
	goto eA
eB:
	k4 = bs - 58
	goto eC
eG:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(bt+eY-60))))
	if rd&1 != 0 {
		goto eP
	}
	li = 0
	goto eQ
eH:
	e2 = re
	goto eI
eJ:
	ld = rf
	goto eK
eL:
	le = bu - 58
	goto eM
eN:
	lf = bv - 58
	goto eO
eS:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(bw+e6-60))))
	if rj&1 != 0 {
		goto e1
	}
	lt = 0
	goto e2
eT:
	fa = rk
	goto eU
eV:
	lo = rl
	goto eW
eX:
	lp = bx - 58
	goto eY
eZ:
	lq = by - 58
	goto e0
e4:
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(bz+fe-60))))
	if rp&1 != 0 {
		goto fd
	}
	lE = 0
	goto fe
e5:
	fi = rq
	goto e6
e7:
	lz = rr
	goto e8
e9:
	lA = bA - 58
	goto fa
fb:
	lB = bB - 58
	goto fc
fg:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(bC+fm-60))))
	if rv&1 != 0 {
		goto fp
	}
	lP = 0
	goto fq
fh:
	fq = rw
	goto fi
fj:
	lK = rx
	goto fk
fl:
	lL = bD - 58
	goto fm
fn:
	lM = bE - 58
	goto fo
fs:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(bF+fu-60))))
	if rB&1 != 0 {
		goto fB
	}
	l2 = 0
	goto fC
ft:
	fy = rC
	goto fu
fv:
	lV = rD
	goto fw
fx:
	lW = bG - 58
	goto fy
fz:
	lX = bH - 58
	goto fA
fE:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(bI+fC-60))))
	if rH&1 != 0 {
		goto fN
	}
	md = 0
	goto fO
fF:
	fG = rI
	goto fG
fH:
	l8 = rJ
	goto fI
fJ:
	l9 = bJ - 58
	goto fK
fL:
	ma = bK - 58
	goto fM
fQ:
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(bL+fK-60))))
	if rN&1 != 0 {
		goto fZ
	}
	mo = 0
	goto f0
fR:
	fO = rO
	goto fS
fT:
	mj = rP
	goto fU
fV:
	mk = bM - 58
	goto fW
fX:
	ml = bN - 58
	goto fY
f2:
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(bO+fS-60))))
	if rT&1 != 0 {
		goto gb
	}
	mz = 0
	goto gc
f3:
	fW = rU
	goto f4
f5:
	mu = rV
	goto f6
f7:
	mv = bP - 58
	goto f8
f9:
	mw = bQ - 58
	goto ga
ge:
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(bR+f0-60))))
	if rZ&1 != 0 {
		goto gn
	}
	mK = 0
	goto gp
gf:
	f4 = r0
	goto gg
gh:
	mF = r1
	goto gi
gj:
	mG = bS - 58
	goto gk
gl:
	mH = bT - 58
	goto gm
gr:
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(bU+f8-60))))
	if r5&1 != 0 {
		goto gA
	}
	mV = 0
	goto gB
gs:
	gc = r6
	goto gt
gu:
	mQ = r7
	goto gv
gw:
	mR = bV - 58
	goto gx
gy:
	mS = bW - 58
	goto gz
gD:
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(bX+gg-60))))
	if sb&1 != 0 {
		goto gM
	}
	m6 = 0
	goto gN
gE:
	gk = sc
	goto gF
gG:
	m1 = sd
	goto gH
gI:
	m2 = bY - 58
	goto gJ
gK:
	m3 = bZ - 58
	goto gL
gP:
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(b0+gn-60))))
	if sh&1 != 0 {
		goto gY
	}
	nh = 0
	goto gZ
gQ:
	gs = si
	goto gR
gS:
	nc = sj
	goto gT
gU:
	nd = b1 - 58
	goto gV
gW:
	ne = b2 - 58
	goto gX
g1:
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(b3+gv-60))))
	if sn&1 != 0 {
		goto ha
	}
	ns = 0
	goto hb
g2:
	gz = so
	goto g3
g4:
	nn = sp
	goto g5
g6:
	no = b4 - 58
	goto g7
g8:
	np = b5 - 58
	goto g9
hc:
	nt = 316
	nu = c + nt
	nv = d + nt
	nw = 8637602
	st = int32(*(*uint8)(unsafe.Add(a, uint32(nv)+4)))
	switch st {
	case 0:
		gE = nw
		goto N
	case 1:
		goto hr
	case 2:
		goto hs
	default:
	}
ht:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hu:
	if sx == 0 {
		T = cl
		goto c
	}
	goto a
O:
	m.StepsLeft = b - 1
	sx = Fn1015(m, gE, gF)
	a = m.M
	b = m.StepsLeft
	goto hu
hv:
	gF = c + 335
	goto O
N:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(nu)+4)))
	switch sv {
	case 0:
		gF = nw
		goto O
	case 1:
		goto hv
	case 2:
		goto hw
	default:
		goto ht
	}
hr:
	gE = d + 335
	goto N
hs:
	su = *(*int32)(unsafe.Add(a, uint32(nv)+28))
	nx = *(*int32)(unsafe.Add(a, uint32(su)+4))
	if nx != 0 {
		goto hx
	}
	ny = 8637602
hy:
	gE = ny
	goto N
hx:
	ny = nx
	goto hy
hw:
	sw = *(*int32)(unsafe.Add(a, uint32(nu)+28))
	nz = *(*int32)(unsafe.Add(a, uint32(sw)+4))
	if nz != 0 {
		goto hz
	}
	nA = 8637602
hA:
	gF = nA
	goto O
hz:
	nA = nz
	goto hA
hf:
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(b7+gK-60))))
	if sA&1 != 0 {
		goto ho
	}
	ca = 0
	goto hp
hg:
	gO = sB
	goto hh
hi:
	nH = sC
	goto hj
hk:
	nI = b8 - 58
	goto hl
hm:
	nJ = b9 - 58
	goto hn
}
